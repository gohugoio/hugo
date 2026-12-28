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

//go:build windows

package hexec

import (
	"os"
	"path/filepath"
	"testing"

	qt "github.com/frankban/quicktest"
	"github.com/gohugoio/hugo/common/loggers"
	"github.com/gohugoio/hugo/config/security"
	"github.com/gohugoio/hugo/htesting"
)

func TestCheckNodeJunctions(t *testing.T) {
	c := qt.New(t)

	base := t.TempDir()
	site := filepath.Join(base, "site")
	outside := filepath.Join(base, "outside")
	danglingTarget := filepath.Join(base, "danglingtarget")
	c.Assert(os.MkdirAll(filepath.Join(site, "assets", "css"), 0o755), qt.IsNil)
	c.Assert(os.MkdirAll(filepath.Join(site, "node_modules"), 0o755), qt.IsNil)
	c.Assert(os.MkdirAll(outside, 0o755), qt.IsNil)
	c.Assert(os.MkdirAll(danglingTarget, 0o755), qt.IsNil)
	c.Assert(os.WriteFile(filepath.Join(outside, "secret.txt"), []byte("secret"), 0o644), qt.IsNil)
	c.Assert(os.WriteFile(filepath.Join(site, "assets", "ok.js"), []byte("ok"), 0o644), qt.IsNil)

	// Internal junction pointing inside the site (e.g. pnpm/npm workspaces).
	internalJunc := filepath.Join(site, "node_modules", "internal")
	c.Assert(htesting.CreateJunction(filepath.Join(site, "assets"), internalJunc), qt.IsNil)

	// Dangling junction (target removed after creation).
	danglingJunc := filepath.Join(site, "dangling")
	c.Assert(htesting.CreateJunction(danglingTarget, danglingJunc), qt.IsNil)
	c.Assert(os.Remove(danglingTarget), qt.IsNil)

	newExec := func(allowRead ...string) *Exec {
		sc := security.DefaultConfig
		sc.Node.Permissions.AllowRead = allowRead
		return New(sc, site, loggers.NewDefault())
	}

	c.Run("Internal and dangling junctions inside", func(c *qt.C) {
		e := newExec(".")
		c.Assert(e.checkNodeSymlinks("allowRead", e.nodeReadRoots("")), qt.IsNil)
		c.Assert(e.CheckReadPath(filepath.Join(internalJunc, "ok.js")), qt.IsNil)
		c.Assert(e.CheckReadPath(filepath.Join(danglingJunc, "missing.js")), qt.IsNil)
	})

	outsideJunc := filepath.Join(site, "assets", "css", "junc")
	c.Assert(htesting.CreateJunction(outside, outsideJunc), qt.IsNil)

	c.Run("Junction outside", func(c *qt.C) {
		e := newExec(".")
		err := e.checkNodeSymlinks("allowRead", e.nodeReadRoots(""))
		c.Assert(err, qt.ErrorMatches, `symlink ".*junc" resolves to ".*outside" outside .*allowRead`)
		err = e.CheckReadPath(filepath.Join(outsideJunc, "secret.txt"))
		c.Assert(err, qt.ErrorMatches, `".*secret.txt" resolves to ".*secret.txt" outside the project.*allowRead.*`)
	})

	c.Run("Target added to allowRead", func(c *qt.C) {
		e := newExec(".", outside)
		c.Assert(e.checkNodeSymlinks("allowRead", e.nodeReadRoots("")), qt.IsNil)
		c.Assert(e.CheckReadPath(filepath.Join(outsideJunc, "secret.txt")), qt.IsNil)
	})
}
