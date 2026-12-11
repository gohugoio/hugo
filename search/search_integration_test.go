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
{{ with .SearchOptions }}HAS_OPTS{{ else }}NO_OPTS{{ end }}|{{ .Content }}
`
	b := hugolib.Test(t, files)
	b.AssertFileContent("public/index.html", "DISABLED")
	b.AssertFileContent("public/p1/index.html", "NO_OPTS")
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
		`"analyzer":"english:snowball-3.1.0:v1"`,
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
	b.AssertFileContent("public/_search/client.js", `const ANALYZER_ID = "english:snowball-3.1.0:v1"`, `const DEFAULT_BASE = "/_search/"`)
	b.AssertFileContent("public/de/_search/client.js", `const ANALYZER_ID = "german:snowball-3.1.0:v1"`, `const DEFAULT_BASE = "/de/_search/"`)
	b.AssertFileContent("public/topsecret/_search/client.js", `const DEFAULT_BASE = "/topsecret/_search/"`)

	// Security: classified content MUST appear only under /topsecret/_search/, never under /_search/.
	b.AssertFileContent("public/topsecret/_search/meta.json", "classified", "nuclear")
	b.Assert(b.FileContent("public/_search/meta.json"), qt.Not(qt.Contains), "classified")
	b.Assert(b.FileContent("public/_search/meta.json"), qt.Not(qt.Contains), "nuclear")
	b.AssertFileContent("public/de/_search/meta.json", `"analyzer":"german:snowball-3.1.0:v1"`)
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
	b.AssertFileContent("public/fr/_search/client.js", `const DEFAULT_BASE = "/_search/"`, `const ANALYZER_ID = "french:snowball-3.1.0:v1"`)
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
-- content/theme-a.md --
---
title: "Theme Alpha"
params:
  thumb: "/img/alpha.webp"
  stars: 42
---
Great portfolio theme with zephyr.

## Features

Responsive layout with zephyr.
-- content/plain.md --
---
title: "Plain Page"
---
No custom metadata here, just zephyr.
-- layouts/home.html --
{{ with site.SearchClient }}{{ .RelPermalink }}{{ end }}
-- layouts/page.html --
{{- with .Params.thumb -}}
  {{- with $.SearchOptions -}}
    {{- .SetMeta (dict "thumb" $.Params.thumb "stars" $.Params.stars) -}}
  {{- end -}}
  {{- /* Second SearchOptions call in the same build must be a no-op (OnceMore). */ -}}
  {{- with $.SearchOptions -}}
    {{- .SetMeta (dict "thumb" "WRONG") -}}
  {{- end -}}
{{- end -}}
{{ .Content }}
-- layouts/page.xml --
RSS:{{ with .SearchOptions }}HAS_SEARCH_OPTS{{ else }}NO_SEARCH_OPTS{{ end }}
-- layouts/list.html --
{{ .Title }}
-- layouts/list.xml --
RSS_LIST
`
	b := hugolib.Test(t, files)

	// Non-search output format (RSS) gets nil from SearchOptions.
	b.AssertFileContent("public/theme-a/index.xml", "RSS:NO_SEARCH_OPTS")

	// Metadata is stored once per page, not duplicated per fragment.
	metaJSON := b.FileContent("public/_search/meta.json")
	b.Assert(strings.Count(metaJSON, `"/img/alpha.webp"`), qt.Equals, 1)

	b.RunPublishedSearchJS("public/_search", `
		const r = await s.search('zephyr');
		assert.equal(r.total, 3);

		const themePage = r.results.find((x) => x.url === '/theme-a/');
		const themeFrag = r.results.find((x) => x.url === '/theme-a/#features');
		const plain = r.results.find((x) => x.url === '/plain/');

		assert.deepEqual(themePage.meta, { stars: 42, thumb: '/img/alpha.webp' });
		assert.deepEqual(themeFrag.meta, { stars: 42, thumb: '/img/alpha.webp' });
		assert.equal(plain.meta, undefined);

		const grouped = await s.search('zephyr', { groupByPage: true });
		assert.equal(grouped.total, 2);
		const themeGroup = grouped.results.find((g) => g.url === '/theme-a/');
		const plainGroup = grouped.results.find((g) => g.url === '/plain/');
		assert.deepEqual(themeGroup.meta, { stars: 42, thumb: '/img/alpha.webp' });
		assert.equal(plainGroup.meta, undefined);
	`)
}

