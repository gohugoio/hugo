---
params:
  comment: Do not remove front matter.
---

Use these methods on each element of the ordered taxonomy:

`Count`
: (`int`) Returns the number of pages to which the term is assigned.

`Page`
: (`page.Page`) Returns the [term page](g).

`Pages`
: (`page.Pages`) Returns the pages to which the term is assigned, sorted by [taxonomic weight](g). Use any of the [`Pages`][] methods to sort or group the result.

`Term`
: (`string`) Returns the term, in lowercase.

`WeightedPages`
: (`page.WeightedPages`) Returns the [weighted pages](g) to which the term is assigned, sorted by taxonomic weight.

[`Pages`]: /methods/pages/
