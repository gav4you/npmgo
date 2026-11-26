// Runs the ORIGINAL micromark-util-encode 2.0.1, micromark-util-html-tag-name 2.0.1, micromark-util-normalize-identifier
// 2.0.1, micromark-util-decode-numeric-character-reference 2.0.2, micromark-util-decode-string 2.0.1,
// micromark-util-sanitize-uri 2.0.1 and micromark-util-classify-character 2.0.1 against
// parity/micromark-util/cases.json and prints what they do, as JSON.
//
// Run: node parity/oracle_micromark_util.cjs <root> parity/micromark-util/cases.json > parity/micromark-util/expected.json
//
// <root> holds a node_modules layout of the original tarballs: the seven, and the packages they import,
// micromark-util-symbol 2.0.1, micromark-util-character 2.1.1, decode-named-character-reference 1.3.0 and
// character-entities 2.0.2. Treat the tarballs as untrusted data: extract each into its own new, empty directory and run
// nothing from them except through this oracle:
//   for p in micromark-util-encode-2.0.1 micromark-util-html-tag-name-2.0.1 micromark-util-normalize-identifier-2.0.1 \
//       micromark-util-decode-numeric-character-reference-2.0.2 micromark-util-decode-string-2.0.1 \
//       micromark-util-sanitize-uri-2.0.1 micromark-util-classify-character-2.0.1 micromark-util-symbol-2.0.1 \
//       micromark-util-character-2.1.1 decode-named-character-reference-1.3.0 character-entities-2.0.2; do
//     mkdir -p <root>/node_modules/${p%-*} && tar -xzf $p.tgz --strip-components=1 -C <root>/node_modules/${p%-*}
//   done
// (GNU tar on Windows needs --force-local for paths like C:/...). The packages are ES modules, loaded by name from
// <root> (require of an ES module, as Node v22.12 and later allow), so their "exports" maps apply as they would in an
// application. Five of the seven, and micromark-util-character, have a "development" export condition (dev/index.js,
// which reads micromark-util-symbol's tables when it runs) beside their default one (index.js, with the values
// inlined); encode and html-tag-name have one build. This script runs itself twice, once under each condition, in
// child processes started without NODE_OPTIONS (which could add a condition); checks that each run loaded every
// package at its version from <root> and the build it should; fails unless both runs give the same results; and
// prints them once.
//
// The builds differ in one thing, which is recorded for each of them ("assigned"): the development builds read
// micromark-util-symbol's codes, constants and values when they run, so a program that assigns to those tables changes
// what they return, and the default builds do not. Each program of the cases' "assigned" sets some entries, makes its
// calls and puts the entries back; "plain" is what the same calls return without the assignments (the same under both
// conditions).
//
// Recorded:
//   - each module's exports, with typeof, and htmlBlockNames and htmlRawNames;
//   - encode, normalizeIdentifier, decodeString, normalizeUri and sanitizeUri on the cases' strings and on seeded
//     pseudo-random strings made of tokens chosen for each function (listed with their inputs); sanitizeUri without a
//     protocol, and with a protocol object whose test records its argument and answers true, or false (the result and
//     the arguments test was called with);
//   - normalizeIdentifier of every code point but the surrogates, as the list of those whose result is not the
//     character itself;
//   - decodeNumericCharacterReference of every integer from 0 to sweepMax written in base 10 and in base 16, as the
//     ranges of integers whose result is not String.fromCodePoint (each such result is checked to be U+FFFD), and of
//     the cases' values and bases;
//   - decodeString of "&name;" for every name of character-entities (the names whose result is not their characters;
//     none) and of a backslash before every ASCII character;
//   - classifyCharacter of every integer of the cases' domain, as the ranges of whitespace and of punctuation, and of
//     the cases' special values;
//   - the cases' programs that change character-entities' table and call decodeString;
//   - for each call, what it returns ({"r": value}, with null for undefined) or the name and message of what it throws
//     ({"t": [name, message]}).
//
// Recorded with Node v25.9.0 on win32-x64. normalizeIdentifier's case mappings, classifyCharacter's whitespace and
// punctuation and the white space that parseInt skips depend on the Unicode tables of the Node version (recorded with
// the output); nothing in the recording depends on the machine.
'use strict';
const fs = require('fs');
const path = require('path');
const { createRequire } = require('module');
const { spawnSync } = require('child_process');

