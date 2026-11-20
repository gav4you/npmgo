// Copyright (c) 2015-present Jason Miller. MIT License; see LICENSE.
// Translated to Go by the npmgo contributors from preact 10.28.4, hooks/src/index.js (the behaviour of
// hooks/dist/hooks.js).

// Package hooks is preact/hooks: the hooks API for preact's function components. Importing it installs its
// option hooks on preact.Options, as loading the module does. Like JavaScript, it keeps the component being
// rendered in package state, so renders must not run on several goroutines at once.
package hooks

import (
	"strconv"

	"github.com/gav4you/npmgo/internal/js"
	"github.com/gav4you/npmgo/internal/jsnum"
	"github.com/gav4you/npmgo/internal/jsvalue"
	"github.com/gav4you/npmgo/internal/modstate"
	"github.com/gav4you/npmgo/pkgs/preact"
)

var (
	// currentIndex is the index of the next hook of the component being rendered.
	currentIndex int
	// currentComponent is the component being rendered (nil: null); componentUndefined is set while it is still
	// undefined (before the first render).
	currentComponent   *preact.Component
	componentUndefined = true
	// previousComponent is the component rendered last.
	previousComponent *preact.Component
	// currentHook is the kind of hook that called getHookState, for options._hook (0: the caller's own).
	currentHook int
	// afterPaintEffects are the components with effects to run after the next paint.
	afterPaintEffects []*preact.Component
	// prevRaf is the requestAnimationFrame option in effect when effects were last scheduled.
	prevRaf func(cb func())

	options = preact.Options

	oldBeforeDiff    func(*preact.VNode)
	oldBeforeRender  func(*preact.VNode)
	oldAfterDiff     func(*preact.VNode)
	oldCommit        func(*preact.VNode, []*preact.Component)
	oldBeforeUnmount func(*preact.VNode)
	oldRoot          func(any, preact.Node)
)

// rafTimeout is RAF_TIMEOUT: the minimum timeout for requestAnimationFrame, to ensure that the callback is invoked
// after the next frame. 35ms is based on a 30hz refresh rate, which is the minimum rate for a smooth user
// experience.
const rafTimeout = 35

func init() {
	oldBeforeDiff = options.Diff
	oldBeforeRender = options.Render
	oldAfterDiff = options.Diffed
	oldCommit = options.Commit
	oldBeforeUnmount = options.Unmount
	oldRoot = options.Root

	options.Diff = beforeDiff
	options.Root = root
	options.Render = beforeRender
	options.Diffed = afterDiff
	options.Commit = commit
	options.Unmount = beforeUnmount

	modstate.Register(resetState)
}

// resetState puts the module state back as a fresh load leaves it (see internal/modstate).
func resetState() {
	currentIndex = 0
	currentComponent = nil
	componentUndefined = true
	previousComponent = nil
	currentHook = 0
	afterPaintEffects = nil
	prevRaf = nil
}

// setCurrent sets currentComponent (nil is null).
func setCurrent(c *preact.Component) {
	currentComponent = c
	componentUndefined = false
}

// current is currentComponent, for reading its properties: it throws V8's TypeError for null or undefined.
func current(key string) *preact.Component {
	if currentComponent == nil {
		var v any
		if componentUndefined {
			v = jsvalue.Undefined{}
		}
		panic(js.ReadError(v, key))
	}
	return currentComponent
}

// componentValue is currentComponent as a JavaScript value.
func componentValue() *preact.Component { return currentComponent }

func beforeDiff(vnode *preact.VNode) {
	setCurrent(nil)
	if oldBeforeDiff != nil {
		oldBeforeDiff(vnode)
	}
}

func root(vnode any, parentDom preact.Node) {
	if js.Truthy(vnode) {
		if old, ok := js.Get(parentDom, "__k").(*preact.VNode); ok && old != nil && old.Mask != nil {
			if v, ok := vnode.(*preact.VNode); ok {
				v.Mask = old.Mask
			}
		}
	}

	if oldRoot != nil {
		oldRoot(vnode, parentDom)
	}
}

