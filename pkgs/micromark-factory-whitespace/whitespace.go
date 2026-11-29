// Copyright (c) Titus Wormer <tituswormer@gmail.com>. MIT License (see LICENSE).
// Translated to Go by the npmgo contributors from micromark-factory-whitespace 2.0.1 (dev/index.js, whose compiled
// form is index.js).

// Package micromarkfactorywhitespace is a Go translation of the npm package micromark-factory-whitespace@2.0.1
// (https://github.com/micromark/micromark/tree/main/packages/micromark-factory-whitespace): the state machine
// micromark uses to parse spaces, tabs and line endings. The original copyright notice and MIT license are preserved
// in LICENSE.
//
// The package's "development" export condition (dev/index.js) reads micromark-util-symbol's types when it runs, and
// so does the port; the default one (index.js) has them inlined (see micromark-util-character).
package micromarkfactorywhitespace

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

// FactoryWhitespace parses spaces, tabs, and optional line endings.
//
// Examples, where `␉` represents a tab (plus how much it expands), `␠` a single space and `␊` a line feed:
//
//	␊
//	␠␠␊␉␠
//	␉␠␊
//
// ok is the state switched to when successful. The state is named as the original's function: start.
func FactoryWhitespace(effects *micromarkutiltypes.Effects, ok State) State {
	var seen bool

	var start State

	start = micromarkutiltypes.NewState("start", func(code Code) State {
		if micromarkutilcharacter.MarkdownLineEnding(code) {
			effects.Enter(symbol.Types.LineEnding, nil)
			effects.Consume(code)
			effects.Exit(symbol.Types.LineEnding)
			seen = true
			return start
		}

		if micromarkutilcharacter.MarkdownSpace(code) {
			typ := symbol.Types.LineSuffix
			if seen {
				typ = symbol.Types.LinePrefix
			}
			return micromarkfactoryspace.FactorySpace(effects, start, typ).Fn(code)
		}

		return ok.Fn(code)
	})

	return start
}
