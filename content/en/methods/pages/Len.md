---
title: Len
description: Returns the number of pages in the given page collection.
params:
  functions_and_methods:
    returnType: int
    signatures: [PAGES.Len]
---

## Usage

The `Len` method on a `Pages` object returns the number of pages in the given page collection. If the collection is empty, the method returns `0`.

## Examples

Given a section with three pages:

```go-html-template
{{ .Pages.Len }} → 3
```
