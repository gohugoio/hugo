---
title: Shortcodes
description: Use embedded, custom, or inline shortcodes to insert elements such as videos, images, and social media embeds into your content.
params:
  topics: [shortcode]
---

## Introduction

{{% glossary-term shortcode %}}

There are three types of shortcodes: embedded, custom, and inline.

## Embedded

Hugo's embedded shortcodes are pre-defined templates within the application. Refer to each shortcode's documentation for specific usage instructions and available arguments.

{{% render-list-of-pages-in-section path=/shortcodes %}}

## Custom

Create custom shortcodes to simplify and standardize content creation. For example, the following _shortcode_ template generates an audio player using a [global resource](g):

```go-html-template {file="layouts/_shortcodes/audio.html"}
{{ with resources.Get (.Get "src") }}
  <audio controls preload="auto" src="{{ .RelPermalink }}"></audio>
{{ end }}
```

Then call the shortcode from within markup:

```md {file="content/example.md"}
{{</* audio src=/audio/test.mp3 */>}}
```

Learn more about creating shortcodes in the [shortcode templates][] section.

## Inline

An inline shortcode is a _shortcode_ template defined within content.

Hugo's security model is based on the premise that template and configuration authors are trusted, but content authors are not. This model enables generation of HTML output safe against code injection.

To conform with this security model, creating _shortcode_ templates within content is disabled by default. If you trust your content authors, you can enable this functionality in your project configuration:

{{< code-toggle file=hugo >}}
[security]
enableInlineShortcodes = true
{{< /code-toggle >}}

For more information see [configure security][].

The following example demonstrates an inline shortcode, `date.inline`, that accepts a single positional argument: a date/time [layout string][].

```md {file="content/example.md"}
Today is
{{</* date.inline ":date_medium" */>}}
  {{- now | time.Format (.Get 0) -}}
{{</* /date.inline */>}}.

Today is {{</* date.inline ":date_full" /*/>}}.
```

In the example above, the inline shortcode is executed twice: once upon definition and again when subsequently called. Hugo renders this to:

```html
<p>Today is Jan 30, 2025.</p>
<p>Today is Thursday, January 30, 2025</p>
```

Inline shortcodes process their inner content within the same context as regular _shortcode_ templates, allowing you to use any available [shortcode method][].

