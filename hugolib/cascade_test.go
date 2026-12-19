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

	"github.com/gohugoio/hugo/hugolib/sitesmatrix"

	qt "github.com/frankban/quicktest"
)

func BenchmarkCascadeTarget(b *testing.B) {
	var files strings.Builder
	files.WriteString(`
-- content/_index.md --
background = 'yosemite.jpg'
[cascade.target]
kind = '{section,term}'
-- content/posts/_index.md --
-- content/posts/funny/_index.md --
`)

	for i := 1; i < 100; i++ {
		files.WriteString(fmt.Sprintf("\n-- content/posts/p%d.md --\n", i+1))
	}

	for i := 1; i < 100; i++ {
		files.WriteString(fmt.Sprintf("\n-- content/posts/funny/pf%d.md --\n", i+1))
	}

	b.Run("Kind", func(b *testing.B) {
		cfg := IntegrationTestConfig{
			T:           b,
			TxtarString: files.String(),
		}
		b.ResetTimer()

		for b.Loop() {
			b.StopTimer()
			builder := NewIntegrationTestBuilder(cfg)
			b.StartTimer()
			builder.Build()
		}
	})
}

func TestCascadeBuildOptionsTaxonomies(t *testing.T) {
	t.Parallel()

	files := `
-- hugo.toml --
baseURL="https://example.org"
[taxonomies]
tag = "tags"

[[cascade]]

[cascade.build]
render = "never"
list = "never"
publishResources = false

[cascade.target]
path = '/hidden/**'
-- content/p1.md --
---
title: P1
---
-- content/hidden/p2.md --
---
title: P2
tags: [t1, t2]
---
-- layouts/list.html --
List: {{ len .Pages }}|
-- layouts/single.html --
Single: Tags: {{ site.Taxonomies.tags }}|
`

	b := Test(t, files)

	b.AssertFileContent("public/p1/index.html", "Single: Tags: map[]|")
	b.AssertFileContent("public/tags/index.html", "List: 0|")
	b.AssertFileExists("public/hidden/p2/index.html", false)
	b.AssertFileExists("public/tags/t2/index.html", false)
}

func TestCascadeEditIssue12449(t *testing.T) {
	t.Parallel()

	files := `
-- hugo.toml --
baseURL = "https://example.com"
disableKinds = ['sitemap','rss', 'home', 'taxonomy','term']
disableLiveReload = true
-- layouts/list.html --
Title: {{ .Title }}|{{ .Content }}|cascadeparam: {{ .Params.cascadeparam }}|
-- layouts/single.html --
Title: {{ .Title }}|{{ .Content }}|cascadeparam: {{ .Params.cascadeparam }}|
-- content/mysect/_index.md --
---
title: mysect
cascade:
  description: descriptionvalue
  params:
    cascadeparam: cascadeparamvalue
---
mysect-content|
-- content/mysect/p1/index.md --
---
slug: p1
---
p1-content|
-- content/mysect/subsect/_index.md --
---
slug: subsect
---
subsect-content|
`

	b := TestRunning(t, files)

	// Make the cascade set the title.
	b.EditFileReplaceAll("content/mysect/_index.md", "description: descriptionvalue", "title: cascadetitle").Build()
	b.AssertFileContent("public/mysect/subsect/index.html", "Title: cascadetitle|")

	// Edit cascade title.
	b.EditFileReplaceAll("content/mysect/_index.md", "title: cascadetitle", "title: cascadetitle-edit").Build()
	b.AssertFileContent("public/mysect/subsect/index.html", "Title: cascadetitle-edit|")

	// Revert title change.
	// The step below failed in #12449.
	b.EditFileReplaceAll("content/mysect/_index.md", "title: cascadetitle-edit", "description: descriptionvalue").Build()
	b.AssertFileContent("public/mysect/subsect/index.html", "Title: |")
}

func TestCascadeIssue12172(t *testing.T) {
	t.Parallel()

	files := `
-- hugo.toml --
disableKinds = ['rss','sitemap','taxonomy','term']
[[cascade]]
headless = true
[cascade.target]
path = '/s1**'
-- content/s1/p1.md --
---
title: p1
---
-- layouts/single.html --
{{ .Title }}|
-- layouts/list.html --
{{ .Title }}|
  `
	b := Test(t, files)

	b.AssertFileExists("public/index.html", true)
	b.AssertFileExists("public/s1/index.html", false)
	b.AssertFileExists("public/s1/p1/index.html", false)
}

