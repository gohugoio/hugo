---
title: PageRef
description: Returns the pageRef property of the given menu entry.
params:
  functions_and_methods:
    returnType: string
    signatures: [MENUENTRY.PageRef]
---

## Usage

The `PageRef` method on a `MenuEntry` object returns the `pageRef` property of the given menu entry, exactly as defined. If the property is not defined, the method returns an empty string. In most cases, use the [`URL`][] method instead.

When you [define a menu entry][] in your project configuration with a `pageRef` property, Hugo looks for a page with the given [logical path](g).

If Hugo finds the page:

- The `URL` method returns the page's relative permalink.
- The [`Page`][] method returns the `Page` object.
- The [`IsMenuCurrent`][] and [`HasMenuCurrent`][] methods on a `Page` object return the expected values.

If Hugo does not find the page:

- The `URL` method returns the `url` property if defined, otherwise an empty string.
- The `Page` method returns `nil`.
- The `IsMenuCurrent` method on a `Page` object returns `false`.

Hugo ignores the `pageRef` property of a menu entry defined in front matter, and associates the entry with the page whose front matter defines it.

## Examples

This example uses the following content structure, which does not include a `services` page:

```tree
content/
├── products.md
└── _index.md
```

The project configuration defines these menu entries:

{{< code-toggle file=hugo >}}
[[menus.main]]
name = 'Products'
pageRef = '/products'
weight = 10

[[menus.main]]
name = 'Services'
pageRef = '/services'
weight = 20
{{< /code-toggle >}}

This template renders the URL of each entry. Because Hugo cannot find a `services` page, the `href` attribute of the second entry is empty:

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
  <li><a href="/products/">Products</a></li>
  <li><a href="">Services</a></li>
</ul>
```

Falling back to the `pageRef` property:

```go-html-template
<ul>
  {{ range site.Menus.main }}
    <li><a href="{{ or .URL .PageRef }}">{{ .Name }}</a></li>
  {{ end }}
</ul>
```

Hugo renders this to:

```html
<ul>
  <li><a href="/products/">Products</a></li>
  <li><a href="/services">Services</a></li>
</ul>
```

[`HasMenuCurrent`]: /methods/page/hasmenucurrent/
[`IsMenuCurrent`]: /methods/page/ismenucurrent/
[`Page`]: /methods/menu-entry/page/
[`URL`]: /methods/menu-entry/url/
[define a menu entry]: /configuration/menus/
