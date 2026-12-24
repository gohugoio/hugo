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

import "testing"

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
func TestFrontMatterDateSourceUnderParams(t *testing.T) {
	t.Parallel()

	files := `
-- hugo.toml --
disableKinds = ['home','section','taxonomy','term','rss','sitemap','404']
[frontmatter]
date = ['myDate', 'params.prefixDate', 'date']
-- content/top.md --
+++
title = 'top'
myDate = 2020-01-01
[params]
myDate = 2019-01-01
+++
-- content/params.md --
+++
title = 'params'
[params]
myDate = 2021-01-01
+++
-- content/prefix.md --
+++
title = 'prefix'
prefixDate = 2018-01-01
[params]
prefixDate = 2022-01-01
+++
-- content/paramsdate.md --
+++
title = 'paramsdate'
[params]
date = 2023-01-01
+++
-- layouts/page.html --
{{ .Title }}|{{ .Date.Format "2006-01-02" }}|
`

	b := Test(t, files)

	b.AssertFileContent("public/top/index.html", "top|2020-01-01|")
	b.AssertFileContent("public/params/index.html", "params|2021-01-01|")
	b.AssertFileContent("public/prefix/index.html", "prefix|2022-01-01|")
	b.AssertFileContent("public/paramsdate/index.html", "paramsdate|0001-01-01|")
}
