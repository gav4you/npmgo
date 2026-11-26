package devlop

import (
	"strings"
	"sync"
	"testing"

	"github.com/gav4you/npmgo/internal/jsvalue"
	"github.com/gav4you/npmgo/internal/modstate"
)

func capture(t *testing.T) *[]string {
	t.Helper()
	modstate.Reset()
	var mu sync.Mutex
	warned := &[]string{}
	saved := ConsoleError
	ConsoleError = func(text string) {
		mu.Lock()
		*warned = append(*warned, text)
		mu.Unlock()
	}
	t.Cleanup(func() { ConsoleError = saved })
	return warned
}

type adder func(a, b int) int

// TestDeprecateFuncTypes wraps funcs of several shapes: the wrapper has the func's type and passes its results on.
func TestDeprecateFuncTypes(t *testing.T) {
	warned := capture(t)
	var named adder = func(a, b int) int { return a + b }
	if got := developmentDeprecate(named, "named", nil)(2, 3); got != 5 {
		t.Errorf("named func type: %d", got)
	}
	variadic := func(prefix string, rest ...int) (string, int) { return prefix, len(rest) }
	if s, n := developmentDeprecate(variadic, "variadic", nil)("x", 1, 2, 3); s != "x" || n != 3 {
		t.Errorf("variadic: %q %d", s, n)
	}
	if s, n := developmentDeprecate(variadic, "variadic again", nil)("y"); s != "y" || n != 0 {
		t.Errorf("variadic without rest: %q %d", s, n)
	}
	var boxed any = func() string { return "boxed" }
	if got := developmentDeprecate(boxed, "in an interface", nil).(func() string)(); got != "boxed" {
		t.Errorf("func in an interface: %q", got)
	}
	if len(*warned) != 4 {
		t.Errorf("%d warnings, want 4: %q", len(*warned), *warned)
	}
	for _, w := range *warned {
		if !strings.HasPrefix(w, "DeprecationWarning: ") || !strings.Contains(w, "\n    at ") || !strings.HasSuffix(w, " {\n  code: undefined\n}") {
			t.Errorf("warning %q", w)
		}
	}
}

// TestDeprecateNotAFunc checks the panics for values that are not funcs: JavaScript's TypeError for undefined and the
// primitives, a Go message for the rest (which JavaScript wraps and fails to call later).
func TestDeprecateNotAFunc(t *testing.T) {
	for _, c := range []struct {
		value any
		want  string
	}{
		{jsvalue.Undefined{}, "Object prototype may only be an Object or null: undefined"},
		{5, "Object prototype may only be an Object or null: 5"},
		{"s", "Object prototype may only be an Object or null: s"},
		{true, "Object prototype may only be an Object or null: true"},
		{jsvalue.NewSymbol("d"), "Object prototype may only be an Object or null: Symbol(d)"},
	} {
		func() {
			defer func() {
				e, ok := recover().(*jsvalue.TypeError)
				if !ok || e.Message != c.want {
					t.Errorf("Deprecate(%v) panicked with %v, want TypeError %q", c.value, e, c.want)
				}
			}()
			developmentDeprecate(c.value, "m", nil)
		}()
	}
	for _, value := range []any{nil, struct{}{}, map[string]int{}} {
		func() {
			defer func() {
				s, ok := recover().(string)
				if !ok || !strings.HasPrefix(s, "devlop: Deprecate needs a func to wrap") {
					t.Errorf("Deprecate(%#v) panicked with %#v", value, s)
				}
			}()
			developmentDeprecate(value, "m", nil)
		}()
	}
}

// TestDeprecateConcurrent calls one wrapper, and wrappers sharing a code, from many goroutines: one warning each.
func TestDeprecateConcurrent(t *testing.T) {
	warned := capture(t)
	f := func() int { return 1 }
	one := developmentDeprecate(f, "one", nil)
	shared := []func() int{developmentDeprecate(f, "shared a", []string{"S"}), developmentDeprecate(f, "shared b", []string{"S"})}
	var wg sync.WaitGroup
	for i := 0; i < 64; i++ {
		wg.Add(1)
		go func(i int) {
			defer wg.Done()
			one()
			shared[i%2]()
		}(i)
	}
	wg.Wait()
	if len(*warned) != 2 {
		t.Fatalf("%d warnings, want 2 (one for the wrapper, one for the code): %q", len(*warned), *warned)
	}
}

// TestAssertionErrorError checks that Error returns the message.
func TestAssertionErrorError(t *testing.T) {
	defer func() {
		e, ok := recover().(*AssertionError)
		if !ok || e.Error() != "custom" {
			t.Fatalf("got %v", e)
		}
	}()
	developmentOk(false, []any{"custom"})
}
