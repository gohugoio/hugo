---
title: UTC
description: Returns the given time.Time value converted to UTC.
params:
  functions_and_methods:
    returnType: time.Time
    signatures: [TIME.UTC]
---

## Usage

The `UTC` method on a [`time.Time`][] value returns the given time converted to [UTC](g). The returned value represents the same moment.

## Examples

```go-html-template
{{ $t := time "2023-01-27T23:44:58-08:00" }}
{{ $t.UTC }} → 2023-01-28 07:44:58 +0000 UTC
```

[`time.Time`]: /quick-reference/data-types/#dates-and-times
