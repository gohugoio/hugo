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

package search

import (
	"strings"
	"sync"
	"unicode"

	"github.com/gohugoio/hugo/search/internal/snowball"
	"golang.org/x/text/unicode/norm"
)

const (
	normVersion   = "v1"
	maxTokenRunes = 64
)

// Analyzer normalizes, tokenizes, and stems text identically to the embedded JS client.
type Analyzer struct {
	lang      string
	algorithm string
	stemFn    snowball.StemFunc
	envPool   sync.Pool
	stemCache sync.Map // string -> string
}

// NewAnalyzer creates an Analyzer for the given BCP-47 language tag.
func NewAnalyzer(lang string) *Analyzer {
	alg, fn := snowball.Resolve(lang)
	a := &Analyzer{
		lang:      strings.ToLower(strings.TrimSpace(lang)),
		algorithm: alg,
		stemFn:    fn,
	}
	a.envPool.New = func() any {
		return snowball.NewEnv("")
	}
	return a
}

// Algorithm returns the resolved Snowball algorithm name, or "" if none.
func (a *Analyzer) Algorithm() string {
	return a.algorithm
}

// ID returns the analyzer compatibility identifier written into meta.json.
func (a *Analyzer) ID() string {
	if a.algorithm == "" {
		return "none:none:" + normVersion
	}
	return a.algorithm + ":" + snowball.Version + ":" + normVersion
}

// Stem stems a single already-normalized token.
func (a *Analyzer) Stem(word string) string {
	if a.stemFn == nil || word == "" {
		return word
	}
	if v, ok := a.stemCache.Load(word); ok {
		return v.(string)
	}
	env := a.envPool.Get().(*snowball.Env)
	env.SetCurrent(word)
	a.stemFn(env)
	stemmed := env.Current()
	a.envPool.Put(env)
	a.stemCache.Store(word, stemmed)
	return stemmed
}

// Tokenize normalizes, splits (with CJK/Thai bigrams), and stems text into index tokens.
func (a *Analyzer) Tokenize(text string) []string {
	if text == "" {
		return nil
	}
	normalized := normalizeText(text)
	var (
		tokens []string
		word   []rune
		cjk    []rune
	)

	flushWord := func() {
		if len(word) == 0 {
			return
		}
		// Trim leading/trailing apostrophes.
		start, end := 0, len(word)
		for start < end && word[start] == '\'' {
			start++
		}
		for end > start && word[end-1] == '\'' {
			end--
		}
		if end > start {
			if end-start > maxTokenRunes {
				end = start + maxTokenRunes
			}
			tokens = append(tokens, a.Stem(string(word[start:end])))
		}
		word = word[:0]
	}

	flushCJK := func() {
		n := len(cjk)
		if n == 0 {
			return
		}
		if n == 1 {
			tokens = append(tokens, string(cjk[0]))
		} else {
			var pair [2]rune
			for i := 0; i < n-1; i++ {
				pair[0], pair[1] = cjk[i], cjk[i+1]
				tokens = append(tokens, string(pair[:]))
			}
		}
		cjk = cjk[:0]
	}

	for _, r := range normalized {
		if isCJKOrThai(r) {
			flushWord()
			cjk = append(cjk, r)
			continue
		}
		flushCJK()
		if unicode.IsLetter(r) || unicode.IsDigit(r) {
			word = append(word, r)
		} else if (r == '\'' || r == '\u2019') && len(word) > 0 {
			word = append(word, '\'')
		} else {
			flushWord()
		}
	}
	flushWord()
	flushCJK()
	return tokens
}

// normalizeText applies locale-independent lowercase, NFD decomposition, and strips combining marks.
func normalizeText(s string) string {
	lower := strings.ToLower(s)
	nfd := norm.NFD.String(lower)
	var b strings.Builder
	b.Grow(len(nfd))
	for _, r := range nfd {
		if unicode.Is(unicode.Mn, r) {
			continue
		}
		b.WriteRune(r)
	}
	return b.String()
}

// isCJKOrThai matches Han, Hiragana, Katakana, Hangul, and Thai code point ranges.
// Kept identical to the range check in search/internal/client/search.js.
func isCJKOrThai(r rune) bool {
	return (r >= 0x4E00 && r <= 0x9FFF) || // CJK Unified Ideographs
		(r >= 0x3400 && r <= 0x4DBF) || // CJK Extension A
		(r >= 0x20000 && r <= 0x2A6DF) || // CJK Extension B
		(r >= 0xF900 && r <= 0xFAFF) || // CJK Compatibility Ideographs
		(r >= 0x3040 && r <= 0x309F) || // Hiragana
		(r >= 0x30A0 && r <= 0x30FF) || // Katakana
		(r >= 0xAC00 && r <= 0xD7AF) || // Hangul Syllables
		(r >= 0x1100 && r <= 0x11FF) || // Hangul Jamo
		(r >= 0x0E00 && r <= 0x0E7F) // Thai
}
