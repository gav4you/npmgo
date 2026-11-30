package unistutilis

import (
	"errors"
	"sync"
	"testing"

	"github.com/gav4you/npmgo/internal/js"
	"github.com/gav4you/npmgo/internal/jsvalue"
)

func node(typ string) *Object { return jsvalue.NewObject("type", typ) }

// panicOf runs f and returns what it panicked with (nil when it returned).
func panicOf(f func()) (p any) {
	defer func() { p = recover() }()
	f()
	return nil
}

// nest returns test inside n arrays.
func nest(n int, test any) any {
	for i := 0; i < n; i++ {
		test = jsvalue.NewArray(test)
	}
	return test
}

// TestMaxDepth checks the recursion bound of Convert: a test inside MaxDepth-1 arrays is MaxDepth nested calls, the
// most that return; one more array panics with V8's RangeError, as does an array test that holds itself.
func TestMaxDepth(t *testing.T) {
	check := Convert(nest(MaxDepth-1, "a"))
	if !check.Call(node("a"), Undefined{}, Undefined{}) || check.Call(node("b"), Undefined{}, Undefined{}) {
		t.Error("a test just within MaxDepth")
	}
	var r *RangeError
	if err, _ := panicOf(func() { Convert(nest(MaxDepth, "a")) }).(error); !errors.As(err, &r) ||
		r.Message != "Maximum call stack size exceeded" {
		t.Errorf("a test past MaxDepth: %v", err)
	}
	self := jsvalue.NewArray("a")
	self.Push(self)
	if _, ok := panicOf(func() { Is(node("a"), self) }).(*RangeError); !ok {
		t.Error("an array test that holds itself")
	}
}

// TestGoFuncs checks tests that are Go funcs of any signature: jsvalue.Call gives each the arguments it declares
// (missing ones undefined), and no this.
func TestGoFuncs(t *testing.T) {
	parent := jsvalue.NewObject("type", "p", "children", jsvalue.NewArray())
	var got []any
	if !Is(node("a"), func(n, index, p any) bool { got = []any{n, index, p}; return true }, 2, parent, "ctx") {
		t.Error("a func(any, any, any) bool test")
	}
	if got[1] != 2 || got[2] != parent {
		t.Errorf("the test got %v", got)
	}
	if !Is(node("a"), func() string { return "truthy" }) || Is(node("a"), func() {}) {
		t.Error("tests without parameters")
	}
	if Is(node("a"), func(n any) int { return 0 }) || !Is(node("a"), func(n any) float64 { return 0.5 }) {
		t.Error("tests that return numbers")
	}
	// A *Check is a function: Convert of a Check calls it with the same this.
	inner := Convert(thisRecorder{&got})
	got = nil
	if !Convert(inner).CallThis("ctx", node("a")).(bool) || len(got) != 1 || got[0] != "ctx" {
		t.Errorf("a check as a test: this %v", got)
	}
}

// notAFunction has a CallThis method but no JSTypeOf that reports "function": an object, to typeof and so to Convert.
type notAFunction struct{ called *bool }

func (n notAFunction) CallThis(this any, args ...any) any {
	*n.called = true
	return false
}

// TestFunctionValues checks what makes a value of a Go type that is no func a function: its JSTypeOf. Without one, a
// value with CallThis is an object, a props test without keys, which every node passes and which is never called.
func TestFunctionValues(t *testing.T) {
	called := false
	if !Is(node("a"), notAFunction{&called}) || called {
		t.Errorf("a CallThis without JSTypeOf: called %v", called)
	}
	var got []any
	if !Is(node("a"), thisRecorder{&got}, Undefined{}, Undefined{}, "ctx") || len(got) != 1 || got[0] != "ctx" {
		t.Errorf("a ThisCaller: this %v", got)
	}
}

// thisRecorder is a ThisCaller that records the this of its calls and passes.
type thisRecorder struct{ got *[]any }

func (thisRecorder) JSTypeOf() string { return "function" }

func (r thisRecorder) CallThis(this any, args ...any) any {
	*r.got = append(*r.got, this)
	return true
}

