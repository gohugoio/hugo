---
title: RegularPages
description: Returns a collection of all regular pages in the given site.
params:
  functions_and_methods:
    returnType: page.Pages
    signatures: [SITE.RegularPages]
  topics: [site collection]
---

## Usage

The `RegularPages` method on a `Site` object returns a collection of all [regular pages](g) in the given site, in the [default sort order](g). The collection includes the regular pages within every [section](g).

To get the regular pages within a given section, use the [`RegularPages`][page-regularpages] or [`RegularPagesRecursive`][] method on a `Page` object instead. To change the sort order or group the pages, use any of the `Pages` [sorting methods][] or [grouping methods][].

## Examples

Rendering a list of links to the pages in the collection:

```go-html-template
{{ range site.RegularPages }}
  <h2><a href="{{ .RelPermalink }}">{{ .LinkTitle }}</a></h2>
{{ end }}
```

Rendering the pages in the collection sorted by title:

```go-html-template
{{ range site.RegularPages.ByTitle }}
  <h2><a href="{{ .RelPermalink }}">{{ .LinkTitle }}</a></h2>
{{ end }}
```

[`RegularPagesRecursive`]: /methods/page/regularpagesrecursive/
[grouping methods]: /quick-reference/page-collections/#group
[page-regularpages]: /methods/page/regularpages/
[sorting methods]: /quick-reference/page-collections/#sort
