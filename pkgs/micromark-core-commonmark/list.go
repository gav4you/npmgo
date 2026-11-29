// Copyright (c) Titus Wormer <tituswormer@gmail.com>. MIT License (see LICENSE).
// Translated to Go by the npmgo contributors from micromark-core-commonmark 2.0.3 (dev/lib/list.js, whose compiled
// form is lib/list.js).

package micromarkcorecommonmark

import (
	"math"

	"github.com/gav4you/npmgo/internal/jsvalue"
	"github.com/gav4you/npmgo/pkgs/devlop"
	micromarkfactoryspace "github.com/gav4you/npmgo/pkgs/micromark-factory-space"
	micromarkutilcharacter "github.com/gav4you/npmgo/pkgs/micromark-util-character"
	symbol "github.com/gav4you/npmgo/pkgs/micromark-util-symbol"
	micromarkutiltypes "github.com/gav4you/npmgo/pkgs/micromark-util-types"
)

// List is the list construct (- a, 1. b). Its Continuation is set in init: the continuation attempts List itself,
// which Go's initialization of package variables cannot have in List's own initializer.
var List = &Construct{Exit: tokenizeListEnd, Name: "list", Tokenize: tokenizeListStart}

func init() {
	List.Continuation = &Construct{Tokenize: tokenizeListContinuation}
}

var listItemPrefixWhitespaceConstruct = &Construct{Partial: true, Tokenize: tokenizeListItemPrefixWhitespace}

var indentConstruct = &Construct{Partial: true, Tokenize: tokenizeIndent}

// truthyCode is ToBoolean of a Code: null, 0 and NaN are false (the container's marker starts undefined, and the zero
// Code is the number 0, which is as falsy).
func truthyCode(c Code) bool {
	return !c.IsNull() && c.Value() != 0 && !math.IsNaN(c.Value())
}

// tailSerializedLength is `tail[2].sliceSerialize(tail[1], true).length` for the last event of self when its token has
// the type typ (with ok false when there is no such event, as `tail && tail[1].type === typ` is false).
func tailSerializedLength(self *TokenizeContext, typ string) (length int, ok bool) {
	events := *self.Events
	if len(events) == 0 {
		return 0, false
	}
	tail := events[len(events)-1]
	if tail.Token.Type != typ {
		return 0, false
	}
	return jsvalue.Len16(tail.Context.SliceSerialize(tail.Token, true)), true
}

// tokenizeListStart starts a list.
func tokenizeListStart(self *TokenizeContext, effects *Effects, ok, nok State) State {
	initialSize, _ := tailSerializedLength(self, symbol.Types.LinePrefix)
	size := 0

	var start, inside, atMarker, onBlank, otherPrefix, endOfPrefix State

	start = newState("start", func(code Code) State {
		assert(self.ContainerState != nil, "expected state")
		kind := self.ContainerState.Type
		if kind == "" {
			if code == symbol.Codes.Asterisk || code == symbol.Codes.PlusSign || code == symbol.Codes.Dash {
				kind = symbol.Types.ListUnordered
			} else {
				kind = symbol.Types.ListOrdered
			}
		}

		var accept bool
		if kind == symbol.Types.ListUnordered {
			accept = !truthyCode(self.ContainerState.Marker) || code == self.ContainerState.Marker
		} else {
			accept = micromarkutilcharacter.AsciiDigit(code)
		}

		if accept {
			if self.ContainerState.Type == "" {
				self.ContainerState.Type = kind
				effects.Enter(kind, &micromarkutiltypes.Token{Container: true})
			}

			if kind == symbol.Types.ListUnordered {
				effects.Enter(symbol.Types.ListItemPrefix, nil)
				if code == symbol.Codes.Asterisk || code == symbol.Codes.Dash {
					return effects.Check(ThematicBreak, nok, atMarker).Fn(code)
				}
				return atMarker.Fn(code)
			}

			if !self.Interrupt || code == symbol.Codes.Digit1 {
				effects.Enter(symbol.Types.ListItemPrefix, nil)
				effects.Enter(symbol.Types.ListItemValue, nil)
				return inside.Fn(code)
			}
		}

		return nok.Fn(code)
	})

	inside = newState("inside", func(code Code) State {
		assert(self.ContainerState != nil, "expected state")
		if micromarkutilcharacter.AsciiDigit(code) {
			size++
			if float64(size) < symbol.Constants.ListItemValueSizeMax {
				effects.Consume(code)
				return inside
			}
		}

		var atMarkerCode bool
		if truthyCode(self.ContainerState.Marker) {
			atMarkerCode = code == self.ContainerState.Marker
		} else {
			atMarkerCode = code == symbol.Codes.RightParenthesis || code == symbol.Codes.Dot
		}

		if (!self.Interrupt || size < 2) && atMarkerCode {
			effects.Exit(symbol.Types.ListItemValue)
			return atMarker.Fn(code)
		}

		return nok.Fn(code)
	})

	atMarker = newState("atMarker", func(code Code) State {
		assert(self.ContainerState != nil, "expected state")
		assert(code != symbol.Codes.Eof, "eof (`null`) is not a marker")
		effects.Enter(symbol.Types.ListItemMarker, nil)
		effects.Consume(code)
		effects.Exit(symbol.Types.ListItemMarker)
		if !truthyCode(self.ContainerState.Marker) {
			self.ContainerState.Marker = code
		}
		blank := onBlank
		if self.Interrupt {
			blank = nok
		}
		return effects.Check(BlankLine,
			// Can’t be empty when interrupting.
			blank,
			effects.Attempt(listItemPrefixWhitespaceConstruct, endOfPrefix, otherPrefix),
		)
	})

	onBlank = newState("onBlank", func(code Code) State {
		assert(self.ContainerState != nil, "expected state")
		self.ContainerState.InitialBlankLine = true
		initialSize++
		return endOfPrefix.Fn(code)
	})

	otherPrefix = newState("otherPrefix", func(code Code) State {
		if micromarkutilcharacter.MarkdownSpace(code) {
			effects.Enter(symbol.Types.ListItemPrefixWhitespace, nil)
			effects.Consume(code)
			effects.Exit(symbol.Types.ListItemPrefixWhitespace)
			return endOfPrefix
		}

		return nok.Fn(code)
	})

	endOfPrefix = newState("endOfPrefix", func(code Code) State {
		assert(self.ContainerState != nil, "expected state")
		self.ContainerState.Size = initialSize +
			jsvalue.Len16(self.SliceSerialize(effects.Exit(symbol.Types.ListItemPrefix), true))
		return ok.Fn(code)
	})

	return start
}

