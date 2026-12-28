---
title: Month
description: Returns the month of the year of the given time.Time value.
params:
  functions_and_methods:
    returnType: time.Month
    signatures: [TIME.Month]
---

## Usage

The `Month` method on a [`time.Time`][] value returns the month of the year of the given time as a `time.Month` value. When you print a `time.Month` value, Hugo renders the English name of the month. To get the name as a string, call the `String` method on the `time.Month` value. To get the month as an integer in the range `[1, 12]`, pass the `time.Month` value to the [`cast.ToInt`][] function.

To get a localized name of the month, use the [`time.Format`][] function instead.

## Examples

Converting the `time.Month` value to a string:

```go-html-template
{{ $t := time "2023-01-27T23:44:58-08:00" }}
{{ $t.Month.String }} → January
```

Converting the `time.Month` value to an integer:

```go-html-template
{{ $t := time "2023-01-27T23:44:58-08:00" }}
{{ $t.Month | int }} → 1
```

[`cast.ToInt`]: /functions/cast/toint/
[`time.Format`]: /functions/time/format/
[`time.Time`]: /quick-reference/data-types/#dates-and-times
