// Runs the ORIGINAL preact@10.28.4 (its CommonJS builds, which require('preact') loads) against the parity cases
// and prints what happened in each, as JSON.
//
// Run: node parity/oracle_preact.cjs <root> parity/preact/cases.json > parity/preact/expected.json
//
// <root> holds a node_modules layout with the original tarball: treat it as untrusted data, extract it into its
// own new, empty directory and run nothing from it except through this oracle:
//   mkdir -p <root>/node_modules/preact && tar -xzf preact-10.28.4.tgz --strip-components=1 -C <root>/node_modules/preact
// (GNU tar on Windows needs --force-local for paths like C:/...). Recorded with Node v25.9.0 on win32-x64; nothing in
// the recording depends on the machine.
//
// Each case runs in a configuration, a set of preact's entry points loaded in the order Go initialises the
// corresponding packages (a package after the ones it imports, otherwise by import path): core (preact), hooks
// (+ preact/hooks), compat (+ preact/hooks, preact/compat), jsx (+ preact/jsx-runtime), testutils (+ preact/hooks,
// preact/test-utils), debug (+ preact/devtools, preact/debug, preact/hooks), debugcompat (+ preact/devtools,
// preact/debug, preact/hooks, preact/compat) and devtools (+ preact/devtools); where preact/compat is loaded, the API
// also has preact/compat/client's and preact/compat/scheduler's functions. The modules are loaded afresh for every
// case (a clean require.cache), over a fresh fake DOM (parity/preact_dom.cjs, from parity/preact/dom.json) set as the
// global document. setTimeout and clearTimeout are replaced by a virtual clock (the twin of internal/jsloop's
// Virtual): a task runs by due time then scheduling order, Node's clamp makes a delay below 1 ms 1 ms, and V8's
// microtask queue is drained between tasks. Steps that do not flush run synchronously, so the microtasks they queue
// wait for the next flush. An exception thrown by a timer callback is recorded as uncaught; a rejection nothing
// handles as an unhandledRejection (Node reports it once the microtask queue is empty).
//
// The case language is documented in internal/preactspec/spec.go, which interprets the same cases in Go.
'use strict';
const path = require('path');
const fs = require('fs');
const { makeDOM } = require('./preact_dom.cjs');

const [rootArg, casesPath] = process.argv.slice(2);
const root = path.resolve(rootArg);
const pkgDir = path.join(root, 'node_modules', 'preact');
const cases = JSON.parse(fs.readFileSync(path.resolve(casesPath), 'utf8')).cases;
const schema = JSON.parse(fs.readFileSync(path.join(__dirname, 'preact', 'dom.json'), 'utf8'));

const CONFIGS = {
  core: ['preact'],
  hooks: ['preact', 'preact/hooks'],
  compat: ['preact', 'preact/hooks', 'preact/compat'],
  jsx: ['preact', 'preact/jsx-runtime'],
  testutils: ['preact', 'preact/hooks', 'preact/test-utils'],
  debug: ['preact', 'preact/devtools', 'preact/debug', 'preact/hooks'],
  debugcompat: ['preact', 'preact/devtools', 'preact/debug', 'preact/hooks', 'preact/compat'],
  devtools: ['preact', 'preact/devtools'],
};

const realSetTimeout = global.setTimeout;
const CONSOLE_METHODS = ['error', 'warn', 'log', 'info', 'debug'];
const realClearTimeout = global.clearTimeout;

// --- recording
let trace = null;
const rec = line => { if (trace) trace.push(line); };

// --- the per-case environment (rebuilt by setupCase)
let M = null; // loaded modules by entry point
let dom = null;
let env = null;
let attached = null; // the arguments of the devtools hook's attachPreact

function loadModules(config) {
  for (const k of Object.keys(require.cache)) if (k.startsWith(pkgDir + path.sep)) delete require.cache[k];
  const mods = {};
  for (const name of CONFIGS[config]) mods[name] = require(require.resolve(name, { paths: [root] }));
  return mods;
}

