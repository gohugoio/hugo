---
title: Configure languages
linkTitle: Languages
description: Configure the languages in your multilingual project, including the default language and the settings for each language.
---

## Usage

The `languages` key defines the languages in your multilingual project, and the settings that apply to each language.

## Base settings

This is the default configuration:

{{< code-toggle file=hugo >}}
defaultContentLanguage = 'en'
defaultContentLanguageInSubdir = false
disableDefaultSiteRedirect = false
disableLanguages = []
{{< /code-toggle >}}

`defaultContentLanguage`
: (`string`) The project's [default language](g), conforming to the syntax described in [RFC 5646][]. When one or more languages are defined, this value must match one of the defined [language keys](#language-keys). If not set, Hugo uses `en` when you define no languages or when `en` is one of the defined languages, otherwise the first language in [sort order](#sort-order).

`defaultContentLanguageInSubdir`
: (`bool`) Whether to publish the default content language to a subdirectory matching the [`defaultContentLanguage`](#defaultcontentlanguage). Default is `false`.

`disableDefaultSiteRedirect`
: {{< new-in 0.154.5 />}}
: (`bool`) Whether to disable generation of the alias redirect to the [default site](g). When [`defaultContentLanguageInSubdir`](#defaultcontentlanguageinsubdir), [`defaultContentRoleInSubdir`][], or [`defaultContentVersionInSubdir`][] is `true`, this prevents the root directory from redirecting to the default site's subdirectory. Conversely, when these are `false`, it prevents the subdirectories from redirecting back to the root. Default is `false`.

`disableLanguages`
: (`[]string`) A slice of language keys representing the languages to disable during the build process. Although this is functional, consider using the [`disabled`](#disabled) key under each language instead.

## Settings

This is the default configuration:

{{< code-toggle config=languages />}}

In the default configuration above, `en` is the [language key](#language-keys). Each language accepts these settings:

`direction`
: (`string`) The language direction. One of `ltr` (left-to-right) or `rtl` (right-to-left). Use this value in your templates with the global [`dir`][] HTML attribute. Access this value from a template using the [`Language.Direction`][] method on a `Site` or `Page` object.

`disabled`
: (`bool`) Whether to disable this language when building your project. Default is `false`.

`label`
: (`string`) The language name, typically used when rendering a language switcher. Access this value from a template using the [`Language.Label`][] method on a `Site` or `Page` object.

`languageCode`
: {{< deprecated-in 0.158.0 />}}
: Use [`locale`](#locale) instead.

`languageDirection`
: {{< deprecated-in 0.158.0 />}}
: Use [`direction`](#direction) instead.

`languageName`
: {{< deprecated-in 0.158.0 />}}
: Use [`label`](#label) instead.

{{% include "/_common/locale-setting.md" %}}

`title`
: (`string`) The site title for this language. Access this value from a template using the [`Title`][] method on a `Site` object.

`weight`
: (`int`) The language [weight](g). When set to a non-zero value, this is the primary sort criterion for this language. Default is `0`.

## Sort order

Hugo sorts languages by weight in ascending order, then lexicographically in ascending order. This affects build order, complement selection, and comparisons in a [dimension matcher](g).

## Localized settings

Some configuration settings can be defined separately for each language. For example:

{{< code-toggle file=hugo >}}
[languages.en]
label = 'English'
locale = 'en-US'
timeZone = 'America/New_York'
title = 'Project Documentation'
weight = 1
[languages.en.pagination]
path = 'page'
[languages.en.params]
subtitle = 'Reference, Tutorials, and Explanations'
{{< /code-toggle >}}

You can define these settings separately for each language:

{{< per-lang-config-keys >}}

If you do not define a setting for a language, Hugo uses the value from the root of your project configuration. For a configuration category other than `params`, such as `markup`, `pagination`, or `search`, this applies to the category as a whole, not to each key within it. When you define a category for a language, that definition replaces the entire category from the root of your project configuration, and Hugo uses the default value for each key that you omit. Include every setting that you need, not only the settings that differ.

For example, with this configuration, the German site has no search index, because the definition of `search` under `languages.de` does not set `enable` to `true`:

{{< code-toggle file=hugo >}}
defaultContentLanguage = 'en'
[search]
enable = true
[languages.de]
weight = 2
[languages.de.search.fields]
title = 1
[languages.en]
weight = 1
{{< /code-toggle >}}

To enable search for the German site, include the `enable` setting:

{{< code-toggle file=hugo >}}
[languages.de.search]
enable = true
[languages.de.search.fields]
title = 1
{{< /code-toggle >}}

The `params` category is an exception. Hugo merges the site parameters that you define for a language with those defined in the root of your project configuration, key by key, including nested keys.

## Language keys

Language keys should conform to the syntax described in [RFC 5646][]. Hugo converts language keys to lowercase, so the key `pt-BR` produces the URL path `/pt-br/` and the [`Language.Name`][] value `pt-br`. The [`locale`](#locale) setting preserves its case. For example:

{{< code-toggle file=hugo >}}
defaultContentLanguage = 'de'
[languages.de]
weight = 1
[languages.en-US]
weight = 2
[languages.pt-BR]
weight = 3
{{< /code-toggle >}}

Artificial languages with private use subtags as defined in [RFC 5646 § 2.2.7][] are also supported. Omit the `art-x-` prefix from the language key. For example:

{{< code-toggle file=hugo >}}
defaultContentLanguage = 'en'
[languages.en]
weight = 1
[languages.hugolang]
weight = 2
{{< /code-toggle >}}

> [!NOTE]
> Private use subtags must not exceed 8 alphanumeric characters.

## Multihost

{{% glossary-term multihost %}}

> [!NOTE]
> Each enabled language must have a unique `baseURL`. If the root of your project configuration does not define a `baseURL`, Hugo uses `https://example.org/`. Hugo does not report an error if two languages have the same `baseURL`, but the published sites have incorrect URLs.

For example, this configuration defines a different `baseURL` for each of two languages:

{{< code-toggle file=hugo >}}
defaultContentLanguage = 'fr'
[languages.en]
baseURL = 'https://en.example.org/'
label = 'English'
title = 'In English'
weight = 2
[languages.fr]
baseURL = 'https://fr.example.org/'
label = 'Français'
title = 'En Français'
weight = 1
{{</ code-toggle >}}

With the above, Hugo publishes two sites, each with their own root:

```tree
public
├── en
└── fr
```

In this configuration, only the English language defines a `baseURL`. The French language uses the `baseURL` from the root of the project configuration:

{{< code-toggle file=hugo >}}
baseURL = 'https://example.org/'
defaultContentLanguage = 'fr'
[languages.en]
baseURL = 'https://en.example.org/'
weight = 2
[languages.fr]
weight = 1
{{</ code-toggle >}}

With the above, Hugo publishes the same directory structure, and serves the French site from `https://example.org/`.

## Examples

This example defines German and English languages, publishing each to its own subdirectory:

{{< code-toggle file=hugo >}}
defaultContentLanguage = 'de'
defaultContentLanguageInSubdir = true

[languages.de]
contentDir = 'content/de'
label = 'Deutsch'
locale = 'de-DE'
title = 'Projekt Dokumentation'
weight = 1

[languages.de.params]
subtitle = 'Referenz, Tutorials und Erklärungen'

[languages.en]
contentDir = 'content/en'
label = 'English'
locale = 'en-US'
title = 'Project Documentation'
weight = 2

[languages.en.params]
subtitle = 'Reference, Tutorials, and Explanations'
{{< /code-toggle >}}

In the example above, omit `contentDir` if [translating by file name][].

[RFC 5646 § 2.2.7]: https://datatracker.ietf.org/doc/html/rfc5646#section-2.2.7
[RFC 5646]: https://datatracker.ietf.org/doc/html/rfc5646#section-2.1
[`Language.Direction`]: /methods/site/language/#direction
[`Language.Label`]: /methods/site/language/#label
[`Language.Name`]: /methods/site/language/#name
[`Title`]: /methods/site/title/
[`defaultContentRoleInSubdir`]: /configuration/all/#defaultcontentroleinsubdir
[`defaultContentVersionInSubdir`]: /configuration/all/#defaultcontentversioninsubdir
[`dir`]: https://developer.mozilla.org/en-US/docs/Web/HTML/Reference/Global_attributes/dir
[translating by file name]: /content-management/multilingual/#translation-by-file-name