func beforeRender(vnode *preact.VNode) {
	if oldBeforeRender != nil {
		oldBeforeRender(vnode)
	}

	setCurrent(vnode.Component)
	currentIndex = 0

	if currentComponent == nil {
		panic(js.ReadError(nil, "__H"))
	}
	hooks := currentComponent.Hooks
	if hooks != nil {
		if previousComponent == currentComponent {
			hooks.PendingEffects = []*preact.HookState{}
			currentComponent.RenderCallbacks = []any{}
			for _, hookItem := range hooks.List {
				if js.Truthy(hookItem.NextValue) {
					hookItem.Value = hookItem.NextValue
				}
				hookItem.PendingArgs = nil
				hookItem.NextValue = nil
			}
		} else {
			for _, h := range hooks.PendingEffects {
				invokeCleanup(h)
			}
			for _, h := range hooks.PendingEffects {
				invokeEffect(h)
			}
			hooks.PendingEffects = []*preact.HookState{}
			currentIndex = 0
		}
	}
	previousComponent = currentComponent
}

func afterDiff(vnode *preact.VNode) {
	if oldAfterDiff != nil {
		oldAfterDiff(vnode)
	}

	c := vnode.Component
	if c != nil && c.Hooks != nil {
		if len(c.Hooks.PendingEffects) > 0 {
			afterPaintEffects = append(afterPaintEffects, c)
			afterPaint(len(afterPaintEffects))
		}
		for _, hookItem := range c.Hooks.List {
			if js.Truthy(hookItem.PendingArgs) {
				hookItem.Args = hookItem.PendingArgs
			}
			hookItem.PendingArgs = nil
		}
	}
	previousComponent = nil
	setCurrent(nil)
}

func commit(vnode *preact.VNode, commitQueue []*preact.Component) {
	queue := commitQueue
	for _, component := range commitQueue {
		thrown, threw := try(func() {
			for _, cb := range component.RenderCallbacks {
				invokeCleanupOf(cb)
			}
			kept := []any{}
			for _, cb := range component.RenderCallbacks {
				if h, ok := cb.(*preact.HookState); ok && js.Truthy(h.Value) {
					invokeEffect(h)
					continue
				}
				kept = append(kept, cb)
			}
			component.RenderCallbacks = kept
		})
		if threw {
			// commitQueue.some(c => ...) reads the variable the line below empties: after the first throw of
			// a commit, a second one clears nothing.
			for _, c := range queue {
				if c.RenderCallbacks != nil {
					c.RenderCallbacks = []any{}
				}
			}
			queue = []*preact.Component{}
			options.CatchError(thrown, component.VNode, nil, jsvalue.Undefined{})
		}
	}

	if oldCommit != nil {
		oldCommit(vnode, queue)
	}
}

func beforeUnmount(vnode *preact.VNode) {
	if oldBeforeUnmount != nil {
		oldBeforeUnmount(vnode)
	}

	c := vnode.Component
	if c != nil && c.Hooks != nil {
		var hasErrored any
		for _, s := range c.Hooks.List {
			if thrown, threw := try(func() { invokeCleanup(s) }); threw {
				hasErrored = thrown
			}
		}
		c.Hooks = nil
		if js.Truthy(hasErrored) {
			options.CatchError(hasErrored, c.VNode, nil, jsvalue.Undefined{})
		}
	}
}

// getHookState gets a hook's state from the current component: index is the hook's index, kind its kind (the
// number options._hook receives).
func getHookState(index int, kind int) *preact.HookState {
	if options.Hook != nil {
		k := currentHook
		if k == 0 {
			k = kind
		}
		options.Hook(componentValue(), index, k)
	}
	currentHook = 0

	// Largely inspired by:
	// * https://github.com/michael-klein/funcy.js/blob/f6be73468e6ec46b0ff5aa3cc4c9baf72a29025a/src/hooks/core_hooks.mjs
	// * https://github.com/michael-klein/funcy.js/blob/650beaa58c43c33a74820a3c98b3c7079cf2e333/src/renderer.mjs
	// Other implementations to look at:
	// * https://codesandbox.io/s/mnox05qp8
	c := current("__H")
	if c.Hooks == nil {
		c.Hooks = &preact.HooksState{List: []*preact.HookState{}, PendingEffects: []*preact.HookState{}}
	}
	hooks := c.Hooks

	if index >= len(hooks.List) {
		hooks.List = append(hooks.List, &preact.HookState{})
	}

	return hooks.List[index]
}