// Issue 12594.
func TestCascadeOrder(t *testing.T) {
	t.Parallel()

	files := `
-- hugo.toml --
disableKinds = ['rss','sitemap','taxonomy','term', 'home']
-- content/_index.md --
---
title: Home
cascade:
- target:
    path: "**"
  params:
    background: yosemite.jpg
- target:
  params:
    background: goldenbridge.jpg
---
-- content/p1.md --
---
title: p1
---
-- layouts/single.html --
Background: {{ .Params.background }}|
-- layouts/list.html --
{{ .Title }}|
  `

	for range 10 {
		b := Test(t, files)
		b.AssertFileContent("public/p1/index.html", "Background: yosemite.jpg")
	}
}

// Issue #12465.
func TestCascadeOverlap(t *testing.T) {
	t.Parallel()

	files := `
-- hugo.toml --
disableKinds = ['home','rss','sitemap','taxonomy','term']
-- layouts/list.html --
{{ .Title }}
-- layouts/single.html --
{{ .Title }}
-- content/s/_index.md --
---
title: s
cascade:
  build:
    render: never
---
-- content/s/p1.md --
---
title: p1
---
-- content/sx/_index.md --
---
title: sx
---
-- content/sx/p2.md --
---
title: p2
---
`

	b := Test(t, files)

	b.AssertFileExists("public/s/index.html", false)
	b.AssertFileExists("public/s/p1/index.html", false)

	b.AssertFileExists("public/sx/index.html", true)    // failing
	b.AssertFileExists("public/sx/p2/index.html", true) // failing
}

func TestCascadeGotmplIssue13743(t *testing.T) {
	t.Parallel()

	files := `
-- hugo.toml --
disableKinds = ['home','rss','section','sitemap','taxonomy','term']
[cascade.params]
foo = 'bar'
[cascade.target]
path = '/p1'
-- content/_content.gotmpl --
{{ .AddPage (dict "title" "p1" "path" "p1") }}
-- layouts/all.html --
{{ .Title }}|{{ .Params.foo }}
`

	b := Test(t, files)

	b.AssertFileContent("public/p1/index.html", "p1|bar") // actual content is "p1|"
}

func TestSitesMatrixCascadeConfig(t *testing.T) {
	files := `
-- hugo.toml --
disableKinds = ["taxonomy", "term", "rss", "sitemap"]
[languages]
[languages.en]
weight = 1
[languages.nn]
weight = 2
[languages.sv]
weight = 3

[versions]
[versions."v1.0.0"]
[versions."v2.0.0"]
[versions."v2.1.0"]

[roles]
[roles.guest]
[roles.member]
[cascade]
[cascade.sites.matrix]
languages = ["en"]
versions = ["v2**"]
roles = ["member"]
[cascade.sites.complements]
languages = ["nn"]
versions = ["v1.0.*"]
roles = ["guest"]
-- content/_index.md --
---
title: "Home"
sites:
  matrix:
    roles: ["guest"]
---
-- layouts/all.html --
All.

`

	b := Test(t, files)

	s0 := b.H.sitesVersionsRolesMap[sitesmatrix.Vector{0, 0, 0}] // en, v2.1.0, guest
	b.Assert(s0.home, qt.IsNotNil)
	b.Assert(s0.home.File(), qt.IsNotNil)
	b.Assert(s0.language.Name(), qt.Equals, "en")
	b.Assert(s0.version.Name(), qt.Equals, "v2.1.0")
	b.Assert(s0.role.Name(), qt.Equals, "guest")
	s0Pconfig := s0.Home().(*pageState).m.pageConfigSource
	b.Assert(s0Pconfig.SitesMatrix.Vectors(), qt.DeepEquals, []sitesmatrix.Vector{{0, 0, 0}, {0, 1, 0}}) // en, v2.1.0, guest + en, v2.0.0, guest

	s1 := b.H.sitesVersionsRolesMap[sitesmatrix.Vector{1, 2, 0}]
	b.Assert(s1.home, qt.IsNotNil)
	b.Assert(s1.home.File(), qt.IsNil)
	b.Assert(s1.language.Name(), qt.Equals, "nn")
	b.Assert(s1.version.Name(), qt.Equals, "v1.0.0")
	b.Assert(s1.role.Name(), qt.Equals, "guest")
	s1Pconfig := s1.Home().(*pageState).m.pageConfigSource
	b.Assert(s1Pconfig.SitesMatrix.HasVector(sitesmatrix.Vector{1, 2, 0}), qt.IsTrue) // nn, v1.0.0, guest
	// Every site needs a home page. This matrix adds the missing ones, (3 * 3 * 2) - 2 = 16
	b.Assert(s1Pconfig.SitesMatrix.LenVectors(), qt.Equals, 16)
}

