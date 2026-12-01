// Package mdastspec reads the parity cases of the mdast ports (parity/mdast/cases.json, which tools/gen_mdast_cases.cjs
// writes) and the recording of parity/oracle_mdast.cjs (parity/mdast/expected.json), and builds and describes values as
// that script does, for the Go parity tests of mdast-util-from-markdown, mdast-util-to-string and
// unist-util-stringify-position.
//
// # Documents
//
// The corpus and the random documents are those of parity/micromark-parse/cases.json (the cases' "corpus" is its path);
// the random documents are micromarkspec's RandomDocs, whose hash the recording holds. bytes are byte strings ({"hex",
// "encoding"}, null for undefined) and syntax are micromark syntax configurations ({"disable": [names], "percent":
// true, "dollar": true, "caret": true, "blank": true, "docs": [document]}, none of them for no extension): disable
// turns constructs off (an extension {disable: {null: names}}), percent adds the cases' text construct at % (Percent),
// dollar, caret and blank their flow constructs at $ (Dollar), ^ (Caret) and @ (Blank).
//
// # Values
//
// A value spec is a JSON value, a JSON primitive standing for itself (numbers are float64), or an object with a "$":
//
//   - {"$": "undef"}; {"$": "num", "v": "NaN" | "Infinity" | "-Infinity" | "-0" | digits}; {"$": "big", "v": digits};
//     {"$": "sym", "d": description} (a new symbol); {"$": "fn"} (a function that does nothing: a Go func() here);
//     {"$": "u8", "items": [byte...]} (a Uint8Array: a []byte here);
//   - {"$": "obj", "id"?: id, "props": [[key, spec]...]}: a plain object (*jsvalue.Object), its properties assigned
//     in order; {"$": "arr", "id"?: id, "items": [spec...]}: an array (*jsvalue.Array). With an id the value is named
//     before its contents are built, so that they can refer to it;
//   - {"$": "ref", "id": id}: a named value;
//   - {"$": "host", "id": id, "props": [[key, spec, spec...]...]}: a host object, named, that has the properties it is
//     given and no others and logs every `in` check (["has", id, key]) and every read (["get", id, key]): the k-th read
//     of a property gives its k-th value, and its last one after them. The oracle makes it a Proxy; here it is an
//     internal/js Haser and Getter.
//
// A value is described as a spec is written, a named host as {"$": "host", "id"}, and a plain object or an array inside
// itself as {"$": "cycle"}. An error is [name, message].
//
// # Cases of stringifyPosition and toString
//
// {"name", "vals"?, "args", "overflow"?}: vals are built first (for their names), then args, which are the function's
// arguments. The record is {"ret": value} or {"throw": error}, and "log", the log of the hosts, unless the case
// overflows (V8 and the ports run out of stack at different depths, so only the outcome is compared).
//
// # Scripted cases of fromMarkdown
//
// {"name", "doc", "syntax"?, "mdast"?, "scripts"?}: fromMarkdown(doc, {extensions: syntax's, mdastExtensions}), where
// each item of mdast is null, an extension or an array of them; an extension's keys are canContainEols (an array of
// strings or null), enter and exit (null, or an object of token types to script ids, or null for a handle that is
// undefined) and transforms (null, or an array of script ids). A handle logs ["h", id, token type] and runs its
// script's ops with its this (the context) and token; an error handler (OnEnterError or OnExitError) logs ["e", id,
// left's type or null, right's type] and runs its ops with right as the token; a transform's script is {"ops",
// "ret"}: it logs ["t", id], runs its ops with the tree, and returns the tree ("same"), a new empty root ("new"), or a
// falsy value ("undef", "null", "false", "zero", "empty"). The record, under each build, is {"log", "tree"} or {"log",
// "throw"}. The ops, and what the parity test does for each (as parity/oracle_mdast.cjs's run, whose expressions give
// V8's messages):
//
//   - ["enter", spec, error id?]: this.enter(value, token, onError); ["exit", error id or null, "open"?]: this.exit(t,
//     onError), t the token, or with "open" the open token (this.tokenStack's last one's [0]);
//   - ["buffer"]: this.buffer(); ["resume"]: logs ["resume", value of this.resume()];
//   - ["slice", tabs?]: logs ["slice", this.sliceSerialize(token, tabs)]; ["sliceInto", n, key]: the n-th node from
//     the top of the stack gets key = this.sliceSerialize(token); ["resumeInto", n, key]: key = this.resume();
//   - ["token"]: logs ["token", type, [line, column, offset] of start, of end, token._spread === true];
//   - ["stack"]: logs ["stack", this.stack.length, [each element: a plain object's type, or the element]];
//     ["tokens"]: logs ["tokens", [[type, error handler !== undefined]...]]; ["data"]: logs ["data", this.data];
//     ["top", n]: logs ["top", the n-th node from the top];
//   - ["pop"], ["push", spec]: this.stack's; ["set", n, key, spec] and ["del", n, key]: an assignment to and a delete
//     of the n-th node's property (strict mode); ["setData", key, spec]: this.data[key] = value;
//   - ["call", "enter" | "exit", type, "open"?]: this.config[kind][type].call(this, t);
//   - ["throw", message]: throws an Error; ["setThis", field, spec]: this[field] = value, for stack (an array or
//     undefined), tokenStack (an empty array or undefined), data (an object or undefined), sliceSerialize and config
//     (undefined);
//   - ["configSet", kind, type, script id or null], ["configDel", kind, type], ["configEol", type], ["configKill",
//     field], ["configTransform", script id]: this.config's handles set, deleted, canContainEols and transforms pushed
//     onto, a field set to undefined;
//   - ["tokenPop"], ["tokenPush", error id?]: this.tokenStack's pop, and push of [token, onError];
//   - ["tree"]: logs ["tree", tree] (in a transform); ["setRoot", key, spec]: tree[key] = value.
//
// Written for the mdast ports (MIT, Copyright (c) 2026 npmgo contributors).
package mdastspec

