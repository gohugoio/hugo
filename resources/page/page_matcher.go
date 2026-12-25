// Copyright 2020 The Hugo Authors. All rights reserved.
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

package page

import (
	"fmt"
	"iter"
	"path"
	"path/filepath"
	"slices"
	"strings"

	"github.com/gohugoio/hugo/common/hashing"
	"github.com/gohugoio/hugo/common/hmaps"
	"github.com/gohugoio/hugo/common/hstrings"
	"github.com/gohugoio/hugo/common/hugo"
	"github.com/gohugoio/hugo/common/loggers"
	"github.com/gohugoio/hugo/config"
	"github.com/gohugoio/hugo/hugofs/hglob"
	"github.com/gohugoio/hugo/hugolib/sitesmatrix"
	"github.com/gohugoio/hugo/resources/kinds"
	"github.com/mitchellh/mapstructure"
)

// A PageMatcher can be used to match a Page with Glob patterns.
// Note that the pattern matching is case insensitive.
type PageMatcher struct {
	// A Glob pattern matching the content path below /content.
	// Expects Unix-styled slashes.
	// Note that this is the virtual path, so it starts at the mount root
	// with a leading "/".
	Path string

	// A Glob pattern matching the Page's Kind(s), e.g. "{home,section}"
	Kind string

	// A Glob pattern matching the Page's language, e.g. "{en,sv}".
	// Deprecated: use Sites.Matrix instead.
	Lang string

	// The sites to apply this to.
	// Note that we currently only use the Matrix field for cascade matching.
	Sites sitesmatrix.Sites `mapstructure:"sites"`

	// A Glob pattern matching the Page's Environment, e.g. "{production,development}".
	Environment string

	// Compiled values.
	// The site vectors to apply this to.
	SitesMatrixCompiled sitesmatrix.VectorProvider `mapstructure:"-"`
	kindGlob            hstrings.Matcher
	pathGlob            hstrings.Matcher
	environmentGlob     hstrings.Matcher
}

// Equal compares the configured fields; compiled state is ignored.
func (m PageMatcher) Equal(other PageMatcher) bool {
	return m.Path == other.Path &&
		m.Kind == other.Kind &&
		m.Lang == other.Lang &&
		m.Environment == other.Environment &&
		m.Sites.Equal(other.Sites)
}

func (m PageMatcher) Matches(p Page) bool {
	return m.Match(p.Kind(), p.Path(), p.Site().Hugo().Environment(), nil)
}

func (m PageMatcher) Match(kind, path, environment string, sitesMatrix sitesmatrix.VectorProvider) bool {
	if sitesMatrix != nil {
		if m.SitesMatrixCompiled != nil && !m.SitesMatrixCompiled.HasAnyVector(sitesMatrix) {
			return false
		}
	}
	if m.kindGlob != nil && !m.kindGlob.Match(kind) {
		return false
	}

	if m.pathGlob != nil {
		// TODO(bep) Path() vs filepath vs leading slash.
		p := strings.ToLower(filepath.ToSlash(path))
		if !strings.HasPrefix(p, "/") {
			p = "/" + p
		}
		if !m.pathGlob.Match(p) {
			return false
		}
	}

	if m.environmentGlob != nil && !m.environmentGlob.Match(environment) {
		return false
	}

	return true
}

var disallowedCascadeKeys = map[string]bool{
	// These define the structure of the page tree and cannot
	// currently be set in the cascade.
	"kind":    true,
	"path":    true,
	"lang":    true,
	"cascade": true,
}

// See issue 11977.
func isGlobWithExtension(s string) bool {
	pathParts := strings.Split(s, "/")
	last := pathParts[len(pathParts)-1]
	return strings.Count(last, ".") > 0
}

func checkCascadePattern(logger loggers.Logger, m PageMatcher) {
	if m.Lang != "" {
		hugo.DeprecateWithLogger("cascade.target.language", "cascade.target.sites.matrix instead, see https://gohugo.io/content-management/front-matter/#target", "v0.150.0", logger.Logger())
	}
}

