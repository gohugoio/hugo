---
title: Reference pages
description: Follow these conventions when writing function, method, shortcode, render hook, and configuration pages.
weight: 40
---

Reference pages are information-oriented technical descriptions of Hugo's components and how to use them, such as commands, settings, functions, and methods. Readers consult reference pages while they work instead of reading them from start to finish, so describe each component accurately, completely, and consistently. Describe how something behaves, and use examples to illustrate its usage, but leave task instructions to guide pages and background explanations to concept pages.

The types of reference pages described below follow specific conventions for the front matter description and the page structure. Other reference pages do not have a prescribed structure. Follow the [writing style][] guidelines, and use similar existing pages as a model.

## Data types

Data types appear in the `returnType` front matter field, in parentheses at the beginning of a description, and in tables that describe properties. Use Go type notation for scalar types and slices of scalars, such as `string`, `int`, `float64`, `[]string`, and `[][]string`. Use `map` for a map, and `slice` for a slice of maps, describing its elements in the description. Use `any` only when a value can be of any type. When a value accepts a fixed set of types, list them, such as (`bool` or `string`). Use "array" only to describe TOML, YAML, or JSON syntax, such as the array form of a setting.

In the `returnType` field, use the data type that the [`fmt.Printf`][] function prints with the `%T` verb, with these exceptions:

- If the value is an internal implementation of a Hugo interface, use the interface, such as `page.Page` instead of `hugolib.pageState`, or `page.Site` instead of `page.siteWrapper`.
- If the data type depends on the arguments, use `any`, or `[]any` for a slice, unless the function or method returns a predictable data type, such as `page.Pages` or `time.Time`.
- Omit the pointer prefix, such as `hstore.Scratch` instead of `*hstore.Scratch`.
- Use `map` for a map, as described above, except for named map types such as `hmaps.Params`.
- If the function or method does not return a value, or returns only an error, leave the field empty.

Add each Hugo object that readers commonly use to the table of Hugo objects on the data types page.

Use `float64` for every floating-point value, not `float` or `float32`, even if Hugo uses another floating-point type internally. Do not list `int` as an alternative to `float64`. Hugo converts an integer to a floating-point number where one is expected, as described on the [data types page][].

Describe the data type that an argument is meant to accept, not every data type that Hugo converts to it. Do not say that an `int` argument accepts a `float64`, `string`, `bool`, or `nil`, even if Hugo converts the value without an error.

Do not describe an input that readers are unlikely to pass, whether Hugo converts it or rejects it, such as a string or a number passed where a page is expected. Mention a failure only when readers are likely to make the mistake, such as passing a duration string like `"1h"` where a `time.Duration` value is expected.

No → (`int`) The maximum number of entries to return. You can also pass a floating-point number without a fractional part, such as `2.0`.\
Yes → (`int`) The maximum number of entries to return.

No → If the given page is not in the page collection, the method returns `-1`. Passing a value that is not a `Page` object, such as a string or a number, causes the build to fail.\
Yes → If the given page is not in the page collection, the method returns `-1`.

## Caching

Mention that Hugo caches a result only when the cache affects what readers do or what they get. Mention a cache when:

- The cache persists across builds, such as a file cache.
- Readers can configure or clear the cache. Link to the setting.
- The cache changes the output, such as when later calls return the first result or have no effect.
- The cache affects which function, method, or approach readers choose.

Do not mention a cache that only avoids repeating work within a single build, such as the cache that Hugo uses to sort a page collection.

## Function and method pages

Function and method pages are reference pages that describe Hugo's template functions and the methods available on Hugo's objects. They follow specific conventions for the front matter description and the page structure.

### Descriptions {#function-and-method-descriptions}

For function and method pages, start the front matter `description` with "Returns" to describe the value returned, or with "Reports whether" if the returned value is a boolean. If a function or method is used primarily for its side effects, describe the action it performs instead, using third-person present tense. For example:

