---
title: compare.Ne
linkTitle: Ne
description: Reports whether the first argument is not equal to any of the subsequent arguments.
params:
  functions_and_methods:
    aliases: [ne]
    returnType: bool
    signatures: ['compare.Ne ARG1 ARG2 [ARG...]']
---

## Usage

The `compare.Ne` function reports whether the first argument is not equal to any of the subsequent arguments. Numbers are compared by value, regardless of type. You can also use this function to compare strings, boolean values, dates, and other comparable data types.

{{% include "/_common/time-comparison-note.md" %}}

## Examples

```go-html-template
{{ compare.Ne 1 1 }} → false
{{ compare.Ne 1 2 }} → true

{{ compare.Ne 1 1 1 }} → false
{{ compare.Ne 1 1 2 }} → false
{{ compare.Ne 1 2 1 }} → false
{{ compare.Ne 1 2 2 }} → true
```

Comparing numbers of different types:

```go-html-template
{{ compare.Ne 1 1.0 }} → false
```

Comparing other data types:

```go-html-template
{{ compare.Ne "ab" "a" }} → true
{{ compare.Ne now (time "1964-12-30") }} → true
{{ compare.Ne true false }} → true
```

Comparing the same moment in different time zones:

```go-html-template
{{ $utc := time.AsTime "2023-07-19T17:42:36Z" }}
{{ $tokyo := $utc | time.In "Asia/Tokyo" }}
{{ compare.Ne $utc $tokyo }} → false
```
