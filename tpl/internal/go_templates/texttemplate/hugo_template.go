// Copyright 2024 The Hugo Authors. All rights reserved.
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

package template

import (
	"context"
	"fmt"
	"io"
	"iter"
	"reflect"
	"slices"

	"github.com/gohugoio/hugo/common/herrors"
	"github.com/gohugoio/hugo/common/hmaps"
	"github.com/gohugoio/hugo/common/hreflect"

	"github.com/gohugoio/hugo/tpl/internal/go_templates/texttemplate/parse"
)

/*

This files contains the Hugo related addons. All the other files in this
package is auto generated.

*/

// Export it so we can populate Hugo's func map with it, which makes it faster.
var GoFuncs = builtinFuncs()

// Preparer prepares the template before execution.
type Preparer interface {
	Prepare() (*Template, error)
}

// ExecHelper allows some custom eval hooks.
type ExecHelper interface {
	Init(ctx context.Context, tmpl Preparer)
	GetFunc(ctx context.Context, tmpl Preparer, name string) (reflect.Value, reflect.Value, bool)
	GetMethod(ctx context.Context, tmpl Preparer, receiver reflect.Value, name string) (method reflect.Value, firstArg reflect.Value)
	GetMapValue(ctx context.Context, tmpl Preparer, receiver, key reflect.Value) (reflect.Value, bool)
	// RedirectField returns the name of a field or method to evaluate on receiver
	// instead of the chain receiver.name.next, and whether to redirect.
	RedirectField(ctx context.Context, tmpl Preparer, receiver reflect.Value, name, next string) (string, bool)
	CheckReceiver(receiver reflect.Value) error
	OnCalled(ctx context.Context, tmpl Preparer, name string, args []reflect.Value, result reflect.Value)
}

// Executer executes a given template.
type Executer interface {
	ExecuteWithContext(ctx context.Context, p Preparer, wr io.Writer, data any) error
}

type executer struct {
	helper ExecHelper
}

func NewExecuter(helper ExecHelper) Executer {
	return &executer{helper: helper}
}

// Note: The context is currently not fully implemented in Hugo. This is a work in progress.
func (t *executer) ExecuteWithContext(ctx context.Context, p Preparer, wr io.Writer, data any) error {
	if ctx == nil {
		panic("nil context")
	}

	tmpl, err := p.Prepare()
	if err != nil {
		return err
	}

	value, ok := data.(reflect.Value)
	if !ok {
		value = reflect.ValueOf(data)
	}

	state := &state{
		ctx:    ctx,
		helper: t.helper,
		prep:   p,
		tmpl:   tmpl,
		wr:     wr,
		vars:   []variable{{"$", value}},
	}

	t.helper.Init(ctx, p)

	return tmpl.executeWithState(state, value)
}

// Prepare returns a template ready for execution.
func (t *Template) Prepare() (*Template, error) {
	return t, nil
}

// ReturnError is the sentinel used by the return keyword
// to signal an early exit from a template.
// A bare {{ return }} is trapped at the nearest template boundary,
// a {{ return <value> }} must be trapped by a partial invocation.
type ReturnError struct {
	Value    any
	HasValue bool
}

func (r *ReturnError) Error() string {
	return "return with a value is only supported in partials"
}

func (t *Template) executeWithState(state *state, value reflect.Value) (err error) {
	defer errRecover(&err)
	// Added for Hugo. Trap the return sentinel.
	defer func() {
		if r := recover(); r != nil {
			if rerr, ok := r.(*ReturnError); ok {
				if rerr.HasValue {
					err = rerr
				}
				return
			}
			panic(r)
		}
	}()
	if t.Tree == nil || t.Root == nil {
		state.errorf("%q is an incomplete or empty template", t.Name())
	}
	state.walk(value, t.Root)
	return
}

// Below are modified structs etc. The changes are marked with "Added for Hugo."

// state represents the state of an execution. It's not part of the
// template so that multiple executions of the same template
// can execute in parallel.
type state struct {
	tmpl   *Template
	ctx    context.Context // Added for Hugo. The original data context.
	prep   Preparer        // Added for Hugo.
	helper ExecHelper      // Added for Hugo.
	wr     io.Writer
	node   parse.Node // current node, for errors
	vars   []variable // push-down stack of variable values.
	depth  int        // the height of the stack of executing templates.
}

