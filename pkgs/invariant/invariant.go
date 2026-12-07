// Copyright (c) 2013-present, Facebook, Inc. MIT License (see LICENSE).
// Translated to Go by the npmgo contributors from invariant 2.2.4 (invariant.js).

// Package invariant is a Go translation of the npm package invariant@2.2.4 (https://github.com/zertosh/invariant,
// its Node build, invariant.js): it throws an error with a formatted message when a condition is false. The original
// copyright notice and MIT license are preserved in LICENSE.
//
// The JavaScript module reads process.env.NODE_ENV when it is loaded. Here Load is the module body as a function of
// the environment, and Invariant is the module loaded for this process when the package is initialised.
//
// The package's package.json lists loose-envify as a dependency, but neither of its builds requires it: it is named as
// a browserify transform ("browserify": {"transform": ["loose-envify"]}), which inlines process.env.NODE_ENV when a
// bundle is built. The "browser" field maps the package to browser.js for bundlers, which Node does not read; that
// build reads process.env.NODE_ENV at each call instead of once, and is not ported.
package invariant

import (
	"os"
	"regexp"

	"github.com/gav4you/npmgo/internal/js"
	"github.com/gav4you/npmgo/internal/jsop"
	"github.com/gav4you/npmgo/internal/jsvalue"
)

type (
	// Undefined is JavaScript's undefined.
	Undefined = jsvalue.Undefined
	// TypeError is JavaScript's TypeError, which Invariant panics with where V8 throws one.
	TypeError = jsvalue.TypeError
)

// Error is the Error that invariant throws for a false condition: its name ("Invariant Violation", or "Error" for the message of the
// production build without a format), its message and its framesToPop, 1 (the original's hint to error reporters to
// skip invariant's own stack frame).
type Error struct {
	Name        string
	Message     string
	FramesToPop float64
}

func (e *Error) Error() string { return e.Name + ": " + e.Message }

// NotModelled is the error Invariant panics with for what it does not model.
type NotModelled = jsvalue.Error

// Func is the module's function, invariant(condition, format, a, b, c, d, e, f).
type Func func(condition, format any, args ...any)

// percentS is the original's /%s/g, a literal.
var percentS = regexp.MustCompile(`%s`)

// Load evaluates the module body with process.env as env (an absent name is undefined) and returns its function.
//
// The function panics with an *Error unless condition is truthy. Unless NODE_ENV is "production", a format that is
// undefined panics first, whatever the condition, with a *jsvalue.Error (an Error without framesToPop), "invariant
// requires an error message argument". The message is
// format with each %s replaced by the next of the arguments a to f (made strings as String.prototype.replace makes the
// results of its function: undefined after them, and a symbol panics with V8's TypeError), named "Invariant Violation";
// with no format (in production), it is the minified message, named "Error". format.replace is a method call: null
// and undefined panic with V8's TypeError at its read, and any other value that is no string with "format.replace is
// not a function" where its replace is no function (an object's own replace that is a function is not modelled: the
// call panics with a NotModelled that says so). Arguments after the eighth are ignored.
func Load(env map[string]string) Func {
	nodeEnv, set := env["NODE_ENV"]
	production := set && nodeEnv == "production"

	return func(condition, format any, rest ...any) {
		if !production {
			if jsvalue.IsUndefined(format) {
				panic(&jsvalue.Error{Message: "invariant requires an error message argument"})
			}
		}

		if !jsvalue.Truthy(condition) {
			var err *Error
			if jsvalue.IsUndefined(format) {
				err = &Error{Name: "Error", Message: "Minified exception occurred; use the non-minified dev environment " +
					"for the full error message and additional helpful warnings."}
			} else {
				args := make([]any, 6)
				for i := range args {
					args[i] = Undefined{}
					if i < len(rest) {
						args[i] = rest[i]
					}
				}
				argIndex := 0
				err = &Error{Name: "Error", Message: replace(format, func() string {
					var arg any = Undefined{}
					if argIndex < len(args) {
						arg = args[argIndex]
					}
					argIndex++
					return jsop.Add("", arg).(string)
				})}
				err.Name = "Invariant Violation"
			}

			err.FramesToPop = 1 // we don't care about invariant's own frame
			panic(err)
		}
	}
}

// replace is format.replace(/%s/g, fn): each %s of a string replaced by fn's result, in order.
func replace(format any, fn func() string) string {
	if s, ok := format.(string); ok {
		return percentS.ReplaceAllStringFunc(s, func(string) string { return fn() })
	}
	if jsvalue.IsNullish(format) {
		panic(js.ReadError(format, "replace"))
	}
	if !js.IsFunction(jsop.Get(format, "replace")) {
		panic(js.NotAFunction("format.replace"))
	}
	panic(&NotModelled{Message: "invariant: a replace method of the format's own is not modelled"})
}

// processEnv is process.env: the environment, whose names Node looks up without regard to case on Windows, as Go's
// os.LookupEnv does there.
func processEnv() map[string]string {
	env := map[string]string{}
	if v, ok := os.LookupEnv("NODE_ENV"); ok {
		env["NODE_ENV"] = v
	}
	return env
}

// Invariant is require('invariant') for this process (process.env.NODE_ENV when the package is initialised).
var Invariant = Load(processEnv())
