// Copyright (c) Titus Wormer <tituswormer@gmail.com>. MIT License (see LICENSE).
// Translated to Go by the npmgo contributors from mdast-util-to-markdown 2.1.2 (lib/util/*.js).

package mdastutiltomarkdown

import (
	"math"
	"regexp"
	"sort"
	"strconv"
	"strings"
	"sync"

	"github.com/gav4you/npmgo/internal/js"
	"github.com/gav4you/npmgo/internal/jsop"
	"github.com/gav4you/npmgo/internal/jsvalue"
	decodenamedcharacterreference "github.com/gav4you/npmgo/pkgs/decode-named-character-reference"
	mdastutiltostring "github.com/gav4you/npmgo/pkgs/mdast-util-to-string"
	micromarkutilclassifycharacter "github.com/gav4you/npmgo/pkgs/micromark-util-classify-character"
	micromarkutildecodenumericcharacterreference "github.com/gav4you/npmgo/pkgs/micromark-util-decode-numeric-character-reference"
	micromarkutildecodestring "github.com/gav4you/npmgo/pkgs/micromark-util-decode-string"
	symbol "github.com/gav4you/npmgo/pkgs/micromark-util-symbol"
	micromarkutiltypes "github.com/gav4you/npmgo/pkgs/micromark-util-types"
	unistutilvisit "github.com/gav4you/npmgo/pkgs/unist-util-visit"
)

// ---- the state's functions, called through the state as the original calls state.x(...) ------------------------------

// handle is state.handle(node, parent, state, info): the state's zwitch, called as a method of the state.
func (s *State) handle(node, parent any, info *Info) any {
	if s.Handle == nil {
		panic(jsTypeError("state.handle is not a function"))
	}
	return s.Handle.CallThis(s, node, parent, s, info)
}

// enter is state.enter(name); the function it returns is the exit, whose variable is named name in the original (for
// V8's TypeError when the exit a handler's own Enter returned is no function).
func (s *State) enter(construct ConstructName, name string) func() {
	if s.Enter == nil {
		panic(jsTypeError("state.enter is not a function"))
	}
	exit := s.Enter(construct)
	return func() {
		if exit == nil {
			panic(jsTypeError(name + " is not a function"))
		}
		exit()
	}
}

// createTracker is state.createTracker(info).
func (s *State) createTracker(info *TrackFields) *Tracker {
	if s.CreateTracker == nil {
		panic(jsTypeError("state.createTracker is not a function"))
	}
	return s.CreateTracker(info)
}

// containerFlow is state.containerFlow(parent, info).
func (s *State) containerFlow(parent any, info *TrackFields) string {
	if s.ContainerFlow == nil {
		panic(jsTypeError("state.containerFlow is not a function"))
	}
	return s.ContainerFlow(parent, info)
}

// containerPhrasing is state.containerPhrasing(parent, info).
func (s *State) containerPhrasing(parent any, info *Info) string {
	if s.ContainerPhrasing == nil {
		panic(jsTypeError("state.containerPhrasing is not a function"))
	}
	return s.ContainerPhrasing(parent, info)
}

// indentLines is state.indentLines(value, map).
func (s *State) indentLines(value any, mapFn Map) string {
	if s.IndentLines == nil {
		panic(jsTypeError("state.indentLines is not a function"))
	}
	return s.IndentLines(value, mapFn)
}

// readIndentLines is state.indentLines read where the original reads it in state.indentLines(state.containerFlow(...),
// map): before the arguments are evaluated, so that a handler of a child that replaces it does not change this call.
// The function it gives panics with V8's TypeError, after the arguments, when it was nil.
func (s *State) readIndentLines() func(any, Map) string {
	fn := s.IndentLines
	return func(value any, mapFn Map) string {
		if fn == nil {
			panic(jsTypeError("state.indentLines is not a function"))
		}
		return fn(value, mapFn)
	}
}

// safe is state.safe(input, config).
func (s *State) safe(input any, config *SafeConfig) string {
	if s.Safe == nil {
		panic(jsTypeError("state.safe is not a function"))
	}
	return s.Safe(input, config)
}

// readSafe is state.safe read where the original reads it in state.safe(state.associationId(node), ...): before the
// association is called, so that an associationId that replaces it does not change this call. The function it gives
// panics with V8's TypeError, after the arguments, when it was nil.
func (s *State) readSafe() func(any, *SafeConfig) string {
	fn := s.Safe
	return func(input any, config *SafeConfig) string {
		if fn == nil {
			panic(jsTypeError("state.safe is not a function"))
		}
		return fn(input, config)
	}
}

// associationId is state.associationId(node).
func (s *State) associationId(node any) any {
	if s.AssociationId == nil {
		panic(jsTypeError("state.associationId is not a function"))
	}
	return s.AssociationId(node)
}

// compilePattern is state.compilePattern(pattern).
func (s *State) compilePattern(pattern *Unsafe) *regexp.Regexp {
	if s.CompilePattern == nil {
		panic(jsTypeError("state.compilePattern is not a function"))
	}
	return s.CompilePattern(pattern)
}

// stack is state.stack, read for its key next (V8's TypeError when a handler set it to nil, the original's
// undefined).
func (s *State) stack(key string) []ConstructName {
	if s.Stack == nil {
		panic(js.ReadError(Undefined{}, key))
	}
	return *s.Stack
}

// trackFields is info as the tracking info the original passes on (the same object): nil for nil.
func trackFields(info *Info) *TrackFields {
	if info == nil {
		return nil
	}
	return &info.TrackFields
}

// ---- association.js ------------------------------------------------------------------------------------------------

// association gets an identifier from an association to match it to others.
//
// Associations are nodes that match to something else through an ID: <https://github.com/syntax-tree/mdast#association>.
//
// The `label` of an association is the string value: character escapes and references work, and casing is intact. The
// `identifier` is used to match one association to another: controversially, character escapes and references don't
// work in this matching: `&copy;` does not match `©`, and `\+` does not match `+`.
//
// But casing is ignored (and whitespace) is trimmed and collapsed: ` A\nb` matches `a b`. So, we do prefer the label
// when figuring out how we're going to serialize: it has whitespace, casing, and we can ignore most useless character
// escapes and all character references.
func association(node any) any {
	if truthy(get(node, "label")) || !truthy(get(node, "identifier")) {
		if label := get(node, "label"); truthy(label) {
			return label
		}
		return ""
	}

	return decodeString(get(node, "identifier"))
}