// See issue 15746.
func TestSearchMetaInDeferError(t *testing.T) {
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
Hello.
-- layouts/home.html --
Home
-- layouts/page.html --
{{ $data := dict "page" . }}
{{ with (templates.Defer (dict "key" "k" "data" $data)) }}
  {{ with .page.SearchOptions }}{{ .SetMeta (dict "a" 1) }}{{ end }}
{{ end }}
-- layouts/list.html --
List
`
	b, err := hugolib.TestE(t, files)
	b.Assert(err, qt.Not(qt.IsNil))
	b.Assert(err.Error(), qt.Contains, "Page.SearchOptions cannot be used inside templates.Defer")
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
{{- with .SearchOptions }}{{ .SetMeta (dict "ver" "v1") }}{{ end -}}
<article>{{ .Content }}</article>
-- layouts/list.html --
{{ .Title }}
`
	b := hugolib.TestRunning(t, files)

	b.AssertFileContent("public/_search/meta.json", `"ver":"v1"`)

	// Unrelated layout edit keeps SetMeta identical and skips re-indexing.
	b.EditFileReplaceAll("layouts/page.html", "<article>", "<main>").Build()
	b.Assert(b.SiteHelper("", "", "").SearchLastIndexedCount(), qt.Equals, 0)
	b.AssertFileContent("public/_search/meta.json", `"ver":"v1"`)

	// Layout edit changing SetMeta triggers re-indexing and updates meta.json.
	b.EditFileReplaceAll("layouts/page.html", `"v1"`, `"v2"`).Build()
	b.Assert(b.SiteHelper("", "", "").SearchLastIndexedCount(), qt.Equals, 1)
	b.AssertFileContent("public/_search/meta.json", `"ver":"v2"`)

	// Layout edit removing SetMeta clears meta from the search index.
	b.EditFileReplaceAll("layouts/page.html", `{{- with .SearchOptions }}{{ .SetMeta (dict "ver" "v2") }}{{ end -}}`, "").Build()
	b.Assert(b.SiteHelper("", "", "").SearchLastIndexedCount(), qt.Equals, 1)
	b.Assert(b.FileContent("public/_search/meta.json"), qt.Not(qt.Contains), `"meta"`)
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
---
Unique zebra content.
-- layouts/home.html --
{{ with site.SearchClient }}{{ .RelPermalink }}{{ end }}
-- layouts/page.html --
{{- with .SearchOptions }}{{ .SetMeta (dict "badge" "featured") }}{{ end -}}
{{ .Content }}
-- layouts/list.html --
{{ .Title }}
`
	b := hugolib.TestRunning(t, files, func(cfg *hugolib.IntegrationTestConfig) {
		cfg.FastRenderMode = true
	})

	b.AssertFileContent("public/_search/meta.json", `"badge":"featured"`)

	// Editing content without visiting p1 in FastRenderMode preserves previous meta on lazy flush.
	b.EditFileReplaceAll("content/p1.md", "zebra", "giraffe").Build()
	b.Assert(b.H.Build(hugolib.BuildCfg{PartialReRender: true, IndexSearch: true}), qt.IsNil)
	b.AssertFileContent("public/_search/meta.json", "giraff", `"badge":"featured"`)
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
{{- with .SearchOptions }}{{ .SetMeta (dict "id" $.Title "pad" $.Params.pad) }}{{ end -}}
{{ .Content }}
-- layouts/list.html --
{{ .Title }}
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
