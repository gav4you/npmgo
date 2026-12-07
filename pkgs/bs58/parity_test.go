package bs58

import (
	"testing"

	spec "github.com/gav4you/npmgo/internal/smallutils3spec"
)

// TestParityExports checks the recording of the module's exports.
func TestParityExports(t *testing.T) {
	_, e := spec.Load(t)
	want := []any{[]any{"(module)", "object"}, []any{"encode", "function", 1.0, "encode"},
		[]any{"decodeUnsafe", "function", 1.0, "decodeUnsafe"}, []any{"decode", "function", 1.0, "decode"}}
	if !spec.Same(want, e.Exports["bs58"]) {
		t.Errorf("recorded %s", e.Exports["bs58"])
	}
}

// TestParityCalls runs the recorded calls.
func TestParityCalls(t *testing.T) {
	fns := map[string]func([]any) any{
		"bs58.encode":       func(a []any) any { return Encode(spec.Arg(a, 0)) },
		"bs58.decode":       func(a []any) any { return Decode(spec.Arg(a, 0)) },
		"bs58.decodeUnsafe": func(a []any) any { return DecodeUnsafe(spec.Arg(a, 0)) },
	}
	if n := spec.RunCalls(t, fns, nil); n == 0 {
		t.Fatal("no calls")
	}
}
