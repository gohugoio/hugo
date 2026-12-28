// Hugo native search client core (ES module, zero Intl/DOM dependencies).
// Prepended at build time with Stemmer, ANALYZER_ID, DEFAULT_BASE, NATIVE_LETTERS, and FOLD_FIRST.

export const FORMAT_VERSION = 1;
export const ANALYZER = ANALYZER_ID;

export class IndexCompatibilityError extends Error {
	constructor(message) {
		super(message);
		this.name = 'IndexCompatibilityError';
	}
}

const MAX_TOKEN_RUNES = 64;
const LETTER_OR_DIGIT = /^[\p{L}\p{N}]$/u;
const MARK = /^\p{M}$/u;
// Kept identical to isOptionalMark in search/analyze.go.
const OPTIONAL_MARKS =
	/[\u0300-\u036f\u0591-\u05bd\u05bf\u05c1\u05c2\u05c4\u05c5\u05c7\u064b-\u065f\u0670\u20d0-\u20f0\u00ad\u200d\p{Variation_Selector}]/gu;

function isCJKOrThai(cp) {
	return (
		(cp >= 0x4e00 && cp <= 0x9fff) ||
		(cp >= 0x3400 && cp <= 0x4dbf) ||
		(cp >= 0x20000 && cp <= 0x2a6df) ||
		(cp >= 0xf900 && cp <= 0xfaff) ||
		(cp >= 0x3040 && cp <= 0x309f) ||
		(cp >= 0x30a0 && cp <= 0x30ff) ||
		(cp >= 0xac00 && cp <= 0xd7af) ||
		(cp >= 0x1100 && cp <= 0x11ff) ||
		(cp >= 0x0e00 && cp <= 0x0e7f)
	);
}

function compose(text) {
	return text.toLowerCase().normalize('NFC').replace(OPTIONAL_MARKS, '');
}

function fold(text) {
	let out = '';
	for (const ch of text) {
		out += NATIVE_LETTERS.includes(ch) ? ch : ch.normalize('NFD').replace(OPTIONAL_MARKS, '');
	}
	return out.normalize('NFC');
}

export function normalize(text) {
	return fold(compose(text));
}

function createTokenizer(stemmer) {
	// Token positions, one per word and one per CJK/Thai character, are appended to positions if set.
	// The unstemmed words are added to unstemmed, keyed by token, if set.
	return function tokenize(text, positions, unstemmed) {
		if (!text) return [];
		const s = compose(text);
		const tokens = [];
		let word = [];
		let cjk = [];
		let pos = 0;

		const push = (token, p) => {
			tokens.push(token);
			positions?.push(p);
		};

		const flushWord = () => {
			if (!word.length) return;
			let start = 0;
			let end = word.length;
			while (start < end && word[start] === "'") start++;
			while (end > start && word[end - 1] === "'") end--;
			if (end > start) {
				if (end - start > MAX_TOKEN_RUNES) end = start + MAX_TOKEN_RUNES;
				const w = word.slice(start, end).join('');
				const folded = fold(w);
				const token = fold(stemmer.stem(FOLD_FIRST ? folded : w));
				push(token, pos++);
				if (unstemmed) {
					if (!unstemmed.has(token)) unstemmed.set(token, []);
					unstemmed.get(token).push(folded);
				}
			}
			word = [];
		};

		const flushCJK = () => {
			const n = cjk.length;
			if (!n) return;
			if (n === 1) {
				push(cjk[0], pos);
			} else {
				for (let i = 0; i < n - 1; i++) push(cjk[i] + cjk[i + 1], pos + i);
			}
			pos += n;
			cjk = [];
		};

		for (const ch of s) {
			const cp = ch.codePointAt(0);
			if (isCJKOrThai(cp)) {
				flushWord();
				cjk.push(ch);
				continue;
			}
			flushCJK();
			if (LETTER_OR_DIGIT.test(ch) || (word.length > 0 && MARK.test(ch))) {
				word.push(ch);
			} else if ((ch === "'" || ch === '\u2019') && word.length > 0) {
				word.push("'");
			} else {
				flushWord();
			}
		}
		flushWord();
		flushCJK();
		return tokens;
	};
}