// --- encoding
const isVNode = v => v !== null && typeof v === 'object' && v.constructor === undefined && 'type' in v && '__k' in v;
function typeName(t) {
  if (typeof t === 'string') return JSON.stringify(t);
  if (t === null) return '#text';
  if (t === undefined) return 'undefined';
  if (M.preact && t === M.preact.Fragment) return 'Fragment';
  if (env) {
    for (const [n, c] of env.ctxs) {
      if (t === c) return 'Provider:' + n;
      if (t === c.Consumer) return 'Consumer:' + n;
    }
    for (const [n, c] of env.comps) if (t === c) return n;
    for (const [n, c] of Object.entries(env.values)) if (t === c && typeof c === 'function') return n;
  }
  if (typeof t === 'function') return 'fn:' + (t.displayName || t.name || '');
  return enc(t);
}
function encShort(v) {
  if (!isVNode(v)) return enc(v);
  let s = typeName(v.type);
  if (v.key !== undefined && v.key !== null) s += '#' + enc(v.key);
  return s;
}
function encProps(p) {
  if (p === null || typeof p !== 'object') return enc(p);
  return '{' + Object.keys(p).map(k => JSON.stringify(k) + ':' + enc(p[k])).join(',') + '}';
}
function encV(v) {
  let s = 'V(' + typeName(v.type);
  if (v.key !== undefined) s += ' key=' + enc(v.key);
  if (v.ref !== undefined) s += ' ref=' + enc(v.ref);
  return s + ' ' + encProps(v.props) + ')';
}
function encErr(e) {
  if (e instanceof DOMException) return `DOMException(${e.name}: ${e.message})`;
  if (e instanceof Error) return `${e.constructor === Error ? 'Error' : e.name}(${e.message})`;
  return 'thrown ' + enc(e);
}
function enc(v, depth = 0) {
  if (depth > 12) return '...';
  if (v === undefined) return 'undefined';
  if (v === null) return 'null';
  switch (typeof v) {
    case 'number': return Object.is(v, -0) ? '-0' : String(v);
    case 'string': return JSON.stringify(v);
    case 'boolean': return String(v);
    case 'bigint': return v + 'n';
    case 'symbol': return v.toString();
    case 'function': {
      if (dom && dom.nodeOf(v)) return dom.ref(dom.nodeOf(v));
      return typeName(v);
    }
  }
  const n = dom && dom.nodeOf(v);
  if (n) return dom.ref(n);
  if (dom && dom.isEvent(v)) return 'Event(' + v.type + ')';
  if (Array.isArray(v)) return '[' + v.map(x => enc(x, depth + 1)).join(',') + ']';
  if (isVNode(v)) return encV(v);
  if (v instanceof Error || v instanceof DOMException) return encErr(v);
  if (v instanceof Promise) return 'Promise';
  if (M.preact && v instanceof M.preact.Component) return 'C(' + typeName(v.constructor === M.preact.Component && v.__v ? v.__v.type : v.constructor) + ')';
  const proto = Object.getPrototypeOf(v);
  if (proto === Object.prototype || proto === null) {
    return '{' + Object.keys(v).map(k => JSON.stringify(k) + ':' + enc(v[k], depth + 1)).join(',') + '}';
  }
  return 'object';
}
// vdump renders a vnode with preact's internal fields.
function vdump(v) {
  if (!isVNode(v)) return enc(v);
  const kids = v.__k === null ? 'null' : v.__k === undefined ? 'undefined' : '[' + v.__k.map(c => (c ? vdump(c) : 'null')).join(',') + ']';
  return `{${encV(v)} depth=${enc(v.__b)} index=${enc(v.__i)} flags=${enc(v.__u)} original=${enc(v.__v)} dom=${enc(v.__e)} children=${kids}}`;
}

// --- the virtual clock
class VirtualClock {
  constructor() { this.now = 0; this.seq = 0; this.tasks = []; this.ran = 0; }
  setTimeout(fn, ms) {
    let d = Number(ms);
    if (!(d >= 1 && d <= 2147483647)) d = 1;
    d = Math.trunc(d);
    const t = { due: this.now + d, seq: this.seq++, fn, queued: true };
    this.tasks.push(t);
    return t;
  }
  clearTimeout(t) {
    if (!t || !t.queued) return;
    t.queued = false;
    this.tasks.splice(this.tasks.indexOf(t), 1);
  }
  next(limit) {
    let b = -1;
    for (let i = 0; i < this.tasks.length; i++) {
      const t = this.tasks[i];
      if (limit !== undefined && t.due > limit) continue;
      if (b < 0 || t.due < this.tasks[b].due || (t.due === this.tasks[b].due && t.seq < this.tasks[b].seq)) b = i;
    }
    return b;
  }
  async run(limit) {
    for (;;) {
      await flush();
      const i = this.next(limit);
      if (i < 0) break;
      if (++this.ran > 10000) throw new Error('virtual clock ran too many tasks');
      const t = this.tasks.splice(i, 1)[0];
      t.queued = false;
      if (t.due > this.now) this.now = t.due;
      try { t.fn(); } catch (e) { rec('uncaught ' + encErr(e)); }
    }
    if (limit !== undefined && limit > this.now) this.now = limit;
  }
}
const flush = () => new Promise(resolve => setImmediate(resolve));
process.on('unhandledRejection', reason => rec('unhandledRejection ' + encErr(reason)));

