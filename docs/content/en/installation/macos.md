---
title: Install Hugo on macOS
linkTitle: macOS
description: Install Hugo on macOS.
weight: 10
---

Use these instructions to install Hugo on macOS.

{{% include "/_common/installation-01-editions.md" %}}

{{% include "/_common/installation-02-prerequisites.md" %}}

{{% include "/_common/installation-03-prebuilt-binaries.md" %}}

## Package managers

You can also install Hugo using one of these package managers.

{{% include "/_common/installation-homebrew.md" %}}

### MacPorts

[MacPorts][] is a free and open-source package manager for macOS. Run this command to install Hugo:

```sh
sudo port install hugo
```

{{% include "/_common/installation-04-build-from-source.md" %}}

## Comparison

&nbsp;|Prebuilt binaries|Package managers|Build from source
:--|:--:|:--:|:--:
Easy to install?|:heavy_check_mark:|:heavy_check_mark:|:heavy_check_mark:
Easy to upgrade?|:heavy_check_mark:|:heavy_check_mark:|:heavy_check_mark:
Easy to downgrade?|:heavy_check_mark:|:heavy_check_mark:|:heavy_check_mark:
Automatic updates?|:x:|:x:|:x:
Latest version available?|:heavy_check_mark:|:heavy_check_mark:|:heavy_check_mark:

With a package manager, downgrading is easy only if a previous version is still installed, and automatic updates are possible but require advanced configuration.

[MacPorts]: https://www.macports.org/
