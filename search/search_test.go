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

package search_test

import (
	"encoding/json"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"

	qt "github.com/frankban/quicktest"
	"github.com/gohugoio/hugo/search"
)

func TestAnalyzer(t *testing.T) {
	c := qt.New(t)

	en := search.NewAnalyzer("en-US")
	c.Assert(en.Algorithm(), qt.Equals, "english")
	c.Assert(en.ID(), qt.Equals, "english:snowball-3.1.0:v2")

	// Snowball 3.1.0 edge cases, diacritics, apostrophes, compounds, Turkish I.
	cases := []struct {
		in   string
		want []string
	}{
		{"added organization paste university", []string{"add", "organiz", "paste", "universiti"}},
		{"internal internally interval skis", []string{"internal", "internal", "interval", "ski"}},
		{"café CRÈME brûlée Ålesund", []string{"cafe", "creme", "brule", "alesund"}},
		{"Hugo's Templates.Inner server-side", []string{"hugo", "templat", "inner", "server", "side"}},
		{"IMAGE Processing", []string{"imag", "process"}},
		{"日本語検索", []string{"日本", "本語", "語検", "検索"}},
		{"日", []string{"日"}},
		{"Hugo日本語", []string{"hugo", "日本", "本語"}},
	}
	for _, tc := range cases {
		c.Assert(en.Tokenize(tc.in), qt.DeepEquals, tc.want, qt.Commentf("input: %q", tc.in))
	}

	nb := search.NewAnalyzer("nb")
	c.Assert(nb.Algorithm(), qt.Equals, "norwegian")

	ja := search.NewAnalyzer("ja")
	c.Assert(ja.Algorithm(), qt.Equals, "")
	c.Assert(ja.ID(), qt.Equals, "none:none:v2")
	c.Assert(ja.Tokenize("日本語"), qt.DeepEquals, []string{"日本", "本語"})
}

// See issue 15871.
func TestAnalyzerNativeLetters(t *testing.T) {
	c := qt.New(t)

	samples := []struct {
		lang string
		in   string
		want []string
	}{
		{"nb", "på Å idé kafé Malmö", []string{"på", "å", "ide", "kaf", "malmo"}},
		{"da", "på æø", []string{"på", "æø"}},
		{"sv", "Malmö på idé", []string{"malmö", "på", "ide"}},
		{"sv", "Malmo\u0308", []string{"malmö"}},
		{"fi", "pää", []string{"pää"}},
		{"de", "Häuser Haus", []string{"haus", "haus"}},
		{"fr", "générée générer", []string{"gener", "gener"}},
		{"ru", "мой ёлка елка", []string{"мо", "елк", "елк"}},
		{"ko", "한국어", []string{"한국", "국어"}},
		{"ja", "ガイド カイト", []string{"ガイ", "イド", "カイ", "イト"}},
		{"ja", "カ\u3099イド", []string{"ガイ", "イド"}},
		{"en", "280 m² 6½ Ⅳ", []string{"280", "m²", "6½", "ⅳ"}},
		{"ja", "葛\U000E0100飾", []string{"葛飾"}},
		{"xx", "हिन्दी", []string{"हिन्दी"}},
		{"xx", "क्\u200dष", []string{"क्ष"}},
		{"xx", "می\u200cخواهم", []string{"می", "خواهم"}},
		{"de", "Donau\u00addampf\u00adschiff", []string{"donaudampfschiff"}},
		{"xx", "é İ שָׁלוֹם مُحَمَّد 1\ufe0f\u20e3", []string{"e", "i", "שלום", "محمد", "1"}},
	}

	for _, tc := range samples {
		c.Check(search.NewAnalyzer(tc.lang).Tokenize(tc.in), qt.DeepEquals, tc.want, qt.Commentf("%s: %q", tc.lang, tc.in))
	}

	nodeBin, err := exec.LookPath("node")
	if err != nil {
		t.Skip("node not installed")
	}
	dir := t.TempDir()
	var js strings.Builder
	js.WriteString("import assert from 'node:assert/strict';\n")
	for i, tc := range samples {
		client, err := search.BuildClientJS(tc.lang, "/")
		c.Assert(err, qt.IsNil)
		name := fmt.Sprintf("client%d.mjs", i)
		c.Assert(os.WriteFile(filepath.Join(dir, name), []byte(client), 0o644), qt.IsNil)
		in, _ := json.Marshal(tc.in)
		want, _ := json.Marshal(tc.want)
		fmt.Fprintf(&js, "assert.deepEqual((await import('./%s')).createSearch().tokenize(%s), %s);\n", name, in, want)
	}
	main := filepath.Join(dir, "main.mjs")
	c.Assert(os.WriteFile(main, []byte(js.String()), 0o644), qt.IsNil)
	out, err := exec.Command(nodeBin, main).CombinedOutput()
	c.Assert(err, qt.IsNil, qt.Commentf("%s", out))
}

