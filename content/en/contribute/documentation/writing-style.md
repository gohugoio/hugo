---
title: Writing style
description: Follow these conventions for prose, Markdown, links, section headings, terminology, and callouts.
weight: 10
---

## Prose

Adhere to these writing style conventions.

- Prefer active voice and present tense.

  No → With Hugo you can build a static site.\
  Yes → Build a static site with Hugo.

  No → This will cause Hugo to generate HTML files in the `public` directory.\
  Yes → Hugo generates HTML files in the `public` directory.

- Use second person instead of third person.

  No → Users should exercise caution when deleting files.\
  Better → You must be cautious when deleting files.\
  Best → Be cautious when deleting files.

- Minimize adverbs.

  No → Hugo is extremely fast.\
  Yes → Hugo is fast.

- Introduce lists and code examples with a complete sentence, not a fragment. Avoid lead-ins that lack a subject or verb:

  No → To copy the repository:\
  Yes → Use the `git clone` command to copy the repository.

  Exception: within an `## Examples` section, use a short fragment to introduce each code block after the first, and to introduce the first code block of comparative examples. See [example lead-ins][].

- Use [Basic English][] where possible for a global audience.
- Prioritize current best practices over multiple options or historical information.
- Avoid parenthetical "e.g." expressions, em dashes, and semicolons.

  No → Use inline elements (e.g., `strong`, `em`) sparingly.\
  Yes → Use inline elements such as `strong` and `em` sparingly.

- Use a serial comma, also known as an Oxford comma, before the final "and" or "or" in a list of three or more items.

  No → Set the value to `auto`, `always` or `never`.\
  Yes → Set the value to `auto`, `always`, or `never`.

- Spell out units of measure in prose, and insert a space between the number and the unit. Hyphenate the measurement when it modifies a noun. Use abbreviations such as `px` only in code.

  No → Resize the image to 300px wide and add a 2 px border.\
  Yes → Resize the image to 300 pixels wide and add a 2-pixel border.

- Express a range of numbers as an [interval](g) in code format. For a closed interval, write "in the range" followed by the interval, or "typically in the range" for a suggested range that is not a limit. Do not link to the glossary term. For an open or half-open interval, name the interval type and link to the glossary term. In front matter descriptions, omit the code format.

  No → The value must be between 0 and 100.\
  Yes → The value must be in the range `[0, 100]`.\
  Yes → The gamma value, typically in the range `[0.5, 2]`.\
  Yes → ``Returns a number in the half-open [interval](g) `[0.0, 1.0)`.``

## Markdown

Adhere to these Markdown conventions:

