---
title: Nanoseconds
description: Returns the given time.Duration value as an integer number of nanoseconds.
params:
  functions_and_methods:
    returnType: int64
    signatures: [DURATION.Nanoseconds]
---

## Usage

The `Nanoseconds` method on a [`time.Duration`][] value returns the given [duration](g) as an integer number of nanoseconds. A nanosecond is the smallest unit of a duration, so the result is exact.

## Examples

```go-html-template
{{ $d := time.ParseDuration "3.5h2.5m1.5s" }}
{{ $d.Nanoseconds }} → 12751500000000
```

[`time.Duration`]: /quick-reference/data-types/#dates-and-times
