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

package js_test

import (
	"encoding/base64"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"testing"

	qt "github.com/frankban/quicktest"
	"github.com/gohugoio/hugo/common/paths"
	"github.com/gohugoio/hugo/htesting"
	"github.com/gohugoio/hugo/hugolib"
	"github.com/gohugoio/hugo/internal/js/esbuild"
)

func TestBuildVariants(t *testing.T) {
	c := qt.New(t)

	mainWithImport := `
-- hugo.toml --
disableKinds=["page", "section", "taxonomy", "term", "sitemap", "robotsTXT"]
disableLiveReload = true
-- assets/js/main.js --
import { hello1, hello2 } from './util1';
hello1();
hello2();
-- assets/js/util1.js --
import { hello3 } from './util2';
export function hello1() {
	return 'abcd';
}
export function hello2() {
	return hello3();
}
-- assets/js/util2.js --
export function hello3() {
	return 'efgh';
}
-- layouts/home.html --
{{ $js := resources.Get "js/main.js" | js.Build }}
JS Content:{{ $js.Content }}:End:

			`

	c.Run("Basic", func(c *qt.C) {
		b := hugolib.Test(c, mainWithImport, hugolib.TestOptOsFs())

		b.AssertFileContent("public/index.html", `abcd`)
	})

	c.Run("Edit Import", func(c *qt.C) {
		b := hugolib.Test(c, mainWithImport, hugolib.TestOptRunning(), hugolib.TestOptOsFs())

		b.AssertFileContent("public/index.html", `abcd`)
		b.EditFileReplaceFunc("assets/js/util1.js", func(s string) string { return strings.ReplaceAll(s, "abcd", "1234") }).Build()
		b.AssertFileContent("public/index.html", `1234`)
	})

	c.Run("Edit Import Nested", func(c *qt.C) {
		b := hugolib.Test(c, mainWithImport, hugolib.TestOptRunning(), hugolib.TestOptOsFs())

		b.AssertFileContent("public/index.html", `efgh`)
		b.EditFileReplaceFunc("assets/js/util2.js", func(s string) string { return strings.ReplaceAll(s, "efgh", "1234") }).Build()
		b.AssertFileContent("public/index.html", `1234`)
	})
}

// Issue #15173.
func TestBuildDataArtifacts(t *testing.T) {
	t.Parallel()

	files := `
-- hugo.toml --
baseURL = "https://example.org/"
disableKinds=["page", "section", "taxonomy", "term", "sitemap", "robotsTXT"]
-- assets/js/main.js --
import { hello } from './util';
hello();
-- assets/js/util.js --
export function hello() {
	return 'abcd';
}
-- layouts/home.html --
{{ with resources.Get "js/main.js" | js.Build (dict "minify" true "sourcemap" "external") }}
COUNT: {{ len .Data.Artifacts }}
{{ range .Data.Artifacts }}
ARTIFACT: {{ .RelPermalink }}|{{ .Permalink }}|{{ .MediaType.Type }}
{{ end }}
{{ end }}
{{ with resources.Get "js/main.js" | js.Build }}
COUNT2: {{ len .Data.Artifacts }}
{{ end }}
`

	b := hugolib.Test(t, files, hugolib.TestOptOsFs())
	b.AssertFileContent(
		"public/index.html",
		"COUNT: 1",
		"ARTIFACT: /js/main.js.map|https://example.org/js/main.js.map|application/source-map",
		"COUNT2: 0",
	)
	b.AssertFileExists("public/js/main.js.map", true)
}

