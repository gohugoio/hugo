---
title: Hours
description: Returns the given time.Duration value as a floating-point number of hours.
params:
  functions_and_methods:
    returnType: float64
    signatures: [DURATION.Hours]
---

## Usage

The `Hours` method on a [`time.Duration`][] value returns the given [duration](g) as a floating-point number of hours, including any fraction of an hour. If the duration is negative, the result is negative.

## Examples

```go-html-template
{{ $d := time.ParseDuration "3.5h2.5m1.5s" }}
{{ $d.Hours }} → 3.5420833333333333
```

[`time.Duration`]: /quick-reference/data-types/#dates-and-times
