---
title: site root
---

The _site root_ is the root directory of the current [_site_](g), relative to the `public` directory. The site root may include one or more content [_dimension_](g) prefixes, such as [_language_](g), [_role_](g), or [_version_](g). The order of the prefixes depends on whether the project is [_single-host_](g) or [_multihost_](g).

  Project description|Site root examples
  :--|:--
  Monolingual|`/`, `/guest`, `/guest/v1.2.3`
  Multilingual single-host|`/en`, `/guest/en`, `/guest/v1.2.3/en`
  Multihost|`/en`, `/en/guest`, `/en/guest/v1.2.3`
