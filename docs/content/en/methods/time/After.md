---
title: After
description: Reports whether TIME1 is after TIME2.
params:
  functions_and_methods:
    returnType: bool
    signatures: [TIME1.After TIME2]
---

## Usage

The `After` method on a [`time.Time`][] value reports whether `TIME1` is after `TIME2`. The method compares the moments that the values represent, regardless of their time zones. You can also compare two `time.Time` values with the [`compare.Gt`][] function. If `TIME2` is a string, convert it to a `time.Time` value with the [`time.AsTime`][] function first. Otherwise, the build fails.

## Examples

```go-html-template
{{ $t1 := time "2023-01-01T17:00:00-08:00" }}
{{ $t2 := time "2010-01-01T17:00:00-08:00" }}

{{ $t1.After $t2 }} → true
```

Comparing the same moment in different time zones:

```go-html-template
{{ $t1 := time "2023-01-01T17:00:00-08:00" }}
{{ $t2 := time "2023-01-01T20:00:00-05:00" }}

{{ $t1.After $t2 }} → false
```

[`compare.Gt`]: /functions/compare/gt/
[`time.AsTime`]: /functions/time/astime/
[`time.Time`]: /quick-reference/data-types/#dates-and-times
