---
title: multihost
params:
  reference: /configuration/languages/#multihost
---

A _multihost_ project is a [_project_](g) with two or more enabled [_languages_](g), where at least one language defines a `baseURL`. A language that does not define a `baseURL` uses the `baseURL` from the root of the project configuration. Hugo publishes each language to its own directory within the `public` directory, and serves each language from its own `baseURL`.

  See also: [_single-host_](g).
