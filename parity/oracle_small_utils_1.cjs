// Runs the ORIGINAL packages of the small-utils-1 batch against parity/small-utils-1/cases.json and prints what they do,
// as JSON: slash 3.0.0, picocolors 1.1.1, clsx 2.1.1, strip-ansi 6.0.1, ansi-regex 5.0.1, nullthrows 1.1.1, invariant
// 2.2.4, escape-html 1.0.3, base64-js 1.5.1, is-glob 4.0.3, is-extglob 2.1.1, string-width 4.2.3, emoji-regex 8.0.0,
// is-fullwidth-code-point 3.0.0, jest-get-type 29.6.3, extend 3.0.2 and flow-enums-runtime 0.0.6.
//
// Run: node parity/oracle_small_utils_1.cjs <root> parity/small-utils-1/cases.json > parity/small-utils-1/expected.json
//
// <root> holds a node_modules layout of the tarballs of PACKAGES below, each at its version. Treat the tarballs as
// untrusted data: extract each into its own new, empty directory and run nothing from them except through this
// oracle:
//   for p in <each name-version of PACKAGES>; do
//     mkdir -p <root>/node_modules/<name> && tar -xzf <name>-<version>.tgz --strip-components=1 -C <root>/node_modules/<name>
//   done
// (GNU tar on Windows needs --force-local for paths like C:/...). The packages are loaded by name from <root>, so their
// "main" and "exports" apply as they would in an application; this script checks that each is at its version, that it
// resolves to the file it should, and that the packages with dependencies (strip-ansi, string-width, is-glob) load
// them from <root>. clsx has an "import" condition (dist/clsx.mjs, dist/lite.mjs), which is imported too: its calls
// run through both builds, and the script fails unless they agree. No package has a "development" condition.
//
// This script runs its work in child processes started without NODE_OPTIONS, with process.argv, process.env,
// process.platform and process.stdout pinned before anything of the batch is loaded (picocolors and invariant read the
// process when they are loaded): one for the cases (a Linux process with no environment variables, whose stdout is no
// terminal), and one for each environment row of the cases, which loads picocolors and invariant under that row.
//
// Recorded (the case language and the description of values are documented in internal/smallutilsspec/spec.go):
//   - exports: each module's export names, with their typeof, and the length and name of the functions;
//   - calls: for each call case, what the function returns or throws, the log of its host objects, and its named
//     values after the call; for an overflow case, only what it throws;
//   - env: for each environment row, picocolors' isColorSupported and keys, what each of its formatters gives for
//     each of the picoInputs, and the records of the invariant calls;
//   - picoCreate: for each case, createColors(...args)'s isColorSupported and what each formatter gives for each input;
//   - enums: for each flow-enums-runtime program, its own property names and what each op gives;
//   - regex: for each RegExp program, what each op gives;
//   - sources: the source of each package's RegExp;
//   - emoji: for each group of strings, [group, the matches of emojiRegex() in each ("index:length" in UTF-16 code units, by
//     exec until it returns null)], and emojiAlone: the runs [from, to] of the code points (but the surrogates) that it
//     matches alone, whole;
//   - ansi: the matches of ansiRegex() in each of the ansi strings, as for emoji.
// Each record of a case is written as its JSON (JSON.stringify).
//
// Recorded with Node v25.9.0 on win32-x64; nothing in the recording depends on the machine.
'use strict';
const fs = require('fs');
const path = require('path');
const { createRequire } = require('module');
const { spawnSync } = require('child_process');
const { pathToFileURL } = require('url');

// name: [version, the file "main" or "exports" resolves to]
const PACKAGES = {
  slash: ['3.0.0', 'index.js'],
  picocolors: ['1.1.1', 'picocolors.js'],
  clsx: ['2.1.1', 'dist/clsx.js'],
  'strip-ansi': ['6.0.1', 'index.js'],
  'ansi-regex': ['5.0.1', 'index.js'],
  nullthrows: ['1.1.1', 'nullthrows.js'],
  invariant: ['2.2.4', 'invariant.js'],
  'escape-html': ['1.0.3', 'index.js'],
  'base64-js': ['1.5.1', 'index.js'],
  'is-glob': ['4.0.3', 'index.js'],
  'is-extglob': ['2.1.1', 'index.js'],
  'string-width': ['4.2.3', 'index.js'],
  'emoji-regex': ['8.0.0', 'index.js'],
  'is-fullwidth-code-point': ['3.0.0', 'index.js'],
  'jest-get-type': ['29.6.3', 'build/index.js'],
  extend: ['3.0.2', 'index.js'],
  'flow-enums-runtime': ['0.0.6', 'index.js'],
};

