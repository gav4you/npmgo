package fastsafestringify

import (
	"testing"

	spec "github.com/gav4you/npmgo/internal/smallutils3spec"
)

// TestParityExports checks the recording of the module's exports.
func TestParityExports(t *testing.T) {
	_, e := spec.Load(t)
	want := []any{[]any{"(module)", "function", 4.0, "stringify"}, []any{"default", "function", 4.0, "stringify"},
		[]any{"stable", "function", 4.0, "deterministicStringify"},
		[]any{"stableStringify", "function", 4.0, "deterministicStringify"}}
	if !spec.Same(want, e.Exports["fast-safe-stringify"]) {
		t.Errorf("recorded %s", e.Exports["fast-safe-stringify"])
	}
}

// TestParityCalls runs the recorded calls, in their order (the module's list of replaced properties is shared by the
// calls of both functions, as in the original).
func TestParityCalls(t *testing.T) {
	arr = nil
	call := func(f func(obj, replacer, spacer any, options ...any) any) func([]any) any {
		return func(a []any) any {
			if len(a) > 3 {
				return f(a[0], a[1], a[2], a[3])
			}
			return f(spec.Arg(a, 0), spec.Arg(a, 1), spec.Arg(a, 2))
		}
	}
	fns := map[string]func([]any) any{
		"fastSafeStringify":        call(Stringify),
		"fastSafeStringify.stable": call(Stable),
	}
	if n := spec.RunCalls(t, fns, nil); n == 0 {
		t.Fatal("no calls")
	}
}
