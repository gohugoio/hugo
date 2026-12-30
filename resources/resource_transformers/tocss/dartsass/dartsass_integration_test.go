// Copyright 2021 The Hugo Authors. All rights reserved.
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

package dartsass_test

import (
	"os"
	"path/filepath"
	"runtime"
	"strings"
	"testing"

	qt "github.com/frankban/quicktest"
	"github.com/gohugoio/hugo/common/herrors"
	"github.com/gohugoio/hugo/htesting"
	"github.com/gohugoio/hugo/hugolib"
	"github.com/gohugoio/hugo/resources/resource_transformers/tocss/dartsass"
)

func TestTransformIncludePaths(t *testing.T) {
	t.Parallel()
	if !dartsass.Supports() {
		t.Skip()
	}

	files := `
-- assets/scss/main.scss --
@import "moo";
-- node_modules/foo/_moo.scss --
@import "sub/bar";
$moolor: $barcolor;

moo {
  color: $moolor;
}
-- node_modules/foo/sub/_bar.scss --
$barcolor: #fff;
-- hugo.toml --
-- layouts/home.html --
{{ $cssOpts := (dict "includePaths" (slice "node_modules/foo") "transpiler" "dartsass" ) }}
{{ $r := resources.Get "scss/main.scss" |  toCSS $cssOpts  | minify  }}
T1: {{ $r.Content }}
	`

	b := hugolib.Test(t, files, hugolib.TestOptOsFs())

	b.AssertFileContent("public/index.html", `T1: moo{color:#fff}`)
}

// See issue 15103.
func TestTransformImportContext(t *testing.T) {
	t.Parallel()
	if !dartsass.Supports() {
		t.Skip()
	}

	files := `
-- hugo.toml --
-- assets/scss/_foo.scss --
body { color: orange; }
-- assets/scss/main.scss --
@import "foo";
@import "bar";
-- layouts/home.html --
{{ $foo := resources.FromString "foo.scss" "body { color: blue; }" }}
{{ $bar := resources.FromString "bar.scss" "@import \"baz\";\nbody { color: green; }" }}
{{ $baz := resources.FromString "baz.scss" "p { color: red; }" }}
{{ $opts := dict "transpiler" "dartsass" "outputStyle" "compressed" "importContext" (slice $foo $bar $baz) }}
{{ $r := resources.Get "scss/main.scss" | css.Sass $opts }}
T1: {{ $r.Content }}
	`

	b := hugolib.Test(t, files, hugolib.TestOptOsFs())

	// foo resolves in the import context before the assets filesystem.
	b.AssertFileContent("public/index.html", `T1: body{color:blue}p{color:red}body{color:green}`)
}

func TestTransformImportRegularCSS(t *testing.T) {
	t.Parallel()
	if !dartsass.Supports() {
		t.Skip()
	}

	files := `
-- assets/scss/_moo.scss --
$moolor: #fff;

moo {
	color: $moolor;
}
-- assets/scss/another.css --

-- assets/scss/main.scss --
@import "moo";
@import "regular.css";
@import "moo";
@import "another.css";

/* foo */
-- assets/scss/regular.css --

-- hugo.toml --
-- layouts/home.html --
{{ $r := resources.Get "scss/main.scss" |  toCSS (dict "transpiler" "dartsass")  }}
T1: {{ $r.Content | safeHTML }}

	`

	b := hugolib.Test(t, files, hugolib.TestOptOsFs())

	// Dart Sass does not follow regular CSS import, but they
	// get pulled to the top.
	b.AssertFileContent("public/index.html", `T1: @import "regular.css";
		@import "another.css";
		moo {
		  color: #fff;
		}

		moo {
		  color: #fff;
		}

		/* foo */`)
}

func TestTransformImportIndentedSASS(t *testing.T) {
	t.Parallel()
	if !dartsass.Supports() {
		t.Skip()
	}

	files := `
-- assets/scss/_moo.sass --
#main
	color: blue
-- assets/scss/main.scss --
@import "moo";

/* foo */
-- hugo.toml --
-- layouts/home.html --
{{ $r := resources.Get "scss/main.scss" |  toCSS (dict "transpiler" "dartsass")  }}
T1: {{ $r.Content | safeHTML }}

	`

	b := hugolib.Test(t, files, hugolib.TestOptOsFs())

	b.AssertFileContent("public/index.html", "T1: #main {\n  color: blue;\n}\n\n/* foo */")
}

