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
	"errors"
	"regexp"
	"testing"
	"time"

	qt "github.com/frankban/quicktest"
	"github.com/google/go-cmp/cmp"
)

type m = map[string]any

type child struct {
	Name  string
	Count int
}

type shorthand struct {
	Enable bool
	Name   string
}

func (s *shorthand) UnmarshalMapstruct(v any) error {
	switch v := v.(type) {
	case bool:
		s.Enable = v
		return nil
	case int:
		return errors.New("no numbers")
	default:
		return errors.ErrUnsupported
	}
}

type Embedded struct {
	Squashed string
}

type parent struct {
	Embedded `mapstructure:",squash"`

	Title     string `mapstructure:"heading"`
	Ignored   string `mapstructure:"-"`
	Bool      bool
	Int       int
	Int8      int8
	Uint8     uint8
	Float     float64
	Any       any
	Comma     rune `mapstructure:",rune"`
	Dur       time.Duration
	Strings   []string
	Pair      [2]string
	Children  []child
	Map       map[string]any
	ChildMap  map[string]child
	Child     child
	ChildPtr  *child
	BoolPtr   *bool
	Shorthand shorthand

	unexported string //lint:ignore U1000 reflect test
}

func newDefaults() parent {
	b := true
	return parent{
		Title:     "default",
		Int:       32,
		Strings:   []string{"a", "b"},
		Pair:      [2]string{"a", "b"},
		Children:  []child{{Name: "a", Count: 1}, {Name: "b", Count: 2}},
		Map:       m{"a": 1},
		ChildMap:  map[string]child{"a": {Name: "a", Count: 1}},
		Child:     child{Name: "a", Count: 1},
		ChildPtr:  &child{Name: "a", Count: 1},
		BoolPtr:   &b,
		Shorthand: shorthand{Name: "a"},
	}
}

