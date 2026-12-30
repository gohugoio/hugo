// Copyright 2026 The Hugo Authors. All rights reserved.
//
// Licensed under the Apache License, Version 2.0 (the "License");
// you may not use this file except in compliance with the License.
// You may obtain a copy of the License at
// http://www.apache.org/licenses/LICENSE-2.0
//
// Unless required by applicable law or agreed to in writing, software
// distributed under the License is distributed on an "AS IS" BASIS,
// WITHOUT WARRANTIES OR CONDITIONS OF ANY KIND, either express or implied.
// See the License for the specific language governing permissions and
// limitations under the License.

package search_test

import (
	"fmt"
	"slices"
	"strings"
	"testing"

	qt "github.com/frankban/quicktest"
	"github.com/gohugoio/hugo/hugolib"
)

// See issue 15517.
func TestSearchDisabled(t *testing.T) {
	t.Parallel()

	files := `
-- hugo.toml --
baseURL = "https://example.com/"
-- content/p1.md --
---
title: "Hello"
---
Body text.
-- layouts/home.html --
{{ with site.SearchClient }}ENABLED:{{ .RelPermalink }}{{ else }}DISABLED{{ end }}
-- layouts/page.html --
{{ .Content }}
`
	b := hugolib.Test(t, files)
	b.AssertFileContent("public/index.html", "DISABLED")
	b.AssertFileExists("public/_search/meta.json", false)
	b.AssertFileExists("public/_search/client.js", false)
}

func TestSearchBasic(t *testing.T) {
	t.Parallel()

	files := `
-- hugo.toml --
baseURL = "https://example.com/"
[markup.goldmark.renderer]
unsafe = true
[search]
enable = true
-- content/posts/webpack.md --
---
title: "Migrating from Webpack"
---
Halfway down this post we discuss postcss and tailwind migration tips.
-- content/posts/other.md --
---
title: "Other Post"
---
Unrelated gardening advice.
-- layouts/home.html --
{{ with site.SearchClient }}{{ $c := . | fingerprint }}CLIENT:{{ $c.RelPermalink }}{{ end }}
-- layouts/page.html --
{{ .Content }}
-- layouts/list.html --
{{ .Title }}
`
	b := hugolib.Test(t, files)

	b.AssertFileContent("public/index.html", "CLIENT:/_search/client.")
	b.AssertFileExists("public/_search/meta.json", true)
	b.AssertFileContent("public/_search/meta.json",
		`"v":1`,
		`"analyzer":"english:snowball-3.1.0:v2"`,
		`"/posts/webpack/"`,
		`"tailwind"`,
	)

	// Verify the published client JS can actually search the published index.
	b.RunPublishedSearchJS("public/_search", `
		const r = await s.search('tailwind');
		assert.equal(r.total, 1);
		assert.equal(r.results[0].url, '/posts/webpack/');
		assert.equal(r.results[0].title, 'Migrating from Webpack');
	`)
}

func TestSearchFragmentsHierarchyAndFacets(t *testing.T) {
	t.Parallel()

	files := `
-- hugo.toml --
baseURL = "https://example.com/"
[markup.goldmark.renderer]
unsafe = true
[search]
enable = true
fragments = true
facets = ["tags"]
[[search.excludes]]
path = "/secret/**"
-- content/methods/_index.md --
---
title: "Methods"
---
-- content/methods/page/_index.md --
---
title: "Page"
---
-- content/methods/page/renderstring.md --
---
title: "RenderString"
tags: ["markdown", "methods"]
---
Renders markup to HTML.

## Options

Configure rendering options.

<dl>
  <dt id="display">display</dt>
  <dd>Valid values are block and inline.</dd>
</dl>
-- content/secret/hidden.md --
---
title: "Secret"
---
Top secret display value.
-- layouts/home.html --
{{ with site.SearchClient }}{{ .RelPermalink }}{{ end }}
-- layouts/page.html --
{{ .Content }}
-- layouts/list.html --
{{ .Content }}
`
	b := hugolib.Test(t, files)

	b.AssertFileExists("public/_search/meta.json", true)
	b.AssertFileContent("public/_search/meta.json",
		`"/methods/page/renderstring/"`,
		`"display"`,
	)
	b.AssertFileContentExact("public/_search/meta.json", b.FileContent("public/_search/meta.json"))
	b.Assert(b.FileContent("public/_search/meta.json"), qt.Not(qt.Contains), "/secret/hidden/")

	b.RunPublishedSearchJS("public/_search", `
		const r = await s.search('display');
		assert.equal(r.total, 1);
		assert.equal(r.results[0].url, '/methods/page/renderstring/#display');
		assert.deepEqual(r.results[0].hierarchy, ['Methods', 'Page', 'RenderString', 'Options', 'display']);
		assert.match(r.results[0].snippet, /block and inline/);

		const f = await s.filters();
		assert.equal(f.tags.markdown, 1);
		const rf = await s.search('display', { filters: { tags: ['markdown'] } });
		assert.equal(rf.total, 1);
		const rNone = await s.search('display', { filters: { tags: ['nonexistent'] } });
		assert.equal(rNone.total, 0);
	`)
}

func TestSearchDimensionsAndSecurity(t *testing.T) {
	t.Parallel()

	files := `
-- hugo.toml --
baseURL = "https://example.com/"
defaultContentLanguage = "en"
defaultContentRole = "guest"
[search]
enable = true
[languages.en]
weight = 1
[languages.de]
weight = 2
[roles.guest]
weight = 1
[roles.topsecret]
weight = 2
-- content/public.en.md --
---
title: "Public EN"
sites:
  matrix:
    roles: ["guest", "topsecret"]
---
Public english content.
-- content/public.de.md --
---
title: "Öffentlich DE"
sites:
  matrix:
    roles: ["guest", "topsecret"]
---
Deutscher öffentlicher Inhalt.
-- content/classified.en.md --
---
title: "Classified"
sites:
  matrix:
    roles: ["topsecret"]
---
Nuclear launch codes.
-- layouts/home.html --
{{ with site.SearchClient }}CLIENT:{{ .RelPermalink }}{{ end }}
-- layouts/page.html --
{{ .Content }}
-- layouts/list.html --
{{ .Title }}
`
	b := hugolib.Test(t, files)

	// Guest EN at root, Guest DE under /de, Topsecret EN under /topsecret, Topsecret DE under /topsecret/de.
	b.AssertFileContent("public/index.html", "CLIENT:/_search/client.js")
	b.AssertFileContent("public/de/index.html", "CLIENT:/de/_search/client.js")
	b.AssertFileContent("public/topsecret/index.html", "CLIENT:/topsecret/_search/client.js")
	b.AssertFileContent("public/topsecret/de/index.html", "CLIENT:/topsecret/de/_search/client.js")

	// Check each dimension's client JS has its own stemmer and base path.
	b.AssertFileContent("public/_search/client.js", `const ANALYZER_ID = "english:snowball-3.1.0:v2"`, `const DEFAULT_BASE = "/_search/"`)
	b.AssertFileContent("public/de/_search/client.js", `const ANALYZER_ID = "german:snowball-3.1.0:v2"`, `const DEFAULT_BASE = "/de/_search/"`)
	b.AssertFileContent("public/topsecret/_search/client.js", `const DEFAULT_BASE = "/topsecret/_search/"`)

	// Security: classified content MUST appear only under /topsecret/_search/, never under /_search/.
	b.AssertFileContent("public/topsecret/_search/meta.json", "classified", "nuclear")
	b.Assert(b.FileContent("public/_search/meta.json"), qt.Not(qt.Contains), "classified")
	b.Assert(b.FileContent("public/_search/meta.json"), qt.Not(qt.Contains), "nuclear")
	b.AssertFileContent("public/de/_search/meta.json", `"analyzer":"german:snowball-3.1.0:v2"`)
}

func TestSearchMultihost(t *testing.T) {
	t.Parallel()

	files := `
-- hugo.toml --
defaultContentLanguage = "en"
[search]
enable = true
[languages.en]
baseURL = "https://example.com/docs"
weight = 1
[languages.fr]
baseURL = "https://example.fr"
weight = 2
-- content/p1.en.md --
---
title: "English Doc"
---
English body.
-- content/p1.fr.md --
---
title: "Document Français"
---
Texte français.
-- layouts/home.html --
{{ with site.SearchClient }}CLIENT:{{ .RelPermalink }}{{ end }}
-- layouts/page.html --
{{ .Content }}
-- layouts/list.html --
{{ .Title }}
`
	b := hugolib.Test(t, files)

	b.AssertFileContent("public/en/index.html", "CLIENT:/docs/_search/client.js")
	b.AssertFileContent("public/fr/index.html", "CLIENT:/_search/client.js")
	b.AssertFileContent("public/en/_search/client.js", `const DEFAULT_BASE = "/docs/_search/"`)
	b.AssertFileContent("public/fr/_search/client.js", `const DEFAULT_BASE = "/_search/"`, `const ANALYZER_ID = "french:snowball-3.1.0:v2"`)
	b.AssertFileContent("public/en/_search/meta.json", `"/docs/p1/"`)
	b.AssertFileContent("public/fr/_search/meta.json", `"/p1/"`)
}

