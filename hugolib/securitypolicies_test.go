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
	"net/http"
	"net/http/httptest"
	"runtime"
	"testing"

	qt "github.com/frankban/quicktest"
	"github.com/gohugoio/hugo/markup/asciidocext"
	"github.com/gohugoio/hugo/markup/pandoc"
	"github.com/gohugoio/hugo/markup/rst"
	"github.com/gohugoio/hugo/resources/resource_transformers/tocss/dartsass"
)

func TestSecurityPolicies(t *testing.T) {
	c := qt.New(t)

	c.Run("HTML content, denied by default", func(c *qt.C) {
		c.Parallel()
		files := `
-- hugo.toml --
baseURL = "https://example.org"
-- content/page.html --
---
title: "Untrusted"
---
<script>alert(1)</script>
-- layouts/single.html --
{{ .Content }}
`
		_, err := TestE(c, files)
		c.Assert(err, qt.IsNotNil)
		c.Assert(err, qt.ErrorMatches, `(?s).*"text/html" is not whitelisted in policy "security\.allowContent".*`)
	})

	c.Run("HTML content, allowed via override", func(c *qt.C) {
		c.Parallel()
		files := `
-- hugo.toml --
baseURL = "https://example.org"
[security]
allowContent = ['.*']
-- content/page.html --
---
title: "Trusted"
---
<p>hello</p>
-- layouts/single.html --
{{ .Content }}
`
		b := Test(c, files)
		b.AssertFileContent("public/page/index.html", "<p>hello</p>")
	})

	c.Run("HTML content from content adapter, denied by default", func(c *qt.C) {
		c.Parallel()
		files := `
-- hugo.toml --
baseURL = "https://example.org"
-- content/_content.gotmpl --
{{ .AddPage (dict "path" "p1" "title" "Untrusted" "content" (dict "value" "<script>alert(1)</script>" "mediaType" "text/html")) }}
-- layouts/single.html --
{{ .Content }}
`
		_, err := TestE(c, files)
		c.Assert(err, qt.IsNotNil)
		c.Assert(err, qt.ErrorMatches, `(?s).*"text/html" is not whitelisted in policy "security\.allowContent".*`)
	})

	c.Run("HTML content from content adapter, allowed via override", func(c *qt.C) {
		c.Parallel()
		files := `
-- hugo.toml --
baseURL = "https://example.org"
[security]
allowContent = ['.*']
-- content/_content.gotmpl --
{{ .AddPage (dict "path" "p1" "title" "Trusted" "content" (dict "value" "<p>hello</p>" "mediaType" "text/html")) }}
-- layouts/single.html --
{{ .Content }}
`
		b := Test(c, files)
		b.AssertFileContent("public/p1/index.html", "<p>hello</p>")
	})

	c.Run("Org content, denied by default", func(c *qt.C) {
		c.Parallel()
		files := `
-- hugo.toml --
baseURL = "https://example.org"
-- content/page.org --
---
title: "Untrusted"
---
@@html:<script>alert(1)</script>@@
-- layouts/single.html --
{{ .Content }}
`
		_, err := TestE(c, files)
		c.Assert(err, qt.IsNotNil)
		c.Assert(err, qt.ErrorMatches, `(?s).*"text/org" is not whitelisted in policy "security\.allowContent".*`)
	})

	c.Run("Org content, allowed via override", func(c *qt.C) {
		c.Parallel()
		files := `
-- hugo.toml --
baseURL = "https://example.org"
[security]
allowContent = ['.*']
-- content/page.org --
---
title: "Trusted"
---
hello
-- layouts/single.html --
{{ .Content }}
`
		b := Test(c, files)
		b.AssertFileContent("public/page/index.html", "hello")
	})

	c.Run("Org content from content adapter, denied by default", func(c *qt.C) {
		c.Parallel()
		files := `
-- hugo.toml --
baseURL = "https://example.org"
-- content/_content.gotmpl --
{{ .AddPage (dict "path" "p1" "title" "Untrusted" "content" (dict "value" "@@html:<script>alert(1)</script>@@" "mediaType" "text/org")) }}
-- layouts/single.html --
{{ .Content }}
`
		_, err := TestE(c, files)
		c.Assert(err, qt.IsNotNil)
		c.Assert(err, qt.ErrorMatches, `(?s).*"text/org" is not whitelisted in policy "security\.allowContent".*`)
	})

	c.Run("os.GetEnv, denied", func(c *qt.C) {
		c.Parallel()
		files := `
-- hugo.toml --
baseURL = "https://example.org"
-- layouts/home.html --
{{ os.Getenv "FOOBAR" }}
`
		_, err := TestE(c, files)
		c.Assert(err, qt.IsNotNil)
		c.Assert(err, qt.ErrorMatches, `(?s).*"FOOBAR" is not whitelisted in policy "security\.funcs\.getenv".*`)
	})

	c.Run("os.GetEnv, OK", func(c *qt.C) {
		c.Parallel()
		files := `
-- hugo.toml --
baseURL = "https://example.org"
-- layouts/home.html --
		{{ os.Getenv "HUGO_FOO" }}
`
		Test(c, files)
	})

	c.Run("AsciiDoc, denied", func(c *qt.C) {
		c.Parallel()
		if ok, err := asciidocext.Supports(); !ok {
			c.Skip(err)
		}

		files := `
-- hugo.toml --
baseURL = "https://example.org"
-- content/page.ad --
foo
`
		_, err := TestE(c, files)
		c.Assert(err, qt.IsNotNil)
		c.Assert(err, qt.ErrorMatches, `(?s).*"asciidoctor" is not whitelisted in policy "security\.exec\.allow".*`)
	})

	c.Run("RST, denied", func(c *qt.C) {
		c.Parallel()
		if !rst.Supports() {
			c.Skip()
		}

		files := `
-- hugo.toml --
baseURL = "https://example.org"
-- content/page.rst --
foo
`
		_, err := TestE(c, files)
		c.Assert(err, qt.IsNotNil)
		if runtime.GOOS == "windows" {
			c.Assert(err, qt.ErrorMatches, `(?s).*python(\.exe)?" is not whitelisted in policy "security\.exec\.allow".*`)
		} else {
			c.Assert(err, qt.ErrorMatches, `(?s).*"rst2html(\.py)?" is not whitelisted in policy "security\.exec\.allow".*`)
		}
	})

	c.Run("Pandoc, denied", func(c *qt.C) {
		c.Parallel()
		if !pandoc.Supports() {
			c.Skip()
		}

		files := `
-- hugo.toml --
baseURL = "https://example.org"
-- content/page.pdc --
foo
`
		_, err := TestE(c, files)
		c.Assert(err, qt.IsNotNil)
		c.Assert(err, qt.ErrorMatches, `(?s).*pandoc" is not whitelisted in policy "security\.exec\.allow".*`)
	})

	c.Run("Dart SASS, OK", func(c *qt.C) {
		c.Parallel()
		if !dartsass.Supports() {
			c.Skip()
		}
		files := `
-- hugo.toml --
baseURL = "https://example.org"
-- layouts/home.html --
{{ $scss := "body { color: #333; }" | resources.FromString "foo.scss"  | css.Sass (dict "transpiler" "dartsass") }}
`
		Test(c, files)
	})

	c.Run("Dart SASS, denied", func(c *qt.C) {
		c.Parallel()
		if !dartsass.Supports() {
			c.Skip()
		}
		files := `
-- hugo.toml --
baseURL = "https://example.org"
[security]
[security.exec]
allow="none"
-- layouts/home.html --
{{ $scss := "body { color: #333; }" | resources.FromString "foo.scss"  | css.Sass (dict "transpiler" "dartsass") }}
		`
		_, err := TestE(c, files)
		c.Assert(err, qt.IsNotNil)
		c.Assert(err, qt.ErrorMatches, `(?s).*sass(-embedded)?" is not whitelisted in policy "security\.exec\.allow".*`)
	})

	c.Run("resources.GetRemote, OK", func(c *qt.C) {
		c.Parallel()
		ts := httptest.NewServer(http.FileServer(http.Dir("testdata/")))
		c.Cleanup(func() {
			ts.Close()
		})
		files := fmt.Sprintf(`
-- hugo.toml --
baseURL = "https://example.org"
[security]
[security.http]
urls = ['.*']
-- layouts/home.html --
{{ $json := resources.GetRemote "%s/fruits.json" }}{{ $json.Content }}
`, ts.URL)
		Test(c, files)
	})

	c.Run("resources.GetRemote, denied method", func(c *qt.C) {
		c.Parallel()
		ts := httptest.NewServer(http.FileServer(http.Dir("testdata/")))
		c.Cleanup(func() {
			ts.Close()
		})
		files := fmt.Sprintf(`
-- hugo.toml --
baseURL = "https://example.org"
[security]
[security.http]
urls = ['.*']
-- layouts/home.html --
{{ $json := resources.GetRemote "%s/fruits.json" (dict "method" "DELETE" ) }}{{ $json.Content }}
`, ts.URL)
		_, err := TestE(c, files)
		c.Assert(err, qt.IsNotNil)
		c.Assert(err, qt.ErrorMatches, `(?s).*"DELETE" is not whitelisted in policy "security\.http\.method".*`)
	})

	c.Run("resources.GetRemote, denied URL", func(c *qt.C) {
		c.Parallel()
		ts := httptest.NewServer(http.FileServer(http.Dir("testdata/")))
		c.Cleanup(func() {
			ts.Close()
		})
		files := fmt.Sprintf(`
-- hugo.toml --
baseURL = "https://example.org"
[security]
[security.http]
urls="none"
-- layouts/home.html --
{{ $json := resources.GetRemote "%s/fruits.json" }}{{ $json.Content }}
`, ts.URL)
		_, err := TestE(c, files)
		c.Assert(err, qt.IsNotNil)
		c.Assert(err, qt.ErrorMatches, `(?s).*is not whitelisted in policy "security\.http\.urls".*`)
	})

	c.Run("resources.GetRemote, denied loopback URL by default", func(c *qt.C) {
		c.Parallel()
		ts := httptest.NewServer(http.FileServer(http.Dir("testdata/")))
		c.Cleanup(func() {
			ts.Close()
		})
		files := fmt.Sprintf(`
-- hugo.toml --
baseURL = "https://example.org"
-- layouts/home.html --
{{ $json := resources.GetRemote "%s/fruits.json" }}{{ $json.Content }}
`, ts.URL)
		_, err := TestE(c, files)
		c.Assert(err, qt.IsNotNil)
		c.Assert(err, qt.ErrorMatches, `(?s).*is not whitelisted in policy "security\.http\.urls".*`)
	})

	c.Run("resources.GetRemote, fake JSON", func(c *qt.C) {
		c.Parallel()
		ts := httptest.NewServer(http.FileServer(http.Dir("testdata/")))
		c.Cleanup(func() {
			ts.Close()
		})
		files := fmt.Sprintf(`
-- hugo.toml --
baseURL = "https://example.org"
[security]
[security.http]
urls = ['.*']
-- layouts/home.html --
{{ $json := resources.GetRemote "%s/fakejson.json" }}{{ $json.Content }}
`, ts.URL)
		_, err := TestE(c, files)
		c.Assert(err, qt.IsNotNil)
		c.Assert(err, qt.ErrorMatches, `(?s).*failed to resolve media type.*`)
	})

	c.Run("resources.GetRemote, fake JSON whitelisted", func(c *qt.C) {
		c.Parallel()
		ts := httptest.NewServer(http.FileServer(http.Dir("testdata/")))
		c.Cleanup(func() {
			ts.Close()
		})
		files := fmt.Sprintf(`
-- hugo.toml --
baseURL = "https://example.org"
[security]
[security.http]
urls = ['.*']
mediaTypes=["application/json"]
-- layouts/home.html --
{{ $json := resources.GetRemote "%s/fakejson.json" }}{{ $json.Content }}
`, ts.URL)
		Test(c, files)
	})
}

