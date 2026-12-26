---
title: Configure server
linkTitle: Server
description: Configure the headers and redirects of the development server.
---

## Usage

The `server` key configures the headers and redirects of Hugo's development server. These settings are exclusive to Hugo's development server, so define them in a `server` file in the `development` subdirectory of the [configuration directory][]:

```tree
project/
└── config/
    ├── _default/
    │   └── hugo.toml
    └── development/
        └── server.toml
```

## Settings

This is the default configuration:

{{< code-toggle config=server />}}

By default, the development server redirects requests for URLs that don't exist to `/404.html`, as described in [404 errors](#404-errors).

### Headers

Use the `headers` key to define a slice of header rules, which add headers to server responses to facilitate testing, particularly for features such as [Content Security Policies][]:

{{< code-toggle file=config/development/server >}}
[[headers]]
for = '/**'

[headers.values]
X-Frame-Options = 'DENY'
X-XSS-Protection = '1; mode=block'
X-Content-Type-Options = 'nosniff'
Referrer-Policy = 'strict-origin-when-cross-origin'
Content-Security-Policy = 'script-src localhost:1313'
{{< /code-toggle >}}

Each header rule accepts these settings:

`for`
: (`string`) A [glob pattern](g) matching the request path. Hugo adds the headers to the response for every request that matches.

`values`
: (`map`) A map from header names to header values.

### Redirects

Use the `redirects` key to define a slice of redirect rules. Hugo applies only the first rule that matches the request, so place more specific rules before more general ones. This rule rewrites every request in the `myspa` directory to the root of that directory:

{{< code-toggle file=config/development/server >}}
[[redirects]]
from = '/myspa/**'
to = '/myspa/'
status = 200
force = false
{{< /code-toggle >}}

The `200` status code in this example triggers a URL rewrite. Instead of redirecting the browser, Hugo serves the content of the `to` URL at the requested URL, which [single-page applications][] need.

Each redirect rule accepts these settings:

`force`
: (`bool`) Whether to force a redirect even if there is existing content in the path. Default is `false`.

`from`
: (`string`) A [glob pattern](g) matching the requested URL. Set `from`, `fromRe`, or both.

`fromHeaders`
: {{< new-in 0.144.0 />}}
: (`map`) A map from request header names to glob patterns for their values. The request URL and every listed header value must match the rule. An empty map accepts any request headers.

`fromRe`
: {{< new-in 0.144.0 />}}
: (`string`) A [regular expression](g) used to match the requested URL. If you set both `from` and `fromRe`, the URL can match either pattern. Capture groups from the regular expression are accessible in the `to` field as `$1`, `$2`, and so on.

`status`
: (`int`) The HTTP status code to use for the redirect. A status code of `200` triggers a URL rewrite.

`to`
: (`string`) The URL to forward the request to.

## 404 errors

If you define other redirects, add the 404 redirect yourself, because Hugo adds it only when you define no redirects:

{{< code-toggle file=config/development/server >}}
[[redirects]]
force = false
from = '/**'
to = '/404.html'
status = 404
{{< /code-toggle >}}

For multilingual projects, add a 404 redirect for each language, and define the redirect for the default language last. These examples apply to a project that defines `en` and `fr` languages, with `en` as the default language.

When [`defaultContentLanguageInSubdir`][] is `false` in your project configuration, Hugo publishes the 404 page for the default language to the root of the `public` directory, so redirect to `/404.html`:

{{< code-toggle file=config/development/server >}}
[[redirects]]
from = '/fr/**'
to = '/fr/404.html'
status = 404

[[redirects]]
from = '/**'
to = '/404.html'
status = 404
{{< /code-toggle >}}

When `defaultContentLanguageInSubdir` is `true`, Hugo publishes the 404 page for the default language to the `en` subdirectory, so redirect to `/en/404.html`:

{{< code-toggle file=config/development/server >}}
[[redirects]]
from = '/fr/**'
to = '/fr/404.html'
status = 404

[[redirects]]
from = '/**'
to = '/en/404.html'
status = 404
{{< /code-toggle >}}

[Content Security Policies]: https://developer.mozilla.org/en-US/docs/Web/HTTP/Guides/CSP
[`defaultContentLanguageInSubdir`]: /configuration/all/#defaultcontentlanguageinsubdir
[configuration directory]: /configuration/introduction/#configuration-directory
[single-page applications]: https://en.wikipedia.org/wiki/Single-page_application
