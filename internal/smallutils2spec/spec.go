// Package smallutils2spec reads the parity cases of the small-utils-2 batch (parity/small-utils-2/cases.json, which
// tools/gen_small_utils_2_cases.cjs writes) and the recording of parity/oracle_small_utils_2.cjs
// (parity/small-utils-2/expected.json), and builds and describes values as that script does.
//
// # Values
//
// The value language is internal/smallutilsspec's (see its package comment), extended through its Ext hook with:
//
//   - {"$": "fnx", "id"?, "name"?, "props"?: [[key, spec]...], "rets"?: [spec...], "throw"?: message, "op"?: name}: a
//     scripted function (a *jsfunc.Func of that name, "" by default, and length 0, with those own properties), which
//     logs each call (["call", id or null, this, [arguments...]], each described) and then throws an Error of that
//     message, or gives its k-th value at its k-th call (its last one after them; undefined with none), or, with an
//     op, what the op computes from its arguments: "cmpkey" (the comparator of fast-json-stable-stringify: -1, 0 or 1
//     as a.key is before, at or after b.key, by UTF-16 code units), "cmpkeyrev" (the reverse), "sub" (a - b of two
//     numbers), "arg0" (its first argument); with "do": [op...], it first runs those ops of the program it is called in
//     (see Program), each of which must not throw;
//   - {"$": "symx", "id"?, "d", "for"?: true}: a symbol, Symbol(d) or Symbol.for(d), named when it has an id;
//   - {"$": "objx", "id"?, "props": [[key, spec]...]}: a plain object whose keys are strings or symbol specs (symx, ref);
//   - {"$": "hostx", "id", "props": [[key, spec, spec...]...]}: a host object as smallutilsspec's host, which also logs
//     its own keys being listed (["keys", id], a Proxy's ownKeys, which lists the keys it is given) and each assignment
//     (["set", id, key, value], after which a read of that key gives the value assigned).
//
// globalThis (jsfunc.GlobalThis) is described {"$": "global"}. A function is described {"$": "fn"}, with "props": [[key, description]...] when it has own enumerable properties; an
// object with symbol keys has "syms": [[symbol, description]...] after its props; a hostx is {"$": "host", "id"}.
//
// Written for the small-utils-2 batch (MIT, Copyright (c) 2026 npmgo contributors).
package smallutils2spec

