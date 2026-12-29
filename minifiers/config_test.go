// Copyright 2024 The Hugo Authors. All rights reserved.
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
	"encoding/json"
	"maps"
	"slices"
	"testing"

	qt "github.com/frankban/quicktest"
	"github.com/gohugoio/hugo/config"
	"github.com/gohugoio/hugo/config/testconfig"
	"github.com/gohugoio/hugo/minifiers"
	"github.com/gohugoio/hugo/parser"
)

func TestConfig(t *testing.T) {
	c := qt.New(t)
	v := config.New()

	v.Set("minify", map[string]any{
		"disablexml": true,
		"tdewolff": map[string]any{
			"html": map[string]any{
				"keepwhitespace": false,
			},
		},
	})

	conf := testconfig.GetTestConfigs(nil, v).Base.Minify

	c.Assert(conf.MinifyOutput, qt.Equals, false)
	c.Assert(conf.Minifier, qt.Equals, "tdewolff")

	// explicitly set value
	c.Assert(conf.Tdewolff.HTML.KeepWhitespace, qt.Equals, false)
	// default value
	c.Assert(conf.Tdewolff.HTML.KeepEndTags, qt.Equals, true)
	c.Assert(conf.Tdewolff.CSS.Version, qt.Equals, 0)

	// `enable` flags
	c.Assert(conf.DisableHTML, qt.Equals, false)
	c.Assert(conf.DisableXML, qt.Equals, true)
}

func TestConfigDeprecations(t *testing.T) {
	c := qt.New(t)

	// Test default values of deprecated root keys.
	v := config.New()
	v.Set("minify", false)
	conf := testconfig.GetTestConfigs(nil, v).Base.Minify
	c.Assert(conf.MinifyOutput, qt.Equals, false)
	c.Assert(conf.Minifier, qt.Equals, "tdewolff")

	v = config.New()
	v.Set("minifyoutput", false)
	conf = testconfig.GetTestConfigs(nil, v).Base.Minify
	c.Assert(conf.MinifyOutput, qt.Equals, false)
	c.Assert(conf.Minifier, qt.Equals, "tdewolff")

	// Test non-default values of deprecated root keys.
	v = config.New()
	v.Set("minify", true)
	conf = testconfig.GetTestConfigs(nil, v).Base.Minify
	c.Assert(conf.MinifyOutput, qt.Equals, true)

	v = config.New()
	v.Set("minifyoutput", true)
	conf = testconfig.GetTestConfigs(nil, v).Base.Minify
	c.Assert(conf.MinifyOutput, qt.Equals, true)
}

func TestConfigUpstreamDeprecations(t *testing.T) {
	c := qt.New(t)

	// Test default values of deprecated keys.
	v := config.New()
	v.Set("minify", map[string]any{
		"tdewolff": map[string]any{
			"css": map[string]any{
				"decimals": 0,
				"keepcss2": true,
			},
			"html": map[string]any{
				"keepconditionalcomments": true,
			},
			"svg": map[string]any{
				"decimals": 0,
			},
		},
	})

	conf := testconfig.GetTestConfigs(nil, v).Base.Minify

	c.Assert(conf.Tdewolff.CSS.Precision, qt.Equals, 0)
	c.Assert(conf.Tdewolff.CSS.Version, qt.Equals, 2)
	c.Assert(conf.Tdewolff.HTML.KeepSpecialComments, qt.Equals, true)
	c.Assert(conf.Tdewolff.SVG.Precision, qt.Equals, 0)

	// Test non-default values of deprecated keys.
	v = config.New()
	v.Set("minify", map[string]any{
		"tdewolff": map[string]any{
			"css": map[string]any{
				"decimals": 6,
				"keepcss2": false,
			},
			"html": map[string]any{
				"keepconditionalcomments": false,
			},
			"svg": map[string]any{
				"decimals": 7,
			},
		},
	})

	conf = testconfig.GetTestConfigs(nil, v).Base.Minify

	c.Assert(conf.Tdewolff.CSS.Precision, qt.Equals, 6)
	c.Assert(conf.Tdewolff.CSS.Version, qt.Equals, 0)
	c.Assert(conf.Tdewolff.HTML.KeepSpecialComments, qt.Equals, false)
	c.Assert(conf.Tdewolff.SVG.Precision, qt.Equals, 7)
}

func TestConfigMarshalJSONOmitsInternalKeys(t *testing.T) {
	c := qt.New(t)

	conf := testconfig.GetTestConfigs(nil, config.New()).Base.Minify
	b, err := json.Marshal(parser.LowerCaseCamelJSONMarshaller{Value: conf})
	c.Assert(err, qt.IsNil)

	var m struct {
		Tdewolff map[string]map[string]any
	}
	c.Assert(json.Unmarshal(b, &m), qt.IsNil)

	keys := func(m map[string]any) []string {
		return slices.Sorted(maps.Keys(m))
	}

	c.Assert(keys(m.Tdewolff["css"]), qt.DeepEquals, []string{"precision", "version"})
	c.Assert(keys(m.Tdewolff["html"]), qt.DeepEquals, []string{
		"keepComments",
		"keepDefaultAttrVals",
		"keepDocumentTags",
		"keepEndTags",
		"keepQuotes",
		"keepSpecialComments",
		"keepWhitespace",
		"templateDelims",
	})
	c.Assert(m.Tdewolff, qt.HasLen, 6)
}

func TestConfigMinifierOption(t *testing.T) {
	c := qt.New(t)

	v := config.New()
	v.Set("minify", map[string]any{
		"minifier": "myminify",
	})
	conf := testconfig.GetTestConfigs(nil, v).Base.Minify
	c.Assert(conf.Minifier, qt.Equals, "myminify")

	// Invalid minifier value returns error.
	_, err := minifiers.DecodeConfig(map[string]any{
		"minifier": "unknown",
	})
	c.Assert(err, qt.ErrorMatches, `.*invalid minify\.minifier.*`)
}

func TestDecodeConfigDoesNotMutateDefault(t *testing.T) {
	c := qt.New(t)

	conf, err := minifiers.DecodeConfig(map[string]any{
		"tdewolff": map[string]any{
			"svg": map[string]any{
				"keepnamespaces": []string{"foo"},
			},
		},
	})
	c.Assert(err, qt.IsNil)
	c.Assert(conf.Tdewolff.SVG.KeepNamespaces, qt.DeepEquals, []string{"foo"})

	for range 2 {
		conf, err = minifiers.DecodeConfig(nil)
		c.Assert(err, qt.IsNil)
		c.Assert(conf.Tdewolff.SVG.KeepNamespaces, qt.DeepEquals, []string{"", "x-bind"})
		// Changes to the decoded config must not leak either.
		conf.Tdewolff.SVG.KeepNamespaces[0] = "foo"
	}
}
