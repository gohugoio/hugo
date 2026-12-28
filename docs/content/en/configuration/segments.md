---
title: Configure segments
linkTitle: Segments
description: Configure named subsets of pages that Hugo can render separately from the rest of your project.
---

## Usage

The `segments` key defines segments, each a subset of the pages in your project that Hugo can render separately from the rest.

Segmented rendering offers several advantages:

- Faster builds: Render large projects more efficiently.
- Rapid development: Render only the pages you are working on.
- Scheduled rebuilds: Render parts of your project at different frequencies. For example, render the home page and the news section every hour, and render the entire project once a week.
- Targeted output: Render specific output formats, such as JSON for search indexes.

To render one or more segments, list their names in the [`renderSegments`][] setting:

{{< code-toggle file=hugo >}}
renderSegments = ['segment1', 'segment2']
{{< /code-toggle >}}

You can also pass a comma-separated list of segment names to the `--renderSegments` flag when you build your project:

```sh
hugo build --renderSegments segment1,segment2
```

If you do not specify any segments, Hugo renders every page.

> [!NOTE]
> Segments control which pages Hugo renders, not which pages your templates can access. For example, when you render a segment, the `site.RegularPages` method still returns every regular page in the site, including pages outside the segment.

## Settings

Each segment accepts these settings:

`excludes`
: (`slice`) A slice of filters that select the pages to omit from the segment.

`includes`
: (`slice`) A slice of filters that select the pages to include in the segment. If you omit `includes`, the segment includes every page that it does not exclude.

Each filter contains one or more conditions, and each condition compares a page field to a [glob pattern](g). To negate a pattern, prefix it with an exclamation mark and a space, such as `! json`. Each filter accepts these settings:

`kind`
: (`string` or `[]string`) A glob pattern, or a slice of glob patterns, matching the [page kind](g), such as `{taxonomy,term}`.

`lang`
: {{< deprecated-in 0.153.0 />}}
: Use [`sites`](#sites) instead.

`output`
: (`string` or `[]string`) A glob pattern, or a slice of glob patterns, matching the [output format](g) of the page, such as `{html,json}`.

`path`
: (`string` or `[]string`) A glob pattern, or a slice of glob patterns, matching the page's [logical path](g), such as `{/books,/books/**}`.

`sites`
: {{< new-in 0.153.0 />}}
: (`map`) A map with a `matrix` key that defines the [sites matrix](g) to match.

## Evaluation rules

Hugo applies these rules to determine which pages to render:

- A page matches a filter if it matches every condition in the filter.
- A page matches the `includes` or `excludes` slice if it matches any filter in the slice.
- Hugo renders a page if it does not match the `excludes` slice, and either it matches the `includes` slice or the segment omits `includes`. If a page matches both slices, Hugo does not render it.
- When you render more than one segment, Hugo renders every page that belongs to any of the segments.

## Performance optimization

When an `excludes` filter contains only `output` and `sites` conditions, Hugo skips each output format and site that the filter matches without evaluating its pages. When you render more than one segment, Hugo skips an output format or site only if every segment excludes it. Hugo evaluates every other filter, including every `includes` filter, page by page. To render large projects faster, use `excludes` filters to omit output formats and sites.

These two segments render the same pages. The first segment is faster, because Hugo skips every output format other than `json`:

{{< code-toggle file=hugo >}}
[segments.segment1]
[[segments.segment1.excludes]]
output = '! json'
{{< /code-toggle >}}

The second segment is slower, because Hugo evaluates every page in every output format:

{{< code-toggle file=hugo >}}
[segments.segment2]
[[segments.segment2.includes]]
output = 'json'
{{< /code-toggle >}}

## Examples

<!--
To test the example below:

git clone --single-branch -b segmentation-test https://github.com/jmooring/hugo-testing segmentation-test
cd segmentation-test
rm -rf public/ && hugo build --renderSegments segment1 && tree public
-->

This example renders the English home page, the English taxonomy and term pages, and the English pages in the `books` section, omitting the RSS output format. Consider a project with this content structure:

```tree
content/
├── books/
│   ├── _index.en.md
│   ├── _index.nb.md
│   ├── _index.nn.md
│   ├── book-1.en.md
│   ├── book-1.nb.md
│   └── book-1.nn.md
├── films/
│   ├── _index.en.md
│   ├── _index.nb.md
│   ├── _index.nn.md
│   ├── film-1.en.md
│   ├── film-1.nb.md
│   └── film-1.nn.md
├── _index.en.md
├── _index.nb.md
└── _index.nn.md
```

This project configuration defines the segment:

{{< code-toggle file=hugo >}}
baseURL = 'https://example.org/'
defaultContentLanguage = 'en'
defaultContentLanguageInSubdir = true

[languages.en]
locale = 'en-US'
weight = 1

[languages.nb]
locale = 'nb-NO'
weight = 2

[languages.nn]
locale = 'nn-NO'
weight = 3

[segments.segment1]
[[segments.segment1.excludes]]
output = 'rss'
[[segments.segment1.excludes]]
[segments.segment1.excludes.sites.matrix]
languages = ['n*']
[[segments.segment1.includes]]
kind = '{home,taxonomy,term}'
[[segments.segment1.includes]]
path = '{/books,/books/**}'

[taxonomies]
tag = 'tags'
{{< /code-toggle >}}

Build the segment:

```sh
hugo build --renderSegments segment1
```

The `public` directory has this structure:

```tree
public/
├── en/
│   ├── books/
│   │   ├── book-1/
│   │   │   └── index.html
│   │   └── index.html
│   ├── tags/
│   │   ├── tag-a/
│   │   │   └── index.html
│   │   ├── tag-b/
│   │   │   └── index.html
│   │   └── index.html
│   └── index.html
└── index.html
```

[`renderSegments`]: /configuration/all/#rendersegments