// newReturnError evaluates any return value and creates the return sentinel.
// Everything after the return keyword is evaluated as a command,
// so both {{ return $v }} and {{ return add . 42 }} work.
func (s *state) newReturnError(dot reflect.Value, cmd parse.Node, args []parse.Node, final reflect.Value) *ReturnError {
	rerr := &ReturnError{}

	toValue := func(v reflect.Value) any {
		if v.IsValid() && v.Type() == reflectValueType {
			v = v.Interface().(reflect.Value)
		}
		if !v.IsValid() {
			return nil
		}
		return v.Interface()
	}

	switch {
	case len(args) > 1:
		rerr.HasValue = true
		if _, ok := args[1].(*parse.NilNode); ok && len(args) == 2 && isMissing(final) {
			// {{ return nil }}
			break
		}
		c := *(cmd.(*parse.CommandNode))
		c.Args = args[1:]
		rerr.Value = toValue(s.evalCommand(dot, &c, final))
	case !isMissing(final):
		rerr.HasValue = true
		rerr.Value = toValue(final)
	}

	return rerr
}

// walkTemplate traps any bare return so it only ends the execution of the
// included template.
func (s *state) walkTemplate(dot reflect.Value, t *parse.TemplateNode) {
	defer func() {
		if r := recover(); r != nil {
			if rerr, ok := r.(*ReturnError); ok && !rerr.HasValue {
				return
			}
			panic(r)
		}
	}()
	s.walkTemplateOld(dot, t)
}

func (s *state) evalFunction(dot reflect.Value, node *parse.IdentifierNode, cmd parse.Node, args []parse.Node, final reflect.Value) reflect.Value {
	s.at(node)
	name := node.Ident

	// Added for Hugo.
	if name == "return" {
		panic(s.newReturnError(dot, cmd, args, final))
	}

	var function reflect.Value
	// Added for Hugo.
	var first reflect.Value
	var ok bool
	var isBuiltin bool
	if s.helper != nil {
		isBuiltin = name == "and" || name == "or"
		function, first, ok = s.helper.GetFunc(s.ctx, s.prep, name)
	}

	if !ok {
		function, isBuiltin, ok = findFunction(name, s.tmpl)
	}

	if !ok {
		s.errorf("%q is not a defined function", name)
	}
	if first != zero {
		return s.evalCall(dot, function, isBuiltin, cmd, name, args, final, first)
	}
	return s.evalCall(dot, function, isBuiltin, cmd, name, args, final)
}

// evalField evaluates an expression like (.Field) or (.Field arg1 arg2).
// The 'final' argument represents the return value from the preceding
// value of the pipeline, if any.
// evalFieldChain evaluates .X.Y.Z possibly preceded by a non-identifier,
// allowing the ExecHelper to replace two adjacent identifiers with one.
func (s *state) evalFieldChain(dot, receiver reflect.Value, node parse.Node, ident []string, args []parse.Node, final reflect.Value) reflect.Value {
	n := len(ident)
	for i := 0; i < n-1; i++ {
		// Added for Hugo.
		if s.helper != nil {
			if name, ok := s.helper.RedirectField(s.ctx, s.prep, receiver, ident[i], ident[i+1]); ok {
				ident = slices.Concat(ident[:i], []string{name}, ident[i+2:])
				n--
				if i == n-1 {
					break
				}
			}
		}
		receiver = s.evalField(dot, ident[i], node, nil, missingVal, receiver)
	}
	// Now if it's a method, it gets the arguments.
	return s.evalField(dot, ident[n-1], node, args, final, receiver)
}

