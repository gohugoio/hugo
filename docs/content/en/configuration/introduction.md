---
title: Introduction
description: Configure your project using files, directories, and environment variables.
weight: 10
---

## General settings and categories

Each top-level key in the project configuration is either a general setting or a configuration category.

A general setting is a single value. A configuration category groups related, nested settings.

{{< code-toggle file=hugo >}}
baseURL = 'https://example.org/'
locale = 'en-US'
title = 'ABC Widgets, Inc.'
[params]
subtitle = 'The Best Widgets on Earth'
[imaging]
resampleFilter = 'lanczos'
{{< /code-toggle >}}

In this example, [`baseURL`][], [`locale`][], and [`title`][] are general settings, while [`imaging`][] and [`params`][] are configuration categories.

## Sensible defaults

Hugo offers many configuration settings, but its defaults are often sufficient. A typical new project defines only these settings:

{{< code-toggle file=hugo >}}
baseURL = 'https://example.org/'
locale = 'en-US'
title = 'ABC Widgets, Inc.'
{{< /code-toggle >}}

Only define settings that deviate from the defaults. A smaller configuration file is easier to read, understand, and debug. Keep your configuration concise.

{{< new-in 0.167.0 />}}

Project configuration is optional. Without a [configuration file](#configuration-file) or [configuration directory](#configuration-directory), Hugo uses the default value for every setting. For example, you can build a project that contains only a `layouts/all.html` template.

## Configuration file

Create a project configuration file in the root of your project directory, naming it `hugo.toml`, `hugo.yaml`, or `hugo.json`, with that order of precedence.

```tree
my-project/
└── hugo.toml
```

For example, this configuration defines three general settings and three site parameters, two of which are nested under `contact`:

{{< code-toggle file=hugo >}}
baseURL = 'https://example.org/'
locale = 'en-US'
title = 'ABC Widgets, Inc.'
[params]
subtitle = 'The Best Widgets on Earth'
[params.contact]
email = 'info@example.org'
phone = '+1 202-555-1212'
{{< /code-toggle >}}

To use a different configuration file when building your project, use the `--config` flag:

```sh
hugo build --config other.toml
```

To combine two or more configuration files, list them separated by commas. Hugo loads the files from left to right, and ignores any file that does not exist without reporting an error:

```sh
hugo build --config a.toml,b.yaml,c.json
```

Each file recursively overwrites matching keys from the files before it. For a conflicting key, the value from the last-listed file wins.

See the specifications for each file format: [TOML][], [YAML][], and [JSON][].

## Configuration directory

Instead of a single project configuration file, split your configuration by [environment](g), configuration category, and language. Hugo loads the `_default` directory first, then the directory for the current environment, so for a conflicting key, the environment-specific value wins. For example:

```tree
my-project/
└── config/
    ├── _default/
    │   ├── hugo.toml
    │   ├── menus.en.toml
    │   ├── menus.de.toml
    │   └── params.toml
    └── production/
        └── params.toml
```

If your project also has a configuration file in the root of the project directory, Hugo loads that file first, so for a conflicting key, the value from the configuration directory wins.

The configuration categories are {{< configuration-categories >}}.

### Omit or include a category

{{< new-in 0.162.0 />}}

When splitting the configuration by configuration category, you may omit or include the category name in the component file. For example, these are equivalent:

{{< code-toggle file=config/_default/hugo >}}
[params]
foo = 'bar'
{{< /code-toggle >}}

{{< code-toggle file=config/_default/params >}}
foo = 'bar'
{{< /code-toggle >}}

This also applies to keys whose values are maps of slices, such as `menus`. For example, these are equivalent:

{{< code-toggle file=config/_default/menus >}}
[[main]]
name = 'Home'
pageRef = '/'
weight = 10
{{< /code-toggle >}}

{{< code-toggle file=config/_default/menus >}}
[[menus.main]]
name = 'Home'
pageRef = '/'
weight = 10
{{< /code-toggle >}}

For pure slice-typed keys such as `cascade` and `permalinks`, always include the category name. For example:

{{< code-toggle file=config/_default/cascade >}}
[[cascade]]
[cascade.params]
color = 'red'
[cascade.target]
path = '/articles/**'
{{< /code-toggle >}}

> [!NOTE]
> Hugo unwraps the category only when it is the sole key in the file and matches the file's basename.

### Recursive parsing

Hugo parses the `config` directory recursively, allowing you to organize the files into subdirectories. For example:

```tree
my-project/
└── config/
    └── _default/
        ├── navigation/
        │   ├── menus.de.toml
        │   └── menus.en.toml
        └── hugo.toml
```

### Example

```tree
my-project/
└── config/
    ├── _default/
    │   ├── hugo.toml
    │   ├── menus.en.toml
    │   ├── menus.de.toml
    │   └── params.toml
    ├── production/
    │   ├── hugo.toml
    │   └── params.toml
    └── staging/
        ├── hugo.toml
        └── params.toml
```

Considering the structure above, when running `hugo build --environment staging`, Hugo uses every setting from `config/_default`, then overwrites matching keys with settings from `staging`.

For example, suppose you use Google Analytics on your site. This requires you to specify a [Google tag ID][] in your project configuration:

{{< code-toggle file=hugo >}}
[services.googleAnalytics]
ID = 'G-XXXXXXXXX'
{{< /code-toggle >}}

Now consider the following scenario:

1. You don't want to load the analytics code when running `hugo server`.
1. You want to use different Google tag IDs for your production and staging environments. For example:
    - `G-PPPPPPPPP` for production
    - `G-SSSSSSSSS` for staging

To satisfy these requirements, configure your project as follows:

1. `config/_default/hugo.toml`
    - Exclude the `services.googleAnalytics` section. This prevents Hugo from loading the analytics code when you run `hugo server`.
    - By default, Hugo sets its `environment` to `development` when running `hugo server`. In the absence of a `config/development` directory, Hugo uses the `config/_default` directory.
1. `config/production/hugo.toml`
    - Include this section only:

      {{< code-toggle file=hugo >}}
      [services.googleAnalytics]
      ID = 'G-PPPPPPPPP'
      {{< /code-toggle >}}

    - You do not need to include other settings in this file. Include only those settings that are specific to your production environment. Hugo overwrites the default configuration with these settings.
    - By default, Hugo sets its `environment` to `production` when running `hugo build`. The analytics code uses the `G-PPPPPPPPP` tag ID.

1. `config/staging/hugo.toml`

    - Include this section only:

      {{< code-toggle file=hugo >}}
      [services.googleAnalytics]
      ID = 'G-SSSSSSSSS'
      {{< /code-toggle >}}

    - You do not need to include other settings in this file. Include only those settings that are specific to your staging environment. Hugo overwrites the default configuration with these settings.
    - To build your staging site, run `hugo build --environment staging`. The analytics code uses the `G-SSSSSSSSS` tag ID.

## Merge configuration settings

Hugo merges configuration settings from [modules](g), including [themes](g), prioritizing the project's own settings. This is distinct from combining configuration files with the `--config` flag, or splitting configuration across a [configuration directory](#configuration-directory), both of which always overwrite keys of the same name. Consider this simplified project structure with two themes:

```tree
project/
├── themes/
│   ├── theme-a/
│   │   └── hugo.toml
│   └── theme-b/
│       └── hugo.toml
└── hugo.toml
```

The project configuration lists both themes:

{{< code-toggle file=hugo >}}
baseURL = 'https://example.org/'
locale = 'en-US'
title = 'My New Hugo Site'
theme = ['theme-a','theme-b']
{{< /code-toggle >}}

Hugo merges settings in this order:

1. Project configuration (`hugo.toml` in the project root)
1. `theme-a` configuration
1. `theme-b` configuration

### Merge strategy

The `_merge` setting within each [configuration category](#general-settings-and-categories) controls _which_ settings are merged and _how_ they are merged.

You can set `_merge` at any level of nesting within a category, not only at its top level. When merging a nested table, Hugo uses the `_merge` value set on that table if present, or inherits the value from its nearest ancestor. For example, to change the merge strategy for a single Goldmark extension without affecting the rest of the `markup` category:

{{< code-toggle file=hugo >}}
[markup.goldmark.extensions.typographer]
_merge = 'deep'
{{< /code-toggle >}}

Set `_merge` to one of these values:

`none`
: Do not merge.

`shallow`
: Add values for new keys only.

`deep`
: Add values for new keys, and merge values for existing keys.

You don't need to be as verbose as the default setup below. A `_merge` value set higher up is inherited if not set lower down.

{{< code-toggle file=hugo dataKey="config_helpers.mergeStrategy" skipHeader=true />}}

### Root-level merge strategy

You can also set `_merge` at the root of your project configuration, outside of any configuration category, to change this behavior for the whole project:

{{< code-toggle file=hugo >}}
_merge = 'none'
baseURL = 'https://example.org/'
locale = 'en-US'
title = 'My New Hugo Site'
theme = ['theme-a','theme-b']
{{< /code-toggle >}}

A root-level `_merge` set to `none` disables merging of module configuration entirely, regardless of any `_merge` value set on individual configuration categories. A root-level `_merge` set to `shallow` or `deep` instead changes the default merge strategy for configuration categories that do not specify their own `_merge` value. A root-level `_merge` set to `deep` also merges module values for general settings and slice-typed categories that the project configuration does not define, such as `copyright`, `disableKinds`, and `cascade`.

> [!NOTE]
> Hugo can merge map configuration values from modules into the project configuration, but never combines two slices. If the project configuration defines a key whose value is a slice, Hugo uses the project's slice and ignores the module's slice. If the project configuration does not define the key, Hugo copies the module's slice, subject to the merge strategy. This applies to any key whose value is a slice, such as each menu in `menus`, which maps menu names to slices of menu entries, and the per-kind format lists in `outputs`.

### Security implications

Most configuration categories default to a `none` merge strategy specifically to protect your project from third-party modules. Hugo never merges the `security`, `newContentEditor`, and `build.publishTargets` settings from modules, regardless of the `_merge` value, so you must define them in your project configuration.

> [!WARNING]
> Setting `_merge` to `shallow` or `deep` removes that protection, whether applied directly to a security-sensitive key such as `markup`, or set at the root of your configuration to change the default for every key. A root-level `_merge` set to `deep` also allows modules to set general settings that your project configuration does not define, including the legacy `enableInlineShortcodes` setting, which enables inline shortcodes. Only use a permissive `_merge` value for these keys if you trust every module in your project.

## Localized settings

In a multilingual project, you can define some settings separately for each language by nesting them under the language key. For example, this configuration defines a different title and subtitle for each language:

{{< code-toggle file=hugo >}}
[languages.de]
title = 'Projekt Dokumentation'
weight = 1
[languages.de.params]
subtitle = 'Referenz, Tutorials und Erklärungen'
[languages.en]
title = 'Project Documentation'
weight = 2
[languages.en.params]
subtitle = 'Reference, Tutorials, and Explanations'
{{< /code-toggle >}}

If you do not define a setting for a language, Hugo uses the value from the root of your project configuration. When you define a configuration category other than `params` for a language, that definition replaces the entire category from the root of your project configuration. The languages page describes this behavior and lists the [localized settings][] that you can define separately for each language.

## Environment variables

You can also configure settings using operating system environment variables:

```sh
export HUGO_BASEURL=https://example.org/
export HUGO_ENABLEGITINFO=true
hugo
```

The above configures the [`baseURL`][] and [`enableGitInfo`][] settings and then builds your project.

An environment variable overrides the same setting in your project configuration, and a command-line flag overrides both, as described in the [order of precedence](#order-of-precedence).

Environment variables simplify configuration for [CI/CD](g) platforms by allowing you to set values directly within their respective configuration and workflow files.

> [!NOTE]
> Environment variable names must be prefixed with `HUGO_`.
>
> To set site parameters, prefix the name with `HUGO_PARAMS_`.

For snake_case variable names, the standard `HUGO_` prefix won't work. Hugo infers the delimiter from the first character following `HUGO`. This allows for variations like `HUGOxPARAMSxAPI_KEY=abcdefgh` using any [permitted delimiter][].

In addition to configuring standard settings, environment variables may be used to override default values for certain internal settings:

`DART_SASS_BINARY`
: (`string`) The absolute path to the Dart Sass executable. By default, Hugo searches for the executable in each of the paths in the `PATH` environment variable.

  You must also add the absolute path to the [`security.exec.allow`][] allowlist, otherwise Hugo fails to run the executable. A value you set for `security.exec.allow` replaces the default value, so include the default patterns to continue allowing those executables.

`HUGO_ENVIRONMENT`
: (`string`) The build environment. The `--environment` command-line flag overrides this value. Default is `development` when running `hugo server`, and `production` otherwise.

`HUGO_FILE_LOG_FORMAT`
: (`string`) A format string for the file path, line number, and column number displayed when reporting errors, or when calling the `Position` method from a shortcode or Markdown render hook. Valid tokens are `:file`, `:line`, and `:col`. Default is `":file::line::col"`, where the quotation marks are part of the format.

`HUGO_MEMORYLIMIT`
: (`float64`) The amount of memory, in gigabytes, that Hugo can use for its in-memory caches while building your project, such as `0.5` or `4`. When memory usage exceeds this value, Hugo evicts entries from the caches. This value does not limit the total memory that Hugo uses, so set it lower than the available system memory. To see how Hugo manages memory during the build, run `hugo build --logLevel info` and look for the `dynacache` label in the output. Default is 25% of total system memory.

`HUGO_NUMWORKERMULTIPLIER`
: (`int`) The number of workers used in parallel processing. Default is the number of logical CPUs.

## Order of precedence

Hugo determines the value of each setting from these sources, listed from lowest to highest precedence:

1. The default value
1. Your project configuration, including settings from the [configuration directory](#configuration-directory) and settings [merged from modules](#merge-configuration-settings)
1. An operating system environment variable, such as `HUGO_BUILDDRAFTS`
1. A command-line flag, such as `--buildDrafts`

For a conflicting setting, the value from the source with the highest precedence wins. For example, Hugo includes draft content when you run this command, because the command-line flag overrides the environment variable:

```sh
HUGO_BUILDDRAFTS=false hugo build --buildDrafts
```

The same applies to the environment. If you set both the `HUGO_ENVIRONMENT` environment variable and the `--environment` flag, Hugo uses the value from the flag, both to select the environment-specific configuration directory and as the value returned by the [`hugo.Environment`][] function.

## Current configuration

Display the complete project configuration with:

```sh
hugo config
```

The `hugo config` command prints every key in lowercase. Display a specific configuration setting with a case-insensitive search:

```sh
hugo config | grep -i [key]
```

Display the configured file mounts with:

```sh
hugo config mounts
```

[Google tag ID]: https://support.google.com/tagmanager/answer/12326985?hl=en
[JSON]: https://datatracker.ietf.org/doc/html/rfc7159
[TOML]: https://toml.io/en/latest
[YAML]: https://yaml.org/spec/
[`baseURL`]: /configuration/all/#baseurl
[`enableGitInfo`]: /configuration/all/#enablegitinfo
[`hugo.Environment`]: /functions/hugo/environment/
[`imaging`]: /configuration/all/#imaging
[`locale`]: /configuration/all/#locale
[`params`]: /configuration/all/#params
[`security.exec.allow`]: /configuration/security/#execallow
[`title`]: /configuration/all/#title
[localized settings]: /configuration/languages/#localized-settings
[permitted delimiter]: https://pubs.opengroup.org/onlinepubs/000095399/basedefs/xbd_chap08.html
