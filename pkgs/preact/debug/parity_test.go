package debug_test

import (
	"testing"

	"github.com/gav4you/npmgo/internal/preactspec"
	"github.com/gav4you/npmgo/internal/preactspec/debugapi"
	"github.com/gav4you/npmgo/internal/preactspec/hooksapi"
)

// TestParity replays the debug configuration's cases (preact, preact/devtools, preact/debug and preact/hooks, in
// that order: an external test package, so that preact/hooks initialises after preact/debug as in the oracle).
func TestParity(t *testing.T) {
	api := map[string]preactspec.Func{}
	for k, f := range hooksapi.API {
		api[k] = f
	}
	for k, f := range debugapi.API {
		api[k] = f
	}
	cases, checks := preactspec.Check(t, "../../..", &preactspec.Config{Name: "debug", API: api, Setup: debugapi.Setup})
	t.Logf("%d debug cases, %d trace lines", cases, checks)
}
