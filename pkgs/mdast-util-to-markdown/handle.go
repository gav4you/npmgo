// Copyright (c) Titus Wormer <tituswormer@gmail.com>. MIT License (see LICENSE).
// Translated to Go by the npmgo contributors from mdast-util-to-markdown 2.1.2 (lib/handle/*.js).

package mdastutiltomarkdown

import (
	"math"
	"regexp"

	"github.com/gav4you/npmgo/internal/js"
	"github.com/gav4you/npmgo/internal/jsop"
	"github.com/gav4you/npmgo/internal/jsvalue"
	longeststreak "github.com/gav4you/npmgo/pkgs/longest-streak"
	mdastutilphrasing "github.com/gav4you/npmgo/pkgs/mdast-util-phrasing"
)

// hardBreakHandler is the handler of break and of hardBreak (the original's defaultHandlers has the one function for
// both).
var hardBreakHandler = &Handler{Handle: hardBreak}

// DefaultHandlers are the default (CommonMark) handlers (the original's defaultHandlers): blockquote, break, code,
// definition, emphasis, hardBreak (the handler of break), heading, html, image, imageReference, inlineCode, link,
// linkReference, list, listItem, paragraph, root, strong, text and thematicBreak. ToMarkdown copies the map when it
// starts (the original's {...handlers}), so what is assigned to it is used by later calls, as an assignment to the
// original's object is (and, as any Go map, it must not be changed while another goroutine serializes).
var DefaultHandlers = Handlers{
	"blockquote":     {Handle: blockquote},
	"break":          hardBreakHandler,
	"code":           {Handle: code},
	"definition":     {Handle: definition},
	"emphasis":       {Handle: emphasis, Peek: emphasisPeek},
	"hardBreak":      hardBreakHandler,
	"heading":        {Handle: heading},
	"html":           {Handle: html, Peek: htmlPeek},
	"image":          {Handle: image, Peek: imagePeek},
	"imageReference": {Handle: imageReference, Peek: imageReferencePeek},
	"inlineCode":     {Handle: inlineCode, Peek: inlineCodePeek},
	"link":           {Handle: link, Peek: linkPeek},
	"linkReference":  {Handle: linkReference, Peek: linkReferencePeek},
	"list":           {Handle: list},
	"listItem":       {Handle: listItem},
	"paragraph":      {Handle: paragraph},
	"root":           {Handle: root},
	"strong":         {Handle: strong, Peek: strongPeek},
	"text":           {Handle: text},
	"thematicBreak":  {Handle: thematicBreak},
}

// blank is "" for a blank line, and s for another (the original's blank ? "" : s).
func blank(isBlank bool, s string) string {
	if isBlank {
		return ""
	}
	return s
}

// quoteSuffix is the suffix of the construct name of a title in quote.
func quoteSuffix(quote string) string {
	if quote == "\"" {
		return "Quote"
	}
	return "Apostrophe"
}

// safeConfig is a configuration of safe: {before, after, ...tracker.current()} (the tracking fields, which safe does
// not read, are left out) and encode.
func safeConfig(before, after string, encode ...string) *SafeConfig {
	return &SafeConfig{SafeFields: SafeFields{Before: before, After: after}, Encode: encode}
}

// ---- blockquote.js -------------------------------------------------------------------------------------------------

func blockquote(node, _ any, state *State, info *Info) any {
	exit := state.enter("blockquote", "exit")
	tracker := state.createTracker(trackFields(info))
	tracker.Move("> ")
	tracker.Shift(2)
	indentLines := state.readIndentLines()
	current := tracker.Current()
	value := indentLines(state.containerFlow(node, &current), blockquoteMap)
	exit()
	return value
}

func blockquoteMap(line any, _ int, isBlank bool) string {
	return concat(">"+blank(isBlank, " "), line)
}

// ---- break.js ------------------------------------------------------------------------------------------------------

