---
title: ByExpiryDate
description: Returns the given page collection sorted by expiration date in ascending order.
params:
  functions_and_methods:
    returnType: page.Pages
    signatures: [PAGES.ByExpiryDate]
---

## Usage

The `ByExpiryDate` method on a `Pages` object returns the given page collection sorted by the expiration date of each page, as returned by the [`ExpiryDate`][] method, in ascending order. To sort in descending order, chain the [`Reverse`][] method.

{{% include "/_common/pages-sort-date.md" %}}

## Examples

Sorting by expiration date:

```go-html-template
{{ range .Pages.ByExpiryDate }}
  <h2><a href="{{ .RelPermalink }}">{{ .LinkTitle }}</a></h2>
{{ end }}
```

Sorting by expiration date in descending order:

```go-html-template
{{ range .Pages.ByExpiryDate.Reverse }}
  <h2><a href="{{ .RelPermalink }}">{{ .LinkTitle }}</a></h2>
{{ end }}
```

[`ExpiryDate`]: /methods/page/expirydate/
[`Reverse`]: /methods/pages/reverse/
