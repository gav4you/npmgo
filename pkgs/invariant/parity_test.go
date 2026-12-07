package invariant

import (
	"encoding/json"
	"testing"

	"github.com/gav4you/npmgo/internal/smallutilsspec"
)

// TestParityExports checks the recording of the module's exports.
func TestParityExports(t *testing.T) {
	_, e := smallutilsspec.Load(t)
	want := []any{[]any{"(module)", "function", 8.0, "invariant"}}
	if !smallutilsspec.Same(want, e.Exports["invariant"]) {
		t.Errorf("recorded %s", e.Exports["invariant"])
	}
}

func own(r any) []any {
	if e, ok := r.(*Error); ok {
		return []any{e.Name, e.Message, e.FramesToPop}
	}
	return nil
}

// TestParityEnv runs the invariant calls with the module loaded under each environment row (of which NODE_ENV is
// read).
func TestParityEnv(t *testing.T) {
	c, e := smallutilsspec.Load(t)
	for i, row := range c.Env {
		f := Load(row.Env)
		var rec struct{ Invariant []json.RawMessage }
		smallutilsspec.Decode(smallutilsspec.Record(e.Env[i][1]), &rec)
		if len(rec.Invariant) != len(c.InvariantCalls) {
			t.Fatal("the recording is not of these cases")
		}
		for j := range c.InvariantCalls {
			kase := &c.InvariantCalls[j]
			got := smallutilsspec.RunCall(kase, func(args []any) any {
				f(smallutilsspec.Arg(args, 0), smallutilsspec.Arg(args, 1), args[min(2, len(args)):]...)
				return Undefined{}
			}, own)
			if !smallutilsspec.Same(got, rec.Invariant[j]) {
				t.Errorf("%s: %s:\n got %s\nwant %s", row.Name, kase.Name, smallutilsspec.JSON(got), rec.Invariant[j])
			}
		}
	}
}