func TestDecode(t *testing.T) {
	t.Parallel()

	for _, test := range []struct {
		name  string
		input m
		want  func(p *parent)
	}{
		{"nil input", nil, func(p *parent) {}},
		{"nil keeps default", m{"heading": nil, "strings": nil, "map": nil, "childptr": nil}, func(p *parent) {}},
		{"typed nil keeps default", m{"strings": []string(nil), "map": m(nil), "int": (*int)(nil)}, func(p *parent) {}},
		{"name in tag", m{"HEADING": "x", "title": "y"}, func(p *parent) { p.Title = "x" }},
		{"not settable", m{"ignored": "x", "-": "x", "unexported": "x"}, func(p *parent) {}},
		{"squash", m{"squashed": "x"}, func(p *parent) { p.Squashed = "x" }},
		{"slice replaces", m{"strings": []any{"c"}}, func(p *parent) { p.Strings = []string{"c"} }},
		{"empty slice replaces", m{"strings": []any{}}, func(p *parent) { p.Strings = []string{} }},
		{"single value to slice", m{"strings": "c"}, func(p *parent) { p.Strings = []string{"c"} }},
		{"single map to slice", m{"children": m{"name": "c"}}, func(p *parent) { p.Children = []child{{Name: "c"}} }},
		{"empty map to slice", m{"children": m{}}, func(p *parent) { p.Children = []child{} }},
		// Must not inherit Count from the default at the same index.
		{"slice elements start empty", m{"children": []any{m{"name": "c"}}}, func(p *parent) { p.Children = []child{{Name: "c"}} }},
		{"array replaces", m{"pair": []any{"c"}}, func(p *parent) { p.Pair = [2]string{"c"} }},
		{"map merges", m{"map": m{"b": 2}}, func(p *parent) { p.Map = m{"a": 1, "b": 2} }},
		{"map elements start empty", m{"childmap": m{"a": m{"name": "b"}}}, func(p *parent) { p.ChildMap = map[string]child{"a": {Name: "b"}} }},
		{"slice of maps to map", m{"map": []any{m{"b": 2}, m{"c": 3}}}, func(p *parent) { p.Map = m{"a": 1, "b": 2, "c": 3} }},
		{"struct merges", m{"child": m{"name": "b"}}, func(p *parent) { p.Child.Name = "b" }},
		{"any keyed map to struct", m{"child": map[any]any{"name": "b"}}, func(p *parent) { p.Child.Name = "b" }},
		{"typed map to struct", m{"child": map[string]string{"name": "b", "count": "3"}}, func(p *parent) { p.Child = child{"b", 3} }},
		{"struct to struct", m{"child": child{Name: "b"}}, func(p *parent) { p.Child = child{Name: "b"} }},
		{"pointer merges", m{"childptr": m{"name": "b"}}, func(p *parent) { p.ChildPtr = &child{Name: "b", Count: 1} }},
		{"pointer to scalar", m{"boolptr": false}, func(p *parent) { p.BoolPtr = new(false) }},
		{"any", m{"any": []int{1}}, func(p *parent) { p.Any = []int{1} }},
		{"rune", m{"comma": ";"}, func(p *parent) { p.Comma = ';' }},
		{"multibyte rune", m{"comma": "→"}, func(p *parent) { p.Comma = '→' }},
		{"digit rune", m{"comma": "9"}, func(p *parent) { p.Comma = '9' }},
		{"empty rune", m{"comma": ""}, func(p *parent) { p.Comma = 0 }},
		{"rune from int", m{"comma": 59}, func(p *parent) { p.Comma = ';' }},
		{"duration", m{"dur": "10s"}, func(p *parent) { p.Dur = 10 * time.Second }},
		{"duration from int", m{"dur": -1}, func(p *parent) { p.Dur = -1 }},
		{"strings to scalars", m{"int": "10", "bool": "true", "float": "1.5"}, func(p *parent) { p.Int, p.Bool, p.Float = 10, true, 1.5 }},
		{"empty strings to scalars", m{"int": "", "bool": "", "float": ""}, func(p *parent) { p.Int = 0 }},
		{"scalars to strings", m{"heading": 1.5, "strings": []any{1, true}}, func(p *parent) { p.Title, p.Strings = "1.5", []string{"1", "1"} }},
		{"int64 to int8", m{"int8": int64(127), "uint8": 255.0}, func(p *parent) { p.Int8, p.Uint8 = 127, 255 }},
		{"unmarshaler", m{"shorthand": true}, func(p *parent) { p.Shorthand.Enable = true }},
		{"unmarshaler fallback", m{"shorthand": m{"enable": true}}, func(p *parent) { p.Shorthand.Enable = true }},
	} {
		t.Run(test.name, func(t *testing.T) {
			t.Parallel()
			c := qt.New(t)
			eq := qt.CmpEquals(cmp.AllowUnexported(parent{}))

			defaults, want := newDefaults(), newDefaults()
			test.want(&want)
			got, _, err := Decode(test.input, defaults)
			c.Assert(err, qt.IsNil)
			c.Assert(got, eq, want)
			c.Assert(defaults, eq, newDefaults())
		})
	}
}

type embeddedUnexported struct {
	Strings []string
}

func TestDecodeDoesNotShareDefaults(t *testing.T) {
	t.Parallel()
	c := qt.New(t)

	type config struct {
		embeddedUnexported `mapstructure:",squash"`

		Map       m
		NilMap    m
		EmptyMap  m
		NilSlice  []string
		SliceMaps []m
		MapSlices map[string][]string
		Array     [1][]string
		Any       any
		Ptr       *child
		Children  []child
		Re        *regexp.Regexp
		Int       int
	}

	re := regexp.MustCompile("a")

	newConfig := func() config {
		return config{
			embeddedUnexported: embeddedUnexported{Strings: []string{"a"}},
			Map:                m{"a": m{"b": []any{"c"}}},
			EmptyMap:           m{},
			SliceMaps:          []m{{"a": "b"}},
			MapSlices:          map[string][]string{"a": {"b"}},
			Array:              [1][]string{{"a"}},
			Any:                []string{"a"},
			Ptr:                &child{Name: "a"},
			Children:           []child{{Name: "a"}},
			Re:                 re,
		}
	}

	eq := qt.CmpEquals(cmp.AllowUnexported(config{}), cmp.Comparer(func(a, b *regexp.Regexp) bool { return a == b }))

	for _, input := range []m{nil, {}, {"int": 0}, {"int": "fail"}} {
		defaults := newConfig()
		got, _, err := Decode(input, defaults)
		c.Assert(err != nil, qt.Equals, input["int"] == "fail")
		c.Assert(got, eq, newConfig())

		got.Strings[0] = "x"
		got.Map["a"].(m)["b"].([]any)[0] = "x"
		got.EmptyMap["x"] = "x"
		got.SliceMaps[0]["a"] = "x"
		got.MapSlices["a"][0] = "x"
		got.Array[0][0] = "x"
		got.Any.([]string)[0] = "x"
		got.Ptr.Name = "x"
		got.Children[0].Name = "x"

		c.Assert(defaults, eq, newConfig())
	}

	defaults := newConfig()
	got := Clone(defaults)
	c.Assert(got, eq, defaults)
	got.Map["a"].(m)["b"].([]any)[0] = "x"
	c.Assert(defaults, eq, newConfig())
}

