---
title: Parent
description: Returns the parent property of the given menu entry.
params:
  functions_and_methods:
    returnType: string
    signatures: [MENUENTRY.Parent]
---

## Usage

The `Parent` method on a `MenuEntry` object returns the `parent` property of the given menu entry, exactly as defined. The property contains the [`KeyName`][] of the parent entry. For a top-level entry, the method returns an empty string.

## Examples

This example uses the following menu definition:

{{< code-toggle file=hugo >}}
[[menus.main]]
name = 'Products'
pageRef = '/products'
weight = 10

[[menus.main]]
name = 'Product 1'
pageRef = '/products/product-1'
parent = 'Products'
weight = 1

[[menus.main]]
name = 'Product 2'
pageRef = '/products/product-2'
parent = 'Products'
weight = 2
{{< /code-toggle >}}

This template renders a nested menu, printing the `parent` property next to each child entry:

```go-html-template
<ul>
  {{ range site.Menus.main }}
    <li>
      <a href="{{ .URL }}">{{ .Name }}</a>
      {{ with .Children }}
        <ul>
          {{ range . }}
            <li><a href="{{ .URL }}">{{ .Name }}</a> ({{ .Parent }})</li>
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
    <a href="/products/">Products</a>
    <ul>
      <li><a href="/products/product-1/">Product 1</a> (Products)</li>
      <li><a href="/products/product-2/">Product 2</a> (Products)</li>
    </ul>
  </li>
</ul>
```

[`KeyName`]: /methods/menu-entry/keyname/
