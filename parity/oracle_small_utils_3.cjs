// Runs the ORIGINAL packages of the small-utils-3 batch against parity/small-utils-3/cases.json and prints what they do,
// as JSON: json-schema 0.4.0 (lib/validate.js and lib/links.js), @standard-schema/spec 1.1.0, domelementtype 2.3.0,
// domhandler 5.0.3, @tokenizer/token 0.3.0, istanbul-lib-coverage 3.2.2, is-stream 2.0.1, bs58 5.0.0 (with base-x
// 4.0.1), yallist 4.0.0, fast-safe-stringify 2.1.1, natural-compare 1.4.0, jest-regex-util 29.6.3, @emotion/memoize
// 0.9.0, @emotion/utils 1.4.2, uint8array-extras 1.5.0, universalify 2.0.1, web-namespaces 2.0.1,
// module-details-from-path 1.0.4, strip-json-comments 3.1.1, sisteransi 1.0.5, json-stringify-safe 5.0.1,
// @floating-ui/utils 0.2.11 (with ./dom) and fast-deep-equal 3.1.3's es6/index.js, react.js and es6/react.js.
//
// Run: node parity/oracle_small_utils_3.cjs <root> parity/small-utils-3/cases.json > parity/small-utils-3/expected.json
//
// <root> holds a node_modules layout of the tarballs of PACKAGES below, each at its version. Treat the tarballs as
// untrusted data: extract each into its own new, empty directory and run nothing from them except through this
// oracle:
//   for p in <each name-version of PACKAGES>; do
//     mkdir -p <root>/node_modules/<name> && tar -xzf <name>-<version>.tgz --strip-components=1 -C <root>/node_modules/<name>
//   done
// (GNU tar on Windows needs --force-local for paths like C:/...). The packages are loaded by name from <root>, so their
// "main" and "exports" apply as they would in an application; this script checks that each is at its version, that it
// resolves to the file it should, and that bs58 loads base-x 4.0.1 and domhandler loads domelementtype from <root>.
// Each package with an "import" build is imported too, and each call of such a package runs through both builds: the
// script fails unless they agree (domelementtype, domhandler, @floating-ui/utils and its ./dom, @emotion/memoize,
// @emotion/utils), or the package is an ES module only (uint8array-extras, web-namespaces). fast-deep-equal's other
// builds are loaded by their paths (the package has no "exports"), as json-schema's lib/links.js is.
//
// This script runs its work in child processes started without NODE_OPTIONS, with process.argv, process.env and
// process.platform pinned before anything of the batch is loaded: one for the cases (a Linux process with no environment
// variables and no `document` or `window`), and one for each row of the cases:
//   - "path" rows pin the path module's sep ("/" or "\\"), which jest-regex-util reads at each call and
//     module-details-from-path when it is loaded, and run their calls;
//   - "emotion" rows load @emotion/memoize and @emotion/utils under export conditions (--conditions), with a
//     globalThis.document or without, and with process.env.NODE_ENV, and run their calls.
// (@floating-ui/utils/dom is recorded as it runs in Node, with no window: there are no rows with one.)
//
// Recorded (the case language and the description of values are documented in internal/smallutils3spec/spec.go):
//   - exports: each module's export names, with their typeof, and the length and name of the functions;
//   - identities: facts about the modules (which build is which, what a value is);
//   - calls: for each call case, what the function returns or throws, the log of its host objects and scripted
//     functions, and its named values after the call;
//   - programs: for each program, what each op gives, the log, and the named values after it;
//   - rows: for each row, its exports and the records of its calls and programs;
//   - hangs: for each case that may never return, run in a child of its own that is stopped after five seconds, its
//     record, or "never returned".
// Each record of a case is written as its JSON (JSON.stringify).
//
// Recorded with Node v25.9.0 on win32-x64; nothing in the recording depends on the machine.
'use strict';
const fs = require('fs');
const path = require('path');
const { createRequire } = require('module');
const { spawnSync } = require('child_process');
const { pathToFileURL } = require('url');

// name: [version, the file "main" or "exports" resolves to (by require), the file of the "import" condition or null]
const PACKAGES = {
  'json-schema': ['0.4.0', 'lib/validate.js', null],
  '@standard-schema/spec': ['1.1.0', 'dist/index.cjs', 'dist/index.js'],
  domelementtype: ['2.3.0', 'lib/index.js', 'lib/esm/index.js'],
  domhandler: ['5.0.3', 'lib/index.js', 'lib/esm/index.js'],
  '@tokenizer/token': ['0.3.0', null, null],
  'istanbul-lib-coverage': ['3.2.2', 'index.js', null],
  'is-stream': ['2.0.1', 'index.js', null],
  bs58: ['5.0.0', 'index.js', null],
  'base-x': ['4.0.1', 'src/index.js', null],
  yallist: ['4.0.0', 'yallist.js', null],
  'fast-safe-stringify': ['2.1.1', 'index.js', null],
  'natural-compare': ['1.4.0', 'index.js', null],
  'jest-regex-util': ['29.6.3', 'build/index.js', null],
  '@emotion/memoize': ['0.9.0', 'dist/emotion-memoize.cjs.js', 'dist/emotion-memoize.cjs.mjs'],
  '@emotion/utils': ['1.4.2', 'dist/emotion-utils.cjs.js', 'dist/emotion-utils.cjs.mjs'],
  'uint8array-extras': ['1.5.0', 'index.js', 'index.js'],
  universalify: ['2.0.1', 'index.js', null],
  'web-namespaces': ['2.0.1', 'index.js', 'index.js'],
  'module-details-from-path': ['1.0.4', 'index.js', null],
  'strip-json-comments': ['3.1.1', 'index.js', null],
  sisteransi: ['1.0.5', 'src/index.js', null],
  'json-stringify-safe': ['5.0.1', 'stringify.js', null],
  '@floating-ui/utils': ['0.2.11', 'dist/floating-ui.utils.umd.js', 'dist/floating-ui.utils.mjs'],
  'fast-deep-equal': ['3.1.3', 'index.js', null],
};

// Other entry points: specifier -> [the file of require, the file of import or null].
const ENTRIES = {
  '@floating-ui/utils/dom': ['@floating-ui/utils/dist/floating-ui.utils.dom.umd.js', '@floating-ui/utils/dist/floating-ui.utils.dom.mjs'],
};

// Files loaded by their paths (packages without "exports").
const FILES = {
  'json-schema/lib/links': 'json-schema/lib/links.js',
  'fast-deep-equal/es6': 'fast-deep-equal/es6/index.js',
  'fast-deep-equal/react': 'fast-deep-equal/react.js',
  'fast-deep-equal/es6/react': 'fast-deep-equal/es6/react.js',
};

