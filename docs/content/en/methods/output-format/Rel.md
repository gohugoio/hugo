---
title: Rel
description: Returns the rel value of the given output format, either the default or as defined in your project configuration.
params:
  functions_and_methods:
    returnType: string
    signatures: [OUTPUTFORMAT.Rel]
---

## Usage

The `Rel` method on an `OutputFormat` object returns the [`rel`][] value of the given output format, either the default or as defined in your project configuration. Use this value to set the `rel` attribute of a `link` element.

{{% include "/_common/output-format-method-note.md" %}}

If a page has only one output format, and that format is a predefined output format such as `rss`, the method returns `canonical` regardless of its `rel` value. This does not apply to output formats that you create.

## Examples

```go-html-template
{{ with site.Home.OutputFormats.Get "rss" }}
  {{ .Rel }} → alternate
{{ end }}
```

[`rel`]: /configuration/output-formats/#rel
