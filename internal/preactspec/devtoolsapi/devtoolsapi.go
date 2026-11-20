// Package devtoolsapi is preact/devtools' API as the parity cases call it (see internal/preactspec), and the
// devtools global hook a case can install.
//
// Written for this project (MIT, Copyright (c) 2026 npmgo contributors).
package devtoolsapi

import (
	"strings"

	"github.com/gav4you/npmgo/internal/js"
	"github.com/gav4you/npmgo/internal/jsvalue"
	"github.com/gav4you/npmgo/internal/preactspec"
	"github.com/gav4you/npmgo/pkgs/preact"
	"github.com/gav4you/npmgo/pkgs/preact/devtools"
)

// API is preact/devtools' functions as the cases call them.
var API = map[string]preactspec.Func{
	"addHookName": func(a ...any) any { return devtools.AddHookName(at(a, 0), at(a, 1)) },
	// devtoolsAttached reports whether the hook was attached with preact's options, Fragment and Component (null
	// when it was not attached).
	"devtoolsAttached": func(a ...any) any {
		h := attached
		if h == nil || !h.called {
			return nil
		}
		return jsvalue.NewArray(h.options == preact.Options, js.Same(h.fragment, preact.Fragment), js.Same(h.component, preact.ComponentClass))
	},
}

// attached is the hook of the running case.
var attached *hook

// Setup installs the devtools global hook for a case that asks for one (and removes it otherwise).
func Setup(c *preactspec.Case, env *preactspec.Env) {
	devtools.PREACT_DEVTOOLS, attached = nil, nil
	if c.DevtoolsHook {
		attached = &hook{env: env}
		devtools.PREACT_DEVTOOLS = attached
	}
}

// hook records attachPreact as the oracle's hook does, and keeps what it was called with.
type hook struct {
	env                 *preactspec.Env
	called              bool
	options             *preact.OptionsType
	fragment, component any
}

func (h *hook) AttachPreact(version string, options *preact.OptionsType, fragment, component any) {
	h.called, h.options, h.fragment, h.component = true, options, fragment, component
	// typeof options, and the keys of the object of internals (the two the Go hook receives as arguments)
	typeOf := "object"
	if options == nil {
		typeOf = "undefined"
	}
	h.env.Rec("devtools.attachPreact " + h.env.Enc(version) + " " + typeOf + " " + strings.Join([]string{"Fragment", "Component"}, ","))
}

func at(a []any, i int) any {
	if i < len(a) {
		return a[i]
	}
	return jsvalue.Undefined{}
}
