---
title: Fragments
description: Returns a data structure of the fragments in the given page.
params:
  functions_and_methods:
    returnType: tableofcontents.Fragments
    signatures: [PAGE.Fragments]
---

## Usage

The `Fragments` method on a `Page` object returns a data structure of the fragments in the page content. Use it to render a table of contents, or to inspect and validate the `id` attributes on the page.

In a URL, whether absolute or relative, the [fragment](g) links to an `id` attribute of an HTML element on the page.

```text
/articles/article-1#section-2
------------------- ---------
       path         fragment
```

When Hugo renders Markdown content, it assigns `id` attributes to these elements:

- Each [ATX][] and [setext][] heading, unless you set [`parser.autoHeadingID`][] to `false` in your project configuration.
- Each description term (`dt`), if you set [`parser.autoDefinitionTermID`][] to `true` in your project configuration.

To set the `id` attribute of a heading yourself, add a [Markdown attribute](g) to the heading. The `Fragments` object includes the `id` attributes that Hugo assigns and the `id` attributes that you set on headings. It does not include `id` attributes on other elements, such as elements in raw HTML or elements with block attributes. If a heading [render hook](g) renders a different `id` attribute, the `Fragments` object contains the `id` attribute that Hugo assigned, not the rendered one.

The `Fragments` object describes the page content rendered in the default scope. To get the fragments of content rendered in a named scope, use the [`Markup.Fragments`][] method on a `Page` object.

You can safely use the `Fragments` method within a render hook, even for the current page. Within a _shortcode_ template, use the `Fragments` method only if you call the shortcode using [post-render notation][]. If you call the shortcode using [pre-render notation][], Hugo includes the rendered shortcode when it creates the `Fragments` object, resulting in a circular loop.

Use these methods on the `Fragments` object:

`Headings`
: (`slice`) Returns a slice of maps, one for each top-level heading on the page. Each map contains the `ID`, `Level`, `Title`, and `Headings` keys, where `Headings` is a slice of maps for the next level of headings. The `Title` is an HTML string, such as ``The <code>foo</code> method``. To render the title, pass it through the [`safe.HTML`][] function.

  When a heading level is missing above a heading, Hugo inserts a placeholder map with an empty `ID` and `Title` at the missing level. For example, if the page content begins with a level 2 heading, the slice contains a single placeholder map, and the level 2 headings are within its `Headings` key. When you [walk](g) the data structure, skip each placeholder map but walk its `Headings`.

  ```go-html-template
  <pre>{{ debug.Dump .Fragments.Headings }}</pre>
  ```

`HeadingsMap`
: (`map`) Returns a map of the headings on the page, keyed by `id` attribute. Each value is a map with the same keys as each map in the `Headings` slice. If two or more headings have the same `id` attribute, the map contains the last one. The map does not contain headings without an `id` attribute.

  ```go-html-template
  {{ (index .Fragments.HeadingsMap "section-11").Title }} → Section 1.1
  ```

`Identifiers`
: (`[]string`) Returns a sorted slice of the `id` attributes of the headings and description terms on the page, including duplicates. Use these methods on the slice:

  `Contains`
  : (`bool`) Reports whether the slice contains the given `id` attribute. Use this method in a link render hook to validate fragments.

    ```go-html-template
    {{ .Fragments.Identifiers.Contains "section-2" }} → true
    ```

  `Count`
  : (`int`) Returns the number of times the given `id` attribute appears in the slice. Use this method to find duplicate `id` attributes.

    ```go-html-template
    {{ .Fragments.Identifiers.Count "section-2" }} → 1
    ```

`ToHTML`
: (`template.HTML`) Returns a table of contents as a nested list within a `nav` element, identical to the HTML returned by the [`TableOfContents`][] method. Takes three arguments: the start level (`int`), the end level (`int`), and whether to return an ordered list (`bool`). Set the end level to `-1` to include all levels below the start level. Use this method to set the levels or list type independently of the [table of contents settings][] in your project configuration.

  ```go-html-template
  {{ .Fragments.ToHTML 2 -1 false }}
  ```

## Examples

The examples below use this page content:

```md {file="content/example.md"}
## Section 1

### Section 1.1

### Section 1.2

## Section 2
```

This example renders an ordered list of the level 2 and level 3 headings:

```go-html-template
{{ .Fragments.ToHTML 2 3 true }}
```

Hugo renders this to:

```html
<nav id="TableOfContents">
  <ol>
    <li><a href="#section-1">Section 1</a>
      <ol>
        <li><a href="#section-11">Section 1.1</a></li>
        <li><a href="#section-12">Section 1.2</a></li>
      </ol>
    </li>
    <li><a href="#section-2">Section 2</a></li>
  </ol>
</nav>
```

Walking the `Headings` slice with a recursive partial template, skipping placeholder maps:

```go-html-template {file="layouts/_partials/toc.html" copy=true}
{{ range . }}
  {{ if .ID }}
    <li>
      <a href="#{{ .ID }}">{{ .Title | safeHTML }}</a>
      {{ with .Headings }}
        <ul>{{ partial "toc.html" . }}</ul>
      {{ end }}
    </li>
  {{ else }}
    {{ partial "toc.html" .Headings }}
  {{ end }}
{{ end }}
```

Calling the partial template:

```go-html-template
<nav>
  <ul>{{ partial "toc.html" .Fragments.Headings }}</ul>
</nav>
```

Logging a warning for each `id` attribute that appears more than once on the page:

```go-html-template
{{ range .Fragments.Identifiers | uniq }}
  {{ if gt ($.Fragments.Identifiers.Count .) 1 }}
    {{ warnf "The id attribute %q appears more than once in %s." . $.Path }}
  {{ end }}
{{ end }}
```

Logging a warning for each link to a fragment that does not exist on the same page:

```go-html-template {file="layouts/_markup/render-link.html" copy=true}
{{- $u := urls.Parse .Destination }}
{{- if and $u.Fragment (not $u.Host) (not $u.Path) }}
  {{- if not (.PageInner.Fragments.Identifiers.Contains $u.Fragment) }}
    {{- warnf "The fragment %q in %s does not exist." $u.Fragment .PageInner.Path }}
  {{- end }}
{{- end -}}
<a href="{{ .Destination | safeURL }}">{{ .Text }}</a>
{{- /* chomp trailing newline */ -}}
```

[ATX]: https://spec.commonmark.org/current/#atx-headings
[`Markup.Fragments`]: /methods/page/markup/#fragments
[`TableOfContents`]: /methods/page/tableofcontents/
[`parser.autoDefinitionTermID`]: /configuration/markup/#parserautodefinitiontermid
[`parser.autoHeadingID`]: /configuration/markup/#parserautoheadingid
[`safe.HTML`]: /functions/safe/html/
[post-render notation]: /content-management/shortcodes/#post-render-notation
[pre-render notation]: /content-management/shortcodes/#pre-render-notation
[setext]: https://spec.commonmark.org/current/#setext-headings
[table of contents settings]: /configuration/markup/#table-of-contents
