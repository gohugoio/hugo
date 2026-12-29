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
	"sync"
)

var needsCopyCache sync.Map // reflect.Type => bool

// Clone returns a deep copy of v, for defaults that are used without Decode.
//
// Unexported fields, and pointers to types that have them, are not deep copied.
// v must not contain cycles.
func Clone[T any](v T) T {
	deepCopy(reflect.ValueOf(&v).Elem())
	return v
}

// deepCopy replaces the maps, slices and pointers reachable from v with copies.
// v must be settable.
//
// Types with unexported fields manage their own state: These fields are left as
// is, and pointers to such types (e.g. *regexp.Regexp) are shared.
func deepCopy(v reflect.Value) {
	if !needsCopy(v.Type()) {
		return
	}

	switch v.Kind() {
	case reflect.Pointer:
		if v.IsNil() {
			return
		}
		p := reflect.New(v.Type().Elem())
		p.Elem().Set(v.Elem())
		deepCopy(p.Elem())
		v.Set(p)
	case reflect.Interface:
		if v.IsNil() || !needsCopy(v.Elem().Type()) {
			return
		}
		v.Set(copyOf(v.Elem()))
	case reflect.Map:
		if v.IsNil() {
			return
		}
		m := reflect.MakeMapWithSize(v.Type(), v.Len())
		for iter := v.MapRange(); iter.Next(); {
			m.SetMapIndex(iter.Key(), copyOf(iter.Value()))
		}
		v.Set(m)
	case reflect.Slice:
		if v.IsNil() {
			return
		}
		s := reflect.MakeSlice(v.Type(), v.Len(), v.Len())
		reflect.Copy(s, v)
		deepCopyElements(s)
		v.Set(s)
	case reflect.Array:
		deepCopyElements(v)
	case reflect.Struct:
		for i := range v.NumField() {
			if isCopyableField(v.Type().Field(i)) {
				deepCopy(v.Field(i))
			}
		}
	}
}

func deepCopyElements(v reflect.Value) {
	if !needsCopy(v.Type().Elem()) {
		return
	}
	for i := range v.Len() {
		deepCopy(v.Index(i))
	}
}

// copyOf returns a deep copy of v, which does not need to be settable.
func copyOf(v reflect.Value) reflect.Value {
	if !needsCopy(v.Type()) {
		return v
	}
	c := reflect.New(v.Type()).Elem()
	c.Set(v)
	deepCopy(c)
	return c
}

// needsCopy reports whether values of the given type may hold memory that would be
// shared if just assigned.
func needsCopy(typ reflect.Type) bool {
	switch typ.Kind() {
	case reflect.Map, reflect.Slice, reflect.Interface:
		return true
	case reflect.Array:
		return needsCopy(typ.Elem())
	case reflect.Pointer:
		return !isOpaque(typ.Elem())
	case reflect.Struct:
		if v, found := needsCopyCache.Load(typ); found {
			return v.(bool)
		}
		var b bool
		for f := range typ.Fields() {
			if isCopyableField(f) && needsCopy(f.Type) {
				b = true
				break
			}
		}
		needsCopyCache.Store(typ, b)
		return b
	default:
		return false
	}
}

// isCopyableField reports whether f, or in the case of embedded structs, its fields,
// can be set.
func isCopyableField(f reflect.StructField) bool {
	return f.IsExported() || (f.Anonymous && f.Type.Kind() == reflect.Struct)
}

func isOpaque(typ reflect.Type) bool {
	if typ.Kind() != reflect.Struct {
		return false
	}
	for f := range typ.Fields() {
		if !isCopyableField(f) {
			return true
		}
	}
	return false
}
