// Copyright 2019 The Hugo Authors. All rights reserved.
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

package goldmark

import (
	"regexp"
	"strings"

	"github.com/gohugoio/hugo-goldmark-extensions/extras/v2"
	passthrough "github.com/gohugoio/hugo-goldmark-extensions/passthrough/v2"
	"github.com/microcosm-cc/bluemonday"
	emoji "github.com/yuin/goldmark-emoji/v2"
	strikethroughAst "github.com/yuin/goldmark/v2/extension/ast"

	"github.com/gohugoio/hugo/markup/converter"
	"github.com/gohugoio/hugo/markup/goldmark/internal/render"
	"github.com/gohugoio/hugo/markup/tableofcontents"

	"github.com/yuin/goldmark/v2/ast"
	"github.com/yuin/goldmark/v2/renderer/html"
)

// buildTableOfContents walks the parsed document and builds the table of
// contents. Anchor IDs are read from the `id` attributes set during parsing.
func buildTableOfContents(n ast.Node, rc converter.RenderContext, r html.Renderer) *tableofcontents.Fragments {
	var (
		toc         tableofcontents.Builder
		tocHeading  = &tableofcontents.Heading{}
		level       int
		row         = -1
		inHeading   bool
		headingText = render.NewBufWriter()
		identifiers []string
	)

	ast.Walk(n, func(n ast.Node, entering bool) (ast.WalkStatus, error) {
		s := ast.WalkStatus(ast.WalkContinue)
		if n.Kind() == ast.KindHeading {
			if inHeading && !entering {
				tocHeading.Title = sanitizeTOCHeadingTitle(headingText.String())
				headingText.Reset()
				toc.AddAt(tocHeading, row, level-1)
				tocHeading = &tableofcontents.Heading{}
				inHeading = false
				return s, nil
			}

			inHeading = true
		}

		// Definition terms are not inside headings, so collect their IDs here.
		if entering && n.Kind() == strikethroughAst.KindDefinitionTerm {
			if id, found := n.Attribute("id"); found {
				identifiers = append(identifiers, string(id.Bytes(rc.Src)))
			}
		}

		if !(inHeading && entering) {
			return s, nil
		}

		switch n.Kind() {
		case ast.KindHeading:
			heading := n.(*ast.Heading)
			level = heading.Level

			if level == 1 || row == -1 {
				row++
			}

			if id, found := heading.Attribute("id"); found {
				idStr := string(id.Bytes(rc.Src))
				tocHeading.ID = idStr
				tocHeading.Level = level
				identifiers = append(identifiers, idStr)
			}
		case
			ast.KindCodeSpan,
			ast.KindLink,
			ast.KindImage,
			ast.KindEmphasis,
			ast.KindStrong,
			strikethroughAst.KindStrikethrough,
			extras.KindDelete,
			extras.KindInsert,
			extras.KindMark,
			extras.KindSubscript,
			extras.KindSuperscript,
			emoji.KindEmoji:
			err := r.Render(headingText, rc.Src, n)
			if err != nil {
				return s, err
			}

			return ast.WalkSkipChildren, nil
		case
			ast.KindAutoLink,
			ast.KindRawHTML,
			ast.KindText,
			passthrough.KindPassthroughInline,
			passthrough.KindPassthroughBlock:
			err := r.Render(headingText, rc.Src, n)
			if err != nil {
				return s, err
			}
		}

		return s, nil
	})

	if len(identifiers) > 0 {
		toc.SetIdentifiers(identifiers)
	}

	return toc.Build()
}

var tocSanitizerPolicy = newTOCSanitizerPolicy()

// newTOCSanitizerPolicy returns a bluemonday policy for sanitizing TOC heading
// titles against an allowlist of inline HTML elements and attributes,
// specifically excluding anchor elements to prevent links within TOC heading
// titles.
func newTOCSanitizerPolicy() *bluemonday.Policy {
	p := bluemonday.NewPolicy()
	p.AllowElements(
		"abbr", "b", "bdi", "bdo", "br", "cite", "code", "data", "del", "dfn",
		"em", "i", "ins", "kbd", "mark", "q", "rp", "rt", "ruby", "s", "samp",
		"small", "span", "strong", "sub", "sup", "time", "u", "var", "wbr",
	)
	p.AllowStandardAttributes()
	p.AllowStyling()
	p.AllowImages()
	p.AllowAttrs("cite").OnElements("del", "ins", "q")
	p.AllowAttrs("datetime").OnElements("del", "ins", "time")
	p.AllowAttrs("value").OnElements("data")
	return p
}

var whiteSpaceRe = regexp.MustCompile(`\s+`)

// sanitizeTOCHeadingTitle sanitizes s for use as a TOC heading title.
func sanitizeTOCHeadingTitle(s string) string {
	if strings.IndexByte(s, '<') == -1 {
		return s
	}

	// Sanitize the string.
	ss := tocSanitizerPolicy.Sanitize(s)

	// Remove extraneous whitespace.
	return whiteSpaceRe.ReplaceAllString(strings.TrimSpace(ss), " ")
}
