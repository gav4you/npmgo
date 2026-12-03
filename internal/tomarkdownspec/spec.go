// Package tomarkdownspec reads the parity cases of the ports of zwitch, longest-streak, mdast-util-phrasing and
// mdast-util-to-markdown (parity/mdast-to-markdown/cases.json, which tools/gen_mdast_to_markdown_cases.cjs writes) and
// the recording of parity/oracle_mdast_to_markdown.cjs (parity/mdast-to-markdown/expected.json), and builds and
// describes values as that script does, for the Go parity tests.
//
// # Documents
//
// The corpus and the random documents are those of parity/micromark-parse/cases.json (the cases' "corpus" is its path);
// the random documents are micromarkspec's RandomDocs, whose hash the recording holds. optionSets are options (the
// options language below, without scripts) under which each corpus document is serialized: "full" ones record the
// JSON of the markdown (JSON.stringify), or of {"t": [name, message]}, the others its hash (the first 16 hexadecimal
// digits of the SHA-256 of that JSON); randomOptionSets are those of the random documents, which record the hash. The
// recording holds each record of a case as its JSON text too (see Record).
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
//     given and no others and logs every `in` check (["has", id, key]), every own-property check (["own", id, key]:
//     Object.prototype.hasOwnProperty) and every read (["get", id, key]): the k-th read of a property gives its k-th
//     value, and its last one after them. The oracle makes it a Proxy; here it is a Host.
//
// A value is described as a spec is written, a named host as {"$": "host", "id"}, and a plain object or an array inside
// itself as {"$": "cycle"}. An error is [name, message].
//
// # Cases of toMarkdown
//
// {"name", "vals"?, "tree", "options"?, "scripts"?, "overflow"?}: vals are built first (for their names), then the tree
// and the options; the record is {"ret": value} or {"throw": error}, and "log", the log of the case, unless the case
// overflows (V8 and the port run out of stack at different depths: only the outcome is compared).
//
// Options are an object of: the named options (value specs; a key the spec has is there, even when its value is
// undefined or null), "extensions" (a list of options, or null), "handlers" ({type: handler}), "join" (a list of
// script ids, or null) and "unsafe" (a list of patterns, or null). A handler is null (undefined), {"h": id, "peek"?:
// id} (a scripted function, with a scripted peek), {"default": name} (one of defaultHandlers), {"peekOnly": id} (an
// object that is no function, with a scripted peek) or {"object": true} (an object that is no function and has no
// peek). A pattern is an object of character, atBreak, inConstruct and notInConstruct (JSON values), and before and
// after (value specs).
//
// A handler or peek logs ["h", id] or ["p", id], runs its script's ops with its node, parent, state and info, and
// returns what the script's "ret" says: "last" (what the last op that gives a value gave) or {"value": spec}. A join
// function logs ["j", id, left's type, right's type, parent's type] and runs its script the same way. A map function of
// indentLines ({"prefix", "nested"?: [spec, map id, line]}) logs ["m", id, line, index, blank], with nested, for the
// line of that index, first calls state.indentLines(value, that map) again and logs ["r", its result], and returns the
// prefix and the line. The ops (as
// parity/oracle_mdast_to_markdown.cjs's run makes them):
//
//   - ["type"]: logs ["type", node.type]; ["info"]: logs ["info", before, after, line, column, lineShift] of the info;
//     ["state"]: logs ["state", stack, indexStack, bulletCurrent or null, bulletLastUsed or null, [before, after] of
//     attentionEncodeSurroundingInfo or null]; ["option", name]: logs ["option", name, state.options[name]];
//     ["counts"]: logs ["counts", the number of unsafe patterns, of join functions];
//   - ["phrasing", "info" | {"before", "after"}]: state.containerPhrasing(node, that info, with the tracking fields of
//     the handler's); ["flow"]: state.containerFlow(node, info); ["safe", spec, {"before", "after", "encode"?}];
//     ["assoc"]: state.associationId(node); ["handle", i]: state.handle(node.children[i], node, state, info);
//     ["default", name] and ["defaultPeek", name]: defaultHandlers[name] (or its peek) called with the handler's
//     arguments; ["indent", "last" | spec, map id]: state.indentLines(value, map). Each logs ["r", its result];
//   - ["enter", name], ["exit"]: state.enter and the exit it returned; ["track", [step...]]: a tracker of the info, each
//     step a number (shift) or a spec (move, logged ["move", result]), then logs ["current", line, column, lineShift];
//     ["matches", i, string]: the indices of each match of state.compilePattern(state.unsafe[i]) in string, logged;
//   - ["setOption", name, spec]; ["setState", field, value]: bulletCurrent, bulletLastUsed (a string or null for
//     undefined), stack, indexStack (an array or null), attention ([before, after] or null), options (undefined),
//     indentLines (a function that returns the string value), handle (undefined) and handle.handlers (field "handlers":
//     undefined); ["pushUnsafe", pattern]; ["pushJoin", id]; ["throw", message].
//
// # Cases of zwitch, longestStreak and phrasing
//
// zwitch: {"name", "vals"?, "key", "options" (null, or {"handlers"?: {key: handler} or null, "invalid"?, "unknown"?}),
// "scripts", "calls": [{"this", "args"} | {"set": [property, spec]}]}, a handler being null, {"fn": id} (a function
// that logs ["z", id, this, arguments] and returns its script's "ret", or throws its "throw") or {"value": spec} (that
// value, which need not be a function). The record is {"props": [length, name, typeof of the three properties],
// "calls": [record...], "log"}. longestStreak and phrasing: {"name", "vals"?, "args"}, recorded as {"ret" | "throw",
// "log"}.
//
// Written for the mdast-util-to-markdown batch (MIT, Copyright (c) 2026 npmgo contributors).
package tomarkdownspec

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

	"github.com/gav4you/npmgo/internal/js"
	"github.com/gav4you/npmgo/internal/jsvalue"
)

