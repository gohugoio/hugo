---
params:
  comment: Do not remove front matter.
---

A _page matcher_ filters pages by logical path, page kind, environment, or site. Specify filtering criteria using any combination of the following keywords.

`environment`
: (`string`) A [glob pattern](g) matching the build [environment](g). For example: `{staging,production}`.

`kind`
: (`string`) A [glob pattern](g) matching the [page kind](g). For example: `{taxonomy,term}`. Valid page kinds are `home`, `page`, `section`, `taxonomy`, and `term`.

`lang`
: {{< deprecated-in 0.150.0 />}}
: Use the [`sites`](#sites) setting instead.

`path`
: (`string`) A [glob pattern](g) matching the page's [logical path](g).
: {{< new-in 0.173.0 />}}
: Hugo matches a pattern that begins with `/` or `*` directly against the logical path. Hugo joins any other pattern to a base path before matching:

  - When a page matcher is defined in your project configuration, the base path is `/`.
  - When a page matcher is defined in a [front matter cascade][], the base path is the logical path of the page that defines the cascade.

  For example, this table shows the resolved patterns for a page matcher defined in your project configuration and for one defined in the front matter of `content/books/_index.md`:

  Pattern|Project configuration|`content/books/_index.md`
  :--|:--|:--
  `./fiction/**`|`/fiction/**`|`/books/fiction/**`
  `fiction/**`|`/fiction/**`|`/books/fiction/**`
  `{fiction,fiction/**}`|`{/fiction,/fiction/**}`|`{/books/fiction,/books/fiction/**}`
  `books/fiction/**`|`/books/fiction/**`|`/books/books/fiction/**`
  `/books/fiction/**`|`/books/fiction/**`|`/books/fiction/**`
  `./*-draft`|`/*-draft`|`/books/*-draft`
  `**/fiction`|`**/fiction`|`**/fiction`

[front matter cascade]: /content-management/front-matter/#cascade-1

`sites`
: {{< new-in 0.153.0 />}}
: (`map`) A map with a `matrix` key, whose value is a [sites matrix](g) matching any combination of language, version, and role.
