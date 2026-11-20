// Package preactspec runs the preact parity cases (parity/preact/cases.json) against the Go port, as
// parity/oracle_preact.cjs runs them against the original, and records the same trace.
//
// # Configurations
//
// A case runs in a configuration: a set of preact's entry points (core, hooks, compat, jsx, testutils, debug,
// debugcompat, devtools; see the oracle's header). The oracle loads them afresh for every case. In Go each
// configuration is one test binary that links exactly those packages (Go runs their init in the order the oracle
// loads the modules), and Run puts the module state back before every case: modstate.Reset, then preact.Options
// and preact.ComponentPrototype as they were after every package's init. This package itself links only preact's
// core; a configuration's test passes the API and values of its other entry points in a Config.
//
// # Cases
//
// A case is a JSON object:
//
//	name      the case's name
//	config    the configuration ("core" when absent)
//	dom       [[name, spec], ...]: containers built (without recording) and appended to the body; spec is a
//	          string (a text node), {"#comment": text}, or [tag, attrs, ...children] with attrs null or a list
//	          of [name, value] string pairs (["ns", uri] sets the namespace). Default: [["root", ["div",
//	          [["id", "root"]]]]].
//	ctxs      [[name, {default, displayName}], ...]: contexts made with createContext before the components
//	promises  [{n}, ...]: pending promises, settled by the resolve / reject steps
//	comps     [[name, def], ...]: components (see below), made in order (a class may extend an earlier one)
//	spy       names of preact options to record: vnode, diff, render, diffed, commit, unmount, root, hook,
//	          catchError, event, hydrationMismatch, useDebugValue ("opt.<name> ..." lines; the old option is
//	          still called)
//	steps     the steps, in order
//
// A component def has a kind:
//
//	fn     a function component: {kind: "fn", body, ret, name, displayName, defaultProps, contextType, quiet}.
//	       It records "render <name> <props>" (unless quiet) and runs body then returns ret, with this, props
//	       and context bound.
//	class  {kind: "class", extends ("Component", "PureComponent" or an earlier class), ctor, methods: [[name,
//	       fn def], ...], statics: {displayName, defaultProps, contextType, getDerivedStateFromProps,
//	       getDerivedStateFromError}, name, quiet}. The constructor records "new <name> <props>"; each method
//	       records "<name>.<method>(<args>)" (unless the class or the method is quiet); the two static
//	       functions record "<name>.getDerivedStateFromProps(<args>)" and so on.
//	expr   {kind: "expr", v}: the value of an expression (e.g. memo(...)).
//
// Steps: {render: expr, into, replace}, {hydrate: expr, into}, {do: expr}, {log: expr, label}, {flush: true}
// (drain the microtasks), {run: true} (run the virtual clock until no task is left), {advance: ms} (run the tasks
// due within ms and move the clock), {dispatch: expr, type, init: {bubbles, cancelable, props: [[k, expr]]}},
// {dom: container} (record its HTML), {resolve: name, v}, {reject: name, v}, {vdump: expr}. Only flush, run and
// advance wait: the other steps run one after another, so the microtasks they queue wait for the next step that
// waits. An exception a step throws is recorded ("throws ..."), and the case goes on. After the last step the
// clock runs until no task is left; then "end t=<time>" and the HTML of every container are recorded.
//
// Expressions are JSON values (strings, numbers, booleans, null, arrays of expressions) or objects with a "$":
//
//	undef, num {v: "NaN" | "-0" | ...}, big {v}, sym {d} (a new symbol), symfor {k}, obj {p: [[k, expr], ...]},
//	arr {items}, h {t, p, c} (createElement(t, p, ...c); a string t is a tag), comp {n}, frag, ctx {n} (the
//	context, its Provider), consumer {n}, value {n} (an entry point's value: Component, Fragment,
//	PureComponent, Suspense, SuspenseList, StrictMode, version), var {n}, this, get {o, k}, has {o, k}, call {f,
//	a}, mcall {o, m, a}, api {f, a} (an entry point's function), fn {ps, rest, body, ret, name} (its length is
//	the number of ps), add, sub, mul,
//	eq (===), ne (!==), leq (==), lt, gt {a, b}, not {v}, and, or {a, b}, cond {c, t, f}, typeof {v}, str {v},
//	cat {a: [...]}, len {v}, map {a, f}, g {n} / gset {n, v} (the case's globals), promise {n}, error {m} (new
//	Error), typeerror {m}, node {c, path} (a container's descendant by child indices), container {n}, doc (the document), byid {id},
//	log {v, label} (records and returns v), seq {a}, vdump {v}.
//
// Statements: {let: name | [names], v}, {set: name, v}, {pset: [obj, key], v}, {do: expr}, {log: expr, label},
// {if: expr, then, else}, {return: expr}, {throw: expr}, {try: [...], catch: name, handle: [...]}.
//
// Values are encoded as the oracle's enc does: strings as JSON, numbers as JavaScript prints them (-0 as -0),
// vnodes as V(type key=.. ref=.. {props}), DOM nodes as #<id>, component instances as C(<type>), errors as
// Name(message), case components by their names, contexts as Provider:<name> / Consumer:<name>, other functions
// as fn:<name>.
//
// Written for this project (MIT, Copyright (c) 2026 npmgo contributors).
package preactspec

import (
	"encoding/json"
	"fmt"
	"math"
	"math/big"
	"os"
	"runtime"
	"sort"
	"strconv"
	"strings"
	"sync"

	"github.com/gav4you/npmgo/internal/js"
	"github.com/gav4you/npmgo/internal/jsloop"
	"github.com/gav4you/npmgo/internal/jsnum"
	"github.com/gav4you/npmgo/internal/jspromise"
	"github.com/gav4you/npmgo/internal/jsvalue"
	"github.com/gav4you/npmgo/internal/modstate"
	"github.com/gav4you/npmgo/pkgs/preact"
)

// File is parity/preact/cases.json.
type File struct {
	Cases []*Case `json:"cases"`
}

// Case is one parity case (see the package documentation).
type Case struct {
	Name     string           `json:"name"`
	Config   string           `json:"config"`
	DOM      []any            `json:"dom"`
	Ctxs     []any            `json:"ctxs"`
	Promises []map[string]any `json:"promises"`
	Comps    []any            `json:"comps"`
	Spy      []string         `json:"spy"`
	// DevtoolsHook installs a devtools global hook (__PREACT_DEVTOOLS__) before the modules load.
	DevtoolsHook bool             `json:"devtoolsHook"`
	Steps        []map[string]any `json:"steps"`
}

// ConfigName is the case's configuration.
func (c *Case) ConfigName() string {
	if c.Config == "" {
		return "core"
	}
	return c.Config
}

// Expected is parity/preact/expected.json.
type Expected struct {
	Node    string `json:"node"`
	Preact  string `json:"preact"`
	Results []struct {
		Name  string   `json:"name"`
		Trace []string `json:"trace"`
	} `json:"results"`
}

// Load reads the cases and the expected traces.
func Load(casesPath, expectedPath string) (*File, *Expected, error) {
	var f File
	data, err := os.ReadFile(casesPath)
	if err != nil {
		return nil, nil, err
	}
	if err := json.Unmarshal(data, &f); err != nil {
		return nil, nil, err
	}
	var e Expected
	data, err = os.ReadFile(expectedPath)
	if err != nil {
		return nil, nil, err
	}
	if err := json.Unmarshal(data, &e); err != nil {
		return nil, nil, err
	}
	return &f, &e, nil
}

