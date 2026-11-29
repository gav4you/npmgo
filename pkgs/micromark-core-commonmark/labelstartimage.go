// Copyright (c) Titus Wormer <tituswormer@gmail.com>. MIT License (see LICENSE).
// Translated to Go by the npmgo contributors from micromark-core-commonmark 2.0.3 (dev/lib/label-start-image.js, whose
// compiled form is lib/label-start-image.js).

package micromarkcorecommonmark

import (
	symbol "github.com/gav4you/npmgo/pkgs/micromark-util-symbol"
)

// LabelStartImage is the label start (image) construct (the `![` of ![a](b)). It shares LabelEnd's ResolveAll, read
// when the package is initialized, as the original reads labelEnd.resolveAll when its module is evaluated.
var LabelStartImage = &Construct{
	Name:       "labelStartImage",
	ResolveAll: LabelEnd.ResolveAll,
	Tokenize:   tokenizeLabelStartImage,
}

func tokenizeLabelStartImage(self *TokenizeContext, effects *Effects, ok, nok State) State {
	var start, open, after State

	// Start of label (image) start.
	//
	//	> | a ![b] c
	//	      ^
	start = newState("start", func(code Code) State {
		assert(code == symbol.Codes.ExclamationMark, "expected `!`")
		effects.Enter(symbol.Types.LabelImage, nil)
		effects.Enter(symbol.Types.LabelImageMarker, nil)
		effects.Consume(code)
		effects.Exit(symbol.Types.LabelImageMarker)
		return open
	})

	// After `!`, at `[`.
	//
	//	> | a ![b] c
	//	       ^
	open = newState("open", func(code Code) State {
		if code == symbol.Codes.LeftSquareBracket {
			effects.Enter(symbol.Types.LabelMarker, nil)
			effects.Consume(code)
			effects.Exit(symbol.Types.LabelMarker)
			effects.Exit(symbol.Types.LabelImage)
			return after
		}

		return nok.Fn(code)
	})

	// After `![`.
	//
	//	> | a ![b] c
	//	        ^
	//
	// This is needed in because, when GFM footnotes are enabled, images never form when started with a `^`. Instead,
	// links form:
	//
	//	![^a](b)
	//
	//	![^a][b]
	//
	//	[b]: c
	//
	//	<p>!<a href=\"b\">^a</a></p>
	//	<p>!<a href=\"c\">^a</a></p>
	after = newState("after", func(code Code) State {
		// To do: use a new field to do this, this is still needed for `micromark-extension-gfm-footnote`, but the
		// `label-start-link` behavior isn’t.
		// Hidden footnotes hook.
		if code == symbol.Codes.Caret && self.Parser.Constructs.Has("_hiddenFootnoteSupport") {
			return nok.Fn(code)
		}
		return ok.Fn(code)
	})

	return start
}
