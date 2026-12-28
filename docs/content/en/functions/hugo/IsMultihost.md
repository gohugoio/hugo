---
title: hugo.IsMultihost
linkTitle: IsMultihost
description: Reports whether the project is multihost.
params:
  functions_and_methods:
    aliases: []
    returnType: bool
    signatures: [hugo.IsMultihost]
---

## Usage

The `hugo.IsMultihost` function reports whether the project is [multihost](g), where two or more [languages](g) are enabled and at least one of them defines a `baseURL`. The function returns `false` if fewer than two languages are enabled.

## Examples

This example uses this project configuration:

{{< code-toggle file=hugo >}}
defaultContentLanguage = 'de'
defaultContentLanguageInSubdir = true
[languages]
  [languages.de]
    baseURL = 'https://de.example.org/'
    label = 'Deutsch'
    locale = 'de-DE'
    title = 'Projekt Dokumentation'
    weight = 1
  [languages.en]
    baseURL = 'https://en.example.org/'
    label = 'English'
    locale = 'en-US'
    title = 'Project Documentation'
    weight = 2
{{< /code-toggle >}}

```go-html-template
{{ hugo.IsMultihost }} → true
```