const [rootArg, casesPath, mode] = process.argv.slice(2);
const root = path.resolve(rootArg);
const cases = JSON.parse(fs.readFileSync(path.resolve(casesPath), 'utf8'));
const rootRequire = createRequire(path.join(root, 'oracle.cjs'));
const nm = (...p) => path.join(root, 'node_modules', ...p);

// errorOf is [name, message].
const errorOf = e => (e instanceof Error || (e && typeof e === 'object' && 'message' in e) ? [e.name, String(e.message)] : ['(thrown)', describe(e, newState())]);

// CaseError is a mistake in a case (not an outcome of the packages): it ends the recording.
class CaseError extends Error {}

const write = s => fs.writeSync(1, s);

// With ORACLE_TRACE set, the children write the name of each case to standard error before they run it (to find a case
// that never returns).
const TRACE = process.env.ORACLE_TRACE;

function pin(row) {
  process.argv = ['node', '/app/index.js'];
  process.env = Object.assign({}, row.env || {});
  Object.defineProperty(process, 'platform', { value: 'linux' });
  process.cwd = () => '/work/app';
}

// ---- the value language (see internal/smallutils3spec/spec.go) -----------------------------------------------------

function newState() {
  return { named: new Map(), order: [], ids: new Map(), hosts: new Map(), log: [] };
}

function name(st, id, v) {
  if (st.named.has(id)) throw new CaseError(id + ' named twice');
  st.named.set(id, v);
  st.order.push(id);
  st.ids.set(v, id);
}

const OPS = {
  arg0: a => a,
  // the arguments as an array
  args: (...a) => a,
  // a + b
  add: (a, b) => a + b,
  // String(a).toUpperCase()
  upper: a => String(a).toUpperCase(),
  // a callback that gives "v:" + value (a replacer)
  tag: (k, v) => (typeof v === 'number' ? 'n' + v : v),
};

const CTORS = { String, Number, Boolean, Object, Array, Date, RegExp, Function, Map, Set, Error, Uint8Array, ArrayBuffer, Promise };
// the names of internal/jsglobal's constructors (jsglobal.Names)
const GLOBAL_NAMES = ['Object', 'Function', 'Array', 'String', 'Number', 'Boolean', 'Symbol', 'BigInt', 'Date', 'RegExp', 'Map', 'Set',
  'Error', 'TypeError', 'RangeError', 'Promise', 'ArrayBuffer', 'DataView', 'Int8Array', 'Uint8Array', 'Uint8ClampedArray', 'Int16Array',
  'Uint16Array', 'Int32Array', 'Uint32Array', 'Float16Array', 'Float32Array', 'Float64Array', 'BigInt64Array', 'BigUint64Array'];

// STREAMS make the Node streams of the kinds the cases name.
const STREAMS = {
  stream: () => new (require('stream'))(),
  readable: () => new (require('stream').Readable)(),
  writable: () => new (require('stream').Writable)(),
  duplex: () => new (require('stream').Duplex)(),
  transform: () => new (require('stream').Transform)(),
  passthrough: () => new (require('stream').PassThrough)(),
  'writable ended': () => { const w = new (require('stream').Writable)({ write(c, e, cb) { cb(); } }); w.end(); return w; },
  'readable destroyed': () => { const r = new (require('stream').Readable)(); r.on('error', () => {}); r.destroy(); return r; },
  'duplex not writable': () => new (require('stream').Duplex)({ writable: false }),
  'duplex not readable': () => new (require('stream').Duplex)({ readable: false }),
};
const STREAM_PROPS = ['pipe', 'writable', '_write', '_writableState', 'readable', '_read', '_readableState', '_transform'];

function build(spec, st) {
  if (spec === null || typeof spec !== 'object') return spec;
  if (Array.isArray(spec)) throw new CaseError('an array is no spec: ' + JSON.stringify(spec));
  switch (spec.$) {
    case 'undef':
      return undefined;
    case 'num':
      return Number(spec.v);
    case 'big':
      return BigInt(spec.v);
    case 'sym':
      if (spec.d === null) throw new CaseError('a symbol without description');
      return Symbol(spec.d);
    case 'symx': {
      const s = spec.for ? Symbol.for(spec.d) : Symbol(spec.d);
      if (spec.id !== undefined) name(st, spec.id, s);
      return s;
    }
    case 'fn':
      return function () {};
    case 'fnx': {
      let calls = 0;
      const fname = spec.name === undefined ? '' : spec.name;
      const f = { [fname]: function (...args) {
        st.log.push(['call', spec.id === undefined ? null : spec.id, describe(this, st), args.map(a => describe(a, st))]);
        calls++;
        for (const op of spec.do || []) {
          if (!st.module) throw new CaseError('a scripted function with ops outside a program');
          const out = runOpSync(st, op, st.module);
          if (out.throw) throw new CaseError('an op of a scripted function threw: ' + JSON.stringify(out));
        }
        if (spec.callLast !== undefined) {
          const cb = args[args.length - 1];
          if (spec.later) queueMicrotask(() => cb(...cbArgs));
          else cb(...cbArgs);
        }
        if (spec.throw !== undefined) throw new Error(spec.throw);
        if (spec.op !== undefined) {
          if (!OPS[spec.op]) throw new CaseError('unknown op ' + spec.op);
          return OPS[spec.op](...args);
        }
        if (rets.length === 0) return undefined;
        return rets[Math.min(calls - 1, rets.length - 1)];
      } }[fname];
      if (spec.id !== undefined) name(st, spec.id, f);
      for (const [k, v] of spec.props || []) f[k] = build(v, st);
      const rets = (spec.rets || []).map(r => build(r, st));
      const cbArgs = (spec.callLast || []).map(r => build(r, st));
      return f;
    }
    case 'promise': {
      const p = spec.reject !== undefined ? Promise.reject(build(spec.reject, st)) : Promise.resolve(build(spec.fulfill, st));
      if (spec.id !== undefined) name(st, spec.id, p);
      return p;
    }
    case 'u8':
      return new Uint8Array(spec.items);
    case 'obj': {
      const o = {};
      if (spec.id !== undefined) name(st, spec.id, o);
      for (const [k, v] of spec.props) {
        const value = build(v, st);
        if (spec.own) Object.defineProperty(o, k, { value, writable: true, enumerable: true, configurable: true });
        else o[k] = value;
      }
      return o;
    }
    case 'objx': {
      const o = {};
      if (spec.id !== undefined) name(st, spec.id, o);
      for (const [k, v] of spec.props) {
        const key = typeof k === 'string' ? k : build(k, st);
        if (typeof key !== 'string' && typeof key !== 'symbol') throw new CaseError('an objx key that is no string or symbol');
        o[key] = build(v, st);
      }
      return o;
    }
    case 'arr': {
      const a = [];
      if (spec.id !== undefined) name(st, spec.id, a);
      for (const v of spec.items) a.push(build(v, st));
      return a;
    }
    case 're':
      return new RegExp(spec.source, spec.flags);
    case 'map':
      return new Map(spec.entries.map(([k, v]) => [build(k, st), build(v, st)]));
    case 'set':
      return new Set(spec.items.map(v => build(v, st)));
    case 'date':
      return new Date(spec.t);
    case 'err':
      return new Error(spec.m);
    case 'ref':
      if (!st.named.has(spec.id)) throw new CaseError('no value named ' + spec.id);
      return st.named.get(spec.id);
    case 'host':
      return host(spec, st, false);
    case 'hostx':
      return host(spec, st, true);
    case 'ctor':
      if (!CTORS[spec.name]) throw new CaseError('no constructor ' + spec.name);
      return CTORS[spec.name];
    case 'stream':
      if (!STREAMS[spec.kind]) throw new CaseError('no stream ' + spec.kind);
      return STREAMS[spec.kind]();
    case 'ab': {
      const b = new ArrayBuffer(spec.items.length);
      new Uint8Array(b).set(spec.items);
      if (spec.id !== undefined) name(st, spec.id, b);
      return b;
    }
    case 'view': {
      // new kind(buffer, offset, length) over a named ArrayBuffer (or a new one of the items)
      const buffer = build(spec.buffer, st);
      const C = spec.kind === 'DataView' ? DataView : globalThis[spec.kind];
      if (typeof C !== 'function') throw new CaseError('no view ' + spec.kind);
      const args = [buffer];
      if (spec.offset !== undefined) args.push(spec.offset);
      if (spec.length !== undefined) args.push(spec.length);
      const v = new C(...args);
      if (spec.id !== undefined) name(st, spec.id, v);
      return v;
    }
  }
  throw new CaseError('unknown spec ' + JSON.stringify(spec));
}

