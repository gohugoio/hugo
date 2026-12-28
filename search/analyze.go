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
	"unicode/utf8"

	"github.com/gohugoio/hugo/search/internal/snowball"
	"golang.org/x/text/unicode/norm"
)

const (
	normVersion      = "v2"
	maxTokenRunes    = 64
	maxPoolStemCache = 4096

	// Cyrillic letters that decompose, but are never accented variants of another letter.
	nativeLettersCommon = "йїў"
)

// nativeLetters lists letters that would otherwise be folded to their base letter,
// but are separate letters in the given language.
// Any other accent is foreign to the languages listed here, so these are folded before stemming.
// The other stemmers depend on accents (e.g. French é), so there we need to fold after.
var nativeLetters = map[string]string{
	"danish":    "å",
	"english":   "",
	"estonian":  "õäöüšž",
	"finnish":   "åäö",
	"norwegian": "å",
	"swedish":   "åäö",
}

type stemmedWord struct {
	stem string

	// What an unaccented spelling of the same word stems to, if different from stem.
	alias string
}

// Analyzer normalizes, tokenizes, and stems text identically to the embedded JS client.
type Analyzer struct {
	lang          string
	algorithm     string
	stemFn        snowball.StemFunc
	nativeLetters string
	foldFirst     bool
	envPool       sync.Pool
	stemCache     sync.Map // string -> stemmedWord
	localStemPool sync.Pool
}

