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

// Package mapstruct decodes maps into structs.
//
// The rules:
//
//   - The defaults and the input are never modified, and the result does not share
//     any maps, slices or pointers with the defaults.
//   - A nil value keeps the default.
//   - Slices and arrays replace the default, also when empty. Maps are merged
//     into a copy of the default, one level deep.
//   - Keys are matched to fields case-insensitively. It is an error if more than
//     one key matches the same field.
//   - Scalars are converted when that makes sense (e.g. "10" to 10), and a single
//     value is accepted where a slice is expected. Numbers that do not fit in the
//     target type are errors.
//
// Field names and options are set in the mapstructure struct tag:
//
//	Name  string `mapstructure:"title"`   // Use the key "title".
//	Skip  string `mapstructure:"-"`       // Never set.
//	Embed        `mapstructure:",squash"` // Treat the fields in Embed as part of the parent.
//	Comma rune   `mapstructure:",rune"`   // Accept a string with one character, or none for 0.
package mapstruct

import (
	"errors"
	"fmt"
	"math"
	"reflect"
	"slices"
	"strconv"
	"strings"
	"time"
	"unicode/utf8"
)

// Unmarshaler is implemented by types that need to decode themselves,
// typically because they accept more than one input format.
//
// The receiver holds the default value. Any map, slice or pointer in unexported
// fields may be shared, so replace these, do not modify them. v is never nil.
//
// Return errors.ErrUnsupported, with the receiver untouched, to have v decoded the
// standard way.
type Unmarshaler interface {
	UnmarshalMapstruct(v any) error
}

// Rename describes a key that has been renamed or moved.
type Rename struct {
	// The old and new key, as dot separated, lower case paths from the root.
	// If both are set in the input, New wins.
	Old, New string

	// Convert, if set, converts the old value to the new.
	// The value is dropped if it returns false.
	Convert func(v any) (any, bool)
}

// Info holds information about a successful decode that the caller may want to
// act on. The slices are sorted by path.
type Info struct {
	// Paths to keys that did not match any field.
	Unknown []string

	// Paths to integers that were set from a number with a fractional part.
	Truncated []string

	// The renames where the old key was in use.
	Renamed []Rename
}

// Decode returns a deep copy of defaults overlaid with the values in m. On error,
// a copy of defaults is returned.
//
// See Clone for how the defaults are copied. Note that values decoded into fields of type any are shared with m.
func Decode[T any](m map[string]any, defaults T, renames ...Rename) (T, Info, error) {
	var d decoder
	m = d.applyRenames(m, renames)

	result := Clone(defaults)
	d.decode(reflect.ValueOf(&result).Elem(), m, false)

	if err := d.err(); err != nil {
		// The result may be partially decoded.
		return Clone(defaults), Info{}, err
	}

	return result, d.sortedInfo(), nil
}

// DecodeInto decodes v, typically a map, into dst. This is for values owned by the
// caller, e.g. a page's configuration. Use Decode if there are shared defaults.
//
// The values set in dst are overlaid with the values in v. Maps, slices and pointers in
// dst are replaced, not modified. On error, dst may be partially decoded.
func DecodeInto[T any](v any, dst *T) (Info, error) {
	var d decoder
	d.decode(reflect.ValueOf(dst).Elem(), v, false)
	if err := d.err(); err != nil {
		return Info{}, err
	}
	return d.sortedInfo(), nil
}

var (
	durationType     = reflect.TypeFor[time.Duration]()
	stringAnyMapType = reflect.TypeFor[map[string]any]()
)

type pathError struct {
	path string
	err  error
}

func (e *pathError) Error() string {
	if e.path == "" {
		return e.err.Error()
	}
	return e.path + ": " + e.err.Error()
}

func (e *pathError) Unwrap() error {
	return e.err
}

// pathElement is either a key or, if key is empty, a slice index.
type pathElement struct {
	key   string
	index int
}

type decoder struct {
	path []pathElement
	info Info
	errs []*pathError
}

func (d *decoder) sortedInfo() Info {
	slices.Sort(d.info.Unknown)
	slices.Sort(d.info.Truncated)
	return d.info
}

func (d *decoder) err() error {
	if len(d.errs) == 0 {
		return nil
	}
	// Map iteration order is random, the error message should not be.
	slices.SortStableFunc(d.errs, func(a, b *pathError) int {
		return strings.Compare(a.path, b.path)
	})
	errs := make([]error, len(d.errs))
	for i, err := range d.errs {
		errs[i] = err
	}
	return errors.Join(errs...)
}

