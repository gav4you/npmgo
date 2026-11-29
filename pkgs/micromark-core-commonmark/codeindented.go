// Copyright (c) Titus Wormer <tituswormer@gmail.com>. MIT License (see LICENSE).
// Translated to Go by the npmgo contributors from micromark-core-commonmark 2.0.3 (dev/lib/code-indented.js, whose
// compiled form is lib/code-indented.js).

package micromarkcorecommonmark

import (
	"github.com/gav4you/npmgo/internal/jsvalue"
	"github.com/gav4you/npmgo/pkgs/devlop"
	micromarkfactoryspace "github.com/gav4you/npmgo/pkgs/micromark-factory-space"
	micromarkutilcharacter "github.com/gav4you/npmgo/pkgs/micromark-util-character"
	symbol "github.com/gav4you/npmgo/pkgs/micromark-util-symbol"
)

// CodeIndented is the code (indented) construct: lines indented by four spaces or a tab.
var CodeIndented = &Construct{Name: "codeIndented", Tokenize: tokenizeCodeIndented}

// furtherStartConstruct is the original's `furtherStart` construct (its state of the same name is in
// tokenizeFurtherStart).
var furtherStartConstruct = &Construct{Partial: true, Tokenize: tokenizeFurtherStart}

// linePrefixAtLeastTabSize is the original's
// `tail && tail[1].type === types.linePrefix && tail[2].sliceSerialize(tail[1], true).length >= constants.tabSize`,
// with tail the last event of self (nil when there is none).
func linePrefixAtLeastTabSize(self *TokenizeContext) bool {
	events := *self.Events
	if len(events) == 0 {
		return false
	}
	tail := events[len(events)-1]
	return tail.Token.Type == symbol.Types.LinePrefix &&
		float64(jsvalue.Len16(tail.Context.SliceSerialize(tail.Token, true))) >= symbol.Constants.TabSize
}

func tokenizeCodeIndented(self *TokenizeContext, effects *Effects, ok, nok State) State {
	var start, afterPrefix, atBreak, inside, after State

	// Start of code (indented).
	//
	// > **Parsing note**: it is not needed to check if this first line is a filled line (that it has a non-whitespace
	// > character), because blank lines are parsed already, so we never run into that.
	//
	//	> |     aaa
	//	    ^
	start = newState("start", func(code Code) State {
		// To do: manually check if interrupting like `markdown-rs`.
		if devlop.Development {
			devlop.Ok(micromarkutilcharacter.MarkdownSpace(code))
		}
		effects.Enter(symbol.Types.CodeIndented, nil)
		// To do: use an improved `space_or_tab` function like `markdown-rs`, so that we can drop the next state.
		return micromarkfactoryspace.FactorySpace(effects, afterPrefix, symbol.Types.LinePrefix,
			symbol.Constants.TabSize+1).Fn(code)
	})

	// At start, after 1 or 4 spaces.
	//
	//	> |     aaa
	//	        ^
	afterPrefix = newState("afterPrefix", func(code Code) State {
		if linePrefixAtLeastTabSize(self) {
			return atBreak.Fn(code)
		}
		return nok.Fn(code)
	})

	// At a break.
	//
	//	> |     aaa
	//	        ^  ^
	atBreak = newState("atBreak", func(code Code) State {
		if code == symbol.Codes.Eof {
			return after.Fn(code)
		}

		if micromarkutilcharacter.MarkdownLineEnding(code) {
			return effects.Attempt(furtherStartConstruct, atBreak, after).Fn(code)
		}

		effects.Enter(symbol.Types.CodeFlowValue, nil)
		return inside.Fn(code)
	})

	// In code content.
	//
	//	> |     aaa
	//	        ^^^^
	inside = newState("inside", func(code Code) State {
		if code == symbol.Codes.Eof || micromarkutilcharacter.MarkdownLineEnding(code) {
			effects.Exit(symbol.Types.CodeFlowValue)
			return atBreak.Fn(code)
		}

		effects.Consume(code)
		return inside
	})

	after = newState("after", func(code Code) State {
		effects.Exit(symbol.Types.CodeIndented)
		// To do: allow interrupting like `markdown-rs`. Feel free to interrupt.
		// tokenizer.interrupt = false
		return ok.Fn(code)
	})

	return start
}

func tokenizeFurtherStart(self *TokenizeContext, effects *Effects, ok, nok State) State {
	var furtherStart, afterPrefix State

	// At eol, trying to parse another indent.
	//
	//	> |     aaa
	//	           ^
	//	  |     bbb
	furtherStart = newState("furtherStart", func(code Code) State {
		// To do: improve `lazy` / `pierce` handling.
		// If this is a lazy line, it can’t be code.
		if self.Parser.Lazy[self.Now().Line] {
			return nok.Fn(code)
		}

		if micromarkutilcharacter.MarkdownLineEnding(code) {
			effects.Enter(symbol.Types.LineEnding, nil)
			effects.Consume(code)
			effects.Exit(symbol.Types.LineEnding)
			return furtherStart
		}

		// To do: the code here in `micromark-js` is a bit different from `markdown-rs` because there it can attempt
		// spaces. We can’t yet.
		//
		// To do: use an improved `space_or_tab` function like `markdown-rs`, so that we can drop the next state.
		return micromarkfactoryspace.FactorySpace(effects, afterPrefix, symbol.Types.LinePrefix,
			symbol.Constants.TabSize+1).Fn(code)
	})

	// At start, after 1 or 4 spaces.
	//
	//	> |     aaa
	//	        ^
	afterPrefix = newState("afterPrefix", func(code Code) State {
		if linePrefixAtLeastTabSize(self) {
			return ok.Fn(code)
		}
		if micromarkutilcharacter.MarkdownLineEnding(code) {
			return furtherStart.Fn(code)
		}
		return nok.Fn(code)
	})

	return furtherStart
}