- `Returns a slice containing the elements after the first N elements of the given slice.`
- `Reports whether the given page is in the given section.`
- `Logs a WARNING from a template.`

Use "given" to refer to the object on which a method is called, such as "the given page," "the given pager," or "the given site." Use "current page" or "current site" only to refer to the page or site being rendered, such as in an example that calls a method on the dot (`.`) or on the result of the global `site` function.

No → `Returns the last modification date of the current page.`\
Yes → `Returns the last modification date of the given page.`

### Structure {#function-and-method-structure}

Structure the body of a function or method reference page with these level 2 headings, in this order:

1. `## Usage`: Required. Prose describing behavior, return value, and edge cases.
1. `## Arguments`: Optional. A definition list describing the arguments.
1. `## Options`: Required if the signature includes `OPTIONS`, otherwise omit. A definition list describing each option.
1. `## Examples`: Required. Code blocks demonstrating the function or method.

Do not add other level 2 headings.

Open the `## Usage` section with a complete sentence that names the function or method by its canonical form, wrapped in backticks. Use the canonical form even when an alias exists.

No → The `eq` function reports whether the first argument is equal to any of the subsequent arguments.\
Yes → The `compare.Eq` function reports whether the first argument is equal to any of the subsequent arguments.

When naming a method, also name the type of the object on which it is called, wrapped in backticks. Write "object" after a Hugo type, such as `Page` or `Menu`, and "value" after a Go type, such as `time.Time` or `time.Duration`.

No → The `Limit` method returns the given menu, limited to the specified number of entries.\
Yes → The `Limit` method on a `Menu` object returns the given menu, limited to the specified number of entries.\
Yes → The `Hours` method on a `time.Duration` value returns the given duration as a floating-point number of hours.

This opening sentence typically overlaps with the front matter `description`. This is expected and intentional. Do not avoid or rephrase this overlap.

When prose names an argument placeholder taken verbatim from the function's signature, wrap it in backticks. This does not apply when the argument is described in plain English instead of by its placeholder name.

No → If CONTROL is truthy the function returns ARG1, otherwise it returns ARG2.\
Yes → If `CONTROL` is truthy the function returns `ARG1`, otherwise it returns `ARG2`.

Name an argument placeholder for what it means. Use `LIMIT` for a maximum, and describe it as "the maximum number of" the items. Use `N` for an exact count, and describe it as "the number of" the items.

No → `PAGES.Limit N` with the description "The number of pages to return."\
Yes → `PAGES.Limit LIMIT` with the description "The maximum number of pages to return."\
Yes → `collections.After N SLICE` with the description "The number of elements to skip."

Describe the return value within `## Usage` when the front matter `description` and `returnType` are not sufficient, such as when the value depends on the arguments or the returned object has methods that the reader needs. Do not create a separate heading for the return value.

Include `## Arguments` when an argument needs more than the `## Usage` prose to describe it. For example, include it when an argument accepts more than one data type, accepts a constrained set of values, or is optional with behavior that is not obvious when omitted. Otherwise, describe the arguments in the `## Usage` prose.

Under `## Arguments`, describe each argument in signature order using a definition list. Wrap each term in backticks, and begin each description with the data type in parentheses. If the page also includes `## Options`, describe the `OPTIONS` argument briefly and link to the `## Options` section. Use the same format to describe each option under `## Options`.

```md {file="content/example.md"}
## Arguments

`SLICE`
: (`slice`) The slice to filter.

`OPERATOR`
: (`string`) The comparison operator. Default is `eq`.

`OPTIONS`
: (`map`) See [options](#options).
```

Refer to each member of a returned object as a method, even if Go defines it as a field. The distinction does not change how readers use the object in a template, and many readers are not programmers. When readers need the methods of a returned object, introduce them in `## Usage` with "Use these methods on the `OBJECT` object:" followed by a definition list. Wrap each term in backticks, and begin each description with the data type in parentheses, followed by "Returns" or "Reports whether."

