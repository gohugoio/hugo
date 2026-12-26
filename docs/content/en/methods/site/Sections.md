---
title: Sections
description: Returns a collection of top-level section pages in the given site.
params:
  functions_and_methods:
    returnType: page.Pages
    signatures: [SITE.Sections]
  topics: [site collection]
---

## Usage

The `Sections` method on a `Site` object returns a collection of top-level [section pages](g) in the given site, in the [default sort order](g). The method returns the same collection from any page.

To get the section pages of the immediate descendant sections of a given page, use the [`Sections`][page-sections] method on a `Page` object instead. To change the sort order or group the pages, use any of the `Pages` [sorting methods][] or [grouping methods][].

## Examples

This example uses this content structure:

```tree
content/
├── books/
│   ├── book-1.md
│   └── book-2.md
├── films/
│   ├── film-1.md
│   └── film-2.md
└── _index.md
```

Rendering a list of links to the section pages in the collection:

```go-html-template
{{ range site.Sections }}
  <h2><a href="{{ .RelPermalink }}">{{ .LinkTitle }}</a></h2>
{{ end }}
```

Hugo renders this to:

```html
<h2><a href="/books/">Books</a></h2>
<h2><a href="/films/">Films</a></h2>
```

[grouping methods]: /quick-reference/page-collections/#group
[page-sections]: /methods/page/sections/
[sorting methods]: /quick-reference/page-collections/#sort
