// Package testutilsapi is preact/test-utils' API as the parity cases call it (see internal/preactspec).
//
// Written for this project (MIT, Copyright (c) 2026 npmgo contributors).
package testutilsapi

import (
	"github.com/gav4you/npmgo/internal/jsvalue"
	"github.com/gav4you/npmgo/internal/preactspec"
	testutils "github.com/gav4you/npmgo/pkgs/preact/test-utils"
)

// API is preact/test-utils' functions as the cases call them.
var API = map[string]preactspec.Func{
	"act": func(a ...any) any {
		var cb any = jsvalue.Undefined{}
		if len(a) > 0 {
			cb = a[0]
		}
		return testutils.Act(cb)
	},
	"setupRerender": func(a ...any) any { return testutils.SetupRerender() },
	"teardown":      func(a ...any) any { testutils.Teardown(); return jsvalue.Undefined{} },
}