func (s *state) evalField(dot reflect.Value, fieldName string, node parse.Node, args []parse.Node, final, receiver reflect.Value) reflect.Value {
	if !receiver.IsValid() {
		if s.tmpl.option.missingKey == mapError { // Treat invalid value as missing map key.
			s.errorf("nil data; no entry for key %q", fieldName)
		}
		return zero
	}
	typ := receiver.Type()
	receiver, isNil := indirect(receiver)
	if receiver.Kind() == reflect.Interface && isNil {
		// Calling a method on a nil interface can't work. The
		// MethodByName method call below would panic.
		s.errorf("nil pointer evaluating %s.%s", typ, fieldName)
		return zero
	}

	// Unless it's an interface, need to get to a value of type *T to guarantee
	// we see all methods of T and *T.
	ptr := receiver
	if ptr.Kind() != reflect.Interface && ptr.Kind() != reflect.Pointer && ptr.CanAddr() {
		ptr = ptr.Addr()
	}

	// Added for Hugo.
	if s.helper != nil {
		if err := s.helper.CheckReceiver(ptr); err != nil {
			s.errorf("%s", err)
		}
	}

	var first reflect.Value
	var method reflect.Value
	if s.helper != nil {
		method, first = s.helper.GetMethod(s.ctx, s.prep, ptr, fieldName)
	} else {
		method = ptr.MethodByName(fieldName)
	}

	if method.IsValid() {
		if first != zero {
			return s.evalCall(dot, method, false, node, fieldName, args, final, first)
		}

		return s.evalCall(dot, method, false, node, fieldName, args, final)
	}

	if method := ptr.MethodByName(fieldName); method.IsValid() {
		return s.evalCall(dot, method, false, node, fieldName, args, final)
	}
	hasArgs := len(args) > 1 || final != missingVal
	// It's not a method; must be a field of a struct or an element of a map.
	switch receiver.Kind() {
	case reflect.Struct:
		tField, ok := receiver.Type().FieldByName(fieldName)
		if ok {
			field, err := receiver.FieldByIndexErr(tField.Index)
			if !tField.IsExported() {
				s.errorf("%s is an unexported field of struct type %s", fieldName, typ)
			}
			if err != nil {
				s.errorf("%v", err)
			}
			// If it's a function, we must call it.
			if hasArgs {
				s.errorf("%s has arguments but cannot be invoked as function", fieldName)
			}
			return field
		}
	case reflect.Map:
		// If it's a map, attempt to use the field name as a key.
		nameVal := reflect.ValueOf(fieldName)
		if nameVal.Type().AssignableTo(receiver.Type().Key()) {
			if hasArgs {
				s.errorf("%s is not a method but has arguments", fieldName)
			}
			var result reflect.Value
			if s.helper != nil {
				// Added for Hugo.
				result, _ = s.helper.GetMapValue(s.ctx, s.prep, receiver, nameVal)
			} else {
				result = receiver.MapIndex(nameVal)
			}
			if !result.IsValid() {
				switch s.tmpl.option.missingKey {
				case mapInvalid:
					// Just use the invalid value.
				case mapZeroValue:
					result = reflect.Zero(receiver.Type().Elem())
				case mapError:
					s.errorf("map has no entry for key %q", fieldName)
				}
			}
			return result
		}
	case reflect.Pointer:
		etyp := receiver.Type().Elem()
		if etyp.Kind() == reflect.Struct {
			if _, ok := etyp.FieldByName(fieldName); !ok {
				// If there's no such field, say "can't evaluate"
				// instead of "nil pointer evaluating".
				break
			}
		}
		if isNil {
			s.errorf("nil pointer evaluating %s.%s", typ, fieldName)
		}
	}
	s.errorf("can't evaluate field %s in type %s", fieldName, typ)
	panic("not reached")
}

// newErrorWithCause creates a new error with the given cause.
func newErrorWithCause(err error) *TryError {
	return &TryError{Err: err, Cause: herrors.Cause(err)}
}

// TryError wraps an error with a cause.
type TryError struct {
	Err   error
	Cause error
}

func (e *TryError) Error() string {
	return e.Err.Error()
}

func (e *TryError) Unwrap() error {
	return e.Err
}

// TryValue is what gets returned when using the "try" keyword.
type TryValue struct {
	// Value is the value returned by the function or method wrapped with "try".
	// This will always be nil if Err is set.
	Value any

	// Err is the error returned by the function or method wrapped with "try".
	// This will always be nil if Value is set.
	Err *TryError
}

