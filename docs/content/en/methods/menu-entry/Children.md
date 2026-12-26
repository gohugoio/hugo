---
title: Children
description: Returns a collection of child menu entries, if any, under the given menu entry.
params:
  functions_and_methods:
    returnType: navigation.Menu
    signatures: [MENUENTRY.Children]
---

## Usage

The `Children` method on a `MenuEntry` object returns the child entries of the given menu entry, sorted by weight, then by name, then by identifier. If the menu entry has no children, the method returns an empty collection. Use the [menu methods][] to sort or limit the collection.

To make an entry a child of another entry, set its `parent` property to the `identifier` of the parent entry, or to its `name` if the parent entry has no `identifier`. If no entry matches the `parent` property, Hugo creates a parent entry without a URL, using the value of the `parent` property as its name.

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

This template renders a nested menu, ranging over the child entries of each entry that has children:

```go-html-template
<ul>
  {{ range site.Menus.main }}
    <li>
      <a href="{{ .URL }}">{{ .Name }}</a>
      {{ with .Children }}
        <ul>
          {{ range . }}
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
    <a href="/products/">Products</a>
    <ul>
      <li><a href="/products/product-1/">Product 1</a></li>
      <li><a href="/products/product-2/">Product 2</a></li>
    </ul>
  </li>
</ul>
```

[menu methods]: /methods/menu/