func TestBuildWithModAndNpm(t *testing.T) {
	if !htesting.IsCI() {
		t.Skip("skip (relative) long running modules test when running locally")
	}

	c := qt.New(t)

	files := `
-- hugo.toml --
baseURL = "https://example.org"
disableKinds=["page", "section", "taxonomy", "term", "sitemap", "robotsTXT"]
[module]
[[module.imports]]
path="github.com/gohugoio/hugoTestProjectJSModImports"
-- go.mod --
module github.com/gohugoio/tests/testHugoModules

go 1.16

require github.com/gohugoio/hugoTestProjectJSModImports v0.10.0 // indirect
-- package.json --
{
	"dependencies": {
	"date-fns": "^2.16.1"
	}
}

`
	b := hugolib.Test(c, files, hugolib.TestOptOsFs(), hugolib.TestOptWithNpmInstall(), hugolib.TestOptWithConfig(func(cfg *hugolib.IntegrationTestConfig) {
		cfg.Verbose = true
	}))

	b.AssertFileContent("public/js/main.js", `
greeting: "greeting configured in mod2"
Hello1 from mod1: $
return "Hello2 from mod1";
var Hugo = "Rocks!";
Hello3 from mod2. Date from date-fns: ${today}
Hello from lib in the main project
Hello5 from mod2.
var myparam = "Hugo Rocks!";
shim cwd
`)

	// React JSX, verify the shimming.
	b.AssertFileContent("public/js/like.js", filepath.FromSlash(`@v0.10.0/assets/js/shims/react.js
module.exports = window.ReactDOM;
`))
}

func TestBuildWithNpm(t *testing.T) {
	if !htesting.IsCI() {
		t.Skip("skip (relative) long running modules test when running locally")
	}

	c := qt.New(t)

	files := `
-- assets/js/included.js --
console.log("included");
-- assets/js/main.js --
import "./included";
	import { toCamelCase } from "to-camel-case";

	console.log("main");
	console.log("To camel:", toCamelCase("space case"));
-- assets/js/myjsx.jsx --
import * as React from 'react'
import * as ReactDOM from 'react-dom'

	ReactDOM.render(
	<h1>Hello, world!</h1>,
	document.getElementById('root')
	);
-- assets/js/myts.ts --
function greeter(person: string) {
	return "Hello, " + person;
}
let user = [0, 1, 2];
document.body.textContent = greeter(user);
-- hugo.toml --
disablekinds = ['taxonomy', 'term', 'page']
-- content/p1.md --
Content.
-- data/hugo.toml --
slogan = "Hugo Rocks!"
-- i18n/en.yaml --
hello:
   other: "Hello"
-- i18n/fr.yaml --
hello:
   other: "Bonjour"
-- layouts/home.html --
{{ $options := dict "minify" false "externals" (slice "react" "react-dom")  "sourcemap" "linked" }}
{{ $js := resources.Get "js/main.js" | js.Build $options }}
JS:  {{ template "print" $js }}
{{ $jsx := resources.Get "js/myjsx.jsx" | js.Build $options }}
JSX: {{ template "print" $jsx }}
{{ $ts := resources.Get "js/myts.ts" | js.Build (dict "sourcemap" "inline")}}
TS: {{ template "print" $ts }}
{{ $ts2 := resources.Get "js/myts.ts" | js.Build (dict "sourcemap" "external" "TargetPath" "js/myts2.js")}}
TS2: {{ template "print" $ts2 }}
{{ define "print" }}RelPermalink: {{.RelPermalink}}|MIME: {{ .MediaType }}|Content: {{ .Content | safeJS }}{{ end }}
-- package.json --
{
	"scripts": {},

	"dependencies": {
	"to-camel-case": "1.0.0"
	}
}
`

	b := hugolib.Test(c, files, hugolib.TestOptOsFs(), hugolib.TestOptWithNpmInstall())

	b.AssertFileContent("public/js/main.js", `//# sourceMappingURL=main.js.map`)
	b.AssertFileContent("public/js/main.js.map", `"version":3`, "! ns-hugo")                                   // linked
	b.AssertFileContent("public/js/myts.js", `//# sourceMappingURL=data:application/json;base64,ewogICJ2ZXJz`) // inline
	b.AssertFileContent("public/index.html", `
		console.log(&#34;included&#34;);
		if (hasSpace.test(string))
		var React = __toESM(__require(&#34;react&#34;));
		function greeter(person) {
`)

	checkMap := func(p string, expectLen int) {
		s := b.FileContent(p)
		sources := esbuild.SourcesFromSourceMap(s)
		b.Assert(sources, qt.HasLen, expectLen)

		// Check that all source files exist.
		for _, src := range sources {
			filename, ok := paths.UrlStringToFilename(src)
			b.Assert(ok, qt.IsTrue)
			_, err := os.Stat(filename)
			b.Assert(err, qt.IsNil, qt.Commentf("src: %q", src))
		}
	}

	checkMap("public/js/main.js.map", 5)
}

