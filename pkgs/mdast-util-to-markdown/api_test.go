package mdastutiltomarkdown

import (
	"errors"
	"math/big"
	"regexp"
	"strings"
	"sync"
	"testing"

	"github.com/gav4you/npmgo/internal/jsvalue"
	"github.com/gav4you/npmgo/internal/micromarkspec"
	mdastutilfrommarkdown "github.com/gav4you/npmgo/pkgs/mdast-util-from-markdown"
)

var (
	o = jsvalue.NewObject
	a = jsvalue.NewArray
)

func txt(value any) *Object           { return o("type", "text", "value", value) }
func para(children ...any) *Object    { return o("type", "paragraph", "children", a(children...)) }
func rootOf(children ...any) *Object  { return o("type", "root", "children", a(children...)) }
func nodeOf(typ string) *Object       { return o("type", typ) }
func handlerOf(h Handle) Handlers     { return Handlers{"x": {Handle: h}} }
func withHandler(h Handle) *Options   { return &Options{Handlers: handlerOf(h)} }
func returns(v any) Handle            { return func(_, _ any, _ *State, _ *Info) any { return v } }
func jsError(message string) *Error   { return &Error{Message: message} }
func typeError(message string) string { return "TypeError: " + message }

// outcome runs f and describes what it returns or panics with.
func outcome(f func() any) (out string) {
	defer func() {
		if r := recover(); r != nil {
			var te *TypeError
			var re *RangeError
			var e *Error
			var se *SyntaxError
			err, _ := r.(error)
			switch {
			case errors.As(err, &te):
				out = "TypeError: " + te.Message
			case errors.As(err, &re):
				out = "RangeError: " + re.Message
			case errors.As(err, &e):
				out = "Error: " + e.Message
			case errors.As(err, &se):
				out = "SyntaxError: " + se.Message
			default:
				panic(r)
			}
		}
	}()
	v := f()
	if s, ok := v.(string); ok {
		return s
	}
	return "value " + jsvalue.String(v)
}

func check(t *testing.T, name string, got, want string) {
	t.Helper()
	if got != want {
		t.Errorf("%s:\n got %q\nwant %q", name, got, want)
	}
}

// TestExample is the package documentation's example.
func TestExample(t *testing.T) {
	tree := mdastutilfrommarkdown.FromMarkdown("## Hello, *World*!", nil)
	check(t, "example", ToMarkdown(tree, nil).(string), "## Hello, *World*!\n")
}

// The four tests below check the loops of the port, and the slice that inline code's loop builds each value with, by
// themselves, with values for which a wrong loop still ends, and come before every test whose values a wrong loop would
// never leave (go test runs the tests in this order, and the mutation check stops at the first that fails): a search
// of indentLines that did not keep its lastIndex would gather the first line of a block quote for ever, inline code's
// loop would find the expression of TestUnsafePatterns that matches the empty string at the end of the value again and
// again, and a slice of the value that started at 0 would make inline code's value twice as long at each turn.

// TestEolExec checks eolExec, the original's module-level /\r?\n|\r/g of indentLines: each call finds the next line
// ending of the value from the expression's lastIndex, which the state keeps; CR LF is one line ending; a search that
// finds none, or that starts past the end of the value, sets lastIndex back to 0; and the index counts UTF-16 units.
func TestEolExec(t *testing.T) {
	type found struct {
		index     int
		text      string
		ok        bool
		lastIndex int
	}
	state := stateOf()
	for i, want := range []found{{1, "\n", true, 2}, {3, "\r\n", true, 5}, {6, "\r", true, 7}, {0, "", false, 0}, {1, "\n", true, 2}} {
		index, text, ok := eolExec(state, "a\nb\r\nc\rd")
		if got := (found{index, text, ok, state.eolLastIndex}); got != want {
			t.Errorf("call %d: %+v, want %+v", i, got, want)
		}
	}
	state.eolLastIndex = 3
	index, text, ok := eolExec(state, "a\n")
	if got := (found{index, text, ok, state.eolLastIndex}); got != (found{0, "", false, 0}) {
		t.Errorf("past the end: %+v", got)
	}
	index, text, ok = eolExec(state, "\U0001F600\n\U0001F600\r\n")
	if got := (found{index, text, ok, state.eolLastIndex}); got != (found{2, "\n", true, 3}) {
		t.Errorf("after an astral character: %+v", got)
	}
	index, text, ok = eolExec(state, "\U0001F600\n\U0001F600\r\n")
	if got := (found{index, text, ok, state.eolLastIndex}); got != (found{5, "\r\n", true, 7}) {
		t.Errorf("after two astral characters: %+v", got)
	}
}

// TestSliceOf checks sliceOf, value.slice of a string, by itself: inline code's loop makes the line ending before a
// break a space with value.slice(0, position) + " " + value.slice(match.index + 1), and a slice from 0 there would make
// the value twice as long at each turn, with the line ending that the next search finds again (the mutation check's
// watchdog ended such a test above 4 GB). The indices are UTF-16 units: the last unit of an astral character is its
// second half.
func TestSliceOf(t *testing.T) {
	for _, c := range []struct {
		start int
		end   []int
		want  string
	}{
		{1, nil, "bc\U0001F600"},
		{5, nil, ""},
		{-1, nil, "\xed\xb8\x80"},
		{0, []int{1}, "a"},
		{1, []int{3}, "bc"},
	} {
		if got := sliceOf("abc\U0001F600", "value.slice", c.start, c.end...); got != any(c.want) {
			t.Errorf("slice(%d, %v): %q, want %q", c.start, c.end, got, c.want)
		}
	}
}

