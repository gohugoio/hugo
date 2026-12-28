---
title: Get
description: Returns the value of the given argument.
params:
  functions_and_methods:
    returnType: any
    signatures: [SHORTCODE.Get ARG]
---

## Usage

The `Get` method on a `Shortcode` object returns the value of the given argument. Specify the argument by position or by name. When calling a shortcode, use either positional or named arguments, but not both. If you mix them, the build fails.

Some shortcodes support positional arguments, some support named arguments, and others support both. Refer to the shortcode's documentation for usage details.

Hugo converts an unquoted argument value that looks like an integer, a floating-point number, or a boolean to an `int`, a `float64`, or a `bool` value. A quoted argument value is always a string.

If the shortcode call does not include the given argument, the method returns either an empty string or `nil`, depending on how the shortcode was called. Both values are falsy, so test the result with the [`with`][] statement or provide a fallback value with the [`compare.Default`][] function. Do not compare the result to an empty string or `nil`.

## Arguments

`ARG`
: (`int` or `string`) The zero-based position of a positional argument, or the name of a named argument. Argument names are case-sensitive.

## Examples

A shortcode call with positional arguments:

```md {file="content/about.md"}
{{</* myshortcode "Hello" "world" */>}}
```

To retrieve arguments by position:

```go-html-template {file="layouts/_shortcodes/myshortcode.html"}
{{ printf "%s %s." (.Get 0) (.Get 1) }} → Hello world.
```

A shortcode call with named arguments:

```md {file="content/about.md"}
{{</* myshortcode greeting="Hello" firstName="world" */>}}
```

To retrieve arguments by name:

```go-html-template {file="layouts/_shortcodes/myshortcode.html"}
{{ printf "%s %s." (.Get "greeting") (.Get "firstName") }} → Hello world.
```

[`compare.Default`]: /functions/compare/default/
[`with`]: /functions/go-template/with/
