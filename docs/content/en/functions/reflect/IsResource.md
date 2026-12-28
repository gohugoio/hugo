---
title: reflect.IsResource
linkTitle: IsResource
description: Reports whether the given value is a Resource object.
params:
  functions_and_methods:
    aliases: []
    returnType: bool
    signatures: [reflect.IsResource INPUT]
---

{{< new-in 0.154.0 />}}

## Usage

The `reflect.IsResource` function reports whether the given value is a `Resource` object. The function returns `true` for any [resource](g), regardless of its [resource type](g), and for any `Page` object.

## Examples

These examples use this project structure:

```tree
project/
├── assets/
│   ├── a.json
│   ├── b.avif
│   └── c.jpg
└── content/
    └── example/
        ├── index.md
        ├── d.json
        ├── e.avif
        └── f.jpg
```

Global resources:

```go-html-template {file="layouts/page.html"}
{{ with resources.Get "a.json" }}
  {{ reflect.IsResource . }} → true
{{ end }}

{{ with resources.Get "b.avif" }}
  {{ reflect.IsResource . }} → true
{{ end }}

{{ with resources.Get "c.jpg" }}
  {{ reflect.IsResource . }} → true
{{ end }}
```

Page resources:

```go-html-template {file="layouts/page.html"}
{{ with .Resources.Get "d.json" }}
  {{ reflect.IsResource . }} → true
{{ end }}

{{ with .Resources.Get "e.avif" }}
  {{ reflect.IsResource . }} → true
{{ end }}

{{ with .Resources.Get "f.jpg" }}
  {{ reflect.IsResource . }} → true
{{ end }}
```

A page:

```go-html-template {file="layouts/page.html"}
{{ with site.GetPage "/example" }}
  {{ reflect.IsResource . }} → true
{{ end }}
```
