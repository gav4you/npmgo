package flowenumsruntime

import (
	"errors"
	"strings"
	"sync"
	"testing"

	"github.com/gav4you/npmgo/internal/jsvalue"
)

// inherited is a host object whose for-in lists an inherited key ("b") after its own one ("a"), as a JavaScript
// object with an enumerable property on its prototype does.
type inherited struct{}

func (inherited) Keys() []string                 { return []string{"a", "b"} }
func (inherited) Get(key string) any             { return key + "!" }
func (inherited) HasOwnProperty(key string) bool { return key == "a" }

// TestInheritedKeys checks that Enum takes the own keys of what for-in lists only.
func TestInheritedKeys(t *testing.T) {
	e := New(inherited{})
	if names := e.OwnPropertyNames(); len(names) != 1 || names[0] != "a" || e.Get("a") != "a!" {
		t.Fatalf("names %v", names)
	}
}

func TestGoValues(t *testing.T) {
	e := New(jsvalue.NewObject("A", 1, "B", 2))
	isValid, ok := e.Get("isValid").(func(any) bool)
	if !ok || !isValid(2.0) || isValid(3.0) {
		t.Fatal("Get(isValid)")
	}
	if e.Get("getName").(func(any) any)(1.0) != "A" || len(e.Get("members").(func() []any)()) != 2 {
		t.Fatal("Get of methods")
	}
	if e.Cast(int8(1)) != int8(1) {
		t.Fatal("a Go number is a number")
	}
	if cast := e.Get("cast").(func(any) any); cast(2.0) != 2.0 || cast(3.0) != (Undefined{}) {
		t.Fatal("Get(cast)")
	}
	m := Mirrored([]any{"x", "y"})
	if !m.IsValid("x") || m.Cast("z") != (Undefined{}) || m.Get(jsvalue.NewSymbol("s")) != (Undefined{}) {
		t.Fatal("mirrored")
	}
}

// TestConcurrent reads an enum's reverse map from several goroutines (run with -race): it is made once.
func TestConcurrent(t *testing.T) {
	e := New(jsvalue.NewObject("A", 1, "B", 2))
	var wg sync.WaitGroup
	for i := 0; i < 8; i++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			if !e.IsValid(1.0) || e.GetName(2.0) != "B" {
				t.Error("reverse map")
			}
		}()
	}
	wg.Wait()
}

// TestOwnIsValid gives members named isValid that are Go functions: cast calls it, and takes what it returns as a
// condition (any truthy value casts).
func TestOwnIsValid(t *testing.T) {
	for _, c := range []struct {
		result any
		valid  bool
	}{{1.0, true}, {"yes", true}, {true, true}, {jsvalue.NewObject(), true}, {0.0, false}, {"", false}, {nil, false}, {false, false}} {
		var seen []any
		e := New(jsvalue.NewObject("isValid", func(x any) any { seen = append(seen, x); return c.result }, "A", "a"))
		got := e.Cast("zzz")
		if valid := got == "zzz"; valid != c.valid || (!valid && got != (Undefined{})) {
			t.Errorf("an own isValid that returns %v: Cast gave %v", c.result, got)
		}
		if len(seen) != 1 || seen[0] != "zzz" {
			t.Errorf("an own isValid was called with %v", seen)
		}
		if e.IsValid("zzz") || !e.IsValid("a") {
			t.Error("the prototype's isValid is the reverse map's")
		}
	}
}

// twice is an array-like host object whose elements each read gives the next of: members[i] read twice gives a key and
// then a value.
type twice struct {
	reads []any
	n     int
}

func (h *twice) Get(key string) any {
	if key == "length" {
		return float64(len(h.reads) / 2)
	}
	v := h.reads[h.n]
	h.n++
	return v
}

// TestRedefinedSymbol defines one symbol key with two values: V8's TypeError names the symbol, with a description
// longer than 128 UTF-16 code units shortened to its first and last 56.
func TestRedefinedSymbol(t *testing.T) {
	for _, c := range []struct{ description, want string }{
		{"s", "Cannot redefine property: Symbol(s)"},
		{strings.Repeat("z", 128), "Cannot redefine property: Symbol(" + strings.Repeat("z", 128) + ")"},
		{strings.Repeat("a", 100) + strings.Repeat("b", 100),
			"Cannot redefine property: Symbol(" + strings.Repeat("a", 56) + "...<omitted>..." + strings.Repeat("b", 56) + ")"},
	} {
		s := jsvalue.NewSymbol(c.description)
		func() {
			defer func() {
				r := recover()
				var e *TypeError
				if err, ok := r.(error); !ok || !errors.As(err, &e) || e.Message != c.want {
					t.Errorf("panicked with %v, want %s", r, c.want)
				}
			}()
			Mirrored(&twice{reads: []any{s, 1.0, s, 2.0}})
		}()
		// the same value again is no redefinition, and the symbol is a member that Get reads
		e := Mirrored(&twice{reads: []any{s, 1.0, s, 1.0}})
		if e.Get(s) != 1.0 || len(e.OwnPropertyNames()) != 0 || e.IsValid(s) {
			t.Errorf("a symbol member: Get %v, names %v", e.Get(s), e.OwnPropertyNames())
		}
	}
}