// TestInlineCodeLoop checks the loop of inline code that makes the line ending before a break a space: only patterns at
// a break are looked for (an asterisk and an underscore stay); a CR LF before a break is one space; the line ending is
// replaced, not kept; and the search goes on from the expression's lastIndex, so that a second break right after a
// collapsed CR LF is missed, as the original misses it.
func TestInlineCodeLoop(t *testing.T) {
	for _, c := range [][2]string{
		{"a*b_c", "`a*b_c`\n"},
		{"a\r\n#b", "`a #b`\n"},
		{"a\n#b", "`a #b`\n"},
		{"a\r\n#\n#b", "`a #\n#b`\n"},
	} {
		check(t, c[0], ToMarkdown(para(o("type", "inlineCode", "value", c[0])), nil).(string), c[1])
	}
}

// TestExec checks exec, the original's expression.exec(value) from a lastIndex: a search from past the end of the value
// finds nothing; the half of an astral character is one character to the expression and one unit of the indices; and a
// search from between the two halves of an astral character starts after it.
func TestExec(t *testing.T) {
	for _, c := range []struct {
		name       string
		expression string
		value      string
		lastIndex  int
		want       [4]int // index, end, the group's length, the lastIndex after
	}{
		{"at the end", `$`, "ab", 2, [4]int{2, 2, -1, 2}},
		{"past the end", `$`, "ab", 3, [4]int{-1, -1, -1, 0}},
		{"no match", `c`, "ab", 1, [4]int{-1, -1, -1, 0}},
		{"a dot and half a character", `(.)=`, "\xed\xb8\x80=b", 0, [4]int{0, 2, 1, 2}},
		{"a negated class and half a character", `([^:]):`, "a\xed\xb8\x80:b", 1, [4]int{1, 3, 1, 3}},
		{"half a character after", `=([^x])`, "a=\xed\xa0\xbdb", 0, [4]int{1, 3, 1, 3}},
		{"two halves side by side", `(..)=`, "\xed\xa0\xbd\xed\xb8\x80=", 0, [4]int{0, 3, 2, 3}},
		{"a group after an astral character", `(b+)c`, "a\U0001F600bbc", 1, [4]int{3, 6, 2, 6}},
		{"from inside an astral character", `\n#`, "a #\U0001F600\n#b", 4, [4]int{5, 7, -1, 7}},
		{"from before an astral character", `\n#`, "a #\U0001F600\n#b", 3, [4]int{5, 7, -1, 7}},
		{"from after an astral character", `\n#`, "a #\U0001F600\n#b", 5, [4]int{5, 7, -1, 7}},
	} {
		m, lastIndex := exec(regexp.MustCompile(c.expression), c.value, c.lastIndex)
		got := [4]int{-1, -1, -1, lastIndex}
		if m != nil {
			got = [4]int{m.index, m.end, m.glen, lastIndex}
		}
		if got != c.want {
			t.Errorf("%s: %v, want %v", c.name, got, c.want)
		}
	}
}

// TestResult checks what ToMarkdown returns: lone surrogates as U+FFFD, a surrogate pair joined again, and a value
// that is no string.
func TestResult(t *testing.T) {
	tree := para(txt("x😀"), o("type", "emphasis", "children", a(txt(" b"))))
	check(t, "lone surrogate", ToMarkdown(tree, nil).(string), "x\uFFFD&#xDE00;*&#x20;b*\n")
	// The generalized UTF-8 of D83D and of DE00 side by side are one character to the port, as the two halves are to
	// JavaScript: where the port cuts the string (safe cuts a text), and where it does not (html's value is returned as
	// it is).
	check(t, "pair kept", ToMarkdown(o("type", "html", "value", "\xed\xa0\xbd\xed\xb8\x80"), nil).(string), "\U0001F600\n")
	check(t, "pair kept split", ToMarkdown(o("type", "html", "value", "\xed\xb8\x80\xed\xa0\xbd"), nil).(string), "��\n")
	// The text of a reference and its label are compared by their units: the halves of a pair are the character.
	reference := o("type", "linkReference", "referenceType", "collapsed", "label", "\U0001F600", "children",
		a(o("type", "html", "value", "\xed\xa0\xbd\xed\xb8\x80")))
	check(t, "pair compared", ToMarkdown(para(reference), nil).(string), "[\U0001F600][]\n")
	reference = o("type", "linkReference", "referenceType", "collapsed", "label", "\U0001F600", "children",
		a(o("type", "html", "value", "\xed\xa0\xbd\xed\xb8\x81")))
	check(t, "pair compared, another", ToMarkdown(para(reference), nil).(string), "[\U0001F601][\U0001F600]\n")
	check(t, "pair", ToMarkdown(txt("\xed\xa0\xbd\xed\xb8\x80"), nil).(string), "😀\n")
	check(t, "pair split", ToMarkdown(txt("\xed\xb8\x80\xed\xa0\xbd"), nil).(string), "\uFFFD\uFFFD\n")
	// Another byte that is not part of valid UTF-8 is U+FFFD, as the model reads it, where the port cuts the string
	// (safe cuts each text); it is kept where nothing cuts it.
	check(t, "invalid", ToMarkdown(txt("a\xffb"), nil).(string), "a�b\n")
	check(t, "invalid kept", ToMarkdown(o("type", "html", "value", "a\xffb"), nil).(string), "a\xffb\n")
	if got := ToMarkdown(nodeOf("x"), withHandler(returns(Undefined{}))); got != (Undefined{}) {
		t.Errorf("undefined: %#v", got)
	}
	if got := ToMarkdown(nodeOf("x"), withHandler(returns(nil))); got != nil {
		t.Errorf("null: %#v", got)
	}
	if got := ToMarkdown(nodeOf("x"), withHandler(returns(0))); got != 0 {
		t.Errorf("0: %#v", got)
	}
	// A value with a charCodeAt of its own: the original calls it, and adds no line feed for 10.
	result := o("charCodeAt", func(any) any { return 10.0 }, "length", 2.0)
	if got := ToMarkdown(nodeOf("x"), withHandler(returns(result))); got != result {
		t.Errorf("charCodeAt: %#v", got)
	}
}

