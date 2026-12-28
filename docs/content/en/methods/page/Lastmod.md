---
title: Lastmod
description: Returns the last modification date of the given page.
params:
  functions_and_methods:
    returnType: time.Time
    signatures: [PAGE.Lastmod]
---

Set the last modification date in front matter:

{{< code-toggle file=content/news/article-1.md fm=true >}}
title = 'Article 1'
lastmod = 2023-10-19T00:40:04-07:00
{{< /code-toggle >}}

The last modification date is a [`time.Time`][] value. Format and localize the value with the [`time.Format`][] function, or use it with any of the [time methods][].

```go-html-template
{{ .Lastmod | time.Format ":date_medium" }} → Oct 19, 2023
```

In the example above we explicitly set the last modification date in front matter. With Hugo's default configuration, the `Lastmod` method returns the front matter value. Change the [date configuration][] to set fallback values if the last modification date is not defined in front matter, or to use the author date of the last Git commit for the file, as described in [`GitInfo`][].

[`GitInfo`]: /methods/page/gitinfo/
[`time.Format`]: /functions/time/format/
[`time.Time`]: /quick-reference/data-types/#dates-and-times
[date configuration]: /configuration/front-matter/#dates
[time methods]: /methods/time/
