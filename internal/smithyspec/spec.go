// Package smithyspec runs the parity cases of the smithy-1 batch (the @smithy ports) in Go: it is the twin of the
// interpreter in parity/oracle_smithy.cjs, which runs the same cases on the original packages.
//
// # Cases
//
// parity/smithy/cases.json (written by tools/gen_smithy_cases.cjs) holds a list of cases. A case is a small program:
//
//	{ "name": "...", "vals": [[id, spec], ...], "fns": {id: {"seq": [action, ...]}}, "steps": [step, ...], "show": [id] }
//
// vals are built in order and named; fns are scripted functions; the steps run in order, each in a macrotask of its
// own (the microtasks it queues run to the end before the next step); show lists values described at the end.
//
// Steps:
//   - {"call": "pkg/name", "args": [spec...], "as": id}: calls an export (pkg/Class.method calls a static method);
//   - {"new": "pkg/Class", "args": [...], "as": id}: constructs ("node/URL" is Node's own URL class, which
//     url-parser parses a string with: internal/nodeurl);
//   - {"invoke": id, "args": [...], "as": id}: calls a named function value;
//   - {"method": id, "name": m, "args": [...], "as": id}: calls a method of a named object;
//   - {"settle": id, "how": "resolve" | "reject", "with": spec}: settles a deferred promise;
//   - {"poke": id, "index": i, "value": n}: sets a byte of a named ArrayBuffer or Uint8Array;
//   - {"assign": id, "key": k, "value": spec}: obj[k] = value (strict mode);
//   - {"same": [id, id]}: Object.is of two named values;
//   - {"show": id}: describes a named value by what it holds (see Descriptions);
//   - {"group": [step, ...]}: runs its steps in one macrotask, with no microtask between them (a step of a group without
//     "as" is labelled by the group's label, a dot and its index).
//
// A call's outcome goes to the trace: ["ret", label, desc] or ["throw", label, desc], where label is the step's "as" or
// its index; a promise result is followed, and its settlement traced when it comes (["fulfilled", label, desc] or
// ["rejected", label, desc]). A result other than undefined is named by "as".
//
// Specs: a JSON string, number, boolean or null is itself; otherwise an object with "$":
//   - "undef"; "num" {v: "NaN" | "Infinity" | "-Infinity" | "-0"}; "big" {v}; "sym" {d}; "units" {v: UTF-16 units};
//   - "ref" {id}: a named value (or a deferred's promise); "fn" {id}: the scripted function (one per id);
//   - "obj" {props: [[k, spec]...], syms: [[symbol id, spec]...]}: an ordinary object (own data properties);
//   - "arr" {items}: an array (*jsvalue.Array); "slice" {items}: the same array in JavaScript, a []any in Go;
//   - "ab" {v: bytes}: an ArrayBuffer; "u8" {v}: a Uint8Array over its own buffer; "bytes" {v}: the same in
//     JavaScript, a []byte in Go; "ta" {kind, buf, off, len?}: a typed array over a buffer; "dv" {buf, off, len?};
//   - "set" {items}; "map" {entries}; "err" {class, message}: an Error, TypeError or RangeError;
//   - "log" {id, props}: an object that traces every read of a string key (["get", id, key]; toString, valueOf, then,
//     toJSON and constructor are left out, being reads of JavaScript's conversions) and every `in` check (["has", id,
//     key]) - a Proxy in JavaScript, a host object (internal/js's Getter, Haser and Keyser) in Go;
//   - "deferred" {id}: a pending promise that a settle step settles; "thenable" {then: fn id}: an object whose then is a
//     scripted function (a jspromise.Thenable in Go); "url" {v}: new URL(v) (a *nodeurl.URL in Go).
//
// A scripted function traces each call (["call", id, this, [args]]) and acts by its call count, the last action
// repeated: {"callArg": i, "args": [specs]} calls its i-th argument, then {"throw": spec} throws or {"ret": spec}
// returns (undefined without either).
//
// # Descriptions
//
// Values are described as specs are written, with: {"$": "ref", id} for a named value (but the value a show step
// describes is described by what it holds; a named value inside it is a reference, itself included); {"$": "promise", n} (n counts
// the case's promises by first appearance); {"$": "fn"} for a function that is not named, {"$": "builtin", of, name}
// for one of Object.prototype or Array.prototype; {"$": "Object.prototype"}; {"$": "seen", n} for an object described
// again within one description; {"$": "ta", kind, v: the view's bytes, buf, off} (buf and off only for a view of a
// named buffer: other buffers depend on Node's pool); {"$": "dv", ...} likewise; {"$": "ab", v}; {"$": "error", name,
// message, code?, input?} (input is ERR_INVALID_URL's); {"$": "perr", class, keys, message, ownMessage, error} for
// @smithy/property-provider's errors (class is the name of the prototype's constructor);
// {"$": "inst", class, props} for protocol-http's classes; {"$": "url", href} for a URL; {"$": "regexp", source,
// flags}; {"$": "obj", props, syms?, proto?} for any other object (proto when it is not Object.prototype). A property
// key that is not well-formed UTF-16 is described by its units, as a string is.
package smithyspec

