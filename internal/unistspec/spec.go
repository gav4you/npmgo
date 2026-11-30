// Package unistspec runs the parity cases of the unist utilities (parity/unist/cases.json, which
// tools/gen_unist_cases.cjs writes) in Go, as parity/oracle_unist.cjs runs them in Node, and reads that script's
// recording (parity/unist/expected.json). The parity tests of unist-util-is, unist-util-visit-parents and
// unist-util-visit share it.
//
// # The case language
//
// A case calls one function of the packages (op) with arguments built from value specs:
//
//   - "is": is(...args); "convert": convert(...args), then each of calls, in order: {"this": spec, "args": [spec...]}
//     is check.call(this, ...args), whose result or throw is recorded, and {"do": [action...]} performs actions;
//     "same": convert(...args[0]) === convert(...args[1]); "visitParents": visitParents(...args); "visit":
//     visit(...args).
//   - vals are specs built before the arguments, in order (their values are usually named, see below).
//   - fns are the case's scripted functions, by id.
//   - overflow marks a case that ends in V8's RangeError (a tree or a test that holds itself): only its outcome is
//     compared, because V8 and the port run out at different depths (see MaxDepth in the packages).
//
// A value spec is a JSON value, a JSON primitive standing for itself (numbers are float64), or an object with a "$":
//
//   - {"$": "undef"}; {"$": "num", "v": "NaN" | "Infinity" | "-Infinity" | "-0" | digits}; {"$": "big", "v": digits};
//     {"$": "sym", "d": description} (a new symbol);
//   - {"$": "obj", "id"?: id, "props": [[key, spec]...]}: a plain object (*jsvalue.Object), its properties assigned
//     in order; {"$": "arr", "id"?: id, "items": [spec...]}: an array (*jsvalue.Array). With an id the value is named
//     (before its contents are built, so that they can refer to it) and every case's record lists it after the call;
//   - {"$": "log", "id": id, "props": [[key, spec, spec...]...]}: a logged object, named: a plain object whose
//     properties are getters, defined in order, each with its values built in order. The k-th read of a property
//     returns its k-th value (its last after them) and is recorded as ["get", id, key]. In Go it is a host object
//     (internal/js's Getter, Haser and Keyser); actions skip it, and a record lists it as {"other": value};
//   - {"$": "ref", "id": id}: a named value; {"$": "fn", "id": id}: the scripted function of that id (one per case);
//     {"$": "check", "args": [spec...]}: what convert(...args) returns;
//   - {"$": "ta", "kind": "Uint8Array" | "Float64Array" | "BigInt64Array", "items": [...]}; {"$": "map"} (an empty
//     Map); {"$": "date", "ms": n}; {"$": "err", "msg": m} (an Error);
//   - {"$": "chain", "n": n, "type": t}: n nodes of type t, each the only child of the one before;
//     {"$": "nest", "n": n, "inner": spec}: inner inside n arrays;
//   - {"$": "val", "ref": ref}: the value a ref reads, when the spec is built (in actions);
//   - {"$": "do", "actions": [action...]} (in vals only): performs the actions, and is undefined.
//
// A scripted function {"steps": [step...], "else": step, "count"?: true, "plain"?: true} does, at its k-th call
// (from 0), steps[k], and else after them. A step {"do"?: [action...], "ret"?: spec, "throw"?: spec} performs the
// actions, then throws the value of throw or returns the value of ret (undefined without one). Each call is recorded,
// before the step, as ["call", id, this, [argument...]], unless the function counts: then only the number of its calls
// is recorded. A plain function has no this (it is recorded as {"$": "na"}): in Go it is a jsvalue.Caller, which the
// ports call without a this; the others are ThisCallers.
//
// An action is [kind, ref, ...]: ["set", ref, key, spec] assigns to a plain object's property (not a logged
// object's), or to an array's index up to its length; ["del", ref, key] deletes a plain object's property; ["splice",
// ref, start, deleteCount, spec...] and ["push", ref, spec...] are Array.prototype's splice and push on an array. Where
// the ref does not read a value of the right kind, the action is skipped and ["skip", function id, action index]
// recorded. A ref is {"arg": i} (an argument of the call), {"this": true}, {"id": id} (a named value), {"get": [ref,
// key]} (a property, undefined of null and undefined) or {"last": ref} (an array's last element).
//
// # The record
//
// For each case: {"name", "out": {"ret": value} | {"throw": value}, "trace": [event...], "after": [[id, state]...],
// "counts"?: {id: calls}}, where after lists the named values in the order they were named, each as {"props":
// [[key, value]...]} (a plain object), {"items": [value...]} (an array) or {"other": value}. A value is described as
// a spec is written, with {"$": "ref", "id"} for a named value, {"$": "fn", "id"} for a scripted function, {"$":
// "check", "n"} for any other function (what convert returns), {"$": "err", "type", "msg"} for an error, {"$": "map" |
// "date", "n"} and {"$": "ta", "kind", "n"}, and {"$": "arr", "n", "items"}, {"$": "obj", "n", "props"} for other
// arrays and plain objects (or {"$": "cycle", "n"} inside themselves). n numbers the values that are not named, in the
// order they are first described, so that the same array (the ancestors a walk passes) reads as the same. A thrown
// value is described the same way.
//
// # Host objects
//
// The recording's hosts are what is, visitParents and visit ask of host objects, which the oracle makes as Proxies:
// every `in` check and every read, in order (the getters of a logged object cannot see `in`). RunHost does the same
// with Go host objects (internal/js's Getter and Haser); see HostRun.
//
// Written for the unist ports (MIT, Copyright (c) 2026 npmgo contributors).
package unistspec