// TestOptionPresence checks that an option that is nil is left out, and that Undefined{} or a typed nil (null) is
// there and replaces what an extension gave.
func TestOptionPresence(t *testing.T) {
	tree := o("type", "list", "children", a(o("type", "listItem", "children", a(para(txt("a"))))))
	ext := []*Options{{Bullet: "-"}}
	check(t, "left out", ToMarkdown(tree, &Options{Extensions: ext}).(string), "- a\n")
	check(t, "undefined", ToMarkdown(tree, &Options{Bullet: Undefined{}, Extensions: ext}).(string), "* a\n")
	check(t, "null", ToMarkdown(tree, &Options{Bullet: (*Object)(nil), Extensions: ext}).(string), "* a\n")
	check(t, "Go number", ToMarkdown(o("type", "thematicBreak"), &Options{RuleRepetition: 5}).(string), "*****\n")
	check(t, "nil options", ToMarkdown(o("type", "thematicBreak"), nil).(string), "***\n")
}

// TestDefaultHandlers checks the map of default handlers: break and hardBreak are one handler; a call's handlers are a
// copy of it (the original's {...handlers}), to which a caller's are added, not to it; and a handler assigned to the
// map is used by the calls after it, as an assignment to the original's object is.
func TestDefaultHandlers(t *testing.T) {
	if DefaultHandlers["break"] != DefaultHandlers["hardBreak"] {
		t.Error("break and hardBreak are two handlers")
	}
	// A caller's handlers stay the caller's: were they added to the defaults, a handler that calls the default one for
	// its type, as TestStateFunctionsReadFirst's do, would call itself for ever (a stack overflow, which no test sees).
	text := DefaultHandlers["text"]
	check(t, "a caller's handlers", ToMarkdown(para(txt("a"), nodeOf("callerOnly")), &Options{Handlers: Handlers{
		"callerOnly": {Handle: returns("c")}, "text": {Handle: returns("t")}}}).(string), "tc\n")
	if _, ok := DefaultHandlers["callerOnly"]; ok || DefaultHandlers["text"] != text {
		delete(DefaultHandlers, "callerOnly")
		DefaultHandlers["text"] = text
		t.Error("a caller's handlers were added to DefaultHandlers")
	}
	saved := DefaultHandlers["thematicBreak"]
	defer func() { DefaultHandlers["thematicBreak"] = saved }()
	DefaultHandlers["thematicBreak"] = &Handler{Handle: returns("---")}
	check(t, "replaced", ToMarkdown(o("type", "thematicBreak"), nil).(string), "---\n")
}

func TestHandler(t *testing.T) {
	peek := returns("p")
	h := &Handler{Handle: returns("h"), Peek: peek}
	if got, ok := h.Get("peek").(Handle); !ok || got(nil, nil, nil, nil) != "p" {
		t.Errorf("peek: %#v", h.Get("peek"))
	}
	if got := h.Get("other"); got != (Undefined{}) {
		t.Errorf("other: %#v", got)
	}
	if got := (&Handler{}).Get("peek"); got != (Undefined{}) {
		t.Errorf("no peek: %#v", got)
	}
	var none *Handler
	if none.Get("peek") != (Undefined{}) || none.JSTypeOf() != "object" || (&Handler{}).JSTypeOf() != "object" ||
		h.JSTypeOf() != "function" {
		t.Error("typeof")
	}
	var gotState *State
	var gotInfo *Info
	var gotParent any
	spy := &Handler{Handle: func(node, parent any, state *State, info *Info) any {
		gotParent, gotState, gotInfo = parent, state, info
		return node
	}}
	if got := spy.CallThis(nil); got != (Undefined{}) || gotParent != (Undefined{}) || gotState != nil || gotInfo != nil {
		t.Errorf("no arguments: %#v %#v %#v %#v", got, gotParent, gotState, gotInfo)
	}
	if spy.CallThis(nil, 1, 2, "no state", "no info"); gotState != nil || gotInfo != nil {
		t.Error("arguments of other types")
	}
	check(t, "no Handle", outcome(func() any { return (&Handler{}).CallThis(nil) }), typeError("fn.call is not a function"))
	check(t, "nil", outcome(func() any { return none.CallThis(nil) }), typeError("fn.call is not a function"))
}

// TestStateFunctionsReplaced checks that a handler that assigns another function to the state changes what the default
// handlers after it do.
func TestStateFunctionsReplaced(t *testing.T) {
	tree := para(nodeOf("x"), txt("a*b"))
	got := ToMarkdown(tree, withHandler(func(_, _ any, state *State, _ *Info) any {
		state.Safe = func(input any, _ *SafeConfig) string { return "[" + input.(string) + "]" }
		return "x"
	}))
	check(t, "safe", got.(string), "x[a*b]\n")
}

// TestStateFunctionsReadFirst checks that a function of the state is read where the original reads it, before the
// arguments of its call are evaluated: an associationId that replaces state.safe leaves the label to the safe read
// before it (probe5 in the design notes), and the handler of a child that replaces state.indentLines leaves the block
// quote or list item around it to the one read before (probe4); the next ones get the new function.
func TestStateFunctionsReadFirst(t *testing.T) {
	replacing := func(typ string) *Options {
		return &Options{Handlers: Handlers{typ: {Handle: func(node, parent any, state *State, info *Info) any {
			original := state.AssociationId
			state.AssociationId = func(node any) any {
				state.Safe = func(any, *SafeConfig) string { return "!" }
				return original(node)
			}
			return DefaultHandlers[typ].Handle(node, parent, state, info)
		}}}}
	}
	check(t, "definition", ToMarkdown(o("type", "definition", "identifier", "a", "label", "a", "url", "u", "title", "t"),
		replacing("definition")).(string), "[a]: ! \"!\"\n")
	check(t, "linkReference", ToMarkdown(para(o("type", "linkReference", "identifier", "a", "label", "a", "referenceType", "full",
		"children", a(txt("x"))), txt("y")), replacing("linkReference")).(string), "[x][a]!\n")
	check(t, "imageReference", ToMarkdown(para(o("type", "imageReference", "identifier", "a", "label", "a", "referenceType", "full",
		"alt", "b"), txt("y")), replacing("imageReference")).(string), "![b][a]!\n")

	replace := withHandler(func(_, _ any, state *State, _ *Info) any {
		state.IndentLines = func(any, Map) string { return "replaced" }
		return "x"
	})
	quote := func(children ...any) *Object { return o("type", "blockquote", "children", a(children...)) }
	check(t, "blockquote", ToMarkdown(rootOf(quote(nodeOf("x")), quote(para(txt("a")))), replace).(string), "> x\n\nreplaced\n")
	item := func(children ...any) *Object { return o("type", "listItem", "children", a(children...)) }
	check(t, "listItem", ToMarkdown(o("type", "list", "children", a(item(nodeOf("x")), item(para(txt("a"))))), replace).(string),
		"* x\n\nreplaced\n")
}