func hardBreak(_, _ any, state *State, info *Info) any {
	for index := 0; index < len(state.Unsafe); index++ {
		// If we can’t put eols in this construct (setext headings, tables), use a
		// space instead.
		pattern := state.Unsafe[index]
		if pattern == nil {
			panic(readNull("character"))
		}
		if pattern.Character == "\n" && patternInScope(state, state.Unsafe[index]) {
			if spaceOrTab.MatchString(info.Before) {
				return ""
			}
			return " "
		}
	}

	return "\\\n"
}

// ---- code.js -------------------------------------------------------------------------------------------------------

func code(node, _ any, state *State, info *Info) any {
	marker := checkFence(state)
	var raw any = ""
	if value := get(node, "value"); truthy(value) {
		raw = value
	}
	suffix := "Tilde"
	if marker == "`" {
		suffix = "GraveAccent"
	}

	if formatCodeAsIndented(node, state) {
		exit := state.enter("codeIndented", "exit")
		value := state.indentLines(raw, codeMap)
		exit()
		return value
	}

	tracker := state.createTracker(trackFields(info))
	sequence := repeat(marker, math.Max(longeststreak.LongestStreak(raw, marker)+1, 3))
	exit := state.enter("codeFenced", "exit")
	value := tracker.Move(sequence)

	if truthy(get(node, "lang")) {
		subexit := state.enter("codeFencedLang"+suffix, "subexit")
		lang := get(node, "lang")
		value += tracker.Move(state.safe(lang, safeConfig(value, " ", "`")))
		subexit()
	}

	if truthy(get(node, "lang")) && truthy(get(node, "meta")) {
		subexit := state.enter("codeFencedMeta"+suffix, "subexit")
		value += tracker.Move(" ")
		meta := get(node, "meta")
		value += tracker.Move(state.safe(meta, safeConfig(value, "\n", "`")))
		subexit()
	}

	value += tracker.Move("\n")

	if truthy(raw) {
		value += tracker.Move(concat(raw, "\n"))
	}

	value += tracker.Move(sequence)
	exit()
	return value
}

func codeMap(line any, _ int, isBlank bool) string {
	return concat(blank(isBlank, "    "), line)
}

// ---- definition.js -------------------------------------------------------------------------------------------------

func definition(node, _ any, state *State, info *Info) any {
	quote := checkQuote(state)
	suffix := quoteSuffix(quote)
	exit := state.enter("definition", "exit")
	subexit := state.enter("label", "subexit")
	tracker := state.createTracker(trackFields(info))
	value := tracker.Move("[")
	safe := state.readSafe()
	value += tracker.Move(safe(state.associationId(node), safeConfig(value, "]")))
	value += tracker.Move("]: ")

	subexit()

	if
	// If there’s no url, or…
	!truthy(get(node, "url")) ||
		// If there are control characters or whitespace.
		controlOrSpace.MatchString(toStr(get(node, "url"))) {
		subexit = state.enter("destinationLiteral", "subexit")
		value += tracker.Move("<")
		url := get(node, "url")
		value += tracker.Move(state.safe(url, safeConfig(value, ">")))
		value += tracker.Move(">")
	} else {
		// No whitespace, raw is prettier.
		subexit = state.enter("destinationRaw", "subexit")
		url := get(node, "url")
		after := "\n"
		if truthy(get(node, "title")) {
			after = " "
		}
		value += tracker.Move(state.safe(url, safeConfig(value, after)))
	}

	subexit()

	if truthy(get(node, "title")) {
		subexit = state.enter("title"+suffix, "subexit")
		value += tracker.Move(" " + quote)
		title := get(node, "title")
		value += tracker.Move(state.safe(title, safeConfig(value, quote)))
		value += tracker.Move(quote)
		subexit()
	}

	exit()

	return value
}

// ---- emphasis.js ---------------------------------------------------------------------------------------------------

