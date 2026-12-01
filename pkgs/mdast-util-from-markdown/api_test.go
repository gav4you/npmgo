package mdastutilfrommarkdown

import (
	"errors"
	"fmt"
	"math/big"
	"sync"
	"testing"

	"github.com/gav4you/npmgo/internal/js"
	"github.com/gav4you/npmgo/internal/jsvalue"
	"github.com/gav4you/npmgo/internal/mdastspec"
	"github.com/gav4you/npmgo/pkgs/devlop"
	micromarkutiltypes "github.com/gav4you/npmgo/pkgs/micromark-util-types"
)

// panicOf runs f and returns what it panicked with (nil when it returned).
func panicOf(f func()) (p any) {
	defer func() { p = recover() }()
	f()
	return nil
}

// jsonOf is the tree's JSON (JSON.stringify).
func jsonOf(t *testing.T, tree *Object) string {
	t.Helper()
	s, ok := jsvalue.JSONStringify(tree)
	if !ok {
		t.Fatal("a tree without JSON")
	}
	return s
}

// TestExample checks the example of the package's doc.
func TestExample(t *testing.T) {
	got := jsonOf(t, FromMarkdown("## Hello, *World*!", nil))
	want := `{"type":"root","children":[{"type":"heading","depth":2,"children":[{"type":"text","value":"Hello, ",` +
		`"position":{"start":{"line":1,"column":4,"offset":3},"end":{"line":1,"column":11,"offset":10}}},` +
		`{"type":"emphasis","children":[{"type":"text","value":"World","position":{"start":{"line":1,"column":12,` +
		`"offset":11},"end":{"line":1,"column":17,"offset":16}}}],"position":{"start":{"line":1,"column":11,` +
		`"offset":10},"end":{"line":1,"column":18,"offset":17}}},{"type":"text","value":"!","position":{"start":` +
		`{"line":1,"column":18,"offset":17},"end":{"line":1,"column":19,"offset":18}}}],"position":{"start":{"line":1,` +
		`"column":1,"offset":0},"end":{"line":1,"column":19,"offset":18}}}],"position":{"start":{"line":1,"column":1,` +
		`"offset":0},"end":{"line":1,"column":19,"offset":18}}}`
	if got != want {
		t.Errorf("got  %s\nwant %s", got, want)
	}
}

// TestBytes checks markdown in bytes: the same tree as the string, in UTF-8 by default and by label, and Node's
// RangeError for a label it does not know.
func TestBytes(t *testing.T) {
	want := jsonOf(t, FromMarkdown("a *é*", nil))
	for _, encoding := range []string{"", "utf-8", "UTF8"} {
		if got := jsonOf(t, FromMarkdownBytes([]byte("a *é*"), encoding, nil)); got != want {
			t.Errorf("encoding %q: %s", encoding, got)
		}
	}
	if _, ok := panicOf(func() { FromMarkdownBytes([]byte("a"), "nope", nil) }).(*RangeError); !ok {
		t.Error("an unknown label")
	}
}

// TestOptions checks that nil options, empty options and nil extensions are the same as none.
func TestOptions(t *testing.T) {
	want := jsonOf(t, FromMarkdown("# a\n\n- b", nil))
	for name, options := range map[string]*Options{
		"empty":            {},
		"nil extensions":   {MdastExtensions: []MdastExtension{nil, (*Extension)(nil), Extensions{nil, Extensions{}}}},
		"empty extensions": {MdastExtensions: []MdastExtension{&Extension{}, &Extension{Enter: Handles{}}}},
	} {
		if got := jsonOf(t, FromMarkdown("# a\n\n- b", options)); got != want {
			t.Errorf("%s: %s", name, got)
		}
	}
}

