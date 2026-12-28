---
title: transform.Markdownify
linkTitle: Markdownify
description: Returns the given Markdown rendered to HTML.
params:
  functions_and_methods:
    aliases: [markdownify]
    returnType: template.HTML
    signatures: [transform.Markdownify INPUT]
---

## Usage

The `transform.Markdownify` function returns the given Markdown rendered to HTML.

If the resulting HTML is a single paragraph, Hugo removes the wrapping `p` tags to produce inline HTML. To keep the wrapping `p` tags for a single paragraph, use the [`RenderString`][] method on the `Page` object, setting the `display` option to `block`.

> [!NOTE]
> The `transform.Markdownify` function renders Markdown in the context of the home page, not the current page. This context affects the following behavior:
>
> - [Markdown render hooks][] that access the `Page` object receive the home page. For example, an image render hook that gets a page resource searches the resources of the home page.
> - The function renders the input using the content format of the home page. For example, if the home page is an Emacs Org Mode file, the function renders the input as Emacs Org Mode.
> - Warnings, such as a warning that Hugo omitted raw HTML, refer to the home page.
>
> To render Markdown in the context of the current page, use the `RenderString` method instead. See issue [#9692][] for details.

## Examples

```go-html-template
{{ transform.Markdownify "An *emphasized* word" }} → An <em>emphasized</em> word
```

Rendering a page title as inline HTML:

```go-html-template
<h2>{{ .Title | transform.Markdownify }}</h2>
```

[#9692]: https://github.com/gohugoio/hugo/issues/9692
[Markdown render hooks]: /render-hooks/
[`RenderString`]: /methods/page/renderstring/
