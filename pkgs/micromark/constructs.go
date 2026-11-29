// Copyright (c) Titus Wormer <tituswormer@gmail.com>. MIT License (see LICENSE).
// Translated to Go by the npmgo contributors from micromark 4.0.2 (dev/lib/constructs.js, whose compiled form is
// lib/constructs.js).

package micromark

import (
	"github.com/gav4you/npmgo/internal/jsnum"
	mmcc "github.com/gav4you/npmgo/pkgs/micromark-core-commonmark"
	symbol "github.com/gav4you/npmgo/pkgs/micromark-util-symbol"
	micromarkutiltypes "github.com/gav4you/npmgo/pkgs/micromark-util-types"
)

// record makes a record of constructs keyed by code from alternating codes and values (a construct, or an array of
// them). Its keys are in JavaScript's order, as the original's object literal has them.
func record(kv ...any) *Object {
	out := micromarkutiltypes.NewObject()
	for i := 0; i < len(kv); i += 2 {
		out.Set(jsnum.String(kv[i].(Code).Value()), kv[i+1])
	}
	return out
}

// constructsDocument is the original's `document` hook: containers.
var constructsDocument = record(
	symbol.Codes.Asterisk, mmcc.List,
	symbol.Codes.PlusSign, mmcc.List,
	symbol.Codes.Dash, mmcc.List,
	symbol.Codes.Digit0, mmcc.List,
	symbol.Codes.Digit1, mmcc.List,
	symbol.Codes.Digit2, mmcc.List,
	symbol.Codes.Digit3, mmcc.List,
	symbol.Codes.Digit4, mmcc.List,
	symbol.Codes.Digit5, mmcc.List,
	symbol.Codes.Digit6, mmcc.List,
	symbol.Codes.Digit7, mmcc.List,
	symbol.Codes.Digit8, mmcc.List,
	symbol.Codes.Digit9, mmcc.List,
	symbol.Codes.GreaterThan, mmcc.BlockQuote,
)

// constructsContentInitial is the original's `contentInitial` hook.
var constructsContentInitial = record(
	symbol.Codes.LeftSquareBracket, mmcc.Definition,
)

// constructsFlowInitial is the original's `flowInitial` hook.
var constructsFlowInitial = record(
	symbol.Codes.HorizontalTab, mmcc.CodeIndented,
	symbol.Codes.VirtualSpace, mmcc.CodeIndented,
	symbol.Codes.Space, mmcc.CodeIndented,
)

// constructsFlow is the original's `flow` hook.
var constructsFlow = record(
	symbol.Codes.NumberSign, mmcc.HeadingAtx,
	symbol.Codes.Asterisk, mmcc.ThematicBreak,
	symbol.Codes.Dash, micromarkutiltypes.NewArray(mmcc.SetextUnderline, mmcc.ThematicBreak),
	symbol.Codes.LessThan, mmcc.HtmlFlow,
	symbol.Codes.EqualsTo, mmcc.SetextUnderline,
	symbol.Codes.Underscore, mmcc.ThematicBreak,
	symbol.Codes.GraveAccent, mmcc.CodeFenced,
	symbol.Codes.Tilde, mmcc.CodeFenced,
)

// constructsString is the original's `string` hook.
var constructsString = record(
	symbol.Codes.Ampersand, mmcc.CharacterReference,
	symbol.Codes.Backslash, mmcc.CharacterEscape,
)

// constructsText is the original's `text` hook.
var constructsText = record(
	symbol.Codes.CarriageReturn, mmcc.LineEnding,
	symbol.Codes.LineFeed, mmcc.LineEnding,
	symbol.Codes.CarriageReturnLineFeed, mmcc.LineEnding,
	symbol.Codes.ExclamationMark, mmcc.LabelStartImage,
	symbol.Codes.Ampersand, mmcc.CharacterReference,
	symbol.Codes.Asterisk, mmcc.Attention,
	symbol.Codes.LessThan, micromarkutiltypes.NewArray(mmcc.Autolink, mmcc.HtmlText),
	symbol.Codes.LeftSquareBracket, mmcc.LabelStartLink,
	symbol.Codes.Backslash, micromarkutiltypes.NewArray(mmcc.HardBreakEscape, mmcc.CharacterEscape),
	symbol.Codes.RightSquareBracket, mmcc.LabelEnd,
	symbol.Codes.Underscore, mmcc.Attention,
	symbol.Codes.GraveAccent, mmcc.CodeText,
)

// constructsInsideSpan is the original's `insideSpan` hook.
var constructsInsideSpan = micromarkutiltypes.NewObject("null", micromarkutiltypes.NewArray(mmcc.Attention, resolver))

// constructsAttentionMarkers is the original's `attentionMarkers` hook (its codes are Codes).
var constructsAttentionMarkers = micromarkutiltypes.NewObject(
	"null", micromarkutiltypes.NewArray(symbol.Codes.Asterisk, symbol.Codes.Underscore),
)

// constructsDisable is the original's `disable` hook.
var constructsDisable = micromarkutiltypes.NewObject("null", micromarkutiltypes.NewArray())

// defaultConstructs is the original's constructs.js as parse imports it (`import * as defaultConstructs`): a module
// namespace object, whose keys are its exports in sorted order.
var defaultConstructs = micromarkutiltypes.NewObject(
	"attentionMarkers", constructsAttentionMarkers,
	"contentInitial", constructsContentInitial,
	"disable", constructsDisable,
	"document", constructsDocument,
	"flow", constructsFlow,
	"flowInitial", constructsFlowInitial,
	"insideSpan", constructsInsideSpan,
	"string", constructsString,
	"text", constructsText,
)
