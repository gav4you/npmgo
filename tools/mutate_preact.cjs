// Mutation check of the preact parity harness: applies each deliberate change below to the Go port (and to the
// runtime helpers and the fake DOM it runs on), runs the parity test of the configuration it targets, and restores
// the file with `git checkout -- <file>`. Every mutation should make the parity test fail ("caught").
//
// Run from the repository root, on a clean tree (it refuses otherwise, since it restores files from git):
//   node tools/mutate_preact.cjs [pattern]
// With an argument, only the mutations whose description matches that regular expression run.
// It exits with status 1 when a mutation survives, does not apply or does not build.
'use strict';
const fs = require('fs');
const path = require('path');
const { spawnSync } = require('child_process');

const root = process.cwd();
const status = spawnSync('git', ['status', '--porcelain'], { cwd: root, encoding: 'utf8' });
if (status.status !== 0) throw new Error('git status failed: ' + status.stderr);
if (status.stdout.trim() !== '') throw new Error('the working tree is not clean: commit or set aside your changes first');

const P = 'pkgs/preact';
const core = './' + P + '/', hooks = './' + P + '/hooks/', compat = './' + P + '/compat/', jsx = './' + P + '/jsx-runtime/';
const tu = './' + P + '/test-utils/', debug = './' + P + '/debug/', devtools = './' + P + '/devtools/';
const debugcompat = './internal/preactspec/debugcompat/';
// [description, file, text to replace (its first occurrence), replacement, package whose parity test must fail]
const M = [
  // core
  ['core: function components re-render at most 24 times', P + '/diff.go', 'if count++; count >= 25 {', 'if count++; count >= 24 {', core],
  ['core: keys compared with ===', P + '/children.go', 'if (inRange && oldVNode == nil && jsvalue.IsNullish(key)) ||\n\t\t(matched && js.Loose(key, oldVNode.key())', 'if (inRange && oldVNode == nil && jsvalue.IsNullish(key)) ||\n\t\t(matched && js.Same(key, oldVNode.key())', core],
  ['core: growing child lists skew the other way', P + '/children.go', 'if newChildrenLength > oldChildrenLength {\n\t\t\t\t\tskew--', 'if newChildrenLength > oldChildrenLength {\n\t\t\t\t\tskew++', core],
  ['core: moved vnodes are not marked for insertion', P + '/children.go', '\t\t\t\t// In the former two branches we know that it matches after skewing\n\t\t\t\tchildVNode.setFlags(childVNode.flags() | INSERT_VNODE)', '\t\t\t\t// In the former two branches we know that it matches after skewing', core],
  ['core: numeric styles get em', P + '/props.go', 'js.Set(style, key, js.ToString(value)+"px")', 'js.Set(style, key, js.ToString(value)+"em")', core],
  ['core: Capture suffix kept in event names', P + '/props.go', 'return name[:len(name)-len("capture")]', 'return name', core],
  ['core: tabIndex set as a property', P + '/props.go', '\t\tname != "tabIndex" &&\n', '', core],
  ['core: false data- attributes removed', P + '/props.go', '(!isFalse(value) || c4 == "-")', '(!isFalse(value) || c4 == "#")', core],
  ['core: the render queue in reverse depth order', P + '/component.go', 'return depthOf(rerenderQueue[i]) < depthOf(rerenderQueue[j])', 'return depthOf(rerenderQueue[i]) > depthOf(rerenderQueue[j])', core],
  ['core: setState callbacks dropped', P + '/component.go', 'c.StateCallbacks = append(c.StateCallbacks, callback)', '_ = callback', core],
  ['core: snapshot not passed to componentDidUpdate', P + '/diff.go', 'c.ComponentDidUpdate(oldProps, oldState, snapshot)', 'c.ComponentDidUpdate(oldProps, oldState, func() any { _ = snapshot; return nil }())', core],
  ['core: getDerivedStateFromProps result ignored', P + '/diff.go', 'assignInto(c.NextState, gdsfp(newProps, c.NextState))', 'gdsfp(newProps, c.NextState)', core],
  ['core: defaultProps fill null props too', P + '/create_element.go', 'if jsvalue.IsUndefined(js.Get(normalizedProps, i)) {', 'if jsvalue.IsNullish(js.Get(normalizedProps, i)) {', core],
  ['core: vnode ids step by 2', P + '/create_element.go', 'vnodeId++\n\t\tvnode.Original = vnodeId', 'vnodeId += 2\n\t\tvnode.Original = vnodeId', core],
  ['core: an error boundary always handles', P + '/catch_error.go', '\t\tif handled {\n\t\t\tcomponent.PendingError = component', '\t\tif handled || true {\n\t\t\tcomponent.PendingError = component', core],
  ['core: function ref cleanups not called', P + '/diff.go', '\t\t\tif hasRefUnmount {\n\t\t\t\tCallMethod(cleanup, ref, "n.__u")\n\t\t\t}', '', core],
  ['core: handlers attached during a dispatch run', P + '/props.go', 'if jsvalue.ToNumber(dispatched) < jsvalue.ToNumber(attached) {', 'if jsvalue.ToNumber(dispatched) < jsvalue.ToNumber(attached)-1 {', core],
  ['core: hydration diffs props', P + '/diff.go', '(!isHydrating || js.IsFunction(value)) && !js.Same(js.Get(oldProps, i), value)', '!js.Same(js.Get(oldProps, i), value)', core],
  ['core: provider updates use ===', P + '/create_context.go', 'if !js.Loose(js.Get(this.Props, "value"), js.Get(nextProps, "value")) {', 'if !js.Same(js.Get(this.Props, "value"), js.Get(nextProps, "value")) {', core],
  ['core: dangerouslySetInnerHTML re-applied every render', P + '/diff.go', '\t\t\tif !isHydrating &&\n\t\t\t\t(!js.Truthy(oldHtml) ||', '\t\t\tif !isHydrating &&\n\t\t\t\t(true ||', core],
  // (undefined and null DOM pointers)
  ['core: a suspended vnode hands back a null oldDom, not undefined', P + '/diff.go', '\t\treturn domValue{undef: true}\n\t}\n\treturn oldDom', '\t\treturn domValue{}\n\t}\n\treturn oldDom', compat],
  ['core: a component whose diff returned undefined still moves oldDom', P + '/children.go', 'js.IsFunction(childVNode.typeOf()) && !result.undef {', 'js.IsFunction(childVNode.typeOf()) {', core],
  ['core: the _dom of a vnode without DOM children is null, not undefined', P + '/children.go', 'newParentVNode.setDomValue(domValue{n: firstChildDom, undef: true})', 'newParentVNode.setDomValue(domValue{n: firstChildDom})', core],
  ['core: an unmounted vnode keeps null pointers, not undefined', P + '/vnode_access.go', '\tv.Component, v.ComponentUndefined = nil, true\n\tv.Parent, v.ParentUndefined = nil, true\n\tv.Dom, v.DomUndefined = nil, true', '\tv.Component, v.ComponentUndefined = nil, false\n\tv.Parent, v.ParentUndefined = nil, false\n\tv.Dom, v.DomUndefined = nil, false', core],
  ['core: the state of a function component is null after it rendered', P + '/diff.go', 'State: jsvalue.Undefined{}, NextState: jsvalue.Undefined{}}\n\t\t\t\t\tnewVNode.Component = c\n\t\t\t\t\tc.Constructor = newType', 'State: jsvalue.Undefined{}, NextState: nil}\n\t\t\t\t\tnewVNode.Component = c\n\t\t\t\t\tc.Constructor = newType', core],
  ['core: a render that is not a function reads as a missing constructor', P + '/vnode_access.go', 'return callOwn(value, c, "h.render", props, state, context)', 'return callOwn(value, c, "this.constructor", props, state, context)', core],
  // (context, case folding)
  ['core: a provider notifies a snapshot of its subscribers', P + '/create_context.go', '\tfor i := 0; i < len(s.list); i++ {\n\t\tif c := s.list[i]; c != nil {', '\tfor i, n := 0, len(s.list); i < n; i++ {\n\t\tif c := s.list[i]; c != nil {', core],
  ['core: the non-dimensional test folds case beyond ASCII', P + '/constants.go', '(?i)acit|ex(?:(?-i:[sS])|g|n|p|$)|rph|grid|ow(?-i:[sS])|mnc|ntw|ine[ch]|zoo|^ord|itera', '(?i)acit|ex(?:s|g|n|p|$)|rph|grid|ows|mnc|ntw|ine[ch]|zoo|^ord|itera', core],
  ['core: getChildContext replaces the context', P + '/diff.go', 'globalContext = js.Assign(js.Assign(&jsvalue.Object{}, globalContext), c.GetChildContext())', 'globalContext = js.Assign(&jsvalue.Object{}, c.GetChildContext())', core],
  // (components)
  ['core: shouldComponentUpdate false keeps the old props', P + '/diff.go', '\t\t\t\t\t\tc.Props = newProps\n\t\t\t\t\t\tc.State = c.NextState\n\t\t\t\t\t\tc.Dirty = false', '\t\t\t\t\t\tc.State = c.NextState\n\t\t\t\t\t\tc.Dirty = false', core],
  ['core: forceUpdate asks shouldComponentUpdate', P + '/diff.go', '(!c.Force && c.ShouldComponentUpdate != nil &&', '(c.ShouldComponentUpdate != nil &&', core],
  ['core: componentWillReceiveProps for unchanged props', P + '/diff.go', 'if isClassComponent && gdsfp == nil && !js.Same(newProps, oldProps) {', 'if isClassComponent && gdsfp == nil {', core],
  ['core: setState in render does not render again', P + '/diff.go', '\t\t\t\t\tif !c.Dirty {\n\t\t\t\t\t\tbreak\n\t\t\t\t\t}', '\t\t\t\t\tif true {\n\t\t\t\t\t\tbreak\n\t\t\t\t\t}', core],
  ['core: an updater that returns null still renders', P + '/component.go', '\tif jsvalue.IsNullish(update) {\n\t\treturn\n\t}\n', '', core],
  ['core: a boundary handles the error of its own recovery', P + '/catch_error.go', 'if component == nil || component.ProcessingException != nil {', 'if component == nil {', core],
  ['core: a vnode whose diff threw keeps its _original', P + '/diff.go', '\t\t\te := thrown\n\t\t\tnewVNode.Original = nil', '\t\t\te := thrown', core],
  ['core: components are not forced after an error', P + '/diff.go', '\t\t\t\tnewVNode.Children = oldVNode.Children\n\t\t\t\tif !isThenable(e) {\n\t\t\t\t\tmarkAsForce(newVNode)\n\t\t\t\t}', '\t\t\t\tnewVNode.Children = oldVNode.Children\n\t\t\t\t_ = isThenable(e)', core],
  // (children, refs, placement)
  ['core: a changed ref does not clear the old one', P + '/children.go', '\t\t\tif oldRef := oldVNode.ref(); js.Truthy(oldRef) {\n\t\t\t\tapplyRef(oldRef, nil, childVNode)\n\t\t\t}\n', '', core],
  ['core: unmount clears a ref that now holds another node', P + '/diff.go', 'if !js.Truthy(cur) || js.Loose(cur, nodeOrNull(vnode.dom())) {', 'if !js.Truthy(cur) || true {', core],
  ['core: a ref with a cleanup is also called with null', P + '/diff.go', 'if !hasRefUnmount || !jsvalue.IsNullish(value) {', 'if true {', core],
  ['core: the search for a DOM sibling stops at a component', P + '/component.go', '\tif js.IsFunction(vnode.typeOf()) {\n\t\treturn getDomSibling(vnode)\n\t}\n\treturn nil', '\treturn nil', core],
  ['core: placing does not step over comment nodes', P + '/children.go', 'if oldDom.n == nil || !js.Loose(js.Get(oldDom.n, "nodeType"), 8) {', 'if oldDom.n == nil || true {', core],
  ['core: toChildArray keeps booleans', P + '/children.go', 'if jsvalue.IsNullish(children) || js.TypeOf(children) == "boolean" {', 'if jsvalue.IsNullish(children) {', core],
  ['core: a vnode used twice is not copied', P + '/children.go', 'v.foreign == nil && v.Depth > 0 {', 'v.foreign == nil && v.Depth > 99 {', core],
  ['core: a single child becomes an array', P + '/create_element.go', '\tif len(children) > 0 {\n\t\tif len(children) > 1 {', '\tif len(children) > 0 {\n\t\tif len(children) > 0 {', core],
  ['core: cloneElement ignores defaultProps for undefined props', P + '/clone_element.go', 'case jsvalue.IsUndefined(js.Get(props, i)) && !jsvalue.IsNullish(defaultProps):', 'case false:', core],
  ['core: cloneElement keeps a falsy key of the new props', P + '/clone_element.go', '\tif !js.Truthy(key) {\n\t\tkey = js.Get(vnode, "key")\n\t}', '\tif jsvalue.IsUndefined(key) {\n\t\tkey = js.Get(vnode, "key")\n\t}', core],
  // (elements, hydration)
  ['core: hydration rewrites text that already matches', P + '/diff.go', '(!isHydrating || !js.Loose(js.Get(dom, "data"), newProps))', '(!isHydrating || true)', core],
  ['core: text of the same value is written again', P + '/diff.go', 'if !js.Same(oldProps, newProps) && (!isHydrating ||', 'if (!isHydrating ||', core],
  ['core: options._hydrationMismatch not called', P + '/diff.go', '\t\t\t\tOptions.HydrationMismatch(newVNode, excessDomChildren)', '\t\t\t\t_ = newVNode', core],
  ['core: DOM children no vnode claims are kept', P + '/diff.go', '// Remove children that are not part of any vnode.\n\t\t\tif excessDomChildren != nil {', '// Remove children that are not part of any vnode.\n\t\t\tif false && excessDomChildren != nil {', core],
  ['core: a text vnode takes any excess node', P + '/diff.go', 'match = js.Loose(js.Get(value, "nodeType"), 3)', 'match = true', core],
  ['core: a suspended hydration forgets it was hydrating', P + '/diff.go', 'newVNode.Flags |= MODE_HYDRATE | MODE_SUSPENDED', 'newVNode.Flags |= MODE_SUSPENDED', compat],
  ['core: checked compared with ===', P + '/diff.go', '!jsvalue.IsNullish(checked) && !js.Loose(checked, js.Get(dom, i))', '!jsvalue.IsNullish(checked) && !js.Same(checked, js.Get(dom, i))', core],
  ['core: a progress without a value keeps its attribute', P + '/diff.go', 'if js.Loose(nodeType, "progress") && jsvalue.IsNullish(inputValue) {', 'if false && jsvalue.IsNullish(inputValue) {', core],
  ['core: the children of a foreignObject stay in the SVG namespace', P + '/diff.go', '\t\t\t\tchildNamespace = XHTML_NAMESPACE', '\t\t\t\tchildNamespace = SVG_NAMESPACE', core],
  ['core: the children of a template go into the element itself', P + '/diff.go', 'if js.Loose(newVNode.Type, "template") {', 'if false {', core],
  ['core: rendering into the document does not go to its root element', P + '/render.go', 'if parentDom != nil && !jsvalue.IsNull(parentDom) && js.Same(parentDom, doc) {', 'if false {', core],
  ['core: old style properties are not cleared', P + '/props.go', '\t\t\t\t\tif !(js.Truthy(value) && js.Has(value, n)) {\n\t\t\t\t\t\tsetStyle(js.Get(dom, "style"), n, "")\n\t\t\t\t\t}', '\t\t\t\t\t_ = n', core],
  ['core: the listener of a removed handler stays', P + '/props.go', '\t\tdom.RemoveEventListener(name, proxy, useCapture)', '\t\t_ = proxy', core],
  ['core: onFocusIn keeps its case', P + '/props.go', 'if js.Has(dom, lowerCaseName) || name == "onFocusOut" || name == "onFocusIn" {', 'if js.Has(dom, lowerCaseName) {', core],
  ['core: xlinkHref keeps its prefix in SVG', P + '/props.go', 'name = name[:loc[0]] + "h" + name[loc[1]:]', 'name = name[:loc[0]] + "xlink:h" + name[loc[1]:]', core],
  // (receivers)
  ['core: a Consumer calls its children without its props as this', P + '/create_context.go', 'return CallMethod(js.Get(props, "children"), props, "n.children", contextValue)', 'return js.Call(js.Get(props, "children"), "n.children", contextValue)', core],
  // the runtime helpers
  ['js: number == string compares as strings', 'internal/js/js.go', 'return jsvalue.Float(a) == jsvalue.StringToNumber(b.(string))', 'return jsvalue.ToString(a) == b.(string)', core],
  ['js: null == every other value', 'internal/js/js.go', '\tif nullish(ta) || nullish(tb) {\n\t\treturn nullish(ta) && nullish(tb)\n\t}', '\tif nullish(ta) || nullish(tb) {\n\t\treturn true\n\t}', core],
  ['js: NaN === NaN', 'internal/js/js.go', '\t\treturn jsvalue.Float(a) == jsvalue.Float(b)\n\t}\n\tna, nb := jsvalue.IsNull(a), jsvalue.IsNull(b)', '\t\treturn jsvalue.Float(a) == jsvalue.Float(b) || jsvalue.Float(a) != jsvalue.Float(a)\n\t}\n\tna, nb := jsvalue.IsNull(a), jsvalue.IsNull(b)', hooks],
  ['js: Object.is takes -0 for +0', 'internal/js/js.go', '\t\treturn x == y && math.Signbit(x) == math.Signbit(y)\n\t}\n\treturn Same(a, b)', '\t\treturn x == y\n\t}\n\treturn Same(a, b)', compat],
  ['js: a callback that is not callable is named, not described', 'internal/js/js.go', '\treturn TypeError(site + " is not a function")', '\treturn TypeError("callback is not a function")', compat],
  ['jsvalue: a TypeError prints as an Error', 'internal/jsvalue/jsvalue.go', 'return errorString("TypeError", x.Message)', 'return errorString("Error", x.Message)', compat],
  ['jsloop: unhandled rejections never reported', 'internal/jsloop/virtual.go', '\t\t\tv.processRejections()\n', '\t\t\tv.rejections = nil\n', core],
  ['jsloop: a timeout of 0 runs at the same instant', 'internal/jsloop/virtual.go', '\tif ms < 1 || ms > timeoutMax {\n\t\tms = 1\n\t}', '\tif ms > timeoutMax {\n\t\tms = 1\n\t}', hooks],
  ['modstate: module state kept between cases', 'internal/modstate/modstate.go', '\tfor _, f := range list {\n\t\tf()\n\t}', '\t_ = list', core],
  // the case interpreter of the Go side
  ['spec: an option preact calls as a method gets no receiver', 'internal/preactspec/spec.go', '\tvar this any = o\n', '\tvar this any = jsvalue.Undefined{}\n', core],
  // the fake DOM of the Go side (the trace must show a DOM that behaves differently)
  ['dom: insertBefore ignores the reference node', 'internal/preactspec/dom.go', '\ti := len(p.children)\n\tif refNode != nil {', '\ti := len(p.children)\n\tif false && refNode != nil {', core],
  ['dom: events do not bubble', 'internal/preactspec/dom.go', '\tif e.bubbles {\n\t\tfor i := 1; i < len(path) && !e.stop; i++ {', '\tif false {\n\t\tfor i := 1; i < len(path) && !e.stop; i++ {', core],
  // hooks
  ['hooks: dependencies compared with ==', P + '/hooks/hooks.go', 'if !js.Same(a, js.Get(oldArgs, strconv.Itoa(i))) {', 'if !js.Loose(a, js.Get(oldArgs, strconv.Itoa(i))) {', hooks],
  ['hooks: effects after 36ms', P + '/hooks/hooks.go', 'const rafTimeout = 35', 'const rafTimeout = 36', hooks],
  ['hooks: useId lower-case prefix', P + '/hooks/hooks.go', 'state.Value = "P" + jsnum.String(mask[0])', 'state.Value = "p" + jsnum.String(mask[0])', hooks],
  ['hooks: effects before their cleanups', P + '/hooks/hooks.go', '\t\tthrown, threw := try(func() {\n\t\t\tfor _, h := range hooks.PendingEffects {\n\t\t\t\tinvokeCleanup(h)\n\t\t\t}\n\t\t\tfor _, h := range hooks.PendingEffects {\n\t\t\t\tinvokeEffect(h)\n\t\t\t}', '\t\tthrown, threw := try(func() {\n\t\t\tfor _, h := range hooks.PendingEffects {\n\t\t\t\tinvokeEffect(h)\n\t\t\t}\n\t\t\tfor _, h := range hooks.PendingEffects {\n\t\t\t\tinvokeCleanup(h)\n\t\t\t}', hooks],
  ['hooks: a reducer returning the same state still updates', P + '/hooks/hooks.go', '\t\t\tif !js.Same(currentValue, nextValue) {\n\t\t\t\thookState.NextValue', '\t\t\tif true {\n\t\t\t\thookState.NextValue', hooks],
  ['hooks: layout effects not run at commit', P + '/hooks/hooks.go', '\t\t\t\tif h, ok := cb.(*preact.HookState); ok && js.Truthy(h.Value) {\n\t\t\t\t\tinvokeEffect(h)', '\t\t\t\tif h, ok := cb.(*preact.HookState); ok && js.Truthy(h.Value) {\n\t\t\t\t\t_ = h', hooks],
  ['hooks: dependencies that are not an array count as changed', P + '/hooks/hooks.go', '\tif !jsvalue.IsArray(newArgs) {\n\t\tpanic(js.NotAFunction("t.some"))\n\t}\n', '\tif !jsvalue.IsArray(newArgs) {\n\t\treturn true\n\t}\n', hooks],
  ['hooks: a second throw in one commit clears the callbacks again', P + '/hooks/hooks.go', '\t\t\tfor _, c := range queue {', '\t\t\tfor _, c := range commitQueue {', hooks],
  // (a component keeps its hooks without a parent DOM only while compat's Suspense holds its hydration)
  ['hooks: the effects of a component without a parent DOM still run', P + '/hooks/hooks.go', 'if component.ParentDom == nil || hooks == nil {', 'if hooks == nil {', compat],
  ['hooks: a render after setState in render runs the pending effects', P + '/hooks/hooks.go', '\t\tif previousComponent == currentComponent {\n\t\t\thooks.PendingEffects', '\t\tif false {\n\t\t\thooks.PendingEffects', hooks],
  ['hooks: a forced update does not take the pending hook values', P + '/hooks/hooks.go', '\t\t\t\tif c.Force {\n\t\t\t\t\ttmp := prevScu', '\t\t\t\tif false {\n\t\t\t\t\ttmp := prevScu', hooks],
  ['hooks: useMemo computes on every render', P + '/hooks/hooks.go', '\tif argsChanged(state.Args, deps) {\n\t\tstate.Value = js.Call(factory, "t")', '\tif argsChanged(state.Args, deps) || true {\n\t\tstate.Value = js.Call(factory, "t")', hooks],
  ['hooks: useImperativeHandle leaves an object ref set', P + '/hooks/hooks.go', '\t\t\t\tjs.Set(ref, "current", nil)\n\t\t\t\treturn nil', '\t\t\t\treturn nil', hooks],
  ['hooks: useErrorBoundary does not call its callback', P + '/hooks/hooks.go', '\t\t\tif js.Truthy(state.Value) {\n\t\t\t\tpreact.CallMethod(state.Value, state, "u.__", err, errorInfo)\n\t\t\t}', '\t\t\t_ = errorInfo', hooks],
  ['hooks: useContext does not subscribe', P + '/hooks/hooks.go', '\t\tpreact.Subscribe(provider, currentComponent, "u.sub")', '\t\t_ = provider', hooks],
  ['hooks: options._skipEffects ignored', P + '/hooks/hooks.go', 'state := getHookState(nextIndex(), 3)\n\tdeps := arg(args, 0)\n\tif !options.SkipEffects && argsChanged(state.Args, deps) {', 'state := getHookState(nextIndex(), 3)\n\tdeps := arg(args, 0)\n\tif argsChanged(state.Args, deps) {', hooks],
  ['hooks: useReducer ignores its init function', P + '/hooks/hooks.go', 'first = js.Call(initFn, "o", initialState)', 'first = initialState', hooks],
  ['hooks: a cleanup stays after it ran', P + '/hooks/hooks.go', '\t\thook.Cleanup = nil\n\t\tjs.Call(cleanup, "u")', '\t\tjs.Call(cleanup, "u")', hooks],
  ['hooks: every useId of a root gets the same number', P + '/hooks/hooks.go', '\t\tmask[1]++\n', '', hooks],
  ['hooks: useState does not call an initializer function', P + '/hooks/hooks.go', '\tif js.IsFunction(f) {\n\t\treturn js.Call(f, "t", arg)\n\t}\n\treturn f', '\treturn f', hooks],
  ['hooks: useId and a portal stop at an unmounted parent', P + '/vnode_access.go', 'for root != nil && root.Mask == nil && (root.Parent != nil || root.ParentUndefined) {', 'for root != nil && root.Mask == nil && root.Parent != nil {', hooks],
  ['hooks: an effect runs without its hook slot as this', P + '/hooks/hooks.go', 'hook.Cleanup = preact.CallMethod(hook.Value, hook, "n.__")', 'hook.Cleanup = js.Call(hook.Value, "n.__")', hooks],
  ['hooks: a reducer runs without its hook slot as this', P + '/hooks/hooks.go', 'preact.CallMethod(hookState.Reducer, hookState, "i.t", currentValue, action)', 'js.Call(hookState.Reducer, "i.t", currentValue, action)', hooks],
  // compat
  ['compat: shallowDiffers with ==', P + '/compat/compat.go', 'if i != "__source" && !js.Same(js.Get(a, i), js.Get(b, i)) {', 'if i != "__source" && !js.Loose(js.Get(a, i), js.Get(b, i)) {', compat],
  ['compat: onChange stays onchange on inputs', P + '/compat/compat.go', '\t\t\t\tlowerCased = "oninput"\n\t\t\t\ti = "oninput"', '\t\t\t\t_ = lowerCased', compat],
  ['compat: camelCase SVG props not dashed', P + '/compat/compat.go', 'case isNonDashedType && isCamelProp(i):', 'case false && isNonDashedType && isCamelProp(i):', compat],
  ['compat: memo display name', P + '/compat/components.go', 'memoed.DisplayName = "Memo(" + nameOf(c) + ")"', 'memoed.DisplayName = "Memoized(" + nameOf(c) + ")"', compat],
  ['compat: forwardRef passes undefined for no ref', P + '/compat/components.go', '\t\t\tif !js.Truthy(ref) {\n\t\t\t\tref = nil\n\t\t\t}', '', compat],
  ['compat: Suspense fallback never shown', P + '/compat/suspense.go', 'if wasPending == 0 && suspendingVNode.Flags&preact.MODE_HYDRATE == 0 {', 'if false && wasPending == 0 && suspendingVNode.Flags&preact.MODE_HYDRATE == 0 {', compat],
  ['compat: SuspenseList backwards not reversed', P + '/compat/suspense.go', 'children[i], children[j] = children[j], children[i]', '_, _ = i, j', compat],
  ['compat: Children.count of falsy children counts', P + '/compat/compat.go', '\t\tif !js.Truthy(children) {\n\t\t\treturn 0\n\t\t}\n\t\treturn len', '\t\treturn len', compat],
  ['compat: render does not clear the container', P + '/compat/compat.go', '\t\tjs.Set(parent, "textContent", "")', '\t\t_ = parent', compat],
  ['compat: className alias missing', P + '/compat/compat.go', '\t\tresult = &classNameProps{normalizedProps}', '\t\t_ = result', compat],
  ['compat: Children.map checks its callback at each child', P + '/compat/compat.go', '\tif !js.IsFunction(fn) {\n\t\t// Array.prototype.map checks its callback before it visits anything\n\t\tpanic(js.NotCallable(fn))\n\t}\n', '', compat],
  ['compat: useSyncExternalStore compares snapshots with ===', P + '/compat/compat.go', 'func is(x, y any) bool { return js.Is(x, y) }', 'func is(x, y any) bool { return js.Same(x, y) }', compat],
  ['compat: findDOMNode compares nodeType with ==', P + '/compat/compat.go', 'if js.Same(propOf(component, "nodeType"), 1) {', 'if js.Loose(propOf(component, "nodeType"), 1) {', compat],
  ['compat: imageRendering is dashed', P + '/compat/compat.go', '|horiz|image!S|letter|', '|horiz|image|letter|', compat],
  ['compat: defaultValue is not a fallback value', P + '/compat/compat.go', 'case i == "defaultValue" && js.Has(props, "value") && jsvalue.IsNullish(js.Get(props, "value")):', 'case false:', compat],
  ['compat: download={true} stays true', P + '/compat/compat.go', 'case i == "download" && js.Same(value, true):', 'case false && js.Same(value, true):', compat],
  ['compat: onDoubleClick keeps its name', P + '/compat/compat.go', '\t\t\t\ti = "ondblclick"', '\t\t\t\t_ = i', compat],
  ['compat: a second oninput is not made a capture handler', P + '/compat/compat.go', '\t\t\tif js.Truthy(normalizedProps.Get(i)) {\n\t\t\t\ti = "oninputCapture"\n\t\t\t}', '', compat],
  ['compat: a textarea value is not set after the diff', P + '/compat/compat.go', '\t\tjs.Set(dom, "value", v)\n\t}\n\n\tcurrentComponent, currentUndefined = nil, false', '\t\t_ = v\n\t}\n\n\tcurrentComponent, currentUndefined = nil, false', compat],
  ['compat: the options of a multiple select are selected the other way round', P + '/compat/compat.go', '"u.value.indexOf") != -1)', '"u.value.indexOf") == -1)', compat],
  ['compat: readContext before the first render reads null', P + '/compat/compat.go', '\t\tif currentUndefined {\n\t\t\tpanic(js.ReadError(jsvalue.Undefined{}, "__n"))\n\t\t}\n', '', compat],
  ['compat: isValidElement accepts any object', P + '/compat/compat.go', 'return js.Truthy(element) && js.Same(propOf(element, "$$typeof"), REACT_ELEMENT_TYPE)', 'return js.Truthy(element)', compat],
  ['compat: Children.only accepts several children', P + '/compat/compat.go', '\t\tif len(normalized) != 1 {\n\t\t\tpreact.Throw("Children.only")\n\t\t}', '', compat],
  ['compat: the UNSAFE_ lifecycle aliases are not read', P + '/compat/compat.go', 'componentPrototyp.CompatAliases = true', 'componentPrototyp.CompatAliases = false', compat],
  ['compat: PureComponent ignores state', P + '/compat/components.go', 'return shallowDiffers(this.Props, nextProps) || shallowDiffers(this.State, nextState)', 'return shallowDiffers(this.Props, nextProps)', compat],
  ['compat: memo with a comparer ignores a changed ref', P + '/compat/components.go', 'return !js.Truthy(js.Call(compare, "e", this.Props, nextProps)) || !updateRef', 'return !js.Truthy(js.Call(compare, "e", this.Props, nextProps))', compat],
  ['compat: forwardRef does not move the ref into props', P + '/compat/components.go', '\t\tjs.Set(vnode.Props, "ref", vnode.Ref)\n\t\tvnode.Ref = nil', '\t\tvnode.Ref = nil', compat],
  ['compat: a portal that changes container keeps the old one', P + '/compat/components.go', '\t\tif old := this.Get("p"); js.Truthy(old) && !js.Same(old, container) {\n\t\t\tthis.ComponentWillUnmount()\n\t\t}', '', compat],
  ['compat: lazy renders the module, not its default export', P + '/compat/suspense.go', '\t\t\t\t\tcomponent = js.Get(exports, "default")\n\t\t\t\t\tif !js.Truthy(component) {\n\t\t\t\t\t\tcomponent = exports\n\t\t\t\t\t}', '\t\t\t\t\tcomponent = exports', compat],
  ['compat: Suspense does not put the suspended tree back', P + '/compat/suspense.go', '\t\t\t\tsetChild0(c.VNode, removeOriginal(sv, sv.Component.ParentDom, sv.Component.OriginalParentDom))', '\t\t\t\t_ = removeOriginal', compat],
  ['compat: an unmounted Suspense still resolves', P + '/compat/suspense.go', '\t\tif resolved || c.Unmounted {\n\t\t\treturn\n\t\t}', '\t\tif resolved {\n\t\t\treturn\n\t\t}', compat],
  ['compat: a SuspenseList together reveals one by one', P + '/compat/suspense.go', '(js.Same(revealOrderAt(order), "t") && len(list.keys) > 0)', '(js.Same(revealOrderAt(order), "t") && false)', compat],
  ['compat: a hydrating vnode that unmounts keeps its type', P + '/compat/suspense.go', '\tif component != nil && vnode.Flags&preact.MODE_HYDRATE != 0 {\n\t\tvnode.Type = nil\n\t}', '', compat],
  ['compat: a detached tree keeps its effect cleanups', P + '/compat/suspense.go', '\t\t\t\tif js.IsFunction(effect.Cleanup) {\n\t\t\t\t\tpreact.CallMethod(effect.Cleanup, effect, "n.__c")\n\t\t\t\t}', '\t\t\t\t_ = effect', compat],
  ['compat: getSnapshot is called without the store instance as this', P + '/compat/compat.go', 'preact.CallMethod(js.Get(inst, "u"), inst, "n.u")', 'js.Call(js.Get(inst, "u"), "n.u")', compat],
  ['compat: Suspense runs a cleanup without its hook slot as this', P + '/compat/suspense.go', 'preact.CallMethod(effect.Cleanup, effect, "n.__c")', 'js.Call(effect.Cleanup, "n.__c")', compat],
  ['compat: a lazy loader without a then is named (intermediate value)', P + '/compat/suspense.go', '}, "e.then")', '}, "(intermediate value).then")', compat],
  ['scheduler: the callback gets the priority', P + '/compat/scheduler/scheduler.go', 'return js.Call(callback, "callback")', 'return js.Call(callback, "callback", priority)', compat],
  ['scheduler: the idle priority is 4', P + '/compat/scheduler/scheduler.go', 'UnstableIdlePriority         = 5', 'UnstableIdlePriority         = 4', compat],
  // jsx-runtime
  ['jsx: < not escaped', P + '/jsx-runtime/jsx_runtime.go', '"<", "&lt;"', '"<", "<"', jsx],
  ['jsx: & not escaped', P + '/jsx-runtime/jsx_runtime.go', '"&", "&amp;"', '"&", "&"', jsx],
  ['jsx: custom properties get px', P + '/jsx-runtime/jsx_runtime.go', '!strings.HasPrefix(cssName, "--") &&', 'true &&', jsx],
  ['jsx: positive vnode ids', P + '/jsx-runtime/jsx_runtime.go', 'vnodeId--\n\tvnode := preact.NewVNode', 'vnodeId++\n\tvnode := preact.NewVNode', jsx],
  ['jsx: ref left in props', P + '/jsx-runtime/jsx_runtime.go', '\t\t\tif i == "ref" {\n\t\t\t\tref = js.Get(props, i)\n\t\t\t} else {', '\t\t\tif false {\n\t\t\t\tref = js.Get(props, i)\n\t\t\t} else {', jsx],
  ['jsx: a style name Object.prototype has is dashed like any other', P + '/jsx-runtime/jsx_runtime.go', '} else if js.ObjectPrototypeNames[prop] {', '} else if false {', jsx],
  ['jsx: empty style values are written', P + '/jsx-runtime/jsx_runtime.go', 'if !jsvalue.IsNullish(val) && !js.Same(val, "") {', 'if !jsvalue.IsNullish(val) {', jsx],
  ['jsx: defaultProps fill null props too', P + '/jsx-runtime/jsx_runtime.go', '\t\t\t\tif jsvalue.IsUndefined(js.Get(normalizedProps, i)) {', '\t\t\t\tif jsvalue.IsNullish(js.Get(normalizedProps, i)) {', jsx],
  ['jsx: jsxAttr writes true as a value', P + '/jsx-runtime/jsx_runtime.go', '\t} else if js.Same(value, true) {\n\t\treturn name\n\t}', '\t}', jsx],
  ['jsx: jsxEscape escapes vnodes', P + '/jsx-runtime/jsx_runtime.go', '\t\tif preact.IsValidElement(value) {\n\t\t\treturn value\n\t\t}', '', jsx],
  ['jsx: the key of a template is not its id', P + '/jsx-runtime/jsx_runtime.go', '\tvnode.Key = vnode.Original\n', '', jsx],
  ['jsx: the result of options.attr is ignored', P + '/jsx-runtime/jsx_runtime.go', '\t\tif s, ok := result.(string); ok {\n\t\t\treturn s\n\t\t}', '\t\t_ = result', jsx],
  ['jsx: an object attribute value is not unwrapped', P + '/jsx-runtime/jsx_runtime.go', '\tvalue = normalizeAttrValue(value)\n', '', jsx],
  // test-utils
  ['test-utils: act does not rerender before flushing effects', P + '/test-utils/test_utils.go', '\t\t\tthrown, threw := try(func() {\n\t\t\t\trerender()\n', '\t\t\tthrown, threw := try(func() {\n', tu],
  ['test-utils: teardown forgets the previous debounce', P + '/test-utils/test_utils.go', '\t\toptions.DebounceRendering = options.TestPreviousDebounce\n', '', tu],
  ['test-utils: a nested act flushes too', P + '/test-utils/test_utils.go', '\tactDepth++\n\tif actDepth > 1 {', '\tactDepth++\n\tif actDepth > 99 {', tu],
  ['test-utils: act swallows the error of its callback', P + '/test-utils/test_utils.go', '\tfinish()\n\tif js.Truthy(err) {\n\t\tpreact.Throw(err)\n\t}', '\tfinish()', tu],
  ['test-utils: act leaves its requestAnimationFrame installed', P + '/test-utils/test_utils.go', '\t\toptions.RequestAnimationFrame = previousRequestAnimationFrame\n', '\t\t_ = previousRequestAnimationFrame\n', tu],
  ['test-utils: effects scheduled while flushing are left', P + '/test-utils/test_utils.go', '\t\t\t\tfor len(flushes) > 0 {', '\t\t\t\tif len(flushes) > 0 {', tu],
  ['test-utils: teardown keeps the drain queue', P + '/test-utils/test_utils.go', '\t\tdrain()\n\t\toptions.TestDrainQueue = nil', '\t\tdrain()', tu],
  // debug
  ['debug: duplicate keys compared with ==', P + '/debug/debug.go', '\t\t\t\tif js.Same(k, key) {\n\t\t\t\t\tseen = true', '\t\t\t\tif js.Loose(k, key) {\n\t\t\t\t\tseen = true', debug],
  // (with 26 the component that sets state in every render never stops: the test's timeout catches it)
  ['debug: re-render limit 26', P + '/debug/debug.go', 'if renderCount >= 25 {', 'if renderCount >= 26 {', debug],
  ['debug: re-render limit 24', P + '/debug/debug.go', 'if renderCount >= 25 {', 'if renderCount >= 24 {', debug],
  ['debug: hooks allowed after diffing', P + '/debug/debug.go', '\thooksAllowed = false\n\n\tif oldDiffed != nil {', '\n\tif oldDiffed != nil {', debug],
  ['debug: the jsx-source warning on every stack', P + '/debug/debug.go', '\t\tshowJsxSourcePluginWarning = false\n', '', debug],
  ['debug: no delayed rethrow of handled errors', P + '/debug/debug.go', '\t\thost.SetTimeout(func() { preact.Throw(e) }, 0)', '\t\t_ = e', debug],
  // (debug's search for a Suspense above a thrown promise is unreachable when compat loads after debug, the only
  // order Go's initialisation allows: compat's _catchError hands the promise to the Suspense first)
  ['debug: a thrown promise is not reported as missing Suspense', P + '/debug/debug.go', '\t\tif js.IsFunction(preact.ThenOf(err)) {\n\t\t\tpromise := err', '\t\tif false && js.IsFunction(preact.ThenOf(err)) {\n\t\t\tpromise := err', debug],
  ['debug: a thrown promise under Suspense reported as missing Suspense', P + '/compat/suspense.go', '\t\t\tif component := vnode.Component; component != nil && component.ChildDidSuspend != nil {', '\t\t\tif component := vnode.Component; false && component != nil && component.ChildDidSuspend != nil {', debugcompat],
  ['debug: a failed prop type names its checker t[n]', P + '/debug/debug.go', '"n[o]", values, typeSpecName', '"t[n]", values, typeSpecName', debug],
  ['debug: a prop type failure is logged every time', P + '/debug/debug.go', '\t\t\tif !js.Has(loggedTypeFailures, message) {', '\t\t\tif true {', debug],
  ['debug: propTypes of a lazy component that loaded nothing warn nothing', P + '/debug/debug.go', '\t\t\t\t\tConsoleWarn(m + "We will log the wrapped component\'s name once it is loaded.")', '\t\t\t\t\t_ = m', debugcompat],
  ['debug: every object prop prints as [object Object]', P + '/debug/debug.go', 'if js.IsObject(value) && !hasToString(value) {', 'if js.IsObject(value) {', debug],
  ['debug: setState in a constructor does not warn', P + '/debug/debug.go', '\t\tif jsvalue.IsNullish(c.State) {', '\t\tif false {', debug],
  ['debug: forceUpdate on an unmounted component does not warn', P + '/debug/debug.go', '\t} else if c.ParentDom == nil {', '\t} else if false {', debug],
  ['debug: a hook without a component is allowed', P + '/debug/debug.go', '\tif comp == nil || !hooksAllowed {', '\tif !hooksAllowed {', debug],
  ['debug: NaN dependencies do not warn', P + '/debug/debug.go', '\t\t\t\t\tif isNaN(arg) {', '\t\t\t\t\tif false && isNaN(arg) {', debug],
  ['debug: a string ref is rejected with compat too', P + '/debug/debug.go', '\t\t!vnode.Has("$$typeof") {', '\t\ttrue {', debugcompat],
  ['debug: a tbody outside a table is accepted', P + '/debug/debug.go', 'case (t == "thead" || t == "tfoot" || t == "tbody") && domParentName != "table":', 'case false:', debug],
  ['debug: nested interactive content is accepted', P + '/debug/debug.go', '\t\t\tif contains(getDomChildren(vnode), t) {', '\t\t\tif false {', debug],
  ['debug: block elements in a paragraph are accepted', P + '/debug/debug.go', '\t\t\tif len(illegal) > 0 {', '\t\t\tif false {', debug],
  ['debug: objects as children are accepted', P + '/debug/debug.go', 'if js.TypeOf(f) == "object" && js.Truthy(f) && jsvalue.IsUndefined(js.Get(f, "type")) {', 'if false {', debug],
  ['debug: __source stays in props', P + '/debug/debug.go', '\t\t\tcase "__source":\n\t\t\t\tvnode.Source, vnode.HasSource = v, true', '\t\t\tcase "__source_":\n\t\t\t\tvnode.Source, vnode.HasSource = v, true', debug],
  ['debug: reading a deprecated vnode property warns every time', P + '/debug/debug.go', '\tkey := "get" + name + message\n\tif !contains(deprecations, key) {\n\t\tdeprecations = append(deprecations, key)', '\tkey := "get" + name + message\n\tif !contains(deprecations, key) {\n\t\t_ = key', debug],
  ['debug: vnodes have no owner', P + '/debug/debug.go', '\t\tif len(ownerStack) > 0 {\n\t\t\tvnode.Owner = ownerStack[len(ownerStack)-1]\n\t\t}', '', debug],
  ['debug: any render target is accepted', P + '/debug/debug.go', '\tif !isValid {', '\tif !isValid && false {', debug],
  ['debug: a hydration mismatch is not reported', P + '/debug/debug.go', '\tConsoleError("Expected a DOM node of type \\""', '\t_ = ("Expected a DOM node of type \\""', debug],
  ['debug: a prop type checker is called without the propTypes object as this', P + '/debug/debug.go', 'preact.CallMethod(js.Get(typeSpecs, typeSpecName), typeSpecs, "n[o]",', 'js.Call(js.Get(typeSpecs, typeSpecName), "n[o]",', debug],
  // devtools
  ['devtools: addHookName does not call the option', P + '/devtools/devtools.go', '\t\tpreact.Options.AddHookName(name)', '\t\t_ = name', devtools],
  ['devtools: the hook is not attached', P + '/devtools/devtools.go', '\t\tPREACT_DEVTOOLS.AttachPreact("10.28.4"', '\t\t_ = PREACT_DEVTOOLS\n\t\tfunc(...any) {}("10.28.4"', devtools],
  ['devtools: attached as another version', P + '/devtools/devtools.go', 'AttachPreact("10.28.4"', 'AttachPreact("10.28.3"', devtools],
];