func (d *decoder) fail(err error) {
	d.errs = append(d.errs, &pathError{path: d.pathString(), err: err})
}

func (d *decoder) failConvert(dst, src reflect.Value) {
	d.fail(fmt.Errorf("cannot convert %v (type %s) to %s", src, src.Type(), dst.Type()))
}

func (d *decoder) pathString() string {
	if len(d.path) == 1 && d.path[0].key != "" {
		return d.path[0].key
	}
	var sb strings.Builder
	for _, e := range d.path {
		if e.key == "" {
			fmt.Fprintf(&sb, "[%d]", e.index)
			continue
		}
		if sb.Len() > 0 {
			sb.WriteByte('.')
		}
		sb.WriteString(e.key)
	}
	return sb.String()
}

func (d *decoder) push(e pathElement) {
	d.path = append(d.path, e)
}

func (d *decoder) pop() {
	d.path = d.path[:len(d.path)-1]
}

// decode decodes v into dst, which must be settable and hold the default value.
func (d *decoder) decode(dst reflect.Value, v any, isRune bool) {
	src := reflect.ValueOf(v)
	if isNil(src) {
		return
	}

	if dst.Kind() == reflect.Pointer {
		if src.Type() == dst.Type() {
			dst.Set(src)
			return
		}
		p := reflect.New(dst.Type().Elem())
		if !dst.IsNil() {
			p.Elem().Set(dst.Elem())
		}
		d.decode(p.Elem(), v, isRune)
		dst.Set(p)
		return
	}

	if implementsUnmarshaler(dst.Type()) {
		err := dst.Addr().Interface().(Unmarshaler).UnmarshalMapstruct(v)
		if err == nil {
			return
		}
		if !errors.Is(err, errors.ErrUnsupported) {
			d.fail(err)
			return
		}
	}

	if dst.Kind() == reflect.Interface {
		if !src.Type().AssignableTo(dst.Type()) {
			d.failConvert(dst, src)
			return
		}
		dst.Set(src)
		return
	}

	for src.Kind() == reflect.Pointer {
		src = src.Elem()
		if isNil(src) {
			return
		}
	}

	switch dst.Kind() {
	case reflect.Struct:
		d.decodeStruct(dst, src)
	case reflect.Map:
		d.decodeMap(dst, src)
	case reflect.Slice:
		d.decodeSlice(dst, src)
	case reflect.Array:
		d.decodeArray(dst, src)
	case reflect.String:
		d.decodeString(dst, src)
	case reflect.Bool:
		d.decodeBool(dst, src)
	case reflect.Int, reflect.Int8, reflect.Int16, reflect.Int32, reflect.Int64:
		if isRune && src.Kind() == reflect.String {
			d.decodeRune(dst, src)
			return
		}
		d.decodeInt(dst, src)
	case reflect.Uint, reflect.Uint8, reflect.Uint16, reflect.Uint32, reflect.Uint64, reflect.Uintptr:
		d.decodeUint(dst, src)
	case reflect.Float32, reflect.Float64:
		d.decodeFloat(dst, src)
	default:
		if !src.Type().AssignableTo(dst.Type()) {
			d.failConvert(dst, src)
			return
		}
		dst.Set(src)
	}
}

func (d *decoder) decodeStruct(dst, src reflect.Value) {
	if src.Type() == dst.Type() {
		dst.Set(src)
		return
	}
	if src.Kind() != reflect.Map {
		d.failConvert(dst, src)
		return
	}

	info, err := getStructInfo(dst.Type())
	if err != nil {
		d.fail(err)
		return
	}

	// The key used for each field.
	seen := make([]string, len(info.fields))

	decodeField := func(key string, v any) {
		d.push(pathElement{key: key})
		defer d.pop()

		i, found := info.byName[strings.ToLower(key)]
		if !found {
			d.info.Unknown = append(d.info.Unknown, d.pathString())
			return
		}
		if seen[i] != "" {
			k1, k2 := min(seen[i], key), max(seen[i], key)
			d.path[len(d.path)-1].key = k1
			d.fail(fmt.Errorf("the keys %q and %q set the same option", k1, k2))
			return
		}
		seen[i] = key

		f := info.fields[i]
		d.decode(dst.FieldByIndex(f.index), v, f.isRune)
	}

	if src.Type().ConvertibleTo(stringAnyMapType) {
		// The common case, and a good deal faster than the below.
		for k, v := range src.Convert(stringAnyMapType).Interface().(map[string]any) {
			decodeField(k, v)
		}
		return
	}

	for iter := src.MapRange(); iter.Next(); {
		decodeField(keyString(iter.Key()), iter.Value().Interface())
	}
}