// Func is an entry point's function as the cases call it.
type Func = func(args ...any) any

// Value is a named value of an entry point.
type Value struct {
	Name  string
	Value any
}

// Config is what a configuration's test links in beyond preact's core: its entry points' functions, by the
// names the cases use, and their values.
type Config struct {
	Name   string
	API    map[string]Func
	Values []Value
	// Names gives names to functions the traces may print (fn:<name>): an entry point's internal components.
	Names map[any]string
	// Setup runs at the start of each case, before the modules are reset: it connects the configuration's
	// globals (console, the devtools hook) to the case.
	Setup func(c *Case, env *Env)
}

// specError is an error in a case (an unknown name, a malformed expression): it aborts the run.
type specError struct{ msg string }

func (e *specError) Error() string { return e.msg }

func fail(format string, args ...any) { panic(&specError{fmt.Sprintf(format, args...)}) }

// IsSpecError reports whether a recovered value is an error in a case.
func IsSpecError(r any) bool { _, ok := r.(*specError); return ok }

// --- module state

var (
	snapshotOnce sync.Once
	savedOptions preact.OptionsType
	savedProto   = preact.ComponentPrototype
)

// resetModules puts every linked package's module state back as a fresh load leaves it.
func resetModules() {
	snapshotOnce.Do(func() {
		savedOptions = *preact.Options
		savedProto = preact.ComponentPrototype
	})
	modstate.Reset()
	*preact.Options = savedOptions
	preact.ComponentPrototype = savedProto
}

// --- the environment of a case

// Env is the state of one running case.
type Env struct {
	cfg        *Config
	api        map[string]Func
	values     []Value
	comps      []named
	ctxs       []namedCtx
	globals    map[string]any
	promises   map[string]*casePromise
	containers []namedNode
	dom        *DOM
	loop       *jsloop.Virtual
	trace      []string
	options    map[string]any // the values setOption stored, by option name
	installed  map[string]any // the option setOption installed for each
	optionFns  map[any]any    // the Go option a case function was converted to, by the function
}

type named struct {
	name string
	v    any
}

type namedCtx struct {
	name string
	ctx  *preact.Context
}

type namedNode struct {
	name string
	n    *Node
}

type casePromise struct {
	p               *jspromise.Promise
	resolve, reject func(any)
}

func (env *Env) rec(line string) { env.trace = append(env.trace, line) }

// Rec records a trace line.
func (env *Env) Rec(line string) { env.rec(line) }

// Console records a console call (console.<method> and the encoded arguments), as the oracle's console does.
func (env *Env) Console(method string, args ...any) {
	parts := make([]string, len(args))
	for i, a := range args {
		parts[i] = env.enc(a, 0)
	}
	env.rec("console." + method + " " + strings.Join(parts, " "))
}

// Enc encodes a value as the trace does.
func (env *Env) Enc(v any) string { return env.enc(v, 0) }

// host is the JavaScript environment of a case: the virtual clock's microtask queue and timers.
type host struct{ env *Env }

func (h *host) QueueMicrotask(fn func()) { h.env.loop.QueueMicrotask(fn) }

// SetTimeout schedules fn on the virtual clock; an exception it throws is recorded as uncaught (the oracle's
// clock catches it), and the clock goes on.
func (h *host) SetTimeout(fn func(), ms int64) any {
	env := h.env
	return env.loop.SetTimeout(func() {
		defer func() {
			if r := recover(); r != nil {
				if IsSpecError(r) {
					panic(r)
				}
				env.rec("uncaught " + env.encErr(preact.Caught(r)))
			}
		}()
		fn()
	}, ms)
}

func (h *host) ClearTimeout(t any) { h.env.loop.ClearTimeout(t) }

func (h *host) UnhandledRejection(reason any) { h.env.loop.UnhandledRejection(reason) }

// maxTasks is the oracle's limit on the tasks the virtual clock runs.
const maxTasks = 10000

// Run runs a case in the configuration cfg and returns its trace.
func Run(schema *Schema, c *Case, cfg *Config) (trace []string) {
	env := &Env{cfg: cfg, globals: map[string]any{}, promises: map[string]*casePromise{}, options: map[string]any{}, installed: map[string]any{},
		optionFns: map[any]any{}}
	env.loop = jsloop.NewVirtual(0)
	env.loop.MaxTasks = maxTasks
	env.loop.OnUnhandledRejection = func(r any) { env.rec("unhandledRejection " + env.encErr(r)) }
	if cfg.Setup != nil {
		cfg.Setup(c, env)
	}
	resetModules()
	env.dom = newDOM(schema, env.rec, func(v any) string { return env.enc(v, 0) }, env.encErr)
	preact.CurrentDocument = env.dom.doc
	preact.CurrentHost = &host{env}
	defer func() {
		preact.CurrentDocument = nil
		preact.CurrentHost = nil
	}()
	env.api = coreAPI(env)
	for k, f := range cfg.API {
		env.api[k] = f
	}
	env.values = []Value{{"Component", preact.ComponentClass}, {"Fragment", preact.Fragment}}
	env.values = append(env.values, cfg.Values...)

	env.setup(c)
	for _, s := range c.Steps {
		env.step(s)
	}
	env.runClock(-1)
	env.rec("end t=" + strconv.FormatInt(env.loop.Now(), 10))
	for _, n := range env.containers {
		env.rec("dom " + n.name + ": " + serialize(n.n))
	}
	return env.trace
}

func (env *Env) setup(c *Case) {
	domSpecs := c.DOM
	if domSpecs == nil {
		domSpecs = []any{[]any{"root", []any{"div", []any{[]any{"id", "root"}}}}}
	}
	for _, d := range domSpecs {
		pair := d.([]any)
		n := env.dom.Build(pair[1], nil)
		env.dom.insertBefore(env.dom.body, n, nil)
		env.containers = append(env.containers, namedNode{pair[0].(string), n})
	}
	for _, d := range c.Ctxs {
		pair := d.([]any)
		def, _ := pair[1].(map[string]any)
		var dv any = jsvalue.Undefined{}
		if x, ok := def["default"]; ok {
			dv = env.eval(x, nil)
		}
		ctx := preact.CreateContext(dv)
		if dn, ok := def["displayName"]; ok {
			ctx.DisplayName, _ = dn.(string)
		}
		env.ctxs = append(env.ctxs, namedCtx{pair[0].(string), ctx})
	}
	for _, def := range c.Promises {
		cp := &casePromise{}
		cp.p = jspromise.New(env.loop, func(resolve, reject func(any)) { cp.resolve, cp.reject = resolve, reject })
		env.promises[def["n"].(string)] = cp
	}
	for _, d := range c.Comps {
		pair := d.([]any)
		name := pair[0].(string)
		env.comps = append(env.comps, named{name, env.makeComp(name, pair[1].(map[string]any))})
	}
	if c.Spy != nil {
		env.installSpies(c.Spy)
	}
}

func (env *Env) container(name any) *Node {
	n := "root"
	if name != nil {
		s, ok := name.(string)
		if !ok {
			fail("bad container %v", name)
		}
		n = s
	}
	for _, c := range env.containers {
		if c.name == n {
			return c.n
		}
	}
	fail("unknown container %s", n)
	return nil
}