// What each package with dependencies requires (each must resolve to the root's copy).
const IMPORTS = {
  'strip-ansi': ['ansi-regex'],
  'string-width': ['strip-ansi', 'is-fullwidth-code-point', 'emoji-regex'],
  'is-glob': ['is-extglob'],
};

const [rootArg, casesPath, mode] = process.argv.slice(2);
const root = path.resolve(rootArg);
const cases = JSON.parse(fs.readFileSync(path.resolve(casesPath), 'utf8'));
const rootRequire = createRequire(path.join(root, 'oracle.cjs'));

// errorOf is [name, message], and the error's own framesToPop where it has one.
const errorOf = e => {
  const out = [e.name, String(e.message)];
  if (e !== null && typeof e === 'object' && Object.prototype.hasOwnProperty.call(e, 'framesToPop')) out.push(e.framesToPop);
  return out;
};

// CaseError is a mistake in a case (not an outcome of the packages): it ends the recording.
class CaseError extends Error {}

// pin sets the process state that picocolors and invariant read, before either is loaded.
function pin(row) {
  process.argv = row.argv.slice();
  process.env = Object.assign({}, row.env);
  Object.defineProperty(process, 'platform', { value: row.platform });
  Object.defineProperty(process, 'stdout', { value: { isTTY: row.stdoutTTY ? true : undefined } });
}

const write = s => fs.writeSync(1, s);

// ---- the value language (see internal/smallutilsspec/spec.go) ------------------------------------------------------

function newState() {
  return { named: new Map(), order: [], ids: new Map(), hosts: new Map(), log: [] };
}

function name(st, id, v) {
  if (st.named.has(id)) throw new CaseError(id + ' named twice');
  st.named.set(id, v);
  st.order.push(id);
}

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
    case 'sym': {
      if (spec.d === null) throw new CaseError('a symbol without description');
      const s = Symbol(spec.d);
      if (spec.id !== undefined) name(st, spec.id, s);
      return s;
    }
    case 'fn':
      return function () {};
    case 'u8':
      return new Uint8Array(spec.items);
    case 'obj': {
      const o = {};
      if (spec.id !== undefined) {
        name(st, spec.id, o);
        st.ids.set(o, spec.id);
      }
      for (const [k, v] of spec.props) {
        const value = build(v, st);
        if (spec.own) Object.defineProperty(o, k, { value, writable: true, enumerable: true, configurable: true });
        else o[k] = value;
      }
      return o;
    }
    case 'arr': {
      const a = [];
      if (spec.id !== undefined) {
        name(st, spec.id, a);
        st.ids.set(a, spec.id);
      }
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
      return host(spec, st);
  }
  throw new CaseError('unknown spec ' + JSON.stringify(spec));
}