// decodeString is micromark-util-decode-string's decodeString(value): value.replace(characterEscapeOrReference,
// decode). A value that is no string has its own replace read and called, with a RegExp of the original's expression
// and a decode function, as JavaScript calls it (V8's TypeError when it is no function: "value.replace is not a
// function").
func decodeString(value any) any {
	if s, ok := value.(string); ok {
		return micromarkutildecodestring.DecodeString(s)
	}
	method := get(value, "replace")
	return jsop.Call(method, value, "value.replace",
		&jsvalue.RegExp{Source: "\\\\([!-/:-@[-`{-~])|&(#(?:\\d{1,7}|x[\\da-f]{1,6})|[\\da-z]{1,31});", Flags: "gi"},
		decodeReplacement)
}

// decodeReplacement is micromark-util-decode-string's decode($0, $1, $2), as a function that a replace function of a
// value of the tree can call: the escaped character $1 when it is truthy, otherwise the character reference $2
// decoded (numeric or named) or the match $0. $2 is made a string as JavaScript makes the receiver of its methods
// one... only a string has them: anything else panics with V8's TypeError.
func decodeReplacement(args ...any) any {
	arg := func(i int) any {
		if i < len(args) {
			return args[i]
		}
		return Undefined{}
	}
	if truthy(arg(1)) {
		return arg(1)
	}
	reference, ok := arg(2).(string)
	if !ok {
		get(arg(2), "charCodeAt")
		panic(jsTypeError("$2.charCodeAt is not a function"))
	}
	head := micromarkutiltypes.Num(charCodeAt(reference, 0))
	if head == symbol.Codes.NumberSign {
		head := micromarkutiltypes.Num(charCodeAt(reference, 1))
		hex := head == symbol.Codes.LowercaseX || head == symbol.Codes.UppercaseX
		if hex {
			return micromarkutildecodenumericcharacterreference.DecodeNumericCharacterReference(sliceFrom(reference, 2),
				symbol.Constants.NumericBaseHexadecimal)
		}
		return micromarkutildecodenumericcharacterreference.DecodeNumericCharacterReference(sliceFrom(reference, 1),
			symbol.Constants.NumericBaseDecimal)
	}
	if characters, ok := decodenamedcharacterreference.DecodeNamedCharacterReference(reference); ok && characters != "" {
		return characters
	}
	return arg(0)
}

// ---- check-*.js ----------------------------------------------------------------------------------------------------

// markerOf is `state.options[key] || fallback`.
func markerOf(state *State, key string, fallback string) any {
	if value := option(state, key); truthy(value) {
		return value
	}
	return fallback
}

// oneOf reports whether value is (===) one of the markers.
func oneOf(value any, markers ...string) bool {
	for _, m := range markers {
		if same(value, m) {
			return true
		}
	}
	return false
}

func checkBullet(state *State) string {
	marker := markerOf(state, "bullet", "*")
	if !oneOf(marker, "*", "+", "-") {
		panic(&Error{Message: concat("Cannot serialize items with `", marker,
			"` for `options.bullet`, expected `*`, `+`, or `-`")})
	}
	return marker.(string)
}

func checkBulletOrdered(state *State) string {
	marker := markerOf(state, "bulletOrdered", ".")
	if !oneOf(marker, ".", ")") {
		panic(&Error{Message: concat("Cannot serialize items with `", marker,
			"` for `options.bulletOrdered`, expected `.` or `)`")})
	}
	return marker.(string)
}

func checkBulletOther(state *State) string {
	bullet := checkBullet(state)
	bulletOther := option(state, "bulletOther")

	if !truthy(bulletOther) {
		if bullet == "*" {
			return "-"
		}
		return "*"
	}

	if !oneOf(bulletOther, "*", "+", "-") {
		panic(&Error{Message: concat("Cannot serialize items with `", bulletOther,
			"` for `options.bulletOther`, expected `*`, `+`, or `-`")})
	}

	if same(bulletOther, bullet) {
		panic(&Error{Message: concat("Expected `bullet` (`", bullet, "`) and `bulletOther` (`", bulletOther,
			"`) to be different")})
	}

	return bulletOther.(string)
}

func checkEmphasis(state *State) string {
	marker := markerOf(state, "emphasis", "*")
	if !oneOf(marker, "*", "_") {
		panic(&Error{Message: concat("Cannot serialize emphasis with `", marker,
			"` for `options.emphasis`, expected `*`, or `_`")})
	}
	return marker.(string)
}

func checkFence(state *State) string {
	marker := markerOf(state, "fence", "`")
	if !oneOf(marker, "`", "~") {
		panic(&Error{Message: concat("Cannot serialize code with `", marker,
			"` for `options.fence`, expected `` ` `` or `~`")})
	}
	return marker.(string)
}

func checkListItemIndent(state *State) string {
	style := markerOf(state, "listItemIndent", "one")
	if !oneOf(style, "tab", "one", "mixed") {
		panic(&Error{Message: concat("Cannot serialize items with `", style,
			"` for `options.listItemIndent`, expected `tab`, `one`, or `mixed`")})
	}
	return style.(string)
}

func checkQuote(state *State) string {
	marker := markerOf(state, "quote", "\"")
	if !oneOf(marker, "\"", "'") {
		panic(&Error{Message: concat("Cannot serialize title with `", marker,
			"` for `options.quote`, expected `\"`, or `'`")})
	}
	return marker.(string)
}

// checkRuleRepetition returns `state.options.ruleRepetition || 3` (any value that is not less than 3).
func checkRuleRepetition(state *State) any {
	var repetition any = 3.0
	if value := option(state, "ruleRepetition"); truthy(value) {
		repetition = value
	}
	if jsop.Less(repetition, 3.0) {
		panic(&Error{Message: concat("Cannot serialize rules with repetition `", repetition,
			"` for `options.ruleRepetition`, expected `3` or more")})
	}
	return repetition
}

