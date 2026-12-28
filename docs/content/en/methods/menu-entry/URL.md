---
title: URL
description: Returns the relative permalink of the page associated with the given menu entry, else its url property.
params:
  functions_and_methods:
    returnType: string
    signatures: [MENUENTRY.URL]
---

## Usage

The `URL` method on a `MenuEntry` object returns the [`RelPermalink`][] of the page associated with the given menu entry. If the menu entry is not associated with a page, the method returns its `url` property, or an empty string if the property is not defined.

If the `url` property begins with a slash, Hugo sanitizes it the same way as the [`urls.URLize`][] function, excluding any fragment, and prepends the path of the [`baseURL`][], if any. Hugo does not change a `url` property that does not begin with a slash, such as an absolute URL.

To associate a menu entry defined in your project configuration with a page, set its `pageRef` property, as described on the [`PageRef`][] page. If you set both the `pageRef` and `url` properties, the method returns the `url` property only when Hugo cannot find the page.

## Examples

This example uses the following project configuration, where the `baseURL` includes a path, and the last two entries are not associated with a page:

{{< code-toggle file=hugo >}}
baseURL = 'https://example.org/docs/'

[[menus.main]]
name = 'About'
pageRef = '/about'
weight = 10

[[menus.main]]
name = 'Contact Us'
url = '/Contact Us'
weight = 20

[[menus.main]]
name = 'Hugo'
url = 'https://gohugo.io'
weight = 30
{{< /code-toggle >}}

This template renders the URL of each entry:

```go-html-template
<ul>
  {{ range site.Menus.main }}
    <li><a href="{{ .URL }}">{{ .Name }}</a></li>
  {{ end }}
</ul>
```

Hugo renders this to:

```html
<ul>
  <li><a href="/docs/about/">About</a></li>
  <li><a href="/docs/contact-us">Contact Us</a></li>
  <li><a href="https://gohugo.io">Hugo</a></li>
</ul>
```

[`PageRef`]: /methods/menu-entry/pageref/
[`RelPermalink`]: /methods/page/relpermalink/
[`baseURL`]: /configuration/all/#baseurl
[`urls.URLize`]: /functions/urls/urlize/
