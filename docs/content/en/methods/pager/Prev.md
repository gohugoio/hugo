---
title: Prev
description: Returns the pager before the given pager.
params:
  functions_and_methods:
    returnType: page.Pager
    signatures: [PAGER.Prev]
---

## Usage

The `Prev` method on a `Pager` object returns the pager before the given pager. If the given pager is the first pager, the method returns `nil`. Calling a method on `nil`, such as `URL`, causes the build to fail, so call the `Prev` method within a `with` statement.

{{% include "/_common/pager-paginator.md" %}}

## Examples

This example paginates the five pages in the `posts` section, two pages per pager, and renders a link to the previous pager, if any:

```go-html-template
{{ $pages := where site.RegularPages "Type" "posts" }}
{{ $paginator := .Paginate $pages 2 }}
{{ with $paginator.Prev }}
  <a href="{{ .URL }}">Previous</a>
{{ end }}
```

On the second pager, Hugo renders this to:

```html
<a href="/posts/">Previous</a>
```

On the first pager, Hugo renders nothing.
