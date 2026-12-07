package statuses

import (
	"testing"

	"github.com/gav4you/npmgo/internal/jsvalue"
	spec "github.com/gav4you/npmgo/internal/smallutils2spec"
)

// TestParityExports checks the recording of the module's exports.
func TestParityExports(t *testing.T) {
	_, e := spec.Load(t)
	if want := []any{[]any{"(module)", "function", 1.0, "status"}, []any{"message", "object"}, []any{"code", "object"}, []any{"codes", "object"}, []any{"redirect", "object"}, []any{"empty", "object"}, []any{"retry", "object"}}; !spec.Same(want, e.Exports["statuses"]) {
		t.Errorf("%s: recorded %s", "statuses", e.Exports["statuses"])
	}
}

// TestParityTables checks the module's tables against the recording.
func TestParityTables(t *testing.T) {
	_, e := spec.Load(t)
	st := spec.NewState()
	got := []any{
		[]any{"message", st.Describe(Message)}, []any{"code", st.Describe(Code)}, []any{"codes", st.Describe(Codes)},
		[]any{"redirect", st.Describe(Redirect)}, []any{"empty", st.Describe(Empty)}, []any{"retry", st.Describe(Retry)},
	}
	if want := e.Exports["statuses (tables)"]; !spec.Same(got, want) {
		t.Errorf("got %s\nwant %s", spec.JSON(got), want)
	}
}

// TestParity runs the recorded calls.
func TestParity(t *testing.T) {
	if spec.RunCalls(t, map[string]func(args []any) any{
		"status": func(args []any) any { return Status(spec.Arg(args, 0)) },
	}, nil) == 0 {
		t.Fatal("no cases")
	}
}

// TestParityPrograms runs the recorded programs, which change the tables (copies of them, restored after).
func TestParityPrograms(t *testing.T) {
	message, code := Message, Code
	Message, Code = message.Clone(), code.Clone()
	defer func() { Message, Code = message, code }()
	m := spec.Module{
		Call: func(fn string, args []any) (any, bool) {
			switch fn {
			case "status":
				return Status(spec.Arg(args, 0)), true
			case "table":
				switch spec.Arg(args, 0) {
				case "message":
					return Message, true
				case "code":
					return Code, true
				}
			}
			return nil, false
		},
		Set: func(v any, key string, value any) { v.(*jsvalue.Object).Put(key, value) },
	}
	if spec.RunPrograms(t, "statuses", m, nil) == 0 {
		t.Fatal("no programs")
	}
}
