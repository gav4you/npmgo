package devtools_test

import (
	"testing"

	"github.com/gav4you/npmgo/internal/preactspec"
	"github.com/gav4you/npmgo/internal/preactspec/devtoolsapi"
)

// TestParity replays the devtools configuration's cases (preact and preact/devtools).
func TestParity(t *testing.T) {
	cases, checks := preactspec.Check(t, "../../..", &preactspec.Config{Name: "devtools", API: devtoolsapi.API, Setup: devtoolsapi.Setup})
	t.Logf("%d devtools cases, %d trace lines", cases, checks)
}