func TestSearchRebuild(t *testing.T) {
	t.Parallel()

	files := `
-- hugo.toml --
baseURL = "https://example.com/"
[markup.goldmark.renderer]
unsafe = true
[search]
enable = true
-- content/p1.md --
---
title: "Alpha"
---
Original zebra word.
-- content/p2.md --
---
title: "Beta"
---
Second page flamingo.
-- content/p3.md --
---
title: "Gamma"
---
Third page penguin.
-- layouts/home.html --
{{ with site.SearchClient }}{{ $c := . | fingerprint }}CLIENT:{{ $c.RelPermalink }}{{ end }}
-- layouts/page.html --
{{ .Content }}
-- layouts/list.html --
{{ .Title }}
`
	b := hugolib.TestRunning(t, files)

	clientBefore := b.FileContent("public/index.html")
	b.AssertFileContent("public/_search/meta.json", "zebra", "flamingo", "penguin")
	b.Assert(b.SiteHelper("", "", "").SearchLastIndexedCount(), qt.Equals, 4) // home + p1 + p2 + p3

	// Edit p1 and verify only p1 is incrementally re-indexed while client.js fingerprint is unchanged.
	b.EditFileReplaceAll("content/p1.md", "zebra", "giraffe").Build()

	b.Assert(b.SiteHelper("", "", "").SearchLastIndexedCount(), qt.Equals, 1)
	b.Assert(b.FileContent("public/index.html"), qt.Equals, clientBefore)
	metaAfterEdit := b.FileContent("public/_search/meta.json")
	b.Assert(metaAfterEdit, qt.Contains, "giraff")
	b.Assert(metaAfterEdit, qt.Not(qt.Contains), "zebra")
	b.Assert(metaAfterEdit, qt.Contains, "flamingo")
	b.Assert(metaAfterEdit, qt.Contains, "penguin")

	// Layout-only edit should skip re-indexing completely.
	b.EditFileReplaceAll("layouts/page.html", "{{ .Content }}", "<main>{{ .Content }}</main>").Build()
	b.Assert(b.SiteHelper("", "", "").SearchLastIndexedCount(), qt.Equals, 0)

	// Remove p2 and verify it disappears from meta.json while untouched pages stay indexed.
	b.RemoveFiles("content/p2.md").Build()
	b.Assert(b.SiteHelper("", "", "").SearchLastIndexedCount() < 3, qt.IsTrue)
	metaAfterDelete := b.FileContent("public/_search/meta.json")
	b.Assert(metaAfterDelete, qt.Not(qt.Contains), "flamingo")
	b.Assert(metaAfterDelete, qt.Contains, "giraff")
	b.Assert(metaAfterDelete, qt.Contains, "penguin")
}

func TestSearchRebuildFastRenderMode(t *testing.T) {
	t.Parallel()

	files := `
-- hugo.toml --
baseURL = "https://example.com/"
defaultContentLanguage = "en"
[languages.en]
contentDir = "content/en"
weight = 1
[languages.fr]
contentDir = "content/fr"
weight = 2
[search]
enable = true
-- content/en/p1.md --
---
title: "Alpha"
---
Unique zebra content.
-- content/en/p2.md --
---
title: "Beta"
---
Unique flamingo content.
-- content/fr/p1.md --
---
title: "Un"
---
Contenu licorne unique.
-- layouts/home.html --
Home: {{ .Title }}
-- layouts/page.html --
{{ .Content }}
-- layouts/list.html --
List: {{ .Title }}
`
	b := hugolib.TestRunning(t, files, func(cfg *hugolib.IntegrationTestConfig) {
		cfg.FastRenderMode = true
	})

	// Initial build indexes all pages eagerly and leaves dirty=false.
	b.Assert(b.H.HasDirtySearchIndex("/_search/manifest.json"), qt.IsFalse)
	b.Assert(b.H.HasDirtySearchIndex("/fr/_search/manifest.json"), qt.IsFalse)
	b.AssertFileContent("public/_search/meta.json", "zebra", "flamingo")
	b.AssertFileContent("public/fr/_search/meta.json", "licorn")

	// Content edit in fast render mode defers search indexing until requested.
	b.EditFileReplaceAll("content/en/p1.md", "zebra", "giraffe")
	b.EditFileReplaceAll("content/fr/p1.md", "licorne", "dauphin").Build()

	b.Assert(b.H.HasDirtySearchIndex("/_search/manifest.json"), qt.IsTrue)
	b.Assert(b.H.HasDirtySearchIndex("/fr/_search/manifest.json"), qt.IsTrue)
	b.Assert(b.H.HasDirtySearchIndex("/index.json"), qt.IsFalse)
	// Index on disk still has pre-edit terms until flushed.
	b.AssertFileContent("public/_search/meta.json", "zebra")
	b.AssertFileContent("public/fr/_search/meta.json", "licorn")

	// Normal navigation partial re-render does not flush search index.
	b.Assert(b.H.Build(hugolib.BuildCfg{PartialReRender: true}), qt.IsNil)
	b.Assert(b.H.HasDirtySearchIndex("/_search/manifest.json"), qt.IsTrue)

	// Lazy search flush shifts each site to its HTML output format and indexes dirty pages.
	b.Assert(b.H.Build(hugolib.BuildCfg{PartialReRender: true, IndexSearch: true}), qt.IsNil)
	b.Assert(b.H.HasDirtySearchIndex("/_search/manifest.json"), qt.IsFalse)
	b.Assert(b.H.HasDirtySearchIndex("/fr/_search/manifest.json"), qt.IsFalse)
	b.Assert(b.SiteHelper("en", "", "").SearchLastIndexedCount(), qt.Equals, 1)
	b.Assert(b.SiteHelper("fr", "", "").SearchLastIndexedCount(), qt.Equals, 1)

	enMeta := b.FileContent("public/_search/meta.json")
	b.Assert(enMeta, qt.Contains, "giraff")
	b.Assert(enMeta, qt.Not(qt.Contains), "zebra")
	b.Assert(enMeta, qt.Contains, "flamingo")

	frMeta := b.FileContent("public/fr/_search/meta.json")
	b.Assert(frMeta, qt.Contains, "dauphin")
	b.Assert(frMeta, qt.Not(qt.Contains), "licorn")
}

func TestSearchConfigMergeShallow(t *testing.T) {
	t.Parallel()

	files := `
-- hugo.toml --
baseURL = "https://example.com/"
theme = "mytheme"
[search]
enable = true
-- themes/mytheme/hugo.toml --
[search]
fragments = true
facets = ["tags"]
-- content/p1.md --
---
title: "Page One"
tags: ["go"]
---
## SubSection

Details here.
-- layouts/home.html --
{{ .Title }}
-- layouts/page.html --
{{ .Content }}
-- layouts/list.html --
{{ .Title }}
`
	b := hugolib.Test(t, files)

	// Theme's fragments=true and facets=["tags"] should be merged with project's enable=true.
	b.AssertFileContent("public/_search/meta.json", `"subsection"`, `"facets":{"tags":{"go":[0]}}`)
}

func TestSearchHashFilesByEnvironment(t *testing.T) {
	t.Parallel()

	files := `
-- hugo.toml --
baseURL = "https://example.com/"
[search]
enable = true
chunkSize = 100
-- content/p1.md --
---
title: "Alpha"
---
Apple apricot avocado banana blueberry cherry date elderberry fig grape honeydew.
-- content/p2.md --
---
title: "Beta"
---
Kiwi lemon mango nectarine orange papaya quince raspberry strawberry tangerine watermelon.
-- layouts/home.html --
{{ .Title }}
-- layouts/page.html --
{{ .Content }}
-- layouts/list.html --
{{ .Title }}
`

	// Development server uses sequential chunk names (c_0.json).
	bDev := hugolib.TestRunning(t, files, func(cfg *hugolib.IntegrationTestConfig) {
		cfg.Environ = []string{"HUGO_ENVIRONMENT=development"}
	})
	bDev.AssertFileContent("public/_search/meta.json", `"c_0.json"`)

	// Production server (e.g. hugo server -e production) uses content-hashed chunk names.
	bProd := hugolib.TestRunning(t, files, func(cfg *hugolib.IntegrationTestConfig) {
		cfg.Environ = []string{"HUGO_ENVIRONMENT=production"}
	})
	prodMeta := bProd.FileContent("public/_search/meta.json")
	bProd.Assert(prodMeta, qt.Not(qt.Contains), `"c_0.json"`)
	bProd.Assert(prodMeta, qt.Contains, `"c_`)
}

func TestSearchSummaryUnescapesHTML(t *testing.T) {
	t.Parallel()

	files := `
-- hugo.toml --
baseURL = "https://example.com/"
[search]
enable = true
fragments = true
-- content/with-desc.md --
---
title: "With Desc"
description: "Executes the given template."
---
## Examples

` + "```go-html-template\n{{ template \"foo\" (dict \"answer\" 42) }}\n```" + `
-- content/no-desc.md --
---
title: "No Desc"
---
## Examples

` + "```go-html-template\n{{ template \"bar\" (dict \"answer\" 42) }}\n```" + `
-- layouts/home.html --
{{ .Title }}
-- layouts/page.html --
{{ .Content }}
-- layouts/list.html --
{{ .Title }}
`
	b := hugolib.Test(t, files)

	meta := b.FileContent("public/_search/meta.json")
	b.Assert(meta, qt.Contains, `"Executes the given template."`)
	b.Assert(meta, qt.Not(qt.Contains), `&#34;`)
	b.Assert(meta, qt.Contains, `\"bar\"`)
}

