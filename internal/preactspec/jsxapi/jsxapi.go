// Package jsxapi is preact/jsx-runtime's API as the parity cases call it (see internal/preactspec).
//
// Written for this project (MIT, Copyright (c) 2026 npmgo contributors).
package jsxapi

import (
	"github.com/gav4you/npmgo/internal/jsvalue"
	"github.com/gav4you/npmgo/internal/preactspec"
	jsxruntime "github.com/gav4you/npmgo/pkgs/preact/jsx-runtime"
)

// API is preact/jsx-runtime's functions as the cases call them.
var API = map[string]preactspec.Func{
	"jsx":         jsx,
	"jsxs":        jsx,
	"jsxDEV":      jsx,
	"jsxTemplate": func(a ...any) any { return jsxruntime.JsxTemplate(at(a, 0), rest(a, 1)...) },
	"jsxAttr":     func(a ...any) any { return jsxruntime.JsxAttr(jsvalue.ToString(at(a, 0)), at(a, 1)) },
	"jsxEscape":   func(a ...any) any { return jsxruntime.JsxEscape(at(a, 0)) },
}

func jsx(a ...any) any { return jsxruntime.Jsx(at(a, 0), at(a, 1), rest(a, 2)...) }

func at(a []any, i int) any {
	if i < len(a) {
		return a[i]
	}
	return jsvalue.Undefined{}
}

func rest(a []any, i int) []any {
	if i < len(a) {
		return a[i:]
	}
	return nil
}