// TestStateFunctionsNil checks the TypeError of each function of the state that a handler set to nil (the original's
// undefined), when a default handler calls it.
func TestStateFunctionsNil(t *testing.T) {
	for _, c := range []struct {
		name  string
		clear func(*State)
		next  *Object
		want  string
	}{
		{"Handle", func(s *State) { s.Handle = nil }, txt("a"), "state.handle is not a function"},
		{"Enter", func(s *State) { s.Enter = nil }, o("type", "emphasis", "children", a()), "state.enter is not a function"},
		{"CreateTracker", func(s *State) { s.CreateTracker = nil }, o("type", "emphasis", "children", a()), "state.createTracker is not a function"},
		{"ContainerPhrasing", func(s *State) { s.ContainerPhrasing = nil }, o("type", "emphasis", "children", a()), "state.containerPhrasing is not a function"},
		{"Safe", func(s *State) { s.Safe = nil }, txt("a"), "state.safe is not a function"},
		{"AssociationId", func(s *State) { s.AssociationId = nil }, o("type", "linkReference", "children", a()), "state.associationId is not a function"},
		{"Safe of a reference", func(s *State) { s.Safe = nil }, o("type", "linkReference", "children", a()), "state.safe is not a function"},
		{"CompilePattern", func(s *State) { s.CompilePattern = nil }, o("type", "inlineCode", "value", "a"), "state.compilePattern is not a function"},
	} {
		tree := para(nodeOf("x"), c.next)
		got := outcome(func() any {
			return ToMarkdown(tree, withHandler(func(_, _ any, state *State, _ *Info) any { c.clear(state); return "x" }))
		})
		check(t, c.name, got, typeError(c.want))
	}
	for _, c := range []struct {
		name  string
		clear func(*State)
		next  *Object
		want  string
	}{
		{"ContainerFlow", func(s *State) { s.ContainerFlow = nil }, o("type", "blockquote", "children", a()), "state.containerFlow is not a function"},
		{"IndentLines", func(s *State) { s.IndentLines = nil }, o("type", "blockquote", "children", a()), "state.indentLines is not a function"},
		{"ContainerFlow of a root", func(s *State) { s.ContainerFlow = nil }, rootOf(), "Cannot read properties of undefined (reading 'call')"},
		{"ContainerPhrasing of a root", func(s *State) { s.ContainerPhrasing = nil }, rootOf(txt("a")), "Cannot read properties of undefined (reading 'call')"},
		{"Stack of a list", func(s *State) { s.IndexStack = nil }, para(txt("a")), "Cannot read properties of undefined (reading 'push')"},
	} {
		tree := rootOf(nodeOf("x"), c.next)
		got := outcome(func() any {
			return ToMarkdown(tree, withHandler(func(_, _ any, state *State, _ *Info) any { c.clear(state); return "x" }))
		})
		check(t, c.name, got, typeError(c.want))
	}
	// Indented code calls state.indentLines itself.
	got := outcome(func() any {
		options := withHandler(func(_, _ any, state *State, _ *Info) any { state.IndentLines = nil; return "x" })
		options.Fences = false
		return ToMarkdown(rootOf(nodeOf("x"), o("type", "code", "value", "a")), options)
	})
	check(t, "IndentLines of indented code", got, typeError("state.indentLines is not a function"))
	// The index stack is pushed onto before the tracker is made in containerPhrasing, and after it in containerFlow.
	for _, c := range []struct {
		name string
		next *Object
		want string
	}{
		{"phrasing", para(txt("a")), "Cannot read properties of undefined (reading 'push')"},
		{"flow", o("type", "blockquote", "children", a()), "state.createTracker is not a function"},
	} {
		tree := rootOf(nodeOf("x"), c.next)
		got := outcome(func() any {
			return ToMarkdown(tree, withHandler(func(_, _ any, state *State, _ *Info) any {
				state.IndexStack = nil
				state.CreateTracker = nil
				return "x"
			}))
		})
		check(t, "the order in "+c.name, got, typeError(c.want))
	}
	// A list reads the index stack where it checks for the different marker.
	listTree := rootOf(nodeOf("x"), o("type", "list", "children", a(o("type", "listItem", "children", a()))))
	got = outcome(func() any {
		return ToMarkdown(listTree, withHandler(func(_, _ any, state *State, _ *Info) any {
			*state.Stack = append(*state.Stack, "listItem", "list", "listItem")
			state.IndexStack = nil
			return "x"
		}))
	})
	check(t, "IndexStack of a list", got, typeError("Cannot read properties of undefined (reading 'length')"))
}