// step runs one step; an exception it throws is recorded.
func (env *Env) step(s map[string]any) {
	defer func() {
		if r := recover(); r != nil {
			if IsSpecError(r) {
				panic(r)
			}
			if msg, ok := r.(string); ok && strings.HasPrefix(msg, "jsloop: virtual loop ran more than") {
				r = &jsvalue.Error{Message: "virtual clock ran too many tasks"}
			}
			if _, ok := r.(runtime.Error); ok {
				env.rec("throws GoPanic(" + fmt.Sprint(r) + ")")
				return
			}
			env.rec("throws " + env.encErr(preact.Caught(r)))
		}
	}()
	E := func(x any) any { return env.eval(x, nil) }
	switch {
	case has(s, "render"):
		var args []any
		if r, ok := s["replace"]; ok {
			args = append(args, E(r))
		}
		preact.Render(E(s["render"]), env.container(s["into"]), args...)
	case has(s, "hydrate"):
		preact.Hydrate(E(s["hydrate"]), env.container(s["into"]))
	case has(s, "do"):
		E(s["do"])
	case has(s, "log"):
		env.rec("log " + label(s) + env.enc(E(s["log"]), 0))
	case has(s, "flush"):
		env.loop.RunMicrotasks()
	case has(s, "run"):
		env.runClock(-1)
	case has(s, "advance"):
		env.runClock(env.loop.Now() + int64(s["advance"].(float64)))
	case has(s, "dispatch"):
		target, ok := E(s["dispatch"]).(*Node)
		if !ok || target == nil {
			fail("dispatch to a value that is not a node")
		}
		init, _ := s["init"].(map[string]any)
		bubbles, cancelable := true, false
		var props [][2]any
		if init != nil {
			if b, ok := init["bubbles"].(bool); ok {
				bubbles = b
			}
			cancelable, _ = init["cancelable"].(bool)
			if ps, ok := init["props"].([]any); ok {
				for _, p := range ps {
					kv := p.([]any)
					props = append(props, [2]any{kv[0].(string), E(kv[1])})
				}
			}
		}
		env.dom.Dispatch(target, s["type"].(string), bubbles, cancelable, props)
	case has(s, "dom"):
		env.rec("dom " + s["dom"].(string) + ": " + serialize(env.container(s["dom"])))
	case has(s, "resolve"):
		cp := env.promise(s["resolve"])
		cp.resolve(env.optional(s, "v"))
	case has(s, "reject"):
		cp := env.promise(s["reject"])
		cp.reject(env.optional(s, "v"))
	case has(s, "vdump"):
		env.rec("vdump " + env.vdump(E(s["vdump"])))
	default:
		fail("bad step %v", s)
	}
}

// runClock runs the virtual clock: until no task is left (limit < 0) or through the tasks due by limit.
func (env *Env) runClock(limit int64) {
	if limit < 0 {
		env.loop.Run()
	} else {
		env.loop.RunUntil(limit)
	}
}

func (env *Env) optional(s map[string]any, k string) any {
	if x, ok := s[k]; ok {
		return env.eval(x, nil)
	}
	return jsvalue.Undefined{}
}

func (env *Env) promise(name any) *casePromise {
	n, _ := name.(string)
	cp, ok := env.promises[n]
	if !ok {
		fail("unknown promise %v", name)
	}
	return cp
}

func has(m map[string]any, k string) bool { _, ok := m[k]; return ok }

func label(s map[string]any) string {
	if l, ok := s["label"].(string); ok && l != "" {
		return l + " "
	}
	return ""
}

// --- scopes

type scope struct {
	vars   map[string]any
	parent *scope
}

func newScope(parent *scope) *scope { return &scope{vars: map[string]any{}, parent: parent} }

func (s *scope) lookup(n string) *scope {
	for x := s; x != nil; x = x.parent {
		if _, ok := x.vars[n]; ok {
			return x
		}
	}
	return nil
}

// --- functions written in the case language

// Fn is a function of the case language ({$: "fn"}): each evaluation makes a new one.
type Fn struct {
	env   *Env
	def   map[string]any
	scope *scope
	name  string
	props map[string]any // the properties preact sets on it
}

// JSTypeOf reports "function".
func (*Fn) JSTypeOf() string { return "function" }

// JSName is the function's name.
func (f *Fn) JSName() string { return f.name }

// CallJS calls the function with this undefined.
func (f *Fn) CallJS(args ...any) any { return f.CallThis(jsvalue.Undefined{}, args...) }

// Get reads a property of the function: its length (the parameters it declares), its name, and what preact set
// on it.
func (f *Fn) Get(name string) any {
	switch name {
	case "length":
		return float64(len(strList(f.def["ps"])))
	case "name":
		return f.name
	}
	return f.FuncProp(name)
}

// CallThis calls the function with this.
func (f *Fn) CallThis(this any, args ...any) any {
	s := newScope(f.scope)
	s.vars["this"] = this
	ps := strList(f.def["ps"])
	for i, p := range ps {
		s.vars[p] = argAt(args, i)
	}
	if rest, ok := f.def["rest"].(string); ok {
		var r []any
		if len(args) > len(ps) {
			r = args[len(ps):]
		}
		s.vars[rest] = jsvalue.NewArray(r...)
	}
	return f.env.runBody(f.def, s)
}

func argAt(args []any, i int) any {
	if i < len(args) {
		return args[i]
	}
	return jsvalue.Undefined{}
}

func strList(v any) []string {
	list, _ := v.([]any)
	out := make([]string, len(list))
	for i, x := range list {
		out[i] = x.(string)
	}
	return out
}

// call calls f with this and args, as JavaScript's f.apply(this, args).
func (env *Env) call(f any, this any, args []any) any {
	switch x := f.(type) {
	case *Fn:
		return x.CallThis(this, args...)
	case preact.ThisCaller:
		return x.CallThis(this, args...)
	case *preact.Func:
		return x.CallJS(args...)
	}
	if jsvalue.IsNullish(f) {
		panic(js.ReadError(f, "apply"))
	}
	if !js.IsFunction(f) {
		panic(&jsvalue.TypeError{Message: "f.apply is not a function"})
	}
	r, ok := jsvalue.Call(f, args...)
	if !ok {
		panic(&jsvalue.TypeError{Message: "f.apply is not a function"})
	}
	return r
}

// --- statements

type returned struct{ v any }

func (env *Env) runBody(def map[string]any, s *scope) any {
	if r := env.runStmts(def["body"], s); r != nil {
		return r.v
	}
	if ret, ok := def["ret"]; ok {
		return env.eval(ret, s)
	}
	return jsvalue.Undefined{}
}

func (env *Env) runStmts(stmts any, s *scope) *returned {
	list, ok := stmts.([]any)
	if !ok && stmts != nil {
		fail("bad statements %v", stmts)
	}
	for _, x := range list {
		st := x.(map[string]any)
		switch {
		case has(st, "let"):
			v := env.eval(st["v"], s)
			if names, ok := st["let"].([]any); ok {
				for i, n := range names {
					s.vars[n.(string)] = js.Get(v, strconv.Itoa(i))
				}
			} else {
				s.vars[st["let"].(string)] = v
			}
		case has(st, "set"):
			n := st["set"].(string)
			t := s.lookup(n)
			if t == nil {
				fail("unbound %s", n)
			}
			t.vars[n] = env.eval(st["v"], s)
		case has(st, "pset"):
			ps := st["pset"].([]any)
			o := env.eval(ps[0], s)
			k := env.key(ps[1], s)
			setProp(o, k, env.eval(st["v"], s))
		case has(st, "do"):
			env.eval(st["do"], s)
		case has(st, "log"):
			env.rec("log " + label(st) + env.enc(env.eval(st["log"], s), 0))
		case has(st, "if"):
			branch := st["else"]
			if js.Truthy(env.eval(st["if"], s)) {
				branch = st["then"]
			}
			if r := env.runStmts(branch, s); r != nil {
				return r
			}
		case has(st, "return"):
			return &returned{env.eval(st["return"], s)}
		case has(st, "throw"):
			preact.Throw(env.eval(st["throw"], s))
		case has(st, "try"):
			if r := env.runTry(st, s); r != nil {
				return r
			}
		default:
			fail("bad statement %v", st)
		}
	}
	return nil
}

