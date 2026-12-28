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
	"html/template"
	"reflect"
	"strings"
	"testing"
)

func TestTruncate(t *testing.T) {
	t.Parallel()

	var err error
	cases := []struct {
		v1    any
		v2    any
		v3    any
		want  any
		isErr bool
	}{
		{10, "I am a test sentence", nil, "I am a …", false},
		{10, "", "I am a test sentence", "I am a", false},
		{10, "", "a b c d e f g h i j k", "a b c d e", false},
		{12, "", "<b>Should be escaped</b>", "<b>Should be", false},
		{10, template.HTML(" <a href='#'>Read more</a>"), "I am a test sentence", template.HTML("I am a <a href='#'>Read more</a>"), false},
		{20, template.HTML("I have a <a href='/markdown'>Markdown link</a> inside."), nil, template.HTML("I have a <a href='/markdown'>Markdown …</a>"), false},
		{10, "IamanextremelylongwordthatjustgoesonandonandonjusttoannoyyoualmostasifIwaswritteninGermanActuallyIbettheresagermanwordforthis", nil, "Iamanextre …", false},
		{10, template.HTML("<p>IamanextremelylongwordthatjustgoesonandonandonjusttoannoyyoualmostasifIwaswritteninGermanActuallyIbettheresagermanwordforthis</p>"), nil, template.HTML("<p>Iamanextre …</p>"), false},
		{13, template.HTML("With <a href=\"/markdown\">Markdown</a> inside."), nil, template.HTML("With <a href=\"/markdown\">Markdown …</a>"), false},
		{14, "Hello中国 Good 好的", nil, "Hello中国 Good 好 …", false},
		{12, "", "日本語でHugoを使います", "日本語でHugoを使いま", false},
		{12, "", "日本語で Hugo を使います", "日本語で Hugo を使", false},
		{8, "", "日本語でHugoを使います", "日本語でHugo", false},
		{10, "", "日本語で Hugo を使います", "日本語で Hugo", false},
		{9, "", "日本語で Hugo を使います", "日本語で Hugo", false},
		{7, "", "日本語でHugoを使います", "日本語で", false},
		{7, "", "日本語で Hugo を使います", "日本語で", false},
		{6, "", "日本語でHugoを使います", "日本語で", false},
		{6, "", "日本語で Hugo を使います", "日本語で", false},
		{5, "", "日本語でHugoを使います", "日本語で", false},
		{5, "", "日本語で Hugo を使います", "日本語で", false},
		{4, "", "日本語でHugoを使います", "日本語で", false},
		{4, "", "日本語で Hugo を使います", "日本語で", false},
		{15, "", template.HTML("A <br> tag that's not closed"), template.HTML("A <br> tag that's"), false},
		{14, template.HTML("<p>Hello中国 Good 好的</p>"), nil, template.HTML("<p>Hello中国 Good 好 …</p>"), false},
		{2, template.HTML("<p>P1</p><p>P2</p>"), nil, template.HTML("<p>P1 …</p>"), false},
		{3, template.HTML(strings.Repeat("<p>P</p>", 20)), nil, template.HTML("<p>P</p><p>P</p><p>P …</p>"), false},
		{18, template.HTML("<p>test <b>hello</b> test something</p>"), nil, template.HTML("<p>test <b>hello</b> test …</p>"), false},
		{4, template.HTML("<p>a<b><i>b</b>c d e</p>"), nil, template.HTML("<p>a<b><i>b</b>c …</p>"), false},
		{3, template.HTML("<p>a<wbr>b c d</p>"), nil, template.HTML("<p>a<wbr>b …</p>"), false},
		{3, template.HTML("<p><source src=a>b <track src=a>c <embed src=a>d e</p>"), nil, template.HTML("<p><source src=a>b <track src=a>c …</p>"), false},
		{3, template.HTML("<p>a <!-- raw HTML omitted -->b c d</p>"), nil, template.HTML("<p>a <!-- raw HTML omitted -->b …</p>"), false},
		{3, template.HTML("<p>a <span title='x > y'>b</span> c d</p>"), nil, template.HTML("<p>a <span title='x > y'>b …</span></p>"), false},
		{3, template.HTML("<p>a <script>var b = '<i>';</script>b c d</p>"), nil, template.HTML("<p>a <script>var b = '<i>';</script>b …</p>"), false},
		{9, template.HTML("<P>I <3 Hugo very much</P>"), nil, template.HTML("<P>I <3 Hugo …</p>"), false},
		{3, template.HTML("a&amp;b&amp;c&amp;d"), nil, template.HTML("a&amp;b …"), false},
		{5, template.HTML("<p>caf&eacute; au lait</p>"), nil, template.HTML("<p>caf&eacute; …</p>"), false},
		{7, template.HTML("<p>Tom &amp; Jerry</p>"), nil, template.HTML("<p>Tom &amp; …</p>"), false},
		{11, template.HTML("<p>Tom &amp; Jerry</p>"), nil, template.HTML("<p>Tom &amp; Jerry</p>"), false},
		{2, template.HTML("&#60;&#x3C;&lt;"), nil, template.HTML("&#60;&#x3C; …"), false},
		{3, template.HTML("a &b; &c d e"), nil, template.HTML("a …"), false},
		{3, "a&amp;b", nil, "a&a …", false},
		{6, template.HTML("foo&#32;barbaz"), nil, template.HTML("foo …"), false},
		{6, template.HTML("foo&nbsp;barbaz"), nil, template.HTML("foo …"), false},
		{6, template.HTML("foo&#133;barbaz"), nil, template.HTML("foo&#133;ba …"), false},
		{2, template.HTML("&#26085;&#26412;&#35486;"), nil, template.HTML("&#26085;&#26412; …"), false},
		{6, template.HTML("Hello&#20013;&#22269; Good"), nil, template.HTML("Hello&#20013; …"), false},
		{1, template.HTML("&#" + strings.Repeat("0", 40) + "65;B"), nil, template.HTML("&#" + strings.Repeat("0", 40) + "65; …"), false},
		{1, template.HTML("&#x" + strings.Repeat("0", 40) + "41;B"), nil, template.HTML("&#x" + strings.Repeat("0", 40) + "41; …"), false},
		{3, template.HTML("a &notit; b"), nil, template.HTML("a …"), false},
		{3, template.HTML("a &#65oops; b"), nil, template.HTML("a …"), false},
		{3, template.HTML("&notit;abc"), nil, template.HTML("&no …"), false},
		{2, template.HTML("a&semi;b"), nil, template.HTML("a&semi; …"), false},
		{1, template.HTML("&CounterClockwiseContourIntegral;b"), nil, template.HTML("&CounterClockwiseContourIntegral; …"), false},
		{1, template.HTML("&#999999999999999999999999;b"), nil, template.HTML("&#999999999999999999999999; …"), false},
		{
			42,
			template.HTML(`With strangely formatted
							<a
							href="#"
								target="_blank"
							>HTML</a
							>
							inside.`),
			nil,
			template.HTML(`With strangely formatted
							<a
							href="#"
								target="_blank"
							>HTML …</a>`),
			false,
		},
		{10, nil, nil, template.HTML(""), true},
		{nil, nil, nil, template.HTML(""), true},
	}
	for i, c := range cases {
		var result any
		if c.v2 == nil {
			result, err = ns.Truncate(c.v1)
		} else if c.v3 == nil {
			result, err = ns.Truncate(c.v1, c.v2)
		} else {
			result, err = ns.Truncate(c.v1, c.v2, c.v3)
		}

		if c.isErr {
			if err == nil {
				t.Errorf("[%d] Slice didn't return an expected error", i)
			}
		} else {
			if err != nil {
				t.Errorf("[%d] failed: %s", i, err)
				continue
			}
			if !reflect.DeepEqual(result, c.want) {
				t.Errorf("[%d] got '%s' but expected '%s'", i, result, c.want)
			}
		}
	}

	// Too many arguments
	_, err = ns.Truncate(10, " ...", "I am a test sentence", "wrong")
	if err == nil {
		t.Errorf("Should have errored")
	}
}

func BenchmarkTruncate(b *testing.B) {
	b.Run("Plain text", func(b *testing.B) {
		for b.Loop() {
			ns.Truncate(10, "I am a test sentence")
		}
	})

	b.Run("With link", func(b *testing.B) {
		for b.Loop() {
			ns.Truncate(10, "I have a <a href='/markdown'>Markdown link</a> inside")
		}
	})
}
