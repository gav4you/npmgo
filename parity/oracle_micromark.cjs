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
// <root> (require of an ES module, as Node v22.12 and later allow), so their "exports" maps apply as they would in an
// application. micromark-util-character has a "development" export condition (dev/index.js, which imports
// micromark-util-symbol) beside its default one (index.js, with the numbers inlined). This script runs itself twice,
// once under each condition, checks that each run loaded the build it should, and fails unless both runs give the
// same results; it then prints them once.
//
// Recorded with Node v25.9.0 (Unicode 17.0) on win32-x64. The results of unicodePunctuation and unicodeWhitespace
// depend on the Unicode tables of the Node version; nothing in the recording depends on the machine.
'use strict';
const path = require('path');
const { createRequire } = require('module');
const { spawnSync } = require('child_process');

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
  const types = req('micromark-util-types');
  const symbol = req('micromark-util-symbol');
  const character = req('micromark-util-character');
  const build_ = path.relative(path.join(root, 'node_modules', 'micromark-util-character'),
    req.resolve('micromark-util-character')).split(path.sep).join('/');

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
  const special = cases.special.map(spec => {
    const v = build(spec);
    return names.map(n => {
      const r = character[n](v);
      if (typeof r !== 'boolean') throw new Error(n + ' did not return a boolean');
      return r ? '1' : '0';
    }).join('');
  });

  return {
    build: build_,
    result: {
      types: { exports: Object.keys(types) },
      symbol: {
        exports: Object.keys(symbol),
        codes: table(symbol.codes),
        constants: table(symbol.constants),
        types: table(symbol.types),
        values: table(symbol.values),
      },
      character: { exports: names, kinds, ranges, special },
    },
  };
}

if (mode === '--child') {
  process.stdout.write(JSON.stringify(run()));
} else {
  const runs = [['default', [], 'index.js'], ['development', ['--conditions=development'], 'dev/index.js']].map(
    ([condition, flags, want]) => {
      const r = spawnSync(process.execPath, [...flags, __filename, root, path.resolve(casesPath), '--child'],
        { encoding: 'utf8', maxBuffer: 1 << 28 });
      if (r.status !== 0) throw new Error(condition + ' run failed:\n' + r.stderr);
      const out = JSON.parse(r.stdout);
      if (out.build !== want) throw new Error(condition + ' loaded ' + out.build + ', not ' + want);
      return JSON.stringify(out.result);
    });
  if (runs[0] !== runs[1]) throw new Error('the default and development builds disagree');
  const result = JSON.parse(runs[0]);
  process.stdout.write(JSON.stringify({
    recordedWith: { node: process.version, unicode: process.versions.unicode },
    conditions: ['default', 'development'],
    ...result,
  }) + '\n');
}
