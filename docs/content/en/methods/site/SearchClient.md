---
title: SearchClient
description: Returns the embedded JavaScript search client resource for the given site, or nil if search is disabled.
params:
  functions_and_methods:
    returnType: resource.Resource
    signatures: [SITE.SearchClient]
---

{{< new-in 0.172.0 />}}

## Usage

The `SearchClient` method on a `Site` object returns the embedded JavaScript search client [resource](g) for the given site, or `nil` if you have not enabled search in your [search configuration][].

> [!NOTE]
> Built-in search is experimental. The feature is here to stay, but the configuration settings and JavaScript client API may change before stabilizing.

Each site receives an ES module preconfigured with that site's language stemmer and search index path. Hugo publishes the module lazily when you call its `RelPermalink` or `Permalink` method, and you can transform it with [asset pipeline](g) functions such as `resources.Minify` and `resources.Fingerprint`.

The module exports a `createSearch` function that returns a client object with these methods:

`init`
: Loads `meta.json` for that site. Calling `search`, `list`, or `filters` also initializes the client if needed.

`search`
: Runs a query against the index and returns a promise resolving to an object with `total` and `results` properties, plus a `facets` property ({{< new-in 0.173.0 />}}) containing unique-page facet counts across all matching pages (before `offset` and `limit`) when [`facets`][] are configured. Accepts a query string and an optional options object with `limit`, `offset`, `filters`, and `groupByPage` properties. The `limit` property defaults to `20`, and the `offset` property defaults to `0`.

  The `filters` option narrows results by configured facet values. Multiple keys are combined with `AND`. For a given key, pass a single string or flat array to match any value (`OR`), or a nested array ({{< new-in 0.173.0 />}}) to combine `OR`-groups with `AND`:

  ```js
  // tags: "blog" OR "dark"
  await client.search(query, { filters: { tags: ['blog', 'dark'] } });

  // tags: "blog" AND "dark"
  await client.search(query, { filters: { tags: [['blog'], ['dark']] } });

  // tags: ("blog" OR "portfolio") AND ("dark" OR "minimal")
  await client.search(query, { filters: { tags: [['blog', 'portfolio'], ['dark', 'minimal']] } });
  ```

  The index contains one record for each page. When you enable the [`fragments`][] setting, it also contains one record for each section of a page. Each record has these properties:

  Property|Type|Description
  :--|:--|:--
  `anchor`|`string`|The `id` attribute of the section heading, or an empty string for a page record.
  `facets`|`map`|{{< new-in 0.173.0 />}} The page's configured facet values, keyed by facet name. Omitted when the page has no facet values.
  `hierarchy`|`[]string`|The combined values of `pageCrumbs` and `localCrumbs`.
  `id`|`int`|The record identifier.
  `localCrumbs`|`[]string`|The text of the section heading and its enclosing headings, or an empty slice for a page record.
  `meta`|`map`|{{< new-in 0.173.0 />}} Custom per-page metadata returned by a [search metadata build hook][]. Omitted when none is set.
  `pageCrumbs`|`[]string`|The link titles of the page's ancestor sections, excluding the home page, followed by the page's link title.
  `pageId`|`int`|The page identifier.
  `pageUrl`|`string`|The relative permalink of the page.
  `score`|`float64`|The relevance score.
  `snippet`|`string`|A plain text excerpt of the record.
  `title`|`string`|The page title for a page record, or the text of the section heading for a section record.
  `url`|`string`|The relative permalink of the page, followed by the anchor for a section record.

  The `snippet` property is an excerpt of about 160 characters that Hugo creates when it builds the index. The excerpt does not depend on the query, and Hugo creates it regardless of the [`fields`][] setting. For a page record, Hugo uses the first of these that is not empty: the page description, the page summary, or the beginning of the content. When you enable the `fragments` setting, Hugo uses the first of these that is not empty: the page description, the content before the first heading, or the page summary. For a section record, Hugo uses the beginning of the section, or the page description or summary if the section is empty.

  By default, each result is a matching record, and the `limit`, `offset`, and `total` properties count records. When you enable the `fragments` setting, a page can have more than one matching record. Set `groupByPage` to `true` to group the matching records by page. Each result is then an object with `pageId`, `url`, `hierarchy`, `score`, `hits`, and optional `meta` and `facets` properties, where `hits` contains the matching records for the page, and the `limit`, `offset`, and `total` properties count pages instead of records.

`list`
: {{< new-in 0.173.0 />}} Returns a promise resolving to a paginated list of indexed records in index order without a search query. Accepts the same optional `{ filters, limit, offset, groupByPage }` options object and returns the same `{ total, results, facets }` shape as `search`.

`filters`
: Returns a promise resolving to the available facet values and document counts when `facets` are configured.

## Examples

This example adds a search input to every page, and renders matching results below the input as a visitor types. Each site has its own search client, preconfigured with the site's language and index path. Instead of building a separate JavaScript bundle for each site, the example stores the URL of the current site's search client in an HTML data attribute.

Step 1
: Enable search in your project configuration. The [search settings][] also control which pages Hugo indexes and how Hugo ranks the results:

  {{< code-toggle file=hugo copy=true >}}
  [search]
  enable = true
  {{< /code-toggle >}}

