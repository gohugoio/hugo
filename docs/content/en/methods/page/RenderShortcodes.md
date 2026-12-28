---
title: RenderShortcodes
description: Returns the content of the given page with all shortcodes rendered, preserving the surrounding markup.
params:
  functions_and_methods:
    returnType: template.HTML
    signatures: [PAGE.RenderShortcodes]
---

## Usage

The `RenderShortcodes` method on a `Page` object returns the content of the given page with all shortcodes rendered, preserving the surrounding markup.

Use this method in a _shortcode_ template to include the content of one page in another. Call the shortcode using [pre-render notation][]. Hugo replaces the shortcode with the content that the method returns, then renders the page content using the content format of the page that calls the shortcode.

With post-render notation, Hugo inserts the content after rendering the page content, so the markup remains as plain text.

To render the shortcodes in a named scope, call [`Markup.RenderShortcodes`][] on a `Page` object.

If you call the shortcode within a raw HTML block in Markdown content, the Markdown renderer does not render the part of the returned content that falls within the block. If you allow raw HTML with the [`renderer.unsafe`][] setting, Hugo also logs a warning. To suppress the warning, add `warning-rendershortcodes-in-html` to the [`ignoreLogs`][] array in your project configuration.

## Examples

This _shortcode_ template renders the shortcodes in the content of the page at the given logical path:

```go-html-template {file="layouts/_shortcodes/include.html" copy=true}
{{ with .Get 0 }}
  {{ with $.Page.GetPage . }}
    {{- .RenderShortcodes }}
  {{ else }}
    {{ errorf "The %q shortcode was unable to find %q. See %s" $.Name . $.Position }}
  {{ end }}
{{ else }}
  {{ errorf "The %q shortcode requires a positional parameter indicating the logical path of the page to include. See %s" .Name .Position }}
{{ end }}
```

Calling the shortcode to include the content of two pages:

```md {file="content/about.md"}
{{%/* include "/snippets/services" */%}}

{{%/* include "/snippets/values" */%}}
```

Each included page can call other shortcodes. This page calls the [`ref`][] shortcode:

```md {file="content/snippets/contact.md"}
Read our [privacy policy]({{%/* ref "/privacy" */%}}) before you contact us.
```

Rendering the shortcodes in that page:

```go-html-template
{{ with site.GetPage "/snippets/contact" }}
  {{ .RenderShortcodes }}
{{ end }}
```

Hugo renders the `ref` shortcode, but not the Markdown:

```md
Read our [privacy policy](https://example.org/privacy/) before you contact us.
```

[`Markup.RenderShortcodes`]: /methods/page/markup/#rendershortcodes
[`ignoreLogs`]: /configuration/all/#ignorelogs
[`ref`]: /shortcodes/ref/
[`renderer.unsafe`]: /configuration/markup/#rendererunsafe
[pre-render notation]: /content-management/shortcodes/#pre-render-notation
