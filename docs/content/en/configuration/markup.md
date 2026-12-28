---
title: Configure markup
linkTitle: Markup
description: Configure the renderers that convert Markdown and other markup to HTML, along with syntax highlighting and the table of contents.
---

## Usage

The `markup` key controls how Hugo renders Markdown and other markup languages to HTML, including syntax highlighting and the table of contents.

Files ending with `.md`, `.mdown`, or `.markdown` are processed as Markdown, unless you've explicitly set a different format using the `markup` field in your front matter.

You can define these settings separately for each language, as described in [localized settings][].

## General settings

This is the default configuration, excluding the keys described in their own sections:

{{< code-toggle file=hugo >}}
[markup]
defaultMarkdownHandler = 'goldmark'
{{< /code-toggle >}}

`defaultMarkdownHandler`
: (`string`) The renderer to use for Markdown files. One of `asciidocext`, `goldmark`, `org`, `pandoc`, or `rst`. Default is `goldmark`.

  Value|Renderer
  :--|:--
  `asciidocext`|[AsciiDoc][]
  `goldmark`|[Goldmark][]
  `org`|[Emacs Org Mode][]
  `pandoc`|[Pandoc][]
  `rst`|[reStructuredText][]

  To use AsciiDoc, Pandoc, or reStructuredText you must install the relevant renderer and update your [security policy][].

> [!TIP]
> Unless you need a unique capability provided by one of the alternative Markdown handlers, use the default setting. Goldmark is fast, well maintained, conforms to the [CommonMark][] specification, and is compatible with [GitHub Flavored Markdown][] (GFM).

## Goldmark

Use the `goldmark` key to configure the Goldmark Markdown renderer. This is the default configuration:

{{< code-toggle config=markup.goldmark />}}

The following subsections describe the extensions and the other Goldmark settings.

### Extensions

Use the `extensions` key to enable, disable, and configure Goldmark extensions.

`definitionList`
: (`bool`) Whether to enable the [definition list][] extension. Default is `true`.

`linkify`
: (`bool`) Whether to enable the [autolink][] extension, which converts URLs and `www.` domains in text to links. Default is `true`.

`linkifyProtocol`
: (`string`) The protocol that the autolink extension adds to a `www.` domain without a protocol, such as `https://www.example.com` for `www.example.com`. Default is `https`.

`strikethrough`
: (`bool`) Whether to enable the [strikethrough][] extension, which renders text between double tildes, such as `~~foo~~`, as a `del` element. Default is `true`.

`table`
: (`bool`) Whether to enable the [table][] extension. Default is `true`.

`taskList`
: (`bool`) Whether to enable the [task list item][] extension, which renders list items that begin with `[ ]` or `[x]` as check boxes. Default is `true`.

The extensions described in the sections below have settings of their own.

#### CJK

The CJK extension improves the rendering of Chinese, Japanese, and Korean text. This is the default configuration:

{{< code-toggle config=markup.goldmark.extensions.cjk />}}

`eastAsianLineBreaks`
: (`bool`) Whether to remove a line break between two East Asian wide characters, instead of rendering it as a space. Applicable when `enable` is `true`. Default is `false`.

`eastAsianLineBreaksStyle`
: (`string`) Which line breaks to remove when `eastAsianLineBreaks` is `true`. One of `simple` or `css3draft`. Applicable when `enable` is `true`. Default is `simple`.

  - `simple`: Removes a line break only between two East Asian wide characters.
  - `css3draft`: Also removes a line break between an East Asian wide character and another character, following the [CSS text module][] draft.

`enable`
: (`bool`) Whether to enable the [CJK][] extension. Default is `false`.

