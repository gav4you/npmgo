// Copyright (c) Titus Wormer <tituswormer@gmail.com>. MIT License (see LICENSE).
// Translated to Go by the npmgo contributors from micromark 4.0.2 (dev/lib/postprocess.js, whose compiled form is
// lib/postprocess.js).

package micromark

import (
	micromarkutilsubtokenize "github.com/gav4you/npmgo/pkgs/micromark-util-subtokenize"
)

// Postprocess tokenizes the content embedded in events (content, text, strings), until there is none left, changing
// events, which it returns.
func Postprocess(events *[]*Event) *[]*Event {
	for !micromarkutilsubtokenize.Subtokenize(events) {
		// Empty
	}

	return events
}