// host is a Proxy that logs every `in` check (["has", id, key]), every own-property check (["own", id, key]) and every
// read of a string key (["get", id, key]), and has the properties it is given and no others: the k-th read of a
// property gives its k-th value, and its last one after them. A hostx also logs the listing of its keys (["keys", id])
// and each assignment (["set", id, key, value]) and deletion (["delete", id, key]).
function host(spec, st, extended) {
  const values = new Map();
  const keys = [];
  for (const [k, ...specs] of spec.props) {
    values.set(k, specs.map(s => build(s, st)));
    keys.push(k);
  }
  const reads = new Map();
  const handler = {
    has(_, key) {
      if (typeof key !== 'string') return false;
      st.log.push(['has', spec.id, key]);
      return values.has(key);
    },
    getOwnPropertyDescriptor(_, key) {
      if (typeof key !== 'string') return undefined;
      st.log.push(['own', spec.id, key]);
      if (!values.has(key)) return undefined;
      return { value: undefined, writable: true, enumerable: true, configurable: true };
    },
    get(_, key) {
      if (typeof key !== 'string') return undefined;
      st.log.push(['get', spec.id, key]);
      const list = values.get(key);
      if (!list) return undefined;
      const n = reads.get(key) || 0;
      reads.set(key, n + 1);
      return list[Math.min(n, list.length - 1)];
    },
  };
  if (extended) {
    handler.ownKeys = () => {
      st.log.push(['keys', spec.id]);
      return keys.slice();
    };
    handler.set = (_, key, value) => {
      if (typeof key !== 'string') throw new CaseError('a symbol key assigned to a host');
      st.log.push(['set', spec.id, key, describe(value, st)]);
      if (!values.has(key)) keys.push(key);
      values.set(key, [value]);
      reads.set(key, 0);
      return true;
    };
    handler.deleteProperty = (_, key) => {
      if (typeof key !== 'string') throw new CaseError('a symbol key deleted from a host');
      st.log.push(['delete', spec.id, key]);
      if (values.has(key)) keys.splice(keys.indexOf(key), 1);
      values.delete(key);
      return true;
    };
  }
  const p = new Proxy(Object.create(null), handler);
  st.hosts.set(p, spec.id);
  name(st, spec.id, p);
  return p;
}

function describeNumber(v) {
  if (Number.isNaN(v)) return { $: 'num', v: 'NaN' };
  if (v === Infinity) return { $: 'num', v: 'Infinity' };
  if (v === -Infinity) return { $: 'num', v: '-Infinity' };
  if (Object.is(v, -0)) return { $: 'num', v: '-0' };
  return v;
}

const TYPED = ['Int8Array', 'Uint8ClampedArray', 'Int16Array', 'Uint16Array', 'Int32Array', 'Uint32Array', 'Float32Array',
  'Float64Array', 'BigInt64Array', 'BigUint64Array'];

