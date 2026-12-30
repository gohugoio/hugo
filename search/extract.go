// Copyright 2026 The Hugo Authors. All rights reserved.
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

package search

import (
	"io"
	"slices"
	"strings"
	"unicode"

	"golang.org/x/net/html"
	"golang.org/x/net/html/atom"
)

const maxSnippetRunes = 160

// ExtractedSection is a page or anchored sub-page section extracted from HTML content.
type ExtractedSection struct {
	Anchor      string
	Title       string
	LocalCrumbs []string
	Headings    []string
	Body        string
}

// ExtractHTML streams rendered page HTML in a single pass, stripping tags and
// optionally splitting on anchored headings (<h1..h6 id>) and definition terms (<dt id>).
func ExtractHTML(htmlStr string, fragments bool) []ExtractedSection {
	if htmlStr == "" {
		return nil
	}

	z := html.NewTokenizer(strings.NewReader(htmlStr))

	type crumbEntry struct {
		level int // 1..6 for h1..h6, 7 for dt
		text  string
	}

	var (
		sections    []ExtractedSection
		curAnchor   string
		curTitle    string
		curCrumbs   []string
		curHeadings []string
		curBody     strings.Builder

		stack     []crumbEntry
		skipDepth int

		// When inside a heading or <dt> element.
		inHeading    bool
		headingLevel int
		headingID    string
		headingTag   atom.Atom
		headingBuf   strings.Builder
	)

	flushSection := func() {
		body := collapseWhitespace(curBody.String())
		if curAnchor != "" || body != "" || len(curHeadings) > 0 {
			sections = append(sections, ExtractedSection{
				Anchor:      curAnchor,
				Title:       curTitle,
				LocalCrumbs: slices.Clone(curCrumbs),
				Headings:    curHeadings,
				Body:        body,
			})
		}
		curBody.Reset()
		curHeadings = nil
	}

	popToLevel := func(level int) {
		for len(stack) > 0 && stack[len(stack)-1].level >= level {
			stack = stack[:len(stack)-1]
		}
	}

	stackTexts := func() []string {
		if len(stack) == 0 {
			return nil
		}
		out := make([]string, len(stack))
		for i, c := range stack {
			out[i] = c.text
		}
		return out
	}

	for {
		tt := z.Next()
		if tt == html.ErrorToken {
			if z.Err() == io.EOF {
				break
			}
			break
		}

		switch tt {
		case html.StartTagToken, html.SelfClosingTagToken:
			tn, hasAttr := z.TagName()
			a := atom.Lookup(tn)

			if isSkipTag(a) {
				if tt == html.StartTagToken {
					skipDepth++
				}
				continue
			}
			if skipDepth > 0 {
				continue
			}

			if isBlockTag(a) {
				appendSpace(&curBody)
			}

			if tt == html.StartTagToken {
				lvl := sectionTagLevel(a)
				if lvl > 0 {
					id := ""
					if hasAttr {
						id = readIDAttr(z)
					}
					inHeading = true
					headingLevel = lvl
					headingID = id
					headingTag = a
					headingBuf.Reset()
				}
			}

		case html.EndTagToken:
			tn, _ := z.TagName()
			a := atom.Lookup(tn)

			if isSkipTag(a) {
				if skipDepth > 0 {
					skipDepth--
				}
				continue
			}
			if skipDepth > 0 {
				continue
			}

			if inHeading && a == headingTag {
				inHeading = false
				text := collapseWhitespace(headingBuf.String())
				headingBuf.Reset()

				if fragments && headingID != "" && text != "" {
					flushSection()
					popToLevel(headingLevel)
					stack = append(stack, crumbEntry{level: headingLevel, text: text})
					curAnchor = headingID
					curTitle = text
					curCrumbs = stackTexts()
				} else if text != "" {
					if fragments && headingLevel <= 6 {
						popToLevel(headingLevel)
						stack = append(stack, crumbEntry{level: headingLevel, text: text})
					}
					curHeadings = append(curHeadings, text)
				}
				continue
			}

			if fragments && a == atom.Dl {
				popToLevel(7)
			}

			if isBlockTag(a) {
				appendSpace(&curBody)
			}

		case html.TextToken:
			if skipDepth > 0 {
				continue
			}
			text := string(z.Text())
			if inHeading {
				headingBuf.WriteString(text)
			} else {
				curBody.WriteString(text)
			}
		}
	}

	flushSection()
	return sections
}