// Cases is parity/mdast-to-markdown/cases.json.
type Cases struct {
	Comment          []string
	Corpus           string
	OptionSets       []OptionSet
	RandomOptionSets []json.RawMessage
	Cases            []Case
	Zwitch           []ZwitchCase
	LongestStreak    []ValueCase
	Phrasing         []ValueCase
}

// OptionSet is an option set of the corpus.
type OptionSet struct {
	Full    bool
	Options json.RawMessage
}

// Case is a case of toMarkdown.
type Case struct {
	Name     string
	Vals     []json.RawMessage
	Tree     json.RawMessage
	Options  json.RawMessage
	Scripts  map[string]json.RawMessage
	Overflow bool
}

// ZwitchCase is a case of zwitch.
type ZwitchCase struct {
	Name    string
	Vals    []json.RawMessage
	Key     string
	Options json.RawMessage
	Scripts map[string]json.RawMessage
	Calls   []ZwitchCall
}

// ZwitchCall is a call of a zwitch case, or a change of one of the switch's properties.
type ZwitchCall struct {
	This json.RawMessage
	Args []json.RawMessage
	Set  []json.RawMessage
}

// ValueCase is a case of longestStreak or phrasing.
type ValueCase struct {
	Name string
	Vals []json.RawMessage
	Args []json.RawMessage
}

// Expected is parity/mdast-to-markdown/expected.json.
type Expected struct {
	Packages       map[string]string
	RecordedWith   struct{ Node string }
	Exports        map[string]json.RawMessage
	Corpus         [][]json.RawMessage
	RandomDocs     string
	Random         [][]string
	Cases          [][]json.RawMessage
	StaleLastIndex []string
	StaleEol       []string
	Zwitch         [][]json.RawMessage
	LongestStreak  [][]json.RawMessage
	Phrasing       [][]json.RawMessage
	PhrasingProps  json.RawMessage
}

// dir is parity/mdast-to-markdown.
func dir() string {
	_, file, _, _ := runtime.Caller(0)
	return filepath.Join(filepath.Dir(file), "..", "..", "parity", "mdast-to-markdown")
}

// Load reads the cases and the recording, and checks that they belong together.
func Load(t testing.TB) (*Cases, *Expected) {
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
	if len(c.OptionSets) != len(e.Corpus) || len(c.RandomOptionSets) != len(e.Random) || len(c.Cases) != len(e.Cases) ||
		len(c.Zwitch) != len(e.Zwitch) || len(c.LongestStreak) != len(e.LongestStreak) ||
		len(c.Phrasing) != len(e.Phrasing) {
		t.Fatal("the recording is not of these cases: re-record it (see parity/oracle_mdast_to_markdown.cjs)")
	}
	for i := range c.Cases {
		var name string
		Decode(e.Cases[i][0], &name)
		if name != c.Cases[i].Name {
			t.Fatalf("case %d is %q, recorded %q: re-record it", i, c.Cases[i].Name, name)
		}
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
	if err, ok := r.(error); ok && !IsHarnessError(r) {
		switch {
		case errors.As(err, &typeError):
			return []any{"TypeError", typeError.Message}
		case errors.As(err, &rangeError):
			return []any{"RangeError", rangeError.Message}
		case errors.As(err, &plain):
			return []any{"Error", plain.Message}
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

// Host is a host object that has the properties it is given and no others, and logs each `in` check, each own-property
// check and each read, as the Proxies of the oracle do.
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

// HasOwnProperty is Object.prototype.hasOwnProperty.call(host, key) (zwitch's OwnPropertyHaser).
func (h *Host) HasOwnProperty(key string) bool {
	h.st.Log("own", h.id, key)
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
	if jsvalue.IsNull(v) {
		return nil
	}
	Fail("cannot describe a " + reflect.TypeOf(v).String())
	return nil
}

// Record is the record of a case, which the recording holds as its JSON text (a string): that JSON.
func Record(raw json.RawMessage) json.RawMessage {
	var s string
	Decode(raw, &s)
	return json.RawMessage(s)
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