import (
	"encoding/binary"
	"encoding/json"
	"fmt"
	"math"
	"math/big"
	"os"
	"path/filepath"
	"reflect"
	"runtime"
	"strconv"
	"strings"

	"github.com/gav4you/npmgo/internal/js"
	"github.com/gav4you/npmgo/internal/jsop"
	"github.com/gav4you/npmgo/internal/jsvalue"
)

// File is parity/unist/cases.json.
type File struct {
	Comment   string
	Colors    []string
	Operands  []json.RawMessage
	Receivers []json.RawMessage
	Cases     []Case
}

// Case is one case of the file.
type Case struct {
	Name     string
	Op       string
	Fns      map[string]FnSpec
	Vals     []json.RawMessage
	Args     json.RawMessage
	Calls    []CallSpec
	Overflow bool
}

// CallSpec is a call of the check a "convert" case makes, or actions between them.
type CallSpec struct {
	This json.RawMessage
	Args []json.RawMessage
	Do   [][]json.RawMessage
}

// FnSpec is a scripted function.
type FnSpec struct {
	Steps []*Step
	Else  *Step
	Count bool
	Plain bool
}

// Step is what a call of a scripted function does.
type Step struct {
	Do    [][]json.RawMessage
	Ret   json.RawMessage
	Throw json.RawMessage
}

// Expected is parity/unist/expected.json.
type Expected struct {
	Packages     map[string]string
	RecordedWith struct{ Node string }
	Exports      map[string][]json.RawMessage
	Colors       []string
	Operators    []json.RawMessage
	IndexOf      []json.RawMessage
	Hosts        []HostRun
	Cases        []json.RawMessage
}

// HostRun is one run over host objects of the recording (parity/oracle_unist.cjs's runHosts): a walk by Fn
// ("visitParents" or "visit") of Node "tree" (R {type x, children [A {type y, tagName p, children []}, B {type x, name
// n}]}) or "function" (F, a function with a type, a tagName and a name x and empty children), with Test and Reverse;
// or a call of "is" on Node "node" (N {type x, value 1}), "no type" (N {value 1}) or "function", with Test and, with
// Parent, at index 0 of P {type p, children []}, whose result is Ret. Log is every `in` check ("has:<id>.<key>") and
// read ("get:<id>.<key>") of the hosts, in order, with "visit" for a call of the visitor and "test" for a call of a
// function test, joined with spaces.
//
// Test is "none" (no test), "string x" ("x"), "array y x" (["y", "x"]), "props type x" ({type: "x"}), "function" (a
// function that returns true), "check of x" (convert("x")) or "array of an array" ([["zzz"], "x"]).
type HostRun struct {
	Fn      string
	Node    string
	Test    string
	Reverse bool
	Parent  bool
	Ret     bool
	Log     string
}

// host is a host object that has the properties it is given and no others, and logs each `in` check and each read, as
// the Proxies of the oracle do.
type host struct {
	id    string
	props map[string]any
	log   *[]string
}

// Get reads a property.
func (h *host) Get(key string) any {
	*h.log = append(*h.log, "get:"+h.id+"."+key)
	if v, ok := h.props[key]; ok {
		return v
	}
	return jsvalue.Undefined{}
}

// Has is the in operator.
func (h *host) Has(key string) bool {
	*h.log = append(*h.log, "has:"+h.id+"."+key)
	_, ok := h.props[key]
	return ok
}

// functionHost is a host that is a function.
type functionHost struct{ *host }

// JSTypeOf reports "function".
func (functionHost) JSTypeOf() string { return "function" }