import (
	"encoding/json"
	"fmt"
	"math"
	"math/big"
	"os"
	"path/filepath"
	"reflect"
	"runtime"
	"strconv"

	"github.com/gav4you/npmgo/internal/js"
	"github.com/gav4you/npmgo/internal/jsloop"
	"github.com/gav4you/npmgo/internal/jspromise"
	"github.com/gav4you/npmgo/internal/jsvalue"
	"github.com/gav4you/npmgo/internal/jsx"
	"github.com/gav4you/npmgo/internal/nodebuf"
	"github.com/gav4you/npmgo/internal/nodeurl"
)

// Case is one case of cases.json.
type Case struct {
	Name  string                     `json:"name"`
	Vals  [][2]json.RawMessage       `json:"vals"`
	Fns   map[string]json.RawMessage `json:"fns"`
	Steps []Step                     `json:"steps"`
	Show  []string                   `json:"show"`
}

// Step is one step of a case.
type Step struct {
	Call   string            `json:"call"`
	New    string            `json:"new"`
	Invoke string            `json:"invoke"`
	Method string            `json:"method"`
	Name   string            `json:"name"`
	Args   []json.RawMessage `json:"args"`
	As     string            `json:"as"`
	Settle string            `json:"settle"`
	How    string            `json:"how"`
	With   json.RawMessage   `json:"with"`
	Poke   string            `json:"poke"`
	Index  int               `json:"index"`
	Value  json.RawMessage   `json:"value"`
	Assign string            `json:"assign"`
	Key    string            `json:"key"`
	Same   []string          `json:"same"`
	Group  []Step            `json:"group"`
	ShowID string            `json:"show"`
}

// File is cases.json.
type File struct {
	Cases []Case `json:"cases"`
}

// Recorded is one case of expected.json.
type Recorded struct {
	Name  string          `json:"name"`
	Trace json.RawMessage `json:"trace"`
}

// Expected is expected.json.
type Expected struct {
	Packages     map[string]string            `json:"packages"`
	RecordedWith map[string]string            `json:"recordedWith"`
	Builds       map[string]json.RawMessage   `json:"builds"`
	Exports      map[string][]json.RawMessage `json:"exports"`
	Cases        []Recorded                   `json:"cases"`
}

