---
title: Page setup
description: Configure front matter, section pages, redirects, and search indexing for documentation pages.
weight: 20
---

## Front matter

This site uses the front matter fields listed in the table below.

The `title` and `description` fields are required.

{{< code-toggle file=content/example.md fm=true >}}
title: The title
description: The description
{{< /code-toggle >}}

If quotation marks are required, prefer single quotes to double quotes when possible.

Field|Description|Required
:--|:--|:--
`title`|The page title|:heavy_check_mark:
`linkTitle`|A short version of the page title|&nbsp;
`description`|A complete sentence describing the page|:heavy_check_mark:
`keywords`|An array of search terms. See [search terms](#search-terms).|&nbsp;
`publishDate`|Applicable to news items: the publication date|&nbsp;
`params.alt_title`|An alternate title: used in the "See also" sidebar if provided|&nbsp;
`params.comment`|Applicable to shared content snippets: the only field, set to `Do not remove front matter.` See [shared content][].|&nbsp;
`params.functions_and_methods.aliases`|Applicable to function and method pages: an array of alias names|&nbsp;
`params.functions_and_methods.returnType`|Applicable to function and method pages: the data type returned|&nbsp;
`params.functions_and_methods.signatures`|Applicable to function and method pages: an array of signatures|&nbsp;
`params.hide_in_this_section`|Whether to hide the "in this section" panel|&nbsp;
`params.isFunctionOrMethod`|Reserved for use by the project configuration: set to `true` on function and method pages by a cascade. Do not set this field in front matter.|&nbsp;
`params.label`|Applicable to second-level section pages such as concepts, guides, references, and tutorials: a lowercase 3-letter code to identify the section, used in the `related` partial|&nbsp;
`params.minversion`|Applicable to the quick start page: the minimum Hugo version required|&nbsp;
`params.permalink`|Reserved for use by the news content adapter|&nbsp;
`params.reference`|Applicable to glossary entries: the URL of a page with additional information, either the logical path of a page on this site, optionally followed by a fragment, or an absolute URL|&nbsp;
`params.topics`|An array of topics used to identify related content. See [related content](#related-content).|&nbsp;
`params.show_publish_date`|Whether to show the `publishDate` when rendering the page|&nbsp;
`params.variants`|Applicable to glossary entries: an array of other forms of the term, in lowercase, that link to the entry, such as `chaining` for `chain`. Do not include singular and plural forms, which link to the entry automatically.|&nbsp;
`weight`|The page weight|&nbsp;
`aliases`|Previous URLs used to access this page|&nbsp;
`expiryDate`|The expiration date|&nbsp;

Use the `hugo new content` command to create a new page with the correct front matter. Hugo selects an archetype from the `archetypes` directory based on the top-level section, with dedicated archetypes for the `functions`, `methods`, and `news` sections. Specify the path relative to the `content/en` directory:

```sh
hugo new content functions/strings/ToUpper.md
```

To create a glossary entry, use the `--kind` flag to select the `glossary` archetype:

```sh
hugo new content --kind glossary quick-reference/glossary/page-kind.md
```

### Page titles

Do not use formatting, such as backticks, bold, or italic, in the `title` field in front matter.

- Use sentence-style capitalization.
- Keep them concise.

### Page descriptions

Do not use formatting, such as backticks, bold, or italic, in the `description` field in front matter.

When writing the page `description`, use imperative present tense when possible. For example:

{{< code-toggle file=content/en/functions/cast/_index.md fm=true >}}
title: Cast functions
description: Use these functions to cast a value from one data type to another.
{{< /code-toggle >}}

### Related content

When available, the "See also" sidebar displays related pages using Hugo's [related content][] feature, based on the `params.topics` field in front matter. To keep the topics consistent, the build validates each topic against `data/topics.yaml`. If a topic is not found, the build alerts you, and you must either change the topic or update the data file. This validation improves the quality of related content.

{{< code-toggle file=content/example.md fm=true >}}
title: Use modules
description: Use modules to manage the content, layout, presentation, and behavior of your site.
params:
  topics: [module,mount]
{{< /code-toggle >}}

If the title in the "See also" sidebar is ambiguous or the same as another page, you can define an alternate title in the front matter:

{{< code-toggle file=content/example.md fm=true >}}
title = 'Long descriptive title'
linkTitle = 'Short title'
[params]
alt_title = 'Whatever you want'
{{< /code-toggle >}}

Use of the alternate title is limited to the "See also" sidebar.

> [!NOTE]
> Think carefully before setting the `alt_title`. Use it only when necessary.

### Search terms

The search index includes the `keywords` field in front matter, and gives a match in this field more weight than a match in the description or content. Use the `keywords` field to add terms that readers might search for, but that do not appear in the title, such as abbreviations or other names for the subject of the page. Enter each term in lowercase. For example:

{{< code-toggle file=content/en/troubleshooting/faq.md fm=true >}}
title: Frequently asked questions
description: Find answers to the questions that new users ask most often.
keywords: [faq]
{{< /code-toggle >}}

The build does not validate these terms, and the "See also" sidebar does not use them. Do not repeat words from the title, because a match in the title already ranks the page higher.

## Section pages

A section page is the `_index.md` file in a section directory. Hugo renders each section page as a list of cards, one for each page in the section, and does not render the content of the file. Do not add content below the front matter of a section page, except an HTML comment for maintainers.

Place explanations of a section's topic on a [concept page][], and link to the concept page from the pages that depend on it. Do not create a page named `introduction.md` or `overview.md` in a section to explain its topic.

Do not set the `layout` field on a section page. The [glossary][] and the documentation style guide are exceptions: each section page sets `layout` to `single` to display content instead of cards. The search index does not include section pages by default, so each of these section pages also has a `search.includes` page matcher in the project configuration, as described in [search index](#search-index). If you add or remove such an exception, add or remove its page matcher as well.

## Redirects

When you move or rename a page, create a redirect from the old URL to the new URL so that existing links and bookmarks continue to work. When you delete a page, do not create a redirect unless another page covers the same topic. When you build the project, Hugo generates a `_redirects` file that Netlify uses to redirect visitors.

Create each redirect using either the `aliases` front matter field or the redirects data file, as described below. Both methods produce the same result.

> [!WARNING]
> Define each redirect in either the `aliases` front matter field or the redirects data file, but not both. The build fails if you define the same old URL more than once, or if an old URL is the URL of an existing page.

### Aliases

Add the old URL to the [`aliases`][] front matter field of the page that visitors should be redirected to. Begin each alias with a slash (`/`). For example:

{{< code-toggle file=content/en/section/new-name.md fm=true >}}
title: New name
aliases: [/section/old-name]
{{< /code-toggle >}}

Hugo redirects each alias to the page's URL. If you later move or rename the page, its aliases move with it.

### Data file

Add a record to the `assets/data/redirects.csv` file. For example:

```csv {file="assets/data/redirects.csv"}
"source","destination","date_added"
"/section/old-name","/section/new-name/","2026-10-10"
```

Each record has these fields:

`source`
: (`string`) The old URL. Begin the value with a slash (`/`) and omit the trailing slash. Otherwise, the build fails.

`destination`
: (`string`) The URL of the page that visitors should be redirected to. Begin and end the value with a slash (`/`). The build fails if the value does not begin and end with a slash, or if it is not the URL of an existing page.

`date_added`
: (`string`) The date you added the record, in `YYYY-MM-DD` format. Maintainers use this field to identify and remove aged redirects.

Keep the records sorted by `source`.

## Search index

The [search settings][] in the project configuration determine which pages appear in the search index. Hugo indexes each page that matches a page matcher in `search.includes`, unless the page also matches a page matcher in `search.excludes`. The project configuration includes every regular page, but no section pages, because a section page usually displays only a list of cards.

To add a page to the search index or remove it, edit the `search.includes` or `search.excludes` page matchers in `hugo.toml`. Set the `path` keyword to a [glob pattern](g) that matches the page's [logical path](g). For example, this setting adds a section page that displays content to the search index:

{{< code-toggle file=hugo >}}
[search]
  [[search.includes]]
    path = '/section'
{{< /code-toggle >}}

This setting removes a page from the search index:

{{< code-toggle file=hugo >}}
[search]
  [[search.excludes]]
    path = '/section/page-name'
{{< /code-toggle >}}

[`aliases`]: /content-management/front-matter/#aliases
[concept page]: /contribute/documentation/concept-pages/
[glossary]: /quick-reference/glossary/
[related content]: /content-management/related-content/
[search settings]: /configuration/search/
[shared content]: /contribute/documentation/shortcodes/#shared-content