// RunHost runs h over Go host objects and returns its log and, for is, its result. It panics for a run it does not
// know, so that the recording cannot hold one that the Go tests leave out.
func RunHost(h *HostRun, api API) (log string, ret bool) {
	var events []string
	fnHost := func() any {
		return functionHost{&host{"F", map[string]any{"type": "x", "tagName": "x", "name": "x", "children": jsvalue.NewArray()}, &events}}
	}
	var test any
	switch h.Test {
	case "none":
		test = jsvalue.Undefined{}
	case "string x":
		test = "x"
	case "array y x":
		test = jsvalue.NewArray("y", "x")
	case "props type x":
		test = jsvalue.NewObject("type", "x")
	case "function":
		test = func() any { events = append(events, "test"); return true }
	case "check of x":
		test = api.Convert("x")
	case "array of an array":
		test = jsvalue.NewArray(jsvalue.NewArray("zzz"), "x")
	default:
		panic(harnessError{"unknown host test " + h.Test})
	}
	if h.Fn == "is" {
		var node any
		switch h.Node {
		case "node":
			node = &host{"N", map[string]any{"type": "x", "value": 1.0}, &events}
		case "no type":
			node = &host{"N", map[string]any{"value": 1.0}, &events}
		case "function":
			node = fnHost()
		default:
			panic(harnessError{"unknown host node " + h.Node})
		}
		if h.Parent {
			parent := &host{"P", map[string]any{"type": "p", "children": jsvalue.NewArray()}, &events}
			ret = api.Is(node, test, 0.0, parent)
		} else {
			ret = api.Is(node, test)
		}
		return strings.Join(events, " "), ret
	}
	var node any
	switch h.Node {
	case "tree":
		a := &host{"A", map[string]any{"type": "y", "tagName": "p", "children": jsvalue.NewArray()}, &events}
		b := &host{"B", map[string]any{"type": "x", "name": "n"}, &events}
		node = &host{"R", map[string]any{"type": "x", "children": jsvalue.NewArray(a, b)}, &events}
	case "function":
		node = fnHost()
	default:
		panic(harnessError{"unknown host node " + h.Node})
	}
	visitor := func() any { events = append(events, "visit"); return jsvalue.Undefined{} }
	args := []any{node, test, visitor, h.Reverse}
	if h.Test == "none" {
		args = []any{node, visitor, h.Reverse}
	}
	switch h.Fn {
	case "visitParents":
		api.VisitParents(args...)
	case "visit":
		api.Visit(args...)
	default:
		panic(harnessError{"unknown host function " + h.Fn})
	}
	return strings.Join(events, " "), false
}

// Operators computes with internal/jsop what parity/oracle_unist.cjs records as operators (a + b, a < b and a > b for
// each pair of the file's operands, in order) and indexOf (r.indexOf(b) for each receiver r and operand b), each
// {"ret": value} or {"throw": value}.
func Operators(f *File) (operators, indexOf []any) {
	r := &run{c: &Case{Name: "operators"}, named: map[any]string{}, values: map[string]any{}, fns: map[string]any{},
		seqs: map[any]int{}, counts: map[string]int{}}
	attempt := func(op func() any) (out map[string]any) {
		r.described = 0
		defer func() {
			if p := recover(); p != nil {
				out = map[string]any{"throw": r.thrownDesc(p)}
			}
		}()
		return map[string]any{"ret": r.desc(op())}
	}
	operands := make([]any, len(f.Operands))
	for i, s := range f.Operands {
		operands[i] = r.build(s, nil)
	}
	for _, a := range operands {
		for _, b := range operands {
			operators = append(operators, []any{
				attempt(func() any { return jsop.Add(a, b) }),
				attempt(func() any { return jsop.Less(a, b) }),
				attempt(func() any { return jsop.Greater(a, b) }),
			})
		}
	}
	for _, s := range f.Receivers {
		recv := r.build(s, nil)
		for _, b := range operands {
			indexOf = append(indexOf, attempt(func() any { return jsop.IndexOf(recv, "r.indexOf", b) }))
		}
	}
	return operators, indexOf
}

// dir is the module's parity/unist folder.
func dir() string {
	_, file, _, _ := runtime.Caller(0)
	return filepath.Join(filepath.Dir(file), "..", "..", "parity", "unist")
}

// Load reads the cases and the recording.
func Load() (*File, *Expected, error) {
	var f File
	var e Expected
	for name, v := range map[string]any{"cases.json": &f, "expected.json": &e} {
		raw, err := os.ReadFile(filepath.Join(dir(), name))
		if err != nil {
			return nil, nil, err
		}
		if err := json.Unmarshal(raw, v); err != nil {
			return nil, nil, fmt.Errorf("%s: %w", name, err)
		}
	}
	if len(f.Cases) != len(e.Cases) {
		return nil, nil, fmt.Errorf("%d cases, %d recorded", len(f.Cases), len(e.Cases))
	}
	return &f, &e, nil
}

