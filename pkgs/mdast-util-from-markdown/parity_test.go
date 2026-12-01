package mdastutilfrommarkdown

import (
	"encoding/hex"
	"encoding/json"
	"strings"
	"testing"

	"github.com/gav4you/npmgo/internal/js"
	"github.com/gav4you/npmgo/internal/jsvalue"
	"github.com/gav4you/npmgo/internal/mdastspec"
	"github.com/gav4you/npmgo/internal/micromarkspec"
	"github.com/gav4you/npmgo/pkgs/devlop"
)

// TestParityVersions checks the recording is of mdast-util-from-markdown 2.0.3 and the packages it loads at the
// versions micromark's recordings are of, made with Node v25.9.0.
func TestParityVersions(t *testing.T) {
	_, e := mdastspec.Load(t)
	want := map[string]string{
		"mdast-util-from-markdown":      "2.0.3",
		"mdast-util-to-string":          "4.0.0",
		"unist-util-stringify-position": "4.0.0",
		"micromark-util-decode-string":  "2.0.1",
	}
	for name, version := range micromarkspec.MicromarkVersions {
		want[name] = version
	}
	for name, version := range want {
		if got := e.Packages[name]; got != version {
			t.Errorf("recorded %s %q, want %q", name, got, version)
		}
	}
	if len(e.Packages) != len(want) {
		t.Errorf("the recording is of %d packages, want %d", len(e.Packages), len(want))
	}
	if e.RecordedWith.Node != "v25.9.0" {
		t.Errorf("recorded with Node %s", e.RecordedWith.Node)
	}
}

// treeJSON is what the oracle records of a tree: its JSON (JSON.stringify), or {"t": [name, message]}.
func treeJSON(f func() *Object) (out any) {
	defer func() {
		if r := recover(); r != nil {
			out = map[string]any{"t": mdastspec.ErrorOf(r)}
		}
	}()
	s, ok := jsvalue.JSONStringify(f())
	if !ok {
		mdastspec.Fail("a tree without JSON")
	}
	return s
}

// corpus is the documents of micromark's corpus, in the oracle's order.
func corpus(t *testing.T) []string {
	_, c := micromarkspec.LoadParse(t)
	return c.Corpus
}

// TestParityCorpus checks the tree of each document of micromark's corpus.
func TestParityCorpus(t *testing.T) {
	_, e := mdastspec.Load(t)
	docs := corpus(t)
	if len(docs) != len(e.Corpus) || len(docs) == 0 {
		t.Fatalf("%d documents, %d recorded", len(docs), len(e.Corpus))
	}
	for i, doc := range docs {
		got := treeJSON(func() *Object { return FromMarkdown(doc, nil) })
		if !mdastspec.Same(got, e.Corpus[i]) {
			t.Errorf("%q:\n got %s\nwant %s", doc, mdastspec.JSON(got), e.Corpus[i])
		}
	}
}

// TestParityRandom checks the hash of the tree of each of micromark's random documents, which the recording has the
// hash of.
func TestParityRandom(t *testing.T) {
	_, e := mdastspec.Load(t)
	p, _ := micromarkspec.LoadParse(t)
	items := make([]any, len(p.RandomDocs))
	for i, doc := range p.RandomDocs {
		items[i] = doc
	}
	docs, _ := jsvalue.JSONStringify(jsvalue.NewArray(items...))
	if got := mdastspec.Hash(docs); got != e.RandomDocs {
		t.Fatalf("the random documents hash to %s, recorded %s", got, e.RandomDocs)
	}
	if len(p.RandomDocs) != len(e.Random) {
		t.Fatalf("%d documents, %d recorded", len(p.RandomDocs), len(e.Random))
	}
	for i, doc := range p.RandomDocs {
		s, _ := jsvalue.JSONStringify(FromMarkdown(doc, nil))
		if got := mdastspec.Hash(s); got != e.Random[i] {
			t.Errorf("%q: %s, recorded %s", doc, got, e.Random[i])
		}
	}
}

