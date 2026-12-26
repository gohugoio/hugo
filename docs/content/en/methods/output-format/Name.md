---
title: Name
description: Returns the identifier of the given output format.
params:
  functions_and_methods:
    returnType: string
    signatures: [OUTPUTFORMAT.Name]
---

## Usage

The `Name` method on an `OutputFormat` object returns the identifier of the given [output format](g), such as `html`, `json`, or `rss`. The identifier is the key that defines the output format in your project configuration, converted to lowercase. For example, the method returns `myformat` for an output format that you define as `myFormat`.

{{% include "/_common/output-format-method-note.md" %}}

## Examples

```go-html-template
{{ with site.Home.OutputFormats.Get "rss" }}
  {{ .Name }} → rss
{{ end }}
```
