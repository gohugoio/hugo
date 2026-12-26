---
title: Hour
description: Returns the hour within the day of the given time.Time value, in the range [0, 23].
params:
  functions_and_methods:
    returnType: int
    signatures: [TIME.Hour]
---

## Usage

The `Hour` method on a [`time.Time`][] value returns the hour within the day of the given time, in the range `[0, 23]`.

## Examples

```go-html-template
{{ $t := time "2023-01-27T23:44:58-08:00" }}
{{ $t.Hour }} → 23
```

[`time.Time`]: /quick-reference/data-types/#dates-and-times
