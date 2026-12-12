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
	"strings"
	"testing"
)

func BenchmarkCreateShortcodePlaceholders(b *testing.B) {
	var ordinal int = 42
	for b.Loop() {
		createShortcodePlaceholder("shortcodeName", 32, uint64(ordinal))
	}
}

func TestShortcodeOutputInHTMLAttributeIsEscaped(t *testing.T) {
	t.Parallel()

	files := `
-- hugo.toml --
disableKinds = ["taxonomy", "term", "rss", "sitemap", "robotsTXT", "404"]
[markup.goldmark.renderer]
unsafe = UNSAFE
-- layouts/page.html --
{{ .Content }}
-- layouts/_shortcodes/html.html --
<b class="{{ .Get 0 }}">x</b>
-- layouts/_shortcodes/q.html --
/p2/?a=1&b=2
-- content/p1.md --
---
title: p1
foo: "javascript:alert(1)"
tab: "java\tscript:alert(1)"
lf: "java\nscript:alert(1)"
c0: "\u0001javascript:alert(1)"
---
[tab]({{< param tab >}})

[lf]({{< param lf >}})

[c0]({{< param c0 >}})

[d]({{< param foo >}})

![e]({{< param foo >}})

[a](https://example.com "{{< html "y onfocus=alert(1) z" >}}")

[b]({{< ref "p2" >}})

[c]({{< q >}})

{{< html "text" >}}
-- content/p2.md --
---
title: p2
---
`

	b := Test(t, strings.ReplaceAll(files, "UNSAFE", "false"))
	b.AssertFileContent("public/p1/index.html",
		`<a href="https://example.com" title="&lt;b class=&#34;y onfocus=alert(1) z&#34;&gt;x&lt;/b&gt;`,
		`<a href="https://example.org/p2/">b</a>`,
		`<a href="/p2/?a=1&amp;b=2">c</a>`,
		`<b class="text">x</b>`,
		`<a href="#ZgotmplZ">d</a>`,
		`<img src="#ZgotmplZ" alt="e">`,
		`<a href="#ZgotmplZ">tab</a>`,
		`<a href="#ZgotmplZ">lf</a>`,
		`<a href="#ZgotmplZ">c0</a>`,
	)

	b = Test(t, strings.ReplaceAll(files, "UNSAFE", "true"))
	b.AssertFileContent("public/p1/index.html", `title="<b class="y onfocus=alert(1) z">x</b>`, `<a href="javascript:alert(1)">d</a>`)
}
