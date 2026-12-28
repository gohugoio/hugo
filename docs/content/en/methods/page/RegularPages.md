---
title: RegularPages
description: Returns a collection of regular pages within the given section.
params:
  functions_and_methods:
    returnType: page.Pages
    signatures: [PAGE.RegularPages]
  topics: [page collection]
---

## Usage

The `RegularPages` method on a `Page` object returns a collection of [regular pages](g) within the given [section](g), in the [default sort order](g). The pages in the collection depend on the [page kind](g) of the given page:

Page kind|Pages in the collection
:--|:--
`home`|Regular pages in the root of the `content` directory
`section`|Regular pages within the section
`taxonomy`|None
`term`|Regular pages to which the term has been assigned
`page`|None

To get every regular page in the site, use the [`RegularPages`][site-regularpages] method on a `Site` object instead. To change the sort order or group the pages, use any of the `Pages` [sorting methods][] or [grouping methods][].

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
{{ range .RegularPages }}
  <h2><a href="{{ .RelPermalink }}">{{ .LinkTitle }}</a></h2>
{{ end }}
```

On the home page, the collection contains these pages:

```text
contact.md
legal.md
```

On the lessons page:

```text
lessons/grading-policy.md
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
{{ range .RegularPages.ByTitle }}
  <h2><a href="{{ .RelPermalink }}">{{ .LinkTitle }}</a></h2>
{{ end }}
```

[grouping methods]: /quick-reference/page-collections/#group
[site-regularpages]: /methods/site/regularpages/
[sorting methods]: /quick-reference/page-collections/#sort
