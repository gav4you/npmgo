// Runs the ORIGINAL micromark-util-chunked 2.0.1, micromark-util-resolve-all 2.0.1, micromark-util-combine-extensions
// 2.0.1 and micromark-util-subtokenize 2.1.0's SpliceBuffer against parity/micromark-lists/cases.json and prints what
// they do, as JSON.
//
// Run: node parity/oracle_micromark_lists.cjs <root> parity/micromark-lists/cases.json > parity/micromark-lists/expected.json
//
// <root> holds a node_modules layout of the original tarballs: the four, and the packages they import,
// micromark-util-symbol 2.0.1, devlop 1.1.0 and dequal 2.0.3 (subtokenize's development build imports devlop). Treat
// the tarballs as untrusted data: extract each into its own new, empty directory and run nothing from them except
// through this oracle:
//   for p in micromark-util-chunked-2.0.1 micromark-util-resolve-all-2.0.1 micromark-util-combine-extensions-2.0.1 \
//       micromark-util-subtokenize-2.1.0 micromark-util-symbol-2.0.1 devlop-1.1.0 dequal-2.0.3; do
//     mkdir -p <root>/node_modules/${p%-*} && tar -xzf $p.tgz --strip-components=1 -C <root>/node_modules/${p%-*}
//   done
// (GNU tar on Windows needs --force-local for paths like C:/...). The packages are ES modules, loaded by name from
// <root>, so their "exports" maps apply as they would in an application. chunked and subtokenize have a "development"
// export condition (dev/, which reads micromark-util-symbol's constants.v8MaxSafeChunkSize when it runs) beside their
// default one (the number 10000 inlined); resolve-all and combine-extensions have one build. This script runs itself
// twice, once under each condition, in child processes started without NODE_OPTIONS and stopped after a minute;
// checks that each run loaded every package at its version from <root> and the build it should (devlop and dequal,
// which it does not call, are resolved and checked the same way); fails unless both runs give the same results; and
// prints them once.
//
// The builds differ in one thing: with constants.v8MaxSafeChunkSize assigned (each of the cases' chunkSizes in turn),
// the development builds insert and push in chunks of that size, and the default builds do not. The small grid of
// chunked and the first 40 SpliceBuffer programs are run again with each size: the script checks that the default
// build gives the plain results, and records where the development build's differ ("developmentChunked": size,
// part, index and result; "developmentSpliceBuffer": size, program and the program's calls).
//
// Recorded:
//   - each module's exports, with typeof;
//   - splice(list, start, remove, items) for every list of 0 to 5 items, items of 0 to 7, start from -7 to 7 and
//     ±Infinity, and remove in {-Infinity, -1, 0, 1, 2, 3, 6, Infinity}, as the list after; the same with items the list
//     itself (lists of 0 to 6); push(list, items) for lists and items of 0 to 3, and push(list, list), as the list
//     returned ("list" or "items") and its elements; splice and push of 9,999, 10,000, 10,001 and 25,000 items into
//     lists of 0, 3 and 20,000, as the length and the SHA-256 of the elements joined with commas. An insertion of items
//     that are the list itself, in chunks, when the list holds a chunk's worth after the removal, never returns in the
//     original: such cases are listed as "loops" and not run;
//   - SpliceBuffer: seeded pseudo-random programs of every method on buffers of numbers, each call with its arguments,
//     its result (or the RangeError's message), the buffer's left and right after it, and, for unshiftMany, the array
//     it was given as it is after the call (which reverses it);
//   - resolveAll on the cases' constructs and resolvers: each resolver call (the resolver, the array it was given and
//     its length), what it returns or throws;
//   - combineExtensions and combineHtmlExtensions on the cases' extensions: the result's keys in order and each value,
//     or what it throws.
//
// Recorded with Node v25.9.0 on win32-x64; nothing in the recording depends on the machine.
'use strict';
const fs = require('fs');
const path = require('path');
const crypto = require('crypto');
const { createRequire } = require('module');
const { spawnSync } = require('child_process');

const PACKAGES = {
  'micromark-util-chunked': ['2.0.1', 'index.js', 'dev/index.js'],
  'micromark-util-resolve-all': ['2.0.1', 'index.js', 'index.js'],
  'micromark-util-combine-extensions': ['2.0.1', 'index.js', 'index.js'],
  'micromark-util-subtokenize': ['2.1.0', 'index.js', 'dev/index.js'],
  'micromark-util-symbol': ['2.0.1', 'lib/default.js', 'lib/default.js'],
};
// What subtokenize's development build imports, and devlop's own: resolved and checked, and loaded only by them.
const IMPORTED = {
  devlop: ['1.1.0', 'lib/default.js', 'lib/development.js'],
  dequal: ['2.0.3', 'dist/index.js', 'dist/index.js'],
};

