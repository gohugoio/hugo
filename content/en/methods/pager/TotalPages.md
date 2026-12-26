---
title: TotalPages
description: Returns the number of pagers in the paginator that contains the given pager.
params:
  functions_and_methods:
    returnType: int
    signatures: [PAGER.TotalPages]
---

## Usage

The `TotalPages` method on a `Pager` object returns the number of pagers in the paginator that contains the given pager.

{{% include "/_common/pager-paginator.md" %}}

If the paginated collection is empty, the method returns `0`, although the paginator contains one pager. The embedded pagination template uses this method to render navigation only when the value is greater than `1`.

## Examples

This example paginates the five pages in the `posts` section, two pages per pager, and returns the same value on every pager:

```go-html-template
{{ $pages := where site.RegularPages "Type" "posts" }}
{{ $paginator := .Paginate $pages 2 }}
{{ $paginator.TotalPages }} → 3
```

Rendering the position of the given pager:

```go-html-template
<p>Pager {{ $paginator.PageNumber }} of {{ $paginator.TotalPages }}</p>
```

On the second pager, Hugo renders this to:

```html
<p>Pager 2 of 3</p>
```
