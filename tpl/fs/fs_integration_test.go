// Copyright 2026 The Hugo Authors. All rights reserved.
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

package fs_test

import (
	"testing"

	qt "github.com/frankban/quicktest"
	"github.com/gohugoio/hugo/hugolib"
)

// See issue 15837.
func TestFileExistsUnifiedFs(t *testing.T) {
	t.Parallel()

	files := `
-- hugo.toml --
theme = "mytheme"
disableKinds = ["taxonomy", "term", "rss", "sitemap"]
[[module.mounts]]
source = "static"
target = "static"
[[module.mounts]]
source = "branding"
target = "static"
[[module.mounts]]
source = "content"
target = "content"
[[module.mounts]]
source = "layouts"
target = "layouts"
-- branding/icon.svg --
<svg/>
-- static/img/logo.svg --
<svg/>
-- themes/mytheme/static/theme.css --
body {}
-- themes/mytheme/data/authors.toml --
name = "a"
-- unmounted/static/hidden.txt --
x
-- content/post.md --
---
title: Post
---
-- layouts/home.html --
mount: {{ fs.FileExists "static/icon.svg" }}
nested: {{ fs.FileExists "static/img/logo.svg" }}
leading slash: {{ fs.FileExists "/static/img/logo.svg" }}
theme: {{ fs.FileExists "static/theme.css" }}
theme data: {{ fs.FileExists "data/authors.toml" }}
content: {{ fs.FileExists "content/post.md" }}
directory: {{ fs.FileExists "static/img" }}
component: {{ fs.FileExists "static" }}
missing: {{ fs.FileExists "static/nope.txt" }}
unmounted: {{ fs.FileExists "static/hidden.txt" }}
clean: {{ fs.FileExists "static/x/../icon.svg" }}
empty: {{ fs.FileExists "" }}
`

	b := hugolib.Test(t, files)

	b.AssertFileContent("public/index.html", `
mount: true
nested: true
leading slash: true
theme: true
theme data: true
content: true
directory: true
component: true
missing: false
unmounted: false
clean: true
empty: false
`)
}

func TestFileExistsUnknownComponent(t *testing.T) {
	t.Parallel()

	for _, path := range []string{"hugo.toml", "static/../hugo.toml", "../hugo.toml"} {
		files := `
-- hugo.toml --
-- layouts/home.html --
{{ fs.FileExists "` + path + `" }}
`

		b, err := hugolib.TestE(t, files)

		b.Assert(err, qt.ErrorMatches, `(?s).*path must start with one of .*, got "hugo.toml".*`)
	}
}

func TestFileExistsStaticPerLanguageMultihost(t *testing.T) {
	t.Parallel()

	files := `
-- hugo.toml --
disableKinds = ["taxonomy", "term", "rss", "sitemap"]
defaultContentLanguage = "en"
[languages.en]
baseURL = "https://en.example.org/"
staticDir = "static_en"
[languages.fr]
baseURL = "https://fr.example.org/"
staticDir = "static_fr"
-- static_en/en.txt --
en
-- static_fr/fr.txt --
fr
-- layouts/home.html --
en: {{ fs.FileExists "static/en.txt" }}
fr: {{ fs.FileExists "static/fr.txt" }}
`

	b := hugolib.Test(t, files)

	b.AssertFileContent("public/en/index.html", "en: true\nfr: false")
	b.AssertFileContent("public/fr/index.html", "en: false\nfr: true")
}
