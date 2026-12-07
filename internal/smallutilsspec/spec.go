// Package smallutilsspec reads the parity cases of the small-utils-1 batch (parity/small-utils-1/cases.json, which
// tools/gen_small_utils_1_cases.cjs writes) and the recording of parity/oracle_small_utils_1.cjs
// (parity/small-utils-1/expected.json), and builds and describes values as that script does, for the Go parity tests
// of slash, picocolors, clsx, strip-ansi, ansi-regex, nullthrows, invariant, escape-html, base64-js, is-glob,
// is-extglob, string-width, emoji-regex, is-fullwidth-code-point, jest-get-type, extend and flow-enums-runtime.
//
// # Values
//
// A value spec is a JSON value, a JSON primitive standing for itself (numbers are float64), or an object with a "$":
//
//   - {"$": "undef"}; {"$": "num", "v": "NaN" | "Infinity" | "-Infinity" | "-0" | digits}; {"$": "big", "v": digits};
//     {"$": "sym", "d": description, "id"?: id} (a new symbol; with an id it is named, and a ref gives the same
//     symbol again); {"$": "fn"} (a new function that does nothing: a Go func() here, a closure of its own);
//     {"$": "u8", "items": [byte...]} (a Uint8Array: a []byte here);
//   - {"$": "obj", "id"?: id, "props": [[key, spec]...], "own"?: true}: a plain object (*jsvalue.Object), its
//     properties assigned in order (with "own", defined: a key "__proto__" is then an own property, as JSON.parse
//     makes it); {"$": "arr", "id"?: id, "items": [spec...]}: an array (*jsvalue.Array). With an id the value is
//     named before its contents are built, so that they can refer to it;
//   - {"$": "re", "source", "flags"}: a RegExp (*jsvalue.RegExp); {"$": "map", "entries": [[spec, spec]...]} and
//     {"$": "set", "items": [spec...]}: a Map and a Set (*jsvalue.Map, *jsvalue.Set); {"$": "date", "t": number}: a
//     Date (*jsvalue.Date); {"$": "err", "m": message}: an Error (*jsvalue.Error);
//   - {"$": "ref", "id": id}: a named value;
//   - {"$": "host", "id": id, "props": [[key, spec, spec...]...]}: a host object, named, that has the properties it is
//     given and no others and logs every `in` check (["has", id, key]), every own-property check (["own", id, key])
//     and every read (["get", id, key]): the k-th read of a property gives its k-th value, and its last one after
//     them. The oracle makes it a Proxy; here it is a Host.
//
// A value is described as a spec is written. A named object or array is described by reference ({"$": "ref", "id"})
// where it is met inside another value or as a result, and a case records the named values after the call ("after":
// [[id, description]...], each described with its contents); an unnamed object or array inside itself is {"$":
// "cycle"}. A named symbol is described as any symbol is, by its description. A named host is {"$": "host", "id"}. An
// error is [name, message], with error.framesToPop as a third element where the error has one.
//
// Written for the small-utils-1 batch (MIT, Copyright (c) 2026 npmgo contributors).
package smallutilsspec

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
	"strconv"
	"testing"

	"github.com/gav4you/npmgo/internal/js"
	"github.com/gav4you/npmgo/internal/jsregexp"
	"github.com/gav4you/npmgo/internal/jsvalue"
)

// Call is a case of one function: {"name", "fn", "vals"?, "args", "overflow"?}. vals are built first (for their
// names), then the arguments. The record is {"ret" | "throw", "log", "after"}; for a case marked overflow (a value
// that holds itself, which V8 and the port follow to different depths) only {"throw"}.
type Call struct {
	Name     string
	Fn       string
	Vals     []json.RawMessage
	Args     []json.RawMessage
	Overflow bool
}

// EnvRow is a process state under which picocolors and invariant are loaded: process.env, process.argv,
// process.platform and process.stdout.isTTY.
type EnvRow struct {
	Name      string
	Env       map[string]string
	Argv      []string
	Platform  string
	StdoutTTY bool `json:"stdoutTTY"`
}

