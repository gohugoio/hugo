---
title: Round
description: Returns the result of rounding DURATION1 to the nearest multiple of DURATION2.
params:
  functions_and_methods:
    returnType: time.Duration
    signatures: [DURATION1.Round DURATION2]
---

## Usage

The `Round` method on a `time.Duration` value returns the result of rounding the [duration](g) `DURATION1` to the nearest multiple of `DURATION2`, rounding halfway values away from zero. If the result would be larger than the largest possible duration, `2562047h47m16.854775807s`, or smaller than the smallest possible duration, `-2562047h47m16.854775808s`, the method returns that limit. To round toward zero, use the [`Truncate`][] method.

## Arguments

`DURATION2`
: (`time.Duration` or `int`) The duration to round to a multiple of. Create the duration with the [`time.ParseDuration`][] or [`time.Duration`][] function. If you pass an integer, the method treats it as a number of nanoseconds. Passing a string, such as `"1h"`, causes the build to fail. If the value is zero or negative, the method returns `DURATION1` unchanged.

## Examples

```go-html-template
{{ $d := time.ParseDuration "3.5h2.5m1.5s" }}

{{ $d.Round (time.ParseDuration "2h") }} → 4h0m0s
{{ $d.Round (time.ParseDuration "3m") }} → 3h33m0s
{{ $d.Round (time.ParseDuration "4s") }} → 3h32m32s
```

Rounding 90 seconds and -90 seconds to a multiple of one minute:

```go-html-template
{{ (time.ParseDuration "90s").Round (time.ParseDuration "1m") }} → 2m0s
{{ (time.ParseDuration "-90s").Round (time.ParseDuration "1m") }} → -2m0s
```

Rounding to a multiple of one hour, expressed in nanoseconds:

```go-html-template
{{ $d := time.ParseDuration "3.5h2.5m1.5s" }}
{{ $d.Round 3600000000000 }} → 4h0m0s
```

[`Truncate`]: /methods/duration/truncate/
[`time.Duration`]: /functions/time/duration/
[`time.ParseDuration`]: /functions/time/parseduration/