// describe writes a value as a spec is written: a named object, array or function by reference unless it is the top
// value of an "after" record, a host by its id, a constructor of CTORS by name, an unnamed object or array inside
// itself as {"$": "cycle"}. An object whose prototype is not Object.prototype has "cls": its constructor's name, or null
// for no prototype.
function describe(v, st, top = false, inside = new Set()) {
  if (v === undefined) return { $: 'undef' };
  if (v === null) return null;
  switch (typeof v) {
    case 'boolean':
    case 'string':
      return v;
    case 'number':
      return describeNumber(v);
    case 'bigint':
      return { $: 'big', v: String(v) };
    case 'symbol':
      return { $: 'sym', d: v.description === undefined ? null : v.description };
  }
  if (st.hosts.has(v)) return { $: 'host', id: st.hosts.get(v) };
  if (v === globalThis) return { $: 'global' };
  if (!top && st.ids.has(v)) return { $: 'ref', id: st.ids.get(v) };
  for (const [n, C] of Object.entries(CTORS)) if (v === C) return { $: 'ctor', name: n };
  if (typeof v === 'function') {
    const keys = Object.keys(v);
    const out = { $: 'fn' };
    if (v.name !== '' && st.fnNames) out.name = v.name;
    if (keys.length === 0) return out;
    if (inside.has(v)) return { $: 'cycle' };
    inside.add(v);
    out.props = keys.map(k => [k, describe(v[k], st, false, inside)]);
    inside.delete(v);
    return out;
  }
  if (v instanceof Promise) return { $: 'promise' };
  if (v instanceof Uint8Array && v.constructor === Uint8Array) {
    if (v.byteOffset === 0 && v.byteLength === v.buffer.byteLength) return { $: 'u8', items: Array.from(v) };
    return { $: 'view', kind: 'Uint8Array', offset: v.byteOffset, items: Array.from(v), buffer: v.buffer.byteLength };
  }
  for (const k of TYPED) {
    if (v instanceof globalThis[k]) return { $: 'view', kind: k, offset: v.byteOffset, items: Array.from(v, describeNumberOrBig), buffer: v.buffer.byteLength };
  }
  if (v instanceof DataView) return { $: 'view', kind: 'DataView', offset: v.byteOffset, length: v.byteLength, buffer: v.buffer.byteLength };
  if (v instanceof ArrayBuffer) return { $: 'ab', items: Array.from(new Uint8Array(v)) };
  if (v instanceof RegExp) return { $: 're', source: v.source, flags: v.flags };
  if (v instanceof Map) return { $: 'map', entries: [...v].map(([k, w]) => [describe(k, st, false, inside), describe(w, st, false, inside)]) };
  if (v instanceof Set) return { $: 'set', items: [...v].map(w => describe(w, st, false, inside)) };
  if (v instanceof Date) return { $: 'date', t: describeNumber(v.getTime()) };
  if (v instanceof Error) return v.name === 'Error' ? { $: 'err', m: v.message } : { $: 'err', n: v.name, m: v.message };
  if (inside.has(v)) return { $: 'cycle' };
  inside.add(v);
  let out;
  if (Array.isArray(v)) {
    out = { $: 'arr', items: Array.from(v, x => describe(x, st, false, inside)) };
    const extra = Object.keys(v).filter(k => String(k >>> 0) !== k);
    if (extra.length) out.props = extra.map(k => [k, describe(v[k], st, false, inside)]);
  } else {
    out = { $: 'obj', props: Object.keys(v).map(k => [k, describe(v[k], st, false, inside)]) };
    const proto = Object.getPrototypeOf(v);
    if (proto === null) out.cls = null;
    else if (proto !== Object.prototype) out.cls = proto.constructor.name;
    const syms = Object.getOwnPropertySymbols(v).filter(s => Object.prototype.propertyIsEnumerable.call(v, s));
    if (syms.length) out.syms = syms.map(s => [describe(s, st, false, inside), describe(v[s], st, false, inside)]);
  }
  inside.delete(v);
  return out;
}

function describeNumberOrBig(x) {
  return typeof x === 'bigint' ? { $: 'big', v: String(x) } : describeNumber(x);
}

function after(st) {
  const out = [];
  for (const id of st.order) {
    const v = st.named.get(id);
    if (st.hosts.has(v)) continue;
    out.push([id, describe(v, st, true)]);
  }
  return out;
}

// runCall runs one call case: {"ret" | "throw", "log", "after"}, or {"throw"} for an overflow case.
function runCall(c, fn) {
  const st = newState();
  const out = {};
  try {
    for (const v of c.vals || []) build(v, st);
    const args = c.args.map(a => build(a, st));
    out.ret = describe(fn(...args), st);
  } catch (e) {
    if (e instanceof CaseError) throw e;
    out.throw = errorOf(e);
  }
  if (c.overflow) {
    delete out.ret;
    return out;
  }
  out.log = st.log;
  out.after = after(st);
  return out;
}

// runProgram runs a program's ops: {"ops": [{"ret"} | {"throw"}...], "log", "after"}. The op ["drain"] lets every
// microtask run (and the rejections nothing handles be logged: ["unhandled", reason]).
async function runProgram(p, module) {
  const st = newState();
  st.module = module;
  st.fnNames = p.fnNames;
  for (const v of p.vals || []) build(v, st);
  const ops = [];
  const unhandled = reason => st.log.push(['unhandled', describe(reason, st)]);
  process.on('unhandledRejection', unhandled);
  try {
    for (const op of p.ops) {
      if (op[0] === 'drain') {
        await new Promise(resolve => setImmediate(resolve));
        ops.push({ ret: { $: 'undef' } });
        continue;
      }
      ops.push(runOpSync(st, op, module));
    }
    await new Promise(resolve => setImmediate(resolve));
  } finally {
    process.off('unhandledRejection', unhandled);
  }
  return { ops, log: st.log, after: after(st) };
}

// runOpSync runs one op of a program: {"ret"} or {"throw"}.
function runOpSync(st, op, module) {
  const args = i => op[i].map(a => build(a, st));
  if (['apply', 'method', 'get', 'set', 'keys', 'iter', 'json', 'settle', 'describe'].includes(op[0]) && !st.named.has(op[1])) {
    throw new CaseError('no value named ' + op[1]);
  }
  try {
    switch (op[0]) {
      case 'call': {
        const fn = module[op[1]];
        if (typeof fn !== 'function') throw new CaseError('no function ' + op[1]);
        const r = fn(...args(2));
        if (op[3] !== undefined) name(st, op[3], r);
        return { ret: describe(r, st) };
      }
      case 'new': {
        const C = module[op[1]];
        if (typeof C !== 'function') throw new CaseError('no constructor ' + op[1]);
        const r = new C(...args(2));
        if (op[3] !== undefined) name(st, op[3], r);
        return { ret: describe(r, st) };
      }
      case 'apply': {
        const f = st.named.get(op[1]);
        const r = Reflect.apply(f, build(op[2], st), args(3));
        if (op[4] !== undefined) name(st, op[4], r);
        return { ret: describe(r, st) };
      }
      case 'method': {
        const v = st.named.get(op[1]);
        const r = v[op[2]](...args(3));
        if (op[4] !== undefined) name(st, op[4], r);
        return { ret: describe(r, st) };
      }
      case 'get': {
        const r = st.named.get(op[1])[op[2]];
        if (op[3] !== undefined) name(st, op[3], r);
        return { ret: describe(r, st) };
      }
      case 'set':
        st.named.get(op[1])[op[2]] = build(op[3], st);
        return { ret: { $: 'undef' } };
      case 'keys':
        return { ret: Object.keys(st.named.get(op[1])) };
      case 'iter':
        return { ret: describe([...st.named.get(op[1])], st) };
      case 'json':
        return { ret: describe(JSON.stringify(st.named.get(op[1])), st) };
      case 'settle': {
        const id = op[1];
        st.named.get(id).then(v => st.log.push(['fulfilled', id, describe(v, st)]), e => st.log.push(['rejected', id, describe(e, st)]));
        return { ret: { $: 'undef' } };
      }
      case 'describe':
        return { ret: describe(st.named.get(op[1]), st, true) };
    }
    throw new CaseError('unknown op ' + op[0]);
  } catch (e) {
    if (e instanceof CaseError) throw e;
    return { throw: errorOf(e) };
  }
}

