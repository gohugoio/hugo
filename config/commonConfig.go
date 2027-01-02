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

package config

import (
	"cmp"
	"fmt"
	"maps"
	"net/http"
	"path/filepath"
	"regexp"
	"sort"
	"strings"

	"github.com/bep/logg"
	"github.com/gobwas/glob"
	"github.com/gohugoio/hugo/common/hmaps"
	"github.com/gohugoio/hugo/common/hstrings"
	"github.com/gohugoio/hugo/common/loggers"
	"github.com/gohugoio/hugo/common/paths"
	"github.com/gohugoio/hugo/common/predicate"
	"github.com/gohugoio/hugo/common/types"
	"github.com/gohugoio/hugo/hugofs/hglob"

	"github.com/gohugoio/hugo/common/herrors"
	"github.com/gohugoio/hugo/internal/mapstruct"
	"github.com/spf13/cast"
)

type BaseConfig struct {
	WorkingDir string
	CacheDir   string
	ThemesDir  string
	PublishDir string
}

type CommonDirs struct {
	// The directory where Hugo will look for themes.
	ThemesDir string

	// Where to put the generated files.
	PublishDir string

	// The directory to put the generated resources files. This directory should in most situations be considered temporary
	// and not be committed to version control. But there may be cached content in here that you want to keep,
	// e.g. resources/_gen/images for performance reasons or CSS built from SASS when your CI server doesn't have the full setup.
	ResourceDir string

	// The project root directory.
	WorkingDir string

	// The root directory for all cache files.
	CacheDir string

	// The content source directory.
	// Deprecated: Use module mounts.
	ContentDir string
	// Deprecated: Use module mounts.
	// The data source directory.
	DataDir string
	// Deprecated: Use module mounts.
	// The layout source directory.
	LayoutDir string
	// Deprecated: Use module mounts.
	// The i18n source directory.
	I18nDir string
	// Deprecated: Use module mounts.
	// The archetypes source directory.
	ArcheTypeDir string
	// Deprecated: Use module mounts.
	// The assets source directory.
	AssetDir string
}

type LoadConfigResult struct {
	Cfg         Provider
	ConfigFiles []string
	BaseConfig  BaseConfig
}

var defaultBuild = BuildConfig{
	UseResourceCacheWhen: "fallback",
	BuildStats:           BuildStats{},
	CleanDestinationDir: CleanDestinationDir{
		KeepFiles: []string{"{**/,}.{git,gitignore,gitattributes}"},
		KeepDirs:  []string{"{**/,}.*"},
	},

	CacheBusters: []CacheBuster{
		{
			Source: `(postcss|tailwind)\.config\.(js|mjs|cjs)`,
			Target: cssTargetCachebusterRe,
		},
	},
}

// BuildConfig holds some build related configuration.
type BuildConfig struct {
	// When to use the resource file cache.
	// One of never, fallback, always. Default is fallback
	UseResourceCacheWhen string

	// When enabled, will collect and write a hugo_stats.json with some build
	// related aggregated data (e.g. CSS class names).
	// Note that this was a bool <= v0.115.0.
	BuildStats BuildStats

	// Can be used to toggle off writing of the IntelliSense /assets/jsconfig.js
	// file.
	NoJSConfigInAssets bool

	// Can used to control how the resource cache gets evicted on rebuilds.
	CacheBusters []CacheBuster

	// Removes files from the publish directory that are not found in the static source.
	CleanDestinationDir CleanDestinationDir

	// Build hooks to execute.
	Hooks BuildHooks
}

// BuildHooks configures the build hooks that need to be enabled.
type BuildHooks struct {
	// Publish hooks by name. The hook "foo" executes the template layouts/_build/publish-foo.html.
	Publish map[string]PublishHook
}

// PublishHook configures a publish build hook.
type PublishHook struct {
	// The name of the output format to execute the template in. Default is html.
	OutputFormat string

	// The directory to publish to, relative to the working directory.
	// Must be allowed by security.allowPublishDir.
	// Default is the site's publish directory.
	PublishDir string

	// Params passed to the template.
	Params hmaps.Params
}

func (p *PublishHook) init() error {
	p.OutputFormat = cmp.Or(strings.ToLower(p.OutputFormat), "html")
	p.Params = hmaps.CleanConfigStringMap(p.Params)
	if p.Params == nil {
		p.Params = hmaps.Params{}
	}
	if p.PublishDir == "" {
		return nil
	}
	dir := filepath.Clean(filepath.FromSlash(p.PublishDir))
	if dir == "." || !filepath.IsLocal(dir) || paths.HasVCSElement(dir) {
		return fmt.Errorf("invalid publishDir %q: must be a subdirectory of the project", p.PublishDir)
	}
	p.PublishDir = filepath.ToSlash(dir)
	return nil
}