Step 2
: Create a _partial_ template to render the search input and the results container:

  ```go-html-template {file="layouts/_partials/search.html" copy=true}
  {{ with site.SearchClient }}
    {{ $client := . }}
    {{ if not hugo.IsDevelopment }}
      {{ $client = $client | minify | fingerprint }}
    {{ end }}
    <input type="search" data-search-client="{{ $client.RelPermalink }}" placeholder="Search" aria-label="Search" aria-controls="search-results" autocomplete="off">
    <div id="search-results" aria-live="polite"></div>
  {{ end }}
  ```

Step 3
: Create a JavaScript file to load the search client, run a search when the visitor pauses typing, and render the results. The file ignores results from a search that finishes after a newer search starts, and clears the results when the query has fewer characters than the `MIN_QUERY_LENGTH` constant:

  ```js {file="assets/js/main.js" copy=true}
  const input = document.querySelector('[data-search-client]');
  const output = document.getElementById('search-results');

  if (input && output) {
    const { createSearch } = await import(input.dataset.searchClient);
    const client = createSearch();
    const MIN_QUERY_LENGTH = 3;

    let timer;
    let seq = 0;

    const render = (query, total, results) => {
      output.replaceChildren();
      if (!query) return;

      const summary = document.createElement('p');
      summary.textContent = total
        ? `${total} result${total === 1 ? '' : 's'} for "${query}"`
        : `No results for "${query}"`;
      output.append(summary);
      if (!results.length) return;

      const list = document.createElement('ul');
      for (const r of results) {
        const li = document.createElement('li');
        const a = document.createElement('a');
        a.href = r.url;
        a.textContent = r.hierarchy.join(' » ') || r.title;
        li.append(a);
        if (r.snippet) {
          const p = document.createElement('p');
          p.textContent = r.snippet;
          li.append(p);
        }
        list.append(li);
      }
      output.append(list);
    };

    const run = async () => {
      const query = input.value.trim();
      const current = ++seq;
      if ([...query].length < MIN_QUERY_LENGTH) {
        render('', 0, []);
        return;
      }
      try {
        const { total, results } = await client.search(query, { limit: 10 });
        if (current === seq) render(query, total, results);
      } catch (err) {
        console.error(err);
        if (current === seq) output.textContent = 'Search failed. See the console for details.';
      }
    };

    input.addEventListener('input', () => {
      clearTimeout(timer);
      timer = setTimeout(run, 150);
    });
  }
  ```

  Adjust the `MIN_QUERY_LENGTH` value to suit the language and content of your site. For example, many common words in Chinese, Japanese, and Korean have only one or two characters, and a technical site may need to match short terms such as `Go` or `JS`. To count characters, the file uses `[...query].length` instead of `query.length`:

  - The `query.length` expression returns the number of UTF-16 code units in the string. Most characters use one code unit, but some, such as most emoji, use two. For example, `'😀'.length` returns `2`.
  - The `[...query].length` expression splits the string into an array of Unicode code points, then returns the number of elements in the array. Each code point counts as one, regardless of how many code units it uses. For example, `[...'😀'].length` returns `1`.

Step 4
: Create a _partial_ template to bundle the JavaScript file with the [`js.Build`][] function. The file uses a top-level `await` expression, so set the `format` option to `esm`, and load the bundle with a `module` script:

  ```go-html-template {file="layouts/_partials/js.html" copy=true}
  {{ with resources.Get "js/main.js" }}
    {{ $opts := dict
      "format" "esm"
      "minify" (not hugo.IsDevelopment)
      "sourceMap" (cond hugo.IsDevelopment "linked" "none")
    }}
    {{ with . | js.Build $opts }}
      {{ if hugo.IsDevelopment }}
        <script type="module" src="{{ .RelPermalink }}"></script>
      {{ else }}
        {{ with . | fingerprint }}
          <script type="module" src="{{ .RelPermalink }}" integrity="{{ .Data.Integrity }}" crossorigin="anonymous"></script>
        {{ end }}
      {{ end }}
    {{ end }}
  {{ end }}
  ```

Step 5
: Call both _partial_ templates from your _base_ template:

  ```go-html-template {file="layouts/baseof.html" copy=true}
  <head>
    {{ partial "js.html" . }}
  </head>
  <body>
    {{ partial "search.html" . }}
    {{ block "main" . }}{{ end }}
  </body>
  ```

> [!TIP]
> The search on this documentation site uses Hugo's built-in search. Try it in the header, or see the [Hugo documentation search implementation][] for a working example using Alpine.js.

[Hugo documentation search implementation]: https://github.com/gohugoio/hugoDocs/blob/master/assets/js/alpinejs/data/search.js
[`facets`]: /configuration/search/#facets
[`fields`]: /configuration/search/#fields
[`fragments`]: /configuration/search/#fragments
[`js.Build`]: /functions/js/build/
[search configuration]: /configuration/search/#enable
[search metadata build hook]: /build-hooks/search-meta/
[search settings]: /configuration/search/
