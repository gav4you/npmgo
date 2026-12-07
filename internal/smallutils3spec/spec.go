// Package smallutils3spec reads the parity cases of the small-utils-3 batch (parity/small-utils-3/cases.json, which
// tools/gen_small_utils_3_cases.cjs writes) and the recording of parity/oracle_small_utils_3.cjs
// (parity/small-utils-3/expected.json), and builds and describes values as that script does.
//
// # Values
//
// The value language is internal/smallutilsspec's (see its package comment), extended through its Ext hook with the
// kinds of internal/smallutils2spec (fnx, symx, objx, hostx; see its package comment) and these:
//
//   - a hostx also logs each deletion (["delete", id, key]);
//   - {"$": "fnx", ..., "op": name}: the ops of a scripted function are "arg0" (its first argument), "args" (its
//     arguments as an array), "add" (a + b), "upper" (String(a).toUpperCase()) and "tag" (a replacer: "n" + v for a
//     number v, v otherwise);
//   - {"$": "ctor", "name"}: a global constructor (String, Number, Boolean, Object, Array, Date, RegExp, Function, Map,
//     Set, Error, Uint8Array, ArrayBuffer, Promise), described as written;
//   - {"$": "stream", "kind"}: a Node stream of a kind (new stream.Readable() for "readable", ...), here a Stream with
//     the properties is-stream reads, as the recording lists them for each kind;
//   - {"$": "ab", "id"?, "items": [byte...]}: an ArrayBuffer of those bytes (*jsvalue.ArrayBuffer);
//   - {"$": "view", "id"?, "kind", "buffer": spec, "offset"?, "length"?}: new kind(buffer, offset, length): a typed
//     array (*jsvalue.TypedArray, or a []byte for a Uint8Array over a whole buffer) or a DataView (*jsvalue.DataView);
//   - {"$": "promise", "id"?, "fulfill": spec} and {"$": "promise", "id"?, "reject": spec}: Promise.resolve(value) and
//     Promise.reject(reason), on the program's queue (Module.Queue);
//   - {"$": "fnx", ..., "callLast": [spec...], "later"?: true}: a scripted function that also calls its last argument
//     with those values (this undefined), at once or, with later, in a microtask of the program's queue.
//
// A value is described as smallutils2spec describes it, and: an Error that is not a plain Error has "n", its name; a
// typed array that is no Uint8Array over its whole buffer is {"$": "view", "kind", "offset", "items", "buffer": the
// buffer's length}, a DataView {"$": "view", "kind": "DataView", "offset", "length", "buffer"}, an ArrayBuffer {"$":
// "ab", "items"}; a promise {"$": "promise"}; an object whose prototype is not Object.prototype has "cls" (its
// constructor's name, or null for an object with no prototype), which the packages' describers give.
//
// Written for the small-utils-3 batch (MIT, Copyright (c) 2026 npmgo contributors).
package smallutils3spec

import (
	"encoding/json"
	"math/big"
	"os"
	"path/filepath"
	"reflect"
	"runtime"
	"testing"

	"github.com/gav4you/npmgo/internal/jsfunc"
	"github.com/gav4you/npmgo/internal/jsglobal"
	"github.com/gav4you/npmgo/internal/jsloop"
	"github.com/gav4you/npmgo/internal/jsop"
	"github.com/gav4you/npmgo/internal/jspromise"
	"github.com/gav4you/npmgo/internal/jsvalue"
	su "github.com/gav4you/npmgo/internal/smallutilsspec"
)

// Re-exported helpers of internal/smallutilsspec.
var (
	Decode         = su.Decode
	Fail           = su.Fail
	IsHarnessError = su.IsHarnessError
	Same           = su.Same
	JSON           = su.JSON
	Number         = su.Number
	Record         = su.Record
	Hash           = su.Hash
)

// Call is a case of one function: {"name", "fn", "vals"?, "args", "overflow"?}, as smallutilsspec's.
type Call = su.Call

