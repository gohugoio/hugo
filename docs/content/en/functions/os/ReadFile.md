---
title: os.ReadFile
linkTitle: ReadFile
description: Returns the contents of a file.
params:
  functions_and_methods:
    aliases: [readFile]
    returnType: string
    signatures: [os.ReadFile PATH]
---

## Usage

The `os.ReadFile` function returns the contents of the file at the given `PATH`. The function resolves the path relative to the root of your [project](g) directory, then relative to the root of each [module](g). If it does not find a matching file, it resolves the path relative to the `content` directory of the [unified file system](g). A leading path separator (`/`) is optional.

The function returns the raw content of the file without rendering it, or an empty string if the file does not exist.

{{% include "/_common/os-symbolic-links.md" %}}

## Examples

These examples use a `README.md` file in the root of your project directory:

```md {file="README.md"}
This is **bold** text.
```

Reading the file:

```go-html-template
{{ os.ReadFile "README.md" }} → This is **bold** text.
```

Rendering the content with the [`RenderString`][] method on a `Page` object:

```go-html-template
{{ os.ReadFile "README.md" | .RenderString }} → This is <strong>bold</strong> text.
```

[`RenderString`]: /methods/page/renderstring/
