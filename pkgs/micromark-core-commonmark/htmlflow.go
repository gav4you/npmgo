// Copyright (c) Titus Wormer <tituswormer@gmail.com>. MIT License (see LICENSE).
// Translated to Go by the npmgo contributors from micromark-core-commonmark 2.0.3 (dev/lib/html-flow.js, whose
// compiled form is lib/html-flow.js).

package micromarkcorecommonmark

import (
	"math"
	"slices"
	"strings"

	"github.com/gav4you/npmgo/internal/jsvalue"
	micromarkutilcharacter "github.com/gav4you/npmgo/pkgs/micromark-util-character"
	micromarkutilhtmltagname "github.com/gav4you/npmgo/pkgs/micromark-util-html-tag-name"
	symbol "github.com/gav4you/npmgo/pkgs/micromark-util-symbol"
	micromarkutiltypes "github.com/gav4you/npmgo/pkgs/micromark-util-types"
)

// HtmlFlow is the HTML (flow) construct (<div>, <!-- a -->, and the like, starting a line).
var HtmlFlow = &Construct{
	Concrete:  true,
	Name:      "htmlFlow",
	ResolveTo: resolveToHtmlFlow,
	Tokenize:  tokenizeHtmlFlow,
}

var blankLineBefore = &Construct{Partial: true, Tokenize: tokenizeBlankLineBefore}

var nonLazyContinuationStart = &Construct{Partial: true, Tokenize: tokenizeNonLazyContinuationStart}

// resolveToHtmlFlow moves the start of the HTML before its line prefix, which it removes.
func resolveToHtmlFlow(events *[]*Event, _ *TokenizeContext) *[]*Event {
	index := len(*events)

	// `while (index--)`: when no HTML is found, the original's index ends at -1 and this one at 0, which both fail
	// `index > 1` below.
	for index != 0 {
		index--
		if (*events)[index].Kind == "enter" && (*events)[index].Token.Type == symbol.Types.HtmlFlow {
			break
		}
	}

	if index > 1 && (*events)[index-2].Token.Type == symbol.Types.LinePrefix {
		// Add the prefix start to the HTML token.
		(*events)[index].Token.Start = (*events)[index-2].Token.Start
		// Add the prefix start to the HTML line token.
		(*events)[index+1].Token.Start = (*events)[index-2].Token.Start
		// Remove the line prefix.
		spliceEvents(events, index-2, 2)
	}

	return events
}

// fromCharCode is String.fromCharCode(code) for an ASCII code (an ASCII letter or digit, or `-`, here).
func fromCharCode(code Code) string {
	return string(rune(code.Value()))
}