// --- the interpreter
class Throw { constructor(v) { this.v = v; } }
class Return { constructor(v) { this.v = v; } }

function lookup(scope, n) {
  for (let s = scope; s; s = s.__parent) if (Object.prototype.hasOwnProperty.call(s, n)) return s;
  return null;
}
const child = scope => ({ __parent: scope });

function api(name) {
  const f = env.api[name];
  if (f === undefined) throw new Error('unknown api ' + name + ' in configuration ' + env.config);
  return f;
}

function evalType(t, scope) {
  if (typeof t === 'string') return t;
  return evalExpr(t, scope);
}

function evalExpr(e, scope) {
  if (e === null || typeof e !== 'object') return e;
  if (Array.isArray(e)) return e.map(x => evalExpr(x, scope));
  const E = x => evalExpr(x, scope);
  switch (e.$) {
    case 'undef': return undefined;
    case 'num': return Number(e.v);
    case 'big': return BigInt(e.v);
    case 'sym': return Symbol(e.d);
    case 'symfor': return Symbol.for(e.k);
    case 'obj': { const o = {}; for (const [k, v] of e.p || []) o[k] = E(v); return o; }
    case 'arr': return (e.items || []).map(E);
    case 'h': {
      const args = [evalType(e.t, scope), e.p === undefined || e.p === null ? null : E(e.p)];
      if (e.c !== undefined) for (const c of e.c) args.push(E(c));
      return M.preact.createElement.apply(null, args);
    }
    case 'comp': { const c = env.comps.get(e.n); if (!c) throw new Error('unknown component ' + e.n); return c; }
    case 'frag': return M.preact.Fragment;
    case 'ctx': return env.ctxs.get(e.n);
    case 'consumer': return env.ctxs.get(e.n).Consumer;
    case 'value': { const v = env.values[e.n]; if (v === undefined && !(e.n in env.values)) throw new Error('unknown value ' + e.n); return v; }
    case 'var': { const s = lookup(scope, e.n); if (!s) throw new Error('unbound ' + e.n); return s[e.n]; }
    case 'this': { const s = lookup(scope, 'this'); return s ? s.this : undefined; }
    case 'get': { const o = E(e.o); const k = typeof e.k === 'string' ? e.k : E(e.k); return o[k]; }
    case 'has': { const o = E(e.o); const k = typeof e.k === 'string' ? e.k : E(e.k); return k in o; }
    case 'call': { const f = E(e.f); const a = (e.a || []).map(E); return f.apply(undefined, a); }
    case 'mcall': { const o = E(e.o); const a = (e.a || []).map(E); return o[e.m].apply(o, a); }
    case 'api': { const a = (e.a || []).map(E); return api(e.f).apply(null, a); }
    case 'fn': return makeFn(e, scope);
    case 'add': return E(e.a) + E(e.b);
    case 'sub': return E(e.a) - E(e.b);
    case 'mul': return E(e.a) * E(e.b);
    case 'eq': return E(e.a) === E(e.b);
    case 'ne': return E(e.a) !== E(e.b);
    case 'leq': return E(e.a) == E(e.b);
    case 'lt': return E(e.a) < E(e.b);
    case 'gt': return E(e.a) > E(e.b);
    case 'not': return !E(e.v);
    case 'and': return E(e.a) && E(e.b);
    case 'or': return E(e.a) || E(e.b);
    case 'cond': return E(e.c) ? E(e.t) : E(e.f);
    case 'typeof': return typeof E(e.v);
    case 'str': return String(E(e.v));
    case 'cat': return e.a.map(E).reduce((a, b) => a + b, '');
    case 'len': return E(e.v).length;
    case 'map': { const a = E(e.a); const f = E(e.f); return a.map((x, i) => f(x, i)); }
    case 'g': return env.globals[e.n];
    case 'gset': return (env.globals[e.n] = E(e.v));
    case 'promise': return env.promises.get(e.n).p;
    case 'error': return new Error(typeof e.m === 'string' ? e.m : E(e.m));
    case 'typeerror': return new TypeError(typeof e.m === 'string' ? e.m : E(e.m));
    case 'node': {
      let n = env.containers.get(e.c);
      for (const i of e.path || []) n = n.childNodes[i];
      return n;
    }
    case 'container': return env.containers.get(e.n);
    case 'doc': return dom.document;
    case 'byid': { const n = dom.find(dom.body, e.id); return n ? n.proxy : null; }
    case 'log': { const v = E(e.v); rec('log ' + (e.label ? e.label + ' ' : '') + enc(v)); return v; }
    case 'seq': { let v; for (const x of e.a) v = E(x); return v; }
    case 'vdump': return vdump(E(e.v));
  }
  throw new Error('bad expression ' + JSON.stringify(e));
}

