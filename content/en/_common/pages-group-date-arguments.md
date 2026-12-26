---
params:
  comment: Do not remove front matter.
---

`LAYOUT`
: (`string`) The format of the value that the [`Key`](#key) method returns for each group, either a [layout string][] or a [localization token][], as described for the [`time.Format`][] function. The value is [localized](g) for the current language and region. Hugo sorts the pages by date, then places consecutive pages with the same formatted date in the same group. If the layout omits a larger unit of time, such as a layout that includes the month but not the year, the method may return more than one group with the same formatted date.

`SORT`
: (`string`) The sort order of the groups, and of the pages within each group, either `asc` or `desc`. The value is case-insensitive. Default is `desc`.

[`time.Format`]: /functions/time/format/
[layout string]: /functions/time/format/#layout-string
[localization token]: /functions/time/format/#localization