// TestStateReturnsNil checks what the default handlers do with a nil exit and a nil tracker from functions of a handler.
func TestStateReturnsNil(t *testing.T) {
	enter := func(_, _ any, state *State, _ *Info) any {
		state.Enter = func(ConstructName) func() { return nil }
		return "x"
	}
	check(t, "exit", outcome(func() any {
		return ToMarkdown(para(nodeOf("x"), o("type", "emphasis", "children", a())), withHandler(enter))
	}), typeError("exit is not a function"))
	check(t, "subexit", outcome(func() any {
		return ToMarkdown(para(nodeOf("x"), o("type", "image", "url", "u")), &Options{Handlers: Handlers{"x": {Handle: enter}},
			Extensions: []*Options{{Handlers: Handlers{"image": {Handle: func(node, parent any, state *State, info *Info) any {
				exit := state.Enter
				state.Enter = func(name ConstructName) func() {
					if name == "image" {
						return exit(name)
					}
					return nil
				}
				return DefaultHandlers["image"].Handle(node, parent, state, info)
			}}}}}})
	}), typeError("subexit is not a function"))
	for _, method := range []string{"move", "current", "shift"} {
		var tracker *Tracker
		check(t, method, outcome(func() any {
			switch method {
			case "move":
				return tracker.Move("a")
			case "current":
				tracker.Current()
			default:
				tracker.Shift(1)
			}
			return nil
		}), typeError("Cannot read properties of undefined (reading '"+method+"')"))
	}
	check(t, "nil info", DefaultHandlers["blockquote"].Handle(o("type", "blockquote", "children", a(para(txt("a")))),
		Undefined{}, stateOf(), nil).(string), "> a")
}

// stateOf is the state of a ToMarkdown, taken by a handler.
func stateOf() *State {
	var state *State
	ToMarkdown(nodeOf("x"), withHandler(func(_, _ any, s *State, _ *Info) any { state = s; return "" }))
	return state
}

func TestPeekWithoutHandlers(t *testing.T) {
	tree := para(nodeOf("x"), txt("a"), txt("b"))
	check(t, "Handle", outcome(func() any {
		return ToMarkdown(tree, withHandler(func(_, _ any, state *State, _ *Info) any { state.Handle = nil; return "x" }))
	}), typeError("Cannot read properties of undefined (reading 'handlers')"))
	check(t, "Handlers", outcome(func() any {
		return ToMarkdown(tree, withHandler(func(_, _ any, state *State, _ *Info) any { state.Handle.Handlers = nil; return "x" }))
	}), typeError("Cannot read properties of undefined (reading 'text')"))
	// The type V8 could not look up, as its message names it, for the values of the model that no case can build (a
	// V8-only run of each is in the review's notes): a Map, a Set, an ArrayBuffer and a DataView by their constructors,
	// an error by its string, and no name for a Date, a RegExp or a typed array.
	buffer := jsvalue.NewArrayBuffer(make([]byte, 8))
	for _, c := range []struct {
		name string
		typ  any
		want string
	}{
		{"a Map", jsvalue.NewMap(), " (reading '#<Map>')"},
		{"a Set", jsvalue.NewSet(), " (reading '#<Set>')"},
		{"an ArrayBuffer", buffer, " (reading '#<ArrayBuffer>')"},
		{"a DataView", jsvalue.NewDataView(buffer, 0), " (reading '#<DataView>')"},
		{"an Error", &Error{Message: "boom"}, " (reading 'Error: boom')"},
		{"an Error without a message", &Error{}, " (reading 'Error')"},
		{"a TypeError", &TypeError{Message: "t"}, " (reading 'TypeError: t')"},
		{"a RangeError", &RangeError{Message: "r"}, " (reading 'RangeError: r')"},
		{"a Go error", errors.New("go"), " (reading 'Error: go')"},
		{"a Date", jsvalue.NewDate(0), ""},
		{"a RegExp", &jsvalue.RegExp{Source: "a", Flags: "g"}, ""},
		{"a typed array", jsvalue.NewTypedArray(jsvalue.Float64Array, buffer, 0), ""},
		{"a nil Map", (*jsvalue.Map)(nil), " (reading 'null')"},
	} {
		tree := para(nodeOf("x"), txt("a"), o("type", c.typ))
		check(t, c.name, outcome(func() any {
			return ToMarkdown(tree, withHandler(func(_, _ any, state *State, _ *Info) any { state.Handle.Handlers = nil; return "x" }))
		}), typeError("Cannot read properties of undefined"+c.want))
	}
}

// TestMaxDepth checks MaxDepth exactly: of nested containers (a chain of roots and a paragraph) and of nested
// extensions, and an extension that holds itself.
func TestMaxDepth(t *testing.T) {
	chain := func(n int) *Object {
		node := para(txt("a"))
		for i := 0; i < n; i++ {
			node = rootOf(node)
		}
		return node
	}
	check(t, "MaxDepth containers", outcome(func() any { return ToMarkdown(chain(MaxDepth-1), nil) }), "a\n")
	check(t, "one more", outcome(func() any { return ToMarkdown(chain(MaxDepth), nil) }), "RangeError: Maximum call stack size exceeded")
	// The depth is that of the calls being made: more containers side by side than MaxDepth are no deeper.
	flat := rootOf()
	for i := 0; i < MaxDepth+10; i++ {
		flat.Get("children").(*Array).Push(para(txt("a")))
	}
	if got := ToMarkdown(flat, &Options{TightDefinitions: true}).(string); len(got) != 3*(MaxDepth+10)-1 {
		t.Errorf("flat: %d bytes", len(got))
	}
	quotes := rootOf()
	for i := 0; i < MaxDepth+10; i++ {
		quotes.Get("children").(*Array).Push(o("type", "blockquote", "children", a()))
	}
	if got := ToMarkdown(quotes, nil).(string); len(got) != 3*(MaxDepth+10)-1 {
		t.Errorf("flat block quotes: %d bytes", len(got))
	}
	// A chain of flow containers alone (empty roots): MaxDepth nested containerFlow calls, and one more.
	flowChain := func(n int) *Object {
		node := rootOf()
		for i := 1; i < n; i++ {
			node = rootOf(node)
		}
		return node
	}
	check(t, "MaxDepth flow containers", outcome(func() any { return ToMarkdown(flowChain(MaxDepth), nil) }), "")
	check(t, "one more flow container", outcome(func() any { return ToMarkdown(flowChain(MaxDepth+1), nil) }),
		"RangeError: Maximum call stack size exceeded")

	nested := func(n int) *Options {
		options := &Options{Bullet: "-"}
		for i := 1; i < n; i++ {
			options = &Options{Extensions: []*Options{options}}
		}
		return options
	}
	list := o("type", "list", "children", a(o("type", "listItem", "children", a(para(txt("a"))))))
	check(t, "MaxDepth extensions", outcome(func() any { return ToMarkdown(list, nested(MaxDepth)) }), "- a\n")
	check(t, "one more extension", outcome(func() any { return ToMarkdown(list, nested(MaxDepth+1)) }), "RangeError: Maximum call stack size exceeded")
	if t.Failed() {
		// A configure that does not count its depth fails the check above; it would never leave the extension below,
		// which holds itself, and the test binary would end by a stack that outgrew its limit, not by a test.
		return
	}
	self := &Options{}
	self.Extensions = []*Options{self}
	check(t, "itself", outcome(func() any { return ToMarkdown(list, self) }), "RangeError: Maximum call stack size exceeded")
	check(t, "nil extension", outcome(func() any { return ToMarkdown(list, &Options{Extensions: []*Options{nil}}) }),
		typeError("Cannot read properties of null (reading 'extensions')"))
}