function makeFn(e, scope) {
  const f = function () {
    const s = child(scope);
    s.this = this;
    (e.ps || []).forEach((p, i) => { s[p] = arguments[i]; });
    if (e.rest) s[e.rest] = Array.prototype.slice.call(arguments, (e.ps || []).length);
    return runBody(e, s);
  };
  Object.defineProperty(f, 'name', { value: e.name === undefined ? '' : e.name });
  Object.defineProperty(f, 'length', { value: (e.ps || []).length }); // the parameters it declares
  return f;
}

function runBody(def, scope) {
  const r = runStmts(def.body || [], scope);
  if (r) return r.v;
  return evalExpr(def.ret === undefined ? { $: 'undef' } : def.ret, scope);
}

function runStmts(stmts, scope) {
  if (!Array.isArray(stmts)) throw new Error('bad statements ' + JSON.stringify(stmts));
  for (const s of stmts) {
    if (s.let !== undefined) {
      const v = evalExpr(s.v, scope);
      if (Array.isArray(s.let)) s.let.forEach((n, i) => { scope[n] = v[i]; });
      else scope[s.let] = v;
    } else if (s.set !== undefined) {
      const t = lookup(scope, s.set);
      if (!t) throw new Error('unbound ' + s.set);
      t[s.set] = evalExpr(s.v, scope);
    } else if (s.pset !== undefined) {
      const o = evalExpr(s.pset[0], scope);
      const k = typeof s.pset[1] === 'string' ? s.pset[1] : evalExpr(s.pset[1], scope);
      o[k] = evalExpr(s.v, scope);
    } else if (s.do !== undefined) {
      evalExpr(s.do, scope);
    } else if (s.log !== undefined) {
      rec('log ' + (s.label ? s.label + ' ' : '') + enc(evalExpr(s.log, scope)));
    } else if (s.if !== undefined) {
      const r = runStmts(evalExpr(s.if, scope) ? s.then || [] : s.else || [], scope);
      if (r) return r;
    } else if (s.return !== undefined) {
      return new Return(evalExpr(s.return, scope));
    } else if (s.throw !== undefined) {
      throw evalExpr(s.throw, scope);
    } else if (s.try !== undefined) {
      try {
        const r = runStmts(s.try, scope);
        if (r) return r;
      } catch (err) {
        scope[s.catch || 'e'] = err;
        const r = runStmts(s.handle || [], scope);
        if (r) return r;
      }
    } else throw new Error('bad statement ' + JSON.stringify(s));
  }
  return null;
}

// --- components
function encArgs(args) { return Array.from(args, a => enc(a)).join(', '); }

