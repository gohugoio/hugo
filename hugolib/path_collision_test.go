// Copyright 2025 The Hugo Authors. All rights reserved.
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
)

// See issue 15521.
func TestBundleAndStandalonePagePathCollision(t *testing.T) {
	t.Parallel()

	const both = `
-- hugo.toml --
disableKinds = ['rss','sitemap','taxonomy','term']
-- layouts/all.html --
{{ .Content }}
-- content/guide.md --
---
title: Standalone
---
from-standalone
-- content/guide/index.md --
---
title: Bundle
---
from-bundle
`

	b := Test(t, both, TestOptWarn())
	b.AssertLogContains(`"guide.md"`, `"guide/index.md"`, `both map to "/guide"`)
	content := b.FileContent("public/guide/index.html")
	var winner string
	switch {
	case strings.Contains(content, "from-bundle") && !strings.Contains(content, "from-standalone"):
		winner = "guide/index.md"
	case strings.Contains(content, "from-standalone") && !strings.Contains(content, "from-bundle"):
		winner = "guide.md"
	default:
		t.Fatalf("expected exactly one of the two pages, got %q", content)
	}
	b.AssertLogContains(fmt.Sprintf("Using %q", winner))

	const onlyPage = `
-- hugo.toml --
disableKinds = ['rss','sitemap','taxonomy','term']
-- layouts/all.html --
{{ .Content }}
-- content/guide.md --
---
title: Standalone
---
from-standalone
`
	b = Test(t, onlyPage, TestOptWarn())
	b.AssertFileContent("public/guide/index.html", "from-standalone")
	b.AssertLogContains("! both map to")

	const onlyBundle = `
-- hugo.toml --
disableKinds = ['rss','sitemap','taxonomy','term']
-- layouts/all.html --
{{ .Content }}
-- content/guide/index.md --
---
title: Bundle
---
from-bundle
`
	b = Test(t, onlyBundle, TestOptWarn())
	b.AssertFileContent("public/guide/index.html", "from-bundle")
	b.AssertLogContains("! both map to")
}
