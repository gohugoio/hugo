---
title: hugo.GoVersion
linkTitle: GoVersion
description: Returns the Go version used to compile the Hugo binary.
params:
  functions_and_methods:
    aliases: []
    returnType: string
    signatures: [hugo.GoVersion]
---

## Usage

The `hugo.GoVersion` function returns the Go version used to compile the Hugo binary.

## Examples

```go-html-template
{{ hugo.GoVersion }} → go1.27.5
```
