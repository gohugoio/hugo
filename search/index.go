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
	"encoding/hex"
	"encoding/json"
	"fmt"
	"slices"
	"sort"
	"strings"
	"sync"

	"github.com/cespare/xxhash/v2"
)

const (
	FormatVersion         = 1
	inlineRecordsMaxCount = 500
	recordBucketSize      = 250
	inlineFacetsMaxBytes  = 16 * 1024
)

// PageInput holds the extracted fields of one Hugo page ready for indexing.
type PageInput struct {
	Key         string              // Stable content path key (determines radix order).
	URL         string              // RelPermalink.
	Title       string              // Page title.
	LinkTitle   string              // Page link title (used in breadcrumbs).
	Summary     string              // Plain text summary for display/indexing.
	Description string              // Page description.
	Keywords    []string            // Page keywords.
	Crumbs      []string            // Page ancestor hierarchy (e.g. ["Page", "RenderString"]).
	ContentHTML string              // Rendered HTML content (only needed when content field or fragments enabled).
	ExtraFields map[string]string   // Additional configured param fields.
	Facets      map[string][]string // Configured taxonomy/param facet values.
}

// IndexedPage holds the pre-tokenized records for a single page so incremental
// rebuilds in hugo server only re-tokenize modified pages.
type IndexedPage struct {
	Key     string
	URL     string
	Crumbs  []string
	Facets  map[string][]string
	Records []indexedRecord
}

type indexedRecord struct {
	anchor      string
	localCrumbs []string
	title       string
	snippet     string
	wordCount   int
	titleLen    int
	level       int // 0 = page-level, 1 = depth 1 heading, 2 = depth 2, 3+ = deeper
	terms       map[string]termOccurrence
}

type termOccurrence struct {
	fieldMask int
	tf        int
	positions []int
}

// IndexFile is one generated JSON file ready to publish under the site's search dir.
type IndexFile struct {
	Name string
	Data []byte
}

// IndexOutput is the full set of generated index files for a site/dimension.
type IndexOutput struct {
	Files []IndexFile
}

// FieldSchema orders the indexed fields and their weights deterministically.
type FieldSchema struct {
	Names   []string
	Weights []float64
	Index   map[string]int
}

func buildFieldSchema(cfg Config) FieldSchema {
	names := make([]string, 0, len(cfg.Fields)+1)
	for k, w := range cfg.Fields {
		if w > 0 {
			names = append(names, k)
		}
	}
	// Add an implicit "headings" boost field when indexing HTML content.
	if cfg.HasContentField() {
		if _, ok := cfg.Fields["headings"]; !ok {
			names = append(names, "headings")
		}
	}
	sort.Strings(names)
	// Put "title" first if present so bit 0 is predictable.
	if idx := slices.Index(names, "title"); idx > 0 {
		copy(names[1:idx+1], names[0:idx])
		names[0] = "title"
	}

	weights := make([]float64, len(names))
	index := make(map[string]int, len(names))
	for i, n := range names {
		w := cfg.Fields[n]
		if n == "headings" && w == 0 {
			w = 3.0
		}
		weights[i] = w
		index[n] = i
	}
	return FieldSchema{Names: names, Weights: weights, Index: index}
}

