---
title: KeyName
description: Returns the identifier property of the given menu entry, falling back to its name property.
params:
  functions_and_methods:
    returnType: string
    signatures: [MENUENTRY.KeyName]
---

## Usage

The `KeyName` method on a `MenuEntry` object returns the `identifier` property of the given menu entry, falling back to its `name` property.

Hugo uses this key to identify each entry within a menu. The `parent` property of a child entry must match the key of its parent entry. If two entries in the same menu have the same key, Hugo keeps only one of them. If the discarded entry is defined in front matter, Hugo also logs a warning.

## Examples

This example uses the following menu definition, where the second entry does not have an `identifier` property:

{{< code-toggle file=hugo >}}
[[menus.main]]
identifier = 'about'
name = 'About'
pageRef = '/about'
weight = 10

[[menus.main]]
name = 'Contact'
pageRef = '/contact'
weight = 20
{{< /code-toggle >}}

The English [translation table](g) contains these keys:

{{< code-toggle file=i18n/en >}}
about = 'About us'
contact = 'Contact us'
{{< /code-toggle >}}

This template localizes the name of each entry with the [`lang.Translate`][] function, falling back to the `name` property when the translation table does not contain a matching key. Because translation table keys are case-sensitive, the template converts each key to lowercase with the [`strings.ToLower`][] function:

```go-html-template
<ul>
  {{ range site.Menus.main }}
    <li><a href="{{ .URL }}">{{ or (T (.KeyName | lower)) .Name }}</a></li>
  {{ end }}
</ul>
```

Hugo renders this to:

```html
<ul>
  <li><a href="/about/">About us</a></li>
  <li><a href="/contact/">Contact us</a></li>
</ul>
```

[`lang.Translate`]: /functions/lang/translate/
[`strings.ToLower`]: /functions/strings/tolower/