func TestBuildError(t *testing.T) {
	c := qt.New(t)

	filesTemplate := `
-- hugo.toml --
disableKinds=["page", "section", "taxonomy", "term", "sitemap", "robotsTXT"]
-- assets/js/main.js --
// A comment.
import { hello1, hello2 } from './util1';
hello1();
hello2();
-- assets/js/util1.js --
/* Some
comments.
*/
import { hello3 } from './util2';
export function hello1() {
	return 'abcd';
}
export function hello2() {
	return hello3();
}
-- assets/js/util2.js --
export function hello3() {
	return 'efgh';
}
-- layouts/home.html --
{{ $js := resources.Get "js/main.js" | js.Build }}
JS Content:{{ $js.Content }}:End:

			`

	c.Run("Import from main not found", func(c *qt.C) {
		c.Parallel()
		files := strings.Replace(filesTemplate, "import { hello1, hello2 }", "import { hello1, hello2, FOOBAR }", 1)
		b, err := hugolib.TestE(c, files, hugolib.TestOptOsFs())
		b.Assert(err, qt.IsNotNil)
		b.Assert(err.Error(), qt.Contains, `main.js:2:25": No matching export`)
	})

	c.Run("Import from import not found", func(c *qt.C) {
		c.Parallel()
		files := strings.Replace(filesTemplate, "import { hello3 } from './util2';", "import { hello3, FOOBAR } from './util2';", 1)
		b, err := hugolib.TestE(c, files, hugolib.TestOptOsFs())
		b.Assert(err, qt.IsNotNil)
		b.Assert(err.Error(), qt.Contains, `util1.js:4:17": No matching export in`)
	})
}

// See issue 10527.
func TestImportHugoVsESBuild(t *testing.T) {
	c := qt.New(t)

	for _, importSrcDir := range []string{"node_modules", "assets"} {
		c.Run(importSrcDir, func(c *qt.C) {
			files := `
-- IMPORT_SRC_DIR/imp1/index.js --
console.log("IMPORT_SRC_DIR:imp1/index.js");
-- IMPORT_SRC_DIR/imp2/index.ts --
console.log("IMPORT_SRC_DIR:imp2/index.ts");
-- IMPORT_SRC_DIR/imp3/foo.ts --
console.log("IMPORT_SRC_DIR:imp3/foo.ts");
-- assets/js/main.js --
import 'imp1/index.js';
import 'imp2/index.js';
import 'imp3/foo.js';
-- layouts/home.html --
{{ $js := resources.Get "js/main.js" | js.Build }}
{{ $js.RelPermalink }}
			`

			files = strings.ReplaceAll(files, "IMPORT_SRC_DIR", importSrcDir)

			b := hugolib.Test(c, files, hugolib.TestOptOsFs())

			expected := `
IMPORT_SRC_DIR:imp1/index.js
IMPORT_SRC_DIR:imp2/index.ts
IMPORT_SRC_DIR:imp3/foo.ts
`
			expected = strings.ReplaceAll(expected, "IMPORT_SRC_DIR", importSrcDir)

			b.AssertFileContent("public/js/main.js", expected)
		})
	}
}