func checkRule(state *State) string {
	marker := markerOf(state, "rule", "*")
	if !oneOf(marker, "*", "-", "_") {
		panic(&Error{Message: concat("Cannot serialize rules with `", marker,
			"` for `options.rule`, expected `*`, `-`, or `_`")})
	}
	return marker.(string)
}

func checkStrong(state *State) string {
	marker := markerOf(state, "strong", "*")
	if !oneOf(marker, "*", "_") {
		panic(&Error{Message: concat("Cannot serialize strong with `", marker,
			"` for `options.strong`, expected `*`, or `_`")})
	}
	return marker.(string)
}

// ---- compile-pattern.js --------------------------------------------------------------------------------------------

// regexSpecial is the original's /[|\\{}()[\]^$+*?.-]/: the characters that are escaped in the expression.
const regexSpecial = "|\\{}()[]^$+*?.-"

// compilePattern compiles an unsafe pattern to a regular expression, once: the expression is kept as the pattern's
// Compiled. Its source is the original's: `([\r\n][\t ]*` when the pattern is at a break, `(?:before)` when it has a
// truthy before, and `)` when either is there, then the character, escaped by a backslash when the original escapes
// it, then `(?:after)` when it has a truthy after. The source is Go regexp syntax (RE2), which for the default
// patterns means what the original's means in JavaScript; a source that RE2 rejects panics with a *SyntaxError, whose
// message is not V8's (and V8 takes sources that RE2 rejects, such as lookarounds).
//
// Calls on several goroutines can share a pattern (an extension's options are made once): the expression that the
// pattern keeps is read and written under a lock (see kept and keep), and a pattern that two calls compile at once
// keeps the expression of the first.
func compilePattern(pattern *Unsafe) *regexp.Regexp {
	if pattern == nil {
		panic(js.ReadError(nil, "_compiled"))
	}
	compiled := kept(pattern)
	if compiled == nil {
		before := ""
		if pattern.AtBreak {
			before += "[\\r\\n][\\t ]*"
		}
		if truthy(pattern.Before) {
			before += concat("(?:", pattern.Before, ")")
		}

		source := ""
		if before != "" {
			source += "(" + before + ")"
		}
		if strings.ContainsAny(pattern.Character, regexSpecial) {
			source += "\\"
		}
		source += pattern.Character
		if truthy(pattern.After) {
			source += concat("(?:", pattern.After, ")")
		}

		expression, err := regexp.Compile(source)
		if err != nil {
			panic(&SyntaxError{Message: "Invalid regular expression: /" + source + "/g: " + err.Error()})
		}
		compiled = keep(pattern, expression)
	}

	return compiled
}

// compiling guards the expression that a pattern keeps (its Compiled), which is the one thing of the options that
// ToMarkdown writes: without it, two calls that share a pattern and need it for the first time at once would race. A
// program that reads or writes a pattern's Compiled itself while calls run is not guarded.
var compiling sync.Mutex

// kept is the expression that pattern keeps: nil when it has none yet.
func kept(pattern *Unsafe) *regexp.Regexp {
	compiling.Lock()
	defer compiling.Unlock()
	return pattern.Compiled
}

// keep makes expression the one that pattern keeps, unless another call kept one in the meantime, and gives the one
// that is kept.
func keep(pattern *Unsafe, expression *regexp.Regexp) *regexp.Regexp {
	compiling.Lock()
	defer compiling.Unlock()
	if pattern.Compiled == nil {
		pattern.Compiled = expression
	}
	return pattern.Compiled
}

// match is a match of an expression, as the original's exec gives it: its index and its end, and the length of its
// first group, in UTF-16 code units of the string (-1 for a group that did not take part or is not there).
type match struct {
	index, end int
	glen       int
}

// exec is expression.exec(value) of an expression the original uses as a global one, from lastIndex (UTF-16 code
// units): the first match at or after it, and the lastIndex after it (0 when there is none). The search is made on the
// text from lastIndex on: an assertion of a caller's expression at its start (^, \b) does not see what is before it.
//
// A lastIndex between the two halves of an astral character (inline code's value gets shorter under the expression's
// lastIndex) searches from after the character, where the original searches from its second half: no expression that
// compilePattern makes for a pattern at a break, the only ones inline code searches with, starts with it. Go's regexp
// is given U+FFFD for each lone surrogate (see searchable).
func exec(expression *regexp.Regexp, value string, lastIndex int) (*match, int) {
	if lastIndex > length16(value) {
		return nil, 0
	}
	from := byteOffset(value, lastIndex)
	text := value[from:]
	// The index of the first unit searched: lastIndex, or one more when that is inside an astral character.
	base := length16(value[:from])
	m := expression.FindStringSubmatchIndex(searchable(text))
	if m == nil {
		return nil, 0
	}
	start := base + unitOffset(text, m[0])
	end := base + unitOffset(text, m[1])
	result := &match{index: start, end: end, glen: -1}
	if len(m) >= 4 && m[2] >= 0 {
		result.glen = length16(text[m[2]:m[3]])
	}
	return result, end
}

// searchable is s as Go's regexp is given it. The regexp reads the generalized UTF-8 of a lone surrogate as three
// bytes that are no UTF-8, three characters, where the original's expression sees one unit: a negated class, a dot, \S,
// \W or \D of a caller's expression would match one byte of it, and the offsets of the match would be inside the
// unit. So each lone surrogate is given as U+FFFD, which is three bytes too, EF BF BD (the offsets of a match are those
// of s), and which such an expression matches as JavaScript's matches a lone surrogate (a limit: so does an expression
// that names U+FFFD itself, which JavaScript's does not match with a surrogate). The halves of a pair side by side are
// two units, as they are to an expression of JavaScript's without the u flag.
func searchable(s string) string {
	if !strings.Contains(s, "\xed") {
		return s
	}
	var b []byte
	for i := 0; i+2 < len(s); i++ {
		if _, ok := surrogateAt(s, i); ok {
			if b == nil {
				b = []byte(s)
			}
			b[i], b[i+1], b[i+2] = 0xEF, 0xBF, 0xBD
			i += 2
		}
	}
	if b == nil {
		return s
	}
	return string(b)
}