// See issue 15739.
func TestSearchFieldWeights(t *testing.T) {
	t.Parallel()

	cases := []struct {
		name       string
		fields     string
		wantSchema string
	}{
		{"sub_one_no_title", "content = 0.4\nsummary = 0.8", `"fields":["content","summary"],"weights":[1,2]`},
		{"above_one_no_title", "content = 4\nsummary = 8", `"fields":["content","summary"],"weights":[1,2]`},
		{"sub_one_with_title", "title = 1\ncontent = 0.4\nsummary = 0.8", `"fields":["title","content","summary"],"weights":[2.5,1,2]`},
		{"above_one_with_title", "title = 1\ncontent = 4\nsummary = 8", `"fields":["title","content","summary"],"weights":[0.25,1,2]`},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()

			files := fmt.Sprintf(`
-- hugo.toml --
baseURL = "https://example.com/"
[search]
enable = true
[search.fields]
%s
-- content/a.md --
---
title: "A"
summary: "Lorem ipsum dolor."
---
Lorem zephyr dolor.
-- content/b.md --
---
title: "B"
summary: "Lorem zephyr dolor."
---
Lorem ipsum dolor.
-- layouts/home.html --
{{ with site.SearchClient }}{{ .RelPermalink }}{{ end }}
-- layouts/page.html --
{{ .Content }}
-- layouts/list.html --
{{ .Title }}
`, tc.fields)
			b := hugolib.Test(t, files)

			b.AssertFileContent("public/_search/meta.json", tc.wantSchema)

			b.RunPublishedSearchJS("public/_search", `
				const r = await s.search('zephyr');
				assert.equal(r.total, 2);
				assert.equal(r.results[0].url, '/b/');
				assert.ok(r.results[0].score > r.results[1].score);
			`)
		})
	}

	t.Run("sub_content_weights", func(t *testing.T) {
		t.Parallel()

		files := `
-- hugo.toml --
baseURL = "https://example.com/"
[search]
enable = true
[search.fields]
content = 1
summary = 0.8
description = 0.4
-- content/a.md --
---
title: "A"
summary: "Lorem ipsum dolor."
description: "Lorem zephyr dolor."
---
Lorem ipsum dolor.
-- content/b.md --
---
title: "B"
summary: "Lorem zephyr dolor."
description: "Lorem ipsum dolor."
---
Lorem ipsum dolor.
-- content/c.md --
---
title: "C"
summary: "Lorem ipsum dolor."
description: "Lorem ipsum dolor."
---
Lorem zephyr dolor.
-- layouts/home.html --
{{ with site.SearchClient }}{{ .RelPermalink }}{{ end }}
-- layouts/page.html --
{{ .Content }}
-- layouts/list.html --
{{ .Title }}
`
		b := hugolib.Test(t, files)

		b.AssertFileContent("public/_search/meta.json", `"fields":["content","description","summary"],"weights":[1,0.4,0.8]`)

		b.RunPublishedSearchJS("public/_search", `
			const r = await s.search('zephyr');
			assert.equal(r.total, 3);
			assert.deepEqual(r.results.map((x) => x.url), ['/c/', '/b/', '/a/']);
			assert.ok(r.results[0].score > r.results[1].score);
			assert.ok(r.results[1].score > r.results[2].score);
		`)
	})

	t.Run("headings_disabled_folds_into_content", func(t *testing.T) {
		t.Parallel()

		files := `
-- hugo.toml --
baseURL = "https://example.com/"
[search]
enable = true
[search.fields]
headings = 0
content = 1
summary = 2
-- content/a.md --
---
title: "A"
summary: "Lorem ipsum dolor."
---
## Zephyr

Lorem ipsum.
-- content/b.md --
---
title: "B"
summary: "Lorem zephyr dolor."
---
Lorem ipsum dolor.
-- layouts/home.html --
{{ with site.SearchClient }}{{ .RelPermalink }}{{ end }}
-- layouts/page.html --
{{ .Content }}
-- layouts/list.html --
{{ .Title }}
`
		b := hugolib.Test(t, files)

		b.AssertFileContent("public/_search/meta.json", `"fields":["content","summary"],"weights":[1,2]`)

		b.RunPublishedSearchJS("public/_search", `
			const r = await s.search('zephyr');
			assert.equal(r.total, 2);
			assert.equal(r.results[0].url, '/b/');
			assert.equal(r.results[1].url, '/a/');
			assert.ok(r.results[0].score > r.results[1].score);
		`)
	})

	t.Run("repeated_term_sub_one_without_content", func(t *testing.T) {
		t.Parallel()

		files := `
-- hugo.toml --
baseURL = "https://example.com/"
[search]
enable = true
[search.fields]
description = 0.2
summary = 0.8
-- content/a.md --
---
title: "A"
description: "zephyr zephyr"
summary: "Lorem ipsum."
---
-- content/b.md --
---
title: "B"
description: "Lorem ipsum."
summary: "zephyr lorem"
---
-- layouts/home.html --
{{ with site.SearchClient }}{{ .RelPermalink }}{{ end }}
-- layouts/page.html --
{{ .Content }}
-- layouts/list.html --
{{ .Title }}
`
		b := hugolib.Test(t, files)

		b.AssertFileContent("public/_search/meta.json", `"fields":["description","summary"],"weights":[1,4]`)

		b.RunPublishedSearchJS("public/_search", `
			const r = await s.search('zephyr');
			assert.equal(r.total, 2);
			assert.equal(r.results[0].url, '/b/');
			assert.ok(r.results[0].score > r.results[1].score);
		`)
	})
}

func TestSearchGroupByPage(t *testing.T) {
	t.Parallel()

	files := `
-- hugo.toml --
baseURL = "https://example.com/"
[search]
enable = true
fragments = true
facets = ["tags"]
-- content/long.md --
---
title: "Long Guide"
tags: ["docs"]
---
Intro mentioning zephyr.

## First
Section one with zephyr.

## Second
Section two with zephyr.

## Third
Section three with zephyr.

## Fourth
Section four with zephyr.
-- content/short1.md --
---
title: "Short One"
tags: ["docs"]
---
A single mention of zephyr.
-- content/short2.md --
---
title: "Short Two"
tags: ["docs"]
---
Another mention of zephyr.
-- layouts/home.html --
{{ with site.SearchClient }}{{ .RelPermalink }}{{ end }}
-- layouts/page.html --
{{ .Content }}
-- layouts/list.html --
{{ .Title }}
`
	b := hugolib.Test(t, files)

	b.RunPublishedSearchJS("public/_search", `
		// Ungrouped: 5 records from /long/ + 1 from /short1/ + 1 from /short2/ = 7.
		const plain = await s.search('zephyr');
		assert.equal(plain.total, 7);
		assert.equal(plain.results.length, 7);

		// Grouped: total, limit, and offset count distinct pages, not records.
		const all = await s.search('zephyr', { groupByPage: true, limit: 10 });
		assert.equal(all.total, 3);
		assert.equal(all.results.length, 3);
		const longGroup = all.results.find((g) => g.url === '/long/');
		assert.equal(longGroup.hits.length, 5);

		// Pagination across batches returns each page once with all its hits.
		const p1 = await s.search('zephyr', { groupByPage: true, limit: 2, offset: 0 });
		const p2 = await s.search('zephyr', { groupByPage: true, limit: 2, offset: 2 });
		const p3 = await s.search('zephyr', { groupByPage: true, limit: 2, offset: 3 });
		assert.equal(p1.total, 3);
		assert.equal(p1.results.length, 2);
		assert.equal(p2.total, 3);
		assert.equal(p2.results.length, 1);
		assert.equal(p3.total, 3);
		assert.equal(p3.results.length, 0);
		assert.deepEqual(
			[...p1.results, ...p2.results].map((g) => g.url),
			all.results.map((g) => g.url),
		);
		assert.equal(
			[...p1.results, ...p2.results].find((g) => g.url === '/long/').hits.length,
			5,
		);

		// Filter-only browse also counts and paginates by page.
		const f1 = await s.search('', { filters: { tags: ['docs'] }, groupByPage: true, limit: 2, offset: 0 });
		const f2 = await s.search('', { filters: { tags: ['docs'] }, groupByPage: true, limit: 2, offset: 2 });
		assert.equal(f1.total, 3);
		assert.equal(f1.results.length, 2);
		assert.equal(f2.total, 3);
		assert.equal(f2.results.length, 1);
		assert.equal(new Set([...f1.results, ...f2.results].map((g) => g.url)).size, 3);
	`)
}

func TestSearchPartialStemPrefix(t *testing.T) {
	t.Parallel()

	files := `
-- hugo.toml --
baseURL = "https://example.com/"
[search]
enable = true
chunkSize = 64
-- content/revenue.md --
---
title: "Revenue Collection"
---
Guide to revenue collection, site configuration, and organization structure.
Also mentions hand, foot, and dog.
-- layouts/home.html --
{{ with site.SearchClient }}{{ .RelPermalink }}{{ end }}
-- layouts/page.html --
{{ .Content }}
-- layouts/list.html --
{{ .Title }}
`
	b := hugolib.Test(t, files)

	b.RunPublishedSearchJS("public/_search", `
		// Every prefix while typing a stemmed word should keep returning results.
		for (const word of ['collection', 'configuration', 'organization']) {
			for (let len = 3; len <= word.length; len++) {
				const q = word.slice(0, len);
				const r = await s.search(q);
				assert.equal(r.total, 1, 'expected match for prefix ' + q);
				assert.equal(r.results[0].url, '/revenue/');
			}
		}

		const r1 = await s.search('revenue collectio');
		assert.equal(r1.total, 1);
		assert.equal(r1.results[0].url, '/revenue/');

		// Short unrelated compound words should not falsely match shorter stems.
		for (const bad of ['handbag', 'football', 'dogsled']) {
			const r = await s.search(bad);
			assert.equal(r.total, 0, 'unexpected match for ' + bad);
		}
	`)
}

// See issue 15871.
func TestSearchNativeLetters(t *testing.T) {
	t.Parallel()

	files := `
-- hugo.toml --
baseURL = "https://example.com/"
defaultContentLanguage = "nb"
[languages.nb]
[search]
enable = true
-- content/p1.md --
---
title: "Tur på fjellet"
---
-- content/p2.md --
---
title: "Pagination page"
---
-- content/p3.md --
---
title: "Kafé"
---
-- layouts/all.html --
{{ with site.SearchClient }}{{ .RelPermalink }}{{ end }}
`
	b := hugolib.Test(t, files)

	b.RunPublishedSearchJS("public/_search", `
		const urls = async (q) => (await s.search(q)).results.map((r) => r.url);
		assert.deepEqual(await urls('på'), ['/p1/']);
		assert.deepEqual(await urls('å'), []);
		assert.deepEqual(await urls('kafe'), ['/p3/']);
		assert.deepEqual(await urls('kafé'), ['/p3/']);
	`)
}

