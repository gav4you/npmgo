// Mutation check of the preact parity harness: applies each deliberate change below to the Go port (and to the
// runtime helpers it runs on), runs the parity test of the configuration it targets, and restores the file with
// `git checkout -- <file>`. Every mutation should make the parity test fail ("caught").
//
// Run from the repository root, on a clean tree (it refuses otherwise, since it restores files from git):
//   node tools/mutate_preact.cjs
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
  ['core: function ref cleanups not called', P + '/diff.go', '\t\t\tif hasRefUnmount {\n\t\t\t\tcallMethod(cleanup, ref, "n.__u")\n\t\t\t}', '', core],
  ['core: handlers attached during a dispatch run', P + '/props.go', 'if jsvalue.ToNumber(dispatched) < jsvalue.ToNumber(attached) {', 'if jsvalue.ToNumber(dispatched) < jsvalue.ToNumber(attached)-1 {', core],
  ['core: hydration diffs props', P + '/diff.go', '(!isHydrating || js.IsFunction(value)) && !js.Same(js.Get(oldProps, i), value)', '!js.Same(js.Get(oldProps, i), value)', core],
  ['core: provider updates use ===', P + '/create_context.go', 'if !js.Loose(js.Get(this.Props, "value"), js.Get(nextProps, "value")) {', 'if !js.Same(js.Get(this.Props, "value"), js.Get(nextProps, "value")) {', core],
  ['core: dangerouslySetInnerHTML re-applied every render', P + '/diff.go', '\t\t\tif !isHydrating &&\n\t\t\t\t(!js.Truthy(oldHtml) ||', '\t\t\tif !isHydrating &&\n\t\t\t\t(true ||', core],
  ['js: number == string compares as strings', 'internal/js/js.go', 'return jsvalue.Float(a) == jsvalue.StringToNumber(b.(string))', 'return jsvalue.ToString(a) == b.(string)', core],
  ['jsloop: unhandled rejections never reported', 'internal/jsloop/virtual.go', '\t\t\tv.processRejections()\n', '\t\t\tv.rejections = nil\n', core],
  ['modstate: module state kept between cases', 'internal/modstate/modstate.go', '\tfor _, f := range list {\n\t\tf()\n\t}', '\t_ = list', core],
  // hooks
  ['hooks: dependencies compared with ==', P + '/hooks/hooks.go', 'if !js.Same(a, o) {\n\t\t\treturn true', 'if !js.Loose(a, o) {\n\t\t\treturn true', hooks],
  ['hooks: effects after 36ms', P + '/hooks/hooks.go', 'const rafTimeout = 35', 'const rafTimeout = 36', hooks],
  ['hooks: useId lower-case prefix', P + '/hooks/hooks.go', 'state.Value = "P" + jsnum.String(mask[0])', 'state.Value = "p" + jsnum.String(mask[0])', hooks],
  ['hooks: effects before their cleanups', P + '/hooks/hooks.go', '\t\tthrown, threw := try(func() {\n\t\t\tfor _, h := range hooks.PendingEffects {\n\t\t\t\tinvokeCleanup(h)\n\t\t\t}\n\t\t\tfor _, h := range hooks.PendingEffects {\n\t\t\t\tinvokeEffect(h)\n\t\t\t}', '\t\tthrown, threw := try(func() {\n\t\t\tfor _, h := range hooks.PendingEffects {\n\t\t\t\tinvokeEffect(h)\n\t\t\t}\n\t\t\tfor _, h := range hooks.PendingEffects {\n\t\t\t\tinvokeCleanup(h)\n\t\t\t}', hooks],
  ['hooks: a reducer returning the same state still updates', P + '/hooks/hooks.go', '\t\t\tif !js.Same(currentValue, nextValue) {\n\t\t\t\thookState.NextValue', '\t\t\tif true {\n\t\t\t\thookState.NextValue', hooks],
  ['hooks: layout effects not run at commit', P + '/hooks/hooks.go', '\t\t\t\tif h, ok := cb.(*preact.HookState); ok && js.Truthy(h.Value) {\n\t\t\t\t\tinvokeEffect(h)', '\t\t\t\tif h, ok := cb.(*preact.HookState); ok && js.Truthy(h.Value) {\n\t\t\t\t\t_ = h', hooks],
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
  // jsx-runtime
  ['jsx: < not escaped', P + '/jsx-runtime/jsx_runtime.go', '"<", "&lt;"', '"<", "<"', jsx],
  ['jsx: custom properties get px', P + '/jsx-runtime/jsx_runtime.go', '!strings.HasPrefix(cssName, "--") &&', 'true &&', jsx],
  ['jsx: positive vnode ids', P + '/jsx-runtime/jsx_runtime.go', 'vnodeId--\n\tvnode := preact.NewVNode', 'vnodeId++\n\tvnode := preact.NewVNode', jsx],
  ['jsx: ref left in props', P + '/jsx-runtime/jsx_runtime.go', '\t\t\tif i == "ref" {\n\t\t\t\tref = js.Get(props, i)\n\t\t\t} else {', '\t\t\tif false {\n\t\t\t\tref = js.Get(props, i)\n\t\t\t} else {', jsx],
  // test-utils
  ['test-utils: act does not rerender before flushing effects', P + '/test-utils/test_utils.go', '\t\t\tthrown, threw := try(func() {\n\t\t\t\trerender()\n', '\t\t\tthrown, threw := try(func() {\n', tu],
  ['test-utils: teardown forgets the previous debounce', P + '/test-utils/test_utils.go', '\t\toptions.DebounceRendering = options.TestPreviousDebounce\n', '', tu],
  // debug
  ['debug: duplicate keys compared with ==', P + '/debug/debug.go', '\t\t\t\tif js.Same(k, key) {\n\t\t\t\t\tseen = true', '\t\t\t\tif js.Loose(k, key) {\n\t\t\t\t\tseen = true', debug],
  ['debug: re-render limit 26', P + '/debug/debug.go', 'if renderCount >= 25 {', 'if renderCount >= 26 {', debug],
  ['debug: hooks allowed after diffing', P + '/debug/debug.go', '\thooksAllowed = false\n\n\tif oldDiffed != nil {', '\n\tif oldDiffed != nil {', debug],
  ['debug: the jsx-source warning on every stack', P + '/debug/debug.go', '\t\tshowJsxSourcePluginWarning = false\n', '', debug],
  ['debug: no delayed rethrow of handled errors', P + '/debug/debug.go', '\t\thost.SetTimeout(func() { preact.Throw(e) }, 0)', '\t\t_ = e', debug],
  // (debug's search for a Suspense above a thrown promise is unreachable when compat loads after debug, the only
  // order Go's initialisation allows: compat's _catchError hands the promise to the Suspense first)
  ['debug: a thrown promise is not reported as missing Suspense', P + '/debug/debug.go', '\t\tif js.IsFunction(preact.ThenOf(err)) {\n\t\t\tpromise := err', '\t\tif false && js.IsFunction(preact.ThenOf(err)) {\n\t\t\tpromise := err', debug],
  ['debug: a thrown promise under Suspense reported as missing Suspense', P + '/compat/suspense.go', '\t\t\tif component := vnode.Component; component != nil && component.ChildDidSuspend != nil {', '\t\t\tif component := vnode.Component; false && component != nil && component.ChildDidSuspend != nil {', debugcompat],
  // devtools
  ['devtools: addHookName does not call the option', P + '/devtools/devtools.go', '\t\tpreact.Options.AddHookName(name)', '\t\t_ = name', devtools],
  ['devtools: the hook is not attached', P + '/devtools/devtools.go', '\t\tPREACT_DEVTOOLS.AttachPreact("10.28.4"', '\t\t_ = PREACT_DEVTOOLS\n\t\tfunc(...any) {}("10.28.4"', devtools],
];

let failures = 0;
let caught = 0;
for (const [name, file, from, to, pkg] of M) {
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
      if (/\[build failed\]|\[setup failed\]|cannot use|undefined:|declared and not used/.test(out)) verdict = 'BUILD ERROR';
      else if (r.status === 0) verdict = 'SURVIVED';
      else verdict = `caught (${(out.match(/ cases mismatch/g) || []).length ? out.match(/(\d+) of (\d+) \w+ cases mismatch/)[0] : 'failed'})`;
    } finally {
      spawnSync('git', ['checkout', '--', file], { cwd: root });
    }
  }
  if (verdict.startsWith('caught')) caught++; else failures++;
  console.log(`${verdict.padEnd(44)} ${name}`);
}
const after = spawnSync('git', ['status', '--porcelain'], { cwd: root, encoding: 'utf8' });
console.log('working tree after: ' + (after.stdout.trim() || 'clean'));
console.log(`${caught} of ${M.length} mutations caught`);
process.exitCode = failures ? 1 : 0;