func AddLangToCascadeTargetMap(lang string, m hmaps.Params) {
	hmaps.SetNestedParamIfNotSet("target.sites.matrix.languages", ".", lang, m)
}

func DecodeCascadeConfig(in any) (*PageMatcherParamsConfigs, error) {
	buildConfig := func(in any) (CascadeConfig, any, error) {
		dec := cascadeConfigDecoder{}

		if in == nil {
			return CascadeConfig{}, []map[string]any{}, nil
		}

		ms, err := hmaps.ToSliceStringMap(in)
		if err != nil {
			return CascadeConfig{}, nil, err
		}

		var cfgs []PageMatcherParamsConfig

		for _, m := range ms {
			m = hmaps.CleanConfigStringMap(m)
			var (
				c   PageMatcherParamsConfig
				err error
			)
			c, err = dec.mapToPageMatcherParamsConfig(m)
			if err != nil {
				return CascadeConfig{}, nil, err
			}
			for k := range m {
				if disallowedCascadeKeys[k] {
					return CascadeConfig{}, nil, fmt.Errorf("key %q not allowed in cascade config", k)
				}
			}
			cfgs = append(cfgs, c)
		}

		if len(cfgs) == 0 {
			return CascadeConfig{}, nil, nil
		}

		var n int
		for _, cfg := range cfgs {
			if len(cfg.Params) > 0 || len(cfg.Fields) > 0 {
				cfgs[n] = cfg
				n++
			}
		}

		if n == 0 {
			return CascadeConfig{}, nil, nil
		}

		cfgs = cfgs[:n]

		return CascadeConfig{Cascades: cfgs}, cfgs, nil
	}

	c, err := config.DecodeNamespace[[]PageMatcherParamsConfig](in, buildConfig)
	if err != nil || len(c.Config.Cascades) == 0 {
		return nil, err
	}

	return &PageMatcherParamsConfigs{c: []*config.ConfigNamespace[[]PageMatcherParamsConfig, CascadeConfig]{c}}, nil
}

type cascadeConfigDecoder struct{}

func (d cascadeConfigDecoder) mapToPageMatcherParamsConfig(m map[string]any) (PageMatcherParamsConfig, error) {
	var pcfg PageMatcherParamsConfig
	if pcfg.Fields == nil {
		pcfg.Fields = make(hmaps.Params)
	}
	if pcfg.Params == nil {
		pcfg.Params = make(hmaps.Params)
	}

	for k, v := range m {
		klc := strings.ToLower(k)
		switch klc {
		case "_target", "target":
			if klc == "_target" {
				hugo.Deprecate("cascade._target", "Use cascade.target instead, see https://gohugo.io/content-management/front-matter/#target", "v0.156.0")
			}
			var target PageMatcher
			if err := d.decodePageMatcher(v, &target); err != nil {
				return pcfg, err
			}
			pcfg.Target = target
		case "params":
			params := hmaps.ToStringMap(v)
			for k, v := range params {
				if _, found := pcfg.Params[k]; !found {
					pcfg.Params[k] = v
				}
			}
		default:
			pcfg.Fields[k] = v
		}
	}
	return pcfg, pcfg.init()
}

// DecodePageMatcher decodes m into v.
func DecodePageMatcher(m any, v *PageMatcher) error {
	return (cascadeConfigDecoder{}).decodePageMatcher(m, v)
}

// Compile compiles globs and sites matrix for this PageMatcher.
// A Path not starting with "/" or "*" is joined to "/"; see resolvePathPattern.
func (v *PageMatcher) Compile(defaults sitesmatrix.VectorStore, configuredDimensions *sitesmatrix.ConfiguredDimensions) error {
	return v.compile("/", defaults, configuredDimensions)
}

