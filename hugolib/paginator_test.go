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

package hugolib

import (
	"fmt"
	"strings"
	"testing"

	qt "github.com/frankban/quicktest"
	"github.com/gohugoio/hugo/htesting"
)

func TestPaginator(t *testing.T) {
	var files strings.Builder
	files.WriteString(`
-- hugo.toml --
baseURL = "https://example.com/foo/"

[pagination]
pagerSize = 3
path = "thepage"

[languages.en]
weight = 1
contentDir = "content/en"

[languages.nn]
weight = 2
contentDir = "content/nn"
`)
	// Manually generate content files for the txtar string
	for i := range 9 {
		files.WriteString(fmt.Sprintf(`
-- content/en/blog/page%d.md --
---
title: Page %d
---

Content.
`, i, i))
		files.WriteString(fmt.Sprintf(`
-- content/nn/blog/page%d.md --
---
title: Page %d
---

Content.
`, i, i))
	}

	files.WriteString(`
-- layouts/home.html --
{{ $pag := $.Paginator }}
Total: {{ $pag.TotalPages }}
First: {{ $pag.First.URL }}
Page Number: {{ $pag.PageNumber }}
URL: {{ $pag.URL }}
{{ with $pag.Next }}Next: {{ .URL }}{{ end }}
{{ with $pag.Prev }}Prev: {{ .URL }}{{ end }}
{{ range $i, $e := $pag.Pagers }}
{{ printf "%d: %d/%d  %t" $i $pag.PageNumber .PageNumber (eq . $pag) -}}
{{ end }}
-- layouts/index.xml --
{{ $pag := $.Paginator }}
Total: {{ $pag.TotalPages }}
First: {{ $pag.First.URL }}
Page Number: {{ $pag.PageNumber }}
URL: {{ $pag.URL }}
{{ with $pag.Next }}Next: {{ .URL }}{{ end }}
{{ with $pag.Prev }}Prev: {{ .URL }}{{ end }}
{{ range $i, $e := $pag.Pagers }}
{{ printf "%d: %d/%d  %t" $i $pag.PageNumber .PageNumber (eq . $pag) -}}
{{ end }}
`)

	b := Test(t, files.String())

	b.AssertFileContent("public/index.html",
		"Page Number: 1",
		"0: 1/1  true")

	b.AssertFileContent("public/thepage/2/index.html",
		"Total: 3",
		"Page Number: 2",
		"URL: /foo/thepage/2/",
		"Next: /foo/thepage/3/",
		"Prev: /foo/",
		"1: 2/2  true",
	)

	b.AssertFileContent("public/index.xml",
		"Page Number: 1",
		"0: 1/1  true")
	b.AssertFileContent("public/thepage/2/index.xml",
		"Page Number: 2",
		"1: 2/2  true")

	b.AssertFileContent("public/nn/index.html",
		"Page Number: 1",
		"0: 1/1  true")

	b.AssertFileContent("public/nn/index.xml",
		"Page Number: 1",
		"0: 1/1  true")
}

func TestPaginatorPathEmptyOrSlashed(t *testing.T) {
	t.Parallel()

	filesTemplate := `
-- hugo.toml --
baseURL = "https://example.com/"
disableKinds = ["taxonomy", "term", "rss", "sitemap"]
[pagination]
pagerSize = 2
path = "PATH"
-- content/posts/p1.md --
-- content/posts/p2.md --
-- content/posts/p3.md --
-- content/posts/p4.md --
-- content/posts/p5.md --
-- layouts/home.html --
{{ $pag := .Paginate site.RegularPages }}
Page Number: {{ $pag.PageNumber }}
URL: {{ $pag.URL }}|
{{ with $pag.Next }}Next: {{ .URL }}|{{ end }}
{{ with $pag.Prev }}Prev: {{ .URL }}|{{ end }}
Pagers: {{ range $pag.Pagers }}{{ .URL }}|{{ end }}
-- layouts/section.html --
{{ $pag := .Paginate .Pages }}
Page Number: {{ $pag.PageNumber }}
URL: {{ $pag.URL }}|
{{ with $pag.Next }}Next: {{ .URL }}|{{ end }}
{{ with $pag.Prev }}Prev: {{ .URL }}|{{ end }}
Pagers: {{ range $pag.Pagers }}{{ .URL }}|{{ end }}
-- layouts/page.html --
{{ .Title }}
`

	for _, tc := range []struct {
		path   string
		prefix string
	}{
		{"", "/"},
		{"/page/", "/page/"},
	} {
		t.Run(fmt.Sprintf("path=%q", tc.path), func(t *testing.T) {
			t.Parallel()

			b := Test(t, strings.ReplaceAll(filesTemplate, "PATH", tc.path))

			p := tc.prefix
			b.AssertFileContent("public/index.html",
				"Page Number: 1",
				"! //",
				"URL: /|",
				"Next: "+p+"2/|",
				"Pagers: /|"+p+"2/|"+p+"3/|",
			)
			b.AssertFileContent("public"+p+"2/index.html",
				"Page Number: 2",
				"! //",
				"URL: "+p+"2/|",
				"Next: "+p+"3/|",
				"Prev: /|",
			)
			b.AssertFileContent("public"+p+"3/index.html", "Page Number: 3")
			b.AssertFileContent("public"+p+"1/index.html", `<meta http-equiv="refresh" content="0; url=https://example.com/">`)

			b.AssertFileContent("public/posts/index.html",
				"Page Number: 1",
				"! //",
				"URL: /posts/|",
				"Next: /posts"+p+"2/|",
				"Pagers: /posts/|/posts"+p+"2/|/posts"+p+"3/|",
			)
			b.AssertFileContent("public/posts"+p+"2/index.html",
				"Page Number: 2",
				"! //",
				"URL: /posts"+p+"2/|",
				"Prev: /posts/|",
			)
			b.AssertFileContent("public/posts"+p+"1/index.html", `url=https://example.com/posts/`)
		})
	}
}

