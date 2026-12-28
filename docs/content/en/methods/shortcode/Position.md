---
title: Position
description: Returns the file name and position from which the given shortcode was called.
params:
  functions_and_methods:
    returnType: text.Position
    signatures: [SHORTCODE.Position]
---

## Usage

The `Position` method on a `Shortcode` object returns a [`text.Position`][] value containing the file name, line number, and column number from which the shortcode was called. The `text.Position` value has its own methods, and you can change how Hugo prints it.

If you create a page with a [content adapter][], the file name is the path to the content adapter, and the line and column numbers refer to the content that the adapter passes to the page.

Calculating the position can be expensive, so call this method only when you log an error or warning.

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

[`text.Position`]: /quick-reference/data-types/#source-position
[content adapter]: /content-management/content-adapters/
