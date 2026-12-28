---
title: Configure permalinks
linkTitle: Permalinks
description: Configure the URL patterns that Hugo uses to publish pages.
---

## Usage

Use the `permalinks` key to define custom URL patterns for your pages. Hugo supports two forms: a map form for simple section-based patterns, and an array form that supports [page matchers](g) for more precise targeting.

> [!NOTE]
> The [`url`][] front matter field overrides any matching permalink pattern.

To apply different URL patterns to each language, use the array form with a [target](#target-1) that matches the language. With the map form, you can define these settings separately for each language, as described in [localized settings][].

## Map form

Define URL patterns for each top-level [section](g), keyed by [page kind](g). For example, this configuration defines URL patterns for the `articles` section page and its descendants:

{{< code-toggle file=hugo >}}
[permalinks.page]
articles = '/blog/:year/:month/:slug/'
[permalinks.section]
articles = '/blog/'
{{< /code-toggle >}}

The supported page kinds are `home`, `page`, `section`, `taxonomy`, and `term`.

Each pattern applies to the pages of the given kind in the top-level section and in its nested sections. For example, with the configuration above, the `articles` section and a nested `articles/reviews` section both use the `/blog/` pattern, so they publish to the same path. To give nested sections a different pattern, use the [array form](#array-form).

The map form does not support the `target` key. Use the [array form](#array-form) to apply URL patterns with a [page matcher](g).

## Array form

{{< new-in 0.161.0 />}}

Define an array of permalink entries to apply different URL patterns to different subsets of pages. Hugo applies the first matching entry. Each entry accepts these settings:

`pattern`
: (`string`) The URL pattern, constructed with [tokens](#tokens). Required.

`target`
: (`map`) A [page matcher](#target-1) that limits the URL pattern to a subset of pages. Optional.

For example, this configuration defines URL patterns for the `articles` section page and its descendants:

{{< code-toggle file=hugo >}}
[[permalinks]]
pattern = '/blog/'
[permalinks.target]
path = '/articles'
[[permalinks]]
pattern = '/blog/:year/:month/:slug/'
[permalinks.target]
path = '/articles/**'
{{< /code-toggle >}}

## Target

In the array form, the optional `target` key accepts a [page matcher](g) to limit the URL pattern to a subset of pages. If you omit `target`, the URL pattern applies to all pages.

{{% include "/_common/page-matcher.md" %}}

For example, this configuration defines language-specific URL patterns for the `articles` section page and its descendants:

{{< code-toggle file=hugo >}}
[[permalinks]]
pattern = '/artikel/'
[permalinks.target]
path = '/articles'
[permalinks.target.sites.matrix]
languages = 'de'
[[permalinks]]
pattern = '/artikel/:year/:month/:slug/'
[permalinks.target]
path = '/articles/**'
[permalinks.target.sites.matrix]
languages = 'de'
[[permalinks]]
pattern = '/blog/'
[permalinks.target]
path = '/articles'
[permalinks.target.sites.matrix]
languages = 'en'
[[permalinks]]
pattern = '/blog/:year/:month/:slug/'
[permalinks.target]
path = '/articles/**'
[permalinks.target.sites.matrix]
languages = 'en'
{{< /code-toggle >}}

To define a fallback that matches any regular page not already matched by a preceding entry, place an entry that targets the `page` kind at the end:

{{< code-toggle file=hugo >}}
[[permalinks]]
pattern = '/:section/:slug/'
[permalinks.target]
kind = 'page'
{{< /code-toggle >}}

An entry without a `target` key matches pages of every kind, including the home page and section, taxonomy, and term pages.

## Tokens

Use these tokens when defining a URL pattern.

{{% include "/_common/permalink-tokens.md" %}}

[`url`]: /content-management/front-matter/#url
[localized settings]: /configuration/languages/#localized-settings