// Program is a program of ops over named values: {"name", "pkg", "vals"?, "ops", "fnNames"?}. Each op is a JSON array:
//   - ["call", fn, [args], id?]: a function of the module, its result named id;
//   - ["new", ctor, [args], id?]: a constructor of the module;
//   - ["apply", id, this, [args], id?]: a named function called with this;
//   - ["method", id, name, [args], id?]: a named value's method;
//   - ["get", id, key, id?], ["set", id, key, spec], ["keys", id] (Object.keys);
//   - ["iter", id]: the values of a named value's iterator ([...v]);
//   - ["json", id]: JSON.stringify of a named value;
//   - ["settle", id]: a named promise's settlement is logged (["fulfilled", id, value] or ["rejected", id, reason]);
//   - ["describe", id]: a named value described with its contents;
//   - ["drain"]: every queued microtask runs (and a rejection that nothing handles is logged ["unhandled", reason]).
//
// Each op's record is {"ret"} or {"throw"}; the program's record is {"ops", "log", "after"}, after its microtasks have
// run. With fnNames, a function's description has its name ("name") when it has one.
type Program struct {
	Name    string
	Pkg     string
	Vals    []json.RawMessage
	Ops     [][]json.RawMessage
	FnNames bool
}

// Row is a child process of the oracle with a state of its own (see the oracle's header): its kind and settings, and
// the prefixes of the functions (and the packages of the programs) it runs.
type Row struct {
	Name       string
	Kind       string
	Sep        string
	Conditions []string
	Env        map[string]string
	Document   bool
	Window     json.RawMessage
	Fns        []string
	Pkgs       []string
}

// RowRecord is the record of a row.
type RowRecord struct {
	Exports  map[string]json.RawMessage
	Calls    []json.RawMessage
	Programs []json.RawMessage
	Facts    map[string]json.RawMessage
}

// Cases is parity/small-utils-3/cases.json.
type Cases struct {
	Calls    []Call
	Programs []Program
	Rows     []Row
	Hangs    []Call
}

// Expected is parity/small-utils-3/expected.json.
type Expected struct {
	Packages     map[string]string
	RecordedWith struct{ Node string }
	Exports      map[string]json.RawMessage
	Identities   map[string]json.RawMessage
	Calls        [][]json.RawMessage
	Programs     [][]json.RawMessage
	Rows         [][]json.RawMessage
	Hangs        [][]json.RawMessage
}

func dir() string {
	_, file, _, _ := runtime.Caller(0)
	return filepath.Join(filepath.Dir(file), "..", "..", "parity", "small-utils-3")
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
	if len(c.Calls) != len(e.Calls) || len(c.Programs) != len(e.Programs) || len(c.Rows) != len(e.Rows) ||
		len(c.Hangs) != len(e.Hangs) {
		t.Fatal("the recording is not of these cases: re-record it (see parity/oracle_small_utils_3.cjs)")
	}
	for i := range c.Calls {
		var name string
		Decode(e.Calls[i][0], &name)
		if name != c.Calls[i].Name {
			t.Fatalf("call %d is %q, recorded %q: re-record it", i, c.Calls[i].Name, name)
		}
	}
	for i := range c.Rows {
		var name string
		Decode(e.Rows[i][0], &name)
		if name != c.Rows[i].Name {
			t.Fatalf("row %d is %q, recorded %q: re-record it", i, c.Rows[i].Name, name)
		}
	}
	return &c, &e
}

// Identity is the recorded identity key, decoded into v.
func Identity(t testing.TB, e *Expected, key string, v any) {
	t.Helper()
	raw, ok := e.Identities[key]
	if !ok {
		t.Fatalf("no identity %q in the recording", key)
	}
	Decode(raw, v)
}

// RowOf is the record of the row named name.
func RowOf(t testing.TB, c *Cases, e *Expected, name string) (*Row, *RowRecord) {
	t.Helper()
	for i := range c.Rows {
		if c.Rows[i].Name == name {
			var s string
			Decode(e.Rows[i][1], &s)
			var r RowRecord
			Decode(json.RawMessage(s), &r)
			return &c.Rows[i], &r
		}
	}
	t.Fatalf("no row %q", name)
	return nil, nil
}

// State is the state of a case: smallutilsspec's, with this batch's kinds of value.
type State struct {
	*su.State
	ext     *ext
	module  *Module // the module of the program that is running, for scripted functions with ops
	fnNames bool
}

// Describer describes a value of a package's own type as the oracle describes the JavaScript value it stands for (its
// contents through st.DescribeIn), or reports false. A named value of such a type is described by reference before a
// describer is asked.
type Describer func(st *State, v any, inside map[any]bool, top bool) (any, bool)

// describers are the packages' describers, which their tests register with AddDescriber.
var describers []Describer

// AddDescriber registers a package's describer (in its test's init).
func AddDescriber(d Describer) { describers = append(describers, d) }

