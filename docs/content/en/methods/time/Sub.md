---
title: Sub
description: Returns the duration computed by subtracting TIME2 from TIME1.
params:
  functions_and_methods:
    returnType: time.Duration
    signatures: [TIME1.Sub TIME2]
---

## Usage

The `Sub` method on a [`time.Time`][] value returns the [duration](g) computed by subtracting `TIME2` from `TIME1`. If `TIME2` is after `TIME1`, the duration is negative. Use the [duration methods][] to express the result in a given unit, such as hours.

If the difference is larger than the largest possible duration, `2562047h47m16.854775807s`, or smaller than the smallest possible duration, `-2562047h47m16.854775808s`, the method returns that limit. This happens, for example, when one of the values is the [zero time](g). If `TIME2` is a string, convert it to a `time.Time` value with the [`time.AsTime`][] function first. Otherwise, the build fails.

## Examples

```go-html-template
{{ $t1 := time "2023-01-27T23:44:58-08:00" }}
{{ $t2 := time "2023-01-26T22:34:38-08:00" }}

{{ $t1.Sub $t2 }} → 25h10m20s
{{ $t2.Sub $t1 }} → -25h10m20s
```

Expressing the duration in hours:

```go-html-template
{{ $t1 := time "2023-01-27T23:44:58-08:00" }}
{{ $t2 := time "2023-01-26T22:34:38-08:00" }}

{{ ($t1.Sub $t2).Hours }} → 25.17222222222222
```

[`time.AsTime`]: /functions/time/astime/
[`time.Time`]: /quick-reference/data-types/#dates-and-times
[duration methods]: /methods/duration/
