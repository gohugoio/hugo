---
params:
  comment: Do not remove front matter.
---

Hugo determines the _next_ and _previous_ page from the regular pages in the site of the given page, sorted by the [default sort order](g).

{{% include "/_common/page-next-prev-direction.md" %}}

To reverse the meaning of _next_ and _previous_, set the [`nextPrevSortOrder`][] setting to `asc` in your project configuration.

Consider a project whose only regular pages are these three:

```tree
content/
├── pages/
│   ├── _index.md
│   ├── page-1.md   <-- front matter: weight = 10
│   ├── page-2.md   <-- front matter: weight = 20
│   └── page-3.md   <-- front matter: weight = 30
└── _index.md
```

On page-2, the `Prev` method returns page-3, and the `Next` method returns page-1.

## Examples

This template renders a link to the previous and next page:

```go-html-template {file="layouts/page.html"}
{{ with .Prev }}
  <a href="{{ .RelPermalink }}">Previous</a>
{{ end }}

{{ with .Next }}
  <a href="{{ .RelPermalink }}">Next</a>
{{ end }}
```

[`nextPrevSortOrder`]: /configuration/page/#nextprevsortorder
