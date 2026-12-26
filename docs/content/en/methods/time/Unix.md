---
title: Unix
description: Returns the given time.Time value expressed as the number of seconds elapsed since January 1, 1970 UTC.
params:
  functions_and_methods:
    returnType: int64
    signatures: [TIME.Unix]
---

## Usage

The `Unix` method on a [`time.Time`][] value returns the given time expressed as the number of seconds elapsed since the [Unix epoch][], January 1, 1970 UTC. The result is the same regardless of the time zone of the `time.Time` value.

## Examples

```go-html-template
{{ $t := time "2023-01-27T23:44:58-08:00" }}
{{ $t.Unix }} → 1674891898
```

[Unix epoch]: https://en.wikipedia.org/wiki/Unix_time
[`time.Time`]: /quick-reference/data-types/#dates-and-times
