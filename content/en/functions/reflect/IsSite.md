---
title: reflect.IsSite
linkTitle: IsSite
description: Reports whether the given value is a Site object.
params:
  functions_and_methods:
    aliases: []
    returnType: bool
    signatures: [reflect.IsSite INPUT]
---

{{< new-in 0.154.0 />}}

## Usage

The `reflect.IsSite` function reports whether the given value is a `Site` object.

## Examples

```go-html-template {file="layouts/page.html"}
{{ with site }}
  {{ reflect.IsSite . }} → true
{{ end }}

{{ with site.GetPage "/examples" }}
  {{ reflect.IsSite . }} → false
{{ end }}
```
