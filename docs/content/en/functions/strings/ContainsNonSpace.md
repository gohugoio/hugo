---
title: strings.ContainsNonSpace
linkTitle: ContainsNonSpace
description: Reports whether the given string contains any non-space characters as defined by Unicode.
params:
  functions_and_methods:
    aliases: []
    returnType: bool
    signatures: [strings.ContainsNonSpace STRING]
---

## Usage

The `strings.ContainsNonSpace` function reports whether the given string contains any non-space characters as defined by Unicode. Whitespace characters include `\t`, `\n`, `\v`, `\f`, `\r`, and characters in the [Unicode Space Separator][] category.

## Examples

```go-html-template
{{ strings.ContainsNonSpace "\n" }} → false
{{ strings.ContainsNonSpace " " }} → false
{{ strings.ContainsNonSpace "\n abc" }} → true
```

[Unicode Space Separator]: https://www.compart.com/en/unicode/category/Zs
