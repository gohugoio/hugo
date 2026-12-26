---
title: HasNext
description: Reports whether there is a pager after the given pager.
params:
  functions_and_methods:
    returnType: bool
    signatures: [PAGER.HasNext]
---

## Usage

The `HasNext` method on a `Pager` object reports whether there is a pager after the given pager. The method returns `false` on the last pager. Use the [`Next`][] method to get the next pager.

{{% include "/_common/pager-paginator.md" %}}

## Examples

This example paginates the five pages in the `posts` section, two pages per pager, and shows the value on the first pager:

```go-html-template
{{ $pages := where site.RegularPages "Type" "posts" }}
{{ $paginator := .Paginate $pages 2 }}
{{ $paginator.HasNext }} → true
```

Rendering a link to the next pager, if any:

```go-html-template
{{ if $paginator.HasNext }}
  <a href="{{ $paginator.Next.URL }}">Next</a>
{{ end }}
```

On the first pager, Hugo renders this to:

```html
<a href="/posts/page/2/">Next</a>
```

[`Next`]: /methods/pager/next/
