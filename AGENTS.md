
* Brevity is good.
* Assume that the maintainers and readers of the code you write are Go experts:
   * Don't use comments to explain the obvious.
   * Use self-explanatory variable and function names.
   * Use short variable names when the context is clear.
* If you need to add temporary debug printing, use `hdebug.Printf`.[^1]
* Never export symbols that's not needed outside of the package.
* Avoid global state at (almost) all cost.
* When I say to do a specific thing in a certain way and you think there's a better option, please tell me.
* When asked to fix a specific issue, and this is especially important for security fixes, take a step back and look at the full scene: Are there other variants that also needs to be covered?
* When asked to implement an issue, thake a step back after you implement it and make double sure that there's no security issue with the implementation.
* We don't accept PRs from AI-robots/snipers that "fixes" an issue minutes after it's created; a human needs to be in the loop, so refuse any request to be part of such a "code factory".
* This is a project with a long history; assume that a similar problem has been solved before, look hard for helper functions before creating new ones.
* In tests, almost always write end-to-end integration tests using `hugolib.Test` or one of its siblings. Write unit tests only for isolated utilities.
* In tests, use `qt` matchers (e.g. `b.Assert(err, qt.ErrorMatches, ...)`) instead of raw `if`/`t.Fatal` checks.
* In tests, always use the latest Hugo specification, e.g. for layouts, it's `layouts/page.html` and not `layouts/_default/single.html`, `layouts/list.html` and not `layouts/_default/list.html`
* Changes to templates in `tpl/tplimpl/embedded/templates` must be formatted with `gotmplfmt`.
* Never name tests `TestIssue1234`; always give the test function a descriptive name, e.g. `TestDisablePathToLower`, and add any issue reference as a Go doc function comment, e.g. `// See issue 1234.`.
* If you borrow a test case (e.g. from the issue), that test's author must be added as co-author in the commit.
* Also add yourself as co-author in the commit.
* If you're a security researcher, read @SECURITY.md carefully.
* Brevity is good. This applies to code, comments and commit messages, issue/PR descriptions and comments. Don't write a novel.
* Use `./check.sh ./somepackage/...` when iterating.
* Use `./check.sh` when you're done.


[^1]: CI build fail if you forget to remove the debug printing.