// TestMaxDepth checks the bound of nested lists of extensions: MaxDepth nested calls of configure (a list inside
// MaxDepth-1 lists) is the deepest that returns, one more panics with V8's RangeError, as a list that holds itself does.
func TestMaxDepth(t *testing.T) {
	nest := func(n int) MdastExtension {
		var e MdastExtension = &Extension{CanContainEols: []string{"blockquote"}}
		for i := 0; i < n; i++ {
			e = Extensions{e}
		}
		return e
	}
	tree := FromMarkdown("> a\nb", &Options{MdastExtensions: []MdastExtension{nest(MaxDepth - 1)}})
	if got := jsonOf(t, tree); got != jsonOf(t, FromMarkdown("> a\nb", nil)) {
		t.Errorf("extensions within MaxDepth: %s", got)
	}
	var r *RangeError
	if err, _ := panicOf(func() {
		FromMarkdown("a", &Options{MdastExtensions: []MdastExtension{nest(MaxDepth)}})
	}).(error); !errors.As(err, &r) || r.Message != "Maximum call stack size exceeded" {
		t.Errorf("extensions past MaxDepth: %v", err)
	}
	self := Extensions{nil}
	self[0] = self
	if _, ok := panicOf(func() { FromMarkdown("a", &Options{MdastExtensions: []MdastExtension{self}}) }).(*RangeError); !ok {
		t.Error("a list of extensions that holds itself")
	}
}

// TestGoExtension checks an extension written in Go: its handles build nodes with the context's methods, read the
// tokens' text and the data, and a transform changes the tree.
func TestGoExtension(t *testing.T) {
	var seen []string
	ext := &Extension{
		CanContainEols: []string{"percent"},
		Enter: Handles{
			"percent": func(self *CompileContext, token *Token) {
				self.Enter(jsvalue.NewObject("type", "percent", "value", ""), token, nil)
			},
			"percentValue": func(self *CompileContext, token *Token) { self.Buffer() },
		},
		Exit: Handles{
			"percentValue": func(self *CompileContext, token *Token) {
				value := self.Resume()
				node := self.Stack.At(self.Stack.Len() - 1).(*Object)
				node.Set("value", value)
				node.Set("source", self.SliceSerialize(token, false))
			},
			"percent": func(self *CompileContext, token *Token) {
				seen = append(seen, token.Type)
				self.Exit(token, nil)
			},
		},
		Transforms: []Transform{func(tree *Object) *Object {
			tree.Set("transformed", true)
			return nil
		}},
	}
	tree := FromMarkdown("a %b% c", &Options{
		ParseOptions:    ParseOptions{Extensions: mdastspec.SyntaxExtensions(&mdastspec.Syntax{Percent: true})},
		MdastExtensions: []MdastExtension{ext},
	})
	paragraph := tree.Get("children").(*Array).At(0).(*Object)
	percent := paragraph.Get("children").(*Array).At(1).(*Object)
	if percent.Get("type") != "percent" || percent.Get("value") != "" || percent.Get("source") != "b" {
		t.Errorf("the percent node: %s", js.Describe(jsonOf(t, percent)))
	}
	if tree.Get("transformed") != true || len(seen) != 1 {
		t.Errorf("transformed %v, seen %v", tree.Get("transformed"), seen)
	}
}

// TestContextCopies checks that each handle gets a copy of the context: what it assigns to its copy's fields is gone
// after it, and what it changes behind them (the stack, the data) stays.
func TestContextCopies(t *testing.T) {
	var stacks []int
	var data []any
	ext := &Extension{Enter: Handles{
		"emphasisSequence": func(self *CompileContext, token *Token) {
			stacks = append(stacks, self.Stack.Len())
			data = append(data, self.Data.Get("mine"))
			self.Data.Set("mine", len(stacks))
			self.Stack = nil
			self.Data = nil
			self.Config = nil
			self.SliceSerialize = nil
		},
	}}
	FromMarkdown("*a*", &Options{MdastExtensions: []MdastExtension{ext}})
	if len(stacks) != 2 || stacks[0] != stacks[1] || data[0] != (Undefined{}) || data[1] != 1 {
		t.Errorf("stacks %v, data %v", stacks, data)
	}
}