// evalCall executes a function or method call. If it's a method, fun already has the receiver bound, so
// it looks just like a function call. The arg list, if non-nil, includes (in the manner of the shell), arg[0]
// as the function itself.
func (s *state) evalCall(dot, fun reflect.Value, isBuiltin bool, node parse.Node, name string, args []parse.Node, final reflect.Value, first ...reflect.Value) (val reflect.Value) {
	// Added for Hugo.
	if name == "try" {
		defer func() {
			if r := recover(); r != nil {
				if _, ok := r.(*ReturnError); ok {
					panic(r)
				}
				// Cause: herrors.Cause(err)
				if err, ok := r.(error); ok {
					val = reflect.ValueOf(TryValue{Value: nil, Err: newErrorWithCause(err)})
				} else {
					val = reflect.ValueOf(TryValue{Value: nil, Err: newErrorWithCause(fmt.Errorf("%v", r))})
				}
			}
		}()
	}

	if args != nil {
		args = args[1:] // Zeroth arg is function name/node; not passed to function.
	}
	typ := fun.Type()
	numFirst := len(first)        // Added for Hugo
	numIn := len(args) + numFirst // Added for Hugo
	if !isMissing(final) {
		numIn++
	}
	numFixed := len(args) + len(first) // Adjusted for Hugo
	if typ.IsVariadic() {
		numFixed = typ.NumIn() - 1 // last arg is the variadic one.
		if numIn < numFixed {
			s.errorf("wrong number of args for %s: want at least %d got %d", name, typ.NumIn()-1, len(args))
		}
	} else if numIn != typ.NumIn() {
		s.errorf("wrong number of args for %s: want %d got %d", name, typ.NumIn(), numIn)
	}
	if err := goodFunc(name, typ); err != nil {
		s.errorf("%v", err)
	}

	unwrap := func(v reflect.Value) reflect.Value {
		if v.Type() == reflectValueType {
			v = v.Interface().(reflect.Value)
		}
		return v
	}

	// Special case for builtin and/or, which short-circuit.
	if isBuiltin && (name == "and" || name == "or") {
		argType := typ.In(0)
		var v reflect.Value
		for _, arg := range args {
			v = s.evalArg(dot, argType, arg).Interface().(reflect.Value)
			if truth(v) == (name == "or") {
				// This value was already unwrapped
				// by the .Interface().(reflect.Value).
				return v
			}
		}
		if !final.Equal(missingVal) {
			// The last argument to and/or is coming from
			// the pipeline. We didn't short circuit on an earlier
			// argument, so we are going to return this one.
			// We don't have to evaluate final, but we do
			// have to check its type. Then, since we are
			// going to return it, we have to unwrap it.
			v = unwrap(s.validateType(final, argType))
		}
		return v
	}

	// Build the arg list.
	argv := make([]reflect.Value, numIn)
	// Args must be evaluated. Fixed args first.
	i := len(first)                                     // Adjusted for Hugo.
	for ; i < numFixed && i < len(args)+numFirst; i++ { // Adjusted for Hugo.
		argv[i] = s.evalArg(dot, typ.In(i), args[i-numFirst]) // Adjusted for Hugo.
	}
	// Now the ... args.
	if typ.IsVariadic() {
		argType := typ.In(typ.NumIn() - 1).Elem() // Argument is a slice.
		for ; i < len(args)+numFirst; i++ {       // Adjusted for Hugo.
			argv[i] = s.evalArg(dot, argType, args[i-numFirst]) // Adjusted for Hugo.
		}
	}
	// Add final value if necessary.
	if !isMissing(final) {
		t := typ.In(typ.NumIn() - 1)
		if typ.IsVariadic() {
			if numIn-1 < numFixed {
				// The added final argument corresponds to a fixed parameter of the function.
				// Validate against the type of the actual parameter.
				t = typ.In(numIn - 1)
			} else {
				// The added final argument corresponds to the variadic part.
				// Validate against the type of the elements of the variadic slice.
				t = t.Elem()
			}
		}
		argv[i] = s.validateType(final, t)
	}

	// Special case for the "call" builtin.
	// Insert the name of the callee function as the first argument.
	if isBuiltin && name == "call" {
		var calleeName string
		if len(args) == 0 {
			// final must be present or we would have errored out above.
			calleeName = final.String()
		} else {
			calleeName = args[0].String()
		}
		argv = append([]reflect.Value{reflect.ValueOf(calleeName)}, argv...)
		fun = reflect.ValueOf(call)
	}

	// Added for Hugo
	for i := range first {
		argv[i] = s.validateType(first[i], typ.In(i))
	}

	v, err := safeCall(fun, argv)
	// If we have an error that is not nil, stop execution and return that
	// error to the caller.
	if err != nil {
		s.at(node)
		s.errorf("error calling %s: %w", name, err)
	}
	vv := unwrap(v)

	// Added for Hugo
	if s.helper != nil {
		s.helper.OnCalled(s.ctx, s.prep, name, argv, vv)
	}

	// Added for Hugo.
	if name == "try" {
		return reflect.ValueOf(TryValue{Value: vv.Interface()})
	}

	return vv
}

