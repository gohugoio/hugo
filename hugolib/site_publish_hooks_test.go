// Copyright 2027 The Hugo Authors. All rights reserved.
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

package hugolib_test

import (
	"strings"
	"testing"

	qt "github.com/frankban/quicktest"
	"github.com/gohugoio/hugo/hugolib"
)

const publishHookWorkerFiles = `
-- hugo.toml --
baseURL = "https://example.org/"
disableKinds = ["taxonomy", "term", "rss", "sitemap"]
theme = ["worker", "analytics", "geo"]
[languages.en]
weight = 1
[languages.nn]
weight = 2
[build.hooks.publish.worker]
_merge = "deep"
[build.hooks.publish.worker.params.analytics]
id = "G-123"
-- themes/worker/layouts/_build/publish-worker.html --
{{ $imports := slice }}{{ $chain := slice }}
{{ range $i, $name := .Params.handlers }}
  {{ $imports = $imports | append (printf "import h%d from 'workers/%s.js';" $i $name) }}
  {{ $chain = $chain | append (printf "(await h%d(request, env, ctx))" $i) }}
{{ end }}
{{ if not $chain }}{{ return }}{{ end }}
{{ $src := printf "%s\nexport default { async fetch(request, env, ctx) { return %s ?? env.ASSETS.fetch(request); } };" (delimit $imports "\n") (delimit $chain " ?? ") }}
{{ $opts := dict "targetPath" "_worker.js" "format" "esm" "params" .Params }}
{{ return (slice
  (resources.FromString "workers/_entry.js" $src | js.Build $opts)
  (resources.FromString ".assetsignore" "_worker.js\n")
) }}
-- themes/worker/hugo.toml --
[build.hooks.publish.worker.params]
handlers = ["analytics", "geo"]
[build.hooks.publish.worker.params.analytics]
id = "from theme"
path = "/a"
-- themes/analytics/assets/workers/analytics.js --
import { analytics } from '@params';
export default async (req) => new URL(req.url).pathname === analytics.path ? new Response(analytics.id) : undefined;
-- themes/geo/assets/workers/geo.js --
export default async (req) => new URL(req.url).pathname === '/geo' ? new Response('geo-v1') : undefined;
-- layouts/home.html --
Home.
`

func TestPublishHookWorker(t *testing.T) {
	t.Parallel()

	b := hugolib.Test(t, publishHookWorkerFiles, hugolib.TestOptOsFs())

	b.AssertFileContentExact("public/.assetsignore", "_worker.js\n")
	b.AssertFileContent("public/_worker.js",
		`id: "G-123", path: "/a"`,
		"geo-v1",
		"?? env.ASSETS.fetch(request)",
		"stdin_default as default",
	)
	b.AssertFileExists("public/nn/_worker.js", false)
}

func TestPublishHookWorkerSyntaxError(t *testing.T) {
	t.Parallel()

	files := publishHookWorkerFiles + `
-- assets/workers/geo.js --
export default async ( => {
`
	b, err := hugolib.TestE(t, files, hugolib.TestOptOsFs())
	b.Assert(err, qt.ErrorMatches, `(?s).*build hook "/_build/publish-worker.*": JSBUILD.*geo\.js:1.*`)
}

func TestPublishHookWorkerRebuild(t *testing.T) {
	t.Parallel()

	b := hugolib.TestRunning(t, publishHookWorkerFiles, hugolib.TestOptOsFs())
	b.AssertFileContent("public/_worker.js", "geo-v1")

	b.EditFileReplaceAll("themes/geo/assets/workers/geo.js", "geo-v1", "geo-v2").Build()
	b.AssertFileContent("public/_worker.js", "geo-v2", "! geo-v1")

	b.EditFileReplaceAll("themes/worker/layouts/_build/publish-worker.html", "_worker.js\\n", "_worker.js\\n*.map\\n").Build()
	b.AssertFileContentExact("public/.assetsignore", "_worker.js\n*.map\n")

	b.AddFiles("themes/worker/layouts/_build/publish-manifest.html", `{{ return (resources.FromString "manifest.txt" "m1") }}`).Build()
	b.AssertFileExists("public/manifest.txt", false)
}

const publishHookRedirectsTemplate = `
{{ $lines := slice }}
{{ range hugo.Sites }}
  {{ range $p := .Pages }}
    {{ range .Aliases }}
      {{ $lines = $lines | append (printf "%s %s 301" . $p.RelPermalink) }}
    {{ end }}
  {{ end }}
{{ end }}
{{ with $lines }}
  {{ return (resources.FromString "_redirects" (delimit . "\n")) }}
{{ end }}
`