// API is what a case calls: the ports' functions, as the parity tests wrap them. A nil function is not available
// (Run panics if a case needs it).
type API struct {
	Is           func(args ...any) bool
	Convert      func(args ...any) any
	VisitParents func(args ...any)
	Visit        func(args ...any)
}

// harnessError is a mistake in a case (not an outcome): Run panics with it.
type harnessError struct{ msg string }

func (e harnessError) Error() string { return e.msg }

// thrown is a value a scripted function throws.
type thrown struct{ v any }

type run struct {
	c         *Case
	api       API
	named     map[any]string // identity -> id
	values    map[string]any // id -> value
	order     []string
	fns       map[string]any // fn id -> scripted function
	seqs      map[any]int    // identity -> n
	trace     []any
	counts    map[string]int
	described int // values described so far (see maxDescribed)
}

// maxDescribed is the most values a case may describe (the largest recorded case describes about 1,500). A walk that
// does not end where it should (a tree that holds itself, walked by a port that misses the visitor's EXIT) is stopped
// by the walk's own bound only after MaxDepth levels, and each call it records down there describes all the ancestors
// of its node: tens of millions of values, several GB. Run panics instead, with a mistake of the case's.
const maxDescribed = 250000

func (r *run) fail(format string, args ...any) {
	panic(harnessError{r.c.Name + ": " + fmt.Sprintf(format, args...)})
}

// identity is a comparable key for an object's identity (nil for a value that has none here).
func identity(v any) any { return js.Identity(v) }

func (r *run) name(id string, v any) {
	if _, ok := r.values[id]; ok {
		r.fail("%s named twice", id)
	}
	r.values[id] = v
	r.named[identity(v)] = id
	r.order = append(r.order, id)
}

func (r *run) seq(v any) int {
	k := identity(v)
	if n, ok := r.seqs[k]; ok {
		return n
	}
	n := len(r.seqs)
	r.seqs[k] = n
	return n
}

// ctx is the call a scripted function's actions run in (nil outside one).
type ctx struct {
	args []any
	this any
}

func decode(raw json.RawMessage, v any) {
	if err := json.Unmarshal(raw, v); err != nil {
		panic(harnessError{"bad JSON " + string(raw) + ": " + err.Error()})
	}
}

// resolve reads a ref.
func (r *run) resolve(raw json.RawMessage, c *ctx) any {
	var ref map[string]json.RawMessage
	decode(raw, &ref)
	if a, ok := ref["arg"]; ok {
		var i int
		decode(a, &i)
		if c == nil || i >= len(c.args) {
			return jsvalue.Undefined{}
		}
		return c.args[i]
	}
	if _, ok := ref["this"]; ok {
		if c == nil {
			return jsvalue.Undefined{}
		}
		return c.this
	}
	if id, ok := ref["id"]; ok {
		var s string
		decode(id, &s)
		v, found := r.values[s]
		if !found {
			r.fail("no value %s", s)
		}
		return v
	}
	if g, ok := ref["get"]; ok {
		var parts []json.RawMessage
		decode(g, &parts)
		base := r.resolve(parts[0], c)
		if jsvalue.IsNullish(base) {
			return jsvalue.Undefined{}
		}
		return jsop.Get(base, keyOf(parts[1]))
	}
	if l, ok := ref["last"]; ok {
		base := r.resolve(l, c)
		if !jsvalue.IsArray(base) {
			return jsvalue.Undefined{}
		}
		items := jsvalue.Items(base)
		if len(items) == 0 {
			return jsvalue.Undefined{}
		}
		return items[len(items)-1]
	}
	r.fail("bad ref %s", raw)
	return nil
}

// keyOf is a key in an action or a ref: a string, or a number as its string.
func keyOf(raw json.RawMessage) string {
	var v any
	decode(raw, &v)
	return jsvalue.ToString(v)
}