function makeComp(name, def) {
  switch (def.kind) {
    case 'fn': {
      const C = function (props, context) {
        if (!def.quiet) rec(`render ${name} ${encProps(props)}`);
        const s = { this: this, props, context };
        return runBody(def, s);
      };
      Object.defineProperty(C, 'name', { value: def.name === undefined ? name : def.name });
      if (def.displayName !== undefined) C.displayName = def.displayName;
      if (def.defaultProps !== undefined) C.defaultProps = evalExpr(def.defaultProps, {});
      if (def.contextType !== undefined) C.contextType = env.ctxs.get(def.contextType);
      if (def.propTypes !== undefined) C.propTypes = evalExpr(def.propTypes, {});
      return C;
    }
    case 'class': {
      const Base = def.extends === undefined || def.extends === 'Component' ? M.preact.Component : def.extends === 'PureComponent' ? env.values.PureComponent : env.comps.get(def.extends);
      const methods = def.methods || [];
      const C = ({ [name]: class extends Base {
        constructor(props, context) {
          super(props, context);
          if (!def.quiet) rec(`new ${name} ${encProps(props)}`);
          if (def.ctor) runStmts(def.ctor, { this: this, props, context });
        }
      } })[name];
      for (const [m, body] of methods) {
        C.prototype[m] = function () {
          if (!def.quiet && !body.quiet) rec(`${name}.${m}(${encArgs(arguments)})`);
          const s = { this: this };
          (body.ps || []).forEach((p, i) => { s[p] = arguments[i]; });
          return runBody(body, s);
        };
      }
      if (def.name !== undefined) Object.defineProperty(C, 'name', { value: def.name });
      const st = def.statics || {};
      if (st.displayName !== undefined) C.displayName = st.displayName;
      if (st.defaultProps !== undefined) C.defaultProps = evalExpr(st.defaultProps, {});
      if (st.contextType !== undefined) C.contextType = env.ctxs.get(st.contextType);
      if (st.propTypes !== undefined) C.propTypes = evalExpr(st.propTypes, {});
      if (st.getDerivedStateFromProps !== undefined) {
        const f = evalExpr(st.getDerivedStateFromProps, {});
        C.getDerivedStateFromProps = function (props, state) { rec(`${name}.getDerivedStateFromProps(${encArgs(arguments)})`); return f(props, state); };
      }
      if (st.getDerivedStateFromError !== undefined) {
        const f = evalExpr(st.getDerivedStateFromError, {});
        C.getDerivedStateFromError = function (err) { rec(`${name}.getDerivedStateFromError(${encArgs(arguments)})`); return f(err); };
      }
      return C;
    }
    case 'expr': return evalExpr(def.v, {});
  }
  throw new Error('bad component kind ' + def.kind);
}

// --- spies on preact's options
const OPTION_NAMES = {
  vnode: 'vnode', diff: '__b', render: '__r', diffed: 'diffed', commit: '__c', unmount: 'unmount', root: '__', hook: '__h',
  catchError: '__e', event: 'event', hydrationMismatch: '__m', useDebugValue: 'useDebugValue', addHookName: '__a',
  skipEffects: '__s',
};
function installSpies(names) {
  const options = M.preact.options;
  for (const name of names) {
    const key = OPTION_NAMES[name];
    const old = options[key];
    switch (name) {
      case 'commit':
        options[key] = (root, queue) => { rec(`opt.commit ${encShort(root)} [${queue.map(c => enc(c)).join(',')}]`); if (old) old(root, queue); };
        break;
      case 'root':
        options[key] = (vnode, parent) => { rec(`opt.root ${encShort(vnode)} ${enc(parent)}`); if (old) old(vnode, parent); };
        break;
      case 'hook':
        options[key] = (c, index, type) => { rec(`opt.hook ${enc(c)} ${index} ${type}`); if (old) old(c, index, type); };
        break;
      case 'catchError':
        options[key] = (err, vnode, oldVNode, info) => { rec(`opt.catchError ${encErr(err)} ${encShort(vnode)}`); return old(err, vnode, oldVNode, info); };
        break;
      case 'event':
        options[key] = e => { rec(`opt.event ${e.type}`); return old ? old(e) : e; };
        break;
      case 'hydrationMismatch':
        options[key] = (vnode, excess) => { rec(`opt.hydrationMismatch ${encShort(vnode)} [${(excess || []).map(x => enc(x)).join(',')}]`); if (old) old(vnode, excess); };
        break;
      case 'useDebugValue':
        options[key] = v => { rec(`opt.useDebugValue ${enc(v)}`); if (old) old(v); };
        break;
      default:
        options[key] = vnode => { rec(`opt.${name} ${encShort(vnode)}`); if (old) old(vnode); };
    }
  }
}

