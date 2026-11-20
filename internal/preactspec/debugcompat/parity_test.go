package debugcompat_test

import (
	"testing"

	"github.com/gav4you/npmgo/internal/preactspec"
	"github.com/gav4you/npmgo/internal/preactspec/compatapi"
	"github.com/gav4you/npmgo/internal/preactspec/debugapi"
)

// TestParity replays the debugcompat configuration's cases.
func TestParity(t *testing.T) {
	api := map[string]preactspec.Func{}
	for k, f := range compatapi.API {
		api[k] = f
	}
	for k, f := range debugapi.API {
		api[k] = f
	}
	cases, checks := preactspec.Check(t, "../../..", &preactspec.Config{Name: "debugcompat", API: api, Values: compatapi.Values, Setup: debugapi.Setup})
	t.Logf("%d debugcompat cases, %d trace lines", cases, checks)
}
