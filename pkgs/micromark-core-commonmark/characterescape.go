// Copyright (c) Titus Wormer <tituswormer@gmail.com>. MIT License (see LICENSE).
// Translated to Go by the npmgo contributors from micromark-core-commonmark 2.0.3 (dev/lib/character-escape.js, whose compiled
// form is lib/character-escape.js).

package micromarkcorecommonmark

import (
	micromarkutilcharacter "github.com/gav4you/npmgo/pkgs/micromark-util-character"
	symbol "github.com/gav4you/npmgo/pkgs/micromark-util-symbol"
)

// CharacterEscape is the character escape construct: a backslash before ASCII punctuation.
var CharacterEscape = &Construct{Name: "characterEscape", Tokenize: tokenizeCharacterEscape}

func tokenizeCharacterEscape(self *TokenizeContext, effects *Effects, ok, nok State) State {
	var start, inside State

	// Start of character escape.
	//
	//	> | a\*b
	//	     ^
	start = newState("start", func(code Code) State {
		assert(code == symbol.Codes.Backslash, "expected `\\`")
		effects.Enter(symbol.Types.CharacterEscape, nil)
		effects.Enter(symbol.Types.EscapeMarker, nil)
		effects.Consume(code)
		effects.Exit(symbol.Types.EscapeMarker)
		return inside
	})

	// After `\`, at punctuation.
	//
	//	> | a\*b
	//	      ^
	inside = newState("inside", func(code Code) State {
		// ASCII punctuation.
		if micromarkutilcharacter.AsciiPunctuation(code) {
			effects.Enter(symbol.Types.CharacterEscapeValue, nil)
			effects.Consume(code)
			effects.Exit(symbol.Types.CharacterEscapeValue)
			effects.Exit(symbol.Types.CharacterEscape)
			return ok
		}

		return nok.Fn(code)
	})

	return start
}
