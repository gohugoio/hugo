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
	"fmt"
	"regexp"
	"slices"
	"strings"

	"github.com/gohugoio/hugo/common/hhtml"
	"golang.org/x/net/html/atom"
)

const cssIdent = `(?:--|-?[\pL_])[\pL\pN_-]*`

var (
	selectorElementRe = regexp.MustCompile(`^` + cssIdent)
	// Submatches: #/., ID/class, attribute, =, double-quoted, single-quoted and unquoted value.
	selectorPartRe = regexp.MustCompile(`^(?:([#.])(` + cssIdent + `)|\[\s*(` + cssIdent + `)\s*(?:(=)\s*(?:"([^"]*)"|'([^']*)'|(` + cssIdent + `))\s*)?\])`)
)

type attributeMatcher struct {
	name  string
	match func(value string) bool
}

// selector is a CSS compound selector limited to what can be
// decided by looking at a start tag in isolation.
type selector struct {
	element    string
	attributes []attributeMatcher
}

func parseSelector(s string) (selector, error) {
	var sel selector
	rest := strings.TrimSpace(s)
	if rest == "" {
		return sel, fmt.Errorf("empty selector")
	}

	element := selectorElementRe.FindString(rest)
	sel.element = strings.ToLower(element)
	rest = rest[len(element):]

	for rest != "" {
		m := selectorPartRe.FindStringSubmatch(rest)
		if m == nil {
			return sel, fmt.Errorf("unsupported selector %q: must be a combination of element, .class, #id, [attribute] and [attribute=value]", s)
		}
		rest = rest[len(m[0]):]

		am := attributeMatcher{name: m[3]}
		switch {
		case m[1] == "#":
			am.name = "id"
			am.match = func(v string) bool { return v == m[2] }
		case m[1] == ".":
			am.name = "class"
			am.match = func(v string) bool {
				for class := range strings.FieldsSeq(v) {
					if class == m[2] {
						return true
					}
				}
				return false
			}
		case m[4] == "=":
			want := m[5] + m[6] + m[7]
			am.match = func(v string) bool { return v == want }
		default:
			am.match = func(string) bool { return true }
		}
		sel.attributes = append(sel.attributes, am)
	}

	return sel, nil
}

func (sel selector) matches(element, tag string) bool {
	if sel.element != "" && sel.element != element {
		return false
	}
	for _, am := range sel.attributes {
		if v, ok := hhtml.LookupAttribute(tag, am.name); !ok || !am.match(v) {
			return false
		}
	}
	return true
}

func (c Config) isExcluded(element, tag string) bool {
	return isSkipTag(atom.Lookup([]byte(element))) ||
		slices.ContainsFunc(c.excludeSelectors, func(sel selector) bool { return sel.matches(element, tag) })
}

// StripExcluded returns s without the HTML elements that are never indexed (e.g. svg)
// and those matching any of c.ExcludeSelectors.
func (c Config) StripExcluded(s string) string {
	var (
		b        strings.Builder
		stack    []string // Names of the open elements.
		low      int      // Start of the text not yet written to b.
		excluded = -1     // Index in stack of the element being excluded.
		sc       = hhtml.NewScanner(s, 0)
	)

	for {
		t, ok := sc.Next(len(s))
		if !ok {
			break
		}

		if t.Type == hhtml.StartTag {
			for len(stack) > 0 && isEndTagOmitted(stack[len(stack)-1], t.Name) {
				stack = stack[:len(stack)-1]
			}
			if excluded >= len(stack) {
				excluded, low = -1, t.Start
			}
			if excluded == -1 {
				if c.isExcluded(t.Name, s[t.Start:sc.Pos()]) {
					b.WriteString(s[low:t.Start])
					if hhtml.IsBlockElement(t.Name) {
						// Keep the text before and after apart.
						b.WriteByte(' ')
					}
					excluded = len(stack)
				}
			}
		}

		stack = hhtml.UpdateElementStack(&sc, stack, t, len(s))

		if excluded >= len(stack) {
			low = sc.Pos()
			if len(stack) < excluded {
				// Closed by the end tag of an ancestor, which we need to keep.
				low = t.Start
			}
			excluded = -1
		}
	}

	if low == 0 && b.Len() == 0 && excluded == -1 {
		return s
	}
	if excluded == -1 {
		b.WriteString(s[low:])
	}
	return b.String()
}

// isEndTagOmitted reports whether the start tag next implicitly closes the element open.
// See https://html.spec.whatwg.org/multipage/syntax.html#optional-tags
func isEndTagOmitted(open, next string) bool {
	switch open {
	case "p":
		return next != "caption" && hhtml.IsBlockElement(next)
	case "li":
		return next == "li"
	case "dt", "dd":
		return next == "dt" || next == "dd"
	case "td", "th":
		return next == "td" || next == "th" || next == "tr" || next == "tbody" || next == "tfoot"
	case "tr":
		return next == "tr" || next == "tbody" || next == "tfoot"
	case "option":
		return next == "option" || next == "optgroup" || next == "hr"
	case "optgroup":
		return next == "optgroup" || next == "hr"
	case "rt", "rp":
		return next == "rt" || next == "rp"
	case "thead", "tbody":
		return next == "tbody" || next == "tfoot"
	}
	return false
}