// ---- container-flow.js ---------------------------------------------------------------------------------------------

// containerFlow serializes the children of a parent that contains flow children: they are joined by (blank) lines,
// as the join functions say (between).
func containerFlow(parent any, state *State, info *TrackFields) string {
	state.depth++
	defer func() { state.depth-- }()
	if state.depth > MaxDepth {
		panic(&RangeError{Message: "Maximum call stack size exceeded"})
	}

	indexStack := state.IndexStack
	children := get(parent, "children")
	if !truthy(children) {
		children = jsvalue.NewArray()
	}
	tracker := state.createTracker(info)
	results := []string{}
	index := -1

	pushIndex(indexStack, -1)

	for index++; jsop.Less(float64(index), get(children, "length")); index++ {
		child := get(children, itoa(index))

		setLastIndex(indexStack, index)

		current := tracker.Current()
		results = append(results, tracker.Move(state.handle(child, parent, &Info{
			SafeFields:  SafeFields{Before: "\n", After: "\n"},
			TrackFields: current,
		})))

		if !same(get(child, "type"), "list") {
			state.BulletLastUsed = ""
		}

		if jsop.Less(float64(index), minus(get(children, "length"), 1)) {
			results = append(results, tracker.Move(between(child, get(children, itoa(index+1)), parent, state)))
		}
	}

	popIndex(indexStack)

	return strings.Join(results, "")
}

// pushIndex, setLastIndex and popIndex are indexStack.push(index), indexStack[indexStack.length - 1] = index and
// indexStack.pop() of the index stack a container read when it started (V8's TypeError for a nil one, the original's
// undefined, at the push; the other two come after it). An assignment to the element before the first of a stack that a
// handler emptied, which JavaScript makes a property "-1" of the array, is not modelled: nothing is done.
func pushIndex(indexStack *[]int, index int) {
	if indexStack == nil {
		panic(js.ReadError(Undefined{}, "push"))
	}
	*indexStack = append(*indexStack, index)
}

func setLastIndex(indexStack *[]int, index int) {
	if n := len(*indexStack); n > 0 {
		(*indexStack)[n-1] = index
	}
}

func popIndex(indexStack *[]int) {
	if n := len(*indexStack); n > 0 {
		*indexStack = (*indexStack)[:n-1]
	}
}

// between is what joins two flow children: the result of the first join function, from the last, that decides (a
// number of blank lines, or a comment for false), or a blank line.
func between(left, right, parent any, state *State) string {
	index := len(state.Join)

	for index != 0 {
		index--
		if index >= len(state.Join) || state.Join[index] == nil {
			panic(jsTypeError("state.join[index] is not a function"))
		}
		result := state.Join[index](left, right, parent, state)

		if same(result, true) || same(result, 1.0) {
			break
		}

		if js.TypeOf(result) == "number" {
			return repeat("\n", add(1.0, result))
		}

		if same(result, false) {
			return "\n\n<!---->\n\n"
		}
	}

	return "\n\n"
}

// ---- container-phrasing.js -----------------------------------------------------------------------------------------

// containerPhrasing serializes the children of a parent that contains phrasing children: they are joined flush
// together.
func containerPhrasing(parent any, state *State, info *Info) string {
	state.depth++
	defer func() { state.depth-- }()
	if state.depth > MaxDepth {
		panic(&RangeError{Message: "Maximum call stack size exceeded"})
	}

	indexStack := state.IndexStack
	children := get(parent, "children")
	if !truthy(children) {
		children = jsvalue.NewArray()
	}
	results := []string{}
	index := -1
	before := info.Before
	encodeAfter := ""

	pushIndex(indexStack, -1)
	tracker := state.createTracker(trackFields(info))

	for index++; jsop.Less(float64(index), get(children, "length")); index++ {
		child := get(children, itoa(index))
		var after string

		setLastIndex(indexStack, index)

		if jsop.Less(float64(index+1), get(children, "length")) {
			after = peek(state, children, index+1, parent, tracker)
		} else {
			after = info.After
		}

		// In some cases, html (text) can be found in phrasing right after an eol.
		// When we’d serialize that, in most cases that would be seen as html
		// (flow).
		// As we can’t escape or so to prevent it from happening, we take a somewhat
		// reasonable approach: replace that eol with a space.
		// See: <https://github.com/syntax-tree/mdast-util-to-markdown/issues/15>
		if len(results) > 0 && (before == "\r" || before == "\n") && same(get(child, "type"), "html") {
			results[len(results)-1] = trailingEol.ReplaceAllString(results[len(results)-1], " ")
			before = " "

			// To do: does this work to reset tracker?
			tracker = state.createTracker(trackFields(info))
			tracker.Move(strings.Join(results, ""))
		}

		current := tracker.Current()
		value := state.handle(child, parent, &Info{
			SafeFields:  SafeFields{After: after, Before: before},
			TrackFields: current,
		})

		// If we had to encode the first character after the previous node and it’s
		// still the same character,
		// encode it.
		if encodeAfter != "" && sameValue(encodeAfter, sliceOf(value, "value.slice", 0, 1)) {
			value = add(encodeCharacterReference(charCodeAt(encodeAfter, 0)), sliceOf(value, "value.slice", 1))
		}

		encodingInfo := state.AttentionEncodeSurroundingInfo
		state.AttentionEncodeSurroundingInfo = nil
		encodeAfter = ""

		// If we have to encode the first character before the current node and
		// it’s still the same character,
		// encode it.
		if encodingInfo != nil {
			if len(results) > 0 &&
				encodingInfo.Before &&
				sameString(before, sliceFrom(results[len(results)-1], -1)) {
				results[len(results)-1] = slice16(results[len(results)-1], 0, -1) +
					encodeCharacterReference(charCodeAt(before, 0))
			}

			if encodingInfo.After {
				encodeAfter = after
			}
		}

		tracker.Move(value)
		// results.push(value), then before = value.slice(-1): a value that is no string (a falsy one: tracker.move
		// panics for any other) panics there, so results holds strings.
		last := sliceOf(value, "value.slice", -1)
		results = append(results, value.(string))
		before = last.(string)
	}

	popIndex(indexStack)

	return strings.Join(results, "")
}

