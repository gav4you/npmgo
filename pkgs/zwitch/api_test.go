package zwitch

import (
	"errors"
	"sync"
	"testing"

	"github.com/gav4you/npmgo/internal/jsvalue"
)

// typedHandler is a handler of a typed switch, as a package that uses zwitch would declare one.
type typedHandler func(value any, parameters ...any) any

// call runs f and returns what it panics with, or nil.
func call(f func()) (r any) {
	defer func() { r = recover() }()
	f()
	return nil
}

func TestTypedHandlers(t *testing.T) {
	seen := []any{}
	one := Zwitch("type", &Options[typedHandler]{
		Handlers: map[string]typedHandler{
			"a": func(value any, parameters ...any) any {
				seen = append(seen, parameters...)
				return "A"
			},
		},
		Unknown: func(value any, parameters ...any) any { return "U" },
	})
	if got := one.Call(jsvalue.NewObject("type", "a"), 1, 2); got != "A" {
		t.Errorf("a: %v", got)
	}
	if len(seen) != 2 || seen[0] != 1 || seen[1] != 2 {
		t.Errorf("the parameters %v", seen)
	}
	if got := one.Call(jsvalue.NewObject("type", "b")); got != "U" {
		t.Errorf("b: %v", got)
	}
	// No invalid handler: nothing is called.
	if got := one.Call(5); got != (Undefined{}) {
		t.Errorf("5: %v", got)
	}
	// The map is the switch's own: an entry added to it is a handler too.
	one.Handlers["b"] = func(value any, parameters ...any) any { return "B" }
	if got := one.Call(jsvalue.NewObject("type", "b")); got != "B" {
		t.Errorf("b added: %v", got)
	}
	// A handler that is nil is the original's undefined.
	one.Handlers["c"] = nil
	if got := one.Call(jsvalue.NewObject("type", "c")); got != (Undefined{}) {
		t.Errorf("c nil: %v", got)
	}
}

func TestNoOptions(t *testing.T) {
	one := Zwitch[any]("type", nil)
	if one.Handlers == nil || len(one.Handlers) != 0 {
		t.Errorf("handlers %v", one.Handlers)
	}
	if got := one.Call(jsvalue.NewObject("type", "a")); got != (Undefined{}) {
		t.Errorf("got %v", got)
	}
}

func TestNilHandlers(t *testing.T) {
	one := Zwitch[any]("type", nil)
	one.Handlers = nil
	var typeError *TypeError
	r := call(func() { one.Call(jsvalue.NewObject("type", "a")) })
	if err, ok := r.(error); !ok || !errors.As(err, &typeError) || typeError.Message != "Cannot convert undefined or null to object" {
		t.Errorf("got %v", r)
	}
	// A value without the key looks nothing up.
	if got := one.Call(jsvalue.NewObject()); got != (Undefined{}) {
		t.Errorf("got %v", got)
	}
	if got := one.Get("handlers"); got != nil {
		t.Errorf("handlers %v", got)
	}
}

func TestFunctionValue(t *testing.T) {
	one := Zwitch("type", &Options[any]{Invalid: func(value any) any { return []any{"invalid", value} }})
	if one.JSTypeOf() != "function" {
		t.Error("typeof")
	}
	for key, want := range map[string]any{"length": 1.0, "name": "one", "unknown": Undefined{}, "other": Undefined{}} {
		if got := one.Get(key); got != want {
			t.Errorf("%s: %v", key, got)
		}
	}
	if _, ok := one.Get("invalid").(func(any) any); !ok {
		t.Errorf("invalid %T", one.Get("invalid"))
	}
	if got := one.CallJS(); got.([]any)[1] != (Undefined{}) {
		t.Errorf("no value: %v", got)
	}
	if got := one.CallThis("this"); got.([]any)[1] != (Undefined{}) {
		t.Errorf("no value with this: %v", got)
	}
}

// host is a host object with and without own properties.
type host struct{ own map[string]bool }

func (h *host) Get(key string) any {
	if h.own[key] {
		return "a"
	}
	return Undefined{}
}

func (h *host) HasOwnProperty(key string) bool { return h.own[key] }

// plainHost is a host object without HasOwnProperty.
type plainHost struct{}

func (plainHost) Get(string) any { return "a" }

func TestOwn(t *testing.T) {
	typed := jsvalue.NewTypedArray(jsvalue.Uint8Array, jsvalue.NewArrayBuffer([]byte{1, 2}), 0)
	var nilTyped *jsvalue.TypedArray
	for _, c := range []struct {
		value any
		key   string
		want  bool
	}{
		{"ab", "length", true}, {"ab", "1", true}, {"ab", "2", false}, {"ab", "01", false}, {"😀", "1", true},
		{"😀", "2", false}, {"é", "1", false},
		{jsvalue.NewArray("a"), "0", true}, {jsvalue.NewArray("a"), "length", true}, {jsvalue.NewArray("a"), "1", false},
		{[]any{"a"}, "0", true}, {[]string{"a", "b"}, "1", true},
		{[]byte{1}, "0", true}, {[]byte{1}, "length", false},
		{typed, "1", true}, {typed, "2", false}, {typed, "length", false}, {nilTyped, "0", false},
		{func() {}, "length", true}, {func() {}, "name", true}, {func() {}, "type", false},
		{&host{own: map[string]bool{"type": true}}, "type", true}, {&host{}, "type", false}, {plainHost{}, "type", false},
		{jsvalue.NewObject("type", 1), "type", true}, {jsvalue.NewObject("type", 1), "toString", false},
		{5.0, "type", false}, {true, "type", false}, {jsvalue.NewSymbol("s"), "description", false},
	} {
		if got := own(c.value, c.key); got != c.want {
			t.Errorf("own(%#v, %q) = %v", c.value, c.key, got)
		}
	}
}

// thisSpy is a handler that receives this: a ThisCaller that typeof reports as a function.
type thisSpy struct{ seen *[]any }

func (s thisSpy) CallThis(this any, _ ...any) any {
	*s.seen = append(*s.seen, this)
	return "S"
}

func (thisSpy) JSTypeOf() string { return "function" }

// TestThis checks the this a handler gets: undefined from Call and CallJS (the switch called as a plain function, in
// strict mode), the one given to CallThis.
func TestThis(t *testing.T) {
	var seen []any
	one := Zwitch("type", &Options[any]{Handlers: map[string]any{"a": thisSpy{&seen}}})
	value := jsvalue.NewObject("type", "a")
	one.Call(value)
	one.CallJS(value)
	one.CallThis("t", value)
	if len(seen) != 3 || seen[0] != (Undefined{}) || seen[1] != (Undefined{}) || seen[2] != "t" {
		t.Errorf("this %#v", seen)
	}
}

func TestConcurrent(t *testing.T) {
	one := Zwitch("type", &Options[func(any) any]{
		Handlers: map[string]func(any) any{"a": func(value any) any { return "A" }},
	})
	var wg sync.WaitGroup
	for i := 0; i < 8; i++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			for j := 0; j < 200; j++ {
				if got := one.Call(jsvalue.NewObject("type", "a")); got != "A" {
					t.Errorf("got %v", got)
					return
				}
			}
		}()
	}
	wg.Wait()
}