// TestOnEnterErrorAtTheEnd checks that an error handler called at the end of the document gets the compiler's own
// context, whose SliceSerialize panics with the original's TypeError, and nil for left.
func TestOnEnterErrorAtTheEnd(t *testing.T) {
	var left *Token
	var right string
	var sliced any
	ext := &Extension{
		Enter: Handles{"paragraph": func(self *CompileContext, token *Token) {
			self.Enter(jsvalue.NewObject("type", "paragraph", "children", jsvalue.NewArray()), token,
				func(self *CompileContext, l, r *Token) {
					left, right = l, r.Type
					sliced = panicOf(func() { self.SliceSerialize(r, false) })
					*self.TokenStack = (*self.TokenStack)[:0]
				})
		}},
		Exit: Handles{"paragraph": func(*CompileContext, *Token) {}},
	}
	FromMarkdown("a", &Options{MdastExtensions: []MdastExtension{ext}})
	e, ok := sliced.(*TypeError)
	if left != nil || right != "paragraph" || !ok || e.Message != "this.sliceSerialize is not a function" {
		t.Errorf("left %v, right %q, sliced %v", left, right, sliced)
	}
}

// TestDefaultErrors checks the errors of tokens that are not closed properly, and that a panic of a handle passes
// through as it is.
func TestDefaultErrors(t *testing.T) {
	noExit := &Extension{Exit: Handles{"paragraph": func(*CompileContext, *Token) {}}}
	err, _ := panicOf(func() { FromMarkdown("a", &Options{MdastExtensions: []MdastExtension{noExit}}) }).(*Error)
	if err == nil || err.Message != "Cannot close document, a token (`paragraph`, 1:1-1:2) is still open" {
		t.Errorf("a token open at the end: %v", err)
	}
	twice := &Extension{Exit: Handles{"thematicBreak": func(self *CompileContext, token *Token) {
		self.Exit(token, nil)
		self.Exit(token, nil)
	}}}
	err, _ = panicOf(func() { FromMarkdown("***", &Options{MdastExtensions: []MdastExtension{twice}}) }).(*Error)
	if err == nil || err.Message != "Cannot close `thematicBreak` (1:1-1:4): it’s not open" {
		t.Errorf("a token closed when none is open: %v", err)
	}
	mine := errors.New("mine")
	failing := &Extension{Enter: Handles{"paragraph": func(*CompileContext, *Token) { panic(mine) }}}
	if got := panicOf(func() { FromMarkdown("a", &Options{MdastExtensions: []MdastExtension{failing}}) }); got != mine {
		t.Errorf("a handle's panic: %v", got)
	}
}

// TestSpread checks the Spread the compiler gives list and list item tokens, and that a token it never prepared
// (nil) makes a node whose spread is undefined.
func TestSpread(t *testing.T) {
	var spreads []any
	record := func(self *CompileContext, token *Token) {
		if token.Spread == nil {
			spreads = append(spreads, nil)
		} else {
			spreads = append(spreads, *token.Spread)
		}
	}
	ext := &Extension{Exit: Handles{"listUnordered": func(self *CompileContext, token *Token) {
		record(self, token)
		self.Exit(token, nil)
	}, "listItem": func(self *CompileContext, token *Token) {
		record(self, token)
		self.Exit(token, nil)
	}, "blockQuote": func(self *CompileContext, token *Token) {
		record(self, token)
		self.Exit(token, nil)
	}}}
	FromMarkdown("- a\n\n- b\n\n> c", &Options{MdastExtensions: []MdastExtension{ext}})
	if len(spreads) != 4 || spreads[0] != false || spreads[1] != false || spreads[2] != true || spreads[3] != nil {
		t.Errorf("spreads %v", spreads)
	}
	asList := &Extension{Enter: Handles{"blockQuote": func(self *CompileContext, token *Token) {
		self.Config.Enter["listUnordered"](self, token)
	}}}
	tree := FromMarkdown("> c", &Options{MdastExtensions: []MdastExtension{asList}})
	node := tree.Get("children").(*Array).At(0).(*Object)
	if node.Get("type") != "list" || node.Get("spread") != (Undefined{}) {
		t.Errorf("a list of a blockquote token: %v %v", node.Get("type"), node.Get("spread"))
	}
}

