---
title: Version
description: Returns the Version object for the given site.
params:
  functions_and_methods:
    returnType: versions.Version
    signatures: [SITE.Version]
---

{{< new-in 0.153.0 />}}

## Usage

The `Version` method on a `Site` object returns the `Version` object for the given site, derived from the version definition in your project configuration. Each site has one [version](g), as described in the [multidimensional content model][].

Use these methods on the `Version` object:

`IsDefault`
: (`bool`) Reports whether this is the [default version](g).

`Name`
: (`string`) Returns the version name. This is the lowercased key from your project configuration.

## Examples

```go-html-template
{{ site.Version.IsDefault }} → true
{{ site.Version.Name }} → v1.0.0
```

[multidimensional content model]: /content-management/content-dimensions/
