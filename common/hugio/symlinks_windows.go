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

package hugio

import (
	"io/fs"
	"os"
	"path/filepath"
	"strings"
	"syscall"

	"golang.org/x/sys/windows"
)

// IsSymlink reports whether fi is a symlink or a Windows directory junction
// (or other directory name-surrogate reparse point).
// Since Go 1.23 (winsymlink=1), junctions report ModeIrregular without ModeDir,
// while Win32FileAttributeData still carries FILE_ATTRIBUTE_DIRECTORY;
// non-surrogate reparse points like OneDrive cloud files/dirs do not match this.
func IsSymlink(fi fs.FileInfo) bool {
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

// IsDirEntrySymlink reports whether d is a symlink or a Windows directory junction.
func IsDirEntrySymlink(d fs.DirEntry) bool {
	t := d.Type()
	if t&os.ModeSymlink != 0 {
		return true
	}
	if t&os.ModeIrregular == 0 || t.IsDir() {
		return false
	}
	fi, err := d.Info()
	if err != nil {
		return false
	}
	return IsSymlink(fi)
}

// EvalSymlinks resolves symlinks and Windows directory junctions to the canonical
// final path. Unlike filepath.EvalSymlinks, GetFinalPathNameByHandle follows
// junctions (IO_REPARSE_TAG_MOUNT_POINT) as well as symlinks.
func EvalSymlinks(path string) (string, error) {
	p := path
	if len(p) >= 248 && !strings.HasPrefix(p, `\\?\`) {
		if abs, err := filepath.Abs(p); err == nil && len(abs) >= 2 && abs[1] == ':' {
			p = `\\?\` + abs
		}
	}
	pathp, err := windows.UTF16PtrFromString(p)
	if err != nil {
		return "", &os.PathError{Op: "EvalSymlinks", Path: path, Err: err}
	}
	h, err := windows.CreateFile(
		pathp,
		0,
		windows.FILE_SHARE_READ|windows.FILE_SHARE_WRITE|windows.FILE_SHARE_DELETE,
		nil,
		windows.OPEN_EXISTING,
		windows.FILE_FLAG_BACKUP_SEMANTICS,
		0,
	)
	if err != nil {
		return "", &os.PathError{Op: "EvalSymlinks", Path: path, Err: err}
	}
	defer windows.CloseHandle(h)

	buf := make([]uint16, 256)
	for {
		n, err := windows.GetFinalPathNameByHandle(h, &buf[0], uint32(len(buf)), 0)
		if err != nil {
			return "", &os.PathError{Op: "EvalSymlinks", Path: path, Err: err}
		}
		if n < uint32(len(buf)) {
			s := windows.UTF16ToString(buf[:n])
			if strings.HasPrefix(s, `\\?\UNC\`) {
				return `\\` + s[len(`\\?\UNC\`):], nil
			}
			return strings.TrimPrefix(s, `\\?\`), nil
		}
		buf = make([]uint16, n)
	}
}
