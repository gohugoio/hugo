---
title: Add
description: Returns the given time.Time value plus the given duration.
params:
  functions_and_methods:
    returnType: time.Time
    signatures: [TIME.Add DURATION]
---

## Usage

The `Add` method on a [`time.Time`][] value returns the given time plus the given [duration](g). To subtract a duration, pass a negative duration. To add a number of years, months, or days, use the [`AddDate`][] method.

## Arguments

`DURATION`
: (`time.Duration` or `int`) The duration to add. Create the duration with the [`time.ParseDuration`][] or [`time.Duration`][] function. If you pass an integer, the method treats it as a number of nanoseconds. Passing a string, such as `"1h"`, causes the build to fail.

## Examples

```go-html-template
{{ $t := time "2023-01-27T23:44:58" "America/Los_Angeles" }}

{{ $t.Add (time.ParseDuration "3h20m10s") }} → 2023-01-28 03:05:08 -0800 PST
{{ $t.Add (time.ParseDuration "-3h20m10s") }} → 2023-01-27 20:24:48 -0800 PST
```

Adding a duration created with the `time.Duration` function:

```go-html-template
{{ $t := time "2023-01-27T23:44:58" "America/Los_Angeles" }}

{{ $t.Add (time.Duration "hour" 2) }} → 2023-01-28 01:44:58 -0800 PST
```

[`AddDate`]: /methods/time/adddate/
[`time.Duration`]: /functions/time/duration/
[`time.ParseDuration`]: /functions/time/parseduration/
[`time.Time`]: /quick-reference/data-types/#dates-and-times
