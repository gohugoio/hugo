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

package mapstruct

import (
	"reflect"
	"strings"
)

// applyRenames returns m with renames applied. Only the maps that need to be
// changed are copied.
func (d *decoder) applyRenames(m map[string]any, renames []Rename) map[string]any {
	for _, r := range renames {
		oldPath, newPath := strings.Split(r.Old, "."), strings.Split(r.New, ".")
		v, found := lookup(m, oldPath)
		if !found {
			continue
		}
		d.info.Renamed = append(d.info.Renamed, r)
		m = withoutPath(m, oldPath)

		if _, found := lookup(m, newPath); found {
			continue
		}
		if r.Convert != nil {
			var ok bool
			if v, ok = r.Convert(v); !ok {
				continue
			}
		}
		m = withPath(m, newPath, v)
	}
	return m
}

func lookup(m map[string]any, path []string) (any, bool) {
	k, found := findKey(m, path[0])
	if !found || len(path) == 1 {
		return m[k], found
	}
	child, ok := copyToStringMap(m[k])
	if !ok {
		return nil, false
	}
	return lookup(child, path[1:])
}

// withoutPath returns a copy of m without the value at path, which must exist.
func withoutPath(m map[string]any, path []string) map[string]any {
	m, _ = copyToStringMap(m)
	k, _ := findKey(m, path[0])
	if len(path) == 1 {
		delete(m, k)
		return m
	}
	child, _ := copyToStringMap(m[k])
	m[k] = withoutPath(child, path[1:])
	return m
}

// withPath returns a copy of m with the value at path set to v.
// m is returned as is if there is something other than a map in the way.
func withPath(m map[string]any, path []string, v any) map[string]any {
	k, found := findKey(m, path[0])
	if !found {
		k = path[0]
	}
	if len(path) > 1 {
		child := map[string]any{}
		if m[k] != nil {
			var ok bool
			if child, ok = copyToStringMap(m[k]); !ok {
				return m
			}
		}
		v = withPath(child, path[1:], v)
	}
	m, _ = copyToStringMap(m)
	m[k] = v
	return m
}

func findKey(m map[string]any, key string) (string, bool) {
	if _, found := m[key]; found {
		return key, true
	}
	for k := range m {
		if strings.EqualFold(k, key) {
			return k, true
		}
	}
	return "", false
}

// copyToStringMap returns a shallow copy of v if it is a map.
func copyToStringMap(v any) (map[string]any, bool) {
	src := indirect(reflect.ValueOf(v))
	if src.Kind() != reflect.Map {
		return nil, false
	}
	m := make(map[string]any, src.Len())
	for iter := src.MapRange(); iter.Next(); {
		m[keyString(iter.Key())] = iter.Value().Interface()
	}
	return m, true
}
