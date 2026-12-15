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

package attributes

import (
	"bytes"
	"strconv"

	"github.com/yuin/goldmark/v2/text"
	"github.com/yuin/goldmark/v2/util"
)

// Parse parses a {...} attribute list, e.g. from a code fence info string,
// into typed values: string, float64, bool, nil and []any.
// Goldmark v2 only produces string values, so this is a port of Goldmark v1's
// attribute parser (MIT licensed, https://github.com/yuin/goldmark).
func Parse(b []byte) ([]Attribute, bool) {
	return parseAttributes(text.NewReader(b, text.IdentityDecoder))
}

func parseAttributes(reader text.Reader) ([]Attribute, bool) {
	savedLine, savedPosition := reader.Position()
	reader.SkipSpaces()
	if reader.Peek() != '{' {
		reader.SetPosition(savedLine, savedPosition)
		return nil, false
	}
	reader.Advance(1)
	attrs := []Attribute{}
	for {
		if reader.Peek() == '}' {
			reader.Advance(1)
			return attrs, true
		}
		attr, ok := parseAttribute(reader)
		if !ok {
			reader.SetPosition(savedLine, savedPosition)
			return nil, false
		}
		merged := false
		if attr.Name == "class" {
			for i, a := range attrs {
				if a.Name == "class" {
					attrs[i].Value = a.Value.(string) + " " + attr.Value.(string)
					merged = true
					break
				}
			}
		}
		if !merged {
			attrs = append(attrs, attr)
		}
		reader.SkipSpaces()
		if reader.Peek() == ',' {
			reader.Advance(1)
			reader.SkipSpaces()
		}
	}
}

func isAttributeNameStart(c byte) bool {
	return (c >= 'a' && c <= 'z') || (c >= 'A' && c <= 'Z') || c == '_' || c == ':'
}

func isAttributeNameChar(c byte) bool {
	return isAttributeNameStart(c) || (c >= '0' && c <= '9') || c == '.' || c == '-'
}

func parseAttribute(reader text.Reader) (Attribute, bool) {
	reader.SkipSpaces()
	c := reader.Peek()
	if c == '#' || c == '.' {
		reader.Advance(1)
		line, _ := reader.PeekLine()
		i := 0
		for ; i < len(line) && !util.IsSpace(line[i]) &&
			(!util.IsPunct(line[i]) || line[i] == '_' ||
				line[i] == '-' || line[i] == ':' || line[i] == '.'); i++ {
		}
		name := "class"
		if c == '#' {
			name = "id"
		}
		reader.Advance(i)
		return Attribute{Name: name, Value: string(line[:i])}, true
	}
	line, _ := reader.PeekLine()
	if len(line) == 0 || !isAttributeNameStart(line[0]) {
		return Attribute{}, false
	}
	i := 0
	for i < len(line) && isAttributeNameChar(line[i]) {
		i++
	}
	name := string(line[:i])
	reader.Advance(i)
	reader.SkipSpaces()
	if reader.Peek() != '=' {
		return Attribute{}, false
	}
	reader.Advance(1)
	reader.SkipSpaces()
	value, ok := parseAttributeValue(reader)
	if !ok {
		return Attribute{}, false
	}
	if _, isString := value.(string); name == "class" && !isString {
		return Attribute{}, false
	}
	return Attribute{Name: name, Value: value}, true
}

func parseAttributeValue(reader text.Reader) (any, bool) {
	reader.SkipSpaces()
	c := reader.Peek()
	switch {
	case c == text.EOF:
		return nil, false
	case c == '{':
		return parseAttributes(reader)
	case c == '[':
		return parseAttributeArray(reader)
	case c == '"':
		return parseAttributeString(reader)
	case c == '-' || c == '+' || util.IsNumeric(c):
		return parseAttributeNumber(reader)
	default:
		return parseAttributeOthers(reader)
	}
}

func parseAttributeArray(reader text.Reader) ([]any, bool) {
	reader.Advance(1) // skip [
	ret := []any{}
	for i := 0; ; i++ {
		c := reader.Peek()
		comma := false
		if i != 0 && c == ',' {
			reader.Advance(1)
			comma = true
		}
		if c == ']' {
			if !comma {
				reader.Advance(1)
				return ret, true
			}
			return nil, false
		}
		reader.SkipSpaces()
		value, ok := parseAttributeValue(reader)
		if !ok {
			return nil, false
		}
		ret = append(ret, value)
		reader.SkipSpaces()
	}
}

func parseAttributeString(reader text.Reader) (string, bool) {
	reader.Advance(1) // skip "
	line, _ := reader.PeekLine()
	var buf bytes.Buffer
	for i := 0; i < len(line); {
		c := line[i]
		if c == '\\' && i != len(line)-1 {
			i += 2
			switch n := line[i-1]; n {
			case '"', '/', '\\':
				buf.WriteByte(n)
			case 'b':
				buf.WriteByte('\b')
			case 'f':
				buf.WriteByte('\f')
			case 'n':
				buf.WriteByte('\n')
			case 'r':
				buf.WriteByte('\r')
			case 't':
				buf.WriteByte('\t')
			default:
				buf.WriteByte('\\')
				i--
			}
			continue
		}
		if c == '"' {
			reader.Advance(i + 1)
			return buf.String(), true
		}
		buf.WriteByte(c)
		i++
	}
	return "", false
}

func scanAttributeDecimal(reader text.Reader, buf *bytes.Buffer) {
	for c := reader.Peek(); util.IsNumeric(c); c = reader.Peek() {
		buf.WriteByte(c)
		reader.Advance(1)
	}
}

func parseAttributeNumber(reader text.Reader) (float64, bool) {
	sign := 1.0
	switch reader.Peek() {
	case '-':
		sign = -1
		reader.Advance(1)
	case '+':
		reader.Advance(1)
	}
	var buf bytes.Buffer
	scanAttributeDecimal(reader, &buf)
	if buf.Len() == 0 {
		return 0, false
	}
	if c := reader.Peek(); c == '.' {
		buf.WriteByte(c)
		reader.Advance(1)
		scanAttributeDecimal(reader, &buf)
	}
	if c := reader.Peek(); c == 'e' || c == 'E' {
		buf.WriteByte(c)
		reader.Advance(1)
		if c = reader.Peek(); c == '-' || c == '+' {
			buf.WriteByte(c)
			reader.Advance(1)
		}
		scanAttributeDecimal(reader, &buf)
	}
	f, err := strconv.ParseFloat(buf.String(), 64)
	if err != nil {
		return 0, false
	}
	return sign * f, true
}

func parseAttributeOthers(reader text.Reader) (any, bool) {
	line, _ := reader.PeekLine()
	if len(line) == 0 || !isAttributeNameStart(line[0]) {
		return nil, false
	}
	i := 0
	for i < len(line) && isAttributeNameChar(line[i]) {
		i++
	}
	value := string(line[:i])
	reader.Advance(i)
	switch value {
	case "true":
		return true, true
	case "false":
		return false, true
	case "null":
		return nil, true
	}
	return value, true
}
