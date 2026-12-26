---
title: InnerDeindent
description: Returns the content between the opening and closing tags of the given shortcode call, with indentation removed.
params:
  functions_and_methods:
    returnType: template.HTML
    signatures: [SHORTCODE.InnerDeindent]
---

## Usage

The `InnerDeindent` method on a `Shortcode` object returns the content between the opening and closing shortcode tags, with indentation removed. Like the [`Inner`][] method, it returns an empty string if the shortcode call is [self-closing](g).

The method removes the indentation that precedes the opening shortcode tag from the beginning of each line of the content. Additional indentation remains. If the opening shortcode tag is not indented, the method returns the same value as the `Inner` method.

{{% include "/_common/shortcode-inner-content.md" %}}

Use this method to call a shortcode within an indented Markdown block, such as a list item, without the [indentation][] rules of the [CommonMark][] specification turning the content into an indented code block.

Use this method with [post-render notation][]. With [pre-render notation][], call the `Inner` method instead, because Hugo inserts the output of the shortcode at the indented position before rendering the page content, and removing the indentation moves the content out of the indented block.

## Examples

In this Markdown, an unordered list contains a small gallery of thumbnail images within each list item:

```md {file="content/about.md"}
- Gallery one

    {{</* gallery */>}}
    ![kitten a](thumbnails/a.jpg)
    ![kitten b](thumbnails/b.jpg)
    {{</* /gallery */>}}

- Gallery two

    {{</* gallery */>}}
    ![kitten c](thumbnails/c.jpg)
    ![kitten d](thumbnails/d.jpg)
    {{</* /gallery */>}}
```

The content between the opening and closing shortcode tags is indented by four spaces. When you pass this content to the [`RenderString`][] method on a `Page` object, the CommonMark specification treats it as an indented code block.

Calling the `Inner` method:

```go-html-template {file="layouts/_shortcodes/gallery.html"}
<div class="gallery">
  {{ .Inner | .Page.RenderString }}
</div>
```

Hugo renders this to:

```html
<ul>
  <li>
    <p>Gallery one</p>
    <div class="gallery">
      <pre><code>![kitten a](thumbnails/a.jpg)
![kitten b](thumbnails/b.jpg)
</code></pre>
    </div>
  </li>
  <li>
    <p>Gallery two</p>
    <div class="gallery">
      <pre><code>![kitten c](thumbnails/c.jpg)
![kitten d](thumbnails/d.jpg)
</code></pre>
    </div>
  </li>
</ul>
```

Calling the `InnerDeindent` method:

```go-html-template {file="layouts/_shortcodes/gallery.html"}
<div class="gallery">
  {{ .InnerDeindent | .Page.RenderString }}
</div>
```

Hugo renders this to:

```html
<ul>
  <li>
    <p>Gallery one</p>
    <div class="gallery">
      <img src="thumbnails/a.jpg" alt="kitten a">
      <img src="thumbnails/b.jpg" alt="kitten b">
    </div>
  </li>
  <li>
    <p>Gallery two</p>
    <div class="gallery">
      <img src="thumbnails/c.jpg" alt="kitten c">
      <img src="thumbnails/d.jpg" alt="kitten d">
    </div>
  </li>
</ul>
```

[CommonMark]: https://spec.commonmark.org/current/
[`Inner`]: /methods/shortcode/inner/
[`RenderString`]: /methods/page/renderstring/
[indentation]: https://spec.commonmark.org/current/#indented-code-blocks
[post-render notation]: /content-management/shortcodes/#post-render-notation
[pre-render notation]: /content-management/shortcodes/#pre-render-notation