```md {file="content/example.md"}
Use these methods on the `DirFile` object:

`Dir`
: (`string`) Returns the directory component, including the final slash.

`File`
: (`string`) Returns the file name component.
```

Under `## Examples`, use one or more `go-html-template` code blocks to demonstrate the function or method. Call the documented function by its canonical form, and call any other function by its alias, as described in [code examples][].

Introduce each code block as described in [example lead-ins][]. Do not repeat the function's name in a lead-in:

````md {file="content/example.md"}
## Examples

```go-html-template
{{ compare.Eq 1 1 }} → true
{{ compare.Eq 1 2 }} → false
```

Comparing numbers of different types:

```go-html-template
{{ compare.Eq 1 1.0 }} → true
```
````

In code examples, the value after the arrow (`→`) is the value returned by the function or method. When an example shows how Hugo escapes the returned value, show the raw HTML output instead, and say so in the lead-in:

````md {file="content/example.md"}
Comparing `string` and `template.HTML` input, showing the raw HTML output:

```go-html-template
{{ "<b>Lilo &amp; Stitch</b>" | transform.Plainify }} → Lilo &amp;amp; Stitch
{{ "<b>Lilo &amp; Stitch</b>" | safeHTML | transform.Plainify }} → Lilo &amp; Stitch
```
````

## Shortcode pages

Shortcode pages are reference pages that describe Hugo's embedded shortcodes. They follow specific conventions for the front matter description and the page structure. To use a shortcode within this documentation, see [shortcodes][].

### Descriptions {#shortcode-descriptions}

For shortcode pages, write the front matter `description` in imperative present tense, naming the shortcode at the end. For example:

- `Insert a QR code into your content using the qr shortcode.`
- `Insert syntax-highlighted code into your content using the highlight shortcode.`

### Structure {#shortcode-structure}

Structure the body of a shortcode page with these level 2 headings, in this order:

1. `## Usage`: Required. Prose describing behavior, configuration, and edge cases.
1. `## Arguments`: Optional. A definition list describing the arguments.
1. `## Options`: Required if an argument accepts options, otherwise omit. A definition list describing each option.
1. `## Examples`: Required. Code blocks demonstrating the shortcode.

Do not add other level 2 headings. Place related topics, such as privacy settings or styling, under `## Usage`. If `## Usage` contains two or more such topics, give each topic a level 3 heading. If it contains only one, do not add a heading, because a single subsection violates the [section heading][] rules.

Open the `## Usage` section with a complete sentence that names the shortcode, wrapped in backticks. For example: "The `qr` shortcode encodes the given text into a QR code and renders the resulting image." Callouts, such as a note that the shortcode is obsolete, belong within `## Usage`, not before it. End the `## Usage` section with a tip describing how to override the embedded shortcode.

Under `## Arguments`, state in prose whether the shortcode accepts positional arguments, named arguments, or both. If it accepts both, add "Do not mix positional and named arguments." Then describe each argument using a definition list: list positional arguments in order, then named arguments alphabetically. Wrap each term in backticks, and begin each description with the data type in parentheses.

Under `## Examples`, show each shortcode call in an `md` code block with the `file` attribute set to `content/example.md`, escaping the call as described in [escaping shortcode syntax][]. Follow each call with its result, using one of these lead-ins:

- If the shortcode renders visible content, such as an image, a video, or highlighted code, follow the call with "Your browser displays this:" and the same call, unescaped, so that the page displays the result.
- Otherwise, follow the call with "Hugo renders this to:" and an `html` code block showing the output.

Introduce each example as described in [example lead-ins][].

## Render hook pages

Render hook pages are reference pages that describe each type of Markdown render hook. They follow specific conventions for the front matter description and the page structure. A separate page explains how render hooks work, how Hugo selects them, and how the `Page` and `PageInner` methods differ. Do not repeat that material on the page for each render hook. Link to it instead.

### Descriptions {#render-hook-descriptions}

