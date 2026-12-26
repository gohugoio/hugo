---
title: compare.Le
linkTitle: Le
description: Reports whether the first argument is less than or equal to all of the subsequent arguments.
params:
  functions_and_methods:
    aliases: [le]
    returnType: bool
    signatures: ['compare.Le ARG1 ARG2 [ARG...]']
---

## Usage

The `compare.Le` function reports whether the first argument is less than or equal to all of the subsequent arguments. Numbers are compared by value, regardless of type. You can also use this function to compare strings, boolean values, dates, and other comparable data types.

{{% include "/_common/time-comparison-note.md" %}}

## Examples

```go-html-template
{{ compare.Le 1 1 }} → true
{{ compare.Le 1 2 }} → true
{{ compare.Le 2 1 }} → false

{{ compare.Le 1 1 1 }} → true
{{ compare.Le 1 1 2 }} → true
{{ compare.Le 1 2 1 }} → true
{{ compare.Le 1 2 2 }} → true

{{ compare.Le 2 1 1 }} → false
{{ compare.Le 2 1 2 }} → false
{{ compare.Le 2 2 1 }} → false
```

Comparing numbers of different types:

```go-html-template
{{ compare.Le 1 1.0 }} → true
```

Comparing other data types:

```go-html-template
{{ compare.Le "ab" "a" }} → false
{{ compare.Le now (time "1964-12-30") }} → false
{{ compare.Le true false }} → false
```

Comparing the same moment in different time zones:

```go-html-template
{{ $utc := time.AsTime "2023-07-19T17:42:36Z" }}
{{ $tokyo := $utc | time.In "Asia/Tokyo" }}
{{ compare.Le $utc $tokyo }} → true
```
