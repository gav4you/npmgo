package wrappy

import (
	"testing"

	"github.com/gav4you/npmgo/internal/js"
	"github.com/gav4you/npmgo/internal/jsfunc"
	"github.com/gav4you/npmgo/internal/jsvalue"
)

// TestObjectKeysOfNull checks that a nil Go map (null to the model) has no keys: Object.keys throws for it.
func TestObjectKeysOfNull(t *testing.T) {
	defer func() {
		if e, ok := recover().(*jsvalue.TypeError); !ok || e.Message != "Cannot convert undefined or null to object" {
			t.Errorf("recovered %v", e)
		}
	}()
	ObjectKeys(map[string]int(nil))
}

// listed is a function value that lists own keys, and counts how often it is asked for them.
type listed struct{ asked int }

func (f *listed) JSTypeOf() string             { return "function" }
func (f *listed) CallJS(args ...any) any       { return nil }
func (f *listed) OwnPropertyKeys() []string    { f.asked++; return []string{"a"} }
func (f *listed) HasOwnProperty(k string) bool { return true }
func (f *listed) Get(k string) any             { return 1.0 }

// TestCallbackReturned checks that a wrapped function that returns its callback itself copies nothing onto it
// (ret !== cb is false): the callback's keys are not even listed.
func TestCallbackReturned(t *testing.T) {
	cb := &listed{}
	wrapper := Wrappy(jsfunc.New("fn", 1, func(this any, args ...any) any { return args[0] })).(*jsfunc.Func)
	if got := wrapper.CallJS(cb); got != cb || cb.asked != 0 {
		t.Errorf("got %v, and the callback's keys were listed %d times", got, cb.asked)
	}
}

// TestCallbackKinds copies the keys of callbacks that only Go builds (a []byte, a []any, a typed array) onto the
// function that the wrapped function returns, and checks the panic for a returned Go func, which cannot hold them.
func TestCallbackKinds(t *testing.T) {
	ret := jsfunc.New("ret", 0, func(any, ...any) any { return nil })
	wrapper := Wrappy(jsfunc.New("fn", 0, func(any, ...any) any { return ret })).(*jsfunc.Func)
	wrapper.CallJS([]byte{7, 8})
	if keys := ret.Keys(); len(keys) != 2 || ret.Get("0") != 7.0 || ret.Get("1") != 8.0 {
		t.Errorf("a []byte callback: keys %v", keys)
	}
	wrapper.CallJS([]any{"x", "y", "z"})
	if keys := ret.Keys(); len(keys) != 3 || ret.Get("0") != "x" || ret.Get("2") != "z" {
		t.Errorf("a []any callback: keys %v", keys)
	}
	wrapper.CallJS(jsvalue.NewTypedArray(jsvalue.Int8Array, jsvalue.NewArrayBuffer([]byte{1, 2, 3, 4}), 0))
	if keys := ret.Keys(); len(keys) != 4 || ret.Get("3") != 4.0 {
		t.Errorf("a typed array callback: keys %v", keys)
	}
	wrapper.CallJS(5.0) // a number has no keys
	if keys := ret.Keys(); len(keys) != 4 {
		t.Errorf("a number callback: keys %v", keys)
	}

	plain := Wrappy(jsfunc.New("fn", 0, func(any, ...any) any { return func() {} })).(*jsfunc.Func)
	if !js.IsFunction(plain.CallJS(5.0)) {
		t.Error("a Go func returned with a callback without keys")
	}
	defer func() {
		if e, ok := recover().(*Error); !ok || e.Message != `wrappy: a property of a function of this kind is not modelled ("k")` {
			t.Errorf("recovered %v", e)
		}
	}()
	plain.CallJS(jsvalue.NewObject("k", 1.0))
}
