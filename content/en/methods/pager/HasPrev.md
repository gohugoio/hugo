---
title: HasPrev
description: Reports whether there is a pager before the given pager.
params:
  functions_and_methods:
    returnType: bool
    signatures: [PAGER.HasPrev]
---

## Usage

The `HasPrev` method on a `Pager` object reports whether there is a pager before the given pager. The method returns `false` on the first pager. Use the [`Prev`][] method to get the previous pager.

{{% include "/_common/pager-paginator.md" %}}

## Examples

This example paginates the five pages in the `posts` section, two pages per pager, and shows the value on the first pager:

```go-html-template
{{ $pages := where site.RegularPages "Type" "posts" }}
{{ $paginator := .Paginate $pages 2 }}
{{ $paginator.HasPrev }} → false
```

Rendering a link to the previous pager, if any:

```go-html-template
{{ if $paginator.HasPrev }}
  <a href="{{ $paginator.Prev.URL }}">Previous</a>
{{ end }}
```

On the second pager, Hugo renders this to:

```html
<a href="/posts/">Previous</a>
```

[`Prev`]: /methods/pager/prev/
