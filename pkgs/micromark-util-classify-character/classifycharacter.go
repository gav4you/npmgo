// Copyright (c) Titus Wormer <tituswormer@gmail.com>. MIT License (see LICENSE).
// Translated to Go by the npmgo contributors from micromark-util-classify-character 2.0.1 (dev/index.js, whose
// compiled form is index.js).

// Package micromarkutilclassifycharacter is a Go translation of the npm package
// micromark-util-classify-character@2.0.1
// (https://github.com/micromark/micromark/tree/main/packages/micromark-util-classify-character): it classifies a
// character code as whitespace, punctuation or neither, for attention (emphasis, strong). The original copyright
// notice and MIT license are preserved in LICENSE.
//
// The package's "development" export condition (dev/index.js) and its default one (index.js) answer the same, and
// the parity test records both. They differ only for a program that assigns to micromark-util-symbol's codes or
// constants: like dev/index.js, ClassifyCharacter reads symbol.Codes and symbol.Constants when it runs, so such an
// assignment changes it, as it changes the development build; the default build has the numbers inlined and does not
// change (the parity test records that for both builds too).
package micromarkutilclassifycharacter

import (
	micromarkutilcharacter "github.com/gav4you/npmgo/pkgs/micromark-util-character"
	symbol "github.com/gav4you/npmgo/pkgs/micromark-util-symbol"
	micromarkutiltypes "github.com/gav4you/npmgo/pkgs/micromark-util-types"
)

// Code is micromark-util-types' Code.
type Code = micromarkutiltypes.Code

// ClassifyCharacter classifies whether a code represents whitespace, punctuation, or something else.
//
// Used for attention (emphasis, strong), whose sequences can open or close based on the class of surrounding
// characters.
//
// > 👉 **Note**: eof (`null`) is seen as whitespace.
//
// The original returns constants.characterGroupWhitespace (1), constants.characterGroupPunctuation (2) or undefined.
// The port returns the constant, read from symbol.Constants when it runs, with ok true, or ok false where the
// original returns undefined (as ms.Parse gives number | undefined). Whitespace is null, a markdown line ending or
// space (micromark-util-character's MarkdownLineEndingOrSpace: every negative number and 32) and a code unit that
// UnicodeWhitespace matches; punctuation is what UnicodePunctuation matches (Unicode's punctuation and symbols).
func ClassifyCharacter(code Code) (group float64, ok bool) {
	if code == symbol.Codes.Eof ||
		micromarkutilcharacter.MarkdownLineEndingOrSpace(code) ||
		micromarkutilcharacter.UnicodeWhitespace(code) {
		return symbol.Constants.CharacterGroupWhitespace, true
	}

	if micromarkutilcharacter.UnicodePunctuation(code) {
		return symbol.Constants.CharacterGroupPunctuation, true
	}

	return 0, false
}