import (
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
	"math"
	"math/big"
	"os"
	"path/filepath"
	"reflect"
	"runtime"
	"testing"
	"unicode/utf16"

	"github.com/gav4you/npmgo/internal/js"
	"github.com/gav4you/npmgo/internal/jsvalue"
	"github.com/gav4you/npmgo/pkgs/devlop"
	micromarkutiltypes "github.com/gav4you/npmgo/pkgs/micromark-util-types"
)

// Cases is parity/mdast/cases.json.
type Cases struct {
	Comment   []string
	Corpus    string
	Bytes     []Bytes
	Syntax    []Syntax
	Cases     []Case
	Positions []ValueCase
	ToString  []ValueCase
}

// Bytes is a byte string and its encoding (nil for undefined).
type Bytes struct {
	Hex      string
	Encoding *string
}

// Syntax is a syntax configuration and its documents (strings).
type Syntax struct {
	Disable []string
	Percent bool
	Dollar  bool
	Caret   bool
	Blank   bool
	Docs    []string
}

// Case is a scripted case of fromMarkdown.
type Case struct {
	Name    string
	Doc     string
	Syntax  *Syntax
	Mdast   []json.RawMessage
	Scripts map[string]json.RawMessage
}

// Transform is a transform's script.
type Transform struct {
	Ops []json.RawMessage
	Ret string
}

// ValueCase is a case of stringifyPosition or toString.
type ValueCase struct {
	Name     string
	Vals     []json.RawMessage
	Args     []json.RawMessage
	Overflow bool
}

// Expected is parity/mdast/expected.json.
type Expected struct {
	Packages     map[string]string
	RecordedWith struct{ Node string }
	Corpus       []json.RawMessage
	RandomDocs   string
	Random       []string
	Bytes        []json.RawMessage
	Syntax       [][]json.RawMessage
	// SyntaxDevelopment lists what the development build gives where it differs from Syntax: [configuration, document,
	// value].
	SyntaxDevelopment [][]json.RawMessage
	Cases             [][]json.RawMessage
	Positions         [][]json.RawMessage
	ToString          [][]json.RawMessage
}

