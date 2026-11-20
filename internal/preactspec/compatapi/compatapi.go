// Package compatapi is preact/compat's API (with preact/compat/client's and preact/compat/scheduler's) as the
// parity cases call it (see internal/preactspec).
//
// Written for this project (MIT, Copyright (c) 2026 npmgo contributors).
package compatapi

import (
	"github.com/gav4you/npmgo/internal/jsvalue"
	"github.com/gav4you/npmgo/internal/preactspec"
	"github.com/gav4you/npmgo/internal/preactspec/hooksapi"
	"github.com/gav4you/npmgo/pkgs/preact"
	"github.com/gav4you/npmgo/pkgs/preact/compat"
	"github.com/gav4you/npmgo/pkgs/preact/compat/scheduler"
)

// API is preact/compat's functions as the cases call them, with preact/hooks' (compat re-exports them).
var API = map[string]preactspec.Func{
	"memo":                   func(a ...any) any { return compat.Memo(at(a, 0), rest(a, 1)...) },
	"forwardRef":             func(a ...any) any { return compat.ForwardRef(at(a, 0)) },
	"lazy":                   func(a ...any) any { return compat.Lazy(at(a, 0)) },
	"createPortal":           func(a ...any) any { return compat.CreatePortal(at(a, 0), at(a, 1)) },
	"unmountComponentAtNode": func(a ...any) any { return compat.UnmountComponentAtNode(node(at(a, 0))) },
	"findDOMNode":            func(a ...any) any { return compat.FindDOMNode(at(a, 0)) },
	"flushSync":              func(a ...any) any { return compat.FlushSync(at(a, 0), at(a, 1)) },
	"unstable_batchedUpdates": func(a ...any) any {
		return compat.UnstableBatchedUpdates(at(a, 0), at(a, 1))
	},
	"isElement":            func(a ...any) any { return compat.IsElement(at(a, 0)) },
	"isFragment":           func(a ...any) any { return compat.IsFragment(at(a, 0)) },
	"isMemo":               func(a ...any) any { return compat.IsMemo(at(a, 0)) },
	"createFactory":        func(a ...any) any { return compat.CreateFactory(at(a, 0)) },
	"startTransition":      func(a ...any) any { compat.StartTransition(at(a, 0)); return undef },
	"useTransition":        func(a ...any) any { return compat.UseTransition() },
	"useDeferredValue":     func(a ...any) any { return compat.UseDeferredValue(at(a, 0)) },
	"useInsertionEffect":   func(a ...any) any { compat.UseInsertionEffect(at(a, 0), rest(a, 1)...); return undef },
	"useSyncExternalStore": func(a ...any) any { return compat.UseSyncExternalStore(at(a, 0), at(a, 1)) },
	"compat.render":        func(a ...any) any { return compat.Render(at(a, 0), node(at(a, 1)), rest(a, 2)...) },
	"compat.hydrate":       func(a ...any) any { return compat.Hydrate(at(a, 0), node(at(a, 1)), rest(a, 2)...) },
	"compat.isValidElement": func(a ...any) any {
		return compat.IsValidElement(at(a, 0))
	},
	"compat.cloneElement":  func(a ...any) any { return compat.CloneElement(at(a, 0), rest(a, 1)...) },
	"compat.createElement": func(a ...any) any { return createElement(a) },
	"Children.map":         func(a ...any) any { return compat.Children.Map(at(a, 0), at(a, 1)) },
	"Children.forEach":     func(a ...any) any { return compat.Children.ForEach(at(a, 0), at(a, 1)) },
	"Children.count":       func(a ...any) any { return float64(compat.Children.Count(at(a, 0))) },
	"Children.only":        func(a ...any) any { return compat.Children.Only(at(a, 0)) },
	"Children.toArray":     func(a ...any) any { return jsvalue.NewArray(compat.Children.ToArray(at(a, 0))...) },
	"readContext":          func(a ...any) any { return compat.ReadContext(at(a, 0).(*preact.Context)) },
	"createRoot":           func(a ...any) any { return &root{compat.CreateRoot(node(at(a, 0)))} },
	"hydrateRoot":          func(a ...any) any { return &root{compat.HydrateRoot(node(at(a, 0)), at(a, 1))} },
	"scheduler.unstable_runWithPriority": func(a ...any) any {
		return scheduler.UnstableRunWithPriority(at(a, 0), at(a, 1))
	},
	"scheduler.unstable_now": func(a ...any) any { return scheduler.UnstableNow() },
}

// Values are preact/compat's values the cases use.
var Values = []preactspec.Value{
	{Name: "PureComponent", Value: compat.PureComponent},
	{Name: "Suspense", Value: compat.Suspense},
	{Name: "SuspenseList", Value: compat.SuspenseList},
	{Name: "StrictMode", Value: compat.StrictMode},
	{Name: "version", Value: compat.Version},
	// preact/compat/scheduler: its numeric exports, and the names of all its exports in the module's order
	{Name: "scheduler", Value: jsvalue.NewObject(
		"unstable_ImmediatePriority", float64(scheduler.UnstableImmediatePriority),
		"unstable_UserBlockingPriority", float64(scheduler.UnstableUserBlockingPriority),
		"unstable_NormalPriority", float64(scheduler.UnstableNormalPriority),
		"unstable_LowPriority", float64(scheduler.UnstableLowPriority),
		"unstable_IdlePriority", float64(scheduler.UnstableIdlePriority))},
	{Name: "schedulerExports", Value: []any{"unstable_ImmediatePriority", "unstable_UserBlockingPriority",
		"unstable_NormalPriority", "unstable_LowPriority", "unstable_IdlePriority", "unstable_runWithPriority", "unstable_now"}},
}

func init() {
	for k, f := range hooksapi.API {
		API[k] = f
	}
}

// root is a compat root as an object with render and unmount methods.
type root struct{ r *compat.Root }

func (r *root) Get(name string) any {
	switch name {
	case "render":
		return func(children any) any { r.r.Render(children); return undef }
	case "unmount":
		return func() any { r.r.Unmount(); return undef }
	}
	return undef
}

var undef = jsvalue.Undefined{}

func node(v any) preact.Node {
	n, _ := v.(preact.Node)
	return n
}

func createElement(a []any) any {
	switch len(a) {
	case 0:
		return preact.CreateElement(undef, undef)
	case 1:
		return preact.CreateElement(a[0], undef)
	}
	return preact.CreateElement(a[0], a[1], a[2:]...)
}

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