// TestEventsWithoutContext checks the TypeError for an event that has no context, which only a syntax extension's
// resolver can make, when a handle reads its sliceSerialize.
func TestEventsWithoutContext(t *testing.T) {
	resolver := func(events *[]*Event, _ *micromarkutiltypes.TokenizeContext) *[]*Event {
		for _, event := range *events {
			if event.Token.Type == "percentValue" {
				event.Context = nil
			}
		}
		return events
	}
	syntax := mdastspec.Percent()
	construct := syntax.Get("text").(*Object).Get("37").(*micromarkutiltypes.Construct)
	construct.ResolveAll = resolver
	ext := &Extension{Exit: Handles{"percentValue": func(*CompileContext, *Token) {}}}
	got := panicOf(func() {
		FromMarkdown("a %b% c", &Options{
			ParseOptions:    ParseOptions{Extensions: []*Object{syntax}},
			MdastExtensions: []MdastExtension{ext},
		})
	})
	if e, ok := got.(*TypeError); !ok || e.Message != "Cannot read properties of undefined (reading 'sliceSerialize')" {
		t.Errorf("an event without a context: %v", got)
	}
}

// TestNilFunctions checks what the original throws for a value that is no function where Go has a nil func: a nil
// transform, and a tokenizer's context without SliceSerialize (which a resolver can give an event) when a handle calls
// it.
func TestNilFunctions(t *testing.T) {
	got := panicOf(func() {
		FromMarkdown("a", &Options{MdastExtensions: []MdastExtension{&Extension{Transforms: []Transform{nil}}}})
	})
	if e, ok := got.(*TypeError); !ok || e.Message != "config.transforms[index] is not a function" {
		t.Errorf("a nil transform: %v", got)
	}

	syntax := mdastspec.Percent()
	syntax.Get("text").(*Object).Get("37").(*micromarkutiltypes.Construct).ResolveAll = func(events *[]*Event,
		_ *micromarkutiltypes.TokenizeContext) *[]*Event {
		for _, event := range *events {
			if event.Token.Type == "percentValue" {
				event.Context = micromarkutiltypes.NewTokenizeContext()
			}
		}
		return events
	}
	var sliced any
	ext := &Extension{Exit: Handles{"percentValue": func(self *CompileContext, token *Token) {
		sliced = panicOf(func() { self.SliceSerialize(token, false) })
	}}}
	FromMarkdown("a %b% c", &Options{
		ParseOptions:    ParseOptions{Extensions: []*Object{syntax}},
		MdastExtensions: []MdastExtension{ext},
	})
	if e, ok := sliced.(*TypeError); !ok || e.Message != "this.sliceSerialize is not a function" {
		t.Errorf("a context without SliceSerialize: %v", sliced)
	}
}

// replacer is a function value that records its this and its arguments (internal/jsop's ThisCaller).
type replacer struct {
	this any
	args []any
}

func (r *replacer) JSTypeOf() string { return "function" }

func (r *replacer) CallThis(this any, args ...any) any {
	r.this, r.args = this, args
	return "replaced"
}

// firstOfType is the first node of the type in the tree, depth first.
func firstOfType(node any, typ string) *Object {
	o, ok := node.(*Object)
	if !ok {
		return nil
	}
	if o.Get("type") == typ {
		return o
	}
	if children, ok := o.Get("children").(*Array); ok {
		for _, child := range children.Items() {
			if found := firstOfType(child, typ); found != nil {
				return found
			}
		}
	}
	return nil
}

// TestReplaceOfAResumedValue checks the original's `data.replace(...)` for a resumed value that is an object with a
// replace function of its own: the function is called on the value, with a regular expression (the original's for
// fenced code, and for indented code) and "", and the code's value is what it returns. The parity cases show that the
// function is called and its result used; a function of the oracle cannot show its arguments, so they are checked
// here, against the original's source.
func TestReplaceOfAResumedValue(t *testing.T) {
	for _, c := range []struct{ doc, source string }{
		{"```\nb\n```", `^(\r?\n|\r)|(\r?\n|\r)$`},
		{"- a\n\n      code\n- b", `(\r?\n|\r)$`},
	} {
		r := &replacer{}
		data := jsvalue.NewObject("replace", r)
		ext := &Extension{Exit: Handles{"codeFlowValue": func(self *CompileContext, token *Token) {
			self.Config.Exit["data"](self, token)
			self.Stack.Pop()
			self.Stack.Push(jsvalue.NewObject("value", data))
		}}}
		tree := FromMarkdown(c.doc, &Options{MdastExtensions: []MdastExtension{ext}})
		code := firstOfType(tree, "code")
		if code == nil || code.Get("value") != "replaced" {
			t.Errorf("%q: the code node is %v", c.doc, code)
		}
		if len(r.args) != 2 || r.this != any(data) || r.args[1] != "" {
			t.Errorf("%q: called on %v with %v", c.doc, r.this, r.args)
			continue
		}
		if regex, ok := r.args[0].(*jsvalue.RegExp); !ok || regex.Source != c.source || regex.Flags != "g" {
			t.Errorf("%q: the regular expression is %v", c.doc, r.args[0])
		}
	}
}

