---
title: ByLanguage
description: Returns the given page collection sorted by language.
params:
  functions_and_methods:
    returnType: page.Pages
    signatures: [PAGES.ByLanguage]
---

## Usage

The `ByLanguage` method on a `Pages` object returns the given page collection sorted by language. To sort in descending order, chain the [`Reverse`][] method.

Hugo sorts the page collection using these criteria, in order:

1. Language weight, in ascending order, with languages that have a weight of `0` at the end
1. Date, in descending order
1. Link title, in ascending order
1. Language code, in ascending order

You rarely need this method. Page collections that contain more than one language, such as those returned by the [`Rotate`][], [`Translations`][], or [`AllTranslations`][] methods on a `Page` object, are already sorted by language weight.

## Examples

This example adds the pages from every site to a single page collection, then sorts the collection by language:

```go-html-template
{{ $p := slice }}
{{ range hugo.Sites }}
  {{ range .Pages }}
    {{ $p = $p | append . }}
  {{ end }}
{{ end }}

{{ range $p.ByLanguage }}
  <h2><a href="{{ .RelPermalink }}">{{ .LinkTitle }}</a></h2>
{{ end }}
```

Sorting by language in descending order:

```go-html-template
{{ range $p.ByLanguage.Reverse }}
  <h2><a href="{{ .RelPermalink }}">{{ .LinkTitle }}</a></h2>
{{ end }}
```

[`AllTranslations`]: /methods/page/alltranslations/
[`Reverse`]: /methods/pages/reverse/
[`Rotate`]: /methods/page/rotate/
[`Translations`]: /methods/page/translations/
