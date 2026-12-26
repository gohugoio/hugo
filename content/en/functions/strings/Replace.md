---
title: strings.Replace
linkTitle: Replace
description: Returns the given string, replacing all occurrences of OLD with NEW.
params:
  functions_and_methods:
    aliases: [replace]
    returnType: string
    signatures: ['strings.Replace STRING OLD NEW [LIMIT]']
---

## Usage

The `strings.Replace` function returns the given string, replacing all occurrences of `OLD` with `NEW`. To limit the number of replacements, pass the optional `LIMIT` argument, the maximum number of replacements to make. If `LIMIT` is `0`, the function makes no replacements. If `LIMIT` is negative, the function replaces all occurrences.

## Examples

```go-html-template
{{ $s := "Batman and Robin" }}
{{ strings.Replace $s "Robin" "Catwoman" }} → Batman and Catwoman
```

Limiting the number of replacements:

```go-html-template
{{ strings.Replace "aabbaabb" "a" "z" 2 }} → zzbbaabb
```
