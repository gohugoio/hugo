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

package highlight

import (
	_ "embed"
	"strings"
	"sync"

	"github.com/alecthomas/chroma/v2"
	"github.com/odvcencio/gotreesitter"
	"github.com/odvcencio/gotreesitter/grammars/go"
	"github.com/odvcencio/gotreesitter/grammars/python"
	"github.com/odvcencio/gotreesitter/grammars/sql"
)

//go:embed queries/go.scm
var goHighlightQuery string

//go:embed queries/python.scm
var pythonHighlightQuery string

//go:embed queries/sql.scm
var sqlHighlightQuery string

// Highlighters reuse mutable parser and query buffers.
var treeSitterHighlighters = map[string]*sync.Pool{
	"Go":     newTreeSitterPool(golang.Language, goHighlightQuery),
	"Python": newTreeSitterPool(python.Language, pythonHighlightQuery),
	"SQL":    newTreeSitterPool(sql.Language, sqlHighlightQuery),
}

func newTreeSitterPool(language func() *gotreesitter.Language, query string) *sync.Pool {
	return &sync.Pool{New: func() any {
		h, _ := gotreesitter.NewHighlighter(language(), query)
		return h
	}}
}

// treeSitterTokens returns nil when the caller should fall back to Chroma.
func treeSitterTokens(code, language string) chroma.Iterator {
	pool := treeSitterHighlighters[language]
	if pool == nil {
		return nil
	}
	h := pool.Get().(*gotreesitter.Highlighter)
	if h == nil {
		return nil
	}
	defer pool.Put(h)

	code = strings.ReplaceAll(strings.ReplaceAll(code, "\r\n", "\n"), "\r", "\n")
	ranges, tree, err := h.HighlightIncrementalStrict([]byte(code), nil)
	if tree != nil {
		tree.Release()
	}
	if err != nil || len(ranges) == 0 {
		return nil
	}

	tokens := make([]chroma.Token, 0, len(ranges)+1)
	pos := 0
	for _, r := range ranges {
		start, end := int(r.StartByte), int(r.EndByte)
		if start < pos || end <= start || end > len(code) {
			return nil
		}
		if start > pos {
			tokens = append(tokens, chroma.Token{Type: chroma.Text, Value: code[pos:start]})
		}
		typ, ok := treeSitterTokenTypes[r.Capture]
		if !ok {
			typ = chroma.Text
		}
		tokens = append(tokens, chroma.Token{Type: typ, Value: code[start:end]})
		pos = end
	}
	if pos < len(code) {
		tokens = append(tokens, chroma.Token{Type: chroma.Text, Value: code[pos:]})
	}
	return chroma.Literator(tokens...)
}

var treeSitterTokenTypes = map[string]chroma.TokenType{
	"comment":               chroma.Comment,
	"constant":              chroma.NameConstant,
	"constant.builtin":      chroma.NameBuiltin,
	"constructor":           chroma.NameClass,
	"embedded":              chroma.LiteralStringInterpol,
	"escape":                chroma.LiteralStringEscape,
	"function":              chroma.NameFunction,
	"function.builtin":      chroma.NameBuiltin,
	"function.method":       chroma.NameFunction,
	"keyword":               chroma.Keyword,
	"keyword.declaration":   chroma.KeywordDeclaration,
	"keyword.namespace":     chroma.KeywordNamespace,
	"number":                chroma.LiteralNumber,
	"operator":              chroma.Operator,
	"property":              chroma.NameAttribute,
	"punctuation.bracket":   chroma.Punctuation,
	"punctuation.delimiter": chroma.Punctuation,
	"punctuation.special":   chroma.Punctuation,
	"string":                chroma.LiteralString,
	"type":                  chroma.KeywordType,
	"type.builtin":          chroma.KeywordType,
	"variable":              chroma.NameOther,
}
