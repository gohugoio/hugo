// Copyright 2024 The Hugo Authors. All rights reserved.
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

package page_test

import (
	"strings"
	"testing"

	qt "github.com/frankban/quicktest"
	"github.com/gohugoio/hugo/hugolib"
)

func TestTaxonomiesGetAndCount(t *testing.T) {
	t.Parallel()

	files := `
-- hugo.toml --
disableKinds = ['rss','sitemap']
[taxonomies]
author = 'authors'
-- layouts/home.html --
John Smith count: {{ site.Taxonomies.authors.Count "John Smith" }}
Robert Jones count: {{ (site.Taxonomies.authors.Get "Robert Jones").Pages.Len }}
-- layouts/single.html --
{{ .Title }}|
-- layouts/list.html --
{{ .Title }}|
-- content/p1.md --
---
title: p1
authors: [John Smith,Robert Jones]
---
-- content/p2.md --
---
title: p2
authors: [John Smith]
---
`

	b := hugolib.Test(t, files)

	b.AssertFileContent(
		"public/index.html",
		"John Smith count: 2",
		"Robert Jones count: 1",
	)
}

func TestTaxonomiesPage(t *testing.T) {
	t.Parallel()

	files := `
-- hugo.toml --
disableKinds = ['rss','section','sitemap']
[taxonomies]
tag = 'tags'
category = 'categories'
-- content/p1.md --
---
title: p1
tags: [tag-a]
---
-- layouts/list.html --
{{- with site.Taxonomies.tags.Page }}{{ .RelPermalink }}{{ end }}|
{{- with site.Taxonomies.categories.Page }}{{ .RelPermalink }}{{ end }}|
-- layouts/single.html --
{{ .Title }}
`

	b := hugolib.Test(t, files)

	b.AssertFileContent("public/index.html", "/tags/||")
}

// See issue 15927.
func TestTaxonomiesPageNestedTaxonomiesAndTerms(t *testing.T) {
	t.Parallel()

	files := `
-- hugo.yaml --
capitalizeListTitles: false
disableKinds:
  - section
  - rss
  - sitemap
taxonomies:
  department: departments
  departments/collection: departments/collections
  departments/collections/brand: departments/collections/brands
-- content/p1.md --
---
title: p1
params:
  departments:
    - electronics
    - electronics/audio
    - electronics/audio/headphones
  departments/collections:
    - outdoor
    - outdoor/camping
    - outdoor/camping/tents
  departments/collections/brands:
    - acme
    - acme/pro
    - acme/pro/titanium
---
-- layouts/home.html --
{{- range $taxonomy := slice "departments" "departments/collections" "departments/collections/brands" }}
	{{- range 20 }}
		{{- with (index site.Taxonomies $taxonomy) }}
			Taxonomy: {{ $taxonomy }}| Title: {{ .Page.Title }}| Path: {{ .Page.Path }}| RelPermalink: {{ .Page.RelPermalink }}
		{{- end }}
	{{- end }}
{{ end }}
-- layouts/page.html --
{{ range $taxonomy := slice "departments" "departments/collections" "departments/collections/brands" }}
	{{ range $.GetTerms . }}
		Taxonomy: {{ $taxonomy }}| Path: {{ .Path }}| Title: {{ .Title }}| RelPermalink: {{ .RelPermalink }}
	{{ end }}
{{ end }}
-- layouts/taxonomy.html --
Taxonomy: {{ .Title }}|
{{ range .Pages }}
	Title: {{ .Title }}| Path: {{ .Path }}| RelPermalink: {{ .RelPermalink }}
{{ end }}
-- layouts/term.html --
Term: {{ .Title }}|
{{ range .Pages }}
	Title: {{ .Title }}| Path: {{ .Path }}| RelPermalink: {{ .RelPermalink }}
{{ end }}
`

	b := hugolib.Test(t, files)

	home := b.FileContent("public/index.html")
	for _, want := range []string{
		"Taxonomy: departments| Title: departments| Path: /departments| RelPermalink: /departments/\n",
		"Taxonomy: departments/collections| Title: collections| Path: /departments/collections| RelPermalink: /departments/collections/\n",
		"Taxonomy: departments/collections/brands| Title: brands| Path: /departments/collections/brands| RelPermalink: /departments/collections/brands/\n",
	} {
		b.Assert(strings.Count(home, want), qt.Equals, 20, qt.Commentf(want))
	}
}