func TestPublishHookRedirectsMultilingual(t *testing.T) {
	t.Parallel()

	files := `
-- hugo.toml --
baseURL = "https://example.org/"
disableKinds = ["taxonomy", "term", "sitemap"]
disableAliases = true
defaultContentLanguage = "nn"
[build.hooks.publish.redirects]
[languages.en]
weight = 1
[languages.en.outputs]
home = ["rss", "html"]
[languages.nn]
weight = 2
[languages.nn.outputs]
home = ["rss", "html"]
-- content/p1.en.md --
---
title: "P1"
aliases: ["/old"]
---
-- content/p1.nn.md --
---
title: "P1"
aliases: ["/gammal"]
---
-- content/_index.en.md --
---
title: "Home"
aliases: ["/start"]
---
-- layouts/all.html --
{{ .Title }}
-- layouts/_build/publish-redirects.html --
` + publishHookRedirectsTemplate

	b := hugolib.Test(t, files)

	b.AssertFileContentExact("public/_redirects",
		"/en/old /en/p1/ 301",
		"/gammal /p1/ 301",
		"/en/start /en/ 301",
	)
}

func TestPublishHookMultihostPublishesToAllHosts(t *testing.T) {
	t.Parallel()

	files := `
-- hugo.toml --
disableKinds = ["taxonomy", "term", "rss", "sitemap"]
[build.hooks.publish.manifest]
[languages.en]
baseURL = "https://en.example.org/"
[languages.nn]
baseURL = "https://nn.example.org/"
-- layouts/home.html --
Home.
-- layouts/_build/publish-manifest.html --
{{ return (resources.FromString "manifest.txt" .Site.Language.Name) }}
`
	b := hugolib.Test(t, files)
	b.AssertFileContentExact("public/en/manifest.txt", "en")
	b.AssertFileContentExact("public/nn/manifest.txt", "en")
}

func TestPublishHookSelection(t *testing.T) {
	t.Parallel()

	files := `
-- hugo.toml --
baseURL = "https://example.org/"
disableKinds = ["taxonomy", "term", "rss", "sitemap"]
theme = "mytheme"
[build.hooks.publish]
[build.hooks.publish.a]
[build.hooks.publish.b]
[build.hooks.publish.c]
[build.hooks.publish.d]
[build.hooks.publish.Multi-Part]
[build.hooks.publish.empty]
[languages.en]
[languages.nn]
-- layouts/home.html --
Home.
-- layouts/_build/publish-a.html --
{{ return (resources.FromString "a.txt" "a project") }}
-- layouts/_build/publish-c.nn.html --
{{ return (resources.FromString "c.txt" "c nn") }}
-- layouts/_build/publish-d.html --
{{ return (resources.FromString "d.txt" "d") }}
-- layouts/_build/publish-d.en.html --
{{ return (resources.FromString "d.txt" "d en") }}
-- layouts/_build/publish-Multi-Part.html --
{{ return (resources.FromString "multi.txt" "multi") }}
-- layouts/_build/publish-empty.html --
-- layouts/_build/publish-notenabled.html --
{{ errorf "should not execute" }}
-- themes/mytheme/layouts/_build/publish-a.html --
{{ return (resources.FromString "a.txt" "a theme") }}
-- themes/mytheme/layouts/_build/publish-b.html --
{{ return (resources.FromString "b.txt" "b theme") }}
-- themes/mytheme/layouts/_build/publish-empty.html --
{{ return (resources.FromString "empty.txt" "theme") }}
`
	b := hugolib.Test(t, files)
	b.AssertFileContentExact("public/a.txt", "a project")
	b.AssertFileContentExact("public/b.txt", "b theme")
	b.AssertFileContentExact("public/c.txt", "c nn")
	b.AssertFileContentExact("public/d.txt", "d en")
	b.AssertFileContentExact("public/multi.txt", "multi")
	b.AssertFileExists("public/empty.txt", false)
}

