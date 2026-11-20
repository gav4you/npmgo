package testutils_test

import (
	"testing"

	"github.com/gav4you/npmgo/internal/preactspec"
	"github.com/gav4you/npmgo/internal/preactspec/hooksapi"
	"github.com/gav4you/npmgo/internal/preactspec/testutilsapi"
)

// TestParity replays the testutils configuration's cases (preact, preact/hooks and preact/test-utils).
func TestParity(t *testing.T) {
	api := map[string]preactspec.Func{}
	for k, f := range hooksapi.API {
		api[k] = f
	}
	for k, f := range testutilsapi.API {
		api[k] = f
	}
	cases, checks := preactspec.Check(t, "../../..", &preactspec.Config{Name: "testutils", API: api})
	t.Logf("%d testutils cases, %d trace lines", cases, checks)
}
