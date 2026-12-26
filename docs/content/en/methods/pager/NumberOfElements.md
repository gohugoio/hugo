---
title: NumberOfElements
description: Returns the number of pages in the given pager.
params:
  functions_and_methods:
    returnType: int
    signatures: [PAGER.NumberOfElements]
---

## Usage

The `NumberOfElements` method on a `Pager` object returns the number of pages in the given pager. When you paginate a page group, the method counts the pages, not the groups. If the paginated collection is empty, the method returns `0`.

Use the [`TotalNumberOfElements`][] method to get the number of pages in all of the pagers.

## Examples

This example paginates the five pages in the `posts` section, two pages per pager:

```go-html-template
{{ $pages := where site.RegularPages "Type" "posts" }}
{{ $paginator := .Paginate $pages 2 }}
{{ $paginator.NumberOfElements }} → 2
```

On the third pager, which contains the last page, the method returns `1`.

[`TotalNumberOfElements`]: /methods/pager/totalnumberofelements/
