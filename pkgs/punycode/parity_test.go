package punycode

import (
	"testing"

	spec "github.com/gav4you/npmgo/internal/smallutils2spec"
)

// TestParityExports checks the recording of the module's exports.
func TestParityExports(t *testing.T) {
	_, e := spec.Load(t)
	if want := []any{[]any{"(module)", "object"}, []any{"version", "string"}, []any{"ucs2", "object"}, []any{"decode", "function", 1.0, "decode"}, []any{"encode", "function", 1.0, "encode"}, []any{"toASCII", "function", 1.0, "toASCII"}, []any{"toUnicode", "function", 1.0, "toUnicode"}}; !spec.Same(want, e.Exports["punycode"]) {
		t.Errorf("%s: recorded %s", "punycode", e.Exports["punycode"])
	}
	if want := []any{[]any{"(module)", "object"}, []any{"decode", "function", 1.0, "ucs2decode"}, []any{"encode", "function", 1.0, "ucs2encode"}}; !spec.Same(want, e.Exports["punycode.ucs2"]) {
		t.Errorf("%s: recorded %s", "punycode.ucs2", e.Exports["punycode.ucs2"])
	}
}

// TestParity runs the recorded calls.
func TestParity(t *testing.T) {
	if spec.RunCalls(t, map[string]func(args []any) any{
		"punycode.decode":      func(args []any) any { return Decode(spec.Arg(args, 0)) },
		"punycode.encode":      func(args []any) any { return Encode(spec.Arg(args, 0)) },
		"punycode.toASCII":     func(args []any) any { return ToASCII(spec.Arg(args, 0)) },
		"punycode.toUnicode":   func(args []any) any { return ToUnicode(spec.Arg(args, 0)) },
		"punycode.ucs2.decode": func(args []any) any { return Ucs2Decode(spec.Arg(args, 0)) },
		"punycode.ucs2.encode": func(args []any) any { return Ucs2Encode(spec.Arg(args, 0)) },
	}, nil) == 0 {
		t.Fatal("no cases")
	}
}
