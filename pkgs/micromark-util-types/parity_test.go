package micromarkutiltypes

import (
	"encoding/json"
	"os"
	"testing"
)

// TestParity checks the recording of parity/oracle_micromark.cjs for what this package's Go side rests on: the
// original module exports nothing at run time (index.js is `export {}`), so there is no behaviour to diff and the
// package is types only.
func TestParity(t *testing.T) {
	raw, err := os.ReadFile("../../parity/micromark/expected.json")
	if err != nil {
		t.Fatal(err)
	}
	var expected struct {
		Packages map[string]string
		Types    struct{ Exports []string }
	}
	if err := json.Unmarshal(raw, &expected); err != nil {
		t.Fatal(err)
	}
	if v := expected.Packages["micromark-util-types"]; v != "2.0.2" {
		t.Errorf("the recording is of micromark-util-types %q, want 2.0.2", v)
	}
	if expected.Types.Exports == nil || len(expected.Types.Exports) != 0 {
		t.Errorf("micromark-util-types exports %v at run time, want none", expected.Types.Exports)
	}
}