// Issue 10592
func TestTransformImportMountedCSS(t *testing.T) {
	t.Parallel()
	if !dartsass.Supports() {
		t.Skip()
	}

	files := `
-- assets/main.scss --
@import "import-this-file.css";
@import "foo/import-this-mounted-file.css";
@import "compile-this-file";
@import "foo/compile-this-mounted-file";
a {color: main-scss;}
-- assets/_compile-this-file.css --
a {color: compile-this-file-css;}
-- assets/_import-this-file.css --
a {color: import-this-file-css;}
-- foo/_compile-this-mounted-file.css --
a {color: compile-this-mounted-file-css;}
-- foo/_import-this-mounted-file.css --
a {color: import-this-mounted-file-css;}
-- layouts/home.html --
{{- $opts := dict "transpiler" "dartsass" }}
{{- with resources.Get "main.scss" | toCSS $opts }}{{ .Content | safeHTML }}{{ end }}
-- hugo.toml --
disableKinds = ['RSS','sitemap','taxonomy','term','page','section']

[[module.mounts]]
source = 'assets'
target = 'assets'

[[module.mounts]]
source = 'foo'
target = 'assets/foo'
	`
	b := hugolib.Test(t, files, hugolib.TestOptOsFs())

	b.AssertFileContent("public/index.html", `
		@import "import-this-file.css";
		@import "foo/import-this-mounted-file.css";
		a {
			color: compile-this-file-css;
		}

		a {
			color: compile-this-mounted-file-css;
		}

		a {
			color: main-scss;
		}
	`)
}

func TestTransformThemeOverrides(t *testing.T) {
	t.Parallel()
	if !dartsass.Supports() {
		t.Skip()
	}

	files := `
-- assets/scss/components/_boo.scss --
$boolor: green;

boo {
	color: $boolor;
}
-- assets/scss/components/_moo.scss --
$moolor: #ccc;

moo {
	color: $moolor;
}
-- hugo.toml --
theme = 'mytheme'
-- layouts/home.html --
{{ $cssOpts := (dict "includePaths" (slice "node_modules/foo" ) "transpiler" "dartsass" ) }}
{{ $r := resources.Get "scss/main.scss" |  toCSS $cssOpts  | minify  }}
T1: {{ $r.Content }}
-- themes/mytheme/assets/scss/components/_boo.scss --
$boolor: orange;

boo {
	color: $boolor;
}
-- themes/mytheme/assets/scss/components/_imports.scss --
@import "moo";
@import "_boo";
@import "_zoo";
-- themes/mytheme/assets/scss/components/_moo.scss --
$moolor: #fff;

moo {
	color: $moolor;
}
-- themes/mytheme/assets/scss/components/_zoo.scss --
$zoolor: pink;

zoo {
	color: $zoolor;
}
-- themes/mytheme/assets/scss/main.scss --
@import "components/imports";
	`

	b := hugolib.Test(t, files, hugolib.TestOptOsFs())

	b.AssertFileContent("public/index.html", `T1: moo{color:#ccc}boo{color:green}zoo{color:pink}`)
}

func TestTransformLogging(t *testing.T) {
	t.Parallel()
	if !dartsass.Supports() {
		t.Skip()
	}

	files := `
-- assets/scss/main.scss --
@warn "foo";
@debug "bar";

-- hugo.toml --
disableKinds = ["term", "taxonomy", "section", "page"]
-- layouts/home.html --
{{ $cssOpts := (dict  "transpiler" "dartsass" ) }}
{{ $r := resources.Get "scss/main.scss" |  toCSS $cssOpts   }}
T1: {{ $r.Content }}
	`

	b := hugolib.Test(t, files, hugolib.TestOptOsFs(), hugolib.TestOptInfo())

	b.AssertLogMatches(`Dart Sass: foo`)
	b.AssertLogMatches(`Dart Sass: .*assets.*main.scss:1:0: bar`)
}