const [rootArg, casesPath, mode] = process.argv.slice(2);
const root = path.resolve(rootArg);
const cases = JSON.parse(fs.readFileSync(path.resolve(casesPath), 'utf8'));

const INF = Number.POSITIVE_INFINITY;
// num encodes a number for JSON: ±Infinity as strings.
const num = n => (n === INF ? 'Infinity' : n === -INF ? '-Infinity' : n);
function specNumber(spec) {
  if (typeof spec === 'number') return spec;
  if (spec && spec.$ === 'num') return Number(spec.v);
  throw new Error('bad number spec ' + JSON.stringify(spec));
}

// A small seeded generator (mulberry32), so that the recording is the same on every run.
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

const range = (from, n) => Array.from({ length: n }, (_, i) => from + i);
const STARTS = [-INF, ...range(-7, 15), INF];
const REMOVES = [-INF, -1, 0, 1, 2, 3, 6, INF];

// loops is whether splice(list, start, remove, list) would never return, for a list of that length: the insertion is
// chunked (the list has at least size items) and the list keeps at least size items once the removed ones are gone
// (s is chunked's own clamping of start). That is for a positive size, as the cases assign: with a size of 0 or below
// an insertion that leaves the list empty returns, and loops would say that it does not.
function loops(length, start, remove, size) {
  if (!(length >= size)) return false; // not chunked (also NaN: never a full chunk)
  let s = start < 0 ? (-start > length ? 0 : length + start) : start > length ? length : start;
  const r = remove > 0 ? remove : 0;
  const removed = Math.min(r, length - s);
  return length - removed >= size;
}

function chunkedGrid(chunked, size) {
  const { splice, push } = chunked;
  const grid = [];
  for (let l = 0; l <= 5; l++) {
    for (let k = 0; k <= 7; k++) {
      for (const s of STARTS) {
        for (const r of REMOVES) {
          const list = range(1, l);
          splice(list, s, r, range(101, k));
          grid.push(list);
        }
      }
    }
  }
  const aliased = [];
  for (let l = 0; l <= 6; l++) {
    for (const s of STARTS) {
      for (const r of REMOVES) {
        if (loops(l, s, r, size)) {
          aliased.push('loops');
          continue;
        }
        const list = range(1, l);
        splice(list, s, r, list);
        aliased.push(list);
      }
    }
  }
  const pushes = [];
  for (let l = 0; l <= 3; l++) {
    for (let k = 0; k <= 3; k++) {
      const list = range(1, l);
      const items = range(101, k);
      const out = push(list, items);
      pushes.push([out === list ? 'list' : out === items ? 'items' : 'other', out]);
    }
  }
  for (let l = 0; l <= 3; l++) {
    if (loops(l, l, 0, size)) {
      pushes.push('loops');
      continue;
    }
    const list = range(1, l);
    const out = push(list, list);
    pushes.push([out === list ? 'list' : 'other', out]);
  }
  return { grid, aliased, pushes };
}

function digest(list) {
  return [list.length, crypto.createHash('sha256').update(list.join(',')).digest('hex')];
}

function chunkedLarge(chunked) {
  const { splice, push } = chunked;
  const out = [];
  for (const l of [0, 3, 20000]) {
    for (const k of [9999, 10000, 10001, 25000]) {
      for (const [s, r] of [[0, 0], [1, 1], [-2, 1], [INF, 0], [2, INF]]) {
        const list = range(1, l);
        splice(list, s, r, range(1000001, k));
        out.push([l, k, num(s), num(r), digest(list)]);
      }
      const list = range(1, l);
      const items = range(1000001, k);
      const got = push(list, items);
      out.push([l, k, 'push', got === list ? 'list' : got === items ? 'items' : 'other', digest(got)]);
    }
  }
  return out;
}

