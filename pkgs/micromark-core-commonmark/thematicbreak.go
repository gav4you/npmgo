// Copyright (c) Titus Wormer <tituswormer@gmail.com>. MIT License (see LICENSE).
// Translated to Go by the npmgo contributors from micromark-core-commonmark 2.0.3 (dev/lib/thematic-break.js, whose
// compiled form is lib/thematic-break.js).

package micromarkcorecommonmark

import (
	micromarkfactoryspace "github.com/gav4you/npmgo/pkgs/micromark-factory-space"
	micromarkutilcharacter "github.com/gav4you/npmgo/pkgs/micromark-util-character"
	symbol "github.com/gav4you/npmgo/pkgs/micromark-util-symbol"
)

// ThematicBreak is the thematic break construct (***, ---, ___).
var ThematicBreak = &Construct{Name: "thematicBreak", Tokenize: tokenizeThematicBreak}

func tokenizeThematicBreak(self *TokenizeContext, effects *Effects, ok, nok State) State {
	size := 0
	var marker Code

	var start, before, atBreak, sequence State

	// Start of thematic break.
	//
	//	> | ***
	//	    ^
	start = newState("start", func(code Code) State {
		effects.Enter(symbol.Types.ThematicBreak, nil)
		// To do: parse indent like `markdown-rs`.
		return before.Fn(code)
	})

	// After optional whitespace, at marker.
	//
	//	> | ***
	//	    ^
	before = newState("before", func(code Code) State {
		assert(code == symbol.Codes.Asterisk || code == symbol.Codes.Dash || code == symbol.Codes.Underscore,
			"expected `*`, `-`, or `_`")
		marker = code
		return atBreak.Fn(code)
	})

	// After something, before something else.
	//
	//	> | ***
	//	    ^
	atBreak = newState("atBreak", func(code Code) State {
		if code == marker {
			effects.Enter(symbol.Types.ThematicBreakSequence, nil)
			return sequence.Fn(code)
		}

		if float64(size) >= symbol.Constants.ThematicBreakMarkerCountMin &&
			(code == symbol.Codes.Eof || micromarkutilcharacter.MarkdownLineEnding(code)) {
			effects.Exit(symbol.Types.ThematicBreak)
			return ok.Fn(code)
		}

		return nok.Fn(code)
	})

	// In sequence.
	//
	//	> | ***
	//	    ^
	sequence = newState("sequence", func(code Code) State {
		if code == marker {
			effects.Consume(code)
			size++
			return sequence
		}

		effects.Exit(symbol.Types.ThematicBreakSequence)
		if micromarkutilcharacter.MarkdownSpace(code) {
			return micromarkfactoryspace.FactorySpace(effects, atBreak, symbol.Types.Whitespace).Fn(code)
		}
		return atBreak.Fn(code)
	})

	return start
}
