---
title: Configure outputs
linkTitle: Outputs
description: Configure which output formats to render for each page kind.
---

## Usage

The `outputs` key determines which output formats Hugo renders for each page [kind](g).

{{% glossary-term "output format" %}}

Learn more about creating and configuring output formats on the [configure output formats][] page.

You can define these settings separately for each language, as described in [localized settings][].

## Settings

This is the default configuration:

{{< code-toggle config=outputs />}}

Each key is a page kind, and each value is a slice of output format names. To render the built-in `json` output format for the `home` page kind, assuming you've already created the necessary template, add the following to your configuration:

{{< code-toggle file=hugo >}}
[outputs]
home = ['html','rss','json']
{{< /code-toggle >}}

This example specifies only the `home` page kind. You don't need to include entries for other page kinds unless you intend to modify their default output formats.

> [!NOTE]
> The order of the output formats in the arrays above is important. The first element is the [primary output format](g) for that page kind, and in most cases that should be `html` as shown in the default configuration.
>
> The primary output format determines the value returned by the [`Permalink`][] and [`RelPermalink`][] methods on a `Page` object. For output formats with [`permalinkable`][] set to `true`, such as `html` and `amp`, those methods return that format's own URL regardless of its position in the list.
>
> See the [link to output formats][] section for details.

## Outputs per page

To render a specific page in different output formats, set the `outputs` field in its front matter. The `outputs` field replaces, rather than appends to, the output formats configured for the page kind. For example, to render a page in both the `html` and `json` output formats:

{{< code-toggle file=content/example.md fm=true >}}
title = 'Example'
outputs = ['html', 'json']
{{< /code-toggle >}}

If you omit `html` from the list, Hugo renders only the `json` output format for this page.

[`Permalink`]: /methods/page/permalink/
[`RelPermalink`]: /methods/page/relpermalink/
[`permalinkable`]: /configuration/output-formats/#permalinkable
[configure output formats]: /configuration/output-formats/
[link to output formats]: /configuration/output-formats/#link-to-output-formats
[localized settings]: /configuration/languages/#localized-settings
