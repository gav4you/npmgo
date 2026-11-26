// Runs the ORIGINAL dequal 2.0.3 (both entry points, "dequal" and "dequal/lite") and devlop 1.1.0 against
// parity/devlop/cases.json and prints what they do, as JSON.
//
// Run: node parity/oracle_devlop.cjs <root> parity/devlop/cases.json > parity/devlop/expected.json
//
// <root> holds a node_modules layout of the original tarballs. Treat the tarballs as untrusted data: extract each into
// its own new, empty directory and run nothing from them except through this oracle:
//   for p in dequal-2.0.3 devlop-1.1.0; do
//     mkdir -p <root>/node_modules/${p%-*} && tar -xzf $p.tgz --strip-components=1 -C <root>/node_modules/${p%-*}
//   done
// (GNU tar on Windows needs --force-local for paths like C:/...). The packages are loaded by name from <root>, so their
// "exports" maps apply as they would in an application: dequal resolves to dist/index.js and dequal/lite to
// lite/index.js (their require builds), devlop (an ES module, loaded with require, as Node v22.12 and later allow) to
// lib/default.js, or to lib/development.js under --conditions=development. devlop's development build imports dequal
// itself, which resolves to the import build, dist/index.mjs: the script checks that the import builds are the code of
// the require builds but for the export statement.
//
// This script runs itself under each condition, checks the versions and the files each run loaded, and records:
//   - dequal and dequal/lite of every ordered pair of the cases' pool: t (true), f (false) or R (the RangeError of a
//     stack overflow, which a cyclic value causes). The two runs must agree (dequal has no conditions); they are
//     recorded once.
//   - devlop's ok, equal and unreachable with the cases' values and messages, under each condition: what each returns
//     or throws (an error's class, name, message and own enumerable keys; for an AssertionError also its code,
//     generated, operator, actual and expected, the last two as booleans or as "<actual>" / "<expected>" when they are
//     the arguments given).
//   - devlop's deprecate programs, each in a new process (devlop keeps the codes it has warned for in its module) under
//     each condition: what each call returns or throws, whether each wrapper is the function itself, and what the
//     process writes to standard error (not a terminal, so without colour), with every run of stack-frame lines
//     ("    at ...") replaced by one line "    at …" (keeping the " {" that util.inspect adds to the last one), so that
//     no path or line number is recorded.
//
// Recorded with Node v25.9.0 on win32-x64; nothing in the recording depends on the machine. The runs are child
// processes without NODE_OPTIONS and the colour variables (FORCE_COLOR, NO_COLOR, NODE_DISABLE_COLORS) of the
// environment, which would change what they load and write.
'use strict';
const fs = require('fs');
const path = require('path');
const { createRequire } = require('module');
const { spawnSync } = require('child_process');
const { builder } = require('./devlop_spec.cjs');

const PACKAGES = { dequal: '2.0.3', devlop: '1.1.0' };
const CONDITIONS = [['default', [], 'lib/default.js'], ['development', ['--conditions=development'], 'lib/development.js']];

const [rootArg, casesPath, mode, arg] = process.argv.slice(2);
if (!rootArg || !casesPath) throw new Error('usage: node parity/oracle_devlop.cjs <root> <cases.json>');
const root = path.resolve(rootArg);
const cases = JSON.parse(fs.readFileSync(path.resolve(casesPath), 'utf8'));
const req = createRequire(path.join(root, 'package.json'));

