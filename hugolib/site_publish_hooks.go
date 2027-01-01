// Copyright 2027 The Hugo Authors. All rights reserved.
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
	"context"
	"fmt"
	"io"
	"reflect"
	"slices"
	"time"

	"github.com/bep/logg"
	"github.com/gohugoio/hugo/common/herrors"
	"github.com/gohugoio/hugo/common/loggers"
	"github.com/gohugoio/hugo/output"
	"github.com/gohugoio/hugo/resources/resource"
	"github.com/gohugoio/hugo/tpl/tplimpl"
)

const buildHookPublish = "publish"

// publishHook is a hook template with the site and output format to execute it for.
type publishHook struct {
	ti        *tplimpl.TemplInfo
	s         *Site
	formatIdx int // Index into HugoSites.renderFormats.
}

// executePublishHooks executes the publish build hooks and publishes the resources they return.
// Each hook is executed once per build.
func (h *HugoSites) executePublishHooks(l logg.LevelLogger, config *BuildCfg) error {
	if config.SkipRender || config.PartialReRender {
		return nil
	}

	hooks, err := h.resolvePublishHooks()
	if err != nil || len(hooks) == 0 {
		return err
	}

	l = l.WithField("step", "publish hooks")
	defer loggers.TimeTrackf(l, time.Now(), logg.Fields{
		logg.Field{Name: "count", Value: len(hooks)},
	}, "")

	for i, hook := range hooks {
		// The hooks are grouped by site and output format.
		if i == 0 || hook.formatIdx != hooks[i-1].formatIdx {
			h.currentSite = hook.s
			for s := range h.allSites(nil) {
				if err := s.preparePagesForRender(s == hook.s, hook.formatIdx); err != nil {
					return err
				}
			}
		}
		if err := hook.execute(); err != nil {
			return herrors.ImproveRenderErr(err)
		}
	}

	return nil
}

// resolvePublishHooks resolves one hook per name and output format,
// using the default site if it matches, else the first site that does.
// It fails if there are hooks with a format not in use by any matching site.
func (h *HugoSites) resolvePublishHooks() ([]publishHook, error) {
	templates := h.GetTemplateStore().BuildHooks(buildHookPublish)
	if len(templates) == 0 {
		return nil, nil
	}

	type nameFormat struct {
		name   string
		format string
	}

	type siteFormats struct {
		s      *Site
		offset int // Index of the site's first format in h.renderFormats.
	}

	var sites []siteFormats
	var offset int
	for s := range h.allSites(nil) {
		sf := siteFormats{s, offset}
		if s.IsDefault() {
			sites = slices.Insert(sites, 0, sf)
		} else {
			sites = append(sites, sf)
		}
		offset += len(s.renderFormats)
	}

	var (
		hooks    []publishHook
		resolved = make(map[nameFormat]bool)
		// Note that the same file may be stored once per media type.
		selected  = make(map[string]bool)
		supported = make(map[string]bool)
	)

	for _, sf := range sites {
		s := sf.s
		for i, f := range s.renderFormats {
			for _, t := range templates {
				if s.lookupPublishHook(t.D.Variant2, f, func(ti *tplimpl.TemplInfo) bool { return ti == t }) == nil {
					continue
				}
				supported[t.PathInfo.Path()] = true

				key := nameFormat{t.D.Variant2, f.Name}
				if resolved[key] {
					continue
				}
				resolved[key] = true

				ti := s.lookupPublishHook(t.D.Variant2, f, nil)
				if pth := ti.PathInfo.Path(); !selected[pth] {
					selected[pth] = true
					hooks = append(hooks, publishHook{ti: ti, s: s, formatIdx: sf.offset + i})
				}
			}
		}
	}

	for _, t := range templates {
		if !supported[t.PathInfo.Path()] {
			return nil, fmt.Errorf("no site matching build hook %q has its output format enabled", t.PathInfo.Path())
		}
	}

	return hooks, nil
}

func (s *Site) lookupPublishHook(name string, f output.Format, consider func(*tplimpl.TemplInfo) bool) *tplimpl.TemplInfo {
	return s.TemplateStore.LookupPagesLayout(tplimpl.TemplateQuery{
		Category: tplimpl.CategoryBuild,
		Desc: tplimpl.TemplateDescriptor{
			Variant1:     buildHookPublish,
			Variant2:     name,
			OutputFormat: f.Name,
			MediaType:    f.MediaType.Type,
			IsPlainText:  f.IsPlainText,
		},
		Sites:    s.siteVector,
		Consider: consider,
	})
}

func (p publishHook) execute() error {
	store := p.s.TemplateStore
	ctx := store.PrepareTopLevelRenderCtx(context.Background(), nil)
	val, err := store.ExecuteWithReturn(ctx, p.ti, io.Discard, p.s.siteWrapped)
	if err != nil {
		return err
	}
	if err := publishHookResult(val); err != nil {
		return fmt.Errorf("build hook %q: %w", p.ti.PathInfo.Path(), err)
	}
	return nil
}

func publishHookResult(val any) error {
	if val == nil {
		return nil
	}

	if _, ok := val.(resource.Resource); !ok {
		if v := reflect.ValueOf(val); v.Kind() == reflect.Slice {
			for i := range v.Len() {
				if err := publishHookResource(v.Index(i).Interface()); err != nil {
					return err
				}
			}
			return nil
		}
	}

	return publishHookResource(val)
}

func publishHookResource(v any) (err error) {
	r, ok := v.(resource.Source)
	if !ok {
		return fmt.Errorf("must return a Resource or a slice of Resources that can be published, got %T", v)
	}

	// Transformation errors are raised as panics, normally recovered by the template execution.
	defer func() {
		if rec := recover(); rec != nil {
			rerr, ok := rec.(error)
			if !ok {
				panic(rec)
			}
			err = rerr
		}
	}()

	return r.Publish()
}
