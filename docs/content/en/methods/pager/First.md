---
title: First
description: Returns the first pager in the paginator that contains the given pager.
params:
  functions_and_methods:
    returnType: page.Pager
    signatures: [PAGER.First]
---

## Usage

The `First` method on a `Pager` object returns the first pager in the paginator that contains the given pager.

{{% include "/_common/pager-paginator.md" %}}

## Examples

This example paginates the five pages in the `posts` section, two pages per pager, and returns the same value on every pager:

```go-html-template
{{ $pages := where site.RegularPages "Type" "posts" }}
{{ $paginator := .Paginate $pages 2 }}
{{ $paginator.First.URL }} → /posts/
```