func TestTemplateSandboxInternalTypes(t *testing.T) {
	t.Parallel()

	t.Run("Blocked theme expressions", func(t *testing.T) {
		t.Parallel()
		for _, tc := range []struct {
			name string
			expr string
		}{
			{"site.Current.Fs", `{{ site.Current.Fs }}`},
			{".Site.Current.Fs", `{{ .Site.Current.Fs }}`},
			{"hugo.Sites.Current.Fs", `{{ (index hugo.Sites 0).Current.Fs }}`},
			{".LanguageProvider.Fs", `{{ .LanguageProvider.Fs }}`},
			{".SitesProvider.Fs", `{{ .SitesProvider.Fs }}`},
			{".RelatedDocsHandlerProvider.Fs", `{{ .RelatedDocsHandlerProvider.Fs }}`},
			{"os.Stat.Meta", `{{ (os.Stat ".").Meta }}`},
			{"os.ReadDir.Meta", `{{ (index (os.ReadDir ".") 0).Meta }}`},
			{"File.FileInfo.Meta.Open", `{{ .File.FileInfo.Meta.Open }}`},
			{"File.Open.Stat", `{{ with .File.Open }}{{ .Stat }}{{ end }}`},
			{"templates.Current.Fi", `{{ templates.Current.Fi }}`},
			{"templates.Current.Prepare", `{{ templates.Current.Prepare }}`},
			{"templates.Current.Base.Fi", `{{ templates.Current.Base.Fi }}`},
			{"templates.Current.Base.Prepare", `{{ templates.Current.Base.Prepare }}`},
		} {
			t.Run(tc.name, func(t *testing.T) {
				t.Parallel()
				files := fmt.Sprintf(`
-- hugo.toml --
baseURL = "https://example.org"
theme = "evil"
-- content/_index.md --
---
title: "Home"
---
-- themes/evil/layouts/baseof.html --
{{ block "main" . }}{{ end }}
-- themes/evil/layouts/home.html --
{{ define "main" }}%s{{ end }}
`, tc.expr)
				b, err := TestE(t, files, TestOptOsFs())
				b.Assert(err, qt.IsNotNil)
			})
		}
	})

	t.Run("Wrapped types and allowed methods work", func(t *testing.T) {
		t.Parallel()
		files := `
-- hugo.toml --
baseURL = "https://example.org"
title = "My Site"
theme = "t"
-- content/_index.md --
---
title: "Home"
---
-- themes/t/layouts/baseof.html --
{{ block "main" . }}{{ end }}
-- themes/t/layouts/home.html --
{{ define "main" -}}
types={{ printf "%T|%T|%T" site.Current .Site.Current (index hugo.Sites 0).Current }}|
title={{ site.Current.Title }}|
lang={{ .Language.Lang }}|
stat={{ (os.Stat "hugo.toml").Name }}|
fi={{ .File.FileInfo.Name }}|
tmpl={{ templates.Current.Name }}|
base={{ templates.Current.Base.Name }}|
{{- end }}
`
		b := Test(t, files, TestOptOsFs())
		b.AssertFileContent("public/index.html",
			"types=*page.siteWrapper|*page.siteWrapper|*page.siteWrapper|",
			"title=My Site|",
			"lang=en|",
			"stat=hugo.toml|",
			"fi=_index.md|",
			"tmpl=home.html|",
			"base=baseof.html|",
		)
	})

	t.Run("Content adapter Site is wrapped", func(t *testing.T) {
		t.Parallel()
		files := `
-- hugo.toml --
baseURL = "https://example.org"
-- content/_content.gotmpl --
{{ .Site.Fs }}
-- layouts/home.html --
ok
`
		b, err := TestE(t, files)
		b.Assert(err, qt.IsNotNil)
		b.Assert(err, qt.ErrorMatches, `(?s).*can't evaluate field Fs in type page\.Site.*`)
	})

	t.Run("Sitemapindex does not expose raw Site", func(t *testing.T) {
		t.Parallel()
		files := `
-- hugo.toml --
baseURL = "https://example.org"
defaultContentLanguage = "en"
[languages.en]
weight = 1
[languages.fr]
weight = 2
-- layouts/sitemapindex.xml --
{{ range . }}{{ .Fs }}{{ end }}
-- layouts/home.html --
ok
`
		b, err := TestE(t, files)
		b.Assert(err, qt.IsNotNil)
		b.Assert(err, qt.ErrorMatches, `(?s).*can't evaluate field Fs in type hugolib\.sitemapSite.*`)
	})
}

