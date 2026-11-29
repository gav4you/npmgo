// Copyright (c) Titus Wormer <tituswormer@gmail.com>. MIT License (see LICENSE).
// Translated to Go by the npmgo contributors from micromark-factory-label 2.0.1 (dev/index.js, whose compiled form
// is index.js).

// Package micromarkfactorylabel is a Go translation of the npm package micromark-factory-label@2.0.1
// (https://github.com/micromark/micromark/tree/main/packages/micromark-factory-label): the state machine micromark
// uses to parse labels ([a]). The original copyright notice and MIT license are preserved in LICENSE.
//
// The package's "development" export condition (dev/index.js) reads micromark-util-symbol's tables when it runs, and
// so does the port; the default one (index.js) has them inlined (see micromark-util-character). The development
// build also asserts what it is given (devlop's ok), which the port does only when built with the npmgo_development
// tag (devlop.Development).
package micromarkfactorylabel

import (
	"github.com/gav4you/npmgo/pkgs/devlop"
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

// FactoryLabel parses labels.
//
// > 👉 **Note**: labels in markdown are capped at 999 characters in the string.
//
// Examples:
//
//	[a]
//	[a
//	b]
//	[a\]b]
//
// self is the original's `this`; ok and nok are the states switched to when successful and not; typ, markerType and
// stringType are the token types of the whole label (`[a]`), of a marker (`[` and `]`) and of the string (`a`). The
// states are named as the original's functions: start, atBreak, labelInside and labelEscape.
func FactoryLabel(self *micromarkutiltypes.TokenizeContext, effects *micromarkutiltypes.Effects, ok, nok State,
	typ, markerType, stringType string) State {
	size := 0
	var seen bool

	var start, atBreak, labelInside, labelEscape State

	// Start of label.
	//
	//	> | [a]
	//	    ^
	start = micromarkutiltypes.NewState("start", func(code Code) State {
		if devlop.Development {
			devlop.Ok(code == symbol.Codes.LeftSquareBracket, "expected `[`")
		}
		effects.Enter(typ, nil)
		effects.Enter(markerType, nil)
		effects.Consume(code)
		effects.Exit(markerType)
		effects.Enter(stringType, nil)
		return atBreak
	})

	// In label, at something, before something else.
	//
	//	> | [a]
	//	     ^
	atBreak = micromarkutiltypes.NewState("atBreak", func(code Code) State {
		if float64(size) > symbol.Constants.LinkReferenceSizeMax ||
			code == symbol.Codes.Eof ||
			code == symbol.Codes.LeftSquareBracket ||
			(code == symbol.Codes.RightSquareBracket && !seen) ||
			// To do: remove in the future once we’ve switched from `micromark-extension-footnote` to
			// `micromark-extension-gfm-footnote`, which doesn’t need this.
			// Hidden footnotes hook.
			(code == symbol.Codes.Caret && size == 0 && self.Parser.Constructs.Has("_hiddenFootnoteSupport")) {
			return nok.Fn(code)
		}

		if code == symbol.Codes.RightSquareBracket {
			effects.Exit(stringType)
			effects.Enter(markerType, nil)
			effects.Consume(code)
			effects.Exit(markerType)
			effects.Exit(typ)
			return ok
		}

		// To do: indent? Link chunks and EOLs together?
		if micromarkutilcharacter.MarkdownLineEnding(code) {
			effects.Enter(symbol.Types.LineEnding, nil)
			effects.Consume(code)
			effects.Exit(symbol.Types.LineEnding)
			return atBreak
		}

		effects.Enter(symbol.Types.ChunkString, &micromarkutiltypes.Token{ContentType: symbol.Constants.ContentTypeString})
		return labelInside.Fn(code)
	})

	// In label, in text.
	//
	//	> | [a]
	//	     ^
	labelInside = micromarkutiltypes.NewState("labelInside", func(code Code) State {
		if code == symbol.Codes.Eof ||
			code == symbol.Codes.LeftSquareBracket ||
			code == symbol.Codes.RightSquareBracket ||
			micromarkutilcharacter.MarkdownLineEnding(code) ||
			postIncrementAbove(&size, symbol.Constants.LinkReferenceSizeMax) {
			effects.Exit(symbol.Types.ChunkString)
			return atBreak.Fn(code)
		}

		effects.Consume(code)
		if !seen {
			seen = !micromarkutilcharacter.MarkdownSpace(code)
		}
		if code == symbol.Codes.Backslash {
			return labelEscape
		}
		return labelInside
	})

	// After `\`, at a special character.
	//
	//	> | [a\*a]
	//	       ^
	labelEscape = micromarkutiltypes.NewState("labelEscape", func(code Code) State {
		if code == symbol.Codes.LeftSquareBracket ||
			code == symbol.Codes.Backslash ||
			code == symbol.Codes.RightSquareBracket {
			effects.Consume(code)
			size++
			return labelInside
		}

		return labelInside.Fn(code)
	})

	return start
}

// postIncrementAbove is JavaScript's `size++ > max`: it compares the value before the increment.
func postIncrementAbove(size *int, max float64) bool {
	before := *size
	*size++
	return float64(before) > max
}
