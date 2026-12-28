---
title: Configure versions
linkTitle: Versions
description: Configure the versions in your project, including the default version and the order in which Hugo builds each version.
---

{{< new-in 0.153.0 />}}

## Usage

The `versions` key defines the versions in your project, and the settings that apply to each version.

## Base settings

This is the default configuration:

{{< code-toggle file=hugo >}}
defaultContentVersion = 'v1.0.0'
defaultContentVersionInSubdir = false
{{< /code-toggle >}}

`defaultContentVersion`
: (`string`) The project's [default version](g). When one or more versions are defined, this value must match one of the defined version names. If not set, Hugo uses `v1.0.0` when you define no versions, otherwise the first version in [sort order](#sort-order).

`defaultContentVersionInSubdir`
: (`bool`) Whether to publish the default content version to a subdirectory matching the [`defaultContentVersion`](#defaultcontentversion). Default is `false`.

## Settings

This is the default configuration:

{{< code-toggle config=versions />}}

Each version accepts these settings:

`weight`
: (`int`) The version [weight](g). When set to a non-zero value, this is the primary sort criterion for this version. Default is `0`.

## Version names

{{< new-in 0.155.0 />}}

Name each version with a [semantic version][], such as `v1.2.3`, or a shortened semantic version, such as `v1` or `v1.2`. Hugo treats a shortened semantic version as if the missing parts were zero, so `v1` is equivalent to `v1.0.0` when sorting and comparing versions.

You can also use a name that is not a semantic version, such as `dev` or `latest`. Hugo sorts these names after the semantic versions, as described in [sort order](#sort-order).

## Sort order

Hugo sorts versions by weight in ascending order, then by their semantic version in descending order. Hugo sorts versions whose names are not semantic versions after the others, in ascending alphabetical order. To control the order of such versions, set the `weight` of each one. The sort order affects build order, complement selection, and comparisons such as `>= v2.0.0` in a [dimension matcher](g).

## Examples

This example defines two versions, giving version `v2.0.0` priority over version `v1.0.0`:

{{< code-toggle file=hugo >}}
[versions.'v1.0.0']
weight = 20
[versions.'v2.0.0']
weight = 10
{{< /code-toggle >}}

[semantic version]: https://semver.org/
