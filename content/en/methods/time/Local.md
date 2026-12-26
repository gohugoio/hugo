---
title: Local
description: Returns the given time.Time value converted to the time zone of the system running Hugo.
params:
  functions_and_methods:
    returnType: time.Time
    signatures: [TIME.Local]
---

## Usage

The `Local` method on a [`time.Time`][] value returns the given time converted to the time zone of the system running Hugo. The returned value represents the same moment, so the result depends on the system. The [`timeZone`][] setting in your project configuration does not affect the result. To get the same result on every system, use the [`time.In`][] function to convert the value to a specific [time zone](g).

## Examples

This example uses a system set to the `America/Los_Angeles` time zone:

```go-html-template
{{ $t := time "2023-01-28T07:44:58+00:00" }}
{{ $t.Local }} → 2023-01-27 23:44:58 -0800 PST
```

[`time.In`]: /functions/time/in/
[`time.Time`]: /quick-reference/data-types/#dates-and-times
[`timeZone`]: /configuration/all/#timezone
