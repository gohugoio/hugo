// Copyright 2024 The Hugo Authors. All rights reserved.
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
	"encoding/base64"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/url"
	"os"
	"path/filepath"
	"runtime"
	"strings"
	"unicode"

	"github.com/evanw/esbuild/pkg/api"
	"github.com/gohugoio/hugo/common/paths"
)

type sourceMap struct {
	Version        int      `json:"version"`
	Sources        []string `json:"sources"`
	SourcesContent []string `json:"sourcesContent"`
	Mappings       string   `json:"mappings"`
	Names          []string `json:"names"`
}

func fixOutputFile(o *api.OutputFile, resolve func(string) string) error {
	if strings.HasSuffix(o.Path, ".map") {
		b, err := fixSourceMap(o.Contents, resolve)
		if err != nil {
			return err
		}
		o.Contents = b
	}
	return nil
}

func fixSourceMap(s []byte, resolve func(string) string) ([]byte, error) {
	var sm sourceMap
	if err := json.Unmarshal([]byte(s), &sm); err != nil {
		return nil, err
	}

	hasSourcesContent := len(sm.SourcesContent) == len(sm.Sources)

	var sources []string
	var sourcesContent []string
	for i, src := range sm.Sources {
		if resolved := resolve(src); resolved != "" {
			// Absolute filenames works fine on U*ix (tested in Chrome on MacOs), but works very poorly on Windows (again Chrome).
			// So, convert it to a URL.
			if u, err := paths.UrlFromFilename(resolved); err == nil {
				sources = append(sources, u.String())
				if hasSourcesContent {
					sourcesContent = append(sourcesContent, sm.SourcesContent[i])
				}
			}
		}
	}

	sm.Sources = sources
	if hasSourcesContent {
		sm.SourcesContent = sourcesContent
	}

	b, err := json.Marshal(sm)
	if err != nil {
		return nil, err
	}

	return b, nil
}

// Used in tests.
func SourcesFromSourceMap(s string) []string {
	var sm sourceMap
	if err := json.Unmarshal([]byte(s), &sm); err != nil {
		return nil
	}
	return sm.Sources
}

const sourceMappingURLPragma = " sourceMappingURL="

// inputSourceMapChecker checks the files that ESBuild reads when following
// sourceMappingURL comments: the source map itself and any source listed
// in it without sourcesContent. These reads bypass the OnLoad plugins.
//
// The URL handling mirrors ESBuild's. When in doubt (e.g. repeated JSON keys),
// this checks more than ESBuild would read.
type inputSourceMapChecker struct {
	sourcesContent bool
	checkReadPath  func(filename string) error
}

// check checks all source maps referenced in contents.
// The filename is empty if contents isn't loaded from ESBuild's file namespace.
// Relative source map URLs are resolved relative to dir, if set.
func (c *inputSourceMapChecker) check(contents, filename, dir string) error {
	if c == nil {
		return nil
	}
	for {
		before, after, found := strings.Cut(contents, sourceMappingURLPragma)
		if !found {
			return nil
		}
		contents = after

		isBlock := strings.HasSuffix(before, "/*#") || strings.HasSuffix(before, "/*@")
		if !isBlock && !strings.HasSuffix(before, "//#") && !strings.HasSuffix(before, "//@") {
			continue
		}

		// JS and CSS have different definitions of whitespace.
		var urls []string
		if isBlock {
			comment, _, _ := strings.Cut(after, "*/")
			urls = []string{cutFunc(comment, isJSSpace), cutFunc(comment, isCSSSpace)}
		} else {
			urls = []string{cutFunc(cutFunc(after, isJSNewline), isJSSpace)}
		}
		for _, u := range urls {
			if err := c.checkSourceMapURL(u, filename, dir); err != nil {
				return fmt.Errorf("sourceMappingURL: %w", err)
			}
		}
	}
}

