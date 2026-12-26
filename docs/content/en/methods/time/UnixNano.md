---
title: UnixNano
description: Returns the given time.Time value expressed as the number of nanoseconds elapsed since January 1, 1970 UTC.
params:
  functions_and_methods:
    returnType: int64
    signatures: [TIME.UnixNano]
---

## Usage

The `UnixNano` method on a [`time.Time`][] value returns the given time expressed as the number of nanoseconds elapsed since the [Unix epoch][], January 1, 1970 UTC. The result is the same regardless of the time zone of the `time.Time` value.

If the time is before September 21, 1677, or after April 11, 2262, the result is not valid, because the number of nanoseconds does not fit in an `int64` value. This includes the [zero time](g).

## Examples

```go-html-template
{{ $t := time "2023-01-27T23:44:58-08:00" }}
{{ $t.UnixNano }} → 1674891898000000000
```

[Unix epoch]: https://en.wikipedia.org/wiki/Unix_time
[`time.Time`]: /quick-reference/data-types/#dates-and-times
