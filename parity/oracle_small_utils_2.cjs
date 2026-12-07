// Runs the ORIGINAL packages of the small-utils-2 batch against parity/small-utils-2/cases.json and prints what they do,
// as JSON: fast-deep-equal 3.1.3, content-type 1.0.5, once 1.4.0 (with wrappy 1.0.2), encodeurl 2.0.0, classnames 2.5.1
// (with its bind and dedupe entry points), isarray 2.0.5, statuses 2.0.2, comma-separated-tokens 2.0.3,
// space-separated-tokens 2.0.2, punycode 2.3.1, deepmerge 4.3.1, normalize-path 3.0.0, ieee754 1.2.1,
// escape-string-regexp 4.0.0, object-assign 4.1.1, range-parser 1.2.1, fast-json-stable-stringify 2.1.0, camelcase
// 6.3.0, pathe 2.0.3 (with pathe/utils) and eventemitter3 5.0.4.
//
// Run: node parity/oracle_small_utils_2.cjs <root> parity/small-utils-2/cases.json > parity/small-utils-2/expected.json
//
// <root> holds a node_modules layout of the tarballs of PACKAGES below, each at its version. Treat the tarballs as
// untrusted data: extract each into its own new, empty directory and run nothing from them except through this
// oracle:
//   for p in <each name-version of PACKAGES>; do
//     mkdir -p <root>/node_modules/<name> && tar -xzf <name>-<version>.tgz --strip-components=1 -C <root>/node_modules/<name>
//   done
// (GNU tar on Windows needs --force-local for paths like C:/...). The packages are loaded by name from <root>, so their
// "main" and "exports" apply as they would in an application (punycode as 'punycode/': require('punycode') is Node's
// own built-in module); this script checks that each is at its version, that it resolves to the file it should, and
// that once loads wrappy from <root>. The ES modules (comma-separated-tokens, space-separated-tokens) are imported.
// Packages with an "import" condition (pathe, pathe/utils, eventemitter3) are imported too: eventemitter3's import
// build re-exports its require build, which the script checks; pathe's two builds are run on the same cases and both
// recorded (they differ in the TypeErrors whose text names a variable that the bundler renamed). object-assign is
// loaded a second time with Object.assign deleted, which makes its module the ponyfill, recorded as objectAssignPonyfill.
//
// This script runs its work in child processes started without NODE_OPTIONS, with process.argv, process.env and
// process.platform pinned before anything of the batch is loaded: one for the cases (a Linux process with no environment
// variables), and one for each pathe row of the cases, which also pins process.cwd() and loads pathe under that row.
// The default locale (which camelcase's toLocaleLowerCase and toLocaleUpperCase use when no locale is given) is the
// machine's: the script records it, and fails unless it is en-US.
//
// Recorded (the case language and the description of values are documented in internal/smallutils2spec/spec.go):
//   - exports: each module's export names, with their typeof, and the length and name of the functions;
//   - identities: whether isarray is Array.isArray, object-assign Object.assign, eventemitter3's import build its
//     require build, and the like;
//   - calls: for each call case, what the function returns or throws, the log of its host objects and scripted
//     functions, and its named values after the call; for an overflow case, only what it throws;
//   - programs: for each program, what each op gives, the log, and the named values after it;
//   - pathe: for each pathe row, its delimiter, the exports of both builds, and the records of the pathe calls in both
//     builds (pathe.matchesGlobEach is matchesGlob of each path of a list; regex.test, a call of the cases' child, is
//     new RegExp(source, "s").test of each string of a list, for the matcher of the port's matchesGlob).
// Each record of a case is written as its JSON (JSON.stringify).
//
// Recorded with Node v25.9.0 on win32-x64; nothing in the recording depends on the machine.
'use strict';
const fs = require('fs');
const path = require('path');
const { createRequire } = require('module');
const { spawnSync } = require('child_process');
const { pathToFileURL } = require('url');