For render hook pages, write the front matter `description` in imperative present tense, using this pattern: "Create ELEMENT render hook templates to override the rendering of Markdown ELEMENTS to HTML." For example:

- `Create link render hook templates to override the rendering of Markdown links to HTML.`
- `Create table render hook templates to override the rendering of Markdown tables to HTML.`

### Structure {#render-hook-structure}

Structure the body of a render hook page with these level 2 headings, in this order:

1. `## Usage`: Required. Prose describing the Markdown syntax that the render hook renders, and any configuration that the syntax requires.
1. `## Context`: Required. A definition list describing the template context.
1. `## Template selection`: Required. A summary of the template name and the type identifiers that the render hook accepts.
1. `## Embedded render hook`: Required if Hugo includes an embedded render hook for the element, otherwise omit. Prose describing what the embedded render hook does and when Hugo uses it.
1. `## Examples`: Required. Code blocks demonstrating the render hook.

Do not add other level 2 headings. If `## Usage` contains two or more topics, such as basic and extended syntax, give each topic a level 3 heading.

Open the `## Usage` section with a complete sentence that names the render hook and links to the page that explains render hooks. For example: "A link render hook is a Markdown render hook that overrides the conversion of Markdown links to HTML," with "Markdown render hook" as the link text.

Under `## Context`, introduce the list with "ELEMENT render hook templates receive the following [context](g):" and describe each method alphabetically using a definition list. Wrap each term in backticks, and begin each description with the data type in parentheses. Describe `PageInner` with the same sentence on every page, linking to the explanation of `Page` and `PageInner` for details. When the context includes nested objects, such as table cells, describe their methods within `## Context`, introduced with "Use these methods on each OBJECT:".

Under `## Template selection`, name the template file, state that Hugo selects it using the [template lookup order][], and give an example that includes an output format identifier, such as `render-link.rss.xml`. If the render hook accepts a type in the file name, such as `render-codeblock-mermaid.html`, state that Hugo falls back to the base template for all other types, and show a type-specific template alongside the base template in a `tree` code block. Do not repeat the lookup rules.

End the `## Embedded render hook` section with a tip describing how to override the embedded render hook. For example: "To override Hugo's embedded link render hook, copy the source code to a file with the same name in the `layouts/_markup` directory." Link "source code" to the embedded template using the [`eturl`][] shortcode. If a configuration setting can prevent the override, say so in the tip.

Under `## Examples`, open with a template that reproduces Hugo's default rendering of the element, if possible, introduced with "To create a render hook that does the same thing:". Place each template in a `go-html-template` code block with the `file` attribute set to the template path and the `copy` attribute set to `true`. Introduce each subsequent example with a short lead-in that begins with "To" and ends with a colon, such as "To render standalone images within `figure` elements:". If you cannot reproduce the default rendering, introduce the first example as described in [example lead-ins][].

## Configuration pages

Configuration pages are reference pages that describe Hugo's configuration settings. Each configuration category, such as `build` or `markup`, has its own page. A separate page lists every top-level key. Configuration category pages and the all settings page follow specific conventions for the front matter description and the page structure. The introduction to the configuration section is a concept page, and these conventions do not apply to it.

### Descriptions {#configuration-descriptions}

For configuration category pages, write the front matter `description` in imperative present tense, beginning with "Configure" and describing what the settings control. Do not repeat the title. For example:

No → `Configure file caches.`\
Yes → `Configure the file caches that Hugo uses to store data between builds.`

For the all settings page, write the front matter `description` as a noun phrase that describes the page: `The complete list of Hugo configuration settings.`

### Structure {#configuration-structure}

Structure the body of a configuration category page with these level 2 headings, in this order:

