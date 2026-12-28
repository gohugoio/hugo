---
title: IndexOf
description: Returns the zero-based index of the given page within the given page collection.
params:
  functions_and_methods:
    returnType: int
    signatures: [PAGES.IndexOf PAGE]
---

{{< new-in 0.166.0 />}}

## Usage

The `IndexOf` method on a `Pages` object returns the zero-based index of the given page within the given page collection, in its current order. If the given page is not in the page collection, or is `nil`, the method returns `-1`.

Unlike the [`Prev`][] and [`Next`][] methods, the `IndexOf` method gives you the position of the page within the collection.

## Examples

These examples use this content structure:

```tree
content/
├── posts/
│   ├── _index.md
│   ├── post-1.md   <-- front matter: weight = 10
│   ├── post-2.md   <-- front matter: weight = 20
│   └── post-3.md   <-- front matter: weight = 30
└── _index.md
```

Rendering the position of the current page within its section:

```go-html-template {file="layouts/posts/page.html"}
{{ $pages := .CurrentSection.Pages.ByWeight }}
{{ $index := add ($pages.IndexOf .) 1 }}
<p>This is post {{ $index }} of {{ $pages.Len }} in {{ .CurrentSection.LinkTitle }}.</p>
```

On post-2, Hugo renders this to:

```html
<p>This is post 2 of 3 in Posts.</p>
```

Rendering navigation links with the [`collections.Index`][], [`math.Add`][], and [`math.Sub`][] functions, producing the same result as the `Prev` and `Next` methods:

```go-html-template {file="layouts/posts/page.html"}
{{ $pages := .CurrentSection.Pages.ByWeight }}
{{ $index := $pages.IndexOf . }}

{{ if ge $index 0 }}
  {{ with index $pages (add $index 1) }}
    <a href="{{ .RelPermalink }}">Previous</a>
  {{ end }}

  {{ with index $pages (sub $index 1) }}
    <a href="{{ .RelPermalink }}">Next</a>
  {{ end }}
{{ end }}
```

On post-2, Hugo renders this to:

```html
<a href="/posts/post-3/">Previous</a>
<a href="/posts/post-1/">Next</a>
```

[`Next`]: /methods/pages/next/
[`Prev`]: /methods/pages/prev/
[`collections.Index`]: /functions/collections/indexfunction/
[`math.Add`]: /functions/math/add/
[`math.Sub`]: /functions/math/sub/