// dir is parity/mdast.
func dir() string {
	_, file, _, _ := runtime.Caller(0)
	return filepath.Join(filepath.Dir(file), "..", "..", "parity", "mdast")
}

// Load reads the cases and the recording, and checks that they belong together.
func Load(t *testing.T) (*Cases, *Expected) {
	t.Helper()
	var c Cases
	var e Expected
	for _, f := range []struct {
		name string
		v    any
	}{{"cases.json", &c}, {"expected.json", &e}} {
		raw, err := os.ReadFile(filepath.Join(dir(), f.name))
		if err != nil {
			t.Fatal(err)
		}
		if err := json.Unmarshal(raw, f.v); err != nil {
			t.Fatalf("%s: %v", f.name, err)
		}
	}
	if len(c.Bytes) != len(e.Bytes) || len(c.Syntax) != len(e.Syntax) || len(c.Cases) != len(e.Cases) ||
		len(c.Positions) != len(e.Positions) || len(c.ToString) != len(e.ToString) {
		t.Fatal("the recording is not of these cases: re-record it (see parity/oracle_mdast.cjs)")
	}
	return &c, &e
}

// Hash is the oracle's sha: the first 16 hex digits of the SHA-256 of s.
func Hash(s string) string {
	sum := sha256.Sum256([]byte(s))
	return hex.EncodeToString(sum[:])[:16]
}

// Decode unmarshals raw into v, and panics for JSON that is not of v's shape (a mistake of the files).
func Decode(raw json.RawMessage, v any) {
	if err := json.Unmarshal(raw, v); err != nil {
		panic(harnessError{"bad JSON " + string(raw) + ": " + err.Error()})
	}
}

// harnessError is a mistake in a case or in the harness (not an outcome).
type harnessError struct{ msg string }

func (e harnessError) Error() string { return e.msg }

// IsHarnessError reports whether a panic is a mistake of the harness, which a test must not take for an outcome.
func IsHarnessError(r any) bool {
	_, ok := r.(harnessError)
	return ok
}

// Fail panics with a mistake of the harness.
func Fail(msg string) { panic(harnessError{msg}) }

// ErrorOf describes what a call panicked with, as the oracle describes an error: [name, message]. Anything else (a Go
// runtime error, a mistake of the harness) panics again.
func ErrorOf(r any) []any {
	var typeError *jsvalue.TypeError
	var rangeError *jsvalue.RangeError
	var plain *jsvalue.Error
	var assertion *devlop.AssertionError
	if err, ok := r.(error); ok && !IsHarnessError(r) {
		switch {
		case errors.As(err, &typeError):
			return []any{"TypeError", typeError.Message}
		case errors.As(err, &rangeError):
			return []any{"RangeError", rangeError.Message}
		case errors.As(err, &plain):
			return []any{"Error", plain.Message}
		case errors.As(err, &assertion):
			return []any{assertion.Name, assertion.Message}
		}
	}
	panic(r)
}

// State holds the named values, the hosts and the log of a case.
type State struct {
	named map[string]any
	hosts map[*Host]string
	log   []any
}

// NewState returns the state of a new case.
func NewState() *State {
	return &State{named: map[string]any{}, hosts: map[*Host]string{}, log: []any{}}
}

// Log adds an entry to the log.
func (st *State) Log(entry ...any) { st.log = append(st.log, entry) }

// Entries is the log.
func (st *State) Entries() []any { return st.log }

func (st *State) name(id string, v any) {
	if _, ok := st.named[id]; ok {
		Fail(id + " named twice")
	}
	st.named[id] = v
}

