---
params:
  comment: Do not remove front matter.
---

Hugo determines the _next_ and _previous_ page from the page collection in its current order, without sorting it. The _previous_ page is the page after the given page in the collection, and the _next_ page is the page before it. The method returns `nil` when there is no page to return, such as when the given page is the first or last page in the collection, is not in the collection, or is `nil`.

Sort the page collection before calling the method. Consider a section with three regular pages, each with a different weight:

```tree
content/
├── pages/
│   ├── _index.md
│   ├── page-1.md   <-- front matter: weight = 10
│   ├── page-2.md   <-- front matter: weight = 20
│   └── page-3.md   <-- front matter: weight = 30
└── _index.md
```

When you sort the collection with `.CurrentSection.Pages.ByWeight`, on page-2 the `Prev` method returns page-3, and the `Next` method returns page-1. To reverse the meaning of _next_ and _previous_, chain the [`Reverse`][] method to the page collection.

## Examples

Sorting by weight:

```go-html-template {file="layouts/page.html"}
{{ $pages := .CurrentSection.Pages.ByWeight }}

{{ with $pages.Prev . }}
  <a href="{{ .RelPermalink }}">Previous</a>
{{ end }}

{{ with $pages.Next . }}
  <a href="{{ .RelPermalink }}">Next</a>
{{ end }}
```

Sorting by weight in reverse order:

```go-html-template {file="layouts/page.html"}
{{ $pages := .CurrentSection.Pages.ByWeight.Reverse }}

{{ with $pages.Prev . }}
  <a href="{{ .RelPermalink }}">Previous</a>
{{ end }}

{{ with $pages.Next . }}
  <a href="{{ .RelPermalink }}">Next</a>
{{ end }}
```

[`Reverse`]: /methods/pages/reverse/
