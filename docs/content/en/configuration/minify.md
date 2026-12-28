---
title: Configure minify
linkTitle: Minify
description: Configure how Hugo minifies CSS, HTML, JavaScript, JSON, SVG, and XML.
---

## Usage

The `minify` key controls how Hugo minifies CSS, HTML, JavaScript, JSON, SVG, and XML when you call the [`resources.Minify`][] function, and whether Hugo minifies the rendered output when you build your project. To minify the rendered output, set `minifyOutput` to `true` or build your project with the `--minify` flag. By default, Hugo uses the [`tdewolff/minify`][] package to minify these formats; you can also opt in to [`bep/myminify`][] via the `minifier` setting.

## Settings

This is the default configuration, excluding the [`tdewolff`](#tdewolff) key described in its own section:

{{< code-toggle file=hugo >}}
[minify]
disableCSS = false
disableHTML = false
disableJS = false
disableJSON = false
disableSVG = false
disableXML = false
minifier = 'tdewolff'
minifyOutput = false
{{< /code-toggle >}}

`disableCSS`
: (`bool`) Whether to disable minification of CSS. Default is `false`.

`disableHTML`
: (`bool`) Whether to disable minification of HTML. Default is `false`.

`disableJS`
: (`bool`) Whether to disable minification of JavaScript. Default is `false`.

`disableJSON`
: (`bool`) Whether to disable minification of JSON. Default is `false`.

`disableSVG`
: (`bool`) Whether to disable minification of SVG. Default is `false`.

`disableXML`
: (`bool`) Whether to disable minification of XML. Default is `false`.

`minifier`
: {{< new-in 0.173.0 />}}
: (`string`) The minifier implementation to use, either `tdewolff` or `myminify`. Default is `tdewolff`.

  When set to `myminify`, Hugo uses [`bep/myminify`][] for HTML, JSON, SVG, and XML, and [esbuild][] for CSS and JavaScript, caching repeated inline CSS, JavaScript, and SVG blocks in memory. Compared to `tdewolff`, `myminify` prioritizes speed and safety—it collapses whitespace and strips comments without omitting tags, unquoting attributes, or rewriting attribute values or SVG paths. Settings under the [`tdewolff`](#tdewolff) key do not apply when `minifier` is set to `myminify`.

`minifyOutput`
: (`bool`) Whether to minify the rendered output when you build your project, equivalent to building your project with the `--minify` flag. Default is `false`.

### Tdewolff

The `tdewolff` key configures the minifier for each format when `minifier` is set to `tdewolff`. The settings for each format correspond to the options of the `tdewolff/minify` package.

#### CSS

This is the default configuration:

{{< code-toggle config=minify.tdewolff.css />}}

`precision`
: (`int`) The number of significant digits to keep in numbers. Set to `0` to keep every digit. Default is `0`.

`version`
: (`int`) The CSS version of the output. Set to `0` to use the latest version. Default is `0`.

#### HTML

This is the default configuration:

{{< code-toggle config=minify.tdewolff.html />}}

`keepComments`
: (`bool`) Whether to keep all comments. Default is `false`.

`keepDefaultAttrVals`
: (`bool`) Whether to keep attributes whose value is the default value, such as `type="text/javascript"` on a `script` element. Default is `true`.

`keepDocumentTags`
: (`bool`) Whether to keep the `html`, `head`, and `body` tags. Default is `true`.

`keepEndTags`
: (`bool`) Whether to keep end tags that HTML allows you to omit, such as `</p>`. Default is `true`.

`keepQuotes`
: (`bool`) Whether to keep the quotation marks around attribute values. Default is `false`.

`keepSpecialComments`
: (`bool`) Whether to keep special comments, such as server-side includes and conditional comments. Default is `true`.

`keepWhitespace`
: (`bool`) Whether to keep whitespace between inline elements. The minifier still collapses multiple whitespace characters into one. Default is `false`.

`templateDelims`
: (`[]string`) The opening and closing delimiters of template actions, such as `['{{', '}}']`. The minifier does not change content within these delimiters, and it keeps the whitespace around them.

#### JavaScript

This is the default configuration:

{{< code-toggle config=minify.tdewolff.js />}}

`keepVarNames`
: (`bool`) Whether to keep variable names instead of shortening them. Default is `false`.

`precision`
: (`int`) The number of significant digits to keep in numbers. Set to `0` to keep every digit. Default is `0`.

`version`
: (`int`) The ECMAScript version of the output, such as `2015` or `2022`. Set to `0` to use the latest version. Default is `2022`.

#### JSON

This is the default configuration:

{{< code-toggle config=minify.tdewolff.json />}}

`keepNumbers`
: (`bool`) Whether to keep numbers as written instead of minifying them, such as `1.2345e3` instead of `1234.5`. Default is `false`.

`precision`
: (`int`) The number of significant digits to keep in numbers. Set to `0` to keep every digit. Default is `0`.

#### SVG

This is the default configuration:

{{< code-toggle config=minify.tdewolff.svg />}}

`keepComments`
: (`bool`) Whether to keep comments. Default is `false`.

`keepNamespaces`
: (`[]string`) The XML namespace prefixes to keep, in addition to the `xlink` prefix, which the minifier always keeps. The minifier removes the declarations of other namespace prefixes, and the attributes that use them. The default value keeps attributes such as `x-bind:width` and `:width`, which the Alpine.js framework uses. A value you set replaces the default rather than adding to it, so include `''` and `x-bind` to continue preserving these attributes.

`precision`
: (`int`) The number of significant digits to keep in numbers. Set to `0` to keep every digit. Default is `0`.

#### XML

This is the default configuration:

{{< code-toggle config=minify.tdewolff.xml />}}

`keepWhitespace`
: (`bool`) Whether to keep whitespace between elements. The minifier still collapses multiple whitespace characters into one. Default is `false`.

[`bep/myminify`]: https://github.com/bep/myminify
[esbuild]: https://esbuild.github.io/
[`resources.Minify`]: /functions/resources/minify/
[`tdewolff/minify`]: https://github.com/tdewolff/minify