func TestTransformErrors(t *testing.T) {
	t.Parallel()
	if !dartsass.Supports() {
		t.Skip()
	}

	c := qt.New(t)

	const filesTemplate = `
-- hugo.toml --
-- assets/scss/components/_foo.scss --
/* comment line 1 */
$foocolor: #ccc;

foo {
	color: $foocolor;
}
-- assets/scss/main.scss --
/* comment line 1 */
/* comment line 2 */
@import "components/foo";
/* comment line 4 */

  $maincolor: #eee;

body {
	color: $maincolor;
}

-- layouts/home.html --
{{ $cssOpts := dict "transpiler" "dartsass" }}
{{ $r := resources.Get "scss/main.scss" |  toCSS $cssOpts  | minify  }}
T1: {{ $r.Content }}

	`

	c.Run("error in main", func(c *qt.C) {
		b, err := hugolib.TestE(c, strings.Replace(filesTemplate, "$maincolor: #eee;", "$maincolor #eee;", 1), hugolib.TestOptOsFs())

		b.Assert(err, qt.IsNotNil)
		b.Assert(err.Error(), qt.Contains, `main.scss:8:13":`)
		b.Assert(err.Error(), qt.Contains, `: expected ":".`)
		fileErrs := herrors.UnwrapFileErrors(err)
		b.Assert(len(fileErrs), qt.Equals, 2) // template + scss.

		templErr := fileErrs[0]
		b.Assert(templErr.ErrorContext(), qt.IsNotNil)
		b.Assert(templErr.ErrorContext().Lines, qt.DeepEquals, []string{"{{ $cssOpts := dict \"transpiler\" \"dartsass\" }}", "{{ $r := resources.Get \"scss/main.scss\" |  toCSS $cssOpts  | minify  }}", "T1: {{ $r.Content }}", "", "\t"})
		b.Assert(templErr.ErrorContext().ChromaLexer, qt.Equals, "go-html-template")

		scssErr := fileErrs[1]
		b.Assert(scssErr.ErrorContext(), qt.IsNotNil)
		b.Assert(scssErr.ErrorContext().Lines, qt.DeepEquals, []string{"  $maincolor #eee;", "", "body {", "\tcolor: $maincolor;", "}"})
		b.Assert(scssErr.ErrorContext().ChromaLexer, qt.Equals, "scss")
	})

	c.Run("error in import", func(c *qt.C) {
		b, err := hugolib.TestE(c, strings.Replace(filesTemplate, "$foocolor: #ccc;", "$foocolor #ccc;", 1), hugolib.TestOptOsFs())

		b.Assert(err, qt.IsNotNil)
		b.Assert(err.Error(), qt.Contains, `_foo.scss:2:10":`)
		b.Assert(err.Error(), qt.Contains, `: expected ":".`)
		fileErrs := herrors.UnwrapFileErrors(err)
		b.Assert(len(fileErrs), qt.Equals, 2) // template + scss.
		scssErr := fileErrs[1]
		b.Assert(scssErr.ErrorContext(), qt.IsNotNil)
		b.Assert(scssErr.ErrorContext().Lines, qt.DeepEquals, []string{"/* comment line 1 */", "$foocolor #ccc;", "", "foo {"})
		b.Assert(scssErr.ErrorContext().ChromaLexer, qt.Equals, "scss")
	})
}

func TestOptionVars(t *testing.T) {
	t.Parallel()
	if !dartsass.Supports() {
		t.Skip()
	}

	files := `
-- assets/scss/main.scss --
@use "hugo:vars";

body {
	body {
		background: url(vars.$image) no-repeat center/cover;
		font-family: vars.$font;
	  }
}

p {
	color: vars.$color1;
	font-size: vars.$font_size;
}

b {
	color: vars.$color2;
}
-- layouts/home.html --
{{ $image := "images/hero.jpg" }}
{{ $font := "Hugo's New Roman" }}
{{ $vars := dict "$color1" "blue" "$color2" "green" "font_size" "24px" "image" $image "font" $font }}
{{ $cssOpts := (dict "transpiler" "dartsass" "outputStyle" "compressed" "vars" $vars ) }}
{{ $r := resources.Get "scss/main.scss" |  toCSS $cssOpts }}
T1: {{ $r.Content }}
	`

	b := hugolib.Test(t, files, hugolib.TestOptOsFs())

	b.AssertFileContent("public/index.html", `T1: body body{background:url(images/hero.jpg) no-repeat center/cover;font-family:Hugo&#39;s New Roman}p{color:blue;font-size:24px}b{color:green}`)
}

