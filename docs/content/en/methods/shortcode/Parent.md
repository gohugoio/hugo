---
title: Parent
description: Returns the parent shortcode of the given shortcode.
params:
  functions_and_methods:
    returnType: hugolib.ShortcodeWithPage
    signatures: [SHORTCODE.Parent]
---

## Usage

The `Parent` method on a `Shortcode` object returns the `Shortcode` object of the parent shortcode when the given shortcode is nested within another shortcode. If the shortcode is not nested, the method returns `nil`, so test the result with the [`with`][] statement before calling a method on it.

Use this method to inherit arguments from a parent shortcode.

## Examples

In this example, the `greeting` shortcode is the parent, and the `now` shortcode is the child:

```md {file="content/welcome.md"}
{{</* greeting dateFormat="Jan 2, 2006" */>}}
Welcome. Today is {{</* now */>}}.
{{</* /greeting */>}}
```

The `greeting` shortcode renders its inner content:

```go-html-template {file="layouts/_shortcodes/greeting.html"}
<div class="greeting">
  {{ .Inner | strings.TrimSpace | .Page.RenderString }}
</div>
```

The `now` shortcode formats the current time using the first of these values that is set: the `dateFormat` argument passed to the `now` shortcode, the `dateFormat` argument passed to the `greeting` shortcode, and the default layout string defined at the top of the _shortcode_ template:

```go-html-template {file="layouts/_shortcodes/now.html"}
{{- $dateFormat := "January 2, 2006 15:04:05" }}

{{- with .Get "dateFormat" }}
  {{- $dateFormat = . }}
{{- else }}
  {{- with .Parent }}
    {{- with .Get "dateFormat" }}
      {{- $dateFormat = . }}
    {{- end }}
  {{- end }}
{{- end }}

{{- now | time.Format $dateFormat -}}
```

[`with`]: /functions/go-template/with/