func TestDecodeInto(t *testing.T) {
	t.Parallel()
	c := qt.New(t)

	dst := newDefaults()
	oldMap, oldPtr, oldSlice := dst.Map, dst.ChildPtr, dst.Strings
	info, err := DecodeInto(map[any]any{"map": m{"b": 2}, "childptr": m{"name": "b"}, "strings": "c", "foo": 1}, &dst)
	c.Assert(err, qt.IsNil)
	c.Assert(info.Unknown, qt.DeepEquals, []string{"foo"})
	c.Assert(dst.Map, qt.DeepEquals, m{"a": 1, "b": 2})
	c.Assert(dst.ChildPtr, qt.DeepEquals, &child{"b", 1})
	c.Assert(dst.Strings, qt.DeepEquals, []string{"c"})
	c.Assert(dst.Int, qt.Equals, 32)

	c.Assert(oldMap, qt.DeepEquals, m{"a": 1})
	c.Assert(oldPtr, qt.DeepEquals, &child{"a", 1})
	c.Assert(oldSlice, qt.DeepEquals, []string{"a", "b"})

	_, err = DecodeInto(nil, &dst)
	c.Assert(err, qt.IsNil)

	_, err = DecodeInto("foo", &dst)
	c.Assert(err, qt.ErrorMatches, `cannot convert foo \(type string\) to mapstruct.parent`)
}

func TestDecodeErrors(t *testing.T) {
	t.Parallel()

	for _, test := range []struct {
		name  string
		input m
		want  string
	}{
		{"path", m{"childmap": m{"foo": m{"count": "x"}}}, `childmap.foo.count: cannot convert x \(type string\) to int`},
		{"slice path", m{"children": []any{m{}, m{"count": "x"}}}, `children\[1\].count: cannot convert .*`},
		{"sorted", m{"int8": "x", "int": "x", "float": "x"}, `(?s)float: .*\nint: .*\nint8: .*`},
		{"overflow", m{"int8": 300}, `int8: cannot convert 300 \(type int\) to int8`},
		{"negative to unsigned", m{"uint8": -1}, `uint8: cannot convert -1 .*`},
		{"float overflow", m{"int": 1e30}, `int: cannot convert 1e\+30 .*`},
		{"uint overflow", m{"int": uint64(1 << 63)}, `int: cannot convert .*`},
		{"scalar to struct", m{"child": "x"}, `child: cannot convert x .*`},
		{"map to string", m{"heading": m{"a": 1}}, `heading: cannot convert .*`},
		{"array too long", m{"pair": []any{1, 2, 3}}, `pair: expected at most 2 elements, got 3`},
		{"duplicate keys", m{"int": 1, "Int": 2}, `Int: the keys "Int" and "int" set the same option`},
		{"rune too long", m{"comma": ";;"}, `comma: expected exactly one character, got ";;"`},
		{"rune invalid", m{"comma": "\xff"}, `comma: expected exactly one character, got "\\xff"`},
		{"duration", m{"dur": "10"}, `dur: time: missing unit in duration "10"`},
		{"unmarshaler", m{"shorthand": 1}, `shorthand: no numbers`},
	} {
		t.Run(test.name, func(t *testing.T) {
			t.Parallel()
			c := qt.New(t)
			got, _, err := Decode(test.input, newDefaults())
			c.Assert(err, qt.ErrorMatches, test.want)
			c.Assert(got, qt.CmpEquals(cmp.AllowUnexported(parent{})), newDefaults())
		})
	}
}