// trailingEol is the original's /(\r?\n|\r)$/.
var trailingEol = regexp.MustCompile(`(\r?\n|\r)$`)

// peek is the first character of what the handler of the child at index in children gives, as the original's
// containerPhrasing gets it, state.handle.handlers[children[index].type] read in that order: the handler looked up by
// the child's type in the zwitch's handlers (as a property of an object, so that a type that is a name every object
// inherits finds Object.prototype's function), its peek when it has one, called with the child (read again, as the
// call's argument, before V8's TypeError for a handler that is no function), the parent, the state and info of no
// characters around, and the first UTF-16 unit of its result ("" when there is no handler).
func peek(state *State, children any, index int, parent any, tracker *Tracker) string {
	if state.Handle == nil {
		panic(js.ReadError(Undefined{}, "handlers"))
	}
	handlers := state.Handle.Handlers
	key := get(get(children, itoa(index)), "type")
	if handlers == nil {
		if name, ok := propertyKey(key); ok {
			panic(js.ReadError(Undefined{}, name))
		}
		panic(jsTypeError("Cannot read properties of undefined"))
	}
	if _, isSymbol := key.(jsvalue.Symbol); isSymbol {
		return ""
	}
	name := toStr(key)
	handler, found := handlers[name]
	if !found {
		if !js.ObjectPrototypeNames[name] {
			return ""
		}
		return peekInherited(name, get(children, itoa(index)))
	}
	if handler == nil {
		return ""
	}
	fn := handler.Handle
	if handler.Peek != nil {
		fn = handler.Peek
	}
	child := get(children, itoa(index))
	if fn == nil {
		panic(jsTypeError("handle is not a function"))
	}
	current := tracker.Current()
	result := fn(child, parent, state, &Info{
		SafeFields:  SafeFields{Before: "", After: ""},
		TrackFields: current,
	})
	return charAtOf(result)
}

// propertyKey is the name V8's message gives a key it could not read a property by, its string made without side
// effects (probe7 and probe8 in the design notes, and a run of each kind of value in the review's): a string as it is,
// a symbol "Symbol(description)" (a long description shortened, see describe), another primitive its string, a
// function its source text (the model's), a plain object "#<Object>" (its toString is Object.prototype's and its
// constructor Object), a Map, a Set, an ArrayBuffer and a DataView "#<Map>" and the like (theirs are too), an error its
// string ("Error: message", or the name alone without a message), and a host object "[object Object]", as V8 names a
// Proxy over an object without a prototype, which the cases' host objects are. Another object (an array, a typed
// array, a Date, a RegExp, a plain object with a toString or a constructor of its own, which the model's functions,
// without names, cannot make "#<Name>") has no such string, and the message names no key: ok is false.
func propertyKey(key any) (name string, ok bool) {
	switch x := key.(type) {
	case string:
		return x, true
	case jsvalue.Symbol:
		return describe(x), true
	case *jsvalue.Object:
		if x != nil {
			return "#<Object>", !x.Has("toString") && !x.Has("constructor")
		}
	}
	if js.IsFunction(key) || !js.IsObject(key) {
		return toStr(key), true
	}
	switch key.(type) {
	case *jsvalue.Map:
		return "#<Map>", true
	case *jsvalue.Set:
		return "#<Set>", true
	case *jsvalue.ArrayBuffer:
		return "#<ArrayBuffer>", true
	case *jsvalue.DataView:
		return "#<DataView>", true
	case error:
		return toStr(key), true
	}
	if _, isHost := key.(js.Getter); isHost {
		return "[object Object]", true
	}
	return "", false
}

// peekInherited is peek of a type that is a name every object inherits, which the original finds on Object.prototype
// and calls as a plain function (this is undefined) with the child: Object.prototype.toString gives "[object
// Undefined]", Object (the constructor) gives the child, whose charAt the original reads and calls, __proto__ is
// Object.prototype, which is no function, and the others throw the TypeErrors of V8 for an undefined this.
func peekInherited(name string, child any) string {
	switch name {
	case "toString":
		return "["
	case "constructor":
		return charAtOf(child)
	case "__proto__":
		panic(jsTypeError("handle is not a function"))
	case "toLocaleString":
		panic(jsTypeError("Object.prototype.toLocaleString called on null or undefined"))
	}
	panic(jsTypeError("Cannot convert undefined or null to object"))
}

// charAtOf is handle(...).charAt(0) of what a peek gave: a string's first unit; for anything else, its charAt read
// and called as JavaScript calls it (V8's TypeError when it is no function, "handle(...).charAt is not a function").
// What such a function returns is used as the original uses it, a string where it is one.
func charAtOf(result any) string {
	if s, ok := result.(string); ok {
		return charAt(s, 0)
	}
	method := get(result, "charAt")
	r := jsop.Call(method, result, "handle(...).charAt", 0.0)
	if s, ok := r.(string); ok {
		return s
	}
	panic(&Error{Message: "mdast-util-to-markdown: a charAt of a peek's result that gives no string is not modelled"})
}

// sameValue is a === b for a string a and a value b.
func sameValue(a string, b any) bool {
	if s, ok := b.(string); ok {
		return sameString(a, s)
	}
	return false
}

// sliceOf is value.slice(start[, end]) of what a handler returned: a string's slice; for anything else, slice read and
// called as JavaScript calls it: Array.prototype.slice for an array (a new *Array), the typed arrays' for a []byte (a
// new []byte), V8's TypeError for null and undefined and for a value whose slice is no function (expr names it).
func sliceOf(value any, expr string, start int, end ...int) any {
	if s, ok := value.(string); ok {
		if len(end) > 0 {
			return slice16(s, start, end[0])
		}
		return sliceFrom(s, start)
	}
	if b, ok := value.([]byte); ok {
		from, to := clamp(start, len(b)), len(b)
		if len(end) > 0 {
			to = clamp(end[0], len(b))
		}
		if from >= to {
			return []byte{}
		}
		return append([]byte{}, b[from:to]...)
	}
	if jsvalue.IsArray(value) {
		items := jsvalue.Items(value)
		from, to := clamp(start, len(items)), len(items)
		if len(end) > 0 {
			to = clamp(end[0], len(items))
		}
		out := jsvalue.NewArray()
		for i := from; i < to; i++ {
			out.Push(items[i])
		}
		return out
	}
	method := get(value, "slice")
	args := []any{float64(start)}
	for _, e := range end {
		args = append(args, float64(e))
	}
	return jsop.Call(method, value, expr, args...)
}

