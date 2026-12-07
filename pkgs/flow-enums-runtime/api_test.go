package flowenumsruntime

import (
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
