---
title: strings.HasSuffix
linkTitle: HasSuffix
description: Reports whether the given string ends with the given suffix.
params:
  functions_and_methods:
    aliases: [hasSuffix]
    returnType: bool
    signatures: [strings.HasSuffix STRING SUFFIX]
---

## Usage

The `strings.HasSuffix` function reports whether the given string ends with the given suffix.

## Examples

```go-html-template
{{ strings.HasSuffix "Hugo" "go" }} → true
```
