---
title: GroupByParam
description: Returns the given page collection grouped by the given parameter in ascending order.
params:
  functions_and_methods:
    returnType: page.PagesGroup
    signatures: ['PAGES.GroupByParam PARAM [SORT]']
---

## Usage

The `GroupByParam` method on a `Pages` object returns the given page collection grouped by the value of the given [page parameter](g), with the groups in ascending order by default. To group by a [predefined field](g), pass the name of the corresponding `Page` method to the [`GroupBy`][] method.

{{< deprecated-in 0.169.0 >}}
Passing the name of a predefined field, such as `title`, to the `GroupByParam` method is deprecated. Pass the name of the corresponding `Page` method to the [`GroupBy`](/methods/pages/groupby/) method instead, such as `GroupBy "Title"`. Hugo does not log a deprecation warning in every case.
{{< /deprecated-in >}}

Hugo uses the data type of the parameter value on the first page in the collection that has the parameter, and excludes pages whose parameter value has a different data type. Hugo also excludes pages that do not have the parameter, and pages whose parameter value is a map or a slice. Hugo sorts the groups only when the parameter value is a string or an integer. Otherwise, such as with a boolean or a floating-point number, the order of the groups is undefined and can change from one build to the next. The pages within each group keep their order from the given page collection.

If no page has the parameter, the method returns an empty collection.

> [!WARNING]
> The method excludes every page whose parameter is a non-negative integer defined in YAML front matter, without an error or warning. To group by an integer parameter, define it in TOML front matter, or pass the name of a `Page` method to the [`GroupBy`][] method instead.

{{% include "/_common/pages-group-methods.md" %}}

## Arguments

`PARAM`
: (`string`) The name of the parameter. The name is case-insensitive. Use dot notation to access a nested parameter, such as `author.last_name`.

{{% include "/_common/pages-group-sort-argument.md" %}}

## Examples

Grouping by the `color` parameter:

```go-html-template
{{ range .Pages.GroupByParam "color" }}
  <p>{{ .Key | title }}</p>
  <ul>
    {{ range .Pages }}
      <li><a href="{{ .RelPermalink }}">{{ .LinkTitle }}</a></li>
    {{ end }}
  </ul>
{{ end }}
```

Grouping by the `color` parameter in descending order:

```go-html-template
{{ range .Pages.GroupByParam "color" "desc" }}
  <p>{{ .Key | title }}</p>
  <ul>
    {{ range .Pages }}
      <li><a href="{{ .RelPermalink }}">{{ .LinkTitle }}</a></li>
    {{ end }}
  </ul>
{{ end }}
```

[`GroupBy`]: /methods/pages/groupby/