// host is a Proxy that logs every `in` check (["has", id, key]), every own-property check (["own", id, key]) and every
// read of a string key (["get", id, key]), and has the properties it is given and no others: the k-th read of a
// property gives its k-th value, and its last one after them.
function host(spec, st) {
  const values = new Map();
  for (const [k, ...specs] of spec.props) values.set(k, specs.map(s => build(s, st)));
  const reads = new Map();
  const p = new Proxy(Object.create(null), {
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
  });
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

// describe writes a value as a spec is written: a named object or array by reference unless it is the top value of
// an "after" record, a host by its id, an unnamed object or array inside itself as {"$": "cycle"}.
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
    case 'function':
      return { $: 'fn' };
  }
  if (st.hosts.has(v)) return { $: 'host', id: st.hosts.get(v) };
  if (!top && st.ids.has(v)) return { $: 'ref', id: st.ids.get(v) };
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
  } else {
    out = { $: 'obj', props: Object.keys(v).map(k => [k, describe(v[k], st, false, inside)]) };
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

// exportsOf lists a module's own enumerable keys with their typeof (and length and name for a function), after the
// module itself, and __esModule where it has one.
function exportsOf(m) {
  const one = v => (typeof v === 'function' ? [typeof v, v.length, v.name] : [typeof v]);
  const out = [['(module)', ...one(m)]];
  for (const k of Object.keys(m)) out.push([k, ...one(m[k])]);
  if (Object.prototype.hasOwnProperty.call(m, '__esModule')) out.push(['__esModule', m.__esModule]);
  return out;
}

// matches is "index:length" of each match of a global expression in s, by exec until it returns null.
function matches(re, s) {
  const out = [];
  let m;
  while ((m = re.exec(s)) !== null) out.push(m.index + ':' + m[0].length);
  return out.join(',');
}

function checkPackages() {
  for (const [pkg, [version, file]] of Object.entries(PACKAGES)) {
    const dir = path.join(root, 'node_modules', pkg);
    const pj = JSON.parse(fs.readFileSync(path.join(dir, 'package.json'), 'utf8'));
    if (pj.version !== version) throw new Error(pkg + ' is ' + pj.version + ', want ' + version);
    const resolved = rootRequire.resolve(pkg);
    if (path.relative(dir, resolved).split(path.sep).join('/') !== file) throw new Error(pkg + ' resolves to ' + resolved);
  }
  for (const [pkg, deps] of Object.entries(IMPORTS)) {
    const req = createRequire(rootRequire.resolve(pkg));
    for (const d of deps) {
      if (req.resolve(d) !== rootRequire.resolve(d)) throw new Error(pkg + ' loads ' + d + ' from ' + req.resolve(d));
    }
  }
  const clsxExports = JSON.parse(fs.readFileSync(path.join(root, 'node_modules', 'clsx', 'package.json'), 'utf8')).exports;
  if (clsxExports['.'].import.default !== './dist/clsx.mjs' || clsxExports['./lite'].import.default !== './dist/lite.mjs') {
    throw new Error('clsx\'s import condition is not dist/clsx.mjs and dist/lite.mjs');
  }
  if (rootRequire.resolve('clsx/lite') !== path.join(root, 'node_modules', 'clsx', 'dist', 'lite.js')) {
    throw new Error('clsx/lite resolves to ' + rootRequire.resolve('clsx/lite'));
  }
}

// ---- the child of the cases ---------------------------------------------------------------------------------------

async function runCases() {
  pin({ argv: ['node', '/app/index.js'], env: {}, platform: 'linux', stdoutTTY: false });
  const lib = {};
  for (const pkg of Object.keys(PACKAGES)) lib[pkg] = rootRequire(pkg);
  lib.clsxLite = rootRequire('clsx/lite');
  const esmClsx = await import(pathToFileURL(path.join(root, 'node_modules', 'clsx', 'dist', 'clsx.mjs')).href);
  const esmLite = await import(pathToFileURL(path.join(root, 'node_modules', 'clsx', 'dist', 'lite.mjs')).href);

  const exportsRec = {};
  for (const pkg of Object.keys(PACKAGES)) exportsRec[pkg] = exportsOf(lib[pkg]);
  exportsRec['clsx/lite'] = exportsOf(lib.clsxLite);
  exportsRec['clsx (import)'] = exportsOf(esmClsx);
  exportsRec['clsx/lite (import)'] = exportsOf(esmLite);
  if (esmClsx.default !== esmClsx.clsx || esmLite.default !== esmLite.clsx) throw new Error('clsx\'s ESM default is not clsx');

  const b64 = lib['base64-js'];
  const FNS = {
    slash: lib.slash,
    escapeHtml: lib['escape-html'],
    nullthrows: lib.nullthrows,
    clsx: [lib.clsx, esmClsx.clsx],
    clsxLite: [lib.clsxLite, esmLite.clsx],
    stripAnsi: lib['strip-ansi'],
    ansiRegex: lib['ansi-regex'],
    stringWidth: lib['string-width'],
    emojiRegex: lib['emoji-regex'],
    isFullwidthCodePoint: lib['is-fullwidth-code-point'],
    isGlob: lib['is-glob'],
    isExtglob: lib['is-extglob'],
    getType: lib['jest-get-type'].getType,
    isPrimitive: lib['jest-get-type'].isPrimitive,
    extend: lib.extend,
    byteLength: b64.byteLength,
    toByteArray: b64.toByteArray,
    fromByteArray: b64.fromByteArray,
  };
  const calls = cases.calls.map(c => {
    const fn = FNS[c.fn];
    if (!fn) throw new CaseError('no function ' + c.fn);
    if (Array.isArray(fn)) {
      const [a, b] = fn.map(f => JSON.stringify(runCall(c, f)));
      if (a !== b) throw new Error(c.name + ': the require and import builds disagree: ' + a + ' / ' + b);
      return a;
    }
    return JSON.stringify(runCall(c, fn));
  });

  // createColors
  const pc = lib.picocolors;
  const picoCreate = cases.picoCreate.map(c => {
    const st = newState();
    const args = c.args.map(a => build(a, st));
    return JSON.stringify(colorsRecord(pc.createColors(...args), st));
  });

  // flow-enums-runtime
  const Enum = lib['flow-enums-runtime'];
  const enums = cases.enums.map(c => {
    const st = newState();
    const out = {};
    let e;
    try {
      for (const v of c.vals || []) build(v, st);
      const members = build(c.members, st);
      e = c.mirrored ? Enum.Mirrored(members) : Enum(members);
    } catch (err) {
      if (err instanceof CaseError) throw err;
      out.throw = errorOf(err);
      out.log = st.log;
      return JSON.stringify(out);
    }
    const proto = Object.getPrototypeOf(e);
    out.ops = c.ops.map(([op, spec]) => {
      try {
        switch (op) {
          case 'names':
            return { ret: Object.getOwnPropertyNames(e) };
          case 'members':
            return { ret: [...proto.members.call(e)].map(v => describe(v, st)) };
          case 'isValid':
          case 'cast':
          case 'getName':
            return { ret: describe(proto[op].call(e, build(spec, st)), st) };
          case 'get':
            return { ret: describe(e[build(spec, st)], st) };
        }
        throw new CaseError('unknown op ' + op);
      } catch (err) {
        if (err instanceof CaseError) throw err;
        return { throw: errorOf(err) };
      }
    });
    out.log = st.log;
    return JSON.stringify(out);
  });

  // RegExp programs
  const regex = cases.regex.map(c => {
    const st = newState();
    const re = c.fn === 'ansi' ? lib['ansi-regex'](build(c.options, st)) : lib['emoji-regex']();
    return JSON.stringify(c.ops.map(([op, arg]) => {
      switch (op) {
        case 'props':
          return [re.flags, re.global, re.lastIndex];
        case 'lastIndex':
          re.lastIndex = arg;
          return re.lastIndex;
        case 'exec': {
          const m = re.exec(arg);
          return [m === null ? null : [m.index, m[0], m.length], re.lastIndex];
        }
        case 'test':
          return [re.test(arg), re.lastIndex];
      }
      throw new CaseError('unknown op ' + op);
    }));
  });

  // emoji and ansi strings
  const emoji = Object.entries(cases.emoji).map(([group, strings]) => [group, strings.map(s => matches(lib['emoji-regex'](), s))]);
  const emojiAlone = [];
  {
    const re = lib['emoji-regex']();
    let run = null;
    for (let cp = 0; cp <= 0x10ffff; cp++) {
      if (cp >= 0xd800 && cp <= 0xdfff) continue;
      const s = String.fromCodePoint(cp);
      re.lastIndex = 0;
      const m = re.exec(s);
      const whole = m !== null && m.index === 0 && m[0] === s;
      if (m !== null && !whole) throw new Error('a match of part of U+' + cp.toString(16));
      if (whole) {
        if (run && run[1] === cp - 1) run[1] = cp;
        else emojiAlone.push((run = [cp, cp]));
      }
    }
  }
  const ansi = cases.ansi.map(s => matches(lib['ansi-regex'](), s));

  return {
    exports: exportsRec,
    calls,
    picoCreate,
    enums,
    regex,
    emoji,
    emojiAlone,
    ansi,
    sources: { ansi: lib['ansi-regex']().source, emoji: lib['emoji-regex']().source },
  };
}

// colorsRecord is a Colors object's isColorSupported, its keys, and what each formatter gives for each input.
function colorsRecord(colors, st) {
  const inputs = cases.picoInputs.map(a => build(a, st));
  const out = { isColorSupported: describe(colors.isColorSupported, st), keys: Object.keys(colors), outputs: [] };
  for (const k of Object.keys(colors)) {
    if (typeof colors[k] !== 'function' || k === 'createColors') continue;
    out.outputs.push([k, inputs.map(input => {
      try {
        return colors[k](input);
      } catch (e) {
        return { throw: errorOf(e) };
      }
    })]);
  }
  return out;
}

// ---- the child of an environment row ------------------------------------------------------------------------------

function runRow(row) {
  pin(row);
  const pc = rootRequire('picocolors');
  const invariant = rootRequire('invariant');
  const st = newState();
  const rec = colorsRecord(pc, st);
  rec.createColors = typeof pc.createColors;
  rec.invariant = cases.invariantCalls.map(c => runCall(c, invariant));
  return rec;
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

if (mode === '--cases') {
  runCases().then(r => write(JSON.stringify(r)), e => {
    process.stderr.write(String(e && e.stack));
    process.exitCode = 1;
  });
} else if (mode === '--env-row') {
  write(JSON.stringify(runRow(JSON.parse(fs.readFileSync(0, 'utf8')))));
} else {
  checkPackages();
  const r = child(['--cases']);
  const env = cases.env.map(row => [row.name, JSON.stringify(child(['--env-row'], JSON.stringify(row)))]);
  const versions = {};
  for (const [pkg, [version]] of Object.entries(PACKAGES)) versions[pkg] = version;
  process.stdout.write(emit({
    packages: versions,
    recordedWith: { node: process.version },
    exports: r.exports,
    sources: r.sources,
    calls: cases.calls.map((c, i) => [c.name, r.calls[i]]),
    env,
    picoCreate: cases.picoCreate.map((c, i) => [c.name, r.picoCreate[i]]),
    enums: cases.enums.map((c, i) => [c.name, r.enums[i]]),
    regex: cases.regex.map((c, i) => [c.name, r.regex[i]]),
    emojiAlone: r.emojiAlone,
    emoji: r.emoji,
    ansi: r.ansi,
  }));
}
