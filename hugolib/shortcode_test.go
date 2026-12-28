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

	qt "github.com/frankban/quicktest"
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

func TestShortcodeOutputInUnsafeHTMLContextIsBlocked(t *testing.T) {
	t.Parallel()

	files := `
-- hugo.toml --
disableKinds = ["taxonomy", "term", "rss", "sitemap", "robotsTXT", "404"]
[markup.goldmark.parser.attribute]
block = true
[markup.goldmark.renderer]
unsafe = UNSAFE
-- layouts/page.html --
{{ .Content }}
{{ .RenderString (dict "display" "block") "## RS { {{< param multi >}}=\"foo\" }" }}
-- layouts/_markup/render-link.html --
{{- $t := .Text -}}
{{- if eq .Title "unquoted" }}<a href={{ .Destination }} title="t">unquoted</a>
{{- else if eq .Title "js" }}<a onclick="if (1 > 0 && 0 < b) foo('{{ $t }}')">js</a>
{{- else if eq .Title "style" }}<a style="color: {{ $t }}">style</a>
{{- else if eq .Title "srcdoc" }}<iframe srcdoc="{{ $t }}"></iframe>
{{- else if eq .Title "dataon" }}<a data-onclick="{{ $t }}">dataon</a>
{{- else if eq .Title "script" }}<script>if (a < b) { foo("<b>", "{{ $t }}") }</script><i>{{ $t }}</i>
{{- else if eq .Title "css" }}<style>a { color: {{ $t }} }</style><i>{{ $t }}</i>
{{- else if eq .Title "allowed" }}<a class='c {{ $t }}' data-foo="{{ $t }}" aria-label = "a > {{ $t }}">{{ $t }}</a>
{{- end -}}
-- layouts/_shortcodes/empty.html --
-- layouts/_shortcodes/lt.html --
a < b
-- content/p.md --
---
title: p
multi: 'x onmouseover=alert(1) y'
handler: 'OnMouseOver'
o: o
nclick: nclick
word: word
---

## Multi { {{< param multi >}}="foo" }

## Handler { {{< param handler >}}="alert(1)" }

## Suffix { {{< param o >}}nclick="alert(1)" }

## Split { {{< param o >}}{{< param nclick >}}="alert(1)" }

## Splitempty { {{< param o >}}{{< empty >}}nclick="alert(1)" }

> quoted
{data-{{< param multi >}}="foo"}

[a]({{< param multi >}} "unquoted")

[a]({{< empty >}} "unquoted")

[{{< param word >}}](/ "js")

[{{< param word >}}](/ "style")

[{{< param word >}}](/ "srcdoc")

[{{< param word >}}](/ "dataon")

[{{< param word >}}](/ "script")

[{{< param word >}}](/ "css")

[{{< param word >}}](/ "allowed")

{{< lt >}} then {{< param word >}}.
`

	b := Test(t, strings.ReplaceAll(files, "UNSAFE", "false"), TestOptWarn())

	b.AssertFileContent("public/p/index.html",
		`<h2 ZgotmplZ="foo" id="multi">`,
		`<h2 ZgotmplZ="alert(1)" id="handler">`,
		`<h2 ZgotmplZnclick="alert(1)" id="suffix">`,
		`<h2 ZgotmplZZgotmplZ="alert(1)" id="split">`,
		`<h2 ZgotmplZZgotmplZnclick="alert(1)" id="splitempty">`,
		`<blockquote data-ZgotmplZ="foo">`,
		`<a href=ZgotmplZ title="t">unquoted</a>`,
		`foo('ZgotmplZ')">js</a>`,
		`<a style="color: ZgotmplZ">style</a>`,
		`<iframe srcdoc="ZgotmplZ"></iframe>`,
		`<a data-onclick="&#34;ZgotmplZ&#34;">dataon</a>`,
		`</script><i>word</i>`,
		`<style>a { color: ZgotmplZ }</style><i>word</i>`,
		`<a class='c word' data-foo="word" aria-label = "a > word">word</a>`,
		`then word.`,
		`<h2 ZgotmplZ="foo" id="rs">`,
		`! onmouseover`,
		`! OnMouseOver`,
	)
	b.AssertLogContains(`Shortcode output in unsafe HTML context replaced with ZgotmplZ in`, "warning-shortcode-output-blocked")

	b = Test(t, strings.ReplaceAll(files, "UNSAFE", "true"), TestOptWarn())
	b.AssertFileContent("public/p/index.html", `<h2 x onmouseover=alert(1) y="foo" id="multi">`, `! ZgotmplZ`)
	b.AssertLogContains("! warning-shortcode-output-blocked")
}

func TestHTMLScanner(t *testing.T) {
	t.Parallel()
	c := qt.New(t)

	const tok = "HAHA"

	for _, test := range []struct {
		in      string
		text    bool
		allowed bool
	}{
		{`HAHA`, true, false},
		{`a < HAHA`, true, false},
		{`<HAHA`, false, false},
		{`</HAHA`, false, false},
		{`<br/>HAHA`, true, false},
		{`<!-- <a href="-->HAHA`, true, false},
		{`<!-->HAHA`, true, false},
		{`<a HAHA`, false, false},
		{`<a href=HAHA`, false, false},
		{`<a href= x HAHA`, false, false},
		{`<a href="HAHA"`, false, true},
		{`<a hidden HREF = 'HAHA'`, false, true},
		{`<a title="<b>" href="HAHA"`, false, true},
		{`<a title="'>" onclick="HAHA"`, false, false},
		{`<a title=""onclick="HAHA"`, false, false},
		{`<a title="x">HAHA`, true, false},
		{`<a title=x/>HAHA`, true, false},
		{`<a data-foo="HAHA"`, false, true},
		{`<a data-onfoo="HAHA"`, false, false},
		{`<a aria-label="HAHA"`, false, true},
		{`<script>HAHA`, false, false},
		{`<SCRIPT type="a">"<a href='HAHA'`, false, false},
		{`<script>"</scripts>"HAHA`, false, false},
		{`<script></SCRIPT >HAHA`, true, false},
		{`<script src=x/>HAHA`, false, false},
		{`<style/>HAHA`, true, false},
		{`<styles>HAHA`, true, false},
		{`<style>HAHA`, false, false},
	} {
		var s htmlScanner
		b := []byte(test.in)
		s.scanTo(b, strings.Index(test.in, tok))
		c.Check(s.isText(), qt.Equals, test.text, qt.Commentf(test.in))
		c.Check(s.isAllowedAttrValue(), qt.Equals, test.allowed, qt.Commentf(test.in))
	}
}
