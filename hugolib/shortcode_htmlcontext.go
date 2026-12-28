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

package hugolib

import (
	"bytes"
	"strings"
)

type htmlState int

const (
	htmlStateText htmlState = iota
	htmlStateComment
	htmlStateRawText // script or style body.
	htmlStateTagName
	htmlStateBeforeAttrName
	htmlStateAttrName
	htmlStateAfterAttrName
	htmlStateBeforeAttrValue
	htmlStateAttrValueUnquoted
	htmlStateAttrValueQuoted
)

// htmlScanner tracks the HTML context while scanning forward.
type htmlScanner struct {
	state htmlState
	pos   int

	nameStart int // of the current tag or attribute name.
	tag       string
	isEndTag  bool
	attr      string
	quote     byte
	valStart  int
}

// scanTo scans b up to end. It may peek, but not advance, beyond end.
func (s *htmlScanner) scanTo(b []byte, end int) {
	for s.pos < end {
		c := b[s.pos]
		switch s.state {
		case htmlStateText:
			i := bytes.IndexByte(b[s.pos:end], '<')
			if i == -1 {
				s.pos = end
				return
			}
			s.pos += i + 1
			if bytes.HasPrefix(b[s.pos:], []byte("!--")) {
				s.pos += 3
				s.state = htmlStateComment
				continue
			}
			nameStart := s.pos
			isEndTag := nameStart < len(b) && b[nameStart] == '/'
			if isEndTag {
				nameStart++
			}
			if nameStart < len(b) && isASCIILetter(b[nameStart]) {
				s.pos = nameStart
				s.nameStart = nameStart
				s.isEndTag = isEndTag
				s.state = htmlStateTagName
			}
			continue
		case htmlStateComment:
			// The opening dashes also count, <!--> is a complete comment.
			if c == '>' && bytes.HasSuffix(b[:s.pos], []byte("--")) {
				s.state = htmlStateText
			}
		case htmlStateRawText:
			i := bytes.IndexByte(b[s.pos:end], '<')
			if i == -1 {
				s.pos = end
				return
			}
			s.pos += i + 1
			nameStart := s.pos + 1
			nameEnd := nameStart + len(s.tag)
			if nameEnd < len(b) && b[s.pos] == '/' && strings.EqualFold(string(b[nameStart:nameEnd]), s.tag) && isHTMLNameEnd(b[nameEnd]) {
				s.pos = nameEnd
				s.isEndTag = true
				s.state = htmlStateBeforeAttrName
			}
			continue
		case htmlStateTagName:
			if isHTMLNameEnd(c) {
				s.tag = strings.ToLower(string(b[s.nameStart:s.pos]))
				s.state = htmlStateBeforeAttrName
				continue
			}
		case htmlStateBeforeAttrName:
			if c == '>' {
				s.closeTag(b[s.pos-1] == '/')
			} else if !isHTMLSpace(c) && c != '/' {
				s.nameStart = s.pos
				s.state = htmlStateAttrName
			}
		case htmlStateAttrName:
			if isHTMLNameEnd(c) || c == '=' {
				s.attr = strings.ToLower(string(b[s.nameStart:s.pos]))
				s.state = htmlStateAfterAttrName
				continue
			}
		case htmlStateAfterAttrName:
			if c == '=' {
				s.state = htmlStateBeforeAttrValue
			} else if !isHTMLSpace(c) {
				s.state = htmlStateBeforeAttrName
				continue
			}
		case htmlStateBeforeAttrValue:
			if c == '"' || c == '\'' {
				s.quote = c
				s.valStart = s.pos + 1
				s.state = htmlStateAttrValueQuoted
			} else if c == '>' {
				s.closeTag(false)
			} else if !isHTMLSpace(c) {
				s.state = htmlStateAttrValueUnquoted
			}
		case htmlStateAttrValueUnquoted:
			if c == '>' {
				s.closeTag(false)
			} else if isHTMLSpace(c) {
				s.state = htmlStateBeforeAttrName
			}
		case htmlStateAttrValueQuoted:
			i := bytes.IndexByte(b[s.pos:end], s.quote)
			if i == -1 {
				s.pos = end
				return
			}
			s.pos += i
			s.state = htmlStateBeforeAttrName
		}
		s.pos++
	}
}

func (s *htmlScanner) closeTag(selfClosing bool) {
	s.state = htmlStateText
	if !s.isEndTag && !selfClosing && (s.tag == "script" || s.tag == "style") {
		s.state = htmlStateRawText
	}
}

// isText reports whether the current position is outside of any tag, script or style.
func (s *htmlScanner) isText() bool {
	return s.state == htmlStateText || s.state == htmlStateComment
}

// isAllowedAttrValue reports whether the current position is inside a quoted
// value of an attribute that shortcode output may be written to.
func (s *htmlScanner) isAllowedAttrValue() bool {
	if s.state != htmlStateAttrValueQuoted {
		return false
	}
	switch s.attr {
	case "href", "src", "srcset", "alt", "title", "id", "class":
		return true
	}
	if name, ok := strings.CutPrefix(s.attr, "data-"); ok {
		return !strings.HasPrefix(name, "on")
	}
	return strings.HasPrefix(s.attr, "aria-")
}

func isHTMLSpace(c byte) bool {
	return c == ' ' || c == '\t' || c == '\n' || c == '\r' || c == '\f'
}

func isHTMLNameEnd(c byte) bool {
	return isHTMLSpace(c) || c == '/' || c == '>'
}

func isASCIILetter(c byte) bool {
	return 'a' <= c && c <= 'z' || 'A' <= c && c <= 'Z'
}
