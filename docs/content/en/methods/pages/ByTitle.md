---
title: ByTitle
description: Returns the given page collection sorted by title in ascending order.
params:
  functions_and_methods:
    returnType: page.Pages
    signatures: [PAGES.ByTitle]
---

## Usage

The `ByTitle` method on a `Pages` object returns the given page collection sorted by the title of each page, as returned by the [`Title`][] method, in ascending order. Hugo compares the titles according to the rules of the current language. Pages with the same title keep their order from the given page collection. To sort in descending order, chain the [`Reverse`][] method.

## Examples

Sorting by title:

```go-html-template
{{ range .Pages.ByTitle }}
  <h2><a href="{{ .RelPermalink }}">{{ .Title }}</a></h2>
{{ end }}
```

Sorting by title in descending order:

```go-html-template
{{ range .Pages.ByTitle.Reverse }}
  <h2><a href="{{ .RelPermalink }}">{{ .Title }}</a></h2>
{{ end }}
```

[`Reverse`]: /methods/pages/reverse/
[`Title`]: /methods/page/title/
