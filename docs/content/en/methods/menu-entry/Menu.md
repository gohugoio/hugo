---
title: Menu
description: Returns the identifier of the menu that contains the given menu entry.
params:
  functions_and_methods:
    returnType: string
    signatures: [MENUENTRY.Menu]
---

## Usage

The `Menu` method on a `MenuEntry` object returns the identifier of the menu that contains the given menu entry, such as `main`.

Pass the returned value to the [`IsMenuCurrent`][] and [`HasMenuCurrent`][] methods on a `Page` object to determine whether to mark a rendered entry as active, as shown in the [menu template example][].

If you define the menu entry [automatically][], the method returns an empty string. In this case, pass the menu identifier to the `IsMenuCurrent` method instead, such as `$.IsMenuCurrent "main" .`, because the `IsMenuCurrent` method returns `false` for an automatically defined entry when you pass an empty string. The `Menu` method also returns an empty string for a parent entry that Hugo creates because no entry matches the `parent` property of a child entry.

## Examples

```go-html-template
{{ range site.Menus.main }}
  {{ .Menu }} → main
{{ end }}
```

This template sets an `aria-current` attribute on the entry that links to the current page:

```go-html-template
<ul>
  {{ range site.Menus.main }}
    <li><a {{ if $.IsMenuCurrent .Menu . }}aria-current="page" {{ end }}href="{{ .URL }}">{{ .Name }}</a></li>
  {{ end }}
</ul>
```

[`HasMenuCurrent`]: /methods/page/hasmenucurrent/
[`IsMenuCurrent`]: /methods/page/ismenucurrent/
[automatically]: /content-management/menus/#define-automatically
[menu template example]: /templates/menu/#example