func (env *Env) runTry(st map[string]any, s *scope) (out *returned) {
	var thrown any
	threw := false
	func() {
		defer func() {
			if r := recover(); r != nil {
				if IsSpecError(r) {
					panic(r)
				}
				thrown, threw = preact.Caught(r), true
			}
		}()
		out = env.runStmts(st["try"], s)
	}()
	if !threw {
		return out
	}
	name, _ := st["catch"].(string)
	if name == "" {
		name = "e"
	}
	s.vars[name] = thrown
	return env.runStmts(st["handle"], s)
}

// setProp is the assignment o[k] = v.
func setProp(o any, k string, v any) {
	switch x := o.(type) {
	case *jsvalue.Array:
		if i, ok := jsvalue.ArrayIndex(k); ok {
			x.SetAt(int(i), v)
			return
		}
	}
	js.Set(o, k, v)
}

// key evaluates a property key: a string is itself, anything else an expression converted with ToString.
func (env *Env) key(k any, s *scope) string {
	if str, ok := k.(string); ok {
		return str
	}
	return jsvalue.String(env.eval(k, s))
}

// --- expressions

func (env *Env) eval(e any, s *scope) any {
	switch x := e.(type) {
	case nil:
		return nil
	case string, bool, float64:
		return x
	case []any:
		out := make([]any, len(x))
		for i, it := range x {
			out[i] = env.eval(it, s)
		}
		return out
	case map[string]any:
		return env.evalObj(x, s)
	}
	fail("bad expression %v", e)
	return nil
}

func (env *Env) evalObj(e map[string]any, s *scope) any {
	E := func(x any) any { return env.eval(x, s) }
	switch e["$"] {
	case "undef":
		return jsvalue.Undefined{}
	case "num":
		return jsvalue.StringToNumber(e["v"].(string))
	case "big":
		n, ok := new(big.Int).SetString(e["v"].(string), 10)
		if !ok {
			fail("bad bigint %v", e["v"])
		}
		return n
	case "sym":
		return jsvalue.NewSymbol(e["d"].(string))
	case "symfor":
		return jsvalue.SymbolFor(e["k"].(string))
	case "obj":
		o := &jsvalue.Object{}
		if ps, ok := e["p"].([]any); ok {
			for _, p := range ps {
				kv := p.([]any)
				js.Set(o, kv[0].(string), E(kv[1]))
			}
		}
		return o
	case "arr":
		items, _ := e["items"].([]any)
		out := make([]any, len(items))
		for i, it := range items {
			out[i] = E(it)
		}
		return jsvalue.NewArray(out...)
	case "h":
		var t any
		if str, ok := e["t"].(string); ok {
			t = str
		} else {
			t = E(e["t"])
		}
		var p any
		if pe, ok := e["p"]; ok && pe != nil {
			p = E(pe)
		}
		var children []any
		if cs, ok := e["c"].([]any); ok {
			for _, c := range cs {
				children = append(children, E(c))
			}
		}
		return preact.CreateElement(t, p, children...)
	case "comp":
		n := e["n"].(string)
		for _, c := range env.comps {
			if c.name == n {
				return c.v
			}
		}
		fail("unknown component %s", n)
	case "frag":
		return preact.Fragment
	case "ctx":
		return env.ctx(e["n"])
	case "consumer":
		return env.ctx(e["n"]).Consumer
	case "value":
		n := e["n"].(string)
		for _, v := range env.values {
			if v.Name == n {
				return v.Value
			}
		}
		fail("unknown value %s", n)
	case "var":
		n := e["n"].(string)
		t := s.lookup(n)
		if t == nil {
			fail("unbound %s", n)
		}
		return t.vars[n]
	case "this":
		if t := s.lookup("this"); t != nil {
			return t.vars["this"]
		}
		return jsvalue.Undefined{}
	case "get":
		o := E(e["o"])
		return getProp(o, env.key(e["k"], s))
	case "has":
		o := E(e["o"])
		return js.Has(o, env.key(e["k"], s))
	case "call":
		f := E(e["f"])
		return env.call(f, jsvalue.Undefined{}, env.args(e["a"], s))
	case "mcall":
		o := E(e["o"])
		m := e["m"].(string)
		args := env.args(e["a"], s)
		return env.call(getProp(o, m), o, args)
	case "api":
		args := env.args(e["a"], s)
		f, ok := env.api[e["f"].(string)]
		if !ok {
			fail("unknown api %s in configuration %s", e["f"], env.cfg.Name)
		}
		return f(args...)
	case "fn":
		name, _ := e["name"].(string)
		return &Fn{env: env, def: e, scope: s, name: name}
	case "add":
		return add(E(e["a"]), E(e["b"]))
	case "sub":
		return jsvalue.ToNumber(E(e["a"])) - jsvalue.ToNumber(E(e["b"]))
	case "mul":
		return jsvalue.ToNumber(E(e["a"])) * jsvalue.ToNumber(E(e["b"]))
	case "eq":
		return js.Same(E(e["a"]), E(e["b"]))
	case "ne":
		return !js.Same(E(e["a"]), E(e["b"]))
	case "leq":
		return js.Loose(E(e["a"]), E(e["b"]))
	case "lt":
		return less(E(e["a"]), E(e["b"]))
	case "gt":
		a := E(e["a"])
		return less(E(e["b"]), a)
	case "not":
		return !js.Truthy(E(e["v"]))
	case "and":
		a := E(e["a"])
		if !js.Truthy(a) {
			return a
		}
		return E(e["b"])
	case "or":
		a := E(e["a"])
		if js.Truthy(a) {
			return a
		}
		return E(e["b"])
	case "cond":
		if js.Truthy(E(e["c"])) {
			return E(e["t"])
		}
		return E(e["f"])
	case "typeof":
		return js.TypeOf(E(e["v"]))
	case "str":
		return jsvalue.String(E(e["v"]))
	case "cat":
		var acc any = ""
		for _, x := range e["a"].([]any) {
			acc = add(acc, E(x))
		}
		return acc
	case "len":
		return getProp(E(e["v"]), "length")
	case "map":
		a := E(e["a"])
		f := E(e["f"])
		items := jsvalue.Items(a)
		out := make([]any, len(items))
		for i, it := range items {
			out[i] = env.call(f, jsvalue.Undefined{}, []any{it, float64(i)})
		}
		return jsvalue.NewArray(out...)
	case "g":
		if v, ok := env.globals[e["n"].(string)]; ok {
			return v
		}
		return jsvalue.Undefined{}
	case "gset":
		v := E(e["v"])
		env.globals[e["n"].(string)] = v
		return v
	case "promise":
		return env.promise(e["n"]).p
	case "error":
		return &jsvalue.Error{Message: env.message(e["m"], s)}
	case "typeerror":
		return &jsvalue.TypeError{Message: env.message(e["m"], s)}
	case "node":
		var n any = env.container(e["c"])
		for _, i := range asList(e["path"]) {
			n = js.Get(js.Get(n, "childNodes"), jsnum.String(i.(float64)))
		}
		return n
	case "container":
		return env.container(e["n"])
	case "doc":
		return env.dom.doc
	case "byid":
		if n := Find(env.dom.body, e["id"].(string)); n != nil {
			return n
		}
		return nil
	case "log":
		v := E(e["v"])
		env.rec("log " + label(e) + env.enc(v, 0))
		return v
	case "seq":
		var v any = jsvalue.Undefined{}
		for _, x := range e["a"].([]any) {
			v = E(x)
		}
		return v
	case "vdump":
		return env.vdump(E(e["v"]))
	}
	fail("bad expression %v", e)
	return nil
}

