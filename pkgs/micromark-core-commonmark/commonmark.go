// Copyright (c) Titus Wormer <tituswormer@gmail.com>. MIT License (see LICENSE).
// Translated to Go by the npmgo contributors from micromark-core-commonmark 2.0.3 (dev/index.js, whose compiled form
// is index.js).

// Package micromarkcorecommonmark is a Go translation of the npm package micromark-core-commonmark@2.0.3
// (https://github.com/micromark/micromark/tree/main/packages/micromark-core-commonmark): the constructs that make up
// CommonMark, which micromark tokenizes markdown with. The original copyright notice and MIT license are preserved in
// LICENSE.
//
// Each construct is a *micromarkutiltypes.Construct, and each of its tokenizer's states is named as the original's
// function (micromark-util-types' State), so that micromark's development build writes the debug lines the original
// writes.
//
// The package's "development" export condition (dev/) reads micromark-util-symbol's tables when it runs, and so does
// the port; the default one has them inlined (see micromark-util-character). The development build also asserts what
// it expects (devlop's ok), which the port does only when built with the npmgo_development tag (devlop.Development).
package micromarkcorecommonmark

import (
	"math"
	"slices"
	"strings"
	"unicode/utf16"
	"unicode/utf8"

	"github.com/gav4you/npmgo/internal/js"
	"github.com/gav4you/npmgo/internal/jsvalue"
	"github.com/gav4you/npmgo/pkgs/devlop"
	symbol "github.com/gav4you/npmgo/pkgs/micromark-util-symbol"
	micromarkutiltypes "github.com/gav4you/npmgo/pkgs/micromark-util-types"
)

type (
	// Code is micromark-util-types' Code.
	Code = micromarkutiltypes.Code
	// State is micromark-util-types' State.
	State = micromarkutiltypes.State
	// Construct is micromark-util-types' Construct.
	Construct = micromarkutiltypes.Construct
	// Effects is micromark-util-types' Effects.
	Effects = micromarkutiltypes.Effects
	// TokenizeContext is micromark-util-types' TokenizeContext.
	TokenizeContext = micromarkutiltypes.TokenizeContext
	// Token is micromark-util-types' Token.
	Token = micromarkutiltypes.Token
	// Event is micromark-util-types' Event.
	Event = micromarkutiltypes.Event
	// TypeError is JavaScript's TypeError, which the constructs panic with where the originals throw one.
	TypeError = jsvalue.TypeError
)

// newState is micromark-util-types' NewState.
func newState(name string, fn func(code Code) State) State {
	return micromarkutiltypes.NewState(name, fn)
}

// assert is the development build's assert (devlop's ok) for a condition that has no effect and cannot fail to be
// evaluated: the default build of the original has the whole call removed, and Go evaluates value either way. A check
// whose evaluation can fail is written as `if devlop.Development { ... }` instead.
func assert(value bool, message ...any) {
	if devlop.Development {
		devlop.Ok(value, message...)
	}
}

// undefinedCode stands for undefined in a variable of the original that holds a code and starts as (or is set to)
// undefined: NaN, which is equal to no code, as undefined is strictly equal to no code.
var undefinedCode = micromarkutiltypes.Num(math.NaN())

// charCodeAt is s.charCodeAt(index): the UTF-16 code unit of s at index (a character past U+FFFF is two units), or
// NaN when index is not within s.
func charCodeAt(s string, index int) Code {
	// The units of ASCII characters are their bytes.
	for i := 0; i < len(s) && s[i] < utf8.RuneSelf; i++ {
		if i == index {
			return micromarkutiltypes.Num(float64(s[i]))
		}
	}
	units := utf16.Encode([]rune(s))
	if index < 0 || index >= len(units) {
		return micromarkutiltypes.Num(math.NaN())
	}
	return micromarkutiltypes.Num(float64(units[index]))
}

// disableNull is `self.parser.constructs.disable.null`, read as JavaScript reads it: of a disable that is not there
// (or is null), the TypeError; of one that is not a record, undefined.
func disableNull(self *TokenizeContext) any {
	return js.Get(self.Parser.Constructs.Get("disable"), "null")
}

// disabled is `self.parser.constructs.disable.null.includes(name)`: whether the construct named name is turned off.
// The combined extension's disable.null is an array (micromark-util-combine-extensions makes every value one), whose
// elements are compared with SameValueZero, as includes compares them. Changed by hand, a list that is not there
// throws the TypeError, a string includes the names it contains (String.prototype.includes), and another value has no
// includes.
func disabled(self *TokenizeContext, name string) bool {
	assertDisablePopulated(self)
	list := disableNull(self)
	if jsvalue.IsNullish(list) {
		panic(js.ReadError(list, "includes"))
	}
	if s, ok := list.(string); ok {
		return strings.Contains(s, name)
	}
	if !jsvalue.IsArray(list) {
		panic(js.NotAFunction("self.parser.constructs.disable.null.includes"))
	}
	for _, item := range jsvalue.Items(list) {
		if jsvalue.SameValueZero(item, name) {
			return true
		}
	}
	return false
}

// assertDisablePopulated is the development build's `assert(self.parser.constructs.disable.null, 'expected
// `disable.null` to be populated')`, for the constructs that assert it before they read it (defaults always populate
// it).
func assertDisablePopulated(self *TokenizeContext) {
	if devlop.Development {
		devlop.Ok(jsvalue.Truthy(disableNull(self)), "expected `disable.null` to be populated")
	}
}

// tabSizeUnlessCodeIndentedDisabled is the original's
// `self.parser.constructs.disable.null.includes('codeIndented') ? undefined : constants.tabSize`, as the optional max
// of micromark-factory-space's FactorySpace: none when indented code is turned off, the tab size otherwise.
func tabSizeUnlessCodeIndentedDisabled(self *TokenizeContext) []float64 {
	if disabled(self, "codeIndented") {
		return nil
	}
	return []float64{symbol.Constants.TabSize}
}

// sliceEvents is events.slice(start, end) for start and end that are not negative (Array.prototype.slice: a new array
// of the same events, empty when end is not after start).
func sliceEvents(events []*Event, start, end int) *[]*Event {
	out := []*Event{}
	if start < end {
		out = append(out, events[start:end]...)
	}
	return &out
}

// spliceEvents is events.splice(start, deleteCount, ...items) for an array of events (Array.prototype.splice, with
// start and deleteCount within the array, as the constructs give them).
func spliceEvents(events *[]*Event, start, deleteCount int, items ...*Event) {
	*events = slices.Replace(*events, start, start+deleteCount, items...)
}
