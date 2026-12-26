---
title: Identifier
description: Returns the identifier property of the given menu entry.
params:
  functions_and_methods:
    returnType: string
    signatures: [MENUENTRY.Identifier]
---

## Usage

The `Identifier` method on a `MenuEntry` object returns the `identifier` property of the given menu entry. If the property is not defined, the method returns an empty string. To fall back to the `name` property, use the [`KeyName`][] method instead.

If you define the menu entry [automatically][], the method returns the name of the top-level section.

## Examples

This example uses the following menu definition:

{{< code-toggle file=hugo >}}
[[menus.main]]
identifier = 'about'
name = 'About'
pageRef = '/about'
weight = 10

[[menus.main]]
identifier = 'contact'
name = 'Contact'
pageRef = '/contact'
weight = 20
{{< /code-toggle >}}

The English [translation table](g) contains this key:

{{< code-toggle file=i18n/en >}}
about = 'About us'
{{< /code-toggle >}}

This template localizes the name of each entry with the [`lang.Translate`][] function, falling back to the `name` property when the translation table does not contain a matching key:

```go-html-template
<ul>
  {{ range site.Menus.main }}
    <li><a href="{{ .URL }}">{{ or (T .Identifier) .Name }}</a></li>
  {{ end }}
</ul>
```

Hugo renders this to:

```html
<ul>
  <li><a href="/about/">About us</a></li>
  <li><a href="/contact/">Contact</a></li>
</ul>
```

[`KeyName`]: /methods/menu-entry/keyname/
[`lang.Translate`]: /functions/lang/translate/
[automatically]: /content-management/menus/#define-automatically