func emphasis(node, _ any, state *State, info *Info) any {
	marker := checkEmphasis(state)
	exit := state.enter("emphasis", "exit")
	tracker := state.createTracker(trackFields(info))
	before := tracker.Move(marker)

	current := tracker.Current()
	between := tracker.Move(state.containerPhrasing(node, &Info{
		SafeFields:  SafeFields{After: marker, Before: before},
		TrackFields: current,
	}))
	betweenHead := charCodeAt(between, 0)
	open := encodeInfo(charCodeAt(info.Before, length16(info.Before)-1), betweenHead, marker)

	if open.Inside {
		between = encodeCharacterReference(betweenHead) + sliceFrom(between, 1)
	}

	betweenTail := charCodeAt(between, length16(between)-1)
	close := encodeInfo(charCodeAt(info.After, 0), betweenTail, marker)

	if close.Inside {
		between = slice16(between, 0, -1) + encodeCharacterReference(betweenTail)
	}

	after := tracker.Move(marker)

	exit()

	state.AttentionEncodeSurroundingInfo = &EncodeSurrounding{After: close.Outside, Before: open.Outside}
	return before + between + after
}

func emphasisPeek(_, _ any, state *State, _ *Info) any {
	return markerOf(state, "emphasis", "*")
}

// ---- heading.js ----------------------------------------------------------------------------------------------------

func heading(node, _ any, state *State, info *Info) any {
	var depth any = 1.0
	if value := get(node, "depth"); truthy(value) {
		depth = value
	}
	rank := math.Max(math.Min(6, toNumber(depth)), 1)
	tracker := state.createTracker(trackFields(info))

	if formatHeadingAsSetext(node, state) {
		exit := state.enter("headingSetext", "exit")
		subexit := state.enter("phrasing", "subexit")
		current := tracker.Current()
		value := state.containerPhrasing(node, &Info{
			SafeFields:  SafeFields{Before: "\n", After: "\n"},
			TrackFields: current,
		})
		subexit()
		exit()

		underline := "-"
		if rank == 1 {
			underline = "="
		}
		return value +
			"\n" +
			repeat(underline,
				// The whole size…
				float64(length16(value)-
					// Minus the position of the character after the last EOL (or
					// 0 if there is none)…
					(max(lastIndexOf(value, '\r'), lastIndexOf(value, '\n'))+1)))
	}

	sequence := repeat("#", rank)
	exit := state.enter("headingAtx", "exit")
	subexit := state.enter("phrasing", "subexit")

	// Note: for proper tracking, we should reset the output positions when there
	// is no content returned, because then the space is not output.
	// Practically, in that case, there is no content, so it doesn’t matter that
	// we’ve tracked one too many characters.
	tracker.Move(sequence + " ")

	current := tracker.Current()
	value := state.containerPhrasing(node, &Info{
		SafeFields:  SafeFields{Before: "# ", After: "\n"},
		TrackFields: current,
	})

	if spaceOrTabStart.MatchString(value) {
		// To do: what effect has the character reference on tracking?
		value = encodeCharacterReference(charCodeAt(value, 0)) + sliceFrom(value, 1)
	}

	if value != "" {
		value = sequence + " " + value
	} else {
		value = sequence
	}

	if truthy(option(state, "closeAtx")) {
		value += " " + sequence
	}

	subexit()
	exit()

	return value
}

var (
	// spaceOrTab is the original's /[ \t]/.
	spaceOrTab = regexp.MustCompile(`[ \t]`)
	// spaceOrTabStart is the original's /^[\t ]/.
	spaceOrTabStart = regexp.MustCompile(`^[\t ]`)
	// spaceOrEolStart and spaceOrEolEnd are the original's /^[ \r\n]/ and /[ \r\n]$/.
	spaceOrEolStart = regexp.MustCompile(`^[ \r\n]`)
	spaceOrEolEnd   = regexp.MustCompile(`[ \r\n]$`)
	// tickEdge is the original's /^`|`$/.
	tickEdge = regexp.MustCompile("^`|`$")
)