// IndexPage extracts and tokenizes a single PageInput into an IndexedPage.
// Safe to call concurrently across worker goroutines.
func IndexPage(cfg Config, analyzer *Analyzer, schema FieldSchema, in PageInput) *IndexedPage {
	ip := &IndexedPage{
		Key:    in.Key,
		URL:    in.URL,
		Crumbs: in.Crumbs,
		Facets: in.Facets,
	}

	addFieldTokens := func(rec *indexedRecord, fieldName, text string, pos *int) int {
		fieldIdx, ok := schema.Index[fieldName]
		if !ok || text == "" {
			return 0
		}
		bit := 1 << fieldIdx
		toks := analyzer.Tokenize(text)
		for _, tok := range toks {
			occ := rec.terms[tok]
			occ.fieldMask |= bit
			occ.tf++
			if cfg.Positions {
				occ.positions = append(occ.positions, *pos)
			}
			rec.terms[tok] = occ
			*pos++
		}
		rec.wordCount += len(toks)
		return len(toks)
	}

	parentCrumbsText := ""
	if len(in.Crumbs) > 1 {
		parentCrumbsText = strings.Join(in.Crumbs[:len(in.Crumbs)-1], " ")
	}

	newBaseRecord := func(anchor, title, snippet string, localCrumbs []string) indexedRecord {
		lvl := len(localCrumbs)
		if lvl > 3 {
			lvl = 3
		}
		return indexedRecord{
			anchor:      anchor,
			localCrumbs: localCrumbs,
			title:       title,
			snippet:     snippet,
			level:       lvl,
			terms:       make(map[string]termOccurrence),
		}
	}

	pageSnippet := makeSnippet(in.Summary, maxSnippetRunes)
	if pageSnippet == "" {
		pageSnippet = makeSnippet(in.Description, maxSnippetRunes)
	}

	var sections []ExtractedSection
	if cfg.HasContentField() || cfg.Fragments {
		sections = ExtractHTML(in.ContentHTML, cfg.Fragments)
	}

	if !cfg.Fragments || len(sections) == 0 {
		rec := newBaseRecord("", in.Title, pageSnippet, nil)
		pos := 0
		rec.titleLen = addFieldTokens(&rec, "title", in.Title, &pos)
		if in.LinkTitle != "" && in.LinkTitle != in.Title {
			addFieldTokens(&rec, "linktitle", in.LinkTitle, &pos)
		}
		if parentCrumbsText != "" {
			addFieldTokens(&rec, "headings", parentCrumbsText, &pos)
		}
		addFieldTokens(&rec, "summary", in.Summary, &pos)
		addFieldTokens(&rec, "description", in.Description, &pos)
		if len(in.Keywords) > 0 {
			addFieldTokens(&rec, "keywords", strings.Join(in.Keywords, " "), &pos)
		}
		for k, v := range in.ExtraFields {
			addFieldTokens(&rec, k, v, &pos)
		}
		if len(sections) > 0 {
			s := sections[0]
			addFieldTokens(&rec, "headings", s.Headings, &pos)
			addFieldTokens(&rec, "content", s.Body, &pos)
			if rec.snippet == "" {
				rec.snippet = makeSnippet(s.Body, maxSnippetRunes)
			}
		}
		if rec.wordCount > 0 {
			ip.Records = []indexedRecord{rec}
		}
		return ip
	}

	// Fragment mode: emit page intro record + one record per anchored section.
	var intro *ExtractedSection
	var subSections []ExtractedSection
	for i := range sections {
		if sections[i].Anchor == "" && intro == nil {
			intro = &sections[i]
		} else {
			subSections = append(subSections, sections[i])
		}
	}

	// Page-level intro record (receives page metadata + pre-heading intro body).
	// Avoid indexing auto-generated Summary into the intro record when full content
	// is split into fragments, since Summary spans across sub-sections.
	introSnip := ""
	if intro != nil {
		introSnip = makeSnippet(intro.Body, maxSnippetRunes)
	}
	if introSnip == "" {
		introSnip = pageSnippet
	}
	introRec := newBaseRecord("", in.Title, introSnip, nil)
	pos := 0
	introRec.titleLen = addFieldTokens(&introRec, "title", in.Title, &pos)
	if in.LinkTitle != "" && in.LinkTitle != in.Title {
		addFieldTokens(&introRec, "linktitle", in.LinkTitle, &pos)
	}
	if parentCrumbsText != "" {
		addFieldTokens(&introRec, "headings", parentCrumbsText, &pos)
	}
	if !cfg.HasContentField() {
		addFieldTokens(&introRec, "summary", in.Summary, &pos)
	}
	addFieldTokens(&introRec, "description", in.Description, &pos)
	if len(in.Keywords) > 0 {
		addFieldTokens(&introRec, "keywords", strings.Join(in.Keywords, " "), &pos)
	}
	for k, v := range in.ExtraFields {
		addFieldTokens(&introRec, k, v, &pos)
	}
	if intro != nil {
		addFieldTokens(&introRec, "headings", intro.Headings, &pos)
		addFieldTokens(&introRec, "content", intro.Body, &pos)
	}
	if introRec.wordCount > 0 {
		ip.Records = append(ip.Records, introRec)
	}

	// Sub-page anchored records.
	// Index the page title and enclosing section crumbs into headings so queries
	// combining page + sub-section (e.g. "RenderString display") match the fragment directly.
	for _, sec := range subSections {
		snip := makeSnippet(sec.Body, maxSnippetRunes)
		if snip == "" {
			snip = pageSnippet
		}
		rec := newBaseRecord(sec.Anchor, sec.Title, snip, sec.LocalCrumbs)
		rpos := 0
		rec.titleLen = addFieldTokens(&rec, "title", sec.Title, &rpos)
		if in.Title != "" && in.Title != sec.Title {
			addFieldTokens(&rec, "headings", in.Title, &rpos)
		}
		if len(sec.LocalCrumbs) > 1 {
			addFieldTokens(&rec, "headings", strings.Join(sec.LocalCrumbs[:len(sec.LocalCrumbs)-1], " "), &rpos)
		}
		addFieldTokens(&rec, "headings", sec.Headings, &rpos)
		addFieldTokens(&rec, "content", sec.Body, &rpos)
		if rec.wordCount > 0 {
			ip.Records = append(ip.Records, rec)
		}
	}

	return ip
}

