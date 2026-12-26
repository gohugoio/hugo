---
title: ByLinkTitle
description: Returns the given page collection sorted by link title in ascending order.
params:
  functions_and_methods:
    returnType: page.Pages
    signatures: [PAGES.ByLinkTitle]
---

## Usage

The `ByLinkTitle` method on a `Pages` object returns the given page collection sorted by the link title of each page, as returned by the [`LinkTitle`][] method, in ascending order. The `LinkTitle` method falls back to the title if the link title is not defined. Hugo compares the link titles according to the rules of the current language. Pages with the same link title keep their order from the given page collection. To sort in descending order, chain the [`Reverse`][] method.

## Examples

Sorting by link title:

```go-html-template
{{ range .Pages.ByLinkTitle }}
  <h2><a href="{{ .RelPermalink }}">{{ .LinkTitle }}</a></h2>
{{ end }}
```

Sorting by link title in descending order:

```go-html-template
{{ range .Pages.ByLinkTitle.Reverse }}
  <h2><a href="{{ .RelPermalink }}">{{ .LinkTitle }}</a></h2>
{{ end }}
```

[`LinkTitle`]: /methods/page/linktitle/
[`Reverse`]: /methods/pages/reverse/
