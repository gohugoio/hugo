---
title: Count
description: Returns the number of weighted pages to which the given term has been assigned.
params:
  functions_and_methods:
    returnType: int
    signatures: [TAXONOMY.Count TERM]
---

## Usage

The `Count` method on a `Taxonomy` object returns the number of [weighted pages](g) to which the given [term](g) has been assigned. The `TERM` argument must be a string, and the comparison is case-insensitive. The method returns `0` if the term does not exist. Any other data type, including `nil`, causes the build to fail.

{{% include "/_common/taxonomy-get-object.md" %}}

## Examples

```go-html-template
{{ site.Taxonomies.genres.Count "suspense" }} → 3
{{ site.Taxonomies.genres.Count "Suspense" }} → 3
{{ site.Taxonomies.genres.Count "fantasy" }} → 0
```