const PACKAGES = {
  'micromark-util-encode': ['2.0.1', 'index.js', 'index.js'],
  'micromark-util-html-tag-name': ['2.0.1', 'index.js', 'index.js'],
  'micromark-util-normalize-identifier': ['2.0.1', 'index.js', 'dev/index.js'],
  'micromark-util-decode-numeric-character-reference': ['2.0.2', 'index.js', 'dev/index.js'],
  'micromark-util-decode-string': ['2.0.1', 'index.js', 'dev/index.js'],
  'micromark-util-sanitize-uri': ['2.0.1', 'index.js', 'dev/index.js'],
  'micromark-util-classify-character': ['2.0.1', 'index.js', 'dev/index.js'],
  'micromark-util-symbol': ['2.0.1', 'lib/default.js', 'lib/default.js'],
  'micromark-util-character': ['2.1.1', 'index.js', 'dev/index.js'],
  'decode-named-character-reference': ['1.3.0', 'index.js', 'index.js'],
  'character-entities': ['2.0.2', 'index.js', 'index.js'],
};
const SWEEP_MAX = 0x10ffff + 16;

const [rootArg, casesPath, mode] = process.argv.slice(2);
const root = path.resolve(rootArg);
const cases = JSON.parse(fs.readFileSync(path.resolve(casesPath), 'utf8'));

function num(spec) {
  if (spec === null || typeof spec === 'number') return spec;
  if (spec && spec.$ === 'num') {
    const n = Number(spec.v);
    if (String(n) !== spec.v && !(spec.v === '-0' && Object.is(n, -0))) throw new Error('bad number ' + spec.v);
    return n;
  }
  throw new Error('unknown value spec ' + JSON.stringify(spec));
}

function wellFormed(s) {
  if (typeof s !== 'string' || !s.isWellFormed()) throw new Error('not a well-formed string: ' + JSON.stringify(s));
  return s;
}

