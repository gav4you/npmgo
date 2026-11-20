package compat_test

import (
	"testing"

	"github.com/gav4you/npmgo/internal/preactspec"
	"github.com/gav4you/npmgo/internal/preactspec/compatapi"
)

// TestParity replays the compat configuration's cases (preact, preact/hooks and preact/compat).
func TestParity(t *testing.T) {
	cases, checks := preactspec.Check(t, "../../..", &preactspec.Config{Name: "compat", API: compatapi.API, Values: compatapi.Values})
	t.Logf("%d compat cases, %d trace lines", cases, checks)
}
