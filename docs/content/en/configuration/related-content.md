---
title: Configure related content
linkTitle: Related content
description: Configure the indices, weights, and threshold that Hugo uses to identify related content.
---

## Usage

The `related` key controls how Hugo identifies related content. Use the [`Pages.Related`][] method to render related content in your templates.

> [!NOTE]
> If you define the `related` key in your project configuration, Hugo does not apply the default values of the settings that you omit, including the default indices. For example, if you define only the `threshold` setting, Hugo has no indices, and the `Pages.Related` method returns no pages. Define every setting that you need, using the [default configuration](#settings) as a starting point.

You can define these settings separately for each language, as described in [localized settings][].

## Settings

This is the default configuration:

{{< code-toggle config=related />}}

`includeNewer`
: (`bool`) Whether to include pages with a later publish date than the given page in the result. If `true`, the related content of older pages changes when you add new pages. Default is `false`.

`threshold`
: (`int`) The minimum relevance score, in the range `[0, 100]`, that a page must reach to be included in the result. A lower value returns more matches, some of which may be less relevant. Default is `80`.

`toLower`
: (`bool`) Whether to convert the indexed values and the search keywords of every index to lowercase, so that matches are not case-sensitive. If `true`, Hugo ignores the [`toLower`](#tolower-1) setting of each index. Default is `false`.

### Indices

Use the `indices` key to define a slice of indices. The default indices include `tags` only when you define a `tag` taxonomy. Each index accepts these settings:

`applyFilter`
: (`bool`) Whether to filter the headings of each page in the result to those that match, returned by the [`HeadingsFiltered`][] method on a `Page` object. This setting applies only to indices of type `fragments`. Default is `false`.

`cardinalityThreshold`
: (`int`) The percentage threshold, in the range `[0, 100]`, above which indexed values are removed from the index. For example, a value of `60` removes all indexed values that appear in more than 60% of the documents. A value of `0` disables filtering. Default is `0`.

`minTokenLength`
: {{< new-in 0.166.0 />}}
: (`int`) When [`tokenize`](#tokenize) is `true`, the minimum token length in Unicode [code points](g). Use this to exclude short words such as `a`, `in`, and `the`, regardless of their frequency. This setting is applied before [`cardinalityThreshold`](#cardinalitythreshold), so excluded tokens never enter the index. Default is `0`, meaning no minimum.

`name`
: (`string`) The index name, which identifies the front matter key to index, such as `keywords`, `date`, or `params.tags`. The key is either a [predefined field][] or a [page parameter][], and its value must be a string, a slice of strings, or a date. Any other data type, such as an integer, causes the build to fail.

  {{< new-in 0.173.0 >}}
  Use the `params` prefix to identify a page parameter in the `name` setting.
  {{< /new-in >}}

  To index a page parameter, include the `params` prefix, such as `params.tags`. To index a nested page parameter, use dot notation, such as `params.book.genres`.

  For an index of type `fragments`, the name is optional, because the index includes the fragment identifiers of each page whether or not you set a name. To also relate a page to headings on other pages, set the name to a page parameter, such as `params.fragmentrefs`, and set the value of that parameter in front matter to a slice of fragment identifiers, such as `[install-hugo]`.

`pattern`
: (`string`) The [layout string][] that Hugo uses to format each date before indexing it. This setting applies only to indices of dates. Pages whose dates produce the same string match. For example, with `2006`, pages from the same year match, and with `200601`, pages from the same year and month match. Default is `2006`.

`tokenize`
: {{< new-in 0.166.0 />}}
: (`bool`) Whether to tokenize string values by splitting on whitespace before indexing. Default is `false`.

  For indices of type `fragments`, non-heading fragments such as [description list terms][] are always indexed by their exact identifier.

  Tokenizing increases index size in proportion to the number of words per value. Consider setting [`minTokenLength`](#mintokenlength) to exclude short words and [`cardinalityThreshold`](#cardinalitythreshold) to remove high-frequency words from the index.

  Singular and plural forms such as `apple` and `apples` are treated as distinct words, and [CJK](g) languages and other scripts without whitespace word boundaries are not supported.

`toLower`
: (`bool`) Whether to convert the indexed values and the search keywords of the index to lowercase, so that matches are not case-sensitive. If the top-level [`toLower`](#tolower) setting is `true`, Hugo ignores this setting. Default is `false`.

`type`
: (`string`) The type of index. A `basic` index indexes the value of the field or parameter identified by [`name`](#name). A `fragments` index also indexes the [fragment](g) identifiers of each page, such as the identifiers of its headings, so that you can [find content related by heading][]. One of `basic` or `fragments`. Default is `basic`.

`weight`
: (`int`) The importance of the index relative to the other indices. Hugo ignores an index with a weight of `0`. Test different values to see what fits your content best. Default is `0`.

## Examples

### Related by taxonomy terms

Consider a book review site that uses genres and authors as taxonomies. When a visitor views a book review, the site shows a short list of related reviews based on shared authors and genres.

Create the content:

```tree
content/
└── book-reviews/
    ├── book-review-1.md
    ├── book-review-2.md
    ├── book-review-3.md
    ├── book-review-4.md
    └── book-review-5.md
```

Configure the taxonomies:

{{< code-toggle file=hugo >}}
[taxonomies]
author = 'authors'
genre = 'genres'
{{< /code-toggle >}}

Configure the related content identification:

{{< code-toggle file=hugo >}}
[related]
includeNewer = true
threshold = 80
toLower = true
[[related.indices]]
name = 'params.authors'
weight = 2
[[related.indices]]
name = 'params.genres'
weight = 1
{{< /code-toggle >}}

With these weights, a shared author counts twice as much as a shared genre.

Render up to five related reviews with a _partial_ template:

```go-html-template {file="layouts/_partials/related.html" copy=true}
{{ with site.RegularPages.Related . | first 5 }}
  <p>Related content:</p>
  <ul>
    {{ range . }}
      <li><a href="{{ .RelPermalink }}">{{ .LinkTitle }}</a></li>
    {{ end }}
  </ul>
{{ end }}
```

### Related by title words

Consider a blog that shows related posts based on shared words in the title. For example, a post titled "Hugo image processing" should match any post whose title contains `Hugo`, `image`, or `processing`.

Configure the related content identification:

{{< code-toggle file=hugo >}}
[related]
includeNewer = true
threshold = 50
toLower = true
[[related.indices]]
name = 'title'
weight = 1
tokenize = true
minTokenLength = 4
{{< /code-toggle >}}

With `tokenize` set to `true`, Hugo splits each page title on whitespace and indexes the individual words. Setting `minTokenLength` to `4` excludes short words such as `and`, `the`, and `for`. Render the results with the partial template from the previous example.

[`HeadingsFiltered`]: /methods/page/headingsfiltered/
[`Pages.Related`]: /methods/pages/related/
[description list terms]: /configuration/markup/#parserautodefinitiontermid
[find content related by heading]: /content-management/related-content/#index-content-headings
[layout string]: /functions/time/format/#layout-string
[localized settings]: /configuration/languages/#localized-settings
[page parameter]: /content-management/front-matter/#parameters
[predefined field]: /content-management/front-matter/#fields
