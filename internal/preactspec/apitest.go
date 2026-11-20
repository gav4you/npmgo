package preactspec

import (
	"path/filepath"
	"testing"

	"github.com/gav4you/npmgo/internal/jsloop"
	"github.com/gav4you/npmgo/pkgs/preact"
)

// TestEnv is the environment of a test of the preact packages' Go API: the fake document of the parity cases
// with a <div id="root"> in its body, a virtual clock as preact's host, and the trace of what the DOM records.
// The parity tests drive the same DOM through the case language; these tests call the Go API directly, with
// plain Go funcs, which the case language's functions cannot stand for (preact keeps the properties it sets on
// functions in side tables for them).
type TestEnv struct {
	env  *Env
	root *Node
}

// NewTestEnv puts the module state of the linked preact packages back (as a parity case starts), and installs a
// fresh document and host; root is the path of the repository's root from the test's directory. The test calls
// Close when it is done.
func NewTestEnv(tb testing.TB, root string) *TestEnv {
	tb.Helper()
	schema, err := LoadSchema(filepath.Join(root, "parity", "preact", "dom.json"))
	if err != nil {
		tb.Fatal(err)
	}
	env := &Env{cfg: &Config{Name: "api"}, globals: map[string]any{}, promises: map[string]*casePromise{}, options: map[string]any{},
		installed: map[string]any{}, optionFns: map[any]any{}}
	env.loop = jsloop.NewVirtual(0)
	env.loop.MaxTasks = maxTasks
	env.loop.OnUnhandledRejection = func(r any) { env.rec("unhandledRejection " + env.encErr(r)) }
	resetModules()
	env.dom = newDOM(schema, env.rec, func(v any) string { return env.enc(v, 0) }, env.encErr)
	preact.CurrentDocument = env.dom.doc
	preact.CurrentHost = &host{env}
	e := &TestEnv{env: env}
	e.root = env.dom.Build([]any{"div", []any{[]any{"id", "root"}}}, nil)
	env.dom.insertBefore(env.dom.body, e.root, nil)
	return e
}

// Close removes the document and the host.
func (e *TestEnv) Close() {
	preact.CurrentDocument = nil
	preact.CurrentHost = nil
}

// Root is the container, a <div id="root">.
func (e *TestEnv) Root() *Node { return e.root }

// Loop is the virtual clock preact schedules on.
func (e *TestEnv) Loop() *jsloop.Virtual { return e.env.loop }

// HTML is the container's serialization.
func (e *TestEnv) HTML() string { return serialize(e.root) }

// Trace returns the lines recorded so far and forgets them.
func (e *TestEnv) Trace() []string {
	t := e.env.trace
	e.env.trace = nil
	return t
}

// Flush drains the microtasks (preact's debounced re-renders).
func (e *TestEnv) Flush() { e.env.loop.RunMicrotasks() }

// Run runs the virtual clock until no task is left (the effects preact/hooks schedules after a frame).
func (e *TestEnv) Run() { e.env.loop.Run() }

// Child is the container's descendant at the given child indices.
func (e *TestEnv) Child(path ...int) *Node {
	n := e.root
	for _, i := range path {
		n = n.children[i]
	}
	return n
}

// Dispatch dispatches a bubbling event of the given type at target.
func (e *TestEnv) Dispatch(target *Node, typ string) {
	e.env.dom.Dispatch(target, typ, true, false, nil)
}

// Enc encodes a value as the traces do.
func (e *TestEnv) Enc(v any) string { return e.env.enc(v, 0) }
