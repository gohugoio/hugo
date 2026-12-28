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

// Package provides ways to identify values in Hugo. Used for dependency tracking etc.
package identity_test

import (
	"sync"
	"testing"

	qt "github.com/frankban/quicktest"
	"github.com/gohugoio/hugo/identity"
)

func TestFinderMaxDepthCache(t *testing.T) {
	c := qt.New(t)

	// Chain: m0 -> m1 -> m2 -> m3 -> m4 -> target.
	// Distance (levels): m4=0, m3=1, m2=2, m1=3, m0=4.
	target := identity.StringIdentity("target")
	m4 := identity.NewManager()
	m4.AddIdentity(target)
	m3 := identity.NewManager()
	m3.AddIdentity(m4)
	m2 := identity.NewManager()
	m2.AddIdentity(m3)
	m1 := identity.NewManager()
	m1.AddIdentity(m2)
	m0 := identity.NewManager()
	m0.AddIdentity(m1)

	t.Run("Deep then shallow", func(t *testing.T) {
		f := identity.NewFinder(identity.FinderConfig{})
		c.Assert(f.Contains(target, m0, 50), qt.Equals, identity.FinderFound)
		c.Assert(f.Contains(target, m0, 2), qt.Equals, identity.FinderNotFound)
		c.Assert(f.Contains(target, m1, 2), qt.Equals, identity.FinderNotFound)
		c.Assert(f.Contains(target, m2, 2), qt.Equals, identity.FinderFound)
		// Ensure m2's level-0 hit does not snowball to m1 at maxDepth=2.
		c.Assert(f.Contains(target, m1, 2), qt.Equals, identity.FinderNotFound)
	})

	t.Run("Shallow then deep", func(t *testing.T) {
		f := identity.NewFinder(identity.FinderConfig{})
		c.Assert(f.Contains(target, m0, 1), qt.Equals, identity.FinderNotFound)
		c.Assert(f.Contains(target, m0, 3), qt.Equals, identity.FinderNotFound)
		c.Assert(f.Contains(target, m0, 4), qt.Equals, identity.FinderFound)
		c.Assert(f.Contains(target, m0, -1), qt.Equals, identity.FinderFound)
		c.Assert(f.Contains(target, m0, 2), qt.Equals, identity.FinderNotFound)
	})

	t.Run("Bottom up does not snowball", func(t *testing.T) {
		f := identity.NewFinder(identity.FinderConfig{})
		c.Assert(f.Contains(target, m4, 2), qt.Equals, identity.FinderFound)
		c.Assert(f.Contains(target, m3, 2), qt.Equals, identity.FinderFound)
		c.Assert(f.Contains(target, m2, 2), qt.Equals, identity.FinderFound)
		c.Assert(f.Contains(target, m1, 2), qt.Equals, identity.FinderNotFound)
		c.Assert(f.Contains(target, m0, 2), qt.Equals, identity.FinderNotFound)
	})

	t.Run("Concurrent mixed depths", func(t *testing.T) {
		f := identity.NewFinder(identity.FinderConfig{})
		var wg sync.WaitGroup
		for range 16 {
			wg.Go(func() {
				for range 50 {
					c.Check(f.Contains(target, m0, 50), qt.Equals, identity.FinderFound)
					c.Check(f.Contains(target, m0, 2), qt.Equals, identity.FinderNotFound)
					c.Check(f.Contains(target, m1, 2), qt.Equals, identity.FinderNotFound)
					c.Check(f.Contains(target, m2, 2), qt.Equals, identity.FinderFound)
					c.Check(f.Contains(target, m1, 3), qt.Equals, identity.FinderFound)
				}
			})
		}
		wg.Wait()
	})
}

func TestFinderDiamondAndCycles(t *testing.T) {
	c := qt.New(t)

	t.Run("Diamond shorter path", func(t *testing.T) {
		// m0 -> m1 -> m2 -> m3 -> target (level 3)
		// m0 -> m2 -> m3 -> target (level 2)
		target := identity.StringIdentity("target")
		m3 := identity.NewManager()
		m3.AddIdentity(target)
		m2 := identity.NewManager()
		m2.AddIdentity(m3)
		m1 := identity.NewManager()
		m1.AddIdentity(m2)
		m0 := identity.NewManager()
		m0.AddIdentity(m1, m2)

		for range 50 {
			f := identity.NewFinder(identity.FinderConfig{})
			c.Assert(f.Contains(target, m0, 2), qt.Equals, identity.FinderFound)
			c.Assert(f.Contains(target, m0, 1), qt.Equals, identity.FinderNotFound)
		}
	})

	t.Run("Cycle does not poison cache", func(t *testing.T) {
		// a <-> b, a -> target, c -> b, d -> b.
		target := identity.StringIdentity("target")
		missing := identity.StringIdentity("missing")
		a := identity.NewManager()
		b := identity.NewManager()
		c1 := identity.NewManager()
		d := identity.NewManager()
		a.AddIdentity(b, target)
		b.AddIdentity(a)
		c1.AddIdentity(b)
		d.AddIdentity(b)

		for range 50 {
			f := identity.NewFinder(identity.FinderConfig{})
			c.Assert(f.Contains(target, a, 2), qt.Equals, identity.FinderFound)
			c.Assert(f.Contains(target, c1, 2), qt.Equals, identity.FinderFound)
			c.Assert(f.Contains(target, c1, 1), qt.Equals, identity.FinderNotFound)
			c.Assert(f.Contains(target, d, 2), qt.Equals, identity.FinderFound)
			c.Assert(f.Contains(missing, a, 2), qt.Equals, identity.FinderNotFound)
			c.Assert(f.Contains(missing, b, 50), qt.Equals, identity.FinderNotFound)
			c.Assert(f.Contains(missing, c1, -1), qt.Equals, identity.FinderNotFound)
		}
	})

	t.Run("Cycle shared subgraph does not poison cache", func(t *testing.T) {
		// a -> b -> n -> a, a -> d -> n, a -> target.
		target := identity.StringIdentity("target")
		a := identity.NewManager()
		b := identity.NewManager()
		n := identity.NewManager()
		d := identity.NewManager()
		a.AddIdentity(b, d, target)
		b.AddIdentity(n)
		d.AddIdentity(n)
		n.AddIdentity(a)

		for range 50 {
			f := identity.NewFinder(identity.FinderConfig{})
			c.Assert(f.Contains(target, a, 4), qt.Equals, identity.FinderFound)
			c.Assert(f.Contains(target, d, 2), qt.Equals, identity.FinderFound)
			c.Assert(f.Contains(target, d, 1), qt.Equals, identity.FinderNotFound)
		}
	})
}

func BenchmarkFinder(b *testing.B) {
	m1 := identity.NewManager()
	m2 := identity.NewManager()
	m3 := identity.NewManager()
	m1.AddIdentity(
		testIdentity{"base", "id1", "", "pe1"},
		testIdentity{"base2", "id2", "eq1", ""},
		m2,
		m3,
	)

	b4 := testIdentity{"base4", "id4", "", ""}
	b5 := testIdentity{"base5", "id5", "", ""}

	m2.AddIdentity(b4)

	f := identity.NewFinder(identity.FinderConfig{})

	b.Run("Find one", func(b *testing.B) {
		for b.Loop() {
			r := f.Contains(b4, m1, -1)
			if r == 0 {
				b.Fatal("not found")
			}
		}
	})

	b.Run("Find none", func(b *testing.B) {
		for b.Loop() {
			r := f.Contains(b5, m1, -1)
			if r > 0 {
				b.Fatal("found")
			}
		}
	})
}
