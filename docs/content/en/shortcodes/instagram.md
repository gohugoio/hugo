---
title: Instagram shortcode
linkTitle: Instagram
description: Embed an Instagram post in your content using the instagram shortcode.
---

## Usage

The `instagram` shortcode embeds the Instagram post with the given ID. The ID is the last segment of the post's URL. For example, the ID of the post at `https://www.instagram.com/p/CxOWiQNP2MO/` is `CxOWiQNP2MO`.

To disable the shortcode, or to enable simple mode, use the [`privacy.instagram`][] settings in your project configuration.

> [!TIP]
> To override Hugo's embedded `instagram` shortcode, copy the [source code][] to a file with the same name in the `layouts/_shortcodes` directory.

## Arguments

The `instagram` shortcode accepts a single positional argument.

`ID`
: (`string`) The ID of the Instagram post.

## Examples

```md {file="content/example.md"}
{{</* instagram CxOWiQNP2MO */>}}
```

Your browser displays this:

{{< instagram CxOWiQNP2MO >}}

[`privacy.instagram`]: /configuration/privacy/#instagramdisable
[source code]: <{{% eturl instagram %}}>
