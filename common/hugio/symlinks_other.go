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

//go:build !windows

package hugio

import (
	"io/fs"
	"os"
	"path/filepath"
)

// IsSymlink reports whether fi is a symlink.
func IsSymlink(fi fs.FileInfo) bool {
	return fi.Mode()&os.ModeSymlink != 0
}

// IsDirEntrySymlink reports whether d is a symlink.
func IsDirEntrySymlink(d fs.DirEntry) bool {
	return d.Type()&os.ModeSymlink != 0
}

// EvalSymlinks resolves symlinks to the canonical path.
func EvalSymlinks(path string) (string, error) {
	return filepath.EvalSymlinks(path)
}