function load(devlopEntry) {
  const entry = {};
  for (const [name, want] of Object.entries(PACKAGES)) {
    const dir = path.join(root, 'node_modules', name);
    const found = JSON.parse(fs.readFileSync(path.join(dir, 'package.json'), 'utf8')).version;
    if (found !== want) throw new Error('expected ' + name + ' ' + want + ', found ' + found);
  }
  const rel = spec => {
    const name = spec.split('/')[0];
    const p = path.relative(path.join(root, 'node_modules', name), req.resolve(spec)).split(path.sep).join('/');
    if (path.isAbsolute(p) || p.startsWith('..')) throw new Error(spec + ' was not loaded from ' + root);
    return p;
  };
  entry.dequal = rel('dequal');
  entry['dequal/lite'] = rel('dequal/lite');
  entry.devlop = rel('devlop');
  if (entry.dequal !== 'dist/index.js' || entry['dequal/lite'] !== 'lite/index.js' || entry.devlop !== devlopEntry) {
    throw new Error('unexpected entry points ' + JSON.stringify(entry));
  }
  // devlop's development build imports dequal, which resolves to the import build (dist/index.mjs), not to the require
  // build that is recorded here: the two must be the same code but for how they export it.
  const code = file => fs.readFileSync(path.join(root, 'node_modules', 'dequal', file), 'utf8')
    .replace(/^export function dequal/m, 'function dequal').replace(/\s*exports\.dequal = dequal;\s*$/, '').trim();
  for (const dir of ['dist', 'lite']) {
    if (code(dir + '/index.mjs') !== code(dir + '/index.js')) {
      throw new Error('dequal: ' + dir + '/index.mjs is not the code of ' + dir + '/index.js');
    }
  }
  return { entry, dequal: req('dequal'), lite: req('dequal/lite'), devlop: req('devlop') };
}

function compare(f, a, b) {
  try {
    return f(a, b) ? 't' : 'f';
  } catch (e) {
    if (e instanceof RangeError && e.message === 'Maximum call stack size exceeded') return 'R';
    throw e;
  }
}

const NONE = spec => spec !== null && typeof spec === 'object' && spec.$ === 'none';

// What calling f did. With args, an AssertionError's actual and expected are given as "<actual>" or "<expected>" when
// they are the arguments (Object.is), and otherwise must be booleans.
function outcome(f, message, args) {
  try {
    const r = f();
    if (r !== undefined) throw new Error('returned ' + typeof r);
    return { returned: 'undefined' };
  } catch (e) {
    if (message !== undefined && e === message) return { threw: 'the message' };
    if (!(e instanceof Error)) throw e;
    const o = { threw: e.constructor.name, name: e.name, message: e.message, keys: Object.keys(e) };
    if (e.constructor.name === 'AssertionError') {
      const which = v => {
        if (args && Object.is(v, args[0])) return '<actual>';
        if (args && Object.is(v, args[1])) return '<expected>';
        if (typeof v !== 'boolean') throw new Error('unexpected actual or expected');
        return v;
      };
      Object.assign(o, { code: e.code, generated: e.generated, operator: e.operator, actual: which(e.actual),
        expected: which(e.expected) });
    }
    return o;
  }
}

// One condition's run (in a child process): the dequal matrices and devlop's assertions.
function child(condition) {
  const [, , devlopEntry] = CONDITIONS.find(c => c[0] === condition);
  const { entry, dequal, lite, devlop } = load(devlopEntry);
  const build = builder();
  const pool = cases.pool.map(build);
  const matrix = f => pool.map(a => pool.map(b => compare(f, a, b)).join(''));
  const out = {
    entries: entry,
    exports: {
      dequal: Object.keys(dequal).map(k => [k, typeof dequal[k]]),
      'dequal/lite': Object.keys(lite).map(k => [k, typeof lite[k]]),
      devlop: Object.keys(devlop).map(k => [k, typeof devlop[k]]),
    },
    dequal: matrix(dequal.dequal),
    lite: matrix(lite.dequal),
  };
  const msgOf = spec => NONE(spec) ? undefined : build(spec);
  out.ok = cases.ok.values.map(v => cases.ok.messages.map(m => {
    const value = build(v), message = msgOf(m);
    return outcome(NONE(m) ? () => devlop.ok(value) : () => devlop.ok(value, message), message);
  }));
  out.equal = cases.equal.pairs.map(([a, b]) => cases.equal.messages.map(m => {
    const actual = build(a), expected = build(b), message = msgOf(m);
    return outcome(NONE(m) ? () => devlop.equal(actual, expected) : () => devlop.equal(actual, expected, message), message,
      [actual, expected]);
  }));
  out.unreachable = cases.unreachable.messages.map(m => {
    const message = msgOf(m);
    return outcome(NONE(m) ? () => devlop.unreachable() : () => devlop.unreachable(message), message);
  });
  return out;
}

