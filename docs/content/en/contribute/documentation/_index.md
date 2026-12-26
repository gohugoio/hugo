---
title: Documentation
description: Help us to improve the documentation by identifying issues and suggesting changes.
layout: single
---

We welcome corrections and improvements to the documentation. The documentation lives in a separate repository from the main project. Submit your contribution to the repository that matches its purpose:

- For corrections and improvements to existing documentation, submit issues and pull requests to the [documentation repository][].
- For documentation of new features, include the documentation changes in your pull request to the [project repository][].

## Approach

This documentation follows the [Diátaxis][] model, which organizes content into four types based on what readers need:

![Diagram of the Diátaxis documentation model](diataxis.webp)
{class="border-1 border-gray-300"}

The Tutorials, Guides, Concepts, and Reference sections of this documentation match these four quadrants. Write each page for one type of content. When readers need content of another type, link to it instead of including it on the page.

> [!NOTE]
> The transition to the Diátaxis model is in progress. Some pages still combine more than one type of content. When you create or edit a page, follow the model regardless.

## Get started

You do not need to read the entire style guide before you contribute. A maintainer reviews every pull request and suggests changes when needed.

For a small change, such as fixing a typo or a broken link, follow the [GitHub workflow](#github-workflow).

For a larger change, such as a new page or a restructured section, read the pages of the style guide that apply to your change. Follow Google's [developer documentation style guide][] where practical. If this guide conflicts with Google's, follow this guide.

The style guide includes these pages:

[Writing style][]
: Prose, Markdown, links, section headings, terminology, and callouts. Read this page before making any change other than a small fix.

[Page setup][]
: Front matter, section pages, redirects, and the search index. Read this page when you create, move, rename, or delete a page.

[Tutorial pages][]
: The structure of a tutorial page.

[Guide pages][]
: The scope, title, description, and structure of a guide page.

[Reference pages][]
: Data types, caching, and the structure of function, method, shortcode, render hook, and configuration pages.

[Concept pages][]
: The structure of a concept page.

[Code examples][]
: Template code, example lead-ins, fenced code blocks, and configuration and front matter examples.

[Shortcodes and shared content][]
: The shortcodes commonly used in the documentation, and when to create a shared content snippet.

The style guide is detailed enough for AI coding agents to follow. The `AGENTS.md` file in the documentation repository tells agents which pages to read.

## GitHub workflow

This section assumes that you have a working knowledge of Git and GitHub, and are comfortable working on the command line.

Use this workflow to create and submit pull requests.

Step 1
: Fork the [documentation repository][].

Step 2
: Clone your fork.

Step 3
: Create a new branch with a descriptive name that includes the corresponding issue number, if any:

  ```sh
  git checkout -b restructure-foo-page-99999
  ```

Step 4
: Make changes.

Step 5
: Run `hugo server` to preview your changes.

Step 6
: Commit your changes with a descriptive commit message:

  - Provide a summary on the first line, 50 characters or less, followed by a blank line.
    - Begin the summary with one of `content`, `theme`, `config`, `all`, or `misc`, followed by a colon, a space, and a brief description of the change beginning with a capital letter.
    - Use imperative present tense.
  - Optionally, provide a detailed description where each line is 72 characters or less, followed by a blank line.
  - Optionally, add one or more "Fixes", "Closes", or "Updates" keywords, each on its own line, referencing the [issues][] addressed by this change. Use "Updates" for partial work that should not close the issue. Do not end these lines with a period.

  For example:

  ```sh
  git commit -m "content: Restructure the taxonomy page

  This restructures the taxonomy page by splitting topics into logical
  sections, each with one or more examples.

  Fixes #9999
  Closes #9998"
  ```

Step 7
: Push the new branch to your fork of the documentation repository.

Step 8
: Visit the [documentation repository][] and create a pull request (PR).

Step 9
: Wait for a project maintainer to review your PR. The maintainer may request changes. After the maintainer merges your PR, you may delete your branch.

[Code examples]: /contribute/documentation/code-examples/
[Concept pages]: /contribute/documentation/concept-pages/
[Diátaxis]: https://diataxis.fr
[Guide pages]: /contribute/documentation/guide-pages/
[Page setup]: /contribute/documentation/page-setup/
[Reference pages]: /contribute/documentation/reference-pages/
[Shortcodes and shared content]: /contribute/documentation/shortcodes/
[Tutorial pages]: /contribute/documentation/tutorial-pages/
[Writing style]: /contribute/documentation/writing-style/
[developer documentation style guide]: https://developers.google.com/style
[documentation repository]: https://github.com/gohugoio/hugoDocs/
[issues]: https://github.com/gohugoio/hugoDocs/issues
[project repository]: https://github.com/gohugoio/hugo
