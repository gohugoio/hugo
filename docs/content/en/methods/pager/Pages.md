---
title: Pages
description: Returns the pages in the given pager.
params:
  functions_and_methods:
    returnType: page.Pages
    signatures: [PAGER.Pages]
---

## Usage

The `Pages` method on a `Pager` object returns the pages in the given pager. If you paginate a page group, the method returns an empty collection. Use the [`PageGroups`][] method instead.

## Examples

This example paginates the five pages in the `posts` section, two pages per pager, then renders a link to each page in the given pager and the navigation between pagers:

```go-html-template
{{ $pages := where site.RegularPages "Type" "posts" }}
{{ $paginator := .Paginate $pages 2 }}

{{ range $paginator.Pages }}
  <h2><a href="{{ .RelPermalink }}">{{ .LinkTitle }}</a></h2>
{{ end }}

{{ partial "pagination.html" . }}
```

[`PageGroups`]: /methods/pager/pagegroups/
