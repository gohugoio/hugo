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

package esbuild

import (
	"bytes"
	"encoding/base64"
	"fmt"
	"math/rand/v2"
	"net/url"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/evanw/esbuild/pkg/api"
	qt "github.com/frankban/quicktest"
	"github.com/gohugoio/hugo/common/hexec"
	"github.com/gohugoio/hugo/common/loggers"
	"github.com/gohugoio/hugo/config/security"
)

const inputSourceMapSecret = "TOP-SECRET-CONTENT"

// FuzzInputSourceMapChecker compares inputSourceMapChecker with what ESBuild really reads.
// Run it when upgrading ESBuild:
//
//	go test ./internal/js/esbuild -run '^$' -fuzz FuzzInputSourceMapChecker -fuzztime 5m
func FuzzInputSourceMapChecker(f *testing.F) {
	h := newInputSourceMapFuzzer(f)
	for seed := range uint64(10) {
		f.Add(seed)
	}
	f.Fuzz(func(t *testing.T, seed uint64) {
		h.run(t, seed)
	})
}

func TestInputSourceMapCheckerRandomInput(t *testing.T) {
	t.Parallel()
	h := newInputSourceMapFuzzer(t)

	const n = 2000
	var blockedLeaks, accepted int
	for seed := range uint64(n) {
		blocked, leaked := h.run(t, seed)
		if blocked && leaked {
			blockedLeaks++
		}
		if !blocked {
			accepted++
		}
	}
	t.Logf("blocked leaks: %d, accepted: %d", blockedLeaks, accepted)

	// Make sure that the generated input is relevant.
	qt.Assert(t, blockedLeaks > n/20, qt.IsTrue)
	qt.Assert(t, accepted > n/10, qt.IsTrue)
}

type inputSourceMapFuzzer struct {
	project string
	secrets []string // Filenames, slash separated.
	maps    []string // Filenames, slash separated.
	checker *inputSourceMapChecker
}

func newInputSourceMapFuzzer(t testing.TB) *inputSourceMapFuzzer {
	base, err := filepath.EvalSymlinks(t.TempDir())
	qt.Assert(t, err, qt.IsNil)
	project := filepath.Join(base, "project")
	outside := filepath.Join(base, "outside")
	h := &inputSourceMapFuzzer{project: project}

	write := func(filename, content string) string {
		qt.Assert(t, os.MkdirAll(filepath.Dir(filename), 0o755), qt.IsNil)
		qt.Assert(t, os.WriteFile(filename, []byte(content), 0o644), qt.IsNil)
		return filepath.ToSlash(filename)
	}

	write(filepath.Join(project, "sub", "a.ts"), "a")
	secret := write(filepath.Join(outside, "secret.txt"), inputSourceMapSecret)
	secretMap := write(filepath.Join(outside, "secret.map"), `{"version":3,"sources":["a.ts"],"sourcesContent":["`+inputSourceMapSecret+`"],"mappings":"AAAA","names":[]}`)
	h.secrets = append(h.secrets, secret)
	h.maps = append(h.maps, secretMap)

	// Symlinks with names that may be decoded differently by the checker and ESBuild.
	// Not all of these are supported on all platforms.
	for _, name := range []string{"link", "li nk", "li%41nk", "li%zznk", "li\u0085nk", "li\u00a0nk", "li\u2028nk", "li\ufeffnk", "li\ufffdnk", "li\xed\xa0\x80nk", "li*nk", `li\nk`} {
		link := filepath.Join(project, "sub", name)
		if os.Symlink(filepath.FromSlash(secret), link) == nil {
			h.secrets = append(h.secrets, filepath.ToSlash(link))
		}
		if os.Symlink(filepath.FromSlash(secretMap), link+".map") == nil {
			h.maps = append(h.maps, filepath.ToSlash(link+".map"))
		}
	}
	if os.Symlink(outside, filepath.Join(project, "dir")) == nil {
		h.secrets = append(h.secrets, filepath.ToSlash(project)+"/dir/secret.txt", filepath.ToSlash(project)+"/dir/../outside/secret.txt")
		h.maps = append(h.maps, filepath.ToSlash(project)+"/dir/secret.map")
	}

	h.checker = &inputSourceMapChecker{
		sourcesContent: true,
		checkReadPath:  hexec.New(security.DefaultConfig, project, loggers.NewDefault()).CheckReadPath,
	}

	return h
}

