// Copyright (c) Titus Wormer <tituswormer@gmail.com>. MIT License (see LICENSE).
// Translated to Go by the npmgo contributors from micromark-core-commonmark 2.0.3 (dev/lib/autolink.js, whose compiled
// form is lib/autolink.js).

package micromarkcorecommonmark

import (
	micromarkutilcharacter "github.com/gav4you/npmgo/pkgs/micromark-util-character"
	symbol "github.com/gav4you/npmgo/pkgs/micromark-util-symbol"
)

// Autolink is the autolink construct (<https://a.b>, <a@b.c>).
var Autolink = &Construct{Name: "autolink", Tokenize: tokenizeAutolink}

func tokenizeAutolink(self *TokenizeContext, effects *Effects, ok, nok State) State {
	size := 0

	var start, open, schemeOrEmailAtext, schemeInsideOrEmailAtext, urlInside, emailAtext, emailAtSignOrDot,
		emailLabel, emailValue State

	// postIncrementBelow is JavaScript's `size++ < max`.
	postIncrementBelow := func(max float64) bool {
		before := size
		size++
		return float64(before) < max
	}

	// Start of an autolink.
	//
	//	> | a<https://example.com>b
	//	     ^
	//	> | a<user@example.com>b
	//	     ^
	start = newState("start", func(code Code) State {
		assert(code == symbol.Codes.LessThan, "expected `<`")
		effects.Enter(symbol.Types.Autolink, nil)
		effects.Enter(symbol.Types.AutolinkMarker, nil)
		effects.Consume(code)
		effects.Exit(symbol.Types.AutolinkMarker)
		effects.Enter(symbol.Types.AutolinkProtocol, nil)
		return open
	})

	// After `<`, at protocol or atext.
	//
	//	> | a<https://example.com>b
	//	      ^
	//	> | a<user@example.com>b
	//	      ^
	open = newState("open", func(code Code) State {
		if micromarkutilcharacter.AsciiAlpha(code) {
			effects.Consume(code)
			return schemeOrEmailAtext
		}

		if code == symbol.Codes.AtSign {
			return nok.Fn(code)
		}

		return emailAtext.Fn(code)
	})

	// At second byte of protocol or atext.
	//
	//	> | a<https://example.com>b
	//	       ^
	//	> | a<user@example.com>b
	//	       ^
	schemeOrEmailAtext = newState("schemeOrEmailAtext", func(code Code) State {
		// ASCII alphanumeric and `+`, `-`, and `.`.
		if code == symbol.Codes.PlusSign ||
			code == symbol.Codes.Dash ||
			code == symbol.Codes.Dot ||
			micromarkutilcharacter.AsciiAlphanumeric(code) {
			// Count the previous alphabetical from `open` too.
			size = 1
			return schemeInsideOrEmailAtext.Fn(code)
		}

		return emailAtext.Fn(code)
	})

	// In ambiguous protocol or atext.
	//
	//	> | a<https://example.com>b
	//	       ^
	//	> | a<user@example.com>b
	//	       ^
	schemeInsideOrEmailAtext = newState("schemeInsideOrEmailAtext", func(code Code) State {
		if code == symbol.Codes.Colon {
			effects.Consume(code)
			size = 0
			return urlInside
		}

		// ASCII alphanumeric and `+`, `-`, and `.`.
		if (code == symbol.Codes.PlusSign ||
			code == symbol.Codes.Dash ||
			code == symbol.Codes.Dot ||
			micromarkutilcharacter.AsciiAlphanumeric(code)) &&
			postIncrementBelow(symbol.Constants.AutolinkSchemeSizeMax) {
			effects.Consume(code)
			return schemeInsideOrEmailAtext
		}

		size = 0
		return emailAtext.Fn(code)
	})

	// After protocol, in URL.
	//
	//	> | a<https://example.com>b
	//	            ^
	urlInside = newState("urlInside", func(code Code) State {
		if code == symbol.Codes.GreaterThan {
			effects.Exit(symbol.Types.AutolinkProtocol)
			effects.Enter(symbol.Types.AutolinkMarker, nil)
			effects.Consume(code)
			effects.Exit(symbol.Types.AutolinkMarker)
			effects.Exit(symbol.Types.Autolink)
			return ok
		}

		// ASCII control, space, or `<`.
		if code == symbol.Codes.Eof ||
			code == symbol.Codes.Space ||
			code == symbol.Codes.LessThan ||
			micromarkutilcharacter.AsciiControl(code) {
			return nok.Fn(code)
		}

		effects.Consume(code)
		return urlInside
	})

	// In email atext.
	//
	//	> | a<user.name@example.com>b
	//	             ^
	emailAtext = newState("emailAtext", func(code Code) State {
		if code == symbol.Codes.AtSign {
			effects.Consume(code)
			return emailAtSignOrDot
		}

		if micromarkutilcharacter.AsciiAtext(code) {
			effects.Consume(code)
			return emailAtext
		}

		return nok.Fn(code)
	})

	// In label, after at-sign or dot.
	//
	//	> | a<user.name@example.com>b
	//	                ^       ^
	emailAtSignOrDot = newState("emailAtSignOrDot", func(code Code) State {
		if micromarkutilcharacter.AsciiAlphanumeric(code) {
			return emailLabel.Fn(code)
		}
		return nok.Fn(code)
	})

	// In label, where `.` and `>` are allowed.
	//
	//	> | a<user.name@example.com>b
	//	                  ^
	emailLabel = newState("emailLabel", func(code Code) State {
		if code == symbol.Codes.Dot {
			effects.Consume(code)
			size = 0
			return emailAtSignOrDot
		}

		if code == symbol.Codes.GreaterThan {
			// Exit, then change the token type.
			effects.Exit(symbol.Types.AutolinkProtocol).Type = symbol.Types.AutolinkEmail
			effects.Enter(symbol.Types.AutolinkMarker, nil)
			effects.Consume(code)
			effects.Exit(symbol.Types.AutolinkMarker)
			effects.Exit(symbol.Types.Autolink)
			return ok
		}

		return emailValue.Fn(code)
	})

	// In label, where `.` and `>` are *not* allowed.
	//
	// Though, this is also used in `emailLabel` to parse other values.
	//
	//	> | a<user.name@ex-ample.com>b
	//	                   ^
	emailValue = newState("emailValue", func(code Code) State {
		// ASCII alphanumeric or `-`.
		if (code == symbol.Codes.Dash || micromarkutilcharacter.AsciiAlphanumeric(code)) &&
			postIncrementBelow(symbol.Constants.AutolinkDomainSizeMax) {
			next := emailLabel
			if code == symbol.Codes.Dash {
				next = emailValue
			}
			effects.Consume(code)
			return next
		}

		return nok.Fn(code)
	})

	return start
}
