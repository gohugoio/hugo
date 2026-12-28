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
	"fmt"
	"strings"
	"testing"

	"github.com/gohugoio/hugo/common/loggers"
)

func BenchmarkIndexSearch(b *testing.B) {
	const numPages = 200

	topics := []string{"templates", "shortcodes", "taxonomies", "menus", "multilingual", "modules", "assets", "markdown", "pagination", "configuration"}

	buildFiles := func(fragments bool) string {
		var sb strings.Builder
		fmt.Fprintf(&sb, `-- hugo.toml --
baseURL = "https://example.org/"
disableKinds = ["rss", "sitemap", "taxonomy", "term"]
[search]
enable = true
fragments = %t
-- layouts/all.html --
{{ .Title }}
{{ .Content }}
`, fragments)
		for i := range numPages {
			sec := i % 5
			t1 := topics[i%len(topics)]
			t2 := topics[(i*3+1)%len(topics)]
			fmt.Fprintf(&sb, `-- content/section%d/page%d.md --
+++
title = "Guide to %s and %s %d"
description = "Learn how to configure %s and %s in Hugo projects."
keywords = ["%s", "%s", "hugo"]
+++

Hugo provides built-in support for %s when building static sites with %s.

## Overview

Use %s to organize content and templates across section %d and page %d.
Each page can combine front matter parameters, render hooks, and custom shortcodes.

## Examples

Configure %s in your project configuration file to control output formats,
permalinks, caching, and client-side search indexing for %s.
`, sec, i, t1, t2, i, t1, t2, t1, t2, t1, t2, t1, sec, i, t2, t1)
		}
		return sb.String()
	}

	infol := loggers.NewDefault().Info()

	for _, tc := range []struct {
		name      string
		fragments bool
	}{
		{"Page", false},
		{"Fragments", true},
	} {
		b.Run(tc.name, func(b *testing.B) {
			h := Test(b, buildFiles(tc.fragments)).H

			for b.Loop() {
				for _, s := range h.Sites {
					s.searchState = &siteSearchState{}
					if err := s.indexSearch(infol); err != nil {
						b.Fatal(err)
					}
				}
			}

			if got := h.Sites[0].searchState.lastIndexedCount; got < numPages {
				b.Fatalf("expected at least %d indexed pages, got %d", numPages, got)
			}
		})
	}
}