// TestParityBytes checks the trees of markdown in bytes, in the encodings the cases give.
func TestParityBytes(t *testing.T) {
	c, e := mdastspec.Load(t)
	for i, b := range c.Bytes {
		value, err := hex.DecodeString(b.Hex)
		if err != nil {
			t.Fatal(err)
		}
		encoding := ""
		if b.Encoding != nil {
			encoding = *b.Encoding
		}
		got := treeJSON(func() *Object { return FromMarkdownBytes(value, encoding, nil) })
		if !mdastspec.Same(got, e.Bytes[i]) {
			t.Errorf("%s in %v:\n got %s\nwant %s", b.Hex, encoding, mdastspec.JSON(got), e.Bytes[i])
		}
	}
}

// TestParitySyntax checks the trees of documents parsed with syntax extensions (constructs turned off, the cases'
// text construct at % and flow constructs at $, ^ and @) and without, under the build the test runs in (micromark's
// development build rejects the construct at $).
func TestParitySyntax(t *testing.T) {
	c, e := mdastspec.Load(t)
	want := make([][]json.RawMessage, len(e.Syntax))
	for i, list := range e.Syntax {
		want[i] = append([]json.RawMessage(nil), list...)
	}
	if devlop.Development {
		for _, d := range e.SyntaxDevelopment {
			var i, j int
			mdastspec.Decode(d[0], &i)
			mdastspec.Decode(d[1], &j)
			want[i][j] = d[2]
		}
	}
	for i := range c.Syntax {
		s := &c.Syntax[i]
		if len(s.Docs) != len(want[i]) {
			t.Fatalf("syntax %d: %d documents, %d recorded", i, len(s.Docs), len(want[i]))
		}
		for j, doc := range s.Docs {
			got := treeJSON(func() *Object {
				return FromMarkdown(doc, &Options{ParseOptions: ParseOptions{Extensions: mdastspec.SyntaxExtensions(s)}})
			})
			if !mdastspec.Same(got, want[i][j]) {
				t.Errorf("syntax %d %q:\n got %s\nwant %s", i, doc, mdastspec.JSON(got), want[i][j])
			}
		}
	}
}

// TestParityScripted runs the scripted cases: mdast extensions whose handles, error handlers and transforms do what
// their scripts say to the compiler's context and the tree, and log what they see (see internal/mdastspec). Each case
// has a record for the build the test runs in.
func TestParityScripted(t *testing.T) {
	c, e := mdastspec.Load(t)
	column := 1
	if devlop.Development {
		column = 2
	}
	for i := range c.Cases {
		kase := &c.Cases[i]
		got := runScripted(kase)
		if want := e.Cases[i][column]; !mdastspec.Same(got, want) {
			t.Errorf("%s:\n got %s\nwant %s", kase.Name, mdastspec.JSON(got), want)
		}
	}
}

// runScripted runs a scripted case and returns its record.
func runScripted(kase *mdastspec.Case) map[string]any {
	r := &runner{kase: kase, st: mdastspec.NewState()}
	out := map[string]any{}
	func() {
		defer func() {
			if rec := recover(); rec != nil {
				out["throw"] = mdastspec.ErrorOf(rec)
			}
		}()
		options := &Options{}
		if kase.Syntax != nil {
			options.Extensions = mdastspec.SyntaxExtensions(kase.Syntax)
		}
		for _, spec := range kase.Mdast {
			options.MdastExtensions = append(options.MdastExtensions, r.extensionOf(spec))
		}
		out["tree"] = r.st.Describe(FromMarkdown(kase.Doc, options))
	}()
	out["log"] = r.st.Entries()
	return out
}

// runner runs the scripts of a case.
type runner struct {
	kase *mdastspec.Case
	st   *mdastspec.State
}

func (r *runner) script(id string) json.RawMessage {
	raw, ok := r.kase.Scripts[id]
	if !ok {
		mdastspec.Fail(r.kase.Name + ": no script " + id)
	}
	return raw
}

func (r *runner) ops(id string) []json.RawMessage {
	var ops []json.RawMessage
	mdastspec.Decode(r.script(id), &ops)
	return ops
}