func decodeBuildHooks(v any) (BuildHooks, error) {
	var hooks BuildHooks
	m, err := hmaps.ToStringMapE(v)
	if err != nil {
		return hooks, err
	}
	m = maps.Clone(hmaps.CleanConfigStringMap(m))
	if v, found := m["publish"]; found {
		publish, err := hmaps.ToStringMapE(v)
		if err != nil {
			return hooks, fmt.Errorf("publish: %w", err)
		}
		publish = maps.Clone(hmaps.CleanConfigStringMap(publish))
		for name, v := range publish {
			if v == nil {
				// Enabled without any settings in e.g. YAML.
				publish[name] = map[string]any{}
				continue
			}
			hook, err := hmaps.ToStringMapE(v)
			if err != nil {
				return hooks, fmt.Errorf("publish.%s: %w", name, err)
			}
			publish[name] = hmaps.CleanConfigStringMap(hook)
		}
		m["publish"] = publish
	}

	info, err := mapstruct.DecodeInto(m, &hooks)
	if err != nil {
		return hooks, err
	}
	// Be strict. E.g. a misspelled publishDir would make the files public.
	if len(info.Unknown) > 0 {
		return hooks, fmt.Errorf("unknown keys: %s", strings.Join(info.Unknown, ", "))
	}
	for name, hook := range hooks.Publish {
		if err := hook.init(); err != nil {
			return hooks, fmt.Errorf("publish.%s: %w", name, err)
		}
		hooks.Publish[name] = hook
	}
	return hooks, nil
}

// CleanDestinationDir configures the removal of stale files from the publish directory.
type CleanDestinationDir struct {
	// Whether to remove stale files. Can also be enabled with the --cleanDestinationDir flag.
	Enable bool

	// Glob patterns of files to keep, matched against the slash separated path relative to the publish directory, e.g. "dir/.gitignore".
	// A pattern prefixed with "! " is a negation.
	KeepFiles []string

	// Glob patterns of directories to keep with all of their content.
	KeepDirs []string

	keepFiles predicate.P[string]
	keepDirs  predicate.P[string]
}

// Keep reports whether path, relative to the publish directory, should be kept.
func (c CleanDestinationDir) Keep(path string, isDir bool) bool {
	if isDir {
		return c.keepDirs(path)
	}
	return c.keepFiles(path)
}

func (c *CleanDestinationDir) compile() error {
	var err error
	if c.keepFiles, err = predicate.NewStringPredicateFromGlobs(c.KeepFiles, hglob.GetGlob); err != nil {
		return err
	}
	c.keepDirs, err = predicate.NewStringPredicateFromGlobs(c.KeepDirs, hglob.GetGlob)
	return err
}

// BuildStats configures if and what to write to the hugo_stats.json file.
type BuildStats struct {
	Enable         bool
	DisableTags    bool
	DisableClasses bool
	DisableIDs     bool
}

func (w BuildStats) Enabled() bool {
	if !w.Enable {
		return false
	}
	return !w.DisableTags || !w.DisableClasses || !w.DisableIDs
}

func (b BuildConfig) UseResourceCache(err error) bool {
	if b.UseResourceCacheWhen == "never" {
		return false
	}

	if b.UseResourceCacheWhen == "fallback" {
		return herrors.IsExecNotFoundError(err)
	}

	return true
}

// MatchCacheBuster returns the cache buster for the given path p, nil if none.
func (s BuildConfig) MatchCacheBuster(logger loggers.Logger, p string) (func(string) bool, error) {
	var matchers []func(string) bool
	for _, cb := range s.CacheBusters {
		if matcher := cb.compiledSource(p); matcher != nil {
			matchers = append(matchers, matcher)
		}
	}
	if len(matchers) > 0 {
		return func(cacheKey string) bool {
			for _, m := range matchers {
				if m(cacheKey) {
					return true
				}
			}
			return false
		}, nil
	}
	return nil, nil
}

func (b *BuildConfig) CompileConfig(logger loggers.Logger) error {
	for i, cb := range b.CacheBusters {
		if err := cb.CompileConfig(logger); err != nil {
			return fmt.Errorf("failed to compile cache buster %q: %w", cb.Source, err)
		}
		b.CacheBusters[i] = cb
	}
	if err := b.CleanDestinationDir.compile(); err != nil {
		return fmt.Errorf("failed to compile build.cleanDestinationDir: %w", err)
	}
	return nil
}