// name: [version, the file "main" or "exports" resolves to (by require)]
const PACKAGES = {
  'fast-deep-equal': ['3.1.3', 'index.js'],
  'content-type': ['1.0.5', 'index.js'],
  once: ['1.4.0', 'once.js'],
  wrappy: ['1.0.2', 'wrappy.js'],
  encodeurl: ['2.0.0', 'index.js'],
  classnames: ['2.5.1', 'index.js'],
  isarray: ['2.0.5', 'index.js'],
  statuses: ['2.0.2', 'index.js'],
  'comma-separated-tokens': ['2.0.3', 'index.js'],
  'space-separated-tokens': ['2.0.2', 'index.js'],
  punycode: ['2.3.1', 'punycode.js'],
  deepmerge: ['4.3.1', 'dist/cjs.js'],
  'normalize-path': ['3.0.0', 'index.js'],
  ieee754: ['1.2.1', 'index.js'],
  'escape-string-regexp': ['4.0.0', 'index.js'],
  'object-assign': ['4.1.1', 'index.js'],
  'range-parser': ['1.2.1', 'index.js'],
  'fast-json-stable-stringify': ['2.1.0', 'index.js'],
  camelcase: ['6.3.0', 'index.js'],
  pathe: ['2.0.3', 'dist/index.cjs'],
  eventemitter3: ['5.0.4', 'index.js'],
};

// Other entry points: specifier -> file (by require).
const ENTRIES = {
  'classnames/bind': 'classnames/bind.js',
  'classnames/dedupe': 'classnames/dedupe.js',
  'pathe/utils': 'pathe/dist/utils.cjs',
};

const [rootArg, casesPath, mode] = process.argv.slice(2);
const root = path.resolve(rootArg);
const cases = JSON.parse(fs.readFileSync(path.resolve(casesPath), 'utf8'));
const rootRequire = createRequire(path.join(root, 'oracle.cjs'));
const nm = (...p) => path.join(root, 'node_modules', ...p);
const resolveName = pkg => rootRequire.resolve(pkg === 'punycode' ? 'punycode/' : pkg);

// errorOf is [name, message].
const errorOf = e => [e.name, String(e.message)];

// CaseError is a mistake in a case (not an outcome of the packages): it ends the recording.
class CaseError extends Error {}

const write = s => fs.writeSync(1, s);

// sha is the first 16 hex digits of the SHA-256 of s.
const sha = s => require('crypto').createHash('sha256').update(s).digest('hex').slice(0, 16);

// rng is a seeded generator of numbers in [0, 1) (mulberry32).
function rng(seed) {
  let a = seed >>> 0;
  return () => {
    a = (a + 0x6d2b79f5) >>> 0;
    let t = a;
    t = Math.imul(t ^ (t >>> 15), t | 1);
    t ^= t + Math.imul(t ^ (t >>> 7), t | 61);
    return ((t ^ (t >>> 14)) >>> 0) / 4294967296;
  };
}

function pin(row) {
  process.argv = ['node', '/app/index.js'];
  process.env = {};
  Object.defineProperty(process, 'platform', { value: row.platform });
  const cwd = row.cwd;
  process.cwd = () => cwd;
}

// ---- the value language (see internal/smallutils2spec/spec.go) -----------------------------------------------------

function newState() {
  return { named: new Map(), order: [], ids: new Map(), hosts: new Map(), log: [] };
}

function name(st, id, v) {
  if (st.named.has(id)) throw new CaseError(id + ' named twice');
  st.named.set(id, v);
  st.order.push(id);
  st.ids.set(v, id);
}

function compareUnits(a, b) {
  return a < b ? -1 : a > b ? 1 : 0;
}

const OPS = {
  cmpkey: (a, b) => compareUnits(a.key, b.key),
  cmpkeyrev: (a, b) => -compareUnits(a.key, b.key),
  sub: (a, b) => a - b,
  arg0: a => a,
};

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
          const out = runOp(st, op, st.module);
          if (out.throw) throw new CaseError('an op of a scripted function threw: ' + JSON.stringify(out));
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
      return f;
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
  }
  throw new CaseError('unknown spec ' + JSON.stringify(spec));
}

// host is a Proxy that logs every `in` check (["has", id, key]), every own-property check (["own", id, key]) and every
// read of a string key (["get", id, key]), and has the properties it is given and no others: the k-th read of a
// property gives its k-th value, and its last one after them. A hostx also logs the listing of its keys (["keys", id])
// and each assignment (["set", id, key, value]).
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

