---
title: URL
description: Returns the server-relative URL of the given pager.
params:
  functions_and_methods:
    returnType: string
    signatures: [PAGER.URL]
---

## Usage

The `URL` method on a `Pager` object returns the [server-relative](g) URL of the given pager. The URL of the first pager is the [`RelPermalink`][] of the paginated page. The URL of each subsequent pager adds the [`path`][] setting in your project configuration and the page number, such as `/posts/page/2/`.

## Examples

These examples paginate the five pages in the `posts` section, two pages per pager, and show the value on the second pager.

With a `baseURL` that does not include a path, such as `https://example.org/`:

```go-html-template
{{ $pages := where site.RegularPages "Type" "posts" }}
{{ $paginator := .Paginate $pages 2 }}
{{ $paginator.URL }} → /posts/page/2/
```

With a `baseURL` that includes a path, such as `https://example.org/docs/`:

```go-html-template
{{ $pages := where site.RegularPages "Type" "posts" }}
{{ $paginator := .Paginate $pages 2 }}
{{ $paginator.URL }} → /docs/posts/page/2/
```

[`RelPermalink`]: /methods/page/relpermalink/
[`path`]: /configuration/pagination/#path