// Store maintains per-page indexed state for a single site/dimension so
// incremental rebuilds only re-index modified pages.
type Store struct {
	mu          sync.Mutex
	cfg         Config
	lang        string
	analyzer    *Analyzer
	schema      FieldSchema
	pages       map[string]*IndexedPage
	lastWritten map[string]string // filename -> hex hash
}

// NewStore creates a Store for a single site/dimension.
func NewStore(cfg Config, lang string) *Store {
	return &Store{
		cfg:         cfg,
		lang:        lang,
		analyzer:    NewAnalyzer(lang),
		schema:      buildFieldSchema(cfg),
		pages:       make(map[string]*IndexedPage),
		lastWritten: make(map[string]string),
	}
}

func (s *Store) Analyzer() *Analyzer {
	return s.analyzer
}

func (s *Store) Schema() FieldSchema {
	return s.schema
}

func (s *Store) HasPage(key string) bool {
	s.mu.Lock()
	defer s.mu.Unlock()
	_, ok := s.pages[key]
	return ok
}

// NeedsUpdate reports whether key is absent from the store or its URL/crumbs changed.
func (s *Store) NeedsUpdate(key, url string, crumbs []string) bool {
	s.mu.Lock()
	defer s.mu.Unlock()
	p, ok := s.pages[key]
	if !ok {
		return true
	}
	return p.URL != url || !slices.Equal(p.Crumbs, crumbs)
}

func (s *Store) Keys() []string {
	s.mu.Lock()
	defer s.mu.Unlock()
	keys := make([]string, 0, len(s.pages))
	for k := range s.pages {
		keys = append(keys, k)
	}
	return keys
}

// ReplaceAll replaces all indexed pages (used on full builds).
func (s *Store) ReplaceAll(pages []*IndexedPage) {
	s.mu.Lock()
	defer s.mu.Unlock()
	m := make(map[string]*IndexedPage, len(pages))
	for _, p := range pages {
		if p != nil {
			m[p.Key] = p
		}
	}
	s.pages = m
}

// UpsertPages updates or removes pages incrementally (used on partial rebuilds).
func (s *Store) UpsertPages(updated []*IndexedPage, removedKeys []string) {
	s.mu.Lock()
	defer s.mu.Unlock()
	for _, k := range removedKeys {
		delete(s.pages, k)
	}
	for _, p := range updated {
		if p != nil {
			s.pages[p.Key] = p
		}
	}
}

// BuildOutput assembles meta.json and chunk/bucket files from the current Store state.
// If hashFiles is false (e.g. development environment), chunk filenames are sequential rather than hashed
// to avoid accumulating stale files on disk.
func (s *Store) BuildOutput(hashFiles bool) (IndexOutput, error) {
	s.mu.Lock()
	ordered := make([]*IndexedPage, 0, len(s.pages))
	for _, p := range s.pages {
		if len(p.Records) > 0 {
			ordered = append(ordered, p)
		}
	}
	s.mu.Unlock()

	// Sort by content key (matches radix content-tree walk order).
	sort.Slice(ordered, func(i, j int) bool {
		return ordered[i].Key < ordered[j].Key
	})

	return buildIndexOutput(s.cfg, s.lang, s.analyzer, s.schema, ordered, hashFiles)
}

// DiffFiles returns only files whose content changed since the last DiffFiles call,
// plus filenames that existed previously and should be removed.
func (s *Store) DiffFiles(out IndexOutput) (toWrite []IndexFile, toRemove []string) {
	s.mu.Lock()
	defer s.mu.Unlock()

	next := make(map[string]string, len(out.Files))
	for _, f := range out.Files {
		h := shortHash(f.Data)
		next[f.Name] = h
		if prev, ok := s.lastWritten[f.Name]; !ok || prev != h {
			toWrite = append(toWrite, f)
		}
	}
	for name := range s.lastWritten {
		if _, ok := next[name]; !ok {
			toRemove = append(toRemove, name)
		}
	}
	s.lastWritten = next
	return toWrite, toRemove
}