// TestListExitWithoutEnter checks the exit of a list whose enter a resolver took away: the development build's
// assertion, and in the default one the TypeError of reading events[undefined][1].
func TestListExitWithoutEnter(t *testing.T) {
	syntax := mdastspec.Percent()
	syntax.Get("text").(*Object).Get("37").(*micromarkutiltypes.Construct).ResolveAll = func(events *[]*Event,
		_ *micromarkutiltypes.TokenizeContext) *[]*Event {
		for _, event := range *events {
			if event.Kind == "exit" && event.Token.Type == "percentValue" {
				// A token of its own: an enter and its exit share theirs.
				event.Token = &Token{Type: "listUnordered", Start: event.Token.Start, End: event.Token.End}
			}
		}
		return events
	}
	got := panicOf(func() { FromMarkdown("a %b% c", &Options{ParseOptions: ParseOptions{Extensions: []*Object{syntax}}}) })
	if devlop.Development {
		if e, ok := got.(*AssertionError); !ok || e.Message != "expected list to be open" {
			t.Errorf("development build: %v", got)
		}
	} else if e, ok := got.(*TypeError); !ok || e.Message != "Cannot read properties of undefined (reading '1')" {
		t.Errorf("default build: %v", got)
	}
}

// hostNode is a node that is a host object (internal/js's Getter and Haser) with an assignment and a delete of its
// own: the compiler's `node[key] = value` and `delete node[key]` reach its Set and Delete.
type hostNode struct {
	props   *Object
	sets    []string
	deletes []string
}

func (h *hostNode) Get(key string) any  { return h.props.Get(key) }
func (h *hostNode) Has(key string) bool { return h.props.Has(key) }
func (h *hostNode) Set(key string, value any) {
	h.sets = append(h.sets, key)
	h.props.Set(key, value)
}
func (h *hostNode) Delete(key string) bool {
	h.deletes = append(h.deletes, key)
	return h.props.Delete(key)
}

// TestHostNode checks a host object as a node: the compiler assigns its position through its Set, reads it back
// through its Get, gives it children, and deletes the fields of a link that is no reference through its Delete.
func TestHostNode(t *testing.T) {
	host := &hostNode{props: jsvalue.NewObject("type", "link", "children", jsvalue.NewArray(), "identifier", "i", "label", "l")}
	ext := &Extension{
		Enter: Handles{"emphasis": func(self *CompileContext, token *Token) { self.Enter(host, token, nil) }},
		Exit:  Handles{"emphasis": func(self *CompileContext, token *Token) { self.Config.Exit["link"](self, token) }},
	}
	tree := FromMarkdown("*a*", &Options{MdastExtensions: []MdastExtension{ext}})
	paragraph := tree.Get("children").(*Array).At(0).(*Object)
	if paragraph.Get("children").(*Array).At(0) != any(host) {
		t.Errorf("the paragraph's children: %v", paragraph.Get("children"))
	}
	if len(host.sets) != 1 || host.sets[0] != "position" || len(host.deletes) != 2 || host.deletes[0] != "identifier" ||
		host.deletes[1] != "label" {
		t.Errorf("sets %v, deletes %v", host.sets, host.deletes)
	}
	position, _ := host.props.Get("position").(*Object)
	if position == nil || jsonOf(t, position) != `{"start":{"line":1,"column":1,"offset":0},"end":{"line":1,"column":4,"offset":3}}` ||
		host.props.Has("identifier") || host.props.Get("children").(*Array).Len() != 1 {
		t.Errorf("the host's properties: %v", host.props.Keys())
	}
}