// build builds a value spec.
func (r *run) build(raw json.RawMessage, c *ctx) any {
	if len(raw) == 0 {
		return jsvalue.Undefined{} // an absent spec (a step without ret)
	}
	var v any
	decode(raw, &v)
	m, isObj := v.(map[string]any)
	if !isObj {
		if _, isArr := v.([]any); isArr {
			r.fail("bare array in a spec")
		}
		return v // nil, bool, float64, string
	}
	var spec map[string]json.RawMessage
	decode(raw, &spec)
	str := func(k string) string {
		var s string
		decode(spec[k], &s)
		return s
	}
	switch m["$"] {
	case "undef":
		return jsvalue.Undefined{}
	case "num":
		switch s := str("v"); s {
		case "NaN":
			return math.NaN()
		case "Infinity":
			return math.Inf(1)
		case "-Infinity":
			return math.Inf(-1)
		case "-0":
			return math.Copysign(0, -1)
		default:
			f, err := strconv.ParseFloat(s, 64)
			if err != nil {
				r.fail("bad number %s", s)
			}
			return f
		}
	case "big":
		n, ok := new(big.Int).SetString(str("v"), 10)
		if !ok {
			r.fail("bad bigint")
		}
		return n
	case "sym":
		return jsvalue.NewSymbol(str("d"))
	case "obj":
		o := jsvalue.NewObject()
		if _, ok := spec["id"]; ok {
			r.name(str("id"), o)
		}
		var props [][2]json.RawMessage
		decode(spec["props"], &props)
		for _, p := range props {
			var k string
			decode(p[0], &k)
			o.Put(k, r.build(p[1], c))
		}
		return o
	case "arr":
		a := jsvalue.NewArray()
		if _, ok := spec["id"]; ok {
			r.name(str("id"), a)
		}
		var items []json.RawMessage
		decode(spec["items"], &items)
		for _, it := range items {
			a.Push(r.build(it, c))
		}
		return a
	case "log":
		if _, ok := spec["id"]; !ok {
			r.fail("a logged object needs an id")
		}
		o := &logObject{r: r, id: str("id"), values: jsvalue.NewObject(), reads: map[string]int{}}
		r.name(o.id, o)
		var props [][]json.RawMessage
		decode(spec["props"], &props)
		for _, p := range props {
			var k string
			decode(p[0], &k)
			if len(p) < 2 || k == "__proto__" {
				r.fail("bad logged property %s", p[0])
			}
			vals := make([]any, 0, len(p)-1)
			for _, s := range p[1:] {
				vals = append(vals, r.build(s, c))
			}
			o.values.Put(k, vals)
		}
		return o
	case "ref":
		v, found := r.values[str("id")]
		if !found {
			r.fail("no value %s", str("id"))
		}
		return v
	case "fn":
		return r.scripted(str("id"))
	case "check":
		var args []json.RawMessage
		decode(spec["args"], &args)
		built := make([]any, len(args))
		for i, a := range args {
			built[i] = r.build(a, c)
		}
		return r.api.Convert(built...)
	case "ta":
		var items []float64
		decode(spec["items"], &items)
		return typedArray(str("kind"), items, r)
	case "map":
		return jsvalue.NewMap()
	case "date":
		var ms float64
		decode(spec["ms"], &ms)
		return jsvalue.NewDate(ms)
	case "err":
		return &jsvalue.Error{Message: str("msg")}
	case "val":
		return r.resolve(spec["ref"], c)
	case "chain":
		var n int
		decode(spec["n"], &n)
		t := str("type")
		node := jsvalue.NewObject("type", t, "children", jsvalue.NewArray())
		for i := 1; i < n; i++ {
			node = jsvalue.NewObject("type", t, "children", jsvalue.NewArray(node))
		}
		return node
	case "nest":
		var n int
		decode(spec["n"], &n)
		v := r.build(spec["inner"], c)
		for i := 0; i < n; i++ {
			v = jsvalue.NewArray(v)
		}
		return v
	case "do":
		var actions [][]json.RawMessage
		decode(spec["actions"], &actions)
		for _, a := range actions {
			r.act(a, nil, nil, -1)
		}
		return jsvalue.Undefined{}
	}
	r.fail("bad spec %s", raw)
	return nil
}

// typedArray is new Kind(items).
func typedArray(kind string, items []float64, r *run) *jsvalue.TypedArray {
	var k jsvalue.TypedArrayKind
	var data []byte
	switch kind {
	case "Uint8Array":
		k = jsvalue.Uint8Array
		for _, x := range items {
			data = append(data, byte(x))
		}
	case "Float64Array":
		k = jsvalue.Float64Array
		for _, x := range items {
			data = binary.LittleEndian.AppendUint64(data, math.Float64bits(x))
		}
	case "BigInt64Array":
		k = jsvalue.BigInt64Array
		for _, x := range items {
			data = binary.LittleEndian.AppendUint64(data, uint64(int64(x)))
		}
	default:
		r.fail("bad typed array kind %s", kind)
	}
	return jsvalue.NewTypedArray(k, jsvalue.NewArrayBuffer(data), 0)
}

