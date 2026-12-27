// Copyright 2017 The Hugo Authors. All rights reserved.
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

package collections

import (
	"context"
	"errors"
	"fmt"
	"reflect"
	"strings"

	"github.com/gohugoio/hugo/common/hmaps"
	"github.com/gohugoio/hugo/common/hreflect"
	"github.com/gohugoio/hugo/common/hstrings"
	"github.com/gohugoio/hugo/compare"
	"github.com/gohugoio/hugo/identity"
	"github.com/gohugoio/hugo/resources/page"
	"github.com/gohugoio/hugo/tpl"
)

// Where returns a filtered subset of collection c.
func (ns *Namespace) Where(ctx context.Context, c, key any, args ...any) (any, error) {
	seqv, isNil := hreflect.Indirect(reflect.ValueOf(c))
	if isNil {
		return nil, errors.New("can't iterate over a nil value of type " + reflect.ValueOf(c).Type().String())
	}

	mv, op, err := parseWhereArgs(args...)
	if err != nil {
		return nil, err
	}

	ctxv := reflect.ValueOf(ctx)

	var path []string
	kv := reflect.ValueOf(key)
	if kv.Kind() == reflect.String {
		path = strings.Split(strings.Trim(kv.String(), "."), ".")
	}

	switch seqv.Kind() {
	case reflect.Array, reflect.Slice:
		return ns.checkWhereArray(ctx, ctxv, seqv, kv, mv, path, op)
	case reflect.Map:
		return ns.checkWhereMap(ctx, ctxv, seqv, kv, mv, path, op)
	default:
		return nil, fmt.Errorf("can't iterate over %T", c)
	}
}

func (ns *Namespace) checkCondition(v, mv reflect.Value, op string) (bool, error) {
	v, vIsNil := hreflect.Indirect(v)
	if !v.IsValid() {
		vIsNil = true
	}

	mv, mvIsNil := hreflect.Indirect(mv)
	if !mv.IsValid() {
		mvIsNil = true
	}
	if vIsNil || mvIsNil {
		switch op {
		case "", "=", "==", "eq":
			return vIsNil == mvIsNil, nil
		case "!=", "<>", "ne":
			return vIsNil != mvIsNil, nil
		}
		return false, nil
	}

	if v.Kind() == reflect.Bool && mv.Kind() == reflect.Bool {
		switch op {
		case "", "=", "==", "eq":
			return v.Bool() == mv.Bool(), nil
		case "!=", "<>", "ne":
			return v.Bool() != mv.Bool(), nil
		}
		return false, nil
	}

	switch op {
	case "", "=", "==", "eq", "!=", "<>", "ne":
		if eq, ok := tryEq(v, mv); ok {
			if op == "!=" || op == "<>" || op == "ne" {
				return !eq, nil
			}
			return eq, nil
		}
	}

	var ivp, imvp *int64
	var svp, smvp *string
	var slv, slmv any
	var nv, nmv any
	var ima []int64
	var sma []string

	if c, ok := hreflect.CompareNumbers(v, mv); ok {
		// Feed the result through the int64 comparisons below.
		iv, imv := int64(c), int64(0)
		ivp, imvp = &iv, &imv
	} else if mv.Kind() == v.Kind() {
		switch v.Kind() {
		case reflect.String:
			sv := v.String()
			svp = &sv
			smv := mv.String()
			smvp = &smv
		case reflect.Struct:
			if hreflect.IsTime(v.Type()) {
				iv := ns.toTimeUnix(v)
				ivp = &iv
				imv := ns.toTimeUnix(mv)
				imvp = &imv
			}
		case reflect.Array, reflect.Slice:
			slv = v.Interface()
			slmv = mv.Interface()
		}
	} else {
		if mv.Kind() != reflect.Array && mv.Kind() != reflect.Slice {
			return false, nil
		}

		if mv.Len() == 0 {
			if op == "not in" {
				return true, nil
			}
			return false, nil
		}

		switch {
		case hreflect.IsNumber(v.Kind()):
			nv = v.Interface()
			nmv = mv.Interface()
		case v.Kind() == reflect.String:
			sv := v.String()
			svp = &sv
			for i := range mv.Len() {
				if aString, err := hreflect.ToStringE(mv.Index(i)); err == nil {
					sma = append(sma, aString)
				}
			}
		case hreflect.IsTime(v.Type()):
			iv := ns.toTimeUnix(v)
			ivp = &iv
			for i := range mv.Len() {
				if t, ok := hreflect.AsTime(mv.Index(i), ns.loc); ok {
					ima = append(ima, t.Unix())
				}
			}
		case v.Kind() == reflect.Array, v.Kind() == reflect.Slice:
			slv = v.Interface()
			slmv = mv.Interface()
		}
	}

	switch op {
	case "", "=", "==", "eq":
		switch {
		case ivp != nil && imvp != nil:
			return *ivp == *imvp, nil
		case svp != nil && smvp != nil:
			return *svp == *smvp, nil
		}
	case "!=", "<>", "ne":
		switch {
		case ivp != nil && imvp != nil:
			return *ivp != *imvp, nil
		case svp != nil && smvp != nil:
			return *svp != *smvp, nil
		}
	case ">=", "ge":
		switch {
		case ivp != nil && imvp != nil:
			return *ivp >= *imvp, nil
		case svp != nil && smvp != nil:
			return *svp >= *smvp, nil
		}
	case ">", "gt":
		switch {
		case ivp != nil && imvp != nil:
			return *ivp > *imvp, nil
		case svp != nil && smvp != nil:
			return *svp > *smvp, nil
		}
	case "<=", "le":
		switch {
		case ivp != nil && imvp != nil:
			return *ivp <= *imvp, nil
		case svp != nil && smvp != nil:
			return *svp <= *smvp, nil
		}
	case "<", "lt":
		switch {
		case ivp != nil && imvp != nil:
			return *ivp < *imvp, nil
		case svp != nil && smvp != nil:
			return *svp < *smvp, nil
		}
	case "in", "not in":
		var r bool
		switch {
		case nv != nil:
			r, _ = ns.In(nmv, nv)
		case ivp != nil && len(ima) > 0:
			r, _ = ns.In(ima, *ivp)
		case svp != nil:
			if len(sma) > 0 {
				r, _ = ns.In(sma, *svp)
			} else if smvp != nil {
				r, _ = ns.In(*smvp, *svp)
			}
		default:
			return false, nil
		}
		if op == "not in" {
			return !r, nil
		}
		return r, nil
	case "intersect":
		r, err := ns.Intersect(slv, slmv)
		if err != nil {
			return false, err
		}

		if reflect.TypeOf(r).Kind() == reflect.Slice {
			s := reflect.ValueOf(r)

			if s.Len() > 0 {
				return true, nil
			}
			return false, nil
		}
		return false, errors.New("invalid intersect values")
	case "like":
		if svp != nil && smvp != nil {
			re, err := hstrings.GetOrCompileRegexp(*smvp)
			if err != nil {
				return false, err
			}
			if re.MatchString(*svp) {
				return true, nil
			}
			return false, nil
		}
	default:
		return false, errors.New("no such operator")
	}
	return false, nil
}