> [!NOTE]
> You cannot [nest](#nesting) inline shortcodes.

Learn more about creating shortcodes in the [shortcode templates][] section.

## Calling

Shortcode calls involve three syntactical elements: tags, arguments, and notation.

### Tags

Some shortcodes expect content between opening and closing tags. For example, the embedded [`details`][] shortcode requires an opening and closing tag:

```md
{{</* details summary="See the details" */>}}
This is a **bold** word.
{{</* /details */>}}
```

Some shortcodes do not accept content. For example, the embedded [`instagram`][] shortcode requires a single _positional_ argument:

```md
{{</* instagram CxOWiQNP2MO */>}}
```

Some shortcodes optionally accept content. For example, you can call the embedded [`qr`][] shortcode with content:

```md
{{</* qr */>}}
https://gohugo.io
{{</* /qr */>}}
```

Or use the self-closing syntax with a trailing slash to pass the text as an argument:

```md
{{</* qr text=https://gohugo.io /*/>}}
```

A self-closing shortcode call ends with a slash before the closing delimiter, instead of a closing tag. Whether you can call a shortcode this way depends on its _shortcode_ template:

- If the template calls the [`Inner`][] or [`InnerDeindent`][] method, close or self-close each call. Otherwise, the build fails.
- If the template calls neither method, do not close or self-close the call. Otherwise, the build fails.

This does not apply to an [inline](#inline) shortcode. After you define an inline shortcode, you can call it again with or without the slash.

Refer to each shortcode's documentation for specific usage instructions and available arguments.

### Arguments

Shortcode arguments can be either _named_ or _positional_.

Named arguments are passed as case-sensitive key-value pairs, as seen in this example with the embedded [`figure`][] shortcode. The `src` argument, for instance, is required.

```md
{{</* figure src=/images/kitten.jpg */>}}
```

Positional arguments, on the other hand, are determined by their position. The embedded `instagram` shortcode, for example, expects the first argument to be the Instagram post ID.

```md
{{</* instagram CxOWiQNP2MO */>}}
```

Shortcode arguments are space-delimited, and arguments with internal spaces must be quoted.

```md
{{</* figure src=/images/kitten.jpg alt="A white kitten" */>}}
```

Shortcodes accept [scalar](g) arguments, one of [string](g), [integer](g), [floating point](g), or [boolean](g).

```md
{{</* my-shortcode name="John Smith" age=24 married=false */>}}
```

You can optionally use multiple lines when providing several arguments to a shortcode for better readability:

```md
{{</* figure
  src=/images/kitten.jpg
  alt="A white kitten"
  caption="This is a white kitten"
  loading=lazy
*/>}}
```

Use a [raw string literal](g) if you need to pass a multiline string:

```md
{{</* myshortcode `This is some <b>HTML</b>,
and a new line with a "quoted string".` */>}}
```

Shortcodes can accept named arguments, positional arguments, or both, but you must use either named or positional arguments exclusively within a single shortcode call; mixing them is not allowed.

Refer to each shortcode's documentation for specific usage instructions and available arguments.

### Notation

Shortcodes can be called using two different notations, distinguished by their tag delimiters. The notation determines whether Hugo executes the shortcode before or after rendering the page content.

Notation|Example|Hugo executes the shortcode
:--|:--|:--
Pre-render|`{{%/* foo */%}}`|Before rendering the page content
Post-render|`{{</* foo */>}}`|After rendering the page content

This _shortcode_ template returns the content between the opening and closing tags:

```go-html-template {file="layouts/_shortcodes/foo.html"}
{{ .Inner }}
```

This Markdown calls the shortcode once with each notation:

```md {file="content/example.md"}
{{%/* foo */%}}This is **bold** text.{{%/* /foo */%}}

{{</* foo */>}}This is **bold** text.{{</* /foo */>}}
```

Hugo renders this to:

```html
<p>This is <strong>bold</strong> text.</p>
This is **bold** text.
```

In the first call, Hugo replaces the shortcode with its output before rendering the page content, so the content renderer converts the Markdown to HTML. In the second call, Hugo executes the shortcode after rendering the page content, so the Markdown remains as plain text.

The shortcode author determines which notation to use.

#### Pre-render notation

With pre-render notation, Hugo executes the shortcode, replaces it with its output, then renders the page content.

If a shortcode provides the destination of a Markdown link or image, call it with pre-render notation. With post-render notation, link and image [render hooks][] receive a placeholder instead of the destination, so a render hook that inspects or resolves the destination, such as Hugo's embedded link render hook, produces unexpected results.

#### Post-render notation

With post-render notation, Hugo inserts a placeholder in place of the shortcode, renders the page content, then executes the shortcode and replaces the placeholder with its output.

If a shortcode template returns HTML, you can call it with post-render notation. The content renderer does not process the output, so the HTML is not subject to the rules of the content format. For example, in Markdown content, an indented line does not become a code block, and Hugo does not omit raw HTML when the [`renderer.unsafe`][] setting is `false`.

## Nesting

Shortcodes (excluding [inline](#inline) shortcodes) can be nested, creating parent-child relationships. For example, a gallery shortcode might contain several image shortcodes:

```md {file="content/example.md"}
{{</* gallery class="content-gallery" */>}}
  {{</* image src="/images/a.jpg" */>}}
  {{</* image src="/images/b.jpg" */>}}
  {{</* image src="/images/c.jpg" */>}}
{{</* /gallery */>}}
```

The shortcode templates section provides detailed explanations and examples of [nesting][] and [rendering order][].

[`InnerDeindent`]: /methods/shortcode/innerdeindent/
[`Inner`]: /methods/shortcode/inner/
[`details`]: /shortcodes/details/
[`figure`]: /shortcodes/figure/
[`instagram`]: /shortcodes/instagram/
[`qr`]: /shortcodes/qr/
[`renderer.unsafe`]: /configuration/markup/#rendererunsafe
[configure security]: /configuration/security/
[layout string]: /functions/time/format/#layout-string
[nesting]: /templates/shortcode/#nesting
[render hooks]: /render-hooks/
[rendering order]: /templates/shortcode/#rendering-order
[shortcode method]: /templates/shortcode/#methods
[shortcode templates]: /templates/shortcode/
