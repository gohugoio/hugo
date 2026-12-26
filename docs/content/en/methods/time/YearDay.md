---
title: YearDay
description: Returns the day of the year of the given time.Time value, in the range [1, 365] for non-leap years, and [1, 366] in leap years.
params:
  functions_and_methods:
    returnType: int
    signatures: [TIME.YearDay]
---

## Usage

The `YearDay` method on a [`time.Time`][] value returns the day of the year of the given time, in the range `[1, 365]` for non-leap years, and `[1, 366]` in leap years.

## Examples

```go-html-template
{{ $t := time "2023-01-27T23:44:58-08:00" }}
{{ $t.YearDay }} → 27
```

The last day of a leap year:

```go-html-template
{{ $t := time "2024-12-31" }}
{{ $t.YearDay }} → 366
```

[`time.Time`]: /quick-reference/data-types/#dates-and-times