1. `## Usage`: Required. Prose describing what the category controls, its scope, and where to define it.
1. `## Base settings`: Optional. A definition list describing the general settings that control the category, such as `defaultContentLanguage`.
1. `## Settings`: Required unless the category has no predefined keys, such as `params`, or its keys are described in topic sections, such as the map form, array form, and `target` sections of the cascade and permalinks pages. The default configuration followed by a definition list describing each key, and a level 3 section for each nested key that has its own default configuration or several settings of its own.
1. Topic sections: Optional. Behavior that does not fit in the sections above, such as evaluation rules or sort order. Use a heading that describes the content.
1. `## Examples`: Optional. Examples that combine several settings or show a complete configuration.

Do not add other level 2 headings. When related pages share a topic section, use the same heading on each page, such as `## Map form`, `## Array form`, and `## Target` on the cascade and permalinks pages. Use these headings for common topics:

- `## Tokens`: A definition list of the tokens that a setting accepts, introduced with a sentence that names the setting, such as "Use these tokens in the `dir` setting:". Do not include a data type in the description of a token.
- `## Sort order`
- `## Environment variables`
- `## Template selection`, as described in [section headings][]

Do not add a section that describes how to define the settings of a category separately for each language. The languages page describes localized settings and lists the settings that you can localize. If the category appears in that list, end the `## Usage` section with this sentence instead, linking to the localized settings section of the languages page:

```md {file="content/example.md"}
You can define these settings separately for each language, as described in [localized settings][].

[localized settings]: /configuration/languages/#localized-settings
```

Do not add sections that give step-by-step instructions to complete a task, such as creating a custom output format. Place task instructions on a guide page, and link to it.

Open the `## Usage` section with a complete sentence that names the top-level key, wrapped in backticks. Place glossary terms, scope callouts, and links to concept pages within `## Usage`. If the entire category is new, place the `new-in` shortcode on the first line of the page body, before the first heading.

Under `## Settings`, when the category or key has a default configuration, introduce it with "This is the default configuration:" followed by the `code-toggle` shortcode with the `config` argument. You may add a brief qualifier before the colon when it helps readers, such as "This is the default configuration, matching the table above:". Then describe each key alphabetically using a definition list. Wrap each term in backticks, begin each description with the data type in parentheses, and end it with the default value, such as "Default is `false`." Use a dotted term, such as `http.urls`, for a nested key that does not have its own section. Do not describe a key that has its own section, because each term and heading creates an anchor, and the duplicate anchor breaks links to the section. When the category contains entries that you name, such as languages or output formats, introduce the list with "Each ENTRY accepts these settings:".

