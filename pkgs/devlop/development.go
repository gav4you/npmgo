// Copyright (c) 2023 Titus Wormer <tituswormer@gmail.com>. MIT License (see LICENSE).
// Translated to Go by the npmgo contributors from devlop 1.1.0 (lib/development.js).

package devlop

import (
	"fmt"
	"os"
	"reflect"
	"runtime"
	"strings"
	"sync"

	"github.com/gav4you/npmgo/internal/jsvalue"
	"github.com/gav4you/npmgo/internal/modstate"
	"github.com/gav4you/npmgo/internal/nodeutil"
	"github.com/gav4you/npmgo/pkgs/dequal"
)

// AssertionError is the error the development build's assertions panic with (JavaScript's AssertionError, a subclass
// of Error whose own properties are name, code, actual, expected, generated and operator, in that order).
type AssertionError struct {
	Name    string // "Assertion"
	Code    string // "ERR_ASSERTION"
	Message string
	// Actual and Expected are the values compared: Equal's arguments, or false and true for Ok and Unreachable.
	Actual, Expected any
	// Generated is whether Message is the default message (no message was given).
	Generated bool
	// Operator is "equal" (Equal) or "ok" (Ok and Unreachable).
	Operator string
}

// Error returns the message, as the other errors of npmgo's model do. (JavaScript's String(error) is
// "Assertion: " + message.)
func (e *AssertionError) Error() string { return e.Message }

// ConsoleError is console.error(text) for the deprecation warnings: the text and a newline on standard error. Replace
// it to capture them (before the package is used from several goroutines).
var ConsoleError = func(text string) { fmt.Fprintln(os.Stderr, text) }

// codesWarned is the module's codesWarned set: the codes a warning has been written for.
var codesWarned struct {
	sync.Mutex
	set map[string]bool
}

func init() {
	modstate.Register(func() {
		codesWarned.Lock()
		codesWarned.set = nil
		codesWarned.Unlock()
	})
}

// stackTraceLimit is V8's default Error.stackTraceLimit.
const stackTraceLimit = 10

// deprecationWarning is console.error(new DeprecationError(message, code)): a DeprecationError has the own properties
// name ('DeprecationWarning') and code (code || undefined), and util.inspect shows its stack and then the code, the
// name being in the stack's first line.
func deprecationWarning(message string, code []string) {
	header := "DeprecationWarning"
	if message != "" {
		header += ": " + message
	}
	var stack strings.Builder
	stack.WriteString(header)
	pcs := make([]uintptr, stackTraceLimit)
	// Skip runtime.Callers and deprecationWarning: the first frame is the wrapper, as V8's is `deprecated`.
	frames := runtime.CallersFrames(pcs[:runtime.Callers(2, pcs)])
	for {
		f, more := frames.Next()
		fmt.Fprintf(&stack, "\n    at %s (%s:%d)", f.Function, f.File, f.Line)
		if !more {
			break
		}
	}
	var codeValue any = nodeutil.Undefined{}
	if len(code) > 0 && code[0] != "" {
		codeValue = code[0]
	}
	err := &nodeutil.Error{
		Proto:   nodeutil.Proto{Constructor: "DeprecationError"},
		Name:    "DeprecationWarning",
		Message: message,
		Stack:   stack.String(),
		Props: []nodeutil.Prop{
			{Key: "name", Value: "DeprecationWarning"},
			{Key: "code", Value: codeValue},
		},
	}
	ConsoleError(nodeutil.Format(err))
}

func developmentDeprecate[F any](fn F, message string, code []string) F {
	value := reflect.ValueOf(&fn).Elem()
	if value.Kind() == reflect.Interface && !value.IsNil() {
		value = value.Elem()
	}
	if value.Kind() != reflect.Func {
		var v any // a nil interface: null
		if value.Kind() != reflect.Interface {
			v = value.Interface()
		}
		switch jsvalue.TypeOf(v) {
		case "undefined", "boolean", "number", "string", "symbol", "bigint":
			// Object.setPrototypeOf(deprecated, fn) throws for undefined and the primitives.
			panic(&jsvalue.TypeError{Message: "Object prototype may only be an Object or null: " + jsvalue.String(v)})
		}
		// JavaScript wraps null or any object, and throws when the wrapper is called; a Go wrapper needs a func type.
		panic(fmt.Sprintf("devlop: Deprecate needs a func to wrap, not a %s", value.Type()))
	}
	var mu sync.Mutex
	warned := false
	deprecated := reflect.MakeFunc(value.Type(), func(args []reflect.Value) []reflect.Value {
		mu.Lock()
		first := !warned
		warned = true
		mu.Unlock()
		if first {
			// The code is checked and added in one step, so that two goroutines cannot both warn for it. JavaScript
			// adds it after console.error returns: a ConsoleError that calls a wrapper with the same code warns for
			// it again there and not here, and a ConsoleError that panics leaves the code out, which the deferred
			// func below does (console.error that throws never gets to codesWarned.add).
			codesWarned.Lock()
			skip := len(code) > 0 && codesWarned.set[code[0]]
			if !skip && len(code) > 0 {
				if codesWarned.set == nil {
					codesWarned.set = map[string]bool{}
				}
				codesWarned.set[code[0]] = true
			}
			codesWarned.Unlock()
			if !skip {
				written := false
				defer func() {
					if !written && len(code) > 0 {
						codesWarned.Lock()
						delete(codesWarned.set, code[0])
						codesWarned.Unlock()
					}
				}()
				deprecationWarning(message, code)
				written = true
			}
		}
		if value.IsNil() {
			// Reflect.apply(null, this, args)
			panic(&jsvalue.TypeError{Message: "Function.prototype.apply was called on null, which is null and not a function"})
		}
		if value.Type().IsVariadic() {
			return value.CallSlice(args)
		}
		return value.Call(args)
	})
	return deprecated.Interface().(F)
}

func developmentEqual(actual, expected any, message []any) {
	assert(dequal.Dequal(actual, expected), actual, expected, "equal", "Expected values to be deeply equal", message)
}

func developmentOk(value any, message []any) {
	assert(jsvalue.Truthy(value), false, true, "ok", "Expected value to be truthy", message)
}

func developmentUnreachable(message []any) {
	assert(false, false, true, "ok", "Unreachable", message)
}

// assert is assert(bool, actual, expected, operator, defaultMessage, userMessage).
func assert(ok bool, actual, expected any, operator, defaultMessage string, message []any) {
	if ok {
		return
	}
	var userMessage any = jsvalue.Undefined{}
	if len(message) > 0 {
		userMessage = message[0]
	}
	if _, isError := userMessage.(error); isError && !jsvalue.IsNull(userMessage) {
		panic(userMessage) // userMessage instanceof Error
	}
	text := defaultMessage
	if jsvalue.Truthy(userMessage) {
		text = jsvalue.ToString(userMessage) // super(message), which panics for a symbol
	}
	panic(&AssertionError{
		Name:      "Assertion",
		Code:      "ERR_ASSERTION",
		Message:   text,
		Actual:    actual,
		Expected:  expected,
		Generated: !jsvalue.Truthy(userMessage),
		Operator:  operator,
	})
}