// nextIndex is currentIndex++.
func nextIndex() int {
	i := currentIndex
	currentIndex++
	return i
}

// UseState is useState(initialState): [state, setState]. initialState may be a function that computes it.
func UseState(initialState ...any) []any {
	currentHook = 1
	return UseReducer(invokeOrReturnFunc, arg(initialState, 0))
}

// invokeOrReturnFunc is invokeOrReturn as a reducer value.
var invokeOrReturnFunc = func(arg, f any) any { return invokeOrReturn(arg, f) }

// UseReducer is useReducer(reducer, initialState, init): [state, dispatch].
func UseReducer(reducer, initialState any, init ...any) []any {
	hookState := getHookState(nextIndex(), 2)
	hookState.Reducer = reducer
	if hookState.Component == nil {
		var first any
		if initFn := arg(init, 0); js.Truthy(initFn) {
			first = js.Call(initFn, "o", initialState)
		} else {
			first = invokeOrReturn(jsvalue.Undefined{}, initialState)
		}
		dispatch := func(action any) {
			var currentValue any
			if js.Truthy(hookState.NextValue) {
				currentValue = js.Get(hookState.NextValue, "0")
			} else {
				currentValue = js.Get(hookState.Value, "0")
			}
			nextValue := preact.CallMethod(hookState.Reducer, hookState, "i.t", currentValue, action)

			if !js.Same(currentValue, nextValue) {
				hookState.NextValue = []any{nextValue, js.Get(hookState.Value, "1")}
				hookState.Component.SetState(&jsvalue.Object{})
			}
		}
		hookState.Value = []any{first, dispatch}

		hookState.Component = current("__f")

		if !currentComponent.HasScuFromHooks {
			c := currentComponent
			c.HasScuFromHooks = true
			prevScu := c.ShouldComponentUpdate
			prevCWU := c.GetComponentWillUpdate()

			// This SCU has the purpose of bailing out after repeated updates
			// to stateful hooks.
			// we store the next value in _nextValue[0] and keep doing that for all
			// state setters, if we have next states and
			// all next states within a component end up being equal to their original state
			// we are safe to bail out for this specific component.
			updateHookState := func(p, s, ctx any) any {
				if hookState.Component.Hooks == nil {
					return true
				}

				var stateHooks []*preact.HookState
				for _, x := range hookState.Component.Hooks.List {
					if x.Component != nil || js.Truthy(x.Cleanup) {
						// _component and _cleanup are the same property (__c) in the dist build
						stateHooks = append(stateHooks, x)
					}
				}

				allHooksEmpty := true
				for _, x := range stateHooks {
					if js.Truthy(x.NextValue) {
						allHooksEmpty = false
						break
					}
				}
				// When we have no updated hooks in the component we invoke the previous SCU or
				// traverse the VDOM tree further.
				if allHooksEmpty {
					if prevScu == nil {
						return true
					}
					return prevScu(p, s, ctx)
				}

				// We check whether we have components with a nextValue set that
				// have values that aren't equal to one another this pushes
				// us to update further down the tree
				shouldUpdate := !js.Same(hookState.Component.Props, p)
				for _, hookItem := range stateHooks {
					if js.Truthy(hookItem.NextValue) {
						currentValue := js.Get(hookItem.Value, "0")
						hookItem.Value = hookItem.NextValue
						hookItem.NextValue = nil
						if !js.Same(currentValue, js.Get(hookItem.Value, "0")) {
							shouldUpdate = true
						}
					}
				}

				if prevScu != nil {
					if r := prevScu(p, s, ctx); js.Truthy(r) {
						return r
					}
				}
				return shouldUpdate
			}

			// If we're dealing with a forced update `shouldComponentUpdate` will
			// not be called. But we use that to update the hook values, so we
			// need to call it.
			c.ComponentWillUpdate = func(p, s, ctx any) {
				if c.Force {
					tmp := prevScu
					// Clear to avoid other sCU hooks from being called
					prevScu = nil
					updateHookState(p, s, ctx)
					prevScu = tmp
				}

				if prevCWU != nil {
					prevCWU(p, s, ctx)
				}
			}

			c.ShouldComponentUpdate = updateHookState
		}
	}

	if js.Truthy(hookState.NextValue) {
		return hookState.NextValue.([]any)
	}
	return hookState.Value.([]any)
}