func TestSearchSoftHyphenAndZeroWidthJoiner(t *testing.T) {
	t.Parallel()

	files := `
-- hugo.toml --
baseURL = "https://example.com/"
[markup.goldmark.renderer]
unsafe = true
[search]
enable = true
-- content/p1.md --
---
title: "P1"
---
Donau&shy;dampf&shy;schiff.
-- content/p2.md --
---
title: "P2"
---
क्&zwj;ष.
-- layouts/all.html --
{{ .Content }}{{ with site.SearchClient }}{{ .RelPermalink }}{{ end }}
`
	b := hugolib.Test(t, files)

	b.RunPublishedSearchJS("public/_search", `
		const urls = async (q) => (await s.search(q)).results.map((r) => r.url);
		assert.deepEqual(await urls('donaudampfschiff'), ['/p1/']);
		assert.deepEqual(await urls('donau\u00addampfschiff'), ['/p1/']);
		assert.deepEqual(await urls('क्ष'), ['/p2/']);
		assert.deepEqual(await urls('क्\u200dष'), ['/p2/']);
	`)
}

// See issue 15852.
func TestSearchNonDecimalNumbers(t *testing.T) {
	t.Parallel()

	files := `
-- hugo.toml --
baseURL = "https://example.com/"
[search]
enable = true
-- content/p1.md --
---
title: "Villa à Lutry · 6½ chambres, 280 m²"
---
-- content/p2.md --
---
title: "Villa à Pully · 4 chambres"
---
-- layouts/all.html --
{{ with site.SearchClient }}{{ .RelPermalink }}{{ end }}
`
	b := hugolib.Test(t, files)

	b.RunPublishedSearchJS("public/_search", `
		for (const q of ['280', 'm²', '280 m²', '6½', '6']) {
			const r = await s.search(q);
			assert.deepEqual(r.results.map((r) => r.url), ['/p1/'], q);
		}
	`)
}

func TestSearchUnaccentedQuery(t *testing.T) {
	t.Parallel()

	files := `
-- hugo.toml --
baseURL = "https://example.com/"
defaultContentLanguage = "pt"
[languages.pt]
[search]
enable = true
-- content/p1.md --
---
title: "Educação pública"
---
-- content/p2.md --
---
title: "Educacao publica"
---
-- layouts/all.html --
{{ with site.SearchClient }}{{ .RelPermalink }}{{ end }}
`
	b := hugolib.Test(t, files)

	b.RunPublishedSearchJS("public/_search", `
		for (const q of ['educação', 'educacao', 'Educação pública', 'educacao publica', '"educação pública"', '"educacao publica"']) {
			const r = await s.search(q);
			assert.deepEqual(r.results.map((r) => r.url).sort(), ['/p1/', '/p2/'], q);
		}
		const meta = await s.init();
		assert.deepEqual(meta.tlen, [2, 2]);
	`)
}

func TestSearchSingleCJKCharacter(t *testing.T) {
	t.Parallel()

	files := `
-- hugo.toml --
baseURL = "https://example.com/"
defaultContentLanguage = "ja"
[languages.ja]
[search]
enable = true
-- content/p1.md --
---
title: "黒猫 Hugo"
---
-- content/p2.md --
---
title: "猫が好き"
---
-- content/p3.md --
---
title: "우리집"
---
-- content/p4.md --
---
title: "Zola 黒猫"
---
-- layouts/all.html --
{{ with site.SearchClient }}{{ .RelPermalink }}{{ end }}
`
	b := hugolib.Test(t, files)

	b.RunPublishedSearchJS("public/_search", `
		const urls = async (q) => (await s.search(q)).results.map((r) => r.url).sort();
		assert.deepEqual(await urls('猫'), ['/p1/', '/p2/', '/p4/']);
		assert.deepEqual(await urls('黒猫'), ['/p1/', '/p4/']);
		assert.deepEqual(await urls('집'), ['/p3/']);
		// The extra token must not break up phrases or count towards the length.
		assert.deepEqual(await urls('"黒猫 hugo"'), ['/p1/']);
		assert.deepEqual(await urls('"猫 hugo"'), ['/p1/']);
		assert.deepEqual(await urls('"zola 黒猫"'), ['/p4/']);
		assert.deepEqual(await urls('"zola 黒"'), ['/p4/']);
		assert.deepEqual(await urls('"zola 猫"'), []);
		assert.deepEqual(await urls('"黒 hugo"'), []);
		const meta = await s.init();
		const p1 = meta.pages.findIndex((p) => p[0] === '/p1/');
		assert.equal(meta.tlen[p1], 2);
	`)
}

func TestSearchFragmentSnippets(t *testing.T) {
	t.Parallel()

	files := `
-- hugo.toml --
baseURL = "https://example.com/"
[search]
enable = true
fragments = true
-- content/with-desc.md --
---
title: "With Desc"
description: "Explicit page description."
---
Intro paragraph with alpha.

## Options

Fragment body with beta.
-- content/no-desc.md --
---
title: "No Desc"
---
Intro paragraph with gamma.

## Details

Fragment body with delta.
-- layouts/home.html --
{{ with site.SearchClient }}{{ .RelPermalink }}{{ end }}
-- layouts/page.html --
{{ .Content }}
-- layouts/list.html --
{{ .Title }}
`
	b := hugolib.Test(t, files)

	b.RunPublishedSearchJS("public/_search", `
		// Page match prefers explicit description over intro body.
		const rPage = await s.search('alpha');
		assert.equal(rPage.total, 1);
		assert.equal(rPage.results[0].url, '/with-desc/');
		assert.equal(rPage.results[0].snippet, 'Explicit page description.');

		// Fragment match prefers the heading's own body over description.
		const rFrag = await s.search('beta');
		assert.equal(rFrag.total, 1);
		assert.equal(rFrag.results[0].url, '/with-desc/#options');
		assert.equal(rFrag.results[0].snippet, 'Fragment body with beta.');

		// Without description, page match uses intro body and fragment uses heading body.
		const rNoDescPage = await s.search('gamma');
		assert.equal(rNoDescPage.total, 1);
		assert.equal(rNoDescPage.results[0].url, '/no-desc/');
		assert.equal(rNoDescPage.results[0].snippet, 'Intro paragraph with gamma.');

		const rNoDescFrag = await s.search('delta');
		assert.equal(rNoDescFrag.total, 1);
		assert.equal(rNoDescFrag.results[0].url, '/no-desc/#details');
		assert.equal(rNoDescFrag.results[0].snippet, 'Fragment body with delta.');
	`)
}

// See issue 15749.
func TestSearchFragmentAncestorInheritance(t *testing.T) {
	t.Parallel()

	files := `
-- hugo.toml --
baseURL = "https://example.com/"
[markup.goldmark.renderer]
unsafe = true
[search]
enable = true
fragments = true
[[search.includes]]
kind = "page"
-- content/posts/emacs-proxy.md --
---
title: "Emacs Proxy"
---
Overview of network configuration.

## Socks Proxy

Configure socks tunnel settings.

## System Proxy

Read operating system environment variables.

## URL Proxy Services

Configure per-scheme routing rules.
-- content/methods/renderstring.md --
---
title: "RenderString"
---
Renders markup to HTML.

## Options

Configure rendering.

### Rendering

Engine settings.

#### Modes

Available output modes.

<dl>
  <dt id="display">display</dt>
  <dd>Valid values are block and inline.</dd>
</dl>
-- layouts/home.html --
{{ with site.SearchClient }}{{ .RelPermalink }}{{ end }}
-- layouts/page.html --
{{ .Content }}
-- layouts/list.html --
{{ .Title }}
`
	b := hugolib.Test(t, files)

	b.RunPublishedSearchJS("public/_search", `
		// Page-title-only query matches only the page record, not its unrelated sections.
		const rEmacs = await s.search('emacs');
		assert.equal(rEmacs.total, 1);
		assert.equal(rEmacs.results[0].url, '/posts/emacs-proxy/');

		const rEmacsGrouped = await s.search('emacs', { groupByPage: true });
		assert.equal(rEmacsGrouped.total, 1);
		assert.equal(rEmacsGrouped.results[0].hits.length, 1);
		assert.equal(rEmacsGrouped.results[0].hits[0].url, '/posts/emacs-proxy/');

		// Multi-term query combining page title + fragment still matches the fragment directly.
		const rEmacsSocks = await s.search('emacs socks');
		assert.equal(rEmacsSocks.total, 1);
		assert.equal(rEmacsSocks.results[0].url, '/posts/emacs-proxy/#socks-proxy');

		// Sibling sections do not inherit terms from each other.
		const rSiblings = await s.search('socks system');
		assert.equal(rSiblings.total, 0);

		// Quoted phrase does not falsely span across page title and fragment heading.
		const rPhrase = await s.search('"emacs socks"');
		assert.equal(rPhrase.total, 0);

		// Enclosing heading query does not leak into child fragments.
		const rOptions = await s.search('options');
		assert.equal(rOptions.total, 1);
		assert.equal(rOptions.results[0].url, '/methods/renderstring/#options');

		// Deep multi-level ancestor inheritance (depth 4 -> depth 3 -> depth 1 -> depth 0).
		const rDeep1 = await s.search('renderstring display');
		assert.equal(rDeep1.total, 1);
		assert.equal(rDeep1.results[0].url, '/methods/renderstring/#display');

		const rDeep2 = await s.search('renderstring options display');
		assert.equal(rDeep2.total, 1);
		assert.equal(rDeep2.results[0].url, '/methods/renderstring/#display');

		const rDeep3 = await s.search('renderstring modes display');
		assert.equal(rDeep3.total, 1);
		assert.equal(rDeep3.results[0].url, '/methods/renderstring/#display');
	`)
}