func TestPublishHookMerge(t *testing.T) {
	t.Parallel()

	files := `
-- hugo.toml --
theme = "mytheme"
MERGE
-- layouts/home.html --
Home.
-- themes/mytheme/hugo.toml --
[build.hooks.publish.a]
publishDir = ".netlify/v1/edge-functions"
[build.hooks.publish.a.params]
id = "theme"
[build.hooks.publish.a.params.nested]
Foo = "foo theme"
[build.hooks.publish.b]
-- themes/mytheme/layouts/_build/publish-a.html --
{{ return (resources.FromString "a.txt" (printf "%s|%s|%d" .Params.id .Params.nested.foo (len .Params))) }}
-- themes/mytheme/layouts/_build/publish-b.html --
{{ return (resources.FromString "b.txt" (printf "b%d" (len .Params))) }}
`
	const filenameA = ".netlify/v1/edge-functions/a.txt"

	for _, test := range []struct {
		name  string
		merge string
		a     string
		b     bool
	}{
		{"default", "", "", false},
		{"one hook", "[build.hooks.publish.a]\n_merge = 'deep'", "theme|foo theme|2", false},
		{"one hook with params", "[build.hooks.publish.a]\n_merge = 'deep'\n[build.hooks.publish.a.params]\nid = 'project'", "project|foo theme|2", false},
		{"all hooks", "[build.hooks.publish]\n_merge = 'deep'", "theme|foo theme|2", true},
		{"all hooks with params", "[build.hooks.publish]\n_merge = 'deep'\n[build.hooks.publish.a.params]\nid = 'project'", "project|foo theme|2", true},
	} {
		t.Run(test.name, func(t *testing.T) {
			b := hugolib.Test(t, strings.Replace(files, "MERGE", test.merge, 1), hugolib.TestOptOsFs())
			if test.a == "" {
				b.AssertFileExists(filenameA, false)
			} else {
				b.AssertFileContentExact(filenameA, test.a)
			}
			b.AssertFileExists("public/a.txt", false)
			b.AssertFileExists("public/b.txt", test.b)
		})
	}
}

func TestPublishHookOutputFormats(t *testing.T) {
	t.Parallel()

	files := `
-- hugo.toml --
baseURL = "https://example.org/"
defaultContentLanguage = "nn"
disableKinds = ["taxonomy", "term", "sitemap"]
[build.hooks.publish.a]
[build.hooks.publish.b]
outputFormat = "json"
[build.hooks.publish.c]
outputFormat = "AMP"
[build.hooks.publish.d]
outputFormat = "mycal"
[build.hooks.publish.e]
outputFormat = "rss"
[languages.en]
weight = 1
[languages.nn]
weight = 2
[languages.nn.outputs]
home = ["html", "amp", "json", "calendar", "mycal", "rss"]
[outputFormats.mycal]
mediaType = "text/calendar"
baseName = "mycal"
isPlainText = true
-- content/p1.en.md --
[link](/foo)
-- content/p1.nn.md --
[link](/foo)
-- layouts/all.html --
{{ .Title }}
-- layouts/all.json --
{}
-- layouts/all.ics --
ICS
-- layouts/_markup/render-link.html --
html-link
-- layouts/_markup/render-link.json --
json-link
-- layouts/_partials/info.html --
{{ return (printf "%s|%s|%s" .Site.Language.Name site.Language.Name (index .Site.RegularPages 0).Content) }}
-- layouts/_build/publish-a.html --
{{ return (resources.FromString "html.txt" (partial "info.html" .)) }}
-- layouts/_build/publish-a.json --
{{ errorf "should not execute" }}
-- layouts/_build/publish-b.html --
{{ errorf "should not execute" }}
-- layouts/_build/publish-b.json --
{{ return (resources.FromString "json.txt" (partial "info.html" .)) }}
-- layouts/_build/publish-c.amp.html --
{{ return (resources.FromString "amp.txt" (partial "info.html" .)) }}
-- layouts/_build/publish-d.ics --
{{ return (resources.FromString "ics.txt" .Site.Language.Name) }}
-- layouts/_build/publish-e.xml --
{{ return (resources.FromString "xml.txt" .Site.Language.Name) }}
`
	b := hugolib.Test(t, files)

	// The default site.
	b.AssertFileContent("public/html.txt", "nn|nn|", "html-link")
	b.AssertFileContent("public/json.txt", "nn|nn|", "json-link")
	b.AssertFileContent("public/amp.txt", "nn|nn|", "html-link")
	b.AssertFileContentExact("public/ics.txt", "nn")
	b.AssertFileContentEquals("public/xml.txt", "nn")

	// The first site with the output format enabled when the default site does not have it.
	b = hugolib.Test(t, strings.Replace(files, `defaultContentLanguage = "nn"`, `defaultContentLanguage = "en"`, 1))
	b.AssertFileContent("public/html.txt", "en|en|", "html-link")
	b.AssertFileContent("public/json.txt", "nn|nn|", "json-link")
	b.AssertFileContent("public/amp.txt", "nn|nn|", "html-link")
	b.AssertFileContentExact("public/ics.txt", "nn")
}

