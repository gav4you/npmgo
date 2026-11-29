// Copyright (c) Titus Wormer <tituswormer@gmail.com>. MIT License (see LICENSE).
// Translated to Go by the npmgo contributors from micromark-factory-title 2.0.1 (dev/index.js, whose compiled form
// is index.js).

// Package micromarkfactorytitle is a Go translation of the npm package micromark-factory-title@2.0.1
// (https://github.com/micromark/micromark/tree/main/packages/micromark-factory-title): the state machine micromark
// uses to parse titles ("a", 'a', (a)). The original copyright notice and MIT license are preserved in LICENSE.
//
// The package's "development" export condition (dev/index.js) reads micromark-util-symbol's tables when it runs, and
// so does the port; the default one (index.js) has them inlined (see micromark-util-character).
package micromarkfactorytitle

import (
	micromarkfactoryspace "github.com/gav4you/npmgo/pkgs/micromark-factory-space"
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

// FactoryTitle parses titles.
//
// Examples:
//
//	"a"
//	'b'
//	(c)
//	"a
//	b"
//	'a
//	    b'
//	(a\)b)
//
// ok and nok are the states switched to when successful and not; typ, markerType and stringType are the token types
// of the whole title (`"a"`, `'b'`, `(c)`), of a marker (`"`, `'`, `(` and `)`) and of the string (`a`, `b`, `c`).
// The states are named as the original's functions: start, begin, atBreak, inside and escape.
func FactoryTitle(effects *micromarkutiltypes.Effects, ok, nok State, typ, markerType, stringType string) State {
	var marker Code

	var start, begin, atBreak, inside, escape State

	// Start of title.
	//
	//	> | "a"
	//	    ^
	start = micromarkutiltypes.NewState("start", func(code Code) State {
		if code == symbol.Codes.QuotationMark ||
			code == symbol.Codes.Apostrophe ||
			code == symbol.Codes.LeftParenthesis {
			effects.Enter(typ, nil)
			effects.Enter(markerType, nil)
			effects.Consume(code)
			effects.Exit(markerType)
			marker = code
			if code == symbol.Codes.LeftParenthesis {
				marker = symbol.Codes.RightParenthesis
			}
			return begin
		}

		return nok.Fn(code)
	})

	// After opening marker.
	//
	// This is also used at the closing marker.
	//
	//	> | "a"
	//	     ^
	begin = micromarkutiltypes.NewState("begin", func(code Code) State {
		if code == marker {
			effects.Enter(markerType, nil)
			effects.Consume(code)
			effects.Exit(markerType)
			effects.Exit(typ)
			return ok
		}

		effects.Enter(stringType, nil)
		return atBreak.Fn(code)
	})

	// At something, before something else.
	//
	//	> | "a"
	//	     ^
	atBreak = micromarkutiltypes.NewState("atBreak", func(code Code) State {
		if code == marker {
			effects.Exit(stringType)
			return begin.Fn(marker)
		}

		if code == symbol.Codes.Eof {
			return nok.Fn(code)
		}

		// Note: blank lines can’t exist in content.
		if micromarkutilcharacter.MarkdownLineEnding(code) {
			// To do: use `space_or_tab_eol_with_options`, connect.
			effects.Enter(symbol.Types.LineEnding, nil)
			effects.Consume(code)
			effects.Exit(symbol.Types.LineEnding)
			return micromarkfactoryspace.FactorySpace(effects, atBreak, symbol.Types.LinePrefix)
		}

		effects.Enter(symbol.Types.ChunkString, &micromarkutiltypes.Token{ContentType: symbol.Constants.ContentTypeString})
		return inside.Fn(code)
	})

	inside = micromarkutiltypes.NewState("inside", func(code Code) State {
		if code == marker || code == symbol.Codes.Eof || micromarkutilcharacter.MarkdownLineEnding(code) {
			effects.Exit(symbol.Types.ChunkString)
			return atBreak.Fn(code)
		}

		effects.Consume(code)
		if code == symbol.Codes.Backslash {
			return escape
		}
		return inside
	})

	// After `\`, at a special character.
	//
	//	> | "a\*b"
	//	     ^
	escape = micromarkutiltypes.NewState("escape", func(code Code) State {
		if code == marker || code == symbol.Codes.Backslash {
			effects.Consume(code)
			return inside
		}

		return inside.Fn(code)
	})

	return start
}
