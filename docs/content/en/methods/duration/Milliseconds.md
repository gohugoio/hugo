---
title: Milliseconds
description: Returns the given time.Duration value as an integer number of milliseconds.
params:
  functions_and_methods:
    returnType: int64
    signatures: [DURATION.Milliseconds]
---

## Usage

The `Milliseconds` method on a [`time.Duration`][] value returns the given [duration](g) as an integer number of milliseconds. The method discards any fraction of a millisecond, rounding toward zero.

## Examples

```go-html-template
{{ $d := time.ParseDuration "3.5h2.5m1.5s" }}
{{ $d.Milliseconds }} → 12751500
```

Converting a duration shorter than two milliseconds:

```go-html-template
{{ $d := time.ParseDuration "1999us" }}
{{ $d.Milliseconds }} → 1
```

[`time.Duration`]: /quick-reference/data-types/#dates-and-times