// EnumCase is a program of flow-enums-runtime: an enum made of members (Enum, or Enum.Mirrored), then ops, each
// [method, spec?]: "isValid", "cast" and "getName" with a value, "members" (the iterator's values), "names"
// (Object.getOwnPropertyNames) and "get" with a key (the enum's property).
type EnumCase struct {
	Name     string
	Vals     []json.RawMessage
	Members  json.RawMessage
	Mirrored bool
	Ops      [][]json.RawMessage
}

// RegexCase is a program of a RegExp that ansiRegex (fn "ansi", with options) or emojiRegex (fn "emoji") returns. Its
// ops: ["props"] gives [flags, global, lastIndex]; ["lastIndex", n] sets lastIndex and gives it; ["exec", s] gives
// [null or [index, text, 1], lastIndex]; ["test", s] gives [the result, lastIndex].
type RegexCase struct {
	Name    string
	Fn      string
	Options json.RawMessage
	Ops     [][]json.RawMessage
}

// PicoCreate is a case of picocolors' createColors: its arguments.
type PicoCreate struct {
	Name string
	Args []json.RawMessage
}

// Cases is parity/small-utils-1/cases.json.
type Cases struct {
	Calls          []Call
	Env            []EnvRow
	PicoInputs     []json.RawMessage
	PicoCreate     []PicoCreate
	InvariantCalls []Call
	Enums          []EnumCase
	Regex          []RegexCase
	Emoji          map[string][]string
	Ansi           []string
}

// Expected is parity/small-utils-1/expected.json.
type Expected struct {
	Packages     map[string]string
	RecordedWith struct{ Node string }
	Exports      map[string]json.RawMessage
	Sources      struct{ Ansi, Emoji string }
	Calls        [][]json.RawMessage
	Env          [][]json.RawMessage
	PicoCreate   [][]json.RawMessage
	Enums        [][]json.RawMessage
	Regex        [][]json.RawMessage
	EmojiAlone   [][2]int32
	Emoji        [][]json.RawMessage
	Ansi         []string
}

