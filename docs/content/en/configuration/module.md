---
title: Configure modules
linkTitle: Modules
description: Configure module imports, mounts, version requirements, and how Hugo downloads and vendors modules.
params:
  topics: [module,mount]
---

## Usage

The `module` key controls how Hugo downloads and vendors [modules](g), which modules your project imports, and how Hugo mounts directories into the [unified file system](g).

> [!NOTE]
> To work with modules you must install [Git][] and [Go][].

## Settings

This is the default configuration, excluding the keys described in their own sections and the [`replacements`](#replacements) setting:

<!-- markdownlint-disable MD049 -->
{{< code-toggle file=hugo >}}
[module]
auth = ''
noProxy = 'none'
noVendor = ''
private = '*.*'
proxy = 'direct'
vendorClosest = false
workspace = 'off'
{{< /code-toggle >}}
<!-- markdownlint-enable MD049 -->

`auth`
: {{< new-in 0.144.0 />}}
: (`string`) Configures `GOAUTH` when running the Go command for module operations. This is a semicolon-separated list of authentication commands for go-import and HTTPS module mirror interactions. This is useful for private repositories. See `go help goauth` for more information.

`noProxy`
: (`string`) A comma-separated list of [glob patterns](g), matching paths that should not use the [configured proxy server](#proxy). Default is `none`.

`noVendor`
: (`string`) A [glob pattern](g) matching module paths to skip when vendoring.

`private`
: (`string`) A comma-separated list of [glob patterns](g), matching paths that should be treated as private. Default is `*.*`.

`proxy`
: (`string`) The proxy server to use to download remote modules. Default is `direct`, which means `git clone` and similar.

`replacements`
: (`string` or `[]string`) Primarily useful for local module development, a comma-separated list of mappings from module paths to directories. Paths may be absolute or relative to the [`themesDir`][]. Hugo applies this setting only from the project configuration, and ignores it if defined in a module.

  {{< code-toggle file=hugo >}}
  [module]
  replacements = 'github.com/user/theme -> ../..,github.com/user/shortcodes -> /some/path'
  {{< /code-toggle >}}

`vendorClosest`
: (`bool`) Whether to pick the vendored module closest to the module using it. The default behavior is to pick the first. Note that there can still be only one dependency of a given module path, so once it is in use it cannot be redefined. Default is `false`.

`workspace`
: (`string`) The Go workspace file to use, either as an absolute path or a path relative to the current working directory. Enabling this activates Go workspace mode and requires Go 1.18 or later. Default is `off`.

### Hugo version

Use the `hugoVersion` key to specify the Hugo versions that your module supports. Users receive a warning if their Hugo version is incompatible.

This is the default configuration:

{{< code-toggle config=module.hugoVersion />}}

`extended`
: {{< deprecated-in 0.153.2 />}}
: (`bool`) This setting has no effect.

`max`
: (`string`) The maximum Hugo version supported, such as `0.153.0`.

`min`
: (`string`) The minimum Hugo version supported, such as `0.102.0`.

### Imports

Use the `imports` key to define a slice of modules to import. For example:

{{< code-toggle file=hugo >}}
[[module.imports]]
disable = false
ignoreConfig = false
ignoreImports = false
path = 'github.com/user/shortcodes'
[[module.imports]]
path = 'my-shortcodes'
{{< /code-toggle >}}

Each import accepts these settings:

`disable`
: (`bool`) Whether to disable the module but keep version information in the `go.*` files. Default is `false`.

`ignoreConfig`
: (`bool`) Whether to ignore module configuration files, for example, `hugo.toml`. This also prevents loading of any transitive module dependencies. Default is `false`.

`ignoreImports`
: (`bool`) Whether to ignore module imports. Default is `false`.

`mounts`
: (`slice`) The mounts for this import, each using the settings described in [mounts](#mounts-1). If set, Hugo uses these mounts instead of the mounts defined in the module's configuration.

`noMounts`
: (`bool`) Whether to disable directory mounting for this import. Default is `false`.

`noVendor`
: (`bool`) Whether to disable vendoring for this import. This setting is restricted to the main project. Default is `false`.

`path`
: (`string`) The module path, either a valid Go module path such as `github.com/user/shortcodes`, or the directory name if stored in the [`themesDir`][].

`usePackageJSON`
: {{< new-in 0.159.0 />}}
: (`string`) When to use the import's npm dependencies in [`hugo mod npm pack`][]. One of `auto`, `always`, or `never`. When set to `auto`, Hugo enables this if the module root contains a project configuration file, such as `hugo.toml`, or a `package.hugo.json` file. Default is `auto`.

`version`
: {{< new-in 0.150.0 />}}
: (`string`) A [version query][] that pins the import to a specific version. See [pinning module versions][] for details.

### Mounts

{{% glossary-term mount %}}

> [!NOTE]
> If you define one or more mounts to map a file system path to a component path, do not use these legacy configuration settings: [`archetypeDir`][], [`assetDir`][], [`contentDir`][], [`dataDir`][], [`i18nDir`][], [`layoutDir`][], or [`staticDir`][].

Defining a mount for a component in the project configuration removes the default mount for that component.

Defining one or more mounts in a module configuration, or in the corresponding module import in the project configuration, removes all default mounts for that module. This lets you control exactly which files Hugo uses from the module.

If you still need any of the default mounts, you must explicitly add them along with the new mount.

This is the default configuration:

{{< code-toggle config=module.mounts />}}

Each mount accepts these settings:

`disableWatch`
: (`bool`) Whether to disable watching in watch mode for this mount. Default is `false`.

`excludeFiles`
: {{< deprecated-in 0.153.0 />}}
: Use the [`files`](#files) setting instead.

`files`
: {{< new-in 0.153.0 />}}
: (`[]string`) A [glob slice](g) defining the files to include or exclude.

`includeFiles`
: {{< deprecated-in 0.153.0 />}}
: Use the [`files`](#files) setting instead.

`lang`
: {{< deprecated-in 0.153.0 />}}
: Use the [`sites`](#sites) setting instead.

`sites`
: {{< new-in 0.153.0 />}}
: (`map`) A map containing a [sites matrix](g), a [sites complements](g), or both, to [assign the files in the mount to sites][assign content to sites]. The `matrix` key selects the sites that use the files, and the `complements` key selects other sites whose page collections include the pages. Each key accepts the `languages`, `versions`, and `roles` keys, and the value of each is a [dimension matcher](g). Relevant for `content` and `layouts` mounts, and `static` mounts in a [multihost](g) project. For `static` and `layouts`, only the `matrix` key is supported. When two or more `content` mounts provide the same page to the same site, Hugo uses the page from the first mount.

`source`
: (`string`) The source directory of the mount. For the main project, this can be either project-relative or absolute, and it can be a [symbolic link][]. For other modules, it must be relative to the module root and must not resolve to a path outside of the module.

  {{< new-in 0.152.2 />}}

  The exception is a path that begins with `node_modules/`. When a module mounts such a path, Hugo first looks for it within the module, then relative to the project root. This allows a module to use npm packages installed in the project. For example:

  {{< code-toggle file=hugo >}}
  [[module.mounts]]
  source = 'node_modules/bootstrap'
  target = 'assets/vendor/bootstrap'
  {{< /code-toggle >}}

  For modules other than the main project, Hugo ignores the mount if the source is a symbolic link or is below a directory that is a symbolic link. For a path that begins with `node_modules/` and that Hugo finds relative to the project root, Hugo allows symbolic links that resolve to a path within the project, such as those that pnpm creates, and ignores those that resolve to a path outside the project.

`target`
: (`string`) Where the mount resides within Hugo's [unified file system](g). It must begin with one of Hugo's [component](g) directories: `archetypes`, `assets`, `content`, `data`, `i18n`, `layouts`, or `static`. For example, `content/blog`.

## Environment variables

You can also use environment variables to set any of the [settings](#settings) above. For example:

```sh
export HUGO_MODULE_PROXY="https://proxy.example.org"
export HUGO_MODULE_REPLACEMENTS="github.com/user/theme -> ../.."
export HUGO_MODULE_WORKSPACE="/my/hugo.work"
```

## Examples

This example mounts the `content` directory while excluding the `docs` subdirectory, and mounts both the `node_modules` and `assets` directories to the `assets` directory:

{{< code-toggle file=hugo >}}
[module]
[[module.mounts]]
source = 'content'
target = 'content'
files = ['! docs/*']
[[module.mounts]]
source = 'node_modules'
target = 'assets'
[[module.mounts]]
source = 'assets'
target = 'assets'
{{< /code-toggle >}}

Mounting a separate content directory for each language:

{{< code-toggle file=hugo >}}
[languages.en]
weight = 1
[languages.de]
weight = 2

[module]
[[module.mounts]]
source = 'content/en'
target = 'content'
[module.mounts.sites.matrix]
languages = 'en'
[[module.mounts]]
source = 'content/de'
target = 'content'
[module.mounts.sites.matrix]
languages = 'de'
{{< /code-toggle >}}

[Git]: https://git-scm.com/book/en/v2/Getting-Started-Installing-Git
[Go]: https://go.dev/doc/install
[`archetypeDir`]: /configuration/all/#archetypedir
[`assetDir`]: /configuration/all/#assetdir
[`contentDir`]: /configuration/all/#contentdir
[`dataDir`]: /configuration/all/#datadir
[`hugo mod npm pack`]: /commands/hugo_mod_npm_pack/
[`i18nDir`]: /configuration/all/#i18ndir
[`layoutDir`]: /configuration/all/#layoutdir
[`staticDir`]: /configuration/all/#staticdir
[`themesDir`]: /configuration/all/#themesdir
[assign content to sites]: /content-management/content-dimensions/#assign-content-to-sites
[pinning module versions]: /hugo-modules/use-modules/#pin
[symbolic link]: /getting-started/directory-structure/#symbolic-links
[version query]: https://go.dev/ref/mod#version-queries