func TestPublishHookNoSettingsYAML(t *testing.T) {
	t.Parallel()

	files := `
-- hugo.yaml --
build:
  hooks:
    publish:
      a:
-- layouts/home.html --
Home.
-- layouts/_build/publish-a.html --
{{ return (resources.FromString "a.txt" "a") }}
`
	b := hugolib.Test(t, files)
	b.AssertFileContentExact("public/a.txt", "a")
}

func TestPublishHookConfigErrors(t *testing.T) {
	t.Parallel()

	files := `
-- hugo.toml --
[outputs]
home = ["html", "json", "amp"]
CONFIG
-- layouts/home.html --
Home.
-- layouts/home.json --
{}
-- layouts/_build/publish-a.html --
{{ return (resources.FromString "a.txt" "a") }}
-- layouts/section/_build/publish-nested.html --
{{ return (resources.FromString "nested.txt" "nested") }}
`
	for _, test := range []struct {
		name   string
		config string
		err    string
	}{
		{"format not enabled", "[build.hooks.publish.a]\noutputFormat = 'calendar'", `build\.hooks\.publish\.a: output format "calendar" is not enabled for any site`},
		{"no template", "[build.hooks.publish.b]", `build\.hooks\.publish\.b: template layouts/_build/publish-b\.html not found`},
		{"no template in format", "[build.hooks.publish.a]\noutputFormat = 'json'", `template layouts/_build/publish-a\.json not found`},
		{"no template in format with same media type", "[build.hooks.publish.a]\noutputFormat = 'amp'", `template layouts/_build/publish-a\.amp\.html not found`},
		{"template not in root", "[build.hooks.publish.nested]", `template layouts/_build/publish-nested\.html not found`},
		{"unknown key", "[build.hooks.publish.a]\npublishdirr = 'foo'", `build\.hooks: unknown keys: .*publishdirr`},
		{"unknown hook type", "[build.hooks.foo.a]", `build\.hooks: unknown keys: .*foo`},
		{"wrong type", "[build.hooks]\npublish = 'a'", `build\.hooks: publish: .*`},
		{"wrong hook type", "[build.hooks.publish]\na = 'a'", `build\.hooks: publish\.a: .*`},
	} {
		t.Run(test.name, func(t *testing.T) {
			b, err := hugolib.TestE(t, strings.Replace(files, "CONFIG", test.config, 1))
			b.Assert(err, qt.ErrorMatches, "(?s).*"+test.err+".*")
		})
	}
}

func TestPublishHookSamePath(t *testing.T) {
	t.Parallel()

	files := `
-- hugo.toml --
[build.hooks.publish.a]
[build.hooks.publish.b]
PUBLISHDIR
-- layouts/home.html --
Home.
-- layouts/_build/publish-a.html --
{{ return (resources.FromString "_worker.js" "a") }}
-- layouts/_build/publish-b.html --
{{ return (resources.FromString "/_worker.js" "b") }}
`
	b, err := hugolib.TestE(t, strings.Replace(files, "PUBLISHDIR", "", 1))
	b.Assert(err, qt.ErrorMatches, `(?s).*build hook "/_build/publish-b.*": "_worker.js" is already published by build hook "a".*`)

	hugolib.Test(t, strings.Replace(files, "PUBLISHDIR", `publishDir = ".netlify/v1/edge-functions"`, 1))
}

func TestPublishHookErrors(t *testing.T) {
	t.Parallel()

	for _, test := range []struct {
		name string
		hook string
		err  string
	}{
		{"string", `{{ return "foo" }}`, `.*build hook "/_build/publish-foo.*": must return a Resource.*got string.*`},
		{"map", `{{ return (dict "a" "b") }}`, `.*must return a Resource.*`},
		{"slice with string", `{{ return (slice (resources.FromString "a.txt" "a") "foo") }}`, `.*got string.*`},
		{"slice with nil", `{{ return (slice (resources.Get "nope.js")) }}`, `.*got <nil>.*`},
		{"execution", `{{ errorf "hook failed" }}`, `.*/layouts/_build/publish-foo.html:1:3.*`},
	} {
		t.Run(test.name, func(t *testing.T) {
			b, err := hugolib.TestE(t, `
-- hugo.toml --
[build.hooks.publish.foo]
-- layouts/home.html --
Home.
-- layouts/_build/publish-foo.html --
`+test.hook)
			b.Assert(err, qt.ErrorMatches, "(?s)"+test.err)
		})
	}
}

func TestPublishHookCannotEscapePublishDir(t *testing.T) {
	t.Parallel()

	files := `
-- hugo.toml --
[build.hooks.publish.foo]
-- layouts/home.html --
Home.
-- layouts/_build/publish-foo.html --
{{ return (resources.FromString "../../escaped.txt" "foo") }}
`
	b, err := hugolib.TestE(t, files, hugolib.TestOptOsFs())
	b.Assert(err, qt.IsNil)
	b.AssertFileExists("escaped.txt", false)
	b.AssertFileExists("../escaped.txt", false)
	b.AssertFileExists("public/escaped.txt", true)
}

