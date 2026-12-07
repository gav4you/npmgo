// Writes the parity cases of the small-utils-3 batch (parity/small-utils-3/cases.json), which
// parity/oracle_small_utils_3.cjs runs against the original packages and the Go parity tests against the ports. The
// case language is documented in internal/smallutils3spec/spec.go.
//
// Run: node tools/gen_small_utils_3_cases.cjs > parity/small-utils-3/cases.json
//
// The random cases come from a seeded generator, so the output is the same on every run.
'use strict';

// ---- specs -----------------------------------------------------------------------------------------------------------

const U = { $: 'undef' };
const num = v => ({ $: 'num', v: String(v) });
const big = v => ({ $: 'big', v: String(v) });
const sym = d => ({ $: 'sym', d });
const symx = (d, extra = {}) => ({ $: 'symx', d, ...extra });
const FN = { $: 'fn' };
const fnx = (extra = {}) => ({ $: 'fnx', ...extra });
const u8 = items => ({ $: 'u8', items });
const obj = (props, extra = {}) => ({ $: 'obj', props: Object.entries(props), ...extra });
const objp = (props, extra = {}) => ({ $: 'obj', props, ...extra });
const objx = (props, extra = {}) => ({ $: 'objx', props, ...extra });
const arr = (items, extra = {}) => ({ $: 'arr', items, ...extra });
const re = (source, flags = '') => ({ $: 're', source, flags });
const map = entries => ({ $: 'map', entries });
const set = items => ({ $: 'set', items });
const date = t => ({ $: 'date', t });
const err = m => ({ $: 'err', m });
const ref = id => ({ $: 'ref', id });
const host = (id, props) => ({ $: 'host', id, props });
const hostx = (id, props) => ({ $: 'hostx', id, props });
const ctor = n => ({ $: 'ctor', name: n });
const stream = kind => ({ $: 'stream', kind });
const ab = (items, extra = {}) => ({ $: 'ab', items, ...extra });
const view = (kind, buffer, offset, length, extra = {}) => ({ $: 'view', kind, buffer, offset, length, ...extra });

// VALUES are values of every kind, for the parameters that take anything.
const VALUES = [
  U, null, true, false, 0, num('-0'), 1, 1.5, -1, num('NaN'), num('Infinity'), '', 'a', 'a b', big(0), big(1),
  sym('s'), FN, u8([1, 2]), obj({}), obj({ a: 1 }), arr([]), arr([1, 'x']), re('a', 'g'), map([[1, 2]]), set([1]),
  date(0), err('e'),
];
// STRING_VALUES are VALUES without the ones whose string the model does not give: a function's (its source text) and a
// Date's (which depends on the machine's time zone).
const STRING_VALUES = VALUES.filter(v => v !== FN && !(v && v.$ === 'date'));

// seeded random numbers (mulberry32)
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
const pick = (r, list) => list[Math.floor(r() * list.length)];
const randomString = (r, alphabet, max) => {
  let s = '';
  const n = Math.floor(r() * (max + 1));
  for (let i = 0; i < n; i++) s += pick(r, alphabet);
  return s;
};

const calls = [];
const programs = [];
const call = (name, fn, args, extra = {}) => calls.push({ name, fn, args, ...extra });
const each = (fn, prefix, list, toArgs) => list.forEach((v, i) => call(prefix + ' ' + i, fn, toArgs(v)));

// ---- is-stream --------------------------------------------------------------------------------------------------------

const STREAM_KINDS = ['stream', 'readable', 'writable', 'duplex', 'transform', 'passthrough', 'writable ended',
  'readable destroyed', 'duplex not writable', 'duplex not readable'];
