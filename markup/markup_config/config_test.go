// Copyright 2019 The Hugo Authors. All rights reserved.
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

package markup_config

import (
	"testing"

	"github.com/gohugoio/hugo/config"

	qt "github.com/frankban/quicktest"
)

func TestConfig(t *testing.T) {
	c := qt.New(t)

	c.Run("Decode", func(c *qt.C) {
		c.Parallel()
		v := config.New()

		v.Set("markup", map[string]any{
			"goldmark": map[string]any{
				"renderer": map[string]any{
					"unsafe": true,
				},
			},
			"asciidocext": map[string]any{
				"workingFolderCurrent": true,
				"safeMode":             "save",
				"extensions":           []string{"asciidoctor-html5s"},
			},
		})

		conf, err := Decode(v)

		c.Assert(err, qt.IsNil)
		c.Assert(conf.Goldmark.Renderer.Unsafe, qt.Equals, true)
		c.Assert(conf.Goldmark.Parser.Attribute.Title, qt.Equals, true)
		c.Assert(conf.Goldmark.Parser.Attribute.Block, qt.Equals, false)

		c.Assert(conf.AsciiDocExt.WorkingFolderCurrent, qt.Equals, true)
		c.Assert(conf.AsciiDocExt.Extensions[0], qt.Equals, "asciidoctor-html5s")
	})

	// We changed the typographer extension config from a bool to a struct in 0.112.0.
	// We changed the footnote extension config from a bool to a struct in 0.151.0.
	c.Run("Decode legacy Goldmark configs", func(c *qt.C) {
		c.Parallel()
		v := config.New()

		v.Set("markup", map[string]any{
			"goldmark": map[string]any{
				"extensions": map[string]any{
					"footnote":    false,
					"typographer": false,
				},
			},
		})

		conf, err := Decode(v)

		c.Assert(err, qt.IsNil)
		c.Assert(conf.Goldmark.Extensions.Footnote.Enable, qt.Equals, false)
		c.Assert(conf.Goldmark.Extensions.Typographer.Disable, qt.Equals, true)

		v.Set("markup", map[string]any{
			"goldmark": map[string]any{
				"extensions": map[string]any{
					"footnote":    true,
					"typographer": true,
				},
			},
		})

		conf, err = Decode(v)

		c.Assert(err, qt.IsNil)
		c.Assert(conf.Goldmark.Extensions.Footnote.Enable, qt.Equals, true)
		c.Assert(conf.Goldmark.Extensions.Typographer.Disable, qt.Equals, false)
		c.Assert(conf.Goldmark.Extensions.Typographer.Ellipsis, qt.Equals, "&hellip;")
	})
}

func TestDecodeDoesNotMutateDefault(t *testing.T) {
	c := qt.New(t)

	v := config.New()
	v.Set("markup", map[string]any{
		"asciidocext": map[string]any{
			"attributes": map[string]any{"my-attribute": "value"},
		},
	})

	conf, err := Decode(v)
	c.Assert(err, qt.IsNil)
	c.Assert(conf.AsciiDocExt.Attributes, qt.DeepEquals, map[string]any{"my-attribute": "value"})
	c.Assert(Default.AsciiDocExt.Attributes, qt.HasLen, 0)

	conf, err = Decode(config.New())
	c.Assert(err, qt.IsNil)
	c.Assert(conf.AsciiDocExt.Attributes, qt.HasLen, 0)

	// Changes to the decoded config must not leak either.
	conf.AsciiDocExt.Attributes["foo"] = "bar"
	c.Assert(Default.AsciiDocExt.Attributes, qt.HasLen, 0)
}
