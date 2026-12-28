---
params:
  comment: Do not remove front matter.
---

Hugo determines the _next_ and _previous_ page from the regular pages in the section of the given page, sorted by the [default sort order](g). Pages in descendant sections are not included.

{{% include "/_common/page-next-prev-direction.md" %}}

To reverse the meaning of _next_ and _previous_, set the [`nextPrevInSectionSortOrder`][] setting to `asc` in your project configuration.

Consider a section with three regular pages:

```tree
content/
├── pages/
│   ├── _index.md
│   ├── page-1.md   <-- front matter: weight = 10
│   ├── page-2.md   <-- front matter: weight = 20
│   └── page-3.md   <-- front matter: weight = 30
└── _index.md
```

On page-2, the `PrevInSection` method returns page-3, and the `NextInSection` method returns page-1.

## Examples

This template renders a link to the previous and next page in the same section:

```go-html-template {file="layouts/page.html"}
{{ with .PrevInSection }}
  <a href="{{ .RelPermalink }}">Previous</a>
{{ end }}

{{ with .NextInSection }}
  <a href="{{ .RelPermalink }}">Next</a>
{{ end }}
```

[`nextPrevInSectionSortOrder`]: /configuration/page/#nextprevinsectionsortorder
