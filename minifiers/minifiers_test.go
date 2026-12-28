// Copyright 2018 The Hugo Authors. All rights reserved.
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

package minifiers_test

import (
	"bytes"
	"encoding/json"
	"strings"
	"testing"

	qt "github.com/frankban/quicktest"
	"github.com/gohugoio/hugo/cache/dynacache"
	"github.com/gohugoio/hugo/common/loggers"
	"github.com/gohugoio/hugo/config"
	"github.com/gohugoio/hugo/config/testconfig"
	"github.com/gohugoio/hugo/media"
	"github.com/gohugoio/hugo/minifiers"
	"github.com/gohugoio/hugo/output"
	"github.com/spf13/afero"
)

func TestNew(t *testing.T) {
	c := qt.New(t)
	m, _ := minifiers.New(media.DefaultTypes, output.DefaultFormats, testconfig.GetTestConfig(afero.NewMemMapFs(), nil), nil)

	var rawJS string
	var minJS string
	rawJS = " var  foo =1 ;   foo ++  ;  "
	minJS = "var foo=1;foo++"

	var rawJSON string
	var minJSON string
	rawJSON = "  { \"a\" : 123 , \"b\":2,  \"c\": 5 } "
	minJSON = "{\"a\":123,\"b\":2,\"c\":5}"

	for _, test := range []struct {
		tp                media.Type
		rawString         string
		expectedMinString string
	}{
		{media.Builtin.CSSType, " body { color: blue; }  ", "body{color:blue}"},
		{media.Builtin.RSSType, " <hello>  Hugo!   </hello>  ", "<hello>Hugo!</hello>"}, // RSS should be handled as XML
		{media.Builtin.JSONType, rawJSON, minJSON},
		{media.Builtin.JavascriptType, rawJS, minJS},
		// JS Regex minifiers
		{media.Type{Type: "application/ecmascript", MainType: "application", SubType: "ecmascript"}, rawJS, minJS},
		{media.Type{Type: "application/javascript", MainType: "application", SubType: "javascript"}, rawJS, minJS},
		{media.Type{Type: "application/x-javascript", MainType: "application", SubType: "x-javascript"}, rawJS, minJS},
		{media.Type{Type: "application/x-ecmascript", MainType: "application", SubType: "x-ecmascript"}, rawJS, minJS},
		{media.Type{Type: "text/ecmascript", MainType: "text", SubType: "ecmascript"}, rawJS, minJS},
		{media.Type{Type: "application/javascript", MainType: "text", SubType: "javascript"}, rawJS, minJS},
		// JSON Regex minifiers
		{media.Type{Type: "application/json", MainType: "application", SubType: "json"}, rawJSON, minJSON},
		{media.Type{Type: "application/x-json", MainType: "application", SubType: "x-json"}, rawJSON, minJSON},
		{media.Type{Type: "application/ld+json", MainType: "application", SubType: "ld+json"}, rawJSON, minJSON},
		{media.Type{Type: "application/json", MainType: "text", SubType: "json"}, rawJSON, minJSON},
	} {
		var b bytes.Buffer

		c.Assert(m.Minify(test.tp, &b, strings.NewReader(test.rawString)), qt.IsNil)
		c.Assert(b.String(), qt.Equals, test.expectedMinString)
	}
}

func TestConfigureMinify(t *testing.T) {
	c := qt.New(t)
	v := config.New()
	v.Set("minify", map[string]any{
		"disablexml": true,
		"tdewolff": map[string]any{
			"html": map[string]any{
				"keepwhitespace": true,
			},
		},
	})
	m, _ := minifiers.New(media.DefaultTypes, output.DefaultFormats, testconfig.GetTestConfig(afero.NewMemMapFs(), v), nil)

	for _, test := range []struct {
		tp                media.Type
		rawString         string
		expectedMinString string
		errorExpected     bool
	}{
		{media.Builtin.HTMLType, "<hello> Hugo! </hello>", "<hello> Hugo! </hello>", false},            // configured minifier
		{media.Builtin.CSSType, " body { color: blue; }  ", "body{color:blue}", false},                 // default minifier
		{media.Builtin.XMLType, " <hello>  Hugo!   </hello>  ", " <hello>  Hugo!   </hello>  ", false}, // disable Xml minification
	} {
		var b bytes.Buffer
		if !test.errorExpected {
			c.Assert(m.Minify(test.tp, &b, strings.NewReader(test.rawString)), qt.IsNil)
			c.Assert(b.String(), qt.Equals, test.expectedMinString)
		} else {
			err := m.Minify(test.tp, &b, strings.NewReader(test.rawString))
			c.Assert(err, qt.ErrorMatches, "minifier does not exist for mimetype")
		}
	}
}

