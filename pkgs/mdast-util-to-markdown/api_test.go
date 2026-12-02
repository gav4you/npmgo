package mdastutiltomarkdown

import (
	"errors"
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

// TestDefaultHandlers checks the map of default handlers: break and hardBreak are one handler, and a handler assigned
// to the map is used by the calls after it, as an assignment to the original's object is.
func TestDefaultHandlers(t *testing.T) {
	if DefaultHandlers["break"] != DefaultHandlers["hardBreak"] {
		t.Error("break and hardBreak are two handlers")
	}
	saved := DefaultHandlers["thematicBreak"]
	defer func() { DefaultHandlers["thematicBreak"] = saved }()
	DefaultHandlers["thematicBreak"] = &Handler{Handle: returns("---")}
	check(t, "replaced", ToMarkdown(o("type", "thematicBreak"), nil).(string), "---\n")
}

func TestHandler(t *testing.T) {
	peek := returns("p")
	h := &Handler{Handle: returns("h"), Peek: peek}
	if got := h.Get("peek"); got == nil {
		t.Error("no peek")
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
	got := outcome(func() any {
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
	check(t, "go slice", ToMarkdown(para(txt("a%")), &Options{Unsafe: []*Unsafe{{Character: "%", InConstruct: []ConstructName{"phrasing"}}}}).(string), "a\\%\n")
	check(t, "any array", ToMarkdown(para(txt("a%")), &Options{Unsafe: []*Unsafe{{Character: "%", InConstruct: a("x", 5, "phrasing")}}}).(string), "a\\%\n")
	check(t, "no array", ToMarkdown(para(txt("a%")), &Options{Unsafe: []*Unsafe{{Character: "%", InConstruct: a("x")}}}).(string), "a%\n")
	micromarkspec.NeverReturns(t, map[string]func(){
		"empty character": func() { ToMarkdown(txt("a"), &Options{Unsafe: []*Unsafe{{Character: ""}}}) },
	})
}

// TestDecodeReplacement checks the decode function that a replace of an identifier's own gets.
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

// TestConcurrent serializes trees on several goroutines at once (the default handlers and unsafe patterns are shared).
func TestConcurrent(t *testing.T) {
	docs := []string{"# a *b*\n\n- c\n- d\n\n> e `f`\n", "1. a\n\n   ```js\n   b\n   ```\n", "[a]: b\n\n![c](d \"e\") [f][a]\n"}
	want := make([]string, len(docs))
	for i, doc := range docs {
		want[i] = ToMarkdown(mdastutilfrommarkdown.FromMarkdown(doc, nil), nil).(string)
	}
	var wg sync.WaitGroup
	for g := 0; g < 8; g++ {
		wg.Add(1)
		go func(g int) {
			defer wg.Done()
			for j := 0; j < 50; j++ {
				i := (g + j) % len(docs)
				if got := ToMarkdown(mdastutilfrommarkdown.FromMarkdown(docs[i], nil), &Options{Bullet: "-"}); got == nil {
					t.Error("nil")
				}
				if got := ToMarkdown(mdastutilfrommarkdown.FromMarkdown(docs[i], nil), nil); got != want[i] {
					t.Errorf("%q: %q, want %q", docs[i], got, want[i])
				}
			}
		}(g)
	}
	wg.Wait()
}
