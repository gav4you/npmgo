// Package hooksapi is preact/hooks' API as the parity cases call it (see internal/preactspec): the configurations
// whose tests link preact/hooks use it.
//
// Written for this project (MIT, Copyright (c) 2026 npmgo contributors).
package hooksapi

import (
	"github.com/gav4you/npmgo/internal/preactspec"
	"github.com/gav4you/npmgo/pkgs/preact"
	"github.com/gav4you/npmgo/pkgs/preact/hooks"
)

// API is preact/hooks' functions as the cases call them.
var API = map[string]preactspec.Func{
	"useState":   func(a ...any) any { return hooks.UseState(a...) },
	"useReducer": func(a ...any) any { return hooks.UseReducer(at(a, 0), at(a, 1), rest(a, 2)...) },
	"useEffect":  func(a ...any) any { hooks.UseEffect(at(a, 0), rest(a, 1)...); return undef },
	"useLayoutEffect": func(a ...any) any {
		hooks.UseLayoutEffect(at(a, 0), rest(a, 1)...)
		return undef
	},
	"useRef": func(a ...any) any { return hooks.UseRef(a...) },
	"useImperativeHandle": func(a ...any) any {
		hooks.UseImperativeHandle(at(a, 0), at(a, 1), rest(a, 2)...)
		return undef
	},
	"useMemo":          func(a ...any) any { return hooks.UseMemo(at(a, 0), rest(a, 1)...) },
	"useCallback":      func(a ...any) any { return hooks.UseCallback(at(a, 0), rest(a, 1)...) },
	"useContext":       func(a ...any) any { return hooks.UseContext(at(a, 0).(*preact.Context)) },
	"useDebugValue":    func(a ...any) any { hooks.UseDebugValue(at(a, 0), rest(a, 1)...); return undef },
	"useErrorBoundary": func(a ...any) any { return hooks.UseErrorBoundary(a...) },
	"useId":            func(a ...any) any { return hooks.UseId() },
}

var undef = preact.Undefined{}

func at(a []any, i int) any {
	if i < len(a) {
		return a[i]
	}
	return undef
}

func rest(a []any, i int) []any {
	if i < len(a) {
		return a[i:]
	}
	return nil
}