// describe writes a value as a spec is written: a named object, array or function by reference unless it is the top
// value of an "after" record, a host by its id, globalThis as {"$": "global"}, an unnamed object or array inside itself as {"$": "cycle"}.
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
  if (typeof v === 'function') {
    const keys = Object.keys(v);
    if (keys.length === 0) return { $: 'fn' };
    if (inside.has(v)) return { $: 'cycle' };
    inside.add(v);
    const out = { $: 'fn', props: keys.map(k => [k, describe(v[k], st, false, inside)]) };
    inside.delete(v);
    return out;
  }
  if (v instanceof Uint8Array) return { $: 'u8', items: Array.from(v) };
  if (v instanceof RegExp) return { $: 're', source: v.source, flags: v.flags };
  if (v instanceof Map) return { $: 'map', entries: [...v].map(([k, w]) => [describe(k, st, false, inside), describe(w, st, false, inside)]) };
  if (v instanceof Set) return { $: 'set', items: [...v].map(w => describe(w, st, false, inside)) };
  if (v instanceof Date) return { $: 'date', t: describeNumber(v.getTime()) };
  if (v instanceof Error) return { $: 'err', m: v.message };
  if (inside.has(v)) return { $: 'cycle' };
  inside.add(v);
  let out;
  if (Array.isArray(v)) {
    out = { $: 'arr', items: Array.from(v, x => describe(x, st, false, inside)) };
    const extra = Object.keys(v).filter(k => String(k >>> 0) !== k);
    if (extra.length) out.props = extra.map(k => [k, describe(v[k], st, false, inside)]);
  } else {
    out = { $: 'obj', props: Object.keys(v).map(k => [k, describe(v[k], st, false, inside)]) };
    const syms = Object.getOwnPropertySymbols(v).filter(s => Object.prototype.propertyIsEnumerable.call(v, s));
    if (syms.length) out.syms = syms.map(s => [describe(s, st, false, inside), describe(v[s], st, false, inside)]);
  }
  inside.delete(v);
  return out;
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

// runProgram runs a program's ops: {"ops": [{"ret"} | {"throw"}...], "log", "after"}.
function runProgram(p, module) {
  const st = newState();
  st.module = module;
  for (const v of p.vals || []) build(v, st);
  const ops = p.ops.map(op => runOp(st, op, module));
  return { ops, log: st.log, after: after(st) };
}

