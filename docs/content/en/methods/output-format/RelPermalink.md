---
title: RelPermalink
description: Returns the relative permalink of the given output format.
params:
  functions_and_methods:
    returnType: string
    signatures: [OUTPUTFORMAT.RelPermalink]
---

## Usage

The `RelPermalink` method on an `OutputFormat` object returns the [relative permalink](g) of the given output format. The relative permalink is the [server-relative](g) URL of the file that Hugo publishes for the page in that format.

{{% include "/_common/output-format-method-note.md" %}}

Unlike the [`RelPermalink`][] method on a `Page` object, this method returns the URL of the given output format regardless of the [`permalinkable`][] setting.

## Examples

With a `baseURL` that does not include a path, such as `https://example.org/`:

```go-html-template
{{ with site.Home.OutputFormats.Get "rss" }}
  {{ .RelPermalink }} → /index.xml
{{ end }}
```

With a `baseURL` that includes a path, such as `https://example.org/docs/`:

```go-html-template
{{ with site.Home.OutputFormats.Get "rss" }}
  {{ .RelPermalink }} → /docs/index.xml
{{ end }}
```

[`RelPermalink`]: /methods/page/relpermalink/
[`permalinkable`]: /configuration/output-formats/#permalinkable
