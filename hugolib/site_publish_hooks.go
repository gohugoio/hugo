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
	"bytes"
	"cmp"
	"context"
	"fmt"
	"io"
	"maps"
	"path"
	"path/filepath"
	"reflect"
	"slices"
	"strings"
	"time"

	"github.com/bep/logg"
	"github.com/gohugoio/hugo/common/herrors"
	"github.com/gohugoio/hugo/common/hmaps"
	"github.com/gohugoio/hugo/common/hugio"
	"github.com/gohugoio/hugo/common/loggers"
	"github.com/gohugoio/hugo/common/paths"
	"github.com/gohugoio/hugo/config"
	"github.com/gohugoio/hugo/helpers"
	"github.com/gohugoio/hugo/hugofs"
	"github.com/gohugoio/hugo/output"
	"github.com/gohugoio/hugo/resources"
	"github.com/gohugoio/hugo/resources/page"
	"github.com/gohugoio/hugo/resources/resource"
	"github.com/gohugoio/hugo/tpl/tplimpl"
	"github.com/spf13/afero"
)

const buildHookPublish = "publish"

// publishHook is a configured hook with the template, site and output format to execute it for.
type publishHook struct {
	name      string
	conf      config.PublishHook
	ti        *tplimpl.TemplInfo
	s         *Site
	formatIdx int // Index into HugoSites.renderFormats.
}

// publishHookContext is the context passed to the publish hook templates.
type publishHookContext struct {
	Site   page.Site
	Params hmaps.Params
}

// publishHookPaths maps the published filenames to the name of the hook that published them.
type publishHookPaths map[string]string

func (p publishHookPaths) add(filename, hook string) error {
	if other, found := p[filename]; found && other != hook {
		return fmt.Errorf("%q is already published by build hook %q", filename, other)
	}
	p[filename] = hook
	return nil
}

// executePublishHooks executes the publish build hooks in build.hooks.publish and publishes the resources they return.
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

	published := make(publishHookPaths)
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
		if err := hook.execute(published); err != nil {
			return herrors.ImproveRenderErr(err)
		}
	}

	return nil
}

// resolvePublishHooks resolves the template and site for each of the configured hooks,
// using the default site if it matches, else the first site that does.
// The hooks returned are grouped by site and output format.
func (h *HugoSites) resolvePublishHooks() ([]publishHook, error) {
	conf := h.Configs.Base.Build.Hooks.Publish
	if len(conf) == 0 {
		return nil, nil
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

	resolve := func(name string, conf config.PublishHook) (publishHook, error) {
		var format output.Format
		for _, sf := range sites {
			for i, f := range sf.s.renderFormats {
				if f.Name != conf.OutputFormat {
					continue
				}
				format = f
				if ti := sf.s.lookupPublishHook(name, f); ti != nil {
					return publishHook{name: name, conf: conf, ti: ti, s: sf.s, formatIdx: sf.offset + i}, nil
				}
			}
		}
		if format.Name == "" {
			return publishHook{}, fmt.Errorf("output format %q is not enabled for any site", conf.OutputFormat)
		}
		suffix := format.MediaType.FirstSuffix.Suffix
		if format.Name != suffix {
			suffix = format.Name + "." + suffix
		}
		return publishHook{}, fmt.Errorf("template layouts/_build/%s-%s.%s not found", buildHookPublish, name, suffix)
	}

	var hooks []publishHook
	for _, name := range slices.Sorted(maps.Keys(conf)) {
		hook, err := resolve(name, conf[name])
		if err == nil && hook.conf.PublishDir != "" {
			err = h.Configs.Base.Security.CheckAllowedPublishDir(hook.conf.PublishDir)
		}
		if err != nil {
			return nil, fmt.Errorf("build.hooks.%s.%s: %w", buildHookPublish, name, err)
		}
		hooks = append(hooks, hook)
	}

	slices.SortStableFunc(hooks, func(a, b publishHook) int {
		return cmp.Compare(a.formatIdx, b.formatIdx)
	})

	return hooks, nil
}

func (s *Site) lookupPublishHook(name string, f output.Format) *tplimpl.TemplInfo {
	return s.TemplateStore.LookupPagesLayout(tplimpl.TemplateQuery{
		Category: tplimpl.CategoryBuild,
		Desc: tplimpl.TemplateDescriptor{
			Variant1:     buildHookPublish,
			Variant2:     name,
			OutputFormat: f.Name,
			MediaType:    f.MediaType.Type,
			IsPlainText:  f.IsPlainText,
		},
		Sites: s.siteVector,
	})
}

func (p publishHook) execute(published publishHookPaths) error {
	store := p.s.TemplateStore
	ctx := store.PrepareTopLevelRenderCtx(context.Background(), nil)
	val, err := store.ExecuteWithReturn(ctx, p.ti, io.Discard, publishHookContext{Site: p.s.siteWrapped, Params: p.conf.Params})
	if err != nil {
		return err
	}
	if err := forEachPublishHookValue(val, func(v any) error { return p.publish(v, published) }); err != nil {
		return fmt.Errorf("build hook %q: %w", p.ti.PathInfo.Path(), err)
	}
	return nil
}

// publish publishes v, which must be a Resource, to the hook's publishDir if set, else to the publish directory.
func (p publishHook) publish(v any, published publishHookPaths) (err error) {
	r, ok := v.(publishHookResource)
	if !ok {
		return fmt.Errorf("must return a Resource that can be published, or a slice of these, got %T", v)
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

	name := strings.TrimLeft(resources.InternalResourceTargetPath(r), "/")
	if err := published.add(path.Join(p.conf.PublishDir, name), p.name); err != nil {
		return err
	}

	if p.conf.PublishDir == "" {
		return r.Publish()
	}
	return p.s.h.publishToDir(filepath.FromSlash(p.conf.PublishDir), filepath.FromSlash(name), r)
}

type publishHookResource interface {
	resource.Resource
	resource.Source
	hugio.ReadSeekCloserProvider
}

func forEachPublishHookValue(v any, handle func(v any) error) error {
	if v == nil {
		return nil
	}
	if _, ok := v.(resource.Resource); !ok {
		if vv := reflect.ValueOf(v); vv.Kind() == reflect.Slice {
			for i := range vv.Len() {
				if err := handle(vv.Index(i).Interface()); err != nil {
					return err
				}
			}
			return nil
		}
	}
	return handle(v)
}

// publishToDir writes r to name in dir, which is relative to the working directory.
func (h *HugoSites) publishToDir(dir, name string, r hugio.ReadSeekCloserProvider) error {
	if hugofs.IsOsFs(h.Fs.Source) && !hugofs.IsOsFs(h.Fs.PublishDir) {
		// Rendering to memory.
		return nil
	}

	if !filepath.IsLocal(name) || paths.HasVCSElement(name) {
		return fmt.Errorf("invalid target path %q", name)
	}
	filename := filepath.Join(dir, name)

	f, err := r.ReadSeekCloser()
	if err != nil {
		return err
	}
	defer f.Close()
	content, err := io.ReadAll(f)
	if err != nil {
		return err
	}

	fs := h.Fs.WorkingDirWritable
	if existing, err := afero.ReadFile(fs, filename); err == nil && bytes.Equal(existing, content) {
		// Avoid triggering any file watchers.
		return nil
	}

	return helpers.WriteToDisk(filename, bytes.NewReader(content), fs)
}