// outcome is what f() returns ({r: value}, null for undefined) or throws ({t: [name, message]}).
function outcome(f) {
  let r;
  try {
    r = f();
  } catch (e) {
    if (!(e instanceof Error)) throw e;
    return { t: [e.name, e.message] };
  }
  if (r === undefined) return { r: null };
  if (typeof r === 'string') wellFormed(r);
  else if (typeof r !== 'number' || !Number.isFinite(r) || Object.is(r, -0)) throw new Error('unexpected result ' + String(r));
  return { r };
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

// randomStrings makes n strings of 0 to 12 tokens each.
function randomStrings(seed, tokens, n) {
  const r = rng(seed);
  const out = [];
  for (let i = 0; i < n; i++) {
    let s = '';
    const k = Math.floor(r() * 13);
    for (let j = 0; j < k; j++) s += tokens[Math.floor(r() * tokens.length)];
    out.push(wellFormed(s));
  }
  return out;
}

const TOKENS = {
  encode: ['"', '&', '<', '>', 'a', 'B', ' ', ';', '#', 'é', '😀', '\u0000', '\n', '&amp;', "'"],
  normalizeIdentifier: ['\t', '\n', '\r', ' ', ' ', 'a', 'B', 'ß', 'İ', 'ı', 'i', 'I', 'Σ', 'σ', 'ς', 'ϴ', 'θ', 'ẞ', 'ﬀ',
    'ŉ', 'ǰ', 'ΐ', 'ᾳ', 'ᾼ', 'Ω', 'K', 'Å', 'ſ', '𐐀', '𐐨', 'Ǆ', 'ǅ', 'ǆ', '\u00a0', '\u2003', '1', '-', 'ა', 'Ა', 'Ꭰ',
    'ꭰ', '\u0307', '\u0345', 'Α', '\u0301', 'é', 'É'],
  decodeString: ['\\', '\\', '&', '&', '#', 'x', 'X', ';', ';', '0', '1', '9', 'a', 'f', 'F', 'g', 'amp', 'lt', 'AMP',
    'copy', 'nbsp', 'CounterClockwiseContourIntegral', '!', '*', 'é', ' ', '&#', '&#x', '\n', '😀', '_'],
  uri: ['%', '%', '%2', '%20', '%zz', '%é', 'a', 'Z', '0', ':', ':', '/', '?', '#', ' ', '"', '<', '>', '&', '\\', '^',
    '`', '{', '|', '}', '[', ']', '\u0000', '\u007f', 'é', '\u0080', '\ufffd', '😀', 'http', 'javascript', 'mailto',
    '~', '_', '=', '!', '$', "'", '(', ')', '*', '+', ',', ';', '@', '\uffff'],
};

function run() {
  const req = createRequire(path.join(root, 'package.json'));
  const entry = {};
  for (const [name, [want]] of Object.entries(PACKAGES)) {
    const dir = path.join(root, 'node_modules', name);
    const found = JSON.parse(fs.readFileSync(path.join(dir, 'package.json'), 'utf8')).version;
    if (found !== want) throw new Error('expected ' + name + ' ' + want + ', found ' + found);
    entry[name] = path.relative(dir, req.resolve(name)).split(path.sep).join('/');
    if (path.isAbsolute(entry[name]) || entry[name].startsWith('..')) throw new Error(name + ' was not loaded from ' + dir);
  }
  const m = {};
  for (const name of Object.keys(PACKAGES)) m[name] = req(name);
  const { encode } = m['micromark-util-encode'];
  const { htmlBlockNames, htmlRawNames } = m['micromark-util-html-tag-name'];
  const { normalizeIdentifier } = m['micromark-util-normalize-identifier'];
  const { decodeNumericCharacterReference } = m['micromark-util-decode-numeric-character-reference'];
  const { decodeString } = m['micromark-util-decode-string'];
  const { normalizeUri, sanitizeUri } = m['micromark-util-sanitize-uri'];
  const { classifyCharacter } = m['micromark-util-classify-character'];
  const { codes, constants, values } = m['micromark-util-symbol'];
  const { characterEntities } = m['character-entities'];
  const FUNCTIONS = { encode, normalizeIdentifier, decodeNumericCharacterReference, decodeString, normalizeUri, sanitizeUri, classifyCharacter };

  const exports = {};
  for (const name of Object.keys(PACKAGES).slice(0, 7)) {
    exports[name] = Object.keys(m[name]).map(k => [k, typeof m[name][k]]);
  }

  const strings = (list, seed, tokens, n) => [...list.map(wellFormed), ...randomStrings(seed, tokens, n)];
  const pairs = (list, f) => list.map(s => [s, outcome(() => f(s))]);

  // normalizeIdentifier of every code point.
  const codePoints = [];
  for (let cp = 0; cp <= 0x10ffff; cp++) {
    if (cp >= 0xd800 && cp <= 0xdfff) continue;
    const ch = String.fromCodePoint(cp);
    const out = normalizeIdentifier(ch);
    if (out !== ch) codePoints.push([cp, wellFormed(out)]);
  }

  // decodeNumericCharacterReference of every integer in base 10 and 16.
  const sweep = { max: SWEEP_MAX };
  for (const base of [10, 16]) {
    const ranges = [];
    let start = -1;
    for (let code = 0; code <= SWEEP_MAX + 1; code++) {
      let replaced = false;
      if (code <= SWEEP_MAX) {
        const out = decodeNumericCharacterReference(code.toString(base), base);
        const plain = code <= 0x10ffff ? String.fromCodePoint(code) : null;
        if (out !== plain) {
          if (out !== '\ufffd') throw new Error('decodeNumericCharacterReference(' + code + ') is neither the character nor U+FFFD');
          replaced = true;
        }
      }
      if (replaced && start < 0) start = code;
      if (!replaced && start >= 0) { ranges.push([start, code - 1]); start = -1; }
    }
    sweep[base] = ranges;
  }

  // decodeString of every entity name, and of escapes.
  const names = Object.keys(characterEntities);
  const nameExceptions = names.filter(n => decodeString('&' + n + ';') !== characterEntities[n]);
  const escapes = [];
  for (let c = 0; c < 128; c++) escapes.push(wellFormed(decodeString('\\' + String.fromCharCode(c))));

  // classifyCharacter of every integer of the domain.
  const [lo, hi] = cases.classify.domain;
  const classes = { whitespace: [], punctuation: [] };
  {
    let run = null; // [start, kind]
    for (let x = lo; x <= hi; x++) {
      let kind = null;
      if (x < hi) {
        const g = classifyCharacter(x);
        if (g === 1) kind = 'whitespace';
        else if (g === 2) kind = 'punctuation';
        else if (g !== undefined) throw new Error('classifyCharacter(' + x + ') is ' + g);
      }
      if (run && run[1] !== kind) { classes[run[1]].push([run[0], x - 1]); run = null; }
      if (kind && !run) run = [x, kind];
    }
  }

  // sanitizeUri with protocol objects that record their calls.
  const uri = strings(cases.uri, 4, TOKENS.uri, 3000).map(s => {
    const withProtocol = answer => {
      const calls = [];
      const protocol = { test(v) { calls.push(wellFormed(v)); return answer; } };
      return [outcome(() => sanitizeUri(s, protocol)), calls];
    };
    return [s, outcome(() => normalizeUri(s)), outcome(() => sanitizeUri(s)), withProtocol(true), withProtocol(false)];
  });
  const nullish = [
    outcome(() => sanitizeUri(null)), outcome(() => sanitizeUri(undefined)),
    outcome(() => sanitizeUri(null, { test() { throw new Error('called'); } })),
  ];

  // Programs that change character-entities' table.
  const own = Object.prototype.hasOwnProperty;
  const entriesBefore = JSON.stringify(Object.entries(characterEntities).sort(([a], [b]) => (a < b ? -1 : a > b ? 1 : 0)));
  const entityPrograms = cases.entityPrograms.map(program => {
    const saved = [];
    const keys = [...Object.keys(program.set || {}), ...(program.delete || [])];
    for (const k of keys) saved.push([k, own.call(characterEntities, k), characterEntities[k]]);
    try {
      for (const [k, v] of Object.entries(program.set || {})) characterEntities[k] = v;
      for (const k of program.delete || []) delete characterEntities[k];
      return program.calls.map(s => outcome(() => decodeString(s)));
    } finally {
      for (const [k, had, v] of saved) {
        if (had) characterEntities[k] = v;
        else delete characterEntities[k];
      }
    }
  });
  // A name deleted and put back comes last in the key order, which no lookup sees; the entries must be the same.
  const entries = () => JSON.stringify(Object.entries(characterEntities).sort(([a], [b]) => (a < b ? -1 : a > b ? 1 : 0)));
  if (entries() !== entriesBefore) throw new Error('the entities were not put back');

  const call = ([name, ...args]) => {
    const f = FUNCTIONS[name];
    if (!f) throw new Error('no function ' + name);
    return outcome(() => f(...args.map(a => (typeof a === 'string' ? a : num(a)))));
  };
  const plain = cases.assigned.map(program => program.calls.map(call));

  const result = {
    recordedWith: { node: process.version, icu: process.versions.icu, unicode: process.versions.unicode },
    exports,
    htmlBlockNames,
    htmlRawNames,
    encode: pairs(strings(cases.encode, 1, TOKENS.encode, 3000), encode),
    normalizeIdentifier: pairs(strings(cases.normalizeIdentifier, 2, TOKENS.normalizeIdentifier, 3000), normalizeIdentifier),
    normalizeIdentifierCodePoints: codePoints,
    decodeNumeric: cases.decodeNumeric.map(([v, b]) => [v, b, outcome(() => decodeNumericCharacterReference(v, num(b)))]),
    decodeNumericSweep: sweep,
    decodeString: pairs(strings(cases.decodeString, 3, TOKENS.decodeString, 3000), decodeString),
    decodeStringNames: { count: names.length, exceptions: nameExceptions },
    decodeStringEscapes: escapes,
    uri,
    uriNullish: nullish,
    classify: { domain: [lo, hi], ...classes, special: cases.classify.special.map(spec => outcome(() => classifyCharacter(num(spec)))) },
    entityPrograms,
    plain,
  };

  // The assignments come last, and each program puts back what it set.
  const tables = { codes, constants, values };
  const snapshot = () => JSON.stringify(Object.entries(tables).map(([k, t]) => [k, Object.entries(t)]));
  const before = snapshot();
  const assigned = cases.assigned.map(program => {
    const saved = [];
    try {
      for (const [table, entries] of Object.entries(program.set)) {
        const t = tables[table];
        if (!t) throw new Error('no table ' + table);
        for (const [k, v] of Object.entries(entries)) {
          if (!own.call(t, k)) throw new Error('no ' + table + '.' + k);
          saved.push([t, k, t[k]]);
          t[k] = typeof v === 'string' ? v : num(v);
        }
      }
      return program.calls.map(call);
    } finally {
      for (const [t, k, v] of saved.reverse()) t[k] = v;
    }
  });
  if (snapshot() !== before) throw new Error('the tables were not put back');

  return { entry, result, assigned };
}

// emit prints value as JSON with each item of a top-level array (or of an array one level below) on its own line.
function emit(value) {
  const lines = ['{'];
  const keys = Object.keys(value);
  keys.forEach((k, i) => {
    const v = value[k];
    const comma = i < keys.length - 1 ? ',' : '';
    if (Array.isArray(v) && v.length > 0) {
      lines.push(' ' + JSON.stringify(k) + ': [');
      v.forEach((item, j) => lines.push('  ' + JSON.stringify(item) + (j < v.length - 1 ? ',' : '')));
      lines.push(' ]' + comma);
    } else if (v && typeof v === 'object' && !Array.isArray(v)) {
      const sub = Object.keys(v);
      lines.push(' ' + JSON.stringify(k) + ': {');
      sub.forEach((s, j) => {
        const w = v[s];
        const c = j < sub.length - 1 ? ',' : '';
        if (Array.isArray(w) && w.length > 0) {
          lines.push('  ' + JSON.stringify(s) + ': [');
          w.forEach((item, n) => lines.push('   ' + JSON.stringify(item) + (n < w.length - 1 ? ',' : '')));
          lines.push('  ]' + c);
        } else {
          lines.push('  ' + JSON.stringify(s) + ': ' + JSON.stringify(w) + c);
        }
      });
      lines.push(' }' + comma);
    } else {
      lines.push(' ' + JSON.stringify(k) + ': ' + JSON.stringify(v) + comma);
    }
  });
  lines.push('}');
  return lines.join('\n') + '\n';
}

if (mode === '--child') {
  process.stdout.write(JSON.stringify(run()));
} else {
  // The children run without NODE_OPTIONS, which could add a condition or change what they load.
  const env = Object.assign({}, process.env);
  for (const name of Object.keys(env)) if (name.toUpperCase() === 'NODE_OPTIONS') delete env[name];
  const runs = [['default', [], 1], ['development', ['--conditions=development'], 2]].map(([condition, flags, column]) => {
    const r = spawnSync(process.execPath, [...flags, __filename, root, path.resolve(casesPath), '--child'],
      { encoding: 'utf8', maxBuffer: 1 << 28, env });
    if (r.status !== 0) throw new Error(condition + ' run failed: ' + r.stderr);
    const out = JSON.parse(r.stdout);
    for (const [name, want] of Object.entries(PACKAGES)) {
      if (out.entry[name] !== want[column]) throw new Error(condition + ' run loaded ' + name + '/' + out.entry[name] + ', want ' + want[column]);
    }
    return out;
  });
  const [byDefault, development] = runs;
  if (JSON.stringify(byDefault.result) !== JSON.stringify(development.result)) {
    throw new Error('the default and development builds disagree outside the assignments');
  }
  const versions = {};
  for (const [name, [version]] of Object.entries(PACKAGES)) versions[name] = version;
  process.stdout.write(emit({
    packages: versions,
    ...byDefault.result,
    assigned: { default: byDefault.assigned, development: development.assigned },
  }));
}