func TestJSONRoundTrip(t *testing.T) {
	c := qt.New(t)
	m, _ := minifiers.New(media.DefaultTypes, output.DefaultFormats, testconfig.GetTestConfig(nil, nil), nil)

	for _, test := range []string{`{
    "glossary": {
        "title": "example glossary",
		"GlossDiv": {
            "title": "S",
			"GlossList": {
                "GlossEntry": {
                    "ID": "SGML",
					"SortAs": "SGML",
					"GlossTerm": "Standard Generalized Markup Language",
					"Acronym": "SGML",
					"Abbrev": "ISO 8879:1986",
					"GlossDef": {
                        "para": "A meta-markup language, used to create markup languages such as DocBook.",
						"GlossSeeAlso": ["GML", "XML"]
                    },
					"GlossSee": "markup"
                }
            }
        }
    }
}`} {

		var b bytes.Buffer
		m1 := make(map[string]any)
		m2 := make(map[string]any)
		c.Assert(json.Unmarshal([]byte(test), &m1), qt.IsNil)
		c.Assert(m.Minify(media.Builtin.JSONType, &b, strings.NewReader(test)), qt.IsNil)
		c.Assert(json.Unmarshal(b.Bytes(), &m2), qt.IsNil)
		c.Assert(m1, qt.DeepEquals, m2)
	}
}

func TestBugs(t *testing.T) {
	c := qt.New(t)
	v := config.New()
	m, _ := minifiers.New(media.DefaultTypes, output.DefaultFormats, testconfig.GetTestConfig(nil, v), nil)

	for _, test := range []struct {
		tp                media.Type
		rawString         string
		expectedMinString string
	}{
		// Issue 5506
		{media.Builtin.CSSType, " body { color: rgba(000, 000, 000, 0.7); }", "body{color:rgba(0,0,0,.7)}"},
		// Issue 8332
		{media.Builtin.HTMLType, "<i class='fas fa-tags fa-fw'></i> Tags", `<i class='fas fa-tags fa-fw'></i> Tags`},
		// Issue #13082
		{media.Builtin.HTMLType, "<gcse:searchresults-only></gcse:searchresults-only>", `<gcse:searchresults-only></gcse:searchresults-only>`},
		// Issue #14669.
		{media.Builtin.SVGType, `<use x-bind:href="myicon">`, `<use x-bind:href="myicon">`},
		{media.Builtin.SVGType, `<use :href="myicon">`, `<use :href="myicon">`},
	} {
		var b bytes.Buffer

		c.Assert(m.Minify(test.tp, &b, strings.NewReader(test.rawString)), qt.IsNil)
		c.Assert(b.String(), qt.Equals, test.expectedMinString)
	}
}