func evaluateSubElem(ctx, obj reflect.Value, elemName string) (reflect.Value, error) {
	if !obj.IsValid() {
		return zero, errors.New("can't evaluate an invalid value")
	}

	typ := obj.Type()
	obj, isNil := hreflect.Indirect(obj)

	// first, check whether obj has a method. In this case, obj is
	// a struct or its pointer. If obj is a struct,
	// to check all T and *T method, use obj pointer type Value
	objPtr := obj
	if !hreflect.IsInterfaceOrPointer(objPtr.Kind()) && objPtr.CanAddr() {
		objPtr = objPtr.Addr()
	}

	mt := hreflect.GetMethodByNameForType(objPtr.Type(), elemName)
	if mt.Func.IsValid() {
		// Receiver is the first argument.
		args := []reflect.Value{objPtr}
		num := mt.Type.NumIn()
		maxNumIn := 1
		if num > 1 && hreflect.IsContextType(mt.Type.In(1)) {
			args = append(args, ctx)
			maxNumIn = 2
		}

		switch {
		case mt.PkgPath != "":
			return zero, fmt.Errorf("%s is an unexported method of type %s", elemName, typ)
		case mt.Type.NumIn() > maxNumIn:
			return zero, fmt.Errorf("%s is a method of type %s but requires more than %d parameter", elemName, typ, maxNumIn)
		case mt.Type.NumOut() == 0:
			return zero, fmt.Errorf("%s is a method of type %s but returns no output", elemName, typ)
		case mt.Type.NumOut() > 2:
			return zero, fmt.Errorf("%s is a method of type %s but returns more than 2 outputs", elemName, typ)
		case mt.Type.NumOut() == 1 && mt.Type.Out(0).Implements(errorType):
			return zero, fmt.Errorf("%s is a method of type %s but only returns an error type", elemName, typ)
		case mt.Type.NumOut() == 2 && !mt.Type.Out(1).Implements(errorType):
			return zero, fmt.Errorf("%s is a method of type %s returning two values but the second value is not an error type", elemName, typ)
		}
		res := mt.Func.Call(args)
		if len(res) == 2 && !res[1].IsNil() {
			return zero, fmt.Errorf("error at calling a method %s of type %s: %s", elemName, typ, res[1].Interface().(error))
		}
		return res[0], nil
	}

	// elemName isn't a method so next start to check whether it is
	// a struct field or a map value. In both cases, it mustn't be
	// a nil value
	if isNil {
		return zero, fmt.Errorf("can't evaluate a nil pointer of type %s by a struct field or map key name %s", typ, elemName)
	}
	obj = reflect.Indirect(obj)
	switch obj.Kind() {
	case reflect.Struct:
		ft, ok := obj.Type().FieldByName(elemName)
		if ok {
			if ft.PkgPath != "" && !ft.Anonymous {
				return zero, fmt.Errorf("%s is an unexported field of struct type %s", elemName, typ)
			}
			return obj.FieldByIndex(ft.Index), nil
		}
		return zero, fmt.Errorf("%s isn't a field of struct type %s", elemName, typ)
	case reflect.Map:
		kv := reflect.ValueOf(elemName)
		if kv.Type().AssignableTo(obj.Type().Key()) {
			return obj.MapIndex(kv), nil
		}
		return zero, fmt.Errorf("%s isn't a key of map type %s", elemName, typ)
	}
	return zero, fmt.Errorf("%s is neither a struct field, a method nor a map element of type %s", elemName, typ)
}