func (d *decoder) decodeMap(dst, src reflect.Value) {
	result := reflect.MakeMap(dst.Type())
	for iter := dst.MapRange(); iter.Next(); {
		result.SetMapIndex(iter.Key(), iter.Value())
	}

	mergeMap := func(src reflect.Value) {
		for iter := src.MapRange(); iter.Next(); {
			d.push(pathElement{key: keyString(iter.Key())})
			k := reflect.New(dst.Type().Key()).Elem()
			d.decode(k, iter.Key().Interface(), false)
			v := reflect.New(dst.Type().Elem()).Elem()
			d.decode(v, iter.Value().Interface(), false)
			result.SetMapIndex(k, v)
			d.pop()
		}
	}

	switch src.Kind() {
	case reflect.Map:
		mergeMap(src)
	case reflect.Slice, reflect.Array:
		// A slice of maps, e.g. [[foo]] in TOML.
		for i := range src.Len() {
			d.push(pathElement{index: i})
			if e := indirect(src.Index(i)); e.Kind() == reflect.Map {
				mergeMap(e)
			} else {
				d.fail(fmt.Errorf("expected a map to convert to %s", dst.Type()))
			}
			d.pop()
		}
	default:
		d.failConvert(dst, src)
		return
	}

	dst.Set(result)
}

func (d *decoder) decodeSlice(dst, src reflect.Value) {
	typ := dst.Type()

	switch src.Kind() {
	case reflect.Slice, reflect.Array:
		result := reflect.MakeSlice(typ, src.Len(), src.Len())
		if typ.Elem().Kind() == reflect.Uint8 && src.Type().Elem() == typ.Elem() {
			// Avoid decoding e.g. a request body byte by byte.
			reflect.Copy(result, src)
		} else {
			d.decodeElements(result, src)
		}
		dst.Set(result)
		return
	case reflect.String:
		if typ.Elem().Kind() == reflect.Uint8 {
			dst.SetBytes([]byte(src.String()))
			return
		}
	case reflect.Map:
		if src.Len() == 0 {
			dst.Set(reflect.MakeSlice(typ, 0, 0))
			return
		}
	}

	// Accept a single value as a slice of one.
	result := reflect.MakeSlice(typ, 1, 1)
	d.decode(result.Index(0), src.Interface(), false)
	dst.Set(result)
}

func (d *decoder) decodeArray(dst, src reflect.Value) {
	if src.Kind() != reflect.Slice && src.Kind() != reflect.Array {
		d.failConvert(dst, src)
		return
	}
	if src.Len() > dst.Len() {
		d.fail(fmt.Errorf("expected at most %d elements, got %d", dst.Len(), src.Len()))
		return
	}
	result := reflect.New(dst.Type()).Elem()
	d.decodeElements(result, src)
	dst.Set(result)
}

func (d *decoder) decodeElements(dst, src reflect.Value) {
	for i := range src.Len() {
		d.push(pathElement{index: i})
		d.decode(dst.Index(i), src.Index(i).Interface(), false)
		d.pop()
	}
}

func (d *decoder) decodeString(dst, src reflect.Value) {
	switch {
	case src.Kind() == reflect.String:
		dst.SetString(src.String())
	case src.Kind() == reflect.Bool:
		if src.Bool() {
			dst.SetString("1")
		} else {
			dst.SetString("0")
		}
	case src.CanInt():
		dst.SetString(strconv.FormatInt(src.Int(), 10))
	case src.CanUint():
		dst.SetString(strconv.FormatUint(src.Uint(), 10))
	case src.CanFloat():
		dst.SetString(strconv.FormatFloat(src.Float(), 'f', -1, 64))
	case src.Kind() == reflect.Slice && src.Type().Elem().Kind() == reflect.Uint8:
		dst.SetString(string(src.Bytes()))
	default:
		d.failConvert(dst, src)
	}
}

func (d *decoder) decodeBool(dst, src reflect.Value) {
	switch {
	case src.Kind() == reflect.Bool:
		dst.SetBool(src.Bool())
	case src.CanInt():
		dst.SetBool(src.Int() != 0)
	case src.CanUint():
		dst.SetBool(src.Uint() != 0)
	case src.CanFloat():
		dst.SetBool(src.Float() != 0)
	case src.Kind() == reflect.String:
		if src.String() == "" {
			dst.SetBool(false)
			return
		}
		b, err := strconv.ParseBool(src.String())
		if err != nil {
			d.failConvert(dst, src)
			return
		}
		dst.SetBool(b)
	default:
		d.failConvert(dst, src)
	}
}

