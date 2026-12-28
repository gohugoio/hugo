---
title: ByWeight
description: Returns the given page collection sorted by weight in ascending order.
params:
  functions_and_methods:
    returnType: page.Pages
    signatures: [PAGES.ByWeight]
---

## Usage

The `ByWeight` method on a `Pages` object returns the given page collection sorted by the [weight](g) of each page, as returned by the [`Weight`][] method, in ascending order. Assign a weight to a page using the `weight` field in front matter. Hugo places pages without a weight, or with a weight of `0`, at the end of the collection. To sort in descending order, chain the [`Reverse`][] method.

Hugo sorts the page collection using the default sort order.

{{% glossary-term "default sort order" %}}

## Examples

Sorting by weight:

```go-html-template
{{ range .Pages.ByWeight }}
  <h2><a href="{{ .RelPermalink }}">{{ .LinkTitle }}</a></h2>
{{ end }}
```

Sorting by weight in descending order:

```go-html-template
{{ range .Pages.ByWeight.Reverse }}
  <h2><a href="{{ .RelPermalink }}">{{ .LinkTitle }}</a></h2>
{{ end }}
```

[`Reverse`]: /methods/pages/reverse/
[`Weight`]: /methods/page/weight/
