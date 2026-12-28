---
title: Template types
description: Create templates of different types to render your content, resources, and data.
weight: 30
---

## Structure

Create templates in the `layouts` directory in the root of your project.

Although your site may not require each of these templates, the example below is typical for a site of medium complexity.

```tree
layouts/
├── _build/
│   └── search-meta.html    <-- build hook
├── _markup/
│   ├── render-image.html   <-- render hook
│   └── render-link.html    <-- render hook
├── _partials/
│   ├── footer.html
│   └── header.html
├── _shortcodes/
│   ├── audio.html
│   └── video.html
├── books/
│   ├── page.html
│   └── section.html
├── films/
│   ├── _views/
│   │   └── card.html       <-- view template
│   ├── page.html
│   └── section.html
├── baseof.html
├── home.html
├── page.html
├── section.html
├── taxonomy.html
└── term.html
```

Hugo's [template lookup order][] determines the template path, allowing you to create unique templates for any page. Hugo selects a template based on template type, page kind, content type, section, language, and output format.

The sections below describe the purpose of each template type. The [page kind](#page-kind) and [standard layout](#standard-layout) sections group the templates that render pages by the identifier that Hugo uses to select them.

## Base

A _base_ template is a template that other templates build upon. It typically defines the common structure of your HTML, such as the `html`, `head`, and `body` elements. It often includes features that appear on many pages of your site, such as headers, footers, navigation, and scripts. Defining these once in a _base_ template avoids repetition, keeps pages consistent, and makes your site easier to maintain.

Hugo can apply a _base_ template to the following template types: [home](#home), [page](#page), [section](#section), [taxonomy](#taxonomy), [term](#term), [single](#single), [list](#list), and [all](#all). When Hugo parses any of these template types, it applies a _base_ template only if the template being parsed meets these conditions:

- It must include at least one [`define`][] [action](g).
- It can only contain `define` actions, whitespace, and [template comments][]. No other content is allowed.

> [!NOTE]
> If a template doesn't meet all these criteria, Hugo executes it exactly as provided, without applying a _base_ template.

When Hugo applies a _base_ template, it replaces its [`block`][] actions with content from the corresponding `define` actions found in the template to which the _base_ template is applied.

For example, the _base_ template below calls the [`partials.Include`][] function to include `head`, `header`, and `footer` elements. The `block` action acts as a placeholder, and Hugo replaces its content with a matching `define` action from the template to which it is applied.

```go-html-template {file="layouts/baseof.html"}
<!DOCTYPE html>
<html lang="{{ site.Language.Locale }}" dir="{{ or site.Language.Direction `ltr` }}">
<head>
  {{ partial "head.html" . }}
</head>
<body>
  <header>
    {{ partial "header.html" . }}
  </header>
  <main>
    {{ block "main" . }}
      This will be replaced with content from the
      corresponding "define" action found in the template
      to which this _base_ template is applied.
    {{ end }}
  </main>
  <footer>
    {{ partial "footer.html" . }}
  </footer>
</body>
</html>
```

```go-html-template {file="layouts/home.html"}
{{ define "main" }}
  This will replace the content of the "block" action
  found in the _base_ template.
{{ end }}
```

To use a different _base_ template for some templates, add identifiers to the file name after `baseof`, or place the _base_ template in a subdirectory of the `layouts` directory. Hugo selects a _base_ template using the same lookup order it uses for other templates. For example:

```tree
layouts/
├── docs/
│   └── baseof.html     <-- applied to page.html when rendering pages in the docs section
├── baseof.de.html      <-- applied to home.html and page.html when rendering German pages
├── baseof.html         <-- applied to home.html and page.html when rendering all other pages
├── baseof.section.html <-- applied to section.html
├── home.html
├── page.html
└── section.html
```

In the example above, the page kind and language identifiers rank higher than the page path. Hugo applies `baseof.section.html` to the docs section page, and `baseof.de.html` to German pages in the docs section, instead of `docs/baseof.html`.

Hugo matches the page kind and layout identifiers in a _base_ template's file name against the file name of the template being rendered, not against the page. For example, Hugo applies `baseof.section.html` to `section.html`, but not to `list.html`, even when `list.html` renders a section page.

## Page kind

Use these templates to render pages of a specific [page kind](g). Each template applies only to its own page kind. For example, Hugo uses a _taxonomy_ template to render taxonomy pages, but not term pages.

### Home

A _home_ template renders your site's home page.

For example, Hugo applies a _base_ template to the _home_ template below, then renders the page content and a list of the site's regular pages.

```go-html-template {file="layouts/home.html"}
{{ define "main" }}
  {{ .Content }}
  {{ range site.RegularPages }}
    <h2><a href="{{ .RelPermalink }}">{{ .LinkTitle }}</a></h2>
  {{ end }}
{{ end }}
```

{{% include "/_common/filter-sort-group.md" %}}

### Page

A _page_ template renders a regular page.

For example, Hugo applies a _base_ template to the _page_ template below, then renders the page title and page content.

```go-html-template {file="layouts/page.html"}
{{ define "main" }}
  <h1>{{ .Title }}</h1>
  {{ .Content }}
{{ end }}
```

### Section

A _section_ template renders a list of pages within a [section](g).

For example, Hugo applies a _base_ template to the _section_ template below, then renders the page title, page content, and a list of pages in the current section.

```go-html-template {file="layouts/section.html"}
{{ define "main" }}
  <h1>{{ .Title }}</h1>
  {{ .Content }}
  {{ range .Pages }}
    <h2><a href="{{ .RelPermalink }}">{{ .LinkTitle }}</a></h2>
  {{ end }}
{{ end }}
```

{{% include "/_common/filter-sort-group.md" %}}

### Taxonomy

A _taxonomy_ template renders a list of terms in a [taxonomy](g).

For example, Hugo applies a _base_ template to the _taxonomy_ template below, then renders the page title, page content, and a list of [terms](g) in the current taxonomy.

```go-html-template {file="layouts/taxonomy.html"}
{{ define "main" }}
  <h1>{{ .Title }}</h1>
  {{ .Content }}
  {{ range .Pages }}
    <h2><a href="{{ .RelPermalink }}">{{ .LinkTitle }}</a></h2>
  {{ end }}
{{ end }}
```

{{% include "/_common/filter-sort-group.md" %}}

Within a _taxonomy_ template, the [`Data`][] object provides the [taxonomy-specific methods][] `Singular`, `Plural`, and `Terms`.

The [`Terms`][] method returns a [taxonomy object](g), allowing you to call any of its methods including [`Alphabetical`][] and [`ByCount`][]. For example, use the `ByCount` method to render a list of terms sorted by the number of pages associated with each term:

```go-html-template {file="layouts/taxonomy.html"}
{{ define "main" }}
  <h1>{{ .Title }}</h1>
  {{ .Content }}
  {{ range .Data.Terms.ByCount }}
    <h2><a href="{{ .Page.RelPermalink }}">{{ .Page.LinkTitle }}</a> ({{ .Count }})</h2>
  {{ end }}
{{ end }}
```

### Term

A _term_ template renders a list of pages associated with a [term](g).

For example, Hugo applies a _base_ template to the _term_ template below, then renders the page title, page content, and a list of pages associated with the current term.

```go-html-template {file="layouts/term.html"}
{{ define "main" }}
  <h1>{{ .Title }}</h1>
  {{ .Content }}
  {{ range .Pages }}
    <h2><a href="{{ .RelPermalink }}">{{ .LinkTitle }}</a></h2>
  {{ end }}
{{ end }}
```

{{% include "/_common/filter-sort-group.md" %}}

Within a _term_ template, the [`Data`][] object provides the [term-specific methods][] `Singular`, `Plural`, and `Term`.

## Standard layout

Use these templates as fallbacks for the [page kind](#page-kind) templates. If a template for the page kind does not exist, Hugo looks for a _single_ or _list_ template, then an _all_ template.

### Single

A _single_ template is a fallback for a _page_ template. If a _page_ template does not exist, Hugo looks for a _single_ template instead.

For example, Hugo applies a _base_ template to the _single_ template below, then renders the page title and page content.

```go-html-template {file="layouts/single.html"}
{{ define "main" }}
  <h1>{{ .Title }}</h1>
  {{ .Content }}
{{ end }}
```

### List

A _list_ template is a fallback for [home](#home), [section](#section), [taxonomy](#taxonomy), and [term](#term) templates. If one of these template types does not exist, Hugo looks for a _list_ template instead.

For example, Hugo applies a _base_ template to the _list_ template below, then renders the page title, page content, and a list of pages.

```go-html-template {file="layouts/list.html"}
{{ define "main" }}
  <h1>{{ .Title }}</h1>
  {{ .Content }}
  {{ range .Pages }}
    <h2><a href="{{ .RelPermalink }}">{{ .LinkTitle }}</a></h2>
  {{ end }}
{{ end }}
```

### All

An _all_ template is a fallback for [home](#home), [page](#page), [section](#section), [taxonomy](#taxonomy), [term](#term), [single](#single), and [list](#list) templates. If one of these template types does not exist, Hugo looks for an _all_ template instead.

For example, Hugo applies a _base_ template to the _all_ template below, then conditionally renders a page based on its page kind.

```go-html-template {file="layouts/all.html"}
{{ define "main" }}
  {{ if eq .Kind "home" }}
    {{ .Content }}
    {{ range site.RegularPages }}
      <h2><a href="{{ .RelPermalink }}">{{ .LinkTitle }}</a></h2>
    {{ end }}
  {{ else if eq .Kind "page" }}
    <h1>{{ .Title }}</h1>
    {{ .Content }}
  {{ else if in (slice "section" "taxonomy" "term") .Kind }}
    <h1>{{ .Title }}</h1>
    {{ .Content }}
    {{ range .Pages }}
      <h2><a href="{{ .RelPermalink }}">{{ .LinkTitle }}</a></h2>
    {{ end }}
  {{ else }}
    {{ errorf "Unsupported page kind: %s" .Kind }}
  {{ end }}
{{ end }}
```

## Partial

Use a _partial_ template to render a component of your site, or to return a value.

For example, the _partial_ template below renders copyright information:

```go-html-template {file="layouts/_partials/footer.html"}
<p>Copyright {{ now.Year }}. All rights reserved.</p>
```

Execute the _partial_ template by calling the [`partials.Include`][] or [`partials.IncludeCached`][] function, optionally passing context as the second argument:

```go-html-template {file="layouts/baseof.html"}
{{ partial "footer.html" . }}
```

Unlike other template types, Hugo selects a _partial_ template based on the name you pass to the function, not on the current page, as described in the [partial template lookup][] rules.

## Inline partial

You can also define a _partial_ template inline within another template. Hugo registers inline _partial_ templates globally, so you can call one from any template. Give each inline _partial_ template a unique name to prevent conflicts.

```go-html-template
Value: {{ partial "my-inline-partial.html" . }}

{{ define "_partials/my-inline-partial.html" }}
  {{ $value := 32 }}
  {{ return $value }}
{{ end }}
```

## View

A _view_ template is similar to a _partial_ template. Execute it by calling the [`Render`][] method on a `Page` object. The table below compares the two.

{{% include "/_common/render-vs-partial.md" %}}

For example, Hugo applies a _base_ template to the _home_ template below, then renders the page content and a card component for each page within the `films` section of your site.

```go-html-template {file="layouts/home.html"}
{{ define "main" }}
  {{ .Content }}
  <ul>
    {{ range where site.RegularPages "Section" "films" }}
      {{ .Render "_views/card" }}
    {{ end }}
  </ul>
{{ end }}
```

```go-html-template {file="layouts/films/_views/card.html"}
<div class="card">
  <h2><a href="{{ .RelPermalink }}">{{ .LinkTitle }}</a></h2>
  {{ .Summary }}
</div>
```

See the [`Render`][] method documentation for guidance on naming and organizing _view_ templates.

## Build hook

{{< new-in 0.173.0 />}}

A _build hook_ template runs during Hugo's build pipeline to supply computed data or perform build-time logic, communicating back to Hugo using the `return` statement.

For example, the _build hook_ template below attaches custom metadata to pages in the search index.

```go-html-template {file="layouts/_build/search-meta.html"}
{{ return (dict "updated" (.Lastmod.Format "2006-01-02")) }}
```

Learn more about [build hook templates][].

## Render hook

A _render hook_ template overrides the conversion of Markdown to HTML.

For example, the _render hook_ template below adds an anchor link to the right of each heading.

```go-html-template {file="layouts/_markup/render-heading.html"}
<h{{ .Level }} id="{{ .Anchor }}" {{- with .Attributes.class }} class="{{ . }}" {{- end }}>
  {{ .Text }}
  <a href="#{{ .Anchor }}">#</a>
</h{{ .Level }}>
```

Learn more about [render hook templates][].

## Shortcode

Use a _shortcode_ template to render a component of your site. Unlike _partial_ or _view_ templates, you call _shortcode_ templates from content pages.

For example, the _shortcode_ template below renders an audio element from a [global resource](g).

```go-html-template {file="layouts/_shortcodes/audio.html"}
{{ with resources.Get (.Get "src") }}
  <audio controls preload="auto" src="{{ .RelPermalink }}"></audio>
{{ end }}
```

Then call the shortcode from a content page:

```md {file="content/example.md"}
{{</* audio src=/audio/test.mp3 */>}}
```

Learn more about [shortcode templates][].

## Inline shortcode

You can also define a _shortcode_ template inline within content. Hugo's security model trusts template authors but not content authors, so Hugo disables inline shortcodes by default. To enable them, set [`enableInlineShortcodes`][] to `true` in your project configuration.

```md {file="content/example.md"}
Today is
{{</* date.inline ":date_medium" */>}}
  {{- now | time.Format (.Get 0) -}}
{{</* /date.inline */>}}.
```

Learn more about [inline shortcodes][].

## Other

Use other specialized templates to create these files:

- [Sitemaps][]
- [RSS feeds][]
- [404 error pages][]
- [robots.txt files][]

[404 error pages]: /templates/404/
[RSS feeds]: /templates/rss/
[Sitemaps]: /templates/sitemap/
[`Alphabetical`]: /methods/taxonomy/alphabetical/
[`ByCount`]: /methods/taxonomy/bycount/
[`Data`]: /methods/page/data/
[`Render`]: /methods/page/render/
[`Terms`]: /methods/page/data/#terms
[`block`]: /functions/go-template/block/
[`define`]: /functions/go-template/define/
[`enableInlineShortcodes`]: /configuration/security/#enableinlineshortcodes
[`partials.IncludeCached`]: /functions/partials/includecached/
[`partials.Include`]: /functions/partials/include/
[build hook templates]: /build-hooks/
[inline shortcodes]: /content-management/shortcodes/#inline
[partial template lookup]: /templates/lookup-order/#partial-templates
[render hook templates]: /render-hooks/
[robots.txt files]: /templates/robots/
[shortcode templates]: /templates/shortcode/
[taxonomy-specific methods]: /methods/page/data/#in-a-taxonomy-template
[template comments]: /templates/introduction/#comments
[template lookup order]: /templates/lookup-order/
[term-specific methods]: /methods/page/data/#in-a-term-template
