---
title: GroupByPublishDate
description: Returns the given page collection grouped by publish date in descending order.
params:
  functions_and_methods:
    returnType: page.PagesGroup
    signatures: ['PAGES.GroupByPublishDate LAYOUT [SORT]']
---

## Usage

The `GroupByPublishDate` method on a `Pages` object returns the given page collection grouped by the publish date of each page, as returned by the [`PublishDate`][] method, with the groups in descending order by default. The [front matter date settings][] in your project configuration determine the value that the method returns. A page without a publish date has the zero time value. With a `LAYOUT` of `January 2006`, the [`Key`](#key) method on its group returns `January 0001`.

{{% include "/_common/pages-group-methods.md" %}}

## Arguments

{{% include "/_common/pages-group-date-arguments.md" %}}

## Examples

Grouping by year and month:

```go-html-template
{{ range .Pages.GroupByPublishDate "January 2006" }}
  <p>{{ .Key }}</p>
  <ul>
    {{ range .Pages }}
      <li><a href="{{ .RelPermalink }}">{{ .LinkTitle }}</a></li>
    {{ end }}
  </ul>
{{ end }}
```

Grouping by year and month in ascending order:

```go-html-template
{{ range .Pages.GroupByPublishDate "January 2006" "asc" }}
  <p>{{ .Key }}</p>
  <ul>
    {{ range .Pages }}
      <li><a href="{{ .RelPermalink }}">{{ .LinkTitle }}</a></li>
    {{ end }}
  </ul>
{{ end }}
```

Grouping by year and month, and sorting the pages within each group by title:

```go-html-template
{{ range .Pages.GroupByPublishDate "January 2006" }}
  <p>{{ .Key }}</p>
  <ul>
    {{ range .Pages.ByTitle }}
      <li><a href="{{ .RelPermalink }}">{{ .Title }}</a></li>
    {{ end }}
  </ul>
{{ end }}
```

[`PublishDate`]: /methods/page/publishdate/
[front matter date settings]: /configuration/front-matter/#dates