// TestTypedNils checks that a nil pointer of a Go type is null where the compiler meets it: as a node (an assignment
// to null), and as a node's children (a read of null, and its push).
func TestTypedNils(t *testing.T) {
	run := func(handles Handles) any {
		return panicOf(func() { FromMarkdown("a", &Options{MdastExtensions: []MdastExtension{&Extension{Enter: handles}}}) })
	}
	message := func(p any) string {
		if e, ok := p.(*TypeError); ok {
			return e.Message
		}
		return fmt.Sprint(p)
	}
	for name, node := range map[string]any{
		"*Object": (*Object)(nil), "*big.Int": (*big.Int)(nil), "*Array": (*Array)(nil), "host": (*hostNode)(nil),
	} {
		got := run(Handles{"paragraph": func(self *CompileContext, token *Token) { self.Enter(node, token, nil) }})
		if message(got) != "Cannot set properties of null (setting 'position')" {
			t.Errorf("a nil %s entered: %v", name, got)
		}
	}
	nilChildren := func() *Object { return jsvalue.NewObject("type", "x", "children", (*Array)(nil)) }
	got := run(Handles{"paragraph": func(self *CompileContext, token *Token) { self.Enter(nilChildren(), token, nil) }})
	if message(got) != "Cannot read properties of null (reading 'length')" {
		t.Errorf("data under a nil *Array: %v", got)
	}
	got = run(Handles{"paragraph": func(self *CompileContext, token *Token) {
		self.Enter(nilChildren(), token, nil)
		self.Enter(jsvalue.NewObject("type", "y"), token, nil)
	}})
	if message(got) != "Cannot read properties of null (reading 'push')" {
		t.Errorf("a node entered under a nil *Array: %v", got)
	}
}

// TestGoSliceChildren checks the limit of a Go slice as a node's children: it is an array that nothing else holds, so
// what the compiler pushes onto it is lost (an *Array holds it).
func TestGoSliceChildren(t *testing.T) {
	node := jsvalue.NewObject("type", "x", "children", []any{})
	ext := &Extension{Enter: Handles{"paragraph": func(self *CompileContext, token *Token) { self.Enter(node, token, nil) }}}
	FromMarkdown("a", &Options{MdastExtensions: []MdastExtension{ext}})
	if children, ok := node.Get("children").([]any); !ok || len(children) != 0 {
		t.Errorf("the children: %v", node.Get("children"))
	}
}

// TestNilTokens checks a nil token, the original's undefined: V8's TypeError for the first property the compiler
// reads of it.
func TestNilTokens(t *testing.T) {
	leaf := func() *Object { return jsvalue.NewObject("type", "x", "children", jsvalue.NewArray()) }
	for name, c := range map[string]struct {
		kind   string
		handle Handle
		want   string
	}{
		"Enter":                  {"enter", func(self *CompileContext, _ *Token) { self.Enter(leaf(), nil, nil) }, "start"},
		"Exit with a token open": {"exit", func(self *CompileContext, _ *Token) { self.Exit(nil, nil) }, "type"},
		"Exit with nothing open": {"exit", func(self *CompileContext, _ *Token) {
			*self.TokenStack = (*self.TokenStack)[:0]
			self.Exit(nil, nil)
		}, "type"},
		"Exit of a tuple without a token": {"exit", func(self *CompileContext, token *Token) {
			*self.TokenStack = append(*self.TokenStack, TokenTuple{})
			self.Exit(token, nil)
		}, "type"},
		"a list item's opener": {"enter", func(self *CompileContext, _ *Token) { self.Config.Enter["listItem"](self, nil) }, "_spread"},
		"a list's opener":      {"enter", func(self *CompileContext, _ *Token) { self.Config.Enter["listUnordered"](self, nil) }, "type"},
		"a handle that sets an end": {"exit", func(self *CompileContext, _ *Token) {
			self.Config.Exit["characterReference"](self, nil)
		}, "end"},
		"the end of the document": {"exit", func(self *CompileContext, _ *Token) {
			*self.TokenStack = append((*self.TokenStack)[:0], TokenTuple{})
		}, "type"},
	} {
		ext := &Extension{}
		if c.kind == "enter" {
			ext.Enter = Handles{"paragraph": c.handle}
		} else {
			ext.Exit = Handles{"paragraph": c.handle}
		}
		got := panicOf(func() { FromMarkdown("a", &Options{MdastExtensions: []MdastExtension{ext}}) })
		if e, ok := got.(*TypeError); !ok || e.Message != "Cannot read properties of undefined (reading '"+c.want+"')" {
			t.Errorf("%s: %v, want the read of %s", name, got, c.want)
		}
	}
}

