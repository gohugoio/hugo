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

package search

import (
	"fmt"
	"maps"
	"slices"
	"strings"

	"github.com/gohugoio/hugo/common/hmaps"
	"github.com/gohugoio/hugo/common/hstrings"
	"github.com/gohugoio/hugo/common/loggers"
	"github.com/gohugoio/hugo/hugolib/sitesmatrix"
	"github.com/gohugoio/hugo/resources/kinds"
	"github.com/gohugoio/hugo/resources/page"
	"github.com/mitchellh/mapstructure"
)

const (
	defaultOutputFormat = "html"
	defaultPath         = "_search"
	defaultChunkSize    = 80 * 1024 // ~80 KB raw JSON (~20-25 KB gzipped)
)

var defaultFields = map[string]float64{
	"title":       5.0,
	"keywords":    3.0,
	"summary":     2.0,
	"description": 2.0,
	"content":     1.0,
}

// Config configures native search index generation.
type Config struct {
	Enable       bool
	OutputFormat string
	Path         string
	Positions    bool
	Fragments    bool
	Facets       []string
	Fields       map[string]float64
	Match        []page.PageMatcher
	Exclude      []page.PageMatcher
	ChunkSize    int
}

// DefaultConfig returns the default search configuration (disabled).
func DefaultConfig() Config {
	return Config{
		OutputFormat: defaultOutputFormat,
		Path:         defaultPath,
		Positions:    true,
		Fields:       maps.Clone(defaultFields),
		ChunkSize:    defaultChunkSize,
	}
}

// Clone returns a deep copy safe for per-language config cloning.
func (c Config) Clone() Config {
	c.Facets = slices.Clone(c.Facets)
	c.Fields = maps.Clone(c.Fields)
	c.Match = slices.Clone(c.Match)
	c.Exclude = slices.Clone(c.Exclude)
	return c
}

// DecodeConfig decodes the "search" configuration section.
func DecodeConfig(in any) (Config, error) {
	cfg := DefaultConfig()
	if in == nil {
		return cfg, nil
	}

	m := hmaps.CleanConfigStringMap(hmaps.ToStringMap(in))
	if len(m) == 0 {
		return cfg, nil
	}

	rawMatch, hasMatch := m["match"]
	rawExclude, hasExclude := m["exclude"]
	rawFields, hasFields := m["fields"]
	delete(m, "match")
	delete(m, "exclude")
	delete(m, "fields")

	if err := mapstructure.WeakDecode(m, &cfg); err != nil {
		return cfg, err
	}

	if hasFields {
		fm := hmaps.CleanConfigStringMap(hmaps.ToStringMap(rawFields))
		var decoded map[string]float64
		if err := mapstructure.WeakDecode(fm, &decoded); err != nil {
			return cfg, fmt.Errorf("search.fields: %w", err)
		}
		cfg.Fields = make(map[string]float64, len(decoded))
		for k, w := range decoded {
			if w > 0 {
				cfg.Fields[strings.ToLower(k)] = w
			}
		}
	}

	if hasMatch {
		ms, err := decodeMatchers(rawMatch)
		if err != nil {
			return cfg, fmt.Errorf("search.match: %w", err)
		}
		cfg.Match = ms
	}
	if hasExclude {
		ms, err := decodeMatchers(rawExclude)
		if err != nil {
			return cfg, fmt.Errorf("search.exclude: %w", err)
		}
		cfg.Exclude = ms
	}

	cfg.OutputFormat = strings.ToLower(strings.TrimSpace(cfg.OutputFormat))
	if cfg.OutputFormat == "" {
		cfg.OutputFormat = defaultOutputFormat
	}

	cfg.Path = strings.Trim(strings.TrimSpace(cfg.Path), "/")
	if cfg.Path == "" {
		cfg.Path = defaultPath
	}

	if cfg.ChunkSize <= 0 {
		cfg.ChunkSize = defaultChunkSize
	}

	for i, f := range cfg.Facets {
		cfg.Facets[i] = strings.ToLower(strings.TrimSpace(f))
	}
	cfg.Facets = hstrings.UniqueStringsReuse(cfg.Facets)

	return cfg, nil
}

func decodeMatchers(in any) ([]page.PageMatcher, error) {
	if in == nil {
		return nil, nil
	}
	ms, err := hmaps.ToSliceStringMap(in)
	if err != nil {
		return nil, err
	}
	out := make([]page.PageMatcher, 0, len(ms))
	for _, m := range ms {
		var pm page.PageMatcher
		if err := page.DecodePageMatcher(m, &pm); err != nil {
			return nil, err
		}
		out = append(out, pm)
	}
	return out, nil
}

// InitConfig compiles PageMatcher globs and sites matrices.
func (c *Config) InitConfig(_ loggers.Logger, _ sitesmatrix.VectorStore, configuredDimensions *sitesmatrix.ConfiguredDimensions) error {
	for i := range c.Match {
		if err := c.Match[i].Compile(nil, configuredDimensions); err != nil {
			return fmt.Errorf("failed to compile search.match[%d]: %w", i, err)
		}
	}
	for i := range c.Exclude {
		if err := c.Exclude[i].Compile(nil, configuredDimensions); err != nil {
			return fmt.Errorf("failed to compile search.exclude[%d]: %w", i, err)
		}
	}
	return nil
}

// MatchesPage reports whether a page should be included in the search index.
func (c Config) MatchesPage(kind, path, env string, siteVector sitesmatrix.Vector) bool {
	if len(c.Match) == 0 {
		switch kind {
		case kinds.KindPage, kinds.KindSection, kinds.KindHome:
		default:
			return false
		}
	} else {
		matched := false
		for _, m := range c.Match {
			if m.Match(kind, path, env, siteVector) {
				matched = true
				break
			}
		}
		if !matched {
			return false
		}
	}

	for _, m := range c.Exclude {
		if m.Match(kind, path, env, siteVector) {
			return false
		}
	}
	return true
}

func (c Config) HasContentField() bool {
	return c.Fields["content"] > 0
}
