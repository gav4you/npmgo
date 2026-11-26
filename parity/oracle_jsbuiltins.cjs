// Records what the JavaScript built-ins that internal/jsvalue/builtins.go models do in Node itself (no package is
// loaded), for internal/jsvalue/builtins_parity_test.go.
//
// Run: node parity/oracle_jsbuiltins.cjs > parity/jsvalue/builtins.json
//
// Recorded:
//   - views: new DataView(buffer, offset[, length]) and new <TypedArray>(buffer, offset[, length]) for every typed-array
//     kind over a grid of buffer lengths, offsets and lengths (2^53-1, the largest index, among them): the view's
//     byteOffset, byteLength and length, or the RangeError's message. Each distinct outcome is listed once
//     ("outcomes"); results[kind][buffer][offset] holds the outcome's index for each length, space-separated.
//   - getInt8: DataView.prototype.getInt8 at every index from -2 to byteLength+1 of a few views.
//   - float16: the number each of the 65,536 binary16 bit patterns reads as: the SHA-256 of their float64 bytes
//     (big-endian, every NaN as 7ff8000000000000), and every 251st pattern with its float64 bits in hex ("NaN" for NaN).
//   - elements: for every kind, the elements read from seeded pseudo-random bytes (numbers as the hex of their float64
//     bits or "NaN", BigInts in decimal), and what reading outside the array gives.
//   - dates: new Date(t).getTime() for a list of numbers, both as the hex of their float64 bits (or "NaN").
//   - strings: String(value) for Maps, Sets, ArrayBuffers, DataViews and typed arrays, given as value specs in the
//     format of parity/devlop/cases.json.
//   - collections: seeded pseudo-random programs of Map and Set operations over keys that include NaN, -0, BigInts,
//     symbols, objects and functions (value specs; "shared" is built first): every operation with its result and the
//     size after it, and the final order (each key as the index of the key spec it is, by Object.is).
//
// Recorded with Node v25.9.0 on win32-x64; nothing in the recording depends on the machine (typed arrays read
// little-endian on every platform Node runs on; the script fails on a big-endian one).
'use strict';
const crypto = require('crypto');
const { builder } = require('./devlop_spec.cjs');

if (new Uint8Array(new Uint16Array([1]).buffer)[0] !== 1) throw new Error('this platform is big-endian');

const bits = x => {
  if (Number.isNaN(x)) return 'NaN';
  const b = Buffer.alloc(8);
  b.writeDoubleBE(x);
  return b.toString('hex');
};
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

const KINDS = ['Int8Array', 'Uint8Array', 'Uint8ClampedArray', 'Int16Array', 'Uint16Array', 'Int32Array', 'Uint32Array',
  'Float16Array', 'Float32Array', 'Float64Array', 'BigInt64Array', 'BigUint64Array'];
for (const k of KINDS) if (typeof globalThis[k] !== 'function') throw new Error('this Node has no ' + k);

// views
const buffers = [0, 1, 3, 4, 8, 9, 16, 17];
const offsets = [-1, 0, 1, 2, 3, 4, 8, 9, 16, 17, 18, 2 ** 53 - 1];
const lengths = [null, -1, 0, 1, 2, 3, 4, 8, 9, 17, 2 ** 53 - 1];
const outcomes = [];
const outcomeIndex = new Map();
const results = {};
for (const kind of ['DataView', ...KINDS]) {
  const C = globalThis[kind];
  results[kind] = buffers.map(n => offsets.map(off => lengths.map(len => {
    let outcome;
    try {
      const v = len === null ? new C(new ArrayBuffer(n), off) : new C(new ArrayBuffer(n), off, len);
      outcome = 'byteOffset=' + v.byteOffset + ' byteLength=' + v.byteLength + (kind === 'DataView' ? '' : ' length=' + v.length);
    } catch (e) {
      if (!(e instanceof RangeError)) throw e;
      outcome = 'RangeError: ' + e.message;
    }
    if (!outcomeIndex.has(outcome)) {
      outcomeIndex.set(outcome, outcomes.length);
      outcomes.push(outcome);
    }
    return outcomeIndex.get(outcome);
  }).join(' ')));
}

// getInt8
const getInt8 = [[[0, 1, 127, 128, 255, 200], 0, null], [[9, 255, 128, 3, 9], 1, 3], [[], 0, null], [[5], 1, 0]].map(([bytes, off, len]) => {
  const buffer = new Uint8Array(bytes).buffer;
  const v = len === null ? new DataView(buffer, off) : new DataView(buffer, off, len);
  const calls = [];
  for (let i = -2; i <= v.byteLength + 1; i++) {
    try {
      calls.push([i, v.getInt8(i)]);
    } catch (e) {
      if (!(e instanceof RangeError)) throw e;
      calls.push([i, 'RangeError: ' + e.message]);
    }
  }
  return { bytes, off, len, calls };
});

