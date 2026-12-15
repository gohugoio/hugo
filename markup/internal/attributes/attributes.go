// Copyright 2024 The Hugo Authors. All rights reserved.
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

package attributes

import (
	"strconv"
	"strings"
	"sync"

	"github.com/gohugoio/hugo/common/hugio"
	"github.com/spf13/cast"
	"github.com/yuin/goldmark/v2/ast"
	"github.com/yuin/goldmark/v2/util"
)

// Markdown attributes used as options by the Chroma highlighter.
var chromaHighlightProcessingAttributes = map[string]bool{
	"anchorLineNos":      true,
	"guessSyntax":        true,
	"hl_Lines":           true,
	"hl_inline":          true,
	"lineAnchors":        true,
	"lineNos":            true,
	"lineNoStart":        true,
	"lineNumbersInTable": true,
	"noClasses":          true,
	"style":              true,
	"tabWidth":           true,
}

func init() {
	for k, v := range chromaHighlightProcessingAttributes {
		chromaHighlightProcessingAttributes[strings.ToLower(k)] = v
	}
}

type AttributesOwnerType int

const (
	AttributesOwnerGeneral AttributesOwnerType = iota
	AttributesOwnerCodeBlockChroma
	AttributesOwnerCodeBlockCustom
)

// New creates an AttributesHolder from Goldmark AST attributes, which are all strings.
func New(source []byte, astAttributes []ast.Attribute, ownerType AttributesOwnerType) *AttributesHolder {
	attrs := make([]Attribute, len(astAttributes))
	for i, a := range astAttributes {
		attrs[i] = Attribute{Name: a.Name, Value: a.Value.Value(source)}
	}
	return NewFromParsed(attrs, ownerType)
}

// NewFromParsed creates an AttributesHolder from attributes created by Parse.
func NewFromParsed(parsed []Attribute, ownerType AttributesOwnerType) *AttributesHolder {
	var (
		attrs []Attribute
		opts  []Attribute
	)
	for _, v := range parsed {
		nameLower := strings.ToLower(v.Name)
		if strings.HasPrefix(nameLower, "on") {
			continue
		}
		vv := v.Value
		if vvv, ok := vv.([]any); ok {
			// Highlight line number hlRanges.
			var hlRanges [][2]int
			for _, l := range vvv {
				if ln, ok := l.(float64); ok {
					hlRanges = append(hlRanges, [2]int{int(ln) - 1, int(ln) - 1})
				} else if rng, ok := l.(string); ok {
					lhsStr, rhsStr, found := strings.Cut(rng, "-")
					lhs, err := strconv.Atoi(lhsStr)
					if err != nil {
						continue
					}
					rhs := lhs
					if found {
						rhs, err = strconv.Atoi(rhsStr)
						if err != nil {
							continue
						}
					}
					hlRanges = append(hlRanges, [2]int{lhs - 1, rhs - 1})
				}
			}
			vv = hlRanges
		}
		// Note that we don't do any HTML escaping of string values here.
		// We used to do that, but that changed in #9558.
		// Now it's up to the templates to decide.

		if ownerType == AttributesOwnerCodeBlockChroma && chromaHighlightProcessingAttributes[nameLower] {
			opts = append(opts, Attribute{Name: v.Name, Value: vv})
		} else {
			attrs = append(attrs, Attribute{Name: nameLower, Value: vv})
		}
	}

	return &AttributesHolder{
		attributes: attrs,
		options:    opts,
	}
}

type Attribute struct {
	Name  string
	Value any
}

func (a Attribute) ValueString() string {
	return cast.ToString(a.Value)
}

// Empty holds no attributes.
var Empty = &AttributesHolder{}

type AttributesHolder struct {
	// What we get from Goldmark.
	attributes []Attribute

	// Attributes considered to be an option (code blocks)
	options []Attribute

	// What we send to the render hooks.
	attributesMapInit sync.Once
	attributesMap     map[string]any
	optionsMapInit    sync.Once
	optionsMap        map[string]any
}

type Attributes map[string]any

func (a *AttributesHolder) Attributes() map[string]any {
	a.attributesMapInit.Do(func() {
		a.attributesMap = make(map[string]any)
		for _, v := range a.attributes {
			a.attributesMap[v.Name] = v.Value
		}
	})
	return a.attributesMap
}

func (a *AttributesHolder) Options() map[string]any {
	a.optionsMapInit.Do(func() {
		a.optionsMap = make(map[string]any)
		for _, v := range a.options {
			a.optionsMap[v.Name] = v.Value
		}
	})
	return a.optionsMap
}

func (a *AttributesHolder) AttributesSlice() []Attribute {
	return a.attributes
}

func (a *AttributesHolder) OptionsSlice() []Attribute {
	return a.options
}

// RenderASTAttributes writes the AST attributes to the given as attributes to an HTML element.
// This is used by the default HTML renderers, e.g. for headings etc. where no hook template could be found.
// This performs HTML escaping of string attributes.
func RenderASTAttributes(w hugio.FlexiWriter, source []byte, attributes ...ast.Attribute) {
	for _, attr := range attributes {

		a := strings.ToLower(attr.Name)
		if strings.HasPrefix(a, "on") {
			continue
		}

		_, _ = w.WriteString(" ")
		_, _ = w.WriteString(attr.Name)
		_, _ = w.WriteString(`="`)

		writeAttributeValue(w, attr.Value.Value(source))

		_ = w.WriteByte('"')
	}
}

// RenderAttributes Render writes the attributes to the given as attributes to an HTML element.
// This is used for the default codeblock rendering.
// This performs HTML escaping of string attributes.
func RenderAttributes(w hugio.FlexiWriter, skipClass bool, attributes ...Attribute) {
	for _, attr := range attributes {
		a := strings.ToLower(string(attr.Name))
		if skipClass && a == "class" {
			continue
		}
		_, _ = w.WriteString(" ")
		_, _ = w.WriteString(attr.Name)
		_, _ = w.WriteString(`="`)

		writeAttributeValue(w, attr.Value)

		_ = w.WriteByte('"')
	}
}

// writeAttributeValue writes v HTML-escaped as a double-quoted HTML attribute
// value. Note that New converts string values from a []byte to a string, so
// the string case is the common one and must be escaped too.
func writeAttributeValue(w hugio.FlexiWriter, v any) {
	switch vv := v.(type) {
	case []byte:
		_, _ = w.Write(util.EscapeHTML(vv))
	case string:
		_, _ = w.Write(util.EscapeHTML([]byte(vv)))
	default:
		_, _ = w.Write(util.EscapeHTML([]byte(cast.ToString(vv))))
	}
}