// extensionOf builds an item of MdastExtensions from its spec: null (a nil *Extension), an extension, or a list.
func (r *runner) extensionOf(raw json.RawMessage) MdastExtension {
	var v any
	mdastspec.Decode(raw, &v)
	switch v.(type) {
	case nil:
		return (*Extension)(nil)
	case []any:
		var items []json.RawMessage
		mdastspec.Decode(raw, &items)
		list := Extensions{}
		for _, item := range items {
			list = append(list, r.extensionOf(item))
		}
		return list
	}
	var spec map[string]json.RawMessage
	mdastspec.Decode(raw, &spec)
	ext := &Extension{}
	for key, value := range spec {
		isNull := string(value) == "null"
		switch key {
		case "canContainEols":
			if !isNull {
				mdastspec.Decode(value, &ext.CanContainEols)
			}
		case "enter", "exit":
			if isNull {
				continue
			}
			var types map[string]*string
			mdastspec.Decode(value, &types)
			handles := Handles{}
			for typ, id := range types {
				if id == nil {
					handles[typ] = nil
				} else {
					handles[typ] = r.handle(*id)
				}
			}
			if key == "enter" {
				ext.Enter = handles
			} else {
				ext.Exit = handles
			}
		case "transforms":
			if isNull {
				continue
			}
			var ids []string
			mdastspec.Decode(value, &ids)
			ext.Transforms = []Transform{}
			for _, id := range ids {
				ext.Transforms = append(ext.Transforms, r.transform(id))
			}
		default:
			mdastspec.Fail("unknown extension key " + key)
		}
	}
	return ext
}

// handle is a handle that logs ["h", id, token type] and runs its script.
func (r *runner) handle(id string) Handle {
	ops := r.ops(id)
	return func(self *CompileContext, token *Token) {
		r.st.Log("h", id, token.Type)
		r.run(ops, self, token, nil)
	}
}

// onError is an error handler that logs ["e", id, left's type or null, right's type] and runs its script with right as
// the token.
func (r *runner) onError(id string) func(self *CompileContext, left, right *Token) {
	ops := r.ops(id)
	return func(self *CompileContext, left, right *Token) {
		var leftType any
		if left != nil {
			leftType = left.Type
		}
		if right == nil {
			panic(js.ReadError(Undefined{}, "type"))
		}
		r.st.Log("e", id, leftType, right.Type)
		r.run(ops, self, right, nil)
	}
}

// transform is a transform that logs ["t", id], runs its script with the tree and returns what its ret says.
func (r *runner) transform(id string) Transform {
	var t mdastspec.Transform
	mdastspec.Decode(r.script(id), &t)
	return func(tree *Object) *Object {
		r.st.Log("t", id)
		r.run(t.Ops, nil, nil, tree)
		switch t.Ret {
		case "same":
			return tree
		case "undef", "null", "false", "zero", "empty":
			return nil
		case "new":
			return jsvalue.NewObject("type", "root", "children", jsvalue.NewArray())
		}
		mdastspec.Fail("unknown ret " + t.Ret)
		return nil
	}
}

// pointOf is [line, column, offset].
func pointOf(p Point) []any { return []any{float64(p.Line), float64(p.Column), float64(p.Offset)} }

// specStack is this.stack, whose key the expression reads next: for an undefined stack, V8's TypeError.
func specStack(self *CompileContext, key string) *Array {
	if self.Stack == nil {
		panic(js.ReadError(Undefined{}, key))
	}
	return self.Stack
}

// nth is `this.stack[this.stack.length - n]`.
func nth(self *CompileContext, n int) any {
	s := specStack(self, "length")
	return s.At(s.Len() - n)
}

// openToken is `this.tokenStack[this.tokenStack.length - 1][0]`.
func openToken(self *CompileContext) *Token {
	if self.TokenStack == nil {
		panic(js.ReadError(Undefined{}, "length"))
	}
	if len(*self.TokenStack) == 0 {
		panic(js.ReadError(Undefined{}, "0"))
	}
	return (*self.TokenStack)[len(*self.TokenStack)-1].Token
}