// TestUnsafePatterns checks what only Go can give of a pattern: a source RE2 rejects, an expression made by the caller,
// and a pattern with an empty character, which never returns (in a child process).
func TestUnsafePatterns(t *testing.T) {
	got := outcome(func() any {
		return ToMarkdown(txt("a"), &Options{Unsafe: []*Unsafe{{Character: "a", Before: "("}}})
	})
	if !strings.HasPrefix(got, "SyntaxError: Invalid regular expression: /((?:())a/g: ") {
		t.Errorf("syntax error: %q", got)
	}
	if err := (&SyntaxError{Message: "m"}); err.Error() != "m" {
		t.Errorf("Error() %q", err.Error())
	}
	compiled := regexp.MustCompile("b")
	check(t, "compiled", ToMarkdown(txt("abc"), &Options{Unsafe: []*Unsafe{{Character: "a", Compiled: compiled}}}).(string), "a&#x62;c\n")
	// A pattern that has its expression is not compiled again: its other fields, a source RE2 rejects among them, are
	// not looked at.
	check(t, "compiled and a source that is not", ToMarkdown(txt("abc"), &Options{Unsafe: []*Unsafe{
		{Character: "a", After: "(", Compiled: compiled}}}).(string), "a&#x62;c\n")
	check(t, "go slice", ToMarkdown(para(txt("a%")), &Options{Unsafe: []*Unsafe{{Character: "%", InConstruct: []ConstructName{"phrasing"}}}}).(string), "a\\%\n")
	check(t, "any array", ToMarkdown(para(txt("a%")), &Options{Unsafe: []*Unsafe{{Character: "%", InConstruct: a("x", 5, "phrasing")}}}).(string), "a\\%\n")
	check(t, "no array", ToMarkdown(para(txt("a%")), &Options{Unsafe: []*Unsafe{{Character: "%", InConstruct: a("x")}}}).(string), "a%\n")

	// The expression is kept on the pattern (the original's _compiled); inline code compiles every pattern, also one
	// that is not at a break, before it looks at it.
	kept := &Unsafe{Character: "q"}
	ToMarkdown(para(txt("a")), &Options{Unsafe: []*Unsafe{kept}})
	if kept.Compiled == nil {
		t.Error("the expression is not kept")
	}
	inline := &Unsafe{Character: "q"}
	ToMarkdown(o("type", "inlineCode", "value", "a"), &Options{Unsafe: []*Unsafe{inline}})
	if inline.Compiled == nil {
		t.Error("inline code does not compile a pattern that is not at a break")
	}
	got = outcome(func() any {
		return ToMarkdown(o("type", "inlineCode", "value", "a"), &Options{Unsafe: []*Unsafe{{Character: "q", Before: "["}}})
	})
	if !strings.HasPrefix(got, "SyntaxError: Invalid regular expression: /((?:[))q/g: ") {
		t.Errorf("syntax error in inline code: %q", got)
	}
	// An expression of the caller's that matches the empty string at the end: inline code's search in a value that a
	// CR LF made one shorter starts past its end, and finds nothing (probe5).
	check(t, "past the end", ToMarkdown(para(o("type", "inlineCode", "value", "a\r\n%")), &Options{Unsafe: []*Unsafe{
		{AtBreak: true, Character: "%", Compiled: regexp.MustCompile(`\n%|\z`)}}}).(string), "`a %`\n")

	micromarkspec.NeverReturns(t, map[string]func(){
		"empty character": func() { ToMarkdown(txt("a"), &Options{Unsafe: []*Unsafe{{Character: ""}}}) },
	})
}

// spy is a function value that records its this and its arguments, each call as [this, arguments...], and returns
// result: a ThisCaller that typeof reports as a function.
type spy struct {
	calls  *[][]any
	result any
}

func (s spy) CallThis(this any, args ...any) any {
	*s.calls = append(*s.calls, append([]any{this}, args...))
	return s.result
}

func (spy) JSTypeOf() string { return "function" }