type chunkPayload struct {
	W []string `json:"w"`
	P [][]int  `json:"p"`
}

type metaPayload struct {
	V                int                         `json:"v"`
	Analyzer         string                      `json:"analyzer"`
	Lang             string                      `json:"lang"`
	Positions        bool                        `json:"positions"`
	AvgLen           float64                     `json:"avgLen"`
	Fields           []string                    `json:"fields"`
	Weights          []float64                   `json:"weights"`
	Pages            [][]any                     `json:"pages"`
	PageOffsets      []int                       `json:"pageOffsets,omitempty"`
	Lens             []int                       `json:"lens"`
	TitleLens        []int                       `json:"tlen,omitempty"`
	Levels           []int                       `json:"lvls,omitempty"`
	Records          [][]any                     `json:"records,omitempty"`
	RecordBuckets    []string                    `json:"recordBuckets,omitempty"`
	RecordBucketSize int                         `json:"recordBucketSize,omitempty"`
	Facets           map[string]map[string][]int `json:"facets,omitempty"`
	FacetsFile       string                      `json:"facetsFile,omitempty"`
	Chunks           [][3]string                 `json:"chunks,omitempty"`
	Inline           *chunkPayload               `json:"inline,omitempty"`
}

type posting struct {
	recID int
	occ   termOccurrence
}

