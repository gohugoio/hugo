---
params:
  comment: Do not remove front matter.
---

[`time.Time`][] values are compared by the moment they represent, regardless of time zone. To compare date strings, such as dates in [page parameters](g), convert them with the [`time.AsTime`][] function first.

[`time.AsTime`]: /functions/time/astime/
[`time.Time`]: /quick-reference/data-types/#dates-and-times