// ExtractText returns the plain text in htmlStr, skipping the same
// non-content elements as ExtractHTML.
func ExtractText(htmlStr string) string {
	if htmlStr == "" {
		return ""
	}

	z := html.NewTokenizer(strings.NewReader(htmlStr))
	var (
		b         strings.Builder
		skipDepth int
	)

	for {
		tt := z.Next()
		if tt == html.ErrorToken {
			break
		}

		switch tt {
		case html.StartTagToken, html.SelfClosingTagToken:
			tn, _ := z.TagName()
			a := atom.Lookup(tn)
			if isSkipTag(a) {
				if tt == html.StartTagToken {
					skipDepth++
				}
				continue
			}
			if skipDepth == 0 && isBlockTag(a) {
				appendSpace(&b)
			}
		case html.EndTagToken:
			tn, _ := z.TagName()
			a := atom.Lookup(tn)
			if isSkipTag(a) {
				if skipDepth > 0 {
					skipDepth--
				}
				continue
			}
			if skipDepth == 0 && isBlockTag(a) {
				appendSpace(&b)
			}
		case html.TextToken:
			if skipDepth == 0 {
				b.Write(z.Text())
			}
		}
	}

	return collapseWhitespace(b.String())
}

func readIDAttr(z *html.Tokenizer) string {
	for {
		k, v, more := z.TagAttr()
		if string(k) == "id" {
			return strings.TrimSpace(string(v))
		}
		if !more {
			return ""
		}
	}
}

func sectionTagLevel(a atom.Atom) int {
	switch a {
	case atom.H1:
		return 1
	case atom.H2:
		return 2
	case atom.H3:
		return 3
	case atom.H4:
		return 4
	case atom.H5:
		return 5
	case atom.H6:
		return 6
	case atom.Dt:
		return 7
	default:
		return 0
	}
}

func isSkipTag(a atom.Atom) bool {
	switch a {
	case atom.Script, atom.Style, atom.Noscript, atom.Template, atom.Svg:
		return true
	default:
		return false
	}
}

func isBlockTag(a atom.Atom) bool {
	switch a {
	case atom.P, atom.Div, atom.Li, atom.Ul, atom.Ol, atom.Dl, atom.Dt, atom.Dd,
		atom.H1, atom.H2, atom.H3, atom.H4, atom.H5, atom.H6,
		atom.Blockquote, atom.Pre, atom.Br, atom.Hr,
		atom.Table, atom.Tr, atom.Td, atom.Th, atom.Thead, atom.Tbody,
		atom.Section, atom.Article, atom.Header, atom.Footer, atom.Nav, atom.Aside,
		atom.Figure, atom.Figcaption:
		return true
	default:
		return false
	}
}

func appendSpace(b *strings.Builder) {
	if b.Len() > 0 {
		s := b.String()
		if s[len(s)-1] != ' ' {
			b.WriteByte(' ')
		}
	}
}

func collapseWhitespace(s string) string {
	var b strings.Builder
	b.Grow(len(s))
	inSpace := true
	for _, r := range s {
		if unicode.IsSpace(r) {
			if !inSpace {
				b.WriteByte(' ')
				inSpace = true
			}
		} else {
			b.WriteRune(r)
			inSpace = false
		}
	}
	out := b.String()
	return strings.TrimSuffix(out, " ")
}

func makeSnippet(s string, maxRunes int) string {
	s = collapseWhitespace(s)
	if s == "" {
		return ""
	}
	count := 0
	lastSpace := -1
	for i, r := range s {
		if count == maxRunes {
			if lastSpace > maxRunes/2 {
				return s[:lastSpace] + "…"
			}
			return s[:i] + "…"
		}
		if r == ' ' {
			lastSpace = i
		}
		count++
	}
	return s
}
