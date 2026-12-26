---
title: GroupByParamDate
description: Returns the given page collection grouped by the date in the given page parameter, in descending order.
params:
  functions_and_methods:
    returnType: page.PagesGroup
    signatures: ['PAGES.GroupByParamDate PARAM LAYOUT [SORT]']
---

## Usage

The `GroupByParamDate` method on a `Pages` object returns the given page collection grouped by the date in the given [page parameter](g), with the groups in descending order by default. To group by a predefined date field, use the corresponding grouping method: [`GroupByDate`][], [`GroupByExpiryDate`][], [`GroupByLastmod`][], or [`GroupByPublishDate`][].

{{< deprecated-in 0.169.0 >}}
Passing the name of a predefined field, such as `date`, to the `GroupByParamDate` method is deprecated. Use the corresponding grouping method instead, such as `GroupByDate`. Hugo does not log a deprecation warning in every case.
{{< /deprecated-in >}}

Hugo converts the value of the parameter to a date. If a page does not have the parameter, or if Hugo cannot convert its value to a date, Hugo uses the zero time value. With a `LAYOUT` of `January 2006`, the [`Key`](#key) method on its group returns `January 0001`.

{{% include "/_common/pages-group-methods.md" %}}

## Arguments

`PARAM`
: (`string`) The name of the parameter. The name is case-insensitive. Use dot notation to access a nested parameter, such as `event.date`.

{{% include "/_common/pages-group-date-arguments.md" %}}

## Examples

Grouping by year and month:

```go-html-template
{{ range .Pages.GroupByParamDate "eventDate" "January 2006" }}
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
{{ range .Pages.GroupByParamDate "eventDate" "January 2006" "asc" }}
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
{{ range .Pages.GroupByParamDate "eventDate" "January 2006" }}
  <p>{{ .Key }}</p>
  <ul>
    {{ range .Pages.ByTitle }}
      <li><a href="{{ .RelPermalink }}">{{ .Title }}</a></li>
    {{ end }}
  </ul>
{{ end }}
```

[`GroupByDate`]: /methods/pages/groupbydate/
[`GroupByExpiryDate`]: /methods/pages/groupbyexpirydate/
[`GroupByLastmod`]: /methods/pages/groupbylastmod/
[`GroupByPublishDate`]: /methods/pages/groupbypublishdate/