// dir is the module's parity/smithy folder.
func dir() string {
	_, file, _, _ := runtime.Caller(0)
	return filepath.Join(filepath.Dir(file), "..", "..", "parity", "smithy")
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

// Q is the microtask queue the async ports take (the case's loop).
type Q = jsloop.Microtasks

// Func is an export as a case calls it: its arguments as JavaScript passes them (only those given).
type Func func(q Q, args []any) any

// API is what the cases call, by "pkg/name": Funcs for call steps, Classes for new steps, and Method for method steps
// on the ports' objects (ok is false for a value or a name it does not know, which Run then calls as
// recv[name](...args)).
type API struct {
	Funcs   map[string]Func
	Classes map[string]Func
	Method  func(recv any, name string, args []any) (result any, ok bool)
	// Builtin describes the ports' values that stand for JavaScript's built-in objects and functions (ok false for any
	// other value).
	Builtin func(v any) (desc any, ok bool)
	// Describe describes the ports' own objects (ok false for any other value); d describes the values inside.
	Describe func(v any, d func(any) any) (desc any, ok bool)
}

// harnessError is a mistake in a case (not an outcome): Run panics with it.
type harnessError struct{ msg string }

func (e harnessError) Error() string { return e.msg }

type run struct {
	c         *Case
	api       *API
	loop      *jsloop.Virtual
	ids       []identified // named values and scripted functions, for references
	values    map[string]any
	fns       map[string]*scriptFn
	deferreds map[string][2]func(any)
	promises  []*jspromise.Promise
	trace     []any
}

type identified struct {
	v  any
	id string
}

func (r *run) fail(format string, args ...any) {
	panic(harnessError{fmt.Sprintf("%s: %s", r.c.Name, fmt.Sprintf(format, args...))})
}

// Run runs a case and returns its trace as JSON.
func Run(c *Case, api *API) json.RawMessage {
	r := &run{c: c, api: api, loop: jsloop.NewVirtual(0), values: map[string]any{}, fns: map[string]*scriptFn{},
		deferreds: map[string][2]func(any){}}
	r.trace = []any{}
	for _, kv := range c.Vals {
		var id string
		if err := json.Unmarshal(kv[0], &id); err != nil {
			r.fail("bad val %s", kv[0])
		}
		r.name(id, r.build(kv[1]))
	}
	for i := range c.Steps {
		label := c.Steps[i].As
		if label == "" {
			label = strconv.Itoa(i)
		}
		r.step(label, &c.Steps[i])
		r.loop.Run()
	}
	for _, id := range c.Show {
		r.trace = append(r.trace, []any{"show", id, r.descShown(r.value(id))})
	}
	out, err := json.Marshal(r.trace)
	if err != nil {
		r.fail("marshal: %v", err)
	}
	return out
}

// value is the named value id, or undefined.
func (r *run) value(id string) any {
	if v, ok := r.values[id]; ok {
		return v
	}
	return jsvalue.Undefined{}
}

func (r *run) name(id string, v any) {
	if _, dup := r.values[id]; dup {
		r.fail("%s named twice", id)
	}
	r.values[id] = v
	switch v.(type) {
	case string, bool, nil, jsvalue.Undefined, *big.Int:
		return
	}
	if jsvalue.IsNumber(v) {
		return
	}
	r.ids = append(r.ids, identified{v, id})
}

// idOf is the id of a named value or scripted function.
func (r *run) idOf(v any) (string, bool) {
	for i := len(r.ids) - 1; i >= 0; i-- { // the latest name, as the oracle's map keeps it
		if jsvalue.Identical(r.ids[i].v, v) {
			return r.ids[i].id, true
		}
	}
	return "", false
}

func (r *run) step(label string, s *Step) {
	args := func() []any {
		out := make([]any, len(s.Args))
		for k, a := range s.Args {
			out[k] = r.build(a)
		}
		return out
	}
	var result any = jsvalue.Undefined{}
	switch {
	case s.Group != nil:
		for k := range s.Group {
			g := &s.Group[k]
			l := g.As
			if l == "" {
				l = label + "." + strconv.Itoa(k)
			}
			r.step(l, g)
		}
	case s.Call != "":
		f := r.api.Funcs[s.Call]
		if f == nil {
			r.fail("no function %s", s.Call)
		}
		a := args()
		result = r.record(label, func() any { return f(r.loop, a) })
	case s.New != "":
		f := r.api.Classes[s.New]
		if f == nil {
			r.fail("no class %s", s.New)
		}
		a := args()
		result = r.record(label, func() any { return f(r.loop, a) })
	case s.Invoke != "":
		f := r.value(s.Invoke)
		a := args()
		result = r.record(label, func() any { return js.Call(f, "f", a...) })
	case s.Method != "":
		recv := r.value(s.Method)
		a := args()
		result = r.record(label, func() any {
			if r.api.Method != nil {
				if v, ok := r.api.Method(recv, s.Name, a); ok {
					return v
				}
			}
			return jsx.CallMethod(recv, s.Name, "o."+s.Name, a...)
		})
	case s.Settle != "":
		r.settle(s.Settle, s.How, s.With)
	case s.ShowID != "":
		r.trace = append(r.trace, []any{"show", s.ShowID, r.descShown(r.value(s.ShowID))})
	case s.Poke != "":
		switch t := r.values[s.Poke].(type) {
		case *jsvalue.ArrayBuffer:
			t.Bytes()[s.Index] = r.pokeValue(s.Value)
		case *jsvalue.TypedArray:
			t.Buffer().Bytes()[t.ByteOffset()+s.Index] = r.pokeValue(s.Value)
		default:
			r.fail("cannot poke %T", t)
		}
	case s.Assign != "":
		obj := r.value(s.Assign)
		v := r.build(s.Value)
		result = r.record(label, func() any { jsx.Set(obj, s.Key, v); return jsvalue.Undefined{} })
	case s.Same != nil:
		r.trace = append(r.trace, []any{"same", s.Same[0], s.Same[1], js.Is(r.value(s.Same[0]), r.value(s.Same[1]))})
	default:
		r.fail("bad step %s", label)
	}
	if s.As != "" && !jsvalue.IsUndefined(result) {
		r.name(s.As, result)
	}
}

func (r *run) pokeValue(raw json.RawMessage) byte {
	var n int
	if err := json.Unmarshal(raw, &n); err != nil {
		r.fail("bad poke value %s", raw)
	}
	return byte(n)
}

// record runs a call and traces its outcome; a promise result is followed.
func (r *run) record(label string, f func() any) (result any) {
	var threw bool
	var value any
	func() {
		defer func() {
			if x := recover(); x != nil {
				if h, ok := x.(harnessError); ok {
					panic(h)
				}
				threw, value = true, jspromise.Caught(x)
			}
		}()
		value = f()
	}()
	if threw {
		r.trace = append(r.trace, []any{"throw", label, r.desc(value)})
		return jsvalue.Undefined{}
	}
	r.trace = append(r.trace, []any{"ret", label, r.desc(value)})
	if p, ok := value.(*jspromise.Promise); ok && p != nil {
		p.Then(func(v any) any {
			r.trace = append(r.trace, []any{"fulfilled", label, r.desc(v)})
			return jsvalue.Undefined{}
		}, func(e any) any {
			r.trace = append(r.trace, []any{"rejected", label, r.desc(e)})
			return jsvalue.Undefined{}
		})
	}
	return value
}

func (r *run) settle(id, how string, with json.RawMessage) {
	d, ok := r.deferreds[id]
	if !ok {
		r.fail("no deferred %s", id)
	}
	v := r.build(with)
	if how == "resolve" {
		d[0](v)
	} else {
		d[1](v)
	}
}

// ---- values ------------------------------------------------------------------------

type spec struct {
	Dollar  string               `json:"$"`
	V       json.RawMessage      `json:"v"`
	D       string               `json:"d"`
	ID      string               `json:"id"`
	Props   [][2]json.RawMessage `json:"props"`
	Syms    [][2]json.RawMessage `json:"syms"`
	Items   []json.RawMessage    `json:"items"`
	Entries [][2]json.RawMessage `json:"entries"`
	Kind    string               `json:"kind"`
	Buf     json.RawMessage      `json:"buf"`
	Off     int                  `json:"off"`
	Len     *int                 `json:"len"`
	Class   string               `json:"class"`
	Message string               `json:"message"`
	Then    string               `json:"then"`
}

var typedKinds = map[string]jsvalue.TypedArrayKind{
	"Int8Array": jsvalue.Int8Array, "Uint8Array": jsvalue.Uint8Array, "Uint8ClampedArray": jsvalue.Uint8ClampedArray,
	"Int16Array": jsvalue.Int16Array, "Uint16Array": jsvalue.Uint16Array, "Int32Array": jsvalue.Int32Array,
	"Uint32Array": jsvalue.Uint32Array, "Float32Array": jsvalue.Float32Array, "Float64Array": jsvalue.Float64Array,
	"BigInt64Array": jsvalue.BigInt64Array, "BigUint64Array": jsvalue.BigUint64Array,
}

func (r *run) build(raw json.RawMessage) any {
	if len(raw) == 0 {
		return jsvalue.Undefined{}
	}
	switch raw[0] {
	case '"':
		var s string
		json.Unmarshal(raw, &s)
		return s
	case 't', 'f':
		return raw[0] == 't'
	case 'n':
		return nil
	case '{':
	default:
		f, err := strconv.ParseFloat(string(raw), 64)
		if err != nil {
			r.fail("bad number %s", raw)
		}
		return f
	}
	var s spec
	if err := json.Unmarshal(raw, &s); err != nil {
		r.fail("bad spec %s: %v", raw, err)
	}
	bytesOf := func() []byte {
		var v []int
		json.Unmarshal(s.V, &v)
		b := make([]byte, len(v))
		for i, x := range v {
			b[i] = byte(x)
		}
		return b
	}
	switch s.Dollar {
	case "undef":
		return jsvalue.Undefined{}
	case "num":
		var v string
		json.Unmarshal(s.V, &v)
		switch v {
		case "NaN":
			return math.NaN()
		case "Infinity":
			return math.Inf(1)
		case "-Infinity":
			return math.Inf(-1)
		case "-0":
			return math.Copysign(0, -1)
		}
		r.fail("bad num %s", v)
	case "big":
		var v string
		json.Unmarshal(s.V, &v)
		b, _ := new(big.Int).SetString(v, 10)
		return b
	case "sym":
		return jsvalue.NewSymbol(s.D)
	case "units":
		var u []uint16
		json.Unmarshal(s.V, &u)
		return nodebuf.FromUnits(u)
	case "ref":
		return r.value(s.ID) // undefined for a value never named (a call that threw)
	case "fn":
		return r.scripted(s.ID)
	case "obj":
		o := jsvalue.NewObject()
		for _, p := range s.Props {
			var k string
			json.Unmarshal(p[0], &k)
			o.Set(k, r.build(p[1]))
		}
		for _, p := range s.Syms {
			var id string
			json.Unmarshal(p[0], &id)
			sym, ok := r.values[id].(jsvalue.Symbol)
			if !ok {
				r.fail("no symbol %s", id)
			}
			o.SetSymbol(sym, r.build(p[1]))
		}
		return o
	case "arr":
		a := jsvalue.NewArray()
		for _, it := range s.Items {
			a.Push(r.build(it))
		}
		return a
	case "slice":
		out := make([]any, len(s.Items))
		for i, it := range s.Items {
			out[i] = r.build(it)
		}
		return out
	case "ab":
		return jsvalue.NewArrayBuffer(bytesOf())
	case "u8":
		return jsvalue.NewTypedArray(jsvalue.Uint8Array, jsvalue.NewArrayBuffer(bytesOf()), 0)
	case "bytes":
		return bytesOf()
	case "ta":
		buf := r.build(s.Buf).(*jsvalue.ArrayBuffer)
		if s.Len == nil {
			return jsvalue.NewTypedArray(typedKinds[s.Kind], buf, s.Off)
		}
		return jsvalue.NewTypedArray(typedKinds[s.Kind], buf, s.Off, *s.Len)
	case "dv":
		buf := r.build(s.Buf).(*jsvalue.ArrayBuffer)
		if s.Len == nil {
			return jsvalue.NewDataView(buf, s.Off)
		}
		return jsvalue.NewDataView(buf, s.Off, *s.Len)
	case "set":
		set := jsvalue.NewSet()
		for _, it := range s.Items {
			set.Add(r.build(it))
		}
		return set
	case "map":
		m := jsvalue.NewMap()
		for _, e := range s.Entries {
			m.Set(r.build(e[0]), r.build(e[1]))
		}
		return m
	case "log":
		h := &logged{r: r, id: s.ID, props: jsvalue.NewObject()}
		for _, p := range s.Props {
			var k string
			json.Unmarshal(p[0], &k)
			h.props.Set(k, r.build(p[1]))
		}
		return h
	case "err":
		switch s.Class {
		case "TypeError":
			return &jsvalue.TypeError{Message: s.Message}
		case "RangeError":
			return &jsvalue.RangeError{Message: s.Message}
		}
		return &jsvalue.Error{Message: s.Message}
	case "deferred":
		var resolve, reject func(any)
		p := jspromise.New(r.loop, func(a, b func(any)) { resolve, reject = a, b })
		r.deferreds[s.ID] = [2]func(any){resolve, reject}
		return p
	case "thenable":
		return &thenable{then: r.scripted(s.Then)}
	case "url":
		var v string
		json.Unmarshal(s.V, &v)
		return nodeurl.Parse(v)
	}
	r.fail("bad spec %s", raw)
	return nil
}

// scriptFn is a scripted function: a JavaScript function value that traces its calls, with or without a this.
type scriptFn struct {
	r     *run
	id    string
	seq   []json.RawMessage
	calls int
}

// JSTypeOf reports "function".
func (*scriptFn) JSTypeOf() string { return "function" }

// CallJS is a call without a this (undefined).
func (f *scriptFn) CallJS(args ...any) any { return f.call(jsvalue.Undefined{}, args) }

// CallThis is a call with a this.
func (f *scriptFn) CallThis(this any, args ...any) any { return f.call(this, args) }

// functionNames are the properties a function inherits from Function.prototype (and has: length, name).
var functionNames = map[string]bool{"apply": true, "bind": true, "call": true, "arguments": true, "caller": true}

// Get reads a property of the function as the oracle's function (...args) has it: length 0, name "f", the methods of
// Function.prototype (functions not modelled further), then what every object inherits.
func (f *scriptFn) Get(name string) any {
	switch name {
	case "length":
		return 0.0
	case "name":
		return "f"
	}
	if functionNames[name] {
		return func() {}
	}
	return js.Get(jsvalue.NewObject(), name)
}

func (r *run) scripted(id string) *scriptFn {
	if f, ok := r.fns[id]; ok {
		return f
	}
	raw, ok := r.c.Fns[id]
	if !ok {
		r.fail("no fn %s", id)
	}
	var s struct {
		Seq []json.RawMessage `json:"seq"`
	}
	json.Unmarshal(raw, &s)
	f := &scriptFn{r: r, id: id, seq: s.Seq}
	r.fns[id] = f
	r.ids = append(r.ids, identified{f, id})
	return f
}

func (f *scriptFn) call(this any, args []any) any {
	r := f.r
	n := f.calls
	f.calls++
	descs := make([]any, len(args))
	for i, a := range args {
		descs[i] = r.desc(a)
	}
	r.trace = append(r.trace, []any{"call", f.id, r.desc(this), descs})
	var action struct {
		CallArg *int              `json:"callArg"`
		Args    []json.RawMessage `json:"args"`
		Throw   json.RawMessage   `json:"throw"`
		Ret     json.RawMessage   `json:"ret"`
	}
	json.Unmarshal(f.seq[min(n, len(f.seq)-1)], &action)
	if action.CallArg != nil {
		target := jsvalue.Undefined{}
		var fn any = target
		if *action.CallArg < len(args) {
			fn = args[*action.CallArg]
		}
		callArgs := make([]any, len(action.Args))
		for i, a := range action.Args {
			callArgs[i] = r.build(a)
		}
		js.Call(fn, "arg", callArgs...)
	}
	if action.Throw != nil {
		jspromise.Throw(r.build(action.Throw))
	}
	if action.Ret != nil {
		return r.build(action.Ret)
	}
	return jsvalue.Undefined{}
}

// thenable is an object whose then is a scripted function.
type thenable struct{ then *scriptFn }

// Then calls the scripted function with this thenable as this and the resolving functions.
func (t *thenable) Then(onFulfilled, onRejected func(value any)) {
	t.then.call(t, []any{onFulfilled, onRejected})
}

// Get reads then.
func (t *thenable) Get(name string) any {
	if name == "then" {
		return t.then
	}
	return js.Get(jsvalue.NewObject(), name)
}

// Has is the `in` check.
func (t *thenable) Has(name string) bool { return name == "then" || js.ObjectPrototypeNames[name] }

// Keys lists then.
func (t *thenable) Keys() []string { return []string{"then"} }

// logged is an object that traces its reads and `in` checks.
type logged struct {
	r     *run
	id    string
	props *jsvalue.Object
}

var ignoredReads = map[string]bool{"toString": true, "valueOf": true, "then": true, "toJSON": true, "constructor": true}

// Get reads a property, and traces the read.
func (h *logged) Get(name string) any {
	if !ignoredReads[name] {
		h.r.trace = append(h.r.trace, []any{"get", h.id, name})
	}
	return js.Get(h.props, name)
}

// Has is the `in` check, traced.
func (h *logged) Has(name string) bool {
	h.r.trace = append(h.r.trace, []any{"has", h.id, name})
	return h.props.Has(name) || js.ObjectPrototypeNames[name]
}

// Keys lists the own keys (not traced: a Proxy's ownKeys is not trapped).
func (h *logged) Keys() []string { return h.props.Keys() }

// Set assigns a property (not traced: a Proxy's set is not trapped).
func (h *logged) Set(name string, v any) { h.props.Put(name, v) }

// ---- descriptions -------------------------------------------------------------------

func num(f float64) any {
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

// Str describes a string as the oracle does: itself when it is well-formed UTF-16, otherwise its units.
func Str(s string) any {
	u := nodebuf.Units(s)
	for i := 0; i < len(u); i++ {
		if u[i] >= 0xD800 && u[i] <= 0xDBFF && i+1 < len(u) && u[i+1] >= 0xDC00 && u[i+1] <= 0xDFFF {
			i++
			continue
		}
		if u[i] >= 0xD800 && u[i] <= 0xDFFF {
			n := make([]any, len(u))
			for k, x := range u {
				n[k] = float64(x)
			}
			return map[string]any{"$": "units", "v": n}
		}
	}
	return nodebuf.FromUnits(u)
}

// desc describes a value: a named one as a reference.
func (r *run) desc(v any) any { return r.describe(v, false) }

// descShown describes the value of a show step: by what it holds, though it is named.
func (r *run) descShown(v any) any { return r.describe(v, true) }

func (r *run) describe(v any, shown bool) any {
	seen := []any{}
	top := shown
	var d func(v any) any
	d = func(v any) any {
		isShown := top
		top = false
		switch x := v.(type) {
		case jsvalue.Undefined:
			return map[string]any{"$": "undef"}
		case nil:
			return nil
		case bool:
			return x
		case string:
			return Str(x)
		case *big.Int:
			if x == nil {
				return nil
			}
			return map[string]any{"$": "big", "v": x.String()}
		}
		if jsvalue.IsNumber(v) {
			return num(jsvalue.Float(v))
		}
		if jsvalue.IsNull(v) {
			return nil
		}
		if id, ok := r.idOf(v); ok && !isShown {
			return map[string]any{"$": "ref", "id": id}
		}
		if s, ok := v.(jsvalue.Symbol); ok {
			return map[string]any{"$": "sym", "d": s.Description()}
		}
		if p, ok := v.(*jspromise.Promise); ok {
			for i, q := range r.promises {
				if q == p {
					return map[string]any{"$": "promise", "n": float64(i)}
				}
			}
			r.promises = append(r.promises, p)
			return map[string]any{"$": "promise", "n": float64(len(r.promises) - 1)}
		}
		if b, ok := v.(*js.Builtin); ok {
			return map[string]any{"$": "builtin", "of": "Object.prototype", "name": b.Name}
		}
		if r.api.Builtin != nil {
			if out, ok := r.api.Builtin(v); ok {
				return out
			}
		}
		if jsvalue.TypeOf(v) == "function" {
			return map[string]any{"$": "fn"}
		}
		for i, s := range seen {
			if jsvalue.Identical(s, v) {
				return map[string]any{"$": "seen", "n": float64(i)}
			}
		}
		seen = append(seen, v)
		if r.api.Describe != nil {
			if out, ok := r.api.Describe(v, d); ok {
				return out
			}
		}
		switch x := v.(type) {
		case *jsvalue.TypeError:
			return errDesc("TypeError", x.Message, "")
		case *jsvalue.RangeError:
			return errDesc("RangeError", x.Message, "")
		case *jsvalue.URIError:
			return errDesc("URIError", x.Message, "")
		case *jsvalue.Error:
			return errDesc("Error", x.Message, "")
		case *nodebuf.Error:
			return errDesc(x.Name, x.Message, x.Code)
		case *nodeurl.Error:
			out := errDesc(x.Name, x.Message, x.Code).(map[string]any)
			out["input"] = Str(x.Input)
			return out
		case *nodeurl.URL:
			return map[string]any{"$": "url", "href": Str(x.Href())}
		case *jsvalue.TypedArray:
			out := map[string]any{"$": "ta", "kind": x.Kind().String(), "v": byteList(x.Buffer().Bytes()[x.ByteOffset() : x.ByteOffset()+x.ByteLength()])}
			if id, ok := r.idOf(x.Buffer()); ok {
				out["buf"], out["off"] = id, float64(x.ByteOffset())
			}
			return out
		case []byte:
			return map[string]any{"$": "ta", "kind": "Uint8Array", "v": byteList(x)}
		case *jsvalue.DataView:
			out := map[string]any{"$": "dv", "kind": "DataView", "v": byteList(x.Buffer().Bytes()[x.ByteOffset() : x.ByteOffset()+x.ByteLength()])}
			if id, ok := r.idOf(x.Buffer()); ok {
				out["buf"], out["off"] = id, float64(x.ByteOffset())
			}
			return out
		case *jsvalue.ArrayBuffer:
			return map[string]any{"$": "ab", "v": byteList(x.Bytes())}
		case *jsvalue.Map:
			entries := []any{}
			keys, values := x.Keys(), x.Values()
			for i := range keys {
				entries = append(entries, []any{d(keys[i]), d(values[i])})
			}
			return map[string]any{"$": "map", "entries": entries}
		case *jsvalue.Set:
			items := []any{}
			for _, it := range x.Values() {
				items = append(items, d(it))
			}
			return map[string]any{"$": "set", "items": items}
		case *jsvalue.Object:
			return ObjDesc(x, nil, d)
		case *jsvalue.RegExp:
			return map[string]any{"$": "regexp", "source": x.Source, "flags": x.Flags}
		case error:
			return errDesc("Error", x.Error(), "")
		}
		if jsvalue.IsArray(v) {
			items := []any{}
			for _, it := range jsvalue.Items(v) {
				items = append(items, d(it))
			}
			return map[string]any{"$": "arr", "items": items}
		}
		if k, ok := v.(js.Keyser); ok {
			props := []any{}
			for _, key := range k.Keys() {
				props = append(props, []any{Str(key), d(js.Get(v, key))})
			}
			return map[string]any{"$": "obj", "props": props}
		}
		return map[string]any{"$": "unknown", "type": reflect.TypeOf(v).String()}
	}
	return d(v)
}

// ObjDesc describes an ordinary object: its own properties, its symbol keys, and its prototype unless it is
// Object.prototype (proto nil).
func ObjDesc(o *jsvalue.Object, proto any, d func(any) any) any {
	props := []any{}
	for _, k := range o.Keys() {
		props = append(props, []any{Str(k), d(o.Get(k))})
	}
	out := map[string]any{"$": "obj", "props": props}
	if syms := o.SymbolKeys(); len(syms) > 0 {
		list := []any{}
		for _, s := range syms {
			list = append(list, []any{d(s), d(o.GetSymbol(s))})
		}
		out["syms"] = list
	}
	if proto != nil {
		out["proto"] = d(proto)
	}
	return out
}

func errDesc(name, message, code string) any {
	out := map[string]any{"$": "error", "name": name, "message": Str(message)}
	if code != "" {
		out["code"] = code
	}
	return out
}

func byteList(b []byte) []any {
	out := make([]any, len(b))
	for i, x := range b {
		out[i] = float64(x)
	}
	return out
}

// Same reports whether two traces are the same JSON (numbers compared as float64).
func Same(a, b json.RawMessage) bool {
	var x, y any
	if json.Unmarshal(a, &x) != nil || json.Unmarshal(b, &y) != nil {
		return false
	}
	return reflect.DeepEqual(x, y)
}
