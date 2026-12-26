---
title: Configure privacy
linkTitle: Privacy
description: Configure your project to help comply with regional privacy regulations.
---

## Usage

The `privacy` key controls privacy-related behavior of some of Hugo's [embedded templates](g). Some of these templates interact with external services. For example, the `youtube` shortcode connects with YouTube's servers to embed videos.

You are responsible for ensuring compliance with regional privacy regulations, including but not limited to:

- General Data Protection Regulation (GDPR): Applies to individuals within the European Union and the European Economic Area.
- California Consumer Privacy Act (CCPA): Applies to California residents.
- California Privacy Rights Act (CPRA): Expands upon the CCPA with stronger consumer privacy protections.
- Virginia Consumer Data Protection Act (CDPA): Applies to businesses that collect, process, or sell the personal data of Virginia residents.

Hugo's privacy settings can assist in compliance efforts.

> [!NOTE]
> These settings may or may not affect the behavior of templates provided by third-party modules.

You can define these settings separately for each language, as described in [localized settings][].

## Settings

This is the default configuration:

{{< code-toggle config=privacy />}}

`disqus.disable`
: (`bool`) Whether to disable the embedded [Disqus][] template. Default is `false`.

`googleAnalytics.disable`
: (`bool`) Whether to disable the embedded [Google Analytics][] template. Default is `false`.

`googleAnalytics.respectDoNotTrack`
: (`bool`) Whether to respect the visitor's "do not track" browser setting in the embedded Google Analytics template. If `true`, the template does not send analytics data when the visitor's browser requests that it not be tracked. Default is `true`.

`instagram.disable`
: (`bool`) Whether to disable the embedded [`instagram`][] shortcode. Default is `false`.

`instagram.simple`
: (`bool`) Whether to enable simple mode for image card generation. If `true`, Hugo creates a static card without JavaScript. This mode supports only image cards, and the browser loads the image directly from Instagram's servers. Default is `false`.

`vimeo.disable`
: (`bool`) Whether to disable the embedded [`vimeo`][] shortcode. Default is `false`.

`vimeo.enableDNT`
: (`bool`) Whether to block the Vimeo player from tracking session data and analytics. Default is `false`.

`vimeo.simple`
: (`bool`) Whether to enable simple mode. If `true`, Hugo fetches the video thumbnail from Vimeo and overlays it with a play button. Clicking the thumbnail opens the video on Vimeo in a new browser tab. Default is `false`.

`x.disable`
: (`bool`) Whether to disable the embedded [`x`][] shortcode. Default is `false`.

`x.enableDNT`
: (`bool`) Whether to prevent X from using post and embedded page data for personalized suggestions and ads. Default is `false`.

`x.simple`
: (`bool`) Whether to enable simple mode. If `true`, Hugo builds a static version of the post without JavaScript, and adds inline CSS to style it. To remove the inline CSS, set [`services.x.disableInlineCSS`][] to `true`. Default is `false`.

`youTube.disable`
: (`bool`) Whether to disable the embedded [`youtube`][] shortcode. Default is `false`.

`youTube.privacyEnhanced`
: (`bool`) Whether to block YouTube from storing information about visitors to your site unless the visitor plays the embedded video. If `true`, the shortcode embeds the video from the `www.youtube-nocookie.com` domain. Default is `false`.

[Disqus]: /templates/embedded/#disqus
[Google Analytics]: /templates/embedded/#google-analytics
[`instagram`]: /shortcodes/instagram/
[`services.x.disableInlineCSS`]: /configuration/services/#xdisableinlinecss
[`vimeo`]: /shortcodes/vimeo/
[`x`]: /shortcodes/x/
[`youtube`]: /shortcodes/youtube/
[localized settings]: /configuration/languages/#localized-settings