// parseWhereArgs parses the end arguments to the where function.  Return a
// match value and an operator, if one is defined.
func parseWhereArgs(args ...any) (mv reflect.Value, op string, err error) {
	switch len(args) {
	case 1:
		mv = reflect.ValueOf(args[0])
	case 2:
		var ok bool
		if op, ok = args[0].(string); !ok {
			err = errors.New("operator argument must be string type")
			return
		}
		op = strings.TrimSpace(strings.ToLower(op))
		mv = reflect.ValueOf(args[1])
	default:
		err = errors.New("can't evaluate the array by no match argument or more than or equal to two arguments")
	}
	return
}

// elemResolver resolves a sub-element from a reflect.Value.
// Built once before the loop to avoid repeated type checks and reflect.ValueOf allocations.
type elemResolver func(reflect.Value) (reflect.Value, error)

// newElemResolver returns a resolver optimized for the given element type and path.
// Returns nil if optimization isn't possible, in which case the caller should
// fall back to evaluateSubElem.
func (ns *Namespace) newElemResolver(ctxv reflect.Value, elemType reflect.Type, path []string) elemResolver {
	if elemType.Kind() == reflect.Interface {
		if len(path) != 1 {
			return nil
		}
		return ns.newInterfaceMethodResolver(ctxv, elemType, path[0])
	}

	baseType := elemType
	isPtr := baseType.Kind() == reflect.Pointer
	if isPtr {
		baseType = baseType.Elem()
	}

	if baseType == reflect.TypeFor[hmaps.Params]() {
		return func(v reflect.Value) (reflect.Value, error) {
			if isPtr {
				if v.IsNil() {
					return zero, nil
				}
				v = v.Elem()
			}
			params := v.Interface().(hmaps.Params)
			return reflect.ValueOf(params.GetNested(path...)), nil
		}
	}

	if len(path) != 1 {
		return nil
	}
	name := path[0]

	// Check for method first, matching evaluateSubElem order.
	ptrType := baseType
	if !hreflect.IsInterfaceOrPointer(ptrType.Kind()) {
		ptrType = reflect.PointerTo(baseType)
	}
	mt := hreflect.GetMethodByNameForType(ptrType, name)
	if mt.Func.IsValid() {
		return ns.newMethodResolver(ctxv, elemType, mt)
	}

	switch baseType.Kind() {
	case reflect.Map:
		if baseType.Key().Kind() == reflect.String {
			kv := reflect.ValueOf(name)
			return func(v reflect.Value) (reflect.Value, error) {
				if isPtr {
					if v.IsNil() {
						return zero, nil
					}
					v = v.Elem()
				}
				return v.MapIndex(kv), nil
			}
		}
	case reflect.Struct:
		ft, ok := baseType.FieldByName(name)
		if ok {
			if ft.PkgPath != "" && !ft.Anonymous {
				return func(v reflect.Value) (reflect.Value, error) {
					return zero, fmt.Errorf("%s is an unexported field of struct type %s", name, elemType)
				}
			}
			idx := ft.Index
			return func(v reflect.Value) (reflect.Value, error) {
				if isPtr {
					if v.IsNil() {
						return zero, nil
					}
					v = v.Elem()
				}
				return v.FieldByIndex(idx), nil
			}
		}
	}

	return nil
}

