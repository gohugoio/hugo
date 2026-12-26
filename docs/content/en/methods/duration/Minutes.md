---
title: Minutes
description: Returns the given time.Duration value as a floating-point number of minutes.
params:
  functions_and_methods:
    returnType: float64
    signatures: [DURATION.Minutes]
---

## Usage

The `Minutes` method on a [`time.Duration`][] value returns the given [duration](g) as a floating-point number of minutes, including any fraction of a minute. If the duration is negative, the result is negative.

## Examples

```go-html-template
{{ $d := time.ParseDuration "3.5h2.5m1.5s" }}
{{ $d.Minutes }} → 212.525
```

[`time.Duration`]: /quick-reference/data-types/#dates-and-times
