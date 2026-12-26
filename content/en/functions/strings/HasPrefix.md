---
title: strings.HasPrefix
linkTitle: HasPrefix
description: Reports whether the given string begins with the given prefix.
params:
  functions_and_methods:
    aliases: [hasPrefix]
    returnType: bool
    signatures: [strings.HasPrefix STRING PREFIX]
---

## Usage

The `strings.HasPrefix` function reports whether the given string begins with the given prefix.

## Examples

```go-html-template
{{ strings.HasPrefix "Hugo" "Hu" }} → true
```
