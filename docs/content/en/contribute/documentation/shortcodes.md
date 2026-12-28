---
title: Shortcodes and shared content
description: Use these shortcodes and shared content snippets when writing documentation.
weight: 60
---

## Shortcodes

These shortcodes are commonly used throughout the documentation. Other shortcodes are available for specialized use.

### code-toggle

Use the `code-toggle` shortcode to display examples of project configuration, front matter, or data files. This shortcode takes these arguments:

`config`
: (`string`) The section of `hugo.Data.docs.config` to render.

`copy`
: (`bool`) Whether to display a copy-to-clipboard button. Default is `false`.

`datakey`
: (`string`) The section of `hugo.Data.docs` to render.

`file`
: (`string`) The file name to display above the rendered code. Omit the file extension for project configuration examples.

`fm`
: (`bool`) Whether to render the code as front matter. Default is `false`.

`skipHeader`
: (`bool`) Whether to omit top-level keys when rendering a section of `hugo.Data.docs.config`.

```md {file="content/example.md"}
{{</* code-toggle file=hugo copy=true */>}}
baseURL = 'https://example.org/'
locale = 'en-US'
title = 'My Site'
{{</* /code-toggle */>}}
```

### deprecated-in

Use the `deprecated-in` shortcode to indicate that a feature is deprecated. To render a badge, use a [self-closing](g) shortcode call:

```md {file="content/example.md"}
{{</* deprecated-in 0.144.0 /*/>}}
```

To render a callout instead, include details between the opening and closing tags:

```md {file="content/example.md"}
{{</* deprecated-in 0.144.0 */>}}
Use the [`hugo.IsServer`](/functions/hugo/isserver/) function instead.
{{</* /deprecated-in */>}}
```

The shortcode triggers a build warning if the specified version is older than a [predefined threshold][], based on differences in major and minor versions. This serves as a reminder to remove the shortcode call and the associated content.

When deprecating a feature that has its own page, also set the `expiryDate` in front matter to two years from the date of deprecation. Include a brief comment to explain the setting:

```yaml
expiryDate: 2028-03-03 # deprecated 2026-03-03 in v0.157.0
```

### eturl

Use the embedded template URL (`eturl`) shortcode to insert an absolute URL to the source code for an embedded template. The shortcode takes a single argument, the base file name of the template without the file extension.

```md {file="content/example.md"}
This is a link to the [embedded alias template][].

[embedded alias template]: <{{%/* eturl alias */%}}>
```

The `eturl` shortcode looks up URLs in `data/embedded_template_urls.toml`.

### glossary-term

Use the `glossary-term` shortcode to insert the definition of the given glossary term.

```md {file="content/example.md"}
{{%/* glossary-term scalar */%}}
```

### include

Use the `include` shortcode to include content from another page. Call this shortcode using pre-render notation, with the `{{%/* */%}}` delimiters.

```md {file="content/example.md"}
{{%/* include "/_common/content-format-table.md" */%}}
```

Follow the [shared content](#shared-content) guidelines to decide when and how to create a snippet in the `_common` directory.

### new-in

Use the `new-in` shortcode to indicate a new feature. To render a badge, use a [self-closing](g) shortcode call:

```md {file="content/example.md"}
{{</* new-in 0.144.0 /*/>}}
```

To render a callout instead, include details between the opening and closing tags:

```md {file="content/example.md"}
{{</* new-in 0.144.0 */>}}
This is a new feature.
{{</* /new-in */>}}
```

The shortcode triggers a build warning if the specified version is older than a predefined threshold, based on differences in major and minor versions. This serves as a reminder to remove the shortcode call.

On a function or method page, place the shortcode where the new feature is documented. If the entire function or method is new, place it on the first line of the page body, before the first heading. If an argument, option, or section is new, place it with that argument, option, or section.

## Shared content

The `content/en/_common` directory contains Markdown snippets that appear on more than one page. Hugo does not render or publish these files as pages. Use the [`include`](#include) shortcode to insert a snippet into a page. When you update a snippet, the change appears on every page that includes it.

A small amount of repeated text is acceptable. Create a snippet only when keeping the copies consistent becomes a maintenance burden:

- If the repeated text is one or two sentences and appears on only two pages, repeat it. A short duplicate is easier to read and edit than an include.
- If the repeated text is three or more sentences, create a snippet. Treat a repeated table, list, or code example as long text.
- If the same text appears on three or more pages, create a snippet, regardless of its length.

Follow these conventions when you create a snippet:

- Begin each file with front matter that contains only the `params.comment` field, set to `Do not remove front matter.` Without front matter, Hugo treats content that begins with certain characters, such as a list item or a horizontal rule, as front matter, and the build fails or the content is lost. The comment reminds others not to remove front matter that looks empty. It also causes GitHub to display the front matter as a table. A YAML comment, such as `# Do not remove front matter.`, would display as a heading instead.
- Keep the directory flat. Do not create subdirectories.
- Name each file with its subject first, followed by a descriptor if needed, so that related snippets sort together. For example, `image-filter-apply.md`, `image-processing-spec.md`, and `image-reflection-functions.md`.
- Write content that makes sense on every page that includes it. Avoid phrases such as "this page" or "the example above" that depend on the surrounding content.
- Define the link references used by a snippet within the snippet itself.

This snippet contains a callout that several deployment pages share:

```md {file="content/en/_common/gitignore-public.md"}
---
params:
  comment: Do not remove front matter.
---

> [!NOTE]
> Do not commit the contents of the `public` directory to your repository. Hugo recreates this directory when you build your project.
```

Use the `include` shortcode to insert the snippet into a page. Specify the path relative to the `content` directory, including the leading slash and the file extension:

```md {file="content/example.md"}
{{%/* include "/_common/gitignore-public.md" */%}}
```

[predefined threshold]: https://github.com/gohugoio/hugoDocs/blob/master/layouts/_partials/layouts/blocks/feature-state.html
