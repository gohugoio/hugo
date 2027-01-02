---
title: Introduction
description: An introduction to Hugo's build hooks.
params:
  topics: [build hook]
weight: 10
---

{{< new-in 0.173.0 />}}

Build hooks are templates that Hugo invokes at specific points during a build to supply computed data or run build-time logic:

- [Publish][]
- [Search metadata][]

## How build hooks work

Unlike page templates that render published output, build hooks run as part of Hugo's build pipeline and communicate back to Hugo using the [`return`][] statement. Each build hook defines its own template [context](g) and expected return value.

Hugo may execute build hook templates concurrently and in arbitrary order. Write build hooks as pure, thread-safe templates without relying on execution order across pages.

## Template selection

Place build hook templates in a `_build` directory, naming each template for the hook it implements:

```tree
layouts/
└── _build/
    └── search-meta.html
```

Hugo selects build hook templates using the [template lookup order][], the same way it selects [render hook templates][] and [shortcode templates][]. Place a `_build` directory at any level of the `layouts` directory to limit a hook to pages in a given section, and include page kind, custom layout, output format, or language identifiers in the file name as needed.

Hugo only invokes [publish][] hooks that you enable in your configuration.

[Publish]: /build-hooks/publish/
[Search metadata]: /build-hooks/search-meta/
[`return`]: /functions/go-template/return/
[render hook templates]: /render-hooks/introduction/
[shortcode templates]: /templates/types/#shortcode
[template lookup order]: /templates/lookup-order/
