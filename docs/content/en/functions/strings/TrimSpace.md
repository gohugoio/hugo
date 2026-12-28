---
title: strings.TrimSpace
linkTitle: TrimSpace
description: Returns the given string, removing leading and trailing whitespace as defined by Unicode.
params:
  functions_and_methods:
    returnType: string
    signatures: [strings.TrimSpace STRING]
---

## Usage

The `strings.TrimSpace` function returns the given string, removing leading and trailing whitespace as defined by Unicode. Whitespace characters include `\t`, `\n`, `\v`, `\f`, `\r`, and characters in the [Unicode Space Separator][] category.

## Examples

```go-html-template
{{ strings.TrimSpace "\n\r\t   foo   \n\r\t" }} → foo
```

[Unicode Space Separator]: https://www.compart.com/en/unicode/category/Zs
