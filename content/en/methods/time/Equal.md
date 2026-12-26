---
title: Equal
description: Reports whether TIME1 is equal to TIME2.
params:
  functions_and_methods:
    returnType: bool
    signatures: [TIME1.Equal TIME2]
---

## Usage

The `Equal` method on a [`time.Time`][] value reports whether `TIME1` is equal to `TIME2`. The method compares the moments that the values represent, regardless of their time zones. You can also compare two `time.Time` values with the [`compare.Eq`][] function. If `TIME2` is a string, convert it to a `time.Time` value with the [`time.AsTime`][] function first. Otherwise, the build fails.

## Examples

```go-html-template
{{ $t1 := time "2023-01-01T17:00:00-08:00" }}
{{ $t2 := time "2023-01-01T20:00:00-05:00" }}

{{ $t1.Equal $t2 }} → true
```

[`compare.Eq`]: /functions/compare/eq/
[`time.AsTime`]: /functions/time/astime/
[`time.Time`]: /quick-reference/data-types/#dates-and-times
