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
	"testing"
)

func TestMinifyPublisher(t *testing.T) {
	t.Parallel()

	files := `
-- hugo.toml --
baseURL = "https://example.org/"
[minify]
minifyOutput = true
-- layouts/home.html --
<!DOCTYPE html>
<html lang="en">
<head>
	<meta charset="utf-8">
	<title>HTML5 boilerplate – all you really need…</title>
	<link rel="stylesheet" href="css/style.css">
	<!--[if IE]>
		<script src="http://html5shiv.googlecode.com/svn/trunk/html5.js"></script>
	<![endif]-->
</head>

<body id="home">

	<h1>{{ .Title }}</h1>
	<p>{{ .Permalink }}</p>

</body>
</html>
`
	b := Test(t, files)

	// Check minification
	// HTML
	b.AssertFileContent("public/index.html", "<!doctype html>")

	// RSS
	b.AssertFileContent("public/index.xml", "<?xml version=\"1.0\" encoding=\"utf-8\" standalone=\"yes\"?><rss version=\"2.0\" xmlns:atom=\"http://www.w3.org/2005/Atom\"><channel><title/><link>https://example.org/</link>")

	// Sitemap
	b.AssertFileContent("public/sitemap.xml", "<?xml version=\"1.0\" encoding=\"utf-8\" standalone=\"yes\"?><urlset xmlns=\"http://www.sitemaps.org/schemas/sitemap/0.9\" xmlns:xhtml=\"http://www.w3.org/1999/xhtml\"><url><loc>h")
}

func TestMinifyPublisherMyMinify(t *testing.T) {
	t.Parallel()

	files := `
-- hugo.toml --
baseURL = "https://example.org/"
[minify]
minifyOutput = true
minifier = "myminify"
-- assets/app.css --
body {
  color: #ff0000;
  margin: 0px;
}
-- assets/app.js --
const x = 1;
console.log(x);
-- assets/data.json --
{
  "hello": "world"
}
-- layouts/home.html --
{{- $css := resources.Get "app.css" | minify -}}
{{- $js := resources.Get "app.js" | minify -}}
{{- $json := resources.Get "data.json" | minify -}}
<!DOCTYPE html>
<html lang="en">
  <head>
    <meta charset="utf-8">
    <title>
      Hugo   MyMinify   Test
    </title>
    <link rel="stylesheet" href="{{ $css.RelPermalink }}">
    <script src="{{ $js.RelPermalink }}"></script>
    <link rel="alternate" href="{{ $json.RelPermalink }}">
    <style>
      body {
        color: #ff0000;
        margin: 0px;
      }
    </style>
    <script>
      const greeting = "hello";
      console.log(greeting);
    </script>
    <script type="application/ld+json">
      {
        "@context": "https://schema.org",
        "@type": "WebSite",
        "name": "Example"
      }
    </script>
  </head>
  <body>
    <!-- strip me -->
    <main>
      <p>Hello <strong>world</strong>!</p>
      <svg viewBox="0 0 10 10"  >
        <path d="M0 0 L10 10" />
        <text>  keep  text  </text>
      </svg>
    </main>
  </body>
</html>
`
	b := Test(t, files)

	b.AssertFileContent("public/index.html",
		`<!DOCTYPE html><html lang="en"><head><meta charset="utf-8"><title>Hugo MyMinify Test</title>`,
		`<link rel="stylesheet" href="/app.min.css">`,
		`<script src="/app.min.js"></script>`,
		`<style>body{color:red;margin:0}</style>`,
		`<script>const greeting="hello";console.log(greeting);</script>`,
		`<script type="application/ld+json">{"@context":"https://schema.org","@type":"WebSite","name":"Example"}</script>`,
		`<main><p>Hello <strong>world</strong>!</p><svg viewBox="0 0 10 10"><path d="M0 0 L10 10"/><text>  keep  text  </text></svg></main>`,
	)
	b.AssertFileContentExact("public/app.min.css", `body{color:red;margin:0}`)
	b.AssertFileContentExact("public/app.min.js", `const x=1;console.log(1);`)
	b.AssertFileContentExact("public/data.min.json", `{"hello":"world"}`)
}