// exportsOf lists a module's own enumerable keys with their typeof (and length and name for a function), after the
// module itself, and __esModule where it has one.
function exportsOf(m) {
  const one = v => (typeof v === 'function' ? [typeof v, v.length, v.name] : [typeof v]);
  const out = [['(module)', ...one(m)]];
  for (const k of Object.keys(m)) out.push([k, ...one(m[k])]);
  if (Object.prototype.hasOwnProperty.call(m, '__esModule')) out.push(['__esModule', m.__esModule]);
  return out;
}

function checkPackages() {
  for (const [pkg, [version, file]] of Object.entries(PACKAGES)) {
    const dir = nm(...pkg.split('/'));
    const pj = JSON.parse(fs.readFileSync(path.join(dir, 'package.json'), 'utf8'));
    if (pj.version !== version) throw new Error(pkg + ' is ' + pj.version + ', want ' + version);
    if (file === null) continue;
    const resolved = rootRequire.resolve(pkg);
    if (path.relative(dir, resolved).split(path.sep).join('/') !== file) throw new Error(pkg + ' resolves to ' + resolved);
  }
  for (const [spec, [file]] of Object.entries(ENTRIES)) {
    if (rootRequire.resolve(spec) !== nm(...file.split('/'))) throw new Error(spec + ' resolves to ' + rootRequire.resolve(spec));
  }
  const fromBs58 = createRequire(rootRequire.resolve('bs58')).resolve('base-x');
  if (fromBs58 !== rootRequire.resolve('base-x')) throw new Error('bs58 loads base-x from ' + fromBs58);
  const fromDomhandler = createRequire(rootRequire.resolve('domhandler')).resolve('domelementtype');
  if (fromDomhandler !== rootRequire.resolve('domelementtype')) throw new Error('domhandler loads domelementtype from ' + fromDomhandler);
}

const importFile = (...p) => import(pathToFileURL(nm(...p)).href);
const importOf = async pkg => {
  const file = PACKAGES[pkg][2];
  return importFile(...pkg.split('/'), ...file.split('/'));
};

// BOTH marks a function of FNS that has two builds, [require, import]: the case runs through each (its values built
// anew for each), and the recording fails unless the two records agree.
const BOTH = Symbol('both');
const both = (a, b) => ({ [BOTH]: [a, b] });

function runCallBuilds(c, fn) {
  if (TRACE) fs.writeSync(2, c.name + String.fromCharCode(10));
  if (fn && fn[BOTH]) {
    const [a, b] = fn[BOTH].map(f => JSON.stringify(runCall(c, f)));
    if (a !== b) throw new Error(c.name + ': the require and import builds differ:\n' + a + '\n' + b);
    return a;
  }
  return JSON.stringify(runCall(c, fn));
}

// runProgramBuilds runs a program through its module, or through each build of a module that has two (both(a, b)),
// failing unless their records agree.
async function runProgramBuilds(p, module) {
  if (module[BOTH]) {
    const [a, b] = [JSON.stringify(await runProgram(p, module[BOTH][0])), JSON.stringify(await runProgram(p, module[BOTH][1]))];
    if (a !== b) throw new Error(p.name + ': the require and import builds differ: ' + a + ' / ' + b);
    return a;
  }
  return JSON.stringify(await runProgram(p, module));
}

// ---- the child of the cases ---------------------------------------------------------------------------------------

async function loadAll() {
  const lib = {};
  for (const pkg of Object.keys(PACKAGES)) {
    if (PACKAGES[pkg][1] === null) continue;
    lib[pkg] = rootRequire(pkg);
  }
  for (const spec of Object.keys(ENTRIES)) lib[spec] = rootRequire(spec);
  for (const [spec, file] of Object.entries(FILES)) lib[spec] = rootRequire(nm(...file.split('/')));
  const esm = {};
  for (const pkg of Object.keys(PACKAGES)) if (PACKAGES[pkg][2] !== null) esm[pkg] = await importOf(pkg);
  for (const [spec, [, file]] of Object.entries(ENTRIES)) esm[spec] = await importFile(...file.split('/'));
  return { lib, esm };
}

