---
title: Title
description: Returns the title property of the given menu entry.
params:
  functions_and_methods:
    returnType: string
    signatures: [MENUENTRY.Title]
---

## Usage

The `Title` method on a `MenuEntry` object returns the `title` property of the given menu entry, typically used as the `title` attribute of the rendered anchor element.

If the `title` property is not defined and the menu entry is associated with a page, the method returns the page's [`Title`][]. If you define the menu entry [automatically][], the method also returns the page's `Title`. If the menu entry is not associated with a page and the `title` property is not defined, the method returns an empty string.

## Examples

This example uses the following menu definition, where the second entry does not have a `title` property:

{{< code-toggle file=hugo >}}
[[menus.main]]
name = 'About'
pageRef = '/about'
title = 'Learn about our company'
weight = 10

[[menus.main]]
name = 'Contact'
pageRef = '/contact'
weight = 20
{{< /code-toggle >}}

The front matter of the contact page sets this field:

{{< code-toggle file=content/contact.md fm=true >}}
title = 'Contact the sales team'
{{< /code-toggle >}}

This template sets the `title` attribute of each anchor element:

```go-html-template
<ul>
  {{ range site.Menus.main }}
    <li><a href="{{ .URL }}" title="{{ .Title }}">{{ .Name }}</a></li>
  {{ end }}
</ul>
```

Hugo renders this to:

```html
<ul>
  <li><a href="/about/" title="Learn about our company">About</a></li>
  <li><a href="/contact/" title="Contact the sales team">Contact</a></li>
</ul>
```

[`Title`]: /methods/page/title/
[automatically]: /content-management/menus/#define-automatically