// --- the API of each entry point, by name
function makeAPI(config) {
  const p = M.preact;
  const a = {
    h: p.h, createElement: p.createElement, cloneElement: p.cloneElement, createRef: p.createRef,
    isValidElement: p.isValidElement, toChildArray: p.toChildArray, createContext: p.createContext,
    render: p.render, hydrate: p.hydrate,
    setOption: (name, value) => { p.options[OPTION_NAMES[name] || name] = value; },
    getOption: name => p.options[OPTION_NAMES[name] || name],
    vdump,
  };
  const values = { Component: p.Component, Fragment: p.Fragment };
  const h = M['preact/hooks'];
  if (h) {
    for (const k of ['useState', 'useReducer', 'useEffect', 'useLayoutEffect', 'useRef', 'useImperativeHandle', 'useMemo', 'useCallback', 'useContext', 'useDebugValue', 'useErrorBoundary', 'useId']) a[k] = h[k];
  }
  const c = M['preact/compat'];
  if (c) {
    for (const k of ['memo', 'forwardRef', 'lazy', 'createPortal', 'unmountComponentAtNode', 'findDOMNode', 'flushSync', 'unstable_batchedUpdates', 'isElement', 'isFragment', 'isMemo', 'createFactory', 'startTransition', 'useTransition', 'useDeferredValue', 'useInsertionEffect', 'useSyncExternalStore']) a[k] = c[k];
    a['compat.render'] = c.render;
    a['compat.hydrate'] = c.hydrate;
    a['compat.isValidElement'] = c.isValidElement;
    a['compat.cloneElement'] = c.cloneElement;
    a['compat.createElement'] = c.createElement;
    a['Children.map'] = c.Children.map;
    a['Children.forEach'] = c.Children.forEach;
    a['Children.count'] = c.Children.count;
    a['Children.only'] = c.Children.only;
    a['Children.toArray'] = c.Children.toArray;
    a.readContext = ctx => c.__SECRET_INTERNALS_DO_NOT_USE_OR_YOU_WILL_BE_FIRED.ReactCurrentDispatcher.current.readContext(ctx);
    values.PureComponent = c.PureComponent;
    values.Suspense = c.Suspense;
    values.SuspenseList = c.SuspenseList;
    values.StrictMode = c.StrictMode;
    values.version = c.version;
    const client = require(require.resolve('preact/compat/client', { paths: [root] }));
    a.createRoot = client.createRoot;
    a.hydrateRoot = client.hydrateRoot;
    // preact/compat/scheduler: its two functions, its numeric exports as an object, and the names of all its exports
    const scheduler = require(require.resolve('preact/compat/scheduler', { paths: [root] }));
    a['scheduler.unstable_runWithPriority'] = scheduler.unstable_runWithPriority;
    a['scheduler.unstable_now'] = scheduler.unstable_now;
    values.scheduler = Object.fromEntries(Object.entries(scheduler).filter(([, v]) => typeof v === 'number'));
    values.schedulerExports = Object.keys(scheduler);
  }
  const j = M['preact/jsx-runtime'];
  if (j) for (const k of ['jsx', 'jsxs', 'jsxDEV', 'jsxTemplate', 'jsxAttr', 'jsxEscape']) a[k] = j[k];
  const t = M['preact/test-utils'];
  if (t) for (const k of ['act', 'setupRerender', 'teardown']) a[k] = t[k];
  const d = M['preact/devtools'];
  if (d) {
    a.addHookName = d.addHookName;
    // what the devtools hook was attached with: is it preact's options, Fragment and Component?
    a.devtoolsAttached = () => attached && [attached.options === p.options, attached.internals.Fragment === p.Fragment, attached.internals.Component === p.Component];
  }
  const g = M['preact/debug'];
  if (g) for (const k of ['getDisplayName', 'getOwnerStack', 'getCurrentVNode', 'resetPropWarnings']) a[k] = g[k];
  return { api: a, values };
}

// --- running a case
function setupCase(c) {
  const config = c.config || 'core';
  M = null;
  dom = makeDOM(schema, rec, (v) => enc(v));
  dom.setErrorEncoder(encErr);
  global.document = dom.document;
  attached = null;
  if (c.devtoolsHook) {
    globalThis.__PREACT_DEVTOOLS__ = {
      attachPreact(version, options, internals) {
        attached = { options, internals };
        rec(`devtools.attachPreact ${enc(version)} ${typeof options} ${Object.keys(internals).join(',')}`);
      },
    };
  }
  M = loadModules(config);
  const { api: apiTable, values } = makeAPI(config);
  env = { config, api: apiTable, values, comps: new Map(), ctxs: new Map(), globals: {}, promises: new Map(), containers: new Map() };
  for (const [name, spec] of c.dom || [['root', ['div', [['id', 'root']]]]]) {
    const n = dom.build(spec);
    dom.attach(n);
    env.containers.set(name, n.proxy);
  }
  for (const [name, def] of c.ctxs || []) {
    const ctx = M.preact.createContext(def.default === undefined ? undefined : evalExpr(def.default, {}));
    if (def.displayName !== undefined) ctx.displayName = def.displayName;
    env.ctxs.set(name, ctx);
  }
  for (const def of c.promises || []) {
    let resolve, reject;
    const p = new Promise((a, b) => { resolve = a; reject = b; });
    env.promises.set(def.n, { p, resolve, reject });
  }
  for (const [name, def] of c.comps || []) env.comps.set(name, makeComp(name, def));
  if (c.spy) installSpies(c.spy);
}