type ext struct {
	st    *State
	names map[any]string // the names of the values this extension builds (functions, symbols, hosts, buffers)
	hosts map[*Host]bool
}

// NewState returns the state of a new case.
func NewState() *State {
	e := &ext{names: map[any]string{}, hosts: map[*Host]bool{}}
	st := &State{State: su.NewStateExt(e), ext: e}
	e.st = st
	return st
}

// Describe describes a result: a named value by reference.
func (st *State) Describe(v any) any { return st.DescribeIn(v, map[any]bool{}, false) }

// NameValue names a value that a program's op gives.
func (st *State) NameValue(id string, v any) {
	st.Name(id, v)
	if v != nil && reflect.TypeOf(v).Comparable() {
		st.ext.names[v] = id
	}
}

// After describes the named values (not the hosts) in the order they were named, each with its contents.
func (st *State) After() []any {
	out := []any{}
	for _, id := range st.Order() {
		v := st.Named(id)
		if _, ok := v.(*su.Host); ok {
			continue
		}
		if h, ok := v.(*Host); ok && st.ext.hosts[h] {
			continue
		}
		out = append(out, []any{id, st.DescribeIn(v, map[any]bool{}, true)})
	}
	return out
}

func (e *ext) name(id *string, v any) {
	if id != nil {
		e.st.Name(*id, v)
		if reflect.TypeOf(v).Comparable() {
			e.names[v] = *id
		}
	}
}