// message is an error message: a string as written, otherwise the value of an expression (new Error(value)).
func (env *Env) message(m any, s *scope) string {
	if str, ok := m.(string); ok {
		return str
	}
	v := env.eval(m, s)
	if jsvalue.IsUndefined(v) {
		return ""
	}
	return jsvalue.ToString(v)
}

func asList(v any) []any { l, _ := v.([]any); return l }

func (env *Env) args(a any, s *scope) []any {
	list := asList(a)
	out := make([]any, len(list))
	for i, x := range list {
		out[i] = env.eval(x, s)
	}
	return out
}

func (env *Env) ctx(name any) *preact.Context {
	n, _ := name.(string)
	for _, c := range env.ctxs {
		if c.name == n {
			return c.ctx
		}
	}
	fail("unknown context %v", name)
	return nil
}

// getProp is o[k] for the values cases meet.
func getProp(o any, k string) any {
	switch x := o.(type) {
	case *preact.VNode, *preact.Component:
		return preact.GetProp(o, k)
	case *preact.Func, *preact.Class, *preact.Context:
		if k == "Provider" {
			if c, ok := o.(*preact.Context); ok {
				return c.Provider
			}
		}
		if k == "Consumer" {
			if c, ok := o.(*preact.Context); ok {
				return c.Consumer
			}
		}
		return preact.PropOfType(o, k)
	case *jspromise.Promise:
		if k == "then" {
			return preact.ThenOf(x)
		}
		return jsvalue.Undefined{}
	case []preact.Node:
		items := make([]any, len(x))
		for i, n := range x {
			items[i] = n
		}
		return js.Get(items, k)
	}
	return js.Get(o, k)
}

// add is a + b.
func add(a, b any) any {
	pa, pb := toPrimitive(a), toPrimitive(b)
	_, sa := pa.(string)
	_, sb := pb.(string)
	if sa || sb {
		return jsvalue.ToString(pa) + jsvalue.ToString(pb)
	}
	if ba, ok := pa.(*big.Int); ok {
		if bb, ok := pb.(*big.Int); ok {
			return new(big.Int).Add(ba, bb)
		}
		panic(&jsvalue.TypeError{Message: "Cannot mix BigInt and other types, use explicit conversions"})
	}
	return jsvalue.ToNumber(pa) + jsvalue.ToNumber(pb)
}

// toPrimitive is ToPrimitive for + (an object becomes its string form).
func toPrimitive(v any) any {
	switch v.(type) {
	case string, bool, float64, jsvalue.Undefined, nil, *big.Int, jsvalue.Symbol:
		return v
	}
	if jsvalue.IsNumber(v) || jsvalue.IsNull(v) {
		return v
	}
	return jsvalue.ToString(v)
}

// less is a < b.
func less(a, b any) bool {
	pa, pb := toPrimitive(a), toPrimitive(b)
	if sa, ok := pa.(string); ok {
		if sb, ok := pb.(string); ok {
			return lessUTF16(sa, sb)
		}
	}
	x, y := jsvalue.ToNumber(pa), jsvalue.ToNumber(pb)
	return x < y
}

func lessUTF16(a, b string) bool {
	ua, ub := utf16Units(a), utf16Units(b)
	for i := 0; i < len(ua) && i < len(ub); i++ {
		if ua[i] != ub[i] {
			return ua[i] < ub[i]
		}
	}
	return len(ua) < len(ub)
}

func utf16Units(s string) []uint16 {
	var out []uint16
	for _, r := range s {
		if r > 0xFFFF {
			r -= 0x10000
			out = append(out, uint16(0xD800+(r>>10)), uint16(0xDC00+(r&0x3FF)))
		} else {
			out = append(out, uint16(r))
		}
	}
	return out
}

// --- components

// compFn is a case's function component: the function preact calls (with the instance as this).
type compFn struct {
	env  *Env
	name string
	def  map[string]any
}

func (c *compFn) CallThis(this any, args ...any) any {
	env := c.env
	props, context := argAt(args, 0), argAt(args, 1)
	if q, _ := c.def["quiet"].(bool); !q {
		env.rec("render " + c.name + " " + env.encProps(props))
	}
	s := newScope(nil)
	s.vars["this"], s.vars["props"], s.vars["context"] = this, props, context
	return env.runBody(c.def, s)
}

func (env *Env) makeComp(name string, def map[string]any) any {
	switch def["kind"] {
	case "fn":
		fname := name
		if n, ok := def["name"].(string); ok {
			fname = n
		}
		f := &preact.Func{Name: fname, Fn: &compFn{env, name, def}}
		if dn, ok := def["displayName"].(string); ok {
			f.DisplayName = dn
		}
		if dp, ok := def["defaultProps"]; ok {
			f.DefaultProps = env.eval(dp, nil)
		}
		if ct, ok := def["contextType"]; ok {
			f.ContextType = env.ctx(ct)
		}
		if pt, ok := def["propTypes"]; ok {
			f.PropTypes, _ = env.eval(pt, nil).(*jsvalue.Object)
		}
		return f
	case "class":
		return env.makeClass(name, def)
	case "expr":
		return env.eval(def["v"], nil)
	}
	fail("bad component kind %v", def["kind"])
	return nil
}

func (env *Env) makeClass(name string, def map[string]any) *preact.Class {
	cls := &preact.Class{Name: name}
	if n, ok := def["name"].(string); ok {
		cls.Name = n
	}
	switch ext, _ := def["extends"].(string); ext {
	case "", "Component":
	case "PureComponent":
		for _, v := range env.values {
			if v.Name == "PureComponent" {
				cls.Extends, _ = v.Value.(*preact.Class)
			}
		}
		if cls.Extends == nil {
			fail("PureComponent is not in configuration %s", env.cfg.Name)
		}
	default:
		for _, c := range env.comps {
			if c.name == ext {
				cls.Extends, _ = c.v.(*preact.Class)
			}
		}
		if cls.Extends == nil {
			fail("unknown class %s", ext)
		}
	}
	quiet, _ := def["quiet"].(bool)
	methods := asList(def["methods"])
	cls.Construct = func(this *preact.Component, props, context any) {
		for _, m := range methods {
			pair := m.([]any)
			env.installMethod(this, name, pair[0].(string), pair[1].(map[string]any), quiet)
		}
		if !quiet {
			env.rec("new " + name + " " + env.encProps(props))
		}
		if ctor, ok := def["ctor"]; ok {
			s := newScope(nil)
			s.vars["this"], s.vars["props"], s.vars["context"] = this, props, context
			env.runStmts(ctor, s)
		}
	}
	st, _ := def["statics"].(map[string]any)
	if dn, ok := st["displayName"].(string); ok {
		cls.DisplayName = dn
	}
	if dp, ok := st["defaultProps"]; ok {
		cls.DefaultProps = env.eval(dp, nil)
	}
	if ct, ok := st["contextType"]; ok {
		cls.ContextType = env.ctx(ct)
	}
	if pt, ok := st["propTypes"]; ok {
		cls.PropTypes, _ = env.eval(pt, nil).(*jsvalue.Object)
	}
	if g, ok := st["getDerivedStateFromProps"]; ok {
		f := env.eval(g, nil)
		cls.GetDerivedStateFromProps = func(props, state any) any {
			env.rec(name + ".getDerivedStateFromProps(" + env.encArgs(props, state) + ")")
			return env.call(f, jsvalue.Undefined{}, []any{props, state})
		}
	}
	if g, ok := st["getDerivedStateFromError"]; ok {
		f := env.eval(g, nil)
		cls.GetDerivedStateFromError = func(err any) any {
			env.rec(name + ".getDerivedStateFromError(" + env.encArgs(err) + ")")
			return env.call(f, jsvalue.Undefined{}, []any{err})
		}
	}
	return cls
}

