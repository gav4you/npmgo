package preact_test

import (
	"reflect"
	"strings"
	"testing"

	"github.com/gav4you/npmgo/internal/jsvalue"
	"github.com/gav4you/npmgo/internal/preactspec"
	"github.com/gav4you/npmgo/pkgs/preact"
)

// These tests call the Go API with plain Go funcs. The parity cases cannot: their functions are objects of the
// case language, which hold the properties preact sets on functions (a ref's cleanup, a handler's attach time),
// where preact keeps them in side tables for a Go func.

func text(v any) string { return jsvalue.ToString(v) }

// Every shape of Go func preact accepts as a function component.
func TestGoFuncComponents(t *testing.T) {
	env := preactspec.NewTestEnv(t, "../..")
	defer env.Close()

	var seen []string
	note := func(s string) { seen = append(seen, s) }
	comps := []any{
		func(props *preact.Object) any { return "1:" + text(props.Get("x")) },
		func(props *preact.Object, context any) any { return "2:" + text(props.Get("x")) },
		func(this *preact.Component, props *preact.Object, context any) any {
			note("this.props is props: " + text(this.Props == any(props)))
			return "3:" + text(props.Get("x"))
		},
		func(props any) any { return "4:" + text(props.(*preact.Object).Get("x")) },
		func(props, context any) any { return "5:" + text(props.(*preact.Object).Get("x")) },
		func(this *preact.Component, props, context any) any {
			return "6:" + text(this.Props.(*preact.Object).Get("x"))
		},
		func() any { return "7" },
		&preact.Func{Name: "Named", Fn: func(props *preact.Object) any { return "8:" + text(props.Get("x")) }, DefaultProps: preact.Obj("x", "dflt")},
	}
	render := func(x string) {
		var kids []any
		for i, c := range comps {
			p := preact.Obj("x", x)
			if i == len(comps)-1 {
				p = preact.Obj() // the default prop fills in
			}
			kids = append(kids, preact.H("i", nil, preact.H(c, p)))
		}
		preact.Render(preact.H("div", nil, kids...), env.Root())
	}
	render("a")
	want := `<div id="root"><div><i>1:a</i><i>2:a</i><i>3:a</i><i>4:a</i><i>5:a</i><i>6:a</i><i>7</i><i>8:dflt</i></div></div>`
	if got := env.HTML(); got != want {
		t.Fatalf("first render:\n got %s\nwant %s", got, want)
	}
	// the same funcs are the same components: their text nodes are updated, nothing is created
	env.Trace()
	render("b")
	for _, line := range env.Trace() {
		if strings.HasPrefix(line, "create ") || strings.HasPrefix(line, "text ") || strings.Contains(line, "removeChild") {
			t.Errorf("the second render replaced a node: %s", line)
		}
	}
	want = strings.NewReplacer(":a<", ":b<").Replace(want)
	if got := env.HTML(); got != want {
		t.Fatalf("second render:\n got %s\nwant %s", got, want)
	}
	if !reflect.DeepEqual(seen, []string{"this.props is props: true", "this.props is props: true"}) {
		t.Errorf("seen %v", seen)
	}
}

