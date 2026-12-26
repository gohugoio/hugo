---
title: Round
description: Returns the result of rounding TIME to the nearest multiple of DURATION since January 1, 0001, 00:00:00 UTC.
params:
  functions_and_methods:
    returnType: time.Time
    signatures: [TIME.Round DURATION]
---

## Usage

The `Round` method on a [`time.Time`][] value returns the result of rounding `TIME` to the nearest multiple of `DURATION`, rounding halfway values up. To always round down, use the [`Truncate`][] method.

The method operates on `TIME` as an absolute [duration](g) since the [zero time](g), not on the presentation form of the time. If `DURATION` is a multiple of one hour, the method may return a time with a non-zero minute, depending on the [time zone offset](g).

## Arguments

`DURATION`
: (`time.Duration` or `int`) The duration to round to a multiple of. Create the duration with the [`time.ParseDuration`][] or [`time.Duration`][] function. If you pass an integer, the method treats it as a number of nanoseconds. Passing a string, such as `"1h"`, causes the build to fail. If the value is zero or negative, the method returns `TIME` unchanged.

## Examples

```go-html-template
{{ $t := time "2023-01-27T23:44:58-08:00" }}
{{ $d := time.ParseDuration "1h" }}

{{ ($t.Round $d).Format "2006-01-02T15:04:05-07:00" }} → 2023-01-28T00:00:00-08:00
```

Rounding to one hour with a time zone offset that is not a whole number of hours:

```go-html-template
{{ $t := time "2023-01-27T23:44:58+05:30" }}
{{ $d := time.ParseDuration "1h" }}

{{ ($t.Round $d).Format "2006-01-02T15:04:05-07:00" }} → 2023-01-27T23:30:00+05:30
```

[`Truncate`]: /methods/time/truncate/
[`time.Duration`]: /functions/time/duration/
[`time.ParseDuration`]: /functions/time/parseduration/
[`time.Time`]: /quick-reference/data-types/#dates-and-times
