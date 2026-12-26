---
title: Ordinal
description: Returns the zero-based ordinal of the given shortcode in relation to its parent.
params:
  functions_and_methods:
    returnType: int
    signatures: [SHORTCODE.Ordinal]
---

## Usage

The `Ordinal` method on a `Shortcode` object returns the zero-based ordinal of the given shortcode in relation to its parent. If the parent is the page itself, the ordinal represents the position of the shortcode in the page content. If the parent is another shortcode, the ordinal represents the position of the shortcode within the content of its [`Parent`][].

Hugo increments the ordinal with each shortcode call, regardless of the shortcode name.

Use this method to assign a unique `id` attribute to an element when you call a shortcode more than once on the same page. Nested shortcodes can have the same ordinal as a shortcode at the top level, so combine the ordinal with another value if the shortcode can be nested.

## Examples

This _shortcode_ template performs error checking, then renders an HTML `img` element with a unique `id` attribute. Within each [`with`][] block, the dot is bound to a different value, so the template accesses the `Shortcode` object with `$`:

```go-html-template {file="layouts/_shortcodes/img.html"}
{{ $src := "" }}
{{ with .Get "src" }}
  {{ $src = . }}
  {{ with resources.Get $src }}
    {{ $id := printf "img-%03d" $.Ordinal }}
    <img id="{{ $id }}" src="{{ .RelPermalink }}" width="{{ .Width }}" height="{{ .Height }}" alt="">
  {{ else }}
    {{ errorf "The %q shortcode was unable to find %s. See %s" $.Name $src $.Position }}
  {{ end }}
{{ else }}
  {{ errorf "The %q shortcode requires a 'src' argument. See %s" .Name .Position }}
{{ end }}
```

This Markdown calls the shortcode twice:

```md {file="content/about.md"}
{{</* img src="images/a.jpg" */>}}

{{</* img src="images/b.jpg" */>}}
```

Hugo renders this to:

```html
<img id="img-000" src="/images/a.jpg" width="600" height="400" alt="">
<img id="img-001" src="/images/b.jpg" width="600" height="400" alt="">
```

[`Parent`]: /methods/shortcode/parent/
[`with`]: /functions/go-template/with/
