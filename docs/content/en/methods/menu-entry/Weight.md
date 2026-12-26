---
title: Weight
description: Returns the weight property of the given menu entry.
params:
  functions_and_methods:
    returnType: int
    signatures: [MENUENTRY.Weight]
---

## Usage

The `Weight` method on a `MenuEntry` object returns the `weight` property of the given menu entry. Hugo uses the [weight](g) to sort the entries within a menu, as described on the [`ByWeight`][] page.

If the `weight` property is not defined or is `0`, and the menu entry is associated with a page, the method returns the page's [`Weight`][]. If you define the menu entry [automatically][], the method also returns the page's `Weight`. If the menu entry is not associated with a page and the `weight` property is not defined, the method returns `0`.

## Examples

This example uses the following menu definition, where the second entry does not have a `weight` property:

{{< code-toggle file=hugo >}}
[[menus.main]]
name = 'About'
pageRef = '/about'
weight = 10

[[menus.main]]
name = 'Contact'
pageRef = '/contact'
{{< /code-toggle >}}

The front matter of the contact page sets this field:

{{< code-toggle file=content/contact.md fm=true >}}
title = 'Contact'
weight = 20
{{< /code-toggle >}}

This template renders the weight of each entry:

```go-html-template
<ul>
  {{ range site.Menus.main }}
    <li><a href="{{ .URL }}">{{ .Name }}</a> ({{ .Weight }})</li>
  {{ end }}
</ul>
```

Hugo renders this to:

```html
<ul>
  <li><a href="/about/">About</a> (10)</li>
  <li><a href="/contact/">Contact</a> (20)</li>
</ul>
```

[`ByWeight`]: /methods/menu/byweight/
[`Weight`]: /methods/page/weight/
[automatically]: /content-management/menus/#define-automatically
