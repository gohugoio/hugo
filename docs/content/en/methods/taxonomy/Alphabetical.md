---
title: Alphabetical
description: Returns an ordered taxonomy, sorted alphabetically by term.
params:
  functions_and_methods:
    returnType: page.OrderedTaxonomy
    signatures: [TAXONOMY.Alphabetical]
---

## Usage

The `Alphabetical` method on a `Taxonomy` object returns an [ordered taxonomy](g), sorted alphabetically by [term](g) according to the rules of the site's language. A `Taxonomy` object is a [map](g), which has no order, but an ordered taxonomy is a [slice](g) that you can range through in a predictable order. Call the `Reverse` method on the result to reverse the sort order.

{{% include "/_common/taxonomy-ordered-element-methods.md" %}}

{{% include "/_common/taxonomy-get-object.md" %}}

## Examples

Rendering each term:

```go-html-template
{{ range site.Taxonomies.genres.Alphabetical }}
  {{ .Term }}
{{ end }}
```

Hugo renders this to:

```text
romance
suspense
```

Rendering each term in reverse order:

```go-html-template
{{ range site.Taxonomies.genres.Alphabetical.Reverse }}
  {{ .Term }}
{{ end }}
```

Hugo renders this to:

```text
suspense
romance
```

Rendering a heading and a list of links for each term:

```go-html-template
{{ range site.Taxonomies.genres.Alphabetical }}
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
<h2><a href="/genres/romance/">Romance</a> (2)</h2>
<ul>
  <li><a href="/books/jamaica-inn/">Jamaica inn</a></li>
  <li><a href="/books/pride-and-prejudice/">Pride and prejudice</a></li>
</ul>
<h2><a href="/genres/suspense/">Suspense</a> (3)</h2>
<ul>
  <li><a href="/books/and-then-there-were-none/">And then there were none</a></li>
  <li><a href="/books/death-on-the-nile/">Death on the nile</a></li>
  <li><a href="/books/jamaica-inn/">Jamaica inn</a></li>
</ul>
```
