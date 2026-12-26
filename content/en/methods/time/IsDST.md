---
title: IsDST
description: Reports whether the given time.Time value is in daylight saving time.
params:
  functions_and_methods:
    returnType: bool
    signatures: [TIME.IsDST]
---

## Usage

The `IsDST` method on a [`time.Time`][] value reports whether the given time is in daylight saving time. The result depends on whether the `time.Time` value has a time zone or only a time zone offset:

- If the value has a [time zone](g), such as a value returned by the [`time.In`][] function or by the [`time.AsTime`][] function with a time zone argument, the method uses the rules of that time zone.
- If the value has a [time zone offset](g) but no time zone, such as a value created from a string with an offset, the result depends on the time zone of the system running Hugo. The method returns `true` only if the offset matches the daylight saving time offset of the system's time zone on that date.

To get the same result on every system, give the value a time zone before calling the method.

## Examples

```go-html-template
{{ $t1 := time "2023-01-01" "America/Los_Angeles" }}
{{ $t2 := time "2023-07-01" "America/Los_Angeles" }}

{{ $t1.IsDST }} → false
{{ $t2.IsDST }} → true
```

Giving a value created from a string with a time zone offset a time zone:

```go-html-template
{{ $t := time "2023-07-01T00:00:00-07:00" }}
{{ (time.In "America/Los_Angeles" $t).IsDST }} → true
```

[`time.AsTime`]: /functions/time/astime/
[`time.In`]: /functions/time/in/
[`time.Time`]: /quick-reference/data-types/#dates-and-times
