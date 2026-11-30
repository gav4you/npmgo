package jsop_test

import (
	"encoding/json"
	"testing"

	"github.com/gav4you/npmgo/internal/unistspec"
)

// TestParityOperators compares Add, Less, Greater and IndexOf with what Node v25.9.0 gives for a + b, a < b, a > b
// and r.indexOf(b) over the operands and receivers of parity/unist/cases.json (recorded by parity/oracle_unist.cjs).
func TestParityOperators(t *testing.T) {
	file, expected, err := unistspec.Load()
	if err != nil {
		t.Fatal(err)
	}
	operators, indexOf := unistspec.Operators(file)
	for name, pair := range map[string][2]any{
		"operators": {operators, expected.Operators},
		"indexOf":   {indexOf, expected.IndexOf},
	} {
		got := unistspec.Normalize(pair[0])
		raw, err := json.Marshal(pair[1])
		if err != nil {
			t.Fatal(err)
		}
		var want any
		if err := json.Unmarshal(raw, &want); err != nil {
			t.Fatal(err)
		}
		if n := len(want.([]any)); n < 200 {
			t.Errorf("%s: only %d recorded", name, n)
		}
		if d := unistspec.Diff(name, got, want); d != "" {
			t.Error(d)
		}
	}
}
