package utilbufferfrom_test

import (
	"testing"

	"github.com/gav4you/npmgo/internal/smithyspec"
)

// TestParity runs every case of parity/smithy/cases.json that calls this package, against the recording of the
// original (parity/oracle_smithy.cjs).
func TestParity(t *testing.T) {
	n := smithyspec.Check(t, "util-buffer-from")
	t.Logf("%d cases", n)
}
