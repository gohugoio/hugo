package output_test

import (
	"testing"

	"github.com/gohugoio/hugo/hugolib"
)

func TestCanonical(t *testing.T) {
	t.Parallel()

	files := `
-- hugo.toml --
[outputs]
 home = ["notcanonical", "html", "rss"]

[outputFormats]
[outputFormats.notcanonical]
mediaType = 'text/html'
path = 'not'
isHTML = true
-- layouts/all.html --
All. Canonical: {{ .OutputFormats.Canonical.RelPermalink }}.
`

	b := hugolib.Test(t, files)

	b.AssertFileContent("public/not/index.html", "All. Canonical: /.")
	b.AssertFileContent("public/index.html", "All. Canonical: /.")
}

func TestBuiltinOutputFormatsUseConfiguredMediaTypes(t *testing.T) {
	t.Parallel()

	files := `
-- hugo.toml --
baseURL = "https://example.org/"
enableRobotsTXT = true
disableKinds = ["taxonomy", "term"]
[mediaTypes."text/html"]
suffixes = ["htm", "html"]
[mediaTypes."application/rss+xml"]
suffixes = ["rss"]
[mediaTypes."application/xml"]
suffixes = ["foo", "xml"]
[mediaTypes."text/plain"]
suffixes = ["text", "txt"]
[mediaTypes."text/css"]
suffixes = ["pcss", "css"]
-- assets/main.css --
body { color: red; }
-- content/p.md --
---
title: P
aliases: [/old/]
---
-- layouts/all.html --
{{ .RelPermalink }}|
{{ with resources.Get "main.css" | css.Build }}{{ .RelPermalink }}|{{ .MediaType }}|{{ end }}
-- layouts/404.html --
404.
`

	b := hugolib.Test(t, files, hugolib.TestOptWithOSFs())

	b.AssertFileContent("public/p/index.htm", "/p/index.htm|", "/main.pcss|text/css|")
	b.AssertFileContent("public/old/index.htm", "/p/index.htm")
	b.AssertFileContent("public/index.rss", "<rss")
	b.AssertFileExists("public/p/index.html", false)
	b.AssertFileExists("public/index.xml", false)

	// These have well-known filenames that should not change.
	b.AssertFileExists("public/404.html", true)
	b.AssertFileExists("public/robots.txt", true)
	b.AssertFileExists("public/sitemap.xml", true)
}

// Templates must still be found when the suffix in their filename is no longer
// one of the configured suffixes.
func TestBuiltinMediaTypesWithoutBuiltinSuffixes(t *testing.T) {
	t.Parallel()

	files := `
-- hugo.toml --
baseURL = "https://example.org/"
enableRobotsTXT = true
disableKinds = ["taxonomy", "term"]
[mediaTypes."text/html"]
suffixes = ["htm"]
[mediaTypes."application/rss+xml"]
suffixes = ["rss"]
[mediaTypes."application/xml"]
suffixes = ["foo"]
[mediaTypes."text/plain"]
suffixes = ["text"]
-- content/p.md --
---
title: P
aliases: [/old/]
---
-- content/s1/_index.md --
-- content/s2/_index.md --
-- layouts/all.html --
All. {{ partial "foo.html" . }}|
-- layouts/_partials/foo.html --
{{ .RelPermalink }}
-- layouts/s1/rss.xml --
Custom RSS s1.
-- layouts/s2/section.xml --
Custom RSS s2.
`

	b := hugolib.Test(t, files)

	b.AssertFileContent("public/p/index.htm", "All. /p/index.htm|")
	b.AssertFileContent("public/old/index.htm", "/p/index.htm")
	b.AssertFileContent("public/index.rss", "<rss")
	b.AssertFileContent("public/s1/index.rss", "Custom RSS s1.")
	b.AssertFileContent("public/s2/index.rss", "Custom RSS s2.")
	b.AssertFileExists("public/robots.txt", true)
	b.AssertFileExists("public/sitemap.xml", true)
}
