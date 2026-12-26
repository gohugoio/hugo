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

// Package fs provides template functions for the unified file system.
package fs

import (
	"fmt"
	"path"
	"path/filepath"
	"strings"

	"github.com/gohugoio/hugo/deps"
	"github.com/gohugoio/hugo/hugofs"
	"github.com/gohugoio/hugo/hugofs/files"
	"github.com/spf13/afero"
	"github.com/spf13/cast"
)

// New returns a new instance of the fs-namespaced template functions.
func New(d *deps.Deps) *Namespace {
	return &Namespace{deps: d}
}

// Namespace provides template functions for the "fs" namespace.
type Namespace struct {
	deps *deps.Deps
}

// FileExists reports whether a file or directory exists in the unified file system.
// The first path element is the component, e.g. "static/favicon.svg".
func (ns *Namespace) FileExists(i any) (bool, error) {
	s, err := cast.ToStringE(i)
	if err != nil {
		return false, err
	}

	if s == "" {
		return false, nil
	}

	component, name, _ := strings.Cut(strings.TrimPrefix(path.Clean("/"+filepath.ToSlash(s)), "/"), "/")

	componentFs, err := ns.componentFs(component)
	if err != nil {
		return false, err
	}

	return afero.Exists(hugofs.NewDropSymlinksFs(componentFs), filepath.FromSlash(name))
}

func (ns *Namespace) componentFs(component string) (afero.Fs, error) {
	sfs := ns.deps.PathSpec.BaseFs.SourceFilesystems

	switch component {
	case files.ComponentFolderStatic:
		return sfs.StaticFs(ns.deps.Site.Language().Lang), nil
	case files.ComponentFolderArchetypes:
		return sfs.Archetypes.Fs, nil
	case files.ComponentFolderAssets:
		return sfs.Assets.Fs, nil
	case files.ComponentFolderContent:
		return sfs.Content.Fs, nil
	case files.ComponentFolderData:
		return sfs.Data.Fs, nil
	case files.ComponentFolderI18n:
		return sfs.I18n.Fs, nil
	case files.ComponentFolderLayouts:
		return sfs.Layouts.Fs, nil
	default:
		return nil, fmt.Errorf("path must start with one of %s, got %q", strings.Join(files.ComponentFolders, ", "), component)
	}
}