// Build builds the value of a spec.
func (st *State) Build(raw json.RawMessage) any {
	var v any
	Decode(raw, &v)
	switch x := v.(type) {
	case nil, bool, string, float64:
		return x
	case []any:
		Fail("an array is no spec: " + string(raw))
	}
	var spec struct {
		Dollar string            `json:"$"`
		V      string            `json:"v"`
		D      *string           `json:"d"`
		ID     *string           `json:"id"`
		Items  []json.RawMessage `json:"items"`
		Props  []json.RawMessage `json:"props"`
	}
	Decode(raw, &spec)
	switch spec.Dollar {
	case "undef":
		return jsvalue.Undefined{}
	case "num":
		switch spec.V {
		case "NaN":
			return math.NaN()
		case "Infinity":
			return math.Inf(1)
		case "-Infinity":
			return math.Inf(-1)
		case "-0":
			return math.Copysign(0, -1)
		}
		var f float64
		Decode(json.RawMessage(spec.V), &f)
		return f
	case "big":
		b, ok := new(big.Int).SetString(spec.V, 10)
		if !ok {
			Fail("bad BigInt " + spec.V)
		}
		return b
	case "sym":
		if spec.D == nil {
			Fail("a symbol without description")
		}
		return jsvalue.NewSymbol(*spec.D)
	case "fn":
		return func() {}
	case "u8":
		out := make([]byte, len(spec.Items))
		for i, item := range spec.Items {
			var b float64
			Decode(item, &b)
			out[i] = byte(b)
		}
		return out
	case "obj":
		o := jsvalue.NewObject()
		if spec.ID != nil {
			st.name(*spec.ID, o)
		}
		for _, p := range spec.Props {
			var kv []json.RawMessage
			Decode(p, &kv)
			var k string
			Decode(kv[0], &k)
			o.Put(k, st.Build(kv[1]))
		}
		return o
	case "arr":
		a := jsvalue.NewArray()
		if spec.ID != nil {
			st.name(*spec.ID, a)
		}
		for _, item := range spec.Items {
			a.Push(st.Build(item))
		}
		return a
	case "ref":
		if spec.ID == nil {
			Fail("a ref without id")
		}
		v, ok := st.named[*spec.ID]
		if !ok {
			Fail("no value named " + *spec.ID)
		}
		return v
	case "host":
		h := &Host{id: *spec.ID, values: map[string][]any{}, reads: map[string]int{}, st: st}
		for _, p := range spec.Props {
			var kv []json.RawMessage
			Decode(p, &kv)
			var k string
			Decode(kv[0], &k)
			values := []any{}
			for _, s := range kv[1:] {
				values = append(values, st.Build(s))
			}
			h.values[k] = values
		}
		st.hosts[h] = h.id
		st.name(h.id, h)
		return h
	}
	Fail("unknown spec " + string(raw))
	return nil
}

// Host is a host object that has the properties it is given and no others, and logs each `in` check and each read, as
// the Proxies of the oracle do.
type Host struct {
	id     string
	values map[string][]any
	reads  map[string]int
	st     *State
}

// Has is the `in` operator.
func (h *Host) Has(key string) bool {
	h.st.Log("has", h.id, key)
	_, ok := h.values[key]
	return ok
}

// Get reads a property: its k-th value at its k-th read, and its last one after them.
func (h *Host) Get(key string) any {
	h.st.Log("get", h.id, key)
	list, ok := h.values[key]
	if !ok || len(list) == 0 {
		return jsvalue.Undefined{}
	}
	n := h.reads[key]
	h.reads[key] = n + 1
	return list[min(n, len(list)-1)]
}

var _ interface {
	js.Getter
	js.Haser
} = (*Host)(nil)

// Describe describes a value as the oracle does.
func (st *State) Describe(v any) any { return st.describe(v, map[any]bool{}) }

