package spaceseparatedtokens

import (
	"testing"

	spec "github.com/gav4you/npmgo/internal/smallutils2spec"
)

// TestParityExports checks the recording of the module's exports.
func TestParityExports(t *testing.T) {
	_, e := spec.Load(t)
	if want := []any{[]any{"(module)", "object"}, []any{"parse", "function", 1.0, "parse"}, []any{"stringify", "function", 1.0, "stringify"}}; !spec.Same(want, e.Exports["space-separated-tokens"]) {
		t.Errorf("%s: recorded %s", "space-separated-tokens", e.Exports["space-separated-tokens"])
	}
}

// TestParity runs the recorded calls.
func TestParity(t *testing.T) {
	if spec.RunCalls(t, map[string]func(args []any) any{
		"spaceTokens.parse":     func(args []any) any { return Parse(spec.Arg(args, 0)) },
		"spaceTokens.stringify": func(args []any) any { return Stringify(spec.Arg(args, 0)) },
	}, nil) == 0 {
		t.Fatal("no cases")
	}
}
