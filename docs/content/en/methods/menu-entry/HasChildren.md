---
title: HasChildren
description: Reports whether the given menu entry has child menu entries.
params:
  functions_and_methods:
    returnType: bool
    signatures: [MENUENTRY.HasChildren]
---

## Usage

The `HasChildren` method on a `MenuEntry` object reports whether the given menu entry has child menu entries. Use the [`Children`][] method to get the child entries.

## Examples

This example uses the following menu definition:

{{< code-toggle file=hugo >}}
[[menus.main]]
name = 'About'
pageRef = '/about'
weight = 10

[[menus.main]]
name = 'Products'
pageRef = '/products'
weight = 20

[[menus.main]]
name = 'Product 1'
pageRef = '/products/product-1'
parent = 'Products'
weight = 1
{{< /code-toggle >}}

This template renders a nested list only for the entries that have children:

```go-html-template
<ul>
  {{ range site.Menus.main }}
    <li>
      <a href="{{ .URL }}">{{ .Name }}</a>
      {{ if .HasChildren }}
        <ul>
          {{ range .Children }}
            <li><a href="{{ .URL }}">{{ .Name }}</a></li>
          {{ end }}
        </ul>
      {{ end }}
    </li>
  {{ end }}
</ul>
```

Hugo renders this to:

```html
<ul>
  <li>
    <a href="/about/">About</a>
  </li>
  <li>
    <a href="/products/">Products</a>
    <ul>
      <li><a href="/products/product-1/">Product 1</a></li>
    </ul>
  </li>
</ul>
```

[`Children`]: /methods/menu-entry/children/
