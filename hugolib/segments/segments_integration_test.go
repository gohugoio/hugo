// Copyright 2025 The Hugo Authors. All rights reserved.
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

package segments_test

import (
	"strings"
	"testing"

	qt "github.com/frankban/quicktest"
	"github.com/gohugoio/hugo/hugolib"
)

func TestSegments(t *testing.T) {
	files := `
-- hugo.toml --
baseURL = "https://example.org/"
renderSegments = ["docs"]
[languages]
[languages.en]
weight = 1
[languages.no]
weight = 2
[languages.nb]
weight = 3
[segments]
[segments.docs]
[[segments.docs.includes]]
kind = "{home,taxonomy,term}"
[[segments.docs.includes]]
path = "{/docs,/docs/**}"
[[segments.docs.excludes]]
path = "/blog/**"
[[segments.docs.excludes]]
output = "rss"
[segments.docs.excludes.sites.matrix]
languages = "n*"
[[segments.docs.excludes]]
output = "json"
-- layouts/single.html --
Single: {{ .Title }}|{{ .RelPermalink }}|
-- layouts/list.html --
List: {{ .Title }}|{{ .RelPermalink }}|
-- content/docs/_index.md --
-- content/docs/section1/_index.md --
-- content/docs/section1/page1.md --
---
title: "Docs Page 1"
tags: ["tag1", "tag2"]
---
-- content/blog/_index.md --
-- content/blog/section1/page1.md --
---
title: "Blog Page 1"
tags: ["tag1", "tag2"]
---
`

	b := hugolib.Test(t, files, hugolib.TestOptInfo())
	b.Assert(b.H.Configs.Base.RootConfig.RenderSegments, qt.DeepEquals, []string{"docs"})

	b.AssertFileContent("public/docs/section1/page1/index.html", "Docs Page 1")
	b.AssertFileExists("public/blog/section1/page1/index.html", false)
	b.AssertFileExists("public/index.html", true)
	b.AssertFileExists("public/index.xml", true)
	b.AssertFileExists("public/no/index.html", true)
	b.AssertFileExists("public/no/index.xml", false)
}

// See issue 15024.
func TestSegmentsMultiple(t *testing.T) {
	filesTemplate := `
-- hugo.toml --
renderSegments = SEGMENTS
disableKinds = ["home", "taxonomy", "term", "page"]
[outputs]
section = ['html', 'json']
[segments]
[segments.excludeallkinds]
[[segments.excludeallkinds.excludes]]
kind = "**"
[segments.blog]
[[segments.blog.includes]]
path = "{/blog,/blog/**}"
[[segments.blog.excludes]]
output = 'json'
[segments.news]
[[segments.news.includes]]
path = "{/news,/news/**}"
-- layouts/all.html --
{{ .Kind }}: {{ .Title }}|{{ .RelPermalink }}|
-- layouts/all.json --
{{ .Kind }}: {{ .Title }}|{{ .RelPermalink }}|
-- content/blog/_index.md --
-- content/blog/page1.md --
---
title: "Blog Page 1"
tags: ["tag1", "tag2"]
---
-- content/news/_index.md --
-- content/news/page1.md --
---
title: "News Page 1"
tags: ["tag1", "tag2"]
---
`
	files := strings.ReplaceAll(filesTemplate, "SEGMENTS", `["excludeallkinds", "blog", "news"]`)

	b := hugolib.Test(t, files, hugolib.TestOptInfo())

	b.AssertPublishDir(`
blog/index.html
! blog/index.json
news/index.html
news/index.json
`)

	files = strings.ReplaceAll(filesTemplate, "SEGMENTS", `["excludeallkinds"]`)

	b = hugolib.Test(t, files, hugolib.TestOptInfo())

	b.AssertPublishDir(`
! json
! html
`)
}