func TestCascadeBundledPage(t *testing.T) {
	t.Parallel()

	files := `
-- hugo.toml --
baseURL = "https://example.org"
-- content/_index.md --
---
title: Home
cascade:
  params:
    p1: v1
---
-- content/b1/index.md --
---
title: b1
---
-- content/b1/p2.md --
---
title: p2
---
-- layouts/all.html --
Title: {{ .Title }}|p1: {{ .Params.p1 }}|
{{ range .Resources }}
Resource: {{ .Name }}|p1: {{ .Params.p1 }}|
{{ end }}
`

	b := Test(t, files)

	b.AssertFileContent("public/b1/index.html", "Title: b1|p1: v1|", "Resource: p2.md|p1: v1|")
}

// Issue 14310
// Issue 14321
func TestCascadeIssue14310(t *testing.T) {
	t.Parallel()

	files := `
-- hugo.toml --
disableKinds = ['home', 'rss', 'sitemap', 'taxonomy', 'term']
defaultContentLanguage = 'en'
defaultContentLanguageInSubdir = true
[languages.en]
  weight = 1
[languages.de]
  weight = 2
[[cascade]]
  [cascade.params]
    size = 'medium'
  [cascade.target]
    kind = 'page'
-- layouts/all.html --
|color: {{ .Params.color }}|size: {{ .Params.size }}|
-- content/s1/_index.de.md --
---
title: s1 (de)
cascade:
  params:
    color: red (de)
---
-- content/s1/_index.en.md --
---
title: s1 (en)
cascade:
  params:
    color: red (en)
---
-- content/s1/p1.de.md --
---
title: p1 (de)
---
-- content/s1/p1.en.md --
---
title: p1 (en)
---
`

	b := Test(t, files)

	b.AssertFileContent("public/en/s1/p1/index.html", "|color: red (en)|size: medium|") // fails: file contains "|color: red (en)|size: |"
	b.AssertFileContent("public/de/s1/p1/index.html", "|color: red (de)|size: medium|")
}

// Issue 14409
func TestCascadeDraftTrue14409(t *testing.T) {
	t.Parallel()

	files := `
-- hugo.toml --
disableKinds = ['rss','taxonomy','term']
defaultContentLanguage         = 'en'
defaultContentLanguageInSubdir = true

[languages.en]
  weight = 1
[languages.de]
  weight = 2

[[cascade]]
  draft = true
  [cascade.target.sites.matrix]
    languages = ['en']
-- content/_index.en.md --
---
title: home en
draft: false
---
-- content/_index.de.md --
---
title: home de
draft: false
---
-- content/s1/_index.en.md --
---
title: s1 en
draft: false
---
-- content/s1/_index.de.md --
---
title: s1 de
draft: false
---
-- content/s1/p1.en.md --
---
title: p1 en
---
-- content/s1/p1.de.md --
---
title: p1 de
---
-- layouts/all.html --
{{ .Title }}
`

	b := Test(t, files)

	b.AssertFileExists("public/de/index.html", true)
	b.AssertFileExists("public/en/index.html", true)

	b.AssertFileExists("public/de/s1/index.html", true)
	b.AssertFileExists("public/en/s1/index.html", true)

	b.AssertFileExists("public/de/s1/p1/index.html", true)
	b.AssertFileExists("public/en/s1/p1/index.html", false)
}

