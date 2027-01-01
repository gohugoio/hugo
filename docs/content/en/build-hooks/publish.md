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

Use the [`return`][] statement to return a resource, a [publish target](#publish-targets), or a [slice](g) of these:

- Returning no value, `nil`, or an empty slice publishes nothing.
- Returning any other type fails the build.

## Publish targets

By default, Hugo publishes the resources to the `public` directory. Some files don't belong there, such as Netlify Edge Functions. To publish to another directory, return a [map](g) with the name of the target and the resources:

```go-html-template
{{ return (dict "target" "netlify-edge" "resources" $resources) }}
```

Map the name to a directory in your project configuration with the [`publishTargets`][] setting. The build fails if the target is not configured.

Modules cannot configure publish targets, so if your module uses one, document the configuration that the project needs.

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

### Netlify Edge Function

This example publishes `assets/edge/hello.js` as a Netlify Edge Function. Netlify requires the `config` object to be a static literal, so the template appends it to the script:

```go-html-template {file="layouts/_build/publish-hello.html" copy=true}
{{ $js := resources.Get "edge/hello.js" | js.Build (dict "format" "esm") }}
{{ $config := printf "export const config = %s;" (dict "path" "/hello" | jsonify) }}
{{ $function := resources.FromString "hello.js" (printf "%s\n%s\n" $js.Content $config) }}
{{ return (dict "target" "netlify-edge" "resources" $function) }}
```

Map the target to the directory where Netlify looks for edge functions created by the build:

{{< code-toggle file=hugo >}}
[build.publishTargets]
netlify-edge = '.netlify/v1/edge-functions'
{{< /code-toggle >}}

[`hugo.Sites`]: /functions/hugo/sites/
[`publishTargets`]: /configuration/build/#publishtargets
[`return`]: /functions/go-template/return/
[`Site`]: /methods/site/
[build hook]: /build-hooks/introduction/
[render hooks]: /render-hooks/introduction/
