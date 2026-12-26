---
title: compare.Ge
linkTitle: Ge
description: Reports whether the first argument is greater than or equal to all of the subsequent arguments.
params:
  functions_and_methods:
    aliases: [ge]
    returnType: bool
    signatures: ['compare.Ge ARG1 ARG2 [ARG...]']
---

## Usage

The `compare.Ge` function reports whether the first argument is greater than or equal to all of the subsequent arguments. Numbers are compared by value, regardless of type. You can also use this function to compare strings, boolean values, dates, and other comparable data types.

{{% include "/_common/time-comparison-note.md" %}}

## Examples

```go-html-template
{{ compare.Ge 1 1 }} → true
{{ compare.Ge 1 2 }} → false
{{ compare.Ge 2 1 }} → true

{{ compare.Ge 1 1 1 }} → true
{{ compare.Ge 1 1 2 }} → false
{{ compare.Ge 1 2 1 }} → false
{{ compare.Ge 1 2 2 }} → false

{{ compare.Ge 2 1 1 }} → true
{{ compare.Ge 2 1 2 }} → true
{{ compare.Ge 2 2 1 }} → true
```

Comparing numbers of different types:

```go-html-template
{{ compare.Ge 1 1.0 }} → true
```

Comparing other data types:

```go-html-template
{{ compare.Ge "ab" "a" }} → true
{{ compare.Ge now (time "1964-12-30") }} → true
{{ compare.Ge true false }} → true
```

Comparing the same moment in different time zones:

```go-html-template
{{ $utc := time.AsTime "2023-07-19T17:42:36Z" }}
{{ $tokyo := $utc | time.In "Asia/Tokyo" }}
{{ compare.Ge $utc $tokyo }} → true
```
