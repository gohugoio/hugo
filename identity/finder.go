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

package identity

import (
	"fmt"
	"math"
	"sync"

	"github.com/gohugoio/hugo/compare"
)

// NewFinder creates a new Finder.
// This is a thread safe implementation with a cache.
func NewFinder(cfg FinderConfig) *Finder {
	return &Finder{cfg: cfg, answers: make(map[ManagerIdentity]finderAnswer), seenFindOnce: make(map[Identity]bool)}
}

var searchIDPool = sync.Pool{
	New: func() any {
		return &searchID{seen: make(map[Manager]bool)}
	},
}

func getSearchID() *searchID {
	return searchIDPool.Get().(*searchID)
}

func putSearchID(sid *searchID) {
	sid.id = nil
	sid.isDp = false
	sid.isPeq = false
	sid.hasEqer = false
	sid.maxDepth = 0
	sid.dp = nil
	sid.peq = nil
	sid.eqer = nil
	clear(sid.seen)
	clear(sid.queue)
	sid.queue = sid.queue[:0]
	searchIDPool.Put(sid)
}

// GetSearchID returns a searchID from the pool.

// Finder finds identities inside another.
type Finder struct {
	cfg FinderConfig

	answers   map[ManagerIdentity]finderAnswer
	muAnswers sync.RWMutex

	seenFindOnce   map[Identity]bool
	muSeenFindOnce sync.RWMutex
}

type finderAnswer struct {
	// If result > FinderNotFound, it was found within foundDepth remaining depth.
	result     FinderResult
	foundDepth int
	// Deepest remaining depth at which this (Manager, Identity) returned FinderNotFound (-1 if none).
	notFoundDepth int
}

type bfsItem struct {
	m         Manager
	level     int
	parent    int
	cached    bool
	cachedMax bool
}

type FinderResult int

const (
	FinderNotFound FinderResult = iota
	FinderFoundOneOfManyRepetition
	FinderFoundOneOfMany
	FinderFound
)

// Contains returns whether in contains id.
func (f *Finder) Contains(id, in Identity, maxDepth int) FinderResult {
	if id == Anonymous || in == Anonymous {
		return FinderNotFound
	}

	if id == GenghisKhan && in == GenghisKhan {
		return FinderNotFound
	}

	if id == GenghisKhan {
		return FinderFound
	}

	if id == in {
		return FinderFound
	}

	if id == nil || in == nil {
		return FinderNotFound
	}

	var (
		isDp  bool
		isPeq bool

		dp  IsProbablyDependentProvider
		peq compare.ProbablyEqer
	)

	if !f.cfg.Exact {
		dp, isDp = id.(IsProbablyDependentProvider)
		peq, isPeq = id.(compare.ProbablyEqer)
	}

	eqer, hasEqer := id.(compare.Eqer)

	sid := getSearchID()
	sid.id = id
	sid.isDp = isDp
	sid.isPeq = isPeq
	sid.hasEqer = hasEqer
	sid.dp = dp
	sid.peq = peq
	sid.eqer = eqer
	sid.maxDepth = maxDepth

	defer putSearchID(sid)

	r := FinderNotFound
	if i := f.checkOne(sid, in, 0); i > r {
		r = i
	}
	if r == FinderFound {
		return r
	}

	m := GetDependencyManager(in)
	if m != nil {
		if i := f.checkManager(sid, m, 0); i > r {
			r = i
		}
	}
	return r
}

func (f *Finder) checkMaxDepth(sid *searchID, level int) FinderResult {
	if sid.maxDepth >= 0 && level > sid.maxDepth {
		return FinderNotFound
	}
	if level > 100 {
		// This should never happen, but some false positives are probably better than a panic.
		if !f.cfg.Exact {
			return FinderFound
		}
		panic("too many levels")
	}
	return -1
}

func (f *Finder) lookupAnswer(m Manager, id Identity, rem int) (FinderResult, bool) {
	key := ManagerIdentity{Manager: m, Identity: id}
	f.muAnswers.RLock()
	ans, ok := f.answers[key]
	f.muAnswers.RUnlock()
	if !ok {
		return FinderNotFound, false
	}
	if ans.result == FinderFound && rem >= ans.foundDepth {
		return FinderFound, true
	}
	if ans.result == FinderFoundOneOfManyRepetition && rem == ans.foundDepth {
		return FinderFoundOneOfManyRepetition, true
	}
	if rem <= ans.notFoundDepth {
		return FinderNotFound, true
	}
	return FinderNotFound, false
}