func TestOptionVarsNestedIssue14705(t *testing.T) {
	t.Parallel()
	if !dartsass.Supports() {
		t.Skip()
	}

	files := `
-- assets/scss/main.scss --
@use "hugo:vars";
@use "hugo:vars/mobile" as mobile;

body {
	color: vars.$color1;
	font-size: vars.$font_size;
}

@media (max-width: 650px) {
	body {
		color: mobile.$color1;
		font-size: mobile.$font_size;
	}
}
-- layouts/home.html --
{{ $vars := dict
	"color1" "blue"
	"font_size" "16px"
	"mobile" (dict "color1" "red" "font_size" "12px")
}}
{{ $cssOpts := (dict "transpiler" "dartsass" "outputStyle" "compressed" "vars" $vars ) }}
{{ $r := resources.Get "scss/main.scss" |  toCSS $cssOpts }}
T1: {{ $r.Content }}
	`

	b := hugolib.Test(t, files, hugolib.TestOptOsFs())

	b.AssertFileContent("public/index.html", `T1: body{color:blue;font-size:16px}@media(max-width: 650px){body{color:red;font-size:12px}}`)
}

func TestOptionVarsNestedFromParamsIssue14705(t *testing.T) {
	t.Parallel()
	if !dartsass.Supports() {
		t.Skip()
	}

	files := `
-- hugo.toml --
[params]
[params.sassvars]
color1 = "blue"
font_size = "16px"
[params.sassvars.mobile]
color1 = "red"
font_size = "12px"
-- assets/scss/main.scss --
@use "hugo:vars";
@use "hugo:vars/mobile" as mobile;

body {
	color: vars.$color1;
	font-size: vars.$font_size;
}

@media (max-width: 650px) {
	body {
		color: mobile.$color1;
		font-size: mobile.$font_size;
	}
}
-- layouts/home.html --
{{ $vars := site.Params.sassvars }}
{{ $cssOpts := (dict "transpiler" "dartsass" "outputStyle" "compressed" "vars" $vars ) }}
{{ $r := resources.Get "scss/main.scss" |  toCSS $cssOpts }}
T1: {{ $r.Content }}
	`

	b := hugolib.Test(t, files, hugolib.TestOptOsFs())

	b.AssertFileContent("public/index.html", `T1: body{color:blue;font-size:16px}@media(max-width: 650px){body{color:red;font-size:12px}}`)
}

func TestOptionVarsParams(t *testing.T) {
	t.Parallel()
	if !dartsass.Supports() {
		t.Skip()
	}

	files := `
-- hugo.toml --
[params]
[params.sassvars]
color1 = "blue"
color2 = "green"
font_size = "24px"
image = "images/hero.jpg"
-- assets/scss/main.scss --
@use "hugo:vars";

body {
	body {
		background: url(vars.$image) no-repeat center/cover;
	  }
}

p {
	color: vars.$color1;
	font-size: vars.$font_size;
}

b {
	color: vars.$color2;
}
-- layouts/home.html --
{{ $vars := site.Params.sassvars}}
{{ $cssOpts := (dict "transpiler" "dartsass" "outputStyle" "compressed" "vars" $vars ) }}
{{ $r := resources.Get "scss/main.scss" |  toCSS $cssOpts }}
T1: {{ $r.Content }}
	`

	b := hugolib.Test(t, files, hugolib.TestOptOsFs())

	b.AssertFileContent("public/index.html", `T1: body body{background:url(images/hero.jpg) no-repeat center/cover}p{color:blue;font-size:24px}b{color:green}`)
}

