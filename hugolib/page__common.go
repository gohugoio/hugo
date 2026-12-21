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

package hugolib

import (
	"sync"

	"github.com/gohugoio/hugo/common/hstore"
	"github.com/gohugoio/hugo/compare"
	"github.com/gohugoio/hugo/langs"
	"github.com/gohugoio/hugo/markup/converter"
	"github.com/gohugoio/hugo/navigation"
	"github.com/gohugoio/hugo/resources/page"
	"github.com/gohugoio/hugo/resources/resource"
	"github.com/gohugoio/hugo/source"
)

type nextPrevProvider interface {
	getNextPrev() *nextPrev
}

func (p *pageCommon) getNextPrev() *nextPrev {
	return p.posNextPrev
}

type nextPrevInSectionProvider interface {
	getNextPrevInSection() *nextPrev
}

func (p *pageCommon) getNextPrevInSection() *nextPrev {
	return p.posNextPrevSection
}

type pageCommon struct {
	s *Site // TODO(bep) get rid of this.
	m *pageMeta

	// Lazily initialized dependencies.
	pageInit sync.Once

	// Store holds state that survives server rebuilds.
	store func() *hstore.Scratch

	// All of these represents the common parts of a page.Page
	navigation.PageMenusProvider
	page.AlternativeOutputFormatsProvider
	page.ChildCareProvider
	page.FileProvider
	page.GetPageProvider
	page.GitInfoProvider
	page.InSectionPositioner
	page.OutputFormatsProvider
	page.PageMetaProvider
	page.PageMetaInternalProvider
	page.Positioner
	page.RawContentProvider
	page.RefProvider
	page.ShortcodeInfoProvider
	page.SiteProvider
	page.TranslationsProvider
	page.TreeProvider
	resource.ResourceDataProvider
	resource.ResourceNameTitleProvider
	resource.ResourceParamsProvider
	resource.ResourceTypeProvider
	resource.MediaTypeProvider
	resource.TranslationKeyProvider
	compare.Eqer

	// Describes how paths and URLs for this page and its descendants
	// should look like.
	targetPathDescriptor page.TargetPathDescriptor

	// Set if feature enabled and this is in a Git repo.
	gitInfo    *source.GitInfo
	codeowners []string

	// Positional navigation
	posNextPrev        *nextPrev
	posNextPrevSection *nextPrev

	// Menus
	pageMenus *pageMenus

	pageContentConverter
}

type pageContentConverter struct {
	contentConverterInit sync.Once
	contentConverter     converter.Converter
}

func (p *pageCommon) Lang() string {
	return p.s.Lang()
}

func (p *pageCommon) Language() *langs.Language {
	return p.s.Language()
}

func (p *pageCommon) Sites() page.Sites {
	return p.s.Sites()
}

func (p *pageCommon) GetInternalRelatedDocsHandler() *page.RelatedDocsHandler {
	return p.s.GetInternalRelatedDocsHandler()
}

func (p *pageCommon) Store() *hstore.Scratch {
	return p.store()
}

// See issue 13016.
func (p *pageCommon) Scratch() *hstore.Scratch {
	return p.Store()
}
