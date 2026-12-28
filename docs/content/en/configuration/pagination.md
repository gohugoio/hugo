---
title: Configure pagination
linkTitle: Pagination
description: Configure the number of pages per pager and the URL of each pager.
---

## Usage

The `pagination` key controls how Hugo divides a list of pages into pagers, including the number of pages per pager and the URL of each pager.

You can define these settings separately for each language, as described in [localized settings][].

## Settings

This is the default configuration:

{{< code-toggle config=pagination />}}

`disableAliases`
: (`bool`) Whether to disable alias generation for the first pager. Default is `false`.

`pagerSize`
: (`int`) The number of pages per pager. Default is `10`.

`path`
: (`string`) The segment of each pager URL indicating that the target page is a pager. Default is `page`.

[localized settings]: /configuration/languages/#localized-settings