func (f *Finder) checkManager(sid *searchID, root Manager, startLevel int) FinderResult {
	if r := f.checkMaxDepth(sid, startLevel); r >= 0 {
		return r
	}
	if root == nil {
		return FinderNotFound
	}
	id := sid.id
	if id == Anonymous {
		return FinderNotFound
	}
	if !f.cfg.Exact && id == GenghisKhan {
		return FinderNotFound
	}

	rootRem := math.MaxInt
	if sid.maxDepth >= 0 {
		rootRem = sid.maxDepth - startLevel
	}

	if r, hit := f.lookupAnswer(root, id, rootRem); hit {
		return r
	}

	// BFS from root so each reachable manager is visited at most once at its shortest distance.
	// Save/restore queue base in case checkOne recurses via FindFirstManagerIdentityProvider.
	qBase := len(sid.queue)
	sid.seen[root] = true
	sid.queue = append(sid.queue, bfsItem{m: root, level: startLevel, parent: -1})

	var (
		bestR          FinderResult
		foundIdx       = -1
		foundExtraHops int
		notFoundBound  = -1
		hitLimit       bool
		safetyHit      bool
	)

	for qi := qBase; qi < len(sid.queue); qi++ {
		item := sid.queue[qi]
		if item.cached {
			continue
		}
		m := item.m
		level := item.level
		dist := level - startLevel
		prevLen := len(sid.queue)

		m.forEeachIdentity(
			func(v Identity) bool {
				i := f.checkOne(sid, v, level)
				if i > bestR {
					bestR = i
				}
				if bestR == FinderFound {
					foundIdx = qi
					foundExtraHops = 0
					notFoundBound = dist - 1
					return true
				}
				cm := GetDependencyManager(v)
				if cm == nil {
					return false
				}
				nextLevel := level + 1
				if sid.maxDepth >= 0 && nextLevel > sid.maxDepth {
					hitLimit = true
					return false
				}
				if nextLevel > 100 {
					if !f.cfg.Exact {
						bestR = FinderFound
						safetyHit = true
						return true
					}
					panic("too many levels")
				}
				if !sid.seen[cm] {
					sid.seen[cm] = true
					sid.queue = append(sid.queue, bfsItem{m: cm, level: nextLevel, parent: qi})
				}
				return false
			},
		)

		if bestR == FinderFound {
			break
		}

		// Batch-check newly enqueued children under a single RLock.
		if len(sid.queue) > prevLen {
			nextRem := math.MaxInt
			if sid.maxDepth >= 0 {
				nextRem = sid.maxDepth - (level + 1)
			}
			f.muAnswers.RLock()
			for j := prevLen; j < len(sid.queue); j++ {
				ans, ok := f.answers[ManagerIdentity{Manager: sid.queue[j].m, Identity: id}]
				if !ok {
					continue
				}
				if ans.result == FinderFound && nextRem >= ans.foundDepth {
					bestR = FinderFound
					foundIdx = qi
					foundExtraHops = ans.foundDepth + 1
					notFoundBound = max(dist-1, 0)
					break
				}
				if ans.result == FinderFoundOneOfManyRepetition && nextRem == ans.foundDepth {
					if FinderFoundOneOfManyRepetition > bestR {
						bestR = FinderFoundOneOfManyRepetition
					}
					sid.queue[j].cached = true
					continue
				}
				if nextRem <= ans.notFoundDepth {
					sid.queue[j].cached = true
					if ans.notFoundDepth < math.MaxInt {
						hitLimit = true
					} else {
						sid.queue[j].cachedMax = true
					}
				}
			}
			f.muAnswers.RUnlock()
			if bestR == FinderFound {
				break
			}
		}
	}

	visited := sid.queue[qBase:]

	if bestR == FinderFoundOneOfMany || safetyHit || (bestR == FinderNotFound && qBase > 0) {
		// Don't cache FinderFoundOneOfMany, safety-cap hits, or nested BFS misses
		// (where sid.seen already holds nodes from the outer BFS).
		clear(visited)
		sid.queue = sid.queue[:qBase]
		return bestR
	}

	f.muAnswers.Lock()
	switch bestR {
	case FinderFound:
		for idx, extra := foundIdx, foundExtraHops; idx >= qBase; extra++ {
			it := sid.queue[idx]
			key := ManagerIdentity{Manager: it.m, Identity: id}
			ans, ok := f.answers[key]
			if !ok {
				ans = finderAnswer{result: FinderFound, foundDepth: extra, notFoundDepth: -1}
			} else if ans.result != FinderFound || extra < ans.foundDepth {
				ans.result = FinderFound
				ans.foundDepth = extra
			}
			if idx == qBase && notFoundBound > ans.notFoundDepth {
				ans.notFoundDepth = notFoundBound
			}
			f.answers[key] = ans
			idx = it.parent
		}
	case FinderNotFound:
		for _, it := range visited {
			if it.cached && (hitLimit || it.cachedMax) {
				continue
			}
			nfDepth := math.MaxInt
			if hitLimit {
				nfDepth = sid.maxDepth - it.level
			}
			key := ManagerIdentity{Manager: it.m, Identity: id}
			ans, ok := f.answers[key]
			if !ok {
				ans = finderAnswer{notFoundDepth: nfDepth}
			} else if nfDepth > ans.notFoundDepth {
				ans.notFoundDepth = nfDepth
			}
			f.answers[key] = ans
		}
	case FinderFoundOneOfManyRepetition:
		key := ManagerIdentity{Manager: root, Identity: id}
		ans, ok := f.answers[key]
		if !ok {
			ans = finderAnswer{result: FinderFoundOneOfManyRepetition, foundDepth: rootRem, notFoundDepth: -1}
		} else if ans.result == FinderNotFound {
			ans.result = FinderFoundOneOfManyRepetition
			ans.foundDepth = rootRem
		}
		f.answers[key] = ans
	}
	f.muAnswers.Unlock()

	clear(visited)
	sid.queue = sid.queue[:qBase]

	return bestR
}

