---
title: Truncate
description: Returns the result of rounding TIME down to a multiple of DURATION since January 1, 0001, 00:00:00 UTC.
params:
  functions_and_methods:
    returnType: time.Time
    signatures: [TIME.Truncate DURATION]
---

## Usage

The `Truncate` method on a [`time.Time`][] value returns the result of rounding `TIME` down to a multiple of `DURATION`. To round to the nearest multiple, use the [`Round`][] method.

The method operates on `TIME` as an absolute [duration](g) since the [zero time](g), not on the presentation form of the time. If `DURATION` is a multiple of one hour, the method may return a time with a non-zero minute, depending on the [time zone offset](g).

## Arguments

`DURATION`
: (`time.Duration` or `int`) The duration to truncate to a multiple of. Create the duration with the [`time.ParseDuration`][] or [`time.Duration`][] function. If you pass an integer, the method treats it as a number of nanoseconds. Passing a string, such as `"1h"`, causes the build to fail. If the value is zero or negative, the method returns `TIME` unchanged.

## Examples

```go-html-template
{{ $t := time "2023-01-27T23:44:58-08:00" }}
{{ $d := time.ParseDuration "1h" }}

{{ ($t.Truncate $d).Format "2006-01-02T15:04:05-07:00" }} → 2023-01-27T23:00:00-08:00
```

Truncating to one hour with a time zone offset that is not a whole number of hours:

```go-html-template
{{ $t := time "2023-01-27T23:44:58+05:30" }}
{{ $d := time.ParseDuration "1h" }}

{{ ($t.Truncate $d).Format "2006-01-02T15:04:05-07:00" }} → 2023-01-27T23:30:00+05:30
```

[`Round`]: /methods/time/round/
[`time.Duration`]: /functions/time/duration/
[`time.ParseDuration`]: /functions/time/parseduration/
[`time.Time`]: /quick-reference/data-types/#dates-and-times
