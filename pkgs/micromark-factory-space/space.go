// Copyright (c) Titus Wormer <tituswormer@gmail.com>. MIT License (see LICENSE).
// Translated to Go by the npmgo contributors from micromark-factory-space 2.0.1 (dev/index.js, whose compiled form
// is index.js).

// Package micromarkfactoryspace is a Go translation of the npm package micromark-factory-space@2.0.1
// (https://github.com/micromark/micromark/tree/main/packages/micromark-factory-space): the state machine micromark
// uses to parse spaces and tabs. The original copyright notice and MIT license are preserved in LICENSE.
//
// The package's "development" export condition (dev/index.js) and its default one (index.js) are the same code.
package micromarkfactoryspace

import (
	"math"

	micromarkutilcharacter "github.com/gav4you/npmgo/pkgs/micromark-util-character"
	micromarkutiltypes "github.com/gav4you/npmgo/pkgs/micromark-util-types"
)

type (
	// Code is micromark-util-types' Code.
	Code = micromarkutiltypes.Code
	// State is micromark-util-types' State.
	State = micromarkutiltypes.State
)

// FactorySpace parses spaces and tabs.
//
// There is no `nok` parameter:
//
//   - spaces in markdown are often optional, in which case this factory can be used and `ok` will be switched to
//     whether spaces were found or not
//   - one line ending or space can be detected with `markdownSpace(code)` right before using `factorySpace`
//
// Examples, where `␉` represents a tab (plus how much it expands) and `␠` represents a single space:
//
//	␉
//	␠␠␠␠
//	␉␠
//
// ok is the state switched to when successful, typ the token type (`' \t'`), and max the maximum (exclusive; the
// original's `max` is optional, and, as there, 0 and NaN mean none). The states are named as the original's
// functions: start and prefix.
func FactorySpace(effects *micromarkutiltypes.Effects, ok State, typ string, max ...float64) State {
	limit := math.Inf(1)
	if len(max) > 0 && max[0] != 0 && !math.IsNaN(max[0]) {
		limit = max[0] - 1
	}
	size := 0.0

	var start, prefix State

	start = micromarkutiltypes.NewState("start", func(code Code) State {
		if micromarkutilcharacter.MarkdownSpace(code) {
			effects.Enter(typ, nil)
			return prefix.Fn(code)
		}

		return ok.Fn(code)
	})

	prefix = micromarkutiltypes.NewState("prefix", func(code Code) State {
		if micromarkutilcharacter.MarkdownSpace(code) && postIncrementBelow(&size, limit) {
			effects.Consume(code)
			return prefix
		}

		effects.Exit(typ)
		return ok.Fn(code)
	})

	return start
}

// postIncrementBelow is JavaScript's `size++ < limit`: it compares the value before the increment.
func postIncrementBelow(size *float64, limit float64) bool {
	before := *size
	*size++
	return before < limit
}
