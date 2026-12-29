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

package allconfig_test

import (
	"testing"

	qt "github.com/frankban/quicktest"
	"github.com/gohugoio/hugo/config"
	"github.com/gohugoio/hugo/config/allconfig"
	"github.com/spf13/afero"
)

func TestLoadConfigFlagsOverrideNested(t *testing.T) {
	t.Parallel()
	c := qt.New(t)

	fs := afero.NewMemMapFs()
	c.Assert(afero.WriteFile(fs, "hugo.toml", []byte(`
baseURL = "https://example.org/"
[internal]
watch = false
[minify]
minifyOutput = false
disableXML = true
[deployment]
maxDeletes = -1
dryRun = false
workers = 3
`), 0o666), qt.IsNil)

	flags := config.New()
	flags.Set("internal.watch", true)
	flags.Set("minify.minifyOutput", true)
	flags.Set("deployment.maxDeletes", 5)
	flags.Set("deployment.dryRun", true)

	configs, err := allconfig.LoadConfig(allconfig.ConfigSourceDescriptor{
		Fs:       fs,
		Filename: "hugo.toml",
		Flags:    flags,
		Environ:  []string{"HUGO_DEPLOYMENT_MAXDELETES=6", "HUGO_DEPLOYMENT_WORKERS=4"},
	})
	c.Assert(err, qt.IsNil)

	conf := configs.Base
	c.Assert(conf.Internal.Watch, qt.IsTrue)
	c.Assert(conf.Minify.MinifyOutput, qt.IsTrue)
	c.Assert(conf.Minify.DisableXML, qt.IsTrue)
	c.Assert(conf.Deployment.MaxDeletes, qt.Equals, 5)
	c.Assert(conf.Deployment.DryRun, qt.IsTrue)
	c.Assert(conf.Deployment.Workers, qt.Equals, 4)

	// The flags must be left as is.
	c.Assert(flags.Get("minify"), qt.HasLen, 1)
}
