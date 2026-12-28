---
title: GroupByLastmod
description: Returns the given page collection grouped by last modification date in descending order.
params:
  functions_and_methods:
    returnType: page.PagesGroup
    signatures: ['PAGES.GroupByLastmod LAYOUT [SORT]']
---

## Usage

The `GroupByLastmod` method on a `Pages` object returns the given page collection grouped by the last modification date of each page, as returned by the [`Lastmod`][] method, with the groups in descending order by default. The [front matter date settings][] in your project configuration determine the value that the method returns. A page without a last modification date has the zero time value. With a `LAYOUT` of `January 2006`, the [`Key`](#key) method on its group returns `January 0001`.

{{% include "/_common/pages-group-methods.md" %}}

## Arguments

{{% include "/_common/pages-group-date-arguments.md" %}}

## Examples

Grouping by year and month:

```go-html-template
{{ range .Pages.GroupByLastmod "January 2006" }}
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
{{ range .Pages.GroupByLastmod "January 2006" "asc" }}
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
{{ range .Pages.GroupByLastmod "January 2006" }}
  <p>{{ .Key }}</p>
  <ul>
    {{ range .Pages.ByTitle }}
      <li><a href="{{ .RelPermalink }}">{{ .Title }}</a></li>
    {{ end }}
  </ul>
{{ end }}
```

[`Lastmod`]: /methods/page/lastmod/
[front matter date settings]: /configuration/front-matter/#dates