// validateType guarantees that the value is valid and assignable to the type.
func (s *state) validateType(value reflect.Value, typ reflect.Type) reflect.Value {
	if !value.IsValid() {
		if typ == nil {
			// An untyped nil interface{}. Accept as a proper nil value.
			return reflect.ValueOf(nil)
		}
		if canBeNil(typ) {
			// Like above, but use the zero value of the non-nil type.
			return reflect.Zero(typ)
		}
		s.errorf("invalid value; expected %s", typ)
	}
	if typ == reflectValueType && value.Type() != typ {
		return reflect.ValueOf(value)
	}
	if typ != nil && !value.Type().AssignableTo(typ) {
		if value.Kind() == reflect.Interface && !value.IsNil() {
			value = value.Elem()
			if value.Type().AssignableTo(typ) {
				return value
			}
			// fallthrough
		}
		// Does one dereference or indirection work? We could do more, as we
		// do with method receivers, but that gets messy and method receivers
		// are much more constrained, so it makes more sense there than here.
		// Besides, one is almost always all you need.
		switch {
		case value.Kind() == reflect.Pointer && value.Type().Elem().AssignableTo(typ):
			value = value.Elem()
			if !value.IsValid() {
				s.errorf("dereference of nil pointer of type %s", typ)
			}
		case reflect.PointerTo(value.Type()).AssignableTo(typ) && value.CanAddr():
			value = value.Addr()
		default:
			// Added for Hugo.
			if v, ok := hreflect.ConvertIfPossible(value, typ); ok {
				value = v
			} else {
				s.errorf("wrong type for value; expected %s; got %s", typ, value.Type())
			}

		}
	}
	return value
}

func isTrue(val reflect.Value) (truth, ok bool) {
	return hreflect.IsTruthfulValue(val), true
}

func (t *Template) All() iter.Seq[*Template] {
	return func(yield func(t *Template) bool) {
		if t.common == nil {
			return
		}
		t.muTmpl.RLock()
		defer t.muTmpl.RUnlock()
		for _, v := range t.tmpl {
			if !yield(v) {
				return
			}
		}
	}
}

var (
	anyType                  = reflect.TypeFor[any]()
	funcVariadicAnyString    = reflect.TypeFor[func(...any) string]()
	funcString               = reflect.TypeFor[func() string]()
	funcCtxVariadicAnyAnyErr = reflect.TypeFor[func(context.Context, ...any) (any, error)]()
	funcAnyVariadicAnyBool   = reflect.TypeFor[func(any, ...any) bool]()
	funcParams               = reflect.TypeFor[func() hmaps.Params]()
	funcAnyAnyBoolErr        = reflect.TypeFor[func(any, any) (bool, error)]()
	funcAnyStringErr         = reflect.TypeFor[func(any) (string, error)]()
	funcCtxStringVariadicAny = reflect.TypeFor[func(context.Context, string, ...any) (any, error)]()
	funcReflectValueBool     = reflect.TypeFor[func(reflect.Value) bool]()
	funcMap                  = reflect.TypeFor[func() map[string]any]()
	funcVariadicAnyMapErr    = reflect.TypeFor[func(...any) (map[string]any, error)]()
	funcAny                  = reflect.TypeFor[func() any]()
	funcBool                 = reflect.TypeFor[func() bool]()
	funcStringVariadicAny    = reflect.TypeFor[func(string, ...any) string]()
	funcAnyVariadicAnyAnyErr = reflect.TypeFor[func(any, ...any) (any, error)]()
)