// See https://github.com/evanw/esbuild/issues/2745
func TestPreserveLegalComments(t *testing.T) {
	t.Parallel()

	files := `
-- assets/js/main.js --
/* @license
 * Main license.
 */
import * as foo from 'js/utils';
console.log("Hello Main");
-- assets/js/utils/index.js --
export * from './util1';
export * from './util2';
-- assets/js/utils/util1.js --
/*! License util1  */
console.log("Hello 1");
-- assets/js/utils/util2.js --
//! License util2  */
console.log("Hello 2");
-- layouts/home.html --
{{ $js := resources.Get "js/main.js" | js.Build (dict "minify" false) }}
{{ $js.RelPermalink }}
`

	b := hugolib.Test(t, files, hugolib.TestOptOsFs())

	b.AssertFileContent("public/js/main.js", `
License util1
License util2
Main license

	`)
}

// Issue #11232
func TestTypeScriptExperimentalDecorators(t *testing.T) {
	t.Parallel()
	files := `
-- hugo.toml --
disableKinds = ['RSS','sitemap','taxonomy','term']
-- tsconfig.json --
{
  "compilerOptions": {
    "experimentalDecorators": true,
  }
}
-- assets/ts/main.ts --
function addFoo(target: any) {target.prototype.foo = 'bar'}
@addFoo
class A {}
-- layouts/home.html --
{{ $opts := dict "target" "es2020" "targetPath" "js/main.js" }}
{{ (resources.Get "ts/main.ts" | js.Build $opts).Publish }}
`
	b := hugolib.Test(t, files, hugolib.TestOptOsFs())
	b.AssertFileContent("public/js/main.js", "__decorateClass")
}

// Issue 13183.
func TestExternalsInAssets(t *testing.T) {
	files := `
-- assets/js/util1.js --
export function hello1() {
	return 'abcd';
}
-- assets/js/util2.js --
export function hello2() {
	return 'efgh';
}
-- assets/js/main.js --
import { hello1 } from './util1.js';
import { hello2 } from './util2.js';

hello1();
hello2();
-- layouts/home.html --
Home.
{{ $js := resources.Get "js/main.js" | js.Build (dict "externals" (slice "./util1.js")) }}
{{ $js.Publish }}
`

	b := hugolib.Test(t, files, hugolib.TestOptOsFs())

	b.AssertFileContent("public/js/main.js", "efgh")
	b.AssertFileContent("public/js/main.js", "! abcd")
}

func TestBuildErrorStack(t *testing.T) {
	files := `
-- hugo.toml --
disableKinds=["page", "section", "taxonomy", "term", "sitemap", "robotsTXT"]
-- assets/js/main.js --
import { hello1, hello2 } from './util1';
hello1();
-- layouts/home.html --
{{ $js := resources.Get "js/main.js" | js.Build }}
JS Content:{{ $js.Content }}:End:
`

	b, err := hugolib.TestE(t, files, hugolib.TestOptOsFs())
	b.Assert(err, qt.IsNotNil)
	b.Assert(err.Error(), qt.Contains, `execute of template failed: template: home.html:2:17`)
	b.Assert(err.Error(), qt.Contains, `main.js:1:31": Could not resolve "./util1"`)
}

