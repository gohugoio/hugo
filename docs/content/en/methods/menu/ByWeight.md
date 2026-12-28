---
title: ByWeight
description: Returns the given menu with its entries sorted by weight, then by name, then by identifier.
params:
  functions_and_methods:
    returnType: navigation.Menu
    signatures: [MENU.ByWeight]
---

## Usage

The `ByWeight` method on a `Menu` object returns the given menu with its entries sorted by [weight](g) in ascending order, then by name, then by identifier. Hugo places entries with a weight of zero, or without a weight, at the end of the menu. Hugo uses this sort order when it builds each menu.

When two entries have the same weight, the method compares their names without regard to case, but if two names differ only in case, uppercase letters sort before lowercase letters. When two entries also have the same name, the method compares their identifiers, and the comparison is case-sensitive.

The method sorts the entries at the top level of the given menu, not their children. To sort the children of a menu entry, call the method on its [`Children`][].

To sort the entries by another property, such as `URL`, use the [`collections.Sort`][] function.

## Examples

These examples use this menu definition:

{{< code-toggle file=hugo >}}
[[menus.main]]
name = 'About'
pageRef = '/about'
weight = 20

[[menus.main]]
name = 'Services'
pageRef = '/services'
weight = 10

[[menus.main]]
name = 'Contact'
pageRef = '/contact'
weight = 30
{{< /code-toggle >}}

Sorting in ascending order:

```go-html-template
<ul>
  {{ range site.Menus.main.ByWeight }}
    <li><a href="{{ .URL }}">{{ .Name }}</a></li>
  {{ end }}
</ul>
```

Hugo renders this to:

```html
<ul>
  <li><a href="/services/">Services</a></li>
  <li><a href="/about/">About</a></li>
  <li><a href="/contact/">Contact</a></li>
</ul>
```

Sorting in descending order:

```go-html-template
<ul>
  {{ range site.Menus.main.ByWeight.Reverse }}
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

[`Children`]: /methods/menu-entry/children/
[`collections.Sort`]: /functions/collections/sort/
