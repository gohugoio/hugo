---
title: strings.FirstLower
linkTitle: FirstLower
description: Returns the given string, converting the first character to lowercase.
params:
  functions_and_methods:
    aliases: []
    returnType: string
    signatures: [strings.FirstLower STRING]
---

{{< new-in 0.167.0 />}}

## Usage

The `strings.FirstLower` function returns the given string, converting the first character to lowercase.

## Examples

```go-html-template
{{ strings.FirstLower "HUGO" }} → hUGO
```
