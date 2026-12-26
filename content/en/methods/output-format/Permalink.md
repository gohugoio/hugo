---
title: Permalink
description: Returns the permalink of the given output format.
params:
  functions_and_methods:
    returnType: string
    signatures: [OUTPUTFORMAT.Permalink]
---

## Usage

The `Permalink` method on an `OutputFormat` object returns the [permalink](g) of the given output format. The permalink is the absolute URL of the file that Hugo publishes for the page in that format. The URL begins with the [`protocol`][] of the output format, if set, such as `webcal://`. Otherwise, it begins with the scheme of the [`baseURL`][] in your project configuration.

{{% include "/_common/output-format-method-note.md" %}}

Unlike the [`Permalink`][] method on a `Page` object, this method returns the URL of the given output format regardless of the [`permalinkable`][] setting.

## Examples

```go-html-template
{{ with site.Home.OutputFormats.Get "rss" }}
  {{ .Permalink }} → https://example.org/index.xml
{{ end }}
```

[`Permalink`]: /methods/page/permalink/
[`baseURL`]: /configuration/all/#baseurl
[`permalinkable`]: /configuration/output-formats/#permalinkable
[`protocol`]: /configuration/output-formats/#protocol
