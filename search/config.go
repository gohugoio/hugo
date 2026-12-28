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

	defaultExcludeSelector = "[data-hugo-search-exclude]"
)

var defaultFields = map[string]float64{
	"title":       5.0,
	"headings":    3.0,
	"keywords":    3.0,
	"summary":     2.0,
	"description": 2.0,
	"content":     1.0,
}

// Config configures native search index generation.
type Config struct {
	// Enable native search index generation and Site.SearchClient.
	Enable bool

	// Canonical output format to index (default "html").
	OutputFormat string

	// Directory path under each site's dimension root where index files are published (default "_search").
	Path string

	// Store word positions in postings to support exact phrase search and proximity ranking (default true).
	Positions bool

	// Split rendered HTML content into sub-page records on anchored headings (<h1..h6 id>) and <dt id> (default false).
	Fragments bool

	// Taxonomy or page param names to expose as filterable facets, e.g. tags or params.topics.
	Facets []string

	// Map of page field names (title, linktitle, summary, description, keywords, content, headings, or custom params, e.g. params.topics)
	// to ranking weights. Fields with weight <= 0 are omitted.
	Fields map[string]float64

	// Page matchers selecting which pages to include. If empty, defaults to page, section, and home kinds.
	Includes []page.PageMatcher

	// Page matchers excluding matching pages from the index.
	Excludes []page.PageMatcher

	// Selectors excluding matching HTML elements in the page content and summary from the index.
	// This is a subset of the CSS selector syntax: A combination of element, .class, #id, [attribute] and [attribute=value].
	ExcludeSelectors []string

	// Target raw JSON size in bytes per inverted-index chunk (default 80 KiB).
	// Smaller sites whose full index fits within ChunkSize are inlined into meta.json.
	ChunkSize int

	excludeSelectors []selector
}

// DefaultConfig returns the default search configuration (disabled).
func DefaultConfig() Config {
	return Config{
		OutputFormat:     defaultOutputFormat,
		Path:             defaultPath,
		Positions:        true,
		Fields:           maps.Clone(defaultFields),
		ExcludeSelectors: []string{defaultExcludeSelector},
		ChunkSize:        defaultChunkSize,
	}
}

// Clone returns a deep copy safe for per-language config cloning.
func (c Config) Clone() Config {
	c.Facets = slices.Clone(c.Facets)
	c.Fields = maps.Clone(c.Fields)
	c.Includes = slices.Clone(c.Includes)
	c.Excludes = slices.Clone(c.Excludes)
	c.ExcludeSelectors = slices.Clone(c.ExcludeSelectors)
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

	rawIncludes, hasIncludes := m["includes"]
	rawExcludes, hasExcludes := m["excludes"]
	rawFields, hasFields := m["fields"]
	delete(m, "includes")
	delete(m, "excludes")
	delete(m, "fields")

	if _, found := m["excludeselectors"]; found {
		// mapstructure merges into existing slices, so an empty slice would keep the default.
		cfg.ExcludeSelectors = nil
	}

	if err := mapstructure.WeakDecode(m, &cfg); err != nil {
		return cfg, err
	}

	if hasFields {
		fm := make(map[string]any)
		flattenFields("", hmaps.ToStringMap(rawFields), fm)
		var decoded map[string]float64
		if err := mapstructure.WeakDecode(fm, &decoded); err != nil {
			return cfg, fmt.Errorf("search.fields: %w", err)
		}
		cfg.Fields = make(map[string]float64, len(decoded))
		for k, w := range decoded {
			if err := hmaps.ValidateKeyPath(k); err != nil {
				return cfg, fmt.Errorf("invalid search.fields key: %w", err)
			}
			if w > 0 {
				cfg.Fields[k] = w
			}
		}
	}

	if hasIncludes {
		ms, err := decodeMatchers(rawIncludes)
		if err != nil {
			return cfg, fmt.Errorf("search.includes: %w", err)
		}
		cfg.Includes = ms
	}
	if hasExcludes {
		ms, err := decodeMatchers(rawExcludes)
		if err != nil {
			return cfg, fmt.Errorf("search.excludes: %w", err)
		}
		cfg.Excludes = ms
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
		if err := hmaps.ValidateKeyPath(cfg.Facets[i]); err != nil {
			return cfg, fmt.Errorf("invalid search.facets[%d]: %w", i, err)
		}
	}
	cfg.Facets = hstrings.UniqueStringsReuse(cfg.Facets)

	return cfg, nil
}

// flattenFields flattens nested maps in src into dst using dotted keys, so that
// e.g. TOML's params.topics = 1 (a nested table) becomes "params.topics".
func flattenFields(prefix string, src, dst map[string]any) {
	for k, v := range src {
		if k == hmaps.MergeStrategyKey {
			continue
		}
		k = prefix + strings.ToLower(strings.TrimSpace(k))
		switch vv := v.(type) {
		case map[string]any:
			flattenFields(k+".", vv, dst)
		case hmaps.Params:
			flattenFields(k+".", vv, dst)
		default:
			dst[k] = v
		}
	}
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

// InitConfig compiles PageMatcher globs, sites matrices and exclude selectors.
func (c *Config) InitConfig(_ loggers.Logger, _ sitesmatrix.VectorStore, configuredDimensions *sitesmatrix.ConfiguredDimensions) error {
	for i := range c.Includes {
		if err := c.Includes[i].Compile(nil, configuredDimensions); err != nil {
			return fmt.Errorf("failed to compile search.includes[%d]: %w", i, err)
		}
	}
	for i := range c.Excludes {
		if err := c.Excludes[i].Compile(nil, configuredDimensions); err != nil {
			return fmt.Errorf("failed to compile search.excludes[%d]: %w", i, err)
		}
	}
	c.excludeSelectors = make([]selector, len(c.ExcludeSelectors))
	for i, s := range c.ExcludeSelectors {
		var err error
		if c.excludeSelectors[i], err = parseSelector(s); err != nil {
			return fmt.Errorf("invalid search.excludeSelectors[%d]: %w", i, err)
		}
	}
	return nil
}

// MatchesPage reports whether a page should be included in the search index.
func (c Config) MatchesPage(kind, path, env string, siteVector sitesmatrix.Vector) bool {
	if len(c.Includes) == 0 {
		switch kind {
		case kinds.KindPage, kinds.KindSection, kinds.KindHome:
		default:
			return false
		}
	} else {
		matched := false
		for _, m := range c.Includes {
			if m.Match(kind, path, env, siteVector) {
				matched = true
				break
			}
		}
		if !matched {
			return false
		}
	}

	for _, m := range c.Excludes {
		if m.Match(kind, path, env, siteVector) {
			return false
		}
	}
	return true
}

func (c Config) HasContentField() bool {
	return c.Fields["content"] > 0
}