// A class component, its state, and setState / forceUpdate callbacks that are Go funcs.
func TestClassComponent(t *testing.T) {
	env := preactspec.NewTestEnv(t, "../..")
	defer env.Close()

	var inst *preact.Component
	var log []string
	counter := &preact.Class{Name: "Counter", Construct: func(this *preact.Component, props, context any) {
		inst = this
		this.State = preact.Obj("n", 0.0)
		this.Render = func(props, state, context any) any {
			return preact.H("b", nil, text(state.(*preact.Object).Get("n")))
		}
		this.ComponentDidMount = func() { log = append(log, "mounted") }
		this.ComponentDidUpdate = func(prevProps, prevState, snapshot any) {
			log = append(log, "updated from "+text(prevState.(*preact.Object).Get("n")))
		}
		this.ComponentWillUnmount = func() { log = append(log, "unmounting") }
	}}
	preact.Render(preact.H(counter, nil), env.Root())
	inst.SetState(preact.Obj("n", 1.0), func() { log = append(log, "setState callback") })
	inst.SetState(func(state, props any) any {
		return preact.Obj("n", state.(*preact.Object).Get("n").(float64)+10)
	})
	if got := env.HTML(); got != `<div id="root"><b>0</b></div>` {
		t.Fatalf("setState rendered before the microtask: %s", got)
	}
	env.Flush()
	if got := env.HTML(); got != `<div id="root"><b>11</b></div>` {
		t.Fatalf("after setState: %s", got)
	}
	inst.ForceUpdate(func() { log = append(log, "forceUpdate callback") })
	env.Flush()
	preact.Render(nil, env.Root())
	// a forceUpdate callback is queued when forceUpdate is called, before the render queues componentDidUpdate;
	// a setState callback after it
	want := []string{"mounted", "updated from 0", "setState callback", "forceUpdate callback", "updated from 11", "unmounting"}
	if !reflect.DeepEqual(log, want) {
		t.Errorf("log\n got %v\nwant %v", log, want)
	}
	if inst.Base != nil || inst.BaseUndefined {
		t.Errorf("an unmounted component's base is null: %v, undefined %v", inst.Base, inst.BaseUndefined)
	}
}

// A ref that is a Go func: preact keeps the cleanup it returns in a side table (JavaScript keeps it on the
// function), calls it when the ref goes away, and then does not call the ref with null.
func TestGoFuncRefs(t *testing.T) {
	env := preactspec.NewTestEnv(t, "../..")
	defer env.Close()

	var log []string
	withCleanup := func(el any) any {
		log = append(log, "ref "+env.Enc(el))
		return func() { log = append(log, "cleanup") }
	}
	plain := func(el any) { log = append(log, "plain "+env.Enc(el)) }
	obj := preact.CreateRef()

	preact.Render(preact.H("div", nil, preact.H("i", preact.Obj("ref", withCleanup)), preact.H("b", preact.Obj("ref", plain)), preact.H("u", preact.Obj("ref", obj))), env.Root())
	if obj.Current != any(env.Child(0, 2)) {
		t.Errorf("the object ref holds %v", obj.Current)
	}
	// the same refs again: nothing is called
	preact.Render(preact.H("div", nil, preact.H("i", preact.Obj("ref", withCleanup)), preact.H("b", preact.Obj("ref", plain)), preact.H("u", preact.Obj("ref", obj))), env.Root())
	preact.Render(preact.H("div", nil), env.Root())
	if obj.Current != nil {
		t.Errorf("the object ref still holds %v", obj.Current)
	}
	// mounted again, the ref with a cleanup starts afresh (the side table forgot the cleanup that ran)
	preact.Render(preact.H("div", nil, preact.H("i", preact.Obj("ref", withCleanup))), env.Root())
	preact.Render(nil, env.Root())
	want := []string{"ref #5", "plain #6", "cleanup", "plain null", "ref #8", "cleanup"}
	if !reflect.DeepEqual(log, want) {
		t.Errorf("log\n got %v\nwant %v", log, want)
	}
}

