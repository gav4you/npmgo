// Copyright (c) Titus Wormer <tituswormer@gmail.com>. MIT License (see LICENSE).
// Translated to Go by the npmgo contributors from micromark-core-commonmark 2.0.3 (dev/lib/code-fenced.js, whose
// compiled form is lib/code-fenced.js).

package micromarkcorecommonmark

import (
	micromarkfactoryspace "github.com/gav4you/npmgo/pkgs/micromark-factory-space"
	micromarkutilcharacter "github.com/gav4you/npmgo/pkgs/micromark-util-character"
	symbol "github.com/gav4you/npmgo/pkgs/micromark-util-symbol"
	micromarkutiltypes "github.com/gav4you/npmgo/pkgs/micromark-util-types"
)

// nonLazyContinuation checks that the line after a line ending is not lazy.
var nonLazyContinuation = &Construct{Partial: true, Tokenize: tokenizeNonLazyContinuation}

// CodeFenced is the code (fenced) construct (```js, then the code, then ```).
var CodeFenced = &Construct{Concrete: true, Name: "codeFenced", Tokenize: tokenizeCodeFenced}

func tokenizeCodeFenced(self *TokenizeContext, effects *Effects, ok, nok State) State {
	initialPrefix := 0
	sizeOpen := 0
	var marker Code

	// tokenizeCloseStart is the original's inner tokenizer of the closing fence (its parameters shadow the outer ones,
	// as the original's do, while the context it reads is the outer self).
	tokenizeCloseStart := func(_ *TokenizeContext, effects *Effects, ok, nok State) State {
		size := 0

		var startBefore, start, beforeSequenceClose, sequenceClose, sequenceCloseAfter State

		startBefore = newState("startBefore", func(code Code) State {
			assert(micromarkutilcharacter.MarkdownLineEnding(code), "expected eol")
			effects.Enter(symbol.Types.LineEnding, nil)
			effects.Consume(code)
			effects.Exit(symbol.Types.LineEnding)
			return start
		})

		// Before closing fence, at optional whitespace.
		//
		//	  | ~~~js
		//	  | alert(1)
		//	> | ~~~
		//	    ^
		start = newState("start", func(code Code) State {
			// Always populated by defaults.
			assertDisablePopulated(self)

			// To do: `enter` here or in next state?
			effects.Enter(symbol.Types.CodeFencedFence, nil)
			if micromarkutilcharacter.MarkdownSpace(code) {
				return micromarkfactoryspace.FactorySpace(effects, beforeSequenceClose, symbol.Types.LinePrefix,
					tabSizeUnlessCodeIndentedDisabled(self)...).Fn(code)
			}
			return beforeSequenceClose.Fn(code)
		})

		// In closing fence, after optional whitespace, at sequence.
		//
		//	  | ~~~js
		//	  | alert(1)
		//	> | ~~~
		//	    ^
		beforeSequenceClose = newState("beforeSequenceClose", func(code Code) State {
			if code == marker {
				effects.Enter(symbol.Types.CodeFencedFenceSequence, nil)
				return sequenceClose.Fn(code)
			}

			return nok.Fn(code)
		})

		// In closing fence sequence.
		//
		//	  | ~~~js
		//	  | alert(1)
		//	> | ~~~
		//	    ^
		sequenceClose = newState("sequenceClose", func(code Code) State {
			if code == marker {
				size++
				effects.Consume(code)
				return sequenceClose
			}

			if size >= sizeOpen {
				effects.Exit(symbol.Types.CodeFencedFenceSequence)
				if micromarkutilcharacter.MarkdownSpace(code) {
					return micromarkfactoryspace.FactorySpace(effects, sequenceCloseAfter, symbol.Types.Whitespace).Fn(code)
				}
				return sequenceCloseAfter.Fn(code)
			}

			return nok.Fn(code)
		})

		// After closing fence sequence, after optional whitespace.
		//
		//	  | ~~~js
		//	  | alert(1)
		//	> | ~~~
		//	       ^
		sequenceCloseAfter = newState("sequenceCloseAfter", func(code Code) State {
			if code == symbol.Codes.Eof || micromarkutilcharacter.MarkdownLineEnding(code) {
				effects.Exit(symbol.Types.CodeFencedFence)
				return ok.Fn(code)
			}

			return nok.Fn(code)
		})

		return startBefore
	}

	closeStart := &Construct{Partial: true, Tokenize: tokenizeCloseStart}

	var start, beforeSequenceOpen, sequenceOpen, infoBefore, info, metaBefore, meta, atNonLazyBreak, contentBefore,
		contentStart, beforeContentChunk, contentChunk, after State

	// Start of code.
	//
	//	> | ~~~js
	//	    ^
	//	  | alert(1)
	//	  | ~~~
	start = newState("start", func(code Code) State {
		// To do: parse whitespace like `markdown-rs`.
		return beforeSequenceOpen.Fn(code)
	})

	// In opening fence, after prefix, at sequence.
	//
	//	> | ~~~js
	//	    ^
	//	  | alert(1)
	//	  | ~~~
	beforeSequenceOpen = newState("beforeSequenceOpen", func(code Code) State {
		assert(code == symbol.Codes.GraveAccent || code == symbol.Codes.Tilde, "expected `` ` `` or `~`")

		initialPrefix, _ = tailSerializedLength(self, symbol.Types.LinePrefix)

		marker = code
		effects.Enter(symbol.Types.CodeFenced, nil)
		effects.Enter(symbol.Types.CodeFencedFence, nil)
		effects.Enter(symbol.Types.CodeFencedFenceSequence, nil)
		return sequenceOpen.Fn(code)
	})

	// In opening fence sequence.
	//
	//	> | ~~~js
	//	     ^
	//	  | alert(1)
	//	  | ~~~
	sequenceOpen = newState("sequenceOpen", func(code Code) State {
		if code == marker {
			sizeOpen++
			effects.Consume(code)
			return sequenceOpen
		}

		if float64(sizeOpen) < symbol.Constants.CodeFencedSequenceSizeMin {
			return nok.Fn(code)
		}

		effects.Exit(symbol.Types.CodeFencedFenceSequence)
		if micromarkutilcharacter.MarkdownSpace(code) {
			return micromarkfactoryspace.FactorySpace(effects, infoBefore, symbol.Types.Whitespace).Fn(code)
		}
		return infoBefore.Fn(code)
	})

	// In opening fence, after the sequence (and optional whitespace), before info.
	//
	//	> | ~~~js
	//	       ^
	//	  | alert(1)
	//	  | ~~~
	infoBefore = newState("infoBefore", func(code Code) State {
		if code == symbol.Codes.Eof || micromarkutilcharacter.MarkdownLineEnding(code) {
			effects.Exit(symbol.Types.CodeFencedFence)
			if self.Interrupt {
				return ok.Fn(code)
			}
			return effects.Check(nonLazyContinuation, atNonLazyBreak, after).Fn(code)
		}

		effects.Enter(symbol.Types.CodeFencedFenceInfo, nil)
		effects.Enter(symbol.Types.ChunkString, &micromarkutiltypes.Token{ContentType: symbol.Constants.ContentTypeString})
		return info.Fn(code)
	})

	// In info.
	//
	//	> | ~~~js
	//	       ^
	//	  | alert(1)
	//	  | ~~~
	info = newState("info", func(code Code) State {
		if code == symbol.Codes.Eof || micromarkutilcharacter.MarkdownLineEnding(code) {
			effects.Exit(symbol.Types.ChunkString)
			effects.Exit(symbol.Types.CodeFencedFenceInfo)
			return infoBefore.Fn(code)
		}

		if micromarkutilcharacter.MarkdownSpace(code) {
			effects.Exit(symbol.Types.ChunkString)
			effects.Exit(symbol.Types.CodeFencedFenceInfo)
			return micromarkfactoryspace.FactorySpace(effects, metaBefore, symbol.Types.Whitespace).Fn(code)
		}

		if code == symbol.Codes.GraveAccent && code == marker {
			return nok.Fn(code)
		}

		effects.Consume(code)
		return info
	})

	// In opening fence, after info and whitespace, before meta.
	//
	//	> | ~~~js eval
	//	          ^
	//	  | alert(1)
	//	  | ~~~
	metaBefore = newState("metaBefore", func(code Code) State {
		if code == symbol.Codes.Eof || micromarkutilcharacter.MarkdownLineEnding(code) {
			return infoBefore.Fn(code)
		}

		effects.Enter(symbol.Types.CodeFencedFenceMeta, nil)
		effects.Enter(symbol.Types.ChunkString, &micromarkutiltypes.Token{ContentType: symbol.Constants.ContentTypeString})
		return meta.Fn(code)
	})

	// In meta.
	//
	//	> | ~~~js eval
	//	          ^
	//	  | alert(1)
	//	  | ~~~
	meta = newState("meta", func(code Code) State {
		if code == symbol.Codes.Eof || micromarkutilcharacter.MarkdownLineEnding(code) {
			effects.Exit(symbol.Types.ChunkString)
			effects.Exit(symbol.Types.CodeFencedFenceMeta)
			return infoBefore.Fn(code)
		}

		if code == symbol.Codes.GraveAccent && code == marker {
			return nok.Fn(code)
		}

		effects.Consume(code)
		return meta
	})

	// At eol/eof in code, before a non-lazy closing fence or content.
	//
	//	> | ~~~js
	//	         ^
	//	> | alert(1)
	//	            ^
	//	  | ~~~
	atNonLazyBreak = newState("atNonLazyBreak", func(code Code) State {
		assert(micromarkutilcharacter.MarkdownLineEnding(code), "expected eol")
		return effects.Attempt(closeStart, after, contentBefore).Fn(code)
	})

	// Before code content, not a closing fence, at eol.
	//
	//	  | ~~~js
	//	> | alert(1)
	//	            ^
	//	  | ~~~
	contentBefore = newState("contentBefore", func(code Code) State {
		assert(micromarkutilcharacter.MarkdownLineEnding(code), "expected eol")
		effects.Enter(symbol.Types.LineEnding, nil)
		effects.Consume(code)
		effects.Exit(symbol.Types.LineEnding)
		return contentStart
	})

	// Before code content, not a closing fence.
	//
	//	  | ~~~js
	//	> | alert(1)
	//	    ^
	//	  | ~~~
	contentStart = newState("contentStart", func(code Code) State {
		if initialPrefix > 0 && micromarkutilcharacter.MarkdownSpace(code) {
			return micromarkfactoryspace.FactorySpace(effects, beforeContentChunk, symbol.Types.LinePrefix,
				float64(initialPrefix+1)).Fn(code)
		}
		return beforeContentChunk.Fn(code)
	})

	// Before code content, after optional prefix.
	//
	//	  | ~~~js
	//	> | alert(1)
	//	    ^
	//	  | ~~~
	beforeContentChunk = newState("beforeContentChunk", func(code Code) State {
		if code == symbol.Codes.Eof || micromarkutilcharacter.MarkdownLineEnding(code) {
			return effects.Check(nonLazyContinuation, atNonLazyBreak, after).Fn(code)
		}

		effects.Enter(symbol.Types.CodeFlowValue, nil)
		return contentChunk.Fn(code)
	})

	// In code content.
	//
	//	  | ~~~js
	//	> | alert(1)
	//	    ^^^^^^^^
	//	  | ~~~
	contentChunk = newState("contentChunk", func(code Code) State {
		if code == symbol.Codes.Eof || micromarkutilcharacter.MarkdownLineEnding(code) {
			effects.Exit(symbol.Types.CodeFlowValue)
			return beforeContentChunk.Fn(code)
		}

		effects.Consume(code)
		return contentChunk
	})

	// After code.
	//
	//	  | ~~~js
	//	  | alert(1)
	//	> | ~~~
	//	       ^
	after = newState("after", func(code Code) State {
		effects.Exit(symbol.Types.CodeFenced)
		return ok.Fn(code)
	})

	return start
}

func tokenizeNonLazyContinuation(self *TokenizeContext, effects *Effects, ok, nok State) State {
	var start, lineStart State

	start = newState("start", func(code Code) State {
		if code == symbol.Codes.Eof {
			return nok.Fn(code)
		}

		assert(micromarkutilcharacter.MarkdownLineEnding(code), "expected eol")
		effects.Enter(symbol.Types.LineEnding, nil)
		effects.Consume(code)
		effects.Exit(symbol.Types.LineEnding)
		return lineStart
	})

	lineStart = newState("lineStart", func(code Code) State {
		if self.Parser.Lazy[self.Now().Line] {
			return nok.Fn(code)
		}
		return ok.Fn(code)
	})

	return start
}
