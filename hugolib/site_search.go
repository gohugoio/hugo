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

package hugolib

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"html"
	"html/template"
	"path"
	"path/filepath"
	"strings"
	"sync"
	"sync/atomic"
	"time"

	"github.com/bep/logg"
	"github.com/gohugoio/go-radix"
	"github.com/gohugoio/hugo/common/hsync"
	"github.com/gohugoio/hugo/common/hugio"
	"github.com/gohugoio/hugo/common/loggers"
	"github.com/gohugoio/hugo/common/paths"
	"github.com/gohugoio/hugo/common/types"
	"github.com/gohugoio/hugo/config"
	"github.com/gohugoio/hugo/helpers"
	"github.com/gohugoio/hugo/hugolib/doctree"
	"github.com/gohugoio/hugo/identity"
	"github.com/gohugoio/hugo/media"
	"github.com/gohugoio/hugo/resources"
	"github.com/gohugoio/hugo/resources/page"
	"github.com/gohugoio/hugo/resources/resource"
	"github.com/gohugoio/hugo/search"
	"github.com/gohugoio/hugo/tpl"
	"github.com/spf13/cast"
	"golang.org/x/sync/errgroup"
)

type pageSearchOptions struct {
	once hsync.OnceMore
	s    *Site

	mu       sync.Mutex
	meta     json.RawMessage
	prevMeta json.RawMessage
}

func (o *pageSearchOptions) get() page.SearchOptions {
	var res page.SearchOptions
	o.once.Do(func() {
		o.mu.Lock()
		o.prevMeta = o.meta
		o.meta = nil
		o.mu.Unlock()
		res = o
	})
	return res
}

func (o *pageSearchOptions) reset() {
	o.once.Reset()
}

func (o *pageSearchOptions) SetMeta(ctx context.Context, m map[string]any) (string, error) {
	if tpl.Context.IsInDeferred.Get(ctx) {
		return "", fmt.Errorf("SearchOptions.SetMeta cannot be used inside templates.Defer")
	}
	var raw json.RawMessage
	if len(m) > 0 {
		b, err := json.Marshal(m)
		if err != nil {
			return "", fmt.Errorf("SearchOptions.SetMeta: %w", err)
		}
		raw = b
	}
	o.mu.Lock()
	changed := !bytes.Equal(o.prevMeta, raw)
	o.meta = raw
	o.mu.Unlock()
	if changed && o.s.h.BuildState.IsRebuild() && o.s.Conf.FastRenderMode() {
		o.s.searchState.dirty.Store(true)
	}
	return "", nil
}

func (o *pageSearchOptions) getMeta() json.RawMessage {
	if o == nil {
		return nil
	}
	o.mu.Lock()
	defer o.mu.Unlock()
	return o.meta
}

func (o *pageSearchOptions) clearMeta() {
	if o == nil {
		return
	}
	o.mu.Lock()
	o.meta = nil
	o.mu.Unlock()
}

func (po *pageOutput) resolveSearchMeta() json.RawMessage {
	if po == nil || po.searchOpts == nil {
		return nil
	}
	if po.renderState > 0 && !po.searchOpts.once.Done() {
		po.searchOpts.clearMeta()
		return nil
	}
	return po.searchOpts.getMeta()
}

func (p *pageState) SearchOptions(ctx context.Context) (page.SearchOptions, error) {
	if tpl.Context.IsInDeferred.Get(ctx) {
		return nil, fmt.Errorf("Page.SearchOptions cannot be used inside templates.Defer")
	}
	if p.pageOutput == nil || p.pageOutput.searchOpts == nil {
		return nil, nil
	}
	cfg := p.s.conf.Search
	if p.m.isStandalone() || p.m.noLink() || !cfg.MatchesPage(p.Kind(), p.Path(), p.s.Conf.Environment(), p.s.siteVector) {
		return nil, nil
	}
	return p.pageOutput.searchOpts.get(), nil
}

type siteSearchState struct {
	mu               sync.Mutex
	store            *search.Store
	clientOnce       sync.Once
	clientRes        resource.Resource
	clientErr        error
	initialized      bool
	dirty            atomic.Bool
	lastIndexedCount int // Number of pages indexed in the most recent indexSearch call (used in tests).
}

// HasDirtySearchIndex reports whether requestURI targets a search index whose
// site has unindexed changes pending from a fast-render rebuild.
func (h *HugoSites) HasDirtySearchIndex(requestURI string) bool {
	for s := range h.allSites(nil) {
		if s.conf.Search.Enable && s.searchState.dirty.Load() && strings.HasPrefix(requestURI, s.searchBaseURL()) {
			return true
		}
	}
	return false
}