// Event handlers that are Go funcs: the handler of a node can be replaced without touching the listener, a
// handler shared by two nodes works on both, and a handler attached while an event is dispatched does not
// receive that event (the attach time is kept per node and event for a Go func).
func TestGoFuncHandlers(t *testing.T) {
	env := preactspec.NewTestEnv(t, "../..")
	defer env.Close()

	var log []string
	var view func(stage int) any
	show := func(stage int) { preact.Render(view(stage), env.Root()) }
	shared := func(e any) any { log = append(log, "shared"); return nil }
	view = func(stage int) any {
		inner := func(e any) {
			log = append(log, "inner at stage "+text(float64(stage)))
			if stage == 0 {
				show(1) // adds a handler on the parent while the click bubbles
			}
		}
		var outer any
		if stage > 0 {
			outer = func(e any) { log = append(log, "outer at stage "+text(float64(stage))) }
		}
		return preact.H("div", preact.Obj("onClick", outer),
			preact.H("button", preact.Obj("onClick", inner, "onKeyDown", shared), "b"),
			preact.H("a", preact.Obj("onKeyDown", shared)))
	}
	show(0)
	env.Trace()
	env.Dispatch(env.Child(0, 0), "click") // re-renders in the handler: the new outer handler must not see this click
	env.Dispatch(env.Child(0, 0), "click")
	env.Dispatch(env.Child(0, 0), "keydown")
	env.Dispatch(env.Child(0, 1), "keydown")
	want := []string{"inner at stage 0", "inner at stage 1", "outer at stage 1", "shared", "shared"}
	if !reflect.DeepEqual(log, want) {
		t.Errorf("log\n got %v\nwant %v", log, want)
	}
	listeners := 0
	for _, line := range env.Trace() {
		if strings.Contains(line, "addEventListener") {
			listeners++
		}
	}
	if listeners != 1 { // the div's click listener, added by the re-render; the button keeps its own
		t.Errorf("%d listeners were added after the first render, want 1", listeners)
	}
	show(2)
	preact.Render(nil, env.Root())
}

// Throw and Caught carry any JavaScript value through a Go panic, null included.
func TestThrowAndCaught(t *testing.T) {
	for _, v := range []any{nil, "a string", preact.Undefined{}, 5.0, &jsvalue.Error{Message: "e"}} {
		func() {
			defer func() {
				if got := preact.Caught(recover()); !reflect.DeepEqual(got, v) {
					t.Errorf("thrown %#v, caught %#v", v, got)
				}
			}()
			preact.Throw(v)
		}()
	}
}

// An error boundary catches what a Go func component throws; without one Render panics with the thrown value.
func TestErrorsFromGoFuncs(t *testing.T) {
	env := preactspec.NewTestEnv(t, "../..")
	defer env.Close()

	boom := func() any { preact.Throw(&jsvalue.Error{Message: "boom"}); return nil }
	var caught any
	boundary := &preact.Class{Name: "Boundary", Construct: func(this *preact.Component, props, context any) {
		this.State = preact.Obj()
		this.ComponentDidCatch = func(err, info any) {
			caught = err
			this.SetState(preact.Obj("failed", true))
		}
		this.Render = func(props, state, context any) any {
			if jsvalue.Truthy(state.(*preact.Object).Get("failed")) {
				return "recovered"
			}
			return preact.H(boom, nil)
		}
	}}
	preact.Render(preact.H(boundary, nil), env.Root())
	env.Flush()
	if e, ok := caught.(*jsvalue.Error); !ok || e.Message != "boom" {
		t.Errorf("the boundary caught %#v", caught)
	}
	if got := env.HTML(); got != `<div id="root">recovered</div>` {
		t.Errorf("after the boundary: %s", got)
	}
	func() {
		defer func() {
			if e, ok := preact.Caught(recover()).(*jsvalue.Error); !ok || e.Message != "boom" {
				t.Errorf("Render panicked with %#v", e)
			}
		}()
		preact.Render(preact.H(boom, nil), env.Root())
		t.Errorf("Render returned")
	}()
}

// Rendering without a document throws JavaScript's ReferenceError.
func TestNoDocument(t *testing.T) {
	env := preactspec.NewTestEnv(t, "../..")
	root := env.Root()
	env.Close()
	defer func() {
		if e, ok := preact.Caught(recover()).(*preact.ReferenceError); !ok || e.Error() != "document is not defined" {
			t.Errorf("Render panicked with %#v", e)
		}
	}()
	preact.Render(preact.H("div", nil), root)
	t.Errorf("Render returned")
}
