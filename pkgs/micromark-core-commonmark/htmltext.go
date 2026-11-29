// Copyright (c) Titus Wormer <tituswormer@gmail.com>. MIT License (see LICENSE).
// Translated to Go by the npmgo contributors from micromark-core-commonmark 2.0.3 (dev/lib/html-text.js, whose
// compiled form is lib/html-text.js).

package micromarkcorecommonmark

import (
	"github.com/gav4you/npmgo/internal/jsvalue"
	micromarkfactoryspace "github.com/gav4you/npmgo/pkgs/micromark-factory-space"
	micromarkutilcharacter "github.com/gav4you/npmgo/pkgs/micromark-util-character"
	symbol "github.com/gav4you/npmgo/pkgs/micromark-util-symbol"
)

// HtmlText is the HTML (text) construct (a <b> c).
var HtmlText = &Construct{Name: "htmlText", Tokenize: tokenizeHtmlText}

func tokenizeHtmlText(self *TokenizeContext, effects *Effects, ok, nok State) State {
	marker := undefinedCode
	var index int
	var returnState State

	var start, open, declarationOpen, commentOpenInside, comment, commentClose, commentEnd, cdataOpenInside, cdata,
		cdataClose, cdataEnd, declaration, instruction, instructionClose, tagCloseStart, tagClose, tagCloseBetween,
		tagOpen, tagOpenBetween, tagOpenAttributeName, tagOpenAttributeNameAfter, tagOpenAttributeValueBefore,
		tagOpenAttributeValueQuoted, tagOpenAttributeValueUnquoted, tagOpenAttributeValueQuotedAfter, end,
		lineEndingBefore, lineEndingAfter, lineEndingAfterPrefix State

	// Start of HTML (text).
	//
	//	> | a <b> c
	//	      ^
	start = newState("start", func(code Code) State {
		assert(code == symbol.Codes.LessThan, "expected `<`")
		effects.Enter(symbol.Types.HtmlText, nil)
		effects.Enter(symbol.Types.HtmlTextData, nil)
		effects.Consume(code)
		return open
	})

	// After `<`, at tag name or other stuff.
	//
	//	> | a <b> c
	//	       ^
	//	> | a <!doctype> c
	//	       ^
	//	> | a <!--b--> c
	//	       ^
	open = newState("open", func(code Code) State {
		if code == symbol.Codes.ExclamationMark {
			effects.Consume(code)
			return declarationOpen
		}

		if code == symbol.Codes.Slash {
			effects.Consume(code)
			return tagCloseStart
		}

		if code == symbol.Codes.QuestionMark {
			effects.Consume(code)
			return instruction
		}

		// ASCII alphabetical.
		if micromarkutilcharacter.AsciiAlpha(code) {
			effects.Consume(code)
			return tagOpen
		}

		return nok.Fn(code)
	})

	// After `<!`, at declaration, comment, or CDATA.
	//
	//	> | a <!doctype> c
	//	        ^
	//	> | a <!--b--> c
	//	        ^
	//	> | a <![CDATA[>&<]]> c
	//	        ^
	declarationOpen = newState("declarationOpen", func(code Code) State {
		if code == symbol.Codes.Dash {
			effects.Consume(code)
			return commentOpenInside
		}

		if code == symbol.Codes.LeftSquareBracket {
			effects.Consume(code)
			index = 0
			return cdataOpenInside
		}

		if micromarkutilcharacter.AsciiAlpha(code) {
			effects.Consume(code)
			return declaration
		}

		return nok.Fn(code)
	})

	// In a comment, after `<!-`, at another `-`.
	//
	//	> | a <!--b--> c
	//	         ^
	commentOpenInside = newState("commentOpenInside", func(code Code) State {
		if code == symbol.Codes.Dash {
			effects.Consume(code)
			return commentEnd
		}

		return nok.Fn(code)
	})

	// In comment.
	//
	//	> | a <!--b--> c
	//	          ^
	comment = newState("comment", func(code Code) State {
		if code == symbol.Codes.Eof {
			return nok.Fn(code)
		}

		if code == symbol.Codes.Dash {
			effects.Consume(code)
			return commentClose
		}

		if micromarkutilcharacter.MarkdownLineEnding(code) {
			returnState = comment
			return lineEndingBefore.Fn(code)
		}

		effects.Consume(code)
		return comment
	})

	// In comment, after `-`.
	//
	//	> | a <!--b--> c
	//	            ^
	commentClose = newState("commentClose", func(code Code) State {
		if code == symbol.Codes.Dash {
			effects.Consume(code)
			return commentEnd
		}

		return comment.Fn(code)
	})

	// In comment, after `--`.
	//
	//	> | a <!--b--> c
	//	             ^
	commentEnd = newState("commentEnd", func(code Code) State {
		if code == symbol.Codes.GreaterThan {
			return end.Fn(code)
		}
		if code == symbol.Codes.Dash {
			return commentClose.Fn(code)
		}
		return comment.Fn(code)
	})

	// After `<![`, in CDATA, expecting `CDATA[`.
	//
	//	> | a <![CDATA[>&<]]> b
	//	         ^^^^^^
	cdataOpenInside = newState("cdataOpenInside", func(code Code) State {
		value := symbol.Constants.CdataOpeningString

		at := index
		index++
		if code == charCodeAt(value, at) {
			effects.Consume(code)
			if index == jsvalue.Len16(value) {
				return cdata
			}
			return cdataOpenInside
		}

		return nok.Fn(code)
	})

	// In CDATA.
	//
	//	> | a <![CDATA[>&<]]> b
	//	               ^^^
	cdata = newState("cdata", func(code Code) State {
		if code == symbol.Codes.Eof {
			return nok.Fn(code)
		}

		if code == symbol.Codes.RightSquareBracket {
			effects.Consume(code)
			return cdataClose
		}

		if micromarkutilcharacter.MarkdownLineEnding(code) {
			returnState = cdata
			return lineEndingBefore.Fn(code)
		}

		effects.Consume(code)
		return cdata
	})

	// In CDATA, after `]`, at another `]`.
	//
	//	> | a <![CDATA[>&<]]> b
	//	                   ^
	cdataClose = newState("cdataClose", func(code Code) State {
		if code == symbol.Codes.RightSquareBracket {
			effects.Consume(code)
			return cdataEnd
		}

		return cdata.Fn(code)
	})

	// In CDATA, after `]]`, at `>`.
	//
	//	> | a <![CDATA[>&<]]> b
	//	                    ^
	cdataEnd = newState("cdataEnd", func(code Code) State {
		if code == symbol.Codes.GreaterThan {
			return end.Fn(code)
		}

		if code == symbol.Codes.RightSquareBracket {
			effects.Consume(code)
			return cdataEnd
		}

		return cdata.Fn(code)
	})

	// In declaration.
	//
	//	> | a <!b> c
	//	         ^
	declaration = newState("declaration", func(code Code) State {
		if code == symbol.Codes.Eof || code == symbol.Codes.GreaterThan {
			return end.Fn(code)
		}

		if micromarkutilcharacter.MarkdownLineEnding(code) {
			returnState = declaration
			return lineEndingBefore.Fn(code)
		}

		effects.Consume(code)
		return declaration
	})

	// In instruction.
	//
	//	> | a <?b?> c
	//	        ^
	instruction = newState("instruction", func(code Code) State {
		if code == symbol.Codes.Eof {
			return nok.Fn(code)
		}

		if code == symbol.Codes.QuestionMark {
			effects.Consume(code)
			return instructionClose
		}

		if micromarkutilcharacter.MarkdownLineEnding(code) {
			returnState = instruction
			return lineEndingBefore.Fn(code)
		}

		effects.Consume(code)
		return instruction
	})

	// In instruction, after `?`, at `>`.
	//
	//	> | a <?b?> c
	//	          ^
	instructionClose = newState("instructionClose", func(code Code) State {
		if code == symbol.Codes.GreaterThan {
			return end.Fn(code)
		}
		return instruction.Fn(code)
	})

	// After `</`, in closing tag, at tag name.
	//
	//	> | a </b> c
	//	        ^
	tagCloseStart = newState("tagCloseStart", func(code Code) State {
		// ASCII alphabetical.
		if micromarkutilcharacter.AsciiAlpha(code) {
			effects.Consume(code)
			return tagClose
		}

		return nok.Fn(code)
	})

	// After `</x`, in a tag name.
	//
	//	> | a </b> c
	//	         ^
	tagClose = newState("tagClose", func(code Code) State {
		// ASCII alphanumerical and `-`.
		if code == symbol.Codes.Dash || micromarkutilcharacter.AsciiAlphanumeric(code) {
			effects.Consume(code)
			return tagClose
		}

		return tagCloseBetween.Fn(code)
	})

	// In closing tag, after tag name.
	//
	//	> | a </b> c
	//	         ^
	tagCloseBetween = newState("tagCloseBetween", func(code Code) State {
		if micromarkutilcharacter.MarkdownLineEnding(code) {
			returnState = tagCloseBetween
			return lineEndingBefore.Fn(code)
		}

		if micromarkutilcharacter.MarkdownSpace(code) {
			effects.Consume(code)
			return tagCloseBetween
		}

		return end.Fn(code)
	})

	// After `<x`, in opening tag name.
	//
	//	> | a <b> c
	//	        ^
	tagOpen = newState("tagOpen", func(code Code) State {
		// ASCII alphanumerical and `-`.
		if code == symbol.Codes.Dash || micromarkutilcharacter.AsciiAlphanumeric(code) {
			effects.Consume(code)
			return tagOpen
		}

		if code == symbol.Codes.Slash ||
			code == symbol.Codes.GreaterThan ||
			micromarkutilcharacter.MarkdownLineEndingOrSpace(code) {
			return tagOpenBetween.Fn(code)
		}

		return nok.Fn(code)
	})

	// In opening tag, after tag name.
	//
	//	> | a <b> c
	//	        ^
	tagOpenBetween = newState("tagOpenBetween", func(code Code) State {
		if code == symbol.Codes.Slash {
			effects.Consume(code)
			return end
		}

		// ASCII alphabetical and `:` and `_`.
		if code == symbol.Codes.Colon || code == symbol.Codes.Underscore || micromarkutilcharacter.AsciiAlpha(code) {
			effects.Consume(code)
			return tagOpenAttributeName
		}

		if micromarkutilcharacter.MarkdownLineEnding(code) {
			returnState = tagOpenBetween
			return lineEndingBefore.Fn(code)
		}

		if micromarkutilcharacter.MarkdownSpace(code) {
			effects.Consume(code)
			return tagOpenBetween
		}

		return end.Fn(code)
	})

	// In attribute name.
	//
	//	> | a <b c> d
	//	         ^
	tagOpenAttributeName = newState("tagOpenAttributeName", func(code Code) State {
		// ASCII alphabetical and `-`, `.`, `:`, and `_`.
		if code == symbol.Codes.Dash ||
			code == symbol.Codes.Dot ||
			code == symbol.Codes.Colon ||
			code == symbol.Codes.Underscore ||
			micromarkutilcharacter.AsciiAlphanumeric(code) {
			effects.Consume(code)
			return tagOpenAttributeName
		}

		return tagOpenAttributeNameAfter.Fn(code)
	})

	// After attribute name, before initializer, the end of the tag, or whitespace.
	//
	//	> | a <b c> d
	//	          ^
	tagOpenAttributeNameAfter = newState("tagOpenAttributeNameAfter", func(code Code) State {
		if code == symbol.Codes.EqualsTo {
			effects.Consume(code)
			return tagOpenAttributeValueBefore
		}

		if micromarkutilcharacter.MarkdownLineEnding(code) {
			returnState = tagOpenAttributeNameAfter
			return lineEndingBefore.Fn(code)
		}

		if micromarkutilcharacter.MarkdownSpace(code) {
			effects.Consume(code)
			return tagOpenAttributeNameAfter
		}

		return tagOpenBetween.Fn(code)
	})

	// Before unquoted, double quoted, or single quoted attribute value, allowing whitespace.
	//
	//	> | a <b c=d> e
	//	           ^
	tagOpenAttributeValueBefore = newState("tagOpenAttributeValueBefore", func(code Code) State {
		if code == symbol.Codes.Eof ||
			code == symbol.Codes.LessThan ||
			code == symbol.Codes.EqualsTo ||
			code == symbol.Codes.GreaterThan ||
			code == symbol.Codes.GraveAccent {
			return nok.Fn(code)
		}

		if code == symbol.Codes.QuotationMark || code == symbol.Codes.Apostrophe {
			effects.Consume(code)
			marker = code
			return tagOpenAttributeValueQuoted
		}

		if micromarkutilcharacter.MarkdownLineEnding(code) {
			returnState = tagOpenAttributeValueBefore
			return lineEndingBefore.Fn(code)
		}

		if micromarkutilcharacter.MarkdownSpace(code) {
			effects.Consume(code)
			return tagOpenAttributeValueBefore
		}

		effects.Consume(code)
		return tagOpenAttributeValueUnquoted
	})

	// In double or single quoted attribute value.
	//
	//	> | a <b c="d"> e
	//	            ^
	tagOpenAttributeValueQuoted = newState("tagOpenAttributeValueQuoted", func(code Code) State {
		if code == marker {
			effects.Consume(code)
			marker = undefinedCode
			return tagOpenAttributeValueQuotedAfter
		}

		if code == symbol.Codes.Eof {
			return nok.Fn(code)
		}

		if micromarkutilcharacter.MarkdownLineEnding(code) {
			returnState = tagOpenAttributeValueQuoted
			return lineEndingBefore.Fn(code)
		}

		effects.Consume(code)
		return tagOpenAttributeValueQuoted
	})

	// In unquoted attribute value.
	//
	//	> | a <b c=d> e
	//	           ^
	tagOpenAttributeValueUnquoted = newState("tagOpenAttributeValueUnquoted", func(code Code) State {
		if code == symbol.Codes.Eof ||
			code == symbol.Codes.QuotationMark ||
			code == symbol.Codes.Apostrophe ||
			code == symbol.Codes.LessThan ||
			code == symbol.Codes.EqualsTo ||
			code == symbol.Codes.GraveAccent {
			return nok.Fn(code)
		}

		if code == symbol.Codes.Slash ||
			code == symbol.Codes.GreaterThan ||
			micromarkutilcharacter.MarkdownLineEndingOrSpace(code) {
			return tagOpenBetween.Fn(code)
		}

		effects.Consume(code)
		return tagOpenAttributeValueUnquoted
	})

	// After double or single quoted attribute value, before whitespace or the end of the tag.
	//
	//	> | a <b c="d"> e
	//	              ^
	tagOpenAttributeValueQuotedAfter = newState("tagOpenAttributeValueQuotedAfter", func(code Code) State {
		if code == symbol.Codes.Slash ||
			code == symbol.Codes.GreaterThan ||
			micromarkutilcharacter.MarkdownLineEndingOrSpace(code) {
			return tagOpenBetween.Fn(code)
		}

		return nok.Fn(code)
	})

	// In certain circumstances of a tag where only an `>` is allowed.
	//
	//	> | a <b c="d"> e
	//	              ^
	end = newState("end", func(code Code) State {
		if code == symbol.Codes.GreaterThan {
			effects.Consume(code)
			effects.Exit(symbol.Types.HtmlTextData)
			effects.Exit(symbol.Types.HtmlText)
			return ok
		}

		return nok.Fn(code)
	})

	// At eol.
	//
	// Note: we can’t have blank lines in text, so no need to worry about empty tokens.
	//
	//	> | a <!--a
	//	           ^
	//	  | b-->
	lineEndingBefore = newState("lineEndingBefore", func(code Code) State {
		assert(returnState != nil, "expected return state")
		assert(micromarkutilcharacter.MarkdownLineEnding(code), "expected eol")
		effects.Exit(symbol.Types.HtmlTextData)
		effects.Enter(symbol.Types.LineEnding, nil)
		effects.Consume(code)
		effects.Exit(symbol.Types.LineEnding)
		return lineEndingAfter
	})

	// After eol, at optional whitespace.
	//
	// Note: we can’t have blank lines in text, so no need to worry about empty tokens.
	//
	//	  | a <!--a
	//	> | b-->
	//	    ^
	lineEndingAfter = newState("lineEndingAfter", func(code Code) State {
		// Always populated by defaults.
		assertDisablePopulated(self)
		if micromarkutilcharacter.MarkdownSpace(code) {
			return micromarkfactoryspace.FactorySpace(effects, lineEndingAfterPrefix, symbol.Types.LinePrefix,
				tabSizeUnlessCodeIndentedDisabled(self)...).Fn(code)
		}
		return lineEndingAfterPrefix.Fn(code)
	})

	// After eol, after optional whitespace.
	//
	// Note: we can’t have blank lines in text, so no need to worry about empty tokens.
	//
	//	  | a <!--a
	//	> | b-->
	//	    ^
	lineEndingAfterPrefix = newState("lineEndingAfterPrefix", func(code Code) State {
		effects.Enter(symbol.Types.HtmlTextData, nil)
		return returnState.Fn(code)
	})

	return start
}