func buildIndexOutput(cfg Config, lang string, analyzer *Analyzer, schema FieldSchema, pages []*IndexedPage, hashFiles bool) (IndexOutput, error) {
	var (
		metaPages   = make([][]any, len(pages))
		pageOffsets = make([]int, len(pages))
		lens        []int
		titleLens   []int
		levels      []int
		hasLevels   bool
		metaRecords [][]any
		totalWords  int
		hasMultiRec bool
		inverted    = make(map[string][]posting)
		rawFacets   = make(map[string]map[string][]int) // facet -> value -> []pageID
	)

	for pageID, p := range pages {
		crumbs := p.Crumbs
		if crumbs == nil {
			crumbs = []string{}
		}
		metaPages[pageID] = []any{p.URL, crumbs}
		pageOffsets[pageID] = len(metaRecords)
		if len(p.Records) != 1 {
			hasMultiRec = true
		}

		for facetName, vals := range p.Facets {
			if len(vals) == 0 {
				continue
			}
			fm := rawFacets[facetName]
			if fm == nil {
				fm = make(map[string][]int)
				rawFacets[facetName] = fm
			}
			for _, v := range vals {
				fm[v] = append(fm[v], pageID)
			}
		}

		for _, rec := range p.Records {
			recID := len(metaRecords)
			localCrumbs := rec.localCrumbs
			if localCrumbs == nil {
				localCrumbs = []string{}
			}
			metaRecords = append(metaRecords, []any{
				rec.anchor,
				localCrumbs,
				rec.title,
				rec.snippet,
			})
			lens = append(lens, rec.wordCount)
			titleLens = append(titleLens, rec.titleLen)
			levels = append(levels, rec.level)
			if rec.level > 0 {
				hasLevels = true
			}
			totalWords += rec.wordCount

			for term, occ := range rec.terms {
				inverted[term] = append(inverted[term], posting{recID: recID, occ: occ})
			}
		}
	}

	avgLen := 0.0
	if len(metaRecords) > 0 {
		avgLen = float64(totalWords) / float64(len(metaRecords))
	}

	// Delta-encode facet page ID lists.
	var encodedFacets map[string]map[string][]int
	if len(rawFacets) > 0 {
		encodedFacets = make(map[string]map[string][]int, len(rawFacets))
		for facetName, vm := range rawFacets {
			evm := make(map[string][]int, len(vm))
			for val, ids := range vm {
				deltas := make([]int, len(ids))
				prev := 0
				for i, id := range ids {
					deltas[i] = id - prev
					prev = id
				}
				evm[val] = deltas
			}
			encodedFacets[facetName] = evm
		}
	}

	// Sort vocabulary and encode flat postings per word.
	vocab := make([]string, 0, len(inverted))
	for w := range inverted {
		vocab = append(vocab, w)
	}
	sort.Strings(vocab)

	flatPostings := make([][]int, len(vocab))
	approxBytes := 0
	for i, w := range vocab {
		ps := inverted[w]
		var flat []int
		if cfg.Positions {
			flat = make([]int, 0, len(ps)*4)
		} else {
			flat = make([]int, 0, len(ps)*3)
		}
		prevRec := 0
		for _, p := range ps {
			recDelta := p.recID - prevRec
			prevRec = p.recID
			if cfg.Positions {
				flat = append(flat, recDelta, p.occ.fieldMask, len(p.occ.positions))
				prevPos := 0
				for _, pos := range p.occ.positions {
					flat = append(flat, pos-prevPos)
					prevPos = pos
				}
			} else {
				flat = append(flat, recDelta, p.occ.fieldMask, p.occ.tf)
			}
		}
		flatPostings[i] = flat
		approxBytes += len(w) + 4 + len(flat)*3
	}

	if lens == nil {
		lens = []int{}
	}
	meta := metaPayload{
		V:         FormatVersion,
		Analyzer:  analyzer.ID(),
		Lang:      lang,
		Positions: cfg.Positions,
		AvgLen:    avgLen,
		Fields:    schema.Names,
		Weights:   schema.Weights,
		Pages:     metaPages,
		Lens:      lens,
		TitleLens: titleLens,
	}
	if hasLevels {
		meta.Levels = levels
	}
	if hasMultiRec {
		meta.PageOffsets = pageOffsets
	}

	var files []IndexFile

	// Records: inline when small, bucketed when large.
	if len(metaRecords) <= inlineRecordsMaxCount {
		meta.Records = metaRecords
	} else {
		meta.RecordBucketSize = recordBucketSize
		for bIdx, start := 0, 0; start < len(metaRecords); bIdx, start = bIdx+1, start+recordBucketSize {
			end := min(start+recordBucketSize, len(metaRecords))
			data, err := json.Marshal(metaRecords[start:end])
			if err != nil {
				return IndexOutput{}, err
			}
			name := fileName("r", bIdx, data, hashFiles)
			meta.RecordBuckets = append(meta.RecordBuckets, name)
			files = append(files, IndexFile{Name: name, Data: data})
		}
	}

	// Facets: inline when small, external file when large.
	if len(encodedFacets) > 0 {
		fdata, err := json.Marshal(encodedFacets)
		if err != nil {
			return IndexOutput{}, err
		}
		if len(fdata) <= inlineFacetsMaxBytes {
			meta.Facets = encodedFacets
		} else {
			name := fileName("f", 0, fdata, hashFiles)
			meta.FacetsFile = name
			files = append(files, IndexFile{Name: name, Data: fdata})
		}
	}

	// Word index: inline when small, split into alphabetical chunks when large.
	if len(vocab) == 0 {
		meta.Inline = &chunkPayload{W: []string{}, P: [][]int{}}
	} else if approxBytes <= cfg.ChunkSize {
		meta.Inline = &chunkPayload{W: vocab, P: flatPostings}
	} else {
		chunkStart := 0
		chunkBytes := 0
		chunkIdx := 0
		emitChunk := func(end int) error {
			cp := chunkPayload{
				W: vocab[chunkStart:end],
				P: flatPostings[chunkStart:end],
			}
			data, err := json.Marshal(cp)
			if err != nil {
				return err
			}
			name := fileName("c", chunkIdx, data, hashFiles)
			meta.Chunks = append(meta.Chunks, [3]string{vocab[chunkStart], vocab[end-1], name})
			files = append(files, IndexFile{Name: name, Data: data})
			chunkIdx++
			return nil
		}
		for i, w := range vocab {
			wBytes := len(w) + 4 + len(flatPostings[i])*3
			if i > chunkStart && chunkBytes+wBytes > cfg.ChunkSize {
				if err := emitChunk(i); err != nil {
					return IndexOutput{}, err
				}
				chunkStart = i
				chunkBytes = 0
			}
			chunkBytes += wBytes
		}
		if chunkStart < len(vocab) {
			if err := emitChunk(len(vocab)); err != nil {
				return IndexOutput{}, err
			}
		}
	}

	metaData, err := json.Marshal(meta)
	if err != nil {
		return IndexOutput{}, err
	}
	files = append(files, IndexFile{Name: "meta.json", Data: metaData})

	return IndexOutput{Files: files}, nil
}

func fileName(prefix string, idx int, data []byte, hashFiles bool) string {
	if hashFiles {
		return fmt.Sprintf("%s_%s.json", prefix, shortHash(data))
	}
	return fmt.Sprintf("%s_%d.json", prefix, idx)
}

func shortHash(b []byte) string {
	var sum [8]byte
	h := xxhash.Sum64(b)
	for i := range 8 {
		sum[7-i] = byte(h >> (i * 8))
	}
	return hex.EncodeToString(sum[:5]) // 10 hex chars
}
