---
title: Abs
description: Returns the absolute value of the given time.Duration value.
params:
  functions_and_methods:
    returnType: time.Duration
    signatures: [DURATION.Abs]
---

## Usage

The `Abs` method on a [`time.Duration`][] value returns the absolute value of the given [duration](g). If the duration is negative, the method returns the same duration without the minus sign. Otherwise, it returns the duration unchanged. As an exception, if the duration is the smallest possible duration, `-2562047h47m16.854775808s`, the method returns the largest possible duration, `2562047h47m16.854775807s`, which is 1 nanosecond shorter.

## Examples

```go-html-template
{{ $d := time.ParseDuration "-3h" }}
{{ $d.Abs }} → 3h0m0s
```

[`time.Duration`]: /quick-reference/data-types/#dates-and-times
