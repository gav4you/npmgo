package hooks_test

import (
	"testing"

	"github.com/gav4you/npmgo/internal/preactspec"
	"github.com/gav4you/npmgo/internal/preactspec/hooksapi"
)

// TestParity replays the hooks configuration's cases (preact and preact/hooks).
func TestParity(t *testing.T) {
	cases, checks := preactspec.Check(t, "../../..", &preactspec.Config{Name: "hooks", API: hooksapi.API})
	t.Logf("%d hooks cases, %d trace lines", cases, checks)
}
