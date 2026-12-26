---
title: MediaType
description: Returns the media type of the given output format.
params:
  functions_and_methods:
    returnType: media.Type
    signatures: [OUTPUTFORMAT.MediaType]
---

## Usage

The `MediaType` method on an `OutputFormat` object returns the [media type](g) of the given output format.

{{% include "/_common/output-format-method-note.md" %}}

Use these methods on the `MediaType` object:

{{% include "/_common/media-type-methods.md" %}}

## Examples

```go-html-template
{{ with site.Home.OutputFormats.Get "rss" }}
  {{ with .MediaType }}
    {{ .Type }} → application/rss+xml
    {{ .MainType }} → application
    {{ .SubType }} → rss
    {{ .Suffixes }} → [xml rss]
    {{ .FirstSuffix.Suffix }} → xml
  {{ end }}
{{ end }}
```
