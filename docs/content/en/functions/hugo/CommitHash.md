---
title: hugo.CommitHash
linkTitle: CommitHash
description: Returns the Git commit hash of the Hugo binary.
params:
  functions_and_methods:
    aliases: []
    returnType: string
    signatures: [hugo.CommitHash]
---

## Usage

The `hugo.CommitHash` function returns the Git commit hash of the Hugo binary.

## Examples

```go-html-template
{{ hugo.CommitHash }} → a4892a07b41b7b3f1f143140ee4ec0a9a5cf3970
```
