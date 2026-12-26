---
title: GroupBy
description: Returns the given page collection grouped by the value that the given Page method returns for each page, in ascending order.
params:
  functions_and_methods:
    returnType: page.PagesGroup
    signatures: ['PAGES.GroupBy METHOD [SORT]']
---

## Usage

The `GroupBy` method on a `Pages` object returns the given page collection grouped by the value that the `METHOD` method on a `Page` object returns for each page, with the groups in ascending order by default. Hugo sorts the groups only when `METHOD` returns a string or an integer, such as with `Section` or `Weight`. Otherwise, such as with `Date`, the order of the groups is undefined and can change from one build to the next. The pages within each group keep their order from the given page collection.

{{% include "/_common/pages-group-methods.md" %}}

## Arguments

`METHOD`
: (`string`) The name of a `Page` method that takes no arguments, such as `Section`, `Type`, or `Weight`. The name is case-sensitive. Passing the name of a parameter, such as `color` or `Params.color`, causes the build to fail. To group by a parameter, use the [`GroupByParam`][] method instead.

{{% include "/_common/pages-group-sort-argument.md" %}}

## Examples

Grouping by section:

```go-html-template
{{ range .Pages.GroupBy "Section" }}
  <p>{{ .Key }}</p>
  <ul>
    {{ range .Pages }}
      <li><a href="{{ .RelPermalink }}">{{ .LinkTitle }}</a></li>
    {{ end }}
  </ul>
{{ end }}
```

Grouping by section in descending order:

```go-html-template
{{ range .Pages.GroupBy "Section" "desc" }}
  <p>{{ .Key }}</p>
  <ul>
    {{ range .Pages }}
      <li><a href="{{ .RelPermalink }}">{{ .LinkTitle }}</a></li>
    {{ end }}
  </ul>
{{ end }}
```

[`GroupByParam`]: /methods/pages/groupbyparam/