func TestVarsCasting(t *testing.T) {
	t.Parallel()
	if !dartsass.Supports() {
		t.Skip()
	}

	files := `
-- hugo.toml --
disableKinds = ["term", "taxonomy", "section", "page"]

[params]
[params.sassvars]
color_hex = "#fff"
color_rgb = "rgb(255, 255, 255)"
color_hsl = "hsl(0, 0%, 100%)"
dimension = "24px"
percentage = "10%"
flex = "5fr"
name = "Hugo"
url = "https://gohugo.io"
integer = 32
float = 3.14
-- assets/scss/main.scss --
@use "hugo:vars";
@use "sass:meta";

@debug meta.type-of(vars.$color_hex);
@debug meta.type-of(vars.$color_rgb);
@debug meta.type-of(vars.$color_hsl);
@debug meta.type-of(vars.$dimension);
@debug meta.type-of(vars.$percentage);
@debug meta.type-of(vars.$flex);
@debug meta.type-of(vars.$name);
@debug meta.type-of(vars.$url);
@debug meta.type-of(vars.$not_a_number);
@debug meta.type-of(vars.$integer);
@debug meta.type-of(vars.$float);
@debug meta.type-of(vars.$a_number);
-- layouts/home.html --
{{ $vars := site.Params.sassvars}}
{{ $vars = merge $vars (dict "not_a_number" ("32xxx" | css.Quoted) "a_number" ("234" | css.Unquoted) )}}
{{ $cssOpts := (dict "transpiler" "dartsass" "vars" $vars ) }}
{{ $r := resources.Get "scss/main.scss" |  toCSS $cssOpts }}
T1: {{ $r.Content }}
		`

	b := hugolib.Test(t, files, hugolib.TestOptOsFs(), hugolib.TestOptInfo())

	b.AssertLogMatches(`Dart Sass: .*assets.*main.scss:3:0: color`)
	b.AssertLogMatches(`Dart Sass: .*assets.*main.scss:4:0: color`)
	b.AssertLogMatches(`Dart Sass: .*assets.*main.scss:5:0: color`)
	b.AssertLogMatches(`Dart Sass: .*assets.*main.scss:6:0: number`)
	b.AssertLogMatches(`Dart Sass: .*assets.*main.scss:7:0: number`)
	b.AssertLogMatches(`Dart Sass: .*assets.*main.scss:8:0: number`)
	b.AssertLogMatches(`Dart Sass: .*assets.*main.scss:9:0: string`)
	b.AssertLogMatches(`Dart Sass: .*assets.*main.scss:10:0: string`)
	b.AssertLogMatches(`Dart Sass: .*assets.*main.scss:11:0: string`)
	b.AssertLogMatches(`Dart Sass: .*assets.*main.scss:12:0: number`)
	b.AssertLogMatches(`Dart Sass: .*assets.*main.scss:13:0: number`)
	b.AssertLogMatches(`Dart Sass: .*assets.*main.scss:14:0: number`)
}

// Note: This test is more or less duplicated in both of the SCSS packages (libsass and dartsass).
func TestBootstrap(t *testing.T) {
	t.Parallel()
	if !dartsass.Supports() {
		t.Skip()
	}
	if !htesting.IsCI() {
		t.Skip("skip (slow) test in non-CI environment")
	}

	files := `
-- hugo.toml --
disableKinds = ["term", "taxonomy", "section", "page"]
[module]
[[module.imports]]
path="github.com/gohugoio/hugo-mod-bootstrap-scss/v5"
-- go.mod --
module github.com/gohugoio/tests/testHugoModules
-- assets/scss/main.scss --
@import "bootstrap/bootstrap";
-- layouts/home.html --
{{ $cssOpts := (dict "transpiler" "dartsass" ) }}
{{ $r := resources.Get "scss/main.scss" |  toCSS $cssOpts }}
Styles: {{ $r.RelPermalink }}
		`

	b := hugolib.Test(t, files, hugolib.TestOptOsFs())

	b.AssertFileContent("public/index.html", "Styles: /scss/main.css")
}

// Issue 12849
func TestDirectoryIndexes(t *testing.T) {
	t.Parallel()
	if !dartsass.Supports() {
		t.Skip()
	}

	files := `
-- hugo.toml --
disableKinds = ['page','section','rss','sitemap','taxonomy','term']

[[module.mounts]]
source = 'assets'
target = 'assets'
[[module.mounts]]
source = "miscellaneous/sass"
target = "assets/sass"
-- layouts/home.html --
{{ $opts := dict "transpiler" "dartsass" "outputStyle" "compressed" }}
{{ (resources.Get "sass/main.scss" | toCSS $opts).Content }}
-- assets/sass/main.scss --
@use "foo1"; // directory with _index file from OS file system
@use "bar1"; // directory with _index file from module mount
@use "foo2"; // directory with index file from OS file system
@use "bar2"; // directory with index file from module mount
-- assets/sass/foo1/_index.scss --
.foo1 {color: red;}
-- miscellaneous/sass/bar1/_index.scss --
.bar1 {color: blue;}
-- assets/sass/foo2/index.scss --
.foo2 {color: red;}
-- miscellaneous/sass/bar2/index.scss --
.bar2 {color: blue;}
`

	b := hugolib.Test(t, files, hugolib.TestOptOsFs())

	b.AssertFileContent("public/index.html", ".foo1{color:red}.bar1{color:blue}.foo2{color:red}.bar2{color:blue}")
}

