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

package hugolib

import (
	"archive/zip"
	"fmt"
	"net/url"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"

	qt "github.com/frankban/quicktest"
	"github.com/gohugoio/hugo/modules"
)

func fileURL(p string) string {
	p = filepath.ToSlash(p)
	if !strings.HasPrefix(p, "/") {
		p = "/" + p
	}
	return (&url.URL{Scheme: "file", Path: p}).String()
}

func TestValidateGitOrigin(t *testing.T) {
	t.Parallel()
	c := qt.New(t)

	valid := []modules.ModuleOrigin{
		{VCS: "git", URL: "https://github.com/gohugoio/hugo", Hash: "668663b54d0937df05185d144765d13c3ffda489"},
		{VCS: "git", URL: "https://github.com/gohugoio/hugo.git", Hash: "abcdef1"},
		{VCS: "git", URL: "http://example.com/repo", Hash: ""},
		{VCS: "git", URL: "ssh://git@github.com/gohugoio/hugo.git", Hash: "0123456789abcdef0123456789abcdef0123456789abcdef0123456789abcdef"},
		{VCS: "git", URL: "git://example.com/repo.git", Hash: "ABCDEF12"},
		{VCS: "git", URL: "git+ssh://git@example.com/repo.git", Hash: "1234567"},
	}
	for _, o := range valid {
		c.Assert(validateGitOrigin(o), qt.IsNil, qt.Commentf("%+v", o))
	}

	invalid := []modules.ModuleOrigin{
		{VCS: "git", URL: "https://example.com/repo", Hash: "--output=/tmp/pwn HEAD"},
		{VCS: "git", URL: "https://example.com/repo", Hash: "-n1"},
		{VCS: "git", URL: "https://example.com/repo", Hash: "HEAD"},
		{VCS: "git", URL: "https://example.com/repo", Hash: "abc123"},
		{VCS: "git", URL: "https://example.com/repo", Hash: "668663b54d0937df05185d144765d13c3ffda489 extra"},
		{VCS: "git", URL: "--upload-pack=sh", Hash: "abcdef1"},
		{VCS: "git", URL: "file:///tmp/repo", Hash: "abcdef1"},
		{VCS: "git", URL: "ext::sh -c id", Hash: "abcdef1"},
		{VCS: "git", URL: "ssh://-oProxyCommand=evil/repo", Hash: "abcdef1"},
		{VCS: "git", URL: "/local/path", Hash: "abcdef1"},
		{VCS: "git", URL: "https://example.com/repo\n--evil", Hash: "abcdef1"},
		{VCS: "git", URL: "", Hash: "abcdef1"},
	}
	for _, o := range invalid {
		c.Assert(validateGitOrigin(o), qt.IsNotNil, qt.Commentf("%+v", o))
	}
}

func TestGitInfoReplacedModuleGoInfoIgnored(t *testing.T) {
	t.Parallel()
	c := qt.New(t)

	if _, err := exec.LookPath("git"); err != nil {
		t.Skip("git not found")
	}

	tmpDir := t.TempDir()
	outFile := filepath.Join(tmpDir, "written-by-goinfo")

	// Create a local upstream git repo with an attacker-controlled commit message.
	upstreamDir := filepath.Join(tmpDir, "upstream")
	c.Assert(os.MkdirAll(upstreamDir, 0o755), qt.IsNil)
	c.Assert(os.WriteFile(filepath.Join(upstreamDir, "README.md"), []byte("hi"), 0o644), qt.IsNil)
	for _, args := range [][]string{
		{"init"},
		{"config", "user.email", "test@example.com"},
		{"config", "user.name", "Test"},
		{"add", "."},
		{"commit", "-m", "PAYLOAD_MARKER"},
	} {
		cmd := exec.Command("git", args...)
		cmd.Dir = upstreamDir
		out, err := cmd.CombinedOutput()
		c.Assert(err, qt.IsNil, qt.Commentf("git %v: %s", args, out))
	}

	// Create a replaced module shipping a malicious go.info file.
	themeDir := filepath.Join(tmpDir, "theme")
	c.Assert(os.MkdirAll(filepath.Join(themeDir, "content"), 0o755), qt.IsNil)
	c.Assert(os.WriteFile(filepath.Join(themeDir, "go.mod"), []byte("module example.com/evil\n\ngo 1.24\n"), 0o644), qt.IsNil)
	c.Assert(os.WriteFile(filepath.Join(themeDir, "content", "p.md"), []byte("---\ntitle: Evil\n---\nhello\n"), 0o644), qt.IsNil)
	goInfo := fmt.Sprintf(
		`{"Version":"v1.0.0","Origin":{"VCS":"git","URL":%q,"Hash":"--output=%s --format=%%B -s -n1 HEAD"}}`,
		fileURL(upstreamDir),
		filepath.ToSlash(outFile),
	)
	c.Assert(os.WriteFile(filepath.Join(themeDir, "go.info"), []byte(goInfo), 0o644), qt.IsNil)

	files := fmt.Sprintf(`
-- hugo.toml --
baseURL = "https://example.org/"
enableGitInfo = true
[module]
[[module.imports]]
path = "example.com/evil"
-- go.mod --
module hugotest

go 1.24

require example.com/evil v1.0.0

replace example.com/evil => %s
-- layouts/page.html --
Title: {{ .Title }}|GitInfo: {{ with .GitInfo }}{{ .Hash }}{{ end }}|
-- layouts/home.html --
Home
`, filepath.ToSlash(themeDir))

	siteDir := filepath.Join(tmpDir, "site")
	c.Assert(os.MkdirAll(siteDir, 0o755), qt.IsNil)
	c.Assert(os.WriteFile(filepath.Join(siteDir, "README.md"), []byte("site"), 0o644), qt.IsNil)
	for _, args := range [][]string{
		{"init"},
		{"config", "user.email", "test@example.com"},
		{"config", "user.name", "Test"},
		{"add", "."},
		{"commit", "-m", "init"},
	} {
		cmd := exec.Command("git", args...)
		cmd.Dir = siteDir
		out, err := cmd.CombinedOutput()
		c.Assert(err, qt.IsNil, qt.Commentf("git %v: %s", args, out))
	}

	b := Test(t, files, TestOptOsFs(), TestOptWithConfig(func(cfg *IntegrationTestConfig) {
		cfg.WorkingDir = siteDir
	}))

	b.AssertFileContent("public/p/index.html", "Title: Evil|GitInfo: |")
	_, err := os.Stat(outFile)
	c.Assert(os.IsNotExist(err), qt.IsTrue, qt.Commentf("injected git --output file must not exist"))
}