// TestEventsMadeByHand checks the compiler on events that micromark does not give (a resolver could): a hole among
// them, an event without a token, a single event (the root's end is the second-to-last event's), and a kind that is
// neither enter nor exit, for which the configuration has no handles. The messages are those of the original's
// expressions (`events[index][1].type`, `events[events.length - 2][1].end`, `own.call(handler, ...)`), by reading it:
// the oracle cannot make such events.
func TestEventsMadeByHand(t *testing.T) {
	context := micromarkutiltypes.NewTokenizeContext()
	event := func(kind, typ string) *Event { return &Event{Kind: kind, Token: &Token{Type: typ}, Context: context} }
	for name, c := range map[string]struct {
		events []*Event
		want   string
	}{
		"a hole":       {[]*Event{event("enter", "nope"), nil, event("exit", "nope")}, "Cannot read properties of undefined (reading '1')"},
		"no token":     {[]*Event{{Kind: "enter", Context: context}, event("exit", "nope")}, "Cannot read properties of undefined (reading 'type')"},
		"one event":    {[]*Event{event("enter", "nope")}, "Cannot read properties of undefined (reading '1')"},
		"another kind": {[]*Event{event("other", "nope"), event("exit", "nope")}, "Cannot convert undefined or null to object"},
	} {
		got := panicOf(func() { compiler(nil)(&c.events) })
		if e, ok := got.(*TypeError); !ok || e.Message != c.want {
			t.Errorf("%s: %v, want %s", name, got, c.want)
		}
	}
	// An event that a handle takes away while the compiler runs (it holds the events): the second loop reads its kind.
	var taken []*Event
	take := &Extension{Enter: Handles{"nope": func(*CompileContext, *Token) { taken[1] = nil }}}
	taken = []*Event{event("enter", "nope"), event("exit", "nope")}
	got := panicOf(func() { compiler([]MdastExtension{take})(&taken) })
	if e, ok := got.(*TypeError); !ok || e.Message != "Cannot read properties of undefined (reading '0')" {
		t.Errorf("an event taken away: %v", got)
	}
	// Two events of a type without handles: an empty root, from the first one's start to the first one's end.
	events := []*Event{event("enter", "nope"), event("exit", "nope")}
	events[0].Token.Start = Point{Line: 2, Column: 3, Offset: 4}
	events[0].Token.End = Point{Line: 5, Column: 6, Offset: 7}
	if got := jsonOf(t, compiler(nil)(&events)); got != `{"type":"root","children":[],"position":{"start":{"line":2,"column":3,"offset":4},"end":{"line":5,"column":6,"offset":7}}}` {
		t.Errorf("two events: %s", got)
	}
}

// TestAssertions checks an assertion of the development build, which the default build does not make (it throws
// V8's TypeError further on).
func TestAssertions(t *testing.T) {
	leaf := &Extension{Enter: Handles{"paragraph": func(self *CompileContext, token *Token) {
		self.Enter(jsvalue.NewObject("type", "leaf"), token, nil)
	}}}
	got := panicOf(func() { FromMarkdown("a", &Options{MdastExtensions: []MdastExtension{leaf}}) })
	if devlop.Development {
		if e, ok := got.(*AssertionError); !ok || e.Message != "expected parent on stack" {
			t.Errorf("development build: %v", got)
		}
	} else if e, ok := got.(*TypeError); !ok || e.Message != "Cannot read properties of undefined (reading 'length')" {
		t.Errorf("default build: %v", got)
	}
}

// TestConcurrent runs FromMarkdown from several goroutines at once (run it with -race).
func TestConcurrent(t *testing.T) {
	doc := "# a\n\n- b *c*\n- [d](e)\n\n```f\ng\n```\n\n> h &amp; i"
	want := jsonOf(t, FromMarkdown(doc, nil))
	var wg sync.WaitGroup
	for g := 0; g < 8; g++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			for i := 0; i < 20; i++ {
				got, _ := jsvalue.JSONStringify(FromMarkdown(doc, nil))
				if got != want {
					t.Errorf("got %s", got)
					return
				}
			}
		}()
	}
	wg.Wait()
}
