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
	"unicode"

	"golang.org/x/image/font"
)

// Characters, in addition to closing punctuation and combining marks, that cannot start a line.
const noLineStart = "!,.:;?%‰…‥–—" +
	"、。，．：；？！％｡､･・ー々〻ゝゞヽヾ〜～ｰﾞﾟ" +
	"ぁぃぅぇぉっゃゅょゎゕゖァィゥェォッャュョヮヵヶｧｨｩｪｫｬｭｮｯ"

// wrapText breaks text into lines no wider than width pixels.
// Lines are broken on whitespace and between CJK characters.
// A segment that cannot be broken may be wider than width.
func wrapText(face font.Face, text string, width int) []string {
	var lines []string
	for line := range strings.SplitSeq(text, "\n") {
		var current string
		for word := range strings.FieldsSeq(line) {
			sep := " "
			for _, segment := range splitCJK(word) {
				if current == "" {
					current = segment
				} else if next := current + sep + segment; font.MeasureString(face, next).Ceil() <= width {
					current = next
				} else {
					lines = append(lines, current)
					current = segment
				}
				sep = ""
			}
		}
		lines = append(lines, current)
	}
	return lines
}

// splitCJK splits word into segments that can be placed on separate lines.
func splitCJK(word string) []string {
	var (
		segments []string
		start    int
		prev     rune
	)
	for i, r := range word {
		if i > 0 && canBreakBetween(prev, r) {
			segments = append(segments, word[start:i])
			start = i
		}
		prev = r
	}
	return append(segments, word[start:])
}

func canBreakBetween(a, b rune) bool {
	if !isCJK(a) && !isCJK(b) {
		return false
	}
	if unicode.In(a, unicode.Ps, unicode.Pi) {
		return false
	}
	return !unicode.In(b, unicode.Pe, unicode.Pf, unicode.M) && !strings.ContainsRune(noLineStart, b)
}

// isCJK reports whether r belongs to a script written without spaces between words.
// This does not include Hangul.
func isCJK(r rune) bool {
	return unicode.In(r, unicode.Han, unicode.Hiragana, unicode.Katakana) ||
		r >= 0x3001 && r <= 0x303f || // CJK punctuation.
		r == '・' || r == 'ー' ||
		r >= 0xff01 && r <= 0xff65 // Fullwidth forms and halfwidth punctuation.
}
