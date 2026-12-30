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

// See issue 15924.
func TestFrontMatterDateSourceCascadeParams(t *testing.T) {
	t.Parallel()

	files := `
-- hugo.yaml --
disableKinds:
  - rss
  - section
  - sitemap
  - taxonomy
  - term
frontmatter:
  date:
    - params.date
    - myDate
  publishDate:
    - params.myPublishDate
cascade:
  - params:
      date: 2000-12-31T09:30:01-08:00
      myPublishDate: 2001-12-31T09:30:01-08:00
    target:
      path: /s1/p1
  - params:
      date: 2008-12-31T09:30:01-08:00
      myPublishDate: 2009-12-31T09:30:01-08:00
    target:
      path: /s1/p5
  - params:
      date: 1966-12-31T09:30:01-08:00
      myPublishDate: 1967-12-31T09:30:01-08:00
    target:
      path: /s1/p6
  - params:
      date: 1970-12-31T09:30:01-08:00
      myPublishDate: 1971-12-31T09:30:01-08:00
    target:
      path: /s1/p7
-- content/s1/_index.md --
---
title: s1
date: 2010-12-31T09:30:01-08:00
cascade:
  - params:
      date: 2006-12-31T09:30:01-08:00
      myPublishDate: 2007-12-31T09:30:01-08:00
    target:
      path: /s1/p4
  - params:
      date: 2010-12-31T09:30:01-08:00
      myPublishDate: 2011-12-31T09:30:01-08:00
    target:
      path: /s1/p6
  - params:
      date: 1972-12-31T09:30:01-08:00
      myPublishDate: 1973-12-31T09:30:01-08:00
    target:
      path: /s1/p7
---
-- content/s1/p1.md --
---
title: p1
date: 1964-12-31T09:30:01-08:00
publishDate: 1965-12-31T09:30:01-08:00
---
-- content/s1/p2.md --
---
title: p2
myDate: 2002-12-31T09:30:01-08:00
myPublishDate: 2003-12-31T09:30:01-08:00
---
-- content/s1/p3.md --
---
title: p3
params:
  date: 2004-12-31T09:30:01-08:00
  myPublishDate: 2005-12-31T09:30:01-08:00
---
-- content/s1/p4.md --
---
title: p4
---
-- content/s1/p5.md --
---
title: p5
---
-- content/s1/p6.md --
---
title: p6
date: 1968-12-31T09:30:01-08:00
publishDate: 1969-12-31T09:30:01-08:00
---
-- content/s1/p7.md --
---
title: p7
date: 1974-12-31T09:30:01-08:00
publishDate: 1975-12-31T09:30:01-08:00
params:
  date: 2012-12-31T09:30:01-08:00
  myPublishDate: 2013-12-31T09:30:01-08:00
---
-- content/s2/_index.md --
+++
title = 's2'
[cascade.params]
date = 2014-12-31T09:30:01-08:00
myPublishDate = 2015-12-31T09:30:01-08:00
[cascade.target]
path = '/s2/p8'
+++
-- content/s2/p8.md --
+++
title = 'p8'
+++
-- layouts/home.html --
{{ range site.RegularPages.ByTitle }}
{{ .Title }}|Date: {{ .Date.Format "2006-01-02" }}|PublishDate: {{ .PublishDate.Format "2006-01-02" }}|
{{ end }}
-- layouts/page.html --
{{ .Title }}
`

	b := Test(t, files)

	b.AssertFileContent("public/index.html", `
# Site cascade wins over top level.
p1|Date: 2000-12-31|PublishDate: 2001-12-31|
# Top level, custom names.
p2|Date: 2002-12-31|PublishDate: 2003-12-31|
# Page params.
p3|Date: 2004-12-31|PublishDate: 2005-12-31|
# Section cascade.
p4|Date: 2006-12-31|PublishDate: 2007-12-31|
# Site cascade.
p5|Date: 2008-12-31|PublishDate: 2009-12-31|
# Section cascade wins over site cascade and top level.
p6|Date: 2010-12-31|PublishDate: 2011-12-31|
# Page params win over cascades and top level.
p7|Date: 2012-12-31|PublishDate: 2013-12-31|
# Section cascade, TOML dates.
p8|Date: 2014-12-31|PublishDate: 2015-12-31|
`)
}

// See issue 15924.
func TestFrontMatterDateSourceNestedReplacedByParams(t *testing.T) {
	t.Parallel()

	files := `
-- hugo.yaml --
disableKinds: [rss, section, sitemap, taxonomy, term]
frontmatter:
  date:
    - params.nested.myDate
    - date
cascade:
  params:
    nested:
      myDate: 2001-01-01
  target:
    path: '{/p1,/p2,/p3}'
-- content/p1.md --
---
title: p1
date: 2002-01-01
---
-- content/p2.md --
---
title: p2
date: 2010-01-01
params:
  nested:
    other: x
---
-- content/p3.md --
---
title: p3
date: 2002-01-01
params:
  nested:
    myDate: 2011-01-01
---
-- content/p4.md --
---
title: p4
date: 2012-01-01
nested:
  myDate: 2002-01-01
params:
  nested:
    other: x
---
-- content/p5.md --
---
title: p5
date: 2002-01-01
nested.myDate: 2013-01-01
params:
  nested:
    other: x
---
-- layouts/home.html --
{{ range site.RegularPages.ByTitle }}
{{ .Title }}|Date: {{ .Date.Format "2006-01-02" }}|
{{ end }}
-- layouts/page.html --
{{ .Title }}
`

	b := Test(t, files)

	b.AssertFileContent("public/index.html", `
# Cascade.
p1|Date: 2001-01-01|
# Page params replace the cascaded map.
p2|Date: 2010-01-01|
# Page params.
p3|Date: 2011-01-01|
# Page params replace the top level map.
p4|Date: 2012-01-01|
# Page params do not replace a key containing a dot.
p5|Date: 2013-01-01|
`)
}

// See issue 15924.
func TestFrontMatterDateSourceKeyWithDot(t *testing.T) {
	t.Parallel()

	files := `
-- hugo.yaml --
disableKinds: [rss, section, sitemap, taxonomy, term]
frontmatter:
  date:
    - SOURCE
cascade:
  params:
    my.date: 2010-01-01
  target:
    path: /p1
-- content/p1.md --
---
title: p1
---
-- content/p2.md --
---
title: p2
my.date: 2011-01-01
---
-- content/p3.md --
+++
title = 'p3'
"my.date" = 2012-01-01
+++
-- content/p4.md --
---
title: p4
params:
  my.date: 2013-01-01
---
-- content/p5.md --
---
title: p5
my:
  date: 2014-01-01
---
-- layouts/home.html --
{{ range site.RegularPages.ByTitle }}
{{ .Title }}|Date: {{ .Date.Format "2006-01-02" }}|{{ with index .Params "my.date" }}{{ printf "%T" . }}{{ end }}|
{{ end }}
-- layouts/page.html --
{{ .Title }}
`

	for _, source := range []string{"my.date", "params.my.date"} {
		t.Run(source, func(t *testing.T) {
			t.Parallel()
			b := Test(t, strings.ReplaceAll(files, "SOURCE", source))
			b.AssertFileContent("public/index.html", `
# Cascade.
p1|Date: 2010-01-01|time.Time|
# Top level string.
p2|Date: 2011-01-01|time.Time|
# Top level TOML date.
p3|Date: 2012-01-01|time.Time|
# Page params.
p4|Date: 2013-01-01|time.Time|
# Nested map, no literal key.
p5|Date: 2014-01-01||
`)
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
