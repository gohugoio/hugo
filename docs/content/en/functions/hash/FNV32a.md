---
title: hash.FNV32a
linkTitle: FNV32a
description: Returns the 32-bit FNV (Fowler-Noll-Vo) non-cryptographic hash of the given string.
params:
  functions_and_methods:
    aliases: []
    returnType: int
    signatures: [hash.FNV32a STRING]
---

## Usage

The `hash.FNV32a` function returns the 32-bit FNV (Fowler-Noll-Vo) non-cryptographic hash of the given string.

## Examples

```go-html-template
{{ hash.FNV32a "Hello world" }} → 1498229191
```
