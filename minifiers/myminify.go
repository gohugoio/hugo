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

package minifiers

import (
	"bytes"
	"strconv"
	"strings"

	"github.com/bep/myminify"
	"github.com/evanw/esbuild/pkg/api"
	"github.com/gohugoio/hugo/cache/dynacache"
	"github.com/gohugoio/hugo/media"
	"github.com/gohugoio/hugo/output"
)

var (
	newlineBytes   = []byte("\n")
	myNoopMinifier = myminify.MinifierFunc(func(dst, src []byte) ([]byte, error) {
		return append(dst, src...), nil
	})
)

func newMyMinifyClient(mediaTypes media.Types, outputFormats output.Formats, conf MinifyConfig, memCache *dynacache.Cache) (Client, error) {
	var cache myminify.Cache
	if memCache != nil {
		p := dynacache.GetOrCreatePartition[string, []byte](
			memCache,
			"/mini",
			dynacache.OptionsPartition{ClearWhen: dynacache.ClearNever, Weight: 10},
		)
		cache = myminify.CacheFunc(func(key uint64, create func() ([]byte, error)) ([]byte, error) {
			return p.GetOrCreate(strconv.FormatUint(key, 36), func(string) ([]byte, error) {
				return create()
			})
		})
	}

	formats := make(map[string]myminify.FormatConfig)
	enabled := make(map[string]bool, 6)

	if !conf.DisableCSS {
		formats["text/css"] = myminify.FormatConfig{
			Minifier: newESBuildMinifier(api.LoaderCSS),
			Cache:    cache,
		}
		enabled["text/css"] = true
	}
	if !conf.DisableJS {
		formats["text/javascript"] = myminify.FormatConfig{
			Minifier: newESBuildMinifier(api.LoaderJS),
			Cache:    cache,
		}
		enabled["text/javascript"] = true
	}

	var svgOpts myminify.XMLOptions
	if conf.DisableSVG {
		formats["image/svg+xml"] = myminify.FormatConfig{Minifier: myNoopMinifier}
	} else {
		svgOpts.Cache = cache
		enabled["image/svg+xml"] = true
	}

	if conf.DisableHTML {
		formats["text/html"] = myminify.FormatConfig{Minifier: myNoopMinifier}
	} else {
		enabled["text/html"] = true
	}
	if conf.DisableJSON {
		formats["application/json"] = myminify.FormatConfig{Minifier: myNoopMinifier}
	} else {
		enabled["application/json"] = true
	}
	if conf.DisableXML {
		formats["text/xml"] = myminify.FormatConfig{Minifier: myNoopMinifier}
	} else {
		enabled["text/xml"] = true
	}

	m, err := myminify.New(myminify.Options{
		SVG:     svgOpts,
		Formats: formats,
	})
	if err != nil {
		return Client{}, err
	}

	// Map configured site media types and legacy MIME aliases to canonical types.
	mediaMap := map[string]string{
		"application/x-javascript": "text/javascript",
		"application/x-ecmascript": "text/javascript",
		"text/x-javascript":        "text/javascript",
		"text/x-ecmascript":        "text/javascript",
		"application/javascript":   "text/javascript",
		"application/ecmascript":   "text/javascript",
		"text/ecmascript":          "text/javascript",
		"application/x-json":       "application/json",
		"text/x-json":              "application/json",
		"text/json":                "application/json",
		"application/xml":          "text/xml",
	}
	for _, pair := range []struct {
		suffix    string
		canonical string
	}{
		{"css", "text/css"},
		{"js", "text/javascript"},
		{"json", "application/json"},
		{"svg", "image/svg+xml"},
		{"xml", "text/xml"},
		{"html", "text/html"},
	} {
		for _, t := range mediaTypes.BySuffix(pair.suffix) {
			mediaMap[t.Type] = pair.canonical
		}
	}
	for _, of := range outputFormats {
		if of.IsHTML {
			mediaMap[of.MediaType.Type] = "text/html"
		}
	}

	return Client{
		MinifyOutput:   conf.MinifyOutput,
		mymin:          m,
		myminMediaMap:  mediaMap,
		myminEnabled:   enabled,
		minifierEngine: conf.Minifier,
	}, nil
}

func (m Client) resolveMyMinifyType(mediatype media.Type) (string, bool) {
	mt := strings.ToLower(strings.TrimSpace(mediatype.Type))
	if i := strings.IndexByte(mt, ';'); i >= 0 {
		mt = strings.TrimSpace(mt[:i])
	}
	if canonical, ok := m.myminMediaMap[mt]; ok {
		return canonical, m.myminEnabled[canonical]
	}
	if m.myminEnabled[mt] {
		return mt, true
	}
	if strings.HasSuffix(mt, "+json") {
		return "application/json", m.myminEnabled["application/json"]
	}
	if strings.HasSuffix(mt, "+xml") {
		return "text/xml", m.myminEnabled["text/xml"]
	}
	return mt, false
}

func newESBuildMinifier(loader api.Loader) myminify.Minifier {
	return myminify.MinifierFunc(func(dst, src []byte) ([]byte, error) {
		res := api.Transform(string(src), api.TransformOptions{
			Loader:            loader,
			MinifyWhitespace:  true,
			MinifyIdentifiers: true,
			MinifySyntax:      true,
		})
		if len(res.Errors) > 0 {
			// When in doubt, leave it as-is.
			return append(dst, src...), nil
		}
		code := bytes.TrimSuffix(res.Code, newlineBytes)
		return append(dst, code...), nil
	})
}
