// Package debugapi is preact/debug's API (with preact/devtools', which it loads) as the parity cases call it (see
// internal/preactspec), and the console it reports through.
//
// Written for this project (MIT, Copyright (c) 2026 npmgo contributors).
package debugapi

import (
	"github.com/gav4you/npmgo/internal/jsvalue"
	"github.com/gav4you/npmgo/internal/preactspec"
	"github.com/gav4you/npmgo/internal/preactspec/devtoolsapi"
	"github.com/gav4you/npmgo/pkgs/preact"
	"github.com/gav4you/npmgo/pkgs/preact/debug"
)

// API is preact/debug's functions as the cases call them, with preact/devtools'.
var API = map[string]preactspec.Func{
	"getDisplayName": func(a ...any) any { return debug.GetDisplayName(at(a, 0)) },
	"getOwnerStack": func(a ...any) any {
		v, _ := at(a, 0).(*preact.VNode)
		return debug.GetOwnerStack(v)
	},
	"getCurrentVNode": func(a ...any) any {
		if v := debug.GetCurrentVNode(); v != nil {
			return v
		}
		return nil
	},
	"resetPropWarnings": func(a ...any) any { debug.ResetPropWarnings(); return jsvalue.Undefined{} },
}

func init() {
	for k, f := range devtoolsapi.API {
		API[k] = f
	}
}

// Setup sends preact/debug's console output to the case's trace, and installs the devtools hook if the case asks
// for one.
func Setup(c *preactspec.Case, env *preactspec.Env) {
	debug.ConsoleError = func(args ...any) { env.Console("error", args...) }
	debug.ConsoleWarn = func(args ...any) { env.Console("warn", args...) }
	devtoolsapi.Setup(c, env)
}

func at(a []any, i int) any {
	if i < len(a) {
		return a[i]
	}
	return jsvalue.Undefined{}
}