func TestExtractHTMLFragments(t *testing.T) {
	c := qt.New(t)

	htmlStr := `
<p>Renders markup to HTML.</p><p>Second paragraph.</p>
<script>const ignored = "secret";</script>
<style>.ignored { color: red; }</style>
<h2 id="options">Options</h2>
<p>Configure rendering options.</p>
<dl>
  <dt id="display">display</dt>
  <dd>Valid values are block and inline.</dd>
  <dt id="markup">markup</dt>
  <dd>The markup format to render.</dd>
</dl>
`

	// Page-level mode.
	pageSecs := search.ExtractHTML(htmlStr, false)
	c.Assert(pageSecs, qt.HasLen, 1)
	c.Assert(pageSecs[0].Anchor, qt.Equals, "")
	c.Assert(pageSecs[0].Headings, qt.DeepEquals, []string{"Options", "display", "markup"})
	c.Assert(pageSecs[0].Body, qt.Contains, "Renders markup to HTML. Second paragraph.")
	c.Assert(pageSecs[0].Body, qt.Contains, "Valid values are block and inline.")
	c.Assert(pageSecs[0].Body, qt.Not(qt.Contains), "secret")
	c.Assert(pageSecs[0].Body, qt.Not(qt.Contains), "color: red")

	// Fragment mode.
	fragSecs := search.ExtractHTML(htmlStr, true)
	c.Assert(fragSecs, qt.HasLen, 4)

	c.Assert(fragSecs[0].Anchor, qt.Equals, "")
	c.Assert(fragSecs[0].Body, qt.Equals, "Renders markup to HTML. Second paragraph.")

	c.Assert(fragSecs[1].Anchor, qt.Equals, "options")
	c.Assert(fragSecs[1].Title, qt.Equals, "Options")
	c.Assert(fragSecs[1].LocalCrumbs, qt.DeepEquals, []string{"Options"})
	c.Assert(fragSecs[1].Body, qt.Equals, "Configure rendering options.")

	c.Assert(fragSecs[2].Anchor, qt.Equals, "display")
	c.Assert(fragSecs[2].Title, qt.Equals, "display")
	c.Assert(fragSecs[2].LocalCrumbs, qt.DeepEquals, []string{"Options", "display"})
	c.Assert(fragSecs[2].Body, qt.Equals, "Valid values are block and inline.")

	c.Assert(fragSecs[3].Anchor, qt.Equals, "markup")
	c.Assert(fragSecs[3].Title, qt.Equals, "markup")
	c.Assert(fragSecs[3].LocalCrumbs, qt.DeepEquals, []string{"Options", "markup"})
	c.Assert(fragSecs[3].Body, qt.Equals, "The markup format to render.")
}

// See issue 15931.
func TestExtractTextSkipsNonContentElements(t *testing.T) {
	c := qt.New(t)

	c.Assert(search.ExtractText(`<p>Ordinary <svg><title>wsvg</title></svg> <noscript>wnoscript</noscript> <template>wtemplate</template> text.</p>`),
		qt.Equals, "Ordinary text.")
	c.Assert(search.ExtractText(`<h2>Heading</h2><p>Fish &amp; chips</p><script>wscript</script><style>wstyle</style>`),
		qt.Equals, "Heading Fish & chips")
	c.Assert(search.ExtractText(`<svg><svg>wnested</svg></svg>After`), qt.Equals, "After")
}

func TestBuildClientJSAllLanguages(t *testing.T) {
	c := qt.New(t)

	for _, lang := range []string{"en", "de", "fr", "nb", "sv", "es", "ar", "ru", "tr", "sr", "ja", "zh"} {
		src, err := search.BuildClientJS(lang, "/_search/")
		c.Assert(err, qt.IsNil, qt.Commentf("lang=%s", lang))
		c.Assert(src, qt.Contains, "export function createSearch")
		c.Assert(src, qt.Not(qt.Contains), "import B from")
	}
}

