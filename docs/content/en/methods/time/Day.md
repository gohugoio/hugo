---
title: Day
description: Returns the day of the month of the given time.Time value.
params:
  functions_and_methods:
    returnType: int
    signatures: [TIME.Day]
---

## Usage

The `Day` method on a [`time.Time`][] value returns the day of the month of the given time, in the range `[1, 31]`.

## Examples

```go-html-template
{{ $t := time "2023-01-27T23:44:58-08:00" }}
{{ $t.Day }} → 27
```

[`time.Time`]: /quick-reference/data-types/#dates-and-times