func (v *PageMatcher) compile(base string, defaults sitesmatrix.VectorStore, configuredDimensions *sitesmatrix.ConfiguredDimensions) error {
	p, err := resolvePathPattern(base, v.Path)
	if err != nil {
		return err
	}
	v.Path = p
	return v.compileSitesMatrix(defaults, configuredDimensions)
}

// resolvePathPattern joins a Path glob to base unless it starts with "/", "*", "[", or "\".
// Those prefixes can match the leading slash of a logical path, so joining them
// would change what existing patterns match.
// Each alternative in a leading brace set is joined separately.
func resolvePathPattern(base, pattern string) (string, error) {
	if pattern == "" {
		return "", nil
	}
	if hasParentDirSegment(pattern) {
		return "", fmt.Errorf("path %q: \"..\" is not allowed", pattern)
	}
	if pattern[0] == '{' {
		end, alts := splitLeadingBraces(pattern)
		if end == -1 {
			// Unbalanced; let the glob compiler report it.
			return pattern, nil
		}
		for i, alt := range alts {
			if alt == "" {
				continue
			}
			var err error
			if alts[i], err = resolvePathPattern(base, alt); err != nil {
				return "", err
			}
		}
		return "{" + strings.Join(alts, ",") + "}" + pattern[end+1:], nil
	}
	switch pattern[0] {
	case '/', '*', '[', '\\':
		return pattern, nil
	}
	if base == "" {
		base = "/"
	}
	return path.Join(base, pattern), nil
}

func hasParentDirSegment(pattern string) bool {
	return slices.Contains(strings.FieldsFunc(pattern, func(r rune) bool {
		return r == '/' || r == '{' || r == '}' || r == ','
	}), "..")
}

// splitLeadingBraces returns the index of the brace closing the leading "{"
// and its top-level comma separated alternatives, or -1 if unbalanced.
func splitLeadingBraces(s string) (int, []string) {
	var (
		depth int
		start = 1
		alts  []string
	)
	for i := 0; i < len(s); i++ {
		switch s[i] {
		case '\\':
			i++
		case '[':
			// Braces and commas in a character class are literals; skip to its closing "]".
			for i++; i < len(s) && s[i] != ']'; i++ {
				if s[i] == '\\' {
					i++
				}
			}
		case '{':
			depth++
		case '}':
			depth--
			if depth == 0 {
				return i, append(alts, s[start:i])
			}
		case ',':
			if depth == 1 {
				alts = append(alts, s[start:i])
				start = i + 1
			}
		}
	}
	return -1, nil
}

// decodePageMatcher decodes m into v.
func (d cascadeConfigDecoder) decodePageMatcher(m any, v *PageMatcher) error {
	m = stringifyMapKeys(m)
	var md mapstructure.Metadata
	dec, err := mapstructure.NewDecoder(&mapstructure.DecoderConfig{
		WeaklyTypedInput: true,
		Metadata:         &md,
		Result:           v,
	})
	if err != nil {
		return err
	}
	if err := dec.Decode(m); err != nil {
		return err
	}

	if err := validateUnusedPageMatcherKeys(md.Unused); err != nil {
		return err
	}

	v.Kind = strings.ToLower(v.Kind)
	if v.Kind != "" {
		g, _ := hglob.GetGlob(v.Kind)
		found := slices.ContainsFunc(kinds.AllKindsInPages, g.Match)
		if !found {
			return fmt.Errorf("%q did not match a valid Page Kind", v.Kind)
		}
	}

	v.Path = filepath.ToSlash(strings.ToLower(v.Path))

	if v.Lang != "" {
		v.Sites.Matrix.Languages = append(v.Sites.Matrix.Languages, v.Lang)
		v.Sites.Matrix.Languages = hstrings.UniqueStringsReuse(v.Sites.Matrix.Languages)
	}

	return nil
}

