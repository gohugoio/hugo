---
title: Format
description: Returns a textual representation of the given time.Time value, formatted according to the given layout string.
params:
  functions_and_methods:
    returnType: string
    signatures: [TIME.Format LAYOUT]
---

## Usage

The `Format` method on a [`time.Time`][] value returns a textual representation of the given time, formatted according to the `LAYOUT` string. Use this method with any `time.Time` value, such as one of the four predefined [front matter dates][] or a value returned by the [`time.AsTime`][] function.

The method does not [localize](g) the result, and does not support localization tokens such as `:date_long`, which it prints as literal text. To localize the result, or to format a date/time value that is not a `time.Time` value, such as a string, use the [`time.Format`][] function instead.

{{% include "/_common/time-layout-string.md" %}}

## Examples

```go-html-template
{{ $t := time "2023-01-27T23:44:58-08:00" }}
{{ $t.Format "2 Jan 2006" }} → 27 Jan 2023
```

Formatting the predefined front matter dates of a page:

```go-html-template
{{ $layout := "2 Jan 2006" }}

{{ .Date.Format $layout }}
{{ .PublishDate.Format $layout }}
{{ .ExpiryDate.Format $layout }}
{{ .Lastmod.Format $layout }}
```

Formatting the date of a page with different layout strings, given this front matter, on a system set to the `America/Los_Angeles` time zone:

{{< code-toggle file=content/example.md fm=true >}}
title = 'About time'
date = 2023-01-27T23:44:58-08:00
{{< /code-toggle >}}

Layout string|Result
:--|:--
`Monday, January 2, 2006`|`Friday, January 27, 2023`
`Mon Jan 2 2006`|`Fri Jan 27 2023`
`January 2006`|`January 2023`
`2006-01-02`|`2023-01-27`
`Monday`|`Friday`
`02 Jan 06 15:04 MST`|`27 Jan 23 23:44 PST`
`Mon, 02 Jan 2006 15:04:05 MST`|`Fri, 27 Jan 2023 23:44:58 PST`
`Mon, 02 Jan 2006 15:04:05 -0700`|`Fri, 27 Jan 2023 23:44:58 -0800`

Converting the value to [UTC](g) with the [`UTC`][] method before formatting it:

```go-html-template
{{ $t := time "2023-01-27T23:44:58-08:00" }}
{{ $t.UTC.Format "2 Jan 2006 3:04:05 PM MST" }} → 28 Jan 2023 7:44:58 AM UTC
```

Formatting the day of the month as an ordinal number with the [`inflect.Humanize`][] function:

```go-html-template
{{ $t := time "2023-01-27T23:44:58-08:00" }}
{{ humanize $t.Day }} of {{ $t.Format "January 2006" }} → 27th of January 2023
```

[`UTC`]: /methods/time/utc/
[`inflect.Humanize`]: /functions/inflect/humanize/
[`time.AsTime`]: /functions/time/astime/
[`time.Format`]: /functions/time/format/
[`time.Time`]: /quick-reference/data-types/#dates-and-times
[front matter dates]: /content-management/front-matter/#dates