func TestIgnoreDeprecationWarnings(t *testing.T) {
	t.Parallel()
	if !dartsass.Supports() {
		t.Skip()
	}

	files := `
-- hugo.toml --
disableKinds = ['page','section','rss','sitemap','taxonomy','term']
-- assets/scss/main.scss --
@import "moo";
-- node_modules/foo/_moo.scss --
$moolor: #fff;

moo {
  color: $moolor;
}
-- hugo.toml --
-- layouts/home.html --
{{ $cssOpts := (dict "includePaths" (slice "node_modules/foo") "transpiler" "dartsass" ) }}
{{ $r := resources.Get "scss/main.scss" |  toCSS $cssOpts  | minify  }}
T1: {{ $r.Content }}
	`

	b := hugolib.Test(t, files, hugolib.TestOptOsFs(), hugolib.TestOptWarn())
	b.AssertLogContains("Dart Sass: DEPRECATED [import]")
	b.AssertFileContent("public/index.html", `moo{color:#fff}`)

	files = strings.ReplaceAll(files, `"transpiler" "dartsass"`, `"transpiler" "dartsass" "silenceDeprecations" (slice "import")`)

	b = hugolib.Test(t, files, hugolib.TestOptOsFs(), hugolib.TestOptWarn())
	b.AssertLogContains("! Dart Sass: DEPRECATED [import]")
	b.AssertFileContent("public/index.html", `moo{color:#fff}`)
}

func TestSilenceDependencyDeprecations(t *testing.T) {
	t.Parallel()
	if !dartsass.Supports() {
		t.Skip()
	}

	files := `
-- hugo.toml --
disableKinds = ['page','rss','section','sitemap','taxonomy','term']
-- layouts/home.html --
{{ $opts := dict
  "transpiler" "dartsass"
  "outputStyle" "compressed"
  "includePaths" (slice "node_modules")
  KVPAIR
}}
{{ (resources.Get "sass/main.scss" | css.Sass $opts).Content }}
-- assets/sass/main.scss --
@use "sass:color";
@use "foo/deprecated.scss";
h3 { color: rgb(color.channel(#ccc, "red", $space: rgb), 0, 0); }
// COMMENT
-- node_modules/foo/deprecated.scss --
@use "sass:color";
h1 { color: rgb(color.channel(#eee, "red", $space: rgb), 0, 0); }
h2 { color: rgb(color.red(#ddd), 0, 0); } // deprecated
`

	expectedCSS := "h1{color:#e00}h2{color:#d00}h3{color:#c00}"

	// Do not silence dependency deprecation warnings (default).
	f := strings.ReplaceAll(files, "KVPAIR", "")
	b := hugolib.Test(t, f, hugolib.TestOptWarn(), hugolib.TestOptOsFs())
	b.AssertFileContent("public/index.html", expectedCSS)
	b.AssertLogContains(
		"WARN  Dart Sass: DEPRECATED [color-functions]",
		"color.red() is deprecated",
	)

	// Do not silence dependency deprecation warnings (explicit).
	f = strings.ReplaceAll(files, "KVPAIR", `"silenceDependencyDeprecations" false`)
	b = hugolib.Test(t, f, hugolib.TestOptWarn(), hugolib.TestOptOsFs())
	b.AssertFileContent("public/index.html", expectedCSS)
	b.AssertLogContains(
		"WARN  Dart Sass: DEPRECATED [color-functions]",
		"color.red() is deprecated",
	)

	// Silence dependency deprecation warnings.
	f = strings.ReplaceAll(files, "KVPAIR", `"silenceDependencyDeprecations" true`)
	b = hugolib.Test(t, f, hugolib.TestOptWarn(), hugolib.TestOptOsFs())
	b.AssertFileContent("public/index.html", expectedCSS)
	b.AssertLogContains("! WARN")

	// Make sure that we are not silencing non-dependency deprecation warnings.
	f = strings.ReplaceAll(files, "KVPAIR", `"silenceDependencyDeprecations" true`)
	f = strings.ReplaceAll(f, "// COMMENT", "h4 { color: rgb(0, color.green(#bbb), 0); }")
	b = hugolib.Test(t, f, hugolib.TestOptWarn(), hugolib.TestOptOsFs())
	b.AssertFileContent("public/index.html", expectedCSS+"h4{color:#0b0}")
	b.AssertLogContains(
		"WARN  Dart Sass: DEPRECATED [color-functions]",
		"color.green() is deprecated",
	)
}

