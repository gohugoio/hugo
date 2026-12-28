---
title: Site
description: Returns the Site object of the page from which the given shortcode was called.
params:
  functions_and_methods:
    returnType: page.Site
    signatures: [SHORTCODE.Site]
---

## Usage

The `Site` method on a `Shortcode` object returns the `Site` object of the page from which the shortcode was called. See [Site methods][].

> [!TIP]
> To simplify your templates, use the global [`site`][] function instead. Unlike the `Site` method, the `site` function is available in any context.

## Examples

```go-html-template
{{ .Site.Title }}
```

[Site methods]: /methods/site/
[`site`]: /functions/global/site/