func TestPublishHookPublishDir(t *testing.T) {
	t.Parallel()

	files := `
-- hugo.toml --
[build.hooks.publish.f]
publishDir = ".netlify/v1/edge-functions/"
[build.hooks.publish.f.params]
path = "/a"
-- layouts/home.html --
Home.
-- assets/f.js --
import { path } from '@params';
export default () => new Response(path + 'v1');
-- layouts/_build/publish-f.html --
{{ $f := resources.Get "f.js" | js.Build (dict "format" "esm" "targetPath" "sub/f.js" "params" .Params) }}
{{ return (slice $f (resources.FromString "g.js" "g")) }}
`
	b := hugolib.TestRunning(t, files, hugolib.TestOptOsFs())
	b.AssertFileContent(".netlify/v1/edge-functions/sub/f.js", `"/a"`, "v1")
	b.AssertFileContentExact(".netlify/v1/edge-functions/g.js", "g")
	b.AssertFileExists("public/sub/f.js", false)
	b.AssertFileExists("public/g.js", false)

	b.EditFileReplaceAll("assets/f.js", "v1", "v2").Build()
	b.AssertFileContent(".netlify/v1/edge-functions/sub/f.js", "v2")
}

func TestPublishHookPublishDirSecurity(t *testing.T) {
	t.Parallel()

	files := `
-- hugo.toml --
_merge = "deep"
theme = "mytheme"
SECURITY
-- layouts/home.html --
Home.
-- themes/mytheme/hugo.toml --
[security]
allowPublishDir = ".*"
[build.hooks.publish.f]
publishDir = "DIR"
-- themes/mytheme/layouts/_build/publish-f.html --
{{ return (resources.FromString "f.js" "f") }}
`
	test := func(t *testing.T, dir, security, expect string) {
		t.Helper()
		files := strings.NewReplacer("DIR", dir, "SECURITY", security).Replace(files)
		b, err := hugolib.TestE(t, files, hugolib.TestOptOsFs())
		if expect == "" {
			b.Assert(err, qt.IsNil)
			b.AssertFileExists("public/f.js", false)
			b.AssertFileContentExact(dir+"/f.js", "f")
			return
		}
		b.Assert(err, qt.ErrorMatches, "(?s).*"+expect+".*", qt.Commentf(dir))
	}

	const (
		denied  = `is not whitelisted in policy "security.allowPublishDir"`
		invalid = `publish.f: invalid publishDir`
	)

	test(t, ".netlify/v1/functions", "", "")
	test(t, ".netlify/v1", "", "")
	for _, dir := range []string{".github/workflows", "layouts", ".netlify", ".netlify/v1foo", ".netlify/v1/../../layouts", "a/.netlify/v1/functions"} {
		test(t, dir, "", denied)
	}

	allowEdge := "[security]\nallowPublishDir = ['^edge/']"
	test(t, "edge/functions", allowEdge, "")
	test(t, ".netlify/v1/functions", allowEdge, denied)
	test(t, ".netlify/v1/functions", "[security]\nallowPublishDir = 'none'", denied)

	// Never allowed.
	allowAll := "[security]\nallowPublishDir = '.*'"
	for _, dir := range []string{".", "..", "../foo", "a/../../foo", "/foo", ".git/hooks", "a/.git"} {
		test(t, dir, allowAll, invalid)
	}
}

func TestPublishHookPublishDirCannotEscape(t *testing.T) {
	t.Parallel()

	files := `
-- hugo.toml --
[build.hooks.publish.f]
publishDir = ".netlify/v1/edge-functions"
-- layouts/home.html --
Home.
-- layouts/_build/publish-f.html --
{{ return (resources.FromString "FILENAME" "foo") }}
`
	b, err := hugolib.TestE(t, strings.Replace(files, "FILENAME", "../../../escaped.txt", 1), hugolib.TestOptOsFs())
	if err != nil {
		b.Assert(err, qt.ErrorMatches, "(?s).*invalid target path.*")
	}
	b.AssertFileExists("escaped.txt", false)
	b.AssertFileExists(".netlify/escaped.txt", false)

	b, err = hugolib.TestE(t, strings.Replace(files, "FILENAME", ".git/hooks/pre-commit", 1), hugolib.TestOptOsFs())
	b.Assert(err, qt.ErrorMatches, "(?s).*invalid target path.*")
}
