---
title: Configure services
linkTitle: Services
description: Configure the external services used by Hugo's embedded templates, such as Disqus and Google Analytics.
---

## Usage

The `services` key configures the external services used by Hugo's [embedded templates](g). For example, the embedded Google Analytics template requires a Google tag ID.

You can define these settings separately for each language, as described in [localized settings][].

## Settings

This is the default configuration:

{{< code-toggle config=services />}}

`disqus.shortname`
: (`string`) The `shortname` used with the Disqus commenting system, as described in [embedded Disqus template][]. Access this value from a template using `site.Config.Services.Disqus.Shortname`.

`googleAnalytics.id`
: (`string`) The Google tag ID for Google Analytics 4 properties, as described in [embedded Google Analytics template][]. Access this value from a template using `site.Config.Services.GoogleAnalytics.ID`.

`rss.limit`
: (`int`) The maximum number of items to include in an [RSS feed][]. Set to `-1` for no limit. Access this value from a template using `site.Config.Services.RSS.Limit`. Default is `-1`.

`x.disableInlineCSS`
: (`bool`) Whether to disable the inline CSS that the embedded `x` shortcode adds in [simple mode][]. Access this value from a template using `site.Config.Services.X.DisableInlineCSS`. Default is `false`.

[RSS feed]: /templates/rss/
[embedded Disqus template]: /templates/embedded/#disqus
[embedded Google Analytics template]: /templates/embedded/#google-analytics
[localized settings]: /configuration/languages/#localized-settings
[simple mode]: /configuration/privacy/#xsimple
