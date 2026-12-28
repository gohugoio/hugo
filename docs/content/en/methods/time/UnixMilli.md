---
title: UnixMilli
description: Returns the given time.Time value expressed as the number of milliseconds elapsed since January 1, 1970 UTC.
params:
  functions_and_methods:
    returnType: int64
    signatures: [TIME.UnixMilli]
---

## Usage

The `UnixMilli` method on a [`time.Time`][] value returns the given time expressed as the number of milliseconds elapsed since the [Unix epoch][], January 1, 1970 UTC. The result is the same regardless of the time zone of the `time.Time` value.

## Examples

```go-html-template
{{ $t := time "2023-01-27T23:44:58-08:00" }}
{{ $t.UnixMilli }} → 1674891898000
```

[Unix epoch]: https://en.wikipedia.org/wiki/Unix_time
[`time.Time`]: /quick-reference/data-types/#dates-and-times
