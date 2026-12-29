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
	"fmt"
	"reflect"
	"strings"
	"sync"
)

const tagName = "mapstructure"

var (
	unmarshalerType = reflect.TypeFor[Unmarshaler]()

	unmarshalerCache sync.Map // reflect.Type => bool
	structInfoCache  sync.Map // reflect.Type => *structInfo
)

type field struct {
	name   string
	index  []int
	isRune bool
}

type structInfo struct {
	fields []field
	byName map[string]int // Lower case name to index in fields.
}

func getStructInfo(typ reflect.Type) (*structInfo, error) {
	if v, found := structInfoCache.Load(typ); found {
		return v.(*structInfo), nil
	}
	info := &structInfo{byName: make(map[string]int)}
	if err := info.addFields(typ, nil); err != nil {
		return nil, err
	}
	v, _ := structInfoCache.LoadOrStore(typ, info)
	return v.(*structInfo), nil
}

func (s *structInfo) addFields(typ reflect.Type, parent []int) error {
	for f := range typ.Fields() {
		name, opts, _ := strings.Cut(f.Tag.Get(tagName), ",")
		if name == "-" {
			continue
		}
		if name == "" {
			name = f.Name
		}

		// Cap the slice to make sure that siblings do not share memory.
		index := append(parent[:len(parent):len(parent)], f.Index...)

		var isRune bool
		switch opts {
		case "":
		case "squash":
			if f.Type.Kind() != reflect.Struct {
				return fmt.Errorf("%s.%s: squash needs a struct, got %s", typ, f.Name, f.Type)
			}
			if !f.IsExported() && !f.Anonymous {
				return fmt.Errorf("%s.%s: squash needs an exported or embedded field", typ, f.Name)
			}
			if err := s.addFields(f.Type, index); err != nil {
				return err
			}
			continue
		case "rune":
			if f.Type.Kind() != reflect.Int32 {
				return fmt.Errorf("%s.%s: rune needs a rune, got %s", typ, f.Name, f.Type)
			}
			isRune = true
		default:
			return fmt.Errorf("%s.%s: unknown tag option %q", typ, f.Name, opts)
		}

		if !f.IsExported() {
			continue
		}

		key := strings.ToLower(name)
		if i, found := s.byName[key]; found {
			return fmt.Errorf("%s.%s: the name %q is already used by %q", typ, f.Name, name, s.fields[i].name)
		}
		s.byName[key] = len(s.fields)
		s.fields = append(s.fields, field{name: name, index: index, isRune: isRune})
	}
	return nil
}

func implementsUnmarshaler(typ reflect.Type) bool {
	if typ.PkgPath() == "" {
		// Predeclared or unnamed.
		return false
	}
	if v, found := unmarshalerCache.Load(typ); found {
		return v.(bool)
	}
	b := reflect.PointerTo(typ).Implements(unmarshalerType)
	unmarshalerCache.Store(typ, b)
	return b
}
