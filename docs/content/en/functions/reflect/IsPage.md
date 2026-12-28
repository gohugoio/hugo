---
title: reflect.IsPage
linkTitle: IsPage
description: Reports whether the given value is a Page object.
params:
  functions_and_methods:
    aliases: []
    returnType: bool
    signatures: [reflect.IsPage INPUT]
---

{{< new-in 0.154.0 />}}

## Usage

The `reflect.IsPage` function reports whether the given value is a `Page` object.

## Examples

```go-html-template {file="layouts/page.html"}
{{ with site.GetPage "/examples" }}
  {{ reflect.IsPage . }} → true
{{ end }}

{{ with site }}
  {{ reflect.IsPage . }} → false
{{ end }}
```
