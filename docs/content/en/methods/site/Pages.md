---
title: Pages
description: Returns a collection of all pages in the given site.
params:
  functions_and_methods:
    returnType: page.Pages
    signatures: [SITE.Pages]
  topics: [site collection]
---

## Usage

The `Pages` method on a `Site` object returns a collection of all pages in the given site, in the [default sort order](g). The collection includes every [page kind](g): the home page, [section pages](g), [taxonomy pages](g), [term pages](g), and [regular pages](g).

To change the sort order or group the pages, use any of the `Pages` [sorting methods][] or [grouping methods][].

## Examples

Rendering a list of links to the pages in the collection:

```go-html-template
{{ range site.Pages }}
  <h2><a href="{{ .RelPermalink }}">{{ .LinkTitle }}</a></h2>
{{ end }}
```

Rendering the pages in the collection sorted by title:

```go-html-template
{{ range site.Pages.ByTitle }}
  <h2><a href="{{ .RelPermalink }}">{{ .LinkTitle }}</a></h2>
{{ end }}
```

[grouping methods]: /quick-reference/page-collections/#group
[sorting methods]: /quick-reference/page-collections/#sort
