---
title: Pagers
description: Returns a slice of the pagers in the paginator that contains the given pager.
params:
  functions_and_methods:
    returnType: '[]page.Pager'
    signatures: [PAGER.Pagers]
---

## Usage

The `Pagers` method on a `Pager` object returns a slice of the pagers in the paginator that contains the given pager, ordered by page number.

{{% include "/_common/pager-paginator.md" %}}

## Examples

This example paginates the five pages in the `posts` section, two pages per pager, and returns the same value on every pager:

```go-html-template
{{ $pages := where site.RegularPages "Type" "posts" }}
{{ $paginator := .Paginate $pages 2 }}
{{ len $paginator.Pagers }} → 3
```

Rendering a link to each pager:

```go-html-template
<ul>
  {{ range $paginator.Pagers }}
    <li><a href="{{ .URL }}">{{ .PageNumber }}</a></li>
  {{ end }}
</ul>
```

Hugo renders this to:

```html
<ul>
  <li><a href="/posts/">1</a></li>
  <li><a href="/posts/page/2/">2</a></li>
  <li><a href="/posts/page/3/">3</a></li>
</ul>
```