// searchDimensionPrefixes computes the publish file path prefix and URL link
// prefix for this site's (role, version, language) dimensions, matching
// createTargetPathDescriptor in page__paths.go.
func (s *Site) searchDimensionPrefixes() (filePrefix, linkPrefix string) {
	add := func(fp, lp string) {
		if fp != "" {
			if filePrefix != "" {
				filePrefix += "/" + fp
			} else {
				filePrefix = fp
			}
		}
		if lp != "" {
			if linkPrefix != "" {
				linkPrefix += "/" + lp
			} else {
				linkPrefix = lp
			}
		}
	}

	if s.h.Conf.IsMultihost() {
		add(s.getLanguageTargetPathLang(true), "")
	}
	rolePrefix := s.getPrefixRole()
	add(rolePrefix, rolePrefix)
	versionPrefix := s.getPrefixVersion()
	add(versionPrefix, versionPrefix)
	if s.h.Conf.IsMultihost() {
		add("", s.getLanguagePermalinkLang(false))
	} else {
		add(s.getLanguageTargetPathLang(false), s.getLanguagePermalinkLang(false))
	}
	return filePrefix, linkPrefix
}

func (s *Site) searchBaseURL() string {
	_, linkPrefix := s.searchDimensionPrefixes()
	rel := paths.AddLeadingAndTrailingSlash(path.Join(linkPrefix, s.conf.Search.Path))
	return s.PathSpec.PrependBasePath(rel, false)
}

func (s *Site) searchPublishDir() string {
	filePrefix, _ := s.searchDimensionPrefixes()
	return path.Join(filePrefix, s.conf.Search.Path)
}

// SearchClient returns the embedded JavaScript search client Resource for this site,
// or nil if search is disabled.
func (s *Site) SearchClient() (resource.Resource, error) {
	if !s.conf.Search.Enable {
		return nil, nil
	}

	st := s.searchState
	st.clientOnce.Do(func() {
		jsSrc, err := search.BuildClientJS(s.Lang(), s.searchBaseURL())
		if err != nil {
			st.clientErr = err
			return
		}
		filePrefix, linkPrefix := s.searchDimensionPrefixes()
		var targetBasePaths []string
		baseTarget := filePrefix
		if s.h.Conf.IsMultihost() {
			targetBasePaths = []string{paths.ToSlashPreserveLeading(s.Lang())}
			baseTarget = linkPrefix
		}
		st.clientRes, st.clientErr = s.ResourceSpec.NewResource(
			resources.ResourceSourceDescriptor{
				LazyPublish:          true,
				GroupIdentity:        identity.Anonymous,
				MediaType:            media.Builtin.JavascriptType,
				TargetBasePaths:      targetBasePaths,
				BasePathTargetPath:   baseTarget,
				BasePathRelPermalink: linkPrefix,
				TargetPath:           path.Join(s.conf.Search.Path, "client.js"),
				OpenReadSeekCloser: func() (hugio.ReadSeekCloser, error) {
					return hugio.NewReadSeekerNoOpCloserFromString(jsSrc), nil
				},
			},
		)
	})
	return st.clientRes, st.clientErr
}