func (st *State) describe(v any, inside map[any]bool) any {
	switch x := v.(type) {
	case jsvalue.Undefined:
		return map[string]any{"$": "undef"}
	case nil:
		return nil
	case bool, string:
		return x
	case *big.Int:
		if x == nil {
			return nil
		}
		return map[string]any{"$": "big", "v": x.String()}
	case jsvalue.Symbol:
		return map[string]any{"$": "sym", "d": x.Description()}
	case []byte:
		items := make([]any, len(x))
		for i, b := range x {
			items[i] = float64(b)
		}
		return map[string]any{"$": "u8", "items": items}
	case *Host:
		return map[string]any{"$": "host", "id": x.id}
	case *jsvalue.Object:
		if x == nil {
			return nil
		}
		if inside[x] {
			return map[string]any{"$": "cycle"}
		}
		inside[x] = true
		props := []any{}
		for _, k := range x.Keys() {
			props = append(props, []any{k, st.describe(x.Get(k), inside)})
		}
		delete(inside, x)
		return map[string]any{"$": "obj", "props": props}
	case *jsvalue.Array:
		if x == nil {
			return nil
		}
		if inside[x] {
			return map[string]any{"$": "cycle"}
		}
		inside[x] = true
		items := []any{}
		for _, item := range x.Items() {
			items = append(items, st.describe(item, inside))
		}
		delete(inside, x)
		return map[string]any{"$": "arr", "items": items}
	}
	if jsvalue.IsNumber(v) {
		f := jsvalue.Float(v)
		switch {
		case math.IsNaN(f):
			return map[string]any{"$": "num", "v": "NaN"}
		case math.IsInf(f, 1):
			return map[string]any{"$": "num", "v": "Infinity"}
		case math.IsInf(f, -1):
			return map[string]any{"$": "num", "v": "-Infinity"}
		case f == 0 && math.Signbit(f):
			return map[string]any{"$": "num", "v": "-0"}
		}
		return f
	}
	if js.IsFunction(v) {
		return map[string]any{"$": "fn"}
	}
	if jsvalue.IsArray(v) {
		items := []any{}
		for _, item := range jsvalue.Items(v) {
			items = append(items, st.describe(item, inside))
		}
		return map[string]any{"$": "arr", "items": items}
	}
	Fail("cannot describe a " + reflect.TypeOf(v).String())
	return nil
}

// RunValue runs a case of stringifyPosition or toString, f calling the function with the case's arguments, and returns
// its record: {"ret"} or {"throw"}, and "log" unless the case overflows.
func RunValue(c *ValueCase, f func(args []any) any) map[string]any {
	st := NewState()
	out := map[string]any{}
	func() {
		defer func() {
			if r := recover(); r != nil {
				out["throw"] = ErrorOf(r)
			}
		}()
		for _, v := range c.Vals {
			st.Build(v)
		}
		args := make([]any, len(c.Args))
		for i, a := range c.Args {
			args[i] = st.Build(a)
		}
		out["ret"] = st.Describe(f(args))
	}()
	if !c.Overflow {
		out["log"] = st.Entries()
	}
	return out
}

// Same reports whether got, any Go value of JSON's shape (maps, slices, numbers of any type), is the recorded JSON.
func Same(got any, want json.RawMessage) bool {
	raw, err := json.Marshal(got)
	if err != nil {
		Fail("cannot marshal " + err.Error())
	}
	var a, b any
	Decode(raw, &a)
	Decode(want, &b)
	return reflect.DeepEqual(a, b)
}

// JSON is v as JSON, for messages.
func JSON(v any) string {
	raw, err := json.Marshal(v)
	if err != nil {
		return err.Error()
	}
	return string(raw)
}

// SetProperty is the assignment v[key] = value in strict mode, as the oracle's ops make it: an object's property is set
// (a host object's assignment is not modelled), and null, undefined and the primitives throw V8's TypeError. An array,
// a function and bytes take a property in JavaScript, which the model does not hold: nothing is done.
func SetProperty(v any, key string, value any) {
	switch x := v.(type) {
	case jsvalue.Undefined, nil:
		panic(js.SetError(v, key))
	case *jsvalue.Object:
		x.Put(key, value)
		return
	case bool, string, jsvalue.Symbol, *big.Int:
		panic(js.TypeError("Cannot create property '" + key + "' on " + js.TypeOf(v) + " '" + messageString(v) + "'"))
	case *Host:
		Fail("an assignment to a host")
	}
	if jsvalue.IsNumber(v) {
		panic(js.TypeError("Cannot create property '" + key + "' on number '" + jsvalue.String(v) + "'"))
	}
}

