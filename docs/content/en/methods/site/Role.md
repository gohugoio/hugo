---
title: Role
description: Returns the Role object for the given site.
params:
  functions_and_methods:
    returnType: roles.Role
    signatures: [SITE.Role]
---

{{< new-in 0.153.0 />}}

## Usage

The `Role` method on a `Site` object returns the `Role` object for the given site, derived from the role definition in your project configuration. Each site has one [role](g), as described in the [multidimensional content model][].

Use these methods on the `Role` object:

`IsDefault`
: (`bool`) Reports whether this is the [default role](g).

`Name`
: (`string`) Returns the role name. This is the lowercased key from your project configuration.

## Examples

```go-html-template
{{ site.Role.IsDefault }} → true
{{ site.Role.Name }} → guest
```

[multidimensional content model]: /content-management/content-dimensions/
