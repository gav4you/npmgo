// Copyright (c) Titus Wormer <tituswormer@gmail.com>. MIT License (see LICENSE).
// Translated to Go by the npmgo contributors from micromark-core-commonmark 2.0.3 (dev/lib/character-reference.js,
// whose compiled form is lib/character-reference.js).

package micromarkcorecommonmark

import (
	decodenamed "github.com/gav4you/npmgo/pkgs/decode-named-character-reference"
	micromarkutilcharacter "github.com/gav4you/npmgo/pkgs/micromark-util-character"
	symbol "github.com/gav4you/npmgo/pkgs/micromark-util-symbol"
)

// CharacterReference is the character reference construct (&amp;, &#123;, &#x7b;).
var CharacterReference = &Construct{Name: "characterReference", Tokenize: tokenizeCharacterReference}

// referenceTest is which check the original's `test` is (it compares the function with asciiAlphanumeric).
type referenceTest int

const (
	testNone referenceTest = iota
	testAsciiAlphanumeric
	testAsciiHexDigit
	testAsciiDigit
)

func (t referenceTest) check(code Code) bool {
	switch t {
	case testAsciiAlphanumeric:
		return micromarkutilcharacter.AsciiAlphanumeric(code)
	case testAsciiHexDigit:
		return micromarkutilcharacter.AsciiHexDigit(code)
	case testAsciiDigit:
		return micromarkutilcharacter.AsciiDigit(code)
	}
	panic(&TypeError{Message: "test is not a function"})
}

func tokenizeCharacterReference(self *TokenizeContext, effects *Effects, ok, nok State) State {
	size := 0
	var max float64
	test := testNone

	var start, open, numeric, value State

	// Start of character reference.
	//
	//	> | a&amp;b
	//	     ^
	//	> | a&#123;b
	//	     ^
	//	> | a&#x9;b
	//	     ^
	start = newState("start", func(code Code) State {
		assert(code == symbol.Codes.Ampersand, "expected `&`")
		effects.Enter(symbol.Types.CharacterReference, nil)
		effects.Enter(symbol.Types.CharacterReferenceMarker, nil)
		effects.Consume(code)
		effects.Exit(symbol.Types.CharacterReferenceMarker)
		return open
	})

	// After `&`, at `#` for numeric references or alphanumeric for named references.
	//
	//	> | a&amp;b
	//	      ^
	//	> | a&#123;b
	//	      ^
	//	> | a&#x9;b
	//	      ^
	open = newState("open", func(code Code) State {
		if code == symbol.Codes.NumberSign {
			effects.Enter(symbol.Types.CharacterReferenceMarkerNumeric, nil)
			effects.Consume(code)
			effects.Exit(symbol.Types.CharacterReferenceMarkerNumeric)
			return numeric
		}

		effects.Enter(symbol.Types.CharacterReferenceValue, nil)
		max = symbol.Constants.CharacterReferenceNamedSizeMax
		test = testAsciiAlphanumeric
		return value.Fn(code)
	})

	// After `#`, at `x` for hexadecimals or digit for decimals.
	//
	//	> | a&#123;b
	//	       ^
	//	> | a&#x9;b
	//	       ^
	numeric = newState("numeric", func(code Code) State {
		if code == symbol.Codes.UppercaseX || code == symbol.Codes.LowercaseX {
			effects.Enter(symbol.Types.CharacterReferenceMarkerHexadecimal, nil)
			effects.Consume(code)
			effects.Exit(symbol.Types.CharacterReferenceMarkerHexadecimal)
			effects.Enter(symbol.Types.CharacterReferenceValue, nil)
			max = symbol.Constants.CharacterReferenceHexadecimalSizeMax
			test = testAsciiHexDigit
			return value
		}

		effects.Enter(symbol.Types.CharacterReferenceValue, nil)
		max = symbol.Constants.CharacterReferenceDecimalSizeMax
		test = testAsciiDigit
		return value.Fn(code)
	})

	// After markers (`&#x`, `&#`, or `&`), in value, before `;`.
	//
	// The character reference kind defines what and how many characters are allowed.
	//
	//	> | a&amp;b
	//	      ^^^
	//	> | a&#123;b
	//	       ^^^
	//	> | a&#x9;b
	//	        ^
	value = newState("value", func(code Code) State {
		if code == symbol.Codes.Semicolon && size != 0 {
			token := effects.Exit(symbol.Types.CharacterReferenceValue)

			if test == testAsciiAlphanumeric {
				if characters, ok := decodenamed.DecodeNamedCharacterReference(self.SliceSerialize(token, false)); !ok || characters == "" {
					return nok.Fn(code)
				}
			}

			// To do: `markdown-rs` uses a different name:
			// `CharacterReferenceMarkerSemi`.
			effects.Enter(symbol.Types.CharacterReferenceMarker, nil)
			effects.Consume(code)
			effects.Exit(symbol.Types.CharacterReferenceMarker)
			effects.Exit(symbol.Types.CharacterReference)
			return ok
		}

		if test.check(code) {
			before := size
			size++
			if float64(before) < max {
				effects.Consume(code)
				return value
			}
		}

		return nok.Fn(code)
	})

	return start
}