// See issue 14939.
func TestRenderSegmentsMergesHugoStatsJSON(t *testing.T) {
	files := `
-- hugo.toml --
baseURL = "https://example.org/"
renderSegments = ["docs"]
[build.buildStats]
enable = true
[segments]
[segments.docs]
[[segments.docs.includes]]
path = "{/docs,/docs/**}"
-- hugo_stats.json --
{
  "htmlElements": {
    "tags": [
      "section"
    ],
    "classes": [
      "from-previous-build"
    ],
    "ids": [
      "previous-id"
    ]
  }
}
-- layouts/single.html --
<div id="docs-id" class="docs-class">{{ .Title }}</div>
-- layouts/list.html --
<div id="list-id" class="list-class">{{ .Title }}</div>
-- content/docs/section1/page1.md --
---
title: "Docs Page 1"
---
-- content/blog/section1/page1.md --
---
title: "Blog Page 1"
---
`

	b := hugolib.Test(t, files, hugolib.TestOptOsFs())

	b.AssertFileContent("public/docs/section1/page1/index.html", "Docs Page 1")
	b.AssertFileExists("public/blog/section1/page1/index.html", false)

	b.AssertFileContent(
		"hugo_stats.json",
		"from-previous-build",
		"previous-id",
		"section",
		"docs-class",
	)
}

// See issue 15730.
func TestSegmentsExcludesOnly(t *testing.T) {
	t.Parallel()

	files := `
-- hugo.toml --
disableKinds = ["rss", "sitemap", "taxonomy", "term"]
renderSegments = ["s1"]
[segments.s1]
[[segments.s1.excludes]]
path = "{/b,/b/**}"
-- layouts/all.html --
{{ .Title }}|
-- content/a/p1.md --
---
title: p1
---
-- content/b/p2.md --
---
title: p2
---
`

	b := hugolib.Test(t, files)

	b.AssertPublishDir(`
index.html
a/index.html
a/p1/index.html
! b/index.html
! b/p2/index.html
`)
}

// See issue 15731.
func TestSegmentsExcludeFirstOutputFormat(t *testing.T) {
	t.Parallel()

	files := `
-- hugo.toml --
disableKinds = ["rss", "sitemap", "taxonomy", "term"]
renderSegments = ["s1"]
[outputs]
home = ["html", "json"]
[segments.s1]
[[segments.s1.includes]]
kind = "**"
[[segments.s1.excludes]]
output = "html"
-- layouts/all.html --
{{ .Title }}|
-- layouts/all.json --
{{ .Title }}|
-- content/_index.md --
---
title: home
---
`

	b := hugolib.Test(t, files)

	b.AssertPublishDir(`
index.json
! index.html
`)
}

// See issue 15832.
func TestSegmentsFiltersAreORed(t *testing.T) {
	t.Parallel()

	filesTemplate := `
-- hugo.toml --
baseURL = "https://example.com/"
disableKinds = ["home", "section", "rss", "sitemap", "taxonomy", "term"]
renderSegments = ["myseg"]
[segments.myseg]
FILTERS
-- layouts/page.html --
PAGE: {{ .Title }}
-- content/docs/d1.md --
---
title: "Doc 1"
---
-- content/blog/b1.md --
---
title: "Blog 1"
---
-- content/news/n1.md --
---
title: "News 1"
---
`

	for _, test := range []struct {
		name    string
		filters string
		expect  string
	}{
		{
			"includes, multiple conditions",
			`
[[segments.myseg.includes]]
kind = ["page"]
path = ["/docs/**"]
[[segments.myseg.includes]]
path = ["/blog/**"]
`,
			`
docs/d1/index.html
blog/b1/index.html
! news/n1/index.html
`,
		},
		{
			"includes, negated pattern",
			`
[[segments.myseg.includes]]
path = ["! /{blog,news}/**"]
[[segments.myseg.includes]]
path = ["/blog/**"]
`,
			`
docs/d1/index.html
blog/b1/index.html
! news/n1/index.html
`,
		},
		{
			"includes, empty filter",
			`
[[segments.myseg.includes]]
path = ["/docs/**"]
[[segments.myseg.includes]]
`,
			`
docs/d1/index.html
! blog/b1/index.html
! news/n1/index.html
`,
		},
		{
			"excludes, multiple conditions",
			`
[[segments.myseg.excludes]]
kind = ["page"]
path = ["/docs/**"]
[[segments.myseg.excludes]]
path = ["/blog/**"]
`,
			`
! docs/d1/index.html
! blog/b1/index.html
news/n1/index.html
`,
		},
	} {
		t.Run(test.name, func(t *testing.T) {
			b := hugolib.Test(t, strings.ReplaceAll(filesTemplate, "FILTERS", test.filters))
			b.AssertPublishDir(test.expect)
		})
	}
}