// Build builds this batch's kinds of value.
func (e *ext) Build(st *su.State, kind string, raw json.RawMessage) (any, bool) {
	var spec struct {
		ID     *string             `json:"id"`
		Name   string              `json:"name"`
		Props  [][]json.RawMessage `json:"props"`
		Rets   []json.RawMessage   `json:"rets"`
		Throw  *string             `json:"throw"`
		Op     string              `json:"op"`
		Do     [][]json.RawMessage `json:"do"`
		D      string              `json:"d"`
		For    bool                `json:"for"`
		Kind   string              `json:"kind"`
		Items  []float64           `json:"items"`
		Buffer json.RawMessage     `json:"buffer"`
		Offset *int                `json:"offset"`
		Length *int                `json:"length"`
		// CallLast and Later: a scripted function that calls its last argument with these (in a microtask, later)
		CallLast []json.RawMessage `json:"callLast"`
		Later    bool              `json:"later"`
		Fulfill  json.RawMessage   `json:"fulfill"`
		Reject   json.RawMessage   `json:"reject"`
	}
	switch kind {
	case "fnx", "symx", "objx", "hostx", "ctor", "stream", "ab", "view", "promise":
	default:
		return nil, false
	}
	Decode(raw, &spec)
	switch kind {
	case "symx":
		var s jsvalue.Symbol
		if spec.For {
			s = jsvalue.SymbolFor(spec.D)
		} else {
			s = jsvalue.NewSymbol(spec.D)
		}
		e.name(spec.ID, s)
		return s, true
	case "fnx":
		var f *jsfunc.Func
		calls := 0
		var rets, cbArgs []any
		f = jsfunc.New(spec.Name, 0, func(this any, args ...any) any {
			described := make([]any, len(args))
			for i, a := range args {
				described[i] = e.st.Describe(a)
			}
			var id any
			if spec.ID != nil {
				id = *spec.ID
			}
			e.st.Log("call", id, e.st.Describe(this), described)
			calls++
			for _, op := range spec.Do {
				if e.st.module == nil {
					Fail("a scripted function with ops outside a program")
				}
				if out := runOp(e.st, op, *e.st.module, nil); out["throw"] != nil {
					Fail("an op of a scripted function threw: " + JSON(out))
				}
			}
			if spec.CallLast != nil {
				var cb any = jsvalue.Undefined{}
				if len(args) > 0 {
					cb = args[len(args)-1]
				}
				if spec.Later {
					if e.st.module == nil || e.st.module.Queue == nil {
						Fail("a scripted function that calls later outside a program with a queue")
					}
					e.st.module.Queue.QueueMicrotask(func() { jsop.Call(cb, jsvalue.Undefined{}, "cb", cbArgs...) })
				} else {
					jsop.Call(cb, jsvalue.Undefined{}, "cb", cbArgs...)
				}
			}
			if spec.Throw != nil {
				panic(&jsvalue.Error{Message: *spec.Throw})
			}
			if spec.Op != "" {
				return scriptOp(spec.Op, args)
			}
			if len(rets) == 0 {
				return jsvalue.Undefined{}
			}
			return rets[min(calls-1, len(rets)-1)]
		})
		e.name(spec.ID, f)
		for _, p := range spec.Props {
			var k string
			Decode(p[0], &k)
			f.Set(k, st.Build(p[1]))
		}
		for _, r := range spec.Rets {
			rets = append(rets, st.Build(r))
		}
		for _, a := range spec.CallLast {
			cbArgs = append(cbArgs, st.Build(a))
		}
		return f, true
	case "promise":
		if e.st.module == nil || e.st.module.Queue == nil {
			Fail("a promise outside a program with a queue")
		}
		var p *jspromise.Promise
		if spec.Reject != nil {
			p = jspromise.Reject(e.st.module.Queue, st.Build(spec.Reject))
		} else {
			p = jspromise.Resolve(e.st.module.Queue, st.Build(spec.Fulfill))
		}
		e.name(spec.ID, p)
		return p, true
	case "objx":
		o := jsvalue.NewObject()
		if spec.ID != nil {
			st.Name(*spec.ID, o)
		}
		for _, p := range spec.Props {
			var k any
			Decode(p[0], &k)
			if s, ok := k.(string); ok {
				o.Put(s, st.Build(p[1]))
				continue
			}
			sym, ok := st.Build(p[0]).(jsvalue.Symbol)
			if !ok {
				Fail("an objx key that is no string or symbol: " + string(p[0]))
			}
			o.SetSymbol(sym, st.Build(p[1]))
		}
		return o, true
	case "hostx":
		if spec.ID == nil {
			Fail("a hostx without id")
		}
		h := &Host{id: *spec.ID, values: map[string][]any{}, reads: map[string]int{}, st: e.st}
		for _, p := range spec.Props {
			var k string
			Decode(p[0], &k)
			h.keys = append(h.keys, k)
			values := []any{}
			for _, s := range p[1:] {
				values = append(values, st.Build(s))
			}
			h.values[k] = values
		}
		e.hosts[h] = true
		e.name(spec.ID, h)
		return h, true
	case "ctor":
		c, ok := Ctors[spec.Name]
		if !ok {
			Fail("no constructor " + spec.Name)
		}
		return c, true
	case "stream":
		props, ok := streamKinds[spec.Kind]
		if !ok {
			Fail("no stream " + spec.Kind)
		}
		return &Stream{Kind: spec.Kind, props: props}, true
	case "ab":
		data := make([]byte, len(spec.Items))
		for i, b := range spec.Items {
			data[i] = byte(b)
		}
		b := jsvalue.NewArrayBuffer(data)
		e.name(spec.ID, b)
		return b, true
	case "view":
		buffer, ok := st.Build(spec.Buffer).(*jsvalue.ArrayBuffer)
		if !ok {
			Fail("a view of no ArrayBuffer")
		}
		offset := 0
		if spec.Offset != nil {
			offset = *spec.Offset
		}
		var length []int
		if spec.Length != nil {
			length = []int{*spec.Length}
		}
		var v any
		if spec.Kind == "DataView" {
			v = jsvalue.NewDataView(buffer, offset, length...)
		} else {
			k, ok := typedKinds[spec.Kind]
			if !ok {
				Fail("no typed array " + spec.Kind)
			}
			v = jsvalue.NewTypedArray(k, buffer, offset, length...)
		}
		e.name(spec.ID, v)
		return v, true
	}
	return nil, false
}

var typedKinds = func() map[string]jsvalue.TypedArrayKind {
	m := map[string]jsvalue.TypedArrayKind{}
	for k := jsvalue.Int8Array; k <= jsvalue.BigUint64Array; k++ {
		m[k.String()] = k
	}
	return m
}()

// Ctors are the global constructors of the value language ({"$": "ctor"}), internal/jsglobal's, which the ports that
// compare values with them share.
var Ctors = map[string]*jsfunc.Func{}

func init() {
	for _, n := range []string{"String", "Number", "Boolean", "Object", "Array", "Date", "RegExp", "Function", "Map",
		"Set", "Error", "Uint8Array", "ArrayBuffer", "Promise"} {
		Ctors[n] = jsglobal.Get(n)
	}
}