const only = process.argv[2] && new RegExp(process.argv[2]);
let failures = 0;
let caught = 0;
let ran = 0;
for (const [name, file, from, to, pkg] of M) {
  if (only && !only.test(name)) continue;
  ran++;
  const full = path.join(root, file);
  const src = fs.readFileSync(full, 'utf8').replace(/\r\n/g, '\n');
  const at = src.indexOf(from);
  let verdict;
  if (at < 0) {
    verdict = 'NOT APPLIED (text not found)';
  } else {
    fs.writeFileSync(full, src.slice(0, at) + to + src.slice(at + from.length));
    try {
      // A mutation can make a render loop forever: the timeout fails the test (caught).
      const r = spawnSync('go', ['test', pkg, '-run', 'TestParity', '-count=1', '-timeout=60s'], { cwd: root, encoding: 'utf8' });
      const out = r.stdout + r.stderr;
      if (/\[build failed\]|\[setup failed\]/.test(out)) verdict = 'BUILD ERROR';
      else if (r.status === 0) verdict = 'SURVIVED';
      else verdict = `caught (${(out.match(/ cases mismatch/g) || []).length ? out.match(/(\d+) of (\d+) \w+ cases mismatch/)[0] : /panic: test timed out/.test(out) ? 'timed out' : 'failed'})`;
    } finally {
      spawnSync('git', ['checkout', '--', file], { cwd: root });
    }
  }
  if (verdict.startsWith('caught')) caught++; else failures++;
  console.log(`${verdict.padEnd(44)} ${name}`);
}
const after = spawnSync('git', ['status', '--porcelain'], { cwd: root, encoding: 'utf8' });
console.log('working tree after: ' + (after.stdout.trim() || 'clean'));
console.log(`${caught} of ${ran} mutations caught`);
process.exitCode = failures ? 1 : 0;
