package isstream

import (
	"testing"

	spec "github.com/gav4you/npmgo/internal/smallutils3spec"
)

// TestParityExports checks the recording of the module's exports.
func TestParityExports(t *testing.T) {
	_, e := spec.Load(t)
	want := []any{[]any{"(module)", "function", 1.0, "isStream"}, []any{"writable", "function", 1.0, ""},
		[]any{"readable", "function", 1.0, ""}, []any{"duplex", "function", 1.0, ""}, []any{"transform", "function", 1.0, ""}}
	if !spec.Same(want, e.Exports["is-stream"]) {
		t.Errorf("recorded %s", e.Exports["is-stream"])
	}
}

// TestParityCalls runs the recorded calls.
func TestParityCalls(t *testing.T) {
	one := func(f func(any) bool) func([]any) any {
		return func(args []any) any { return f(spec.Arg(args, 0)) }
	}
	fns := map[string]func([]any) any{
		"isStream":           one(IsStream),
		"isStream.writable":  one(Writable),
		"isStream.readable":  one(Readable),
		"isStream.duplex":    one(Duplex),
		"isStream.transform": one(Transform),
	}
	if n := spec.RunCalls(t, fns, nil); n == 0 {
		t.Fatal("no calls")
	}
}