// float16
const f16 = new Float16Array(1), u16 = new Uint16Array(f16.buffer);
const hash = crypto.createHash('sha256');
const samples = [];
for (let h = 0; h < 65536; h++) {
  u16[0] = h;
  const b = Buffer.alloc(8);
  b.writeDoubleBE(f16[0]);
  hash.update(Number.isNaN(f16[0]) ? Buffer.from('7ff8000000000000', 'hex') : b);
  if (h % 251 === 0 || h === 65535) samples.push([h, bits(f16[0])]);
}
const float16 = { sha256: hash.digest('hex'), samples };

// elements
const rand = rng(20261125);
const special = [0, 1, 2, 127, 128, 129, 254, 255, 0x7c, 0x7e, 0x7f, 0xf0, 0xf8, 0xfc, 0x3c, 0x3f, 0x40, 0x80, 0xc0];
const elements = KINDS.map(kind => {
  const C = globalThis[kind];
  const bytes = [];
  for (let i = 0; i < C.BYTES_PER_ELEMENT * 40; i++) {
    bytes.push(rand() < 0.6 ? special[Math.floor(rand() * special.length)] : Math.floor(rand() * 256));
  }
  const a = new C(new Uint8Array(bytes).buffer);
  return {
    kind, bytes, values: Array.from(a, v => (typeof v === 'bigint' ? String(v) : bits(v))),
    outside: [String(a[-1]), String(a[a.length]), String(a[a.length + 5])],
  };
});

// dates
const dateInputs = [0, -0, 1, -1, 1.7, -1.7, 0.5, -0.5, 0.9999999999999999, -0.9999999999999999, 5e-324, -5e-324, 8.64e15, -8.64e15,
  8.64e15 + 1, -8.64e15 - 1, 8.64e15 - 1, 8639999999999999.5, 2 ** 53, -(2 ** 53), 2 ** 52 + 0.5, 4503599627370495.5,
  -4503599627370495.5, 1e21, -1e21, 1.7976931348623157e308, Infinity, -Infinity, NaN, 1700000000000.75, -62198755200000.5];
const dr = rng(7);
for (let i = 0; i < 40; i++) dateInputs.push((dr() < 0.5 ? -1 : 1) * 10 ** (dr() * 18 - 1) * (dr() < 0.3 ? 1 : dr()));
const dates = dateInputs.map(t => [bits(t), bits(new Date(t).getTime())]);

// strings
const ta = (kind, bytes, off, len) => (len === undefined ? { $: 'ta', kind, bytes, off: off || 0 } : { $: 'ta', kind, bytes, off, len });
const stringSpecs = [
  { $: 'map', entries: [] }, { $: 'map', entries: [[1, 'a']] }, { $: 'set', items: [] }, { $: 'set', items: [1, 2] },
  { $: 'buf', bytes: [] }, { $: 'buf', bytes: [1, 2] }, { $: 'dv', bytes: [1, 2], off: 0 }, { $: 'dv', bytes: [1, 2], off: 1, len: 0 },
  ta('Uint8Array', []), ta('Uint8Array', [7]), ta('Uint8Array', [1, 2, 255]), ta('Int8Array', [1, 2, 255, 128]),
  ta('Uint8ClampedArray', [0, 255]), ta('Int16Array', [1, 0, 255, 255, 0, 128]), ta('Uint16Array', [1, 0, 255, 255, 0, 128]),
  ta('Int32Array', [1, 0, 0, 128, 255, 255, 255, 255]), ta('Uint32Array', [1, 0, 0, 128, 255, 255, 255, 255]),
  ta('Float16Array', [0, 60, 0, 128, 1, 124, 0, 124, 0, 252, 1, 0, 255, 123]),
  ta('Float32Array', [0, 0, 192, 63, 0, 0, 0, 128, 0, 0, 192, 127, 0, 0, 128, 127, 1, 0, 0, 0, 255, 255, 127, 127, 205, 204, 204, 61]),
  ta('Float64Array', [0, 0, 0, 0, 0, 0, 248, 127, 0, 0, 0, 0, 0, 0, 0, 128, 0, 0, 0, 0, 0, 0, 240, 127, 1, 0, 0, 0, 0, 0, 0, 0,
    255, 255, 255, 255, 255, 255, 239, 127, 154, 153, 153, 153, 153, 153, 185, 63, 0, 0, 0, 0, 0, 0, 64, 67, 64, 222, 31, 222, 149, 51, 177, 68]),
  ta('BigInt64Array', [1, 0, 0, 0, 0, 0, 0, 128, 255, 255, 255, 255, 255, 255, 255, 255, 0, 0, 0, 0, 0, 0, 0, 0]),
  ta('BigUint64Array', [1, 0, 0, 0, 0, 0, 0, 128, 255, 255, 255, 255, 255, 255, 255, 255, 0, 0, 0, 0, 0, 0, 0, 0]),
  ta('Uint8Array', [9, 1, 2, 3, 9], 1, 3), ta('Float64Array', [0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 240, 63], 8),
  { $: 'arr', items: [1, { $: 'map', entries: [] }, { $: 'set', items: [] }, ta('Uint8Array', [1, 2]), { $: 'buf', bytes: [] }, null, { $: 'undef' }] },
  { $: 'arr', items: [ta('Uint8Array', []), ta('Float32Array', [0, 0, 192, 127]), { $: 'dv', bytes: [], off: 0 }] },
];
const sb = builder();
const strings = stringSpecs.map(spec => [spec, String(sb(spec))]);

