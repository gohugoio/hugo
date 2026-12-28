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

func TestShortcodeSplitDangerousURLInHTMLAttribute(t *testing.T) {
	t.Parallel()

	files := `
-- hugo.toml --
disableKinds = ["taxonomy", "term", "rss", "sitemap", "robotsTXT", "404"]
[markup.goldmark.renderer]
unsafe = UNSAFE
[markup.goldmark.renderHooks.link]
useEmbedded = "USE_EMBEDDED"
[markup.goldmark.renderHooks.image]
useEmbedded = "USE_EMBEDDED"
-- layouts/page.html --
{{ .Content }}
{{ .RenderString "[rs](javascript{{< param colon >}})" }}
-- layouts/_shortcodes/raw.html --
{{ .Get 0 | safeHTML }}
-- content/p1.md --
---
title: p1
colon: ":alert(1)"
a: "javas"
b: "cript:alert(1)"
b2: "cript"
tabtail: "\tscript:alert(1)"
entitycolon: "&#58;alert(1)"
svg: ":image/svg+xml,<svg onload=alert(1)>"
png: ":image/png;base64,iVBORw0KGgo="
filetail: ":///etc/passwd"
scheme: "javascript"
mid: "cr"
word: "Guide"
---
[prefix](javascript{{< param colon >}})

[two]({{< param a >}}{{< param b >}})

[three]({{< param a >}}{{< param b2 >}}{{< param colon >}})

[tabsplit](java{{< param tabtail >}})

[paramentity](javascript{{< param entitycolon >}})

[rawentity](javascript{{< raw "&#58;alert(1)" >}})

[rawnamedcolon](javascript{{< raw "&colon;alert(1)" >}})

[vb](vbscript{{< param colon >}})

[file](file{{< param filetail >}})

![svg](data{{< param svg >}})

![png](data{{< param png >}})

[titleok](https://example.com "JavaScript: {{< param word >}}")

![Data: {{< param word >}}](https://example.com/img.png)

[suffix]({{< param scheme >}}:alert(1))

[infix](javas{{< param mid >}}ipt:alert(1))

![imgsuffix]({{< param scheme >}}:alert(1))
`

	// Default embedded render hooks with unsafe = false.
	f := strings.ReplaceAll(files, "UNSAFE", "false")
	f = strings.ReplaceAll(f, "USE_EMBEDDED", "fallback")
	b := Test(t, f)
	b.AssertFileContent("public/p1/index.html",
		`<a href="#ZgotmplZ">prefix</a>`,
		`<a href="#ZgotmplZ">two</a>`,
		`<a href="#ZgotmplZ">three</a>`,
		`<a href="#ZgotmplZ">tabsplit</a>`,
		`<a href="javascript&amp;#58;alert(1)">paramentity</a>`,
		`<a href="#ZgotmplZ">rawentity</a>`,
		`<a href="#ZgotmplZ">rawnamedcolon</a>`,
		`<a href="#ZgotmplZ">vb</a>`,
		`<a href="#ZgotmplZ">file</a>`,
		`<img src="#ZgotmplZ" alt="svg">`,
		`<img src="data:image/png;base64,iVBORw0KGgo=" alt="png">`,
		`<a href="https://example.com" title="JavaScript: Guide">titleok</a>`,
		`<img src="https://example.com/img.png" alt="Data: Guide">`,
		`<a href="#ZgotmplZ">rs</a>`,
	)

	// Default Goldmark renderer (no embedded render hooks) with unsafe = false.
	f = strings.ReplaceAll(files, "UNSAFE", "false")
	f = strings.ReplaceAll(f, "USE_EMBEDDED", "never")
	b = Test(t, f)
	b.AssertFileContent("public/p1/index.html",
		`<a href="#ZgotmplZ">prefix</a>`,
		`<a href="#ZgotmplZ">two</a>`,
		`<a href="#ZgotmplZ">three</a>`,
		`<a href="#ZgotmplZ">suffix</a>`,
		`<a href="#ZgotmplZ">infix</a>`,
		`<img src="#ZgotmplZ" alt="imgsuffix">`,
		`<img src="#ZgotmplZ" alt="svg">`,
		`<img src="data:image/png;base64,iVBORw0KGgo=" alt="png">`,
		`<a href="https://example.com" title="JavaScript: Guide">titleok</a>`,
		`<img src="https://example.com/img.png" alt="Data: Guide">`,
	)

	// Single-quoted attribute via custom render hook with unsafe = false.
	singleQuoteFiles := `
-- hugo.toml --
disableKinds = ["taxonomy", "term", "rss", "sitemap", "robotsTXT", "404"]
-- layouts/page.html --
{{ .Content }}
-- layouts/_markup/render-link.html --
<a href='{{ .Destination | safeURL }}'>{{ .Text }}</a>
-- content/p1.md --
---
title: p1
colon: ":alert(1)"
mid: "cr"
---
[sqprefix](javascript{{< param colon >}})

[sqinfix](javas{{< param mid >}}ipt:alert(1))
`
	b = Test(t, singleQuoteFiles)
	b.AssertFileContent("public/p1/index.html",
		`<a href='#ZgotmplZ'>sqprefix</a>`,
		`<a href='#ZgotmplZ'>sqinfix</a>`,
	)

	// unsafe = true allows it.
	f = strings.ReplaceAll(files, "UNSAFE", "true")
	f = strings.ReplaceAll(f, "USE_EMBEDDED", "fallback")
	b = Test(t, f)
	b.AssertFileContent("public/p1/index.html",
		`<a href="javascript:alert(1)">prefix</a>`,
		`<a href="javascript:alert(1)">two</a>`,
	)
}