// spliceBufferPrograms runs seeded programs of SpliceBuffer's methods.
function spliceBufferPrograms(SpliceBuffer, count) {
  const r = rng(20261126);
  const pick = list => list[Math.floor(r() * list.length)];
  const arg = () => (r() < 0.06 ? pick([INF, -INF]) : Math.floor(r() * 19) - 6);
  let next = 1;
  const fresh = n => range((next += 100), n);
  const programs = [];
  for (let p = 0; p < count; p++) {
    const initialKind = pick(['none', 'null', 'empty', 'items']);
    const initial = initialKind === 'items' ? fresh(Math.floor(r() * 9)) : initialKind === 'empty' ? [] : null;
    const buffer = initialKind === 'none' ? new SpliceBuffer() : new SpliceBuffer(initial);
    const calls = [];
    for (let c = 0; c < 14; c++) {
      const method = pick(['get', 'get', 'length', 'shift', 'slice', 'slice', 'sliceEnd', 'splice', 'splice', 'spliceNoItems',
        'pop', 'push', 'pushMany', 'unshift', 'unshiftMany', 'setCursor', 'setCursor']);
      let args;
      let result;
      let after = null;
      try {
        switch (method) {
          case 'get': args = [arg()]; result = buffer.get(args[0]); break;
          case 'length': args = []; result = buffer.length; break;
          case 'shift': args = []; result = buffer.shift(); break;
          case 'slice': args = [arg()]; result = buffer.slice(args[0]); break;
          case 'sliceEnd': args = [arg(), arg()]; result = buffer.slice(args[0], args[1]); break;
          case 'splice': args = [arg(), arg(), fresh(Math.floor(r() * 5))]; result = buffer.splice(args[0], args[1], args[2]); break;
          case 'spliceNoItems': args = [arg(), arg()]; result = buffer.splice(args[0], args[1]); break;
          case 'pop': args = []; result = buffer.pop(); break;
          case 'push': args = fresh(1); result = buffer.push(args[0]); break;
          case 'pushMany': args = [fresh(Math.floor(r() * 5))]; result = buffer.pushMany(args[0]); break;
          case 'unshift': args = fresh(1); result = buffer.unshift(args[0]); break;
          case 'unshiftMany': args = [fresh(Math.floor(r() * 5))]; after = args[0]; args = [args[0].slice()]; result = buffer.unshiftMany(after); break;
          case 'setCursor': args = [arg()]; result = buffer.setCursor(args[0]); break;
        }
        result = result === undefined ? { u: 1 } : { r: result };
      } catch (e) {
        if (!(e instanceof RangeError)) throw e;
        result = { t: e.message };
      }
      calls.push([method, args.map(a => (Array.isArray(a) ? a : num(a))), result, buffer.left.slice(), buffer.right.slice(), after]);
    }
    programs.push({ initial: initialKind === 'none' ? 'none' : initial, calls });
  }
  return programs;
}

// builder returns build, which makes the value of a spec, and describe, which makes the spec-like description of a
// value of a result (constructs, functions and objects with ids by their ids).
function builder() {
  const ids = new Map();
  const byId = {};
  const build = spec => {
    if (spec === null || typeof spec !== 'object') return spec;
    if (spec.$ === 'undef') return undefined;
    if (spec.$ === 'code') return spec.v === null ? null : specNumber(spec.v);
    const key = spec.$ + ':' + spec.id;
    if (spec.id !== undefined && byId[key]) return byId[key];
    let v;
    switch (spec.$) {
      case 'obj':
        v = {};
        for (const [k, w] of spec.props) Object.defineProperty(v, k, { value: build(w), writable: true, enumerable: true, configurable: true });
        break;
      case 'arr': v = spec.items.map(build); break;
      case 'con':
        v = { tokenize() {} };
        if (spec.add !== undefined) v.add = spec.add;
        break;
      case 'fn': v = function () {}; break;
      default: throw new Error('unknown spec ' + JSON.stringify(spec));
    }
    if (spec.id !== undefined) {
      byId[key] = v;
      ids.set(v, { [spec.$]: spec.id });
    }
    return v;
  };
  const describe = v => {
    if (v === undefined) return { undef: 1 };
    if (v === null || typeof v !== 'object' && typeof v !== 'function') return v;
    if (ids.has(v)) return ids.get(v);
    if (Array.isArray(v)) return v.map(describe);
    if (typeof v === 'function') throw new Error('a function without an id');
    return { keys: Object.keys(v).map(k => [k, describe(v[k])]) };
  };
  return { build, describe };
}

function outcome(f, describe) {
  try {
    return { r: describe(f()) };
  } catch (e) {
    if (!(e instanceof TypeError)) throw e;
    return { t: [e.name, e.message] };
  }
}

