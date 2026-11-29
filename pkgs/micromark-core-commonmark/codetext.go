// Copyright (c) Titus Wormer <tituswormer@gmail.com>. MIT License (see LICENSE).
// Translated to Go by the npmgo contributors from micromark-core-commonmark 2.0.3 (dev/lib/code-text.js, whose
// compiled form is lib/code-text.js).

package micromarkcorecommonmark

import (
	"github.com/gav4you/npmgo/pkgs/devlop"
	micromarkutilcharacter "github.com/gav4you/npmgo/pkgs/micromark-util-character"
	symbol "github.com/gav4you/npmgo/pkgs/micromark-util-symbol"
)

// CodeText is the code (text) construct (`a`).
var CodeText = &Construct{
	Name:     "codeText",
	Previous: previousCodeText,
	Resolve:  resolveCodeText,
	Tokenize: tokenizeCodeText,
}

// resolveCodeText turns the padding (a space or line ending at each end, when there is data) into padding tokens, and
// merges the rest into data.
func resolveCodeText(events *[]*Event, context *TokenizeContext) *[]*Event {
	tailExitIndex := len(*events) - 4
	headEnterIndex := 3
	var index int
	enter := -1 // undefined

	// If we start and end with an EOL or a space.
	if ((*events)[headEnterIndex].Token.Type == symbol.Types.LineEnding || (*events)[headEnterIndex].Token.Type == "space") &&
		((*events)[tailExitIndex].Token.Type == symbol.Types.LineEnding || (*events)[tailExitIndex].Token.Type == "space") {
		index = headEnterIndex

		// And we have data.
		for index++; index < tailExitIndex; index++ {
			if (*events)[index].Token.Type == symbol.Types.CodeTextData {
				// Then we have padding.
				(*events)[headEnterIndex].Token.Type = symbol.Types.CodeTextPadding
				(*events)[tailExitIndex].Token.Type = symbol.Types.CodeTextPadding
				headEnterIndex += 2
				tailExitIndex -= 2
				break
			}
		}
	}

	// Merge adjacent spaces and data.
	index = headEnterIndex - 1
	tailExitIndex++

	for index++; index <= tailExitIndex; index++ {
		if enter == -1 {
			if index != tailExitIndex && (*events)[index].Token.Type != symbol.Types.LineEnding {
				enter = index
			}
		} else if index == tailExitIndex || (*events)[index].Token.Type == symbol.Types.LineEnding {
			(*events)[enter].Token.Type = symbol.Types.CodeTextData

			if index != enter+2 {
				(*events)[enter].Token.End = (*events)[index-1].Token.End
				spliceEvents(events, enter+2, index-enter-2)
				tailExitIndex -= index - enter - 2
				index = enter + 2
			}

			enter = -1
		}
	}

	return events
}

// previousCodeText is the original's `previous`: code text can start unless the previous character is a grave
// accent that is not escaped.
func previousCodeText(self *TokenizeContext, code Code) bool {
	if code != symbol.Codes.GraveAccent {
		return true
	}
	events := *self.Events
	if len(events) == 0 {
		panic(&TypeError{Message: "Cannot read properties of undefined (reading '1')"})
	}
	return events[len(events)-1].Token.Type == symbol.Types.CharacterEscape
}

func tokenizeCodeText(self *TokenizeContext, effects *Effects, ok, nok State) State {
	sizeOpen := 0
	var size int
	var token *Token

	var start, sequenceOpen, between, data, sequenceClose State

	// Start of code (text).
	//
	//	> | `a`
	//	    ^
	//	> | \`a`
	//	     ^
	start = newState("start", func(code Code) State {
		assert(code == symbol.Codes.GraveAccent, "expected `` ` ``")
		if devlop.Development {
			// Evaluated only in the development build, as the original's default build has the call removed (it can
			// throw).
			devlop.Ok(previousCodeText(self, self.Previous), "expected correct previous")
		}
		effects.Enter(symbol.Types.CodeText, nil)
		effects.Enter(symbol.Types.CodeTextSequence, nil)
		return sequenceOpen.Fn(code)
	})

	// In opening sequence.
	//
	//	> | `a`
	//	    ^
	sequenceOpen = newState("sequenceOpen", func(code Code) State {
		if code == symbol.Codes.GraveAccent {
			effects.Consume(code)
			sizeOpen++
			return sequenceOpen
		}

		effects.Exit(symbol.Types.CodeTextSequence)
		return between.Fn(code)
	})

	// Between something and something else.
	//
	//	> | `a`
	//	     ^^
	between = newState("between", func(code Code) State {
		// EOF.
		if code == symbol.Codes.Eof {
			return nok.Fn(code)
		}

		// To do: next major: don’t do spaces in resolve, but when compiling, like `markdown-rs`.
		// Tabs don’t work, and virtual spaces don’t make sense.
		if code == symbol.Codes.Space {
			effects.Enter("space", nil)
			effects.Consume(code)
			effects.Exit("space")
			return between
		}

		// Closing fence? Could also be data.
		if code == symbol.Codes.GraveAccent {
			token = effects.Enter(symbol.Types.CodeTextSequence, nil)
			size = 0
			return sequenceClose.Fn(code)
		}

		if micromarkutilcharacter.MarkdownLineEnding(code) {
			effects.Enter(symbol.Types.LineEnding, nil)
			effects.Consume(code)
			effects.Exit(symbol.Types.LineEnding)
			return between
		}

		// Data.
		effects.Enter(symbol.Types.CodeTextData, nil)
		return data.Fn(code)
	})

	// In data.
	//
	//	> | `a`
	//	     ^
	data = newState("data", func(code Code) State {
		if code == symbol.Codes.Eof ||
			code == symbol.Codes.Space ||
			code == symbol.Codes.GraveAccent ||
			micromarkutilcharacter.MarkdownLineEnding(code) {
			effects.Exit(symbol.Types.CodeTextData)
			return between.Fn(code)
		}

		effects.Consume(code)
		return data
	})

	// In closing sequence.
	//
	//	> | `a`
	//	      ^
	sequenceClose = newState("sequenceClose", func(code Code) State {
		// More.
		if code == symbol.Codes.GraveAccent {
			effects.Consume(code)
			size++
			return sequenceClose
		}

		// Done!
		if size == sizeOpen {
			effects.Exit(symbol.Types.CodeTextSequence)
			effects.Exit(symbol.Types.CodeText)
			return ok.Fn(code)
		}

		// More or less accents: mark as data.
		token.Type = symbol.Types.CodeTextData
		return data.Fn(code)
	})

	return start
}