// TestDecodeReplacement checks the decode function that a replace of an identifier's own gets, and its this.
func TestDecodeReplacement(t *testing.T) {
	var seen []any
	identifier := o("replace", func(expression, decode any) any {
		seen = append(seen, expression.(*jsvalue.RegExp).Flags)
		f := decode.(func(...any) any)
		for _, args := range [][]any{{"\\*", "*"}, {"&amp;", Undefined{}, "amp"}, {"&#x41;", Undefined{}, "#x41"},
			{"&#65;", Undefined{}, "#65"}, {"&bogus;", Undefined{}, "bogus"}} {
			seen = append(seen, f(args...))
		}
		return "id"
	})
	check(t, "definition", ToMarkdown(o("type", "definition", "identifier", identifier, "url", "u"), nil).(string), "[id]: u\n")
	want := []any{"gi", "*", "&", "A", "A", "&bogus;"}
	if len(seen) != len(want) {
		t.Fatalf("seen %v", seen)
	}
	for i := range want {
		if seen[i] != want[i] {
			t.Errorf("seen %v, want %v", seen, want)
			break
		}
	}
	var calls [][]any
	self := o("replace", spy{&calls, "id"})
	check(t, "this", ToMarkdown(o("type", "definition", "identifier", self, "url", "u"), nil).(string), "[id]: u\n")
	if len(calls) != 1 || calls[0][0] != any(self) {
		t.Errorf("calls %#v", calls)
	}
	check(t, "no reference", outcome(func() any { return decodeReplacement("&x;", Undefined{}, 5) }), typeError("$2.charCodeAt is not a function"))
	check(t, "undefined reference", outcome(func() any { return decodeReplacement() }), typeError("Cannot read properties of undefined (reading 'charCodeAt')"))
}

// TestNotModelled checks the panics of what the port does not model: a handler's result with a split function of its
// own that returns something, and a peek's result with a charAt function of its own that gives no string.
func TestNotModelled(t *testing.T) {
	split := o("split", func(any) any { return a("a") })
	check(t, "split", outcome(func() any { return ToMarkdown(para(nodeOf("x")), withHandler(returns(split))) }),
		"Error: mdast-util-to-markdown: a split function of a handler's result that returns something is not modelled")
	charAt := o("charAt", func(any) any { return 5.0 })
	got := outcome(func() any {
		return ToMarkdown(para(txt("a"), nodeOf("x")), &Options{Handlers: Handlers{"x": {Handle: returns("x"), Peek: returns(charAt)}}})
	})
	check(t, "charAt", got, "Error: mdast-util-to-markdown: a charAt of a peek's result that gives no string is not modelled")
	charAtString := o("charAt", func(any) any { return "q" })
	got = outcome(func() any {
		return ToMarkdown(para(txt("a"), nodeOf("x")), &Options{Handlers: Handlers{"x": {Handle: returns("x"), Peek: returns(charAtString)}}})
	})
	check(t, "charAt string", got, "ax\n")
}

// TestStateCalls checks calls of the state's functions that only a Go handler makes.
func TestStateCalls(t *testing.T) {
	state := stateOf()
	check(t, "nil map", outcome(func() any { return state.IndentLines("a", nil) }), typeError("map is not a function"))
	check(t, "nil config", outcome(func() any { return state.Safe("a", nil) }), typeError("Cannot read properties of undefined (reading 'before')"))
	check(t, "compile nil", outcome(func() any { return state.CompilePattern(nil) }), typeError("Cannot read properties of null (reading '_compiled')"))
	check(t, "track nil", outcome(func() any { tr := state.CreateTracker(nil); return tr.Move("ab\nc") }), "ab\nc")
	// A CompilePattern of a handler's that takes a nil pattern (the original's null), where the package's own throws:
	// inline code, which compiles each pattern before it looks at it, then reads the pattern's atBreak.
	check(t, "inline code with a nil pattern compiled", outcome(func() any {
		options := withHandler(func(_, _ any, state *State, _ *Info) any {
			compile := state.CompilePattern
			state.CompilePattern = func(pattern *Unsafe) *regexp.Regexp {
				if pattern == nil {
					return regexp.MustCompile("q")
				}
				return compile(pattern)
			}
			return "x"
		})
		options.Unsafe = []*Unsafe{nil}
		return ToMarkdown(para(nodeOf("x"), o("type", "inlineCode", "value", "a")), options)
	}), typeError("Cannot read properties of null (reading 'atBreak')"))
	// A handler that empties the index stack of a running container: the original assigns to its element -1, which is
	// not modelled (nothing is done).
	tree := rootOf(nodeOf("x"), para(txt("a")))
	check(t, "index stack emptied", ToMarkdown(tree, withHandler(func(_, _ any, state *State, _ *Info) any {
		*state.IndexStack = (*state.IndexStack)[:0]
		return "x"
	})).(string), "x\n\na\n")
	// A join function that removes the join functions while they are called.
	check(t, "join removed", outcome(func() any {
		return ToMarkdown(rootOf(para(txt("a")), para(txt("b"))), &Options{Join: []Join{func(_, _, _ any, state *State) any {
			state.Join = nil
			return Undefined{}
		}}})
	}), typeError("state.join[index] is not a function"))
}

// TestValueMethods checks values with methods of their own where the original calls them (probe6): the charCodeAt of
// an inline code value that is an object, called where a pattern matches the value's string (and then its slice, which
// is no function), and the charCodeAt of a handler's result at the root whose length is a typed nil, null (null - 1 is
// -1).
func TestValueMethods(t *testing.T) {
	var calls [][]any
	value := o("charCodeAt", spy{&calls, 10.0})
	check(t, "inline code", outcome(func() any {
		return ToMarkdown(o("type", "inlineCode", "value", value), &Options{Unsafe: []*Unsafe{
			{AtBreak: true, Character: "o", Compiled: regexp.MustCompile("o")}}})
	}), typeError("value.slice is not a function"))
	if len(calls) != 2 || calls[0][0] != any(value) || calls[0][1] != 1.0 || calls[1][1] != 0.0 {
		t.Errorf("inline code calls %#v", calls)
	}
	calls = nil
	result := o("length", (*big.Int)(nil), "charCodeAt", spy{&calls, 10.0})
	if got := ToMarkdown(nodeOf("x"), withHandler(returns(result))); got != any(result) {
		t.Errorf("result %#v", got)
	}
	if len(calls) != 1 || calls[0][0] != any(result) || calls[0][1] != -1.0 {
		t.Errorf("result calls %#v", calls)
	}
}