// See issue 15746.
func TestSearchMeta(t *testing.T) {
	t.Parallel()

	files := `
-- hugo.toml --
baseURL = "https://example.com/"
[search]
enable = true
fragments = true
[outputs]
home = ["html", "rss"]
page = ["html", "rss"]
-- content/themes/theme-a.md --
---
title: "Theme Alpha"
params:
  thumb: "/img/alpha.webp"
  stars: 42
---
Great portfolio theme with zephyr.

## Features

Responsive layout with zephyr.
-- content/blog/post-a.md --
---
title: "Blog Post"
params:
  author: "Alice"
---
Blog post with zephyr.
-- content/plain.md --
---
title: "Plain Page"
---
No custom metadata here, just zephyr.
-- layouts/home.html --
{{ with site.SearchClient }}{{ .RelPermalink }}{{ end }}
-- layouts/page.html --
{{ .Content }}
-- layouts/page.xml --
RSS
-- layouts/list.html --
{{ .Title }}
-- layouts/list.xml --
RSS_LIST
-- layouts/_build/search-meta.html --
{{- with .Params.author -}}
  {{- return (dict "author" .) -}}
{{- end -}}
-- layouts/themes/_build/search-meta.html --
{{- with .Params.thumb -}}
  {{- return (dict "thumb" . "stars" $.Params.stars) -}}
{{- end -}}
`
	b := hugolib.Test(t, files)

	// Metadata is stored once per page, not duplicated per fragment.
	metaJSON := b.FileContent("public/_search/meta.json")
	b.Assert(strings.Count(metaJSON, `"/img/alpha.webp"`), qt.Equals, 1)

	b.RunPublishedSearchJS("public/_search", `
		const r = await s.search('zephyr');
		assert.equal(r.total, 4);
		assert.equal(r.facets, undefined);

		const themePage = r.results.find((x) => x.url === '/themes/theme-a/');
		const themeFrag = r.results.find((x) => x.url === '/themes/theme-a/#features');
		const blogPage = r.results.find((x) => x.url === '/blog/post-a/');
		const plain = r.results.find((x) => x.url === '/plain/');

		assert.deepEqual(themePage.meta, { stars: 42, thumb: '/img/alpha.webp' });
		assert.deepEqual(themeFrag.meta, { stars: 42, thumb: '/img/alpha.webp' });
		assert.deepEqual(blogPage.meta, { author: 'Alice' });
		assert.equal(plain.meta, undefined);

		const grouped = await s.search('zephyr', { groupByPage: true });
		assert.equal(grouped.total, 3);
		const themeGroup = grouped.results.find((g) => g.url === '/themes/theme-a/');
		const plainGroup = grouped.results.find((g) => g.url === '/plain/');
		assert.deepEqual(themeGroup.meta, { stars: 42, thumb: '/img/alpha.webp' });
		assert.equal(plainGroup.meta, undefined);
	`)
}

// See issue 15746.
func TestSearchMetaInvalidReturnError(t *testing.T) {
	t.Parallel()

	var sb strings.Builder
	sb.WriteString(`-- hugo.toml --
baseURL = "https://example.com/"
[search]
enable = true
-- layouts/home.html --
Home
-- layouts/page.html --
{{ .Content }}
-- layouts/list.html --
List
-- layouts/_build/search-meta.html --
{{ return "not-a-map" }}
`)
	// Include enough pages to exceed worker concurrency so a failing hook cannot deadlock.
	for i := range 40 {
		fmt.Fprintf(&sb, "-- content/p%02d.md --\n---\ntitle: \"Page %02d\"\n---\nHello.\n", i, i)
	}
	b, err := hugolib.TestE(t, sb.String())
	b.Assert(err, qt.Not(qt.IsNil))
	b.Assert(err.Error(), qt.Contains, "search-meta build hook must return a map")
}

// See issue 15746.
func TestSearchMetaRebuild(t *testing.T) {
	t.Parallel()

	files := `
-- hugo.toml --
baseURL = "https://example.com/"
[search]
enable = true
-- content/p1.md --
---
title: "One"
---
Unique zephyr content.
-- layouts/home.html --
{{ with site.SearchClient }}{{ .RelPermalink }}{{ end }}
-- layouts/page.html --
<article>{{ .Content }}</article>
-- layouts/list.html --
{{ .Title }}
-- layouts/_partials/meta-ver.html --
{{ return "v1" }}
-- layouts/_build/search-meta.page.html --
{{ return (dict "ver" (partial "meta-ver.html" .)) }}
`
	b := hugolib.TestRunning(t, files)

	b.AssertFileContent("public/_search/meta.json", `"ver":"v1"`)

	// Unrelated layout edit does not re-index search.
	b.EditFileReplaceAll("layouts/page.html", "<article>", "<main>").Build()
	b.Assert(b.SiteHelper("", "", "").SearchLastIndexedCount(), qt.Equals, 0)
	b.AssertFileContent("public/_search/meta.json", `"ver":"v1"`)

	// Editing a partial used by search-meta triggers re-indexing and updates meta.json.
	b.EditFileReplaceAll("layouts/_partials/meta-ver.html", `"v1"`, `"v2"`).Build()
	b.Assert(b.SiteHelper("", "", "").SearchLastIndexedCount(), qt.Equals, 1)
	b.AssertFileContent("public/_search/meta.json", `"ver":"v2"`)

	// Editing search-meta directly triggers re-indexing and updates meta.json.
	b.EditFileReplaceAll("layouts/_build/search-meta.page.html", `"ver"`, `"version"`).Build()
	b.Assert(b.SiteHelper("", "", "").SearchLastIndexedCount(), qt.Equals, 1)
	b.AssertFileContent("public/_search/meta.json", `"version":"v2"`)

	// Clearing search-meta removes meta from the search index.
	b.EditFiles("layouts/_build/search-meta.page.html", "").Build()
	b.Assert(b.SiteHelper("", "", "").SearchLastIndexedCount(), qt.Equals, 1)
	b.Assert(b.FileContent("public/_search/meta.json"), qt.Not(qt.Contains), `"meta"`)

	// Adding a more specific search-meta hook (Kind + OutputFormat) while running populates meta.
	b.AddFiles("layouts/_build/search-meta.page.html.html", `{{ return (dict "ver" "v3") }}`).Build()
	b.AssertFileContent("public/_search/meta.json", `"ver":"v3"`)
}

// See issue 15746.
func TestSearchMetaRebuildFastRenderMode(t *testing.T) {
	t.Parallel()

	files := `
-- hugo.toml --
baseURL = "https://example.com/"
[search]
enable = true
-- content/p1.md --
---
title: "One"
params:
  badge: "featured"
---
Unique zebra content.
-- layouts/home.html --
{{ with site.SearchClient }}{{ .RelPermalink }}{{ end }}
-- layouts/page.html --
{{ .Content }}
-- layouts/list.html --
{{ .Title }}
-- layouts/_build/search-meta.page.html --
{{ return (dict "badge" .Params.badge "size" 384) }}
`
	b := hugolib.TestRunning(t, files, func(cfg *hugolib.IntegrationTestConfig) {
		cfg.FastRenderMode = true
	})

	b.AssertFileContent("public/_search/meta.json", `"badge":"featured"`, `"size":384`)

	// Editing search-meta in FastRenderMode marks deferred search changes for livereload
	// and updates meta on lazy search flush without visiting p1.
	b.EditFileReplaceAll("layouts/_build/search-meta.page.html", "384", "512").Build()
	b.Assert(b.H.HasDirtySearchIndex("/_search/meta.json"), qt.IsTrue)
	b.Assert(b.H.HasDeferredSearchChanges(), qt.IsTrue)
	b.Assert(b.H.HasDeferredSearchChanges(), qt.IsFalse)
	b.Assert(b.H.Build(hugolib.BuildCfg{PartialReRender: true, IndexSearch: true}), qt.IsNil)
	b.AssertFileContent("public/_search/meta.json", `"badge":"featured"`, `"size":512`)

	// Unrelated layout edit does not report deferred search changes.
	b.EditFileReplaceAll("layouts/page.html", "{{ .Content }}", "<main>{{ .Content }}</main>").Build()
	b.Assert(b.H.HasDeferredSearchChanges(), qt.IsFalse)

	// Editing content + front matter without visiting p1 updates both content and meta on lazy flush.
	b.EditFileReplaceAll("content/p1.md", "featured", "new").EditFileReplaceAll("content/p1.md", "zebra", "giraffe").Build()
	b.Assert(b.H.Build(hugolib.BuildCfg{PartialReRender: true, IndexSearch: true}), qt.IsNil)
	b.AssertFileContent("public/_search/meta.json", "giraff", `"badge":"new"`, `"size":512`)
}

// See issue 15746.
func TestSearchMetaBuckets(t *testing.T) {
	t.Parallel()

	var sb strings.Builder
	sb.WriteString(`-- hugo.toml --
baseURL = "https://example.com/"
[search]
enable = true
-- layouts/home.html --
{{ with site.SearchClient }}{{ .RelPermalink }}{{ end }}
-- layouts/page.html --
{{ .Content }}
-- layouts/list.html --
{{ .Title }}
-- layouts/_build/search-meta.page.html --
{{ return (dict "id" .Title "pad" .Params.pad) }}
`)
	pad := strings.Repeat("x", 600)
	for i := range 35 {
		fmt.Fprintf(&sb, "-- content/p%02d.md --\n---\ntitle: \"Page %02d\"\npad: %q\n---\nUnique token%02d here.\n", i, i, pad, i)
	}

	b := hugolib.Test(t, sb.String())

	// Total metadata > 16 KiB forces external meta buckets (m_*.json).
	b.AssertFileContent("public/_search/meta.json", `"metaBuckets":[`, `"metaBucketSize":250`)

	b.RunPublishedSearchJS("public/_search", `
		const r = await s.search('token17');
		assert.equal(r.total, 1);
		assert.equal(r.results[0].url, '/p17/');
		assert.equal(r.results[0].meta.id, 'Page 17');
		assert.equal(r.results[0].meta.pad.length, 600);
	`)
}

