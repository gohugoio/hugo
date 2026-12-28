---
title: Page
description: Returns the Page object from which the given shortcode was called.
params:
  functions_and_methods:
    returnType: page.Page
    signatures: [SHORTCODE.Page]
---

## Usage

The `Page` method on a `Shortcode` object returns the `Page` object from which the shortcode was called. Use it to access the page's title, front matter, and other values.

A shortcode is part of the content of the page, so these methods on the returned `Page` object return zero values: `Content`, `ContentWithoutSummary`, `FuzzyWordCount`, `Len`, `Plain`, `PlainWords`, `ReadingTime`, `Summary`, `Truncated`, and `WordCount`.

## Examples

The front matter of this page sets the title and three parameters:

{{< code-toggle file=content/books/les-miserables.md fm=true >}}
title = 'Les Misérables'
[params]
author = 'Victor Hugo'
publication_year = 1862
isbn = '978-0451419439'
{{< /code-toggle >}}

The content of the page calls a `book-details` shortcode:

```md {file="content/books/les-miserables.md"}
{{</* book-details */>}}
```

This _shortcode_ template uses the `Page` method to access the page's title and parameters:

```go-html-template {file="layouts/_shortcodes/book-details.html"}
<ul>
  <li>Title: {{ .Page.Title }}</li>
  <li>Author: {{ .Page.Params.author }}</li>
  <li>Published: {{ .Page.Params.publication_year }}</li>
  <li>ISBN: {{ .Page.Params.isbn }}</li>
</ul>
```

Hugo renders this to:

```html
<ul>
  <li>Title: Les Misérables</li>
  <li>Author: Victor Hugo</li>
  <li>Published: 1862</li>
  <li>ISBN: 978-0451419439</li>
</ul>
```