func isIgnoredPageMatcherUnusedKey(klc string) bool {
	switch klc {
	case hmaps.MergeStrategyKey,
		"sites." + hmaps.MergeStrategyKey,
		"sites.matrix." + hmaps.MergeStrategyKey,
		"sites.complements." + hmaps.MergeStrategyKey:
		return true
	}
	return false
}

func validateUnusedPageMatcherKeys(unused []string) error {
	if len(unused) == 0 {
		return nil
	}
	var filtered []string
	var hasTopLevel bool
	for _, k := range unused {
		klc := strings.ToLower(k)
		if isIgnoredPageMatcherUnusedKey(klc) {
			continue
		}
		if !strings.HasPrefix(klc, "sites.") {
			hasTopLevel = true
		}
		filtered = append(filtered, k)
	}
	if len(filtered) == 0 {
		return nil
	}

	slices.Sort(filtered)
	var suffix string
	if hasTopLevel {
		suffix = "; supported keys are environment, kind, path, sites"
	}
	if len(filtered) == 1 {
		return fmt.Errorf("invalid page matcher key %q%s", filtered[0], suffix)
	}
	quoted := make([]string, len(filtered))
	for i, k := range filtered {
		quoted[i] = fmt.Sprintf("%q", k)
	}
	return fmt.Errorf("invalid page matcher keys %s%s", strings.Join(quoted, ", "), suffix)
}

func needsStringifyMapKeys(in any) bool {
	switch m := in.(type) {
	case map[any]any:
		return true
	case map[string]any:
		for _, v := range m {
			if needsStringifyMapKeys(v) {
				return true
			}
		}
	case hmaps.Params:
		for _, v := range m {
			if needsStringifyMapKeys(v) {
				return true
			}
		}
	}
	return false
}

func stringifyMapKeys(in any) any {
	if !needsStringifyMapKeys(in) {
		return in
	}
	switch m := in.(type) {
	case map[any]any:
		out := make(map[string]any, len(m))
		for k, v := range m {
			out[fmt.Sprint(k)] = stringifyMapKeys(v)
		}
		return out
	case map[string]any:
		out := make(map[string]any, len(m))
		for k, v := range m {
			out[k] = stringifyMapKeys(v)
		}
		return out
	case hmaps.Params:
		out := make(map[string]any, len(m))
		for k, v := range m {
			out[k] = stringifyMapKeys(v)
		}
		return out
	default:
		return in
	}
}

func (v *PageMatcher) compileGlobs() error {
	var err error
	if v.Kind != "" {
		v.kindGlob, err = hglob.GetGlob(v.Kind)
		if err != nil {
			return err
		}
	}
	if v.Path != "" {
		v.pathGlob, err = hglob.GetGlob(v.Path)
		if err != nil {
			return err
		}
	}
	if v.Environment != "" {
		v.environmentGlob, err = hglob.GetGlob(v.Environment)
		if err != nil {
			return err
		}
	}
	return nil
}

// DecodeCascadeConfigOptions
func (v *PageMatcher) compileSitesMatrix(defaults sitesmatrix.VectorStore, configuredDimensions *sitesmatrix.ConfiguredDimensions) error {
	if err := v.compileGlobs(); err != nil {
		return err
	}

	if v.Sites.Matrix.IsZero() && defaults == nil {
		// Nothing to do.
		v.SitesMatrixCompiled = nil
		return nil
	}
	intSetsCfg := sitesmatrix.IntSetsConfig{
		Globs: v.Sites.Matrix,
	}

	b := sitesmatrix.NewIntSetsBuilder(configuredDimensions).WithConfig(intSetsCfg)
	if defaults != nil && v.Sites.Matrix.IsZero() {
		b = b.WithDimensionsFromOtherIfNotSet(defaults)
	}
	b = b.WithAllIfNotSet()
	v.SitesMatrixCompiled = b.Build()
	return nil
}

type CascadeConfig struct {
	Cascades []PageMatcherParamsConfig
}

