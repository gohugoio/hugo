---
title: ByParam
description: Returns the given page collection sorted by the given parameter in ascending order.
params:
  functions_and_methods:
    returnType: page.Pages
    signatures: [PAGES.ByParam PARAM]
---

## Usage

The `ByParam` method on a `Pages` object returns the given page collection sorted by the value of the given [page parameter](g) in ascending order. To sort in descending order, chain the [`Reverse`][] method. To sort by a [predefined field](g), use the corresponding sorting method, such as [`ByWeight`][], or pass the name of the corresponding `Page` method to the [`collections.Sort`][] function.

{{< deprecated-in 0.169.0 >}}
Passing the name of a predefined field, such as `weight`, to the `ByParam` method is deprecated. Use the corresponding sorting method instead, such as `ByWeight`. Hugo does not log a deprecation warning in every case.
{{< /deprecated-in >}}

If a page does not have the parameter in front matter, Hugo uses the value of the parameter in your project configuration, if any. Hugo compares two numbers by value, and compares any other two values as strings, according to the rules of the current language. Hugo places pages without a value at the end of the collection. Pages with the same value keep their order from the given page collection.

## Arguments

`PARAM`
: (`string`) The name of the parameter. The name is case-insensitive. Use dot notation to access a nested parameter, such as `author.last_name`.

## Examples

Sorting by the `author` parameter:

```go-html-template
{{ range .Pages.ByParam "author" }}
  <h2><a href="{{ .RelPermalink }}">{{ .LinkTitle }}</a></h2>
{{ end }}
```

Sorting by the `author` parameter in descending order:

```go-html-template
{{ range (.Pages.ByParam "author").Reverse }}
  <h2><a href="{{ .RelPermalink }}">{{ .LinkTitle }}</a></h2>
{{ end }}
```

Sorting by the nested `author.last_name` parameter:

```go-html-template
{{ range .Pages.ByParam "author.last_name" }}
  <h2><a href="{{ .RelPermalink }}">{{ .LinkTitle }}</a></h2>
{{ end }}
```

[`ByWeight`]: /methods/pages/byweight/
[`Reverse`]: /methods/pages/reverse/
[`collections.Sort`]: /functions/collections/sort/