// Issue 14627
func TestRegularPageCascadeToSelf(t *testing.T) {
	t.Parallel()

	files := `
-- hugo.toml --
disableKinds = ['home','rss','sitemap','taxonomy','term']
environment = 'pubweb'
-- content/s1/_index.md --
---
title: s1
cascade:
  target:
    environment: pubweb
  build:
    list: never
    render: never
    publishResources: false
---
-- content/s1/p1.md --
---
title: p1
---
-- content/s2/_index.md --
---
title: s2
---
-- content/s2/p2.md --
---
title: p2
cascade:
  target:
    environment: pubweb
  build:
    list: never
    render: never
    publishResources: false
---
-- content/s2/p3/index.md --
---
title: p3
cascade:
  target:
    environment: pubweb
  build:
    list: never
    render: never
    publishResources: false
---
-- layouts/all.html --
{{ .Title }}|
`

	b := Test(t, files)

	b.AssertFileExists("public/s1/index.html", false)
	b.AssertFileExists("public/s1/p1/index.html", false)
	b.AssertFileExists("public/s2/index.html", true)
	b.AssertFileExists("public/s2/p2/index.html", false)
	b.AssertFileExists("public/s2/p3/index.html", false)
}

// Issue 13869
func TestCascadeSliceFromModule13869(t *testing.T) {
	t.Parallel()

	files := `
-- hugo.toml --
disableKinds = ['page','rss','section','sitemap','taxonomy','term']
theme = 'foo'
[cascade]
_merge = 'deep'
-- content/_index.md --
---
title: home
---
-- layouts/home.html --
color: {{ .Params.color }}
-- themes/foo/hugo.toml --
[[cascade]]
[cascade.params]
color = 'red'
`

	b := Test(t, files)

	b.AssertFileContent("public/index.html", "color: red")
}

// Issue 14848
func TestCascadeParamsLangIssue14848(t *testing.T) {
	t.Parallel()

	files := `
-- hugo.toml --
baseURL = "https://example.org"
disableKinds = ['rss','sitemap','taxonomy','term']
-- content/_index.md --
---
title: Home
cascade:
  params:
    lang: en
---
-- content/p1.md --
---
title: p1
---
-- layouts/all.html --
{{ .Title }}|lang: {{ .Params.lang }}|
`

	b := Test(t, files)

	b.AssertFileContent("public/p1/index.html", "p1|lang: en|")
}

// See issue 15769.
func TestCascadeTargetPathRelative(t *testing.T) {
	t.Parallel()

	files := `
-- hugo.toml --
disableKinds = ['rss','sitemap','taxonomy','term']
-- content/s1/_index.md --
+++
title = 'S1'
+++
-- content/s1/s2/s3/_index.md --
+++
title = 'S3'
[[cascade]]
[cascade.params]
leading_slash = 'matched'
[cascade.target]
kind = 'page'
path = '/s1/s2/s3/s4/**'
[[cascade]]
[cascade.params]
joined = 'matched'
[cascade.target]
kind = 'page'
path = 's4/**'
[[cascade]]
[cascade.params]
joined_full_path = 'matched'
[cascade.target]
kind = 'page'
path = 's1/s2/s3/s4/**'
[[cascade]]
[cascade.params]
mixed = 'matched'
[cascade.target]
kind = 'page'
path = '{./s4/p1,/about}'
[[cascade]]
[cascade.params]
single_star = 'matched'
[cascade.target]
kind = 'page'
path = './*/p*'
+++
-- content/s1/s2/s3/s4/p1.md --
+++
title = 'P1'
+++
-- content/s1/s2/s3/s4/s5/p2.md --
+++
title = 'P2'
+++
-- content/about.md --
+++
title = 'About'
+++
-- layouts/page.html --
leading_slash: {{ or .Params.leading_slash "not matched" }}|joined: {{ or .Params.joined "not matched" }}|joined_full_path: {{ or .Params.joined_full_path "not matched" }}|mixed: {{ or .Params.mixed "not matched" }}|single_star: {{ or .Params.single_star "not matched" }}|
-- layouts/list.html --
{{ .Title }}
`

	b := Test(t, files)

	b.AssertFileContent("public/s1/s2/s3/s4/p1/index.html",
		"leading_slash: matched|joined: matched|joined_full_path: not matched|mixed: matched|single_star: matched|",
	)
	b.AssertFileContent("public/s1/s2/s3/s4/s5/p2/index.html",
		"leading_slash: matched|joined: matched|joined_full_path: not matched|mixed: not matched|single_star: not matched|",
	)
	b.AssertFileContent("public/about/index.html",
		"leading_slash: not matched|joined: not matched|joined_full_path: not matched|mixed: not matched|single_star: not matched|",
	)
}