// run fails if ESBuild publishes the secret for input accepted by the checker.
func (h *inputSourceMapFuzzer) run(t testing.TB, seed uint64) (blocked, leaked bool) {
	g := &inputSourceMapGenerator{inputSourceMapFuzzer: h, r: rand.New(rand.NewPCG(seed, 0))}
	isCSS, isFile := g.oneIn(2), g.oneIn(2)

	// Some of the source maps are stored in the project.
	mapFilename := filepath.Join(h.project, "sub", "input.map")
	qt.Assert(t, os.WriteFile(mapFilename, []byte(g.sourceMap(0)), 0o644), qt.IsNil)
	contents := g.source(isCSS)

	opts := api.BuildOptions{
		AbsWorkingDir: h.project,
		Outdir:        filepath.Join(h.project, "public"),
		Bundle:        true,
		Sourcemap:     api.SourceMapExternal,
		LogLevel:      api.LogLevelSilent,
	}

	var err error
	if isFile {
		filename := filepath.Join(h.project, "sub", "main.js")
		if isCSS {
			filename = filepath.Join(h.project, "sub", "main.css")
		}
		qt.Assert(t, os.WriteFile(filename, []byte(contents), 0o644), qt.IsNil)
		opts.EntryPoints = []string{filename}
		err = h.checker.check(contents, filename, filepath.Dir(filename))
	} else {
		opts.Stdin = &api.StdinOptions{Contents: contents, ResolveDir: h.project, Loader: api.LoaderJS}
		if isCSS {
			opts.Stdin.Loader = api.LoaderCSS
		}
		err = h.checker.check(contents, "", h.project)
	}

	for _, f := range api.Build(opts).OutputFiles {
		if bytes.Contains(f.Contents, []byte(inputSourceMapSecret)) {
			leaked = true
		}
	}

	if leaked && err == nil {
		m, _ := os.ReadFile(mapFilename)
		t.Fatalf("secret published\nseed: %d\nCSS: %t, file: %t\nsource: %q\nsub/input.map: %q", seed, isCSS, isFile, contents, m)
	}
	return err != nil, leaked
}

// inputSourceMapGenerator generates mostly valid source files and source maps.
type inputSourceMapGenerator struct {
	*inputSourceMapFuzzer
	r *rand.Rand
}

func (g *inputSourceMapGenerator) oneIn(n int) bool {
	return g.r.IntN(n) == 0
}

func (g *inputSourceMapGenerator) pick(s ...string) string {
	return s[g.r.IntN(len(s))]
}

func (g *inputSourceMapGenerator) insert(s, part string) string {
	i := g.r.IntN(len(s) + 1)
	return s[:i] + part + s[i:]
}

func (g *inputSourceMapGenerator) space() string {
	return g.pick(" ", "\t", "\v", "\f", "\n", "\r", "\u0085", "\u00a0", "\u2003", "\u2028", "\u2029", "\ufeff")
}

func (g *inputSourceMapGenerator) source(isCSS bool) string {
	var sb strings.Builder
	code := "console.log(1);"
	if isCSS {
		code = "a { color: red }"
	}
	sb.WriteString(code + "\n")
	for range 1 + g.r.IntN(2) {
		opener := g.pick("//#", "//@", "/*#", "/*@")
		if isCSS && !g.oneIn(8) {
			opener = g.pick("/*#", "/*@")
		}
		if g.oneIn(8) {
			opener = g.pick("/*", "//", "<!--#", "/**#", "//# sourceMappingURL=/*#", "/*# sourceMappingURL=//#", `"/*#`, "url(/*#")
		}
		sb.WriteString(opener)
		if g.oneIn(16) {
			sb.WriteString(g.space())
		}
		sb.WriteString(" sourceMappingURL=" + g.sourceMappingURL())
		if g.oneIn(8) {
			sb.WriteString(g.space() + g.pick("a", "", "*", "/*", "//"))
		}
		if strings.HasPrefix(opener, "/*") && !g.oneIn(16) {
			sb.WriteString("*/")
		}
		sb.WriteString(g.pick("\n", "\r", "\u2028", "\n"+code+"\n", ""))
	}
	return sb.String()
}

func (g *inputSourceMapGenerator) sourceMappingURL() string {
	var s string
	switch g.r.IntN(4) {
	case 0:
		s = g.fileReference(g.maps[g.r.IntN(len(g.maps))])
	case 1:
		s = g.pick("sub/input.map", "input.map", "./x/../input.map", "file://"+filepathToURLPath(g.project)+"/sub/input.map")
	case 2:
		mimeType := g.pick("application/json", "", "application/json;charset=utf-8", "a;b")
		s = "data:" + mimeType + ";base64," + base64.StdEncoding.EncodeToString([]byte(g.sourceMap(0)))
		if g.oneIn(4) {
			// Ignored when decoding.
			s = g.insert(s, "\n")
		}
	default:
		s = "data:" + g.pick("application/json", "") + "," + url.PathEscape(g.sourceMap(0))
	}
	if g.oneIn(4) {
		s = g.insert(s, g.pick(g.space(), "%", "*", "/", "\\", "\xff", "=", "#", "?"))
	}
	return s
}

