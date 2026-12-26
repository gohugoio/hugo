---
title: Year
description: Returns the year of the given time.Time value.
params:
  functions_and_methods:
    returnType: int
    signatures: [TIME.Year]
---

## Usage

The `Year` method on a [`time.Time`][] value returns the year of the given time.

## Examples

```go-html-template
{{ $t := time "2023-01-27T23:44:58-08:00" }}
{{ $t.Year }} → 2023
```

[`time.Time`]: /quick-reference/data-types/#dates-and-times
