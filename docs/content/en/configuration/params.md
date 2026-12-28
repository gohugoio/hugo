---
title: Configure params
linkTitle: Params
description: Configure site parameters that you can access from your templates.
---

## Usage

Use the `params` key to define [site parameters](g):

{{< code-toggle file=hugo >}}
baseURL = 'https://example.org/'
locale = 'en-US'
title = 'Project Documentation'
[params]
subtitle = 'Reference, Tutorials, and Explanations'
[params.contact]
email = 'info@example.org'
phone = '+1 206-555-1212'
{{< /code-toggle >}}

Access the site parameters from your templates using the [`Params`][] method on a `Site` object:

```go-html-template
{{ site.Params.subtitle }} → Reference, Tutorials, and Explanations
{{ site.Params.contact.email }} → info@example.org
```

Key names should use camelCase or snake_case. While TOML, YAML, and JSON allow kebab-case keys, they are not valid [identifiers](g) and cannot be used when [chaining](g) identifiers.

For example, you can chain camelCase and snake_case keys:

```go-html-template
{{ site.Params.camelCase.foo }}
{{ site.Params.snake_case.foo }}
```

You cannot chain a kebab-case key:

```go-html-template
{{ site.Params.kebab-case.foo }}
```

You can define these settings separately for each language, as described in [localized settings][].

## Namespacing

To prevent naming conflicts, [module](g) developers should namespace any site parameters specific to their module. This applies to all modules, including [themes](g).

{{< code-toggle file=hugo >}}
[params.modules.myModule.colors]
background = '#efefef'
font = '#222222'
{{< /code-toggle >}}

Access the module settings from a template:

```go-html-template
{{ $cfg := site.Params.modules.myModule }}

{{ $cfg.colors.background }} → #efefef
{{ $cfg.colors.font }} → #222222
```

[`Params`]: /methods/site/params/
[localized settings]: /configuration/languages/#localized-settings