// act performs an action of a scripted function (fnID nil outside one).
func (r *run) act(a []json.RawMessage, c *ctx, fnID any, i int) {
	var kind string
	decode(a[0], &kind)
	target := r.resolve(a[1], c)
	skip := func() { r.trace = append(r.trace, []any{"skip", fnID, float64(i)}) }
	switch kind {
	case "set":
		var key any
		decode(a[2], &key)
		if o, ok := target.(*jsvalue.Object); ok && o != nil {
			if k, isString := key.(string); isString {
				o.Put(k, r.build(a[3], c))
				return
			}
		}
		if arr, ok := target.(*jsvalue.Array); ok && arr != nil {
			if f, isNumber := key.(float64); isNumber && f == math.Trunc(f) && f >= 0 && f <= float64(arr.Len()) {
				arr.SetAt(int(f), r.build(a[3], c))
				return
			}
		}
		skip()
	case "del":
		if o, ok := target.(*jsvalue.Object); ok && o != nil {
			o.Delete(keyOf(a[2]))
			return
		}
		skip()
	case "splice":
		arr, ok := target.(*jsvalue.Array)
		if !ok || arr == nil {
			skip()
			return
		}
		start, deleteCount := r.build(a[2], c), r.build(a[3], c)
		items := make([]any, 0, len(a)-4)
		for _, s := range a[4:] {
			items = append(items, r.build(s, c))
		}
		splice(arr, start, deleteCount, items)
	case "push":
		arr, ok := target.(*jsvalue.Array)
		if !ok || arr == nil {
			skip()
			return
		}
		for _, s := range a[2:] {
			arr.Push(r.build(s, c))
		}
	default:
		r.fail("bad action %s", kind)
	}
}

// splice is Array.prototype.splice(start, deleteCount, ...items), both counts given.
func splice(arr *jsvalue.Array, start, deleteCount any, items []any) {
	n := float64(arr.Len())
	rel := toIntegerOrInfinity(start)
	var actualStart float64
	if rel < 0 {
		actualStart = math.Max(n+rel, 0)
	} else {
		actualStart = math.Min(rel, n)
	}
	dc := math.Min(math.Max(toIntegerOrInfinity(deleteCount), 0), n-actualStart)
	s, d := int(actualStart), int(dc)
	ref := arr.Ref()
	rest := append([]any(nil), (*ref)[s+d:]...)
	*ref = append(append((*ref)[:s], items...), rest...)
}

func toIntegerOrInfinity(v any) float64 {
	f := jsvalue.ToNumber(v)
	if math.IsNaN(f) {
		return 0
	}
	return math.Trunc(f)
}

// logObject is a logged object: a host object whose own properties are getters, which record each read in the
// trace and return their values in turn (the last again after them). Its other properties are Object.prototype's, read
// as a plain object reads them, without a record.
type logObject struct {
	r      *run
	id     string
	values *jsvalue.Object // key -> []any, the properties in a plain object's order
	reads  map[string]int
}

// Get reads a property.
func (o *logObject) Get(key string) any {
	v, own := o.values.Lookup(key)
	if !own {
		return js.Get(jsvalue.NewObject(), key)
	}
	o.r.trace = append(o.r.trace, []any{"get", o.id, key})
	vals := v.([]any)
	k := min(o.reads[key], len(vals)-1)
	o.reads[key]++
	return vals[k]
}

// Has is the in operator.
func (o *logObject) Has(key string) bool { return o.values.Has(key) || js.ObjectPrototypeNames[key] }

// Keys lists the own properties, in for-in order.
func (o *logObject) Keys() []string { return o.values.Keys() }

// scriptFn is a scripted function that receives this; plainFn one that does not.
type scriptFn struct {
	r    *run
	id   string
	spec *FnSpec
	n    int
}

type plainFn struct{ f *scriptFn }

// JSTypeOf reports "function".
func (*scriptFn) JSTypeOf() string { return "function" }

// CallThis calls the function with this.
func (f *scriptFn) CallThis(this any, args ...any) any { return f.call(this, args) }

// CallJS calls the function without a this.
func (f *scriptFn) CallJS(args ...any) any { return f.call(jsvalue.Undefined{}, args) }

// JSTypeOf reports "function".
func (*plainFn) JSTypeOf() string { return "function" }

// CallJS calls the function.
func (p *plainFn) CallJS(args ...any) any { return p.f.call(nil, args) }

func (f *scriptFn) call(this any, args []any) any {
	r := f.r
	k := f.n
	f.n++
	if f.spec.Count {
		r.counts[f.id] = f.n
	} else {
		var t any
		if f.spec.Plain {
			t = map[string]any{"$": "na"}
		} else {
			t = r.desc(this)
		}
		descs := make([]any, len(args))
		for i, a := range args {
			descs[i] = r.desc(a)
		}
		r.trace = append(r.trace, []any{"call", f.id, t, descs})
	}
	var step *Step
	if k < len(f.spec.Steps) {
		step = f.spec.Steps[k]
	} else {
		step = f.spec.Else
	}
	if step == nil {
		step = &Step{}
	}
	c := &ctx{args: args, this: this}
	if f.spec.Plain {
		c.this = jsvalue.Undefined{}
	}
	for i, a := range step.Do {
		r.act(a, c, f.id, i)
	}
	if len(step.Throw) > 0 {
		panic(thrown{r.build(step.Throw, c)})
	}
	return r.build(step.Ret, c)
}

