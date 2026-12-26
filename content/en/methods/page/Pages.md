---
title: Pages
description: Returns a collection of regular pages within the given section, and section pages of immediate descendant sections.
params:
  functions_and_methods:
    returnType: page.Pages
    signatures: [PAGE.Pages]
  topics: [page collection]
---

## Usage

The `Pages` method on a `Page` object returns a collection of [regular pages](g) within the given [section](g), and [section pages](g) of immediate descendant sections, in the [default sort order](g). The pages in the collection depend on the [page kind](g) of the given page:

Page kind|Pages in the collection
:--|:--
`home`|Regular pages in the root of the `content` directory, and section pages of top-level sections
`section`|Regular pages within the section, and section pages of immediate descendant sections
`taxonomy`|[Term pages](g) within the taxonomy
`term`|Pages to which the term has been assigned
`page`|None

To get every page in the site, use the [`Pages`][site-pages] method on a `Site` object instead. To change the sort order or group the pages, use any of the `Pages` [sorting methods][] or [grouping methods][].

## Examples

These examples use this content structure. No page defines a weight, date, or title in front matter, so Hugo sorts the pages by path:

```tree
content/
├── lessons/
│   ├── lesson-1/
│   │   ├── _index.md
│   │   ├── part-1.md
│   │   └── part-2.md
│   ├── lesson-2/
│   │   ├── resources/
│   │   │   ├── task-list.md
│   │   │   └── worksheet.md
│   │   ├── _index.md
│   │   ├── part-1.md
│   │   └── part-2.md
│   ├── _index.md
│   ├── grading-policy.md
│   └── lesson-plan.md
├── _index.md
├── contact.md
└── legal.md
```

Rendering a list of links to the pages in the collection:

```go-html-template
{{ range .Pages }}
  <h2><a href="{{ .RelPermalink }}">{{ .LinkTitle }}</a></h2>
{{ end }}
```

On the home page, the collection contains these pages:

```text
contact.md
legal.md
lessons/_index.md
```

On the lessons page:

```text
lessons/grading-policy.md
lessons/lesson-1/_index.md
lessons/lesson-2/_index.md
lessons/lesson-plan.md
```

On the lesson-1 page:

```text
lessons/lesson-1/part-1.md
lessons/lesson-1/part-2.md
```

On the lesson-2 page, the collection includes the pages in the `resources` directory. That directory does not contain an `_index.md` file, so it is not a section, and its pages are part of the lesson-2 section:

```text
lessons/lesson-2/part-1.md
lessons/lesson-2/part-2.md
lessons/lesson-2/resources/task-list.md
lessons/lesson-2/resources/worksheet.md
```

Rendering the pages in the collection sorted by title:

```go-html-template
{{ range .Pages.ByTitle }}
  <h2><a href="{{ .RelPermalink }}">{{ .LinkTitle }}</a></h2>
{{ end }}
```

[grouping methods]: /quick-reference/page-collections/#group
[site-pages]: /methods/site/pages/
[sorting methods]: /quick-reference/page-collections/#sort
