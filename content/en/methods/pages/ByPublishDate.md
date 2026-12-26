---
title: ByPublishDate
description: Returns the given page collection sorted by publish date in ascending order.
params:
  functions_and_methods:
    returnType: page.Pages
    signatures: [PAGES.ByPublishDate]
---

## Usage

The `ByPublishDate` method on a `Pages` object returns the given page collection sorted by the publish date of each page, as returned by the [`PublishDate`][] method, in ascending order. To sort in descending order, chain the [`Reverse`][] method.

{{% include "/_common/pages-sort-date.md" %}}

## Examples

Sorting by publish date:

```go-html-template
{{ range .Pages.ByPublishDate }}
  <h2><a href="{{ .RelPermalink }}">{{ .LinkTitle }}</a></h2>
{{ end }}
```

Sorting by publish date in descending order:

```go-html-template
{{ range .Pages.ByPublishDate.Reverse }}
  <h2><a href="{{ .RelPermalink }}">{{ .LinkTitle }}</a></h2>
{{ end }}
```

[`PublishDate`]: /methods/page/publishdate/
[`Reverse`]: /methods/pages/reverse/
