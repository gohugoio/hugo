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

package hugolib

import (
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"

	qt "github.com/frankban/quicktest"
	"github.com/gohugoio/hugo/common/loggers"
	"github.com/spf13/afero"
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
	b := Test(t, files)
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
	b := Test(t, files)

	b.AssertFileContent("public/index.html", "CLIENT:/_search/client.")
	b.AssertFileExists("public/_search/meta.json", true)
	b.AssertFileContent("public/_search/meta.json",
		`"v":1`,
		`"analyzer":"english:snowball-3.1.0:v1"`,
		`"/posts/webpack/"`,
		`"tailwind"`,
	)

	// Verify the published client JS can actually search the published index.
	runPublishedSearchJS(t, b, "public/_search", `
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
	b := Test(t, files)

	b.AssertFileExists("public/_search/meta.json", true)
	b.AssertFileContent("public/_search/meta.json",
		`"/methods/page/renderstring/"`,
		`"display"`,
	)
	b.AssertFileContentExact("public/_search/meta.json", b.FileContent("public/_search/meta.json"))
	b.Assert(b.FileContent("public/_search/meta.json"), qt.Not(qt.Contains), "/secret/hidden/")

	runPublishedSearchJS(t, b, "public/_search", `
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
	b := Test(t, files)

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
	b := Test(t, files)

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
	b := TestRunning(t, files)

	clientBefore := b.FileContent("public/index.html")
	b.AssertFileContent("public/_search/meta.json", "zebra", "flamingo", "penguin")
	b.Assert(b.H.Sites[0].searchState.lastIndexedCount, qt.Equals, 4) // home + p1 + p2 + p3

	// Edit p1 and verify only p1 is incrementally re-indexed while client.js fingerprint is unchanged.
	b.EditFileReplaceAll("content/p1.md", "zebra", "giraffe").Build()

	b.Assert(b.H.Sites[0].searchState.lastIndexedCount, qt.Equals, 1)
	b.Assert(b.FileContent("public/index.html"), qt.Equals, clientBefore)
	metaAfterEdit := b.FileContent("public/_search/meta.json")
	b.Assert(metaAfterEdit, qt.Contains, "giraff")
	b.Assert(metaAfterEdit, qt.Not(qt.Contains), "zebra")
	b.Assert(metaAfterEdit, qt.Contains, "flamingo")
	b.Assert(metaAfterEdit, qt.Contains, "penguin")

	// Layout-only edit should skip re-indexing completely.
	b.EditFileReplaceAll("layouts/page.html", "{{ .Content }}", "<main>{{ .Content }}</main>").Build()
	b.Assert(b.H.Sites[0].searchState.lastIndexedCount, qt.Equals, 0)

	// Remove p2 and verify it disappears from meta.json while untouched pages stay indexed.
	b.RemoveFiles("content/p2.md").Build()
	b.Assert(b.H.Sites[0].searchState.lastIndexedCount < 3, qt.IsTrue)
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
	b := TestRunning(t, files, func(cfg *IntegrationTestConfig) {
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
	b.Assert(b.H.Build(BuildCfg{PartialReRender: true}), qt.IsNil)
	b.Assert(b.H.HasDirtySearchIndex("/_search/manifest.json"), qt.IsTrue)

	// Lazy search flush shifts each site to its HTML output format and indexes dirty pages.
	b.Assert(b.H.Build(BuildCfg{PartialReRender: true, IndexSearch: true}), qt.IsNil)
	b.Assert(b.H.HasDirtySearchIndex("/_search/manifest.json"), qt.IsFalse)
	b.Assert(b.H.HasDirtySearchIndex("/fr/_search/manifest.json"), qt.IsFalse)
	b.Assert(b.H.Sites[0].searchState.lastIndexedCount, qt.Equals, 1)
	b.Assert(b.H.Sites[1].searchState.lastIndexedCount, qt.Equals, 1)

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
	b := Test(t, files)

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
	bDev := TestRunning(t, files, func(cfg *IntegrationTestConfig) {
		cfg.Environ = []string{"HUGO_ENVIRONMENT=development"}
	})
	bDev.AssertFileContent("public/_search/meta.json", `"c_0.json"`)

	// Production server (e.g. hugo server -e production) uses content-hashed chunk names.
	bProd := TestRunning(t, files, func(cfg *IntegrationTestConfig) {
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
	b := Test(t, files)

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
			b := Test(t, files)

			b.AssertFileContent("public/_search/meta.json", tc.wantSchema)

			runPublishedSearchJS(t, b, "public/_search", `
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
		b := Test(t, files)

		b.AssertFileContent("public/_search/meta.json", `"fields":["content","description","summary"],"weights":[1,0.4,0.8]`)

		runPublishedSearchJS(t, b, "public/_search", `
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
		b := Test(t, files)

		b.AssertFileContent("public/_search/meta.json", `"fields":["content","summary"],"weights":[1,2]`)

		runPublishedSearchJS(t, b, "public/_search", `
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
		b := Test(t, files)

		b.AssertFileContent("public/_search/meta.json", `"fields":["description","summary"],"weights":[1,4]`)

		runPublishedSearchJS(t, b, "public/_search", `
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
	b := Test(t, files)

	runPublishedSearchJS(t, b, "public/_search", `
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
	b := Test(t, files)

	runPublishedSearchJS(t, b, "public/_search", `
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
	b := Test(t, files)

	runPublishedSearchJS(t, b, "public/_search", `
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

// runPublishedSearchJS copies the published search directory to a temp dir and
// executes assertions against the published client.js in Node (skipped if node is absent).
func runPublishedSearchJS(t *testing.T, b *IntegrationTestBuilder, pubSearchDir, jsBody string) {
	t.Helper()
	nodeBin, err := exec.LookPath("node")
	if err != nil {
		return
	}
	tmpDir := t.TempDir()

	// Copy all files from PublishFs under pubSearchDir (stripping leading "public/").
	fsDir := pubSearchDir
	if len(fsDir) > 7 && fsDir[:7] == "public/" {
		fsDir = fsDir[7:]
	}
	entries, err := afero.ReadDir(b.H.Fs.PublishDir, fsDir)
	b.Assert(err, qt.IsNil)
	var clientFile string
	for _, e := range entries {
		if e.IsDir() {
			continue
		}
		data, err := afero.ReadFile(b.H.Fs.PublishDir, filepath.Join(fsDir, e.Name()))
		b.Assert(err, qt.IsNil)
		name := e.Name()
		if filepath.Ext(name) == ".js" {
			name = "client.mjs"
			clientFile = name
		}
		b.Assert(os.WriteFile(filepath.Join(tmpDir, name), data, 0o644), qt.IsNil)
	}
	b.Assert(clientFile, qt.Not(qt.Equals), "")

	script := `
import assert from 'node:assert/strict';
import { readFileSync } from 'node:fs';
import { join } from 'node:path';
import { createSearch } from './client.mjs';
const dir = process.argv[2];
const s = createSearch({
	fetchJSON: async (p) => JSON.parse(readFileSync(join(dir, p), 'utf8')),
});
await s.init();
` + jsBody

	runFile := filepath.Join(tmpDir, "run.mjs")
	b.Assert(os.WriteFile(runFile, []byte(script), 0o644), qt.IsNil)

	cmd := exec.Command(nodeBin, runFile, tmpDir)
	out, err := cmd.CombinedOutput()
	b.Assert(err, qt.IsNil, qt.Commentf("node output:\n%s", string(out)))
}

func BenchmarkIndexSearch(b *testing.B) {
	const numPages = 200

	topics := []string{"templates", "shortcodes", "taxonomies", "menus", "multilingual", "modules", "assets", "markdown", "pagination", "configuration"}

	buildFiles := func(fragments bool) string {
		var sb strings.Builder
		fmt.Fprintf(&sb, `-- hugo.toml --
baseURL = "https://example.org/"
disableKinds = ["rss", "sitemap", "taxonomy", "term"]
[search]
enable = true
fragments = %t
-- layouts/all.html --
{{ .Title }}
{{ .Content }}
`, fragments)
		for i := range numPages {
			sec := i % 5
			t1 := topics[i%len(topics)]
			t2 := topics[(i*3+1)%len(topics)]
			fmt.Fprintf(&sb, `-- content/section%d/page%d.md --
+++
title = "Guide to %s and %s %d"
description = "Learn how to configure %s and %s in Hugo projects."
keywords = ["%s", "%s", "hugo"]
+++

Hugo provides built-in support for %s when building static sites with %s.

## Overview

Use %s to organize content and templates across section %d and page %d.
Each page can combine front matter parameters, render hooks, and custom shortcodes.

## Examples

Configure %s in your project configuration file to control output formats,
permalinks, caching, and client-side search indexing for %s.
`, sec, i, t1, t2, i, t1, t2, t1, t2, t1, t2, t1, sec, i, t2, t1)
		}
		return sb.String()
	}

	infol := loggers.NewDefault().Info()

	for _, tc := range []struct {
		name      string
		fragments bool
	}{
		{"Page", false},
		{"Fragments", true},
	} {
		b.Run(tc.name, func(b *testing.B) {
			h := Test(b, buildFiles(tc.fragments)).H

			for b.Loop() {
				for _, s := range h.Sites {
					s.searchState = &siteSearchState{}
					if err := s.indexSearch(infol); err != nil {
						b.Fatal(err)
					}
				}
			}

			if got := h.Sites[0].searchState.lastIndexedCount; got < numPages {
				b.Fatalf("expected at least %d indexed pages, got %d", numPages, got)
			}
		})
	}
}
