// Copyright (c) Titus Wormer <tituswormer@gmail.com>. MIT License (see LICENSE).
// Translated to Go by the npmgo contributors from micromark 4.0.2 (dev/lib/initialize/document.js, whose compiled
// form is lib/initialize/document.js).

package micromark

import (
	"github.com/gav4you/npmgo/internal/js"
	"github.com/gav4you/npmgo/internal/jsvalue"
	micromarkfactoryspace "github.com/gav4you/npmgo/pkgs/micromark-factory-space"
	micromarkutilcharacter "github.com/gav4you/npmgo/pkgs/micromark-util-character"
	micromarkutilchunked "github.com/gav4you/npmgo/pkgs/micromark-util-chunked"
	symbol "github.com/gav4you/npmgo/pkgs/micromark-util-symbol"
	micromarkutiltypes "github.com/gav4you/npmgo/pkgs/micromark-util-types"
)

// stackItem is the original's StackItem: a construct and its state.
type stackItem struct {
	construct *Construct
	state     *ContainerState
}

// documentConstruct is the original's `document`: the initial construct of the document (containers, and the flow
// in them).
var documentConstruct = &InitialConstruct{Initialize: initializeDocument}

var containerConstruct = &Construct{Tokenize: tokenizeContainer}

// hasEnd is the truth of token.end: a token that is entered but not exited has no end (a real point is on line 1 or
// later).
func hasEnd(token *Token) bool { return token.End.Line != 0 }