// Issue 6023
func TestPaginateWithSort(t *testing.T) {
	files := `
-- hugo.toml --
-- content/a/a.md --
-- content/z/b.md --
-- content/x/b.md --
-- content/x/a.md --
-- layouts/home.html --
Paginate: {{ range (.Paginate (sort .Site.RegularPages ".File.Filename" "desc")).Pages }}|{{ .Path }}{{ end }}
`
	b := Test(t, files)

	b.AssertFileContent("public/index.html", "Paginate: |/z/b|/x/b|/x/a|/a/a")
}

// https://github.com/gohugoio/hugo/issues/6797
func TestPaginateOutputFormat(t *testing.T) {
	var files strings.Builder
	files.WriteString(`
-- hugo.toml --
baseURL = "http://example.com/"
-- content/_index.md --
---
title: "Home"
cascade:
  outputs:
    - JSON
---
`)
	for i := range 22 {
		files.WriteString(fmt.Sprintf(`
-- content/p%d.md --
---
title: "Page"
weight: %d
---
`, i+1, i+1))
	}

	files.WriteString(`
-- layouts/index.json --
JSON: {{ .Paginator.TotalNumberOfElements }}: {{ range .Paginator.Pages }}|{{ .RelPermalink }}{{ end }}:DONE
`)

	b := Test(t, files.String())

	b.AssertFileContent("public/index.json",
		`JSON: 22
|/p1/index.json|/p2/index.json|
`)

	// This looks odd, so are most bugs.
	b.AssertFileExists("public/page/1/index.json/index.html", false)
	b.AssertFileExists("public/page/1/index.json", false)
	b.AssertFileContent("public/page/2/index.json", `JSON: 22: |/p11/index.json|/p12/index.json`)
}

// Issue 10802
func TestPaginatorEmptyPageGroups(t *testing.T) {
	t.Parallel()

	files := `
-- hugo.toml --
baseURL = "https://example.com/"
-- content/p1.md --
-- content/p2.md --
-- layouts/home.html --
{{ $empty := site.RegularPages | complement site.RegularPages }}
Len: {{ len $empty }}: Type: {{ printf "%T" $empty }}
{{ $pgs := $empty.GroupByPublishDate "January 2006" }}
{{ $pag := .Paginate $pgs }}
Len Pag: {{ len $pag.Pages }}
`
	b := Test(t, files)

	b.AssertFileContent("public/index.html", "Len: 0", "Len Pag: 0")
}

func TestPaginatorNodePagesOnly(t *testing.T) {
	files := `
-- hugo.toml --
[pagination]
pagerSize = 1
-- content/p1.md --
-- layouts/single.html --
Paginator: {{ .Paginator }}
`
	b, err := TestE(t, files)
	b.Assert(err, qt.IsNotNil)
	b.Assert(err.Error(), qt.Contains, `error calling Paginator: pagination not supported for this page`)
}

func TestNilPointerErrorMessage(t *testing.T) {
	if htesting.IsWindows() {
		// Recovering from a nil dereference may crash the process on CPUs with AMX.
		// TODO(bep) remove this when we have a Go version with the fix, expected in Go 1.27.6.
		t.Skip("skip on Windows, see https://github.com/golang/go/issues/81238")
	}

	files := `
-- hugo.toml --	
-- content/p1.md --
-- layouts/single.html --
Home Filename: {{ site.Home.File.Filename }}
`
	b, err := TestE(t, files)
	b.Assert(err, qt.IsNotNil)
	b.Assert(err.Error(), qt.Contains, `single.html:1:22: executing "single.html" – File is nil; wrap it in if or with: {{ with site.Home.File }}{{ .Filename }}{{ end }}`)
}
