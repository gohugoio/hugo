---
title: Theme components
description: Hugo provides advanced theming support with theme components.
weight: 30
---

A project can configure a theme as a composite of as many theme components as you need:

{{< code-toggle file=hugo >}}
theme = ["my-shortcodes", "base-theme", "hyde"]
{{< /code-toggle >}}

You can even nest this, and have the theme component itself include theme components in its own `hugo.toml` (theme inheritance).

The theme definition example above in `hugo.toml` creates a theme with 3 theme components with precedence from left to right.

For any given file, data entry, etc., Hugo will look first in the project and then in `my-shortcodes`, `base-theme`, and lastly `hyde`.

Hugo uses two different algorithms to merge the file systems, depending on the file type:

- For `i18n` and `data` files, Hugo merges deeply using the translation ID and data key inside the files.
- For `static`, `layouts` (templates), and `archetypes` files, these are merged on file level. So the left-most file will be chosen.

The name used in the `theme` definition above must match a directory such as `/your-site/themes/my-shortcodes`.

A component that is part of a theme can have its own configuration file, such as `hugo.toml`. There are currently some restrictions to what a theme component can configure:

- `params` (global and per language)
- `menu` (global and per language)
- `outputformats` and `mediatypes`

The same precedence applies to these settings. If two theme components define a setting with the same key, such as a site parameter or a menu entry, the left-most component wins. To avoid naming conflicts, [namespace][] your site parameters.

[namespace]: /configuration/params/#namespacing