func (d *decoder) decodeRune(dst, src reflect.Value) {
	if src.String() == "" {
		dst.SetInt(0)
		return
	}
	r, size := utf8.DecodeRuneInString(src.String())
	if size != src.Len() || (r == utf8.RuneError && size == 1) {
		d.fail(fmt.Errorf("expected exactly one character, got %q", src.String()))
		return
	}
	dst.SetInt(int64(r))
}

func (d *decoder) decodeInt(dst, src reflect.Value) {
	var i int64

	switch {
	case src.CanInt():
		i = src.Int()
	case src.CanUint():
		if src.Uint() > math.MaxInt64 {
			d.failConvert(dst, src)
			return
		}
		i = int64(src.Uint())
	case src.CanFloat():
		f := math.Trunc(src.Float())
		// Note that float64(math.MaxInt64) is rounded up to 1<<63.
		if !(f >= math.MinInt64 && f < 1<<63) {
			d.failConvert(dst, src)
			return
		}
		i = int64(f)
		d.checkTruncated(f, src)
	case src.Kind() == reflect.Bool:
		if src.Bool() {
			i = 1
		}
	case src.Kind() == reflect.String:
		if dst.Type() == durationType {
			dur, err := time.ParseDuration(src.String())
			if err != nil {
				// This explains what is wrong, e.g. a missing unit.
				d.fail(err)
				return
			}
			i = int64(dur)
		} else if src.String() != "" {
			var err error
			i, err = strconv.ParseInt(src.String(), 0, 64)
			if err != nil {
				d.failConvert(dst, src)
				return
			}
		}
	default:
		d.failConvert(dst, src)
		return
	}

	if dst.OverflowInt(i) {
		d.failConvert(dst, src)
		return
	}
	dst.SetInt(i)
}

func (d *decoder) decodeUint(dst, src reflect.Value) {
	var u uint64

	switch {
	case src.CanInt():
		if src.Int() < 0 {
			d.failConvert(dst, src)
			return
		}
		u = uint64(src.Int())
	case src.CanUint():
		u = src.Uint()
	case src.CanFloat():
		f := math.Trunc(src.Float())
		if !(f >= 0 && f < 1<<64) {
			d.failConvert(dst, src)
			return
		}
		u = uint64(f)
		d.checkTruncated(f, src)
	case src.Kind() == reflect.Bool:
		if src.Bool() {
			u = 1
		}
	case src.Kind() == reflect.String:
		if src.String() != "" {
			var err error
			u, err = strconv.ParseUint(src.String(), 0, 64)
			if err != nil {
				d.failConvert(dst, src)
				return
			}
		}
	default:
		d.failConvert(dst, src)
		return
	}

	if dst.OverflowUint(u) {
		d.failConvert(dst, src)
		return
	}
	dst.SetUint(u)
}

func (d *decoder) checkTruncated(truncated float64, src reflect.Value) {
	if truncated != src.Float() {
		d.info.Truncated = append(d.info.Truncated, d.pathString())
	}
}

func (d *decoder) decodeFloat(dst, src reflect.Value) {
	var f float64

	switch {
	case src.CanInt():
		f = float64(src.Int())
	case src.CanUint():
		f = float64(src.Uint())
	case src.CanFloat():
		f = src.Float()
	case src.Kind() == reflect.Bool:
		if src.Bool() {
			f = 1
		}
	case src.Kind() == reflect.String:
		if src.String() != "" {
			var err error
			f, err = strconv.ParseFloat(src.String(), 64)
			if err != nil {
				d.failConvert(dst, src)
				return
			}
		}
	default:
		d.failConvert(dst, src)
		return
	}

	if dst.OverflowFloat(f) {
		d.failConvert(dst, src)
		return
	}
	dst.SetFloat(f)
}

// keyString returns the map key k as a string, for lookups and error messages.
func keyString(k reflect.Value) string {
	return fmt.Sprint(k.Interface())
}

func isNil(v reflect.Value) bool {
	switch v.Kind() {
	case reflect.Invalid:
		return true
	case reflect.Map, reflect.Slice, reflect.Pointer, reflect.Interface, reflect.Func, reflect.Chan:
		return v.IsNil()
	default:
		return false
	}
}

func indirect(v reflect.Value) reflect.Value {
	for v.Kind() == reflect.Pointer || v.Kind() == reflect.Interface {
		v = v.Elem()
	}
	return v
}
