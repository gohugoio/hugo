---
title: Sections
description: Returns a collection of section pages, one for each immediate descendant section of the given page.
params:
  functions_and_methods:
    returnType: page.Pages
    signatures: [PAGE.Sections]
  topics: [page collection]
---

## Usage

The `Sections` method on a `Page` object returns a collection of [section pages](g), one for each immediate descendant [section](g) of the given page, in the [default sort order](g). On the home page, the collection contains the section pages of the top-level sections. On any other [page kind](g), the collection contains no pages unless the given page is a section page with descendant sections.

To get the top-level section pages from any page, use the [`Sections`][site-sections] method on a `Site` object instead. To change the sort order or group the pages, use any of the `Pages` [sorting methods][] or [grouping methods][].

## Examples

These examples use this content structure:

```tree
content/
├── auctions/
│   ├── 2023-11/
│   │   ├── _index.md     <-- front matter: title = 'Auctions in November 2023', weight = 202311
│   │   ├── auction-1.md
│   │   └── auction-2.md
│   ├── 2023-12/
│   │   ├── _index.md     <-- front matter: title = 'Auctions in December 2023', weight = 202312
│   │   ├── auction-3.md
│   │   └── auction-4.md
│   ├── _index.md         <-- front matter: title = 'Auctions', weight = 30
│   ├── bidding.md
│   └── payment.md
├── books/
│   ├── _index.md         <-- front matter: title = 'Books', weight = 20
│   ├── book-1.md
│   └── book-2.md
├── films/
│   ├── _index.md         <-- front matter: title = 'Films', weight = 10
│   ├── film-1.md
│   └── film-2.md
└── _index.md
```

Rendering a list of links to the section pages in the collection:

```go-html-template
{{ range .Sections }}
  <h2><a href="{{ .RelPermalink }}">{{ .LinkTitle }}</a></h2>
{{ end }}
```

On the home page, Hugo renders this to:

```html
<h2><a href="/films/">Films</a></h2>
<h2><a href="/books/">Books</a></h2>
<h2><a href="/auctions/">Auctions</a></h2>
```

On the auctions page, Hugo renders this to:

```html
<h2><a href="/auctions/2023-11/">Auctions in November 2023</a></h2>
<h2><a href="/auctions/2023-12/">Auctions in December 2023</a></h2>
```

Rendering the section pages in the collection sorted by title:

```go-html-template
{{ range .Sections.ByTitle }}
  <h2><a href="{{ .RelPermalink }}">{{ .LinkTitle }}</a></h2>
{{ end }}
```

On the home page, Hugo renders this to:

```html
<h2><a href="/auctions/">Auctions</a></h2>
<h2><a href="/books/">Books</a></h2>
<h2><a href="/films/">Films</a></h2>
```

[grouping methods]: /quick-reference/page-collections/#group
[site-sections]: /methods/site/sections/
[sorting methods]: /quick-reference/page-collections/#sort
