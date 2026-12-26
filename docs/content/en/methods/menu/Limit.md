---
title: Limit
description: Returns the given menu, limited to the specified number of entries.
params:
  functions_and_methods:
    returnType: navigation.Menu
    signatures: [MENU.Limit LIMIT]
---

## Usage

The `Limit` method on a `Menu` object returns the given menu, limited to the specified number of entries. It limits the entries at the top level of the menu, and each entry keeps its children.

## Arguments

`LIMIT`
: (`int`) The maximum number of entries to return. If the value is `0`, the method returns an empty menu. If the value is greater than or equal to the number of entries, the method returns all of the entries. A negative value causes the build to fail.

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

Limiting the entries in the default sort order:

```go-html-template
<ul>
  {{ range site.Menus.main.Limit 2 }}
    <li><a href="{{ .URL }}">{{ .Name }}</a></li>
  {{ end }}
</ul>
```

Hugo renders this to:

```html
<ul>
  <li><a href="/services/">Services</a></li>
  <li><a href="/about/">About</a></li>
</ul>
```

Limiting the entries after sorting by name:

```go-html-template
<ul>
  {{ range site.Menus.main.ByName.Limit 2 }}
    <li><a href="{{ .URL }}">{{ .Name }}</a></li>
  {{ end }}
</ul>
```

Hugo renders this to:

```html
<ul>
  <li><a href="/about/">About</a></li>
  <li><a href="/contact/">Contact</a></li>
</ul>
```