function resolveAllCases(resolveAll) {
  return cases.resolveAll.map(c => {
    const labels = new WeakMap();
    const log = [];
    const context = { events: [] };
    const events = range(0, c.events).map(i => ['enter', { type: 'e' + i }, context]);
    labels.set(events, 'initial');
    const resolvers = {};
    for (const [id, behaviour] of Object.entries(c.resolvers)) {
      let calls = 0;
      resolvers[id] = function (list, ctx) {
        calls++;
        log.push([id, list === undefined ? null : labels.get(list) || 'unknown', list === undefined ? null : list.length, ctx === context]);
        const marker = ['exit', { type: id + calls }, ctx];
        switch (behaviour) {
          case 'same': list.push(marker); return list;
          case 'new': { const out = list.concat([marker]); labels.set(out, id + '#' + calls); return out; }
          case 'replace': { const out = [marker]; labels.set(out, id + '#' + calls); return out; }
          case 'undefined': return undefined;
        }
        throw new Error('bad behaviour ' + behaviour);
      };
    }
    const constructs = c.constructs.map(s => (s === null ? null : 'r' in s ? { resolveAll: s.r === null ? null : resolvers[s.r] } : {}));
    let result;
    try {
      const out = resolveAll(constructs, events, context);
      result = { r: out === undefined ? null : [labels.get(out) || 'unknown', out.map(e => e[0] + ':' + e[1].type)] };
    } catch (e) {
      if (!(e instanceof TypeError)) throw e;
      result = { t: [e.name, e.message] };
    }
    return { log, result };
  });
}

function run(condition) {
  const req = createRequire(path.join(root, 'package.json'));
  const entry = {};
  for (const [name, [want]] of Object.entries({ ...PACKAGES, ...IMPORTED })) {
    const dir = path.join(root, 'node_modules', name);
    const found = JSON.parse(fs.readFileSync(path.join(dir, 'package.json'), 'utf8')).version;
    if (found !== want) throw new Error('expected ' + name + ' ' + want + ', found ' + found);
    entry[name] = path.relative(dir, req.resolve(name)).split(path.sep).join('/');
    if (path.isAbsolute(entry[name]) || entry[name].startsWith('..')) throw new Error(name + ' was not loaded from ' + dir);
  }
  const m = {};
  for (const name of Object.keys(PACKAGES)) m[name] = req(name);
  const chunked = m['micromark-util-chunked'];
  const { resolveAll } = m['micromark-util-resolve-all'];
  const { combineExtensions, combineHtmlExtensions } = m['micromark-util-combine-extensions'];
  const { SpliceBuffer } = m['micromark-util-subtokenize'];
  const { constants } = m['micromark-util-symbol'];

  const exports = {};
  for (const name of Object.keys(PACKAGES).slice(0, 4)) exports[name] = Object.keys(m[name]).map(k => [k, typeof m[name][k]]);

  const combine = (list, f) => list.map(specs => {
    const { build, describe } = builder();
    return outcome(() => f(specs.map(build)), describe);
  });

  const result = {
    exports,
    chunked: chunkedGrid(chunked, 10000),
    chunkedLarge: chunkedLarge(chunked),
    spliceBuffer: spliceBufferPrograms(SpliceBuffer, 160),
    resolveAll: resolveAllCases(resolveAll),
    combineExtensions: combine(cases.combineExtensions, combineExtensions),
    combineHtmlExtensions: combine(cases.combineHtmlExtensions, combineHtmlExtensions),
  };

  // The assignments come last, and each puts the constant back.
  const saved = constants.v8MaxSafeChunkSize;
  const assigned = cases.chunkSizes.map(spec => {
    const s = specNumber(spec);
    constants.v8MaxSafeChunkSize = s;
    try {
      return { chunked: chunkedGrid(chunked, condition === 'development' ? s : 10000), spliceBuffer: spliceBufferPrograms(SpliceBuffer, 40) };
    } finally {
      constants.v8MaxSafeChunkSize = saved;
    }
  });
  if (constants.v8MaxSafeChunkSize !== 10000) throw new Error('the constant was not put back');
  return { entry, result, assigned };
}

