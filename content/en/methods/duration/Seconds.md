---
title: Seconds
description: Returns the given time.Duration value as a floating-point number of seconds.
params:
  functions_and_methods:
    returnType: float64
    signatures: [DURATION.Seconds]
---

## Usage

The `Seconds` method on a [`time.Duration`][] value returns the given [duration](g) as a floating-point number of seconds, including any fraction of a second. If the duration is negative, the result is negative.

## Examples

```go-html-template
{{ $d := time.ParseDuration "3.5h2.5m1.5s" }}
{{ $d.Seconds }} → 12751.5
```

[`time.Duration`]: /quick-reference/data-types/#dates-and-times