func (c *inputSourceMapChecker) checkSourceMapURL(s, filename, dir string) error {
	if data, ok := decodeDataURL(s); ok {
		var base *url.URL
		if filename != "" {
			base = fileURL(filename)
		}
		return c.checkSourceMap(data, base)
	}

	u, err := url.Parse(s)
	if err != nil || (u.Scheme != "" && u.Scheme != "file") || (u.Host != "" && u.Host != "localhost") {
		return nil
	}
	if !isFileURL(u) {
		if dir == "" {
			return nil
		}
		u = fileURL(strings.TrimRight(dir, `/\`) + "/").ResolveReference(u)
	}

	mapFilename := filenameFromFileURL(u)
	if err := c.checkFile(mapFilename); err != nil {
		return err
	}
	if !c.sourcesContent {
		return nil
	}
	b, err := os.ReadFile(mapFilename)
	if err != nil {
		// ESBuild ignores source maps it cannot read.
		return nil
	}
	return c.checkSourceMap(string(b), fileURL(mapFilename))
}

func (c *inputSourceMapChecker) checkSourceMap(s string, base *url.URL) error {
	if !c.sourcesContent {
		return nil
	}
	s = strings.TrimLeftFunc(s, func(r rune) bool { return isJSSpace(r) || isJSNewline(r) })
	if !strings.HasPrefix(s, "{") {
		// Not a source map, ignored by ESBuild.
		return nil
	}
	dec := json.NewDecoder(strings.NewReader(s))
	for {
		if err := c.checkSourceMapValue(dec, base); err != nil {
			if err == io.EOF {
				return nil
			}
			return err
		}
	}
}

// checkSourceMapValue walks the next JSON value, including any nested source maps in sections.
func (c *inputSourceMapChecker) checkSourceMapValue(dec *json.Decoder, base *url.URL) error {
	invalid := func(err error) error {
		if err == io.EOF {
			err = io.ErrUnexpectedEOF
		}
		return fmt.Errorf("invalid source map: %w", err)
	}

	tok, err := dec.Token()
	if err != nil {
		if err == io.EOF {
			return err
		}
		return invalid(err)
	}
	delim, ok := tok.(json.Delim)
	if !ok {
		return nil
	}

	// A key may be repeated.
	values := make(map[string][]any)
	for dec.More() {
		if delim == '{' {
			key, err := dec.Token()
			if err != nil {
				return invalid(err)
			}
			switch key := key.(string); key {
			case "sourceRoot", "sources", "sourcesContent":
				var v any
				if err := dec.Decode(&v); err != nil {
					return invalid(err)
				}
				values[key] = append(values[key], v)
				continue
			}
		}
		if err := c.checkSourceMapValue(dec, base); err != nil {
			if err == io.EOF {
				return invalid(err)
			}
			return err
		}
	}
	if _, err := dec.Token(); err != nil {
		return invalid(err)
	}

	hasContent := func(i int) bool {
		for _, v := range values["sourcesContent"] {
			contents, _ := v.([]any)
			if i >= len(contents) {
				return false
			}
			if _, ok := contents[i].(string); !ok {
				return false
			}
		}
		return len(values["sourcesContent"]) > 0
	}

	prefixes := []string{""}
	for _, v := range values["sourceRoot"] {
		if root, _ := v.(string); root != "" {
			if i := strings.LastIndexByte(root, '/'); i != -1 {
				root = root[:i]
			}
			prefixes = append(prefixes, root+"/")
		}
	}
	if len(values["sourceRoot"]) == 1 && len(prefixes) == 2 {
		prefixes = prefixes[1:]
	}

	for _, v := range values["sources"] {
		sources, _ := v.([]any)
		for i, v := range sources {
			source, ok := v.(string)
			if !ok || hasContent(i) {
				continue
			}
			for _, prefix := range prefixes {
				if err := c.checkSource(prefix+source, base); err != nil {
					return err
				}
			}
		}
	}

	return nil
}

func (c *inputSourceMapChecker) checkSource(source string, base *url.URL) error {
	if strings.ContainsRune(source, unicode.ReplacementChar) {
		// Go and ESBuild decode invalid Unicode differently.
		return errors.New("invalid source map: invalid Unicode in sources")
	}
	if u, err := url.Parse(source); err == nil {
		if base != nil {
			u = base.ResolveReference(u)
		}
		source = u.String()
	}
	if base != nil && filepath.IsAbs(source) {
		source = fileURL(source).String()
	}
	u, err := url.Parse(source)
	if err != nil || !isFileURL(u) {
		return nil
	}
	return c.checkFile(filenameFromFileURL(u))
}

func (c *inputSourceMapChecker) checkFile(filename string) error {
	if fi, err := os.Stat(filename); err != nil || fi.IsDir() {
		// Nothing to read.
		return nil
	}
	return c.checkReadPath(filename)
}

// decodeDataURL decodes s the same way as ESBuild.
func decodeDataURL(s string) (string, bool) {
	s, ok := strings.CutPrefix(s, "data:")
	if !ok {
		return "", false
	}
	header, data, ok := strings.Cut(s, ",")
	if !ok {
		return "", false
	}
	if strings.HasSuffix(header, ";base64") {
		b, err := base64.StdEncoding.DecodeString(data)
		return string(b), err == nil
	}
	data, err := url.PathUnescape(data)
	return data, err == nil
}

// Unlike paths.UrlFromFilename, this never puts anything in the URL's host, which matches ESBuild.
func fileURL(filename string) *url.URL {
	return &url.URL{Scheme: "file", Path: paths.AddLeadingSlash(strings.ReplaceAll(filename, `\`, "/"))}
}

func isFileURL(u *url.URL) bool {
	return u.Scheme == "file" && (u.Host == "" || u.Host == "localhost") && strings.HasPrefix(u.Path, "/")
}

func filenameFromFileURL(u *url.URL) string {
	if runtime.GOOS == "windows" {
		return filepath.FromSlash(strings.TrimPrefix(u.Path, "/"))
	}
	return u.Path
}

func cutFunc(s string, f func(rune) bool) string {
	if i := strings.IndexFunc(s, f); i != -1 {
		return s[:i]
	}
	return s
}

func isJSNewline(r rune) bool {
	return strings.ContainsRune("\r\n\u2028\u2029", r)
}

// ESBuild doesn't treat newlines as whitespace, so a URL in a block comment may span multiple lines.
func isJSSpace(r rune) bool {
	return r == '\uFEFF' || (r != '\u0085' && !isJSNewline(r) && unicode.IsSpace(r))
}

func isCSSSpace(r rune) bool {
	return strings.ContainsRune(" \t\n\r\f", r)
}