// dir is parity/small-utils-1.
func dir() string {
	_, file, _, _ := runtime.Caller(0)
	return filepath.Join(filepath.Dir(file), "..", "..", "parity", "small-utils-1")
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
	if len(c.Calls) != len(e.Calls) || len(c.Env) != len(e.Env) || len(c.Enums) != len(e.Enums) ||
		len(c.Regex) != len(e.Regex) || len(c.Ansi) != len(e.Ansi) || len(c.Emoji) != len(e.Emoji) ||
		len(c.PicoCreate) != len(e.PicoCreate) {
		t.Fatal("the recording is not of these cases: re-record it (see parity/oracle_small_utils_1.cjs)")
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

// ErrorOf describes what a call panicked with, as the oracle describes an error: [name, message], and the
// framesToPop of an error that has one. own describes the errors of the package under test (nil for none it knows);
// anything else that is no JavaScript error of jsvalue (a Go runtime error, a mistake of the harness) panics again.
func ErrorOf(r any, own func(any) []any) []any {
	if own != nil {
		if d := own(r); d != nil {
			return d
		}
	}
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
	order []string
	hosts map[*Host]string
	log   []any
	ext   Ext
}

// NewState returns the state of a new case.
func NewState() *State {
	return &State{named: map[string]any{}, hosts: map[*Host]string{}, log: []any{}}
}

// Ext extends the value language for the cases of a later batch (added for small-utils-2): Build asks it for each
// spec of a "$" kind that this package does not know, and describe asks it first for every value, before its own
// rules. Each method reports whether it answered.
type Ext interface {
	Build(st *State, kind string, raw json.RawMessage) (v any, ok bool)
	Describe(st *State, v any, inside map[any]bool, top bool) (d any, ok bool)
}

// NewStateExt returns the state of a new case whose value language ext extends.
func NewStateExt(ext Ext) *State {
	st := NewState()
	st.ext = ext
	return st
}

// Name names a value (for an Ext's kinds of value): Build fails for a name given twice.
func (st *State) Name(id string, v any) { st.name(id, v) }

// NameOf is the name of a named object or array, or "".
func (st *State) NameOf(v any) string { return st.nameOf(v) }

// Order lists the names in the order they were given.
func (st *State) Order() []string { return append([]string(nil), st.order...) }

// DescribeIn describes v as describe does, inside the objects and arrays of inside (for an Ext's kinds of value).
func (st *State) DescribeIn(v any, inside map[any]bool, top bool) any {
	return st.describe(v, inside, top)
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
	st.order = append(st.order, id)
}

// Named is the value named id.
func (st *State) Named(id string) any {
	v, ok := st.named[id]
	if !ok {
		Fail("no value named " + id)
	}
	return v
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
		Dollar  string              `json:"$"`
		V       string              `json:"v"`
		D       *string             `json:"d"`
		ID      *string             `json:"id"`
		Items   []json.RawMessage   `json:"items"`
		Props   []json.RawMessage   `json:"props"`
		Own     bool                `json:"own"`
		Source  string              `json:"source"`
		Flags   string              `json:"flags"`
		Entries [][]json.RawMessage `json:"entries"`
		T       float64             `json:"t"`
		M       string              `json:"m"`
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
		s := jsvalue.NewSymbol(*spec.D)
		if spec.ID != nil {
			st.name(*spec.ID, s)
		}
		return s
	case "fn":
		// a closure of its own, as each evaluation of a JavaScript function expression is a function of its own
		self := new(int)
		return func() { _ = self }
	case "u8":
		// a backing array of its own, also for an empty one (two empty slices of no array are one value to the model)
		out := make([]byte, len(spec.Items), len(spec.Items)+1)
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
			if spec.Own {
				o.Set(k, st.Build(kv[1]))
			} else {
				o.Put(k, st.Build(kv[1]))
			}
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
	case "re":
		return &jsvalue.RegExp{Source: spec.Source, Flags: spec.Flags}
	case "map":
		m := jsvalue.NewMap()
		for _, kv := range spec.Entries {
			m.Set(st.Build(kv[0]), st.Build(kv[1]))
		}
		return m
	case "set":
		s := jsvalue.NewSet()
		for _, item := range spec.Items {
			s.Add(st.Build(item))
		}
		return s
	case "date":
		return jsvalue.NewDate(spec.T)
	case "err":
		return &jsvalue.Error{Message: spec.M}
	case "ref":
		if spec.ID == nil {
			Fail("a ref without id")
		}
		return st.Named(*spec.ID)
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
	if st.ext != nil {
		if v, ok := st.ext.Build(st, spec.Dollar, raw); ok {
			return v
		}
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

// HasOwnProperty is Object.prototype.hasOwnProperty.call(host, key).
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

// Describe describes a result as the oracle does: a named value by reference.
func (st *State) Describe(v any) any { return st.describe(v, map[any]bool{}, false) }

// After describes the named values (not the hosts) in the order they were named, each with its contents.
func (st *State) After() []any {
	out := []any{}
	for _, id := range st.order {
		v := st.named[id]
		if _, ok := v.(*Host); ok {
			continue
		}
		out = append(out, []any{id, st.describe(v, map[any]bool{}, true)})
	}
	return out
}

// nameOf is the id of a named value (objects and arrays only), or "".
func (st *State) nameOf(v any) string {
	switch v.(type) {
	case *jsvalue.Object, *jsvalue.Array:
	default:
		return ""
	}
	for id, w := range st.named {
		if w == v {
			return id
		}
	}
	return ""
}

func (st *State) describe(v any, inside map[any]bool, top bool) any {
	if st.ext != nil {
		if d, ok := st.ext.Describe(st, v, inside, top); ok {
			return d
		}
	}
	if !top {
		if id := st.nameOf(v); id != "" {
			return map[string]any{"$": "ref", "id": id}
		}
	}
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
	case *jsvalue.RegExp:
		return map[string]any{"$": "re", "source": x.Source, "flags": x.Flags}
	case *jsvalue.Map:
		entries := []any{}
		keys, values := x.Keys(), x.Values()
		for i := range keys {
			entries = append(entries, []any{st.describe(keys[i], inside, false), st.describe(values[i], inside, false)})
		}
		return map[string]any{"$": "map", "entries": entries}
	case *jsvalue.Set:
		items := []any{}
		for _, item := range x.Values() {
			items = append(items, st.describe(item, inside, false))
		}
		return map[string]any{"$": "set", "items": items}
	case *jsvalue.Date:
		return map[string]any{"$": "date", "t": x.GetTime()}
	case *jsvalue.Error:
		return map[string]any{"$": "err", "m": x.Message}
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
			props = append(props, []any{k, st.describe(x.Get(k), inside, false)})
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
			items = append(items, st.describe(item, inside, false))
		}
		delete(inside, x)
		return map[string]any{"$": "arr", "items": items}
	}
	if jsvalue.IsNumber(v) {
		return Number(jsvalue.Float(v))
	}
	if js.IsFunction(v) {
		return map[string]any{"$": "fn"}
	}
	if jsvalue.IsArray(v) {
		items := []any{}
		for _, item := range jsvalue.Items(v) {
			items = append(items, st.describe(item, inside, false))
		}
		return map[string]any{"$": "arr", "items": items}
	}
	if jsvalue.IsNull(v) {
		return nil
	}
	Fail("cannot describe a " + reflect.TypeOf(v).String())
	return nil
}

// Number describes a number as the oracle does: NaN, the infinities and -0 by name.
func Number(f float64) any {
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

// RunCalls runs the calls of cases whose fn is one of fns, through run (which gets the case's fn and its built
// arguments and returns the result), and compares each record with the recording. own describes the package's own
// errors (see ErrorOf).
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

// Arg is args[i], or undefined past the end.
func Arg(args []any, i int) any {
	if i < len(args) {
		return args[i]
	}
	return jsvalue.Undefined{}
}

// Matches is the oracle's matches: "index:length" of each match of a global expression in s, by exec until it gives
// nil.
func Matches(re *jsregexp.RegExp, s string) string {
	if !re.Global() {
		Fail("Matches of an expression that is not global, which exec would match at the same place for ever")
	}
	out := ""
	turns := 0
	for m := re.Exec(s); m != nil; m = re.Exec(s) {
		if turns++; turns > len(s)+1 {
			Fail("more matches than characters")
		}
		if out != "" {
			out += ","
		}
		out += strconv.Itoa(m.Index) + ":" + strconv.Itoa(jsvalue.Len16(m.Text))
	}
	return out
}

// RunRegex runs the RegExp programs of fn ("ansi" or "emoji"), whose RegExp make gives for the program's options.
func RunRegex(t *testing.T, fn string, make func(options any) *jsregexp.RegExp) int {
	t.Helper()
	c, e := Load(t)
	n := 0
	for i, kase := range c.Regex {
		if kase.Fn != fn {
			continue
		}
		n++
		st := NewState()
		re := make(st.Build(kase.Options))
		got := []any{}
		for _, op := range kase.Ops {
			var name string
			Decode(op[0], &name)
			switch name {
			case "props":
				got = append(got, []any{re.Flags(), re.Global(), re.LastIndex})
			case "lastIndex":
				Decode(op[1], &re.LastIndex)
				got = append(got, re.LastIndex)
			case "exec":
				var s string
				Decode(op[1], &s)
				var m any
				if match := re.Exec(s); match != nil {
					m = []any{match.Index, match.Text, 1}
				}
				got = append(got, []any{m, re.LastIndex})
			case "test":
				var s string
				Decode(op[1], &s)
				got = append(got, []any{re.Test(s), re.LastIndex})
			default:
				Fail("unknown op " + name)
			}
		}
		if want := Record(e.Regex[i][1]); !Same(got, want) {
			t.Errorf("%s:\n got %s\nwant %s", kase.Name, JSON(got), want)
		}
	}
	return n
}
