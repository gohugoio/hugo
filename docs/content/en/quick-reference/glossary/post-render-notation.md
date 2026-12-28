---
title: post-render notation
params:
  reference: /content-management/shortcodes/#post-render-notation
---

_Post-render notation_ is one of two ways to call a [_shortcode_](g). For example, `{{</* foo */>}}` calls the `foo` shortcode using post-render notation. With this notation, Hugo inserts a placeholder in place of the shortcode, renders the page content, then executes the shortcode and replaces the placeholder with its output.