func tokenizeHtmlFlow(self *TokenizeContext, effects *Effects, ok, nok State) State {
	marker := math.NaN() // undefined, which is equal to none of the kinds of HTML.
	var closingTag bool
	var buffer string
	var index int
	markerB := undefinedCode

	var start, before, open, declarationOpen, commentOpenInside, cdataOpenInside, tagCloseStart, tagName,
		basicSelfClosing, completeClosingTagAfter, completeAttributeNameBefore, completeAttributeName,
		completeAttributeNameAfter, completeAttributeValueBefore, completeAttributeValueQuoted,
		completeAttributeValueUnquoted, completeAttributeValueQuotedAfter, completeEnd, completeAfter, continuation,
		continuationStart, continuationStartNonLazy, continuationBefore, continuationCommentInside,
		continuationRawTagOpen, continuationRawEndTag, continuationCdataInside, continuationDeclarationInside,
		continuationClose, continuationAfter State

	// Start of HTML (flow).
	//
	//	> | <x />
	//	    ^
	start = newState("start", func(code Code) State {
		// To do: parse indent like `markdown-rs`.
		return before.Fn(code)
	})

	// At `<`, after optional whitespace.
	//
	//	> | <x />
	//	    ^
	before = newState("before", func(code Code) State {
		assert(code == symbol.Codes.LessThan, "expected `<`")
		effects.Enter(symbol.Types.HtmlFlow, nil)
		effects.Enter(symbol.Types.HtmlFlowData, nil)
		effects.Consume(code)
		return open
	})

	// After `<`, at tag name or other stuff.
	//
	//	> | <x />
	//	     ^
	//	> | <!doctype>
	//	     ^
	//	> | <!--xxx-->
	//	     ^
	open = newState("open", func(code Code) State {
		if code == symbol.Codes.ExclamationMark {
			effects.Consume(code)
			return declarationOpen
		}

		if code == symbol.Codes.Slash {
			effects.Consume(code)
			closingTag = true
			return tagCloseStart
		}

		if code == symbol.Codes.QuestionMark {
			effects.Consume(code)
			marker = symbol.Constants.HtmlInstruction
			// To do:
			// tokenizer.concrete = true
			// To do: use `markdown-rs` style interrupt.
			// While we’re in an instruction instead of a declaration, we’re on a `?` right now, so we do need to
			// search for `>`, similar to declarations.
			if self.Interrupt {
				return ok
			}
			return continuationDeclarationInside
		}

		// ASCII alphabetical.
		if micromarkutilcharacter.AsciiAlpha(code) {
			assert(!code.IsNull()) // Always the case.
			effects.Consume(code)
			buffer = fromCharCode(code)
			return tagName
		}

		return nok.Fn(code)
	})

	// After `<!`, at declaration, comment, or CDATA.
	//
	//	> | <!doctype>
	//	      ^
	//	> | <!--xxx-->
	//	      ^
	//	> | <![CDATA[>&<]]>
	//	      ^
	declarationOpen = newState("declarationOpen", func(code Code) State {
		if code == symbol.Codes.Dash {
			effects.Consume(code)
			marker = symbol.Constants.HtmlComment
			return commentOpenInside
		}

		if code == symbol.Codes.LeftSquareBracket {
			effects.Consume(code)
			marker = symbol.Constants.HtmlCdata
			index = 0
			return cdataOpenInside
		}

		// ASCII alphabetical.
		if micromarkutilcharacter.AsciiAlpha(code) {
			effects.Consume(code)
			marker = symbol.Constants.HtmlDeclaration
			// // Do not form containers.
			// tokenizer.concrete = true
			if self.Interrupt {
				return ok
			}
			return continuationDeclarationInside
		}

		return nok.Fn(code)
	})

	// After `<!-`, inside a comment, at another `-`.
	//
	//	> | <!--xxx-->
	//	       ^
	commentOpenInside = newState("commentOpenInside", func(code Code) State {
		if code == symbol.Codes.Dash {
			effects.Consume(code)
			// // Do not form containers.
			// tokenizer.concrete = true
			if self.Interrupt {
				return ok
			}
			return continuationDeclarationInside
		}

		return nok.Fn(code)
	})

	// After `<![`, inside CDATA, expecting `CDATA[`.
	//
	//	> | <![CDATA[>&<]]>
	//	       ^^^^^^
	cdataOpenInside = newState("cdataOpenInside", func(code Code) State {
		value := symbol.Constants.CdataOpeningString

		at := index
		index++
		if code == charCodeAt(value, at) {
			effects.Consume(code)

			if index == jsvalue.Len16(value) {
				// // Do not form containers.
				// tokenizer.concrete = true
				if self.Interrupt {
					return ok
				}
				return continuation
			}

			return cdataOpenInside
		}

		return nok.Fn(code)
	})

	// After `</`, in closing tag, at tag name.
	//
	//	> | </x>
	//	      ^
	tagCloseStart = newState("tagCloseStart", func(code Code) State {
		if micromarkutilcharacter.AsciiAlpha(code) {
			assert(!code.IsNull()) // Always the case.
			effects.Consume(code)
			buffer = fromCharCode(code)
			return tagName
		}

		return nok.Fn(code)
	})

	// In tag name.
	//
	//	> | <ab>
	//	     ^^
	//	> | </ab>
	//	      ^^
	tagName = newState("tagName", func(code Code) State {
		if code == symbol.Codes.Eof ||
			code == symbol.Codes.Slash ||
			code == symbol.Codes.GreaterThan ||
			micromarkutilcharacter.MarkdownLineEndingOrSpace(code) {
			slash := code == symbol.Codes.Slash
			name := strings.ToLower(buffer)

			if !slash && !closingTag && slices.Contains(micromarkutilhtmltagname.HtmlRawNames, name) {
				marker = symbol.Constants.HtmlRaw
				// // Do not form containers.
				// tokenizer.concrete = true
				if self.Interrupt {
					return ok.Fn(code)
				}
				return continuation.Fn(code)
			}

			if slices.Contains(micromarkutilhtmltagname.HtmlBlockNames, strings.ToLower(buffer)) {
				marker = symbol.Constants.HtmlBasic

				if slash {
					effects.Consume(code)
					return basicSelfClosing
				}

				// // Do not form containers.
				// tokenizer.concrete = true
				if self.Interrupt {
					return ok.Fn(code)
				}
				return continuation.Fn(code)
			}

			marker = symbol.Constants.HtmlComplete
			// Do not support complete HTML when interrupting.
			if self.Interrupt && !self.Parser.Lazy[self.Now().Line] {
				return nok.Fn(code)
			}
			if closingTag {
				return completeClosingTagAfter.Fn(code)
			}
			return completeAttributeNameBefore.Fn(code)
		}

		// ASCII alphanumerical and `-`.
		if code == symbol.Codes.Dash || micromarkutilcharacter.AsciiAlphanumeric(code) {
			effects.Consume(code)
			buffer += fromCharCode(code)
			return tagName
		}

		return nok.Fn(code)
	})

	// After closing slash of a basic tag name.
	//
	//	> | <div/>
	//	         ^
	basicSelfClosing = newState("basicSelfClosing", func(code Code) State {
		if code == symbol.Codes.GreaterThan {
			effects.Consume(code)
			// // Do not form containers.
			// tokenizer.concrete = true
			if self.Interrupt {
				return ok
			}
			return continuation
		}

		return nok.Fn(code)
	})

	// After closing slash of a complete tag name.
	//
	//	> | <x/>
	//	       ^
	completeClosingTagAfter = newState("completeClosingTagAfter", func(code Code) State {
		if micromarkutilcharacter.MarkdownSpace(code) {
			effects.Consume(code)
			return completeClosingTagAfter
		}

		return completeEnd.Fn(code)
	})

	// At an attribute name.
	//
	// At first, this state is used after a complete tag name, after whitespace, where it expects optional attributes
	// or the end of the tag. It is also reused after attributes, when expecting more optional attributes.
	//
	//	> | <a />
	//	       ^
	//	> | <a :b>
	//	       ^
	//	> | <a _b>
	//	       ^
	//	> | <a b>
	//	       ^
	//	> | <a >
	//	       ^
	completeAttributeNameBefore = newState("completeAttributeNameBefore", func(code Code) State {
		if code == symbol.Codes.Slash {
			effects.Consume(code)
			return completeEnd
		}

		// ASCII alphanumerical and `:` and `_`.
		if code == symbol.Codes.Colon || code == symbol.Codes.Underscore || micromarkutilcharacter.AsciiAlpha(code) {
			effects.Consume(code)
			return completeAttributeName
		}

		if micromarkutilcharacter.MarkdownSpace(code) {
			effects.Consume(code)
			return completeAttributeNameBefore
		}

		return completeEnd.Fn(code)
	})

	// In attribute name.
	//
	//	> | <a :b>
	//	        ^
	//	> | <a _b>
	//	        ^
	//	> | <a b>
	//	        ^
	completeAttributeName = newState("completeAttributeName", func(code Code) State {
		// ASCII alphanumerical and `-`, `.`, `:`, and `_`.
		if code == symbol.Codes.Dash ||
			code == symbol.Codes.Dot ||
			code == symbol.Codes.Colon ||
			code == symbol.Codes.Underscore ||
			micromarkutilcharacter.AsciiAlphanumeric(code) {
			effects.Consume(code)
			return completeAttributeName
		}

		return completeAttributeNameAfter.Fn(code)
	})

	// After attribute name, at an optional initializer, the end of the tag, or whitespace.
	//
	//	> | <a b>
	//	        ^
	//	> | <a b=c>
	//	        ^
	completeAttributeNameAfter = newState("completeAttributeNameAfter", func(code Code) State {
		if code == symbol.Codes.EqualsTo {
			effects.Consume(code)
			return completeAttributeValueBefore
		}

		if micromarkutilcharacter.MarkdownSpace(code) {
			effects.Consume(code)
			return completeAttributeNameAfter
		}

		return completeAttributeNameBefore.Fn(code)
	})

	// Before unquoted, double quoted, or single quoted attribute value, allowing whitespace.
	//
	//	> | <a b=c>
	//	         ^
	//	> | <a b="c">
	//	         ^
	completeAttributeValueBefore = newState("completeAttributeValueBefore", func(code Code) State {
		if code == symbol.Codes.Eof ||
			code == symbol.Codes.LessThan ||
			code == symbol.Codes.EqualsTo ||
			code == symbol.Codes.GreaterThan ||
			code == symbol.Codes.GraveAccent {
			return nok.Fn(code)
		}

		if code == symbol.Codes.QuotationMark || code == symbol.Codes.Apostrophe {
			effects.Consume(code)
			markerB = code
			return completeAttributeValueQuoted
		}

		if micromarkutilcharacter.MarkdownSpace(code) {
			effects.Consume(code)
			return completeAttributeValueBefore
		}

		return completeAttributeValueUnquoted.Fn(code)
	})

	// In double or single quoted attribute value.
	//
	//	> | <a b="c">
	//	          ^
	//	> | <a b='c'>
	//	          ^
	completeAttributeValueQuoted = newState("completeAttributeValueQuoted", func(code Code) State {
		if code == markerB {
			effects.Consume(code)
			markerB = micromarkutiltypes.Null
			return completeAttributeValueQuotedAfter
		}

		if code == symbol.Codes.Eof || micromarkutilcharacter.MarkdownLineEnding(code) {
			return nok.Fn(code)
		}

		effects.Consume(code)
		return completeAttributeValueQuoted
	})

	// In unquoted attribute value.
	//
	//	> | <a b=c>
	//	         ^
	completeAttributeValueUnquoted = newState("completeAttributeValueUnquoted", func(code Code) State {
		if code == symbol.Codes.Eof ||
			code == symbol.Codes.QuotationMark ||
			code == symbol.Codes.Apostrophe ||
			code == symbol.Codes.Slash ||
			code == symbol.Codes.LessThan ||
			code == symbol.Codes.EqualsTo ||
			code == symbol.Codes.GreaterThan ||
			code == symbol.Codes.GraveAccent ||
			micromarkutilcharacter.MarkdownLineEndingOrSpace(code) {
			return completeAttributeNameAfter.Fn(code)
		}

		effects.Consume(code)
		return completeAttributeValueUnquoted
	})

	// After double or single quoted attribute value, before whitespace or the end of the tag.
	//
	//	> | <a b="c">
	//	           ^
	completeAttributeValueQuotedAfter = newState("completeAttributeValueQuotedAfter", func(code Code) State {
		if code == symbol.Codes.Slash ||
			code == symbol.Codes.GreaterThan ||
			micromarkutilcharacter.MarkdownSpace(code) {
			return completeAttributeNameBefore.Fn(code)
		}

		return nok.Fn(code)
	})

	// In certain circumstances of a complete tag where only an `>` is allowed.
	//
	//	> | <a b="c">
	//	            ^
	completeEnd = newState("completeEnd", func(code Code) State {
		if code == symbol.Codes.GreaterThan {
			effects.Consume(code)
			return completeAfter
		}

		return nok.Fn(code)
	})

	// After `>` in a complete tag.
	//
	//	> | <x>
	//	       ^
	completeAfter = newState("completeAfter", func(code Code) State {
		if code == symbol.Codes.Eof || micromarkutilcharacter.MarkdownLineEnding(code) {
			// // Do not form containers.
			// tokenizer.concrete = true
			return continuation.Fn(code)
		}

		if micromarkutilcharacter.MarkdownSpace(code) {
			effects.Consume(code)
			return completeAfter
		}

		return nok.Fn(code)
	})

	// In continuation of any HTML kind.
	//
	//	> | <!--xxx-->
	//	         ^
	continuation = newState("continuation", func(code Code) State {
		if code == symbol.Codes.Dash && marker == symbol.Constants.HtmlComment {
			effects.Consume(code)
			return continuationCommentInside
		}

		if code == symbol.Codes.LessThan && marker == symbol.Constants.HtmlRaw {
			effects.Consume(code)
			return continuationRawTagOpen
		}

		if code == symbol.Codes.GreaterThan && marker == symbol.Constants.HtmlDeclaration {
			effects.Consume(code)
			return continuationClose
		}

		if code == symbol.Codes.QuestionMark && marker == symbol.Constants.HtmlInstruction {
			effects.Consume(code)
			return continuationDeclarationInside
		}

		if code == symbol.Codes.RightSquareBracket && marker == symbol.Constants.HtmlCdata {
			effects.Consume(code)
			return continuationCdataInside
		}

		if micromarkutilcharacter.MarkdownLineEnding(code) &&
			(marker == symbol.Constants.HtmlBasic || marker == symbol.Constants.HtmlComplete) {
			effects.Exit(symbol.Types.HtmlFlowData)
			return effects.Check(blankLineBefore, continuationAfter, continuationStart).Fn(code)
		}

		if code == symbol.Codes.Eof || micromarkutilcharacter.MarkdownLineEnding(code) {
			effects.Exit(symbol.Types.HtmlFlowData)
			return continuationStart.Fn(code)
		}

		effects.Consume(code)
		return continuation
	})

	// In continuation, at eol.
	//
	//	> | <x>
	//	       ^
	//	  | asd
	continuationStart = newState("continuationStart", func(code Code) State {
		return effects.Check(nonLazyContinuationStart, continuationStartNonLazy, continuationAfter).Fn(code)
	})

	// In continuation, at eol, before non-lazy content.
	//
	//	> | <x>
	//	       ^
	//	  | asd
	continuationStartNonLazy = newState("continuationStartNonLazy", func(code Code) State {
		assert(micromarkutilcharacter.MarkdownLineEnding(code))
		effects.Enter(symbol.Types.LineEnding, nil)
		effects.Consume(code)
		effects.Exit(symbol.Types.LineEnding)
		return continuationBefore
	})

	// In continuation, before non-lazy content.
	//
	//	  | <x>
	//	> | asd
	//	    ^
	continuationBefore = newState("continuationBefore", func(code Code) State {
		if code == symbol.Codes.Eof || micromarkutilcharacter.MarkdownLineEnding(code) {
			return continuationStart.Fn(code)
		}

		effects.Enter(symbol.Types.HtmlFlowData, nil)
		return continuation.Fn(code)
	})

	// In comment continuation, after one `-`, expecting another.
	//
	//	> | <!--xxx-->
	//	            ^
	continuationCommentInside = newState("continuationCommentInside", func(code Code) State {
		if code == symbol.Codes.Dash {
			effects.Consume(code)
			return continuationDeclarationInside
		}

		return continuation.Fn(code)
	})

	// In raw continuation, after `<`, at `/`.
	//
	//	> | <script>console.log(1)</script>
	//	                           ^
	continuationRawTagOpen = newState("continuationRawTagOpen", func(code Code) State {
		if code == symbol.Codes.Slash {
			effects.Consume(code)
			buffer = ""
			return continuationRawEndTag
		}

		return continuation.Fn(code)
	})

	// In raw continuation, after `</`, in a raw tag name.
	//
	//	> | <script>console.log(1)</script>
	//	                            ^^^^^^
	continuationRawEndTag = newState("continuationRawEndTag", func(code Code) State {
		if code == symbol.Codes.GreaterThan {
			name := strings.ToLower(buffer)

			if slices.Contains(micromarkutilhtmltagname.HtmlRawNames, name) {
				effects.Consume(code)
				return continuationClose
			}

			return continuation.Fn(code)
		}

		if micromarkutilcharacter.AsciiAlpha(code) && float64(jsvalue.Len16(buffer)) < symbol.Constants.HtmlRawSizeMax {
			assert(!code.IsNull()) // Always the case.
			effects.Consume(code)
			buffer += fromCharCode(code)
			return continuationRawEndTag
		}

		return continuation.Fn(code)
	})

	// In cdata continuation, after `]`, expecting `]>`.
	//
	//	> | <![CDATA[>&<]]>
	//	                 ^
	continuationCdataInside = newState("continuationCdataInside", func(code Code) State {
		if code == symbol.Codes.RightSquareBracket {
			effects.Consume(code)
			return continuationDeclarationInside
		}

		return continuation.Fn(code)
	})

	// In declaration or instruction continuation, at `>`.
	//
	//	> | <!-->
	//	        ^
	//	> | <?>
	//	      ^
	//	> | <!q>
	//	       ^
	//	> | <!--ab-->
	//	            ^
	//	> | <![CDATA[>&<]]>
	//	                  ^
	continuationDeclarationInside = newState("continuationDeclarationInside", func(code Code) State {
		if code == symbol.Codes.GreaterThan {
			effects.Consume(code)
			return continuationClose
		}

		// More dashes.
		if code == symbol.Codes.Dash && marker == symbol.Constants.HtmlComment {
			effects.Consume(code)
			return continuationDeclarationInside
		}

		return continuation.Fn(code)
	})

	// In closed continuation: everything we get until the eol/eof is part of it.
	//
	//	> | <!doctype>
	//	              ^
	continuationClose = newState("continuationClose", func(code Code) State {
		if code == symbol.Codes.Eof || micromarkutilcharacter.MarkdownLineEnding(code) {
			effects.Exit(symbol.Types.HtmlFlowData)
			return continuationAfter.Fn(code)
		}

		effects.Consume(code)
		return continuationClose
	})

	// Done.
	//
	//	> | <!doctype>
	//	              ^
	continuationAfter = newState("continuationAfter", func(code Code) State {
		effects.Exit(symbol.Types.HtmlFlow)
		// // Feel free to interrupt.
		// tokenizer.interrupt = false
		// // No longer concrete.
		// tokenizer.concrete = false
		return ok.Fn(code)
	})

	return start
}

