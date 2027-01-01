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
[params.workers.analytics]
id = "G-123"
-- themes/worker/layouts/_build/publish-worker.html --
{{ $imports := slice }}{{ $chain := slice }}
{{ range $i, $r := resources.Match "workers/handlers/*.js" }}
  {{ $imports = $imports | append (printf "import h%d from '%s';" $i (strings.TrimPrefix "/" $r.Name)) }}
  {{ $chain = $chain | append (printf "(await h%d(request, env, ctx))" $i) }}
{{ end }}
{{ if not $chain }}{{ return }}{{ end }}
{{ $src := printf "%s\nexport default { async fetch(request, env, ctx) { return %s ?? env.ASSETS.fetch(request); } };" (delimit $imports "\n") (delimit $chain " ?? ") }}
{{ $opts := dict "targetPath" "_worker.js" "format" "esm" "params" site.Params.workers }}
{{ return (slice
  (resources.FromString "workers/_entry.js" $src | js.Build $opts)
  (resources.FromString ".assetsignore" "_worker.js\n")
) }}
-- themes/analytics/hugo.toml --
[params.workers.analytics]
path = "/a"
-- themes/analytics/assets/workers/handlers/analytics.js --
import { analytics } from '@params';
export default async (req) => new URL(req.url).pathname === analytics.path ? new Response(analytics.id) : undefined;
-- themes/geo/assets/workers/handlers/geo.js --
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
-- assets/workers/handlers/broken.js --
export default async ( => {
`
	b, err := hugolib.TestE(t, files, hugolib.TestOptOsFs())
	b.Assert(err, qt.ErrorMatches, `(?s).*build hook "/_build/publish-worker.*": JSBUILD.*broken\.js:1.*`)
}

func TestPublishHookWorkerRebuild(t *testing.T) {
	t.Parallel()

	b := hugolib.TestRunning(t, publishHookWorkerFiles, hugolib.TestOptOsFs())
	b.AssertFileContent("public/_worker.js", "geo-v1")

	b.EditFileReplaceAll("themes/geo/assets/workers/handlers/geo.js", "geo-v1", "geo-v2").Build()
	b.AssertFileContent("public/_worker.js", "geo-v2", "! geo-v1")

	b.AddFiles("themes/geo/assets/workers/handlers/added.js", "export default async () => new Response('added-v1');").Build()
	b.AssertFileContent("public/_worker.js", "geo-v2", "added-v1")

	b.EditFileReplaceAll("themes/worker/layouts/_build/publish-worker.html", "_worker.js\\n", "_worker.js\\n*.map\\n").Build()
	b.AssertFileContentExact("public/.assetsignore", "_worker.js\n*.map\n")

	b.AddFiles("themes/worker/layouts/_build/publish-manifest.html", `{{ return (resources.FromString "manifest.txt" "m1") }}`).Build()
	b.AssertFileContentExact("public/manifest.txt", "m1")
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
[languages.en]
baseURL = "https://en.example.org/"
[languages.nn]
baseURL = "https://nn.example.org/"
-- layouts/home.html --
Home.
-- layouts/_build/publish-manifest.html --
{{ return (resources.FromString "manifest.txt" .Language.Name) }}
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
[languages.en]
[languages.nn]
-- layouts/home.html --
Home.
-- layouts/_build/publish-a.html --
{{ return (resources.FromString "a.txt" "a project") }}
-- layouts/_build/publish-disabled.html --
-- layouts/_build/publish-c.nn.html --
{{ return (resources.FromString "c.txt" "c nn") }}
-- layouts/_build/publish-d.html --
{{ return (resources.FromString "d.txt" "d") }}
-- layouts/_build/publish-d.en.html --
{{ return (resources.FromString "d.txt" "d en") }}
-- layouts/_build/publish-multi-part.html --
{{ return (resources.FromString "multi.txt" "multi") }}
-- themes/mytheme/layouts/_build/publish-a.html --
{{ return (resources.FromString "a.txt" "a theme") }}
-- themes/mytheme/layouts/_build/publish-b.html --
{{ return (resources.FromString "b.txt" "b theme") }}
-- themes/mytheme/layouts/_build/publish-disabled.html --
{{ return (resources.FromString "disabled.txt" "theme") }}
`
	b := hugolib.Test(t, files)
	b.AssertFileContentExact("public/a.txt", "a project")
	b.AssertFileContentExact("public/b.txt", "b theme")
	b.AssertFileContentExact("public/d.txt", "d en")
	b.AssertFileContentExact("public/multi.txt", "multi")
	b.AssertFileContentExact("public/c.txt", "c nn")
	b.AssertFileExists("public/disabled.txt", false)
}

func TestPublishHookOutputFormats(t *testing.T) {
	t.Parallel()

	files := `
-- hugo.toml --
baseURL = "https://example.org/"
defaultContentLanguage = "nn"
disableKinds = ["taxonomy", "term", "sitemap"]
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
{{ return (printf "%s|%s|%s" .Language.Name site.Language.Name (index .RegularPages 0).Content) }}
-- layouts/_build/publish-a.html --
{{ return (resources.FromString "html.txt" (partial "info.html" .)) }}
-- layouts/_build/publish-a.json --
{{ return (resources.FromString "json.txt" (partial "info.html" .)) }}
-- layouts/_build/publish-a.amp.html --
{{ return (resources.FromString "amp.txt" (partial "info.html" .)) }}
-- layouts/_build/publish-a.ics --
{{ hugo.Store.Add "ics" 1 }}
{{ return (resources.FromString "ics.txt" (printf "%s %d" .Language.Name (hugo.Store.Get "ics"))) }}
-- layouts/_build/publish-a.xml --
{{ return (resources.FromString "xml.txt" .Language.Name) }}
-- layouts/_build/publish-b.html --
{{ return (resources.FromString "b.txt" "b") }}
-- layouts/_build/publish-b.nn.html --
{{ return (resources.FromString "b.txt" "b nn") }}
`
	b := hugolib.Test(t, files)

	// The default site.
	b.AssertFileContent("public/html.txt", "nn|nn|", "html-link")
	b.AssertFileContent("public/json.txt", "nn|nn|", "json-link")
	b.AssertFileContent("public/amp.txt", "nn|nn|", "html-link")
	// Two output formats with the same media type, but only one execution.
	b.AssertFileContentExact("public/ics.txt", "nn 1")
	b.AssertFileContentEquals("public/xml.txt", "nn")
	b.AssertFileContentEquals("public/b.txt", "b nn")

	// The first site with the output format enabled when the default site does not have it.
	b = hugolib.Test(t, strings.Replace(files, `defaultContentLanguage = "nn"`, `defaultContentLanguage = "en"`, 1))
	b.AssertFileContent("public/html.txt", "en|en|", "html-link")
	b.AssertFileContent("public/json.txt", "nn|nn|", "json-link")
	b.AssertFileContent("public/amp.txt", "nn|nn|", "html-link")
	b.AssertFileContentExact("public/ics.txt", "nn 1")
	b.AssertFileContentEquals("public/b.txt", "b")
}

func TestPublishHookOutputFormatNotEnabled(t *testing.T) {
	t.Parallel()

	files := `
-- hugo.toml --
theme = "mytheme"
[languages.en]
[languages.en.outputs]
home = ["html", "json"]
[languages.nn]
-- layouts/home.html --
Home.
-- layouts/home.json --
{}
-- themes/mytheme/layouts/_build/HOOK --
{{ return (resources.FromString "a.txt" "a") }}
`
	for _, hook := range []string{"publish-a.ics", "publish-a.amp.html", "publish-a.nn.json", "publish-a"} {
		t.Run(hook, func(t *testing.T) {
			files := strings.ReplaceAll(files, "HOOK", hook)
			b, err := hugolib.TestE(t, files)
			b.Assert(err, qt.ErrorMatches, `(?s).*no site matching build hook "/_build/publish-a.*" has its output format enabled.*`)

			// Disabled in project.
			b = hugolib.Test(t, files+"\n-- layouts/_build/"+hook+" --\n")
			b.AssertFileExists("public/a.txt", false)
		})
	}
}

func TestPublishHookErrors(t *testing.T) {
	t.Parallel()

	for _, test := range []struct {
		name string
		hook string
		err  string
	}{
		{"string", `{{ return "foo" }}`, `.*build hook "/_build/publish-foo.*": must return a Resource.*got string.*`},
		{"map", `{{ return (dict "a" "b") }}`, `.*unknown key "a" in map.*`},
		{"slice with string", `{{ return (slice (resources.FromString "a.txt" "a") "foo") }}`, `.*got string.*`},
		{"slice with nil", `{{ return (slice (resources.Get "nope.js")) }}`, `.*got <nil>.*`},
		{"execution", `{{ errorf "hook failed" }}`, `.*/layouts/_build/publish-foo.html:1:3.*`},
	} {
		t.Run(test.name, func(t *testing.T) {
			b, err := hugolib.TestE(t, `
-- hugo.toml --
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

func TestPublishHookTargets(t *testing.T) {
	t.Parallel()

	files := `
-- hugo.toml --
theme = "mytheme"
[build.publishTargets]
Netlify-Edge = ".netlify/v1/edge-functions"
-- layouts/home.html --
Home.
-- assets/f.js --
import { path } from '@params';
export default () => new Response(path + 'v1');
-- themes/mytheme/layouts/_build/publish-f.html --
{{ $f := resources.Get "f.js" | js.Build (dict "format" "esm" "targetPath" "sub/f.js" "params" (dict "path" "/a")) }}
{{ $target := dict "target" "Netlify-Edge" "resources" (slice $f (resources.FromString "g.js" "g")) }}
{{ return (slice $target (resources.FromString "public.txt" "p")) }}
`
	b := hugolib.TestRunning(t, files, hugolib.TestOptOsFs())
	b.AssertFileContent(".netlify/v1/edge-functions/sub/f.js", `"/a"`, "v1")
	b.AssertFileContentExact(".netlify/v1/edge-functions/g.js", "g")
	b.AssertFileContentExact("public/public.txt", "p")
	b.AssertFileExists("public/sub/f.js", false)
	b.AssertFileExists("public/g.js", false)

	b.EditFileReplaceAll("assets/f.js", "v1", "v2").Build()
	b.AssertFileContent(".netlify/v1/edge-functions/sub/f.js", "v2")
}

func TestPublishHookTargetsProjectOnly(t *testing.T) {
	t.Parallel()

	files := `
-- hugo.toml --
_merge = "deep"
theme = "mytheme"
MERGE
-- layouts/home.html --
Home.
-- themes/mytheme/hugo.toml --
[build.publishTargets]
edge = "fromtheme"
[languages.en.build.publishTargets]
edge = "fromtheme"
-- themes/mytheme/layouts/_build/publish-f.html --
{{ return (dict "target" "edge" "resources" (resources.FromString "f.js" "f")) }}
`
	for _, merge := range []string{"", "[build]\n_merge = 'deep'", "[build.publishTargets]\n_merge = 'deep'\nother = 'other'"} {
		b, err := hugolib.TestE(t, strings.Replace(files, "MERGE", merge, 1))
		b.Assert(err, qt.ErrorMatches, `(?s).*publish target "edge" not found, map it to a directory in build.publishTargets.*`)
		b.AssertFileExists("fromtheme/f.js", false)
	}
}

func TestPublishHookTargetsInvalidDir(t *testing.T) {
	t.Parallel()

	for _, dir := range []string{"", ".", "..", "../foo", "a/../../foo", "/foo", ".git/hooks", "a/.git"} {
		b, err := hugolib.TestE(t, "-- hugo.toml --\n[build.publishTargets]\nedge = '"+dir+"'\n")
		b.Assert(err, qt.ErrorMatches, `(?s).*build.publishTargets: invalid directory.*`, qt.Commentf(dir))
	}
}

func TestPublishHookTargetsErrors(t *testing.T) {
	t.Parallel()

	for _, test := range []struct {
		name string
		hook string
		err  string
	}{
		{"no target", `{{ return (dict "resources" slice) }}`, `.*target must be a non-empty string.*`},
		{"invalid resource", `{{ return (dict "target" "edge" "resources" "foo") }}`, `.*got string.*`},
		{"vcs path", `{{ return (dict "target" "edge" "resources" (resources.FromString ".git/hooks/pre-commit" "foo")) }}`, `.*invalid target path.*`},
	} {
		t.Run(test.name, func(t *testing.T) {
			b, err := hugolib.TestE(t, "-- hugo.toml --\n[build.publishTargets]\nedge = 'edge'\n-- layouts/home.html --\n-- layouts/_build/publish-f.html --\n"+test.hook)
			b.Assert(err, qt.ErrorMatches, "(?s)"+test.err)
		})
	}
}

func TestPublishHookTargetsCannotEscape(t *testing.T) {
	t.Parallel()

	files := `
-- hugo.toml --
[build.publishTargets]
edge = "a/edge"
-- layouts/home.html --
Home.
-- layouts/_build/publish-f.html --
{{ return (dict "target" "edge" "resources" (resources.FromString "../../escaped.txt" "foo")) }}
`
	b, err := hugolib.TestE(t, files, hugolib.TestOptOsFs())
	if err != nil {
		b.Assert(err, qt.ErrorMatches, "(?s).*invalid target path.*")
	}
	b.AssertFileExists("escaped.txt", false)
	b.AssertFileExists("a/escaped.txt", false)
}
