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

// callAtDepth calls f from n nested calls of itself.
func callAtDepth(n int, f func()) {
	if n > 0 {
		callAtDepth(n-1, f)
		return
	}
	f()
}

func frames(warning string) []string {
	var out []string
	for _, line := range strings.Split(warning, "\n") {
		if strings.HasPrefix(line, "    at ") {
			out = append(out, line)
		}
	}
	return out
}

// TestDeprecateStack checks the frames of the warning's stack, which the parity tests fold into one line: the first is
// the wrapper (V8's is `deprecated`), then its callers, and there are 10 at most (V8's Error.stackTraceLimit).
func TestDeprecateStack(t *testing.T) {
	warned := capture(t)
	callAtDepth(20, developmentDeprecate(func() {}, "deep", nil))
	developmentDeprecate(func() {}, "shallow", nil)()
	if len(*warned) != 2 {
		t.Fatalf("%d warnings, want 2", len(*warned))
	}
	deep, shallow := frames((*warned)[0]), frames((*warned)[1])
	if len(deep) != 10 {
		t.Errorf("%d frames from 20 calls deep, want 10:\n%s", len(deep), (*warned)[0])
	}
	for i, line := range deep {
		want := "devlop.callAtDepth "
		if i == 0 {
			want = "devlop.developmentDeprecate"
		}
		if !strings.Contains(line, want) {
			t.Errorf("frame %d is %q, want %s", i, line, want)
		}
	}
	if len(shallow) < 2 || len(shallow) >= 10 || !strings.Contains(shallow[0], "devlop.developmentDeprecate") ||
		!strings.Contains(shallow[1], "devlop.TestDeprecateStack ") {
		t.Errorf("frames of a call from the test:\n%s", (*warned)[1])
	}
}

// TestDeprecateSinkPanics checks a ConsoleError that panics. As in JavaScript, where a console.error that throws
// leaves the code out of codesWarned (Node v25.9.0: the second wrapper warns), the wrapper has warned and its code has
// not.
func TestDeprecateSinkPanics(t *testing.T) {
	warned := capture(t)
	a := developmentDeprecate(func() string { return "a" }, "a", []string{"TH1"})
	b := developmentDeprecate(func() string { return "b" }, "b", []string{"TH1"})
	sink := ConsoleError
	ConsoleError = func(text string) {
		sink(text)
		panic("sink failed")
	}
	func() {
		defer func() {
			if r := recover(); r != "sink failed" {
				t.Errorf("the first call panicked with %v, want the sink's panic", r)
			}
		}()
		a()
		t.Errorf("the first call returned")
	}()
	ConsoleError = sink
	if a() != "a" || b() != "b" || a() != "a" || b() != "b" {
		t.Errorf("the wrappers do not call their funcs")
	}
	if len(*warned) != 2 || !strings.HasPrefix((*warned)[0], "DeprecationWarning: a\n") ||
		!strings.HasPrefix((*warned)[1], "DeprecationWarning: b\n") {
		t.Errorf("warnings %q, want one for a and, its code not being remembered, one for b", *warned)
	}
}

// TestDeprecateSinkCallsWrappers checks a ConsoleError that calls wrappers itself: nothing blocks, and the wrapper
// being warned for does not warn again. Another wrapper with the same code does not warn either: the documented
// difference from JavaScript, which adds the code after console.error returns (Node v25.9.0 writes both warnings).
func TestDeprecateSinkCallsWrappers(t *testing.T) {
	warned := capture(t)
	var calls []string
	inner := developmentDeprecate(func() { calls = append(calls, "inner") }, "inner", []string{"RE1"})
	var outer func()
	outer = developmentDeprecate(func() { calls = append(calls, "outer") }, "outer", []string{"RE1"})
	sink := ConsoleError
	nested := false
	ConsoleError = func(text string) {
		sink(text)
		if !nested {
			nested = true
			inner()
			outer()
		}
	}
	outer()
	if strings.Join(calls, " ") != "inner outer outer" {
		t.Errorf("calls %q, want inner, outer (from the sink) and outer", calls)
	}
	if len(*warned) != 1 || !strings.HasPrefix((*warned)[0], "DeprecationWarning: outer\n") {
		t.Errorf("warnings %q, want the one for outer", *warned)
	}
}

// TestNilErrorMessage checks a message that is a nil pointer of an error type: JavaScript's null, which is not an
// Error instance, so the assertion fails with its default message.
func TestNilErrorMessage(t *testing.T) {
	var none *jsvalue.Error
	defer func() {
		e, ok := recover().(*AssertionError)
		if !ok || e.Message != "Unreachable" || !e.Generated {
			t.Fatalf("panicked with %#v, want the default AssertionError", e)
		}
	}()
	developmentUnreachable([]any{none})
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