`escapedSpace`
: (`bool`) Whether to remove a backslash (`\`) followed by a space, instead of rendering both characters. Use this to separate East Asian text from emphasis markers without adding a visible space. Applicable when `enable` is `true`. Default is `false`.

#### Extras

The [Extras][] extension renders [deleted text][], [inserted text][], [mark text][], [subscript][], and [superscript][] elements. This is the default configuration:

{{< code-toggle config=markup.goldmark.extensions.extras />}}

When you enable a setting, Hugo renders the Markdown syntax for that element as shown below:

Element       | Markdown  | Rendered
:-------------|:----------|:------------------
Deleted text  | `~~foo~~` | `<del>foo</del>`
Inserted text | `++bar++` | `<ins>bar</ins>`
Mark text     | `==baz==` | `<mark>baz</mark>`
Subscript     | `H~2~O`   | `H<sub>2</sub>O`
Superscript   | `1^st^`   | `1<sup>st</sup>`

`delete.enable`
: (`bool`) Whether to render text between double tildes, such as `~~foo~~`, as a `del` element. Default is `false`.

`insert.enable`
: (`bool`) Whether to render text between double plus signs, such as `++bar++`, as an `ins` element. Default is `false`.

`mark.enable`
: (`bool`) Whether to render text between double equals signs, such as `==baz==`, as a `mark` element. Default is `false`.

`subscript.enable`
: (`bool`) Whether to render text between single tildes, such as `~2~`, as a `sub` element. Default is `false`.

`superscript.enable`
: (`bool`) Whether to render text between carets, such as `^st^`, as a `sup` element. Default is `false`.

Both the Strikethrough extension and the "subscript" feature of the Extras extension use tildes, so they [conflict][]. If you enable the "subscript" feature, you must disable the Strikethrough extension:

{{< code-toggle file=hugo >}}
[markup.goldmark.extensions]
strikethrough = false

[markup.goldmark.extensions.extras.subscript]
enable = true
{{< /code-toggle >}}

If you still need to show deleted text after disabling the Strikethrough extension, enable the "deleted text" feature of the Extras extension:

{{< code-toggle file=hugo >}}
[markup.goldmark.extensions]
strikethrough = false

[markup.goldmark.extensions.extras.delete]
enable = true
{{< /code-toggle >}}

With this configuration, to format text as deleted, wrap it with double-tildes.

#### Footnote

The [footnote][] extension renders footnotes. This is the default configuration:

{{< code-toggle config=markup.goldmark.extensions.footnote />}}

`backlinkHTML`
: {{< new-in 0.151.0 />}}
: (`string`) The HTML to display at the end of a footnote that links back to the corresponding reference in the main text. Default is `&#x21a9;&#xfe0e;`, which renders as a return arrow.

`enable`
: {{< new-in 0.151.0 />}}
: (`bool`) Whether to enable the footnote extension. Default is `true`.

`enableAutoIDPrefix`
: {{< new-in 0.151.0 />}}
: (`bool`) Whether to prepend a unique prefix to footnote IDs, preventing clashes when multiple documents are rendered together. This prefix is unique to each [logical path](g), which means that the prefix is not unique across [dimensions](g) such as language. Default is `false`.

#### Passthrough

The [Passthrough][] extension preserves raw content between the delimiters you define, such as mathematical equations and expressions written in the LaTeX markup language, so that a JavaScript library or a [passthrough render hook][] can render it. See [mathematics in Markdown][] for details. This is the default configuration:

{{< code-toggle config=markup.goldmark.extensions.passthrough />}}

`delimiters.block`
: (`[][]string`) A slice of delimiter pairs for block passthrough elements, where each pair is a slice containing the opening and closing delimiter, such as `[['\[', '\]'], ['$$', '$$']]`.

`delimiters.inline`
: (`[][]string`) A slice of delimiter pairs for inline passthrough elements, using the same format as `delimiters.block`, such as `[['\(', '\)']]`.

`enable`
: (`bool`) Whether to enable the Passthrough extension. The extension preserves content only between the delimiters that you define. Default is `false`.

#### Typographer

The [Typographer][] extension replaces ASCII punctuation with typographic punctuation. This is the default configuration:

{{< code-toggle config=markup.goldmark.extensions.typographer />}}

Each setting other than `disable` is the replacement for the punctuation shown below. The replacement can be any text, such as an HTML entity or a character.

`apostrophe`
: (`string`) The replacement for an apostrophe (`'`) within a word, such as in `it's`. Default is `&rsquo;`.

`disable`
: (`bool`) Whether to disable the Typographer extension. Default is `false`.

`ellipsis`
: (`string`) The replacement for three periods (`...`). Default is `&hellip;`.

`emDash`
: (`string`) The replacement for three hyphens (`---`). Default is `&mdash;`.

`enDash`
: (`string`) The replacement for two hyphens (`--`). Default is `&ndash;`.

`leftAngleQuote`
: (`string`) The replacement for two less-than signs (`<<`). Default is `&laquo;`.

`leftDoubleQuote`
: (`string`) The replacement for an opening double quotation mark (`"`). Default is `&ldquo;`.

`leftSingleQuote`
: (`string`) The replacement for an opening single quotation mark (`'`). Default is `&lsquo;`.

`rightAngleQuote`
: (`string`) The replacement for two greater-than signs (`>>`). Default is `&raquo;`.

`rightDoubleQuote`
: (`string`) The replacement for a closing double quotation mark (`"`). Default is `&rdquo;`.

`rightSingleQuote`
: (`string`) The replacement for a closing single quotation mark (`'`). Default is `&rsquo;`.

### Other settings

These settings configure the Goldmark parser, renderer, and render hooks:

`duplicateResourceFiles`
: (`bool`) Whether to publish each shared page resource once per language and version on [single-host](g) projects. When `false`, Hugo publishes each [shared page resource][shared page resources] once per role, and uses the embedded link and image render hooks to resolve Markdown destinations to the copy in the same role. This setting applies only to Markdown content. Default is `false`.

`parser.attribute.block`
: (`bool`) Whether to enable [Markdown attributes][] for block elements. Default is `false`.

`parser.attribute.title`
: (`bool`) Whether to enable [Markdown attributes][] for headings. Default is `true`.

`parser.autoDefinitionTermID`
: {{< new-in 0.144.0 />}}
: (`bool`) Whether to automatically add `id` attributes to description list terms. When `true`, the `id` attribute of each `dt` element is accessible through the [`Fragments.Identifiers`][] method on a `Page` object. Default is `false`.

`parser.autoHeadingID`
: (`bool`) Whether to automatically add `id` attributes to headings, which are `h1` through `h6` elements. Default is `true`.

`parser.autoIDType`
: (`string`) The strategy used to automatically generate `id` attributes. One of `github`, `github-ascii`, or `blackfriday`. Default is `github`.

  - `github`: Generate GitHub-compatible `id` attributes.
  - `github-ascii`: Drop any non-ASCII characters after accent normalization.
  - `blackfriday`: Generate `id` attributes compatible with the Blackfriday Markdown renderer.

  This is also the strategy used by the [`urls.Anchorize`][] function.

`parser.wrapStandAloneImageWithinParagraph`
: (`bool`) Whether to wrap image elements without adjacent content within a `p` element when rendered. This is the default Markdown behavior. Set to `false` when using an [image render hook][] to render standalone images as `figure` elements. Default is `true`.

`renderer.hardWraps`
: (`bool`) Whether to replace newline characters within a paragraph with `br` elements. Default is `false`.

`renderer.unsafe`
: (`bool`) Whether to render raw HTML mixed within Markdown. This is unsafe unless the content is under your control. Default is `false`.

`renderer.xhtml`
: (`bool`) Whether to render XHTML instead of HTML, closing void elements with a slash, such as `<br />` instead of `<br>`. Default is `false`.

`renderHooks.image.enableDefault`
: {{< deprecated-in 0.148.0 />}}
: Use the [`renderHooks.image.useEmbedded`](#renderhooksimageuseembedded) setting instead.

`renderHooks.image.useEmbedded`
: {{< new-in 0.148.0 />}}
: (`string`) When to use the [embedded image render hook][]. One of `fallback`, `always`, or `never`. Default is `fallback`.

  {{< new-in 0.171.0 >}}
  The default value changed from `auto` to `fallback`. The `auto` value is an alias for `fallback`, kept for backward compatibility.
  {{< /new-in >}}

  - `fallback`: Use the embedded image render hook only if your project and its modules do not define custom image render hooks. Otherwise, Hugo uses the custom image render hooks.
  - `always`: Always use the embedded image render hook, even if your project or its modules define custom image render hooks.
  - `never`: Never use the embedded image render hook. If your project or its modules define custom image render hooks, Hugo uses those instead.

`renderHooks.link.enableDefault`
: {{< deprecated-in 0.148.0 />}}
: Use the [`renderHooks.link.useEmbedded`](#renderhookslinkuseembedded) setting instead.

`renderHooks.link.useEmbedded`
: {{< new-in 0.148.0 />}}
: (`string`) When to use the [embedded link render hook][]. One of `fallback`, `always`, or `never`. Default is `fallback`.

  {{< new-in 0.171.0 >}}
  The default value changed from `auto` to `fallback`. The `auto` value is an alias for `fallback`, kept for backward compatibility.
  {{< /new-in >}}

  - `fallback`: Use the embedded link render hook only if your project and its modules do not define custom link render hooks. Otherwise, Hugo uses the custom link render hooks.
  - `always`: Always use the embedded link render hook, even if your project or its modules define custom link render hooks.
  - `never`: Never use the embedded link render hook. If your project or its modules define custom link render hooks, Hugo uses those instead.

## AsciiDoc

Use the `asciidocExt` key to configure the AsciiDoc renderer. This is the default configuration:

{{< code-toggle config=markup.asciiDocExt />}}

### Settings {#settings-asciidoc}

`attributes`
: (`map`) A map of key-value pairs, each a document attribute. See Asciidoctor's [attributes][].

`backend`
: (`string`) The backend output file format. Default is `html5`.

`extensions`
: (`[]string`) A slice of enabled extensions, such as `asciidoctor-html5s`, `asciidoctor-bibtex`, or `asciidoctor-diagram`.

  > [!NOTE]
  > To mitigate security risks, entries in the `extensions` slice may not contain forward slashes (`/`), backslashes (`\`), or periods. Due to this restriction, extensions must be in Ruby's `$LOAD_PATH`.

`failureLevel`
: (`string`) The minimum logging level that triggers a non-zero exit code (failure). One of `warn` or `fatal`. Default is `fatal`.

`noHeaderOrFooter`
: (`bool`) Whether to output an embeddable document, which excludes the header, the footer, and everything outside the body of the document. Default is `true`.

`preserveTOC`
: (`bool`) Whether to preserve the table of contents (TOC) rendered by Asciidoctor. By default, to make the TOC compatible with existing themes, Hugo removes the TOC rendered by Asciidoctor. To render the TOC, use the [`TableOfContents`][] method on a `Page` object in your templates. Default is `false`.

`safeMode`
: (`string`) The safe mode level. One of `unsafe`, `safe`, `server`, or `secure`. Default is `unsafe`.

`sectionNumbers`
: (`bool`) Whether to number each section title. Default is `false`.

`trace`
: (`bool`) Whether to include backtrace information on errors. Default is `false`.

`verbose`
: (`bool`) Whether to verbosely print processing information and configuration file checks to stderr. Default is `false`.

`workingFolderCurrent`
: (`bool`) Whether to set the working directory to be the same as that of the AsciiDoc file being processed, allowing [includes][] to work with relative paths. Set to `true` to render diagrams with the [asciidoctor-diagram][] extension. Default is `false`.

This configuration uses the `asciidoctor-html5s` backend with the `asciidoctor-diagram` extension:

{{< code-toggle file=hugo >}}
[markup.asciidocExt]
backend = 'html5s'
extensions = ['asciidoctor-html5s','asciidoctor-diagram']
workingFolderCurrent = true
[markup.asciidocExt.attributes]
my-base-url = 'https://example.org/'
my-attribute-name = 'my value'
{{< /code-toggle >}}

### Syntax highlighting {#syntax-highlighting-asciidoc}

Follow the steps below to enable syntax highlighting.

Step 1
: Set the `source-highlighter` attribute in your project configuration. For example:

  {{< code-toggle file=hugo >}}
  [markup.asciidocExt.attributes]
  source-highlighter = 'rouge'
  {{< /code-toggle >}}

Step 2
: Generate the highlighter CSS. For example:

  ```sh
  rougify style monokai.sublime > assets/css/highlight.css
  ```

Step 3
: In your _base_ template add a link to the CSS file:

  ```go-html-template {file="layouts/baseof.html"}
  <head>
    {{ with resources.Get "css/highlight.css" }}
      <link rel="stylesheet" href="{{ .RelPermalink }}" integrity="{{ .Data.Integrity }}" crossorigin="anonymous">
    {{ end }}
  </head>
  ```

Step 4
: Add the code to be highlighted to your markup:

  ```text
  [#hello,go]
  ----
  package main

  import "fmt"

  func main() {
      fmt.Println("Hello, World!")
  }
  ----
  ```

## reStructuredText

Use the `rst` key to configure the reStructuredText renderer. This is the default configuration:

{{< code-toggle config=markup.rst />}}

### Settings {#settings-restructuredtext}

`syntaxHighlight`
: (`string`) The CSS class names that Docutils assigns to highlighted code. One of `long`, `short`, or `none`. Default is `long`.

  - `long`: Uses full Pygments token names, such as `keyword`.
  - `short`: Uses abbreviated Pygments token names, such as `k`. The CSS that the `pygmentize` command generates uses these names.
  - `none`: Disables syntax highlighting.

### Syntax highlighting {#syntax-highlighting-restructuredtext}

Follow the steps below to enable syntax highlighting.

Step 1
: Set `syntaxHighlight` to `short` in your project configuration.

  {{< code-toggle file=hugo >}}
  [markup.rst]
    syntaxHighlight = 'short'
  {{< /code-toggle >}}

Step 2
: Generate the highlighter CSS. For example:

  ```sh
  pygmentize -S monokai -f html > assets/css/highlight.css
  ```

Step 3
: In your _base_ template add a link to the CSS file:

  ```go-html-template {file="layouts/baseof.html"}
  <head>
    {{ with resources.Get "css/highlight.css" }}
      <link rel="stylesheet" href="{{ .RelPermalink }}" integrity="{{ .Data.Integrity }}" crossorigin="anonymous">
    {{ end }}
  </head>
  ```

Step 4
: Add the code to be highlighted to your markup:

  ```text
  .. code-block:: go

    package main

    import "fmt"

    func main() {
        fmt.Println("Hello, World!")
    }
  ```

## Highlight

Use the `highlight` key to configure syntax highlighting. These settings apply to fenced code blocks in Markdown, the embedded [`highlight`][] shortcode, the [`transform.Highlight`][] function, and the [`transform.HighlightCodeBlock`][] function. This is the default configuration:

{{< code-toggle config=markup.highlight />}}

{{% include "/_common/syntax-highlighting-options.md" %}}

## Table of contents

Use the `tableOfContents` key to configure the table of contents, applicable to Goldmark and Asciidoctor. This is the default configuration:

{{< code-toggle config=markup.tableOfContents />}}

`endLevel`
: (`int`) Hugo excludes heading levels greater than this value from the table of contents. For example, to exclude `h4`, `h5`, and `h6` elements from the table of contents, set this value to `3`. Default is `3`.

`ordered`
: (`bool`) Whether to generate an ordered list instead of an unordered list. Default is `false`.

`startLevel`
: (`int`) Hugo excludes heading levels less than this value from the table of contents. For example, to exclude `h1` elements from the table of contents, set this value to `2`. Default is `2`.

[AsciiDoc]: https://asciidoc.org/
[CJK]: https://github.com/yuin/goldmark?tab=readme-ov-file#cjk-extension
[CSS text module]: https://www.w3.org/TR/css-text-3/#line-break-transform
[CommonMark]: https://spec.commonmark.org/current/
[Emacs Org Mode]: https://orgmode.org/
[Extras]: https://github.com/gohugoio/hugo-goldmark-extensions?tab=readme-ov-file#extras-extension
[GitHub Flavored Markdown]: https://github.github.com/gfm/
[Goldmark]: https://github.com/yuin/goldmark/
[Markdown attributes]: /content-management/markdown-attributes/
[Pandoc]: https://pandoc.org/
[Passthrough]: https://github.com/gohugoio/hugo-goldmark-extensions?tab=readme-ov-file#passthrough-extension
[Typographer]: https://github.com/yuin/goldmark?tab=readme-ov-file#typographer-extension
[`Fragments.Identifiers`]: /methods/page/fragments/#identifiers
[`TableOfContents`]: /methods/page/tableofcontents/
[`highlight`]: /shortcodes/highlight/
[`transform.HighlightCodeBlock`]: /functions/transform/highlightcodeblock/
[`transform.Highlight`]: /functions/transform/highlight/
[`urls.Anchorize`]: /functions/urls/anchorize/
[asciidoctor-diagram]: https://docs.asciidoctor.org/diagram-extension/latest/
[attributes]: https://docs.asciidoctor.org/asciidoc/latest/syntax-quick-reference/#attributes-and-substitutions
[autolink]: https://github.github.com/gfm/#autolinks-extension-
[conflict]: https://github.com/gohugoio/hugo-goldmark-extensions/commit/4d4fcd022fe45a9b51483df001c9e5f4e632d5a9
[definition list]: https://michelf.ca/projects/php-markdown/extra/#def-list
[deleted text]: https://developer.mozilla.org/en-US/docs/Web/HTML/Reference/Elements/del
[embedded image render hook]: /render-hooks/images/#embedded-render-hook
[embedded link render hook]: /render-hooks/links/#embedded-render-hook
[footnote]: https://michelf.ca/projects/php-markdown/extra/#footnotes
[image render hook]: /render-hooks/images/
[includes]: https://docs.asciidoctor.org/asciidoc/latest/syntax-quick-reference/#includes
[inserted text]: https://developer.mozilla.org/en-US/docs/Web/HTML/Reference/Elements/ins
[localized settings]: /configuration/languages/#localized-settings
[mark text]: https://developer.mozilla.org/en-US/docs/Web/HTML/Reference/Elements/mark
[mathematics in Markdown]: /content-management/mathematics/
[passthrough render hook]: /render-hooks/passthrough/
[reStructuredText]: https://docutils.sourceforge.io/rst.html
[security policy]: /configuration/security/
[shared page resources]: /content-management/page-resources/#shared-page-resources
[strikethrough]: https://github.github.com/gfm/#strikethrough-extension-
[subscript]: https://developer.mozilla.org/en-US/docs/Web/HTML/Reference/Elements/sub
[superscript]: https://developer.mozilla.org/en-US/docs/Web/HTML/Reference/Elements/sup
[table]: https://github.github.com/gfm/#tables-extension-
[task list item]: https://github.github.com/gfm/#task-list-items-extension-
