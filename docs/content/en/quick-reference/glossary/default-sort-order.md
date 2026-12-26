---
title: default sort order
---

The _default sort order_ for [_page collections_](g), used when no other criteria are set, follows this priority:

  1. In a collection of pages assigned to a [_term_](g), the [_taxonomic weight_](g) of each page, treating a missing value as `0` (ascending)
  1. Value returned by the [`Weight`][] method (ascending)
  1. Value returned by the [`Date`][] method (descending)
  1. Value returned by the [`LinkTitle`][] method, which falls back to the value returned by the [`Title`][] method (ascending)
  1. Path relative to the `content` directory, including the file extension and any identifiers such as language, role, or version, converted to lower case with spaces replaced by hyphens (ascending)

  [`Date`]: /methods/page/date/
  [`LinkTitle`]: /methods/page/linktitle/
  [`Title`]: /methods/page/title/
  [`Weight`]: /methods/page/weight/
