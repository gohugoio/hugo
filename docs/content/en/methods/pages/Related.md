---
title: Related
description: Returns a collection of pages related to the given page.
params:
  functions_and_methods:
    returnType: page.Pages
    signatures:
      - PAGES.Related PAGE
      - PAGES.Related OPTIONS
---

## Usage

The `Related` method on a `Pages` object returns the pages from the given page collection that are [related][] to the given page, or that match the given options. Hugo ranks the pages using the indices in your [related content configuration][], and excludes the given page, or the page in the `document` option, from the result. If the given page collection is empty, the method returns an empty collection.

By default, the result includes only pages with a publish date on or before that of the given page, or the page in the `document` option. To include newer pages, set [`includeNewer`][] to `true` in your related content configuration.

## Arguments

`PAGE`
: (`page.Page`) The page for which to find related content. Hugo searches every index in your related content configuration.

`OPTIONS`
: (`map`) See [options](#options).

## Options

Specify at least one of the `document`, `fragments`, or `namedSlices` options. Otherwise, the method returns an empty collection.

`document`
: (`page.Page`) The page for which to find related content.

`fragments`
: (`[]string`) The [fragment](g) identifiers to search for in indices of type `fragments`.

`indices`
: (`[]string`) The names of the indices to search for the `document` and `fragments` options. The `namedSlices` option always searches the indices named by its keys. Default is every index in your related content configuration. Each name must match an index name in your related content configuration exactly, in lower case. Otherwise, the build fails. For example, if the index name is `params.tags`, use `params.tags`, not `tags`.

`namedSlices`
: (`slice`) The keywords to search for, each a `KeyValues` value created with the [`collections.KeyVals`][] function. The key of each `KeyValues` value must match an index name in your related content configuration exactly, in lower case. Otherwise, the build fails. For example, if the index name is `params.tags`, use `params.tags`, not `tags`.

## Examples

Passing the current page:

```go-html-template {file="layouts/page.html"}
{{ with site.RegularPages.Related . | first 5 }}
  <p>Related pages:</p>
  <ul>
    {{ range . }}
      <li><a href="{{ .RelPermalink }}">{{ .LinkTitle }}</a></li>
    {{ end }}
  </ul>
{{ end }}
```

Passing an options map that limits the search to the `tags` and `keywords` indices:

```go-html-template {file="layouts/page.html"}
{{ $opts := dict
  "document" .
  "indices" (slice "tags" "keywords")
}}
{{ with site.RegularPages.Related $opts | first 5 }}
  <p>Related pages:</p>
  <ul>
    {{ range . }}
      <li><a href="{{ .RelPermalink }}">{{ .LinkTitle }}</a></li>
    {{ end }}
  </ul>
{{ end }}
```

Passing an options map that searches for pages with the `hugo` or `rocks` tags, without a document:

```go-html-template {file="layouts/page.html"}
{{ $opts := dict
  "namedSlices" (slice (keyVals "tags" "hugo" "rocks"))
}}
{{ with site.RegularPages.Related $opts | first 5 }}
  <p>Related pages:</p>
  <ul>
    {{ range . }}
      <li><a href="{{ .RelPermalink }}">{{ .LinkTitle }}</a></li>
    {{ end }}
  </ul>
{{ end }}
```

[`collections.KeyVals`]: /functions/collections/keyvals/
[`includeNewer`]: /configuration/related-content/#includenewer
[related]: /content-management/related-content/
[related content configuration]: /configuration/related-content/
