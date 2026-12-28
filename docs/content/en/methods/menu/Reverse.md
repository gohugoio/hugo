---
title: Reverse
description: Returns the given menu, reversing the sort order of its entries.
params:
  functions_and_methods:
    returnType: navigation.Menu
    signatures: [MENU.Reverse]
---

## Usage

The `Reverse` method on a `Menu` object returns the given menu, reversing the sort order of its entries. It reverses the entries at the top level of the menu, not their children. To reverse the children of a menu entry, call the method on its [`Children`][].

## Examples

These examples use this menu definition:

{{< code-toggle file=hugo >}}
[[menus.main]]
name = 'Services'
pageRef = '/services'
weight = 10

[[menus.main]]
name = 'About'
pageRef = '/about'
weight = 20

[[menus.main]]
name = 'Contact'
pageRef = '/contact'
weight = 30
{{< /code-toggle >}}

Reversing the entries in the default sort order:

```go-html-template
<ul>
  {{ range site.Menus.main.Reverse }}
    <li><a href="{{ .URL }}">{{ .Name }}</a></li>
  {{ end }}
</ul>
```

Hugo renders this to:

```html
<ul>
  <li><a href="/contact/">Contact</a></li>
  <li><a href="/about/">About</a></li>
  <li><a href="/services/">Services</a></li>
</ul>
```

Reversing the entries after sorting by name:

```go-html-template
<ul>
  {{ range site.Menus.main.ByName.Reverse }}
    <li><a href="{{ .URL }}">{{ .Name }}</a></li>
  {{ end }}
</ul>
```

Hugo renders this to:

```html
<ul>
  <li><a href="/services/">Services</a></li>
  <li><a href="/contact/">Contact</a></li>
  <li><a href="/about/">About</a></li>
</ul>
```

[`Children`]: /methods/menu-entry/children/