// messageString is a primitive as V8 writes it in a TypeError: its string, but for a symbol whose description is
// longer than 128 UTF-16 code units, of which V8 writes the first 56 and the last 56 with "...<omitted>..." between
// them (as mdast-util-from-markdown's port writes it in the compiler's own messages).
func messageString(v any) string {
	if symbol, ok := v.(jsvalue.Symbol); ok {
		if units := utf16.Encode([]rune(symbol.Description())); len(units) > 128 {
			return "Symbol(" + string(utf16.Decode(units[:56])) + "...<omitted>..." +
				string(utf16.Decode(units[len(units)-56:])) + ")"
		}
	}
	return jsvalue.String(v)
}

// DeleteProperty is `delete v[key]` in strict mode: an object's own property is removed, null and undefined throw V8's
// TypeError, and anything else has no such property.
func DeleteProperty(v any, key string) {
	if jsvalue.IsNullish(v) {
		panic(js.TypeError("Cannot convert undefined or null to object"))
	}
	switch x := v.(type) {
	case *jsvalue.Object:
		x.Delete(key)
	case *Host:
		Fail("a delete on a host")
	}
}

// SyntaxExtensions is micromark's extensions for a syntax configuration.
func SyntaxExtensions(s *Syntax) []*micromarkutiltypes.Extension {
	if s == nil {
		return nil
	}
	out := []*micromarkutiltypes.Extension{}
	if s.Disable != nil {
		names := make([]any, len(s.Disable))
		for i, n := range s.Disable {
			names[i] = n
		}
		out = append(out, micromarkutiltypes.NewObject("disable",
			micromarkutiltypes.NewObject("null", micromarkutiltypes.NewArray(names...))))
	}
	if s.Percent {
		out = append(out, Percent())
	}
	if s.Dollar {
		out = append(out, Dollar())
	}
	if s.Caret {
		out = append(out, Caret())
	}
	if s.Blank {
		out = append(out, Blank())
	}
	return out
}

// Blank is the cases' flow construct at @ (64): a line of one or more @, each a token lineEndingBlank of its own with
// nothing between them, which micromark's own constructs never give.
func Blank() *micromarkutiltypes.Extension {
	type (
		Code  = micromarkutiltypes.Code
		State = micromarkutiltypes.State
	)
	blankCode := micromarkutiltypes.Num(64)
	construct := &micromarkutiltypes.Construct{Name: "blank", Tokenize: func(_ *micromarkutiltypes.TokenizeContext,
		effects *micromarkutiltypes.Effects, ok, nok State) State {
		var start State
		more := micromarkutiltypes.NewState("more", func(code Code) State {
			if code == blankCode {
				return start.Fn(code)
			}
			if code.IsNull() || code.Value() < -2 {
				return ok.Fn(code)
			}
			return nok.Fn(code)
		})
		start = micromarkutiltypes.NewState("start", func(code Code) State {
			effects.Enter("lineEndingBlank", nil)
			effects.Consume(code)
			effects.Exit("lineEndingBlank")
			return more
		})
		return start
	}}
	return micromarkutiltypes.NewObject("flow", micromarkutiltypes.NewObject("64", construct))
}

