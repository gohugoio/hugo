---
title: ByName
description: Returns the given menu with its entries sorted by name.
params:
  functions_and_methods:
    returnType: navigation.Menu
    signatures: [MENU.ByName]
---

## Usage

The `ByName` method on a `Menu` object returns the given menu with its entries sorted by name in ascending order. The comparison is case-insensitive, but if two names differ only in case, uppercase letters sort before lowercase letters. Entries with the same name keep their relative order.

The method sorts the entries at the top level of the given menu, not their children. To sort the children of a menu entry, call the method on its [`Children`][].

To sort the entries by another property, such as `URL`, use the [`collections.Sort`][] function.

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

Sorting in ascending order:

```go-html-template
<ul>
  {{ range site.Menus.main.ByName }}
    <li><a href="{{ .URL }}">{{ .Name }}</a></li>
  {{ end }}
</ul>
```

Hugo renders this to:

```html
<ul>
  <li><a href="/about/">About</a></li>
  <li><a href="/contact/">Contact</a></li>
  <li><a href="/services/">Services</a></li>
</ul>
```

Sorting in descending order:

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
[`collections.Sort`]: /functions/collections/sort/
