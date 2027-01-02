---
title: Publish build hooks
linkTitle: Publish
description: Create publish build hook templates to generate and publish site-wide files such as edge workers, redirects, and manifests.
---

{{< new-in 0.175.0 />}}

## Usage

A publish build hook is a [build hook][] that returns one or more [resources](g) for Hugo to publish. Use it for files that don't belong to any single page, such as a Cloudflare Worker script, a `_redirects` file, or a manifest.

To use a publish hook, create a template and enable it in your configuration. Hugo invokes each enabled hook once per build, after rendering all pages in all sites, and again on every full rebuild. In a multihost project, Hugo publishes the resources to every host.

## Configuration

Enable a hook by adding its name to `build.hooks.publish`. For example, to invoke the template `layouts/_build/publish-hello.html`:

{{< code-toggle file=hugo >}}
[build.hooks.publish.hello]
outputFormat = 'html'
publishDir = '.netlify/v1/edge-functions'
[build.hooks.publish.hello.params]
path = '/hello'
{{< /code-toggle >}}

All settings are optional:

`outputFormat`
: (`string`) The name of the [output format](g) to invoke the template in. This determines which template Hugo uses and how it renders page content, for example which [render hooks][] it uses. It does not affect the name or type of the published files. The build fails if the output format is not enabled for any site. Default is `html`.

`params`
: (`map`) Parameters available to the template as `.Params`.

`publishDir`
: (`string`) The directory to publish to, relative to the root of your project, for files that don't belong in the `public` directory. It must be allowed by the [`security.allowPublishDir`][] setting. Hugo does not remove stale files from this directory, and does not write to it when rendering to memory. Default is the `public` directory.

### Hooks in modules

A module or theme can provide hook templates, but Hugo does not invoke them until you enable them. If the module also provides the configuration, set the [merge strategy][] to enable the hook with the module's settings:

{{< code-toggle file=hugo >}}
[build.hooks.publish.hello]
_merge = 'deep'
{{< /code-toggle >}}

Settings in your project take precedence, so you can override a single parameter. To enable all publish hooks configured by your modules, set `_merge` on `build.hooks.publish` instead. Only do this if you trust all of your modules.

## Context

Publish build hook templates receive a [context](g) with these fields:

`Params`
: (`map`) The parameters from the hook's configuration.

`Site`
: (`page.Site`) The [`Site`][] object: the default site if it matches the template and has the output format enabled, otherwise the first site that does. All pages are shifted to that output format.

Use [`hugo.Sites`][] to access all sites.

## Return value

Use the [`return`][] statement to return a resource or a [slice](g) of resources:

- Returning no value, `nil`, or an empty slice publishes nothing.
- Returning any other type fails the build.

The build fails if two hooks publish to the same path.

## Template selection

Name the template `publish-<name>` followed by the identifiers and suffix of the output format, and place it in the `layouts/_build` directory:

```tree
layouts/
└── _build/
    ├── publish-events.calendar.ics
    ├── publish-feed.json
    └── publish-redirects.html
```

The build fails if an enabled hook has no template for its output format. Include a language identifier, such as `publish-redirects.nn.html`, to limit the template to matching sites.

A template in your project overrides a module's template with the same file name.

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

{{< code-toggle file=hugo >}}
[build.hooks.publish.redirects]
{{< /code-toggle >}}

### Cloudflare Worker

This example composes the handlers listed in the configuration into one Cloudflare Worker script. Each handler returns a `Response`, or `undefined` to pass the request on to the next handler:

```go-html-template {file="layouts/_build/publish-worker.html" copy=true}
{{ $imports := slice }}
{{ $chain := slice }}
{{ range $i, $handler := .Params.handlers }}
  {{ $imports = $imports | append (printf "import h%d from '%s';" $i $handler) }}
  {{ $chain = $chain | append (printf "(await h%d(request, env, ctx))" $i) }}
{{ end }}
{{ $src := printf "%s\nexport default { async fetch(request, env, ctx) { return %s ?? env.ASSETS.fetch(request); } };" (delimit $imports "\n") (delimit $chain " ?? ") }}
{{ $opts := dict "targetPath" "_worker.js" "format" "esm" "params" .Params }}
{{ return (slice
  (resources.FromString "workers/_entry.js" $src | js.Build $opts)
  (resources.FromString ".assetsignore" "_worker.js\n")
) }}
```

List the handlers, relative to the `assets` directory, in the order to call them. These can include files mounted by modules:

{{< code-toggle file=hugo >}}
[build.hooks.publish.worker.params]
handlers = ['workers/analytics.js', 'workers/search.js']
{{< /code-toggle >}}

> [!WARNING]
> Hugo publishes the script, including its parameters, to the `public` directory. The `.assetsignore` file prevents Cloudflare from serving it, but other hosts may not honor that file. Do not include secrets.

### Netlify Edge Function

This example publishes `assets/edge/hello.js` as a Netlify Edge Function. Netlify requires the `config` object to be a static literal, so the template appends it to the script:

```go-html-template {file="layouts/_build/publish-hello.html" copy=true}
{{ $js := resources.Get "edge/hello.js" | js.Build (dict "format" "esm" "params" .Params) }}
{{ $config := printf "export const config = %s;" (dict "path" .Params.path | jsonify) }}
{{ return (resources.FromString "hello.js" (printf "%s\n%s\n" $js.Content $config)) }}
```

Publish it to the directory where Netlify looks for edge functions created by the build:

{{< code-toggle file=hugo >}}
[build.hooks.publish.hello]
publishDir = '.netlify/v1/edge-functions'
[build.hooks.publish.hello.params]
path = '/hello'
{{< /code-toggle >}}

[`hugo.Sites`]: /functions/hugo/sites/
[`return`]: /functions/go-template/return/
[`security.allowPublishDir`]: /configuration/security/#allowpublishdir
[`Site`]: /methods/site/
[build hook]: /build-hooks/introduction/
[merge strategy]: /configuration/introduction/#merge-strategy
[render hooks]: /render-hooks/introduction/
