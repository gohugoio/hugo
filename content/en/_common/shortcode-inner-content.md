---
params:
  comment: Do not remove front matter.
---

If a _shortcode_ template calls this method, you must either close or self-close each call to the shortcode. Otherwise, the build fails.

If you place each tag on its own line, the content begins and ends with a newline. Use the [`strings.TrimSpace`][] function to remove leading and trailing whitespace.

When you call the shortcode using [post-render notation][], Hugo does not render the content. To render the content to HTML, pass the value to the [`RenderString`][] method on a `Page` object.

When you call the shortcode using [pre-render notation][], the content renderer processes the entire output of the shortcode. If you call the shortcode within another shortcode, Hugo also renders the content to HTML before the method returns it. Do not pass the value to the `RenderString` method.

[`RenderString`]: /methods/page/renderstring/
[`strings.TrimSpace`]: /functions/strings/trimspace/
[post-render notation]: /content-management/shortcodes/#post-render-notation
[pre-render notation]: /content-management/shortcodes/#pre-render-notation