async function runCases(hang) {
  pin({});
  const { lib, esm } = await loadAll();
  let tokenizer;
  try {
    rootRequire('@tokenizer/token');
    tokenizer = 'loads';
  } catch (e) {
    tokenizer = e.code;
  }

  const exportsRec = {};
  for (const pkg of Object.keys(lib)) exportsRec[pkg] = exportsOf(lib[pkg]);
  for (const pkg of Object.keys(esm)) exportsRec[pkg + ' (import)'] = exportsOf(esm[pkg]);

  const streams = {};
  for (const kind of Object.keys(STREAMS)) {
    const s = STREAMS[kind]();
    streams[kind] = STREAM_PROPS.map(k => [k, typeof s[k], typeof s[k] === 'boolean' ? s[k] : null]);
  }

  const identities = {
    '@tokenizer/token by require': tokenizer,
    '@standard-schema/spec has no exports but __esModule': Object.keys(lib['@standard-schema/spec']).length === 0 && lib['@standard-schema/spec'].__esModule === true,
    '@standard-schema/spec import has no exports': Object.keys(esm['@standard-schema/spec']).length === 0,
    'web-namespaces import is its require': esm['web-namespaces'] === lib['web-namespaces'] || esm['web-namespaces'].webNamespaces === lib['web-namespaces'].webNamespaces,
    'is-stream streams': streams,
  };

  const sa = lib.sisteransi;
  const FNS = {
    // is-stream
    isStream: lib['is-stream'],
    'isStream.writable': lib['is-stream'].writable,
    'isStream.readable': lib['is-stream'].readable,
    'isStream.duplex': lib['is-stream'].duplex,
    'isStream.transform': lib['is-stream'].transform,
    // sisteransi
    'cursor.to': sa.cursor.to,
    'cursor.move': sa.cursor.move,
    'cursor.up': sa.cursor.up,
    'cursor.down': sa.cursor.down,
    'cursor.forward': sa.cursor.forward,
    'cursor.backward': sa.cursor.backward,
    'cursor.nextLine': sa.cursor.nextLine,
    'cursor.prevLine': sa.cursor.prevLine,
    'scroll.up': sa.scroll.up,
    'scroll.down': sa.scroll.down,
    'erase.up': sa.erase.up,
    'erase.down': sa.erase.down,
    'erase.lines': count => sa.erase.lines(count),
    'erase.lines detached': count => { const f = sa.erase.lines; return f(count); },
    // natural-compare, with String.alphabet set for the call
    naturalCompare: lib['natural-compare'],
    'naturalCompare.alphabet': (alphabet, a, b) => {
      String.alphabet = alphabet;
      try {
        return lib['natural-compare'](a, b);
      } finally {
        delete String.alphabet;
      }
    },
    stripJsonComments: lib['strip-json-comments'],
    'domelementtype.isTag': both(lib.domelementtype.isTag, esm.domelementtype.isTag),
    // JSON.stringify itself (internal/jsjson), json-stringify-safe, fast-safe-stringify
    'JSON.stringify': (value, replacer, space) => JSON.stringify(value, replacer, space),
    jsonStringifySafe: lib['json-stringify-safe'],
    fastSafeStringify: lib['fast-safe-stringify'],
    'fastSafeStringify.stable': lib['fast-safe-stringify'].stable,
    // fast-deep-equal's other builds
    'fde.es6': lib['fast-deep-equal/es6'],
    'fde.react': lib['fast-deep-equal/react'],
    'fde.es6react': lib['fast-deep-equal/es6/react'],
    'fde.main': lib['fast-deep-equal'],
    // domhandler's cloneNode of each build, which differ for an own __proto__ of attribs
    'domhandler.cloneNode': lib.domhandler.cloneNode,
    'domhandler.cloneNodeImport': esm.domhandler.cloneNode,
    // Object.prototype.toString, and a value's constructor by the name of the global it is (internal/jsglobal)
    'jsglobal.tag': v => Object.prototype.toString.call(v),
    'jsglobal.constructor': v => {
      const c = v.constructor;
      for (const n of GLOBAL_NAMES) if (globalThis[n] === c) return n;
      return c;
    },
    // the RegExp constructor and test from lastIndex 0 of each string of a list (internal/jsre)
    'jsre.test': (source, flags, list) => {
      const re = new RegExp(source, flags);
      return list.map(x => {
        re.lastIndex = 0;
        return re.test(x);
      });
    },
    jsonSchema: lib['json-schema'],
    'jsonSchema.checkPropertyChange': lib['json-schema'].checkPropertyChange,
    'jsonSchema._validate': lib['json-schema']._validate,
    'jsonSchema.mustBeValid': lib['json-schema'].mustBeValid,
    'jsonSchema.mustBeValidOf': (instance, schema) => lib['json-schema'].mustBeValid(lib['json-schema'](instance, schema)),
    'links.getLink': lib['json-schema/lib/links'].getLink,
    'links.substitute': lib['json-schema/lib/links'].substitute,
  };
  // @floating-ui/utils and its ./dom, through both builds
  for (const k of Object.keys(lib['@floating-ui/utils'])) {
    if (typeof lib['@floating-ui/utils'][k] === 'function') FNS['fui.' + k] = both(lib['@floating-ui/utils'][k], esm['@floating-ui/utils'][k]);
  }
  for (const k of Object.keys(lib['@floating-ui/utils/dom'])) {
    FNS['fuidom.' + k] = both(lib['@floating-ui/utils/dom'][k], esm['@floating-ui/utils/dom'][k]);
  }
  identities['@floating-ui/utils constants'] = ['sides', 'alignments', 'placements'].map(k => [k, lib['@floating-ui/utils'][k], esm['@floating-ui/utils'][k]]);
  identities['@floating-ui/utils Math'] = ['min', 'max', 'round', 'floor'].map(k => [k, lib['@floating-ui/utils'][k] === Math[k], esm['@floating-ui/utils'][k] === Math[k]]);
  for (const k of Object.keys(esm['uint8array-extras'])) FNS['u8x.' + k] = esm['uint8array-extras'][k];
  // what Node's TextDecoder, which uint8array-extras decodes with, makes of a label (pkgs/uint8array-extras' table)
  FNS['TextDecoder.encoding'] = label => new TextDecoder(label).encoding;
  Object.assign(FNS, {
    // bs58, and base-x of an alphabet
    'bs58.encode': lib.bs58.encode,
    'bs58.decode': lib.bs58.decode,
    'bs58.decodeUnsafe': lib.bs58.decodeUnsafe,
    'baseX.make': alphabet => (lib['base-x'](alphabet), 'made'),
    'baseX.encode': (alphabet, source) => lib['base-x'](alphabet).encode(source),
    'baseX.decode': (alphabet, string) => lib['base-x'](alphabet).decode(string),
    'baseX.decodeUnsafe': (alphabet, string) => lib['base-x'](alphabet).decodeUnsafe(string),
  });
  // Math.log(b) / Math.log(256) and its inverse for every base b of base-x (FACTOR and iFACTOR)
  identities['Math.log ratios'] = Array.from({ length: 256 }, (_, b) => [describeNumber(Math.log(b) / Math.log(256)), describeNumber(Math.log(256) / Math.log(b))]);
  // Math.log of numbers of every range: subnormals, near 1, powers of 2, large, special
  {
    const xs = [0, -0, -1, NaN, Infinity, -Infinity, 5e-324, 2.2250738585072014e-308, 1e-310, 1, 1 + 2 ** -30, 1 - 2 ** -30,
      1 + 2 ** -21, 1 - 2 ** -21, 1 + 2 ** -52, 1 - 2 ** -53, 0.5, 2, 1024, 2 ** -1030, 1e300, 1.7976931348623157e308, 3, 10,
      0.1, 0.7, 1.4, 1.41421356, 0.70710678, 123456.789, 2 ** 52 + 1];
    let a = 42;
    for (let k = 0; k < 300; k++) {
      a = (a * 1103515245 + 12345) % 2147483648;
      xs.push(a / 1000, 1 + a / 2 ** 52, 2 ** ((a % 2000) - 1000) * (1 + (a % 1000) / 1000));
    }
    identities['Math.log values'] = xs.map(x => [describeNumber(x), describeNumber(Math.log(x))]);
  }
  // Math.log on 20,000 bit patterns around fdlibm's branches (pkgs/base-x's log.go generates the same ones): the
  // exponent near 1 or anywhere, the high 20 bits of the mantissa small, near 0xfffff, near sqrt(2)'s 0x6a09e or
  // random, the low 32 bits random; and subnormals. xorshift32 from the seed 2463534242. Each result as 16 hex digits.
  {
    let r = 2463534242;
    const next = () => { r ^= r << 13; r >>>= 0; r ^= r >>> 17; r ^= r << 5; r >>>= 0; return r; };
    const dv = new DataView(new ArrayBuffer(8));
    const hex = [];
    for (let k = 0; k < 20000; k++) {
      const e = [1022, 1023, 1022, 1023, next() % 2046 + 1, 0][k % 6];
      const m = [next() & 7, 0xfffff - (next() & 7), 0x6a09e + (next() & 15) - 8, next() & 0xfffff][(k >>> 3) % 4];
      dv.setUint32(0, (e << 20 | m) >>> 0);
      dv.setUint32(4, next());
      dv.setFloat64(0, Math.log(dv.getFloat64(0)));
      hex.push(dv.getUint32(0).toString(16).padStart(8, '0') + dv.getUint32(4).toString(16).padStart(8, '0'));
    }
    identities['Math.log bits'] = hex;
  }
  identities['sisteransi strings'] = {
    beep: sa.beep,
    cursor: ['left', 'hide', 'show', 'save', 'restore'].map(k => [k, sa.cursor[k]]),
    erase: ['screen', 'line', 'lineEnd', 'lineStart'].map(k => [k, sa.erase[k]]),
    keys: [Object.keys(sa.cursor), Object.keys(sa.scroll), Object.keys(sa.erase)],
  };
  identities['web-namespaces'] = Object.entries(lib['web-namespaces'].webNamespaces);

  if (hang) {
    // the child of one case that may never return: it says it is about to call, then calls
    if (!FNS[hang.fn]) throw new CaseError('no function ' + hang.fn);
    fs.writeSync(2, 'calling');
    return { record: runCallBuilds(hang, FNS[hang.fn]) };
  }

  const calls = cases.calls.map(c => {
    if (ROW_FNS.some(p => c.fn.startsWith(p))) return null;
    const fn = FNS[c.fn];
    if (!fn) throw new CaseError('no function ' + c.fn);
    return runCallBuilds(c, fn);
  });

  identities['@emotion/memoize import default is require default'] = esm['@emotion/memoize'].default === lib['@emotion/memoize'].default;
  identities['@emotion/utils import is require'] = ['getRegisteredStyles', 'registerStyles', 'insertStyles']
    .every(k => esm['@emotion/utils'][k] === lib['@emotion/utils'][k]);

  const det = m => ({ isTag: m.isTag, enum: () => m.ElementType });
  const MODULES = {
    emotionMemoize: { memoize: lib['@emotion/memoize'].default },
    domelementtype: both(det(lib.domelementtype), det(esm.domelementtype)),
    jsonStringifySafe: { getSerialize: lib['json-stringify-safe'].getSerialize },
    universalify: { fromCallback: lib.universalify.fromCallback, fromPromise: lib.universalify.fromPromise },
    floatingUi: both(...[lib['@floating-ui/utils'], esm['@floating-ui/utils']].map(m => ({ getOppositeAxisPlacements: m.getOppositeAxisPlacements,
      sides: () => m.sides, placements: () => m.placements, alignments: () => m.alignments }))),
    domhandler: both(...[lib.domhandler, esm.domhandler].map(m => {
      const out = {};
      for (const k of ['DomHandler', 'Node', 'DataNode', 'Text', 'Comment', 'ProcessingInstruction', 'NodeWithChildren', 'CDATA',
        'Document', 'Element', 'isTag', 'isCDATA', 'isText', 'isComment', 'isDirective', 'isDocument', 'hasChildren', 'cloneNode']) {
        out[k] = m[k];
      }
      return out;
    })),
    jsonSchema: { Integer: () => lib['json-schema'].Integer, validate: lib['json-schema'].validate },
    links: { getLink: lib['json-schema/lib/links'].getLink, setCacheLinks: v => { lib['json-schema/lib/links'].cacheLinks = v; } },
    istanbul: (() => {
      const ilc = lib['istanbul-lib-coverage'];
      const fcLib = rootRequire('istanbul-lib-coverage/lib/file-coverage');
      return { createFileCoverage: ilc.createFileCoverage, createCoverageMap: ilc.createCoverageMap,
        createCoverageSummary: ilc.createCoverageSummary, FileCoverage: ilc.classes.FileCoverage,
        CoverageMap: rootRequire('istanbul-lib-coverage/lib/coverage-map').CoverageMap,
        CoverageSummary: rootRequire('istanbul-lib-coverage/lib/coverage-summary').CoverageSummary,
        findNearestContainer: fcLib.findNearestContainer, addHits: fcLib.addHits, addNearestContainerHits: fcLib.addNearestContainerHits };
    })(),
    yallist: { Yallist: lib.yallist, Node: lib.yallist.Node, create: lib.yallist.create, call: (...a) => lib.yallist(...a),
      node: (...a) => lib.yallist.Node(...a) },
  };
  const programs = [];
  for (const p of cases.programs) {
    if (ROW_PKGS.includes(p.pkg)) {
      programs.push(null);
      continue;
    }
    if (!MODULES[p.pkg]) throw new CaseError('no module ' + p.pkg);
    programs.push(await runProgramBuilds(p, MODULES[p.pkg]));
  }

  return { exports: exportsRec, identities, calls, programs };
}