func TestSearchFacetFiltersAndList(t *testing.T) {
	t.Parallel()

	files := `
-- hugo.toml --
baseURL = "https://example.com/"
[search]
enable = true
fragments = true
facets = ["tags", "tier"]
[[search.includes]]
kind = "page"
-- content/t1.md --
---
title: "Theme One"
tags: ["blog", "dark"]
tier: "pro"
---
Common zephyr body.

## Setup

Zephyr setup instructions.
-- content/t2.md --
---
title: "Theme Two"
tags: ["blog", "light"]
tier: "free"
---
Common zephyr body.
-- content/t3.md --
---
title: "Theme Three"
tags: ["portfolio", "dark"]
tier: "free"
---
Common zephyr body.
-- content/t4.md --
---
title: "Theme Four"
tags: ["portfolio", "minimal"]
tier: "pro"
---
Common zephyr body.
-- content/t5.md --
---
title: "Plain Theme"
---
Common zephyr body with no facets.
-- layouts/home.html --
{{ with site.SearchClient }}{{ .RelPermalink }}{{ end }}
-- layouts/page.html --
{{ .Content }}
-- layouts/list.html --
{{ .Title }}
-- layouts/_build/search-meta.page.html --
{{ return (dict "name" .Title) }}
`
	b := hugolib.Test(t, files)

	b.RunPublishedSearchJS("public/_search", `
		const urls = (res) => res.results.map((r) => r.url).sort();

		// Empty search without filters still returns empty (with empty facets map).
		const empty = await s.search('');
		assert.equal(empty.total, 0);
		assert.deepEqual(empty.results, []);
		assert.deepEqual(empty.facets, {});

		// list() without query returns all records (6 records: t1 + t1#setup + t2..t5).
		// res.facets deduplicates fragments (t1 counted once, not twice) and covers all matches even when paginated.
		const allRecs = await s.list({ limit: 1 });
		assert.equal(allRecs.total, 6);
		assert.equal(allRecs.results.length, 1);
		assert.deepEqual(allRecs.facets, {
			tags: { blog: 2, dark: 2, light: 1, minimal: 1, portfolio: 2 },
			tier: { free: 2, pro: 2 },
		});
		const allRecsFull = await s.list();
		assert.equal(allRecsFull.results.length, 6);
		const emptyFilterList = await s.list({ filters: { tags: [] } });
		assert.equal(emptyFilterList.total, 6);

		// list() with groupByPage and pagination.
		const p1 = await s.list({ groupByPage: true, limit: 2, offset: 0 });
		const p2 = await s.list({ groupByPage: true, limit: 2, offset: 2 });
		assert.equal(p1.total, 5);
		assert.equal(p1.results.length, 2);
		assert.equal(p2.results.length, 2);
		assert.deepEqual(p1.facets, allRecs.facets);
		assert.equal(p1.results[0].url, '/t1/');
		assert.deepEqual(p1.results[0].facets, { tags: ['blog', 'dark'], tier: ['pro'] });
		assert.deepEqual(p1.results[0].meta, { name: 'Theme One' });
		assert.equal(p1.results[0].hits.length, 2);
		assert.deepEqual(p1.results[0].hits[0].facets, { tags: ['blog', 'dark'], tier: ['pro'] });
		assert.deepEqual(p1.results[0].hits[1].facets, { tags: ['blog', 'dark'], tier: ['pro'] });

		// Mutating returned facets must not corrupt cached reverse index.
		p1.results[0].facets.tags.push('mutated');
		const recheck = await s.list({ filters: { tags: [['blog'], ['dark']] }, groupByPage: true });
		assert.deepEqual(recheck.results[0].facets.tags, ['blog', 'dark']);
		assert.deepEqual(recheck.facets, { tags: { blog: 1, dark: 1 }, tier: { pro: 1 } });

		// Page with no facets omits result.facets.
		const plain = allRecsFull.results.find((r) => r.url === '/t5/');
		assert.equal(plain.facets, undefined);

		// 1D array: OR within facet.
		const orRes = await s.list({ filters: { tags: ['dark', 'minimal'] }, groupByPage: true });
		assert.deepEqual(urls(orRes), ['/t1/', '/t3/', '/t4/']);
		assert.deepEqual(orRes.facets, {
			tags: { blog: 1, dark: 2, minimal: 1, portfolio: 2 },
			tier: { free: 1, pro: 2 },
		});

		// 2D array: AND across single-item groups.
		const andRes = await s.list({ filters: { tags: [['blog'], ['dark']] }, groupByPage: true });
		assert.deepEqual(urls(andRes), ['/t1/']);

		// 2D array: (blog OR portfolio) AND (dark OR minimal).
		const cnfRes = await s.list({ filters: { tags: [['blog', 'portfolio'], ['dark', 'minimal']] }, groupByPage: true });
		assert.deepEqual(urls(cnfRes), ['/t1/', '/t3/', '/t4/']);

		// 2D array with mixed string element: (blog OR portfolio) AND dark.
		const mixedRes = await s.list({ filters: { tags: [['blog', 'portfolio'], 'dark'] }, groupByPage: true });
		assert.deepEqual(urls(mixedRes), ['/t1/', '/t3/']);

		// 2D array combined with second facet key and search query.
		const comboRes = await s.search('zephyr', {
			filters: { tags: [['blog', 'portfolio'], 'dark'], tier: 'free' },
			groupByPage: true,
		});
		assert.deepEqual(urls(comboRes), ['/t3/']);
		assert.deepEqual(comboRes.results[0].facets, { tags: ['dark', 'portfolio'], tier: ['free'] });
		assert.deepEqual(comboRes.facets, { tags: { dark: 1, portfolio: 1 }, tier: { free: 1 } });

		// Non-matching AND and empty inner group both return empty.
		const noMatch = await s.list({ filters: { tags: [['blog'], ['minimal']] } });
		assert.equal(noMatch.total, 0);
		assert.deepEqual(noMatch.facets, {});
		const emptyInner = await s.list({ filters: { tags: [['blog'], []] } });
		assert.equal(emptyInner.total, 0);
		assert.deepEqual(emptyInner.facets, {});
	`)
}

func TestSearchFacetPrototypeKeys(t *testing.T) {
	t.Parallel()

	files := `
-- hugo.toml --
baseURL = "https://example.com/"
[search]
enable = true
facets = ["constructor", "__proto__", "tags"]
[[search.includes]]
kind = "page"
-- content/p1.md --
---
title: "One"
params:
  constructor: ["alpha"]
  __proto__: ["beta"]
  tags: ["constructor", "__proto__"]
---
Unique zephyr one.
-- content/p2.md --
---
title: "Two"
params:
  tags: ["constructor"]
---
Unique zephyr two.
-- layouts/home.html --
{{ with site.SearchClient }}{{ .RelPermalink }}{{ end }}
-- layouts/page.html --
{{ .Content }}
-- layouts/list.html --
{{ .Title }}
`
	b := hugolib.Test(t, files)

	b.RunPublishedSearchJS("public/_search", `
		const f = await s.filters();
		assert.equal(Object.hasOwn(f, 'constructor'), true);
		assert.equal(Object.hasOwn(f, '__proto__'), true);
		assert.equal(f.constructor.alpha, 1);
		assert.equal(f['__proto__'].beta, 1);
		assert.equal(f.tags.constructor, 2);
		assert.equal(Object.hasOwn(f.tags, '__proto__'), true);
		assert.equal(f.tags['__proto__'], 1);

		const r = await s.list();
		assert.equal(r.total, 2);
		assert.equal(r.facets.tags.constructor, 2);
		assert.equal(Object.hasOwn(r.facets.tags, '__proto__'), true);
		assert.equal(r.facets.tags['__proto__'], 1);
		assert.equal(Object.hasOwn(r.facets, 'constructor'), true);
		assert.equal(r.facets.constructor.alpha, 1);
		assert.equal(Object.hasOwn(r.facets, '__proto__'), true);
		assert.equal(r.facets['__proto__'].beta, 1);

		const p1 = r.results.find((x) => x.url === '/p1/');
		assert.equal(Object.hasOwn(p1.facets, 'constructor'), true);
		assert.deepEqual(p1.facets.constructor, ['alpha']);
		assert.equal(Object.hasOwn(p1.facets, '__proto__'), true);
		assert.deepEqual(p1.facets['__proto__'], ['beta']);
		assert.deepEqual(p1.facets.tags, ['__proto__', 'constructor']);

		// Filtering on inherited Object.prototype names must not match nonexistent keys.
		const filtered = await s.list({ filters: { tags: [['constructor'], ['__proto__']] } });
		assert.equal(filtered.total, 1);
		assert.equal(filtered.results[0].url, '/p1/');

		const missing = await s.list({ filters: { tags: ['toString'] } });
		assert.equal(missing.total, 0);
	`)
}

