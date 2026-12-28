---
title: Search metadata build hooks
linkTitle: Search metadata
description: Create search metadata build hook templates to attach custom per-page metadata to Hugo's built-in search index.
---

{{< new-in 0.173.0 />}}

## Usage

A search metadata build hook is a [build hook][] that attaches custom JSON-serializable metadata to each indexed page when Hugo builds the [search index][]. Use it to expose view-layer or computed data on search results — such as processed thumbnail URLs, star counts, formatted dates, or badges — available on each hit as `result.meta` (and on grouped results as `group.meta`) in the [`SearchClient`][] JavaScript client.

Hugo stores metadata once per page (not duplicated per fragment when [`fragments`][] is enabled), inlining it in `meta.json` when small and splitting it into bucket files (`m_*.json`) when large.

Hugo invokes the hook concurrently across indexed pages and tracks the hook template, any [partials](g), resources, and data files it accesses so incremental and fast-render server rebuilds refresh search metadata automatically.

## Context

Search metadata build hook templates receive the indexed [`Page`][] object as their [context](g), shifted to the configured search [output format](g).

## Return value

Use the [`return`][] statement to return a JSON-serializable [map](g):

- Returning a non-empty map stores that object as the page's search metadata.
- Returning no value, `nil`, an empty map, or omitting `return` stores no metadata for the page (`result.meta` is omitted).
- Returning any other type fails the build.

## Template selection

Hugo selects a search metadata build hook template from a `_build` directory using the [template lookup order][]. Name the template `search-meta.html`, and optionally include page kind, custom layout, output format, and language identifiers in the file name, such as `search-meta.page.html` or `search-meta.html.html`. Place the `_build` directory at any level of the `layouts` directory to scope the hook to a given section or content type, such as `layouts/themes/_build/search-meta.html`.

## Examples

This example generates a resized WebP thumbnail from each theme's page bundle and attaches it alongside front matter fields to pages in the `themes` section:

```go-html-template {file="layouts/themes/_build/search-meta.html" copy=true}
{{- $thumb := "" -}}
{{- with (.Resources.ByType "image").GetMatch "*tn*" -}}
  {{- $thumb = (.Resize "384x webp").RelPermalink -}}
{{- end -}}
{{- return (dict
  "thumb" $thumb
  "stars" (.Params.stars | default 0)
  "updated" (.Lastmod.Format "2006-01-02")
) -}}
```

In your search UI, read the metadata from `result.meta` (or `group.meta` when using `groupByPage: true`):

```js
const { results } = await client.search(query);
for (const r of results) {
  console.log(r.title, r.meta?.thumb, r.meta?.stars);
}
```

[`Page`]: /methods/page/
[`SearchClient`]: /methods/site/searchclient/
[`fragments`]: /configuration/search/#fragments
[`return`]: /functions/go-template/return/
[build hook]: /build-hooks/introduction/
[search index]: /configuration/search/
[template lookup order]: /templates/lookup-order/
