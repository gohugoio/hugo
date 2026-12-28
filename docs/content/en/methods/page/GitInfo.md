---
title: GitInfo
description: Returns metadata for the last commit that modified the file backing the given page.
params:
  functions_and_methods:
    returnType: gitmap.GitInfo
    signatures: [PAGE.GitInfo]
---

## Usage

The `GitInfo` method on a `Page` object returns metadata for the last commit that modified the file backing the given page.

To use this method, install Git, commit your project files to a Git repository, and enable access to the commit metadata in your project configuration:

{{< code-toggle file=hugo >}}
enableGitInfo = true
{{< /code-toggle >}}

Retrieving commit metadata may increase build times for large projects.

When you set [`enableGitInfo`][] to `true`, the [`Lastmod`][] method on a `Page` object returns the author date of the last commit for the file, unless you change the [date configuration][].

Hugo retrieves commit metadata for files tracked in your project's local repository.

{{< new-in 0.157.0 />}}

Hugo also retrieves commit metadata for files provided by [modules](g). For example, you can display commit metadata for documentation that you aggregate from several remote repositories, each mounted as a content directory.

The `GitInfo` method returns `nil` if the page is not backed by a file, or if Git does not track the file. For a file provided by a module, the method also returns `nil` if you vendor the module with the `hugo mod vendor` command, or if you replace the module with a `replace` directive in `go.mod` or with the [`replacements`][] setting, as described in [module replacement][].

Use these methods on the `GitInfo` object:

`AbbreviatedHash`
: (`string`) Returns the abbreviated commit hash.

`Ancestors`
: (`gitmap.GitInfos`) Returns a slice of the earlier commits that modified the file, ordered from most recent to oldest. Use the `Reverse` method on the slice to reverse the order.

`AuthorDate`
: (`time.Time`) Returns the date the author originally created the commit.

`AuthorEmail`
: (`string`) Returns the author's email address, respecting [gitmailmap][].

`AuthorName`
: (`string`) Returns the author's name, respecting gitmailmap.

`Body`
: (`string`) Returns the commit message, excluding the subject line.

`CommitDate`
: (`time.Time`) Returns the date the commit was applied to the branch.

`Hash`
: (`string`) Returns the full SHA-1 commit hash.

`Parent`
: (`gitmap.GitInfo`) Returns the most recent earlier commit that modified the file, if any.

`Subject`
: (`string`) Returns the first line of the commit message.

On a [CI/CD](g) platform, the step that clones your project repository must perform a deep clone. If the clone is shallow, the commit metadata for a given file may be inaccurate. It might reflect the most recent commit to the repository, rather than the last commit that modified the file.

The build configuration in each of the [hosting guides][] results in a deep clone. For other hosting services, include this code in the build script after the repository has been cloned:

```sh
if [ "$(git rev-parse --is-shallow-repository)" = "true" ]; then
  git fetch --unshallow
fi
```

## Examples

```go-html-template
{{ with .GitInfo }}
  {{ .AbbreviatedHash }} → aab9ec0
  {{ .AuthorDate.Format "2006-01-02" }} → 2023-10-09
  {{ .AuthorEmail }} → jsmith@example.org
  {{ .AuthorName }} → John Smith
  {{ .Body }} → Two new pages added.
  {{ .CommitDate.Format "2006-01-02" }} → 2023-10-09
  {{ .Hash }} → aab9ec0b31ebac916a1468c4c9c305f2bebf78d4
  {{ .Subject }} → Add tutorials
{{ end }}
```

Rendering the five most recent earlier commits, from most recent to oldest:

```go-html-template
{{ with .GitInfo }}
  {{ range .Ancestors | first 5 }}
    {{ .CommitDate.Format "2006-01-02" }}: {{ .Subject }}
  {{ end }}
{{ end }}
```

Rendering the five oldest commits, from oldest to most recent:

```go-html-template
{{ with .GitInfo }}
  {{ range .Ancestors.Reverse | first 5 }}
    {{ .CommitDate.Format "2006-01-02" }}: {{ .Subject }}
  {{ end }}
{{ end }}
```

[`Lastmod`]: /methods/page/lastmod/
[`enableGitInfo`]: /configuration/all/#enablegitinfo
[`replacements`]: /configuration/module/#replacements
[date configuration]: /configuration/front-matter/#dates
[gitmailmap]: https://git-scm.com/docs/gitmailmap
[hosting guides]: /host-and-deploy/
[module replacement]: /hugo-modules/use-modules/#replace