// ---- encode-character-reference.js ---------------------------------------------------------------------------------

// encodeCharacterReference encodes a code point (a UTF-16 code unit here, as the original gives it one) as a character
// reference: `&#x`, its hexadecimal digits in upper case, `;` (NaN, which charCodeAt gives past the end of a string,
// is "&#xNAN;").
func encodeCharacterReference(code float64) string {
	if math.IsNaN(code) {
		return "&#xNAN;"
	}
	return "&#x" + strings.ToUpper(strconv.FormatInt(int64(code), 16)) + ";"
}

// ---- encode-info.js ------------------------------------------------------------------------------------------------

// encodeInfo checks whether to encode (as a character reference) the characters surrounding an attention run.
//
// Which characters are around an attention run influence whether it works or not.
//
// See <https://github.com/orgs/syntax-tree/discussions/60> for more info. outside is the code point on the outer side
// of the run, inside the one on the inner side (UTF-16 code units, NaN for none), and marker the marker of the run:
// underscores are handled more strictly (they form less often) than asterisks.
//
// Important: punctuation must never be encoded. Punctuation is solely used by markdown constructs. And by encoding
// itself. Encoding them will break constructs or double encode things.
func encodeInfo(outside, inside float64, marker string) EncodeSides {
	outsideKind, outsideOk := micromarkutilclassifycharacter.ClassifyCharacter(micromarkutiltypes.Num(outside))
	insideKind, insideOk := micromarkutilclassifycharacter.ClassifyCharacter(micromarkutiltypes.Num(inside))

	// Letter outside:
	if !outsideOk {
		if !insideOk {
			// Letter inside:
			// we have to encode *both* letters for `_` as it is looser.
			// it already forms for `*` (and GFMs `~`).
			if marker == "_" {
				return EncodeSides{Inside: true, Outside: true}
			}
			return EncodeSides{Inside: false, Outside: false}
		}
		if insideKind == 1 {
			// Whitespace inside: encode both (letter, whitespace).
			return EncodeSides{Inside: true, Outside: true}
		}
		// Punctuation inside: encode outer (letter)
		return EncodeSides{Inside: false, Outside: true}
	}

	// Whitespace outside:
	if outsideKind == 1 {
		if !insideOk {
			// Letter inside: already forms.
			return EncodeSides{Inside: false, Outside: false}
		}
		if insideKind == 1 {
			// Whitespace inside: encode both (whitespace).
			return EncodeSides{Inside: true, Outside: true}
		}
		// Punctuation inside: already forms.
		return EncodeSides{Inside: false, Outside: false}
	}

	// Punctuation outside:
	if !insideOk {
		// Letter inside: already forms.
		return EncodeSides{Inside: false, Outside: false}
	}
	if insideKind == 1 {
		// Whitespace inside: encode inner (whitespace).
		return EncodeSides{Inside: true, Outside: false}
	}
	// Punctuation inside: already forms.
	return EncodeSides{Inside: false, Outside: false}
}

// ---- format-code-as-indented.js ------------------------------------------------------------------------------------

var (
	// notSpaceOrEol is the original's /[^ \r\n]/.
	notSpaceOrEol = regexp.MustCompile(`[^ \r\n]`)
	// blankEdge is the original's /^[\t ]*(?:[\r\n]|$)|(?:^|[\r\n])[\t ]*$/.
	blankEdge = regexp.MustCompile(`^[\t ]*(?:[\r\n]|$)|(?:^|[\r\n])[\t ]*$`)
)

// formatCodeAsIndented reports whether code is serialized as indented code: when fences is false (exactly), and its
// value is truthy, it has no info, a character that is no space or line ending, and does not start or end in a blank
// line.
func formatCodeAsIndented(node any, state *State) bool {
	return same(option(state, "fences"), false) &&
		truthy(get(node, "value")) &&
		// If there’s no info…
		!truthy(get(node, "lang")) &&
		// And there’s a non-whitespace character…
		notSpaceOrEol.MatchString(toStr(get(node, "value"))) &&
		// And the value doesn’t start or end in a blank…
		!blankEdge.MatchString(toStr(get(node, "value")))
}

// ---- format-heading-as-setext.js -----------------------------------------------------------------------------------

// eolAnywhere is the original's /\r?\n|\r/ of test: whether there is a line ending.
var eolAnywhere = regexp.MustCompile(`\r?\n|\r`)

// formatHeadingAsSetext reports whether a heading is serialized as a setext heading: when its depth is falsy or less
// than 3, it has text (mdast-util-to-string's), and setext is truthy or it holds a literal with a line ending or a
// break.
func formatHeadingAsSetext(node any, state *State) bool {
	literalWithBreak := false

	// Look for literals with a line break.
	// Note that this also
	unistutilvisit.Visit(node, func(node any) any {
		if (has(node, "value") && eolAnywhere.MatchString(toStr(get(node, "value")))) ||
			same(get(node, "type"), "break") {
			literalWithBreak = true
			return unistutilvisit.EXIT
		}
		return Undefined{}
	})

	return (!truthy(get(node, "depth")) || jsop.Less(get(node, "depth"), 3.0)) &&
		truthy(mdastutiltostring.ToString(node)) &&
		(truthy(option(state, "setext")) || literalWithBreak)
}

// ---- format-link-as-autolink.js ------------------------------------------------------------------------------------

