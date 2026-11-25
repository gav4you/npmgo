// Runs the ORIGINAL micromark-util-types 2.0.2, micromark-util-symbol 2.0.1 and micromark-util-character 2.1.1
// against parity/micromark/cases.json and prints what they do, as JSON.
//
// Run: node parity/oracle_micromark.cjs <root> parity/micromark/cases.json > parity/micromark/expected.json
//
// <root> holds a node_modules layout of the three original tarballs. Treat the tarballs as untrusted data: extract each
// into its own new, empty directory and run nothing from them except through this oracle:
//   for p in types-2.0.2 symbol-2.0.1 character-2.1.1; do
//     mkdir -p <root>/node_modules/micromark-util-${p%-*} &&
//       tar -xzf micromark-util-$p.tgz --strip-components=1 -C <root>/node_modules/micromark-util-${p%-*}
//   done
// (GNU tar on Windows needs --force-local for paths like C:/...). The packages are ES modules, loaded by name from
// <root> (require of an ES module, as Node v22.12 and later allow; `import` gives the same namespace objects), so
// their "exports" maps apply as they would in an application. micromark-util-character has a "development" export
// condition (dev/index.js, which imports micromark-util-symbol) beside its default one (index.js, with the numbers
// inlined). This script runs itself twice, once under each condition, checks that each run loaded the three packages
// at these versions from <root> and the build it should, and fails unless both runs give the same results; it then
// prints them once.
//
// The two builds differ in one thing, which is recorded for each of them (character.assigned): the development build
// reads micromark-util-symbol's `codes` when a check runs, so a program that assigns to that table changes the
// checks, and the default build does not. Each program of the cases' "assigned" sets some codes, calls checks and
// puts the codes back; character.plain is what the same calls answer without the assignment (the same under both
// conditions).
//
// Recorded with Node v25.9.0 (Unicode 17.0) on win32-x64. The results of unicodePunctuation and unicodeWhitespace
// depend on the Unicode tables of the Node version; nothing in the recording depends on the machine.
'use strict';
const fs = require('fs');
const path = require('path');
const { createRequire } = require('module');
const { spawnSync } = require('child_process');

const PACKAGES = {
  'micromark-util-types': '2.0.2',
  'micromark-util-symbol': '2.0.1',
  'micromark-util-character': '2.1.1',
};

const [rootArg, casesPath, mode] = process.argv.slice(2);
const root = path.resolve(rootArg);
const cases = require(path.resolve(casesPath));

function build(spec) {
  if (spec === null || typeof spec === 'number') return spec;
  if (spec.$ === 'num') return Number(spec.v);
  throw new Error('unknown value spec ' + JSON.stringify(spec));
}

function run() {
  const req = createRequire(path.join(root, 'package.json'));
  // Each package must be the version this recording is of, and be loaded from <root> (not from a directory above it).
  const entry = {};
  for (const [name, want] of Object.entries(PACKAGES)) {
    const dir = path.join(root, 'node_modules', name);
    const found = JSON.parse(fs.readFileSync(path.join(dir, 'package.json'), 'utf8')).version;
    if (found !== want) throw new Error('expected ' + name + ' ' + want + ', found ' + found);
    entry[name] = path.relative(dir, req.resolve(name)).split(path.sep).join('/');
    if (path.isAbsolute(entry[name]) || entry[name].startsWith('..')) throw new Error(name + ' was not loaded from ' + dir);
  }
  const types = req('micromark-util-types');
  const symbol = req('micromark-util-symbol');
  const character = req('micromark-util-character');

  const table = obj => Object.keys(obj).map(k => {
    const v = obj[k];
    if (v !== null && typeof v !== 'number' && typeof v !== 'string') throw new Error('unexpected value at ' + k);
    if (Object.is(v, -0) || (typeof v === 'number' && !Number.isFinite(v))) throw new Error('JSON loses ' + k);
    return [k, v];
  });

  const names = Object.keys(character);
  const kinds = names.map(n => typeof character[n]);
  const [lo, hi] = cases.domain;
  const ranges = {};
  for (const n of names) {
    const f = character[n];
    const out = [];
    let start = null;
    for (let x = lo; x <= hi; x++) {
      let yes = false;
      if (x < hi) {
        yes = f(x);
        if (typeof yes !== 'boolean') throw new Error(n + '(' + x + ') is not a boolean');
      }
      if (yes && start === null) start = x;
      if (!yes && start !== null) { out.push([start, x - 1]); start = null; }
    }
    ranges[n] = out;
  }
  const call = (n, v) => {
    if (!names.includes(n)) throw new Error('no check ' + n);
    const r = character[n](v);
    if (typeof r !== 'boolean') throw new Error(n + ' did not return a boolean');
    return r ? '1' : '0';
  };
  const special = cases.special.map(spec => {
    const v = build(spec);
    return names.map(n => call(n, v)).join('');
  });
  const calls = program => program.calls.map(([n, spec]) => call(n, build(spec))).join('');
  const plain = cases.assigned.map(calls);

  const result = {
    types: { exports: Object.keys(types) },
    symbol: {
      exports: Object.keys(symbol),
      codes: table(symbol.codes),
      constants: table(symbol.constants),
      types: table(symbol.types),
      values: table(symbol.values),
    },
    character: { exports: names, kinds, ranges, special, plain },
  };

  // The assignments come last, and each program puts back what it set.
  const assigned = cases.assigned.map(program => {
    const saved = {};
    for (const k of Object.keys(program.set)) {
      if (!Object.hasOwn(symbol.codes, k)) throw new Error('no code ' + k);
      saved[k] = symbol.codes[k];
      symbol.codes[k] = build(program.set[k]);
    }
    try {
      return calls(program);
    } finally {
      Object.assign(symbol.codes, saved);
    }
  });
  if (JSON.stringify(table(symbol.codes)) !== JSON.stringify(result.symbol.codes)) throw new Error('the codes were not put back');

  return { build: entry['micromark-util-character'], result, assigned };
}

if (mode === '--child') {
  process.stdout.write(JSON.stringify(run()));
} else {
  const [byDefault, development] = [['default', [], 'index.js'], ['development', ['--conditions=development'], 'dev/index.js']].map(
    ([condition, flags, want]) => {
      const r = spawnSync(process.execPath, [...flags, __filename, root, path.resolve(casesPath), '--child'],
        { encoding: 'utf8', maxBuffer: 1 << 28 });
      if (r.status !== 0) throw new Error(condition + ' run failed:\n' + r.stderr);
      const out = JSON.parse(r.stdout);
      if (out.build !== want) throw new Error(condition + ' loaded ' + out.build + ', not ' + want);
      return out;
    });
  if (JSON.stringify(byDefault.result) !== JSON.stringify(development.result)) {
    throw new Error('the default and development builds disagree');
  }
  const { types, symbol, character } = byDefault.result;
  process.stdout.write(JSON.stringify({
    recordedWith: { node: process.version, unicode: process.versions.unicode },
    packages: PACKAGES,
    conditions: ['default', 'development'],
    types,
    symbol,
    character: { ...character, assigned: { default: byDefault.assigned, development: development.assigned } },
  }) + '\n');
}