func DecodeBuildConfig(cfg Provider) (BuildConfig, error) {
	m := cfg.GetStringMap("build")

	b := mapstruct.Clone(defaultBuild)
	if m == nil {
		return b, nil
	}

	// writeStats was a bool <= v0.115.0.
	if writeStats, ok := m["writestats"]; ok {
		if bb, ok := writeStats.(bool); ok {
			m["buildstats"] = BuildStats{Enable: bb}
		}
	}

	if v, ok := m["hooks"]; ok {
		hooks, err := decodeBuildHooks(v)
		if err != nil {
			return b, fmt.Errorf("failed to decode build.hooks: %w", err)
		}
		m = maps.Clone(m)
		delete(m, "hooks")
		b.Hooks = hooks
	}

	_, err := mapstruct.DecodeInto(m, &b)
	if err != nil {
		return b, nil
	}

	b.UseResourceCacheWhen = strings.ToLower(b.UseResourceCacheWhen)
	when := b.UseResourceCacheWhen
	if when != "never" && when != "always" && when != "fallback" {
		b.UseResourceCacheWhen = "fallback"
	}

	return b, nil
}

// SitemapConfig configures the sitemap to be generated.
type SitemapConfig struct {
	// The page change frequency.
	ChangeFreq string
	// The priority of the page.
	Priority float64
	// The sitemap filename.
	Filename string
	// Whether to disable page inclusion.
	Disable bool
}

func DecodeSitemap(prototype SitemapConfig, input map[string]any) (SitemapConfig, error) {
	_, err := mapstruct.DecodeInto(input, &prototype)
	return prototype, err
}

// Config for the dev server.
type Server struct {
	Headers   []Headers
	Redirects []Redirect

	compiledHeaders   []hstrings.Matcher
	compiledRedirects []redirect
}

type redirect struct {
	from    hstrings.Matcher
	fromRe  *regexp.Regexp
	headers map[string]hstrings.Matcher
}

func (r redirect) matchHeader(header http.Header) bool {
	for k, v := range r.headers {
		if !v.Match(header.Get(k)) {
			return false
		}
	}
	return true
}

func (s *Server) CompileConfig(logger loggers.Logger) error {
	if s.compiledHeaders != nil {
		return nil
	}
	for _, h := range s.Headers {
		g, err := glob.Compile(h.For)
		if err != nil {
			return fmt.Errorf("failed to compile Headers glob %q: %w", h.For, err)
		}
		s.compiledHeaders = append(s.compiledHeaders, g)
	}
	for _, r := range s.Redirects {
		if r.From == "" && r.FromRe == "" {
			return fmt.Errorf("redirects must have either From or FromRe set")
		}
		rd := redirect{
			headers: make(map[string]hstrings.Matcher),
		}
		if r.From != "" {
			g, err := glob.Compile(r.From)
			if err != nil {
				return fmt.Errorf("failed to compile Redirect glob %q: %w", r.From, err)
			}
			rd.from = g
		}
		if r.FromRe != "" {
			re, err := regexp.Compile(r.FromRe)
			if err != nil {
				return fmt.Errorf("failed to compile Redirect regexp %q: %w", r.FromRe, err)
			}
			rd.fromRe = re
		}
		for k, v := range r.FromHeaders {
			g, err := glob.Compile(v)
			if err != nil {
				return fmt.Errorf("failed to compile Redirect header glob %q: %w", v, err)
			}
			rd.headers[k] = g
		}
		s.compiledRedirects = append(s.compiledRedirects, rd)
	}

	return nil
}

func (s *Server) MatchHeaders(pattern string) []types.KeyValueStr {
	if s.compiledHeaders == nil {
		return nil
	}

	var matches []types.KeyValueStr

	for i, g := range s.compiledHeaders {
		if g.Match(pattern) {
			h := s.Headers[i]
			for k, v := range h.Values {
				matches = append(matches, types.KeyValueStr{Key: k, Value: cast.ToString(v)})
			}
		}
	}

	sort.Slice(matches, func(i, j int) bool {
		return matches[i].Key < matches[j].Key
	})

	return matches
}

func (s *Server) MatchRedirect(pattern string, header http.Header) Redirect {
	if s.compiledRedirects == nil {
		return Redirect{}
	}

	pattern = strings.TrimSuffix(pattern, "index.html")

	for i, r := range s.compiledRedirects {
		redir := s.Redirects[i]

		var found bool

		if r.from != nil {
			if r.from.Match(pattern) {
				found = header == nil || r.matchHeader(header)
				// We need to do regexp group replacements if needed.
			}
		}

		if r.fromRe != nil {
			m := r.fromRe.FindStringSubmatch(pattern)
			if m != nil {
				if !found {
					found = header == nil || r.matchHeader(header)
				}

				if found {
					redir.To = replaceGroupRefs(redir.To, m[1:])
				}
			}
		}

		if found {
			return redir
		}
	}

	return Redirect{}
}

