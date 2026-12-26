---
title: Page
description: Returns the Page object associated with the given menu entry.
params:
  functions_and_methods:
    returnType: page.Page
    signatures: [MENUENTRY.Page]
---

## Usage

The `Page` method on a `MenuEntry` object returns the `Page` object associated with the given menu entry, giving you access to its [methods][]. If the menu entry is not associated with a page, the method returns `nil`.

How Hugo associates a menu entry with a page depends on how you [define menu entries][]:

- If you define the menu entry [automatically][], Hugo associates it with the section page.
- If you define the menu entry in front matter, Hugo associates it with the page whose front matter defines it.
- If you define the menu entry in your project configuration, Hugo associates it with the page specified by its `pageRef` property. If the `pageRef` property is not defined, or Hugo cannot find the page, the entry is not associated with a page.

## Examples

This example uses the following menu definition, where the first two entries are associated with a page and the last entry is not:

{{< code-toggle file=hugo >}}
[[menus.main]]
pageRef = '/about'
weight = 10

[[menus.main]]
pageRef = '/contact'
weight = 20

[[menus.main]]
name = 'Hugo'
url = 'https://gohugo.io'
weight = 30
{{< /code-toggle >}}

The front matter of the about and contact pages sets these fields:

{{< code-toggle file=content/about.md fm=true >}}
title = 'About'
description = 'Learn about our company.'
{{< /code-toggle >}}

{{< code-toggle file=content/contact.md fm=true >}}
title = 'Contact'
description = 'Get in touch with our sales team.'
{{< /code-toggle >}}

This template sets the `title` attribute of each anchor element to the [`Description`][] of the associated page, if any:

```go-html-template
<ul>
  {{ range site.Menus.main }}
    <li><a href="{{ .URL }}"{{ with .Page }} title="{{ .Description }}"{{ end }}>{{ .Name }}</a></li>
  {{ end }}
</ul>
```

Hugo renders this to:

```html
<ul>
  <li><a href="/about/" title="Learn about our company.">About</a></li>
  <li><a href="/contact/" title="Get in touch with our sales team.">Contact</a></li>
  <li><a href="https://gohugo.io">Hugo</a></li>
</ul>
```

[`Description`]: /methods/page/description/
[automatically]: /content-management/menus/#define-automatically
[define menu entries]: /content-management/menus/
[methods]: /methods/page/
