// Copyright (c) Titus Wormer <tituswormer@gmail.com>. MIT License (see LICENSE).
// Translated to Go by the npmgo contributors from micromark-core-commonmark 2.0.3 (dev/lib/label-start-link.js, whose
// compiled form is lib/label-start-link.js).

package micromarkcorecommonmark

import (
	symbol "github.com/gav4you/npmgo/pkgs/micromark-util-symbol"
)

// LabelStartLink is the label start (link) construct (the `[` of [a](b)). It shares LabelEnd's ResolveAll, read when
// the package is initialized, as the original reads labelEnd.resolveAll when its module is evaluated.
var LabelStartLink = &Construct{
	Name:       "labelStartLink",
	ResolveAll: LabelEnd.ResolveAll,
	Tokenize:   tokenizeLabelStartLink,
}

func tokenizeLabelStartLink(self *TokenizeContext, effects *Effects, ok, nok State) State {
	var start, after State

	// Start of label (link) start.
	//
	//	> | a [b] c
	//	      ^
	start = newState("start", func(code Code) State {
		assert(code == symbol.Codes.LeftSquareBracket, "expected `[`")
		effects.Enter(symbol.Types.LabelLink, nil)
		effects.Enter(symbol.Types.LabelMarker, nil)
		effects.Consume(code)
		effects.Exit(symbol.Types.LabelMarker)
		effects.Exit(symbol.Types.LabelLink)
		return after
	})

	after = newState("after", func(code Code) State {
		// To do: this isn’t needed in `micromark-extension-gfm-footnote`, remove.
		// Hidden footnotes hook.
		if code == symbol.Codes.Caret && self.Parser.Constructs.Has("_hiddenFootnoteSupport") {
			return nok.Fn(code)
		}
		return ok.Fn(code)
	})

	return start
}
