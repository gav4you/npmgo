package base64js

import (
	"testing"

	"github.com/gav4you/npmgo/internal/smallutilsspec"
)

// TestParityExports checks the recording of the module's exports.
func TestParityExports(t *testing.T) {
	_, e := smallutilsspec.Load(t)
	want := []any{[]any{"(module)", "object"}, []any{"byteLength", "function", 1.0, "byteLength"}, []any{"toByteArray", "function", 1.0, "toByteArray"}, []any{"fromByteArray", "function", 1.0, "fromByteArray"}}
	if !smallutilsspec.Same(want, e.Exports["base64-js"]) {
		t.Errorf("recorded %s", e.Exports["base64-js"])
	}
}

// TestParity runs the recorded calls.
func TestParity(t *testing.T) {
	n := smallutilsspec.RunCalls(t, map[string]func(args []any) any{
		"byteLength":    func(args []any) any { return ByteLength(smallutilsspec.Arg(args, 0)) },
		"toByteArray":   func(args []any) any { return ToByteArray(smallutilsspec.Arg(args, 0)) },
		"fromByteArray": func(args []any) any { return FromByteArray(smallutilsspec.Arg(args, 0)) },
	}, nil)
	if n == 0 {
		t.Fatal("no cases")
	}
}
