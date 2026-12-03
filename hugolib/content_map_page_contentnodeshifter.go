// Copyright 2025 The Hugo Authors. All rights reserved.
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

package hugolib

import (
	"fmt"

	"github.com/gohugoio/hugo/config"
	"github.com/gohugoio/hugo/hugolib/sitesmatrix"
	"github.com/gohugoio/hugo/resources/resource"
)

type contentNodeShifter struct {
	conf config.AllProvider // Used for logging/debugging.
}

func (s *contentNodeShifter) Delete(n contentNode, vec sitesmatrix.Vector) (contentNode, contentNode, bool, bool) {
	switch v := n.(type) {
	case contentNodesMap:
		deleted, wasDeleted := v[vec]
		if wasDeleted {
			delete(v, vec)
			resource.MarkStale(deleted)
		}
		return v, deleted, wasDeleted, len(v) == 0
	case contentNodeForSite:
		if v.siteVector() != vec {
			return v, nil, false, false
		}
		resource.MarkStale(v)
		return nil, v, true, true
	case contentNodes:
		var deleted, remaining contentNodes
		for _, nn := range v {
			updated, vv, ok, isEmpty := s.Delete(nn, vec)
			if ok {
				deleted = append(deleted, vv)
			}
			if !isEmpty {
				remaining = append(remaining, updated)
			}
		}
		if len(deleted) == 0 {
			return v, nil, false, false
		}
		return remaining, deleted, true, len(remaining) == 0
	default:
		vv := v.(contentNodeSingle) // Ensure single node.
		resource.MarkStale(vv)
		return nil, vv, true, true
	}
}

func (s *contentNodeShifter) DeleteFunc(v contentNode, f func(n contentNode) bool) (contentNode, bool) {
	switch ss := v.(type) {
	case contentNodeSingle:
		if f(ss) {
			resource.MarkStale(ss)
			return nil, true
		}
		return ss, false
	case contentNodes:
		var remaining contentNodes
		for _, n := range ss {
			if f(n) {
				resource.MarkStale(n)
			} else {
				remaining = append(remaining, n)
			}
		}
		return remaining, len(remaining) == 0
	case contentNodesMap:
		for k, n := range ss {
			if f(n) {
				resource.MarkStale(n)
				delete(ss, k)
			}
		}
		return ss, len(ss) == 0
	default:
		panic(fmt.Sprintf("DeleteFunc: unknown type %T", v))
	}
}

func (s *contentNodeShifter) ForEeachInAllDimensions(n contentNode, f func(contentNode) bool) {
	if n == nil {
		return
	}
	if v, ok := n.(interface {
		// Implemented by all the list nodes.
		ForEeachInAllDimensions(f func(contentNode) bool)
	}); ok {
		v.ForEeachInAllDimensions(f)
		return
	}
	f(n)
}

func (s *contentNodeShifter) ForEeachInDimension(n contentNode, vec sitesmatrix.Vector, d int, f func(contentNode) bool) {
LOOP1:
	for vec2, v := range cnh.contentNodeToSeq2(n) {
		for i, v := range vec2 {
			if i != d && v != vec[i] {
				continue LOOP1
			}
		}
		if !f(v) {
			return
		}
	}
}

func (s *contentNodeShifter) Insert(old, new contentNode) (contentNode, contentNode, bool) {
	new = new.(contentNodeSingle) // Ensure single node.

	switch vv := old.(type) {
	case contentNodeSingle:
		return contentNodes{vv, new}, old, false
	case contentNodes:
		s := make(contentNodes, 0, len(vv)+1)
		s = append(s, vv...)
		s = append(s, new)
		return s, old, false
	case contentNodesMap:
		switch new := new.(type) {
		case contentNodeForSite:
			oldp := vv[new.siteVector()]
			updated := oldp != new
			if updated {
				resource.MarkStale(oldp)
			}
			vv[new.siteVector()] = new
			return vv, oldp, updated
		default:
			s := make(contentNodes, 0, len(vv)+1)
			for _, v := range vv {
				s = append(s, v)
			}
			s = append(s, new)
			return s, vv, false
		}
	default:
		panic(fmt.Sprintf("Insert: unknown type %T", old))
	}
}

func (s *contentNodeShifter) Shift(n contentNode, siteVector sitesmatrix.Vector, fallback bool) (contentNode, bool) {
	lookup, ok := n.(contentNodeLookupContentNode)
	if !ok {
		panic(fmt.Sprintf("Shift: unknown type %T for %q", n, n.Path()))
	}

	exact := lookup.lookupContentNode(siteVector)
	if exact != nil {
		if !fallback {
			return exact, true
		}
		// If the exact match is backed by a file, return it directly.
		if wp, ok := exact.(contentNodeContentWeightProvider); ok && wp.contentWeight() > 0 {
			return exact, true
		}
		// The exact match is an auto page (not backed by a file).
		// Check if there's a file-backed complement that should take precedence.
		if vvv := cnh.findContentNodeForSiteVector(siteVector, fallback, cnh.contentNodeToSeq(n)); vvv != nil {
			return vvv, true
		}
		return exact, true
	}

	if !fallback {
		return nil, false
	}

	if match := cnh.findContentNodeForSiteVector(siteVector, fallback, cnh.contentNodeToSeq(n)); match != nil {
		if r, ok := match.(*resourceSource); ok && r.fi != nil && r.sv.Role() != siteVector.Role() {
			// Use the copy of the same file published for this role at the fallback language and version.
			vec := r.sv
			vec[sitesmatrix.Role] = siteVector.Role()
			if local, ok := lookup.lookupContentNode(vec).(*resourceSource); ok && local.nodeSourceEntryID() == r.nodeSourceEntryID() {
				return local, true
			}
		}
		return match, true
	}

	return nil, false
}