// One deprecate program (in a child process of its own).
function program(condition, index) {
  const [, , devlopEntry] = CONDITIONS.find(c => c[0] === condition);
  const { devlop } = load(devlopEntry);
  const p = cases.deprecate[index];
  const fns = {
    g1: function g1(...args) { return ['g1', ...args]; },
    g2: function g2(...args) { return ['g2', ...args]; },
    nil: null,
  };
  const wrappers = p.wrappers.map(([id, message, ...code]) => {
    if (!(id in fns)) throw new Error('unknown function ' + id);
    return devlop.deprecate(fns[id], message, ...code);
  });
  const out = {
    same: wrappers.map((w, i) => w === fns[p.wrappers[i][0]]),
    calls: p.calls.map(([i, ...args]) => {
      try {
        return { returned: wrappers[i](...args) };
      } catch (e) {
        return { threw: e.constructor.name, name: e.name, message: e.message };
      }
    }),
  };
  return out;
}

// The text a deprecate program wrote to standard error, with each run of stack-frame lines made one line.
function normalizeStderr(text) {
  const out = [];
  let inFrames = false;
  for (const line of text.replace(/\r\n/g, '\n').split('\n')) {
    if (line.startsWith('    at ')) {
      const brace = line.endsWith(' {');
      if (!inFrames) out.push('    at \u2026' + (brace ? ' {' : ''));
      else if (brace) out[out.length - 1] = '    at \u2026 {';
      inFrames = true;
    } else {
      out.push(line);
      inFrames = false;
    }
  }
  return out.join('\n');
}

// The children run without the variables that change what they load or write: NODE_OPTIONS (which can add a
// condition, or change Error.stackTraceLimit) and the colour switches (FORCE_COLOR makes console.error colour the
// warning although standard error is not a terminal).
const childEnv = Object.assign({}, process.env);
for (const name of Object.keys(childEnv)) {
  if (['NODE_OPTIONS', 'FORCE_COLOR', 'NO_COLOR', 'NODE_DISABLE_COLORS'].includes(name.toUpperCase())) delete childEnv[name];
}

function spawn(flags, args) {
  const r = spawnSync(process.execPath, [...flags, __filename, root, path.resolve(casesPath), ...args],
    { encoding: 'utf8', maxBuffer: 1 << 28, env: childEnv });
  if (r.status !== 0) throw new Error('child ' + args.join(' ') + ' failed: ' + r.stderr);
  return r;
}

if (mode === '--child') {
  process.stdout.write(JSON.stringify(child(arg)));
} else if (mode === '--program') {
  const [condition, index] = arg.split(':');
  process.stdout.write(JSON.stringify(program(condition, Number(index))));
} else {
  const runs = {};
  for (const [condition, flags] of CONDITIONS) {
    const r = spawn(flags, ['--child', condition]);
    if (r.stderr !== '') throw new Error('unexpected output on standard error: ' + r.stderr);
    runs[condition] = JSON.parse(r.stdout);
    runs[condition].deprecate = cases.deprecate.map((_, i) => {
      const pr = spawn(flags, ['--program', condition + ':' + i]);
      return Object.assign(JSON.parse(pr.stdout), { stderr: normalizeStderr(pr.stderr) });
    });
  }
  const [a, b] = [runs.default, runs.development];
  for (const k of ['dequal', 'lite']) {
    if (JSON.stringify(a[k]) !== JSON.stringify(b[k])) throw new Error(k + ' differs between the conditions');
  }
  if (JSON.stringify(a.exports.dequal) !== JSON.stringify(b.exports.dequal)) throw new Error('dequal exports differ');
  const out = {
    recordedWith: { node: process.version },
    packages: PACKAGES,
    conditions: CONDITIONS.map(c => c[0]),
    pool: cases.pool.length,
    dequal: a.dequal,
    lite: a.lite,
  };
  for (const [condition] of CONDITIONS) {
    const r = runs[condition];
    out[condition] = { entries: r.entries, exports: r.exports, ok: r.ok, equal: r.equal, unreachable: r.unreachable,
      deprecate: r.deprecate };
  }
  process.stdout.write(JSON.stringify(out, null, 1) + '\n');
}