func (ns *Namespace) newMethodResolver(ctxv reflect.Value, elemType reflect.Type, mt reflect.Method) elemResolver {
	if mt.PkgPath != "" {
		return func(v reflect.Value) (reflect.Value, error) {
			return zero, fmt.Errorf("%s is an unexported method of type %s", mt.Name, elemType)
		}
	}

	numIn := mt.Type.NumIn()
	maxNumIn := 1
	needsCtx := numIn > 1 && hreflect.IsContextType(mt.Type.In(1))
	if needsCtx {
		maxNumIn = 2
	}

	switch {
	case mt.Type.NumIn() > maxNumIn:
		return nil
	case mt.Type.NumOut() == 0:
		return nil
	case mt.Type.NumOut() > 2:
		return nil
	case mt.Type.NumOut() == 1 && mt.Type.Out(0).Implements(errorType):
		return nil
	case mt.Type.NumOut() == 2 && !mt.Type.Out(1).Implements(errorType):
		return nil
	}

	fn := mt.Func
	hasErrOut := mt.Type.NumOut() == 2
	isPtr := elemType.Kind() == reflect.Pointer

	var callArgs []reflect.Value
	if needsCtx {
		callArgs = make([]reflect.Value, 2)
		callArgs[1] = ctxv
	} else {
		callArgs = make([]reflect.Value, 1)
	}

	return func(v reflect.Value) (reflect.Value, error) {
		if isPtr && v.IsNil() {
			return zero, nil
		}
		recv := v
		if !isPtr && !hreflect.IsInterfaceOrPointer(recv.Kind()) && recv.CanAddr() {
			recv = recv.Addr()
		}
		callArgs[0] = recv
		res := fn.Call(callArgs)
		if hasErrOut && !res[1].IsNil() {
			return zero, res[1].Interface().(error)
		}
		return res[0], nil
	}
}

// newInterfaceMethodResolver returns a method resolver or nil if not possible, in which the caller should fall back to evaluateSubElem.
func (ns *Namespace) newInterfaceMethodResolver(ctxv reflect.Value, ifaceType reflect.Type, name string) elemResolver {
	mt, ok := ifaceType.MethodByName(name)
	if !ok {
		return nil
	}

	// For interface methods, Type does not include the receiver.
	mType := mt.Type
	numIn := mType.NumIn()
	maxNumIn := 0
	needsCtx := numIn > 0 && hreflect.IsContextType(mType.In(0))
	if needsCtx {
		maxNumIn = 1
	}

	switch {
	case mType.NumIn() > maxNumIn:
		return nil
	case mType.NumOut() == 0:
		return nil
	case mType.NumOut() > 2:
		return nil
	case mType.NumOut() == 1 && mType.Out(0).Implements(errorType):
		return nil
	case mType.NumOut() == 2 && !mType.Out(1).Implements(errorType):
		return nil
	}

	index := mt.Index
	hasErrOut := mType.NumOut() == 2

	var callArgs []reflect.Value
	if needsCtx {
		callArgs = []reflect.Value{ctxv}
	}

	return func(v reflect.Value) (reflect.Value, error) {
		if v.IsNil() {
			return zero, nil
		}
		res := v.Method(index).Call(callArgs)
		if hasErrOut && !res[1].IsNil() {
			return zero, res[1].Interface().(error)
		}
		return res[0], nil
	}
}

// trackWhereDependency records identities that where reads through reflection.
// Template field access does this automatically, but where bypasses that path.
func trackWhereDependency(ctx context.Context, v reflect.Value) {
	if !v.IsValid() || !v.CanInterface() {
		return
	}
	idm := tpl.Context.GetDependencyManagerInCurrentScope(ctx)
	if idm == nil {
		return
	}
	identity.WalkIdentitiesShallow(v.Interface(), func(_ int, id identity.Identity) bool {
		idm.AddIdentity(id)
		return false
	})
}