func TestMyMinify(t *testing.T) {
	c := qt.New(t)
	memCache := dynacache.New(dynacache.Options{Log: loggers.NewDefault()})
	t.Cleanup(memCache.Stop)

	v := config.New()
	v.Set("minify", map[string]any{
		"minifier": "myminify",
	})
	m, err := minifiers.New(media.DefaultTypes, output.DefaultFormats, testconfig.GetTestConfig(afero.NewMemMapFs(), v), memCache)
	c.Assert(err, qt.IsNil)
	c.Assert(m.Key(), qt.Equals, "myminify")

	for _, test := range []struct {
		tp   media.Type
		in   string
		want string
	}{
		{media.Builtin.HTMLType, "<div>\n  <p>Hello   <strong>world</strong>!</p>\n</div>", "<div><p>Hello <strong>world</strong>!</p></div>"},
		{media.Builtin.CSSType, " body { color: #ff0000; margin: 0px; }  ", "body{color:red;margin:0}"},
		{media.Builtin.JavascriptType, " var  foo = 1 ;   foo ++ ; ", "var foo=1;foo++;"},
		{media.Builtin.JavascriptType, "function keepGlobal(longParam) { const longLocal = longParam + 1; return longLocal; }", "function keepGlobal(o){return o+1}"},
		{media.Type{Type: "application/x-javascript", MainType: "application", SubType: "x-javascript"}, " var  x = 1 ; ", "var x=1;"},
		{media.Builtin.JSONType, `  { "a" : 123 , "b": 2 } `, `{"a":123,"b":2}`},
		{media.Type{Type: "application/ld+json", MainType: "application", SubType: "ld+json"}, `  { "a" : 1 } `, `{"a":1}`},
		{media.Builtin.RSSType, " <hello>\n  Hugo!\n </hello> ", "<hello>Hugo!</hello>"},
		{media.Builtin.SVGType, `<svg viewBox="0 0 10 10"  >  <path d="M0 0"/>  <text>  hi  </text>  </svg>`, `<svg viewBox="0 0 10 10"><path d="M0 0"/><text>  hi  </text></svg>`},
	} {
		var b bytes.Buffer
		c.Assert(m.Minify(test.tp, &b, strings.NewReader(test.in)), qt.IsNil)
		c.Assert(b.String(), qt.Equals, test.want)
	}

	// Transformer returns nil for unsupported media types and non-nil for supported ones.
	c.Assert(m.Transformer(media.Builtin.HTMLType), qt.IsNotNil)
	c.Assert(m.Transformer(media.Type{Type: "text/plain", MainType: "text", SubType: "plain"}), qt.IsNil)

	// Respect Disable* flags.
	vDis := config.New()
	vDis.Set("minify", map[string]any{
		"minifier":   "myminify",
		"disablexml": true,
		"disablecss": true,
	})
	mDis, err := minifiers.New(media.DefaultTypes, output.DefaultFormats, testconfig.GetTestConfig(afero.NewMemMapFs(), vDis), memCache)
	c.Assert(err, qt.IsNil)
	c.Assert(mDis.Transformer(media.Builtin.XMLType), qt.IsNil)
	c.Assert(mDis.Transformer(media.Builtin.CSSType), qt.IsNil)

	var b bytes.Buffer
	c.Assert(mDis.Minify(media.Builtin.XMLType, &b, strings.NewReader(" <a/>\n")), qt.IsNil)
	c.Assert(b.String(), qt.Equals, " <a/>\n")
}

func TestMyMinifyDoesNotUnescapeInlineScriptAndStyle(t *testing.T) {
	c := qt.New(t)
	v := config.New()
	v.Set("minify", map[string]any{"minifier": "myminify"})
	m, err := minifiers.New(media.DefaultTypes, output.DefaultFormats, testconfig.GetTestConfig(afero.NewMemMapFs(), v), nil)
	c.Assert(err, qt.IsNil)

	minify := func(tp media.Type, s string) string {
		c.Helper()
		var b bytes.Buffer
		c.Assert(m.Minify(tp, &b, strings.NewReader(s)), qt.IsNil)
		return b.String()
	}

	for _, s := range []string{
		`<svg><style>.a  { content: "\3cimg onerror=x\3e "; }</style></svg>`,
		`<svg><style>.a  { content: "\26lt;"; }</style></svg>`,
		`<svg><script>var a  = "\u0026#34;";</script></svg>`,
		`<math><style>.a  { content: "\3cimg onerror=x\3e "; }</style></math>`,
		`<noscript><style>.a  { content: "\3c\2fnoscript\3e "; }</style></noscript>`,
		`<script>var a  = "\u003c!--\u003cscript\u003e";</script>`,
		`<script>var a  = "\x3C!--";</script>`,
		`<script>var a  = "\u{3c}!--";</script>`,
		`<style>.a  { content: "\00003C/script\3e "; }</style>`,
	} {
		c.Assert(minify(media.Builtin.HTMLType, s), qt.Equals, s)
	}

	svg := `<svg><style>.a  { content: "\3cimg onerror=x\3e "; }</style></svg>`
	c.Assert(minify(media.Builtin.SVGType, svg), qt.Equals, svg)

	// Still minified.
	c.Assert(minify(media.Builtin.HTMLType, `<script>var a  = "\u0026" ; if (a  <  b) { c( ) }</script>`), qt.Equals, `<script>var a="&";a<b&&c();</script>`)
	c.Assert(minify(media.Builtin.HTMLType, `<style>.a  { color: #ff0000; }</style>`), qt.Equals, `<style>.a{color:red}</style>`)
	c.Assert(minify(media.Builtin.JavascriptType, `var a  = "\u003cb>";`), qt.Equals, `var a="<b>";`)
	c.Assert(minify(media.Builtin.CSSType, `.a  { content: "\3c "; }`), qt.Equals, `.a{content:"<"}`)
}