func (r *run) scripted(id string) any {
	if f, ok := r.fns[id]; ok {
		return f
	}
	spec, ok := r.c.Fns[id]
	if !ok {
		r.fail("no function %s", id)
	}
	f := &scriptFn{r: r, id: id, spec: &spec}
	var v any = f
	if spec.Plain {
		v = &plainFn{f}
	}
	r.fns[id] = v
	return v
}

// fnID is the id of a scripted function, or "".
func (r *run) fnID(v any) string {
	for id, f := range r.fns {
		if f == v {
			return id
		}
	}
	return ""
}

// desc describes a value as parity/oracle_unist.cjs does.
func (r *run) desc(v any) any { return r.describe(v, map[any]bool{}) }

func (r *run) describe(v any, stack map[any]bool) any {
	if r.described++; r.described > maxDescribed {
		r.fail("more than %d values described: a walk without end?", maxDescribed)
	}
	switch x := v.(type) {
	case jsvalue.Undefined:
		return map[string]any{"$": "undef"}
	case bool, string:
		return x
	case *big.Int:
		if x != nil {
			return map[string]any{"$": "big", "v": x.String()}
		}
	case jsvalue.Symbol:
		return map[string]any{"$": "sym", "d": x.Description()}
	}
	if jsvalue.IsNull(v) {
		return nil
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
	if js.TypeOf(v) == "function" {
		if id := r.fnID(v); id != "" {
			return map[string]any{"$": "fn", "id": id}
		}
		return map[string]any{"$": "check", "n": float64(r.seq(v))}
	}
	if id, ok := r.named[identity(v)]; ok && identity(v) != nil {
		return map[string]any{"$": "ref", "id": id}
	}
	switch x := v.(type) {
	case *jsvalue.Error:
		return map[string]any{"$": "err", "type": "Error", "msg": x.Message}
	case *jsvalue.TypeError:
		return map[string]any{"$": "err", "type": "TypeError", "msg": x.Message}
	case *jsvalue.RangeError:
		return map[string]any{"$": "err", "type": "RangeError", "msg": x.Message}
	case *jsvalue.Map:
		return map[string]any{"$": "map", "n": float64(r.seq(v))}
	case *jsvalue.Date:
		return map[string]any{"$": "date", "n": float64(r.seq(v))}
	case *jsvalue.TypedArray:
		return map[string]any{"$": "ta", "kind": x.Kind().String(), "n": float64(r.seq(v))}
	}
	n := float64(r.seq(v))
	k := identity(v)
	if stack[k] {
		return map[string]any{"$": "cycle", "n": n}
	}
	stack[k] = true
	defer delete(stack, k)
	switch x := v.(type) {
	case *jsvalue.Array:
		items := make([]any, x.Len())
		for i, it := range x.Items() {
			items[i] = r.describe(it, stack)
		}
		return map[string]any{"$": "arr", "n": n, "items": items}
	case *jsvalue.Object:
		props := make([]any, 0, x.Len())
		for _, key := range x.Keys() {
			props = append(props, []any{key, r.describe(x.Get(key), stack)})
		}
		return map[string]any{"$": "obj", "n": n, "props": props}
	}
	panic(harnessError{fmt.Sprintf("%s: cannot describe %T", r.c.Name, v)})
}

func (r *run) snapshot(v any) any {
	switch x := v.(type) {
	case *jsvalue.Array:
		items := make([]any, x.Len())
		for i, it := range x.Items() {
			items[i] = r.desc(it)
		}
		return map[string]any{"items": items}
	case *jsvalue.Object:
		props := make([]any, 0, x.Len())
		for _, key := range x.Keys() {
			props = append(props, []any{key, r.desc(x.Get(key))})
		}
		return map[string]any{"props": props}
	}
	return map[string]any{"other": r.desc(v)}
}

// thrownDesc describes what a call panicked with: an error of the ports, or a value a scripted function threw. Any
// other panic passes through.
func (r *run) thrownDesc(p any) any {
	switch x := p.(type) {
	case thrown:
		return r.desc(x.v)
	case *jsvalue.Error, *jsvalue.TypeError, *jsvalue.RangeError:
		return r.desc(x)
	}
	panic(p)
}

// Run runs a case and returns its record, as JSON-shaped Go values (maps, slices, float64, string, bool, nil).
func Run(c *Case, api API) (record map[string]any) {
	r := &run{c: c, api: api, named: map[any]string{}, values: map[string]any{}, fns: map[string]any{},
		seqs: map[any]int{}, counts: map[string]int{}, trace: []any{}}
	for id, spec := range c.Fns {
		if spec.Count {
			r.counts[id] = 0
		}
	}
	out := r.call()
	if c.Overflow {
		return map[string]any{"name": c.Name, "out": out}
	}
	after := make([]any, len(r.order))
	for i, id := range r.order {
		after[i] = []any{id, r.snapshot(r.values[id])}
	}
	record = map[string]any{"name": c.Name, "out": out, "trace": r.trace, "after": after}
	if len(r.counts) > 0 {
		counts := map[string]any{}
		for id, n := range r.counts {
			counts[id] = float64(n)
		}
		record["counts"] = counts
	}
	return record
}

// call runs the case's call and describes its outcome.
func (r *run) call() (out map[string]any) {
	defer func() {
		if p := recover(); p != nil {
			if _, isHarness := p.(harnessError); isHarness {
				panic(p)
			}
			out = map[string]any{"throw": r.thrownDesc(p)}
		}
	}()
	c := r.c
	for _, v := range c.Vals {
		r.build(v, nil)
	}
	buildAll := func(raw json.RawMessage) []any {
		var specs []json.RawMessage
		decode(raw, &specs)
		out := make([]any, len(specs))
		for i, s := range specs {
			out[i] = r.build(s, nil)
		}
		return out
	}
	var args []any
	if c.Op != "same" {
		args = buildAll(c.Args)
	}
	switch c.Op {
	case "is":
		return map[string]any{"ret": r.desc(r.api.Is(args...))}
	case "same":
		var pair []json.RawMessage
		decode(c.Args, &pair)
		a, b := buildAll(pair[0]), buildAll(pair[1])
		return map[string]any{"ret": js.Same(r.api.Convert(a...), r.api.Convert(b...))}
	case "convert":
		check := r.api.Convert(args...)
		out = map[string]any{"ret": r.desc(check)}
		for _, call := range c.Calls {
			if call.Do != nil {
				for i, a := range call.Do {
					r.act(a, nil, nil, i)
				}
				continue
			}
			r.trace = append(r.trace, []any{"check", r.checkCall(check, call)})
		}
		return out
	case "visitParents":
		r.api.VisitParents(args...)
		return map[string]any{"ret": r.desc(jsvalue.Undefined{})}
	case "visit":
		r.api.Visit(args...)
		return map[string]any{"ret": r.desc(jsvalue.Undefined{})}
	}
	r.fail("bad op %s", c.Op)
	return nil
}

// checkCall is check.call(this, ...args) of a convert case, described.
func (r *run) checkCall(check any, call CallSpec) (out map[string]any) {
	defer func() {
		if p := recover(); p != nil {
			if _, isHarness := p.(harnessError); isHarness {
				panic(p)
			}
			out = map[string]any{"throw": r.thrownDesc(p)}
		}
	}()
	this := r.build(call.This, nil)
	args := make([]any, len(call.Args))
	for i, s := range call.Args {
		args[i] = r.build(s, nil)
	}
	return map[string]any{"ret": r.desc(check.(jsop.ThisCaller).CallThis(this, args...))}
}

// Normalize turns JSON-shaped Go values into what decoding their JSON gives (so that a record compares with a
// recording by reflect.DeepEqual).
func Normalize(v any) any {
	raw, err := json.Marshal(v)
	if err != nil {
		panic(err)
	}
	var out any
	if err := json.Unmarshal(raw, &out); err != nil {
		panic(err)
	}
	return out
}

// Diff returns where two decoded JSON values first differ ("" when they are equal).
func Diff(path string, a, b any) string {
	if reflect.DeepEqual(a, b) {
		return ""
	}
	switch x := a.(type) {
	case map[string]any:
		y, ok := b.(map[string]any)
		if !ok {
			break
		}
		for k := range x {
			if d := Diff(path+"."+k, x[k], y[k]); d != "" {
				return d
			}
		}
		for k := range y {
			if _, ok := x[k]; !ok {
				return fmt.Sprintf("%s.%s: missing, want %s", path, k, short(y[k]))
			}
		}
	case []any:
		y, ok := b.([]any)
		if !ok {
			break
		}
		for i := 0; i < len(x) && i < len(y); i++ {
			if d := Diff(fmt.Sprintf("%s[%d]", path, i), x[i], y[i]); d != "" {
				return d
			}
		}
		if len(x) != len(y) {
			return fmt.Sprintf("%s: length %d, want %d", path, len(x), len(y))
		}
	}
	return fmt.Sprintf("%s: got %s, want %s", path, short(a), short(b))
}

func short(v any) string {
	raw, _ := json.Marshal(v)
	if len(raw) > 300 {
		return string(raw[:300]) + "..."
	}
	return string(raw)
}
