---
params:
  comment: Do not remove front matter.
---

This example uses the following project configuration, which adds an [emoji shortcode][] before and after each menu entry:

{{< code-toggle file=hugo >}}
[[menus.main]]
name = 'About'
pageRef = '/about'
post = ':point_left:'
pre = ':point_right:'
weight = 10

[[menus.main]]
name = 'Contact'
pageRef = '/contact'
post = ':arrow_left:'
pre = ':arrow_right:'
weight = 20
{{< /code-toggle >}}

This template renders each entry, passing the `pre` and `post` properties to the [`transform.Emojify`][] function to replace the emoji shortcodes with emoji characters:

```go-html-template
<ul>
  {{ range site.Menus.main }}
    <li>
      {{ .Pre | emojify }}
      <a href="{{ .URL }}">{{ .Name }}</a>
      {{ .Post | emojify }}
    </li>
  {{ end }}
</ul>
```

Hugo renders this to:

```html
<ul>
  <li>
    👉
    <a href="/about/">About</a>
    👈
  </li>
  <li>
    ➡️
    <a href="/contact/">Contact</a>
    ⬅️
  </li>
</ul>
```

[`transform.Emojify`]: /functions/transform/emojify/
[emoji shortcode]: /quick-reference/emojis/