// fenceUnsafe is the original's new RegExp('(^|[^`])' + sequence + '([^`]|$)'): sequence is grave accents, which
// are no special characters.
func fenceUnsafe(sequence string) *regexp.Regexp {
	return regexp.MustCompile("(^|[^`])" + sequence + "([^`]|$)")
}

// readNull and readUndefined are V8's TypeErrors for a read of key of null and of undefined.
func readNull(key string) *TypeError      { return js.ReadError(nil, key) }
func readUndefined(key string) *TypeError { return js.ReadError(Undefined{}, key) }

// ---- html.js -------------------------------------------------------------------------------------------------------

func html(node, _ any, _ *State, _ *Info) any {
	if value := get(node, "value"); truthy(value) {
		return value
	}
	return ""
}

func htmlPeek(_, _ any, _ *State, _ *Info) any { return "<" }

// ---- image.js ------------------------------------------------------------------------------------------------------

func image(node, _ any, state *State, info *Info) any {
	quote := checkQuote(state)
	suffix := quoteSuffix(quote)
	exit := state.enter("image", "exit")
	subexit := state.enter("label", "subexit")
	tracker := state.createTracker(trackFields(info))
	value := tracker.Move("![")
	alt := get(node, "alt")
	value += tracker.Move(state.safe(alt, safeConfig(value, "]")))
	value += tracker.Move("](")

	subexit()

	if
	// If there’s no url but there is a title…
	(!truthy(get(node, "url")) && truthy(get(node, "title"))) ||
		// If there are control characters or whitespace.
		controlOrSpace.MatchString(toStr(get(node, "url"))) {
		subexit = state.enter("destinationLiteral", "subexit")
		value += tracker.Move("<")
		url := get(node, "url")
		value += tracker.Move(state.safe(url, safeConfig(value, ">")))
		value += tracker.Move(">")
	} else {
		// No whitespace, raw is prettier.
		subexit = state.enter("destinationRaw", "subexit")
		url := get(node, "url")
		after := ")"
		if truthy(get(node, "title")) {
			after = " "
		}
		value += tracker.Move(state.safe(url, safeConfig(value, after)))
	}

	subexit()

	if truthy(get(node, "title")) {
		subexit = state.enter("title"+suffix, "subexit")
		value += tracker.Move(" " + quote)
		title := get(node, "title")
		value += tracker.Move(state.safe(title, safeConfig(value, quote)))
		value += tracker.Move(quote)
		subexit()
	}

	value += tracker.Move(")")
	exit()

	return value
}

func imagePeek(_, _ any, _ *State, _ *Info) any { return "!" }

// ---- image-reference.js --------------------------------------------------------------------------------------------

func imageReference(node, _ any, state *State, info *Info) any {
	typ := get(node, "referenceType")
	exit := state.enter("imageReference", "exit")
	subexit := state.enter("label", "subexit")
	tracker := state.createTracker(trackFields(info))
	value := tracker.Move("![")
	nodeAlt := get(node, "alt")
	alt := state.safe(nodeAlt, safeConfig(value, "]"))
	value += tracker.Move(alt + "][")

	subexit()
	// Hide the fact that we’re in phrasing, because escapes don’t work.
	stack := state.Stack
	state.Stack = &[]ConstructName{}
	subexit = state.enter("reference", "subexit")
	// Note: for proper tracking, we should reset the output positions when we end
	// up making a `shortcut` reference, because then there is no brace output.
	// Practically, in that case, there is no content, so it doesn’t matter that
	// we’ve tracked one too many characters.
	safe := state.readSafe()
	reference := safe(state.associationId(node), safeConfig(value, "]"))
	subexit()
	state.Stack = stack
	exit()

	if same(typ, "full") || alt == "" || !sameString(alt, reference) {
		value += tracker.Move(reference + "]")
	} else if same(typ, "shortcut") {
		// Remove the unwanted `[`.
		value = slice16(value, 0, -1)
	} else {
		value += tracker.Move("]")
	}

	return value
}

func imageReferencePeek(_, _ any, _ *State, _ *Info) any { return "!" }

// ---- inline-code.js ------------------------------------------------------------------------------------------------

