---
title: Configure sitemap
linkTitle: Sitemap
description: Configure the default change frequency, priority, and file name of the sitemap.
---

## Usage

The `sitemap` key sets the default values that Hugo uses when rendering the sitemap. These values apply to all pages unless overridden in front matter.

You can define these settings separately for each language, as described in [localized settings][].

## Settings

This is the default configuration:

{{< code-toggle config=sitemap />}}

`changeFreq`
: (`string`) How frequently a page is likely to change. One of `always`, `hourly`, `daily`, `weekly`, `monthly`, `yearly`, or `never`. If empty, Hugo omits this field from the sitemap. The value corresponds to the [`changefreq`][] element of the sitemap protocol.

`disable`
: (`bool`) Whether to disable page inclusion. Set to `true` in front matter to exclude the page. Default is `false`.

`filename`
: (`string`) The name of the generated file. Default is `sitemap.xml`.

`priority`
: (`float64`) The priority of a page relative to any other page on the site. Valid values are in the range `[0, 1]`. If `-1`, Hugo omits this field from the sitemap. The value corresponds to the [`priority`][] element of the sitemap protocol. Default is `-1`.

[`changefreq`]: https://www.sitemaps.org/protocol.html#changefreqdef
[`priority`]: https://www.sitemaps.org/protocol.html#prioritydef
[localized settings]: /configuration/languages/#localized-settings