// Caret is the cases' flow construct at ^ (94): ^^ at the end of a line, which makes a token of a container's type,
// blockQuote, of the first ^ and a token lineEndingBlank of the second, with nothing between them, which micromark's
// own constructs never give.
func Caret() *micromarkutiltypes.Extension {
	type (
		Code  = micromarkutiltypes.Code
		State = micromarkutiltypes.State
	)
	caretCode := micromarkutiltypes.Num(94)
	construct := &micromarkutiltypes.Construct{Name: "caret", Tokenize: func(_ *micromarkutiltypes.TokenizeContext,
		effects *micromarkutiltypes.Effects, ok, nok State) State {
		end := micromarkutiltypes.NewState("end", func(code Code) State {
			if code.IsNull() || code.Value() < -2 {
				return ok.Fn(code)
			}
			return nok.Fn(code)
		})
		second := micromarkutiltypes.NewState("second", func(code Code) State {
			if code != caretCode {
				return nok.Fn(code)
			}
			effects.Enter("lineEndingBlank", nil)
			effects.Consume(code)
			effects.Exit("lineEndingBlank")
			return end
		})
		return micromarkutiltypes.NewState("start", func(code Code) State {
			effects.Enter("blockQuote", nil)
			effects.Consume(code)
			effects.Exit("blockQuote")
			return second
		})
	}}
	return micromarkutiltypes.NewObject("flow", micromarkutiltypes.NewObject("94", construct))
}

// Dollar is the cases' flow construct at $ (36): a line that starts with $, which makes the token dollar, holding the
// token dollarMarker of the $ and then the rest of the line, which it takes without a token of its own: dollar ends
// after its last child, which the root's position shows when the document ends there.
func Dollar() *micromarkutiltypes.Extension {
	type (
		Code  = micromarkutiltypes.Code
		State = micromarkutiltypes.State
	)
	construct := &micromarkutiltypes.Construct{Name: "dollar", Tokenize: func(_ *micromarkutiltypes.TokenizeContext,
		effects *micromarkutiltypes.Effects, ok, _ State) State {
		var rest State
		rest = micromarkutiltypes.NewState("rest", func(code Code) State {
			if code.IsNull() || code.Value() < -2 {
				effects.Exit("dollar")
				return ok.Fn(code)
			}
			effects.Consume(code)
			return rest
		})
		return micromarkutiltypes.NewState("start", func(code Code) State {
			effects.Enter("dollar", nil)
			effects.Enter("dollarMarker", nil)
			effects.Consume(code)
			effects.Exit("dollarMarker")
			return rest
		})
	}}
	return micromarkutiltypes.NewObject("flow", micromarkutiltypes.NewObject("36", construct))
}

// Percent is the cases' text construct at % (37): % value %, where the value is one or more characters that are no %,
// on one line. It makes the tokens percent, percentMarker and percentValue.
func Percent() *micromarkutiltypes.Extension {
	type (
		Code  = micromarkutiltypes.Code
		State = micromarkutiltypes.State
	)
	percentCode := micromarkutiltypes.Num(37)
	construct := &micromarkutiltypes.Construct{Name: "percent", Tokenize: func(_ *micromarkutiltypes.TokenizeContext,
		effects *micromarkutiltypes.Effects, ok, nok State) State {
		var inside State
		inside = micromarkutiltypes.NewState("inside", func(code Code) State {
			if code.IsNull() || code.Value() < 0 {
				return nok.Fn(code)
			}
			if code == percentCode {
				effects.Exit("percentValue")
				effects.Enter("percentMarker", nil)
				effects.Consume(code)
				effects.Exit("percentMarker")
				effects.Exit("percent")
				return ok
			}
			effects.Consume(code)
			return inside
		})
		valueStart := micromarkutiltypes.NewState("valueStart", func(code Code) State {
			if code.IsNull() || code.Value() < 0 || code == percentCode {
				return nok.Fn(code)
			}
			effects.Enter("percentValue", nil)
			effects.Consume(code)
			return inside
		})
		return micromarkutiltypes.NewState("start", func(code Code) State {
			effects.Enter("percent", nil)
			effects.Enter("percentMarker", nil)
			effects.Consume(code)
			effects.Exit("percentMarker")
			return valueStart
		})
	}}
	return micromarkutiltypes.NewObject("text", micromarkutiltypes.NewObject("37", construct))
}
