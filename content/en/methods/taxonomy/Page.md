---
title: Page
description: Returns the taxonomy page of the given taxonomy, or nil if the taxonomy has no terms.
params:
  functions_and_methods:
    returnType: page.Page
    signatures: [TAXONOMY.Page]
---

## Usage

The `Page` method on a `Taxonomy` object returns the [taxonomy page](g) of the given taxonomy. The method returns `nil` if the taxonomy has no terms, so use the [`with`][] statement to check the result before you use it.

## Examples

```go-html-template
{{ with site.Taxonomies.tags.Page }}
  <a href="{{ .RelPermalink }}">{{ .LinkTitle }}</a>
{{ end }}
```

Hugo renders this to:

```html
<a href="/tags/">Tags</a>
```

[`with`]: /functions/go-template/with/
