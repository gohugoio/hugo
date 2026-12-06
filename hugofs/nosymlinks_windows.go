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

package hugofs

import (
	"os"
	"syscall"
)

// isSymlink reports whether fi is a symlink or a Windows directory junction
// (or other directory name-surrogate reparse point).
// Since Go 1.23 (winsymlink=1), junctions report ModeIrregular without ModeDir,
// while Win32FileAttributeData still carries FILE_ATTRIBUTE_DIRECTORY;
// non-surrogate reparse points like OneDrive cloud files/dirs do not match this.
func isSymlink(fi os.FileInfo) bool {
	m := fi.Mode()
	if m&os.ModeSymlink != 0 {
		return true
	}
	if m&os.ModeIrregular == 0 || m.IsDir() {
		return false
	}
	if data, ok := fi.Sys().(*syscall.Win32FileAttributeData); ok {
		return data.FileAttributes&syscall.FILE_ATTRIBUTE_DIRECTORY != 0
	}
	return false
}