// checkWhereArray handles the where-matching logic when the seqv value is an
// Array or Slice.
func (ns *Namespace) checkWhereArray(ctx context.Context, ctxv, seqv, kv, mv reflect.Value, path []string, op string) (any, error) {
	rv := reflect.MakeSlice(seqv.Type(), 0, 0)

	var resolve elemResolver
	if kv.Kind() == reflect.String && len(path) > 0 {
		resolve = ns.newElemResolver(ctxv, seqv.Type().Elem(), path)
	}

	if kv.Kind() == reflect.String && len(path) == 2 && strings.EqualFold(path[0], "params") {
		deprecateReservedParam(seqv, kv.String(), path[1])
	}

	for i := range seqv.Len() {
		var vvv reflect.Value
		rvv := seqv.Index(i)
		trackWhereDependency(ctx, rvv)

		if resolve != nil {
			var err error
			vvv, err = resolve(rvv)
			if err != nil {
				return nil, err
			}
		} else if kv.Kind() == reflect.String {
			if params, ok := rvv.Interface().(hmaps.Params); ok {
				vvv = reflect.ValueOf(params.GetNested(path...))
			} else {
				vvv = rvv
				for i, elemName := range path {
					var err error
					vvv, err = evaluateSubElem(ctxv, vvv, elemName)
					if err != nil {
						continue
					}

					if i < len(path)-1 && vvv.IsValid() {
						if params, ok := vvv.Interface().(hmaps.Params); ok {
							vvv = reflect.ValueOf(params.GetNested(path[i+1:]...))
							break
						}
					}
				}
			}
		} else {
			vv, _ := hreflect.Indirect(rvv)
			if vv.Kind() == reflect.Map && kv.Type().AssignableTo(vv.Type().Key()) {
				vvv = vv.MapIndex(kv)
			}
		}

		if ok, err := ns.checkCondition(vvv, mv, op); ok {
			rv = reflect.Append(rv, rvv)
		} else if err != nil {
			return nil, err
		}
	}
	return rv.Interface(), nil
}

// checkWhereMap handles the where-matching logic when the seqv value is a Map.
func (ns *Namespace) checkWhereMap(ctx context.Context, ctxv, seqv, kv, mv reflect.Value, path []string, op string) (any, error) {
	rv := reflect.MakeMap(seqv.Type())
	k := reflect.New(seqv.Type().Key()).Elem()
	elemv := reflect.New(seqv.Type().Elem()).Elem()
	iter := seqv.MapRange()
	for iter.Next() {
		k.SetIterKey(iter)
		elemv.SetIterValue(iter)
		switch elemv.Kind() {
		case reflect.Array, reflect.Slice:
			r, err := ns.checkWhereArray(ctx, ctxv, elemv, kv, mv, path, op)
			if err != nil {
				return nil, err
			}

			switch rr := reflect.ValueOf(r); rr.Kind() {
			case reflect.Slice:
				if rr.Len() > 0 {
					rv.SetMapIndex(k, elemv)
				}
			}
		case reflect.Interface:
			elemvv, isNil := hreflect.Indirect(elemv)
			if isNil {
				continue
			}

			switch elemvv.Kind() {
			case reflect.Array, reflect.Slice:
				r, err := ns.checkWhereArray(ctx, ctxv, elemvv, kv, mv, path, op)
				if err != nil {
					return nil, err
				}

				switch rr := reflect.ValueOf(r); rr.Kind() {
				case reflect.Slice:
					if rr.Len() > 0 {
						rv.SetMapIndex(k, elemv)
					}
				}
			}
		}
	}
	return rv.Interface(), nil
}

// toString returns the string value if possible, "" if not.

// tryEq returns the equality of v and mv via the compare.Eqer interface
// if either side implements it. The second return value reports whether
// such a comparison was possible.
func tryEq(v, mv reflect.Value) (bool, bool) {
	if !v.CanInterface() || !mv.CanInterface() {
		return false, false
	}
	vi, mvi := v.Interface(), mv.Interface()
	if e, ok := vi.(compare.Eqer); ok {
		return e.Eq(mvi), true
	}
	if e, ok := mvi.(compare.Eqer); ok {
		return e.Eq(vi), true
	}
	return false, false
}

func (ns *Namespace) toTimeUnix(v reflect.Value) int64 {
	t, ok := hreflect.AsTime(v, ns.loc)
	if !ok {
		panic("coding error: argument must be time.Time type reflect Value")
	}
	return t.Unix()
}

// deprecateReservedParam logs a deprecation if key, e.g. Params.title,
// gets a reserved front matter field from the Params of a page in seqv.
func deprecateReservedParam(seqv reflect.Value, key, paramKey string) {
	seq := func(yield func(any) bool) {
		for i := range seqv.Len() {
			v := seqv.Index(i)
			if !v.CanInterface() || !yield(v.Interface()) {
				return
			}
		}
	}
	if p, method, ok := page.FindReservedParam(paramKey, seq); ok {
		page.DeprecateReservedParam(p.Language().Logger(), fmt.Sprintf("where with %q", key), paramKey, fmt.Sprintf("where with %q", method))
	}
}