func TestIncrementalStoreAndDiff(t *testing.T) {
	c := qt.New(t)

	cfg := search.DefaultConfig()
	cfg.Enable = true
	cfg.ChunkSize = 64 // Force multiple chunks.

	store := search.NewStore(cfg, "en")
	p1 := search.IndexPage(cfg, store.Analyzer(), store.Schema(), search.PageInput{
		Key:         "/docs/alpha",
		URL:         "/docs/alpha/",
		Title:       "Alpha templates",
		ContentHTML: "<p>Templates and shortcodes for Hugo.</p>",
	})
	p2 := search.IndexPage(cfg, store.Analyzer(), store.Schema(), search.PageInput{
		Key:         "/docs/zeta",
		URL:         "/docs/zeta/",
		Title:       "Zeta deployment",
		ContentHTML: "<p>Deploy static sites anywhere.</p>",
	})
	store.ReplaceAll([]*search.IndexedPage{p1, p2})

	out1, err := store.BuildOutput(true)
	c.Assert(err, qt.IsNil)
	toWrite1, toRemove1 := store.DiffFiles(out1)
	c.Assert(len(toWrite1), qt.Equals, len(out1.Files))
	c.Assert(toRemove1, qt.HasLen, 0)

	// Rebuilding without changes produces zero files to write or remove.
	out2, err := store.BuildOutput(true)
	c.Assert(err, qt.IsNil)
	toWrite2, toRemove2 := store.DiffFiles(out2)
	c.Assert(toWrite2, qt.HasLen, 0)
	c.Assert(toRemove2, qt.HasLen, 0)

	// Removing p2 removes obsolete chunk files and updates meta.json.
	store.UpsertPages(nil, []string{"/docs/zeta"})
	out3, err := store.BuildOutput(true)
	c.Assert(err, qt.IsNil)
	toWrite3, toRemove3 := store.DiffFiles(out3)
	c.Assert(len(toWrite3) > 0, qt.IsTrue)
	c.Assert(len(toRemove3) > 0, qt.IsTrue)
}