func inlineCode(node, _ any, state *State, _ *Info) any {
	var value any = ""
	if v := get(node, "value"); truthy(v) {
		value = v
	}
	sequence := "`"

	// If there is a single grave accent on its own in the code, use a fence of
	// two.
	// If there are two in a row, use one.
	for fenceUnsafe(sequence).MatchString(toStr(value)) {
		sequence += "`"
	}

	// If this is not just spaces or eols (tabs don’t count), and either the
	// first or last character are a space, eol, or tick, then pad with spaces.
	if notSpaceOrEol.MatchString(toStr(value)) &&
		((spaceOrEolStart.MatchString(toStr(value)) && spaceOrEolEnd.MatchString(toStr(value))) ||
			tickEdge.MatchString(toStr(value))) {
		value = concat(" ", value, " ")
	}

	// We have a potential problem: certain characters after eols could result in
	// blocks being seen.
	// For example, if someone injected the string `'\n# b'`, then that would
	// result in an ATX heading.
	// We can’t escape characters in `inlineCode`, but because eols are
	// transformed to spaces when going from markdown to HTML anyway, we can swap
	// them out.
	for index := 0; index < len(state.Unsafe); index++ {
		pattern := state.Unsafe[index]
		expression := state.compilePattern(pattern)

		// Only look for `atBreak`s.
		// Btw: note that `atBreak` patterns will always start the regex at LF or
		// CR.
		if pattern == nil {
			// A CompilePattern of the caller's that takes a null pattern: the original reads its atBreak.
			panic(readNull("atBreak"))
		}
		if !pattern.AtBreak {
			continue
		}

		lastIndex := 0
		for {
			var m *match
			m, lastIndex = exec(expression, toStr(value), lastIndex)
			if m == nil {
				break
			}
			position := m.index

			// Support CRLF (patterns only look for one of the characters).
			if same(charCodeAtOf(value, position), 10.0) /* `\n` */ &&
				same(charCodeAtOf(value, position-1), 13.0) /* `\r` */ {
				position--
			}

			value = add(add(sliceOf(value, "value.slice", 0, position), " "), sliceOf(value, "value.slice", m.index+1))
		}
	}

	return concat(sequence, value, sequence)
}

// charCodeAtOf is value.charCodeAt(index): a string's unit; for anything else, charCodeAt read and called as
// JavaScript calls it (V8's TypeError when it is no function, "value.charCodeAt is not a function").
func charCodeAtOf(value any, index int) any {
	if s, ok := value.(string); ok {
		return charCodeAt(s, index)
	}
	method := get(value, "charCodeAt")
	return jsop.Call(method, value, "value.charCodeAt", float64(index))
}

func inlineCodePeek(_, _ any, _ *State, _ *Info) any { return "`" }

// ---- link.js -------------------------------------------------------------------------------------------------------

func link(node, _ any, state *State, info *Info) any {
	quote := checkQuote(state)
	suffix := quoteSuffix(quote)
	tracker := state.createTracker(trackFields(info))

	if formatLinkAsAutolink(node, state) {
		// Hide the fact that we’re in phrasing, because escapes don’t work.
		stack := state.Stack
		state.Stack = &[]ConstructName{}
		exit := state.enter("autolink", "exit")
		value := tracker.Move("<")
		current := tracker.Current()
		value += tracker.Move(state.containerPhrasing(node, &Info{
			SafeFields:  SafeFields{Before: value, After: ">"},
			TrackFields: current,
		}))
		value += tracker.Move(">")
		exit()
		state.Stack = stack
		return value
	}

	exit := state.enter("link", "exit")
	subexit := state.enter("label", "subexit")
	value := tracker.Move("[")
	current := tracker.Current()
	value += tracker.Move(state.containerPhrasing(node, &Info{
		SafeFields:  SafeFields{Before: value, After: "]("},
		TrackFields: current,
	}))
	value += tracker.Move("](")
	subexit()

	if
	// If there’s no url but there is a title…
	(!truthy(get(node, "url")) && truthy(get(node, "title"))) ||
		// If there are control characters or whitespace.
		controlOrSpace.MatchString(toStr(get(node, "url"))) {
		subexit = state.enter("destinationLiteral", "subexit")
		value += tracker.Move("<")
		url := get(node, "url")
		value += tracker.Move(state.safe(url, safeConfig(value, ">")))
		value += tracker.Move(">")
	} else {
		// No whitespace, raw is prettier.
		subexit = state.enter("destinationRaw", "subexit")
		url := get(node, "url")
		after := ")"
		if truthy(get(node, "title")) {
			after = " "
		}
		value += tracker.Move(state.safe(url, safeConfig(value, after)))
	}

	subexit()

	if truthy(get(node, "title")) {
		subexit = state.enter("title"+suffix, "subexit")
		value += tracker.Move(" " + quote)
		title := get(node, "title")
		value += tracker.Move(state.safe(title, safeConfig(value, quote)))
		value += tracker.Move(quote)
		subexit()
	}

	value += tracker.Move(")")

	exit()
	return value
}