// collections
const shared = [
  { $: 'obj', id: 'o1', props: [] }, { $: 'obj', id: 'o2', props: [] }, { $: 'arr', id: 'a1', items: [] }, { $: 'arr', id: 'a2', items: [] },
  { $: 'map', id: 'm1', entries: [] }, { $: 'set', id: 'd1', items: [] },
];
const keys = [
  { $: 'undef' }, null, true, false, 0, { $: 'num', v: '-0' }, 1, -1, 1.5, { $: 'num', v: 'NaN' }, { $: 'num', v: 'Infinity' },
  '', 'a', '1', '0', 'NaN', { $: 'big', v: '0' }, { $: 'big', v: '1' }, { $: 'big', v: '-1' }, { $: 'big', v: '18446744073709551616' },
  { $: 'sym', id: 's1' }, { $: 'sym', id: 's2' }, { $: 'fn', id: 'f1' }, { $: 'fn', id: 'f2' },
  { $: 'ref', id: 'o1' }, { $: 'ref', id: 'o2' }, { $: 'ref', id: 'a1' }, { $: 'ref', id: 'a2' }, { $: 'ref', id: 'm1' }, { $: 'ref', id: 'd1' },
];
const cr = rng(99);
const programs = [];
for (let p = 0; p < 60; p++) {
  const build = builder();
  shared.forEach(build);
  const values = keys.map(build);
  const kind = p % 2 === 0 ? 'map' : 'set';
  const c = kind === 'map' ? new Map() : new Set();
  const ops = [];
  const n = 5 + Math.floor(cr() * 50);
  for (let i = 0; i < n; i++) {
    const k = Math.floor(cr() * values.length);
    const r = cr();
    if (kind === 'map' && r < 0.45) { c.set(values[k], i); ops.push(['set', k, i, c.size]); }
    else if (kind === 'map' && r < 0.65) { const g = c.get(values[k]); ops.push(['get', k, g === undefined ? null : g, c.size]); }
    else if (kind === 'set' && r < 0.5) { c.add(values[k]); ops.push(['add', k, null, c.size]); }
    else if (r < 0.8) ops.push(['has', k, c.has(values[k]), c.size]);
    else ops.push(['delete', k, c.delete(values[k]), c.size]);
  }
  const indexOf = v => {
    const i = values.findIndex(k => Object.is(k, v));
    if (i < 0) throw new Error('a key that is none of the keys');
    return i;
  };
  programs.push({ kind, ops, order: kind === 'map' ? [...c].map(([k, v]) => [indexOf(k), v]) : [...c].map(v => [indexOf(v)]) });
}

const lines = [
  '{',
  ' "recordedWith": ' + JSON.stringify({ node: process.version }) + ',',
  ' "views": {',
  '  "kinds": ' + JSON.stringify(['DataView', ...KINDS]) + ',',
  '  "buffers": ' + JSON.stringify(buffers) + ',',
  '  "offsets": ' + JSON.stringify(offsets) + ',',
  '  "lengths": ' + JSON.stringify(lengths) + ',',
  '  "outcomes": [\n' + outcomes.map(o => '   ' + JSON.stringify(o)).join(',\n') + '\n  ],',
  '  "results": {\n' + Object.entries(results).map(([k, rows]) => '   ' + JSON.stringify(k) + ': [\n' +
    rows.map(r => '    ' + JSON.stringify(r)).join(',\n') + '\n   ]').join(',\n') + '\n  }',
  ' },',
  ' "getInt8": [\n' + getInt8.map(g => '  ' + JSON.stringify(g)).join(',\n') + '\n ],',
  ' "float16": {"sha256": ' + JSON.stringify(float16.sha256) + ', "samples": ' + JSON.stringify(float16.samples) + '},',
  ' "elements": [\n' + elements.map(e => '  ' + JSON.stringify(e)).join(',\n') + '\n ],',
  ' "dates": ' + JSON.stringify(dates) + ',',
  ' "strings": [\n' + strings.map(s => '  ' + JSON.stringify(s)).join(',\n') + '\n ],',
  ' "collections": {',
  '  "shared": ' + JSON.stringify(shared) + ',',
  '  "keys": ' + JSON.stringify(keys) + ',',
  '  "programs": [\n' + programs.map(p => '   ' + JSON.stringify(p)).join(',\n') + '\n  ]',
  ' }',
  '}',
];
process.stdout.write(lines.join('\n') + '\n');
