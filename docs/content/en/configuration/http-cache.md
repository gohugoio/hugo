---
title: Configure HTTP cache
linkTitle: HTTP cache
description: Configure caching and polling of remote resources fetched with the resources.GetRemote function.
---

## Usage

The `HTTPCache` key controls caching and polling of remote resources. This configuration is only relevant when using the [`resources.GetRemote`][] function.

Hugo employs a layered caching system.

```mermaid
%%{init: {'theme': 'neutral' } }%%
flowchart TD
  dc[Dynacache]
  --> hc[HTTP cache]
  --> fc[File cache]
```

Dynacache
: An in-memory cache employing a Least Recently Used (LRU) eviction policy. Entries are removed from the cache when changes occur, when they match [cache-busting][] patterns, or under low-memory conditions.

HTTP cache
: An HTTP cache for remote resources as specified in [RFC 9111][]. Optimal performance is achieved when resources include appropriate HTTP cache headers. The HTTP cache utilizes the file cache for storage and retrieval of cached resources.

File cache
: See [configure file caches][].

The HTTP cache involves two key aspects: determining which content to cache, configured with the [`cache`](#cache) key, and defining the frequency with which to check for updates, configured with the [`polls`](#polls) key.

> [!NOTE]
> If you define the `HTTPCache` key in your project configuration, Hugo does not apply the default value of the [`respectCacheControlNoStoreInRequest`](#respectcachecontrolnostoreinrequest) setting if you omit it. For example, if you define only the `cache` key, the `respectCacheControlNoStoreInRequest` setting is `false` instead of `true`. To keep the default behavior, set `respectCacheControlNoStoreInRequest` to `true`. If you omit the `cache` or `polls` key, Hugo applies its default value.

## Settings

This is the default configuration:

{{< code-toggle config=HTTPCache />}}

`respectCacheControlNoStoreInRequest`
: {{< new-in 0.151.0 />}}
: (`bool`) Whether to respect the `no-store` directive in the `Cache-Control` header of the request when fetching remote resources via the [`resources.GetRemote`][] function, such as a header you set with the [`headers`][] option. Default is `true`.

`respectCacheControlNoStoreInResponse`
: {{< new-in 0.151.0 />}}
: (`bool`) Whether to respect the `no-store` directive in the server's `Cache-Control` response header when fetching remote resources via the [`resources.GetRemote`][] function. Default is `false`.

### Cache

Use the `cache` key to select the remote resources that Hugo caches according to the HTTP caching rules. For each selected resource, Hugo returns a fresh cached response from the file cache without contacting the server, and revalidates a stale cached response with the server before using it. For every other resource, Hugo returns the cached response from the file cache, if present, until it expires according to the `maxAge` of the [`getresource`][] file cache.

This is the default configuration, which excludes all resources from the HTTP cache:

{{< code-toggle config=HTTPCache.cache />}}

`for.excludes`
: (`[]string`) A slice of [glob patterns](g) to exclude from caching.

`for.includes`
: (`[]string`) A slice of [glob patterns](g) to cache.

### Polls

Polling is used in watch mode, such as when running `hugo server`, to detect changes in remote resources. Polling can be enabled even if HTTP caching is disabled. Detected changes trigger a rebuild of pages using the affected resource. Polling can be disabled for specific resources, typically those known to be static.

Use the `polls` key to define a slice of polling configurations. Hugo uses the first polling configuration whose patterns match the resource URL, so place more specific configurations first. This is the default configuration, which disables polling:

{{< code-toggle config=HTTPCache.polls />}}

Each polling configuration accepts these settings:

`disable`
: (`bool`) Whether to disable polling for this configuration. Default is `false` for polling configurations that you define.

`for.excludes`
: (`[]string`) A slice of [glob patterns](g) to exclude from polling for this configuration.

`for.includes`
: (`[]string`) A slice of [glob patterns](g) to include in polling for this configuration. If you omit both `for.excludes` and `for.includes`, Hugo disables polling for this configuration, regardless of the `disable` setting.

`high`
: (`int` or `string`) The maximum polling interval expressed as a [duration](g). This is used when the resource is considered stable. Hugo interprets an integer as a number of nanoseconds. If this value is not greater than `low`, Hugo uses 20 seconds. Default is `0s`.

`low`
: (`int` or `string`) The minimum polling interval expressed as a [duration](g). This is used after a recent change and gradually increases towards `high`. Hugo interprets an integer as a number of nanoseconds. If this value is `0s`, Hugo uses 500 milliseconds. Default is `0s`.

## Behavior

Polling and HTTP caching interact as follows:

- With polling enabled, rebuilds are triggered only by actual changes, detected via `ETag` changes (Hugo generates an MD5 hash if the server doesn't provide one).
- If polling is enabled but HTTP caching is disabled, the remote is checked for changes only after the file cache's TTL expires. For example, a `maxAge` of `10h` with a `1s` polling interval is inefficient.
- If both polling and HTTP caching are enabled, changes are checked for even before the file cache's TTL expires. Cached `ETag` and `Last-Modified` values are sent in `If-None-Match` and `If-Modified-Since` headers, respectively, and a cached response is returned on HTTP [304][].

## Examples

Consider a site that renders remote data fetched with the [`resources.GetRemote`][] function. With the default configuration Hugo bypasses the HTTP cache for every remote resource, and polling is disabled. As a result, while running `hugo server` you will not detect changes to the remote data until you restart the server.

The configuration below enables HTTP caching for remote JSON resources, and polls them for changes while watching. Hugo checks as often as every 10 seconds after a recent change, then backs off towards once every 5 minutes when the resource is stable:

{{< code-toggle file=hugo >}}
[HTTPCache.cache.for]
includes = ['**.json']
excludes = []

[[HTTPCache.polls]]
disable = false
high = '5m'
low = '10s'
[HTTPCache.polls.for]
includes = ['**.json']
excludes = []
{{< /code-toggle >}}

The glob patterns are matched against the full remote URL, including any query string, using `/` as the path separator. The matching is case-sensitive. For example, the `**.json` pattern matches `https://example.org/data.json`, but not `https://example.org/DATA.JSON` or `https://example.org/data.json?v=2`. With this configuration Hugo will:

- Cache responses for remote JSON resources in the [file cache][configure file caches], honoring the `ETag` and `Last-Modified` headers returned by the server.
- Detect changes to those resources while watching, triggering a rebuild of every page that depends on them.

[304]: https://developer.mozilla.org/en-US/docs/Web/HTTP/Reference/Status/304
[RFC 9111]: https://datatracker.ietf.org/doc/html/rfc9111
[`getresource`]: /configuration/caches/#getresource
[`headers`]: /functions/resources/getremote/#headers
[`resources.GetRemote`]: /functions/resources/getremote/
[cache-busting]: /configuration/build/#cache-busters
[configure file caches]: /configuration/caches/
