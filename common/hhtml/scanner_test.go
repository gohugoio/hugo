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

package hhtml

import (
	"fmt"
	"strings"
	"testing"

	qt "github.com/frankban/quicktest"
)

func TestScanner(t *testing.T) {
	c := qt.New(t)

	scan := func(s string) string {
		var parts []string
		sc := NewScanner(s, 0)
		for {
			t, ok := sc.Next(len(s))
			if !ok {
				break
			}
			switch t.Type {
			case StartTag:
				if t.SelfClosing {
					parts = append(parts, fmt.Sprintf("<%s/>@%d", t.Name, t.Start))
				} else {
					parts = append(parts, fmt.Sprintf("<%s>@%d", t.Name, t.Start))
				}
				if IsRawTextElement(t.Name) {
					sc.SkipRawText(len(s), t.Name)
				}
			case EndTag:
				parts = append(parts, fmt.Sprintf("</%s>@%d", t.Name, t.Start))
			case Markup:
				parts = append(parts, fmt.Sprintf("markup@%d", t.Start))
			}
		}
		return strings.Join(parts, " ")
	}

	c.Assert(scan("no tags"), qt.Equals, "")
	c.Assert(scan("<P>a</P>"), qt.Equals, "<p>@0 </p>@4")
	c.Assert(scan(`<a title="1>2" data-x='">'>x</a>`), qt.Equals, "<a>@0 </a>@28")
	c.Assert(scan("<br/><img src=x /><p>"), qt.Equals, "<br/>@0 <img/>@5 <p>@18")
	// See issue 15946. A trailing '/' in an unquoted attribute value
	// is part of the value, so the tag is not self-closing.
	c.Assert(scan("<a href=/docs/>x</a>"), qt.Equals, "<a>@0 </a>@16")
	c.Assert(scan("<a href=https://example.com/>x</a>"), qt.Equals, "<a>@0 </a>@30")
	c.Assert(scan("<script src=/app/>alert(1)</script>visible"), qt.Equals, "<script>@0 </script>@26")
	c.Assert(scan("<a href=/search?q=a/b>x</a>"), qt.Equals, "<a>@0 </a>@23")
	c.Assert(scan("I <3 Hugo <b>"), qt.Equals, "<b>@10")
	c.Assert(scan("<!-- <b> --><!DOCTYPE html><![CDATA[<b>]]><?xml?></ x>"), qt.Equals, "markup@0 markup@12 markup@27 markup@42 markup@49")
	c.Assert(scan("<script>if (a</b) {}</SCRIPT ><p>"), qt.Equals, "<script>@0 </script>@20 <p>@30")
	c.Assert(scan("<b"), qt.Equals, "<b>@0")
	c.Assert(scan("a <"), qt.Equals, "")
}

func TestLookupAttribute(t *testing.T) {
	c := qt.New(t)

	for _, test := range []struct {
		tag, name, value string
		found            bool
	}{
		{`<p>`, "p", "", false},
		{`<p class="a b">`, "class", "a b", true},
		{`<p CLASS = 'a>b' id=c>`, "class", "a>b", true},
		{`<p CLASS = 'a>b' id=c>`, "id", "c", true},
		{`<p title="id=x">`, "id", "", false},
		{`<p data-id="x">`, "id", "", false},
		{`<p hidden id="a&amp;b"/>`, "id", "a&b", true},
		{`<p hidden/>`, "hidden", "", true},
		{`<p id=a id=b>`, "id", "a", true},
		{`<p ="x" id=a>`, "id", "a", true},
		{`<p id="a`, "id", "a", true},
		{`<p id=`, "id", "", true},
		{`<p title="a`, "id", "", false},
		{`<p title="`, "id", "", false},
	} {
		value, found := LookupAttribute(test.tag, test.name)
		c.Assert(found, qt.Equals, test.found, qt.Commentf(test.tag))
		c.Assert(value, qt.Equals, test.value, qt.Commentf(test.tag))
	}
}
