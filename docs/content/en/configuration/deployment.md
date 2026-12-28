---
title: Configure deployment
linkTitle: Deployment
description: Configure deployments to Amazon S3, Azure Blob Storage, or Google Cloud Storage.
---

## Usage

The `deployment` key controls how the `hugo deploy` command deploys your site to Amazon S3, Azure Blob Storage, or Google Cloud Storage. This configuration is only relevant when running `hugo deploy`, as described in [deploy with Hugo][].

The `confirm`, `dryRun`, `force`, `invalidateCDN`, `maxDeletes`, `target`, and `workers` settings each have a [`hugo deploy`][] command-line flag of the same name, such as `--dryRun`, that overrides the setting in your project configuration.

## Settings

This is the default configuration:

{{< code-toggle config=deployment />}}

`confirm`
: (`bool`) Whether to prompt for confirmation before deploying. Default is `false`.

`dryRun`
: (`bool`) Whether to simulate the deployment without any remote changes. Default is `false`.

`force`
: (`bool`) Whether to re-upload all files. Default is `false`.

`invalidateCDN`
: (`bool`) Whether to invalidate the CDN cache listed in the deployment target. Default is `true`.

`maxDeletes`
: (`int`) The maximum number of files to delete, or `-1` to disable the limit. If the number of files to delete exceeds this value, Hugo logs a warning and deletes none of them. Default is `256`.

`order`
: (`[]string`) An ordered slice of [regular expressions](g) that determines upload priority (left to right). Files not matching any expression are uploaded last.

`target`
: (`string`) The target deployment [`name`](#name). Hugo reports an error if no target has this name. Default is the first target.

`workers`
: (`int`) The number of concurrent workers to use when uploading files. If this value is less than `1`, Hugo uses `10`. Default is `10`.

### Targets

Use the `targets` key to define a slice of deployment targets, such as "staging" or "production". Each target accepts these settings:

`cloudFrontDistributionID`
: (`string`) The CloudFront Distribution ID, applicable if you are using the Amazon Web Services CloudFront CDN. Hugo invalidates the CDN when deploying this target.

`exclude`
: (`string`) A case-insensitive [glob pattern](g) matching files to exclude when deploying to this target. Local files failing the include/exclude filters are not uploaded, and remote files failing these filters are not deleted.

`googleCloudCDNOrigin`
: (`string`) The Google Cloud project and CDN origin to invalidate when deploying this target, specified as `<project>/<origin>`.

`include`
: (`string`) A case-insensitive [glob pattern](g) matching files to include when deploying to this target. Local files failing the include/exclude filters are not uploaded, and remote files failing these filters are not deleted.

`name`
: (`string`) An arbitrary name for this target.

`stripIndexHTML`
: (`bool`) Whether to map files named `<dir>/index.html` to `<dir>/` on the remote (except for the root `index.html`). For example, Hugo uploads `about/index.html` with the key `about/`. This is useful for key-value cloud storage, such as Amazon S3, Google Cloud Storage, and Azure Blob Storage, to align canonical URLs with object keys. Default is `false`.

`url`
: (`string`) The [destination URL](#destination-urls) for deployment.

### Matchers

Use the `matchers` key to define a slice of matchers, each applying settings to files whose paths match the given pattern. Hugo applies only the first matcher whose pattern matches a file's path, so place more specific matchers before more general ones. Each matcher accepts these settings:

`cacheControl`
: (`string`) The caching attributes to use when serving the blob, as defined by the [`Cache-Control`][] HTTP header.

`contentEncoding`
: (`string`) The encoding used for the blob's content, if any, as defined by the [`Content-Encoding`][] HTTP header.

`contentType`
: (`string`) The media type of the blob being written, as defined by the [`Content-Type`][] HTTP header.

`force`
: (`bool`) Whether to re-upload matching files. Useful when other route-determined metadata, such as `contentType`, has changed. Default is `false`.

`gzip`
: (`bool`) Whether to gzip matching files before upload. When `true`, Hugo sets the content encoding to `gzip`, overriding the [`contentEncoding`](#contentencoding) setting. Default is `false`.

`pattern`
: (`string`) A [regular expression](g) used to match paths. Hugo matches the path of each file relative to the `public` directory, without a leading slash, such as `css/main.css`. Paths are converted to use forward slashes (`/`) before matching.

## Destination URLs

Set the [`url`](#url) of each target to a URL in one of these formats:

Service|URL example
:--|:--
Amazon Simple Storage Service (S3)|`s3://my-bucket?region=us-west-1`
Azure Blob Storage|`azblob://my-container?storage_account=my-account`
Google Cloud Storage (GCS)|`gs://my-bucket`

With Google Cloud Storage you can target a subdirectory:

```text
gs://my-bucket?prefix=a/subdirectory
```

You can also deploy to storage servers compatible with Amazon S3 such as:

- [Ceph][]
- [MinIO][]
- [SeaweedFS][]

For example, the `url` for a MinIO deployment target might resemble this:

```text
s3://my-bucket?endpoint=https://my.minio.instance&awssdk=v2&use_path_style=true&disable_https=false
```

## Examples

This example defines production and staging targets, and applies cache and compression settings to matching files:

{{< code-toggle file=hugo >}}
[deployment]
  order = ['\.jpg$', '\.gif$']
  [[deployment.matchers]]
    cacheControl = 'max-age=31536000, no-transform, public'
    gzip = true
    pattern = '^.+\.(js|css|svg|ttf)$'
  [[deployment.matchers]]
    cacheControl = 'max-age=31536000, no-transform, public'
    gzip = false
    pattern = '^.+\.(png|jpg)$'
  [[deployment.matchers]]
    contentType = 'application/xml'
    gzip = true
    pattern = '^sitemap\.xml$'
  [[deployment.matchers]]
    gzip = true
    pattern = '^.+\.(html|xml|json)$'
  [[deployment.targets]]
    url = 's3://my-production-bucket?region=us-west-1'
    cloudFrontDistributionID = 'E1234567890ABCDEF0'
    exclude = '**.{heic,psd}'
    name = 'production'
  [[deployment.targets]]
    url = 's3://my-staging-bucket?region=us-west-1'
    exclude = '**.{heic,psd}'
    name = 'staging'
{{< /code-toggle >}}

[Ceph]: https://docs.ceph.com/en/latest/
[MinIO]: https://www.min.io/
[SeaweedFS]: https://github.com/seaweedfs/seaweedfs
[`Cache-Control`]: https://developer.mozilla.org/en-US/docs/Web/HTTP/Reference/Headers/Cache-Control
[`Content-Encoding`]: https://developer.mozilla.org/en-US/docs/Web/HTTP/Reference/Headers/Content-Encoding
[`Content-Type`]: https://developer.mozilla.org/en-US/docs/Web/HTTP/Reference/Headers/Content-Type
[`hugo deploy`]: /commands/hugo_deploy/
[deploy with Hugo]: /host-and-deploy/deploy-with-hugo/
