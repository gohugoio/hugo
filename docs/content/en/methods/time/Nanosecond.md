---
title: Nanosecond
description: Returns the nanosecond offset within the second of the given time.Time value, in the range [0, 999999999].
params:
  functions_and_methods:
    returnType: int
    signatures: [TIME.Nanosecond]
---

## Usage

The `Nanosecond` method on a [`time.Time`][] value returns the nanosecond offset within the second of the given time, in the range `[0, 999999999]`.

## Examples

```go-html-template
{{ $t := time "2023-01-27T23:44:58.123456789-08:00" }}
{{ $t.Nanosecond }} → 123456789
```

[`time.Time`]: /quick-reference/data-types/#dates-and-times