func TestGoJSParityAndSearch(t *testing.T) {
	nodeBin, err := exec.LookPath("node")
	if err != nil {
		t.Skip("node not installed")
	}
	c := qt.New(t)

	// Build a realistic index with fragments, facets, and forced chunking.
	cfg := search.DefaultConfig()
	cfg.Enable = true
	cfg.Fragments = true
	cfg.Facets = []string{"tags"}
	cfg.ChunkSize = 128 // Force chunked index files.

	store := search.NewStore(cfg, "en")
	pages := []search.PageInput{
		{
			Key:         "/methods/page/renderstring",
			URL:         "/methods/page/renderstring/",
			Title:       "RenderString",
			LinkTitle:   "RenderString",
			Crumbs:      []string{"Page", "RenderString"},
			Description: "Renders markup to HTML.",
			Facets:      map[string][]string{"tags": {"methods", "markdown"}},
			ContentHTML: `
<p>Renders markup to HTML.</p>
<h2 id="options">Options</h2>
<p>Configure rendering options.</p>
<dl>
  <dt id="display">display</dt>
  <dd>Valid values are block and inline.</dd>
</dl>`,
		},
		{
			Key:         "/templates/shortcodes",
			URL:         "/templates/shortcodes/",
			Title:       "Shortcodes",
			LinkTitle:   "Shortcodes",
			Crumbs:      []string{"Templates", "Shortcodes"},
			Description: "Reusable snippets for café & crème brûlée.",
			Facets:      map[string][]string{"tags": {"templates"}},
			ContentHTML: `<p>Hugo's shortcodes embed dynamic templates inside Markdown. Also supports 日本語検索.</p>`,
		},
	}

	var indexed []*search.IndexedPage
	for _, p := range pages {
		indexed = append(indexed, search.IndexPage(cfg, store.Analyzer(), store.Schema(), p))
	}
	store.ReplaceAll(indexed)

	out, err := store.BuildOutput(true)
	c.Assert(err, qt.IsNil)

	tmpDir := t.TempDir()
	for _, f := range out.Files {
		c.Assert(os.WriteFile(filepath.Join(tmpDir, f.Name), f.Data, 0o644), qt.IsNil)
	}

	clientJS, err := search.BuildClientJS("en", "/_search/")
	c.Assert(err, qt.IsNil)
	c.Assert(os.WriteFile(filepath.Join(tmpDir, "client.mjs"), []byte(clientJS), 0o644), qt.IsNil)

	// Verify Go vs JS tokenizer parity on tricky inputs.
	paritySamples := []string{
		"added organization paste university",
		"internal internally interval skis",
		"café CRÈME brûlée Ålesund",
		"Hugo's Templates.Inner server-side",
		"IMAGE Processing",
		"日本語検索",
		"Hugo日本語",
	}
	expectedTokens := make(map[string][]string, len(paritySamples))
	for _, s := range paritySamples {
		expectedTokens[s] = store.Analyzer().Tokenize(s)
	}
	expectedJSON, _ := json.Marshal(expectedTokens)

	runner := `
import assert from 'node:assert/strict';
import { readFileSync } from 'node:fs';
import { join } from 'node:path';
import { createSearch, IndexCompatibilityError } from './client.mjs';

const dir = process.argv[2];
const expectedTokens = JSON.parse(process.argv[3]);

const s = createSearch({
	fetchJSON: async (p) => JSON.parse(readFileSync(join(dir, p), 'utf8')),
});
await s.init();

// 1. Go <-> JS tokenizer parity.
for (const [input, want] of Object.entries(expectedTokens)) {
	assert.deepEqual(s.tokenize(input), want, 'tokenize mismatch for ' + input);
}

// 2. Fragment search ("display" -> Page > RenderString > Options > display).
const r1 = await s.search('display');
assert.equal(r1.total, 1);
assert.equal(r1.results[0].url, '/methods/page/renderstring/#display');
assert.deepEqual(r1.results[0].hierarchy, ['Page', 'RenderString', 'Options', 'display']);
assert.match(r1.results[0].snippet, /block and inline/);

// 3. Exact phrase search.
const rPhraseOk = await s.search('"block and inline"');
assert.equal(rPhraseOk.total, 1);
assert.equal(rPhraseOk.results[0].anchor, 'display');

const rPhraseBad = await s.search('"inline and block"');
assert.equal(rPhraseBad.total, 0);

// 4. Diacritic-insensitive + apostrophe + prefix matching.
const rCafe = await s.search('cafe creme');
assert.equal(rCafe.total, 1);
assert.equal(rCafe.results[0].url, '/templates/shortcodes/');

const rPrefix = await s.search('shortc');
assert.equal(rPrefix.total, 1);

// 5. CJK bigram search.
const rCJK = await s.search('日本語検索');
assert.equal(rCJK.total, 1);
assert.equal(rCJK.results[0].url, '/templates/shortcodes/');

// 6. Edit-distance-1 typo fallback.
const rTypo = await s.search('shrotcodes');
assert.equal(rTypo.total, 1);
assert.equal(rTypo.results[0].url, '/templates/shortcodes/');

// 7. Facet counts & filtering.
const f = await s.filters();
assert.equal(f.tags.templates, 1);
assert.equal(f.tags.markdown, 1);

const rFiltered = await s.search('markdown', { filters: { tags: ['templates'] } });
assert.equal(rFiltered.total, 1);
assert.equal(rFiltered.results[0].url, '/templates/shortcodes/');

// 8. groupByPage.
const rGrouped = await s.search('markup', { groupByPage: true });
assert.equal(rGrouped.results.length, 1);
assert.equal(rGrouped.results[0].url, '/methods/page/renderstring/');

// 9. Compatibility check rejects wrong format version.
const bad = createSearch({ fetchJSON: async () => ({ v: 999, analyzer: 'x' }) });
await assert.rejects(bad.init(), IndexCompatibilityError);
`
	c.Assert(os.WriteFile(filepath.Join(tmpDir, "run.mjs"), []byte(runner), 0o644), qt.IsNil)

	cmd := exec.Command(nodeBin, filepath.Join(tmpDir, "run.mjs"), tmpDir, string(expectedJSON))
	cmdOut, err := cmd.CombinedOutput()
	c.Assert(err, qt.IsNil, qt.Commentf("node output:\n%s", string(cmdOut)))
}

