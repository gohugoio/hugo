---
title: Post
description: Returns the post property of the given menu entry.
params:
  functions_and_methods:
    returnType: template.HTML
    signatures: [MENUENTRY.Post]
---

## Usage

The `Post` method on a `MenuEntry` object returns the `post` property of the given menu entry, the HTML to append when rendering the entry. If the property is not defined, the method returns an empty string.

The method returns a `template.HTML` value, so Hugo does not escape the value when you print it. To replace emoji shortcodes with emoji characters, pass the value to the [`transform.Emojify`][] function.

If you define the menu entry in front matter, Hugo escapes any HTML in the `pre` and `post` properties and logs a warning, unless the [`allowContent`][] security setting allows the `text/html` media type. Hugo does not escape the `pre` and `post` properties of a menu entry defined in your project configuration.

## Examples

{{% include "/_common/menu-entry-pre-post-example.md" %}}

[`allowContent`]: /configuration/security/#allowcontent
[`transform.Emojify`]: /functions/transform/emojify/