// ESBuild resolves imports not found in /assets on its own, following symlinks
// and with no notion of the project root.
func TestBuildImportOutsideProject(t *testing.T) {
	c := qt.New(t)

	base := t.TempDir()
	secret := filepath.Join(base, "secret.txt")
	c.Assert(os.WriteFile(secret, []byte("PWN-SECRET"), 0o644), qt.IsNil)

	files := `
-- hugo.toml --
disableKinds = ["taxonomy", "term", "rss", "sitemap", "robotsTXT", "section", "page"]
theme = "mytheme"
SECURITY
-- themes/mytheme/hugo.toml --
-- themes/mytheme/assets/js/main.js --
import secret from "IMPORT";
import { helper } from "./helper.js";
console.log(secret, helper);
-- themes/mytheme/assets/js/helper.js --
export const helper = "LOCAL-HELPER-OK";
-- layouts/all.html --
{{ $js := resources.Get "js/main.js" | js.Build }}
RESULT:<pre>{{ $js.Content }}</pre>
`

	build := func(c *qt.C, workingDir, imp, security string) (*hugolib.IntegrationTestBuilder, error) {
		f := strings.ReplaceAll(files, "IMPORT", imp)
		f = strings.ReplaceAll(f, "SECURITY", security)
		return hugolib.NewIntegrationTestBuilder(
			hugolib.IntegrationTestConfig{
				T:           c,
				TxtarString: f,
				NeedsOsFS:   true,
				WorkingDir:  workingDir,
			},
		).BuildE()
	}

	const outsideErr = `.*"[^"]*" resolves to "[^"]*secret.txt" outside the project.*allowRead.*`

	c.Run("Relative import", func(c *qt.C) {
		_, err := build(c, filepath.Join(base, "relative"), "../secret.txt", "")
		c.Assert(err, qt.ErrorMatches, outsideErr)
	})

	c.Run("Symlink in theme", func(c *qt.C) {
		htesting.SkipIfNoSymlinks(c)
		workingDir := filepath.Join(base, "symlink")
		linkDir := filepath.Join(workingDir, "themes", "mytheme", "assets", "link")
		c.Assert(os.MkdirAll(linkDir, 0o755), qt.IsNil)
		c.Assert(os.Symlink(secret, filepath.Join(linkDir, "cred.txt")), qt.IsNil)
		_, err := build(c, workingDir, "./themes/mytheme/assets/link/cred.txt", "")
		c.Assert(err, qt.ErrorMatches, outsideErr)
	})

	c.Run("Relative import, target in allowRead", func(c *qt.C) {
		b, err := build(c, filepath.Join(base, "allowed"), "../secret.txt", `
[security.node.permissions]
allowRead = [".", ".."]
`)
		c.Assert(err, qt.IsNil)
		b.AssertFileContent("public/index.html", "PWN-SECRET", "LOCAL-HELPER-OK")
	})
}

