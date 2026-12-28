---
title: Second
description: Returns the second offset within the minute of the given time.Time value, in the range [0, 59].
params:
  functions_and_methods:
    returnType: int
    signatures: [TIME.Second]
---

## Usage

The `Second` method on a [`time.Time`][] value returns the second offset within the minute of the given time, in the range `[0, 59]`.

## Examples

```go-html-template
{{ $t := time "2023-01-27T23:44:58-08:00" }}
{{ $t.Second }} → 58
```

[`time.Time`]: /quick-reference/data-types/#dates-and-times
