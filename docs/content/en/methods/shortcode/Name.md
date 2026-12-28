---
title: Name
description: Returns the name of the given shortcode.
params:
  functions_and_methods:
    returnType: string
    signatures: [SHORTCODE.Name]
---

## Usage

The `Name` method on a `Shortcode` object returns the name of the given shortcode as written in the shortcode call. For a _shortcode_ template in a subdirectory of the `layouts/_shortcodes` directory, the name includes the subdirectory, such as `images/gallery`. For an [inline shortcode][], the name includes the `.inline` suffix.

The `Name` method is useful for error reporting.

## Examples

This _shortcode_ template requires a `greeting` argument:

```go-html-template {file="layouts/_shortcodes/myshortcode.html"}
{{ $greeting := "" }}
{{ with .Get "greeting" }}
  {{ $greeting = . }}
{{ else }}
  {{ errorf "The %q shortcode requires a 'greeting' argument. See %s" .Name .Position }}
{{ end }}
```

If the shortcode call does not include a `greeting` argument, Hugo logs this error and fails the build:

```text
ERROR The "myshortcode" shortcode requires a 'greeting' argument. See "/home/user/project/content/about.md:11:1"
```

[inline shortcode]: /content-management/shortcodes/#inline
