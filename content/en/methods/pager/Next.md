---
title: Next
description: Returns the pager after the given pager.
params:
  functions_and_methods:
    returnType: page.Pager
    signatures: [PAGER.Next]
---

## Usage

The `Next` method on a `Pager` object returns the pager after the given pager. If the given pager is the last pager, the method returns `nil`. Calling a method on `nil`, such as `URL`, causes the build to fail, so call the `Next` method within a `with` statement.

{{% include "/_common/pager-paginator.md" %}}

## Examples

This example paginates the five pages in the `posts` section, two pages per pager, and renders a link to the next pager, if any:

```go-html-template
{{ $pages := where site.RegularPages "Type" "posts" }}
{{ $paginator := .Paginate $pages 2 }}
{{ with $paginator.Next }}
  <a href="{{ .URL }}">Next</a>
{{ end }}
```

On the first pager, Hugo renders this to:

```html
<a href="/posts/page/2/">Next</a>
```

On the last pager, Hugo renders nothing.