func TestDecodeInfo(t *testing.T) {
	t.Parallel()
	c := qt.New(t)

	_, info, err := Decode(m{
		"int":      1.9,
		"float":    1.9,
		"foo":      1,
		"children": []any{m{"count": 2.0, "bar": 1}},
	}, newDefaults())
	c.Assert(err, qt.IsNil)
	c.Assert(info, qt.DeepEquals, Info{
		Unknown:   []string{"children[0].bar", "foo"},
		Truncated: []string{"int"},
	})
}

func TestDecodeRenames(t *testing.T) {
	t.Parallel()
	c := qt.New(t)

	decode := func(input m, r Rename) (parent, int) {
		c.Helper()
		got, info, err := Decode(input, newDefaults(), r)
		c.Assert(err, qt.IsNil)
		c.Assert(info.Unknown, qt.HasLen, 0)
		return got, len(info.Renamed)
	}

	r := Rename{Old: "child.old", New: "child.name"}

	input := m{"Child": m{"Old": "x"}}
	got, n := decode(input, r)
	c.Assert(got.Child, qt.Equals, child{"x", 1})
	c.Assert(n, qt.Equals, 1)
	c.Assert(input, qt.DeepEquals, m{"Child": m{"Old": "x"}})

	got, n = decode(m{"child": m{"old": "x", "name": "y"}}, r)
	c.Assert(got.Child.Name, qt.Equals, "y")
	c.Assert(n, qt.Equals, 1)

	got, n = decode(m{"child": m{"name": "y"}}, r)
	c.Assert(got.Child.Name, qt.Equals, "y")
	c.Assert(n, qt.Equals, 0)

	// Move to another section.
	got, _ = decode(m{"oldcount": 5}, Rename{Old: "oldcount", New: "child.count"})
	c.Assert(got.Child, qt.Equals, child{"a", 5})

	drop := func(v any) (any, bool) { return nil, false }
	got, n = decode(m{"child": m{"old": "x"}}, Rename{Old: "child.old", New: "child.name", Convert: drop})
	c.Assert(got.Child.Name, qt.Equals, "a")
	c.Assert(n, qt.Equals, 1)
}

func TestDecodeInvalidTags(t *testing.T) {
	t.Parallel()
	c := qt.New(t)

	_, _, err := Decode(m{"a": 1}, struct {
		A int `mapstructure:",omitempty"`
	}{})
	c.Assert(err, qt.ErrorMatches, `.*unknown tag option "omitempty"`)

	_, _, err = Decode(m{"a": 1}, struct {
		A int
		B int `mapstructure:"a"`
	}{})
	c.Assert(err, qt.ErrorMatches, `.*the name "a" is already used by "A"`)

	_, _, err = Decode(m{"a": 1}, struct {
		A int `mapstructure:",rune"`
	}{})
	c.Assert(err, qt.ErrorMatches, `.*rune needs a rune, got int`)
}

func BenchmarkDecode(b *testing.B) {
	input := m{
		"heading":  "x",
		"int":      10,
		"strings":  []any{"a", "b", "c"},
		"map":      m{"b": 2},
		"child":    m{"name": "x"},
		"children": []any{m{"name": "x", "count": 1}, m{"name": "y", "count": 2}},
	}
	defaults := newDefaults()

	b.Run("Decode", func(b *testing.B) {
		b.ReportAllocs()
		for b.Loop() {
			if _, _, err := Decode(input, defaults); err != nil {
				b.Fatal(err)
			}
		}
	})

	b.Run("DecodeInto", func(b *testing.B) {
		b.ReportAllocs()
		for b.Loop() {
			var p parent
			if _, err := DecodeInto(input, &p); err != nil {
				b.Fatal(err)
			}
		}
	})
}

func TestDecodeBytes(t *testing.T) {
	t.Parallel()
	c := qt.New(t)

	var dst struct{ Body []byte }
	in := []byte("abc")
	for _, v := range []any{in, "abc", []any{97, 98, 99}, [3]byte{97, 98, 99}} {
		dst.Body = nil
		_, err := DecodeInto(m{"body": v}, &dst)
		c.Assert(err, qt.IsNil)
		c.Assert(string(dst.Body), qt.Equals, "abc")
	}

	_, err := DecodeInto(m{"body": in}, &dst)
	c.Assert(err, qt.IsNil)
	dst.Body[0] = 'x'
	c.Assert(string(in), qt.Equals, "abc")
}
