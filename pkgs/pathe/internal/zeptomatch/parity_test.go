package zeptomatch

import (
	"errors"
	"testing"

	"github.com/gav4you/npmgo/internal/jsvalue"
	spec "github.com/gav4you/npmgo/internal/smallutils2spec"
)

func own(r any) []any {
	var se *SyntaxError
	if err, ok := r.(error); ok && errors.As(err, &se) {
		return []any{"SyntaxError", se.Message}
	}
	return nil
}

// TestParity runs the recorded expressions: new RegExp(source, "s"), and its test of each string of a list.
func TestParity(t *testing.T) {
	if spec.RunCalls(t, map[string]func(args []any) any{
		"regex.test": func(args []any) any {
			re := compile(spec.Arg(args, 0).(string))
			out := []any{}
			for _, s := range jsvalue.Items(spec.Arg(args, 1)) {
				out = append(out, re.test(s.(string)))
			}
			return out
		},
	}, own) == 0 {
		t.Fatal("no cases")
	}
}
