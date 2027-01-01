---
title: Publish build hooks
linkTitle: Publish
description: Create publish build hook templates to generate and publish site-wide files such as edge workers, redirects, and manifests.
---

{{< new-in 0.175.0 />}}

## Usage

A publish build hook is a [build hook][] that returns one or more [resources](g) for Hugo to publish. Use it for files that don't belong to any single page, such as a Cloudflare Worker script, a `_redirects` file, or a manifest.

Hugo invokes each publish hook once per build, after rendering all pages in all sites, and again on every full rebuild. In a multihost project, Hugo publishes the resources to every host.

## Context

Publish build hook templates receive a [`Site`][] object as their [context](g): the default site if it matches the template and has the template's [output format](g) enabled, otherwise the first site that does. All pages are shifted to that output format.

Use [`hugo.Sites`][] to access all sites.

## Return value

Use the [`return`][] statement to return a resource or a [slice](g) of resources:

- Returning no value, `nil`, or an empty slice publishes nothing.
- Returning any other type fails the build.

## Template selection

Name the template `publish-<name>` followed by the identifiers and suffix of the output format, and place it in the `layouts/_build` directory:

```tree
layouts/
└── _build/
    ├── publish-events.calendar.ics
    ├── publish-feed.json
    └── publish-redirects.html
```

Hugo invokes one template for each distinct combination of name and output format, so modules can provide hooks without replacing each other. Use a name that is specific to your module. Include a language identifier, such as `publish-redirects.nn.html`, to limit the hook to matching sites.

The output format determines how Hugo renders page content, for example which [render hooks][] it uses. It does not affect the name or type of the published files. If you don't need a specific output format, use `html`, even when publishing a JSON file.

The build fails if no matching site has the output format enabled.

A template in your project overrides a module's template with the same file name. To disable a module's hook, create an empty template with the same file name.

Unlike other build hooks, Hugo ignores publish hooks in `_build` directories below the root of the `layouts` directory.

## Examples

### Redirects

This example creates a `_redirects` file from the page aliases in all sites:

```go-html-template {file="layouts/_build/publish-redirects.html" copy=true}
{{ $lines := slice }}
{{ range hugo.Sites }}
  {{ range $p := .Pages }}
    {{ range .Aliases }}
      {{ $lines = $lines | append (printf "%s %s 301" . $p.RelPermalink) }}
    {{ end }}
  {{ end }}
{{ end }}
{{ with $lines }}
  {{ return (resources.FromString "_redirects" (delimit . "\n")) }}
{{ end }}
```

### Cloudflare Worker

This example composes the handlers in `assets/workers/handlers`, including those mounted by modules, into one Cloudflare Worker script. Each handler returns a `Response`, or `undefined` to pass the request on to the next handler:

```go-html-template {file="layouts/_build/publish-worker.html" copy=true}
{{ $imports := slice }}
{{ $chain := slice }}
{{ range $i, $r := resources.Match "workers/handlers/*.js" }}
  {{ $imports = $imports | append (printf "import h%d from '%s';" $i (strings.TrimPrefix "/" $r.Name)) }}
  {{ $chain = $chain | append (printf "(await h%d(request, env, ctx))" $i) }}
{{ end }}
{{ if not $chain }}
  {{ return }}
{{ end }}
{{ $src := printf "%s\nexport default { async fetch(request, env, ctx) { return %s ?? env.ASSETS.fetch(request); } };" (delimit $imports "\n") (delimit $chain " ?? ") }}
{{ $opts := dict "targetPath" "_worker.js" "format" "esm" "params" site.Params.workers }}
{{ return (slice
  (resources.FromString "workers/_entry.js" $src | js.Build $opts)
  (resources.FromString ".assetsignore" "_worker.js\n")
) }}
```

> [!WARNING]
> Hugo publishes the script, including its parameters, to the `public` directory. The `.assetsignore` file prevents Cloudflare from serving it, but other hosts may not honor that file. Do not include secrets.

[`hugo.Sites`]: /functions/hugo/sites/
[`return`]: /functions/go-template/return/
[`Site`]: /methods/site/
[build hook]: /build-hooks/introduction/
[render hooks]: /render-hooks/introduction/