func (f *Finder) checkOne(sid *searchID, v Identity, depth int) (r FinderResult) {
	if ff, ok := v.(FindFirstManagerIdentityProvider); ok {
		f.muSeenFindOnce.RLock()
		mi := ff.FindFirstManagerIdentity()
		seen := f.seenFindOnce[mi.Identity]
		f.muSeenFindOnce.RUnlock()
		if seen {
			return FinderFoundOneOfManyRepetition
		}

		r = f.doCheckOne(sid, mi.Identity, depth)
		if r == 0 {
			r = f.checkManager(sid, mi.Manager, depth)
		}

		if r > FinderFoundOneOfManyRepetition {
			f.muSeenFindOnce.Lock()
			// Double check.
			if f.seenFindOnce[mi.Identity] {
				f.muSeenFindOnce.Unlock()
				return FinderFoundOneOfManyRepetition
			}
			f.seenFindOnce[mi.Identity] = true
			f.muSeenFindOnce.Unlock()
			r = FinderFoundOneOfMany
		}
		return r
	} else {
		return f.doCheckOne(sid, v, depth)
	}
}

func (f *Finder) doCheckOne(sid *searchID, v Identity, depth int) FinderResult {
	id2 := Unwrap(v)
	if id2 == Anonymous {
		return FinderNotFound
	}
	id := sid.id
	if sid.hasEqer {
		if sid.eqer.Eq(id2) {
			return FinderFound
		}
	} else if id == id2 {
		return FinderFound
	}

	if f.cfg.Exact {
		return FinderNotFound
	}

	if id2 == nil {
		return FinderNotFound
	}

	if id2 == GenghisKhan {
		return FinderFound
	}

	if id.IdentifierBase() == id2.IdentifierBase() {
		return FinderFound
	}

	if sid.isDp && sid.dp.IsProbablyDependent(id2) {
		return FinderFound
	}

	if sid.isPeq && sid.peq.ProbablyEq(id2) {
		return FinderFound
	}

	if pdep, ok := id2.(IsProbablyDependencyProvider); ok && pdep.IsProbablyDependency(id) {
		return FinderFound
	}

	if peq, ok := id2.(compare.ProbablyEqer); ok && peq.ProbablyEq(id) {
		return FinderFound
	}

	return FinderNotFound
}

// FinderConfig provides configuration for the Finder.
// Note that we by default will use a strategy where probable matches are
// good enough. The primary use case for this is to identity the change set
// for a given changed identity (e.g. a template), and we don't want to
// have any false negatives there, but some false positives are OK. Also, speed is important.
type FinderConfig struct {
	// Match exact matches only.
	Exact bool
}

// ManagerIdentity wraps a pair of Identity and Manager.
type ManagerIdentity struct {
	Identity
	Manager
}

func (p ManagerIdentity) String() string {
	return fmt.Sprintf("%s:%s", p.Identity.IdentifierBase(), p.Manager.IdentifierBase())
}

type searchID struct {
	id      Identity
	isDp    bool
	isPeq   bool
	hasEqer bool

	maxDepth int

	seen  map[Manager]bool
	queue []bfsItem

	dp   IsProbablyDependentProvider
	peq  compare.ProbablyEqer
	eqer compare.Eqer
}