// runOp runs one op of a program: {"ret"} or {"throw"}.
function runOp(st, op, module) {
    try {
      switch (op[0]) {
        case 'call': {
          const fn = module[op[1]];
          if (typeof fn !== 'function') throw new CaseError('no function ' + op[1]);
          const r = fn(...op[2].map(a => build(a, st)));
          if (op[3] !== undefined) name(st, op[3], r);
          return { ret: describe(r, st) };
        }
        case 'new': {
          const C = module[op[1]];
          if (typeof C !== 'function') throw new CaseError('no constructor ' + op[1]);
          const r = new C(...op[2].map(a => build(a, st)));
          if (op[3] !== undefined) name(st, op[3], r);
          return { ret: describe(r, st) };
        }
        case 'apply': {
          const f = st.named.get(op[1]);
          return { ret: describe(Reflect.apply(f, build(op[2], st), op[3].map(a => build(a, st))), st) };
        }
        case 'method': {
          const v = st.named.get(op[1]);
          return { ret: describe(v[op[2]](...op[3].map(a => build(a, st))), st) };
        }
        case 'get':
          return { ret: describe(st.named.get(op[1])[op[2]], st) };
        case 'set':
          st.named.get(op[1])[op[2]] = build(op[3], st);
          return { ret: { $: 'undef' } };
        case 'keys':
          return { ret: Object.keys(st.named.get(op[1])) };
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
    const dir = nm(pkg);
    const pj = JSON.parse(fs.readFileSync(path.join(dir, 'package.json'), 'utf8'));
    if (pj.version !== version) throw new Error(pkg + ' is ' + pj.version + ', want ' + version);
    const resolved = resolveName(pkg);
    if (path.relative(dir, resolved).split(path.sep).join('/') !== file) throw new Error(pkg + ' resolves to ' + resolved);
  }
  for (const [spec, file] of Object.entries(ENTRIES)) {
    if (rootRequire.resolve(spec) !== nm(...file.split('/'))) throw new Error(spec + ' resolves to ' + rootRequire.resolve(spec));
  }
  const req = createRequire(rootRequire.resolve('once'));
  if (req.resolve('wrappy') !== rootRequire.resolve('wrappy')) throw new Error('once loads wrappy from ' + req.resolve('wrappy'));
  const ee = JSON.parse(fs.readFileSync(nm('eventemitter3', 'package.json'), 'utf8')).exports;
  if (ee['.'].import !== './index.mjs') throw new Error('eventemitter3\'s import condition is not index.mjs');
  const pe = JSON.parse(fs.readFileSync(nm('pathe', 'package.json'), 'utf8')).exports;
  if (pe['.'].import.default !== './dist/index.mjs' || pe['./utils'].import.default !== './dist/utils.mjs') {
    throw new Error('pathe\'s import condition is not dist/index.mjs and dist/utils.mjs');
  }
}

const importFile = (...p) => import(pathToFileURL(nm(...p)).href);

// ---- the child of the cases ---------------------------------------------------------------------------------------

async function runCases() {
  pin({ platform: 'linux', cwd: '/work/app' });
  const lib = {};
  for (const pkg of Object.keys(PACKAGES)) {
    if (pkg === 'comma-separated-tokens' || pkg === 'space-separated-tokens') lib[pkg] = await importFile(pkg, 'index.js');
    else lib[pkg] = rootRequire(pkg === 'punycode' ? 'punycode/' : pkg);
  }
  for (const spec of Object.keys(ENTRIES)) lib[spec] = rootRequire(spec);
  const eeImport = await importFile('eventemitter3', 'index.mjs');
  // object-assign where Object.assign is missing
  const assign = Object.assign;
  delete Object.assign;
  const oaFile = resolveName('object-assign');
  delete require.cache[oaFile];
  const ponyRequire = createRequire(oaFile);
  delete ponyRequire.cache[oaFile];
  const ponyfill = ponyRequire(oaFile);
  Object.assign = assign;
  if (ponyfill === Object.assign) throw new Error('object-assign\'s ponyfill is Object.assign');

  const locale = Intl.DateTimeFormat().resolvedOptions().locale;
  if (locale !== 'en-US') throw new Error('the default locale is ' + locale + ', not en-US');

  const exportsRec = {};
  for (const pkg of Object.keys(PACKAGES)) exportsRec[pkg] = exportsOf(lib[pkg]);
  for (const spec of Object.keys(ENTRIES)) exportsRec[spec] = exportsOf(lib[spec]);
  exportsRec['eventemitter3 (import)'] = exportsOf(eeImport);
  exportsRec['object-assign (ponyfill)'] = exportsOf(ponyfill);
  exportsRec['once.strict'] = exportsOf(lib.once.strict);
  exportsRec['punycode.ucs2'] = exportsOf(lib.punycode.ucs2);
  exportsRec['eventemitter3.prototype'] = Object.getOwnPropertyNames(lib.eventemitter3.prototype)
    .map(k => [k, typeof lib.eventemitter3.prototype[k], lib.eventemitter3.prototype[k].length, lib.eventemitter3.prototype[k].name]);
  const statuses = lib.statuses;
  exportsRec['statuses (tables)'] = [
    ['message', describe(statuses.message, newState())],
    ['code', describe(statuses.code, newState())],
    ['codes', describe(statuses.codes, newState())],
    ['redirect', describe(statuses.redirect, newState())],
    ['empty', describe(statuses.empty, newState())],
    ['retry', describe(statuses.retry, newState())],
  ];

  const identities = {
    'isarray is Array.isArray': lib.isarray === Array.isArray,
    'object-assign is Object.assign': lib['object-assign'] === Object.assign,
    'eventemitter3 import default is its require': eeImport.default === lib.eventemitter3,
    'eventemitter3 import EventEmitter is its require': eeImport.EventEmitter === lib.eventemitter3,
    'eventemitter3.EventEmitter is itself': lib.eventemitter3.EventEmitter === lib.eventemitter3,
    'eventemitter3.prototype.off is removeListener': lib.eventemitter3.prototype.off === lib.eventemitter3.prototype.removeListener,
    'eventemitter3.prototype.addListener is on': lib.eventemitter3.prototype.addListener === lib.eventemitter3.prototype.on,
    'classnames.default is itself': lib.classnames.default === lib.classnames,
    'classnames/bind default is itself': lib['classnames/bind'].default === lib['classnames/bind'],
    'classnames/dedupe default is itself': lib['classnames/dedupe'].default === lib['classnames/dedupe'],
    'camelcase.default is itself': lib.camelcase.default === lib.camelcase,
    'once has no proto': !('proto' in lib.once),
  };

  const cs = lib['comma-separated-tokens'];
  const ss = lib['space-separated-tokens'];
  const ct = lib['content-type'];
  const pc = lib.punycode;
  const ie = lib.ieee754;
  const dm = lib.deepmerge;
  const FNS = {
    equal: lib['fast-deep-equal'],
    'contentType.parse': ct.parse,
    'contentType.format': ct.format,
    once: lib.once,
    onceStrict: lib.once.strict,
    wrappy: lib.wrappy,
    encodeUrl: lib.encodeurl,
    classNames: lib.classnames,
    classNamesBind: (self, ...args) => lib['classnames/bind'].call(self, ...args),
    classNamesDedupe: lib['classnames/dedupe'],
    isArray: lib.isarray,
    status: lib.statuses,
    'commaTokens.parse': cs.parse,
    'commaTokens.stringify': cs.stringify,
    'spaceTokens.parse': ss.parse,
    'spaceTokens.stringify': ss.stringify,
    'punycode.decode': pc.decode,
    'punycode.encode': pc.encode,
    'punycode.toASCII': pc.toASCII,
    'punycode.toUnicode': pc.toUnicode,
    'punycode.ucs2.decode': pc.ucs2.decode,
    'punycode.ucs2.encode': pc.ucs2.encode,
    deepmerge: dm,
    'deepmerge.all': dm.all,
    normalizePath: lib['normalize-path'],
    'ieee754.read': ie.read,
    'ieee754.write': (buffer, ...rest) => (ie.write(buffer, ...rest), buffer),
    escapeStringRegexp: lib['escape-string-regexp'],
    objectAssign: lib['object-assign'],
    objectAssignPonyfill: ponyfill,
    rangeParser: lib['range-parser'],
    stableStringify: lib['fast-json-stable-stringify'],
    camelCase: lib.camelcase,
    // toLocaleUpperCase and toLocaleLowerCase of each string of a list (internal/jslocale)
    toLocaleUpperCase: (strings, locale) => strings.map(x => x.toLocaleUpperCase(locale)),
    toLocaleLowerCase: (strings, locale) => strings.map(x => x.toLocaleLowerCase(locale)),
    // Array.prototype.sort of a copy of items with a comparator of a kind (internal/jssort): [the sorted items, the
    // number of comparator calls, the hash of their arguments]; "random" answers -1, 0 or 1 by a seeded generator
    sort: (items, kind) => {
      const args = [];
      const next = rng(7);
      const cmps = {
        sub: (a, b) => (args.push(a, b), a - b),
        rev: (a, b) => (args.push(a, b), b - a),
        zero: (a, b) => (args.push(a, b), 0),
        random: (a, b) => (args.push(a, b), [-1, 0, 1][Math.floor(next() * 3)]),
        default: undefined,
      };
      const out = items.slice().sort(cmps[kind]);
      return [out, args.length / 2, sha(JSON.stringify(args))];
    },
    // the RegExp constructor with the s flag (zeptomatch's), and test of each string of a list
    'regex.test': (source, strings) => {
      const re = new RegExp(source, 's');
      return strings.map(x => re.test(x));
    },
  };
  const calls = cases.calls.map(c => {
    const fn = FNS[c.fn];
    if (c.fn.startsWith('pathe')) return null;
    if (!fn) throw new CaseError('no function ' + c.fn);
    return JSON.stringify(runCall(c, fn));
  });

  const MODULES = {
    once: { once: lib.once, strict: lib.once.strict },
    wrappy: { wrappy: lib.wrappy },
    eventemitter3: { EventEmitter: lib.eventemitter3 },
    statuses: { status: lib.statuses, table: k => statuses[k] },
  };
  const programs = cases.programs.map(p => {
    if (!MODULES[p.pkg]) throw new CaseError('no module ' + p.pkg);
    return JSON.stringify(runProgram(p, MODULES[p.pkg]));
  });

  return { exports: exportsRec, identities, calls, programs };
}

// ---- the child of a pathe row -------------------------------------------------------------------------------------

async function runPathe(row) {
  pin(row);
  const cjs = rootRequire('pathe');
  const cjsUtils = rootRequire('pathe/utils');
  const esm = await importFile('pathe', 'dist', 'index.mjs');
  const esmUtils = await importFile('pathe', 'dist', 'utils.mjs');
  const fnsOf = (m, u) => {
    const fns = {};
    for (const k of Object.keys(m)) if (typeof m[k] === 'function') fns['pathe.' + k] = m[k];
    for (const k of Object.keys(u)) fns['pathe.utils.' + k] = u[k];
    // matchesGlob of each path of a list, for one glob: each result, or what it throws
    fns['pathe.matchesGlobEach'] = (paths, glob) => paths.map(p => {
      try {
        return m.matchesGlob(p, glob);
      } catch (e) {
        return { throw: errorOf(e) };
      }
    });
    for (const v of ['posix', 'win32', 'default']) {
      fns['pathe.' + v + '.get'] = name => {
        const x = m[v][name];
        const own = Object.prototype.hasOwnProperty.call(m, name);
        return typeof x === 'function' ? (own && x === m[name] ? 'the export ' + name : 'a function') : x;
      };
    }
    return fns;
  };
  const run = fns => cases.calls.map(c => {
    if (!c.fn.startsWith('pathe')) return null;
    const fn = fns[c.fn];
    if (!fn) throw new CaseError('no function ' + c.fn);
    return JSON.stringify(runCall(c, fn));
  });
  return {
    delimiter: [cjs.delimiter, esm.delimiter],
    exports: [exportsOf(cjs), exportsOf(cjsUtils), exportsOf(esm), exportsOf(esmUtils)],
    cjs: run(fnsOf(cjs, cjsUtils)),
    esm: run(fnsOf(esm, esmUtils)),
  };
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

function child(args, input) {
  const base = Object.assign({}, process.env);
  for (const key of Object.keys(base)) if (key.toUpperCase() === 'NODE_OPTIONS') delete base[key];
  const r = spawnSync(process.execPath, [__filename, root, path.resolve(casesPath), ...args],
    { encoding: 'utf8', maxBuffer: 1 << 30, env: base, timeout: 600000, input });
  if (r.status !== 0) throw new Error(args.join(' ') + ' failed (' + (r.signal || r.status) + '): ' + r.stderr);
  return JSON.parse(r.stdout);
}

const fail = e => {
  process.stderr.write(String(e && e.stack));
  process.exitCode = 1;
};

if (mode === '--cases') {
  runCases().then(r => write(JSON.stringify(r)), fail);
} else if (mode === '--pathe-row') {
  runPathe(JSON.parse(fs.readFileSync(0, 'utf8'))).then(r => write(JSON.stringify(r)), fail);
} else {
  checkPackages();
  const r = child(['--cases']);
  const pathe = cases.patheEnv.map(row => [row.name, JSON.stringify(child(['--pathe-row'], JSON.stringify(row)))]);
  const versions = {};
  for (const [pkg, [version]] of Object.entries(PACKAGES)) versions[pkg] = version;
  process.stdout.write(emit({
    packages: versions,
    recordedWith: { node: process.version },
    exports: r.exports,
    identities: r.identities,
    calls: cases.calls.map((c, i) => [c.name, r.calls[i]]),
    programs: cases.programs.map((p, i) => [p.name, r.programs[i]]),
    pathe,
  }));
}