// tokenizeListContinuation is the start of list item continuation.
func tokenizeListContinuation(self *TokenizeContext, effects *Effects, ok, nok State) State {
	assert(self.ContainerState != nil, "expected state")
	self.ContainerState.CloseFlow = false

	var onBlank, notBlank, notInCurrentItem State

	onBlank = newState("onBlank", func(code Code) State {
		assert(self.ContainerState != nil, "expected state")
		// (The original also asserts that size is a number, which Size, an int, always is.)
		self.ContainerState.FurtherBlankLines = self.ContainerState.FurtherBlankLines || self.ContainerState.InitialBlankLine

		// We have a blank line. Still, try to consume at most the items size.
		return micromarkfactoryspace.FactorySpace(effects, ok, symbol.Types.ListItemIndent,
			float64(self.ContainerState.Size+1)).Fn(code)
	})

	notBlank = newState("notBlank", func(code Code) State {
		assert(self.ContainerState != nil, "expected state")
		if self.ContainerState.FurtherBlankLines || !micromarkutilcharacter.MarkdownSpace(code) {
			self.ContainerState.FurtherBlankLines = false
			self.ContainerState.InitialBlankLine = false
			return notInCurrentItem.Fn(code)
		}

		self.ContainerState.FurtherBlankLines = false
		self.ContainerState.InitialBlankLine = false
		return effects.Attempt(indentConstruct, ok, notInCurrentItem).Fn(code)
	})

	notInCurrentItem = newState("notInCurrentItem", func(code Code) State {
		assert(self.ContainerState != nil, "expected state")
		// While we do continue, we signal that the flow should be closed.
		self.ContainerState.CloseFlow = true
		// As we’re closing flow, we’re no longer interrupting.
		self.Interrupt = false
		// Always populated by defaults.
		return micromarkfactoryspace.FactorySpace(effects, effects.Attempt(List, ok, nok), symbol.Types.LinePrefix,
			tabSizeUnlessCodeIndentedDisabled(self)...).Fn(code)
	})

	return effects.Check(BlankLine, onBlank, notBlank)
}

func tokenizeIndent(self *TokenizeContext, effects *Effects, ok, nok State) State {
	assert(self.ContainerState != nil, "expected state")
	// (The original also asserts that size is a number, which Size, an int, always is.)

	var afterPrefix State

	afterPrefix = newState("afterPrefix", func(code Code) State {
		assert(self.ContainerState != nil, "expected state")
		if length, found := tailSerializedLength(self, symbol.Types.ListItemIndent); found && length == self.ContainerState.Size {
			return ok.Fn(code)
		}
		return nok.Fn(code)
	})

	return micromarkfactoryspace.FactorySpace(effects, afterPrefix, symbol.Types.ListItemIndent,
		float64(self.ContainerState.Size+1))
}

// tokenizeListEnd exits a list (the original's `tokenizeListEnd`, the construct's exit).
func tokenizeListEnd(self *TokenizeContext, effects *Effects) {
	assert(self.ContainerState != nil, "expected state")
	if devlop.Development {
		devlop.Ok(self.ContainerState.Type != "", "expected type")
	}
	effects.Exit(self.ContainerState.Type)
}

func tokenizeListItemPrefixWhitespace(self *TokenizeContext, effects *Effects, ok, nok State) State {
	var afterPrefix State

	afterPrefix = newState("afterPrefix", func(code Code) State {
		events := *self.Events
		if !micromarkutilcharacter.MarkdownSpace(code) &&
			len(events) > 0 &&
			events[len(events)-1].Token.Type == symbol.Types.ListItemPrefixWhitespace {
			return ok.Fn(code)
		}
		return nok.Fn(code)
	})

	max := []float64{symbol.Constants.TabSize + 1}
	if disabled(self, "codeIndented") {
		max = nil
	}
	return micromarkfactoryspace.FactorySpace(effects, afterPrefix, symbol.Types.ListItemPrefixWhitespace, max...)
}