// The calls and programs that rows run (not the child of the cases).
const ROW_FNS = ['jestRegexUtil.', 'moduleDetails', 'emotion.'];
const ROW_PKGS = ['floatingDom'];

// ---- the child of a row -------------------------------------------------------------------------------------------

async function runRow(row) {
  pin(row);
  const out = {};
  const runCalls = fns => cases.calls.map(c => {
    if (!row.fns.some(p => c.fn.startsWith(p))) return null;
    const fn = fns[c.fn];
    if (!fn) throw new CaseError('no function ' + c.fn + ' in row ' + row.name);
    return runCallBuilds(c, fn);
  });
  switch (row.kind) {
    case 'path': {
      require('path').sep = row.sep;
      const jru = rootRequire('jest-regex-util');
      const md = rootRequire('module-details-from-path');
      out.exports = { 'jest-regex-util': exportsOf(jru), 'module-details-from-path': exportsOf(md) };
      out.calls = runCalls({
        moduleDetails: md,
        'jestRegexUtil.escapePathForRegex': jru.escapePathForRegex,
        'jestRegexUtil.escapeStrForRegex': jru.escapeStrForRegex,
        'jestRegexUtil.replacePathSepForRegex': jru.replacePathSepForRegex,
        // each string of a list
        'jestRegexUtil.replacePathSepForRegexEach': list => list.map(x => jru.replacePathSepForRegex(x)),
        'jestRegexUtil.escapePathForRegexEach': list => list.map(x => jru.escapePathForRegex(x)),
      });
      break;
    }
    case 'emotion': {
      if (row.document) globalThis.document = {};
      const utils = rootRequire('@emotion/utils');
      const memoize = rootRequire('@emotion/memoize');
      const rel = (pkg, file) => path.relative(nm(...pkg.split('/')), file).split(path.sep).join('/');
      const utilsImport = await importFile('@emotion/utils', ...importTarget('@emotion/utils', row.conditions || []).split('/'));
      const memoizeImport = await importFile('@emotion/memoize', ...importTarget('@emotion/memoize', row.conditions || []).split('/'));
      const loaded = Object.keys(require.cache).filter(f => f.startsWith(nm('@emotion'))).map(f => rel('@emotion', f)).sort();
      out.exports = { '@emotion/utils': exportsOf(utils), '@emotion/memoize': exportsOf(memoize) };
      out.facts = {
        'utils require file': rel('@emotion/utils', rootRequire.resolve('@emotion/utils')),
        'utils import file': importTarget('@emotion/utils', row.conditions || []),
        'utils import is require': ['getRegisteredStyles', 'registerStyles', 'insertStyles'].every(k => utilsImport[k] === utils[k]),
        'memoize require file': rel('@emotion/memoize', rootRequire.resolve('@emotion/memoize')),
        'memoize import file': importTarget('@emotion/memoize', row.conditions || []),
        'memoize import default is require default': memoizeImport.default === memoize.default,
        'files loaded': loaded,
      };
      out.calls = runCalls({
        'emotion.getRegisteredStyles': utils.getRegisteredStyles,
        'emotion.registerStyles': utils.registerStyles,
        'emotion.insertStyles': utils.insertStyles,
      });
      out.programs = await runPrograms({ emotionMemoize: { memoize: memoize.default } }, row.pkgs || []);
      break;
    }
    default:
      throw new CaseError('unknown row ' + row.kind);
  }
  return out;
}