// slice is this.sliceSerialize(token, tabs).
func slice(self *CompileContext, token *Token, tabs bool) string {
	if self.SliceSerialize == nil {
		panic(js.NotAFunction("this.sliceSerialize"))
	}
	return self.SliceSerialize(token, tabs)
}

// handlesOf is this.config[kind], whose key the expression reads next (`this.config` undefined: V8's TypeError).
func handlesOf(self *CompileContext, kind string) Handles {
	if self.Config == nil {
		panic(js.ReadError(Undefined{}, kind))
	}
	switch kind {
	case "enter":
		return self.Config.Enter
	case "exit":
		return self.Config.Exit
	}
	mdastspec.Fail("unknown kind " + kind)
	return nil
}

// run runs the ops of a script with self, token and tree, as parity/oracle_mdast.cjs's run does.
func (r *runner) run(ops []json.RawMessage, self *CompileContext, token *Token, tree *Object) {
	for _, raw := range ops {
		var op []json.RawMessage
		mdastspec.Decode(raw, &op)
		var name string
		mdastspec.Decode(op[0], &name)
		str := func(i int) string {
			var s string
			if i < len(op) {
				mdastspec.Decode(op[i], &s)
			}
			return s
		}
		num := func(i int) int {
			var n int
			mdastspec.Decode(op[i], &n)
			return n
		}
		if self == nil && name != "tree" && name != "setRoot" && name != "throw" {
			mdastspec.Fail(r.kase.Name + ": " + name + " without this")
		}
		switch name {
		case "enter":
			value := r.st.Build(op[1])
			var onError OnEnterError
			if id := str(2); id != "" {
				onError = r.onError(id)
			}
			self.Enter(value, token, onError)
		case "exit":
			t := token
			if str(2) == "open" {
				t = openToken(self)
			}
			var onError OnExitError
			if id := str(1); id != "" {
				onError = r.onError(id)
			}
			self.Exit(t, onError)
		case "buffer":
			self.Buffer()
		case "resume":
			r.st.Log("resume", r.st.Describe(self.Resume()))
		case "slice":
			r.st.Log("slice", slice(self, token, len(op) > 1 && string(op[1]) == "true"))
		case "sliceInto":
			target := nth(self, num(1))
			value := slice(self, token, false)
			mdastspec.SetProperty(target, str(2), value)
		case "resumeInto":
			value := self.Resume()
			mdastspec.SetProperty(nth(self, num(1)), str(2), value)
		case "token":
			spread := token.Spread != nil && *token.Spread
			r.st.Log("token", token.Type, pointOf(token.Start), pointOf(token.End), spread)
		case "stack":
			s := specStack(self, "length")
			items := []any{}
			for _, n := range s.Items() {
				if o, ok := n.(*Object); ok {
					items = append(items, r.st.Describe(o.Get("type")))
				} else {
					items = append(items, r.st.Describe(n))
				}
			}
			r.st.Log("stack", float64(s.Len()), items)
		case "tokens":
			if self.TokenStack == nil {
				panic(js.ReadError(Undefined{}, "map"))
			}
			items := []any{}
			for _, tt := range *self.TokenStack {
				if tt.Token == nil {
					panic(js.ReadError(Undefined{}, "type"))
				}
				items = append(items, []any{tt.Token.Type, tt.OnError != nil})
			}
			r.st.Log("tokens", items)
		case "data":
			var data any = Undefined{}
			if self.Data != nil {
				data = self.Data
			}
			r.st.Log("data", r.st.Describe(data))
		case "top":
			r.st.Log("top", r.st.Describe(nth(self, num(1))))
		case "pop":
			specStack(self, "pop").Pop()
		case "push":
			s := specStack(self, "push")
			s.Push(r.st.Build(op[1]))
		case "set":
			target := nth(self, num(1))
			value := r.st.Build(op[3])
			mdastspec.SetProperty(target, str(2), value)
		case "del":
			mdastspec.DeleteProperty(nth(self, num(1)), str(2))
		case "setData":
			value := r.st.Build(op[2])
			if self.Data == nil {
				panic(js.SetError(Undefined{}, str(1)))
			}
			self.Data.Put(str(1), value)
		case "call":
			t := token
			if str(3) == "open" {
				t = openToken(self)
			}
			handles := handlesOf(self, str(1))
			if handles == nil {
				panic(js.ReadError(Undefined{}, str(2)))
			}
			handle, ok := handles[str(2)]
			if !ok || handle == nil {
				panic(js.ReadError(Undefined{}, "call"))
			}
			handle(self, t)
		case "throw":
			panic(&jsvalue.Error{Message: str(1)})
		case "setThis":
			value := r.st.Build(op[2])
			_, undefined := value.(Undefined)
			switch field := str(1); {
			case field == "stack" && undefined:
				self.Stack = nil
			case field == "stack":
				self.Stack = value.(*Array)
			case field == "tokenStack" && undefined:
				self.TokenStack = nil
			case field == "tokenStack" && value.(*Array).Len() == 0:
				self.TokenStack = &[]TokenTuple{}
			case field == "data" && undefined:
				self.Data = nil
			case field == "data":
				self.Data = value.(*Object)
			case field == "sliceSerialize" && undefined:
				self.SliceSerialize = nil
			case field == "config" && undefined:
				self.Config = nil
			default:
				mdastspec.Fail("setThis " + field + " to " + string(op[2]))
			}
		case "configSet":
			var h Handle
			if string(op[3]) != "null" {
				h = r.handle(str(3))
			}
			handles := handlesOf(self, str(1))
			if handles == nil {
				panic(js.SetError(Undefined{}, str(2)))
			}
			handles[str(2)] = h
		case "configDel":
			handles := handlesOf(self, str(1))
			if handles == nil {
				panic(js.TypeError("Cannot convert undefined or null to object"))
			}
			delete(handles, str(2))
		case "configEol":
			if self.Config == nil {
				panic(js.ReadError(Undefined{}, "canContainEols"))
			}
			if self.Config.CanContainEols == nil {
				panic(js.ReadError(Undefined{}, "push"))
			}
			self.Config.CanContainEols = append(self.Config.CanContainEols, str(1))
		case "configKill":
			if self.Config == nil {
				panic(js.SetError(Undefined{}, str(1)))
			}
			switch str(1) {
			case "enter":
				self.Config.Enter = nil
			case "exit":
				self.Config.Exit = nil
			case "canContainEols":
				self.Config.CanContainEols = nil
			case "transforms":
				self.Config.Transforms = nil
			default:
				mdastspec.Fail("configKill " + str(1))
			}
		case "configTransform":
			fn := r.transform(str(1))
			if self.Config == nil {
				panic(js.ReadError(Undefined{}, "transforms"))
			}
			if self.Config.Transforms == nil {
				panic(js.ReadError(Undefined{}, "push"))
			}
			self.Config.Transforms = append(self.Config.Transforms, fn)
		case "tokenPop":
			if self.TokenStack == nil {
				panic(js.ReadError(Undefined{}, "pop"))
			}
			if n := len(*self.TokenStack); n > 0 {
				*self.TokenStack = (*self.TokenStack)[:n-1]
			}
		case "tokenPush":
			if self.TokenStack == nil {
				panic(js.ReadError(Undefined{}, "push"))
			}
			var onError OnEnterError
			if id := str(1); id != "" {
				onError = r.onError(id)
			}
			*self.TokenStack = append(*self.TokenStack, TokenTuple{Token: token, OnError: onError})
		case "tree":
			r.st.Log("tree", r.st.Describe(tree))
		case "setRoot":
			tree.Put(str(1), r.st.Build(op[2]))
		default:
			mdastspec.Fail("unknown op " + name)
		}
	}
}

// TestScriptedCasesNamed checks that the case names are unique, so that a failure names one case.
func TestScriptedCasesNamed(t *testing.T) {
	c, _ := mdastspec.Load(t)
	seen := map[string]bool{}
	for _, kase := range c.Cases {
		if seen[kase.Name] || strings.TrimSpace(kase.Name) == "" {
			t.Errorf("case name %q", kase.Name)
		}
		seen[kase.Name] = true
	}
}