// safeCall runs fun with args and returns the result and error, if any.
// If the call panics, the panic value is returned as an error.
// This replaces the upstream safeCall and calls the most common function
// signatures directly, avoiding the allocations in reflect.Value.Call.
// See issue 15385.
func safeCall(fun reflect.Value, args []reflect.Value) (val reflect.Value, err error) {
	defer func() {
		if r := recover(); r != nil {
			if e, ok := r.(error); ok {
				err = e
			} else {
				err = fmt.Errorf("%v", r)
			}
		}
	}()

	switch fun.Type() {
	case funcVariadicAnyString:
		f, _ := reflect.TypeAssert[func(...any) string](fun)
		return reflect.ValueOf(f(anyArgs(args)...)), nil
	case funcString:
		f, _ := reflect.TypeAssert[func() string](fun)
		return reflect.ValueOf(f()), nil
	case funcCtxVariadicAnyAnyErr:
		f, _ := reflect.TypeAssert[func(context.Context, ...any) (any, error)](fun)
		ctx, _ := args[0].Interface().(context.Context)
		v, err := f(ctx, anyArgs(args[1:])...)
		return anyValue(v), err
	case funcAnyVariadicAnyBool:
		f, _ := reflect.TypeAssert[func(any, ...any) bool](fun)
		return reflect.ValueOf(f(args[0].Interface(), anyArgs(args[1:])...)), nil
	case funcParams:
		f, _ := reflect.TypeAssert[func() hmaps.Params](fun)
		return reflect.ValueOf(f()), nil
	case funcAnyAnyBoolErr:
		f, _ := reflect.TypeAssert[func(any, any) (bool, error)](fun)
		v, err := f(args[0].Interface(), args[1].Interface())
		return reflect.ValueOf(v), err
	case funcAnyStringErr:
		f, _ := reflect.TypeAssert[func(any) (string, error)](fun)
		v, err := f(args[0].Interface())
		return reflect.ValueOf(v), err
	case funcCtxStringVariadicAny:
		f, _ := reflect.TypeAssert[func(context.Context, string, ...any) (any, error)](fun)
		ctx, _ := args[0].Interface().(context.Context)
		v, err := f(ctx, args[1].String(), anyArgs(args[2:])...)
		return anyValue(v), err
	case funcReflectValueBool:
		f, _ := reflect.TypeAssert[func(reflect.Value) bool](fun)
		v, _ := reflect.TypeAssert[reflect.Value](args[0])
		return reflect.ValueOf(f(v)), nil
	case funcMap:
		f, _ := reflect.TypeAssert[func() map[string]any](fun)
		return reflect.ValueOf(f()), nil
	case funcVariadicAnyMapErr:
		f, _ := reflect.TypeAssert[func(...any) (map[string]any, error)](fun)
		v, err := f(anyArgs(args)...)
		return reflect.ValueOf(v), err
	case funcAny:
		f, _ := reflect.TypeAssert[func() any](fun)
		return anyValue(f()), nil
	case funcBool:
		f, _ := reflect.TypeAssert[func() bool](fun)
		return reflect.ValueOf(f()), nil
	case funcStringVariadicAny:
		f, _ := reflect.TypeAssert[func(string, ...any) string](fun)
		return reflect.ValueOf(f(args[0].String(), anyArgs(args[1:])...)), nil
	case funcAnyVariadicAnyAnyErr:
		f, _ := reflect.TypeAssert[func(any, ...any) (any, error)](fun)
		v, err := f(args[0].Interface(), anyArgs(args[1:])...)
		return anyValue(v), err
	}

	ret := fun.Call(args)
	if len(ret) == 2 && !ret[1].IsNil() {
		return ret[0], ret[1].Interface().(error)
	}
	return ret[0], nil
}

func anyArgs(args []reflect.Value) []any {
	s := make([]any, len(args))
	for i, arg := range args {
		s[i] = arg.Interface()
	}
	return s
}

// anyValue returns a valid reflect.Value also for nil, matching what
// reflect.Value.Call returns for an any result.
func anyValue(v any) reflect.Value {
	if v == nil {
		return reflect.Zero(anyType)
	}
	return reflect.ValueOf(v)
}