function parseQuery(query, tokenize) {
	const phrases = [];
	const terms = [];
	const standaloneTerms = [];
	const unstemmed = new Map();
	const re = /"([^"]+)"|([^"\s]+)/g;
	let m;
	while ((m = re.exec(query)) !== null) {
		if (m[1] !== undefined) {
			const positions = [];
			const pt = tokenize(m[1], positions, unstemmed);
			if (pt.length > 1) phrases.push({ terms: pt, positions });
			else if (pt.length === 1) standaloneTerms.push(pt[0]);
			for (const t of pt) terms.push(t);
		} else {
			for (const t of tokenize(m[2], undefined, unstemmed)) {
				terms.push(t);
				standaloneTerms.push(t);
			}
		}
	}
	return { terms, phrases, standaloneTerms, unstemmed };
}

// Reports whether an indexed word starting with the stem of a typed word also agrees with the typed word,
// so a search for "stele" (stem "stel") matches "stelenfeld", but not "stellung".
// Different forms of a word may have different stems, so "minification" (stem "minif") matches "minifi".
// Stems that aren't a prefix of the typed word (e.g. "groß" -> "gross") can't be compared.
function matchesTyped(indexed, stem, typed) {
	return !typed.startsWith(stem) || indexed.startsWith(typed) || typed.startsWith(indexed);
}

function lowerBound(arr, target) {
	let lo = 0;
	let hi = arr.length;
	while (lo < hi) {
		const mid = (lo + hi) >>> 1;
		if (arr[mid] < target) lo = mid + 1;
		else hi = mid;
	}
	return lo;
}

// Damerau-Levenshtein distance <= 1 (handles single insert, delete, substitute, or adjacent transposition).
function editDistance1(a, b) {
	const la = a.length;
	const lb = b.length;
	if (Math.abs(la - lb) > 1) return false;
	let i = 0;
	let j = 0;
	let edits = 0;
	while (i < la && j < lb) {
		if (a[i] === b[j]) {
			i++;
			j++;
		} else {
			if (++edits > 1) return false;
			if (la === lb && i + 1 < la && a[i] === b[i + 1] && a[i + 1] === b[i]) {
				i += 2;
				j += 2;
			} else if (la > lb) {
				i++;
			} else if (lb > la) {
				j++;
			} else {
				i++;
				j++;
			}
		}
	}
	return edits + (la - i) + (lb - j) <= 1;
}

function decodeDeltas(deltas) {
	const out = new Set();
	let cur = 0;
	for (let i = 0; i < deltas.length; i++) {
		cur += deltas[i];
		out.add(cur);
	}
	return out;
}

function maxFieldWeight(mask, weights) {
	let best = 0;
	for (let i = 0; i < weights.length; i++) {
		if (mask & (1 << i)) {
			if (weights[i] > best) best = weights[i];
		}
	}
	return best || 1.0;
}

// Reports whether the terms occur with the same relative positions as in the quoted phrase.
function hasPhrase(posArrays, phrasePositions) {
	if (posArrays.length < 2) return true;
	const first = posArrays[0];
	const sets = posArrays.slice(1).map((a) => new Set(a));
	for (let i = 0; i < first.length; i++) {
		const p0 = first[i];
		let ok = true;
		for (let k = 0; k < sets.length; k++) {
			if (!sets[k].has(p0 + phrasePositions[k + 1] - phrasePositions[0])) {
				ok = false;
				break;
			}
		}
		if (ok) return true;
	}
	return false;
}

function minProximitySpan(posArrays) {
	if (posArrays.length < 2) return Infinity;
	let best = Infinity;
	for (let a = 0; a < posArrays.length - 1; a++) {
		const pa = posArrays[a];
		const pb = posArrays[a + 1];
		let i = 0;
		let j = 0;
		while (i < pa.length && j < pb.length) {
			const d = Math.abs(pa[i] - pb[j]);
			if (d < best) best = d;
			if (pa[i] < pb[j]) i++;
			else j++;
		}
	}
	return best;
}

