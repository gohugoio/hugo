---
title: Reverse
description: Returns the given page collection in reverse order.
params:
  functions_and_methods:
    returnType: page.Pages
    signatures: [PAGES.Reverse]
---

## Usage

The `Reverse` method on a `Pages` object returns the given page collection in reverse order. Use it with any page collection.

## Examples

Sorting by date in descending order:

```go-html-template
{{ range .Pages.ByDate.Reverse }}
  <h2><a href="{{ .RelPermalink }}">{{ .LinkTitle }}</a></h2>
{{ end }}
```