// TestTracker checks the defaults of a tracker made from no tracking fields or from fields without a position (the
// original's now.line || 1, now.column || 1, lineShift || 0), and its moves, counted in UTF-16 units.
func TestTracker(t *testing.T) {
	state := stateOf()
	for _, fields := range []*TrackFields{nil, {}} {
		if got := state.CreateTracker(fields).Current(); got.Now != (Point{Line: 1, Column: 1}) || got.LineShift != 0 {
			t.Errorf("%v: %+v", fields, got)
		}
	}
	tracker := state.CreateTracker(&TrackFields{LineShift: 3, Now: Point{Line: 2, Column: 5}})
	tracker.Move("é")
	if got := tracker.Current(); got.Now != (Point{Line: 2, Column: 6}) || got.LineShift != 3 {
		t.Errorf("one line: %+v", got)
	}
	tracker.Move("ab\ncé")
	if got := tracker.Current(); got.Now != (Point{Line: 3, Column: 6}) || got.LineShift != 3 {
		t.Errorf("two lines: %+v", got)
	}
}

// TestRepeat checks the bound of String.prototype.repeat in V8 (probe5): a result of at most 2^29 - 24 UTF-16 units,
// counted in units of the string repeated. The count past it is written as a number, not from maxStringLength, so that
// a change of the constant shows.
func TestRepeat(t *testing.T) {
	// Each check ends the test when it fails, and gives the length of a string that was made, not the string: a
	// repeat without its bound makes one string of half a gigabyte then, not three with the copies the serializer
	// makes of the last (the mutation check's watchdog ended such a test above 4 GB).
	for _, c := range []struct {
		name string
		f    func() any
	}{
		{"one more than the most", func() any { return repeat("a", float64(1<<29-23)) }},
		{"two units", func() any { return repeat("ab", float64(1<<28)) }},
		{"thematic break", func() any {
			return ToMarkdown(o("type", "thematicBreak"), &Options{RuleRepetition: float64(1 << 28), RuleSpaces: true})
		}},
	} {
		got := outcome(func() any {
			if s, ok := c.f().(string); ok {
				return float64(len(s))
			}
			return nil
		})
		if want := "RangeError: Invalid string length"; got != want {
			t.Fatalf("%s:\n got %q\nwant %q", c.name, got, want)
		}
	}
	// V8 names the count as it was given: a typed array, which only its string makes a number, by its kind (a
	// Float64Array of Infinity; the cases have the strings and the arrays).
	infinity := jsvalue.NewTypedArray(jsvalue.Float64Array, jsvalue.NewArrayBuffer([]byte{0, 0, 0, 0, 0, 0, 0xF0, 0x7F}), 0)
	check(t, "typed array", outcome(func() any {
		return ToMarkdown(o("type", "thematicBreak"), &Options{RuleRepetition: infinity})
	}), "RangeError: Invalid count value: [object Float64Array]")
}

// TestGoValues checks Go values in a tree: Go number types, Go slices as children, nil pointers.
func TestGoValues(t *testing.T) {
	check(t, "int depth", ToMarkdown(o("type", "heading", "depth", 2, "children", a(txt("a"))), nil).(string), "## a\n")
	check(t, "Go slice", ToMarkdown(o("type", "paragraph", "children", []any{txt("a"), txt("b")}), nil).(string), "ab\n")
	check(t, "nil child", outcome(func() any { return ToMarkdown(rootOf((*Object)(nil)), nil) }), "Error: Cannot handle value `null`, expected node")
	check(t, "int start", ToMarkdown(o("type", "list", "ordered", true, "start", int8(3), "children",
		a(o("type", "listItem", "children", a(para(txt("a")))))), nil).(string), "3. a\n")
	check(t, "bytes children", outcome(func() any { return ToMarkdown(o("type", "root", "children", []byte{65}), nil) }),
		"Error: Cannot handle value `65`, expected node")
}

// compiledAtStart is whether every default pattern was compiled when the package started, before a test made a call
// (a call compiles a pattern it uses that is not, and keeps the expression on it).
var compiledAtStart = func() bool {
	for _, pattern := range unsafePatterns {
		if pattern.Compiled == nil {
			return false
		}
	}
	return true
}()

// TestConcurrent serializes trees on several goroutines at once (the default handlers and unsafe patterns are shared:
// the patterns are compiled when the package starts, so that the calls only read them).
func TestConcurrent(t *testing.T) {
	if !compiledAtStart {
		t.Error("the default patterns are not compiled when the package starts")
	}
	docs := []string{"# a *b*\n\n- c\n- d\n\n> e `f`\n", "1. a\n\n   ```js\n   b\n   ```\n", "[a]: b\n\n![c](d \"e\") [f][a]\n"}
	want := make([]string, len(docs))
	for i, doc := range docs {
		want[i] = ToMarkdown(mdastutilfrommarkdown.FromMarkdown(doc, nil), nil).(string)
	}
	// Options that every goroutine shares, as a program shares an extension's: their patterns are not compiled yet, and
	// the first calls that need one write its expression (under the race detector this fails without the lock).
	shared := &Options{Bullet: "-", Extensions: []*Options{{Unsafe: []*Unsafe{{Character: "q"}, {Character: "z", After: "a"}}}}}
	var wg sync.WaitGroup
	for g := 0; g < 8; g++ {
		wg.Add(1)
		go func(g int) {
			defer wg.Done()
			for j := 0; j < 50; j++ {
				i := (g + j) % len(docs)
				if got := ToMarkdown(mdastutilfrommarkdown.FromMarkdown(docs[i], nil), shared); got == nil {
					t.Error("nil")
				}
				if got := ToMarkdown(para(txt("aqbzac")), shared); got != "a&#x71;b&#x7A;ac\n" {
					t.Errorf("shared patterns: %q", got)
				}
				if got := ToMarkdown(mdastutilfrommarkdown.FromMarkdown(docs[i], nil), nil); got != want[i] {
					t.Errorf("%q: %q, want %q", docs[i], got, want[i])
				}
			}
		}(g)
	}
	wg.Wait()
}