// UseEffect is useEffect(callback, args): callback runs after the next paint when args changed (args nil or
// undefined: after every render). A function it returns is the cleanup.
func UseEffect(callback any, args ...any) {
	state := getHookState(nextIndex(), 3)
	deps := arg(args, 0)
	if !options.SkipEffects && argsChanged(state.Args, deps) {
		state.Value = callback
		state.PendingArgs = deps

		c := current("__H")
		c.Hooks.PendingEffects = append(c.Hooks.PendingEffects, state)
	}
}

// UseLayoutEffect is useLayoutEffect(callback, args): like UseEffect, but the callback runs when the render
// commits.
func UseLayoutEffect(callback any, args ...any) {
	state := getHookState(nextIndex(), 4)
	deps := arg(args, 0)
	if !options.SkipEffects && argsChanged(state.Args, deps) {
		state.Value = callback
		state.PendingArgs = deps

		c := current("__h")
		c.RenderCallbacks = append(c.RenderCallbacks, state)
	}
}

// UseRef is useRef(initialValue): an object {current} that lives as long as the component.
func UseRef(initialValue ...any) any {
	currentHook = 5
	v := arg(initialValue, 0)
	return UseMemo(func() any { return &preact.Ref{Current: v} }, []any{})
}

// UseImperativeHandle is useImperativeHandle(ref, createHandle, args): it sets ref to createHandle()'s result
// when the render commits.
func UseImperativeHandle(ref, createHandle any, args ...any) {
	currentHook = 6
	deps := arg(args, 0)
	var effectArgs any = deps
	if d, ok := deps.(string); ok {
		// String.prototype.concat: the dependencies become one string (which the next render cannot compare)
		effectArgs = d + jsvalue.ToString(ref)
	} else if !jsvalue.IsNullish(deps) {
		// args.concat(ref): a new array; an array ref is spread into it
		if !jsvalue.IsArray(deps) {
			panic(js.NotAFunction("r.concat"))
		}
		list := append([]any{}, jsvalue.Items(deps)...)
		if jsvalue.IsArray(ref) {
			list = append(list, jsvalue.Items(ref)...)
		} else {
			list = append(list, ref)
		}
		effectArgs = list
	}
	UseLayoutEffect(func() any {
		if js.IsFunction(ref) {
			result := js.Call(ref, "n", js.Call(createHandle, "t"))
			return func() any {
				js.Call(ref, "n", nil)
				if js.Truthy(result) && js.IsFunction(result) {
					js.Call(result, "r")
				}
				return jsvalue.Undefined{}
			}
		} else if js.Truthy(ref) {
			js.Set(ref, "current", js.Call(createHandle, "t"))
			return func() any {
				js.Set(ref, "current", nil)
				return nil
			}
		}
		return jsvalue.Undefined{}
	}, effectArgs)
}

// UseMemo is useMemo(factory, args): factory()'s result, computed again when args change.
func UseMemo(factory any, args ...any) any {
	state := getHookState(nextIndex(), 7)
	deps := arg(args, 0)
	if argsChanged(state.Args, deps) {
		state.Value = js.Call(factory, "t")
		state.Args = deps
		state.Factory = factory
	}

	return state.Value
}

