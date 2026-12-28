---
title: IsZero
description: Reports whether the given time.Time value represents the zero time instant, January 1, year 1, 00:00:00 UTC.
params:
  functions_and_methods:
    returnType: bool
    signatures: [TIME.IsZero]
---

## Usage

The `IsZero` method on a [`time.Time`][] value reports whether the given time is the [zero time](g). Use this method to determine whether a date is set, such as one of the four predefined [front matter dates][], which are the zero time when not defined.

## Examples

```go-html-template
{{ $t1 := time "2023-01-01T00:00:00-08:00" }}
{{ $t2 := time "0001-01-01T00:00:00-00:00" }}

{{ $t1.IsZero }} → false
{{ $t2.IsZero }} → true
```

Rendering the expiry date of a page only if it is set:

```go-html-template
{{ if not .ExpiryDate.IsZero }}
  {{ .ExpiryDate | dateFormat ":date_long" }}
{{ end }}
```

[`time.Time`]: /quick-reference/data-types/#dates-and-times
[front matter dates]: /content-management/front-matter/#dates