type PageMatcherParamsConfig struct {
	// Apply Params to all Pages matching Target.
	Params hmaps.Params
	// Fields holds all fields but Params.
	Fields hmaps.Params
	// Target is the PageMatcher that this config applies to.
	Target PageMatcher
}

func (p *PageMatcherParamsConfig) init() error {
	hmaps.PrepareParams(p.Params)
	hmaps.PrepareParams(p.Fields)

	return nil
}

func (p *PageMatcherParamsConfig) hasSitesMatrix() bool {
	if m, ok := p.Fields["sites"]; ok {
		mm := hmaps.ToStringMap(m)
		if sm, found := mm["matrix"]; found {
			mmm := hmaps.ToStringMap(sm)
			return len(mmm) > 0
		}
	}
	return false
}

type PageMatcherParamsConfigs struct {
	c []*config.ConfigNamespace[[]PageMatcherParamsConfig, CascadeConfig]
}

func (c *PageMatcherParamsConfigs) Append(other *PageMatcherParamsConfigs) *PageMatcherParamsConfigs {
	if c == nil || len(c.c) == 0 {
		return other
	}
	if other == nil || len(other.c) == 0 {
		return c
	}
	return &PageMatcherParamsConfigs{c: slices.Concat(c.c, other.c)}
}

func (c *PageMatcherParamsConfigs) Prepend(other *PageMatcherParamsConfigs) *PageMatcherParamsConfigs {
	if c == nil || len(c.c) == 0 {
		return other
	}
	if other == nil || len(other.c) == 0 {
		return c
	}
	return &PageMatcherParamsConfigs{c: slices.Concat(other.c, c.c)}
}

func (c *PageMatcherParamsConfigs) All() iter.Seq[PageMatcherParamsConfig] {
	if c == nil {
		return func(func(PageMatcherParamsConfig) bool) {}
	}
	return func(yield func(PageMatcherParamsConfig) bool) {
		if c == nil {
			return
		}
		for _, v := range c.c {
			for _, vv := range v.Config.Cascades {
				if !yield(vv) {
					return
				}
			}
		}
	}
}

func (c *PageMatcherParamsConfigs) Len() int {
	if c == nil {
		return 0
	}
	var n int
	for _, v := range c.c {
		n += len(v.Config.Cascades)
	}
	return n
}

func (c *PageMatcherParamsConfigs) SourceHash() uint64 {
	if c == nil {
		return 0
	}
	h := hashing.XxHasher()
	defer h.Close()

	for _, v := range c.c {
		h.WriteString(v.SourceHash)
	}
	return h.Sum64()
}

func (c *PageMatcherParamsConfigs) InitConfig(logger loggers.Logger, defaultsIn sitesmatrix.VectorStore, configuredDimensions *sitesmatrix.ConfiguredDimensions) error {
	return c.InitConfigWithBase("/", logger, defaultsIn, configuredDimensions)
}

// InitConfigWithBase is like InitConfig, but joins target paths not starting with "/" or "*" to base;
// see resolvePathPattern.
func (c *PageMatcherParamsConfigs) InitConfigWithBase(base string, logger loggers.Logger, defaultsIn sitesmatrix.VectorStore, configuredDimensions *sitesmatrix.ConfiguredDimensions) error {
	if c == nil {
		return nil
	}
	for _, cc := range c.c {
		for i := range cc.Config.Cascades {
			ccc := cc.Config.Cascades[i]
			checkCascadePattern(logger, ccc.Target)
			defaults := defaultsIn
			hasSitesMatrix := ccc.hasSitesMatrix()
			if hasSitesMatrix {
				defaults = nil
			}
			if err := ccc.Target.compile(base, defaults, configuredDimensions); err != nil {
				return fmt.Errorf("failed to compile cascade target %d: %w", i, err)
			}
			cc.Config.Cascades[i] = ccc
		}
	}
	return nil
}
