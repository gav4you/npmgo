package jslocale

import (
	"testing"

	"github.com/gav4you/npmgo/internal/jsvalue"
	spec "github.com/gav4you/npmgo/internal/smallutils2spec"
)

// TestParity runs the recorded toLocaleUpperCase and toLocaleLowerCase of lists of strings (camelcase's cases reach
// these functions too).
func TestParity(t *testing.T) {
	each := func(f func(string, any) string) func(args []any) any {
		return func(args []any) any {
			out := []any{}
			for _, s := range jsvalue.Items(spec.Arg(args, 0)) {
				out = append(out, f(s.(string), spec.Arg(args, 1)))
			}
			return out
		}
	}
	if spec.RunCalls(t, map[string]func(args []any) any{
		"toLocaleUpperCase": each(ToLocaleUpperCase),
		"toLocaleLowerCase": each(ToLocaleLowerCase),
	}, nil) == 0 {
		t.Fatal("no cases")
	}
}
