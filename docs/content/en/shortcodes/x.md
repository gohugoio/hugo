---
title: X shortcode
linkTitle: X
description: Embed an X post in your content using the x shortcode.
---

## Usage

The `x` shortcode embeds the X post with the given user name and ID. Both values appear in the post's URL. For example, the user name of the post at `https://x.com/SanDiegoZoo/status/1453110110599868418` is `SanDiegoZoo`, and the ID is `1453110110599868418`.

To disable the shortcode, to block personalization, or to enable simple mode, use the [`privacy.x`][] settings in your project configuration. In simple mode, Hugo adds inline CSS to style the post. To remove the inline CSS, use the [`services.x.disableInlineCSS`][] setting.

> [!TIP]
> To override Hugo's embedded `x` shortcode, copy the [source code][] to a file with the same name in the `layouts/_shortcodes` directory. To override simple mode, also copy the [simple mode source code][].

## Arguments

The `x` shortcode accepts named arguments.

`id`
: (`string`) The ID of the X post. Required.

`user`
: (`string`) The user name of the account that published the post. Required.

## Examples

```md {file="content/example.md"}
{{</* x user="SanDiegoZoo" id="1453110110599868418" */>}}
```

Your browser displays this:

{{< x user="SanDiegoZoo" id="1453110110599868418" >}}

[`privacy.x`]: /configuration/privacy/#xdisable
[`services.x.disableInlineCSS`]: /configuration/services/#xdisableinlinecss
[simple mode source code]: <{{% eturl x_simple %}}>
[source code]: <{{% eturl x %}}>
