---
title: Truncate
description: Returns the result of rounding DURATION1 toward zero to a multiple of DURATION2.
params:
  functions_and_methods:
    returnType: time.Duration
    signatures: [DURATION1.Truncate DURATION2]
---

## Usage

The `Truncate` method on a `time.Duration` value returns the result of rounding the [duration](g) `DURATION1` toward zero to a multiple of `DURATION2`. To round to the nearest multiple, use the [`Round`][] method.

## Arguments

`DURATION2`
: (`time.Duration` or `int`) The duration to truncate to a multiple of. Create the duration with the [`time.ParseDuration`][] or [`time.Duration`][] function. If you pass an integer, the method treats it as a number of nanoseconds. Passing a string, such as `"1h"`, causes the build to fail. If the value is zero or negative, the method returns `DURATION1` unchanged.

## Examples

```go-html-template
{{ $d := time.ParseDuration "3.5h2.5m1.5s" }}

{{ $d.Truncate (time.ParseDuration "2h") }} → 2h0m0s
{{ $d.Truncate (time.ParseDuration "3m") }} → 3h30m0s
{{ $d.Truncate (time.ParseDuration "4s") }} → 3h32m28s
```

Truncating a negative duration:

```go-html-template
{{ $d := time.ParseDuration "-90s" }}
{{ $d.Truncate (time.ParseDuration "1m") }} → -1m0s
```

Truncating to a multiple of one hour, expressed in nanoseconds:

```go-html-template
{{ $d := time.ParseDuration "3.5h2.5m1.5s" }}
{{ $d.Truncate 3600000000000 }} → 3h0m0s
```

[`Round`]: /methods/duration/round/
[`time.Duration`]: /functions/time/duration/
[`time.ParseDuration`]: /functions/time/parseduration/