// indexSearch extracts records from pages of s (while shifted to the target output
// format and warm in dynacache) and publishes the search index files under s's
// dimension path.
func (s *Site) indexSearch(infol logg.LevelLogger) error {
	start := time.Now()
	cfg := s.conf.Search
	st := s.searchState

	st.mu.Lock()
	if st.store == nil {
		st.store = search.NewStore(cfg, s.Lang())
	}
	store := st.store
	incremental := st.initialized && s.h.BuildState.IsRebuild()
	st.mu.Unlock()

	env := s.Conf.Environment()
	activeKeys := make(map[string]struct{})
	var pagesToIndex []*pageState

	defer func() {
		loggers.TimeTrackf(infol, start, logg.Fields{
			logg.Field{Name: "count", Value: len(pagesToIndex)},
		}, "")
	}()

	w := &doctree.NodeShiftTreeWalker[contentNode]{
		Tree: s.pageMap.treePages,
		Handle: func(key string, n contentNode) (radix.WalkFlag, error) {
			p, ok := n.(*pageState)
			if !ok {
				return radix.WalkContinue, nil
			}
			if p.m.isStandalone() || p.m.noLink() || p.pageOutput == nil {
				return radix.WalkContinue, nil
			}
			if !strings.EqualFold(p.outputFormat().Name, cfg.OutputFormat) {
				return radix.WalkContinue, nil
			}
			if !cfg.MatchesPage(p.Kind(), p.Path(), env, s.siteVector) {
				return radix.WalkContinue, nil
			}
			activeKeys[p.Path()] = struct{}{}
			meta := p.pageOutput.resolveSearchMeta()
			if !incremental || !p.pageOutput.searchIndexed || store.NeedsUpdate(p.Path(), p.RelPermalink(), buildPageCrumbs(p), meta) {
				pagesToIndex = append(pagesToIndex, p)
			}
			return radix.WalkContinue, nil
		},
	}

	if err := w.Walk(context.Background()); err != nil {
		return err
	}

	var removed []string
	if incremental {
		for _, k := range store.Keys() {
			if _, ok := activeKeys[k]; !ok {
				removed = append(removed, k)
			}
		}
		if len(pagesToIndex) == 0 && len(removed) == 0 {
			st.mu.Lock()
			st.lastIndexedCount = 0
			st.mu.Unlock()
			return nil
		}
	}

	// Fan out extraction + tokenization across worker goroutines.
	indexed := make([]*search.IndexedPage, len(pagesToIndex))
	if len(pagesToIndex) > 0 {
		numWorkers := min(config.GetNumWorkerMultiplier(), len(pagesToIndex))
		analyzer := store.Analyzer()
		schema := store.Schema()
		jobs := make(chan int, numWorkers*2)
		var g errgroup.Group

		for range numWorkers {
			g.Go(func() error {
				bg := context.Background()
				for idx := range jobs {
					p := pagesToIndex[idx]
					in, err := extractSearchPageInput(bg, p, cfg)
					if err != nil {
						return p.errorf(err, "failed to extract search content")
					}
					indexed[idx] = search.IndexPage(cfg, analyzer, schema, in)
				}
				return nil
			})
		}

		for i := range pagesToIndex {
			jobs <- i
		}
		close(jobs)

		if err := g.Wait(); err != nil {
			return err
		}

		for _, p := range pagesToIndex {
			p.pageOutput.searchIndexed = true
		}
	}

	st.mu.Lock()
	st.lastIndexedCount = len(pagesToIndex)
	st.mu.Unlock()

	if incremental {
		store.UpsertPages(indexed, removed)
	} else {
		store.ReplaceAll(indexed)
		st.mu.Lock()
		st.initialized = true
		st.mu.Unlock()
	}

	hashFiles := !s.Hugo().IsDevelopment()
	publishDir := s.searchPublishDir()
	publishFs := s.BaseFs.PublishFs

	out, err := store.BuildOutput(hashFiles)
	if err != nil {
		return fmt.Errorf("failed to build search index for %s: %w", s.Lang(), err)
	}
	toWrite, toRemove := store.DiffFiles(out)

	if len(toWrite) > 0 {
		var wg errgroup.Group
		wg.SetLimit(config.GetNumWorkerMultiplier())
		for _, f := range toWrite {
			wg.Go(func() error {
				target := filepath.FromSlash(path.Join(publishDir, f.Name))
				w, err := helpers.OpenFileForWriting(publishFs, target)
				if err != nil {
					return fmt.Errorf("failed to open search file %q: %w", target, err)
				}
				_, werr := w.Write(f.Data)
				cerr := w.Close()
				if werr != nil {
					return werr
				}
				return cerr
			})
		}
		if err := wg.Wait(); err != nil {
			return err
		}
	}

	for _, name := range toRemove {
		target := filepath.FromSlash(path.Join(publishDir, name))
		_ = publishFs.Remove(target)
	}

	return nil
}

func extractSearchPageInput(ctx context.Context, p *pageState, cfg search.Config) (search.PageInput, error) {
	in := search.PageInput{
		Key:         p.Path(),
		URL:         p.RelPermalink(),
		Title:       p.Title(),
		LinkTitle:   p.LinkTitle(),
		Description: p.Description(),
		Keywords:    p.Keywords(),
		Crumbs:      buildPageCrumbs(p),
		Meta:        p.pageOutput.searchOpts.getMeta(),
	}

	if cfg.Fields["summary"] > 0 || in.Description == "" {
		if sum := p.Summary(ctx); sum != "" {
			in.Summary = html.UnescapeString(tpl.StripHTML(string(sum)))
		}
	}

	if cfg.HasContentField() || cfg.Fragments {
		c, err := p.Content(ctx)
		if err != nil {
			return in, err
		}
		switch v := c.(type) {
		case template.HTML:
			in.ContentHTML = string(v)
		case string:
			in.ContentHTML = v
		}
	}

	params := p.Params()
	for fieldName, w := range cfg.Fields {
		if w <= 0 {
			continue
		}
		switch fieldName {
		case "title", "linktitle", "summary", "description", "keywords", "content", "headings":
			continue
		}
		if val, ok := params[fieldName]; ok && val != nil {
			if in.ExtraFields == nil {
				in.ExtraFields = make(map[string]string)
			}
			if sl := types.ToStringSlicePreserveString(val); len(sl) > 0 {
				in.ExtraFields[fieldName] = strings.Join(sl, " ")
			} else if s := cast.ToString(val); s != "" {
				in.ExtraFields[fieldName] = s
			}
		}
	}

	if len(cfg.Facets) > 0 {
		for _, facet := range cfg.Facets {
			if val, ok := params[facet]; ok && val != nil {
				sl := types.ToStringSlicePreserveString(val)
				if len(sl) > 0 {
					if in.Facets == nil {
						in.Facets = make(map[string][]string)
					}
					in.Facets[facet] = sl
				}
			}
		}
	}

	return in, nil
}

func buildPageCrumbs(p *pageState) []string {
	anc := p.Ancestors()
	crumbs := make([]string, 0, len(anc)+1)
	for i := len(anc) - 1; i >= 0; i-- {
		a := anc[i]
		if a.IsHome() {
			continue
		}
		if lt := a.LinkTitle(); lt != "" {
			crumbs = append(crumbs, lt)
		}
	}
	if lt := p.LinkTitle(); lt != "" {
		crumbs = append(crumbs, lt)
	}
	return crumbs
}
