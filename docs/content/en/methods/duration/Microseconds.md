---
title: Microseconds
description: Returns the given time.Duration value as an integer number of microseconds.
params:
  functions_and_methods:
    returnType: int64
    signatures: [DURATION.Microseconds]
---

## Usage

The `Microseconds` method on a [`time.Duration`][] value returns the given [duration](g) as an integer number of microseconds. The method discards any fraction of a microsecond, rounding toward zero.

## Examples

```go-html-template
{{ $d := time.ParseDuration "3.5h2.5m1.5s" }}
{{ $d.Microseconds }} → 12751500000
```

Converting a duration shorter than two microseconds:

```go-html-template
{{ $d := time.ParseDuration "1999ns" }}
{{ $d.Microseconds }} → 1
```

[`time.Duration`]: /quick-reference/data-types/#dates-and-times
