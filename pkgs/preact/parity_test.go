package preact_test

import (
	"testing"

	"github.com/gav4you/npmgo/internal/preactspec"
)

// TestParity replays the core configuration's cases (preact alone) and compares each trace with the original's,
// recorded by parity/oracle_preact.cjs.
func TestParity(t *testing.T) {
	cases, checks := preactspec.Check(t, "../..", &preactspec.Config{Name: "core"})
	t.Logf("%d core cases, %d trace lines", cases, checks)
}
