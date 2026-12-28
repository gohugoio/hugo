// Copyright 2025 The Hugo Authors. All rights reserved.
//
// Licensed under the Apache License, Version 2.0 (the "License");
// you may not use this file except in compliance with the License.
// You may obtain a copy of the License at
// http://www.apache.org/licenses/LICENSE-2.0
//
// Unless required by applicable law or agreed to in writing, software
// distributed under the License is distributed on an "AS IS" BASIS,
// WITHOUT WARRANTIES OR CONDITIONS OF ANY KIND, either express or implied.
// See the License for the specific language governing permissions and
// limitations under the License.

package tplimpl_test

import (
	"context"
	"fmt"
	"runtime"
	"strings"
	"testing"

	qt "github.com/frankban/quicktest"
	"github.com/gohugoio/hugo/hugolib"

	"github.com/gohugoio/hugo/tpl/internal"
	"github.com/gohugoio/hugo/tpl/tplimpl"
)

func TestTemplateFuncsExamples(t *testing.T) {
	if runtime.GOARCH == "s390x" {
		t.Skip("Skip on s390x, see https://github.com/gohugoio/hugo/issues/13204")
	}
	t.Parallel()

	files := `
-- hugo.toml --
disableKinds=["home", "section", "taxonomy", "term", "sitemap", "robotsTXT"]
ignoreErrors = ["my-err-id"]
[outputs]
home=["HTML"]
-- layouts/_partials/header.html --
<title>Hugo Rocks!</title>
-- files/README.txt --
Hugo Rocks!
-- content/blog/hugo-rocks.md --
---
title: "**BatMan**"
---
`

	b := hugolib.Test(t, files, hugolib.TestOptOsFs())

	d := b.H.Sites[0].Deps

	var (
		templates []string
		expected  []string
	)

	for _, nsf := range internal.TemplateFuncsNamespaceRegistry {
		ns := nsf(d)
		for _, mm := range ns.MethodMappings {
			for _, example := range mm.Examples {
				// These will fail the build, so skip.
				if strings.Contains(example[0], "errorf") ||
					strings.Contains(example[0], "transform.XMLEscape") ||
					strings.Contains(example[0], "math.Rand") {
					continue
				}
				templates = append(templates, example[0])
				expected = append(expected, example[1])
			}
		}
	}

	files += fmt.Sprintf("-- layouts/single.html --\n%s\n", strings.Join(templates, "\n"))
	b = hugolib.Test(t, files, hugolib.TestOptOsFs())

	b.AssertFileContent("public/blog/hugo-rocks/index.html", expected...)
}

func TestTextTemplateParserCallIsDisabled(t *testing.T) {
	t.Parallel()
	c := qt.New(t)

	tmpl, err := tplimpl.NewTextTemplateParser().Parse(`{{ if and .a (eq (len .a) 1) }}{{ printf "%s" .a }}{{ end }}{{ call .f }}`, "", "")
	c.Assert(err, qt.IsNil)

	called := false
	_, err = tmpl.Execute(context.Background(), map[string]any{
		"a": "a",
		"f": func() string { called = true; return "called" },
	})
	c.Assert(err, qt.ErrorMatches, ".*error calling call.*")
	c.Assert(called, qt.IsFalse)
}
