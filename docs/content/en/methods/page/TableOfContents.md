---
title: TableOfContents
description: Returns a table of contents for the given page.
params:
  functions_and_methods:
    returnType: template.HTML
    signatures: [PAGE.TableOfContents]
---

## Usage

The `TableOfContents` method on a `Page` object returns a table of contents for the given page. The table of contents is a `nav` element that contains a nested list of links to the headings in the page content. For Markdown and AsciiDoc content, the list is an unordered list of the level 2 and level 3 headings by default. To change the levels or the list type, change the [table of contents settings][] in your project configuration.

The headings that the table of contents includes depend on the [content format][] of the page:

Markdown
: The table of contents includes [ATX][] and [setext][] headings, but not headings in raw HTML. If the page content does not contain any headings, the method returns an empty `nav` element.

AsciiDoc
: Hugo builds the table of contents from the one that Asciidoctor generates, so you must set the [`toc`][] attribute in the document header or in the [`attributes`][] setting of your project configuration. Otherwise, the method returns an empty string. Asciidoctor includes level 1 and level 2 sections by default, which Hugo renders as `h2` and `h3` elements. To include deeper sections, set the [`toclevels`][] attribute in addition to the `endLevel` setting.

Emacs Org Mode
: The table of contents includes headlines at every level, and the table of contents settings have no effect. If the page content does not contain any headlines, the method returns an empty string.

HTML, Pandoc, and reStructuredText
: The method returns an empty string.

Each link points to the `id` attribute of a heading, as described on the [`Fragments`][] method page. If a heading does not have an `id` attribute, its link points to an empty fragment (`#`). When a heading level is missing above a heading, the list contains an empty list item at the missing level. For Markdown and AsciiDoc content, if the page content contains headings only outside the configured levels, the method returns an empty `nav` element or a list of empty list items, depending on the heading levels.

For Markdown and AsciiDoc content, the `TableOfContents` method returns the same HTML as the [`Fragments.ToHTML`][] method called with your table of contents settings. To set the levels or the list type in a template, use the `Fragments.ToHTML` method instead.

The `TableOfContents` method describes the page content rendered in the default scope. To render a table of contents of content rendered in a named scope, use the `ToHTML` method on the object returned by the [`Markup.Fragments`][] method.

The table of contents includes headings rendered by a _shortcode_ called with [pre-render notation][], but not headings rendered by a _shortcode_ called with [post-render notation][].

## Examples

The examples below use this page content:

```md {file="content/example.md"}
## Section 1

### Section 1.1

### Section 1.2

## Section 2
```

This example renders the table of contents with the default settings:

```go-html-template
{{ .TableOfContents }}
```

Hugo renders this to:

```html
<nav id="TableOfContents">
  <ul>
    <li><a href="#section-1">Section 1</a>
      <ul>
        <li><a href="#section-11">Section 1.1</a></li>
        <li><a href="#section-12">Section 1.2</a></li>
      </ul>
    </li>
    <li><a href="#section-2">Section 2</a></li>
  </ul>
</nav>
```

Rendering the table of contents only if it contains at least one link:

```go-html-template
{{ with .TableOfContents }}
  {{ if strings.Contains . "<a " }}
    <aside>{{ . }}</aside>
  {{ end }}
{{ end }}
```

[ATX]: https://spec.commonmark.org/current/#atx-headings
[`Fragments.ToHTML`]: /methods/page/fragments/#tohtml
[`Fragments`]: /methods/page/fragments/
[`Markup.Fragments`]: /methods/page/markup/#fragments
[`attributes`]: /configuration/markup/#attributes
[`toc`]: https://docs.asciidoctor.org/asciidoc/latest/toc/
[`toclevels`]: https://docs.asciidoctor.org/asciidoc/latest/toc/levels/
[content format]: /content-management/formats/
[post-render notation]: /content-management/shortcodes/#post-render-notation
[pre-render notation]: /content-management/shortcodes/#pre-render-notation
[setext]: https://spec.commonmark.org/current/#setext-headings
[table of contents settings]: /configuration/markup/#table-of-contents
