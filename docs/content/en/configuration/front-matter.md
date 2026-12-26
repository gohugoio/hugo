---
title: Configure front matter
linkTitle: Front matter
description: Configure how Hugo determines page dates from front matter fields, file names, and Git information.
---

## Usage

The `frontmatter` key determines which front matter fields and other sources Hugo uses to set the date, expiry date, last modification date, and publish date of each page.

You can define these settings separately for each language, as described in [localized settings][].

## Settings

This is the default configuration:

{{< code-toggle config=frontmatter />}}

`date`
: (`[]string`) The ordered list of sources for the value returned by the [`Date`][] method on a `Page` object.

`expiryDate`
: (`[]string`) The ordered list of sources for the value returned by the [`ExpiryDate`][] method on a `Page` object.

`lastmod`
: (`[]string`) The ordered list of sources for the value returned by the [`Lastmod`][] method on a `Page` object.

`publishDate`
: (`[]string`) The ordered list of sources for the value returned by the [`PublishDate`][] method on a `Page` object.

Each source is either a front matter field or one of the [tokens](#tokens). Hugo uses the first source that provides a date, skipping any front matter field that is missing or empty. If a front matter field contains a value that Hugo cannot parse as a date, the build fails.

The setting names are case-insensitive. Hugo ignores any other key in the `frontmatter` configuration without reporting an error, so check the spelling of each setting name.

## Dates

There are four methods on a `Page` object that return a date.

Method|Description
:--|:--
[`Date`][]|Returns the date of the given page.
[`ExpiryDate`][]|Returns the expiry date of the given page.
[`Lastmod`][]|Returns the last modification date of the given page.
[`PublishDate`][]|Returns the publish date of the given page.

Hugo determines the values to return based on the configuration [settings](#settings). The `ExpiryDate` method, for example, returns the `expirydate` value if it exists, otherwise it returns `unpublishdate`.

You can also use other front matter fields as date sources:

{{< code-toggle file=hugo >}}
[frontmatter]
date = ['myDate', 'date']
{{< /code-toggle >}}

In the example above, the `Date` method returns the `myDate` value if it exists, otherwise it returns `date`.

To fall back to the default sequence of dates, use the `:default` token:

{{< code-toggle file=hugo >}}
[frontmatter]
date = ['myDate', ':default']
{{< /code-toggle >}}

In the example above, the `Date` method returns the `myDate` value if it exists, otherwise it returns the first valid date from `date`, `publishdate`, `pubdate`, `published`, `lastmod`, and `modified`.

## Aliases

Some of the front matter fields have aliases.

Front matter field|Aliases
:--|:--
`expiryDate`|`unpublishdate`
`lastmod`|`modified`
`publishDate`|`pubdate`, `published`

The default front matter configuration includes these aliases. When you list a front matter field in your own configuration, Hugo also adds its aliases immediately after it. For example, with `publishDate = ['publishDate']`, Hugo also checks the `pubdate` and `published` fields.

## Tokens

Hugo provides the following [tokens](g) to use as date sources:

`:default`
: The default ordered sequence of date fields.

`:fileModTime`
: The file's last modification timestamp.

`:filename`
: Extracts the date from the file name, provided the file name begins with a date in one of the following formats:

  - `YYYY-MM-DD`
  - `YYYY-MM-DD-HH-MM-SS` {{< new-in 0.148.0 />}}

  Within the `YYYY-MM-DD-HH-MM-SS` format, the date and time values may be separated by any character including a space, such as `2025-02-01T14-30-00`.

  Hugo resolves the extracted date to the [`timeZone`][] defined in your project configuration, falling back to UTC. Hugo also derives the page [`slug`][] from the remaining file name, unless the page already defines a `slug` in its front matter.

  For example, if you name your file `2025-02-01-article.md`, Hugo sets the date to `2025-02-01` and the slug to `article`.

  For a [page bundle](g), Hugo extracts the date and slug from the name of the bundle directory instead of the file name. For example, with `content/posts/2025-02-01-article/index.md`, Hugo sets the date to `2025-02-01` and the slug to `article`.

  Slug inference only occurs when `:filename` is the winning date source. If an earlier entry in the list provides a valid date, Hugo skips `:filename` entirely. For example, with `date = ['date', ':filename']`, a page that defines `date` in its front matter uses that value, and Hugo does not infer the slug from the file name.

`:git`
: The Git author date for the file's last revision. To enable access to the Git author date, set [`enableGitInfo`][] to `true`.

For pages created by a [content adapter][], Hugo uses only the sources named `date`, `expiryDate`, `lastmod`, or `publishDate`, in the order listed, and skips any other source, such as these tokens, an alias, or another key such as `myDate`.

## Examples

Consider this project configuration:

{{< code-toggle file=hugo >}}
[frontmatter]
date = [':filename', ':default']
publishDate = [':filename', ':default']
lastmod = ['lastmod', ':fileModTime']
{{< /code-toggle >}}

To determine `date` and `publishDate`, Hugo tries to extract the value from the file name, falling back to the default ordered sequence of date fields.

To determine `lastmod`, Hugo looks for a `lastmod` field in front matter, falling back to the file's last modification timestamp.

[`Date`]: /methods/page/date/
[`ExpiryDate`]: /methods/page/expirydate/
[`Lastmod`]: /methods/page/lastmod/
[`PublishDate`]: /methods/page/publishdate/
[`enableGitInfo`]: /configuration/all/#enablegitinfo
[`slug`]: /content-management/front-matter/#slug
[`timeZone`]: /configuration/all/#timezone
[content adapter]: /content-management/content-adapters/
[localized settings]: /configuration/languages/#localized-settings