// runStep runs one step. The steps that wait (flush, run, advance) return a promise; the others run synchronously,
// so the microtasks they queue wait for the next step that waits.
function runStep(s, clock) {
  const E = x => evalExpr(x, {});
  if (s.render !== undefined || s.hydrate !== undefined) checkInto(s);
  if (s.render !== undefined) {
    const args = [E(s.render), env.containers.get(s.into || 'root')];
    if (s.replace !== undefined) args.push(E(s.replace));
    M.preact.render.apply(null, args);
  } else if (s.hydrate !== undefined) {
    M.preact.hydrate(E(s.hydrate), env.containers.get(s.into || 'root'));
  } else if (s.do !== undefined) {
    E(s.do);
  } else if (s.log !== undefined) {
    rec('log ' + (s.label ? s.label + ' ' : '') + enc(E(s.log)));
  } else if (s.flush) {
    return flush();
  } else if (s.run) {
    return clock.run();
  } else if (s.advance !== undefined) {
    return clock.run(clock.now + s.advance);
  } else if (s.dispatch !== undefined) {
    const target = dom.nodeOf(E(s.dispatch));
    const init = s.init || {};
    const props = (init.props || []).map(([k, v]) => [k, E(v)]);
    dom.dispatch(target, s.type, { bubbles: init.bubbles, cancelable: init.cancelable, props });
  } else if (s.dom !== undefined) {
    rec(`dom ${s.dom}: ${dom.serialize(dom.nodeOf(env.containers.get(s.dom)))}`);
  } else if (s.resolve !== undefined) {
    env.promises.get(s.resolve).resolve(s.v === undefined ? undefined : E(s.v));
  } else if (s.reject !== undefined) {
    env.promises.get(s.reject).reject(s.v === undefined ? undefined : E(s.v));
  } else if (s.vdump !== undefined) {
    rec('vdump ' + vdump(E(s.vdump)));
  } else throw new Error('bad step ' + JSON.stringify(s));
}

function checkInto(s) {
  if (s.into !== undefined && (typeof s.into !== 'string' || !env.containers.has(s.into))) throw new Error('bad step ' + JSON.stringify(s));
}

async function runCase(c) {
  trace = [];
  const clock = new VirtualClock();
  global.setTimeout = (fn, ms) => clock.setTimeout(fn, ms);
  global.clearTimeout = t => clock.clearTimeout(t);
  const savedConsole = {};
  for (const m of CONSOLE_METHODS) {
    savedConsole[m] = console[m];
    console[m] = (...args) => rec(`console.${m} ${args.map(a => enc(a)).join(' ')}`);
  }
  try {
    setupCase(c);
    for (const s of c.steps) {
      try {
        const wait = runStep(s, clock);
        if (wait) await wait;
      } catch (e) {
        if (e instanceof Error && /^(bad |unknown |unbound )/.test(e.message)) throw e;
        rec('throws ' + encErr(e));
      }
    }
    await clock.run();
    rec(`end t=${clock.now}`);
    for (const [name, n] of env.containers) rec(`dom ${name}: ${dom.serialize(dom.nodeOf(n))}`);
  } finally {
    for (const m of CONSOLE_METHODS) console[m] = savedConsole[m];
    global.setTimeout = realSetTimeout;
    global.clearTimeout = realClearTimeout;
    delete global.document;
    delete globalThis.__PREACT_DEVTOOLS__;
  }
  const out = trace;
  trace = null;
  return out;
}

(async () => {
  const results = [];
  for (const c of cases) results.push({ name: c.name, trace: await runCase(c) });
  const version = JSON.parse(fs.readFileSync(path.join(pkgDir, 'package.json'), 'utf8')).version;
  process.stdout.write(JSON.stringify({ node: process.version, preact: version, results }, null, 1) + '\n');
})().catch(e => { console.error(e); process.exit(1); });
