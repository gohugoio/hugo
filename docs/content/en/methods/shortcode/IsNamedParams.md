---
title: IsNamedParams
description: Reports whether the given shortcode call uses named arguments.
params:
  functions_and_methods:
    returnType: bool
    signatures: [SHORTCODE.IsNamedParams]
---

## Usage

The `IsNamedParams` method on a `Shortcode` object reports whether the shortcode call uses named arguments. The method returns `false` if the shortcode call uses positional arguments or no arguments. Use this method to support both positional and named arguments in a _shortcode_ template.

## Examples

This _shortcode_ template uses the `IsNamedParams` method to determine how the shortcode was called:

```go-html-template {file="layouts/_shortcodes/myshortcode.html"}
{{ if .IsNamedParams }}
  {{ printf "%s %s." (.Get "greeting") (.Get "firstName") }}
{{ else }}
  {{ printf "%s %s." (.Get 0) (.Get 1) }}
{{ end }}
```

Both of these calls render the same value:

```md {file="content/about.md"}
{{</* myshortcode greeting="Hello" firstName="world" */>}}
{{</* myshortcode "Hello" "world" */>}}
```