// Imports not found in Hugo's file systems used to be resolved by the Sass compiler
// itself, following symlinks and with no notion of the project boundary.
func TestTransformImportOutsideProject(t *testing.T) {
	if !dartsass.Supports() {
		t.Skip()
	}
	c := qt.New(t)

	base := t.TempDir()
	secret := filepath.Join(base, "secret.scss")
	c.Assert(os.WriteFile(secret, []byte(`.pwn { content: "PWN-SECRET"; }`), 0o644), qt.IsNil)

	files := `
-- hugo.toml --
disableKinds = ["taxonomy", "term", "rss", "sitemap", "robotsTXT", "section", "page"]
theme = "mytheme"
SECURITY
-- themes/mytheme/hugo.toml --
-- themes/mytheme/assets/css/main.scss --
@import "IMPORT";
-- layouts/all.html --
{{ $css := resources.Get "css/main.scss" | css.Sass (dict "transpiler" "dartsass") }}
RESULT:<pre>{{ $css.Content }}</pre>
`

	build := func(c *qt.C, name, imp, security string) (*hugolib.IntegrationTestBuilder, error) {
		workingDir := filepath.Join(base, name)
		if htesting.SupportsSymlinks() {
			linkDir := filepath.Join(workingDir, "themes", "mytheme", "assets", "css")
			c.Assert(os.MkdirAll(linkDir, 0o755), qt.IsNil)
			c.Assert(os.Symlink(secret, filepath.Join(linkDir, "link.scss")), qt.IsNil)
		}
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

	const outsideErr = `.*"[^"]*\.scss" resolves to "[^"]*secret.scss" outside the project.*allowRead.*`

	c.Run("Relative import", func(c *qt.C) {
		_, err := build(c, "relative", "../../../../../secret", "")
		c.Assert(err, qt.ErrorMatches, outsideErr)
	})

	c.Run("Symlink in theme", func(c *qt.C) {
		htesting.SkipIfNoSymlinks(c)
		_, err := build(c, "symlink", "link", "")
		c.Assert(err, qt.ErrorMatches, outsideErr)
	})

	c.Run("Junction in theme", func(c *qt.C) {
		if runtime.GOOS != "windows" {
			c.Skip("Windows junctions")
		}
		outsideDir := filepath.Join(base, "outside")
		c.Assert(os.MkdirAll(outsideDir, 0o755), qt.IsNil)
		c.Assert(os.WriteFile(filepath.Join(outsideDir, "secret.scss"), []byte(`.pwn { content: "PWN-SECRET"; }`), 0o644), qt.IsNil)
		linkDir := filepath.Join(base, "junction", "themes", "mytheme", "assets", "css")
		c.Assert(os.MkdirAll(linkDir, 0o755), qt.IsNil)
		c.Assert(htesting.CreateJunction(outsideDir, filepath.Join(linkDir, "junc")), qt.IsNil)
		_, err := build(c, "junction", "junc/secret", "")
		c.Assert(err, qt.ErrorMatches, outsideErr)
	})

	c.Run("Absolute import", func(c *qt.C) {
		_, err := build(c, "absolute", filepath.ToSlash(filepath.Join(base, "secret")), "")
		c.Assert(err, qt.ErrorMatches, outsideErr)
	})

	c.Run("Relative import, target in allowRead", func(c *qt.C) {
		b, err := build(c, "allowed", "../../../../../secret", `
[security.node.permissions]
allowRead = [".", ".."]
`)
		c.Assert(err, qt.IsNil)
		b.AssertFileContent("public/index.html", "PWN-SECRET")
	})
}

// Issue 15405.
func TestLibSassRemoved(t *testing.T) {
	t.Parallel()

	files := `
-- hugo.toml --
disableKinds = ['page','section','rss','sitemap','taxonomy','term']
-- assets/scss/main.scss --
body { color: red; }
-- layouts/home.html --
{{ $r := resources.Get "scss/main.scss" | css.Sass (dict "transpiler" "libsass") }}
T1: {{ $r.Content }}
`

	_, err := hugolib.TestE(t, files)
	qt.Assert(t, err, qt.ErrorMatches, `(?s).*the libsass transpiler was removed in Hugo v0.170.0.*`)
}

// Issue 15405.
func TestDefaultTranspiler(t *testing.T) {
	t.Parallel()
	if !dartsass.Supports() {
		t.Skip()
	}

	files := `
-- hugo.toml --
disableKinds = ['page','section','rss','sitemap','taxonomy','term']
-- assets/scss/main.scss --
@use "sass:math";
body { width: math.div(10px, 2); }
-- layouts/home.html --
{{ $r := resources.Get "scss/main.scss" | css.Sass (dict "outputStyle" "compressed") }}
T1: {{ $r.Content }}|{{ hugo.IsExtended }}
`

	b := hugolib.Test(t, files)
	b.AssertFileContent("public/index.html", "T1: body{width:5px}|true")
}

// See issue 13003.
func TestTransformDartSassNotInstalled(t *testing.T) {
	t.Parallel()
	if dartsass.Supports() {
		t.Skip()
	}

	files := `
-- hugo.toml --
-- assets/scss/main.scss --
moo { color: #fff; }
-- layouts/home.html --
{{ (resources.Get "scss/main.scss" | css.Sass).RelPermalink }}
`

	b, err := hugolib.TestE(t, files)
	b.Assert(err, qt.ErrorMatches, `(?s).*Dart Sass not found; install it or add its location to PATH, see https://gohugo.io/functions/css/sass/#dart-sass.*`)
}

// See issue 15933.
func TestTransformImportDirectory(t *testing.T) {
	t.Parallel()
	if !dartsass.Supports() {
		t.Skip()
	}

	files := `
-- hugo.toml --
disableKinds = ['page','section','rss','sitemap','taxonomy','term']
theme = "mytheme"
-- assets/sass/_index.scss --
root { color: red; }
-- assets/sass/_foo.scss --
foo-file { color: red; }
-- assets/sass/foo/_index.scss --
foo { color: red; }
-- assets/sass/css/_index.css --
css { color: red; }
-- assets/sass/_partial/_index.scss --
partial { color: red; }
-- assets/sass/dir.dot/_index.scss --
dirdot { color: red; }
-- assets/sass/_file.dot.scss --
filedot { color: red; }
-- assets/sass/nested/_index.scss --
@forward "IMPORT";
-- themes/mytheme/assets/sass/intheme/_index.scss --
intheme { color: red; }
-- node_modules/pkg/inpkg/_index.scss --
@forward "../other/";
-- node_modules/pkg/other/_index.scss --
other { color: red; }
-- assets/sass/main.scss --
@forward "MAIN";
-- layouts/home.html --
{{ $ctx := slice (resources.FromString "inctx/_index.scss" "inctx { color: red; }") }}
{{ $opts := dict "transpiler" "dartsass" "outputStyle" "compressed" "includePaths" (slice "node_modules/pkg") "importContext" $ctx }}
{{ $r := resources.Get "sass/main.scss" | css.Sass $opts }}
T1: {{ $r.Content }}|
`

	for _, test := range []struct {
		name     string
		main     string
		nested   string
		expected string
	}{
		{"Trailing slash", "./foo/", "../foo/", "foo"},
		{"Prefer file without trailing slash", "./foo", "../foo", "foo-file"},
		{"Index in parent", "", "../", "root"},
		{"Index in parent, no trailing slash", "", "..", "root"},
		{"CSS index", "css/", "../css/", "css"},
		{"Underscore directory", "_partial", "../_partial", "partial"},
		{"Directory with dot", "dir.dot", "../dir.dot", "dirdot"},
		{"Directory with dot and trailing slash", "dir.dot/", "../dir.dot/", "dirdot"},
		{"File with dot", "file.dot", "../file.dot", "filedot"},
		{"Directory in theme", "intheme/", "../intheme/", "intheme"},
		{"Include path", "inpkg/", "inpkg/", "other"},
		{"Import context", "inctx/", "inctx/", "inctx"},
	} {
		t.Run(test.name, func(t *testing.T) {
			t.Parallel()
			run := func(main string) {
				if main == "" {
					return
				}
				f := strings.NewReplacer("MAIN", main, "IMPORT", test.nested).Replace(files)
				b := hugolib.Test(t, f, hugolib.TestOptOsFs())
				b.AssertFileContent("public/index.html", "T1: "+test.expected+"{color:red}|")
			}
			run(test.main)
			run("nested/")
			run("nested")
		})
	}

	t.Run("Trailing slash does not match file", func(t *testing.T) {
		t.Parallel()
		f := strings.NewReplacer("MAIN", "file.dot/", "IMPORT", "../foo").Replace(files)
		_, err := hugolib.TestE(t, f, hugolib.TestOptOsFs())
		qt.Assert(t, err, qt.ErrorMatches, `(?s).*Can't find stylesheet to import.*`)
	})
}
