---
title: Name
description: Returns the name property of the given menu entry.
params:
  functions_and_methods:
    returnType: string
    signatures: [MENUENTRY.Name]
---

## Usage

The `Name` method on a `MenuEntry` object returns the `name` property of the given menu entry.

If the `name` property is not defined and the menu entry is associated with a page, the method returns the page's [`LinkTitle`][], falling back to its [`Title`][]. If you define the menu entry [automatically][], the method also returns the page's `LinkTitle`, falling back to its `Title`. If the menu entry is not associated with a page and the `name` property is not defined, the method returns an empty string.

## Examples

This example uses the following menu definition, where the second entry does not have a `name` property:

{{< code-toggle file=hugo >}}
[[menus.main]]
name = 'About'
pageRef = '/about'
weight = 10

[[menus.main]]
pageRef = '/contact'
weight = 20
{{< /code-toggle >}}

The front matter of the contact page sets these fields:

{{< code-toggle file=content/contact.md fm=true >}}
title = 'Contact the sales team'
linkTitle = 'Contact'
{{< /code-toggle >}}

This template renders the name of each entry:

```go-html-template
<ul>
  {{ range site.Menus.main }}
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

[`LinkTitle`]: /methods/page/linktitle/
[`Title`]: /methods/page/title/
[automatically]: /content-management/menus/#define-automatically
