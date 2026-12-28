---
title: fmt.Errorf
linkTitle: Errorf
description: Logs an ERROR from a template.
params:
  functions_and_methods:
    aliases: [errorf]
    returnType: string
    signatures: ['fmt.Errorf FORMAT [INPUT]']
---

## Usage

The `fmt.Errorf` function logs an ERROR from a template. The function formats `INPUT` according to `FORMAT`, writes the result to the ERROR log, stops execution of the current template and any calling templates, and fails the build.

{{< new-in 0.173.0 >}}
In earlier versions, the `fmt.Errorf` function returned an empty string, and execution of the template continued.
{{< /new-in >}}

{{% include "/_common/format-string.md" %}}

To allow suppression of specific errors, use the [`fmt.Erroridf`][] function instead.

## Examples

```go-html-template
{{ fmt.Errorf "The %q shortcode requires a src argument. See %s" .Name .Position }}
```

[`fmt.Erroridf`]: /functions/fmt/erroridf/
