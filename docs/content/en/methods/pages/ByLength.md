---
title: ByLength
description: Returns the given page collection sorted by content length in ascending order.
params:
  functions_and_methods:
    returnType: page.Pages
    signatures: [PAGES.ByLength]
---

## Usage

The `ByLength` method on a `Pages` object returns the given page collection sorted by content length in ascending order. Hugo compares the number of bytes in the rendered content of each page. Pages with the same content length keep their order from the given page collection. To sort in descending order, chain the [`Reverse`][] method.

## Examples

Sorting by content length:

```go-html-template
{{ range .Pages.ByLength }}
  <h2><a href="{{ .RelPermalink }}">{{ .LinkTitle }}</a></h2>
{{ end }}
```

Sorting by content length in descending order:

```go-html-template
{{ range .Pages.ByLength.Reverse }}
  <h2><a href="{{ .RelPermalink }}">{{ .LinkTitle }}</a></h2>
{{ end }}
```

[`Reverse`]: /methods/pages/reverse/