// emit prints value as JSON with each item of a top-level array, or of an array one level below, on its own line.
function emit(value) {
  const lines = ['{'];
  const keys = Object.keys(value);
  const list = (indent, v) => v.map((item, j) => indent + JSON.stringify(item) + (j < v.length - 1 ? ',' : ''));
  keys.forEach((k, i) => {
    const v = value[k];
    const comma = i < keys.length - 1 ? ',' : '';
    if (Array.isArray(v) && v.length > 0) {
      lines.push(' ' + JSON.stringify(k) + ': [', ...list('  ', v), ' ]' + comma);
    } else if (v && typeof v === 'object' && !Array.isArray(v)) {
      const sub = Object.keys(v);
      lines.push(' ' + JSON.stringify(k) + ': {');
      sub.forEach((s, j) => {
        const w = v[s];
        const c = j < sub.length - 1 ? ',' : '';
        if (Array.isArray(w) && w.length > 0) lines.push('  ' + JSON.stringify(s) + ': [', ...list('   ', w), '  ]' + c);
        else lines.push('  ' + JSON.stringify(s) + ': ' + JSON.stringify(w) + c);
      });
      lines.push(' }' + comma);
    } else {
      lines.push(' ' + JSON.stringify(k) + ': ' + JSON.stringify(v) + comma);
    }
  });
  lines.push('}');
  return lines.join('\n') + '\n';
}

if (mode === '--child-default' || mode === '--child-development') {
  process.stdout.write(JSON.stringify(run(mode === '--child-development' ? 'development' : 'default')));
} else {
  const env = Object.assign({}, process.env);
  for (const name of Object.keys(env)) if (name.toUpperCase() === 'NODE_OPTIONS') delete env[name];
  const runs = [['default', [], 1], ['development', ['--conditions=development'], 2]].map(([condition, flags, column]) => {
    const r = spawnSync(process.execPath, [...flags, __filename, root, path.resolve(casesPath), '--child-' + condition],
      { encoding: 'utf8', maxBuffer: 1 << 28, env, timeout: 60000 });
    if (r.status !== 0) throw new Error(condition + ' run failed (' + (r.signal || r.status) + '): ' + r.stderr);
    const out = JSON.parse(r.stdout);
    for (const [name, want] of Object.entries({ ...PACKAGES, ...IMPORTED })) {
      if (out.entry[name] !== want[column]) throw new Error(condition + ' run loaded ' + name + '/' + out.entry[name] + ', want ' + want[column]);
    }
    return out;
  });
  const [byDefault, development] = runs;
  if (JSON.stringify(byDefault.result) !== JSON.stringify(development.result)) {
    throw new Error('the default and development builds disagree outside the assignments');
  }
  const versions = {};
  for (const [name, [version]] of Object.entries({ ...PACKAGES, ...IMPORTED })) versions[name] = version;
  const r = byDefault.result;
  // With a chunk size assigned, the default build answers as without (it has 10000 inlined): checked, not recorded.
  // The development build's answers are recorded where they differ from the plain ones.
  const plain = { grid: r.chunked.grid, aliased: r.chunked.aliased, pushes: r.chunked.pushes };
  const developmentChunked = [];
  const developmentSpliceBuffer = [];
  cases.chunkSizes.forEach((spec, i) => {
    const d = byDefault.assigned[i];
    for (const part of ['grid', 'aliased', 'pushes']) {
      if (JSON.stringify(d.chunked[part]) !== JSON.stringify(plain[part])) throw new Error('the default build changed with a chunk size');
      development.assigned[i].chunked[part].forEach((v, j) => {
        if (JSON.stringify(v) !== JSON.stringify(plain[part][j])) developmentChunked.push([i, part, j, v]);
      });
    }
    if (JSON.stringify(d.spliceBuffer) !== JSON.stringify(r.spliceBuffer.slice(0, 40))) throw new Error('the default build changed with a chunk size');
    development.assigned[i].spliceBuffer.forEach((program, j) => {
      if (JSON.stringify(program) !== JSON.stringify(r.spliceBuffer[j])) developmentSpliceBuffer.push([i, j, program]);
    });
  });
  process.stdout.write(emit({
    packages: versions,
    recordedWith: { node: process.version },
    exports: r.exports,
    chunkedGrid: r.chunked.grid,
    chunkedAliased: r.chunked.aliased,
    chunkedPushes: r.chunked.pushes,
    chunkedLarge: r.chunkedLarge,
    spliceBuffer: r.spliceBuffer,
    resolveAll: r.resolveAll,
    combineExtensions: r.combineExtensions,
    combineHtmlExtensions: r.combineHtmlExtensions,
    chunkSizes: cases.chunkSizes,
    developmentChunked,
    developmentSpliceBuffer,
  }));
}
