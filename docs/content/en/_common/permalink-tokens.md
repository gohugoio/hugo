---
params:
  comment: Do not remove front matter.
---

`:year`
: The 4-digit year as defined in the front matter `date` field.

`:month`
: The 2-digit month as defined in the front matter `date` field.

`:monthname`
: The name of the month as defined in the front matter `date` field.

`:day`
: The 2-digit day as defined in the front matter `date` field.

`:weekday`
: The 1-digit day of the week as defined in the front matter `date` field  (Sunday = `0`).

`:weekdayname`
: The name of the day of the week as defined in the front matter `date` field.

`:yearday`
: The 1- to 3-digit day of the year as defined in the front matter `date` field.

`:section`
: The content's section.

`:sectionslug`
: {{< new-in 0.149.0 />}}
: The content's section using slugified section name. The slugified section name is the `slug` as defined in front matter, else the `title` as defined in front matter, else the automatic title.

`:sections`
: The content's sections hierarchy. To select some of the sections, use _slice syntax_ in the form `[START:END]`, where `START` is the position of the first section to include, and `END` is the position after the last section to include. Positions start at `0`, and `last` is the position of the last section. For example:

  - `:sections[1:]` includes all but the first section.
  - `:sections[:last]` includes all but the last section.
  - `:sections[last]` includes only the last section.
  - `:sections[1:3]` includes the second and third sections.

  Hugo does not report an error if a position is out of range.

`:sectionslugs`
: {{< new-in 0.149.0 />}}
: The content's sections hierarchy using slugified section names. The slugified section name is the `slug` as defined in front matter, else the `title` as defined in front matter, else the automatic title. To select some of the sections, use the slice syntax described for the [`:sections`](#sections) token.

`:title`
: The `title` as defined in front matter, else the automatic title. Hugo generates titles automatically for section, taxonomy, and term pages that are not backed by a file.

`:slug`
: The `slug` as defined in front matter, else the `title` as defined in front matter, else the automatic title. Hugo generates titles automatically for section, taxonomy, and term pages that are not backed by a file.

`:filename`
: {{< deprecated-in 0.144.0 />}}
: Use the [`:contentbasename`](#contentbasename) token instead.

`:slugorfilename`
: {{< deprecated-in 0.144.0 />}}
: Use the [`:slugorcontentbasename`](#slugorcontentbasename) token instead.

`:contentbasename`
: {{< new-in 0.144.0 />}}
: The [content base name][].

`:slugorcontentbasename`
: {{< new-in 0.144.0 />}}
: The `slug` as defined in front matter, else the [content base name][].

For time-related values, you can also use the layout string components defined in Go's [`time`][] package. For example:

{{< code-toggle file=hugo >}}
permalinks:
  page:
    posts: /:06/:1/:2/:title/
{{< /code-toggle >}}

[`time`]: https://pkg.go.dev/time#pkg-constants
[content base name]: /methods/page/file/#contentbasename
