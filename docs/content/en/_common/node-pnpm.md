---
params:
  comment: Do not remove front matter.
---

If you use pnpm instead of npm, run these commands in the root of your project to set [`nodeLinker`][] to `hoisted` and reinstall your packages. Otherwise, the function fails.

```sh {copy=true}
pnpm config set --location project nodeLinker hoisted
pnpm install
```

[`nodeLinker`]: https://pnpm.io/settings/node-modules#nodelinker