// TestCheck checks Check's methods and the identity of the check of no test.
func TestCheck(t *testing.T) {
	if Convert(nil) != Convert(Undefined{}) || Convert("a") == Convert("a") {
		t.Error("check identities")
	}
	c := Convert("a")
	if jsvalue.TypeOf(c) != "function" || c.JSTypeOf() != "function" {
		t.Error("typeof a check")
	}
	// The length and the name of the original's functions: check(value, index, parent) and ok().
	if c.Get("length") != 3.0 || c.Get("name") != "check" || Convert(nil).Get("length") != 0.0 ||
		Convert(nil).Get("name") != "ok" || c.Get("type") != (Undefined{}) || js.Get(c, "length") != 3.0 {
		t.Error("the properties of a check")
	}
	if r, ok := jsvalue.Call(c, node("a")); !ok || r != true {
		t.Errorf("jsvalue.Call of a check: %v %v", r, ok)
	}
	if c.CallJS(node("b")) != false || c.CallThis(nil) != false || !Convert(nil).Call(5, nil, nil) {
		t.Error("check calls")
	}
	// Called without a this (CallJS, as jsvalue.Call calls a function, and Call), a check passes undefined on.
	var thises []any
	withThis := Convert(thisRecorder{&thises})
	withThis.CallJS(node("a"))
	withThis.Call(node("a"), nil, nil)
	if len(thises) != 2 || thises[0] != (Undefined{}) || thises[1] != (Undefined{}) {
		t.Errorf("the this of a check called without one: %v", thises)
	}
	// Index and parent are not validated by a check, only passed on, normalized, to a function test.
	var seen []any
	f := Convert(func(n, index, parent any) bool { seen = []any{index, parent}; return true })
	f.Call(node("a"), "x", 0)
	if seen[0] != (Undefined{}) || seen[1] != (Undefined{}) {
		t.Errorf("normalized %v", seen)
	}
}

// objectHost is a host object (internal/js's Getter and Haser) with a type: a node.
type objectHost struct{}

func (objectHost) Get(key string) any {
	if key == "type" {
		return "a"
	}
	return Undefined{}
}

func (objectHost) Has(key string) bool { return key == "type" }

// functionHost is a function that has a type property: not a node, which must be an object.
type functionHost struct{ objectHost }

func (functionHost) JSTypeOf() string { return "function" }

// TestHosts checks host objects: one whose typeof is "object" and that has a type is a node, a function never is.
func TestHosts(t *testing.T) {
	if !Is(objectHost{}, "a") || !Is(objectHost{}, jsvalue.NewObject("type", "a")) || Is(objectHost{}, "b") {
		t.Error("an object host")
	}
	if Is(functionHost{}) || Is(functionHost{}, "a") {
		t.Error("a function host is a node")
	}
}

// TestValues checks values the parity cases do not build: Go number types, a []byte as a Uint8Array, a nil *Object.
func TestValues(t *testing.T) {
	parent := jsvalue.NewObject("type", "p", "children", jsvalue.NewArray())
	for _, index := range []any{int(1), int64(1), uint8(1), float32(1)} {
		if !Is(node("a"), "a", index, parent) {
			t.Errorf("index %T", index)
		}
	}
	if _, ok := panicOf(func() { Is(node("a"), "a", int(-1), parent) }).(*Error); !ok {
		t.Error("a negative int index")
	}
	// A []byte test is a Uint8Array: an object test whose keys are its indices.
	withIndices := jsvalue.NewObject("type", "a", "0", 7.0, "1", 9.0)
	if !Is(withIndices, []byte{7, 9}) || Is(withIndices, []byte{7, 8}) || !Is(node("a"), []byte{}) {
		t.Error("a []byte test")
	}
	var nilObject *Object
	if Is(nilObject) || Convert(nilObject) != Convert(nil) {
		t.Error("a nil *Object is null")
	}
}

// TestConcurrent checks nodes in parallel (run with -race) against props tests whose keys are the properties every
// object inherits, which each check reads of its node: nothing is shared between calls, and the function values that
// internal/js gives for those properties are made before the first call (see internal/jsop's init).
func TestConcurrent(t *testing.T) {
	keys := []string{"constructor", "hasOwnProperty", "isPrototypeOf", "propertyIsEnumerable", "toLocaleString",
		"toString", "valueOf", "__defineGetter__", "__defineSetter__", "__lookupGetter__", "__lookupSetter__"}
	var wg sync.WaitGroup
	for g := 0; g < 8; g++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			for _, key := range keys {
				// The node inherits the property, a function; the test wants undefined, or the node's own value.
				if Is(node("a"), jsvalue.NewObject(key, Undefined{})) || !Is(jsvalue.NewObject("type", "a", key, 1.0), jsvalue.NewObject(key, 1.0)) {
					t.Errorf("a props test of %s", key)
				}
			}
		}()
	}
	wg.Wait()
}
