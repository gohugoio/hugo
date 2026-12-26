---
title: Get
description: Returns a slice of weighted pages to which the given term has been assigned.
params:
  functions_and_methods:
    returnType: page.WeightedPages
    signatures: [TAXONOMY.Get TERM]
---

## Usage

The `Get` method on a `Taxonomy` object returns a slice of [weighted pages](g) to which the given [term](g) has been assigned, sorted by [taxonomic weight](g), then by the [default sort order](g). The `TERM` argument must be a string, and the comparison is case-insensitive. The method returns an empty slice if the term does not exist. Any other data type, including `nil`, causes the build to fail.

You can also access the weighted pages by [chaining](g) the term to the `Taxonomy` object, such as `site.Taxonomies.genres.suspense`, or by using the [`collections.Index`][] function. Unlike the `Get` method, these forms are case-sensitive and require the term in lowercase. You can chain the term only if it is a valid [identifier](g), so use the `Get` method for a term such as `my-genre` that contains a hyphen.

{{% include "/_common/taxonomy-get-object.md" %}}

## Examples

```go-html-template
{{ range site.Taxonomies.genres.Get "suspense" }}
  <h2><a href="{{ .RelPermalink }}">{{ .LinkTitle }}</a></h2>
{{ end }}
```

Hugo renders this to:

```html
<h2><a href="/books/and-then-there-were-none/">And then there were none</a></h2>
<h2><a href="/books/death-on-the-nile/">Death on the nile</a></h2>
<h2><a href="/books/jamaica-inn/">Jamaica inn</a></h2>
```

[`collections.Index`]: /functions/collections/indexfunction/