// UseCallback is useCallback(callback, args): callback, kept while args do not change.
func UseCallback(callback any, args ...any) any {
	currentHook = 8
	return UseMemo(func() any { return callback }, arg(args, 0))
}

// UseContext is useContext(context): the value of the nearest provider of context, or its default value.
func UseContext(context *preact.Context) any {
	c := current("context")
	provider := js.Get(c.Context, context.ID)
	// We could skip this call here, but than we'd not call
	// `options._hook`. We need to do that in order to make
	// the devtools aware of this hook.
	state := getHookState(nextIndex(), 9)
	// The devtools needs access to the context object to
	// be able to pull of the default value when no provider
	// is present in the tree.
	state.Context = context
	if !js.Truthy(provider) {
		return context.DefaultValue
	}
	// This is probably not safe to convert to "!"
	if jsvalue.IsNullish(state.Value) {
		state.Value = true
		preact.Subscribe(provider, currentComponent, "u.sub")
	}
	return preact.ProviderValue(provider, "u")
}

// UseDebugValue is useDebugValue(value, formatter): a label for the devtools.
func UseDebugValue(value any, formatter ...any) {
	if options.UseDebugValue != nil {
		if f := arg(formatter, 0); js.Truthy(f) {
			value = js.Call(f, "t", value)
		}
		options.UseDebugValue(value)
	}
}

// UseErrorBoundary is useErrorBoundary(cb): [error, resetError]; the component catches the errors of its
// children, and cb (if given) is called with each.
func UseErrorBoundary(cb ...any) []any {
	state := getHookState(nextIndex(), 10)
	errState := UseState()
	state.Value = arg(cb, 0)
	c := current("componentDidCatch")
	if c.ComponentDidCatch == nil {
		c.ComponentDidCatch = func(err, errorInfo any) {
			if js.Truthy(state.Value) {
				preact.CallMethod(state.Value, state, "u.__", err, errorInfo)
			}
			js.Call(errState[1], "o[1]", err)
		}
	}
	return []any{
		errState[0],
		func() { js.Call(errState[1], "o[1]", jsvalue.Undefined{}) },
	}
}

// UseId is useId(): an id unique within the root (or the nearest async boundary), stable across renders.
func UseId() string {
	state := getHookState(nextIndex(), 11)
	if !js.Truthy(state.Value) {
		// Grab either the root node or the nearest async boundary node.
		root := preact.MaskRoot(current("__v").VNode)

		if root.Mask == nil {
			root.Mask = &[2]float64{0, 0}
		}
		mask := root.Mask
		state.Value = "P" + jsnum.String(mask[0]) + "-" + jsnum.String(mask[1])
		mask[1]++
	}

	return jsvalue.ToString(state.Value)
}

// flushAfterPaintEffects runs the effects of the components queued for after the paint.
func flushAfterPaintEffects() {
	for len(afterPaintEffects) > 0 {
		component := afterPaintEffects[0]
		afterPaintEffects = afterPaintEffects[1:]
		hooks := component.Hooks
		if component.ParentDom == nil || hooks == nil {
			continue
		}
		thrown, threw := try(func() {
			for _, h := range hooks.PendingEffects {
				invokeCleanup(h)
			}
			for _, h := range hooks.PendingEffects {
				invokeEffect(h)
			}
			hooks.PendingEffects = []*preact.HookState{}
		})
		if threw {
			hooks.PendingEffects = []*preact.HookState{}
			options.CatchError(thrown, component.VNode, nil, jsvalue.Undefined{})
		}
	}
}

// afterNextFrame schedules callback after the browser has had a chance to paint a new frame: with
// requestAnimationFrame and setTimeout, or with a timeout alone where there is no requestAnimationFrame (Node).
func afterNextFrame(callback func()) {
	host := preact.CurrentHost
	if host == nil {
		panic("preact: no CurrentHost set (the microtask queue and timers preact schedules on)")
	}
	raf, hasRAF := host.(preact.AnimationFrameHost)
	var timeout, frame any
	done := func() {
		host.ClearTimeout(timeout)
		if hasRAF {
			raf.CancelAnimationFrame(frame)
		}
		host.SetTimeout(callback, 0)
	}
	timeout = host.SetTimeout(done, rafTimeout)

	if hasRAF {
		frame = raf.RequestAnimationFrame(done)
	}
}

