package jsxruntime_test

import (
	"testing"

	"github.com/gav4you/npmgo/internal/preactspec"
	"github.com/gav4you/npmgo/internal/preactspec/jsxapi"
)

// TestParity replays the jsx configuration's cases (preact and preact/jsx-runtime).
func TestParity(t *testing.T) {
	cases, checks := preactspec.Check(t, "../../..", &preactspec.Config{Name: "jsx", API: jsxapi.API})
	t.Logf("%d jsx cases, %d trace lines", cases, checks)
}