var (
	// protocol is the original's /^[a-z][a-z+.-]+:/i, written without the i flag: JavaScript's i flag without the u
	// flag matches ASCII letters only, where Go's (?i) also matches U+017F and U+212A.
	protocol = regexp.MustCompile(`^[A-Za-z][A-Za-z+.-]+:`)
	// autolinkUnsafe is the original's /[\0- <>\u007F]/.
	autolinkUnsafe = regexp.MustCompile("[\x00- <>\x7f]")
	// controlOrSpace is the original's /[\0- \u007F]/.
	controlOrSpace = regexp.MustCompile("[\x00- \x7f]")
)

// formatLinkAsAutolink reports whether a link is serialized as an autolink: when resourceLink is falsy, its url is
// truthy, it has no title, its only child is a text, its text is its url (or mailto: and its url), and the url starts
// with a protocol and has no ASCII control codes, space or angle brackets.
func formatLinkAsAutolink(node any, state *State) bool {
	raw := mdastutiltostring.ToString(node)

	return !truthy(option(state, "resourceLink")) &&
		// If there’s a url…
		truthy(get(node, "url")) &&
		// And there’s a no title…
		!truthy(get(node, "title")) &&
		// And the content of `node` is a single text node…
		truthy(get(node, "children")) &&
		same(get(get(node, "children"), "length"), 1.0) &&
		same(get(get(get(node, "children"), "0"), "type"), "text") &&
		// And if the url is the same as the content…
		(same(raw, get(node, "url")) || same(add("mailto:", raw), get(node, "url"))) &&
		// And that starts w/ a protocol…
		protocol.MatchString(toStr(get(node, "url"))) &&
		// And that doesn’t contain ASCII control codes (character escapes and
		// references don’t work), space, or angle brackets…
		!autolinkUnsafe.MatchString(toStr(get(node, "url")))
}

// ---- indent-lines.js -----------------------------------------------------------------------------------------------

// indentLines puts each line of value through mapFn, keeping the line endings between them. value is made a string to
// find the line endings (the original's /\r?\n|\r/g, whose exec makes a string of it each time), and sliced as the
// original slices it (a value that is no string by its own slice). The expression is the original's module's, whose
// lastIndex is kept between calls: here it is kept in the state, so that a map function that calls IndentLines again
// sees what the original sees, and calls on separate goroutines do not share it.
func indentLines(state *State, value any, mapFn Map) string {
	result := []string{}
	start := 0
	line := 0

	one := func(value any) {
		if mapFn == nil {
			panic(jsTypeError("map is not a function"))
		}
		result = append(result, mapFn(value, line, !truthy(value)))
	}

	for {
		index, text, ok := eolExec(state, value)
		if !ok {
			break
		}
		one(sliceOf(value, "value.slice", start, index))
		result = append(result, text)
		start = index + length16(text)
		line++
	}

	one(sliceOf(value, "value.slice", start))

	return strings.Join(result, "")
}

// eolExec is eol.exec(value) of the original's module-level /\r?\n|\r/g: the index (UTF-16 units) and the text of the
// first line ending at or after the expression's lastIndex in the string of value, which it moves past the match (to
// 0 when there is none).
func eolExec(state *State, value any) (int, string, bool) {
	s := toStr(value)
	lastIndex := state.eolLastIndex
	if lastIndex > length16(s) {
		state.eolLastIndex = 0
		return 0, "", false
	}
	from := byteOffset(s, lastIndex)
	i := strings.IndexAny(s[from:], "\r\n")
	if i < 0 {
		state.eolLastIndex = 0
		return 0, "", false
	}
	at := from + i
	text := s[at : at+1]
	if s[at] == '\r' && at+1 < len(s) && s[at+1] == '\n' {
		text = "\r\n"
	}
	index := unitOffset(s, at)
	state.eolLastIndex = index + len(text)
	return index, text, true
}

// ---- pattern-in-scope.js -------------------------------------------------------------------------------------------

// patternInScope reports whether a pattern applies in the constructs of stack: when the stack has one of its
// inConstruct (or it has none) and none of its notInConstruct.
func patternInScope(state *State, pattern *Unsafe) bool {
	if pattern == nil {
		panic(js.ReadError(nil, "inConstruct"))
	}
	return listInScope(state, pattern.InConstruct, true) &&
		!listInScope(state, pattern.NotInConstruct, false)
}

// listInScope reports whether the state's stack has one of the constructs of list (a name, or a list of them), or
// none when the list is empty.
func listInScope(state *State, list any, none bool) bool {
	if s, ok := list.(string); ok {
		list = []string{s}
	}

	if !truthy(list) || same(get(list, "length"), 0.0) {
		return none
	}

	for index := 0; jsop.Less(float64(index), get(list, "length")); index++ {
		construct := get(list, itoa(index))
		for _, name := range state.stack("includes") {
			if same(construct, name) {
				return true
			}
		}
	}

	return false
}

// ---- safe.js -------------------------------------------------------------------------------------------------------

