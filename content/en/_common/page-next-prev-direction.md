---
params:
  comment: Do not remove front matter.
---

The _previous_ page is the page after the given page in this sort order, and the _next_ page is the page before it. For example, the _previous_ page has a higher weight than the given page, or an older date if the weights are equal. The method returns `nil` when there is no page to return, such as when the given page is the first or last page in the sort order.

Hugo uses this sort order regardless of how you sort the pages in your templates. To determine the _next_ and _previous_ page from a page collection that you sort yourself, use the [`Next`][] and [`Prev`][] methods on a `Pages` object instead.

[`Next`]: /methods/pages/next/
[`Prev`]: /methods/pages/prev/
