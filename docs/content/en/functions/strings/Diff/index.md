---
title: strings.Diff
linkTitle: Diff
description: Returns an anchored diff of the two given texts in the unified diff format.
params:
  functions_and_methods:
    returnType: string
    signatures: [strings.Diff OLDNAME OLD NEWNAME NEW]
---

## Usage

The `strings.Diff` function returns an anchored diff of the two texts `OLD` and `NEW` in the unified diff format, using `OLDNAME` and `NEWNAME` as the labels in the diff header. If `OLD` and `NEW` are identical, the function returns an empty string.

## Examples

This example compares two HTML snippets, then passes the diff to the [`transform.Highlight`][] function to render it with syntax highlighting:

```go-html-template
{{ $want := `
<p>The product of 6 and 7 is 42.</p>
<p>The product of 7 and 6 is 42.</p>
` }}

{{ $got := `
<p>The product of 6 and 7 is 42.</p>
<p>The product of 7 and 6 is 13.</p>
` }}

{{ $diff := strings.Diff "want" $want "got" $got }}
{{ transform.Highlight $diff "diff" }}
```

The rendered output:

![screen capture](diff-screen-capture.png)

[`transform.Highlight`]: /functions/transform/highlight/