// afterPaint schedules the flush of afterPaintEffects after the browser paints. Note: if someone used
// options.debounceRendering = requestAnimationFrame, then effects will ALWAYS run on the NEXT frame instead of the
// current one, incurring a ~16ms delay. Perhaps this is not such a big deal.
func afterPaint(newQueueLength int) {
	if newQueueLength == 1 || !sameFunc(prevRaf, options.RequestAnimationFrame) {
		prevRaf = options.RequestAnimationFrame
		if prevRaf != nil {
			prevRaf(flushAfterPaintEffects)
		} else {
			afterNextFrame(flushAfterPaintEffects)
		}
	}
}

// invokeCleanup runs a hook's cleanup. A hook cleanup can introduce a call to render which creates a new root,
// this will call options.vnode and move the currentComponent away.
func invokeCleanup(hook *preact.HookState) {
	comp, undef := currentComponent, componentUndefined
	cleanup := hook.Cleanup
	if js.IsFunction(cleanup) {
		hook.Cleanup = nil
		js.Call(cleanup, "u")
	}

	currentComponent, componentUndefined = comp, undef
}

// invokeCleanupOf is invokeCleanup for an entry of _renderCallbacks: a layout effect's slot, or a callback
// function (whose _cleanup, a property it never has, is undefined).
func invokeCleanupOf(cb any) {
	if h, ok := cb.(*preact.HookState); ok {
		invokeCleanup(h)
	}
}

// invokeEffect invokes a hook's effect (hook._value(), a method call of the hook slot). A hook call can introduce
// a call to render which creates a new root, this will call options.vnode and move the currentComponent away.
func invokeEffect(hook *preact.HookState) {
	comp, undef := currentComponent, componentUndefined
	hook.Cleanup = preact.CallMethod(hook.Value, hook, "n.__")
	currentComponent, componentUndefined = comp, undef
}

// argsChanged reports whether a hook's dependencies changed:
//
//	!oldArgs || oldArgs.length !== newArgs.length || newArgs.some((arg, index) => arg !== oldArgs[index])
//
// Dependencies that are not an array throw as in JavaScript once there are old ones to compare them with: a
// missing list has no length to read, and a string or a number of the same length has no some method.
func argsChanged(oldArgs, newArgs any) bool {
	if !js.Truthy(oldArgs) {
		return true
	}
	if !js.Same(js.Get(oldArgs, "length"), js.Get(newArgs, "length")) {
		return true
	}
	if !jsvalue.IsArray(newArgs) {
		panic(js.NotAFunction("t.some"))
	}
	for i, a := range jsvalue.Items(newArgs) {
		if !js.Same(a, js.Get(oldArgs, strconv.Itoa(i))) {
			return true
		}
	}
	return false
}

// invokeOrReturn is f(arg) for a function f, otherwise f.
func invokeOrReturn(arg, f any) any {
	if js.IsFunction(f) {
		return js.Call(f, "t", arg)
	}
	return f
}

// arg is args[i], undefined past the end.
func arg(args []any, i int) any {
	if i < len(args) {
		return args[i]
	}
	return jsvalue.Undefined{}
}

// sameFunc compares two option functions by identity (nil is undefined).
func sameFunc(a, b func(cb func())) bool {
	if a == nil || b == nil {
		return a == nil && b == nil
	}
	return js.Same(a, b)
}

// try runs f as a JavaScript try block: it returns the thrown value when f throws.
func try(f func()) (thrown any, threw bool) {
	defer func() {
		if r := recover(); r != nil {
			thrown, threw = preact.Caught(r), true
		}
	}()
	f()
	return nil, false
}