// importTarget is the file that the "import" condition of a package's "." export gives under conditions (the
// package's exports object read in order, as Node reads it, with "node", "import" and "default" and the conditions).
function importTarget(pkg, conditions) {
  const pj = JSON.parse(fs.readFileSync(nm(...pkg.split('/'), 'package.json'), 'utf8'));
  const active = new Set(['node', 'import', 'default', ...conditions]);
  let target = pj.exports['.'];
  while (typeof target === 'object') {
    const key = Object.keys(target).find(k => active.has(k));
    if (key === undefined) throw new Error('no export of ' + pkg + ' for ' + conditions);
    target = target[key];
  }
  return target.replace(/^\.\//, '');
}

// runPrograms runs the programs of the packages pkgs through their modules (null for the others).
async function runPrograms(modules, pkgs) {
  const out = [];
  for (const p of cases.programs) {
    if (!pkgs.includes(p.pkg)) {
      out.push(null);
      continue;
    }
    if (!modules[p.pkg]) throw new CaseError('no module ' + p.pkg);
    out.push(JSON.stringify(await runProgram(p, modules[p.pkg])));
  }
  return out;
}

// emit prints the recording with one entry per line for the long lists.
function emit(o) {
  const lines = ['{'];
  const keys = Object.keys(o);
  keys.forEach((k, i) => {
    const comma = i < keys.length - 1 ? ',' : '';
    const v = o[k];
    if (Array.isArray(v) && v.length > 0) {
      lines.push(' ' + JSON.stringify(k) + ': [');
      v.forEach((w, j) => lines.push('  ' + JSON.stringify(w) + (j < v.length - 1 ? ',' : '')));
      lines.push(' ]' + comma);
    } else {
      lines.push(' ' + JSON.stringify(k) + ': ' + JSON.stringify(v) + comma);
    }
  });
  lines.push('}');
  return lines.join('\n') + '\n';
}

function child(args, input, nodeArgs = []) {
  const base = Object.assign({}, process.env);
  for (const key of Object.keys(base)) if (key.toUpperCase() === 'NODE_OPTIONS') delete base[key];
  const r = spawnSync(process.execPath, [...nodeArgs, __filename, root, path.resolve(casesPath), ...args],
    { encoding: 'utf8', maxBuffer: 1 << 30, env: base, timeout: 600000, input });
  if (r.status !== 0) throw new Error(args.join(' ') + ' failed (' + (r.signal || r.status) + '): ' + r.stderr);
  return JSON.parse(r.stdout);
}

const fail = e => {
  process.stderr.write(String(e && e.stack));
  process.exitCode = 1;
};

// neverReturns runs a case that may never return in a child of its own, which is stopped after HANG_MS: its record, or
// "never returned".
const HANG_MS = 5000;
function neverReturns(c) {
  const base = Object.assign({}, process.env);
  for (const key of Object.keys(base)) if (key.toUpperCase() === 'NODE_OPTIONS') delete base[key];
  const r = spawnSync(process.execPath, [__filename, root, path.resolve(casesPath), '--hang'],
    { encoding: 'utf8', env: base, timeout: HANG_MS, input: JSON.stringify(c) });
  if (r.error && r.error.code === 'ETIMEDOUT') {
    if (r.stderr !== 'calling') throw new Error(c.name + ': the child was stopped before its call: ' + r.stderr);
    return 'never returned';
  }
  if (r.status !== 0) throw new Error(c.name + ' failed (' + (r.signal || r.status) + '): ' + r.stderr);
  return JSON.parse(r.stdout).record;
}

if (mode === '--cases') {
  runCases().then(r => write(JSON.stringify(r)), fail);
} else if (mode === '--hang') {
  runCases(JSON.parse(fs.readFileSync(0, 'utf8'))).then(r => write(JSON.stringify(r)), fail);
} else if (mode === '--row') {
  runRow(JSON.parse(fs.readFileSync(0, 'utf8'))).then(r => write(JSON.stringify(r)), fail);
} else {
  checkPackages();
  const r = child(['--cases']);
  const rows = cases.rows.map(row => [row.name, JSON.stringify(child(['--row'], JSON.stringify(row), (row.conditions || []).map(c => '--conditions=' + c)))]);
  const versions = {};
  for (const [pkg, [version]] of Object.entries(PACKAGES)) versions[pkg] = version;
  process.stdout.write(emit({
    packages: versions,
    recordedWith: { node: process.version },
    exports: r.exports,
    identities: r.identities,
    calls: cases.calls.map((c, i) => [c.name, r.calls[i]]),
    programs: cases.programs.map((p, i) => [p.name, r.programs[i]]),
    rows,
    hangs: cases.hangs.map(c => [c.name, neverReturns(c)]),
  }));
}