func linkPeek(node, _ any, state *State, _ *Info) any {
	if formatLinkAsAutolink(node, state) {
		return "<"
	}
	return "["
}

// ---- link-reference.js ---------------------------------------------------------------------------------------------

func linkReference(node, _ any, state *State, info *Info) any {
	typ := get(node, "referenceType")
	exit := state.enter("linkReference", "exit")
	subexit := state.enter("label", "subexit")
	tracker := state.createTracker(trackFields(info))
	value := tracker.Move("[")
	current := tracker.Current()
	text := state.containerPhrasing(node, &Info{
		SafeFields:  SafeFields{Before: value, After: "]"},
		TrackFields: current,
	})
	value += tracker.Move(text + "][")

	subexit()
	// Hide the fact that we’re in phrasing, because escapes don’t work.
	stack := state.Stack
	state.Stack = &[]ConstructName{}
	subexit = state.enter("reference", "subexit")
	// Note: for proper tracking, we should reset the output positions when we end
	// up making a `shortcut` reference, because then there is no brace output.
	// Practically, in that case, there is no content, so it doesn’t matter that
	// we’ve tracked one too many characters.
	safe := state.readSafe()
	reference := safe(state.associationId(node), safeConfig(value, "]"))
	subexit()
	state.Stack = stack
	exit()

	if same(typ, "full") || text == "" || !sameString(text, reference) {
		value += tracker.Move(reference + "]")
	} else if same(typ, "shortcut") {
		// Remove the unwanted `[`.
		value = slice16(value, 0, -1)
	} else {
		value += tracker.Move("]")
	}

	return value
}

func linkReferencePeek(_, _ any, _ *State, _ *Info) any { return "[" }

// ---- list.js -------------------------------------------------------------------------------------------------------