// method is a class method of a case, as a function called with an instance as this.
type method struct {
	env         *Env
	class, name string
	body        map[string]any
	quiet       bool
	this        *preact.Component
}

func (m *method) JSTypeOf() string { return "function" }

func (m *method) CallJS(args ...any) any { return m.CallThis(m.this, args...) }

func (m *method) CallThis(this any, args ...any) any {
	env := m.env
	if !m.quiet {
		env.rec(m.class + "." + m.name + "(" + env.encArgs(args...) + ")")
	}
	s := newScope(nil)
	s.vars["this"] = this
	for i, p := range strList(m.body["ps"]) {
		s.vars[p] = argAt(args, i)
	}
	return env.runBody(m.body, s)
}

// installMethod puts a method on an instance (JavaScript has it on the class's prototype).
func (env *Env) installMethod(this *preact.Component, class, name string, body map[string]any, classQuiet bool) {
	q, _ := body["quiet"].(bool)
	m := &method{env: env, class: class, name: name, body: body, quiet: classQuiet || q, this: this}
	call := func(args ...any) any { return m.CallThis(this, args...) }
	switch name {
	case "render":
		this.Render = func(props, state, context any) any { return call(props, state, context) }
	case "getChildContext":
		this.GetChildContext = func() any { return call() }
	case "componentWillMount":
		this.ComponentWillMount = func() { call() }
	case "UNSAFE_componentWillMount":
		this.UNSAFE_ComponentWillMount = func() { call() }
	case "componentDidMount":
		this.ComponentDidMount = func() { call() }
	case "componentWillUnmount":
		this.ComponentWillUnmount = func() { call() }
	case "componentWillReceiveProps":
		this.ComponentWillReceiveProps = func(p, c any) { call(p, c) }
	case "UNSAFE_componentWillReceiveProps":
		this.UNSAFE_ComponentWillReceiveProps = func(p, c any) { call(p, c) }
	case "shouldComponentUpdate":
		this.ShouldComponentUpdate = func(p, s, c any) any { return call(p, s, c) }
	case "componentWillUpdate":
		this.ComponentWillUpdate = func(p, s, c any) { call(p, s, c) }
	case "UNSAFE_componentWillUpdate":
		this.UNSAFE_ComponentWillUpdate = func(p, s, c any) { call(p, s, c) }
	case "getSnapshotBeforeUpdate":
		this.GetSnapshotBeforeUpdate = func(p, s any) any { return call(p, s) }
	case "componentDidUpdate":
		this.ComponentDidUpdate = func(p, s, snap any) { call(p, s, snap) }
	case "componentDidCatch":
		this.ComponentDidCatch = func(err, info any) { call(err, info) }
	default:
		if this.Own == nil {
			this.Own = map[string]any{}
		}
		this.Own[name] = m
	}
}

// --- spies on preact's options

func (env *Env) installSpies(names []string) {
	o := preact.Options
	for _, name := range names {
		switch name {
		case "vnode", "diff", "render", "diffed", "unmount":
			var slot *func(*preact.VNode)
			switch name {
			case "vnode":
				slot = &o.Vnode
			case "diff":
				slot = &o.Diff
			case "render":
				slot = &o.Render
			case "diffed":
				slot = &o.Diffed
			default:
				slot = &o.Unmount
			}
			old, name := *slot, name
			*slot = func(v *preact.VNode) {
				env.rec("opt." + name + " " + env.encShort(v))
				if old != nil {
					old(v)
				}
			}
		case "commit":
			old := o.Commit
			o.Commit = func(root *preact.VNode, queue []*preact.Component) {
				parts := make([]string, len(queue))
				for i, c := range queue {
					parts[i] = env.enc(c, 0)
				}
				env.rec("opt.commit " + env.encShort(root) + " [" + strings.Join(parts, ",") + "]")
				if old != nil {
					old(root, queue)
				}
			}
		case "root":
			old := o.Root
			o.Root = func(v any, parent preact.Node) {
				env.rec("opt.root " + env.encShort(v) + " " + env.enc(nodeValue(parent), 0))
				if old != nil {
					old(v, parent)
				}
			}
		case "hook":
			old := o.Hook
			o.Hook = func(c *preact.Component, index, kind int) {
				env.rec("opt.hook " + env.enc(c, 0) + " " + strconv.Itoa(index) + " " + strconv.Itoa(kind))
				if old != nil {
					old(c, index, kind)
				}
			}
		case "catchError":
			old := o.CatchError
			o.CatchError = func(err any, v, oldV *preact.VNode, info any) {
				env.rec("opt.catchError " + env.encErr(err) + " " + env.encShort(v))
				old(err, v, oldV, info)
			}
		case "event":
			old := o.Event
			o.Event = func(e any) any {
				env.rec("opt.event " + jsvalue.ToString(js.Get(e, "type")))
				if old != nil {
					return old(e)
				}
				return e
			}
		case "hydrationMismatch":
			old := o.HydrationMismatch
			o.HydrationMismatch = func(v *preact.VNode, excess []preact.Node) {
				parts := make([]string, len(excess))
				for i, n := range excess {
					parts[i] = env.enc(nodeValue(n), 0)
				}
				env.rec("opt.hydrationMismatch " + env.encShort(v) + " [" + strings.Join(parts, ",") + "]")
				if old != nil {
					old(v, excess)
				}
			}
		case "useDebugValue":
			old := o.UseDebugValue
			o.UseDebugValue = func(v any) {
				env.rec("opt.useDebugValue " + env.enc(v, 0))
				if old != nil {
					old(v)
				}
			}
		default:
			fail("unknown spy %s", name)
		}
	}
}

// nodeValue is a DOM node as a value (null for a nil node).
func nodeValue(n preact.Node) any {
	if n == nil || jsvalue.IsNull(n) {
		return nil
	}
	return n
}

// --- the core API