type Headers struct {
	For    string
	Values map[string]any
}

type Redirect struct {
	// From is the Glob pattern to match.
	// One of From or FromRe must be set.
	From string

	// FromRe is the regexp to match.
	// This regexp can contain group matches (e.g. $1) that can be used in the To field.
	// One of From or FromRe must be set.
	FromRe string

	// To is the target URL.
	To string

	// Headers to match for the redirect.
	// This maps the HTTP header name to a Glob pattern with values to match.
	// If the map is empty, the redirect will always be triggered.
	FromHeaders map[string]string

	// HTTP status code to use for the redirect.
	// A status code of 200 will trigger a URL rewrite.
	Status int

	// Forcode redirect, even if original request path exists.
	Force bool
}

// CacheBuster configures cache busting for assets.
type CacheBuster struct {
	// Trigger for files matching this regexp.
	Source string

	// Cache bust targets matching this regexp.
	// This regexp can contain group matches (e.g. $1) from the source regexp.
	Target string

	compiledSource func(string) func(string) bool
}

func (c *CacheBuster) CompileConfig(logger loggers.Logger) error {
	if c.compiledSource != nil {
		return nil
	}

	source := c.Source
	sourceRe, err := regexp.Compile(source)
	if err != nil {
		return fmt.Errorf("failed to compile cache buster source %q: %w", c.Source, err)
	}
	target := c.Target
	var compileErr error
	debugl := logger.Logger().WithLevel(logg.LevelDebug).WithField(loggers.FieldNameCmd, "cachebuster")

	c.compiledSource = func(s string) func(string) bool {
		m := sourceRe.FindStringSubmatch(s)
		matchString := "no match"
		match := m != nil
		if match {
			matchString = "match!"
		}
		debugl.Logf("Matching %q with source %q: %s", s, source, matchString)
		if !match {
			return nil
		}
		currentTarget := replaceGroupRefs(target, m[1:])
		targetRe, err := regexp.Compile(currentTarget)
		if err != nil {
			compileErr = fmt.Errorf("failed to compile cache buster target %q: %w", currentTarget, err)
			return nil
		}
		return func(ss string) bool {
			match := targetRe.MatchString(ss)
			matchString := "no match"
			if match {
				matchString = "match!"
			}
			logger.Debugf("Matching %q with target %q: %s", ss, currentTarget, matchString)

			return match
		}
	}
	return compileErr
}

// replaceGroupRefs replaces $1, $2 etc. in s with the corresponding groups.
// Iterate in reverse so e.g. $10 isn't treated as $1 followed by 0.
func replaceGroupRefs(s string, groups []string) string {
	for i := len(groups) - 1; i >= 0; i-- {
		s = strings.ReplaceAll(s, fmt.Sprintf("$%d", i+1), groups[i])
	}
	return s
}

func (r Redirect) IsZero() bool {
	return r.From == "" && r.FromRe == ""
}

const (
	// Keep this a little coarse grained, some false positives are OK.
	cssTargetCachebusterRe = `(css|styles|scss|sass)`
)

func DecodeServer(cfg Provider) (Server, error) {
	s := &Server{}

	_, _ = mapstruct.DecodeInto(cfg.GetStringMap("server"), s)

	for i, redir := range s.Redirects {
		redir.To = strings.TrimSuffix(redir.To, "index.html")
		s.Redirects[i] = redir
	}

	if len(s.Redirects) == 0 {
		// Set up a default redirect for 404s.
		s.Redirects = []Redirect{
			{
				From:   "/**",
				To:     "/404.html",
				Status: 404,
			},
		}
	}

	return *s, nil
}

// Pagination configures the pagination behavior.
type Pagination struct {
	//  Default number of elements per pager in pagination.
	PagerSize int

	// The path element used during pagination.
	Path string

	// Whether to disable generation of alias for the first pagination page.
	DisableAliases bool
}

// PageConfig configures the behavior of pages.
type PageConfig struct {
	// Sort order for Page.Next and Page.Prev. Default "desc" (the default page sort order in Hugo).
	NextPrevSortOrder string

	// Sort order for Page.NextInSection and Page.PrevInSection. Default "desc".
	NextPrevInSectionSortOrder string
}

func (c *PageConfig) CompileConfig(loggers.Logger) error {
	c.NextPrevInSectionSortOrder = strings.ToLower(c.NextPrevInSectionSortOrder)
	c.NextPrevSortOrder = strings.ToLower(c.NextPrevSortOrder)
	return nil
}
