---
title: PageGroups
description: Returns the page groups in the given pager.
params:
  functions_and_methods:
    returnType: page.PagesGroup
    signatures: [PAGER.PageGroups]
---

## Usage

The `PageGroups` method on a `Pager` object returns the page groups in the given pager when you paginate a page group created with any of the [grouping methods][]. If you paginate a collection of pages instead, the method returns an empty collection. Use the [`Pages`][] method instead.

Hugo divides the pages, not the groups, among the pagers. A group can span two or more pagers, so its key can appear on each of them.

## Examples

This example paginates the five pages in the `posts` section, grouped by year, two pages per pager, where three pages are from 2026 and two are from 2025:

```go-html-template
{{ $pages := where site.RegularPages "Type" "posts" }}
{{ $paginator := .Paginate ($pages.GroupByDate "2006") 2 }}

{{ range $paginator.PageGroups }}
  <h2>{{ .Key }}</h2>
  {{ range .Pages }}
    <h3><a href="{{ .RelPermalink }}">{{ .LinkTitle }}</a></h3>
  {{ end }}
{{ end }}
```

On the second pager, which contains one page from each year, Hugo renders this to:

```html
<h2>2026</h2>
<h3><a href="/posts/post-3/">Post 3</a></h3>
<h2>2025</h2>
<h3><a href="/posts/post-2/">Post 2</a></h3>
```

[`Pages`]: /methods/pager/pages/
[grouping methods]: /quick-reference/page-collections/#group