func coreAPI(env *Env) map[string]Func {
	return map[string]Func{
		"h":             func(a ...any) any { return createElement(a) },
		"createElement": func(a ...any) any { return createElement(a) },
		"cloneElement": func(a ...any) any {
			if len(a) <= 2 {
				return preact.CloneElement(argAt(a, 0), argAt(a, 1))
			}
			return preact.CloneElement(a[0], a[1], a[2:]...)
		},
		"createRef":      func(a ...any) any { return preact.CreateRef() },
		"isValidElement": func(a ...any) any { return preact.IsValidElement(argAt(a, 0)) },
		"toChildArray":   func(a ...any) any { return jsvalue.NewArray(preact.ToChildArray(argAt(a, 0))...) },
		"createContext":  func(a ...any) any { return preact.CreateContext(argAt(a, 0)) },
		"render": func(a ...any) any {
			parent, _ := argAt(a, 1).(preact.Node)
			if len(a) > 2 {
				preact.Render(a[0], parent, a[2])
			} else {
				preact.Render(argAt(a, 0), parent)
			}
			return jsvalue.Undefined{}
		},
		"hydrate": func(a ...any) any {
			parent, _ := argAt(a, 1).(preact.Node)
			preact.Hydrate(argAt(a, 0), parent)
			return jsvalue.Undefined{}
		},
		"setOption": func(a ...any) any {
			env.setOption(jsvalue.ToString(argAt(a, 0)), argAt(a, 1))
			return jsvalue.Undefined{}
		},
		"getOption": func(a ...any) any { return env.getOption(jsvalue.ToString(argAt(a, 0))) },
		"vdump":     func(a ...any) any { return env.vdump(argAt(a, 0)) },
	}
}

// createElement is createElement(...args): with one argument, props are undefined and there are no children.
func createElement(a []any) any {
	switch len(a) {
	case 0:
		return preact.CreateElement(jsvalue.Undefined{}, jsvalue.Undefined{})
	case 1:
		return preact.CreateElement(a[0], jsvalue.Undefined{})
	}
	return preact.CreateElement(a[0], a[1], a[2:]...)
}

// setOption is options[name] = value for a case's value (a function, or undefined to remove the option).
func (env *Env) setOption(name string, value any) {
	o := preact.Options
	env.options[name] = value
	none := jsvalue.IsNullish(value)
	// preact reads _diff, _render and diffed into a variable and calls that; the other options it calls as
	// methods of the options object (as it does the two schedulers, through `(prevDebounce || defer)(process)`,
	// without one).
	var this any = o
	switch name {
	case "diff", "render", "diffed", "debounceRendering", "requestAnimationFrame":
		this = jsvalue.Undefined{}
	}
	call := func(args ...any) any { return env.call(value, this, args) }
	vnodeFn := func() func(*preact.VNode) {
		if none {
			return nil
		}
		return func(v *preact.VNode) { call(v) }
	}
	switch name {
	case "vnode":
		o.Vnode = vnodeFn()
	case "diff":
		o.Diff = vnodeFn()
	case "render":
		o.Render = vnodeFn()
	case "diffed":
		o.Diffed = vnodeFn()
	case "unmount":
		o.Unmount = vnodeFn()
	case "event":
		o.Event = nil
		if !none {
			o.Event = func(e any) any { return call(e) }
		}
	case "addHookName":
		o.AddHookName = nil
		if !none {
			o.AddHookName = func(name any) { call(name) }
		}
	case "attr":
		o.Attr = nil
		if !none {
			o.Attr = func(name string, v any) any { return call(name, v) }
		}
	case "catchError":
		o.CatchError = nil
		if !none {
			o.CatchError = func(err any, v, oldV *preact.VNode, info any) {
				call(err, vnodeArg(v), vnodeArg(oldV), info)
			}
		}
	case "commit":
		o.Commit = nil
		if !none {
			o.Commit = func(root *preact.VNode, queue []*preact.Component) {
				items := make([]any, len(queue))
				for i, c := range queue {
					items[i] = c
				}
				call(vnodeArg(root), jsvalue.NewArray(items...))
			}
		}
	case "root":
		o.Root = nil
		if !none {
			o.Root = func(v any, parent preact.Node) { call(v, nodeValue(parent)) }
		}
	case "skipEffects":
		o.SkipEffects = js.Truthy(value)
	case "debounceRendering", "requestAnimationFrame":
		var f func(cb func())
		if !none {
			if prev, ok := env.optionFns[value]; ok {
				f = prev.(func(cb func()))
			} else {
				f = func(cb func()) { call(cb) }
				env.optionFns[value] = f
			}
		}
		if name == "debounceRendering" {
			o.DebounceRendering = f
		} else {
			o.RequestAnimationFrame = f
		}
	default:
		fail("setOption: unsupported option %s", name)
	}
	env.installed[name] = env.currentOption(name)
}

// vnodeArg is a vnode as an argument of a case's function (undefined for none: preact passes no old vnode from
// commitRoot, applyRef and unmount).
func vnodeArg(v *preact.VNode) any {
	if v == nil {
		return jsvalue.Undefined{}
	}
	return v
}

// getOption is options[name]: the case's own value while the option is still the one setOption installed.
func (env *Env) getOption(name string) any {
	cur := env.currentOption(name)
	if v, ok := env.options[name]; ok && js.Same(cur, env.installed[name]) {
		return v
	}
	return cur
}

// currentOption is the option preact has now, as a value.
func (env *Env) currentOption(name string) any {
	o := preact.Options
	fnOrUndef := func(isNil bool, f any) any {
		if isNil {
			return jsvalue.Undefined{}
		}
		return f
	}
	switch name {
	case "vnode":
		return fnOrUndef(o.Vnode == nil, o.Vnode)
	case "diff":
		return fnOrUndef(o.Diff == nil, o.Diff)
	case "render":
		return fnOrUndef(o.Render == nil, o.Render)
	case "diffed":
		return fnOrUndef(o.Diffed == nil, o.Diffed)
	case "unmount":
		return fnOrUndef(o.Unmount == nil, o.Unmount)
	case "commit":
		return fnOrUndef(o.Commit == nil, o.Commit)
	case "root":
		return fnOrUndef(o.Root == nil, o.Root)
	case "hook":
		return fnOrUndef(o.Hook == nil, o.Hook)
	case "catchError":
		return fnOrUndef(o.CatchError == nil, o.CatchError)
	case "event":
		return fnOrUndef(o.Event == nil, o.Event)
	case "debounceRendering":
		return fnOrUndef(o.DebounceRendering == nil, o.DebounceRendering)
	case "requestAnimationFrame":
		return fnOrUndef(o.RequestAnimationFrame == nil, o.RequestAnimationFrame)
	case "useDebugValue":
		return fnOrUndef(o.UseDebugValue == nil, o.UseDebugValue)
	case "hydrationMismatch":
		return fnOrUndef(o.HydrationMismatch == nil, o.HydrationMismatch)
	case "attr":
		return fnOrUndef(o.Attr == nil, o.Attr)
	case "addHookName":
		return fnOrUndef(o.AddHookName == nil, o.AddHookName)
	case "skipEffects":
		return o.SkipEffects
	}
	fail("getOption: unsupported option %s", name)
	return nil
}

// --- encoding

func (env *Env) encArgs(args ...any) string {
	parts := make([]string, len(args))
	for i, a := range args {
		parts[i] = env.enc(a, 0)
	}
	return strings.Join(parts, ", ")
}

// funcName is fn.displayName || fn.name for a function value.
func (env *Env) funcName(t any) string {
	switch x := t.(type) {
	case *preact.Func:
		if x.DisplayName != "" {
			return x.DisplayName
		}
		return x.Name
	case *preact.Class:
		if d := x.DisplayNameOf(); d != "" {
			return d
		}
		return x.Name
	case *preact.Context:
		if x.DisplayName != "" {
			return x.DisplayName
		}
		return "l"
	case *Fn:
		return x.name
	case *method:
		return x.name
	}
	if n, ok := t.(interface{ JSName() string }); ok {
		return n.JSName()
	}
	if n, ok := env.cfg.Names[js.Identity(t)]; ok {
		return n
	}
	return ""
}

