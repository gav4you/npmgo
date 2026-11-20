// Package devtoolsapi is preact/devtools' API as the parity cases call it (see internal/preactspec), and the
// devtools global hook a case can install.
//
// Written for this project (MIT, Copyright (c) 2026 npmgo contributors).
package devtoolsapi

import (
	"strings"

	"github.com/gav4you/npmgo/internal/jsvalue"
	"github.com/gav4you/npmgo/internal/preactspec"
	"github.com/gav4you/npmgo/pkgs/preact"
	"github.com/gav4you/npmgo/pkgs/preact/devtools"
)

// API is preact/devtools' functions as the cases call them.
var API = map[string]preactspec.Func{
	"addHookName": func(a ...any) any { return devtools.AddHookName(at(a, 0), at(a, 1)) },
}

// Setup installs the devtools global hook for a case that asks for one (and removes it otherwise).
func Setup(c *preactspec.Case, env *preactspec.Env) {
	devtools.PREACT_DEVTOOLS = nil
	if c.DevtoolsHook {
		devtools.PREACT_DEVTOOLS = &hook{env}
	}
}

// hook records attachPreact as the oracle's hook does.
type hook struct{ env *preactspec.Env }

func (h *hook) AttachPreact(version string, options *preact.OptionsType, fragment, component any) {
	h.env.Rec("devtools.attachPreact " + h.env.Enc(version) + " object " + strings.Join([]string{"Fragment", "Component"}, ","))
}

func at(a []any, i int) any {
	if i < len(a) {
		return a[i]
	}
	return jsvalue.Undefined{}
}