func list(node, parent any, state *State, info *Info) any {
	exit := state.enter("list", "exit")
	bulletCurrent := state.BulletCurrent
	var bullet string
	if truthy(get(node, "ordered")) {
		bullet = checkBulletOrdered(state)
	} else {
		bullet = checkBullet(state)
	}
	var bulletOther string
	if truthy(get(node, "ordered")) {
		if bullet == "." {
			bulletOther = ")"
		} else {
			bulletOther = "."
		}
	} else {
		bulletOther = checkBulletOther(state)
	}
	useDifferentMarker := false
	if truthy(parent) && state.BulletLastUsed != "" {
		useDifferentMarker = bullet == state.BulletLastUsed
	}

	if !truthy(get(node, "ordered")) {
		var firstListItem any = Undefined{}
		if truthy(get(node, "children")) {
			firstListItem = get(get(node, "children"), "0")
		}

		// If there’s an empty first list item directly in two list items,
		// we have to use a different bullet:
		//
		// ```markdown
		// * - *
		// ```
		//
		// …because otherwise it would become one big thematic break.
		if
		// Bullet could be used as a thematic break marker:
		(bullet == "*" || bullet == "-") &&
			// Empty first list item:
			truthy(firstListItem) &&
			(!truthy(get(firstListItem, "children")) || !truthy(get(get(firstListItem, "children"), "0"))) &&
			// Directly in two other list items:
			stackAt(state, 1) == "list" &&
			stackAt(state, 2) == "listItem" &&
			stackAt(state, 3) == "list" &&
			stackAt(state, 4) == "listItem" &&
			// That are each the first child.
			indexStackAt(state, 1) == 0 &&
			indexStackAt(state, 2) == 0 &&
			indexStackAt(state, 3) == 0 {
			useDifferentMarker = true
		}

		// If there’s a thematic break at the start of the first list item,
		// we have to use a different bullet:
		//
		// ```markdown
		// * ---
		// ```
		//
		// …because otherwise it would become one big thematic break.
		if checkRule(state) == bullet && truthy(firstListItem) {
			for index := 0; jsop.Less(float64(index), get(get(node, "children"), "length")); index++ {
				item := get(get(node, "children"), itoa(index))

				if truthy(item) &&
					same(get(item, "type"), "listItem") &&
					truthy(get(item, "children")) &&
					truthy(get(get(item, "children"), "0")) &&
					same(get(get(get(item, "children"), "0"), "type"), "thematicBreak") {
					useDifferentMarker = true
					break
				}
			}
		}
	}

	if useDifferentMarker {
		bullet = bulletOther
	}

	state.BulletCurrent = bullet
	value := state.containerFlow(node, trackFields(info))
	state.BulletLastUsed = bullet
	state.BulletCurrent = bulletCurrent
	exit()
	return value
}

// stackAt is state.stack[state.stack.length - n]: "" (undefined) before the first.
func stackAt(state *State, n int) string {
	stack := state.stack("length")
	if i := len(stack) - n; i >= 0 {
		return stack[i]
	}
	return ""
}

// indexStackAt is state.indexStack[state.indexStack.length - n]: -1 (undefined, which is not 0) before the first.
func indexStackAt(state *State, n int) int {
	if state.IndexStack == nil {
		panic(readUndefined("length"))
	}
	if i := len(*state.IndexStack) - n; i >= 0 {
		return (*state.IndexStack)[i]
	}
	return -1
}

// ---- list-item.js --------------------------------------------------------------------------------------------------

func listItem(node, parent any, state *State, info *Info) any {
	listItemIndent := checkListItemIndent(state)
	bullet := state.BulletCurrent
	if bullet == "" {
		bullet = checkBullet(state)
	}

	// Add the marker value for ordered lists.
	if truthy(parent) && same(get(parent, "type"), "list") && truthy(get(parent, "ordered")) {
		var start any = 1.0
		if jsvalue.TypeOf(get(parent, "start")) == "number" && jsop.Greater(get(parent, "start"), -1.0) {
			start = get(parent, "start")
		}
		var increment any = 0.0
		if !same(option(state, "incrementListMarker"), false) {
			increment = jsop.IndexOf(get(parent, "children"), "parent.children.indexOf", node)
		}
		bullet = concat(add(start, increment), bullet)
	}

	size := length16(bullet) + 1

	if listItemIndent == "tab" ||
		(listItemIndent == "mixed" &&
			((truthy(parent) && same(get(parent, "type"), "list") && truthy(get(parent, "spread"))) ||
				truthy(get(node, "spread")))) {
		size = int(math.Ceil(float64(size)/4)) * 4
	}

	tracker := state.createTracker(trackFields(info))
	tracker.Move(bullet + repeat(" ", float64(size-length16(bullet))))
	tracker.Shift(size)
	exit := state.enter("listItem", "exit")
	indentLines := state.readIndentLines()
	current := tracker.Current()
	value := indentLines(state.containerFlow(node, &current), func(line any, index int, isBlank bool) string {
		if index != 0 {
			return concat(blank(isBlank, repeat(" ", float64(size))), line)
		}

		if isBlank {
			return concat(bullet, line)
		}
		return concat(bullet+repeat(" ", float64(size-length16(bullet))), line)
	})
	exit()

	return value
}