func initializeDocument(self *TokenizeContext, effects *Effects) State {
	stack := []stackItem{}
	continued := 0
	var childFlow *TokenizeContext
	var childToken *Token
	var lineStartOffset int

	var start, documentContinue, checkNewContainers, thereIsANewContainer, thereIsNoNewContainer, documentContinued,
		containerContinue, flowStart, flowContinue State
	var writeToChild func(token *Token, endOfFile bool)
	var exitContainers func(size int)
	var closeFlow func()

	start = newState("start", func(code Code) State {
		// First we iterate through the open blocks, starting with the root document, and descending through last
		// children down to the last open block. Each block imposes a condition that the line must satisfy if the
		// block is to remain open. For example, a block quote requires a `>` character. A paragraph requires a
		// non-blank line. In this phase we may match all or just some of the open blocks. But we cannot close
		// unmatched blocks yet, because we may have a lazy continuation line.
		if continued < len(stack) {
			item := stack[continued]
			self.ContainerState = item.state
			assert(item.construct.Continuation != nil, "expected `continuation` to be defined on container construct")
			return effects.Attempt(item.construct.Continuation, documentContinue, checkNewContainers).Fn(code)
		}

		// Done.
		return checkNewContainers.Fn(code)
	})

	documentContinue = newState("documentContinue", func(code Code) State {
		assert(self.ContainerState != nil, "expected `containerState` to be defined after continuation")

		continued++

		// Note: this field is called `_closeFlow` but it also closes containers. Perhaps a good idea to rename it but
		// it’s already used in the wild by extensions.
		if self.ContainerState.CloseFlow {
			self.ContainerState.CloseFlow = false

			if childFlow != nil {
				closeFlow()
			}

			// Note: this algorithm for moving events around is similar to the algorithm when dealing with lazy lines in
			// `writeToChild`.
			indexBeforeExits := len(*self.Events)
			indexBeforeFlow := indexBeforeExits
			var point *Point

			// Find the flow chunk. (`while (indexBeforeFlow--)`, which leaves it at -1 when there is none.)
			for indexBeforeFlow--; indexBeforeFlow >= 0; indexBeforeFlow-- {
				if (*self.Events)[indexBeforeFlow].Kind == "exit" &&
					(*self.Events)[indexBeforeFlow].Token.Type == symbol.Types.ChunkFlow {
					end := (*self.Events)[indexBeforeFlow].Token.End
					point = &end
					break
				}
			}

			assert(point != nil, "could not find previous flow chunk")

			exitContainers(continued)

			// Fix positions.
			index := indexBeforeExits

			for index < len(*self.Events) {
				(*self.Events)[index].Token.End = pointCopy(point)
				index++
			}

			// Inject the exits earlier (they’re still also at the end).
			micromarkutilchunked.Splice(self.Events, indexBeforeFlow+1, 0, sliceEvents(*self.Events, indexBeforeExits))

			// Discard the duplicate exits.
			setEventsLength(self.Events, index)

			return checkNewContainers.Fn(code)
		}

		return start.Fn(code)
	})

	checkNewContainers = newState("checkNewContainers", func(code Code) State {
		// Next, after consuming the continuation markers for existing blocks, we look for new block starts (e.g. `>`
		// for a block quote). If we encounter a new block start, we close any blocks unmatched in step 1 before
		// creating the new block as a child of the last matched block.
		if continued == len(stack) {
			// No need to `check` whether there’s a container, of `exitContainers` would be moot. We can instead
			// immediately `attempt` to parse one.
			if childFlow == nil {
				return documentContinued.Fn(code)
			}

			// If we have concrete content, such as block HTML or fenced code, we can’t have containers “pierce” into
			// them, so we can immediately start.
			if childFlow.CurrentConstruct != nil && childFlow.CurrentConstruct.Concrete {
				return flowStart.Fn(code)
			}

			// If we do have flow, it could still be a blank line, but we’d be interrupting it w/ a new container if
			// there’s a current construct. To do: next major: remove `_gfmTableDynamicInterruptHack` (no longer
			// needed in micromark-extension-gfm-table@1.0.6).
			self.Interrupt = childFlow.CurrentConstruct != nil && !childFlow.GfmTableDynamicInterruptHack
		}

		// Check if there is a new container.
		self.ContainerState = &ContainerState{}
		return effects.Check(containerConstruct, thereIsANewContainer, thereIsNoNewContainer).Fn(code)
	})

	thereIsANewContainer = newState("thereIsANewContainer", func(code Code) State {
		if childFlow != nil {
			closeFlow()
		}
		exitContainers(continued)
		return documentContinued.Fn(code)
	})

	thereIsNoNewContainer = newState("thereIsNoNewContainer", func(code Code) State {
		self.Parser.Lazy[self.Now().Line] = continued != len(stack)
		lineStartOffset = self.Now().Offset
		return flowStart.Fn(code)
	})

	documentContinued = newState("documentContinued", func(code Code) State {
		// Try new containers.
		self.ContainerState = &ContainerState{}
		return effects.Attempt(containerConstruct, containerContinue, flowStart).Fn(code)
	})

	containerContinue = newState("containerContinue", func(code Code) State {
		assert(self.CurrentConstruct != nil, "expected `currentConstruct` to be defined on tokenizer")
		assert(self.ContainerState != nil, "expected `containerState` to be defined on tokenizer")
		continued++
		stack = append(stack, stackItem{construct: self.CurrentConstruct, state: self.ContainerState})
		// Try another.
		return documentContinued.Fn(code)
	})

	flowStart = newState("flowStart", func(code Code) State {
		if code == symbol.Codes.Eof {
			if childFlow != nil {
				closeFlow()
			}
			exitContainers(0)
			effects.Consume(code)
			return nil
		}

		if childFlow == nil {
			now := self.Now()
			childFlow = self.Parser.Flow(&now)
		}
		effects.Enter(symbol.Types.ChunkFlow, &Token{
			Tokenizer:   childFlow,
			ContentType: symbol.Constants.ContentTypeFlow,
			Previous:    childToken,
		})

		return flowContinue.Fn(code)
	})

	flowContinue = newState("flowContinue", func(code Code) State {
		if code == symbol.Codes.Eof {
			writeToChild(effects.Exit(symbol.Types.ChunkFlow), true)
			exitContainers(0)
			effects.Consume(code)
			return nil
		}

		if micromarkutilcharacter.MarkdownLineEnding(code) {
			effects.Consume(code)
			writeToChild(effects.Exit(symbol.Types.ChunkFlow), false)
			// Get ready for the next line.
			continued = 0
			self.Interrupt = false
			return start
		}

		effects.Consume(code)
		return flowContinue
	})

	writeToChild = func(token *Token, endOfFile bool) {
		assert(childFlow != nil, "expected `childFlow` to be defined when continuing")
		stream := self.SliceStream(token)
		if endOfFile {
			// `stream.push(null)`: null itself, where closeFlow writes codes.eof.
			stream = append(stream, micromarkutiltypes.CodeChunk(micromarkutiltypes.Null))
		}
		token.Previous = childToken
		if childToken != nil {
			childToken.Next = token
		}
		childToken = token
		childFlow.DefineSkip(token.Start)
		childFlow.Write(stream)

		// Alright, so we just added a lazy line:
		//
		//	> a
		//	b.
		//
		//	Or:
		//
		//	> ~~~c
		//	d
		//
		//	Or:
		//
		//	> | e |
		//	f
		//
		// The construct in the second example (fenced code) does not accept lazy lines, so it marked itself as done
		// at the end of its first line, and then the content construct parses `d`. Most constructs in markdown match
		// on the first line: if the first line forms a construct, a non-lazy line can’t “unmake” it.
		//
		// The construct in the third example is potentially a GFM table, and those are *weird*. It *could* be a
		// table, from the first line, if the following line matches a condition. In this case, that second line is
		// lazy, which “unmakes” the first line and turns the whole into one content block.
		//
		// We’ve now parsed the non-lazy and the lazy line, and can figure out whether the lazy line started a new
		// flow block. If it did, we exit the current containers between the two flow blocks.
		if self.Parser.Lazy[token.Start.Line] {
			index := len(*childFlow.Events)

			for index--; index >= 0; index-- {
				eventToken := (*childFlow.Events)[index].Token
				if
				// The token starts before the line ending…
				eventToken.Start.Offset < lineStartOffset &&
					// …and either is not ended yet…
					(!hasEnd(eventToken) ||
						// …or ends after it.
						eventToken.End.Offset > lineStartOffset) {
					// Exit: there’s still something open, which means it’s a lazy line part of something.
					return
				}
			}

			// Note: this algorithm for moving events around is similar to the algorithm when closing flow in
			// `documentContinue`.
			indexBeforeExits := len(*self.Events)
			indexBeforeFlow := indexBeforeExits
			seen := false
			var point *Point

			// Find the previous chunk (the one before the lazy line).
			for indexBeforeFlow--; indexBeforeFlow >= 0; indexBeforeFlow-- {
				if (*self.Events)[indexBeforeFlow].Kind == "exit" &&
					(*self.Events)[indexBeforeFlow].Token.Type == symbol.Types.ChunkFlow {
					if seen {
						end := (*self.Events)[indexBeforeFlow].Token.End
						point = &end
						break
					}

					seen = true
				}
			}

			assert(point != nil, "could not find previous flow chunk")

			exitContainers(continued)

			// Fix positions.
			index = indexBeforeExits

			for index < len(*self.Events) {
				(*self.Events)[index].Token.End = pointCopy(point)
				index++
			}

			// Inject the exits earlier (they’re still also at the end).
			micromarkutilchunked.Splice(self.Events, indexBeforeFlow+1, 0, sliceEvents(*self.Events, indexBeforeExits))

			// Discard the duplicate exits.
			setEventsLength(self.Events, index)
		}
	}

	exitContainers = func(size int) {
		index := len(stack)

		// Exit open containers. (`while (index-- > size)`.)
		for index > size {
			index--
			entry := stack[index]
			self.ContainerState = entry.state
			assert(entry.construct.Exit != nil, "expected `exit` to be defined on container construct")
			if entry.construct.Exit == nil {
				panic(js.ReadError(jsvalue.Undefined{}, "call"))
			}
			entry.construct.Exit(self, effects)
		}

		// stack.length = size, which is never past the end: continued counts containers on the stack.
		clear(stack[size:])
		stack = stack[:size]
	}

	closeFlow = func() {
		assert(self.ContainerState != nil, "expected `containerState` to be defined when closing flow")
		assert(childFlow != nil, "expected `childFlow` to be defined when closing it")
		childFlow.Write([]Chunk{micromarkutiltypes.CodeChunk(symbol.Codes.Eof)})
		childToken = nil
		childFlow = nil
		self.ContainerState.CloseFlow = false
	}

	return start
}

// pointCopy is `{...point}`: a copy of the point, or, of undefined (which the original's development build asserts
// against), an object with no fields.
func pointCopy(point *Point) Point {
	if point == nil {
		return Point{}
	}
	return *point
}

func tokenizeContainer(self *TokenizeContext, effects *Effects, ok, nok State) State {
	// Always populated by defaults.
	assertDisablePopulated(self)
	return micromarkfactoryspace.FactorySpace(
		effects,
		effects.Attempt(self.Parser.Constructs.Get("document"), ok, nok),
		symbol.Types.LinePrefix,
		tabSizeUnlessCodeIndentedDisabled(self)...,
	)
}

// tabSizeUnlessCodeIndentedDisabled is
// `this.parser.constructs.disable.null.includes('codeIndented') ? undefined : constants.tabSize`, as the optional max
// of micromark-factory-space's FactorySpace.
func tabSizeUnlessCodeIndentedDisabled(self *TokenizeContext) []float64 {
	if disableIncludes(self, "codeIndented", "this") {
		return nil
	}
	return []float64{symbol.Constants.TabSize}
}
