---
title: Configure file caches
linkTitle: Caches
description: Configure the file caches that Hugo uses to store data between builds.
---

## Usage

The `caches` key configures the file caches that Hugo uses to store data on disk, avoiding repeated operations within the same build and persisting data from one build to the next.

Hugo uses these file caches:

`assets`
: Caches the output of the [`css.PostCSS`][] and [`css.Sass`][] functions.

`getresource`
: Caches files fetched from remote URLs via the [`resources.GetRemote`][] function.

`images`
: Caches processed images.

`misc`
: Caches miscellaneous data, such as the results of the [`transform.ToMath`][] function.

`modulegitinfo`
: Caches Git information for modules.

`modulequeries`
: Caches the results of module resolution queries.

`modules`
: Caches downloaded modules.

As you modify your project or change your configuration, cached files from previous builds may remain on disk, consuming unnecessary space. Use the `hugo build --gc` command to remove these expired or unused entries from the file cache.

## Settings

This is the default configuration:

{{< code-toggle config=caches />}}

Each file cache accepts these settings. Hugo reports an error if you configure a file cache that is not listed above.

`dir`
: (`string`) The absolute file system path where Hugo stores the cached files. You can begin the path with the `:cacheDir` or `:resourceDir` [tokens](#tokens) to anchor the cache to specific system or project locations. Hugo reports an error if the path does not resolve to an absolute path, unless it begins with `:resourceDir`. Hugo stores each file cache in its own subdirectory named after the file cache, so several file caches can share the same `dir` value.

`maxAge`
: (`int` or `string`) The duration a cached entry remains valid before being evicted, expressed as a [duration](g) such as `1h` or `30m`. A value of `0` disables the cache for that key, and a negative value such as `-1` means the cache entry never expires. Hugo interprets any other integer as a number of nanoseconds, so use a duration string for every value other than `0` and `-1`.

## Tokens

Use these tokens in the `dir` setting:

`:cacheDir`
: The designated cache directory, set with the [`cacheDir`][] setting.

`:project`
: The base directory name of the current Hugo project. This ensures isolated file caches for each project, preventing the `hugo build --gc` command from affecting other projects on the same machine.

`:resourceDir`
: The designated directory for caching output from [asset pipelines](g), set with the [`resourceDir`][] setting.

[`cacheDir`]: /configuration/all/#cachedir
[`css.PostCSS`]: /functions/css/postcss/
[`css.Sass`]: /functions/css/sass/
[`resourceDir`]: /configuration/all/#resourcedir
[`resources.GetRemote`]: /functions/resources/getremote/
[`transform.ToMath`]: /functions/transform/tomath/