- Use [ATX][] headings, not [setext][] headings. See [section headings](#section-headings) for the heading levels to use.
- Use [collapsed link references][] instead of full or shortcut references. For example:

  ```md {file="content/example.md"}
  This is a [link][].

  [link]: https://example.org
  ```

- Place link reference definitions at the end of the page, sorted with a case-sensitive line sort, such as the "Sort Lines Ascending, Case Sensitive" command in Visual Studio Code.

- When linking to another page on this site, set the link destination to the page's URL path, not its file path. Begin and end the path with a slash, and place any fragment after the trailing slash. For example:

  ```md {file="content/example.md"}
  See the [front matter][] and [aliases][] documentation.

  [front matter]: /content-management/front-matter/
  [aliases]: /content-management/front-matter/#aliases
  ```

- Use [inline links][] to link to fragments on the same page. For example:

  ```md {file="content/example.md"}
  This is a link to a [fragment](#fragment).
  ```

- Use inline links within the inner content of shortcodes such as `deprecated-in` and `new-in`, which you call using post-render notation. The inner content is rendered separately, so link reference definitions elsewhere on the page are not available to it.

- Use [fenced code blocks][] instead of [indented code blocks][].
- Use hyphens, not asterisks, for unordered [list items][].
- Prefix each ordered list item with `1.` instead of numbering the items sequentially.
- Do not use bold text for emphasis. If the information needs emphasis, consider a [callout](#callouts).
- Do not mix [raw HTML][] within Markdown.
- Do not use the `&nbsp;` HTML entity in prose to prevent line breaks. Use it only to fill an empty table cell.
- Do not use bold text in place of a heading or description term (`dt`).
- Do not use Hugo's `ref` or `relref` shortcodes.
- Do not use footnotes. Place the information in the text, or link to it within a sentence.
- Do not place a list immediately after a heading. Always precede it with a sentence.
- Remove consecutive blank lines.
- Remove trailing spaces.

## Links

Add a link only when readers are likely to need the destination to complete the task or understand the topic at hand. Every link invites readers to leave the page, so a page with fewer, well-chosen links is easier to follow.

Follow these guidelines when adding links:

- Link to a page, including a glossary term, once per page at its first occurrence. On reference pages, where readers often arrive at a fragment instead of the top of the page, you may link to it once per level 2 section. This guideline applies only to the links you write. Content inserted by a shortcode, such as a glossary definition inserted by the [`glossary-term`][] shortcode or a snippet inserted by the [`include`][] shortcode, may link to a page that you also link to.
- Do not link to common technologies and formats that readers already know, such as HTML, CSS, JSON, or Markdown, unless the link points to a specification that the text depends on.
- Write link text that describes the destination. Do not use "details," "here," "this page," or "this link" as link text.
- Do not place links in headings.
- Format all of the link text or none of it. Do not combine formatted text, such as code, bold, or italic, with unformatted text in the same link. Move the unformatted text outside the link, or remove the formatting.

  No → ``Call any of the [`Site` methods][] from any template.``\
  Yes → `Call any of the [Site methods][] from any template.`\
  Yes → ``Call the [`Site`][] method from any template.``

- Prefer linking within a sentence to adding a separate sentence that begins with "See."

  No → `Hugo can resize images. See [image processing][].`\
  Yes → `Hugo can [resize images][] when you build your project.`

- Link to primary sources, such as official documentation and specifications, instead of articles or blog posts.
- Do not link to related pages at the end of a page. The "See also" sidebar displays [related content][].

Choose links based on the type of page you are writing:

Tutorial
: A tutorial teaches through a series of steps that produce a working result. Link to prerequisites at the beginning and to next steps at the end. Do not link to other pages within the steps, because each link pulls readers out of the lesson.

Guide
: A guide gives goal-oriented directions to complete a specific task. Link to prerequisites, and to the reference entries for the settings, functions, and methods used in each step. Do not link to explanations that readers do not need to complete the task.

Concept
: A concept page explains how something works and why. Link to related concepts, and to the reference entries that the explanation depends on.

Reference
: A reference page describes Hugo's components, such as commands, settings, functions, and methods. Link to other reference entries, such as data types and related functions or settings. Link to a concept page for background instead of explaining the concept in the entry.

## Section headings

Do not use formatting, such as backticks, bold, or italic, in section headings.

- Use only heading levels 2 through 4. Do not use a level 1 heading, because Hugo renders the page title as the level 1 heading. Do not use a level 5 or level 6 heading. If the content needs more levels, divide it into separate sections or pages.
- Do not skip heading levels. For example, do not place a level 4 heading directly under a level 2 heading.
- Use sentence-style capitalization.
- Keep them concise.
- Do not create a single subsection under a section. Either add more subsections or remove the heading. This also applies to a single level 2 heading on an otherwise unheaded page: either add a second level 2 heading, or remove it and let the content flow as body text.
- Precede the first subheading under a heading with a sentence introducing the subsections, unless the heading text alone makes the subsections' purpose obvious.

Use these headings for sections that serve a common purpose across pages:

`## Template selection`
: Summarizes how Hugo selects a template for the feature described on the page, then links to the [template lookup order][] page. Do not repeat the lookup rules.

`## Override the embedded template`
: Describes how to replace an embedded template with a custom template. Use `## Override the embedded templates` when the section covers more than one embedded template. Link to the template lookup order page only when the template follows the lookup rules, such as RSS templates.

## File paths and names

Wrap directory names, file names, and file paths in backticks.

## Directory names

Refer to [component](g) directories by their names within the unified file system: the `archetypes`, `assets`, `content`, `data`, `i18n`, `layouts`, and `static` directories. Refer to the publish directory as the `public` directory. Mention the corresponding configuration setting, such as `contentDir` or `publishDir`, only when describing the setting itself.

When it does not matter where a file comes from, do not list its possible sources, such as the project, its mounts, or its modules. Refer to the component directory instead.

## Shortcode names

Wrap shortcode names in backticks. Link to the shortcode page using the name as the link text, not the word "shortcode":

```md {file="content/example.md"}
Use the [`highlight`][] shortcode to render syntax-highlighted code.

[`highlight`]: /shortcodes/highlight/
```

## Glossary

[Glossary][] terms are defined on individual pages, providing a central repository for definitions, though these pages are not directly linked from the site.

Definitions must be complete sentences, with the first sentence defining the term. Italicize the first occurrence of the term and the first occurrence of any referenced glossary terms for consistency.

Link to glossary terms using this syntax: `[term](g)`

Term lookups are case-insensitive, ignore formatting, and support singular and plural forms. For example, all of these variations link to the same glossary term:

```md {file="content/example.md"}
[global resource](g)
[Global Resource](g)
[Global Resources](g)
[`Global Resources`](g)
```

To link to a glossary term using another form of the term, such as `chaining` for `chain`, add that form to the `params.variants` field in the [front matter][] of the glossary entry.

Use the [`glossary-term`][] shortcode to insert a term definition:

```md {file="content/example.md"}
{{%/* glossary-term "global resource" */%}}
```

## Terminology

Link to glossary terms as described in [links](#links), and use terms consistently. Pay particular attention to:

- "client side" (noun), "client-side" (adjective)
- "command line" (noun), "command-line" (adjective)
- "Exif" (not "EXIF")
- "file name" (two words)
- "flag" (instead of "option" for command-line flags)
- "front matter" (two words, except when referring to the configuration key)
- "home page" (two words)
- "map" (instead of "dictionary")
- "Markdown" (capitalized)
- "multihost" (one word) and "single-host" (hyphenated), both lowercase, as in "a multihost project" or "a single-host project." Do not write "multilingual multihost," because every multihost project is multilingual. Write "multilingual single-host" only when the statement does not apply to a project with one language.
- "Node.js" (first mention per page), "Node" (subsequent mentions), "node" (for the executable), "npm" (always lowercase)
- "open source" (noun), "open-source" (adjective)
- "[post-render notation](g)" (for calls such as `{{</* foo */>}}`) and "[pre-render notation](g)" (for calls such as `{{%/* foo */%}}`)
- "print" (to write a value to the output, such as with an action like `{{ .Title }}`)
- "render" (to convert a template, page, or Markdown to output)
- "server side" (noun), "server-side" (adjective)
- "standalone" (noun or adjective)
- "stylesheet" (one word)
- "website" (one word)

Distinguish between a [project](g) and a [site](g). A project is the collection of files used to generate one or more sites, where each site is a unique combination of language, role, and version. Use "project" when referring to the project directory, the project configuration, or the build as a whole, such as "when building your project." Use "site" when referring to a single site, the `Site` object, or the website that you deploy and that visitors see, such as "deploy your site." Some configuration settings are site-specific, so "site configuration" is sometimes correct.

When the distinction is unclear, rewrite the sentence to name the specific thing instead, such as a directory, a file, or the build. If that is not practical, use "site."

No → The published site will have this structure:\
Yes → The `public` directory will have this structure:

No → Some templates are executed many times during a site build.\
Yes → Some templates are executed many times during a build.

When describing the [multidimensional content model][], follow these conventions:

- Use "dimension" to refer to language, version, or role. Use "content dimension" only when "dimension" alone would be unclear.
- Write "sites matrix" and "sites complements" in lowercase, preceded by an article, such as "a sites matrix" or "the sites complements." The plural of "sites matrix" is "sites matrices." Do not write "site matrix" or "site complements."
- Use "dimension matcher" for the value of each key within a sites matrix or sites complements, such as `'>= v2.0.0'`. Use "glob slice" only for settings that accept glob patterns without comparisons, such as the `files` setting of a mount.
- Use code formatting, such as `sites.matrix`, only when referring to the configuration key itself.

No → Define the site matrix in front matter.\
Yes → Define a sites matrix in front matter.

Use "[build artifacts](g)" when referring to the output of a build as a whole, such as "Hugo writes the build artifacts to the `public` directory." When referring to specific files or their contents, name them instead, such as "the rendered HTML files." Use "published site" only when referring to the deployed website.

Distinguish between a [module](g) and a [theme](g). A theme is a module that provides a complete set of components defining a site's layout, presentation, and behavior. Use "module" when a statement applies to any module, such as when describing templates, configuration merging, or mounts. Use "theme" only when a statement applies to themes specifically, such as when describing how to choose or install a theme, or the `theme` configuration setting.

Do not pair the terms, because pairing them implies that a theme is not a module.

No → If your project, modules, or themes define custom render hooks, Hugo uses those instead.\
Yes → If your project or its modules define custom render hooks, Hugo uses those instead.

When readers may not realize that a theme is a module, write "modules, including themes" at the first mention on the page. Use "module" after that.

Do not use "module" to refer to the project, even though you define project mounts under the `module` configuration key.

Use "[template](g)" when referring to a template, not "layout," even though templates reside in the `layouts` directory. Use "layout" only when referring to the `layouts` directory, the [`layout`][] front matter field, the [`Layout`][layout_method] method on a `Page` object, a date/time layout string, the custom layout and standard layout identifiers in a template's file name, or the visual arrangement of elements on a page.

No → Unless you provide a custom layout, Hugo uses its embedded alias template.\
Yes → Unless you provide a custom template, Hugo uses its embedded alias template.

Distinguish between a [field](g) and a [parameter](g). A field is a key that Hugo defines at the top level of front matter, such as `title` or `date`. A parameter is a key that you define under the `params` key, either in front matter or in the project configuration. Use "predefined field" when you need to contrast a field with a parameter, and use "page parameter" or "site parameter" when the context does not make clear which one you mean. Do not write "custom date" or "date parameter." Write "a date in a page parameter" instead.

Do not use "reserved field," "built-in field," or "standard field." Do not write "custom" or "user-defined" before "parameter," because every parameter is user-defined. Other uses of "custom," such as "custom template" or "custom output format," are fine. Do not refer to a parameter as a field, and do not use "parameter" to refer to a predefined field, such as `draft`, or a configuration setting, such as `baseURL`.

No → The `title` field is reserved, while `author` is a custom field.\
Yes → The `title` field is a predefined field, while `author` is a page parameter.

To define "page parameter," "site parameter," or "predefined field" at its first occurrence on a page, link to the glossary, such as `[page parameter](g)`. "Page parameter" and "site parameter" share one glossary entry, so link only the first one that appears. Link to the [list of fields][] or the [parameters section][] of the front matter page, or to the [site parameters][] page, only when readers need the list or the instructions there, such as when a setting accepts the name of a field or parameter.

## Products and executables

Distinguish between a product or project and its command-line executable.

- Can you buy it, download it, or read about it? It is a product or project: capitalize it and use plain text. For example: Hugo, Rclone, Docker.
- Can you run it, type it in a terminal, or install its package? It is a tool or executable: use lowercase and wrap it in backticks. For example: `hugo`, `rclone`, `docker`.

Context|Meaning|Example
:--|:--|:--
Product or project|The framework, website, or community|"Welcome to the Hugo community."
Documentation|The official guides or site|"Read the Rclone documentation."
CLI or binary|The command you run, or its path|"Run `hugo server` to preview your site."
Package|The software installed on a system|"Ensure `rclone` is installed."

## Go packages

Wrap Go package names in backticks, and follow each name with the word "package."

- Refer to a package in the Go standard library by its import path, preceded by "Go's."

  No → Hugo parses the template with the `html/template` package.\
  Yes → Hugo parses the template with Go's `html/template` package.

- Refer to a third-party package by its owner and repository name, omitting the host.

  No → Hugo uses the `chroma` Go package.\
  Yes → Hugo uses the `alecthomas/chroma` package.

Link to the package's repository. If readers need the type definitions, such as the fields and methods of a returned value, link to the package's documentation on pkg.go.dev instead.

## Template types

When you refer to a template type, italicize it:

```md {file="content/example.md"}
When creating a _taxonomy_ template, do this...
```

However, if the template type is also a link, do not italicize it to avoid distracting formatting:

```md {file="content/example.md"}
When creating a [taxonomy][] template, do this...
```

Do not italicize the template type in a title, heading, or front matter description.

## Callouts

Use callouts, also known as admonitions, to visually emphasize important information.

Use callouts sparingly. Before adding a callout, ask whether the information belongs in the surrounding prose. Do not use a callout to repeat information found elsewhere on the same page, and do not place two callouts next to each other.

Use one of these three callout types. The callout type is case-insensitive.

`note`
: Information that changes how something behaves, or that readers would otherwise miss.

`tip`
: Optional advice, such as a tool, a shortcut, or a better approach.

`warning`
: The risk of data loss, a security problem, a failed build, a deprecated feature, or output that is wrong or that changes from one build to the next without an error or warning.

```md {file="content/example.md"}
> [!NOTE]
> Hugo does not classify an HTTP response with status code 404 as an error.
```

> [!NOTE]
> Hugo does not classify an HTTP response with status code 404 as an error.

```md {file="content/example.md"}
> [!TIP]
> You can write and test your regular expression using regex101.com.
```

> [!TIP]
> You can write and test your regular expression using regex101.com.

```md {file="content/example.md"}
> [!WARNING]
> Setting `_merge` to `deep` removes the protection provided by the default merge strategy.
```

> [!WARNING]
> Setting `_merge` to `deep` removes the protection provided by the default merge strategy.

[ATX]: https://spec.commonmark.org/current/#atx-headings
[Basic English]: https://simple.wikipedia.org/wiki/Basic_English
[Glossary]: /quick-reference/glossary/
[`glossary-term`]: /contribute/documentation/shortcodes/#glossary-term
[`include`]: /contribute/documentation/shortcodes/#include
[`layout`]: /content-management/front-matter/#layout
[collapsed link references]: https://discourse.gohugo.io/t/55714
[example lead-ins]: /contribute/documentation/code-examples/#example-lead-ins
[fenced code blocks]: https://spec.commonmark.org/current/#fenced-code-blocks
[front matter]: /contribute/documentation/page-setup/#front-matter
[indented code blocks]: https://spec.commonmark.org/current/#indented-code-blocks
[inline links]: https://discourse.gohugo.io/t/55714
[layout_method]: /methods/page/layout/
[list items]: https://spec.commonmark.org/current/#list-items
[list of fields]: /content-management/front-matter/#fields
[multidimensional content model]: /content-management/content-dimensions/
[parameters section]: /content-management/front-matter/#parameters
[raw HTML]: https://spec.commonmark.org/current/#raw-html
[related content]: /contribute/documentation/page-setup/#related-content
[setext]: https://spec.commonmark.org/current/#setext-heading
[site parameters]: /configuration/params/
[template lookup order]: /templates/lookup-order/