// safe makes a string safe for embedding in markdown constructs.
//
// In markdown, almost all punctuation characters can, in certain cases, result in something. Whether they do is
// highly subjective to where they happen and in what they happen.
//
// To solve this, `mdast-util-to-markdown` tracks:
//
//   - Characters before and after something;
//   - What “constructs” we are in.
//
// This information is then used by this function to escape or encode special characters.
func safe(state *State, input any, config *SafeConfig) string {
	if config == nil {
		panic(js.ReadError(Undefined{}, "before"))
	}
	var in any = ""
	if truthy(input) {
		in = input
	}
	value := concat(config.Before, in, config.After)
	positions := []int{}
	result := []string{}
	infos := map[int]*EncodeSurrounding{}

	for index := 0; index < len(state.Unsafe); index++ {
		pattern := state.Unsafe[index]

		if !patternInScope(state, pattern) {
			continue
		}

		expression := state.compilePattern(pattern)
		lastIndex := 0

		for {
			var m *match
			m, lastIndex = exec(expression, value, lastIndex)
			if m == nil {
				break
			}
			before := pattern.Before != nil || pattern.AtBreak
			after := pattern.After != nil
			position := m.index
			if before {
				if m.glen < 0 {
					panic(js.ReadError(Undefined{}, "length"))
				}
				position += m.glen
			}

			if info, ok := infos[position]; ok {
				if info.Before && !before {
					info.Before = false
				}

				if info.After && !after {
					info.After = false
				}
			} else {
				positions = append(positions, position)
				infos[position] = &EncodeSurrounding{Before: before, After: after}
			}

			if m.index == m.end {
				// An empty match: exec leaves lastIndex where it is, and finds it again, for ever, as the original's
				// loop does.
				for {
				}
			}
		}
	}

	sort.Ints(positions)

	start := length16(config.Before)
	units16 := units(value)
	end := len(units16) - length16(config.After)

	for index := 0; index < len(positions); index++ {
		position := positions[index]

		// Character before or after matched:
		if position < start || position >= end {
			continue
		}

		// If this character is supposed to be escaped because it has a condition on
		// the next character, and the next character is definitly being escaped,
		// then skip this escape.
		if (position+1 < end &&
			index+1 < len(positions) && positions[index+1] == position+1 &&
			infos[position].After &&
			!infos[position+1].Before &&
			!infos[position+1].After) ||
			(index > 0 && positions[index-1] == position-1 &&
				infos[position].Before &&
				!infos[position-1].Before &&
				!infos[position-1].After) {
			continue
		}

		if start != position {
			// If we have to use a character reference, an ampersand would be more
			// correct, but as backslashes only care about punctuation, either will
			// do the trick
			result = append(result, escapeBackslashes(unitSlice(units16, start, position), "\\"))
		}

		start = position

		if c := units16[position]; isASCIIPunctuation(c) && !encodes(config.Encode, fromUnits(units16[position:position+1])) {
			// Character escape.
			result = append(result, "\\")
		} else {
			// Character reference.
			result = append(result, encodeCharacterReference(float64(c)))
			start++
		}
	}

	result = append(result, escapeBackslashes(unitSlice(units16, start, end), config.After))

	return strings.Join(result, "")
}

// unitSlice is the string of the units from start to end (clamped; "" when start is not before end).
func unitSlice(u []uint16, start, end int) string {
	from, to := clamp(start, len(u)), clamp(end, len(u))
	if from >= to {
		return ""
	}
	return fromUnits(u[from:to])
}

// isASCIIPunctuation is the original's /[!-/:-@[-`{-~]/ of one unit.
func isASCIIPunctuation(c uint16) bool {
	return (c >= '!' && c <= '/') || (c >= ':' && c <= '@') || (c >= '[' && c <= '`') || (c >= '{' && c <= '~')
}

// encodes reports config.encode.includes(character).
func encodes(encode []string, character string) bool {
	for _, e := range encode {
		if sameString(e, character) {
			return true
		}
	}
	return false
}

// escapeBackslashes escapes the backslashes of value that are followed by ASCII punctuation, in value + after: the
// original's /\\(?=[!-/:-@[-`{-~])/g, whose lookahead is written as a loop here. Each match is a backslash, so the
// positions in bytes are those of UTF-16 units one for one, and the slices of value are cut at ASCII.
func escapeBackslashes(value, after string) string {
	whole := value + after
	positions := []int{}
	results := []string{}
	start := 0

	for i := 0; i+1 < len(whole); i++ {
		if whole[i] == '\\' && whole[i+1] < 0x80 && isASCIIPunctuation(uint16(whole[i+1])) {
			positions = append(positions, i)
		}
	}

	for _, position := range positions {
		if start != position {
			results = append(results, byteSlice(value, start, position))
		}

		results = append(results, "\\")
		start = position
	}

	results = append(results, byteSlice(value, start, len(value)))

	return strings.Join(results, "")
}

// byteSlice is value.slice(start, end) for byte offsets that are at ASCII or past the end.
func byteSlice(value string, start, end int) string {
	if end > len(value) {
		end = len(value)
	}
	if start >= end {
		return ""
	}
	return value[start:end]
}

// ---- track.js ------------------------------------------------------------------------------------------------------

// track tracks positional info in the output. Defaults are used to prevent crashes when older utilities somehow
// activate this code: nil info is {}, and a line or column of 0 is 1.
func track(config *TrackFields) *Tracker {
	t := &Tracker{line: 1, column: 1}
	if config != nil {
		t.lineShift = config.LineShift
		if config.Now.Line != 0 {
			t.line = config.Now.Line
		}
		if config.Now.Column != 0 {
			t.column = config.Now.Column
		}
	}
	return t
}

// Current gets the current tracked info.
func (t *Tracker) Current() TrackFields {
	if t == nil {
		panic(js.ReadError(Undefined{}, "current"))
	}
	return TrackFields{Now: Point{Line: t.line, Column: t.column}, LineShift: t.lineShift}
}

// Shift defines an increased line shift (the typical indent for lines).
func (t *Tracker) Shift(value int) {
	if t == nil {
		panic(js.ReadError(Undefined{}, "shift"))
	}
	t.lineShift += value
}

// eolSplit is the original's /\r?\n|\r/g of split.
var eolSplit = regexp.MustCompile(`\r?\n|\r`)

// Move moves past some generated markdown, and returns it. input is what a handler gave, any value: a falsy one is "";
// a string is split at its line endings; anything else has its own split read and called, as JavaScript calls it
// (V8's TypeError when it is no function, "value.split is not a function", and when what it returns is null or
// undefined, of which the original reads the length).
func (t *Tracker) Move(input any) string {
	if t == nil {
		panic(js.ReadError(Undefined{}, "move"))
	}
	value := ""
	if truthy(input) {
		s, ok := input.(string)
		if !ok {
			method := get(input, "split")
			chunks := jsop.Call(method, input, "value.split", &jsvalue.RegExp{Source: "\\r?\\n|\\r", Flags: "g"})
			get(chunks, "length")
			panic(&Error{Message: "mdast-util-to-markdown: a split function of a handler's result that returns " +
				"something is not modelled"})
		}
		value = s
	}
	chunks := eolSplit.Split(value, -1)
	tail := chunks[len(chunks)-1]
	t.line += len(chunks) - 1
	if len(chunks) == 1 {
		t.column += length16(tail)
	} else {
		t.column = 1 + length16(tail) + t.lineShift
	}
	return value
}
