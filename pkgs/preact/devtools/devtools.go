// Copyright (c) 2015-present Jason Miller. MIT License; see LICENSE.
// Translated to Go by the npmgo contributors from preact 10.28.4, devtools/src/index.js and
// devtools/src/devtools.js (the behaviour of devtools/dist/devtools.js).

// Package devtools is preact/devtools: it attaches preact to the Preact Devtools browser extension's global hook
// when one is installed, and provides addHookName. Importing it runs initDevTools, as loading the module does.
package devtools

import (
	"github.com/gav4you/npmgo/internal/jsvalue"
	"github.com/gav4you/npmgo/internal/modstate"
	"github.com/gav4you/npmgo/pkgs/preact"
)

// Hook is the devtools extension's global hook (globalThis.__PREACT_DEVTOOLS__).
type Hook interface {
	// AttachPreact is attachPreact(version, options, {Fragment, Component}).
	AttachPreact(version string, options *preact.OptionsType, fragment, component any)
}

// PREACT_DEVTOOLS is globalThis.__PREACT_DEVTOOLS__ (nil: not installed). Set it before this package's init
// (or before modstate.Reset, which loads the module again) for preact to attach to it.
var PREACT_DEVTOOLS Hook

func init() {
	initDevTools()
	modstate.Register(initDevTools)
}

// initDevTools attaches preact to the global hook, if there is one.
func initDevTools() {
	if PREACT_DEVTOOLS != nil && !jsvalue.IsNull(PREACT_DEVTOOLS) {
		PREACT_DEVTOOLS.AttachPreact("10.28.4", preact.Options, preact.Fragment, preact.ComponentClass)
	}
}

// AddHookName is addHookName(value, name): it displays a custom label for a custom hook in the devtools panel
// (through options._addHookName) and returns value.
func AddHookName(value any, name any) any {
	if preact.Options.AddHookName != nil {
		preact.Options.AddHookName(name)
	}
	return value
}
