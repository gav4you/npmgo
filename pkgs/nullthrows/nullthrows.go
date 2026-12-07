// Copyright (c) 2016 Andres Suarez. MIT License (see LICENSE).
// Translated to Go by the npmgo contributors from nullthrows 1.1.1 (nullthrows.js).

// Package nullthrows is a Go translation of the npm package nullthrows@1.1.1 (https://github.com/zertosh/nullthrows):
// it returns a value that is not null or undefined, and throws for one that is. The original copyright notice and MIT
// license are preserved in LICENSE.
//
// The package has one build (nullthrows.js), which every export condition loads; its module is the function, with
// itself as `default` and a non-enumerable `__esModule`, true.
package nullthrows

import (
	"github.com/gav4you/npmgo/internal/jsop"
	"github.com/gav4you/npmgo/internal/jsvalue"
)

type (
	// Undefined is JavaScript's undefined.
	Undefined = jsvalue.Undefined
	// TypeError is JavaScript's TypeError, which Nullthrows panics with where V8 throws one.
	TypeError = jsvalue.TypeError
)

// Error is the Error that Nullthrows throws: its message, and its framesToPop, 1 (the original's hint to error
// reporters to skip nullthrows's own stack frame).
type Error struct {
	Message     string
	FramesToPop float64
}

func (e *Error) Error() string { return e.Message }

// Nullthrows is the original's nullthrows(x, message): x, when it is not null or undefined (x != null); otherwise it
// panics with an *Error whose message is message's string (new Error(message): a symbol panics with V8's TypeError),
// or "Got unexpected " + x when message is absent or undefined. Arguments after the second are ignored.
func Nullthrows(x any, message ...any) any {
	if !jsvalue.IsNullish(x) {
		return x
	}
	var msg any = Undefined{}
	if len(message) > 0 {
		msg = message[0]
	}
	var text string
	if !jsvalue.IsUndefined(msg) {
		text = jsvalue.ToString(msg)
	} else {
		text = jsop.Add("Got unexpected ", x).(string)
	}
	panic(&Error{Message: text, FramesToPop: 1})
}
