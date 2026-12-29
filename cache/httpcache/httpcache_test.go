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

package httpcache

import (
	"testing"
	"time"

	qt "github.com/frankban/quicktest"
	"github.com/gohugoio/hugo/config"
)

func TestGlobMatcher(t *testing.T) {
	c := qt.New(t)

	g := GlobMatcher{
		Includes: []string{"**/*.jpg", "**.png", "**/bar/**"},
		Excludes: []string{"**/foo.jpg", "**.css"},
	}

	p, err := g.CompilePredicate()
	c.Assert(err, qt.IsNil)

	c.Assert(p("foo.jpg"), qt.IsFalse)
	c.Assert(p("foo.png"), qt.IsTrue)
	c.Assert(p("foo/bar.jpg"), qt.IsTrue)
	c.Assert(p("foo/bar.png"), qt.IsTrue)
	c.Assert(p("foo/bar/foo.jpg"), qt.IsFalse)
	c.Assert(p("foo/bar/foo.css"), qt.IsFalse)
	c.Assert(p("foo.css"), qt.IsFalse)
	c.Assert(p("foo/bar/foo.css"), qt.IsFalse)
	c.Assert(p("foo/bar/foo.xml"), qt.IsTrue)
}

func TestDefaultConfig(t *testing.T) {
	c := qt.New(t)

	_, err := DefaultConfig.Compile()
	c.Assert(err, qt.IsNil)
}

func TestDecodeConfigInjectsDefaultAndCompiles(t *testing.T) {
	c := qt.New(t)

	cfg, err := DecodeConfig(config.BaseConfig{}, map[string]any{})
	c.Assert(err, qt.IsNil)
	c.Assert(cfg, qt.DeepEquals, DefaultConfig)

	_, err = cfg.Compile()
	c.Assert(err, qt.IsNil)

	cfg, err = DecodeConfig(config.BaseConfig{}, map[string]any{
		"cache": map[string]any{
			"polls": []map[string]any{
				{"disable": true},
			},
		},
	})
	c.Assert(err, qt.IsNil)

	_, err = cfg.Compile()
	c.Assert(err, qt.IsNil)
}

func TestDecodeConfigPolls(t *testing.T) {
	c := qt.New(t)

	cfg, err := DecodeConfig(config.BaseConfig{}, map[string]any{
		"polls": []map[string]any{
			{"low": "10s", "high": "1m", "for": map[string]any{"includes": "**.json"}},
			{},
		},
	})
	c.Assert(err, qt.IsNil)
	c.Assert(cfg.Polls, qt.DeepEquals, []PollConfig{
		{Low: 10 * time.Second, High: time.Minute, For: GlobMatcher{Includes: []string{"**.json"}}},
		{Disable: true, For: DefaultConfig.Cache.For},
	})
	c.Assert(cfg.Cache, qt.DeepEquals, DefaultConfig.Cache)
}

func TestDecodeConfigDoesNotShareDefaults(t *testing.T) {
	c := qt.New(t)

	for _, m := range []map[string]any{
		nil,
		{"respectcachecontrolnostoreinresponse": true},
		{"polls": []map[string]any{{}}},
	} {
		cfg, err := DecodeConfig(config.BaseConfig{}, m)
		c.Assert(err, qt.IsNil)
		cfg.Cache.For.Excludes[0] = "foo"
		cfg.Polls[0].Disable = false
		if len(cfg.Polls[0].For.Includes) > 0 {
			cfg.Polls[0].For.Includes[0] = "foo"
		}
		c.Assert(DefaultConfig.Cache.For.Excludes, qt.DeepEquals, []string{"**"})
		c.Assert(DefaultConfig.Polls, qt.DeepEquals, []PollConfig{{Disable: true, For: GlobMatcher{Includes: []string{"**"}}}})
	}
}

func TestDecodeConfigRespectCacheControlDefaults(t *testing.T) {
	c := qt.New(t)

	for _, test := range []struct {
		m                 map[string]any
		request, response bool
	}{
		{nil, true, false},
		{map[string]any{"respectcachecontrolnostoreinresponse": true}, true, true},
		{map[string]any{"polls": []map[string]any{{"disable": true}}}, true, false},
		{map[string]any{"respectcachecontrolnostoreinrequest": false}, false, false},
	} {
		cfg, err := DecodeConfig(config.BaseConfig{}, test.m)
		c.Assert(err, qt.IsNil)
		c.Assert(cfg.RespectCacheControlNoStoreInRequest, qt.Equals, test.request)
		c.Assert(cfg.RespectCacheControlNoStoreInResponse, qt.Equals, test.response)
	}

	// The default excludes must not be added to these.
	cfg, err := DecodeConfig(config.BaseConfig{}, map[string]any{
		"cache": map[string]any{"for": map[string]any{"includes": []string{"**"}}},
	})
	c.Assert(err, qt.IsNil)
	c.Assert(cfg.Cache.For, qt.DeepEquals, GlobMatcher{Includes: []string{"**"}})
}