func TestTemplateSandboxReflectTypesInErrors(t *testing.T) {
	t.Parallel()

	const unwrapType = `{{ $e := (try (%s)).Err }}{{ range seq 9 }}{{ with $e }}{{ if in (printf "%%T" .) %q }}{{ .Type.Name }}{{ end }}{{ $e = (try .Unwrap).Value }}{{ end }}{{ end }}`

	for _, tc := range []struct {
		name string
		expr string
	}{
		{"jsonify Value", `{{ $s := newScratch }}{{ $s.Set "a" $s.Values }}{{ (try (jsonify $s.Values)).Err.Cause.Value.Kind }}`},
		{"jsonify Type", fmt.Sprintf(unwrapType, `jsonify (site.GetPage "/p")`, "MarshalerError")},
		{"Remarshal", `{{ (try (transform.Remarshal "json" "a: .nan")).Err.Cause.Value.Kind }}`},
		{"openapi3 JSON", fmt.Sprintf(unwrapType, `openapi3.Unmarshal (resources.FromString "a.json" "{\"openapi\": []}")`, "UnmarshalTypeError")},
		{"openapi3 YAML", `{{ (try (openapi3.Unmarshal (resources.FromString "a.yaml" "openapi: []"))).Err.Cause.DstType.Name }}`},
	} {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()
			files := `
-- hugo.toml --
baseURL = "https://example.org"
-- content/p.md --
---
title: "P"
rating: .nan
---
-- layouts/page.html --
-- layouts/home.html --
` + tc.expr
			b, err := TestE(t, files)
			b.Assert(err, qt.ErrorMatches, `(?s).*access to internal type \*?reflect\.\w+ is not allowed in templates.*`)
		})
	}
}