// See issue 15769.
func TestCascadeTargetPathRelativeParentNotAllowed(t *testing.T) {
	t.Parallel()

	files := `
-- hugo.toml --
-- content/s1/_index.md --
+++
title = 'S1'
[[cascade]]
[cascade.params]
foo = 'bar'
[cascade.target]
path = '../**'
+++
-- layouts/all.html --
{{ .Title }}
`

	_, err := TestE(t, files)
	qt.Assert(t, err, qt.ErrorMatches, `.*"\.\." is not allowed.*`)
}

// Patterns that can match the leading slash of a logical path must keep their meaning.
// See issue 15769.
func TestCascadeTargetPathBackwardCompatible(t *testing.T) {
	t.Parallel()

	files := `
-- hugo.toml --
disableKinds = ['rss','sitemap','taxonomy','term']
[[cascade]]
[cascade.params]
leading_star = 'matched'
[cascade.target]
path = '*/about'
[[cascade]]
[cascade.params]
bracket = 'matched'
[cascade.target]
path = '[!x]about'
[[cascade]]
[cascade.params]
joined_star = 'matched'
[cascade.target]
path = './*-draft'
-- content/about.md --
+++
title = 'About'
+++
-- content/intro-draft.md --
+++
title = 'Intro'
+++
-- content/s1/about.md --
+++
title = 'S1 About'
+++
-- layouts/all.html --
leading_star: {{ or .Params.leading_star "not matched" }}|bracket: {{ or .Params.bracket "not matched" }}|joined_star: {{ or .Params.joined_star "not matched" }}|
`

	b := Test(t, files)

	b.AssertFileContent("public/about/index.html", "leading_star: matched|bracket: matched|joined_star: not matched|")
	b.AssertFileContent("public/intro-draft/index.html", "leading_star: not matched|bracket: not matched|joined_star: matched|")
	b.AssertFileContent("public/s1/about/index.html", "leading_star: not matched|bracket: not matched|joined_star: not matched|")
}

// Patterns in project configuration are joined to "/".
// See issue 15769.
func TestPageMatcherPathRelativeInProjectConfig(t *testing.T) {
	t.Parallel()

	files := `
-- hugo.toml --
baseURL = 'https://example.org/'
disableKinds = ['rss','sitemap','taxonomy','term']
[[cascade]]
[cascade.params]
color = 'red'
[cascade.target]
path = 'books/**'
[[permalinks]]
pattern = '/library/:slug/'
[permalinks.target]
path = 'books/**'
[search]
enable = true
[[search.includes]]
path = 'books/**'
-- content/books/_index.md --
+++
title = 'Books'
+++
-- content/books/b1.md --
+++
title = 'B1'
+++
-- content/about.md --
+++
title = 'About'
+++
-- layouts/all.html --
{{ .Title }}|color: {{ or .Params.color "none" }}|
`

	b := Test(t, files)

	b.AssertFileContent("public/library/b1/index.html", "B1|color: red|")
	b.AssertFileContent("public/about/index.html", "About|color: none|")
	b.AssertFileContent("public/_search/meta.json", `"/library/b1/"`)
	b.Assert(b.FileContent("public/_search/meta.json"), qt.Not(qt.Contains), `"/about/"`)
}

func TestCascadeTargetPathRelativeGlobSyntaxInBase(t *testing.T) {
	t.Parallel()

	files := `
-- hugo.toml --
disableKinds = ['rss','sitemap','taxonomy','term']
-- content/s[1]/_index.md --
+++
title = 'S1'
[[cascade]]
[cascade.params]
color = 'red'
[cascade.target]
kind = 'page'
path = 'p1'
+++
-- content/s[1]/p1.md --
+++
title = 'p1'
+++
-- content/s1/p1.md --
+++
title = 'p1 in s1'
url = '/control/'
+++
-- content/s{2}/_index.md --
+++
title = 'S2'
[[cascade]]
[cascade.params]
color = 'blue'
[cascade.target]
kind = 'page'
path = '{p1,p2}'
+++
-- content/s{2}/p2.md --
+++
title = 'p2'
+++
-- layouts/page.html --
{{ .Title }}|color: {{ .Params.color }}|
-- layouts/list.html --
{{ .Title }}|
`

	b := Test(t, files)
	// The section names are urlized, "s[1]" to "s1" and "s{2}" to "s2".
	b.AssertFileContent("public/s1/p1/index.html", "p1|color: red|")
	b.AssertFileContent("public/control/index.html", "p1 in s1|color: |")
	b.AssertFileContent("public/s2/p2/index.html", "p2|color: blue|")
}
