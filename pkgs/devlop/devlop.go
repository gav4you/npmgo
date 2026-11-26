// Copyright (c) 2023 Titus Wormer <tituswormer@gmail.com>. MIT License (see LICENSE).
// Translated to Go by the npmgo contributors from devlop 1.1.0 (lib/default.js, and the exported functions of
// lib/development.js, whose bodies are in development.go).

// Package devlop is a Go translation of the npm package devlop@1.1.0 (https://github.com/wooorm/devlop): assertions
// and deprecation warnings that run in development and do nothing otherwise. The original copyright notice and MIT
// license are preserved in LICENSE.
//
// # Builds
//
// The original has two builds, chosen by Node's export conditions: lib/development.js under
// `node --conditions=development`, and lib/default.js otherwise, in which every function does nothing (deprecate
// returns the function it is given). The condition applies to the whole process, so every package with a development
// build switches with it. Here the build tag npmgo_development plays that part, for every npmgo port with a
// development build: `go build -tags npmgo_development` selects this package's development build, and Development is
// then true; without the tag the default build runs.
//
// The default build of a package that uses devlop has its assertions compiled out, so their arguments are never
// evaluated. A Go call evaluates its arguments, so a port that needs that writes
//
//	if devlop.Development {
//		devlop.Ok(expensive(), "message")
//	}
//
// which the compiler removes when Development is false.
//
// # Panics
//
// A failed assertion panics with an *AssertionError, as the original throws one. The errors that the original leaves
// to JavaScript to throw are npmgo's model of them, which package dequal names: *dequal.TypeError (a symbol as an
// assertion's message; Deprecate of undefined or a primitive; a call of the wrapper of a nil func) and
// *dequal.RangeError (Equal on a cyclic value).
//
// # Limits
//
//   - Deprecate's wrapper has the type of the func it wraps and calls it; JavaScript's wrapper also passes `this`, can be
//     called with new (Reflect.construct, for a class), and inherits the function's own properties
//     (Object.setPrototypeOf(deprecated, fn)), none of which a Go func has. A value that is not a func (or an interface
//     holding one) makes Deprecate panic, where JavaScript throws only for undefined and primitives and wraps any object.
//   - The warning is console.error(new DeprecationError(message, code)): util.inspect of the error, its stack and its
//     code, on standard error. The stack lists the Go frames from the wrapper up (at most 10, as V8's
//     Error.stackTraceLimit does) where V8 lists JavaScript's, and the text is never coloured, where Node colours it
//     when standard error is a colour terminal (or FORCE_COLOR says so). Messages and codes are strings (with "" a
//     code of its own, as in JavaScript), as the original's types say; JavaScript also takes any value.
//   - The codes warned for are shared by all goroutines, and a code is checked and added in one step, before the
//     warning is written, so that two goroutines cannot both warn for it. JavaScript adds the code once console.error
//     has returned: a ConsoleError that itself calls another wrapper with the same code makes that one warn too in
//     JavaScript, and not here. (When ConsoleError panics, the code is taken back, as JavaScript never adds it.)
//   - An assertion's message that is a Go error (any value with an Error method, not nil) is the JavaScript Error
//     instance: it is thrown (panicked) as it is.
//   - Any other message that is not a string is converted as npmgo's model converts a value to a string, which is
//     JavaScript's conversion for booleans, numbers, BigInts, symbols (a TypeError), plain objects, arrays, RegExps,
//     Maps, Sets, ArrayBuffers, DataViews and typed arrays. It is not JavaScript's for a function (whose string is its
//     source text), for a Date (the time in the local zone, or "Invalid Date"), for a plain object with an own
//     toString property that is not a func() string or a func() any (JavaScript calls any function, and without a
//     callable one turns to valueOf or throws a TypeError), or for an array that contains itself (JavaScript leaves
//     the inner one out; the conversion here recurses until the stack is used up). The original's types allow a
//     string, an Error, null and undefined.
package devlop

// Deprecate is deprecate(fn, message, code): in the development build, a wrapper of fn that the first time it is
// called writes a deprecation warning to standard error (through ConsoleError) and then, and every time, calls fn and
// returns what it returns. With a code, only one warning is written for all the wrappers given that code, whichever
// is called first (the empty string is a code too); without one (null and undefined in JavaScript), each wrapper
// warns once. In the default build it returns fn.
func Deprecate[F any](fn F, message string, code ...string) F {
	if Development {
		return developmentDeprecate(fn, message, code)
	}
	return defaultDeprecate(fn)
}

// Equal is equal(actual, expected, message): in the development build, it panics with an *AssertionError (operator
// "equal", default message "Expected values to be deeply equal") unless dequal(actual, expected); see Ok for message.
// What dequal.Dequal panics with passes through, as what the original's dequal throws does: a *dequal.RangeError for
// a cyclic value, and *dequal.Unsupported for a Go value outside dequal's model. In the default build it does
// nothing.
func Equal(actual, expected any, message ...any) {
	if Development {
		developmentEqual(actual, expected, message)
	} else {
		defaultEqual(actual, expected, message)
	}
}

// Ok is ok(value, message): in the development build, it panics with an *AssertionError (operator "ok", actual
// false, expected true, default message "Expected value to be truthy") unless value is truthy. message is optional:
// an error (JavaScript's Error instance) is panicked as it is; another truthy value is the AssertionError's message,
// converted to a string as JavaScript's Error constructor converts it (5 is "5", a symbol panics with JavaScript's
// TypeError; the limits above name the values whose conversion is not JavaScript's); a falsy one ("" or null) gives
// the default message. In the default build it does nothing.
func Ok(value any, message ...any) {
	if Development {
		developmentOk(value, message)
	} else {
		defaultOk(value, message)
	}
}

// Unreachable is unreachable(message): in the development build, it panics with an *AssertionError (operator "ok",
// actual false, expected true, default message "Unreachable"); see Ok for message. In the default build it does
// nothing.
func Unreachable(message ...any) {
	if Development {
		developmentUnreachable(message)
	} else {
		defaultUnreachable(message)
	}
}

// The default build (lib/default.js).

func defaultDeprecate[F any](fn F) F { return fn }

func defaultEqual(actual, expected any, message []any) {}

func defaultOk(value any, message []any) {}

func defaultUnreachable(message []any) {}