export function createSearch(opts = {}) {
	let base = opts.base ?? DEFAULT_BASE;
	if (base && !base.endsWith('/')) base += '/';
	const fetchJSON =
		opts.fetchJSON ??
		(async (path) => {
			const res = await fetch(base + path);
			if (!res.ok) throw new Error(`search fetch ${path}: ${res.status}`);
			return res.json();
		});
	const allowAnalyzerMismatch = Boolean(opts.allowAnalyzerMismatch);
	const stemmer = new Stemmer();
	const tokenize = createTokenizer(stemmer);

	let meta = null;
	let initPromise = null;
	let facetsData = null;
	let facetsPromise = null;
	let pageFacets = null;
	let pageFacetsPromise = null;
	const chunkCache = new Map(); // filename -> Promise<{w, p}>
	const bucketCache = new Map(); // bucketIdx -> Promise<records[]>
	const metaBucketCache = new Map(); // bucketIdx -> Promise<(object|null)[]>

	async function init() {
		if (meta) return meta;
		if (!initPromise) {
			initPromise = (async () => {
				const m = await fetchJSON('meta.json');
				if (m.v !== FORMAT_VERSION) {
					throw new IndexCompatibilityError(
						`Unsupported search index format version ${m.v} (expected ${FORMAT_VERSION}).`,
					);
				}
				if (m.analyzer !== ANALYZER_ID && !allowAnalyzerMismatch) {
					throw new IndexCompatibilityError(
						`Search index analyzer ${m.analyzer} does not match client ${ANALYZER_ID}.`,
					);
				}
				meta = m;
				if (m.inline) chunkCache.set('__inline__', Promise.resolve(m.inline));
				if (m.facets) facetsData = m.facets;
				return m;
			})();
		}
		return initPromise;
	}

	async function ensureFacets() {
		await init();
		if (facetsData) return facetsData;
		if (!meta.facetsFile) return {};
		if (!facetsPromise) {
			facetsPromise = fetchJSON(meta.facetsFile).then((d) => {
				facetsData = d;
				return d;
			});
		}
		return facetsPromise;
	}

	function setOwn(obj, key, value) {
		Object.defineProperty(obj, key, { value, enumerable: true, writable: true, configurable: true });
	}

	async function filters() {
		const raw = await ensureFacets();
		const counts = {};
		for (const [name, vals] of Object.entries(raw)) {
			const fm = {};
			for (const [val, deltas] of Object.entries(vals)) {
				setOwn(fm, val, deltas.length);
			}
			setOwn(counts, name, fm);
		}
		return counts;
	}

	function pageIdOf(recId) {
		const offsets = meta.pageOffsets;
		if (!offsets) return recId;
		let lo = 0;
		let hi = offsets.length;
		while (lo + 1 < hi) {
			const mid = (lo + hi) >>> 1;
			if (offsets[mid] <= recId) lo = mid;
			else hi = mid;
		}
		return lo;
	}

	function chunksForTerm(term) {
		if (meta.inline) return ['__inline__'];
		const out = [];
		const chunks = meta.chunks ?? [];
		for (let i = 0; i < chunks.length; i++) {
			const [from, to, file] = chunks[i];
			if (to >= term && (from <= term || from.startsWith(term))) {
				out.push(file);
			}
		}
		return out;
	}

	function loadChunk(file) {
		let p = chunkCache.get(file);
		if (!p) {
			p = fetchJSON(file);
			chunkCache.set(file, p);
		}
		return p;
	}

	function loadBucket(bucketIdx) {
		let p = bucketCache.get(bucketIdx);
		if (!p) {
			p = fetchJSON(meta.recordBuckets[bucketIdx]);
			bucketCache.set(bucketIdx, p);
		}
		return p;
	}

	async function getRecord(recId) {
		if (meta.records) return meta.records[recId];
		const size = meta.recordBucketSize;
		const bIdx = Math.floor(recId / size);
		const bucket = await loadBucket(bIdx);
		return bucket[recId % size];
	}

	function loadMetaBucket(bucketIdx) {
		let p = metaBucketCache.get(bucketIdx);
		if (!p) {
			p = fetchJSON(meta.metaBuckets[bucketIdx]);
			metaBucketCache.set(bucketIdx, p);
		}
		return p;
	}

	async function getPageMeta(pageId) {
		if (meta.meta) return meta.meta[pageId] ?? null;
		if (!meta.metaBuckets) return null;
		const size = meta.metaBucketSize;
		const bIdx = Math.floor(pageId / size);
		const bucket = await loadMetaBucket(bIdx);
		return bucket[pageId % size] ?? null;
	}

	async function ensurePageFacets() {
		if (pageFacets) return pageFacets;
		if (!meta.facets && !meta.facetsFile) return null;
		if (!pageFacetsPromise) {
			pageFacetsPromise = ensureFacets().then((raw) => {
				const byPage = new Array(meta.pages.length);
				for (const [name, vals] of Object.entries(raw)) {
					for (const [val, deltas] of Object.entries(vals)) {
						for (const pid of decodeDeltas(deltas)) {
							let pf = byPage[pid];
							if (!pf) {
								pf = new Map();
								byPage[pid] = pf;
							}
							let arr = pf.get(name);
							if (!arr) {
								arr = [];
								pf.set(name, arr);
							}
							arr.push(val);
						}
					}
				}
				pageFacets = byPage;
				return byPage;
			});
		}
		return pageFacetsPromise;
	}

	async function getPageFacets(pageId) {
		const byPage = await ensurePageFacets();
		const pf = byPage?.[pageId];
		if (!pf) return null;
		const copy = {};
		for (const [k, v] of pf) setOwn(copy, k, [...v]);
		return copy;
	}

	async function countFacets(pageIds) {
		const byPage = await ensurePageFacets();
		if (!byPage) return null;
		const counts = new Map();
		for (const pid of pageIds) {
			const pf = byPage[pid];
			if (!pf) continue;
			for (const [name, vals] of pf) {
				let fm = counts.get(name);
				if (!fm) {
					fm = new Map();
					counts.set(name, fm);
				}
				for (let i = 0; i < vals.length; i++) {
					const v = vals[i];
					fm.set(v, (fm.get(v) ?? 0) + 1);
				}
			}
		}
		const out = {};
		for (const [name, fm] of counts) {
			const obj = {};
			for (const [v, n] of fm) setOwn(obj, v, n);
			setOwn(out, name, obj);
		}
		return out;
	}

	function emptyResult() {
		return meta.facets || meta.facetsFile ? { total: 0, results: [], facets: {} } : { total: 0, results: [] };
	}

	// Iterates a flat posting list without allocating decoded wrapper objects.
	function scanPostings(flat, hasPos, allowedPages, onEntry) {
		let i = 0;
		let recId = 0;
		while (i < flat.length) {
			recId += flat[i++];
			const fieldMask = flat[i++];
			if (hasPos) {
				const nPos = flat[i++];
				if (!allowedPages || allowedPages.has(pageIdOf(recId))) {
					const positions = new Array(nPos);
					let pos = 0;
					for (let k = 0; k < nPos; k++) {
						pos += flat[i + k];
						positions[k] = pos;
					}
					onEntry(recId, fieldMask, nPos, positions);
				}
				i += nPos;
			} else {
				const tf = flat[i++];
				if (!allowedPages || allowedPages.has(pageIdOf(recId))) {
					onEntry(recId, fieldMask, tf, null);
				}
			}
		}
	}

	async function buildAllowedPages(filterSpec) {
		if (!filterSpec) return null;
		const entries = Object.entries(filterSpec).filter(([, v]) => v != null && (Array.isArray(v) ? v.length : true));
		if (!entries.length) return null;
		const raw = await ensureFacets();
		let allowed = null;
		for (const [facet, val] of entries) {
			const key = facet.toLowerCase();
			const fm = Object.hasOwn(raw, key) ? raw[key] : null;
			const hasNested = Array.isArray(val) && val.some(Array.isArray);
			const groups = hasNested ? val.map((g) => (Array.isArray(g) ? g : [g])) : [Array.isArray(val) ? val : [val]];
			for (const group of groups) {
				const union = new Set();
				for (const v of group) {
					const deltas = fm && Object.hasOwn(fm, v) ? fm[v] : null;
					if (deltas) {
						for (const pid of decodeDeltas(deltas)) union.add(pid);
					}
				}
				if (allowed === null) {
					allowed = union;
				} else {
					for (const pid of allowed) {
						if (!union.has(pid)) allowed.delete(pid);
					}
				}
				if (allowed.size === 0) return allowed;
			}
		}
		return allowed;
	}

	function scorePages(allowedPages) {
		const scored = [];
		for (let r = 0; r < meta.lens.length; r++) {
			if (!allowedPages || allowedPages.has(pageIdOf(r))) scored.push([r, 1.0]);
		}
		return scored;
	}

	async function list(listOpts = {}) {
		await init();
		const limit = listOpts.limit ?? 20;
		const offset = listOpts.offset ?? 0;
		const groupByPage = Boolean(listOpts.groupByPage);
		const allowedPages = await buildAllowedPages(listOpts.filters);
		if (allowedPages && allowedPages.size === 0) return emptyResult();
		return paginateResults(scorePages(allowedPages), offset, limit, groupByPage);
	}

	async function search(query, searchOpts = {}) {
		await init();
		const { terms, phrases, standaloneTerms, unstemmed } = parseQuery(query ?? '', tokenize);
		const limit = searchOpts.limit ?? 20;
		const offset = searchOpts.offset ?? 0;
		const groupByPage = Boolean(searchOpts.groupByPage);
		const allowedPages = await buildAllowedPages(searchOpts.filters);

		if (!terms.length) {
			if (!allowedPages || allowedPages.size === 0) return emptyResult();
			return paginateResults(scorePages(allowedPages), offset, limit, groupByPage);
		}
		if (allowedPages && allowedPages.size === 0) return emptyResult();

		// Deduplicate query terms while preserving order.
		const uniqueTerms = [...new Set(terms)];
		const chunkFiles = new Set();
		const termChunkFiles = uniqueTerms.map((t) => {
			const fs = chunksForTerm(t);
			for (const f of fs) chunkFiles.add(f);
			return fs;
		});

		await Promise.all([...chunkFiles].map((f) => loadChunk(f)));
		const loadedMap = new Map();
		for (const f of chunkFiles) loadedMap.set(f, await chunkCache.get(f));

		const totalRecs = meta.lens.length;
		if (totalRecs === 0) return emptyResult();
		const avgLen = meta.avgLen || 1;
		const hasPos = Boolean(meta.positions);
		const hasStemmer = Boolean(meta.analyzer) && !meta.analyzer.startsWith('none:');
		const weights = meta.weights ?? [1];
		const k1 = 1.2;
		const b = 0.75;

		// Per query term: recId -> { scorePart, positions (when hasPos) }
		const termMatches = [];
		const termPositions = new Map(); // term -> Map<recId, number[]>
		const titleHits = new Map(); // recId -> count of matched query terms in title
		const exactTitleHits = new Map(); // recId -> count of exact title term matches
		const titleIdx = meta.fields ? meta.fields.indexOf('title') : -1;
		const titleMask = titleIdx >= 0 ? 1 << titleIdx : 0;
		const contentIdx = meta.fields ? meta.fields.indexOf('content') : -1;
		const bodyWeight = contentIdx >= 0 ? weights[contentIdx] : 1.0;

		for (let ti = 0; ti < uniqueTerms.length; ti++) {
			const t = uniqueTerms[ti];
			const matchedWords = []; // [word, flat, similarity]
			const files = termChunkFiles[ti];
			const typedWords = unstemmed.get(t) ?? [t];

			for (let fi = 0; fi < files.length; fi++) {
				const chunk = loadedMap.get(files[fi]);
				if (!chunk) continue;
				const { w, p } = chunk;
				for (let idx = lowerBound(w, t); idx < w.length && w[idx].startsWith(t); idx++) {
					const diff = w[idx].length - t.length;
					if (diff > 0 && !typedWords.some((typed) => matchesTyped(w[idx], t, typed))) continue;
					const sim = diff === 0 ? 1.0 : 1.0 / (1.0 + 0.15 * diff);
					matchedWords.push([w[idx], p[idx], sim]);
				}
			}

			// Edit-distance-1 fallback within loaded chunks for typos (length >= 4).
			if (!matchedWords.length && t.length >= 4) {
				const firstChar = t[0];
				let fallbackFiles = files;
				if (!fallbackFiles.length && !meta.inline && meta.chunks?.length) {
					// Term fell in a gap between chunks; inspect adjacent chunk(s) sharing firstChar.
					fallbackFiles = [];
					for (let ci = 0; ci < meta.chunks.length; ci++) {
						const [from, to, file] = meta.chunks[ci];
						if (from[0] <= firstChar && to[0] >= firstChar) fallbackFiles.push(file);
					}
					await Promise.all(fallbackFiles.map((f) => loadChunk(f)));
					for (const f of fallbackFiles) loadedMap.set(f, await chunkCache.get(f));
				}
				for (let fi = 0; fi < fallbackFiles.length; fi++) {
					const chunk = loadedMap.get(fallbackFiles[fi]);
					if (!chunk) continue;
					const { w, p } = chunk;
					for (let idx = lowerBound(w, firstChar); idx < w.length && w[idx][0] === firstChar; idx++) {
						if (editDistance1(t, w[idx])) {
							matchedWords.push([w[idx], p[idx], 0.5]);
						}
					}
				}
			}

			// Partial-stem fallback for stemmed indexes when typing a word whose
			// incomplete suffix hasn't stemmed yet (e.g. "collectio" -> "collect").
			if (!matchedWords.length && hasStemmer && t.length >= 6) {
				for (let trim = 2; trim <= 4; trim++) {
					const subLen = t.length - trim;
					if (subLen < Math.max(4, trim * 2 - 1)) break;
					const sub = t.slice(0, subLen);
					const subFiles = chunksForTerm(sub);
					for (let fi = 0; fi < subFiles.length; fi++) {
						const f = subFiles[fi];
						if (!loadedMap.has(f)) loadedMap.set(f, await loadChunk(f));
						const chunk = loadedMap.get(f);
						if (!chunk) continue;
						const { w, p } = chunk;
						const idx = lowerBound(w, sub);
						if (idx < w.length && w[idx] === sub) {
							matchedWords.push([w[idx], p[idx], 0.5]);
						}
					}
					if (matchedWords.length) break;
				}
			}

			if (!matchedWords.length) return emptyResult();

			// Aggregate per record for this query term.
			// Only the highest-weighted field match gets the field boost; additional occurrences
			// count at body weight so repeated body mentions don't get multiplied by title weight.
			const perRec = new Map(); // recId -> { wtf, inTitle, exactTitle, positions }
			for (let mi = 0; mi < matchedWords.length; mi++) {
				const [word, flat, sim] = matchedWords[mi];
				const isExact = word === t;
				scanPostings(flat, hasPos, allowedPages, (recId, fieldMask, tf, positions) => {
					const fw = maxFieldWeight(fieldMask, weights);
					const wtf = (fw + Math.max(0, tf - 1) * Math.min(fw, bodyWeight)) * sim;
					const inTitle = (fieldMask & titleMask) !== 0;
					const exactTitle = isExact && inTitle;
					let cur = perRec.get(recId);
					if (!cur) {
						cur = { wtf, inTitle, exactTitle, positions: positions ? positions.slice() : null };
						perRec.set(recId, cur);
					} else {
						cur.wtf += wtf;
						if (inTitle) cur.inTitle = true;
						if (exactTitle) cur.exactTitle = true;
						if (positions) {
							for (let k = 0; k < positions.length; k++) cur.positions.push(positions[k]);
						}
					}
				});
			}

			if (!perRec.size) return emptyResult();

			const df = perRec.size;
			const idf = Math.log((totalRecs - df + 0.5) / (df + 0.5) + 1.0);
			const scores = new Map();
			let posMap = null;
			if (hasPos) {
				posMap = new Map();
				termPositions.set(t, posMap);
			}
			for (const [recId, entry] of perRec) {
				const dl = meta.lens[recId] || 1;
				const bm25 = ((k1 + 1) * entry.wtf) / (k1 * (1 - b + (b * dl) / avgLen) + entry.wtf);
				scores.set(recId, idf * bm25);
				if (entry.inTitle) titleHits.set(recId, (titleHits.get(recId) ?? 0) + 1);
				if (entry.exactTitle) exactTitleHits.set(recId, (exactTitleHits.get(recId) ?? 0) + 1);
				if (posMap && entry.positions) {
					entry.positions.sort((x, y) => x - y);
					posMap.set(recId, entry.positions);
				}
			}
			termMatches.push(scores);
		}

		// Collapse quoted phrases into atomic record match maps before fragment inheritance
		// so fragments inherit whole phrases and cannot satisfy a phrase with partial words.
		if (hasPos && phrases.length) {
			const termScores = new Map(uniqueTerms.map((t, i) => [t, termMatches[i]]));
			termMatches.length = 0;
			for (const phrase of phrases) {
				const positions = phrase.terms.map((t) => termPositions.get(t));
				const smallest = positions.reduce((a, b) => (a.size <= b.size ? a : b));
				const matches = new Map();
				const tokens = new Set(phrase.terms);
				for (const recId of smallest.keys()) {
					if (!positions.every((p) => p.has(recId))) continue;
					if (!hasPhrase(positions.map((p) => p.get(recId)), phrase.positions)) continue;
					let score = 0;
					for (const t of tokens) score += termScores.get(t).get(recId);
					matches.set(recId, score);
				}
				if (!matches.size) return emptyResult();
				termMatches.push(matches);
			}
			for (const t of new Set(standaloneTerms)) termMatches.push(termScores.get(t));
		}

		// Intersect matching records (start from smallest set).
		termMatches.sort((a, b) => a.size - b.size);
		const scored = [];
		const levelWeights = [1.35, 1.1, 1.0, 0.9];
		const lvls = meta.lvls;
		const tlens = meta.tlen;

		const scoreRecord = (recId, baseScore) => {
			let score = baseScore;
			if (hasPos) {
				if (phrases.length) score *= 1.25 ** phrases.length;

				// Gentle proximity boost for multi-term queries.
				if (uniqueTerms.length > 1) {
					const arrays = uniqueTerms
						.map((t) => termPositions.get(t)?.get(recId) ?? [])
						.filter((a) => a.length);
					if (arrays.length > 1) {
						const span = minProximitySpan(arrays);
						if (span <= 5) {
							score *= 1.0 + 0.25 / Math.max(1, span);
						}
					}
				}
			}

			// Hierarchy auto-weights:
			// 1. Page-level records outrank deeply nested sub-headings.
			if (lvls) {
				score *= levelWeights[lvls[recId]] ?? 0.9;
			}
			// 2. Title tightness: matching 100% of a short title ("Shortcodes", "display")
			//    outranks matching 1 word of a long heading ("Why are there two ways...").
			const tHits = titleHits.get(recId) ?? 0;
			if (tHits > 0) {
				const tLen = tlens ? tlens[recId] || 1 : 1;
				const coverage = Math.min(1.0, tHits / tLen);
				const exactBoost = exactTitleHits.get(recId) ? 0.2 : 0.0;
				score *= 1.0 + 0.5 * coverage + exactBoost;
			}
			// 3. Gentle page-depth tie-breaker (shallower canonical pages edge out deep paths).
			const pageCrumbs = meta.pages[pageIdOf(recId)][1];
			if (pageCrumbs && pageCrumbs.length > 2) {
				score /= 1.0 + 0.04 * (pageCrumbs.length - 2);
			}

			scored.push([recId, score]);
		};

		if (termMatches.length === 1 || !lvls || !meta.pageOffsets) {
			const smallest = termMatches[0];
			for (const [recId, baseScore] of smallest) {
				let score = baseScore;
				let ok = true;
				for (let i = 1; i < termMatches.length; i++) {
					const s = termMatches[i].get(recId);
					if (s === undefined) {
						ok = false;
						break;
					}
					score += s;
				}
				if (ok) scoreRecord(recId, score);
			}
		} else {
			// Multi-term fragment search: require every matched fragment to directly match
			// at least one term, allowing remaining terms to inherit from ancestor records
			// on the same page (e.g. "RenderString display" matches #display).
			let candidatePages = new Set();
			for (const recId of termMatches[0].keys()) candidatePages.add(pageIdOf(recId));
			for (let i = 1; i < termMatches.length && candidatePages.size; i++) {
				const nextPages = new Set();
				for (const recId of termMatches[i].keys()) {
					const pid = pageIdOf(recId);
					if (candidatePages.has(pid)) nextPages.add(pid);
				}
				candidatePages = nextPages;
			}

			if (candidatePages.size) {
				const candidateRecs = new Set();
				for (let i = 0; i < termMatches.length; i++) {
					for (const recId of termMatches[i].keys()) {
						if (candidatePages.has(pageIdOf(recId))) candidateRecs.add(recId);
					}
				}

				for (const recId of candidateRecs) {
					let score = 0;
					let ok = true;
					let ancestors = null;

					for (let i = 0; i < termMatches.length; i++) {
						const direct = termMatches[i].get(recId);
						if (direct !== undefined) {
							score += direct;
							continue;
						}
						if (ancestors === null) {
							ancestors = [];
							let need = lvls[recId];
							if (need > 0) {
								const pageStart = meta.pageOffsets[pageIdOf(recId)];
								for (let r = recId - 1; r >= pageStart && need > 0; r--) {
									if (lvls[r] < need) {
										ancestors.push(r);
										need = lvls[r];
									}
								}
							}
						}
						let inherited;
						for (let a = 0; a < ancestors.length; a++) {
							const s = termMatches[i].get(ancestors[a]);
							if (s !== undefined) {
								inherited = s;
								break;
							}
						}
						if (inherited === undefined) {
							ok = false;
							break;
						}
						score += inherited * 0.85;
					}
					if (ok) scoreRecord(recId, score);
				}
			}
		}

		scored.sort((a, b) => b[1] - a[1] || a[0] - b[0]);
		return paginateResults(scored, offset, limit, groupByPage);
	}

	async function paginateResults(scored, offset, limit, groupByPage) {
		if (!groupByPage) {
			const pageSlice = scored.slice(offset, offset + limit);
			const seenPages = meta.facets || meta.facetsFile ? new Set(scored.map(([recId]) => pageIdOf(recId))) : null;
			const [results, facets] = await Promise.all([
				Promise.all(pageSlice.map(([recId, score]) => hydrate(recId, score))),
				seenPages ? countFacets(seenPages) : null,
			]);
			const out = { total: scored.length, results };
			if (facets != null) out.facets = facets;
			return out;
		}

		const byPage = new Map();
		const groups = [];
		for (let i = 0; i < scored.length; i++) {
			const entry = scored[i];
			const pageId = pageIdOf(entry[0]);
			let g = byPage.get(pageId);
			if (!g) {
				g = { pageId, score: entry[1], entries: [] };
				byPage.set(pageId, g);
				groups.push(g);
			}
			g.entries.push(entry);
		}

		const groupSlice = groups.slice(offset, offset + limit);
		const [results, facets] = await Promise.all([
			Promise.all(
				groupSlice.map(async (g) => {
					const [pageUrl, pageCrumbs] = meta.pages[g.pageId];
					const [hits, pageMeta, pf] = await Promise.all([
						Promise.all(g.entries.map(([recId, score]) => hydrate(recId, score))),
						getPageMeta(g.pageId),
						getPageFacets(g.pageId),
					]);
					const group = {
						pageId: g.pageId,
						url: pageUrl,
						hierarchy: [...pageCrumbs],
						score: g.score,
						hits,
					};
					if (pageMeta != null) group.meta = pageMeta;
					if (pf != null) group.facets = pf;
					return group;
				}),
			),
			countFacets(byPage.keys()),
		]);
		const out = { total: groups.length, results };
		if (facets != null) out.facets = facets;
		return out;
	}

	async function hydrate(recId, score) {
		const pageId = pageIdOf(recId);
		const [pageUrl, pageCrumbs] = meta.pages[pageId];
		const [[anchor, localCrumbs, title, snippet], pageMeta, pf] = await Promise.all([
			getRecord(recId),
			getPageMeta(pageId),
			getPageFacets(pageId),
		]);
		const url = anchor ? `${pageUrl}#${anchor}` : pageUrl;
		const hierarchy = localCrumbs.length ? [...pageCrumbs, ...localCrumbs] : [...pageCrumbs];
		const res = {
			id: recId,
			pageId,
			url,
			pageUrl,
			anchor,
			hierarchy,
			pageCrumbs: [...pageCrumbs],
			localCrumbs: [...localCrumbs],
			title,
			snippet,
			score,
		};
		if (pageMeta != null) res.meta = pageMeta;
		if (pf != null) res.facets = pf;
		return res;
	}

	return {
		init,
		search,
		list,
		filters,
		normalize,
		tokenize: (text) => tokenize(text),
	};
}