// ---- paragraph.js --------------------------------------------------------------------------------------------------

func paragraph(node, _ any, state *State, info *Info) any {
	exit := state.enter("paragraph", "exit")
	subexit := state.enter("phrasing", "subexit")
	value := state.containerPhrasing(node, info)
	subexit()
	exit()
	return value
}

// ---- root.js -------------------------------------------------------------------------------------------------------

func root(node, _ any, state *State, info *Info) any {
	// Note: `html` nodes are ambiguous.
	hasPhrasing := some(get(node, "children"), "node.children.some", func(d any) any {
		return mdastutilphrasing.Phrasing.Call(d, Undefined{}, Undefined{})
	})

	if truthy(hasPhrasing) {
		if state.ContainerPhrasing == nil {
			panic(readUndefined("call"))
		}
		return state.ContainerPhrasing(node, info)
	}
	if state.ContainerFlow == nil {
		panic(readUndefined("call"))
	}
	return state.ContainerFlow(node, trackFields(info))
}

// some is list.some(callback): Array.prototype.some over an array (the length read once, each element in turn until
// the callback gives a truthy value), the typed arrays' over a []byte; for anything else, some read and called as
// JavaScript calls it (V8's TypeError when it is no function: expr names it), with the callback as a function of the
// model. The result is what the method returns.
func some(list any, expr string, callback func(any) any) any {
	if b, ok := list.([]byte); ok {
		for _, x := range b {
			if truthy(callback(float64(x))) {
				return true
			}
		}
		return false
	}
	if jsvalue.IsArray(list) {
		for _, item := range jsvalue.Items(list) {
			if truthy(callback(item)) {
				return true
			}
		}
		return false
	}
	method := get(list, "some")
	return jsop.Call(method, list, expr, callback)
}

// ---- strong.js -----------------------------------------------------------------------------------------------------

func strong(node, _ any, state *State, info *Info) any {
	marker := checkStrong(state)
	exit := state.enter("strong", "exit")
	tracker := state.createTracker(trackFields(info))
	before := tracker.Move(marker + marker)

	current := tracker.Current()
	between := tracker.Move(state.containerPhrasing(node, &Info{
		SafeFields:  SafeFields{After: marker, Before: before},
		TrackFields: current,
	}))
	betweenHead := charCodeAt(between, 0)
	open := encodeInfo(charCodeAt(info.Before, length16(info.Before)-1), betweenHead, marker)

	if open.Inside {
		between = encodeCharacterReference(betweenHead) + sliceFrom(between, 1)
	}

	betweenTail := charCodeAt(between, length16(between)-1)
	close := encodeInfo(charCodeAt(info.After, 0), betweenTail, marker)

	if close.Inside {
		between = slice16(between, 0, -1) + encodeCharacterReference(betweenTail)
	}

	after := tracker.Move(marker + marker)

	exit()

	state.AttentionEncodeSurroundingInfo = &EncodeSurrounding{After: close.Outside, Before: open.Outside}
	return before + between + after
}

func strongPeek(_, _ any, state *State, _ *Info) any {
	return markerOf(state, "strong", "*")
}

// ---- text.js -------------------------------------------------------------------------------------------------------

func text(node, _ any, state *State, info *Info) any {
	value := get(node, "value")
	return state.safe(value, &SafeConfig{SafeFields: info.SafeFields})
}

// ---- thematic-break.js ---------------------------------------------------------------------------------------------

func thematicBreak(_, _ any, state *State, _ *Info) any {
	unit := checkRule(state)
	if truthy(option(state, "ruleSpaces")) {
		unit += " "
	}
	value := repeat(unit, checkRuleRepetition(state))

	if truthy(option(state, "ruleSpaces")) {
		return slice16(value, 0, -1)
	}
	return value
}
