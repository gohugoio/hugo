---
title: Configure build
linkTitle: Build
description: Configure build stats, cache busters, cleanup of the public directory, and other build options.
---

## Usage

The `build` key controls how Hugo builds your project, including the creation of build stats, the expiration of cached resources, and the cleanup of the `public` directory.

## Settings

This is the default configuration:

{{< code-toggle config=build />}}

`noJSConfigInAssets`
: (`bool`) Whether to disable writing a `jsconfig.json` file to your `assets` directory. When the [`js.Build`][] function resolves an import to the `assets` directory of a [module](g), Hugo writes this file to map the module paths, so that code editors such as [VS Code][] can find the imported files. Default is `false`.

`publishTargets`
: {{< new-in 0.175.0 />}}
: (`map[string]string`) A map of publish target names to directories, used by [publish build hooks][] to publish files outside of the `public` directory. Each directory must be a subdirectory of your project, relative to its root. Hugo does not remove stale files from these directories, and does not write to them when rendering to memory. You can only define this setting in your project configuration; Hugo ignores it in modules. For example:

  {{< code-toggle file=hugo >}}
  [build.publishTargets]
  netlify-edge = '.netlify/v1/edge-functions'
  {{< /code-toggle >}}

`useResourceCacheWhen`
: (`string`) When to read the results of the [`css.PostCSS`][] and [`css.Sass`][] functions from the [`assets`][] file cache instead of running PostCSS or Dart Sass. One of `never`, `fallback`, or `always`. Default is `fallback`.

  - `never`: Always runs PostCSS or Dart Sass.
  - `fallback`: Reads from the file cache only if Hugo cannot find the PostCSS or Dart Sass executable.
  - `always`: Always reads from the file cache without running PostCSS or Dart Sass. The build fails if the file cache does not contain the result.

  When Hugo runs PostCSS or Dart Sass, it writes the result to the file cache regardless of this setting.

  The value is case-insensitive. Hugo uses `fallback` for any other value, without reporting an error.

### Build stats

This is the default configuration:

{{< code-toggle config=build.buildStats />}}

`disableClasses`
: (`bool`) Whether to exclude `class` attributes. Default is `false`.

`disableIDs`
: (`bool`) Whether to exclude `id` attributes. Default is `false`.

`disableTags`
: (`bool`) Whether to exclude element tags. Default is `false`.

`enable`
: (`bool`) Whether to create a `hugo_stats.json` file in the root of your project. This file contains arrays of the `class` attributes, `id` attributes, and tags of every element in the rendered HTML files. Use this file as a data source when [removing unused CSS][] from your site. This process is also known as pruning, purging, or tree shaking. Default is `false`.

  If you use the `hugo_stats.json` file only to remove unused CSS from production builds, enable build stats in [`config/production`][]. If a tool such as Tailwind CSS reads the file while you run the `hugo server` command, enable build stats in your main project configuration.

  To keep parsing fast, Hugo may record some values that are not actual classes, IDs, or tags. These false positives are rare and harmless.

  While the server is running, Hugo adds new classes, IDs, and tags to the build stats file, but does not remove values that no longer appear in the rendered HTML files. To remove them, restart the server or run the `hugo build` command.

### Cache busters

Use the `cacheBusters` key to define a slice of cache busters. Each cache buster expires specific keys in the resource cache when a matching file changes, so that Hugo rebuilds the dependent resources. For example, use a cache buster to rebuild your CSS when the build stats file changes, for tools such as Tailwind CSS that generate CSS from that file.

This is the default configuration:

{{< code-toggle config=build.cacheBusters />}}

With the default configuration, Hugo rebuilds your CSS when you change your PostCSS or Tailwind CSS configuration file while running the `hugo server` command. Hugo mounts these files, such as `postcss.config.js` and `tailwind.config.js`, from the root of your project to the `assets/_jsconfig` directory. When one of them changes, the default `source` pattern matches it, and Hugo expires each cached resource whose key contains `css`, `styles`, `scss`, or `sass`.

If you define the `cacheBusters` key, your value replaces the default. To keep this behavior, include the default cache buster in your value.

Each cache buster accepts these settings:

`source`
: (`string`) A [regular expression](g) matching the path of a changed file within the [unified file system](g), including the [component](g) directory, such as `assets/css/main.css`. For a mounted file, Hugo matches the mount target, not the file's location on disk.

`target`
: (`string`) A regular expression matching the keys of the cached resources to expire when a file matching `source` changes. Each key includes the path of the resource relative to the `assets` directory, such as `css/main.css`, so match on that path. You can use capture groups from `source` in this expression, such as `$1`.

For an example that uses a cache buster to rebuild your CSS when the build stats file changes, see the project setup for the [`css.TailwindCSS`][] function.

### Clean destination directory

Hugo does not clear the `public` directory before building your project. It overwrites existing files, but does not delete them. This prevents Hugo from removing files that you added to the `public` directory yourself.

As a result, the `public` directory can accumulate stale files over time. For example, a rendered page may remain after you delete or rename its content file, or draft, expired, and future content may remain after it no longer meets the criteria for publication. Files from the [search index][] of previous builds also remain. Set `cleanDestinationDir.enable` to `true` to have Hugo remove these stale files on every build.

This is the default configuration:

{{< code-toggle config=build.cleanDestinationDir />}}

`enable`
: {{< new-in 0.167.0 />}}
: (`bool`) Whether to clean the `public` directory before building the project. Hugo removes every file and directory in the `public` directory that does not have a corresponding file in the `static` directory of the [unified file system](g). This removes stale files, such as old rendered pages and deleted static assets, as well as files you added to the `public` directory yourself, such as a `CNAME` or `_redirects` file. Use the [`keepDirs`](#keepdirs) and [`keepFiles`](#keepfiles) settings to preserve specific directories and files. This cleanup runs even if the project has no static files. To override this setting for a single build, use the `--cleanDestinationDir` command-line flag. Default is `false`.

  When you run the `hugo server` command, Hugo cleans the `public` directory once, before the initial build. Hugo does not clean the directory again when it rebuilds your project after a change, so files that become stale while the server is running remain until the next build.

`keepDirs`
: {{< new-in 0.167.0 />}}
: (`[]string`) A [glob slice](g) matching directories, relative to the `public` directory, to preserve when cleaning the destination directory. In a [multihost](g) project, patterns are relative to each language's subdirectory of the `public` directory. Hugo keeps a matching directory and everything beneath it, including subdirectories and their contents. The default value, shown above, matches directories whose names begin with a dot, wherever they occur in the directory tree. A value you set replaces the default rather than adding to it, so include the default pattern to continue preserving these directories.

`keepFiles`
: {{< new-in 0.167.0 />}}
: (`[]string`) A [glob slice](g) matching files, relative to the `public` directory, to preserve when cleaning the destination directory. In a multihost project, patterns are relative to each language's subdirectory of the `public` directory. The default value, shown above, matches `.git`, `.gitignore`, and `.gitattributes` files, wherever they occur in the directory tree. A value you set replaces the default rather than adding to it, so include the default pattern to continue preserving these files.

[VS Code]: https://code.visualstudio.com/
[`assets`]: /configuration/caches/#assets
[`config/production`]: /configuration/introduction/#configuration-directory
[`css.PostCSS`]: /functions/css/postcss/
[`css.Sass`]: /functions/css/sass/
[`css.TailwindCSS`]: /functions/css/tailwindcss/#project-setup
[`js.Build`]: /functions/js/build/
[publish build hooks]: /build-hooks/publish/#publish-targets
[removing unused CSS]: /functions/templates/defer/#remove-unused-css
[search index]: /configuration/search/
