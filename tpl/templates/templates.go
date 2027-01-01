// Copyright 2018 The Hugo Authors. All rights reserved.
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

// Package templates provides template functions for working with templates.
package templates

import (
	"context"
	"fmt"
	htmltemplate "html/template"
	"strconv"
	"sync/atomic"

	"github.com/gohugoio/hugo/tpl/tplimpl"

	"github.com/gohugoio/hugo/common/hashing"
	"github.com/gohugoio/hugo/deps"
	"github.com/gohugoio/hugo/identity"
	"github.com/gohugoio/hugo/internal/mapstruct"
	"github.com/gohugoio/hugo/tpl"
	"github.com/gohugoio/hugo/tpl/partials"
)

// New returns a new instance of the templates-namespaced template functions.
func New(deps *deps.Deps) *Namespace {
	ns := &Namespace{
		deps: deps,
	}

	return ns
}

// Namespace provides template functions for the "templates" namespace.
type Namespace struct {
	deps       *deps.Deps
	partialsNs *partials.Namespace
}

// Exists returns whether the template with the given name exists.
// Note that this is the Unix-styled relative path including filename suffix,
// e.g. partials/header.html
func (ns *Namespace) Exists(name string) bool {
	return ns.deps.GetTemplateStore().HasTemplate(name)
}

// Defer defers the execution of a template block.
func (ns *Namespace) Defer(ctx context.Context, args ...any) (bool, error) {
	// Prevent defer from being used in content adapters,
	// that just doesn't work.
	ns.deps.Site.CheckReady()

	// Reject use inside a partialCached body: the cached output retains the
	// deferred placeholder across rebuilds while the executions map is reset,
	// which used to cause a panic in executeDeferredTemplates. See issue #13492.
	if tpl.Context.IsInPartialCached.Get(ctx) {
		return false, fmt.Errorf("templates.Defer cannot be used inside a partialCached partial; use partial instead, or move templates.Defer to the calling template")
	}

	if len(args) != 0 {
		return false, fmt.Errorf("Defer does not take any arguments")
	}
	return true, nil
}

var defferedIDCounter atomic.Uint64

type DeferOpts struct {
	// Optional cache key. If set, the deferred block will be executed
	// once per unique key.
	Key string

	// Optional data context to use when executing the deferred block.
	Data any
}

// Inner executes the inner content of a partial decorator.
// Note that there is only one inner block per partial decorator, but inner may be called multiple times with, typically, different data.
func (ns *Namespace) Inner(ctx context.Context, data any) (any, error) {
	stack := tpl.Context.PartialDecoratorIDStack.Get(ctx)
	id, ok := stack.Peek()
	if !ok {
		panic("no partial decorator ID on stack")
	}

	// Signal that inner exists.
	id.Bool = true

	partialName := fmt.Sprintf("%s%s", tplimpl.PartialDecoratorPrefix, id.Str)

	v, err := ns.partialsNs.Include(ctx, partialName, data)

	return v, err
}

// For internal use only.
func (ns *Namespace) _PushPartialDecorator(ctx context.Context, id string) (any, error) {
	tpl.Context.PartialDecoratorIDStack.Get(ctx).Push(&tpl.StringBool{Str: id, Bool: false})
	return "", nil
}

// For internal use only.
func (ns *Namespace) _PopPartialDecorator(ctx context.Context, id string) any {
	stack := tpl.Context.PartialDecoratorIDStack.Get(ctx)
	if stack == nil || stack.Len() == 0 {
		panic("decorator stack is nil or empty")
	}

	// The stack is tied to the context, so no data race.
	top, ok := stack.Pop()
	if !ok || top.Str != id {
		panic("partial decorator ID mismatch")
	}
	if !top.Bool {
		// Prevents anything being rendered if inner was not called.
		// Use template.JS to avoid Go's html/template JS escaper
		// wrapping an empty string in quotes inside <script> tags.
		// See https://github.com/gohugoio/hugo/issues/14711
		return htmltemplate.JS("")
	}
	return top.Bool // return whether inner exists in the wrapped partial.
}

// DoDefer defers the execution of a template block.
// For internal use only.
func (ns *Namespace) DoDefer(ctx context.Context, id string, optsv any) string {
	var opts DeferOpts
	if optsv != nil {
		if _, err := mapstruct.DecodeInto(optsv, &opts); err != nil {
			panic(err)
		}
	}

	templateName := id
	var key string
	if opts.Key != "" {
		key = hashing.XxHashFromStringHexEncoded(opts.Key)
	} else {
		key = strconv.FormatUint(defferedIDCounter.Add(1), 10)
	}

	id = fmt.Sprintf("%s_%s%s", id, key, tpl.HugoDeferredTemplateSuffix)

	depsManagerIn := tpl.Context.GetDependencyManagerInCurrentScope(ctx)

	de, _ := ns.deps.BuildState.DeferredExecutions.Executions.GetOrCreate(id,
		func() (*tpl.DeferredExecution, error) {
			var depsManagerShared identity.Manager
			if ns.deps.Conf.Watching() {
				// Pages sharing a key execute the block once, with the context
				// of the first page. Collect its dependencies in a shared manager
				// that every page using the key depends on, as partialCached does.
				depsManagerShared = identity.NewManager()
				ctx = tpl.Context.DependencyManagerScopedProvider.Set(ctx, depsManagerShared.(identity.DependencyManagerScopedProvider))
			}
			return &tpl.DeferredExecution{
				TemplatePath:      templateName,
				Ctx:               ctx,
				Data:              opts.Data,
				Executed:          false,
				DependencyManager: depsManagerShared,
			}, nil
		})

	if de.DependencyManager != nil && depsManagerIn != nil {
		depsManagerIn.AddIdentity(de.DependencyManager)
	}

	return id
}

// Get information about the currently executing template.
func (ns *Namespace) Current(ctx context.Context) *tpl.CurrentTemplateInfo {
	return tpl.Context.CurrentTemplate.Get(ctx)
}