// NewAnalyzer creates an Analyzer for the given BCP-47 language tag.
func NewAnalyzer(lang string) *Analyzer {
	alg, fn := snowball.Resolve(lang)
	native, foldFirst := nativeLetters[alg]
	a := &Analyzer{
		lang:      strings.ToLower(strings.TrimSpace(lang)),
		algorithm: alg,
		stemFn:    fn,

		nativeLetters: nativeLettersCommon + native,
		foldFirst:     foldFirst,
	}
	a.envPool.New = func() any {
		return snowball.NewEnv("")
	}
	a.localStemPool.New = func() any {
		return make(map[string]string, 256)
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

// Stem stems and accent folds a single already-normalized token.
func (a *Analyzer) Stem(word string) string {
	return a.stemWord(word).stem
}

func (a *Analyzer) stemWord(word string) stemmedWord {
	if word == "" {
		return stemmedWord{}
	}
	if a.stemFn == nil {
		return stemmedWord{stem: a.fold(word)}
	}
	if v, ok := a.stemCache.Load(word); ok {
		return v.(stemmedWord)
	}
	folded := a.fold(word)
	var w stemmedWord
	if a.foldFirst || folded == word {
		w.stem = a.stemAndFold(folded)
	} else {
		w.stem = a.stemAndFold(word)
		if alias := a.stemAndFold(folded); alias != w.stem {
			w.alias = alias
		}
	}
	a.stemCache.Store(word, w)
	return w
}

func (a *Analyzer) stemAndFold(word string) string {
	env := a.envPool.Get().(*snowball.Env)
	defer a.envPool.Put(env)
	env.SetCurrent(word)
	a.stemFn(env)
	return a.fold(env.Current())
}

// Tokenize normalizes, splits (with CJK/Thai bigrams), and stems text into index tokens.
func (a *Analyzer) Tokenize(text string) []string {
	if text == "" {
		return nil
	}
	var tokens []string
	a.ForEachToken(text, func(tok string, _ int, extra bool) {
		if !extra {
			tokens = append(tokens, tok)
		}
	})
	return tokens
}

// ForEachToken normalizes, splits (with CJK/Thai bigrams), stems, and streams tokens to fn.
// It returns the number of positions used, which is one per word and one per CJK/Thai character.
//
// Tokens with extra set are only needed in the index:
//   - The last character in a CJK/Thai run, which is not the prefix of any bigram.
//   - What an unaccented spelling of the word stems to, in the same position as the word.
func (a *Analyzer) ForEachToken(text string, fn func(tok string, pos int, extra bool)) int {
	if text == "" {
		return 0
	}
	if isASCII(text) {
		return a.forEachTokenASCII(text, fn)
	}
	normalized := normalizeText(text)
	var (
		word []rune
		cjk  []rune
		pos  int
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
			w := a.stemWord(string(word[start:end]))
			fn(w.stem, pos, false)
			if w.alias != "" {
				fn(w.alias, pos, true)
			}
			pos++
		}
		word = word[:0]
	}

	flushCJK := func() {
		n := len(cjk)
		if n == 0 {
			return
		}
		if n == 1 {
			fn(string(cjk[0]), pos, false)
		} else {
			var pair [2]rune
			for i := 0; i < n-1; i++ {
				pair[0], pair[1] = cjk[i], cjk[i+1]
				fn(string(pair[:]), pos+i, false)
			}
			fn(string(cjk[n-1]), pos+n-1, true)
		}
		pos += n
		cjk = cjk[:0]
	}

	for _, r := range normalized {
		if isCJKOrThai(r) {
			flushWord()
			cjk = append(cjk, r)
			continue
		}
		flushCJK()
		if unicode.IsLetter(r) || unicode.IsNumber(r) || (len(word) > 0 && unicode.IsMark(r)) {
			word = append(word, r)
		} else if (r == '\'' || r == '\u2019') && len(word) > 0 {
			word = append(word, '\'')
		} else {
			flushWord()
		}
	}
	flushWord()
	flushCJK()
	return pos
}

func isASCII(s string) bool {
	for i := 0; i < len(s); i++ {
		if s[i] >= utf8.RuneSelf {
			return false
		}
	}
	return true
}

func (a *Analyzer) forEachTokenASCII(text string, fn func(tok string, pos int, extra bool)) int {
	local := a.localStemPool.Get().(map[string]string)
	defer a.localStemPool.Put(local)

	var buf [maxTokenRunes]byte
	n := 0
	pos := 0
	overflow := false

	flush := func() {
		if n == 0 {
			return
		}
		end := n
		if !overflow {
			for end > 0 && buf[end-1] == '\'' {
				end--
			}
		}
		if end > 0 {
			b := buf[:end]
			if stemmed, ok := local[string(b)]; ok {
				fn(stemmed, pos, false)
			} else {
				w := string(b)
				stemmed := a.Stem(w)
				if len(local) < maxPoolStemCache {
					local[w] = stemmed
				}
				fn(stemmed, pos, false)
			}
			pos++
		}
		n = 0
		overflow = false
	}

	for i := 0; i < len(text); i++ {
		c := text[i]
		if c >= 'A' && c <= 'Z' {
			c |= 0x20
		}
		if (c >= 'a' && c <= 'z') || (c >= '0' && c <= '9') {
			if n < maxTokenRunes {
				buf[n] = c
				n++
			} else {
				overflow = true
			}
		} else if c == '\'' && n > 0 {
			if n < maxTokenRunes {
				buf[n] = '\''
				n++
			} else {
				overflow = true
			}
		} else {
			flush()
		}
	}
	flush()
	return pos
}

// normalizeText applies locale-independent lowercase and NFC composition, and strips
// any remaining optional marks.
func normalizeText(s string) string {
	return stripMarks(norm.NFC.String(strings.ToLower(s)))
}

// fold strips accents from s, keeping the language's native letters.
func (a *Analyzer) fold(s string) string {
	if isASCII(s) {
		return s
	}
	var b strings.Builder
	b.Grow(len(s))
	for _, r := range s {
		if r < utf8.RuneSelf || strings.ContainsRune(a.nativeLetters, r) {
			b.WriteRune(r)
		} else {
			b.WriteString(stripMarks(norm.NFD.String(string(r))))
		}
	}
	return norm.NFC.String(b.String())
}

func stripMarks(s string) string {
	return strings.Map(func(r rune) rune {
		if isOptionalMark(r) {
			return -1
		}
		return r
	}, s)
}

// isOptionalMark matches accents and pointing that can be dropped without changing the
// letter, as opposed to e.g. Indic vowel signs and Japanese voicing marks.
// It also matches soft hyphens and zero-width joiners, but not zero-width non-joiners,
// which separate word parts in e.g. Persian.
// Kept identical to OPTIONAL_MARKS in search/internal/client/search.js.
func isOptionalMark(r rune) bool {
	return (r >= 0x0300 && r <= 0x036F) || // Combining Diacritical Marks
		(r >= 0x0591 && r <= 0x05BD) || r == 0x05BF || r == 0x05C1 || r == 0x05C2 || r == 0x05C4 || r == 0x05C5 || r == 0x05C7 || // Hebrew
		(r >= 0x064B && r <= 0x065F) || r == 0x0670 || // Arabic
		(r >= 0x20D0 && r <= 0x20F0) || // Combining marks for symbols
		r == 0x00AD || r == 0x200D || // Soft hyphen, zero-width joiner
		unicode.Is(unicode.Variation_Selector, r)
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
