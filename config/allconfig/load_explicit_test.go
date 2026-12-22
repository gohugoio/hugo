// Copyright The Hugo Authors
//
// Licensed under the Apache License, Version 2.0 (the "License");
// you may not use this file except in compliance with the License.
// You may obtain a copy of the License at
//
// http://www.apache.org/licenses/LICENSE-2.0
//
// Unless required by applicable law or agreed to in writing, software
// distributed under the License is distributed on an "AS IS" BASIS,
// WITHOUT WARRANTIES OR CONDITIONS OF ANY KIND, either express or implied.
// See the License for the specific language governing permissions and
// limitations under the License.

package allconfig

import (
	"testing"

	qt "github.com/frankban/quicktest"
	"github.com/spf13/afero"
)

func TestLoadConfigExplicitFilenameMustExist(t *testing.T) {
	c := qt.New(t)
	fs := afero.NewMemMapFs()
	c.Assert(fs.MkdirAll("myproject", 0o755), qt.IsNil)

	_, err := LoadConfig(ConfigSourceDescriptor{
		Fs:          fs,
		Filename:    "myproject/does-not-exist.toml",
		Environment: "production",
	})
	c.Assert(err, qt.Not(qt.IsNil))
	c.Assert(err.Error(), qt.Contains, "not found")
}

func TestLoadConfigExplicitConfigDir(t *testing.T) {
	c := qt.New(t)

	newFs := func() afero.Fs {
		fs := afero.NewMemMapFs()
		c.Assert(fs.MkdirAll("myproject/config", 0o755), qt.IsNil)
		return fs
	}

	// A directory the user named that does not exist is an error.
	fs := afero.NewMemMapFs()
	c.Assert(fs.MkdirAll("myproject", 0o755), qt.IsNil)
	_, err := LoadConfig(ConfigSourceDescriptor{
		Fs:           fs,
		ConfigDir:    "myproject/does-not-exist",
		ConfigDirSet: true,
		Environment:  "production",
	})
	c.Assert(err, qt.Not(qt.IsNil))
	c.Assert(err.Error(), qt.Contains, "config directory")
	c.Assert(err.Error(), qt.Contains, "not found")

	// The default config directory is not an error when it is absent.
	fs = afero.NewMemMapFs()
	c.Assert(fs.MkdirAll("myproject", 0o755), qt.IsNil)
	_, err = LoadConfig(ConfigSourceDescriptor{
		Fs:          fs,
		ConfigDir:   "myproject/config",
		Environment: "production",
	})
	c.Assert(err, qt.IsNil)

	// An explicit directory that exists but holds neither a _default nor an
	// environment subdirectory is a warning, not an error.
	_, err = LoadConfig(ConfigSourceDescriptor{
		Fs:           newFs(),
		ConfigDir:    "myproject/config",
		ConfigDirSet: true,
		Environment:  "production",
	})
	c.Assert(err, qt.IsNil)

	// An explicit path that is a file is an error.
	fs = afero.NewMemMapFs()
	c.Assert(fs.MkdirAll("myproject", 0o755), qt.IsNil)
	c.Assert(afero.WriteFile(fs, "myproject/config", []byte("x"), 0o644), qt.IsNil)
	_, err = LoadConfig(ConfigSourceDescriptor{
		Fs:           fs,
		ConfigDir:    "myproject/config",
		ConfigDirSet: true,
		Environment:  "production",
	})
	c.Assert(err, qt.Not(qt.IsNil))
	c.Assert(err.Error(), qt.Contains, "not a directory")
}
