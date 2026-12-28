---
params:
  comment: Do not remove front matter.
---

Consider a project with this configuration:

{{< code-toggle file=hugo >}}
[taxonomies]
genre = 'genres'
author = 'authors'
{{< /code-toggle >}}

The project has this content structure, where the text after each arrow shows the `genres` assigned in front matter:

```tree
content/
├── books/
│   ├── and-then-there-were-none.md --> genres: suspense
│   ├── death-on-the-nile.md        --> genres: suspense
│   ├── jamaica-inn.md              --> genres: suspense, romance
│   └── pride-and-prejudice.md      --> genres: romance
└── _index.md
```

Use the [`Taxonomies`][] method on a `Site` object to get a `Taxonomy` object from any template:

```go-html-template
{{ $taxonomyObject := site.Taxonomies.genres }}
```

When rendering a _taxonomy_ template, you can also use the [`Terms`][] method on the value returned by the page's [`Data`][] method:

```go-html-template {file="layouts/taxonomy.html"}
{{ $taxonomyObject := .Data.Terms }}
```

[`Data`]: /methods/page/data/
[`Taxonomies`]: /methods/site/taxonomies/
[`Terms`]: /methods/page/data/#in-a-taxonomy-template
