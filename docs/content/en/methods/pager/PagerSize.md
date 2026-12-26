---
title: PagerSize
description: Returns the maximum number of pages per pager.
params:
  functions_and_methods:
    returnType: int
    signatures: [PAGER.PagerSize]
---

## Usage

The `PagerSize` method on a `Pager` object returns the maximum number of pages per pager. The last pager may contain fewer pages.

{{% include "/_common/pager-paginator.md" %}}

The value is the optional second argument of the [`Paginate`][] method on a `Page` object. If you do not pass this argument, or if you call the [`Paginator`][] method instead, the value is the [`pagerSize`][] setting in your project configuration.

## Examples

This example paginates the five pages in the `posts` section, two pages per pager:

```go-html-template
{{ $pages := where site.RegularPages "Type" "posts" }}
{{ $paginator := .Paginate $pages 2 }}
{{ $paginator.PagerSize }} → 2
```

Without the second argument, using the default `pagerSize` setting:

```go-html-template
{{ $pages := where site.RegularPages "Type" "posts" }}
{{ $paginator := .Paginate $pages }}
{{ $paginator.PagerSize }} → 10
```

[`Paginate`]: /methods/page/paginate/
[`Paginator`]: /methods/page/paginator/
[`pagerSize`]: /configuration/pagination/#pagersize
