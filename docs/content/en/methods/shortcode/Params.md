---
title: Params
description: Returns a collection of the arguments of the given shortcode call.
params:
  functions_and_methods:
    returnType: any
    signatures: [SHORTCODE.Params]
---

## Usage

The `Params` method on a `Shortcode` object returns a collection of the shortcode arguments. If the shortcode call uses positional arguments, the method returns a slice. If the shortcode call uses named arguments, the method returns a map with case-sensitive keys. If the shortcode call has no arguments, the method returns an empty slice.

To get the value of a single argument, use the [`Get`][] method.

## Examples

A shortcode call with positional arguments:

```md {file="content/about.md"}
{{</* myshortcode "Hello" "world" */>}}
```

To retrieve arguments by position:

```go-html-template {file="layouts/_shortcodes/myshortcode.html"}
{{ index .Params 0 }} → Hello
{{ index .Params 1 }} → world
```

A shortcode call with named arguments:

```md {file="content/about.md"}
{{</* myshortcode greeting="Hello" name="world" */>}}
```

To retrieve arguments by name:

```go-html-template {file="layouts/_shortcodes/myshortcode.html"}
{{ .Params.greeting }} → Hello
{{ .Params.name }} → world
```

[`Get`]: /methods/shortcode/get/
