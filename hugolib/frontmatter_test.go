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

package hugolib

import (
	"strings"
	"testing"

	qt "github.com/frankban/quicktest"
)

// Issue 10624
func TestFrontmatterPreserveDatatypesForSlices(t *testing.T) {
	t.Parallel()

	files := `
-- content/post/one.md --
---
ints: [1, 2, 3]
mixed: ["1", 2, 3]
strings: ["1", "2","3"]
---	
-- layouts/single.html --
Ints: {{ printf "%T" .Params.ints }} {{ range .Params.ints }}Int: {{ fmt.Printf "%[1]v (%[1]T)" . }}|{{ end }}
Mixed: {{ printf "%T" .Params.mixed }} {{ range .Params.mixed }}Mixed: {{ fmt.Printf "%[1]v (%[1]T)" . }}|{{ end }}
Strings: {{ printf "%T" .Params.strings }} {{ range .Params.strings }}Strings: {{ fmt.Printf "%[1]v (%[1]T)" . }}|{{ end }}
`
	b := Test(t, files)

	b.AssertFileContent("public/post/one/index.html", "Ints: []interface {} Int: 1 (uint64)|Int: 2 (uint64)|Int: 3 (uint64)|")
	b.AssertFileContent("public/post/one/index.html", "Mixed: []interface {} Mixed: 1 (string)|Mixed: 2 (uint64)|Mixed: 3 (uint64)|")
	b.AssertFileContent("public/post/one/index.html", "Strings: []string Strings: 1 (string)|Strings: 2 (string)|Strings: 3 (string)|")
}

// See issue 15849.
func TestFrontMatterDateSourceParams(t *testing.T) {
	t.Parallel()

	files := `
-- hugo.toml --
disableKinds = ['home','section','taxonomy','term','rss','sitemap','404']
[frontmatter]
CONFIG
-- content/p.md --
+++
title = 'p'
FRONTMATTER
+++
-- layouts/page.html --
{{ .Date.Format "2006-01-02" }}|{{ .PublishDate.Format "2006-01-02" }}|{{ .Lastmod.Format "2006-01-02" }}|{{ .ExpiryDate.Format "2006-01-02" }}|{{ with .Params.mydate }}{{ printf "%T" . }} {{ time.Format "2006-01-02" . }}{{ end }}|
`

	for _, tc := range []struct {
		name        string
		config      string
		frontMatter string
		want        string // Date|PublishDate|Lastmod|ExpiryDate|.Params.mydate type and value|
	}{
		{
			"top level",
			"date = ['myDate', 'date']",
			"myDate = 2020-01-01",
			"2020-01-01|2020-01-01|2020-01-01|0001-01-01|time.Time 2020-01-01|",
		},
		{
			"params",
			"date = ['myDate', 'date']",
			"[params]\nmyDate = 2021-01-01",
			"2021-01-01|2021-01-01|2021-01-01|0001-01-01|time.Time 2021-01-01|",
		},
		{
			// Moving a date source into params must not change the type of .Params.mydate.
			"params quoted",
			"date = ['myDate', 'date']",
			"[params]\nmyDate = '2021-01-01'",
			"2021-01-01|2021-01-01|2021-01-01|0001-01-01|time.Time 2021-01-01|",
		},
		{
			// Consistent with .Params.mydate.
			"params wins over top level",
			"date = ['myDate', 'date']",
			"myDate = 2020-01-01\n[params]\nmyDate = 2021-01-01",
			"2021-01-01|2021-01-01|2021-01-01|0001-01-01|time.Time 2021-01-01|",
		},
		{
			"params prefix",
			"date = ['params.myDate', 'date']",
			"[params]\nmyDate = 2021-01-01",
			"2021-01-01|2021-01-01|2021-01-01|0001-01-01|time.Time 2021-01-01|",
		},
		{
			"params prefix nested",
			"date = ['params.nested.myDate', 'date']",
			"[params.nested]\nmyDate = 2022-01-01",
			"2022-01-01|2022-01-01|2022-01-01|0001-01-01||",
		},
		{
			"params prefix predefined",
			"date = ['params.date', 'date']",
			"date = 2020-01-01\n[params]\ndate = 2023-01-01",
			"2023-01-01|2020-01-01|2020-01-01|0001-01-01||",
		},
		{
			"predefined under params ignored",
			"expiryDate = ['myExpiry', 'expiryDate']",
			"[params]\ndate = 2021-01-01\npublishDate = 2021-01-01\nlastmod = 2021-01-01\nexpiryDate = 2021-01-01\nunpublishDate = 2021-01-01",
			"0001-01-01|0001-01-01|0001-01-01|0001-01-01||",
		},
		{
			"custom expiry date under params",
			"expiryDate = ['myExpiry', 'expiryDate']",
			"[params]\nmyExpiry = 2099-01-01",
			"0001-01-01|0001-01-01|0001-01-01|2099-01-01||",
		},
	} {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()
			files := strings.NewReplacer("CONFIG", tc.config, "FRONTMATTER", tc.frontMatter).Replace(files)
			b := Test(t, files)
			b.AssertFileContent("public/p/index.html", tc.want)
		})
	}
}

// See issue 15849.
func TestFrontMatterDateSourceInvalidParamsPrefix(t *testing.T) {
	t.Parallel()

	files := `
-- hugo.toml --
[frontmatter]
date = ['params.', 'date']
`

	b, err := TestE(t, files)
	b.Assert(err, qt.ErrorMatches, `.*invalid frontmatter date source: "params." has an empty segment`)
}