func tokenizeNonLazyContinuationStart(self *TokenizeContext, effects *Effects, ok, nok State) State {
	var start, after State

	// At eol, before continuation.
	//
	//	> | * ```js
	//	           ^
	//	  | b
	start = newState("start", func(code Code) State {
		if micromarkutilcharacter.MarkdownLineEnding(code) {
			effects.Enter(symbol.Types.LineEnding, nil)
			effects.Consume(code)
			effects.Exit(symbol.Types.LineEnding)
			return after
		}

		return nok.Fn(code)
	})

	// A continuation.
	//
	//	  | * ```js
	//	> | b
	//	    ^
	after = newState("after", func(code Code) State {
		if self.Parser.Lazy[self.Now().Line] {
			return nok.Fn(code)
		}
		return ok.Fn(code)
	})

	return start
}

func tokenizeBlankLineBefore(self *TokenizeContext, effects *Effects, ok, nok State) State {
	// Before eol, expecting blank line.
	//
	//	> | <div>
	//	         ^
	//	  |
	start := newState("start", func(code Code) State {
		assert(micromarkutilcharacter.MarkdownLineEnding(code), "expected a line ending")
		effects.Enter(symbol.Types.LineEnding, nil)
		effects.Consume(code)
		effects.Exit(symbol.Types.LineEnding)
		return effects.Attempt(BlankLine, ok, nok)
	})

	return start
}
