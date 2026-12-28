---
title: Code examples
description: Follow these conventions when writing template, configuration, and front matter examples.
weight: 50
---

Use short, focused code examples. When including template code examples, follow these conventions.

- Indent with two spaces.
- Insert a space after an opening action delimiter.
- Insert a space before a closing action delimiter.
- Do not add whitespace removal syntax to action delimiters unless required. For example, inline elements like `img` and `a` require whitespace removal on both sides.
- On a function's reference page, call that function by its canonical form. Everywhere else, call a function by its alias if it has one. Aliases make examples shorter and easier to read. For example, on the `compare.Eq` page:

  No → `{{ eq (dict "a" 1) (dict "a" 1) }}`\
  No → `{{ compare.Eq (collections.Dictionary "a" 1) (collections.Dictionary "a" 1) }}`\
  Yes → `{{ compare.Eq (dict "a" 1) (dict "a" 1) }}`

- In prose, including the lead-in sentence for a code example, refer to a function by its canonical form, even when the code example uses its alias.

  No → Comparing the result with and without `safeHTML`:\
  Yes → Comparing the result with and without `safe.HTML`:

- Use the global `site` function to access the `Site` object instead of the `Site` method on a `Page` or `Shortcode` object. Use the `Site` method only on pages that document it, or when the example requires the site of a page other than the current page, such as within a `range` over translations.

  No → `{{ .Site.Title }}`\
  Yes → `{{ site.Title }}`

- Do not update version references to third-party libraries embedded within Hugo, such as the KaTeX display engine used by the `transform.ToMath` function, unless the embedded library version changes in Hugo's source code.

This example follows these conventions:

````md {file="content/example.md"}
```go-html-template
{{ if eq $foo $bar }}
  {{ printf "%s is %s" $foo $bar }}
{{ end }}
```
````

## Example lead-ins

These guidelines apply to the `## Examples` section of any page, including [reference pages][]. The conventions for each type of reference page may add specific lead-ins.

A lead-in sentence before the first code block is optional, unless the examples are comparative as described below. Add one when readers need context to understand the example, such as the front matter or content structure that the example uses. Also add one when the example is complex enough that readers would otherwise have to work out what it does, such as an example that combines several functions or renders a list of pages. Write the lead-in as a complete sentence that describes what the example does:

```md {file="content/example.md"}
This example creates one page group from the first 10 regular pages and another from the last 10, then renders a heading and a list of links for each group:
```

Introduce each subsequent code block with a short lead-in ending in a colon. The lead-in may be a fragment, such as "Comparing numbers of different types:". Do not restate the `## Usage` prose.

Examples are comparative when a subsequent example changes one aspect of the first, and its lead-in describes the change relative to the first example. For example, a lead-in that ends with "and its subdirectories" makes sense only if readers know that the first example excludes them.

Introduce the first code block of comparative examples with a short lead-in ending in a colon, so that readers know what the subsequent examples differ from. Write the lead-ins in parallel form, changing only the words that describe the difference:

````md {file="content/example.md"}
## Examples

Rendering every file with a `.jpg` extension in the `images` directory:

```go-html-template
{{ range resources.Match "images/*.jpg" }}
  <img src="{{ .RelPermalink }}" width="{{ .Width }}" height="{{ .Height }}" alt="">
{{ end }}
```

Rendering every file with a `.jpg` extension in the `images` directory and its subdirectories:

```go-html-template
{{ range resources.Match "images/**.jpg" }}
  <img src="{{ .RelPermalink }}" width="{{ .Width }}" height="{{ .Height }}" alt="">
{{ end }}
```
````

## Fenced code blocks

The code block render hook performs several language substitutions:

Given language|Substitution|Reason
:--|:--|:--
`html`, `gotmpl`|`go-html-template`|Consistent rendering
`bash`, `ksh`, `sh`, `shell`, `zsh`|`text`|Avoid highlighting quirks
`md`, `mkd`|`text`|Avoid highlighting quirks
`tree`|`text`|There isn't a `tree` lexer

Set the language to `go-html-template` when including template examples:

````md {file="content/example.md"}
```go-html-template
{{ if eq $foo "bar" }}
  {{ print "foo is bar" }}
{{ end }}
```
````

Set the language to `md` when including Markdown examples:

````md {file="content/example.md"}
```md
This is **bold** text.
```
````

Set the language to `sh` when including command-line examples:

````md {file="content/example.md"}
```sh
hugo server -D
```
````

Set the language to `tree` when documenting the output of the `tree` command:

````md {file="content/example.md"}
```tree
assets/
└── images/
    └── sunset.jpg
```
````

Use the `file` and `copy` attributes to include a file name header and copy-to-clipboard button.

````md {file="content/example.md"}
```go-html-template {file="layouts/_partials/foo.html" copy=true}
{{ if eq $foo "bar" }}
  {{ print "foo is bar" }}
{{ end }}
```
````

Use the `details`, `open`, and `summary` attributes to wrap the code block in an initially open `details` element with a custom summary.

````md {file="content/example.md"}
```go-html-template {details=true open=true summary="layouts/_partials/foo.html" copy=true}
{{ if eq $foo "bar" }}
  {{ print "foo is bar" }}
{{ end }}
```
````

Whitespace trimming is enabled by default. Use `trim=false` to preserve leading and trailing whitespace.

````md {file="content/example.md"}
```go-html-template {trim=false}

{{ if eq $foo "bar" }}
  {{ print "foo is bar" }}
{{ end }}

```
````

## Escaping shortcode syntax

Escape a shortcode call only when showing shortcode syntax as an example. Otherwise, call the shortcode using the unescaped form, such as `{{</* foo */>}}` or `{{%/* foo */%}}`.

Use this syntax to escape a shortcode call within examples:

```md {file="content/example.md"}
{{</*/* foo */*/>}}
{{%/*/* foo */*/%}}
```

## Project configuration

Use the [`code-toggle`][] shortcode to include project configuration examples:

```md {file="content/example.md"}
{{</* code-toggle file=hugo */>}}
baseURL = 'https://example.org/'
locale = 'en-US'
title = 'My Site'
{{</* /code-toggle */>}}
```

## Front matter examples

Use the [`code-toggle`][] shortcode to include front matter examples, setting the `fm` attribute to `true`:

```md {file="content/example.md"}
{{</* code-toggle file=content/posts/my-first-post.md fm=true */>}}
title = 'My first post'
date = 2023-11-09T12:56:07-08:00
draft = false
{{</* /code-toggle */>}}
```

Place page parameters under the [`params`][] key, including taxonomy fields such as `tags`. Hugo also accepts page parameters at the top level of front matter, but do not show them there. At the top level, use only predefined fields. For example:

```md {file="content/example.md"}
{{</* code-toggle file=content/books/book-1.md fm=true */>}}
title = 'Book 1'
[params]
author = 'John Smith'
tags = ['fiction']
{{</* /code-toggle */>}}
```

[`code-toggle`]: /contribute/documentation/shortcodes/#code-toggle
[`params`]: /content-management/front-matter/#parameters
[reference pages]: /contribute/documentation/reference-pages/