Describe each data type as described in [data types](#data-types).

After the data type, begin the description of a boolean setting with "Whether to," such as "Whether to enable the extension." Begin the description of a setting that selects when something happens with "When to," and list its values, such as "When to use the embedded image render hook. One of `fallback`, `always`, or `never`." When a setting is deprecated, has no effect, or must warn readers before they use it, describe that instead.

List the valid values of a setting in a separate sentence that begins with "One of," such as "One of `lossy` or `lossless`." If you list only some of the valid values, write "Common values include" instead, and link to the complete list.

Under `## Base settings`, introduce the default values with "This is the default configuration:" followed by the `code-toggle` shortcode with the `file` argument. The base settings are root keys, so the `config` argument cannot render them.

Prefer the `config` argument, which renders the current default values. If the rendered configuration would include nested keys described in their own sections, and would be too long to read easily, you may write the default configuration by hand using the `file` argument instead. Use the values that Hugo uses by default.

When each key is a name that you choose, such as a page kind, a section name, or a media type, and each value is a single value or a slice rather than a map of settings, describe the keys and values in prose instead of a definition list.

Describe every key on the configuration page, even when another page also discusses the setting, so that readers do not have to leave the page to understand a setting. On other pages, such as the page for a shortcode or an embedded template, link to the setting on the configuration page instead of describing it.

If the setting has no default value, or if the default value is an empty string, an empty slice, or an empty map, omit the default value unless the empty value has a specific effect, such as disabling a feature. In that case, describe the effect instead.

If the default value is a slice or a map, or varies by entry, and the default configuration on the page shows it, omit the default value. These values are easier to read in the default configuration than in a sentence. Examples include the date sources on the front matter page and the `maxAge` value of each file cache. Do not add a sentence that only refers readers to the default configuration. If entries that you create have a default value, state it, such as "Default is `alternate` for output formats that you create." If the default configuration includes an entry whose values differ from the defaults of entries that you create, state the default for entries that you create, such as "Default is `false` for polling configurations that you define."

If Hugo replaces a value of `0` or an empty value with another value at build time, state the effective value before the default value, such as "If this value is `0s`, Hugo uses 500 milliseconds. Default is `0s`."

If a description continues after its first paragraph, such as with a list, a table, a code example, or a callout, end the first paragraph with the default value, and place the additional content in subsequent paragraphs.

Describe a deprecated key with two description lines: the `deprecated-in` shortcode, followed by a sentence that links to the replacement, such as ``Use the [`files`](#files) setting instead.`` Use the version number without a leading `v`. If the key has no replacement, describe its current behavior instead, such as "This setting has no effect."

When a definition list term repeats a term or heading elsewhere on the page, Hugo appends a numeric suffix to the `id` attribute of the later one, such as `#quality-1`. Hugo cannot assign a custom `id` attribute to a definition list term. Link to the suffixed `id` when necessary, and rely on the link checker to report broken links if the order changes. When a heading repeats a term, you may give the heading a custom `id` attribute, as described in [Markdown attributes][].

Describe each key of the category under `## Settings`, so that readers find every key in one section. Give each nested key that has its own default configuration or several settings of its own a level 3 section, after the definition list. Use the key name in sentence case as the heading, such as `### Build stats` or `### Mounts`. Give a key nested within such a key a level 4 section, such as `#### CSS` for the `minify.tdewolff.css` key. Under each nested key section, follow the same conventions as `## Settings`.

The markup page is an exception, because its nested keys are nested too deeply to fit within heading levels 2 through 4. On the markup page, use `## General settings` for the keys of the `markup` category itself, and give each nested key, such as `goldmark`, a level 2 section.

Under `## Examples`, do not repeat examples shown in earlier sections. Introduce each example as described in [example lead-ins][].

### All settings page

Structure the body of the page that lists every top-level key with these level 2 headings, in this order:

1. `## General settings`: Required. A definition list describing each top-level key that is not a configuration category.
1. `## Configuration categories`: Required. A definition list of configuration category keys, each linking to its category page.
1. Detail sections: Optional. More information about a general setting that needs more than its list entry, using the setting name in sentence case as the heading, such as `## Cache directory`.

Do not add other level 2 headings.

Under `## General settings`, describe each key alphabetically using a definition list. Wrap each term in backticks, begin each description with the data type in parentheses, and end it with the default value, following the default value conventions described in [structure](#configuration-structure). When a general setting has a detail section, link to that section from its description.

Under `## Configuration categories`, describe each key alphabetically using a definition list. Wrap each term in backticks, and write each description as `See [configure CATEGORY][].` Do not include the data type. The category page describes it.

When a general setting also appears under `## Base settings` on a category page, keep the two descriptions consistent. Follow the [shared content][] guidelines to decide whether to create a snippet.

[Markdown attributes]: /content-management/markdown-attributes/
[`eturl`]: /contribute/documentation/shortcodes/#eturl
[`fmt.Printf`]: /functions/fmt/printf/
[code examples]: /contribute/documentation/code-examples/
[data types page]: /quick-reference/data-types/#scalars
[escaping shortcode syntax]: /contribute/documentation/code-examples/#escaping-shortcode-syntax
[example lead-ins]: /contribute/documentation/code-examples/#example-lead-ins
[section heading]: /contribute/documentation/writing-style/#section-headings
[section headings]: /contribute/documentation/writing-style/#section-headings
[shared content]: /contribute/documentation/shortcodes/#shared-content
[shortcodes]: /contribute/documentation/shortcodes/
[template lookup order]: /templates/lookup-order/
[writing style]: /contribute/documentation/writing-style/
