---
title: Configure ugly URLs
linkTitle: Ugly URLs
description: Configure Hugo to generate ugly URLs for every page or for the pages in specific top-level sections.
---

## Usage

The `uglyURLs` key determines whether Hugo generates ugly URLs.

{{% glossary-term "ugly url" %}} For example:

```text
https://example.org/books/book-1.html
```

In its default configuration, Hugo generates [pretty URLs](g). For example:

```text
https://example.org/books/book-1/
```

## Settings

This is the default configuration:

{{< code-toggle config=uglyURLs />}}

With the default value, Hugo generates pretty URLs for every page.

Set the value to `true` to generate ugly URLs for every page, or to a map to generate ugly URLs for the pages in specific top-level [sections](g). In the map, each key is the name of a top-level section, and each value is a `bool`. Each value applies to the section page and to every page within the top-level section, including the pages in its nested sections. To apply a value to [taxonomy pages](g) and [term pages](g), use the taxonomy name as the key, such as `tags`.

The page kind determines where Hugo publishes a page with an ugly URL:

- Hugo publishes a regular page or a term page to a file named after the page, such as `books/book-1.html`.
- Hugo publishes the home page, a section page, or a taxonomy page to an `index.html` file, as it does for a pretty URL, but includes the file name in the URL, such as `https://example.org/books/index.html`.

The `uglyURLs` setting applies to every output format except those whose [`noUgly`][] setting is `true`, such as the `rss` output format. To enable or disable ugly URLs for a single output format regardless of this setting, set the output format's [`ugly`][] or [`noUgly`][] setting.

## Examples

To generate ugly URLs for every page:

{{< code-toggle file=hugo >}}
uglyURLs = true
{{< /code-toggle >}}

To generate ugly URLs for the pages in specific top-level sections:

{{< code-toggle file=hugo >}}
[uglyURLs]
books = true
films = false
{{< /code-toggle >}}

[`noUgly`]: /configuration/output-formats/#nougly
[`ugly`]: /configuration/output-formats/#ugly
