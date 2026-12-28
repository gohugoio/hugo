---
title: ByCount
description: Returns an ordered taxonomy, sorted by the number of pages associated with each term.
params:
  functions_and_methods:
    returnType: page.OrderedTaxonomy
    signatures: [TAXONOMY.ByCount]
---

## Usage

The `ByCount` method on a `Taxonomy` object returns an [ordered taxonomy](g), sorted in descending order by the number of pages associated with each [term](g). If two terms have the same number of pages, the method sorts them by term in ascending order, without the language-specific rules that the [`Alphabetical`][] method uses. A `Taxonomy` object is a [map](g), which has no order, but an ordered taxonomy is a [slice](g) that you can range through in a predictable order. Call the `Reverse` method on the result to reverse the sort order.

{{% include "/_common/taxonomy-ordered-element-methods.md" %}}

{{% include "/_common/taxonomy-get-object.md" %}}

## Examples

Rendering each term and its page count:

```go-html-template
{{ range site.Taxonomies.genres.ByCount }}
  {{ .Term }} ({{ .Count }})
{{ end }}
```

Hugo renders this to:

```text
suspense (3)
romance (2)
```

Rendering each term and its page count in reverse order:

```go-html-template
{{ range site.Taxonomies.genres.ByCount.Reverse }}
  {{ .Term }} ({{ .Count }})
{{ end }}
```

Hugo renders this to:

```text
romance (2)
suspense (3)
```

Rendering a heading and a list of links for each term:

```go-html-template
{{ range site.Taxonomies.genres.ByCount }}
  <h2><a href="{{ .Page.RelPermalink }}">{{ .Page.LinkTitle }}</a> ({{ .Count }})</h2>
  <ul>
    {{ range .Pages.ByTitle }}
      <li><a href="{{ .RelPermalink }}">{{ .Title }}</a></li>
    {{ end }}
  </ul>
{{ end }}
```

Hugo renders this to:

```html
<h2><a href="/genres/suspense/">Suspense</a> (3)</h2>
<ul>
  <li><a href="/books/and-then-there-were-none/">And then there were none</a></li>
  <li><a href="/books/death-on-the-nile/">Death on the nile</a></li>
  <li><a href="/books/jamaica-inn/">Jamaica inn</a></li>
</ul>
<h2><a href="/genres/romance/">Romance</a> (2)</h2>
<ul>
  <li><a href="/books/jamaica-inn/">Jamaica inn</a></li>
  <li><a href="/books/pride-and-prejudice/">Pride and prejudice</a></li>
</ul>
```

[`Alphabetical`]: /methods/taxonomy/alphabetical/
