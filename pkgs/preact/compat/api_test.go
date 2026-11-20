package compat_test

import (
	"reflect"
	"testing"

	"github.com/gav4you/npmgo/internal/jsvalue"
	"github.com/gav4you/npmgo/internal/preactspec"
	"github.com/gav4you/npmgo/pkgs/preact"
	"github.com/gav4you/npmgo/pkgs/preact/compat"
	"github.com/gav4you/npmgo/pkgs/preact/hooks"
)

// useSyncExternalStore compares snapshots with Object.is. A snapshot that is a Go func is the same value only
// as itself: two closures of one function literal are two snapshots (they share their code, which is what an
// earlier Object.is of the port compared).
func TestSyncExternalStoreOfFunctions(t *testing.T) {
	env := preactspec.NewTestEnv(t, "../../..")
	defer env.Close()

	label := func(s string) func() string { return func() string { return s } }
	current := label("first")
	var notify func()
	subscribe := func(cb any) any {
		notify = func() { jsvalue.Call(cb) }
		return func() {}
	}
	getSnapshot := func() any { return current }
	renders := 0
	comp := func(props *preact.Object) any {
		renders++
		f := compat.UseSyncExternalStore(subscribe, getSnapshot).(func() string)
		return f()
	}
	preact.Render(preact.H(comp, nil), env.Root())
	env.Run() // the effect subscribes
	notify()  // nothing changed
	env.Flush()
	if renders != 1 {
		t.Fatalf("%d renders before the store changed, want 1", renders)
	}
	current = label("second")
	notify()
	env.Flush()
	if got := env.HTML(); got != `<div id="root">second</div>` || renders != 2 {
		t.Errorf("after the store changed: %s, %d renders (want 2)", got, renders)
	}
}

// memo, forwardRef, PureComponent, lazy and Children with Go funcs.
func TestCompatWithGoFuncs(t *testing.T) {
	env := preactspec.NewTestEnv(t, "../../..")
	defer env.Close()

	var log []string
	inner := &preact.Func{Name: "Inner", Fn: func(props *preact.Object) any {
		log = append(log, "render "+jsvalue.ToString(props.Get("a")))
		return jsvalue.ToString(props.Get("a"))
	}}
	memo := compat.Memo(inner)
	custom := compat.Memo(inner, func(prev, next any) any {
		return prev.(*preact.Object).Get("a") == next.(*preact.Object).Get("a")
	})
	if memo.DisplayName != "Memo(Inner)" || !compat.IsMemo(memo) {
		t.Errorf("memo's display name is %q", memo.DisplayName)
	}
	ref := preact.CreateRef()
	forwarded := compat.ForwardRef(func(props, ref any) any {
		return preact.H("b", preact.Obj("ref", ref), jsvalue.ToString(props.(*preact.Object).Get("a")))
	})
	view := func(a, b string) any {
		return preact.H("div", nil,
			preact.H(memo, preact.Obj("a", a)), preact.H(custom, preact.Obj("a", a, "b", b)), preact.H(forwarded, preact.Obj("a", a, "ref", ref)))
	}
	preact.Render(view("1", "x"), env.Root())
	preact.Render(view("1", "y"), env.Root()) // neither memo renders: the props are equal as each compares them
	preact.Render(view("2", "y"), env.Root())
	if want := []string{"render 1", "render 1", "render 2", "render 2"}; !reflect.DeepEqual(log, want) {
		t.Errorf("log %v, want %v", log, want)
	}
	if ref.Current != any(env.Child(0, 2)) {
		t.Errorf("the forwarded ref holds %v", ref.Current)
	}
	if got := env.HTML(); got != `<div id="root"><div>22<b>2</b></div></div>` {
		t.Errorf("html %s", got)
	}

	// Children
	kids := []any{"a", nil, []any{"b", true, 3.0}}
	mapped := compat.Children.Map(kids, func(child, index, all any) any {
		return jsvalue.ToString(child) + "@" + jsvalue.ToString(index)
	})
	if want := []any{"a@0", "b@1", "3@2"}; !reflect.DeepEqual(mapped, want) {
		t.Errorf("Children.Map = %#v, want %#v", mapped, want)
	}
	if n := compat.Children.Count(kids); n != 3 {
		t.Errorf("Children.Count = %d", n)
	}
	func() {
		defer func() {
			if e, ok := preact.Caught(recover()).(*jsvalue.TypeError); !ok || e.Message != "undefined is not a function" {
				t.Errorf("Children.Map without a callback threw %#v", e)
			}
		}()
		compat.Children.Map(kids, preact.Undefined{})
	}()
}

// lazy with a Go loader and a promise made on the host, under Suspense; hooks state survives.
func TestLazyAndSuspense(t *testing.T) {
	env := preactspec.NewTestEnv(t, "../../..")
	defer env.Close()

	var resolve func(any)
	loads := 0
	lazy := compat.Lazy(func() any {
		loads++
		return preact.NewPromise(func(res, rej func(any)) { resolve = res })
	})
	real := func(props *preact.Object) any {
		s := hooks.UseState("state")
		return jsvalue.ToString(props.Get("x")) + ":" + jsvalue.ToString(s[0])
	}
	view := func(x string) any {
		return preact.H(compat.Suspense, preact.Obj("fallback", "loading"), preact.H(lazy, preact.Obj("x", x)))
	}
	preact.Render(view("a"), env.Root())
	env.Flush()
	if got := env.HTML(); got != `<div id="root">loading</div>` {
		t.Fatalf("while loading: %s", got)
	}
	resolve(preact.Obj("default", real))
	env.Flush()
	env.Flush()
	if got := env.HTML(); got != `<div id="root">a:state</div>` || loads != 1 {
		t.Fatalf("after loading: %s (%d loads)", got, loads)
	}
	preact.Render(view("b"), env.Root())
	if got := env.HTML(); got != `<div id="root">b:state</div>` {
		t.Errorf("after an update: %s", got)
	}
	if compat.UnmountComponentAtNode(env.Root()) != true || env.HTML() != `<div id="root"></div>` {
		t.Errorf("after unmounting: %s", env.HTML())
	}
}

// A SuspenseList keeps a node of its linked list per child, in a Map. Children that are Go funcs are keys by
// identity: two closures of one function literal are two keys. (An earlier comparison took them for one key, so
// the list never passed the second one's node, and the Suspense after them never revealed its content.)
func TestSuspenseListKeysAreIdentities(t *testing.T) {
	env := preactspec.NewTestEnv(t, "../../..")
	defer env.Close()

	var resolve func(any)
	lazy := compat.Lazy(func() any {
		return preact.NewPromise(func(res, rej func(any)) { resolve = res })
	})
	ignored := func(s string) func() string { return func() string { return s } } // a function child renders nothing
	preact.Render(preact.H(compat.SuspenseList, preact.Obj("revealOrder", "forwards"),
		ignored("a"), ignored("b"),
		preact.H(compat.Suspense, preact.Obj("fallback", "loading"), preact.H(lazy, nil)),
	), env.Root())
	env.Flush()
	if got := env.HTML(); got != `<div id="root">loading</div>` {
		t.Fatalf("while loading: %s", got)
	}
	resolve(preact.Obj("default", func(props *preact.Object) any { return "loaded" }))
	env.Flush()
	env.Flush()
	if got := env.HTML(); got != `<div id="root">loaded</div>` {
		t.Fatalf("after loading: %s", got)
	}
}
