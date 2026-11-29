// Copyright (c) Titus Wormer <tituswormer@gmail.com>. MIT License (see LICENSE).
// Translated to Go by the npmgo contributors from micromark-factory-destination 2.0.1 (dev/index.js, whose compiled
// form is index.js).

// Package micromarkfactorydestination is a Go translation of the npm package micromark-factory-destination@2.0.1
// (https://github.com/micromark/micromark/tree/main/packages/micromark-factory-destination): the state machine
// micromark uses to parse destinations (<a>, b). The original copyright notice and MIT license are preserved in
// LICENSE.
//
// The package's "development" export condition (dev/index.js) reads micromark-util-symbol's tables when it runs, and
// so does the port; the default one (index.js) has them inlined (see micromark-util-character).
package micromarkfactorydestination

import (
	"math"

	micromarkutilcharacter "github.com/gav4you/npmgo/pkgs/micromark-util-character"
	symbol "github.com/gav4you/npmgo/pkgs/micromark-util-symbol"
	micromarkutiltypes "github.com/gav4you/npmgo/pkgs/micromark-util-types"
)

type (
	// Code is micromark-util-types' Code.
	Code = micromarkutiltypes.Code
	// State is micromark-util-types' State.
	State = micromarkutiltypes.State
)

// FactoryDestination parses destinations.
//
// Examples:
//
//	<a>
//	<a\>b>
//	<a b>
//	<a)>
//	a
//	a\)b
//	a(b)c
//	a(b)
//
// ok and nok are the states switched to when successful and not; typ, literalType, literalMarkerType, rawType and
// stringType are the token types of the whole destination (`<a>`, `b`), of an enclosed one (`<a>`), of its markers
// (`<` and `>`), of a raw one (`b`) and of the string (`a`, `b`); max is the depth of nested parens in a raw
// destination (optional; as in the original, 0 and NaN mean no limit). The states are named as the original's
// functions: start, enclosedBefore, enclosed, enclosedEscape, raw and rawEscape.
func FactoryDestination(effects *micromarkutiltypes.Effects, ok, nok State,
	typ, literalType, literalMarkerType, rawType, stringType string, max ...float64) State {
	limit := math.Inf(1)
	if len(max) > 0 && max[0] != 0 && !math.IsNaN(max[0]) {
		limit = max[0]
	}
	balance := 0.0

	var start, enclosedBefore, enclosed, enclosedEscape, raw, rawEscape State

	// Start of destination.
	//
	//	> | <aa>
	//	    ^
	//	> | aa
	//	    ^
	start = micromarkutiltypes.NewState("start", func(code Code) State {
		if code == symbol.Codes.LessThan {
			effects.Enter(typ, nil)
			effects.Enter(literalType, nil)
			effects.Enter(literalMarkerType, nil)
			effects.Consume(code)
			effects.Exit(literalMarkerType)
			return enclosedBefore
		}

		// ASCII control, space, closing paren.
		if code == symbol.Codes.Eof ||
			code == symbol.Codes.Space ||
			code == symbol.Codes.RightParenthesis ||
			micromarkutilcharacter.AsciiControl(code) {
			return nok.Fn(code)
		}

		effects.Enter(typ, nil)
		effects.Enter(rawType, nil)
		effects.Enter(stringType, nil)
		effects.Enter(symbol.Types.ChunkString, &micromarkutiltypes.Token{ContentType: symbol.Constants.ContentTypeString})
		return raw.Fn(code)
	})

	// After `<`, at an enclosed destination.
	//
	//	> | <aa>
	//	     ^
	enclosedBefore = micromarkutiltypes.NewState("enclosedBefore", func(code Code) State {
		if code == symbol.Codes.GreaterThan {
			effects.Enter(literalMarkerType, nil)
			effects.Consume(code)
			effects.Exit(literalMarkerType)
			effects.Exit(literalType)
			effects.Exit(typ)
			return ok
		}

		effects.Enter(stringType, nil)
		effects.Enter(symbol.Types.ChunkString, &micromarkutiltypes.Token{ContentType: symbol.Constants.ContentTypeString})
		return enclosed.Fn(code)
	})

	// In enclosed destination.
	//
	//	> | <aa>
	//	     ^
	enclosed = micromarkutiltypes.NewState("enclosed", func(code Code) State {
		if code == symbol.Codes.GreaterThan {
			effects.Exit(symbol.Types.ChunkString)
			effects.Exit(stringType)
			return enclosedBefore.Fn(code)
		}

		if code == symbol.Codes.Eof ||
			code == symbol.Codes.LessThan ||
			micromarkutilcharacter.MarkdownLineEnding(code) {
			return nok.Fn(code)
		}

		effects.Consume(code)
		if code == symbol.Codes.Backslash {
			return enclosedEscape
		}
		return enclosed
	})

	// After `\`, at a special character.
	//
	//	> | <a\*a>
	//	       ^
	enclosedEscape = micromarkutiltypes.NewState("enclosedEscape", func(code Code) State {
		if code == symbol.Codes.LessThan ||
			code == symbol.Codes.GreaterThan ||
			code == symbol.Codes.Backslash {
			effects.Consume(code)
			return enclosed
		}

		return enclosed.Fn(code)
	})

	// In raw destination.
	//
	//	> | aa
	//	    ^
	raw = micromarkutiltypes.NewState("raw", func(code Code) State {
		if balance == 0 &&
			(code == symbol.Codes.Eof ||
				code == symbol.Codes.RightParenthesis ||
				micromarkutilcharacter.MarkdownLineEndingOrSpace(code)) {
			effects.Exit(symbol.Types.ChunkString)
			effects.Exit(stringType)
			effects.Exit(rawType)
			effects.Exit(typ)
			return ok.Fn(code)
		}

		if balance < limit && code == symbol.Codes.LeftParenthesis {
			effects.Consume(code)
			balance++
			return raw
		}

		if code == symbol.Codes.RightParenthesis {
			effects.Consume(code)
			balance--
			return raw
		}

		// ASCII control (but *not* `\0`) and space and `(`.
		// Note: in `markdown-rs`, `\0` exists in codes, in `micromark-js` it doesn’t.
		if code == symbol.Codes.Eof ||
			code == symbol.Codes.Space ||
			code == symbol.Codes.LeftParenthesis ||
			micromarkutilcharacter.AsciiControl(code) {
			return nok.Fn(code)
		}

		effects.Consume(code)
		if code == symbol.Codes.Backslash {
			return rawEscape
		}
		return raw
	})

	// After `\`, at special character.
	//
	//	> | a\*a
	//	      ^
	rawEscape = micromarkutiltypes.NewState("rawEscape", func(code Code) State {
		if code == symbol.Codes.LeftParenthesis ||
			code == symbol.Codes.RightParenthesis ||
			code == symbol.Codes.Backslash {
			effects.Consume(code)
			return raw
		}

		return raw.Fn(code)
	})

	return start
}
