// Copyright 2027 The Hugo Authors. All rights reserved.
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

package images

import (
	"strings"
	"testing"

	qt "github.com/frankban/quicktest"
	"golang.org/x/image/font/basicfont"
)

func TestWrapText(t *testing.T) {
	t.Parallel()
	c := qt.New(t)

	face := basicfont.Face7x13 // Every character is 7 pixels wide.

	for _, test := range []struct {
		name  string
		text  string
		chars int
		want  string
	}{
		{"empty", "", 5, ""},
		{"words", "aa bb cc", 5, "aa bb|cc"},
		{"collapse whitespace", " aa   bb ", 5, "aa bb"},
		{"newlines", "aa\n\nbb", 5, "aa||bb"},
		{"long first word", "aaaaaaa bb", 5, "aaaaaaa|bb"},
		{"Chinese", "中文标题很长", 4, "中文标题|很长"},
		{"Japanese", "あいうえおカキク", 3, "あいう|えおカ|キク"},
		{"Korean breaks on words", "한국어 제목", 4, "한국어|제목"},
		{"mixed", "使用Hugo生成", 6, "使用Hugo|生成"},
		{"mixed with spaces", "使用 Hugo 生成", 7, "使用 Hugo|生成"},
		{"no Latin break", "中Hugo", 3, "中|Hugo"},
		{"closing punctuation", "中文标题。很长", 4, "中文标|题。很长"},
		{"ASCII punctuation", "中文标题, 很长", 4, "中文标|题, 很|长"},
		{"opening bracket", "中文标「题很」长", 4, "中文标|「题很」|长"},
		{"quotes", "中文标“题很”长", 4, "中文标|“题很”|长"},
		{"small kana", "あいうしゃ", 4, "あいう|しゃ"},
		{"prolonged sound mark", "あいサーバー", 3, "あい|サー|バー"},
		{"combining mark", "あいか\u3099", 3, "あい|か\u3099"},
	} {
		c.Run(test.name, func(c *qt.C) {
			got := strings.Join(wrapText(face, test.text, test.chars*7), "|")
			c.Assert(got, qt.Equals, test.want)
		})
	}
}
