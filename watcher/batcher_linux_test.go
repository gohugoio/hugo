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

package watcher

import (
	"os"
	"path/filepath"
	"testing"
	"time"

	qt "github.com/frankban/quicktest"
	"github.com/fsnotify/fsnotify"
)

// See issue 15579.
func TestWatchRemovesMovedDirectoryDescendants(t *testing.T) {
	c := qt.New(t)
	dir := t.TempDir()
	root := filepath.Join(dir, "root")
	old := filepath.Join(root, "section")
	sibling := filepath.Join(root, "section-other")
	for _, path := range []string{filepath.Join(old, "one", "two"), filepath.Join(sibling, "one")} {
		c.Assert(os.MkdirAll(path, 0o755), qt.IsNil)
	}

	w, err := New(20*time.Millisecond, time.Second, false)
	c.Assert(err, qt.IsNil)
	t.Cleanup(w.Close)
	for _, path := range []string{root, old, filepath.Join(old, "one"), filepath.Join(old, "one", "two"), sibling, filepath.Join(sibling, "one")} {
		c.Assert(w.Add(path), qt.IsNil)
	}
	lister, ok := w.FileWatcher.(interface{ WatchList() []string })
	c.Assert(ok, qt.IsTrue)

	waitForEvent := func(name string, op fsnotify.Op) {
		c.Helper()
		timer := time.NewTimer(5 * time.Second)
		defer timer.Stop()
		for {
			select {
			case events := <-w.Events:
				for _, ev := range events {
					if ev.Name == name && ev.Has(op) {
						return
					}
				}
			case err := <-w.Errors():
				c.Assert(err, qt.IsNil)
			case <-timer.C:
				c.Fatalf("timed out waiting for %s: %s", op, name)
			}
		}
	}

	c.Assert(os.Rename(old, filepath.Join(dir, "outside")), qt.IsNil)
	waitForEvent(old, fsnotify.Rename)

	paths := lister.WatchList()
	c.Assert(paths, qt.Not(qt.Contains), filepath.Join(old, "one"))
	c.Assert(paths, qt.Not(qt.Contains), filepath.Join(old, "one", "two"))
	c.Assert(paths, qt.Contains, sibling)
	c.Assert(paths, qt.Contains, filepath.Join(sibling, "one"))

	filename := filepath.Join(sibling, "one", "changed")
	c.Assert(os.WriteFile(filename, []byte("changed"), 0o644), qt.IsNil)
	waitForEvent(filename, fsnotify.Create)
}
