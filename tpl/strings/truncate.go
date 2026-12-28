// Copyright 2016 The Hugo Authors. All rights reserved.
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

package strings

import (
	"errors"
	"html"
	"html/template"
	"slices"
	"strings"
	"unicode"
	"unicode/utf8"

	"github.com/gohugoio/hugo/common/hhtml"
	"github.com/spf13/cast"
)

// Truncate truncates the string in s to the specified length.
// If the text or the ellipsis is of type template.HTML, the result is template.HTML, else a string.
func (ns *Namespace) Truncate(s any, options ...any) (any, error) {
	length, err := cast.ToIntE(s)
	if err != nil {
		return "", err
	}
	var textParam any
	var ellipsis string
	var isHTMLEllipsis bool

	switch len(options) {
	case 0:
		return "", errors.New("truncate requires a length and a string")
	case 1:
		textParam = options[0]
		ellipsis = " …"
	case 2:
		textParam = options[1]
		ellipsis, err = cast.ToStringE(options[0])
		if err != nil {
			return "", errors.New("ellipsis must be a string")
		}
		_, isHTMLEllipsis = options[0].(template.HTML)
	default:
		return "", errors.New("too many arguments passed to truncate")
	}

	text, err := cast.ToStringE(textParam)
	if err != nil {
		return "", errors.New("text must be a string")
	}

	_, isHTML := textParam.(template.HTML)

	t := truncator{length: length, html: isHTML}

	if !isHTML {
		end, cut := t.scanText(text, 0, len(text))
		if !cut {
			end, ellipsis = len(text), ""
		}
		if !isHTMLEllipsis {
			return text[:end] + ellipsis, nil
		}
		return template.HTML(html.EscapeString(text[:end]) + ellipsis), nil
	}

	if !isHTMLEllipsis {
		ellipsis = html.EscapeString(ellipsis)
	}

	if utf8.RuneCountInString(text) <= length {
		return template.HTML(text), nil
	}

	sc := hhtml.NewScanner(text, 0)
	for {
		textStart := sc.Pos()
		tok, ok := sc.Next(len(text))
		textEnd := len(text)
		if ok {
			textEnd = tok.Start
		}
		if end, cut := t.scanText(text, textStart, textEnd); cut {
			return template.HTML(truncateHTML(text, end, ellipsis)), nil
		}
		if !ok {
			return template.HTML(text), nil
		}
		t.lastWordIndex = t.lastNonSpace
		if tok.Type == hhtml.StartTag && !tok.SelfClosing && hhtml.IsRawTextElement(tok.Name) {
			sc.SkipRawText(len(text), tok.Name)
		}
	}
}

// truncateHTML returns s[:end] followed by ellipsis and the end tags of
// the elements left open.
func truncateHTML(s string, end int, ellipsis string) string {
	var buf [16]string
	stack := buf[:0]
	sc := hhtml.NewScanner(s, 0)
	for {
		tok, ok := sc.Next(end)
		if !ok {
			break
		}
		stack = hhtml.UpdateElementStack(&sc, stack, tok, end)
	}

	var b strings.Builder
	b.WriteString(s[:end])
	b.WriteString(ellipsis)
	for _, name := range slices.Backward(stack) {
		b.WriteString("</")
		b.WriteString(name)
		b.WriteString(">")
	}
	return b.String()
}

type truncator struct {
	length        int
	html          bool // count a character reference such as &amp; as one character
	currentLen    int
	lastWordIndex int
	lastNonSpace  int
}

// scanText counts the runes in the text s[start:end].
// If length is exceeded, it returns the position to cut s at and true.
func (t *truncator) scanText(s string, start, end int) (int, bool) {
	for i := start; i < end; {
		r, size := utf8.DecodeRuneInString(s[i:end])
		if t.html && r == '&' {
			r, size = decodeCharRef(s[i:end])
		}
		t.currentLen++
		if unicode.IsSpace(r) {
			t.lastWordIndex = t.lastNonSpace
		} else if unicode.In(r, unicode.Han, unicode.Hangul, unicode.Hiragana, unicode.Katakana) {
			t.lastWordIndex = t.lastNonSpace
			t.lastNonSpace = i + size
			if t.currentLen <= t.length {
				t.lastWordIndex = t.lastNonSpace
			}
		} else {
			t.lastNonSpace = i + size
		}

		if t.currentLen > t.length {
			if t.lastWordIndex == 0 {
				return i, true
			}
			return t.lastWordIndex, true
		}
		i += size
	}
	return 0, false
}

// decodeCharRef decodes a semicolon-terminated HTML character reference at the
// start of s (s[0] == '&'), returning the decoded rune and byte length,
// or ('&', 1) if s does not start with a valid reference.
func decodeCharRef(s string) (rune, int) {
	if len(s) < 4 {
		return '&', 1
	}
	if s[1] == '#' {
		j := 2
		hex := false
		if s[2] == 'x' || s[2] == 'X' {
			hex = true
			j = 3
		}
		start := j
		var x rune
		for ; j < len(s); j++ {
			c := s[j]
			var d rune
			if '0' <= c && c <= '9' {
				d = rune(c - '0')
			} else if hex && 'a' <= c && c <= 'f' {
				d = rune(c-'a') + 10
			} else if hex && 'A' <= c && c <= 'F' {
				d = rune(c-'A') + 10
			} else {
				break
			}
			if x <= unicode.MaxRune {
				if hex {
					x = 16*x + d
				} else {
					x = 10*x + d
				}
			}
		}
		if j == start || j >= len(s) || s[j] != ';' {
			return '&', 1
		}
		// 0x80..0x9F map to Windows-1252 characters (none are whitespace or CJK; 0x85 maps to '…', not NEL).
		if x == 0 || (0x80 <= x && x <= 0x9F) || (0xD800 <= x && x <= 0xDFFF) || x > unicode.MaxRune {
			return utf8.RuneError, j + 1
		}
		return x, j + 1
	}

	// The longest named reference, &CounterClockwiseContourIntegral;, has 33 bytes.
	limit := min(len(s), 33)
	j := 1
	for j < limit {
		c := s[j]
		if !('a' <= c && c <= 'z' || 'A' <= c && c <= 'Z' || '0' <= c && c <= '9') {
			break
		}
		j++
	}
	if j < 3 || j >= limit || s[j] != ';' {
		return '&', 1
	}
	u := html.UnescapeString(s[:j+1])
	// Reject unmatched candidates and partial legacy prefix matches (e.g. &notit; -> ¬it;).
	if len(u) > 1 && u[len(u)-1] == ';' {
		return '&', 1
	}
	r, _ := utf8.DecodeRuneInString(u)
	return r, j + 1
}
