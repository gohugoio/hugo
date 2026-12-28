---
title: Minute
description: Returns the minute offset within the hour of the given time.Time value, in the range [0, 59].
params:
  functions_and_methods:
    returnType: int
    signatures: [TIME.Minute]
---

## Usage

The `Minute` method on a [`time.Time`][] value returns the minute offset within the hour of the given time, in the range `[0, 59]`.

## Examples

```go-html-template
{{ $t := time "2023-01-27T23:44:58-08:00" }}
{{ $t.Minute }} → 44
```

[`time.Time`]: /quick-reference/data-types/#dates-and-times
