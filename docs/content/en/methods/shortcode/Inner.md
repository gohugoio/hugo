---
title: Inner
description: Returns the content between the opening and closing tags of the given shortcode call.
params:
  functions_and_methods:
    returnType: template.HTML
    signatures: [SHORTCODE.Inner]
---

## Usage

The `Inner` method on a `Shortcode` object returns the content between the opening and closing shortcode tags, preserving any whitespace after the opening tag and before the closing tag. If the shortcode call is [self-closing](g), the method returns an empty string.

{{% include "/_common/shortcode-inner-content.md" %}}

To remove the indentation that precedes the content, use the [`InnerDeindent`][] method instead.

## Examples

Calling the `card` shortcode using [post-render notation][]:

```md {file="content/services.md"}
{{</* card title="Product Design" */>}}
We design the **best** widgets in the world.
{{</* /card */>}}
```

A _shortcode_ template that does not pass the inner content to the `RenderString` method:

```go-html-template {file="layouts/_shortcodes/card.html"}
<div class="card">
  {{ with .Get "title" }}
    <div class="card-title">{{ . }}</div>
  {{ end }}
  <div class="card-content">
    {{ .Inner | strings.TrimSpace }}
  </div>
</div>
```

Hugo renders this to:

```html
<div class="card">
  <div class="card-title">Product Design</div>
  <div class="card-content">
    We design the **best** widgets in the world.
  </div>
</div>
```

A _shortcode_ template that passes the inner content to the [`RenderString`][] method:

```go-html-template {file="layouts/_shortcodes/card.html"}
<div class="card">
  {{ with .Get "title" }}
    <div class="card-title">{{ . }}</div>
  {{ end }}
  <div class="card-content">
    {{ .Inner | strings.TrimSpace | .Page.RenderString }}
  </div>
</div>
```

Hugo renders this to:

```html
<div class="card">
  <div class="card-title">Product Design</div>
  <div class="card-content">
    We design the <strong>best</strong> widgets in the world.
  </div>
</div>
```

Calling the `card` shortcode using [pre-render notation][]:

```md {file="content/services.md"}
{{%/* card title="Product Design" */%}}
We design the **best** widgets in the world.
{{%/* /card */%}}
```

With pre-render notation, the Markdown renderer processes the entire output of the shortcode, so the template must follow the rules for [indentation][] and [raw HTML blocks][] in the CommonMark specification. Compared to the previous template, this template changes the indentation, adds a blank line, and removes the `RenderString` method:

```go-html-template {file="layouts/_shortcodes/card.html"}
<div class="card">
  {{ with .Get "title" }}
  <div class="card-title">{{ . }}</div>
  {{ end }}
  <div class="card-content">

  {{ .Inner | strings.TrimSpace }}
  </div>
</div>
```

The Markdown renderer omits the raw HTML in the output of the shortcode unless you allow it in your project configuration:

{{< code-toggle file=hugo >}}
[markup.goldmark.renderer]
unsafe = true
{{< /code-toggle >}}

This configuration is not unsafe if _you_ control the content. Read more about Hugo's [security model][].

Hugo renders this to:

```html
<div class="card">
  <div class="card-title">Product Design</div>
  <div class="card-content">
<p>We design the <strong>best</strong> widgets in the world.</p>
  </div>
</div>
```

[`InnerDeindent`]: /methods/shortcode/innerdeindent/
[`RenderString`]: /methods/page/renderstring/
[indentation]: https://spec.commonmark.org/current/#indented-code-blocks
[post-render notation]: /content-management/shortcodes/#post-render-notation
[pre-render notation]: /content-management/shortcodes/#pre-render-notation
[raw HTML blocks]: https://spec.commonmark.org/current/#html-blocks
[security model]: /about/security/
