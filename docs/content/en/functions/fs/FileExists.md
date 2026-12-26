---
title: fs.FileExists
description: Reports whether the file or directory exists in the unified file system.
categories: []
keywords: []
params:
  functions_and_methods:
    aliases: []
    returnType: bool
    signatures: [fs.FileExists PATH]
---

{{< new-in 0.174.0 />}}

The `fs.FileExists` function looks up the path in the [unified file system](g), so it includes files from [modules](g), themes, and custom mounts. The first element of the path is the component: `archetypes`, `assets`, `content`, `data`, `i18n`, `layouts`, or `static`.

With this configuration:

{{< code-toggle file=hugo >}}
[[module.mounts]]
source = 'branding'
target = 'static'
{{< /code-toggle >}}

A file at `branding/favicon.svg` is published as `/favicon.svg`, and the function returns:

```go-html-template
{{ fs.FileExists "static/favicon.svg" }} → true
{{ os.FileExists "static/favicon.svg" }} → false
```

For a multihost site, `static` refers to the static files of the current language.
