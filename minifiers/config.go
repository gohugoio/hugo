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

package minifiers

import (
	encjson "encoding/json"
	"fmt"
	"strings"

	"github.com/gohugoio/hugo/common/hmaps"
	"github.com/gohugoio/hugo/common/hugo"
	"github.com/gohugoio/hugo/internal/mapstruct"
	"github.com/spf13/cast"

	"github.com/tdewolff/minify/v2/css"
	"github.com/tdewolff/minify/v2/html"
	"github.com/tdewolff/minify/v2/js"
	"github.com/tdewolff/minify/v2/json"
	"github.com/tdewolff/minify/v2/svg"
	"github.com/tdewolff/minify/v2/xml"
)

var defaultTdewolffConfig = TdewolffConfig{
	HTML: html.Minifier{
		KeepDocumentTags:    true,
		KeepSpecialComments: true,
		KeepEndTags:         true,
		KeepDefaultAttrVals: true,
		KeepWhitespace:      false,
	},
	CSS: css.Minifier{
		Precision: 0, // 0 means no trimming
		Version:   0, // 0 means the latest CSS version
	},
	JS: js.Minifier{
		Version: 2022,
	},
	JSON: json.Minifier{},
	SVG: svg.Minifier{
		KeepComments:   false,
		Precision:      0, // 0 means no trimming
		KeepNamespaces: []string{"", "x-bind"},
	},
	XML: xml.Minifier{
		KeepWhitespace: false,
	},
}

type TdewolffConfig struct {
	HTML html.Minifier
	CSS  css.Minifier
	JS   js.Minifier
	JSON json.Minifier
	SVG  svg.Minifier
	XML  xml.Minifier
}

// MarshalJSON omits the CSS Inline setting, which is for internal use, and the
// deprecated HTML KeepConditionalComments setting.
func (c TdewolffConfig) MarshalJSON() ([]byte, error) {
	type alias TdewolffConfig
	b, err := encjson.Marshal(alias(c))
	if err != nil {
		return nil, err
	}
	var m map[string]map[string]any
	if err := encjson.Unmarshal(b, &m); err != nil {
		return nil, err
	}
	delete(m["CSS"], "Inline")
	delete(m["HTML"], "KeepConditionalComments")
	return encjson.Marshal(m)
}

const (
	minifierTdewolff = "tdewolff"
	minifierMyMinify = "myminify"
)

type MinifyConfig struct {
	// Whether to minify the published output (the HTML written to /public).
	MinifyOutput bool

	// Which minifier implementation to use: "tdewolff" (default) or "myminify".
	Minifier string

	DisableHTML bool
	DisableCSS  bool
	DisableJS   bool
	DisableJSON bool
	DisableSVG  bool
	DisableXML  bool

	Tdewolff TdewolffConfig
}

var defaultConfig = MinifyConfig{
	Minifier: minifierTdewolff,
	Tdewolff: defaultTdewolffConfig,
}

// Options renamed upstream.
var renames = []mapstruct.Rename{
	// Renamed in tdewolff/minify v2.7.0.
	// https://github.com/tdewolff/minify/commit/2fed4401348ce36bd6c20e77335a463e69d94386
	{Old: "tdewolff.css.decimals", New: "tdewolff.css.precision", Convert: decimalsToPrecision},
	{Old: "tdewolff.svg.decimals", New: "tdewolff.svg.precision", Convert: decimalsToPrecision},
	// Renamed in tdewolff/minify v2.20.13.
	// https://github.com/tdewolff/minify/commit/342cbc1974162db0ad3327f7a42a623b2cd3ebbc
	{Old: "tdewolff.html.keepconditionalcomments", New: "tdewolff.html.keepspecialcomments"},
	// Deprecated in favor of Version in tdewolff/minify v2.24.1.
	// https://github.com/tdewolff/minify/commit/57e3ebe0e6914b82c9ab0849a14f86bc29cd2ebf
	{Old: "tdewolff.css.keepcss2", New: "tdewolff.css.version", Convert: keepCSS2ToVersion},
}

func decimalsToPrecision(v any) (any, bool) {
	i := cast.ToInt(v)
	return i, i > 0
}

func keepCSS2ToVersion(v any) (any, bool) {
	return 2, cast.ToBool(v)
}

func DecodeConfig(v any) (MinifyConfig, error) {
	if v == nil {
		return defaultConfig, nil
	}

	conf, info, err := mapstruct.Decode(hmaps.ToStringMap(v), defaultConfig, renames...)
	if err != nil {
		return conf, err
	}

	for _, r := range info.Renamed {
		hugo.Deprecate(
			"project config key minify."+r.Old,
			fmt.Sprintf("Use config key minify.%s instead.", r.New),
			"v0.150.0",
		)
	}

	conf.Minifier = strings.ToLower(strings.TrimSpace(conf.Minifier))
	if conf.Minifier == "" {
		conf.Minifier = minifierTdewolff
	}
	switch conf.Minifier {
	case minifierTdewolff, minifierMyMinify:
	default:
		return conf, fmt.Errorf("invalid minify.minifier %q; must be %q or %q", conf.Minifier, minifierTdewolff, minifierMyMinify)
	}

	return conf, nil
}
