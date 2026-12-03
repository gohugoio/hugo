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
	"strings"
	"testing"

	"github.com/alecthomas/chroma/v2"
	qt "github.com/frankban/quicktest"
)

func TestTreeSitterTokens(t *testing.T) {
	c := qt.New(t)
	for _, tt := range []struct {
		language, source string
		want             []chroma.Token
	}{
		{"Go", "package démo\r\n\rfunc label() string { return \"<é>\" }\n", []chroma.Token{
			{Type: chroma.KeywordNamespace, Value: "package"},
			{Type: chroma.NameFunction, Value: "label"},
			{Type: chroma.LiteralString, Value: "\"<é>\""},
		}},
		{"Python", "def label():\n    return '<é>'", []chroma.Token{
			{Type: chroma.Keyword, Value: "def"},
			{Type: chroma.NameFunction, Value: "label"},
			{Type: chroma.LiteralString, Value: "'<é>'"},
		}},
		{"SQL", "SELECT '<é>' AS label;", []chroma.Token{
			{Type: chroma.Keyword, Value: "SELECT"},
			{Type: chroma.LiteralString, Value: "'<é>'"},
			{Type: chroma.Punctuation, Value: ";"},
		}},
	} {
		c.Run(tt.language, func(c *qt.C) {
			it := treeSitterTokens(tt.source, tt.language)
			c.Assert(it, qt.Not(qt.IsNil))
			tokens := it.Tokens()
			var text strings.Builder
			for _, token := range tokens {
				text.WriteString(token.Value)
			}
			c.Assert(text.String(), qt.Equals, strings.NewReplacer("\r\n", "\n", "\r", "\n").Replace(tt.source))
			for _, token := range tt.want {
				c.Assert(tokens, qt.Contains, token)
			}
		})
	}
}
