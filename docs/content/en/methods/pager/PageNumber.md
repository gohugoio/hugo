---
title: PageNumber
description: Returns the number of the given pager.
params:
  functions_and_methods:
    returnType: int
    signatures: [PAGER.PageNumber]
---

## Usage

The `PageNumber` method on a `Pager` object returns the number of the given pager. The first pager is number `1`.

{{% include "/_common/pager-paginator.md" %}}

## Examples

This example paginates the five pages in the `posts` section, two pages per pager, and shows the value on the second pager:

```go-html-template
{{ $pages := where site.RegularPages "Type" "posts" }}
{{ $paginator := .Paginate $pages 2 }}
{{ $paginator.PageNumber }} → 2
```

Rendering a link to each pager, marking the given pager with the `aria-current` attribute:

```go-html-template
<ul>
  {{ range $paginator.Pagers }}
    {{ if eq .PageNumber $paginator.PageNumber }}
      <li><a href="{{ .URL }}" aria-current="page">{{ .PageNumber }}</a></li>
    {{ else }}
      <li><a href="{{ .URL }}">{{ .PageNumber }}</a></li>
    {{ end }}
  {{ end }}
</ul>
```

On the second pager, Hugo renders this to:

```html
<ul>
  <li><a href="/posts/">1</a></li>
  <li><a href="/posts/page/2/" aria-current="page">2</a></li>
  <li><a href="/posts/page/3/">3</a></li>
</ul>
```