import (
	"encoding/json"
	"os"
	"path/filepath"
	"reflect"
	"runtime"
	"testing"
	"unicode/utf16"

	"github.com/gav4you/npmgo/internal/jsfunc"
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

// Program is a program of ops over named values: {"name", "vals"?, "ops"}. Each op is a JSON array: ["call", fn, [args],
// id?] (a function of the module, its result named id), ["apply", id, this, [args]] (a named function called with this),
// ["method", id, name, [args]] (a named value's method), ["get", id, key], ["set", id, key, spec], ["keys", id]
// (Object.keys), ["new", ctor, [args], id] (a constructor of the module). Each op's record is {"ret"} or {"throw"}; the
// program's record is {"ops", "log", "after"}.
type Program struct {
	Name string
	Pkg  string
	Vals []json.RawMessage
	Ops  [][]json.RawMessage
}

// Cases is parity/small-utils-2/cases.json.
type Cases struct {
	Calls    []Call
	Programs []Program
	PatheEnv []PatheRow
}

// PatheRow is a process state under which pathe is loaded: process.platform and process.cwd().
type PatheRow struct {
	Name     string
	Platform string
	Cwd      string
}

// Expected is parity/small-utils-2/expected.json.
type Expected struct {
	Packages     map[string]string
	RecordedWith struct{ Node string }
	Exports      map[string]json.RawMessage
	Identities   map[string]bool
	Calls        [][]json.RawMessage
	Programs     [][]json.RawMessage
	Pathe        [][]json.RawMessage
}

func dir() string {
	_, file, _, _ := runtime.Caller(0)
	return filepath.Join(filepath.Dir(file), "..", "..", "parity", "small-utils-2")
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
	if len(c.Calls) != len(e.Calls) || len(c.Programs) != len(e.Programs) || len(c.PatheEnv) != len(e.Pathe) {
		t.Fatal("the recording is not of these cases: re-record it (see parity/oracle_small_utils_2.cjs)")
	}
	for i := range c.Calls {
		var name string
		Decode(e.Calls[i][0], &name)
		if name != c.Calls[i].Name {
			t.Fatalf("call %d is %q, recorded %q: re-record it", i, c.Calls[i].Name, name)
		}
	}
	return &c, &e
}

// State is the state of a case: smallutilsspec's, with this batch's kinds of value.
type State struct {
	*su.State
	ext    *ext
	module *Module // the module of the program that is running, for scripted functions with ops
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
	names map[any]string // the names of the values this extension builds (functions, symbols, hosts)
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
		ID    *string             `json:"id"`
		Name  string              `json:"name"`
		Props [][]json.RawMessage `json:"props"`
		Rets  []json.RawMessage   `json:"rets"`
		Throw *string             `json:"throw"`
		Op    string              `json:"op"`
		Do    [][]json.RawMessage `json:"do"`
		D     string              `json:"d"`
		For   bool                `json:"for"`
	}
	switch kind {
	case "fnx", "symx", "objx", "hostx":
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
		var rets []any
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
			if spec.Throw != nil {
				panic(&jsvalue.Error{Message: *spec.Throw})
			}
			if spec.Op != "" {
				return op(spec.Op, args)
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
		return f, true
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
	}
	return nil, false
}

// op is what a scripted function's op computes from its arguments.
func op(name string, args []any) any {
	arg := func(i int) any {
		if i < len(args) {
			return args[i]
		}
		return jsvalue.Undefined{}
	}
	switch name {
	case "cmpkey", "cmpkeyrev":
		a, _ := getKey(arg(0)).(string)
		b, _ := getKey(arg(1)).(string)
		r := compareUTF16(a, b)
		if name == "cmpkeyrev" {
			r = -r
		}
		return float64(r)
	case "sub":
		return jsvalue.ToNumber(arg(0)) - jsvalue.ToNumber(arg(1))
	case "arg0":
		return arg(0)
	}
	Fail("unknown op " + name)
	return nil
}

func getKey(v any) any {
	if o, ok := v.(*jsvalue.Object); ok {
		return o.Get("key")
	}
	return nil
}

func compareUTF16(a, b string) int {
	x, y := utf16.Encode([]rune(a)), utf16.Encode([]rune(b))
	for i := 0; i < len(x) && i < len(y); i++ {
		if x[i] != y[i] {
			if x[i] < y[i] {
				return -1
			}
			return 1
		}
	}
	switch {
	case len(x) < len(y):
		return -1
	case len(x) > len(y):
		return 1
	}
	return 0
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
	for _, d := range describers {
		if out, ok := d(e.st, v, inside, top); ok {
			return out, true
		}
	}
	switch x := v.(type) {
	case *Host:
		return map[string]any{"$": "host", "id": x.id}, true
	case *jsfunc.Func:
		out := map[string]any{"$": "fn"}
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

// Host is a host object that has the properties it is given and no others, and logs each `in` check, each own-property
// check, each read, each listing of its keys and each assignment, as the oracle's Proxies do.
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

// ErrorOf describes what a call panicked with, as the oracle describes an error: [name, message] (see
// smallutilsspec.ErrorOf).
func ErrorOf(r any, own func(any) []any) []any { return su.ErrorOf(r, own) }

// Arg is args[i], or undefined past the end.
func Arg(args []any, i int) any { return su.Arg(args, i) }

// RunCalls runs the calls of cases whose fn is one of fns, through run (which gets the case's built arguments and
// returns the result), and compares each record with the recording. own describes the package's own errors (see
// ErrorOf); describe, when not nil, turns a result the value language does not describe into one it does.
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
// functions and constructors; Apply, Method, Get, Set and Keys act on named values. Each reports false for what it
// does not know, which fails the test.
type Module struct {
	Call   func(fn string, args []any) (any, bool)
	New    func(ctor string, args []any) (any, bool)
	Apply  func(f any, this any, args []any) any
	Method func(v any, name string, args []any) (any, bool)
	Get    func(v any, key string) any
	Set    func(v any, key string, value any)
	Keys   func(v any) []string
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

// RunProgram runs one program and gives its record.
func RunProgram(p *Program, m Module, own func(any) []any) map[string]any {
	st := NewState()
	st.module = &m
	for _, v := range p.Vals {
		st.Build(v)
	}
	ops := []any{}
	for _, op := range p.Ops {
		ops = append(ops, runOp(st, op, m, own))
	}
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
		if len(op) > 3 {
			st.Name(str(3), r)
			if r != nil && reflect.TypeOf(r).Comparable() {
				st.ext.names[r] = str(3)
			}
		}
		out["ret"] = st.Describe(r)
	case "apply":
		f := st.Named(str(1))
		this := st.Build(op[2])
		out["ret"] = st.Describe(m.Apply(f, this, args(3)))
	case "method":
		r, ok := m.Method(st.Named(str(1)), str(2), args(3))
		if !ok {
			Fail("no method " + str(2))
		}
		out["ret"] = st.Describe(r)
	case "get":
		out["ret"] = st.Describe(m.Get(st.Named(str(1)), str(2)))
	case "set":
		m.Set(st.Named(str(1)), str(2), st.Build(op[3]))
		out["ret"] = map[string]any{"$": "undef"}
	case "keys":
		out["ret"] = m.Keys(st.Named(str(1)))
	default:
		Fail("unknown op " + kind)
	}
	return out
}
