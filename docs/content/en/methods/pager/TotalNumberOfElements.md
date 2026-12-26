---
title: TotalNumberOfElements
description: Returns the number of pages in the paginator that contains the given pager.
params:
  functions_and_methods:
    returnType: int
    signatures: [PAGER.TotalNumberOfElements]
---

## Usage

The `TotalNumberOfElements` method on a `Pager` object returns the number of pages in the paginator that contains the given pager. This is the number of pages in the paginated collection. When you paginate a page group, the method counts the pages, not the groups.

{{% include "/_common/pager-paginator.md" %}}

Use the [`NumberOfElements`][] method to get the number of pages in the given pager.

## Examples

This example paginates the five pages in the `posts` section, two pages per pager, and returns the same value on every pager:

```go-html-template
{{ $pages := where site.RegularPages "Type" "posts" }}
{{ $paginator := .Paginate $pages 2 }}
{{ $paginator.TotalNumberOfElements }} → 5
```

[`NumberOfElements`]: /methods/pager/numberofelements/