// scriptOp is what a scripted function's op computes from its arguments.
func scriptOp(name string, args []any) any {
	arg := func(i int) any {
		if i < len(args) {
			return args[i]
		}
		return jsvalue.Undefined{}
	}
	switch name {
	case "arg0":
		return arg(0)
	case "args":
		return jsvalue.NewArray(args...)
	case "add":
		return jsop.Add(arg(0), arg(1))
	case "upper":
		return jsvalue.ToUpperCase(jsvalue.String(arg(0)))
	case "tag":
		if jsvalue.IsNumber(arg(1)) {
			return "n" + jsvalue.ToString(arg(1))
		}
		return arg(1)
	}
	Fail("unknown op " + name)
	return nil
}

// Describe describes this batch's kinds of value, and objects with symbol keys.
func (e *ext) Describe(st *su.State, v any, inside map[any]bool, top bool) (any, bool) {
	if h, ok := v.(*Host); ok {
		return map[string]any{"$": "host", "id": h.id}, true
	}
	if v == jsfunc.GlobalThis {
		return map[string]any{"$": "global"}, true
	}
	if _, isSymbol := v.(jsvalue.Symbol); !isSymbol && v != nil && reflect.TypeOf(v).Comparable() {
		if id, ok := e.names[v]; ok && !top {
			return map[string]any{"$": "ref", "id": id}, true
		}
	}
	if f, ok := v.(*jsfunc.Func); ok {
		for n, c := range Ctors {
			if c == f {
				return map[string]any{"$": "ctor", "name": n}, true
			}
		}
	}
	for _, d := range describers {
		if out, ok := d(e.st, v, inside, top); ok {
			return out, true
		}
	}
	switch x := v.(type) {
	case *Stream:
		return map[string]any{"$": "stream", "kind": x.Kind}, true
	case *jspromise.Promise:
		return map[string]any{"$": "promise"}, true
	case *jsvalue.TypeError:
		return map[string]any{"$": "err", "n": "TypeError", "m": x.Message}, true
	case *jsvalue.RangeError:
		return map[string]any{"$": "err", "n": "RangeError", "m": x.Message}, true
	case *jsvalue.ArrayBuffer:
		return map[string]any{"$": "ab", "items": bytesOf(x.Bytes())}, true
	case *jsvalue.DataView:
		return map[string]any{"$": "view", "kind": "DataView", "offset": x.ByteOffset(), "length": x.ByteLength(),
			"buffer": x.Buffer().ByteLength()}, true
	case *jsvalue.TypedArray:
		if x.Kind() == jsvalue.Uint8Array && x.ByteOffset() == 0 && x.ByteLength() == x.Buffer().ByteLength() {
			return map[string]any{"$": "u8", "items": bytesOf(x.Buffer().Bytes())}, true
		}
		items := []any{}
		for i := 0; i < x.Length(); i++ {
			if b, ok := x.At(i).(*big.Int); ok {
				items = append(items, map[string]any{"$": "big", "v": b.String()})
			} else {
				items = append(items, Number(jsvalue.Float(x.At(i))))
			}
		}
		return map[string]any{"$": "view", "kind": x.Kind().String(), "offset": x.ByteOffset(), "items": items,
			"buffer": x.Buffer().ByteLength()}, true
	case *jsfunc.Func:
		out := map[string]any{"$": "fn"}
		if e.st.fnNames && x.Name != "" {
			out["name"] = x.Name
		}
		if keys := x.Keys(); len(keys) > 0 {
			if inside[x] {
				return map[string]any{"$": "cycle"}, true
			}
			inside[x] = true
			props := []any{}
			for _, k := range keys {
				props = append(props, []any{k, st.DescribeIn(x.Get(k), inside, false)})
			}
			delete(inside, x)
			out["props"] = props
		}
		return out, true
	case *jsvalue.Object:
		if x == nil || len(x.SymbolKeys()) == 0 {
			return nil, false
		}
		if id := st.NameOf(x); id != "" && !top {
			return map[string]any{"$": "ref", "id": id}, true
		}
		if inside[x] {
			return map[string]any{"$": "cycle"}, true
		}
		inside[x] = true
		props := []any{}
		for _, k := range x.Keys() {
			props = append(props, []any{k, st.DescribeIn(x.Get(k), inside, false)})
		}
		syms := []any{}
		for _, s := range x.SymbolKeys() {
			syms = append(syms, []any{st.DescribeIn(s, inside, false), st.DescribeIn(x.GetSymbol(s), inside, false)})
		}
		delete(inside, x)
		return map[string]any{"$": "obj", "props": props, "syms": syms}, true
	}
	return nil, false
}