// typeName names a vnode type.
func (env *Env) typeName(t any) string {
	if s, ok := t.(string); ok {
		return jsvalue.JSONQuote(s)
	}
	if jsvalue.IsUndefined(t) {
		return "undefined"
	}
	if jsvalue.IsNull(t) {
		return "#text"
	}
	if js.Same(t, preact.Fragment) {
		return "Fragment"
	}
	for _, c := range env.ctxs {
		if js.Same(t, c.ctx) {
			return "Provider:" + c.name
		}
		if js.Same(t, c.ctx.Consumer) {
			return "Consumer:" + c.name
		}
	}
	for _, c := range env.comps {
		if js.Same(t, c.v) {
			return c.name
		}
	}
	for _, v := range env.values {
		if js.IsFunction(v.Value) && js.Same(t, v.Value) {
			return v.Name
		}
	}
	if js.IsFunction(t) {
		return "fn:" + env.funcName(t)
	}
	return env.enc(t, 0)
}

func (env *Env) encShort(v any) string {
	vn, ok := v.(*preact.VNode)
	if !ok || vn == nil || vn.Foreign() != nil {
		return env.enc(v, 0)
	}
	s := env.typeName(vn.Type)
	if !jsvalue.IsNullish(vn.Key) {
		s += "#" + env.enc(vn.Key, 0)
	}
	return s
}

func (env *Env) encProps(p any) string {
	if !js.IsObject(p) || js.IsFunction(p) {
		return env.enc(p, 0)
	}
	keys := js.ForIn(p)
	parts := make([]string, len(keys))
	for i, k := range keys {
		parts[i] = jsvalue.JSONQuote(k) + ":" + env.enc(js.Get(p, k), 0)
	}
	return "{" + strings.Join(parts, ",") + "}"
}

func (env *Env) encV(v *preact.VNode) string {
	s := "V(" + env.typeName(v.Type)
	if !jsvalue.IsUndefined(v.Key) {
		s += " key=" + env.enc(v.Key, 0)
	}
	if !jsvalue.IsUndefined(v.Ref) {
		s += " ref=" + env.enc(v.Ref, 0)
	}
	return s + " " + env.encProps(v.Props) + ")"
}

// encErr encodes a thrown value.
func (env *Env) encErr(e any) string {
	switch x := e.(type) {
	case *DOMException:
		return "DOMException(" + x.Name + ": " + x.Message + ")"
	case *jsvalue.Error:
		return "Error(" + x.Message + ")"
	case *jsvalue.TypeError:
		return "TypeError(" + x.Message + ")"
	case *jsvalue.RangeError:
		return "RangeError(" + x.Message + ")"
	case *preact.ReferenceError:
		return "ReferenceError(" + x.Message + ")"
	case runtime.Error:
		return "GoPanic(" + x.Error() + ")"
	}
	if s, ok := e.(string); ok && strings.HasPrefix(s, "preact:") {
		return "GoPanic(" + s + ")"
	}
	return "thrown " + env.enc(e, 0)
}

func numString(f float64) string {
	if f == 0 && math.Signbit(f) {
		return "-0"
	}
	return jsnum.String(f)
}

// enc encodes a value for the trace.
func (env *Env) enc(v any, depth int) string {
	if depth > 12 {
		return "..."
	}
	switch x := v.(type) {
	case jsvalue.Undefined:
		return "undefined"
	case nil:
		return "null"
	case string:
		return jsvalue.JSONQuote(x)
	case bool:
		return strconv.FormatBool(x)
	case *big.Int:
		if x != nil {
			return x.String() + "n"
		}
	case jsvalue.Symbol:
		return x.String()
	case *Node:
		if x != nil {
			return ref(x)
		}
	case *Event:
		if x != nil {
			return "Event(" + x.typ + ")"
		}
	case *Document:
		return "object"
	}
	if jsvalue.IsNumber(v) {
		return numString(jsvalue.Float(v))
	}
	if jsvalue.IsNull(v) {
		return "null"
	}
	if js.IsFunction(v) {
		return env.typeName(v)
	}
	if jsvalue.IsArray(v) {
		items := jsvalue.Items(v)
		parts := make([]string, len(items))
		for i, it := range items {
			parts[i] = env.enc(it, depth+1)
		}
		return "[" + strings.Join(parts, ",") + "]"
	}
	switch x := v.(type) {
	case *preact.VNode:
		if f := x.Foreign(); f != nil {
			return env.enc(f, depth)
		}
		if !x.Has("type") {
			return "{}" // EMPTY_OBJ, the old vnode of a mount
		}
		return env.encV(x)
	case *DOMException, *jsvalue.Error, *jsvalue.TypeError, *jsvalue.RangeError, *preact.ReferenceError:
		return env.encErr(v)
	case *jspromise.Promise:
		return "Promise"
	case *preact.Component:
		t := x.Constructor
		if js.Same(t, preact.ComponentClass) && x.VNode != nil {
			t = x.VNode.Type
		}
		return "C(" + env.typeName(t) + ")"
	case *jsvalue.Object, *preact.Ref, *preact.Listeners:
		keys := js.ForIn(v)
		parts := make([]string, len(keys))
		for i, k := range keys {
			parts[i] = jsvalue.JSONQuote(k) + ":" + env.enc(js.Get(v, k), depth+1)
		}
		return "{" + strings.Join(parts, ",") + "}"
	}
	return "object"
}

// vdump renders a vnode with preact's internal fields.
func (env *Env) vdump(v any) string {
	vn, ok := v.(*preact.VNode)
	if !ok || vn == nil || vn.Foreign() != nil {
		return env.enc(v, 0)
	}
	var kids string
	switch k := vn.Get("__k").(type) {
	case nil:
		kids = "null"
	case jsvalue.Undefined:
		kids = "undefined"
	case []any:
		parts := make([]string, len(k))
		for i, c := range k {
			if js.Truthy(c) {
				parts[i] = env.vdump(c)
			} else {
				parts[i] = "null"
			}
		}
		kids = "[" + strings.Join(parts, ",") + "]"
	}
	return "{" + env.encV(vn) + " depth=" + env.enc(vn.Get("__b"), 0) + " index=" + env.enc(vn.Get("__i"), 0) +
		" flags=" + env.enc(vn.Get("__u"), 0) + " original=" + env.enc(vn.Get("__v"), 0) + " dom=" +
		env.enc(vn.Get("__e"), 0) + " children=" + kids + "}"
}

// Diff returns the first line where got and want differ, with its index, or -1.
func Diff(got, want []string) (int, string) {
	n := len(got)
	if len(want) > n {
		n = len(want)
	}
	for i := 0; i < n; i++ {
		var g, w string = "<missing>", "<missing>"
		if i < len(got) {
			g = got[i]
		}
		if i < len(want) {
			w = want[i]
		}
		if g != w {
			return i, fmt.Sprintf("line %d:\n  got  %s\n  want %s", i, g, w)
		}
	}
	return -1, ""
}

// SortedNames lists a map's keys in order (for stable reports).
func SortedNames(m map[string]bool) []string {
	out := make([]string, 0, len(m))
	for k := range m {
		out = append(out, k)
	}
	sort.Strings(out)
	return out
}

// FuncProp reads a property preact keeps on the function (see preact.FuncProps).
func (f *Fn) FuncProp(name string) any {
	if v, ok := f.props[name]; ok {
		return v
	}
	return jsvalue.Undefined{}
}

// SetFuncProp sets a property on the function.
func (f *Fn) SetFuncProp(name string, value any) {
	if f.props == nil {
		f.props = map[string]any{}
	}
	f.props[name] = value
}
