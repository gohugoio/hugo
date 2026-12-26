---
title: ByLastmod
description: Returns the given page collection sorted by last modification date in ascending order.
params:
  functions_and_methods:
    returnType: page.Pages
    signatures: [PAGES.ByLastmod]
---

## Usage

The `ByLastmod` method on a `Pages` object returns the given page collection sorted by the last modification date of each page, as returned by the [`Lastmod`][] method, in ascending order. To sort in descending order, chain the [`Reverse`][] method.

{{% include "/_common/pages-sort-date.md" %}}

## Examples

Sorting by last modification date:

```go-html-template
{{ range .Pages.ByLastmod }}
  <h2><a href="{{ .RelPermalink }}">{{ .LinkTitle }}</a></h2>
{{ end }}
```

Sorting by last modification date in descending order:

```go-html-template
{{ range .Pages.ByLastmod.Reverse }}
  <h2><a href="{{ .RelPermalink }}">{{ .LinkTitle }}</a></h2>
{{ end }}
```

[`Lastmod`]: /methods/page/lastmod/
[`Reverse`]: /methods/pages/reverse/