// ESBuild reads the source map in sourceMappingURL and the sources listed in it on its own.
func TestBuildSourceMappingURLOutsideProject(t *testing.T) {
	c := qt.New(t)

	base := t.TempDir()
	secret := filepath.Join(base, "secret.txt")
	c.Assert(os.WriteFile(secret, []byte("PWN-SECRET"), 0o644), qt.IsNil)
	outsideMap := filepath.Join(base, "outside.map")
	c.Assert(os.WriteFile(outsideMap, []byte(`{"version":3,"sources":["a.ts"],"sourcesContent":["PWN-SECRET"],"mappings":"AAAA","names":[]}`), 0o644), qt.IsNil)

	fileURL := func(filename string) string {
		return "file://" + paths.AddLeadingSlash(filepath.ToSlash(filename))
	}
	secretURL := fileURL(secret)
	sourceMap := func(source string) string {
		return `{"version":3,"sources":["` + source + `"],"mappings":"AAAA","names":[]}`
	}
	dataURL := func(mimeType, s string) string {
		return "data:" + mimeType + ";base64," + base64.StdEncoding.EncodeToString([]byte(s))
	}
	secretMapURL := dataURL("application/json", sourceMap(secretURL))
	jsComment := func(u string) string { return "\n//# sourceMappingURL=" + u + "\n" }
	cssComment := func(u string) string { return "\n/*# sourceMappingURL=" + u + " */\n" }

	const (
		themeMap  = "themes/mytheme/assets/main.map"
		homeJS    = `{{ (resources.Get "main.js" | js.Build (dict "sourceMap" "SOURCEMAP")).Publish }}`
		homeCSS   = `{{ (resources.Get "main.css" | css.Build (dict "sourceMap" "SOURCEMAP")).Publish }}`
		homeVars  = `{{ (resources.Get "main.css" | css.Build (dict "sourceMap" "SOURCEMAP" "vars" (dict "a" "VARS"))).Publish }}`
		homeNoSC  = `{{ (resources.Get "main.js" | js.Build (dict "sourceMap" "SOURCEMAP" "sourcesContent" false)).Publish }}`
		homeBatch = `{{ $b := js.Batch "b" }}{{ $b.Config.SetOptions (dict "sourceMap" "SOURCEMAP") }}{{ with $b.Group "g" }}{{ with .Script "s" }}{{ .SetOptions (dict "resource" (resources.Get "main.js")) }}{{ end }}{{ end }}{{ with $b.Build }}{{ range .Groups }}{{ range . }}{{ .Publish }}{{ end }}{{ end }}{{ end }}`
		js        = "console.log(1);"
		css       = "a { color: red }"
		mainJS    = "themes/mytheme/assets/main.js"
		mainCSS   = "themes/mytheme/assets/main.css"
	)

	build := func(c *qt.C, sourceMap, security, home string, files map[string]string) (string, error) {
		var sb strings.Builder
		fmt.Fprintf(&sb, "-- hugo.toml --\ndisableKinds = [\"taxonomy\", \"term\", \"rss\", \"sitemap\", \"robotsTXT\", \"section\", \"page\"]\ntheme = \"mytheme\"\n%s\n", security)
		fmt.Fprintf(&sb, "-- themes/mytheme/layouts/home.html --\n%s\n", strings.ReplaceAll(home, "SOURCEMAP", sourceMap))
		for name, content := range files {
			fmt.Fprintf(&sb, "-- %s --\n%s\n", name, content)
		}
		workingDir, err := os.MkdirTemp(base, "site")
		c.Assert(err, qt.IsNil)
		_, err = hugolib.NewIntegrationTestBuilder(
			hugolib.IntegrationTestConfig{
				T:           c,
				TxtarString: sb.String(),
				NeedsOsFS:   true,
				WorkingDir:  workingDir,
			},
		).BuildE()

		var published strings.Builder
		c.Assert(filepath.WalkDir(filepath.Join(workingDir, "public"), func(p string, d os.DirEntry, err error) error {
			if err != nil || d.IsDir() {
				return nil
			}
			b, err := os.ReadFile(p)
			c.Assert(err, qt.IsNil)
			s := string(b)
			published.WriteString(s)
			const inlinePrefix = "sourceMappingURL=data:application/json;base64,"
			if i := strings.LastIndex(s, inlinePrefix); i != -1 {
				b, err := base64.StdEncoding.DecodeString(strings.Fields(s[i+len(inlinePrefix):])[0])
				c.Assert(err, qt.IsNil)
				published.Write(b)
			}
			return nil
		}), qt.IsNil)
		return published.String(), err
	}

	for _, test := range []struct {
		name  string
		home  string
		files map[string]string
	}{
		{"js, absolute source", homeJS, map[string]string{mainJS: js + jsComment(themeMap), themeMap: sourceMap(filepath.ToSlash(secret))}},
		{"js, relative source", homeJS, map[string]string{mainJS: js + jsComment(themeMap), themeMap: sourceMap("../../../../secret.txt")}},
		{"js, source URL", homeJS, map[string]string{mainJS: js + jsComment(themeMap), themeMap: sourceMap(secretURL)}},
		{"js, sourceRoot", homeJS, map[string]string{mainJS: js + jsComment(themeMap), themeMap: `{"version":3,"sourceRoot":"../../../ignored","sources":["../secret.txt"],"mappings":"AAAA","names":[]}`}},
		{"js, repeated key", homeJS, map[string]string{mainJS: js + jsComment(themeMap), themeMap: `{"version":3,"sources":["` + secretURL + `"],"Sources":["a.ts"],"sourcesContent":["a"],"sourcesContent":[null],"mappings":"AAAA","names":[]}`}},
		{"js, sections", homeJS, map[string]string{mainJS: js + jsComment(themeMap), themeMap: `{"version":3,"sections":[{"offset":{"line":0,"column":0},"map":` + sourceMap(secretURL) + `}]}`}},
		{"js, map outside", homeJS, map[string]string{mainJS: js + jsComment(fileURL(outsideMap))}},
		{"js, relative map outside", homeJS, map[string]string{mainJS: js + jsComment("../outside.map")}},
		{"js, map outside, localhost without scheme", homeJS, map[string]string{mainJS: js + jsComment(strings.TrimPrefix(strings.Replace(fileURL(outsideMap), "file://", "file://localhost", 1), "file:"))}},
		{"js, map outside, sourcesContent false", homeNoSC, map[string]string{mainJS: js + jsComment(fileURL(outsideMap))}},
		{"js, data URL", homeJS, map[string]string{mainJS: js + jsComment(secretMapURL)}},
		{"js, no-break space", homeJS, map[string]string{mainJS: js + jsComment(secretMapURL+"\u00a0a")}},
		{"js, block comment", homeJS, map[string]string{mainJS: js + "\n/*@ sourceMappingURL=" + secretMapURL + "*/"}},
		{"js, multiline block comment", homeJS, map[string]string{mainJS: js + "\n/*# sourceMappingURL=" + secretMapURL[:60] + "\n" + secretMapURL[60:] + "*/"}},
		{"js, imported from assets", homeJS, map[string]string{mainJS: `import "./foo.js";`, "themes/mytheme/assets/foo.js": js + jsComment(secretMapURL)}},
		{"js, imported from node_modules", homeJS, map[string]string{mainJS: `import "foo";`, "node_modules/foo/index.js": js + jsComment("index.js.map"), "node_modules/foo/index.js.map": sourceMap("../../../secret.txt")}},
		{"js, imported data URL", homeJS, map[string]string{mainJS: `import "` + dataURL("text/javascript", js+jsComment(secretMapURL)) + `";`}},
		{"js.Batch", homeBatch, map[string]string{mainJS: js + jsComment(secretMapURL)}},
		{"css", homeCSS, map[string]string{mainCSS: css + cssComment(themeMap), themeMap: sourceMap(secretURL)}},
		{"css, nested pragma", homeCSS, map[string]string{mainCSS: css + "\n//# sourceMappingURL=/*# sourceMappingURL=" + secretMapURL + "*/"}},
		{"css, imported data URL", homeCSS, map[string]string{mainCSS: `@import "` + dataURL("text/css", css+cssComment(secretMapURL)) + `";`}},
		{"css, vars", strings.ReplaceAll(homeVars, "VARS", "red;}/*# sourceMappingURL="+secretMapURL+" */b{color:red"), map[string]string{mainCSS: `@import "hugo:vars";`}},
	} {
		c.Run(test.name, func(c *qt.C) {
			for _, sourceMap := range []string{"inline", "linked"} {
				published, err := build(c, sourceMap, "", test.home, test.files)
				c.Check(err, qt.ErrorMatches, `(?s).*outside the project.*allowRead.*`)
				c.Check(published, qt.Not(qt.Contains), "PWN-SECRET")
			}
		})
	}

	c.Run("allowRead", func(c *qt.C) {
		published, err := build(c, "inline", "[security.node.permissions]\nallowRead = [\".\", \"..\"]", homeJS, map[string]string{mainJS: js + jsComment(secretMapURL)})
		c.Assert(err, qt.IsNil)
		c.Assert(published, qt.Contains, "PWN-SECRET")
	})

	c.Run("Source maps disabled", func(c *qt.C) {
		published, err := build(c, "none", "", homeJS, map[string]string{mainJS: js + jsComment(secretMapURL)})
		c.Assert(err, qt.IsNil)
		c.Assert(published, qt.Not(qt.Contains), "PWN-SECRET")
	})

	c.Run("Inside project", func(c *qt.C) {
		published, err := build(c, "inline", "", homeJS, map[string]string{
			mainJS:                          `import "foo"; import "bar"; import "baz";`,
			"node_modules/foo/index.js":     js + jsComment("index.js.map"),
			"node_modules/foo/index.js.map": sourceMap("index.ts"),
			"node_modules/foo/index.ts":     "FOO-TS",
			// Has sourcesContent, so the file isn't read.
			"node_modules/bar/index.js":     js + jsComment("index.js.map"),
			"node_modules/bar/index.js.map": `{"version":3,"sources":["` + secretURL + `"],"sourcesContent":["BAR-TS"],"mappings":"AAAA","names":[]}`,
			// Missing source and a pragma in a string literal.
			"node_modules/baz/index.js":     `console.log("/*# sourceMappingURL=data:application/json;base64,".concat("a"));` + jsComment("index.js.map"),
			"node_modules/baz/index.js.map": sourceMap("../../../missing/index.ts"),
		})
		c.Assert(err, qt.IsNil)
		c.Assert(published, qt.Contains, "FOO-TS")
		c.Assert(published, qt.Contains, "BAR-TS")
		c.Assert(published, qt.Contains, "missing/index.ts")
		c.Assert(published, qt.Not(qt.Contains), "PWN-SECRET")
	})
}

