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

package snowball

import (
	"strings"

	"github.com/gohugoio/hugo/search/internal/snowball/lang/arabic"
	"github.com/gohugoio/hugo/search/internal/snowball/lang/armenian"
	"github.com/gohugoio/hugo/search/internal/snowball/lang/basque"
	"github.com/gohugoio/hugo/search/internal/snowball/lang/catalan"
	"github.com/gohugoio/hugo/search/internal/snowball/lang/czech"
	"github.com/gohugoio/hugo/search/internal/snowball/lang/danish"
	"github.com/gohugoio/hugo/search/internal/snowball/lang/dutch"
	"github.com/gohugoio/hugo/search/internal/snowball/lang/english"
	"github.com/gohugoio/hugo/search/internal/snowball/lang/esperanto"
	"github.com/gohugoio/hugo/search/internal/snowball/lang/estonian"
	"github.com/gohugoio/hugo/search/internal/snowball/lang/finnish"
	"github.com/gohugoio/hugo/search/internal/snowball/lang/french"
	"github.com/gohugoio/hugo/search/internal/snowball/lang/german"
	"github.com/gohugoio/hugo/search/internal/snowball/lang/greek"
	"github.com/gohugoio/hugo/search/internal/snowball/lang/hindi"
	"github.com/gohugoio/hugo/search/internal/snowball/lang/hungarian"
	"github.com/gohugoio/hugo/search/internal/snowball/lang/indonesian"
	"github.com/gohugoio/hugo/search/internal/snowball/lang/irish"
	"github.com/gohugoio/hugo/search/internal/snowball/lang/italian"
	"github.com/gohugoio/hugo/search/internal/snowball/lang/lithuanian"
	"github.com/gohugoio/hugo/search/internal/snowball/lang/nepali"
	"github.com/gohugoio/hugo/search/internal/snowball/lang/norwegian"
	"github.com/gohugoio/hugo/search/internal/snowball/lang/persian"
	"github.com/gohugoio/hugo/search/internal/snowball/lang/polish"
	"github.com/gohugoio/hugo/search/internal/snowball/lang/portuguese"
	"github.com/gohugoio/hugo/search/internal/snowball/lang/romanian"
	"github.com/gohugoio/hugo/search/internal/snowball/lang/russian"
	"github.com/gohugoio/hugo/search/internal/snowball/lang/serbian"
	"github.com/gohugoio/hugo/search/internal/snowball/lang/sesotho"
	"github.com/gohugoio/hugo/search/internal/snowball/lang/spanish"
	"github.com/gohugoio/hugo/search/internal/snowball/lang/swedish"
	"github.com/gohugoio/hugo/search/internal/snowball/lang/tamil"
	"github.com/gohugoio/hugo/search/internal/snowball/lang/turkish"
	"github.com/gohugoio/hugo/search/internal/snowball/lang/yiddish"
	"github.com/gohugoio/hugo/search/internal/snowball/runtime"
)

const Version = "snowball-3.1.0"

type Env = runtime.Env

func NewEnv(val string) *Env {
	return runtime.NewEnv(val)
}

type StemFunc func(*Env) bool

var algorithms = map[string]StemFunc{
	"arabic":     arabic.Stem,
	"armenian":   armenian.Stem,
	"basque":     basque.Stem,
	"catalan":    catalan.Stem,
	"czech":      czech.Stem,
	"danish":     danish.Stem,
	"dutch":      dutch.Stem,
	"english":    english.Stem,
	"esperanto":  esperanto.Stem,
	"estonian":   estonian.Stem,
	"finnish":    finnish.Stem,
	"french":     french.Stem,
	"german":     german.Stem,
	"greek":      greek.Stem,
	"hindi":      hindi.Stem,
	"hungarian":  hungarian.Stem,
	"indonesian": indonesian.Stem,
	"irish":      irish.Stem,
	"italian":    italian.Stem,
	"lithuanian": lithuanian.Stem,
	"nepali":     nepali.Stem,
	"norwegian":  norwegian.Stem,
	"persian":    persian.Stem,
	"polish":     polish.Stem,
	"portuguese": portuguese.Stem,
	"romanian":   romanian.Stem,
	"russian":    russian.Stem,
	"serbian":    serbian.Stem,
	"sesotho":    sesotho.Stem,
	"spanish":    spanish.Stem,
	"swedish":    swedish.Stem,
	"tamil":      tamil.Stem,
	"turkish":    turkish.Stem,
	"yiddish":    yiddish.Stem,
}

var langToAlgorithm = map[string]string{
	"ar": "arabic",
	"hy": "armenian",
	"eu": "basque",
	"ca": "catalan",
	"cs": "czech",
	"da": "danish",
	"nl": "dutch",
	"en": "english",
	"eo": "esperanto",
	"et": "estonian",
	"fi": "finnish",
	"fr": "french",
	"de": "german",
	"el": "greek",
	"hi": "hindi",
	"hu": "hungarian",
	"id": "indonesian",
	"ga": "irish",
	"it": "italian",
	"lt": "lithuanian",
	"ne": "nepali",
	"nb": "norwegian",
	"nn": "norwegian",
	"no": "norwegian",
	"fa": "persian",
	"pl": "polish",
	"pt": "portuguese",
	"ro": "romanian",
	"ru": "russian",
	"sr": "serbian",
	"st": "sesotho",
	"es": "spanish",
	"sv": "swedish",
	"ta": "tamil",
	"tr": "turkish",
	"yi": "yiddish",
}

// Resolve maps a BCP-47 language tag or algorithm name (e.g. "en", "en-us", "nb", "english")
// to its Snowball algorithm name and Go stemmer function.
// Returns ("", nil) when no Snowball stemmer exists for the language.
func Resolve(lang string) (string, StemFunc) {
	l := strings.ToLower(strings.TrimSpace(lang))
	if fn, ok := algorithms[l]; ok {
		return l, fn
	}
	if i := strings.IndexAny(l, "-_"); i > 0 {
		l = l[:i]
	}
	if alg, ok := langToAlgorithm[l]; ok {
		return alg, algorithms[alg]
	}
	return "", nil
}
