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
	"embed"
	"encoding/json"
	"fmt"
	"strings"
)

//go:embed internal/client/search.js internal/client/snowball/*.js
var clientFS embed.FS

// BuildClientJS assembles a self-contained ES module for the given language and
// default index base URL (e.g. "/_search/", "/de/_search/").
func BuildClientJS(lang, defaultBase string) (string, error) {
	analyzer := NewAnalyzer(lang)
	alg := analyzer.Algorithm()

	engineBytes, err := clientFS.ReadFile("internal/client/search.js")
	if err != nil {
		return "", err
	}

	var b strings.Builder
	b.Grow(len(engineBytes) + 32*1024)

	analyzerJSON, _ := json.Marshal(analyzer.ID())
	baseJSON, _ := json.Marshal(defaultBase)
	nativeLettersJSON, _ := json.Marshal(analyzer.nativeLetters)

	fmt.Fprintf(&b, "const ANALYZER_ID = %s;\n", analyzerJSON)
	fmt.Fprintf(&b, "const DEFAULT_BASE = %s;\n", baseJSON)
	fmt.Fprintf(&b, "const NATIVE_LETTERS = %s;\n", nativeLettersJSON)
	fmt.Fprintf(&b, "const FOLD_FIRST = %t;\n\n", analyzer.foldFirst)

	if alg == "" {
		b.WriteString("class Stemmer { stem(w) { return w; } }\n\n")
	} else {
		baseBytes, err := clientFS.ReadFile("internal/client/snowball/base-stemmer.js")
		if err != nil {
			return "", err
		}
		stemBytes, err := clientFS.ReadFile("internal/client/snowball/" + alg + ".js")
		if err != nil {
			return "", err
		}

		// Inline BaseStemmer and the language stemmer into one self-contained ES module.
		baseSrc := strings.Replace(string(baseBytes), "export default class BaseStemmer", "class BaseStemmer", 1)
		stemSrc := string(stemBytes)
		stemSrc = strings.Replace(stemSrc, "import B from './base-stemmer.js'", "", 1)
		stemSrc = strings.Replace(stemSrc, "export default class extends B", "class Stemmer extends BaseStemmer", 1)

		b.WriteString(baseSrc)
		b.WriteByte('\n')
		b.WriteString(stemSrc)
		b.WriteByte('\n')
	}

	b.Write(engineBytes)
	return b.String(), nil
}