// See issue 15435.
func TestBuildCharset(t *testing.T) {
	t.Parallel()

	files := `
-- assets/js/main.js --
console.log("日本語");
-- assets/css/main.css --
p::before { content: "日本語"; }
-- layouts/home.html --
{{ resources.Get "js/main.js" | js.Build (dict "targetPath" "js/ascii.js") | resources.Publish }}
{{ resources.Get "js/main.js" | js.Build (dict "targetPath" "js/utf8.js" "charset" "utf8") | resources.Publish }}
{{ resources.Get "css/main.css" | css.Build (dict "targetPath" "css/ascii.css") | resources.Publish }}
{{ resources.Get "css/main.css" | css.Build (dict "targetPath" "css/utf8.css" "charset" "utf8") | resources.Publish }}
`

	b := hugolib.Test(t, files, hugolib.TestOptOsFs())

	b.AssertFileContent("public/js/ascii.js", "! 日本語")
	b.AssertFileContent("public/js/utf8.js", `"日本語"`)
	b.AssertFileContent("public/css/ascii.css", "! 日本語")
	b.AssertFileContent("public/css/utf8.css", `"日本語"`)

	files = strings.Replace(files, `"charset" "utf8"`, `"charset" "foo"`, 1)
	_, err := hugolib.TestE(t, files, hugolib.TestOptOsFs())
	b.Assert(err, qt.ErrorMatches, `.*unsupported charset: "foo".*`)
}

// Issue 15481.
func TestBuildBrowserDisabledModuleExtensionless(t *testing.T) {
	t.Parallel()

	files := `
-- hugo.toml --
disableKinds = ["taxonomy", "term", "rss", "sitemap", "robotsTXT", "section", "page"]
-- assets/main.js --
import value from "browser-disabled-repro";
console.log(value);
-- node_modules/browser-disabled-repro/package.json --
{
  "name": "browser-disabled-repro",
  "version": "1.0.0",
  "main": "index.js",
  "browser": {
    "./util.inspect.js": false
  }
}
-- node_modules/browser-disabled-repro/index.js --
module.exports = require("./util.inspect");
-- node_modules/browser-disabled-repro/util.inspect.js --
module.exports = "EXCLUDED-FROM-BROWSER";
-- layouts/home.html --
{{ $js := resources.Get "main.js" | js.Build }}
JS Content:{{ $js.Content }}:End:
`

	b := hugolib.Test(t, files, hugolib.TestOptOsFs())
	b.AssertFileContent("public/index.html", "(disabled):node_modules/browser-disabled-repro/util.inspect", "! EXCLUDED-FROM-BROWSER")
}
