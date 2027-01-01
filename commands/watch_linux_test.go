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

package commands

import (
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
	"time"

	qt "github.com/frankban/quicktest"
)

func TestWatchHelper(t *testing.T) {
	if dir := os.Getenv("HUGO_TEST_WATCH_DIR"); dir != "" {
		qt.New(t).Assert(Execute([]string{"--watch", "--source", dir}), qt.IsNil)
	}
}

// See issue 15579.
func TestWatchRenamedDirectorySubdirectories(t *testing.T) {
	c := qt.New(t)
	dir := t.TempDir()
	write := func(name, content string) {
		name = filepath.Join(dir, name)
		c.Assert(os.MkdirAll(filepath.Dir(name), 0o755), qt.IsNil)
		c.Assert(os.WriteFile(name, []byte(content), 0o644), qt.IsNil)
	}
	page := func(version string) string {
		return "+++\ntitle = 'Note'\nversion = '" + version + "'\n+++\n"
	}
	write("hugo.toml", "baseURL = 'https://example.org/'\n")
	write("layouts/home.html", "{{ range .Site.RegularPages }}{{ .RelPermalink }}={{ .Params.version }};{{ end }}")
	write("content/library/original/anchor.md", page("anchor"))
	write("content/library/original/nested/deeper/note.md", page("one"))
	write("content/library/original-sibling/deep/other.md", page("sibling"))

	logName := filepath.Join(t.TempDir(), "watch.log")
	logFile, err := os.Create(logName)
	c.Assert(err, qt.IsNil)
	defer logFile.Close()
	cmd := exec.Command(os.Args[0], "-test.run=^TestWatchHelper$")
	cmd.Env = append(os.Environ(), "HUGO_TEST_WATCH_DIR="+dir)
	cmd.Stdout, cmd.Stderr = logFile, logFile
	c.Assert(cmd.Start(), qt.IsNil)
	t.Cleanup(func() {
		c.Check(cmd.Process.Signal(os.Interrupt), qt.IsNil)
		c.Check(cmd.Wait(), qt.IsNil)
		if t.Failed() {
			log, _ := os.ReadFile(logName)
			t.Logf("watch log:\n%s", log)
		}
	})

	waitFor := func(name, want string) {
		c.Helper()
		var data []byte
		deadline := time.Now().Add(15 * time.Second)
		for time.Now().Before(deadline) {
			data, _ = os.ReadFile(name)
			if strings.Contains(string(data), want) {
				return
			}
			time.Sleep(20 * time.Millisecond)
		}
		c.Assert(string(data), qt.Contains, want, qt.Commentf("waiting for %s", name))
	}
	output := filepath.Join(dir, "public/index.html")
	waitFor(logName, "Press Ctrl+C to stop")
	waitFor(output, "/library/original/nested/deeper/note/=one")

	write("content/library/original/nested/deeper/note.md", page("two"))
	waitFor(output, "/library/original/nested/deeper/note/=two")

	c.Assert(os.Rename(filepath.Join(dir, "content/library/original"), filepath.Join(dir, "content/library/renamed")), qt.IsNil)
	waitFor(output, "/library/renamed/nested/deeper/note/=two")
	write("content/library/renamed/nested/deeper/note.md", page("three"))
	waitFor(output, "/library/renamed/nested/deeper/note/=three")

	write("content/library/original-sibling/deep/other.md", page("still-watched"))
	waitFor(logName, "Source changed /library/original-sibling/deep/other.md")
}
