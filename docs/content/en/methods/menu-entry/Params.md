---
title: Params
description: Returns the params property of the given menu entry.
params:
  functions_and_methods:
    returnType: hmaps.Params
    signatures: [MENUENTRY.Params]
---

## Usage

The `Params` method on a `MenuEntry` object returns the `params` property of the given menu entry, a map of user-defined values that you attach to the entry in your [project configuration][] or in [front matter][]. The map keys are case-insensitive. If the property is not defined, the method returns an empty map.

## Examples

This example uses the following menu definition, where the last entry has a `params` property:

{{< code-toggle file=hugo >}}
[[menus.main]]
name = 'About'
pageRef = '/about'
weight = 10

[[menus.main]]
name = 'Contact'
pageRef = '/contact'
weight = 20

[[menus.main]]
name = 'Hugo'
url = 'https://gohugo.io'
weight = 30
[menus.main.params]
  rel = 'external'
{{< /code-toggle >}}

This template adds a `rel` attribute to each anchor element whose entry defines a `rel` parameter:

```go-html-template
<ul>
  {{ range site.Menus.main }}
    <li><a href="{{ .URL }}"{{ with .Params.rel }} rel="{{ . }}"{{ end }}>{{ .Name }}</a></li>
  {{ end }}
</ul>
```

Hugo renders this to:

```html
<ul>
  <li><a href="/about/">About</a></li>
  <li><a href="/contact/">Contact</a></li>
  <li><a href="https://gohugo.io" rel="external">Hugo</a></li>
</ul>
```

[front matter]: /content-management/menus/#define-in-front-matter
[project configuration]: /configuration/menus/