// See issue 15783.
func TestSearchParamsPrefix(t *testing.T) {
	t.Parallel()

	files := `
-- hugo.toml --
baseURL = "https://example.com/"
[search]
enable = true
facets = ["topics", "params.color", "nested.size", "params.nested.shape"]
[[search.includes]]
kind = "page"
[search.fields]
title = 1
topics = 1
params.color = 1
" nested.size " = 1
params.nested.shape = 1
"params.keywords" = 1
"params.mood" = 1
-- content/a.md --
---
title: A
keywords: [fm]
mood: calm
params:
  topics: [zebra]
  color: red
  keywords: [yak]
  nested:
    size: large
    shape: round
---
-- content/b.md --
---
title: B
keywords: [yak]
---
-- layouts/home.html --
{{ with site.SearchClient }}{{ .RelPermalink }}{{ end }}
-- layouts/page.html --
{{ .Content }}
-- layouts/list.html --
{{ .Title }}
`
	b := hugolib.Test(t, files)

	b.AssertFileContent("public/_search/meta.json",
		`"fields":["title","nested.size","params.color","params.keywords","params.mood","params.nested.shape","topics"]`,
		`"nested.size":{"large":[0]}`,
		`"params.color":{"red":[0]}`,
		`"params.nested.shape":{"round":[0]}`,
		`"topics":{"zebra":[0]}`,
	)

	b.RunPublishedSearchJS("public/_search", `
		for (const q of ['zebra', 'red', 'large', 'round', 'calm']) {
			const r = await s.search(q);
			assert.deepEqual(r.results.map((x) => x.url), ['/a/'], q);
		}
		// params.keywords must not match the reserved keywords front matter field.
		const r = await s.search('yak');
		assert.deepEqual(r.results.map((x) => x.url), ['/a/']);
	`)
}

// See issue 15811.
func TestSearchCustomFieldsDeterministicOrder(t *testing.T) {
	t.Parallel()

	for _, fragments := range []bool{false, true} {
		t.Run(fmt.Sprintf("fragments=%t", fragments), func(t *testing.T) {
			t.Parallel()

			files := fmt.Sprintf(`
-- hugo.toml --
baseURL = "https://example.com/"
[search]
enable = true
fragments = %t
[[search.includes]]
kind = "page"
[search.fields]
region = 1
author = 1
department = 1
category = 1
-- content/_content.gotmpl --
{{ range 20 }}
  {{ $params := dict "region" "north" "author" "bob" "department" "tech" "category" "book" }}
  {{ $.AddPage (dict "path" (printf "p%%d" .) "title" "P" "params" $params) }}
{{ end }}
-- layouts/home.html --
{{ with site.SearchClient }}{{ .RelPermalink }}{{ end }}
-- layouts/page.html --
{{ .Content }}
`, fragments)
			b := hugolib.Test(t, files)

			// Each posting is recordDelta, fieldMask, tf, position.
			postings := func(mask, pos int) string {
				return fmt.Sprintf("[0,%d,1,%d", mask, pos) + strings.Repeat(fmt.Sprintf(",1,%d,1,%d", mask, pos), 19) + "]"
			}
			b.AssertFileContent("public/_search/meta.json",
				`"fields":["author","category","department","region"]`,
				`"w":["bob","book","north","tech"]`,
				`"p":[`+postings(1, 0)+","+postings(2, 2)+","+postings(8, 6)+","+postings(4, 4)+"]",
			)
		})
	}
}

// See issue 15783.
func TestSearchInvalidParamNames(t *testing.T) {
	t.Parallel()

	for _, tc := range []struct {
		name   string
		config string
		want   string
	}{
		{"facet_empty", `facets = ["tags", " "]`, `.*invalid search.facets\[1\]: must not be empty`},
		{"facet_prefix_only", `facets = ["params."]`, `.*invalid search.facets\[0\]: "params." has an empty segment`},
		{"field_prefix_only", "[search.fields]\n\"params.\" = 1", `.*invalid search.fields key: "params." has an empty segment`},
		{"field_empty_segment", "[search.fields]\n\"params..topics\" = 1", `.*invalid search.fields key: "params..topics" has an empty segment`},
	} {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()
			files := `
-- hugo.toml --
[search]
enable = true
` + tc.config
			_, err := hugolib.TestE(t, files)
			qt.Assert(t, err, qt.ErrorMatches, tc.want)
		})
	}
}

// See issue 15812.
// See issue 15830.
func TestSearchQuotedPhraseFieldBoundaries(t *testing.T) {
	t.Parallel()

	for _, fragments := range []bool{false, true} {
		t.Run(fmt.Sprintf("fragments=%t", fragments), func(t *testing.T) {
			t.Parallel()

			files := fmt.Sprintf(`
-- hugo.toml --
baseURL = "https://example.com/"
[markup.goldmark.parser]
autoHeadingID = false
[search]
enable = true
fragments = %t
[[search.includes]]
kind = "page"
[search.fields]
title = 5
description = 2
keywords = 2
headings = 2
content = 1
colors = 1
sizes = 1
-- content/p1.md --
---
title: "Hello Hugo"
description: "World summary"
keywords: ["alpha one", "beta"]
params:
  colors: ["dark red", "green"]
  sizes: ["large"]
---
## First Overview

## Second Chapter

Delta content.
-- layouts/home.html --
{{ with site.SearchClient }}{{ .RelPermalink }}{{ end }}
-- layouts/page.html --
{{ .Content }}
`, fragments)
			b := hugolib.Test(t, files)

			b.RunPublishedSearchJS("public/_search", `
				for (const q of ['hello hugo', 'world summary', 'alpha one', 'dark red', 'first overview', 'second chapter', 'delta content']) {
					assert.equal((await s.search('"' + q + '"')).total, 1, q);
				}
				for (const q of ['hugo world', 'summary alpha', 'one beta', 'beta dark', 'red green', 'green large', 'large first', 'overview second', 'chapter delta']) {
					assert.equal((await s.search('"' + q + '"')).total, 0, q);
					assert.equal((await s.search(q)).total, 1, q);
				}
			`)
		})
	}
}

func TestSearchFragmentQuotedPhrases(t *testing.T) {
	t.Parallel()

	files := `
-- hugo.toml --
baseURL = "https://example.com/"
[search]
enable = true
fragments = true
[[search.includes]]
kind = "page"
-- content/p1.md --
---
title: "Static Site Generator"
---
Intro paragraph.

## Getting Started {#getting-started}

Setup overview.

### Installation {#install}

Run brew install hugo.

#### Details {#install-details}

Static binary notes.

### Reverse Order {#uninstall}

Run install then brew.

### Non Adjacent {#non-adjacent}

Install site tools for static builds with tarball.

## Site Options {#site-options}

Configure site preferences.

## Other Section {#other}

Run brew update.
-- content/p2.md --
---
title: "Static Generator Site"
---
Intro paragraph.

## Installation {#install}

Run brew install hugo.
-- layouts/home.html --
{{ with site.SearchClient }}{{ .RelPermalink }}{{ end }}
-- layouts/page.html --
{{ .Content }}
-- layouts/list.html --
{{ .Title }}
`
	b := hugolib.Test(t, files)

	b.RunPublishedSearchJS("public/_search", `
		// Quoted phrase in page title combined with section term matches the section.
		// p2 has "Static" and "Site" non-adjacently in its title, so it must not match.
		const rTitleTerm = await s.search('"Static Site" brew');
		assert.deepEqual(
			rTitleTerm.results.map((r) => r.url).sort(),
			['/p1/#install', '/p1/#other', '/p1/#uninstall'],
		);

		// Quoted phrase alone matches only the page record, not child fragments that merely
		// contain one word of the phrase (#site-options, #install-details) or both words non-adjacently (#non-adjacent).
		const rPhraseOnly = await s.search('"Static Site"');
		assert.equal(rPhraseOnly.total, 1);
		assert.equal(rPhraseOnly.results[0].url, '/p1/');

		// Multiple phrases both living in the ancestor also do not leak into child fragments.
		const rBothAncestorPhrases = await s.search('"Static Site" "intro paragraph"');
		assert.equal(rBothAncestorPhrases.total, 1);
		assert.equal(rBothAncestorPhrases.results[0].url, '/p1/');

		// Fragment containing the phrase tokens non-adjacently still inherits the phrase from its ancestor
		// when another standalone term matches directly.
		const rNonAdj = await s.search('"Static Site" tarball');
		assert.equal(rNonAdj.total, 1);
		assert.equal(rNonAdj.results[0].url, '/p1/#non-adjacent');

		// Quoted phrase in parent heading + nested section term does not leak into sibling #other.
		const rParentHeading = await s.search('"Getting Started" brew');
		assert.deepEqual(
			rParentHeading.results.map((r) => r.url).sort(),
			['/p1/#install', '/p1/#uninstall'],
		);

		// Multiple quoted phrases across page title and parent heading + section term.
		const rMultiAncestor = await s.search('"Static Site" "Getting Started" tarball');
		assert.equal(rMultiAncestor.total, 1);
		assert.equal(rMultiAncestor.results[0].url, '/p1/#non-adjacent');

		// Quoted phrase in ancestor + quoted phrase in fragment.
		const rTwoPhrases = await s.search('"Static Site" "brew install"');
		assert.equal(rTwoPhrases.total, 1);
		assert.equal(rTwoPhrases.results[0].url, '/p1/#install');

		// Overlapping phrases across ancestor and fragment share a token ("site").
		const rOverlapPhrases = await s.search('"Static Site" "Site Options"');
		assert.equal(rOverlapPhrases.total, 1);
		assert.equal(rOverlapPhrases.results[0].url, '/p1/#site-options');

		// Quoted phrase in ancestor + explicit standalone term sharing a phrase token.
		const rSharedStandalone = await s.search('"Static Site" site');
		assert.equal(rSharedStandalone.results[0].url, '/p1/');
		assert.deepEqual(
			rSharedStandalone.results.map((r) => r.url).sort(),
			['/p1/', '/p1/#non-adjacent', '/p1/#site-options'],
		);

		// Single-word quoted term behaves like a standalone term.
		const rSingleQuoted = await s.search('"Static" tarball');
		assert.equal(rSingleQuoted.total, 1);
		assert.equal(rSingleQuoted.results[0].url, '/p1/#non-adjacent');

		// Phrase spanning across ancestor and child record must not match.
		const rSpan1 = await s.search('"Static Getting" brew');
		assert.equal(rSpan1.total, 0);
		const rSpan2 = await s.search('"Getting Installation"');
		assert.equal(rSpan2.total, 0);
	`)
}

