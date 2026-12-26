---
title: Limit
description: Returns the given page collection, limited to the specified number of pages.
params:
  functions_and_methods:
    returnType: page.Pages
    signatures: [PAGES.Limit LIMIT]
---

## Usage

The `Limit` method on a `Pages` object returns the given page collection, limited to the specified number of pages. The method returns the first `LIMIT` pages, in their current order. To limit the collection after sorting it, call a sorting method first, such as [`ByTitle`][].

## Arguments

`LIMIT`
: (`int`) The maximum number of pages to return. If the value is `0`, the method returns an empty collection. If the value is greater than or equal to the number of pages, the method returns all of the pages. A negative value causes the build to fail.

## Examples

Rendering the first three pages:

```go-html-template
{{ range .Pages.Limit 3 }}
  <h2><a href="{{ .RelPermalink }}">{{ .LinkTitle }}</a></h2>
{{ end }}
```

Rendering the first three pages after sorting by title:

```go-html-template
{{ range .Pages.ByTitle.Limit 3 }}
  <h2><a href="{{ .RelPermalink }}">{{ .LinkTitle }}</a></h2>
{{ end }}
```

[`ByTitle`]: /methods/pages/bytitle/