// See issue 15893.
func TestStripExcluded(t *testing.T) {
	c := qt.New(t)

	for _, test := range []struct {
		selector, in, expect string
	}{
		{"pre", `a<pre>x</pre>b`, `a b`},
		{"pre", `<p>a</p>`, `<p>a</p>`},
		{"pre", `<PRE>x</PRE>b`, ` b`},
		{"span", `a<span>x<span>y</span>z</span>b`, `ab`},
		{".x", `<div class="a x b">c<div>d</div>e</div>f`, ` f`},
		{".x", `<div class="xy">c</div>`, `<div class="xy">c</div>`},
		{"div.x", `<p class="x">c</p>`, `<p class="x">c</p>`},
		{".x.y", `<b class=x>c</b><b class="y x">d</b>`, `<b class=x>c</b>`},
		{"#x", `<b id=x>c</b>d`, `d`},
		{"[data-x]", `<b DATA-X>c</b>d`, `d`},
		{"[data-x]", `<b title="data-x">c</b>d`, `<b title="data-x">c</b>d`},
		{"[data-x=y]", `<b data-x="y">c</b><b data-x="z">d</b>`, `<b data-x="z">d</b>`},
		{`b[ data-x = "y z" ]`, `<b data-x="y z">c</b>d`, `d`},
		{`[data-x='']`, `<b data-x>c</b><b data-x=y>d</b>`, `<b data-x=y>d</b>`},
		// Void, self-closing and raw text elements.
		{".x", `<p>a<br class=x>b<img class="x"/>c</p>`, `<p>abc</p>`},
		{".x", `<div class=x>a<br>b<script>"</div>"</script></div>c`, ` c`},
		{".x", `<!-- <b class=x> -->a`, `<!-- <b class=x> -->a`},
		// Omitted and missing end tags.
		{".x", `<p class=x>a<p>b`, ` <p>b`},
		{".x", `<ul><li class=x><p>a<li>b</ul>c`, `<ul> <li>b</ul>c`},
		{".x", `<ul><li class=x>a<ul><li>b</ul><li>c</ul>`, `<ul> <li>c</ul>`},
		{".x", `<table><tr><td class=x>a<td>b<tr><td>c</table>`, `<table><tr> <td>b<tr><td>c</table>`},
		{".x", `<div><b class=x>a</div>b`, `<div></div>b`},
		{".x", `<p class=x>a<p class=x>b<p>c`, `  <p>c`},
		{".x", `a<div class=x>b</p>c`, `a `},
		{".x", `<p title="a`, `<p title="a`},
		{".x", `<select><option class=x>a<option>b</select>`, `<select><option>b</select>`},
		{".x", `<select><optgroup class=x><option>a<optgroup><option>b</select>`, `<select><optgroup><option>b</select>`},
		{".x", `<ruby>a<rp class=x>(<rt>b<rp class=x>)</ruby>`, `<ruby>a<rt>b</ruby>`},
	} {
		cfg := search.DefaultConfig()
		cfg.ExcludeSelectors = []string{test.selector}
		c.Assert(cfg.InitConfig(nil, nil, nil), qt.IsNil)
		c.Assert(cfg.StripExcluded(test.in), qt.Equals, test.expect, qt.Commentf("%s: %s", test.selector, test.in))
	}

	for _, s := range []string{"", " ", "*", "a b", "a > b", "a,b", "a:hover", ".", "#", "[a", "[a^=b]", "[a=b c]", ".1a", "a/b"} {
		cfg := search.DefaultConfig()
		cfg.ExcludeSelectors = []string{s}
		c.Assert(cfg.InitConfig(nil, nil, nil), qt.ErrorMatches, `invalid search\.excludeSelectors\[0\]: (empty|unsupported) selector.*`, qt.Commentf(s))
	}
}

func BenchmarkStripExcluded(b *testing.B) {
	cfg := search.DefaultConfig()
	cfg.ExcludeSelectors = append(cfg.ExcludeSelectors, "pre", ".foo")
	if err := cfg.InitConfig(nil, nil, nil); err != nil {
		b.Fatal(err)
	}
	s := strings.Repeat(`<p>Some <a href="/foo" class="bar">text</a>.</p><div class="highlight"><code><span style="display:flex"><span style="color:#a6e22e">x</span></span></code></div>`, 100)
	b.SetBytes(int64(len(s)))
	b.ReportAllocs()
	for b.Loop() {
		cfg.StripExcluded(s)
	}
}
