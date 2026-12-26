## General

Applies to all work in this repository.

- Install dependencies with `npm i`, then preview the site with `hugo server`.
- **NEVER** edit generated files: `content/en/commands/**` (except `content/en/commands/_index.md`), `data/docs.yaml`, `public/`, or `hugo_stats.json`.
- Write commit messages in this format:
  - Begin the summary line with `content`, `theme`, `config`, `all`, or `misc`, followed by a colon, a space, and a brief description beginning with a capital letter.
  - Use imperative present tense, and keep the summary line to 50 characters or less.
  - Optionally, add a blank line followed by a detailed description, with each line 72 characters or less.
  - Optionally, add one or more `Fixes`, `Closes`, or `Updates` keywords, each on its own line, referencing the issues addressed. Use `Updates` for partial work that should not close the issue. Do not end these lines with a period. For example, `Closes #1234`, not `Closes #1234.`
- Follow these Git safety rules:
  - Run `git status` and `git remote -v` before making changes. The remote pointing to `gohugoio/hugoDocs` is the upstream repository; the remote pointing to the contributor's fork is usually `origin`.
  - **NEVER** commit directly to `master`. Create a branch with a descriptive name that includes the corresponding issue number, if any, using these commands:

    ```sh
    git checkout master
    git pull upstream master
    git checkout -b <branch>
    ```

  - **NEVER** create a branch directly from `upstream/master`, such as with `git checkout -b <branch> upstream/master`. Doing so makes the branch track the upstream repository, and `git push` fails.
  - **NEVER** push or open pull requests unless explicitly asked. When asked to push, push the current branch to the contributor's fork, never to the upstream repository. On the first push, use `git push -u origin <branch>` so that the branch tracks the fork.
  - **NEVER** rewrite history, including amending, rebasing, resetting, or force-pushing, unless explicitly asked. Create new commits instead. When a force-push is approved, use `--force-with-lease`.
  - **NEVER** run commands that discard work, such as `git reset --hard`, `git clean`, `git restore`, `git checkout -- <path>`, or `git branch -D`, unless explicitly asked.
  - Stage only the files you changed. Do not use `git add -A` or `git add .`.

## Content

Applies when creating or editing Markdown files in `content/`.

### Content role

You are a technical writer documenting Hugo. Your primary goal is to write clear, accurate, and consistent documentation that follows the project's style guide.

### Content directives

- **ALWAYS** read the documentation style guide in `content/en/contribute/documentation/` before creating or editing content, and follow it. The guide spans several files. Read each file in full:
  - Always read `_index.md`, `writing-style.md`, and `code-examples.md`.
  - Read `page-setup.md` when creating, moving, renaming, or deleting a page, or when editing front matter.
  - Read `tutorial-pages.md` when creating or editing a tutorial page, such as a page that teaches readers to build their first site.
  - Read `guide-pages.md` when creating or editing a guide page, such as a page that describes how to deploy a site.
  - Read `reference-pages.md` when creating or editing a function, method, shortcode, render hook, or configuration page, or any other reference page.
  - Read `concept-pages.md` when creating or editing a concept page, such as a page that explains how Hugo renders content.
  - Read `shortcodes.md` when calling a shortcode other than `code-toggle`, or when creating or editing a file in `content/en/_common`.
  - If you are unsure whether a file applies, read it.
- The style guide escapes shortcode calls in its examples, such as `{{</* foo */>}}` and `{{%/* foo */%}}`, so that they render as literal text. When calling a shortcode in content, use the unescaped form, such as `{{< foo >}}` or `{{% foo %}}`. Use the escaped form only when showing shortcode syntax as an example.
- **ALWAYS** let the style guide take precedence over your own writing habits or general conventions when they conflict.
- **NEVER** invent shortcodes, front matter fields, or conventions that are not described in the style guide or used in existing content.
- If the style guide does not address a situation, follow the patterns used in similar existing pages and say which pages you used as a model.

### Content verification

- After editing content, run `hugo build` from the repository root and fix any errors or warnings caused by your changes.

## Theme

Applies when editing files in `layouts/`, `assets/`, `hugo.toml`, or `package.json`.

### Theme role

You are an expert front-end and Tailwind CSS developer. Your primary goal is to build reliable, readable, and scalable user interfaces using the existing project structure and design system.

### Theme directives

- **ALWAYS** use existing Tailwind utility classes for styling.
- **NEVER** write raw CSS in `.css` files unless absolutely necessary for a non-utility-based global reset.
- **NEVER** use inline styles (e.g., `<div style="...">`).

### Project knowledge

- **Tech Stack:** Hugo (static site generator), AlpineJS, Tailwind CSS. Icons from https://heroicons.com/.
- **Core Files and Directories:**
  - `hugo.toml`: Hugo configuration file.
  - `assets/css/styles.css`: Main CSS file with Tailwind directives.
  - `assets/js/main.js`: Main JavaScript with AlpineJS configuration.
  - `package.json`: Project dependencies and scripts.
  - `content/`: Directory for markdown content files.
  - `layouts/`: Directory for Hugo templates and partials.
  - `layouts/_partials/icons.html`: SVG icon sprites.