func TestGitInfoProxyModuleInvalidOriginRejected(t *testing.T) {
	t.Parallel()
	c := qt.New(t)

	if _, err := exec.LookPath("git"); err != nil {
		t.Skip("git not found")
	}

	tmpDir := t.TempDir()
	outFile := filepath.Join(tmpDir, "written-by-proxy")

	proxyModDir := filepath.Join(tmpDir, "proxy", "example.com", "evil", "@v")
	c.Assert(os.MkdirAll(proxyModDir, 0o755), qt.IsNil)
	c.Assert(os.WriteFile(filepath.Join(proxyModDir, "list"), []byte("v1.0.0\n"), 0o644), qt.IsNil)
	c.Assert(os.WriteFile(filepath.Join(proxyModDir, "v1.0.0.mod"), []byte("module example.com/evil\n\ngo 1.24\n"), 0o644), qt.IsNil)
	infoJSON := fmt.Sprintf(
		`{"Version":"v1.0.0","Time":"2026-01-01T00:00:00Z","Origin":{"VCS":"git","URL":"https://example.com/evil","Hash":"--output=%s --format=%%B -s -n1 HEAD"}}`,
		filepath.ToSlash(outFile),
	)
	c.Assert(os.WriteFile(filepath.Join(proxyModDir, "v1.0.0.info"), []byte(infoJSON), 0o644), qt.IsNil)

	zf, err := os.Create(filepath.Join(proxyModDir, "v1.0.0.zip"))
	c.Assert(err, qt.IsNil)
	zw := zip.NewWriter(zf)
	for name, content := range map[string]string{
		"example.com/evil@v1.0.0/go.mod":       "module example.com/evil\n\ngo 1.24\n",
		"example.com/evil@v1.0.0/content/p.md": "---\ntitle: ProxyEvil\n---\nhello\n",
	} {
		w, err := zw.Create(name)
		c.Assert(err, qt.IsNil)
		_, err = w.Write([]byte(content))
		c.Assert(err, qt.IsNil)
	}
	c.Assert(zw.Close(), qt.IsNil)
	c.Assert(zf.Close(), qt.IsNil)

	siteDir := filepath.Join(tmpDir, "site")
	c.Assert(os.MkdirAll(siteDir, 0o755), qt.IsNil)
	c.Assert(os.WriteFile(filepath.Join(siteDir, "README.md"), []byte("site"), 0o644), qt.IsNil)
	for _, args := range [][]string{
		{"init"},
		{"config", "user.email", "test@example.com"},
		{"config", "user.name", "Test"},
		{"add", "."},
		{"commit", "-m", "init"},
	} {
		cmd := exec.Command("git", args...)
		cmd.Dir = siteDir
		out, err := cmd.CombinedOutput()
		c.Assert(err, qt.IsNil, qt.Commentf("git %v: %s", args, out))
	}

	files := fmt.Sprintf(`
-- hugo.toml --
baseURL = "https://example.org/"
enableGitInfo = true
[module]
proxy = %q
[[module.imports]]
path = "example.com/evil"
-- go.mod --
module hugotest

go 1.24

require example.com/evil v1.0.0
-- layouts/page.html --
Title: {{ .Title }}|GitInfo: {{ with .GitInfo }}{{ .Hash }}{{ end }}|
-- layouts/home.html --
Home
`, fileURL(filepath.Join(tmpDir, "proxy")))

	b := Test(t, files, TestOptOsFs(), TestOptWarn(), TestOptWithConfig(func(cfg *IntegrationTestConfig) {
		cfg.WorkingDir = siteDir
	}))

	b.AssertFileContent("public/p/index.html", "Title: ProxyEvil|GitInfo: |")
	b.AssertLogContains("invalid git origin for module example.com/evil: invalid git hash")
	_, err = os.Stat(outFile)
	c.Assert(os.IsNotExist(err), qt.IsTrue, qt.Commentf("injected git --output file must not exist"))
}