func bytesOf(b []byte) []any {
	out := make([]any, len(b))
	for i, x := range b {
		out[i] = float64(x)
	}
	return out
}

// Host is a host object that has the properties it is given and no others, and logs each `in` check, each own-property
// check, each read, each listing of its keys, each assignment and each deletion, as the oracle's Proxies do.
type Host struct {
	id     string
	keys   []string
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

// HasOwnProperty is [[GetOwnProperty]]: whether key is an own (enumerable) property.
func (h *Host) HasOwnProperty(key string) bool {
	h.st.Log("own", h.id, key)
	_, ok := h.values[key]
	return ok
}

// OwnPropertyKeys is [[OwnPropertyKeys]] (a Proxy's ownKeys): the keys it was given and those assigned, in order.
func (h *Host) OwnPropertyKeys() []string {
	h.st.Log("keys", h.id)
	return append([]string(nil), h.keys...)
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

// Set is an assignment: a read after it gives the value assigned.
func (h *Host) Set(key string, value any) {
	h.st.Log("set", h.id, key, h.st.Describe(value))
	if _, ok := h.values[key]; !ok {
		h.keys = append(h.keys, key)
	}
	h.values[key] = []any{value}
	h.reads[key] = 0
}

// Delete is the delete operator.
func (h *Host) Delete(key string) bool {
	h.st.Log("delete", h.id, key)
	if _, ok := h.values[key]; ok {
		for i, k := range h.keys {
			if k == key {
				h.keys = append(h.keys[:i], h.keys[i+1:]...)
				break
			}
		}
	}
	delete(h.values, key)
	return true
}

// Stream stands for a Node stream of a kind: an object with the properties of that kind that is-stream reads (pipe,
// writable, _write, _writableState, readable, _read, _readableState, _transform), each a function, an object, a
// boolean or absent as the recording gives them for that kind (TestStreams checks them).
type Stream struct {
	Kind  string
	props map[string]any
}

// Get reads a property.
func (s *Stream) Get(key string) any {
	if v, ok := s.props[key]; ok {
		return v
	}
	return jsvalue.Undefined{}
}

// Has is the `in` operator.
func (s *Stream) Has(key string) bool { _, ok := s.props[key]; return ok }

// streamKinds are the properties of each kind of stream: "f" a function, "o" an object, true and false themselves.
var streamKinds = map[string]map[string]any{}

func init() {
	method := jsfunc.New("method", 0, func(any, ...any) any { return jsvalue.Undefined{} })
	state := func() any { return jsvalue.NewObject() }
	kinds := map[string][]string{
		"stream":              {"pipe"},
		"readable":            {"pipe", "readable", "_read", "_readableState"},
		"writable":            {"pipe", "writable", "_write", "_writableState"},
		"duplex":              {"pipe", "writable", "_write", "_writableState", "readable", "_read", "_readableState"},
		"transform":           {"pipe", "writable", "_write", "_writableState", "readable", "_read", "_readableState", "_transform"},
		"passthrough":         {"pipe", "writable", "_write", "_writableState", "readable", "_read", "_readableState", "_transform"},
		"writable ended":      {"pipe", "!writable", "_write", "_writableState"},
		"readable destroyed":  {"pipe", "!readable", "_read", "_readableState"},
		"duplex not writable": {"pipe", "!writable", "_write", "_writableState", "readable", "_read", "_readableState"},
		"duplex not readable": {"pipe", "writable", "_write", "_writableState", "!readable", "_read", "_readableState"},
	}
	for kind, keys := range kinds {
		props := map[string]any{}
		for _, k := range keys {
			switch k {
			case "readable", "writable":
				props[k] = true
			case "!readable", "!writable":
				props[k[1:]] = false
			case "_readableState", "_writableState":
				props[k] = state()
			default:
				props[k] = method
			}
		}
		streamKinds[kind] = props
	}
}

// ErrorOf describes what a call panicked with, as the oracle describes an error: [name, message] (see
// smallutilsspec.ErrorOf).
func ErrorOf(r any, own func(any) []any) []any { return su.ErrorOf(r, own) }

// Arg is args[i], or undefined past the end.
func Arg(args []any, i int) any { return su.Arg(args, i) }

// RunCalls runs the calls of cases whose fn is one of fns, through run (which gets the case's built arguments and
// returns the result), and compares each record with the recording. own describes the package's own errors (see
// ErrorOf).
func RunCalls(t *testing.T, fns map[string]func(args []any) any, own func(any) []any) int {
	t.Helper()
	c, e := Load(t)
	n := 0
	for i := range c.Calls {
		kase := &c.Calls[i]
		run, ok := fns[kase.Fn]
		if !ok {
			continue
		}
		n++
		got := RunCall(kase, run, own)
		if want := Record(e.Calls[i][1]); !Same(got, want) {
			t.Errorf("%s (%s):\n got %s\nwant %s", kase.Name, kase.Fn, JSON(got), want)
		}
	}
	return n
}

// RunRowCalls runs the calls of a row whose fn is one of fns, and compares each record with the row's recording.
func RunRowCalls(t *testing.T, row string, fns map[string]func(args []any) any, own func(any) []any) int {
	t.Helper()
	c, e := Load(t)
	_, rec := RowOf(t, c, e, row)
	n := 0
	for i := range c.Calls {
		kase := &c.Calls[i]
		run, ok := fns[kase.Fn]
		if !ok {
			continue
		}
		if i >= len(rec.Calls) || string(rec.Calls[i]) == "null" {
			t.Fatalf("row %s has no record of %s", row, kase.Name)
		}
		n++
		got := RunCall(kase, run, own)
		if want := Record(rec.Calls[i]); !Same(got, want) {
			t.Errorf("%s: %s (%s):\n got %s\nwant %s", row, kase.Name, kase.Fn, JSON(got), want)
		}
	}
	return n
}

// HangCalls gives, for each case of a function of fns that the recording says never returned, a function that builds
// its arguments and makes the call, for micromarkspec.NeverReturns (which makes each call in a child process); a case
// whose record is not "never returned" fails the test.
func HangCalls(t testing.TB, fns map[string]func(args []any) any) map[string]func() {
	t.Helper()
	c, e := Load(t)
	out := map[string]func(){}
	for i := range c.Hangs {
		kase := &c.Hangs[i]
		run, ok := fns[kase.Fn]
		if !ok {
			continue
		}
		var rec string
		Decode(e.Hangs[i][1], &rec)
		if rec != "never returned" {
			t.Fatalf("%s: recorded %s", kase.Name, rec)
		}
		out[kase.Name] = func() {
			st := NewState()
			args := []any{}
			for _, a := range kase.Args {
				args = append(args, st.Build(a))
			}
			run(args)
		}
	}
	if len(out) == 0 {
		t.Fatal("no cases that never return")
	}
	return out
}

// RunCall runs one call case and gives its record.
func RunCall(kase *Call, run func(args []any) any, own func(any) []any) map[string]any {
	st := NewState()
	out := map[string]any{}
	func() {
		defer func() {
			if r := recover(); r != nil {
				out["throw"] = ErrorOf(r, own)
			}
		}()
		for _, v := range kase.Vals {
			st.Build(v)
		}
		args := []any{}
		for _, a := range kase.Args {
			args = append(args, st.Build(a))
		}
		out["ret"] = st.Describe(run(args))
	}()
	if kase.Overflow {
		delete(out, "ret")
		return out
	}
	out["log"] = st.Entries()
	out["after"] = st.After()
	return out
}

// Module is what a program's ops reach: Call (["call", fn, args]) and New (["new", ctor, args]) give the module's
// functions and constructors; Apply, Method, Get, Set, Keys, Iter, JSON and Settle act on named values; Drain runs the
// queued microtasks and gives the rejections that nothing handled. Each reports false for what it does not know, which
// fails the test.
type Module struct {
	Call   func(fn string, args []any) (any, bool)
	New    func(ctor string, args []any) (any, bool)
	Apply  func(f any, this any, args []any) any
	Method func(v any, name string, args []any) (any, bool)
	Get    func(v any, key string) any
	Set    func(v any, key string, value any)
	Keys   func(v any) []string
	Iter   func(v any) []any
	JSON   func(v any) any
	Settle func(p any, fulfilled, rejected func(any))
	Drain  func() []any
	Queue  jsloop.Microtasks // the queue of the promises the cases build and the calls that scripted functions make later
}

// RunPrograms runs the programs of pkg through m and compares each record with the recording.
func RunPrograms(t *testing.T, pkg string, m Module, own func(any) []any) int {
	t.Helper()
	c, e := Load(t)
	n := 0
	for i, p := range c.Programs {
		if p.Pkg != pkg {
			continue
		}
		n++
		got := RunProgram(&p, m, own)
		if want := Record(e.Programs[i][1]); !Same(got, want) {
			t.Errorf("%s:\n got %s\nwant %s", p.Name, JSON(got), want)
		}
	}
	return n
}

// RunRowPrograms runs the programs of pkg in a row and compares each record with the row's recording.
func RunRowPrograms(t *testing.T, row, pkg string, m Module, own func(any) []any) int {
	t.Helper()
	c, e := Load(t)
	_, rec := RowOf(t, c, e, row)
	n := 0
	for i, p := range c.Programs {
		if p.Pkg != pkg {
			continue
		}
		if i >= len(rec.Programs) || string(rec.Programs[i]) == "null" {
			t.Fatalf("row %s has no record of %s", row, p.Name)
		}
		n++
		got := RunProgram(&p, m, own)
		if want := Record(rec.Programs[i]); !Same(got, want) {
			t.Errorf("%s: %s:\n got %s\nwant %s", row, p.Name, JSON(got), want)
		}
	}
	return n
}

// RunProgram runs one program and gives its record.
func RunProgram(p *Program, m Module, own func(any) []any) map[string]any {
	st := NewState()
	st.module = &m
	st.fnNames = p.FnNames
	for _, v := range p.Vals {
		st.Build(v)
	}
	ops := []any{}
	drain := func() {
		if m.Drain == nil {
			return
		}
		for _, reason := range m.Drain() {
			st.Log("unhandled", st.Describe(reason))
		}
	}
	for _, op := range p.Ops {
		var kind string
		Decode(op[0], &kind)
		if kind == "drain" {
			drain()
			ops = append(ops, map[string]any{"ret": map[string]any{"$": "undef"}})
			continue
		}
		ops = append(ops, runOp(st, op, m, own))
	}
	drain()
	return map[string]any{"ops": ops, "log": st.Entries(), "after": st.After()}
}

func runOp(st *State, op []json.RawMessage, m Module, own func(any) []any) (out map[string]any) {
	out = map[string]any{}
	defer func() {
		if r := recover(); r != nil {
			out = map[string]any{"throw": ErrorOf(r, own)}
		}
	}()
	var kind string
	Decode(op[0], &kind)
	str := func(i int) string {
		var s string
		Decode(op[i], &s)
		return s
	}
	args := func(i int) []any {
		var raw []json.RawMessage
		Decode(op[i], &raw)
		list := []any{}
		for _, a := range raw {
			list = append(list, st.Build(a))
		}
		return list
	}
	named := func(r any, i int) {
		if len(op) > i {
			st.NameValue(str(i), r)
		}
	}
	switch kind {
	case "call", "new":
		var r any
		var ok bool
		if kind == "call" {
			r, ok = m.Call(str(1), args(2))
		} else {
			r, ok = m.New(str(1), args(2))
		}
		if !ok {
			Fail("no " + kind + " " + str(1))
		}
		named(r, 3)
		out["ret"] = st.Describe(r)
	case "apply":
		f := st.Named(str(1))
		this := st.Build(op[2])
		r := m.Apply(f, this, args(3))
		named(r, 4)
		out["ret"] = st.Describe(r)
	case "method":
		r, ok := m.Method(st.Named(str(1)), str(2), args(3))
		if !ok {
			Fail("no method " + str(2))
		}
		named(r, 4)
		out["ret"] = st.Describe(r)
	case "get":
		r := m.Get(st.Named(str(1)), str(2))
		named(r, 3)
		out["ret"] = st.Describe(r)
	case "set":
		m.Set(st.Named(str(1)), str(2), st.Build(op[3]))
		out["ret"] = map[string]any{"$": "undef"}
	case "keys":
		out["ret"] = m.Keys(st.Named(str(1)))
	case "iter":
		out["ret"] = st.Describe(jsvalue.NewArray(m.Iter(st.Named(str(1)))...))
	case "json":
		out["ret"] = st.Describe(m.JSON(st.Named(str(1))))
	case "settle":
		id := str(1)
		m.Settle(st.Named(id), func(v any) { st.Log("fulfilled", id, st.Describe(v)) },
			func(e any) { st.Log("rejected", id, st.Describe(e)) })
		out["ret"] = map[string]any{"$": "undef"}
	case "describe":
		out["ret"] = st.DescribeIn(st.Named(str(1)), map[any]bool{}, true)
	default:
		Fail("unknown op " + kind)
	}
	return out
}