// See issue 15893.
func TestSearchExcludeSelectors(t *testing.T) {
	t.Parallel()

	filesTemplate := `
-- hugo.toml --
baseURL = "https://example.com/"
[markup.goldmark.parser.attribute]
block = true
[search]
enable = true
FRAGMENTS
SELECTORS
-- content/p1.md --
---
title: "P1"
---
Intro.

| Foo |
|-----|
| tablecell |
{data-hugo-search-exclude=true}

## Section {#section}

Outro.

§§§go
gocode
§§§

§§§
plaincode
§§§
-- layouts/home.html --
{{ .Title }}
-- layouts/page.html --
{{ .Content }}
-- layouts/list.html --
{{ .Title }}
`

	for _, fragments := range []string{"", "fragments = true"} {
		for _, test := range []struct {
			selectors string
			excluded  []string
		}{
			{``, []string{"tablecell"}},
			{`excludeSelectors = []`, nil},
			{`excludeSelectors = ["pre"]`, []string{"gocode", "plaincode"}},
			{`excludeSelectors = ["[data-hugo-search-exclude]", ".highlight"]`, []string{"tablecell", "gocode"}},
		} {
			files := strings.NewReplacer("FRAGMENTS", fragments, "SELECTORS", test.selectors).Replace(filesTemplate)
			b := hugolib.Test(t, files)

			b.AssertFileContent("public/p1/index.html", "tablecell", "gocode", "plaincode")
			// This includes the snippets.
			meta := b.FileContent("public/_search/meta.json")
			for _, w := range []string{"Intro", "Outro", "tablecell", "gocode", "plaincode"} {
				b.Assert(strings.Contains(meta, w), qt.Equals, !slices.Contains(test.excluded, w), qt.Commentf("%s: %s: %s", fragments, test.selectors, w))
			}
		}
	}

	files := strings.NewReplacer("FRAGMENTS", "", "SELECTORS", `excludeSelectors = ["div > pre"]`).Replace(filesTemplate)
	_, err := hugolib.TestE(t, files)
	qt.Assert(t, err, qt.ErrorMatches, `.*invalid search\.excludeSelectors\[0\]: unsupported selector "div > pre".*`)
}

// See issue 15931.
func TestSearchSkippedElementsInSummary(t *testing.T) {
	t.Parallel()

	filesTemplate := `
-- hugo.toml --
baseURL = "https://example.org/"
[markup.goldmark.renderer]
unsafe = true
[search]
enable = true
SEARCH
-- content/automatic.md --
---
title: P1
---
ELEMENTS
-- content/manual.md --
---
title: P2
---
ELEMENTS

<!--more-->

More.
-- content/frontmatter.md --
---
title: P3
summary: 'ELEMENTS'
---
-- content/description.md --
---
title: P4
description: Mydescription.
---
ELEMENTS
-- content/heading.md --
---
title: P5
---
## Heading

ELEMENTS
-- layouts/all.html --
{{ .Content }}|{{ .Summary }}
`
	const elements = `Ordinary <svg><title>wsvg</title></svg> <noscript>wnoscript</noscript> <template>wtemplate</template> text.`

	for _, config := range []string{"", "excludeSelectors = []", "fragments = true"} {
		files := strings.NewReplacer("SEARCH", config, "ELEMENTS", elements).Replace(filesTemplate)
		b := hugolib.Test(t, files)

		b.AssertFileContent("public/automatic/index.html", "wsvg", "wnoscript", "wtemplate")
		b.AssertFileContent("public/_search/meta.json", "Ordinary text.", "Mydescription.", "! wsvg", "! wnoscript", "! wtemplate")
	}
}

// See issue 15887.
func TestSearchBuildList(t *testing.T) {
	t.Parallel()

	filesTemplate := `
-- hugo.toml --
baseURL = "https://example.com/"
[search]
enable = true
INCLUDES
-- content/always.md --
---
title: "Always"
---
zebra
-- content/local.md --
---
title: "Local"
build:
  list: local
---
flamingo
-- content/never.md --
---
title: "Never"
build:
  list: never
---
penguin
-- content/s1/_index.md --
---
title: "S1"
cascade:
  build:
    list: never
---
-- content/s1/cascaded.md --
---
title: "Cascaded"
---
giraffe
-- layouts/all.html --
{{ .Title }}|{{ .Content }}
`

	for _, includes := range []string{"", "[[search.includes]]\nkind = 'page'"} {
		b := hugolib.TestRunning(t, strings.ReplaceAll(filesTemplate, "INCLUDES", includes))

		b.AssertFileContent("public/local/index.html", "flamingo")
		b.AssertFileContent("public/never/index.html", "penguin")
		b.AssertFileContent("public/s1/cascaded/index.html", "giraffe")
		b.AssertFileContent("public/_search/meta.json", "zebra", "! flamingo", "! penguin", "! giraff")

		b.EditFileReplaceAll("content/never.md", "list: never", "list: always").Build()
		b.AssertFileContent("public/_search/meta.json", "zebra", "penguin", "! flamingo")

		b.EditFileReplaceAll("content/never.md", "list: always", "list: never").Build()
		b.AssertFileContent("public/_search/meta.json", "zebra", "! penguin", "! flamingo")
	}
}

func TestSearchBuildRenderAndOutputs(t *testing.T) {
	t.Parallel()

	files := `
-- hugo.toml --
baseURL = "https://example.com/"
[search]
enable = true
-- content/always.md --
---
title: "Always"
---
zebra
-- content/render-never.md --
---
title: "Render Never"
build:
  render: never
---
walrus
-- content/render-link.md --
---
title: "Render Link"
build:
  render: link
---
koala
-- content/rss-only.md --
---
title: "RSS Only"
outputs: ["rss"]
---
otter
-- layouts/all.html --
{{ .Title }}|{{ .Content }}
-- layouts/all.xml --
{{ .Title }}|{{ .Content }}
`

	b := hugolib.TestRunning(t, files)

	b.AssertFileExists("public/always/index.html", true)
	b.AssertFileExists("public/render-never/index.html", false)
	b.AssertFileExists("public/render-link/index.html", false)
	b.AssertFileExists("public/rss-only/index.html", false)
	b.AssertFileExists("public/rss-only/index.xml", true)
	b.AssertFileContent("public/_search/meta.json", "zebra", "! walrus", "! koala", "! otter")

	b.EditFileReplaceAll("content/render-link.md", "render: link", "render: always").Build()
	b.AssertFileContent("public/_search/meta.json", "zebra", "koala", "! walrus", "! otter")

	b.EditFileReplaceAll("content/render-link.md", "render: always", "render: link").Build()
	b.AssertFileContent("public/_search/meta.json", "zebra", "! koala", "! walrus", "! otter")

	b.EditFileReplaceAll("content/rss-only.md", `outputs: ["rss"]`, `outputs: ["html", "rss"]`).Build()
	b.AssertFileContent("public/_search/meta.json", "zebra", "otter", "! koala", "! walrus")

	b.EditFileReplaceAll("content/rss-only.md", `outputs: ["html", "rss"]`, `outputs: ["rss"]`).Build()
	b.AssertFileContent("public/_search/meta.json", "zebra", "! otter", "! koala", "! walrus")
}

// See issue 15892.
func TestSearchTypeAheadMatchesTypedWord(t *testing.T) {
	t.Parallel()

	files := `
-- hugo.toml --
baseURL = "https://example.com/"
defaultContentLanguage = "de"
disableKinds = ["home", "section", "taxonomy", "term"]
[languages.de]
[search]
enable = true
-- content/stele.md --
---
title: "Stele"
---
-- content/stelenfeld.md --
---
title: "Stelenfeld"
---
-- content/stella.md --
---
title: "Stella"
---
-- content/stellung.md --
---
title: "Stellung"
---
-- content/grossbritannien.md --
---
title: "Großbritannien"
---
-- layouts/all.html --
{{ .Title }}{{ with site.SearchClient }}{{ .RelPermalink }}{{ end }}
`
	b := hugolib.Test(t, files)

	b.RunPublishedSearchJS("public/_search", `
		for (const [q, expected] of [
			['Stel', ['Stele', 'Stelenfeld', 'Stella', 'Stellung']],
			['Stele', ['Stele', 'Stelenfeld']],
			['Stelen', ['Stele', 'Stelenfeld']],
			['Stell', ['Stella', 'Stellung']],
			['Stele Stel', ['Stele', 'Stelenfeld', 'Stella', 'Stellung']],
			['"Stele"', ['Stele', 'Stelenfeld']],
			// The stemmer replaces ß with ss.
			['Groß', ['Großbritannien']],
			['Gross', ['Großbritannien']],
		]) {
			const { results } = await s.search(q);
			assert.deepEqual(results.map((r) => r.title).sort(), expected, q);
		}
	`)
}

func TestSearchWordFormsWithDifferentStems(t *testing.T) {
	t.Parallel()

	files := `
-- hugo.toml --
baseURL = "https://example.com/"
disableKinds = ["home", "section", "taxonomy", "term"]
[search]
enable = true
-- content/p1.md --
---
title: "Minify"
---
-- layouts/all.html --
{{ .Title }}{{ with site.SearchClient }}{{ .RelPermalink }}{{ end }}
`
	b := hugolib.Test(t, files)

	b.RunPublishedSearchJS("public/_search", `
		for (const q of ['minify', 'minified', 'minification']) {
			assert.equal((await s.search(q)).total, 1, q);
		}
	`)
}