// sourceMap returns a source map as JSON.
func (g *inputSourceMapGenerator) sourceMap(depth int) string {
	members := []string{`"version":3`, `"mappings":"AAAA"`}
	if depth < 2 && g.oneIn(4) {
		var sections []string
		for range 1 + g.r.IntN(2) {
			sections = append(sections, fmt.Sprintf(`{"offset":{"line":%d,"column":0},"map":%s}`, len(sections), g.sourceMap(depth+1)))
		}
		members = append(members, g.key("sections")+":["+strings.Join(sections, ",")+"]")
	}
	for range 1 + g.r.IntN(4) {
		var member string
		switch g.r.IntN(8) {
		case 0:
			member = g.key("sourceRoot") + ":" + g.sourceRoot()
		case 1, 2:
			member = g.key("sourcesContent") + ":" + g.pick("[]", "null", `"a"`, "[null]", `["a"]`, `["a",null]`, `[null,"a"]`, `["a","a"]`, "[1]", `[["a"]]`)
		default:
			var sources []string
			for range 1 + g.r.IntN(3) {
				sources = append(sources, g.pick(g.jsonFileReference(), g.jsonFileReference(), g.jsonFileReference(), `"a.ts"`, "null", "1", `""`))
			}
			member = g.key("sources") + ":[" + strings.Join(sources, ",") + "]"
		}
		i := g.r.IntN(len(members) + 1)
		members = append(members[:i], append([]string{member}, members[i:]...)...)
	}
	s := "{" + strings.Join(members, ",") + "}"
	if g.oneIn(16) {
		s = g.pick(g.space()+s, s+g.space(), g.insert(s, g.space()), ")]}'\n"+s, "/**/"+s, s+s, g.insert(s, ","), g.insert(s, "\xff"))
	}
	return s
}

func (g *inputSourceMapGenerator) key(s string) string {
	switch g.r.IntN(16) {
	case 0:
		return fmt.Sprintf(`"\u%04x%s"`, s[0], s[1:])
	case 1:
		return `"` + strings.ToUpper(s[:1]) + s[1:] + `"`
	default:
		return `"` + s + `"`
	}
}

func (g *inputSourceMapGenerator) sourceRoot() string {
	dir := filepathToURLPath(g.project)
	return g.jsonString(g.pick("", "/", ".", "..", "../", "../..", "../../", "a", "a/", "file://"+dir+"/", "file://"+dir+"/sub/../..", dir+"/", "file:", "file://", "file:///", "%zz/", "webpack://"))
}

func (g *inputSourceMapGenerator) jsonFileReference() string {
	return g.jsonString(g.fileReference(g.secrets[g.r.IntN(len(g.secrets))]))
}

func (g *inputSourceMapGenerator) jsonString(s string) string {
	s = strings.NewReplacer(`\`, `\\`, `"`, `\"`, "\n", `\n`, "\xed\xa0\x80", `\ud800`).Replace(s)
	if g.oneIn(8) {
		s = strings.ReplaceAll(s, "/", `\/`)
	}
	if g.oneIn(8) {
		s = strings.ReplaceAll(s, "e", `\u0065`)
	}
	return `"` + s + `"`
}

// fileReference returns filename as a URL or a path in one of many forms.
func (g *inputSourceMapGenerator) fileReference(filename string) string {
	p := filepathToURLPath(filename)
	var prefix string
	switch g.r.IntN(5) {
	case 0:
		prefix = g.pick("file://", "FILE://", "file://localhost", "file://LOCALHOST", "file:", "file://a", "//localhost", "//")
	case 1, 2:
		base := g.pick(g.project, filepath.Join(g.project, "sub"))
		if rel, err := filepath.Rel(base, filepath.FromSlash(filename)); err == nil {
			p = filepath.ToSlash(rel)
			prefix = g.pick("", "", "./", "a/../", "a/%2e%2e/")
		}
	case 3:
		prefix = "file://"
	}
	switch g.r.IntN(20) {
	case 0:
		p = strings.ReplaceAll(p, "..", "%2e%2E")
	case 1:
		p = strings.ReplaceAll(p, "/", "%2F")
	case 2:
		p = strings.ReplaceAll(p, "/", `\`)
	case 3:
		p = strings.ReplaceAll(p, "s", "%73")
	case 4:
		p = strings.ReplaceAll(p, "/", "//")
	case 5:
		p = strings.ReplaceAll(p, "/", "/./")
	case 6, 7, 8:
		p = strings.NewReplacer("%", "%25", " ", "%20", "\u0085", "%C2%85", "\u00a0", "%C2%A0", "\u2028", "%E2%80%A8", "\xed\xa0\x80", "%ED%A0%80").Replace(p)
	case 9:
		p = "/%zz/.." + p
	}
	return prefix + p + g.pick("", "", "", "", "", "", "", "", "?a", "#a", "%", "/")
}

func filepathToURLPath(filename string) string {
	return fileURL(filename).Path
}