for (const fn of ['isStream', 'isStream.writable', 'isStream.readable', 'isStream.duplex', 'isStream.transform']) {
  each(fn, fn + ' value', VALUES, v => [v]);
  for (const kind of STREAM_KINDS) call(fn + ' ' + kind, fn, [stream(kind)]);
  call(fn + ' no argument', fn, []);
  call(fn + ' pipe only', fn, [obj({ pipe: FN })]);
  call(fn + ' pipe not a function', fn, [obj({ pipe: 1 })]);
  call(fn + ' function with pipe', fn, [fnx({ props: [['pipe', FN]] })]);
  call(fn + ' writable shape', fn, [obj({ pipe: FN, _write: FN, _writableState: obj({}) })]);
  call(fn + ' writable false', fn, [obj({ pipe: FN, writable: false, _write: FN, _writableState: obj({}) })]);
  call(fn + ' writable 0', fn, [obj({ pipe: FN, writable: 0, _write: FN, _writableState: obj({}) })]);
  call(fn + ' writable state null', fn, [obj({ pipe: FN, _write: FN, _writableState: null })]);
  call(fn + ' writable state a function', fn, [obj({ pipe: FN, _write: FN, _writableState: FN })]);
  call(fn + ' readable shape', fn, [obj({ pipe: FN, _read: FN, _readableState: obj({}) })]);
  call(fn + ' readable false', fn, [obj({ pipe: FN, readable: false, _read: FN, _readableState: obj({}) })]);
  call(fn + ' readable state an array', fn, [obj({ pipe: FN, _read: FN, _readableState: arr([]) })]);
  call(fn + ' duplex shape', fn, [obj({ pipe: FN, _write: FN, _writableState: obj({}), _read: FN, _readableState: obj({}) })]);
  call(fn + ' transform shape', fn, [obj({ pipe: FN, _write: FN, _writableState: obj({}), _read: FN, _readableState: obj({}), _transform: FN })]);
  call(fn + ' transform scripted', fn, [obj({ pipe: fnx(), _write: fnx(), _writableState: obj({}), _read: fnx(), _readableState: obj({}), _transform: fnx() })]);
  call(fn + ' host', fn, [host('h', [['pipe', FN], ['writable', true], ['_write', FN], ['_writableState', obj({})],
    ['readable', false], ['_read', FN], ['_readableState', obj({})], ['_transform', FN]])]);
}

// ---- sisteransi -------------------------------------------------------------------------------------------------------

const COUNT_VALUES = [U, null, true, false, 0, 1, 2, 3, 2.5, 2.999, num('-0'), -1, -0.5, 0.5, num('NaN'),
  num('Infinity'), num('-Infinity'), '', '2', '3x', ' 4 ', 'a', big(2), sym('s'), obj({}), arr([]), arr([2]),
  arr([1, 2]), 1e9, 2 ** 31];
const COORDS = [U, null, true, false, 0, 1, 5, -1, -5, 2.5, num('-0'), num('NaN'), num('Infinity'), num('-Infinity'),
  '', '3', 'a', ' 2 ', big(3), big(-3), big(0), sym('s'), obj({}), arr([]), arr([4]), u8([1])];
for (const fn of ['cursor.up', 'cursor.down', 'cursor.forward', 'cursor.backward', 'cursor.nextLine', 'cursor.prevLine',
  'scroll.up', 'scroll.down', 'erase.up', 'erase.down']) {
  call(fn + ' no argument', fn, []);
  each(fn, fn + ' count', COUNT_VALUES, v => [v]);
}
each('erase.lines', 'erase.lines count', COUNT_VALUES.filter(v => v !== 1e9 && v !== 2 ** 31), v => [v]);
call('erase.lines no argument', 'erase.lines', []);
call('erase.lines detached', 'erase.lines detached', [2]);
call('erase.lines detached zero', 'erase.lines detached', [0]);
for (const x of COORDS) {
  for (const y of [U, null, 0, 1, -1, 2, '', '0', 'b', num('NaN'), big(2), sym('t'), obj({}), arr([])]) {
    call('cursor.to', 'cursor.to', [x, y]);
    call('cursor.move', 'cursor.move', [x, y]);
  }
}
call('cursor.to no argument', 'cursor.to', []);
call('cursor.move no argument', 'cursor.move', []);

// ---- output -----------------------------------------------------------------------------------------------------------

const rows = [];

calls.forEach((c, i) => {
  if (calls.findIndex(d => d.name === c.name) !== i) c.name += ' #' + i;
});

process.stdout.write(JSON.stringify({ calls, programs, rows }, null, 0)
  .replace(/\},\{"name"/g, '},\n{"name"') + '\n');
