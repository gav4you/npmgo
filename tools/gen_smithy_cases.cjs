// Generates parity/smithy/cases.json, the cases of the smithy-1 batch (the @smithy packages; see
// parity/oracle_smithy.cjs). The case language is documented in internal/smithyspec/spec.go.
//
// Run: node tools/gen_smithy_cases.cjs > parity/smithy/cases.json
//
// The random cases come from a fixed seed, so the file is the same at every run. The generator multiplies with
// Math.imul: a product of two 31-bit numbers as doubles loses its low bits, and such a generator falls into a short
// cycle (the first version of this file repeated its "random" cases).
'use strict';

// ---- the value language ---------------------------------------------------------
const U = { $: 'undef' };
const N = v => ({ $: 'num', v });
const NaN_ = N('NaN');
const INF = N('Infinity');
const NINF = N('-Infinity');
const NZERO = N('-0');
const big = v => ({ $: 'big', v: String(v) });
const sym = d => ({ $: 'sym', d });
const units = v => ({ $: 'units', v });
const ref = id => ({ $: 'ref', id });
const fn = id => ({ $: 'fn', id });
const obj = (props, syms) => (syms ? { $: 'obj', props, syms } : { $: 'obj', props });
const arr = (...items) => ({ $: 'arr', items });
const slice = (...items) => ({ $: 'slice', items });
const ab = v => ({ $: 'ab', v });
const u8 = v => ({ $: 'u8', v });
const bytes = v => ({ $: 'bytes', v });
const ta = (kind, buf, off, len) => (len === undefined ? { $: 'ta', kind, buf, off } : { $: 'ta', kind, buf, off, len });
const dv = (buf, off, len) => (len === undefined ? { $: 'dv', buf, off } : { $: 'dv', buf, off, len });
const set = (...items) => ({ $: 'set', items });
const map = (...entries) => ({ $: 'map', entries });
const log = (id, props) => ({ $: 'log', id, props });
const err = (cls, message) => ({ $: 'err', class: cls, message });
const deferred = id => ({ $: 'deferred', id });
const thenable = then => ({ $: 'thenable', then });

const ret = v => ({ ret: v });
const thr = v => ({ throw: v });

const cases = [];
const names = new Set();
// wellFormed checks that every plain string of a spec is well-formed UTF-16 (JSON writes a lone surrogate as an escape
// that Go's decoder makes U+FFFD): a string with one is written as units.
function wellFormed(spec, where) {
  if (typeof spec === 'string' && !spec.isWellFormed()) throw new Error(`${where}: a lone surrogate in a plain string`);
  if (spec && typeof spec === 'object') for (const v of Object.values(spec)) wellFormed(v, where);
}
function add(c) {
  if (names.has(c.name)) throw new Error('duplicate case ' + c.name);
  wellFormed([c.vals, c.fns, c.steps], c.name);
  names.add(c.name);
  cases.push(Object.assign({ vals: [], fns: {}, steps: [], show: [] }, c));
}
// call adds a case of one call; the named values it needs go in vals.
function call(name, f, args, extra = {}) {
  add(Object.assign({ name, steps: [{ call: f, args }] }, extra));
}

let seed = 20261206;
function rnd(n) {
  seed = (Math.imul(seed, 1103515245) + 12345) >>> 0;
  return (seed >>> 8) % n;
}

// ---- values used across the cases -------------------------------------------------
const OTHER = [
  ['undefined', U], ['null', null], ['true', true], ['false', false], ['0', 0], ['1', 1], ['-1', -1], ['1.5', 1.5],
  ['NaN', NaN_], ['Infinity', INF], ['-0', NZERO], ['string', 'abc'], ['empty string', ''], ['bigint', big(3)],
  ['symbol', sym('s')], ['object', obj([['a', 1]])], ['empty object', obj([])], ['array', arr(1, 2)],
  ['Go slice', slice('a', 'b')], ['function', fn('f')], ['set', set(1, 2)], ['map', map([1, 2])],
  ['error', err('Error', 'boom')],
];
const FNS = { f: { seq: [ret(U)] } };
// A function's string is its source text, which the model does not have (see PROGRESS): the cases that make a
// function a string leave it out.
const OTHER_NOFN = OTHER.filter(([n]) => n !== 'function');

// ---- @smithy/is-array-buffer -------------------------------------------------------
for (const [n, v] of [...OTHER, ['ArrayBuffer', ab([1, 2])], ['empty ArrayBuffer', ab([])], ['Uint8Array', u8([1])],
  ['bytes', bytes([1])], ['DataView', dv(ab([1, 2]), 0)], ['Float64Array', ta('Float64Array', ab([0, 0, 0, 0, 0, 0, 0, 0]), 0)]]) {
  call(`isArrayBuffer ${n}`, 'is-array-buffer/isArrayBuffer', [v], { fns: FNS });
}

// ---- @smithy/util-buffer-from ------------------------------------------------------
const OFFSETS = [['none'], ['undefined', U], ['0', 0], ['1', 1], ['2', 2], ['4', 4], ['5', 5], ['-1', -1], ['-1.5', -1.5], ['-0.5', -0.5],
  ['1.5', 1.5], ['NaN', NaN_], ['"1"', '1'], ['"x"', 'x'], ['null', null], ['true', true], ['Infinity', INF],
  ['-Infinity', NINF], ['-0', NZERO], ['bigint', big(1)], ['symbol', sym('o')], ['object', obj([])], ['array [2]', arr(2)]];
const LENGTHS = [['none'], ['undefined', U], ['0', 0], ['1', 1], ['2', 2], ['3', 3], ['4', 4], ['5', 5], ['-1', -1],
  ['1.5', 1.5], ['2.5', 2.5], ['NaN', NaN_], ['"2"', '2'], ['null', null], ['Infinity', INF], ['bigint', big(2)],
  ['symbol', sym('l')], ['-0', NZERO]];
for (const [on, o] of OFFSETS) {
  for (const [ln, l] of LENGTHS) {
    if (on === 'none' && ln !== 'none') continue;
    const args = [ref('ab')];
    if (on !== 'none') args.push(o);
    if (ln !== 'none') args.push(l);
    call(`fromArrayBuffer offset ${on} length ${ln}`, 'util-buffer-from/fromArrayBuffer', args,
      { vals: [['ab', ab([10, 20, 30, 40])]] });
  }
}
for (const [n, v] of [...OTHER_NOFN, ['Uint8Array', u8([1, 2])], ['bytes', bytes([1, 2])], ['DataView', dv(ab([1, 2]), 0)],
  ['object with byteLength', obj([['byteLength', 4]])], ['object with BigInt byteLength', obj([['byteLength', big(4)]])]]) {
  call(`fromArrayBuffer of ${n}`, 'util-buffer-from/fromArrayBuffer', [v], { fns: FNS });
  call(`fromArrayBuffer of ${n} with an offset`, 'util-buffer-from/fromArrayBuffer', [v, 1], { fns: FNS });
  call(`fromArrayBuffer of ${n} with an offset and length`, 'util-buffer-from/fromArrayBuffer', [v, 1, 1], { fns: FNS });
}
call('fromArrayBuffer of an object with BigInt byteLength and offset', 'util-buffer-from/fromArrayBuffer',
  [obj([['byteLength', big(4)]]), big(1)]);
call('fromArrayBuffer of an empty ArrayBuffer', 'util-buffer-from/fromArrayBuffer', [ab([])]);
add({
  name: 'fromArrayBuffer shares the buffer',
  vals: [['ab', ab([1, 2, 3, 4])]],
  steps: [{ call: 'util-buffer-from/fromArrayBuffer', args: [ref('ab'), 1, 2], as: 'b' }, { poke: 'ab', index: 1, value: 99 },
    { show: 'b' }, { poke: 'b', index: 1, value: 77 }, { show: 'ab' }],
});

const ENCODINGS = [['none'], ['undefined', U], ['null', null], ['""', ''], ['0', 0], ['false', false], ['utf8', 'utf8'],
  ['utf-8', 'utf-8'], ['UTF8', 'UTF8'], ['Utf-8', 'Utf-8'], ['ucs2', 'ucs2'], ['ucs-2', 'ucs-2'], ['UCS2', 'UCS2'],
  ['UCS-2', 'UCS-2'], ['utf16le', 'utf16le'], ['utf-16le', 'utf-16le'], ['UTF-16LE', 'UTF-16LE'], ['Utf16Le', 'Utf16Le'],
  ['latin1', 'latin1'], ['binary', 'binary'], ['LATIN1', 'LATIN1'], ['Binary', 'Binary'], ['ascii', 'ascii'],
  ['ASCII', 'ASCII'], ['base64', 'base64'], ['Base64', 'Base64'], ['base64url', 'base64url'], ['BASE64URL', 'BASE64URL'],
  ['hex', 'hex'], ['HEX', 'HEX'], ['nope', 'nope'], ['utf', 'utf'], ['utf32', 'utf32'], ['utf 8', 'utf 8'],
  ['"utf8 "', 'utf8 '], ['1', 1], ['true', true], ['object', obj([])], ['symbol', sym('e')], ['bigint', big(1)],
  ['dotted I', 'BİNARY'], ['Kelvin', 'Kex']];
const STRINGS = [['empty', ''], ['abc', 'abc'], ['é', 'héllo wörld'], ['CJK', '日本語'], ['emoji', 'a😀b'],
  ['high surrogate', units([0x61, 0xD800, 0x62])], ['low surrogate', units([0xDC00])], ['swapped pair', units([0xDC00, 0xD800])],
  ['QUJD', 'QUJD'], ['QQ==', 'QQ=='], ['QQ', 'QQ'], ['Q Q', 'Q Q'], ['QQ==QQ==', 'QQ==QQ=='], ['url alphabet', 'QQ-_'],
  ['Ł chars', 'ŁŁŁŁ'], ['Ľ as =', 'QĽQQ'], ['hex', '0aFf'], ['odd hex', 'abc'], ['bad hex', '1z23'], ['š hex', '1š2'],
  ['NUL', '\u0000x'], ['latin range', 'ÿĀā'], ['newlines', 'a\r\nb\tc']];
for (const [sn, s] of STRINGS) {
  for (const [en, e] of ENCODINGS) {
    call(`fromString ${sn} ${en}`, 'util-buffer-from/fromString', en === 'none' ? [s] : [s, e]);
  }
}
for (const [n, v] of OTHER_NOFN) {
  if (n === 'string' || n === 'empty string') continue;
  call(`fromString of ${n}`, 'util-buffer-from/fromString', [v], { fns: FNS });
  call(`fromString of ${n} with an unknown encoding`, 'util-buffer-from/fromString', [v, 'nope'], { fns: FNS });
}
// long strings: Node writes them outside its pool, sized by the encoding's byteLength
for (const [n, s, e] of [['1500 Q base64', 'Q'.repeat(1500), 'base64'], ['1021 Q base64', 'Q'.repeat(1021), 'base64'],
  ['1025 Q with = base64', 'Q'.repeat(1025) + '=', 'base64'], ['4097 QUJD base64', 'QUJD'.repeat(1024) + 'Q', 'base64'],
  ['4096 spaces base64', 'QUJD' + ' '.repeat(4092), 'base64'], ['2000 hex', 'ab'.repeat(1000), 'hex'],
  ['5001 hex', 'a'.repeat(5001), 'hex'], ['1100 é utf8', 'é'.repeat(1100), 'utf8'], ['4100 x latin1', 'x'.repeat(4100), 'latin1'],
  ['1100 😀 ucs2', '😀'.repeat(1100), 'ucs2'], ['QQ== QQ== base64 long', 'QQ==QQ=='.repeat(600), 'base64'],
  ['base64url long', 'QQ-_'.repeat(1100), 'base64url']]) {
  call(`fromString long ${n}`, 'util-buffer-from/fromString', [s, e]);
}
// random strings through every encoding name
const POOL = 'AQBZaz09+/-_= \t\n\r=.%xQqéŁĽ';
for (let i = 0; i < 400; i++) {
  const n = rnd(14);
  const u = [];
  for (let j = 0; j < n; j++) {
    const k = rnd(10);
    u.push(k < 6 ? POOL.charCodeAt(rnd(POOL.length)) : k < 7 ? 0xD800 + rnd(0x800) : k < 8 ? rnd(0x200) : k < 9 ? 0x100 + rnd(0x100) : 0x3D + 256 * rnd(4));
  }
  const enc = ['utf8', 'ucs2', 'latin1', 'ascii', 'base64', 'base64url', 'hex'][rnd(7)];
  call(`fromString random ${i}`, 'util-buffer-from/fromString', [units(u), enc]);
}

// ---- @smithy/util-utf8 (both builds) -----------------------------------------------
const UTF8 = [['node', 'util-utf8'], ['browser', 'util-utf8 (browser)']];
const VIEWS = [['Uint8Array', u8([0x68, 0xC3, 0xA9])], ['bytes', bytes([0x68, 0xC3, 0xA9])],
  ['Uint16Array', ta('Uint16Array', ab([0, 0, 0x41, 0x42, 0x43, 0x44]), 2, 2)], ['DataView', dv(ab([0xEF, 0xBB, 0xBF, 0x41, 0x42]), 1, 3)],
  ['DataView with BOM', dv(ab([0xEF, 0xBB, 0xBF, 0x41]), 0)], ['Uint8Array with BOM', u8([0xEF, 0xBB, 0xBF, 0xEF, 0xBB, 0xBF, 0x41])],
  ['invalid UTF-8', u8([0xE1, 0x80, 0x41, 0xFF, 0xC0, 0x80, 0xED, 0xA0, 0x80, 0xF4, 0x90, 0x80, 0x80, 0xF0, 0x9F, 0x98])],
  ['empty Uint8Array', u8([])], ['Float32Array', ta('Float32Array', ab([0, 0, 0x80, 0x3F, 0, 0, 0, 0x40]), 0)],
  ['Uint8Array at an offset', ta('Uint8Array', ab([0x61, 0x62, 0x63, 0x64]), 1, 2)]];
for (const [b, pkg] of UTF8) {
  for (const [n, s] of STRINGS.slice(0, 8)) call(`${b} fromUtf8 ${n}`, `${pkg}/fromUtf8`, [s]);
  for (const [n, v] of OTHER_NOFN) call(`${b} fromUtf8 of ${n}`, `${pkg}/fromUtf8`, [v], { fns: FNS });
  for (const [n, s] of STRINGS.slice(0, 8)) call(`${b} toUint8Array ${n}`, `${pkg}/toUint8Array`, [s]);
  for (const [n, v] of [...OTHER, ...VIEWS, ['ArrayBuffer', ab([5, 6])], ['array of values', arr(1, 256, -1, '3', obj([]), null, 1.5, NaN_, INF, '0x10', U, true)],
    ['array-like', obj([['length', 3], ['0', 7], ['2', '9']])], ['array-like with a string length', obj([['length', '2'], ['1', 300]])],
    ['array-like with a negative length', obj([['length', -5]])], ['array-like with a NaN length', obj([['length', 'x']])],
    ['array-like with a symbol', obj([['length', 1], ['0', sym('x')]])], ['array-like with a BigInt', obj([['length', 1], ['0', big(1)]])],
    ['array with a symbol', arr(sym('x'))], ['3', 3], ['"2"', '2'], ['-0.5', -0.5], ['2.9', 2.9],
    ['2**53', 2 ** 53], ['1e20', 1e20], ['Go slice of numbers', slice(1, 2, 3)], ['logged array-like', log('o', [['length', 2], ['0', 1], ['1', 2]])]]) {
    call(`${b} toUint8Array of ${n}`, `${pkg}/toUint8Array`, [v], { fns: FNS });
  }
  add({
    name: `${b} toUint8Array shares the buffer`,
    vals: [['ab', ab([1, 2, 3, 4])], ['v', ta('Uint16Array', ref('ab'), 2, 1)]],
    steps: [{ call: `${pkg}/toUint8Array`, args: [ref('v')], as: 'r' }, { poke: 'ab', index: 3, value: 9 }, { show: 'r' },
      { call: `${pkg}/toUint8Array`, args: [ref('ab')], as: 'r2' }, { poke: 'r2', index: 0, value: 8 }, { show: 'ab' }],
  });
  for (const [n, s] of STRINGS.slice(0, 8)) call(`${b} toUtf8 ${n}`, `${pkg}/toUtf8`, [s]);
  for (const [n, v] of [...OTHER, ...VIEWS, ['ArrayBuffer', ab([0x61])],
    ['object with a buffer', obj([['byteOffset', 1], ['byteLength', 2], ['buffer', ab([0x61, 0x62, 0x63, 0x64])]])],
    ['object with a buffer past its end', obj([['byteOffset', 3], ['byteLength', 2], ['buffer', ab([0x61, 0x62, 0x63, 0x64])]])],
    ['object with a negative offset', obj([['byteOffset', -1], ['byteLength', 2], ['buffer', ab([0x61, 0x62, 0x63, 0x64])]])],
    ['object with no buffer', obj([['byteOffset', 0], ['byteLength', 2]])],
    ['object with an array buffer', obj([['byteOffset', 0], ['byteLength', 2], ['buffer', arr(1, 2)]])],
    ['object with string offsets', obj([['byteOffset', '0'], ['byteLength', 2]])],
    ['object with a string byteLength', obj([['byteOffset', 0], ['byteLength', '2'], ['buffer', ab([0x61, 0x62])]])],
    ['object with NaN offsets', obj([['byteOffset', NaN_], ['byteLength', NaN_], ['buffer', ab([0x61, 0x62])]])],
    ['logged object', log('o', [['byteOffset', 0], ['byteLength', 1], ['buffer', ab([0x7A])]])]]) {
    call(`${b} toUtf8 of ${n}`, `${pkg}/toUtf8`, [v], { fns: FNS });
  }
  for (let i = 0; i < 200; i++) {
    const n = rnd(9);
    const v = [];
    for (let j = 0; j < n; j++) v.push(rnd(3) ? [0xEF, 0xBB, 0xBF, 0xE0, 0xED, 0xF0, 0xF4, 0x80, 0xBF, 0xA0, 0x90, 0x8F, 0xC2, 0xC0, 0x41, 0xFF][rnd(16)] : rnd(256));
    call(`${b} toUtf8 random ${i}`, `${pkg}/toUtf8`, [u8(v)]);
  }
  // each bound of the UTF-8 decoder's byte ranges, just inside and just outside
  for (const v of [[0x7F], [0x80], [0xC1, 0xBF], [0xC2, 0x80], [0xDF, 0xBF], [0xE0, 0x9F, 0xBF], [0xE0, 0xA0, 0x80],
    [0xEC, 0xBF, 0xBF], [0xED, 0x9F, 0xBF], [0xED, 0xA0, 0x80], [0xEE, 0x80, 0x80], [0xEF, 0xBF, 0xBF],
    [0xF0, 0x8F, 0xBF, 0xBF], [0xF0, 0x90, 0x80, 0x80], [0xF3, 0xBF, 0xBF, 0xBF], [0xF4, 0x8F, 0xBF, 0xBF],
    [0xF4, 0x90, 0x80, 0x80], [0xF5, 0x80, 0x80, 0x80], [0xE1, 0x80], [0xE1, 0x80, 0xC0], [0xF1, 0x80, 0x80],
    [0xF1, 0x80, 0x80, 0x41], [0xC2], [0xC2, 0x41], [0xE1, 0x41, 0x80], [0xFE], [0xFF, 0x80]]) {
    call(`${b} toUtf8 bytes ${v.map(x => x.toString(16)).join(' ')}`, `${pkg}/toUtf8`, [u8(v)]);
  }
}

// ---- @smithy/util-base64 (both builds) ---------------------------------------------
const B64 = [['node', 'util-base64'], ['browser', 'util-base64 (browser)']];
const B64STRINGS = ['', 'QQ==', 'QUI=', 'QUJD', 'QUJDRA==', 'AAAA', '////', '++++', 'QQ', 'QUJ', 'Q', 'QQ=', 'QQ===', 'A===',
  '====', '=', '==', 'QQ==QQ==', 'QR==', 'QS==', 'Q===', 'Q Q=', 'QQ-_', 'QQ\n==', 'a😀==', 'QUJD\u0000', 'QUJDŁ', 'AB=C',
  'Zm9vYmFy', 'Zm9vYmE=', 'Zm9vYg==', '/w==', '//8=', 'AAEC', 'AAECAw=='];
for (const [b, pkg] of B64) {
  for (const s of B64STRINGS) call(`${b} fromBase64 ${JSON.stringify(s)}`, `${pkg}/fromBase64`, [s]);
  call(`${b} fromBase64 lone surrogate`, `${pkg}/fromBase64`, [units([0x51, 0x51, 0xD800, 0x3D])]);
  for (const [n, v] of [...(b === 'node' ? OTHER_NOFN : OTHER), ['array of letters', arr('Q', 'Q', '=', '=')], ['array with toString', arr('toString', 'A', 'A', 'A')],
    ['array with numbers', arr(0, 1, 2, 3)], ['array with a symbol', arr(sym('x'), 'A', 'A', 'A')], ['short array', arr('Q', 'Q')],
    ['array with undefined', arr('Q', U, 'Q', 'Q')], ['Uint8Array', u8([65, 65, 65, 65])], ['empty array', arr()],
    ['object with slice', obj([['length', 4], ['slice', fn('sl')], ['0', 'Q'], ['1', 'Q'], ['2', '='], ['3', '=']])],
    ['object with a BigInt length', obj([['length', big(4)]])], ['object with a length of 4/3', obj([['length', 4 / 3]])],
    ['ArrayBuffer', ab([1])], ['DataView', dv(ab([1]), 0)],
    ['logged string-like', log('o', [['length', 4], ['slice', fn('sl')], ['0', 'Q'], ['1', 'U'], ['2', 'J'], ['3', 'D']])],
    ['logged string-like with a symbol', log('o', [['length', 4], ['slice', fn('sl')], ['0', sym('x')], ['1', 'U'], ['2', 'J'], ['3', 'D']])]]) {
    call(`${b} fromBase64 of ${n}`, `${pkg}/fromBase64`, [v], { fns: Object.assign({ sl: { seq: [ret('=='), ret('=')] } }, FNS) });
  }
  for (const s of ['', 'a', 'ab', 'abc', 'abcd', 'héllo', '😀']) call(`${b} toBase64 ${JSON.stringify(s)}`, `${pkg}/toBase64`, [s]);
  call(`${b} toBase64 lone surrogate`, `${pkg}/toBase64`, [units([0x61, 0xDC00])]);
  for (const [n, v] of [...OTHER, ...VIEWS, ['array of bytes', arr(1, 2, 3, 4)], ['array past 255', arr(256, 511, -1)],
    ['array-like', obj([['length', 2], ['0', 255], ['1', '1']])], ['fractional length', obj([['length', 1.5], ['0', 1], ['1', 2]])],
    ['NaN length', obj([['length', NaN_]])], ['string length', obj([['length', '2'], ['0', 1], ['1', 2]])],
    ['BigInt length', obj([['length', big(2)]])], ['BigInt element', arr(big(1))], ['symbol element', arr(sym('x'))],
    ['ArrayBuffer', ab([1, 2])], ['object with a buffer', obj([['byteOffset', 1], ['byteLength', 1], ['buffer', ab([1, 2, 3])]])],
    ['logged view', log('o', [['byteOffset', 0], ['byteLength', 2], ['buffer', ab([1, 2])], ['length', 2], ['0', 1], ['1', 2]])]]) {
    call(`${b} toBase64 of ${n}`, `${pkg}/toBase64`, [v], { fns: FNS });
  }
  for (let i = 0; i < 150; i++) {
    const n = rnd(10);
    const v = [];
    for (let j = 0; j < n; j++) v.push(rnd(256));
    call(`${b} toBase64 random ${i}`, `${pkg}/toBase64`, [u8(v)]);
    let s = '';
    const m = rnd(4) * 4 + rnd(3);
    for (let j = 0; j < m; j++) s += 'ABCQUJD+/=abz09-_ '[rnd(18)];
    call(`${b} fromBase64 random ${i}`, `${pkg}/fromBase64`, [s]);
  }
}

// ---- @smithy/types -----------------------------------------------------------------
for (const [n, rc] of [['empty', obj([])], ['sha256', obj([['sha256', 'S']])], ['md5', obj([['md5', 'M']])],
  ['both', obj([['md5', 'M'], ['sha256', 'S']])], ['null sha256', obj([['sha256', null]])], ['null md5', obj([['md5', null]])],
  ['undefined both', obj([['sha256', U], ['md5', U]])], ['falsy', obj([['sha256', 0], ['md5', '']])],
  ['logged', log('rc', [['sha256', 1], ['md5', 2]])], ['null', null], ['undefined', U], ['string', 'abc'], ['number', 5]]) {
  add({
    name: `getDefaultClientConfiguration ${n}`,
    vals: [['rc', rc]],
    steps: [{ call: 'types/getDefaultClientConfiguration', args: [ref('rc')], as: 'c' },
      { method: 'c', name: 'checksumAlgorithms', args: [], as: 'list' },
      { call: 'types/resolveDefaultRuntimeConfig', args: [ref('c')], as: 'r' }],
  });
}
add({
  name: 'getDefaultClientConfiguration reads the constructors late',
  vals: [['rc', obj([['sha256', 'S'], ['md5', 'M']])]],
  steps: [{ call: 'types/getDefaultClientConfiguration', args: [ref('rc')], as: 'c' }, { assign: 'rc', key: 'sha256', value: 'S2' },
    { assign: 'rc', key: 'md5', value: null }, { call: 'types/resolveDefaultRuntimeConfig', args: [ref('c')] },
    { method: 'c', name: 'addChecksumAlgorithm', args: [obj([['algorithmId', fn('id')], ['checksumConstructor', fn('ctor')]])] },
    { method: 'c', name: 'checksumAlgorithms', args: [], as: 'l1' }, { method: 'c', name: 'checksumAlgorithms', args: [], as: 'l2' },
    { same: ['l1', 'l2'] }, { call: 'types/resolveDefaultRuntimeConfig', args: [ref('c')] }],
  fns: { id: { seq: [ret('crc32')] }, ctor: { seq: [ret(obj([['k', 1]]))] } },
});
const ALG = (id, ctor) => obj([['algorithmId', fn(id)], ['checksumConstructor', fn(ctor)]]);
for (const [n, list, fns] of [
  ['array', arr(ALG('a', 'b'), ALG('c', 'd')), { a: { seq: [ret('x')] }, b: { seq: [ret(1)] }, c: { seq: [ret('y')] }, d: { seq: [ret(2)] } }],
  ['repeated key', arr(ALG('a', 'b'), ALG('a', 'b')), { a: { seq: [ret('x')] }, b: { seq: [ret(1), ret(2)] } }],
  ['number keys', arr(ALG('a', 'b'), ALG('c', 'b'), ALG('e', 'b')), { a: { seq: [ret('b')] }, b: { seq: [ret(1)] }, c: { seq: [ret(2)] }, e: { seq: [ret(1.5)] } }],
  ['symbol key', arr(ALG('a', 'b')), { a: { seq: [ret(ref('s'))] }, b: { seq: [ret(1)] } }],
  ['undefined and null keys', arr(ALG('a', 'b'), ALG('c', 'b')), { a: { seq: [ret(U)] }, b: { seq: [ret(1)] }, c: { seq: [ret(null)] } }],
  ['object key', arr(ALG('a', 'b')), { a: { seq: [ret(obj([]))] }, b: { seq: [ret(1)] } }],
  ['Go slice', slice(ALG('a', 'b')), { a: { seq: [ret('k')] }, b: { seq: [ret(1)] } }],
  ['set', set(ALG('a', 'b')), { a: { seq: [ret('k')] }, b: { seq: [ret(1)] } }],
  ['map', map(['m', ALG('a', 'b')]), { a: { seq: [ret('k')] }, b: { seq: [ret(1)] } }],
  ['string', 'abc', {}], ['number element', arr(5), {}], ['undefined element', arr(U), {}], ['null', null, {}],
  ['throwing id', arr(ALG('a', 'b')), { a: { seq: [thr(err('Error', 'id'))] }, b: { seq: [ret(1)] } }],
  ['throwing constructor', arr(ALG('a', 'b')), { a: { seq: [ret('k')] }, b: { seq: [thr('ctor')] } }],
  ['missing constructor', arr(obj([['algorithmId', fn('a')]])), { a: { seq: [ret('k')] } }],
  ['object with forEach', obj([['forEach', fn('fe')]]), { fe: { seq: [{ callArg: 0, args: [ALG('a', 'b'), 7], ret: U }] }, a: { seq: [ret('k')] }, b: { seq: [ret(1)] } }],
  ['typed array', u8([1]), {}],
]) {
  add({
    name: `resolveDefaultRuntimeConfig ${n}`,
    vals: [['s', sym('k')], ['cfg', obj([['checksumAlgorithms', fn('list')]])]],
    fns: Object.assign({ list: { seq: [ret(list)] } }, fns),
    steps: [{ call: 'types/resolveDefaultRuntimeConfig', args: [ref('cfg')] }],
  });
}
for (const [n, v] of [['no method', obj([])], ['null', null], ['undefined', U], ['method not a function', obj([['checksumAlgorithms', 5]])]]) {
  call(`resolveDefaultRuntimeConfig of ${n}`, 'types/resolveDefaultRuntimeConfig', [v]);
}

// ---- @smithy/util-middleware -------------------------------------------------------
for (const [n, v] of [['empty object', obj([])], ['object with a context', obj([['__smithy_context', obj([['a', 1]])]])],
  ['falsy context 0', obj([['__smithy_context', 0]])], ['falsy context ""', obj([['__smithy_context', '']])],
  ['true context', obj([['__smithy_context', true]])], ['null', null], ['undefined', U], ['number', 5], ['string', 'abc'],
  ['boolean', true], ['symbol', sym('x')], ['bigint', big(1)], ['logged', log('o', [['__smithy_context', 0]])]]) {
  add({
    name: `getSmithyContext ${n}`,
    vals: [['ctx', v]],
    steps: [{ call: 'util-middleware/getSmithyContext', args: [ref('ctx')], as: 'a' },
      { call: 'util-middleware/getSmithyContext', args: [ref('ctx')], as: 'b' }, { same: ['a', 'b'] }],
    show: ['ctx'],
  });
}
for (const [n, v] of [['function', fn('f')], ['number', 5], ['null', null], ['undefined', U], ['object', obj([['a', 1]])],
  ['promise', ref('d')], ['thenable', thenable('then')], ['rejected promise', ref('d')]]) {
  add({
    name: `normalizeProvider ${n}`,
    vals: [['d', deferred('d')]],
    fns: { f: { seq: [ret('f')] }, then: { seq: [{ callArg: 0, args: ['from then'] }] } },
    steps: [{ call: 'util-middleware/normalizeProvider', args: [v], as: 'p' }, { invoke: 'p', args: [], as: 'r1' },
      { invoke: 'p', args: [], as: 'r2' }, { same: ['r1', 'r2'] },
      ...(n === 'promise' ? [{ settle: 'd', how: 'resolve', with: 'late' }] : []),
      ...(n === 'rejected promise' ? [{ settle: 'd', how: 'reject', with: 'no' }] : [])],
  });
}

// ---- @smithy/property-provider ---------------------------------------------------
const MESSAGES = [['string', 'm'], ['undefined', U], ['null', null], ['number', 5], ['object', obj([])], ['symbol', sym('m')], ['empty', '']];
const OPTIONS = [['none'], ['undefined', U], ['true', true], ['false', false], ['null', null], ['0', 0], ['string', 'x'],
  ['empty object', obj([])], ['tryNextLink false', obj([['tryNextLink', false]])], ['tryNextLink null', obj([['tryNextLink', null]])],
  ['tryNextLink 0', obj([['tryNextLink', 0]])], ['tryNextLink string', obj([['tryNextLink', 'yes']])],
  ['logger', obj([['logger', ref('L')]])], ['logger and false', obj([['logger', ref('L')], ['tryNextLink', false]])],
  ['logger debug not a function', obj([['logger', obj([['debug', 5]])]])], ['logger without debug', obj([['logger', obj([])]])],
  ['logger null', obj([['logger', null]])], ['logger string', obj([['logger', 'x']])],
  ['logger debug null', obj([['logger', obj([['debug', null]])]])], ['function', fn('f')],
  ['logged', log('o', [['logger', ref('L')], ['tryNextLink', 0]])]];
for (const cls of ['ProviderError', 'CredentialsProviderError', 'TokenProviderError']) {
  for (const [mn, m] of MESSAGES) {
    for (const [on, o] of OPTIONS) {
      if (mn !== 'string' && !['none', 'logger', 'false'].includes(on)) continue;
      add({
        name: `new ${cls} message ${mn} options ${on}`,
        vals: [['L', obj([['debug', fn('debug')]])]],
        fns: { debug: { seq: [ret(U)] }, f: { seq: [ret(U)] } },
        steps: [{ new: `property-provider/${cls}`, args: on === 'none' ? [m] : [m, o] }],
      });
    }
  }
  for (const [en, e] of [['Error', err('Error', 'boom')], ['TypeError', err('TypeError', 'bad')],
    ['object', obj([['message', 'msg'], ['name', 'N'], ['tryNextLink', false], ['extra', 1], ['stack', 'st']])],
    ['object with a symbol', obj([['message', 'msg']], [['s', 2]])], ['object without a message', obj([['tryNextLink', 0], ['x', null]])],
    ['string', 'ab'], ['number', 5], ['null', null], ['undefined', U], ['array', arr('a', 'b')],
    ['provider error', ref('pe')], ['logged', log('o', [['message', 'lm'], ['tryNextLink', false]])]]) {
    for (const [on, o] of [['none'], ['false', false], ['logger', obj([['logger', ref('L')]])]]) {
      add({
        name: `${cls}.from ${en} options ${on}`,
        vals: [['L', obj([['debug', fn('debug')]])], ['s', sym('k')]],
        fns: { debug: { seq: [ret(U)] } },
        steps: [{ new: 'property-provider/CredentialsProviderError', args: ['inner', false], as: 'pe' },
          { call: `property-provider/${cls}.from`, args: on === 'none' ? [e] : [e, o] }],
      });
    }
  }
}
// chain programs
for (const [n, providers, fns, extra] of [
  ['no providers', [], {}],
  ['one value', [fn('a')], { a: { seq: [ret('A')] } }],
  ['one promise', [fn('a')], { a: { seq: [ret(ref('d1'))] } }, [{ settle: 'd1', how: 'resolve', with: 'D1' }]],
  ['first throws next link', [fn('a'), fn('b')], { a: { seq: [thr(ref('peTrue'))] }, b: { seq: [ret('B')] } }],
  ['first throws stop', [fn('a'), fn('b')], { a: { seq: [thr(ref('peFalse'))] }, b: { seq: [ret('B')] } }],
  ['first rejects next link', [fn('a'), fn('b')], { a: { seq: [ret(ref('d1'))] }, b: { seq: [ret(ref('d2'))] } },
    [{ settle: 'd1', how: 'reject', with: ref('peTrue') }, { settle: 'd2', how: 'resolve', with: 'D2' }]],
  ['plain error stops', [fn('a'), fn('b')], { a: { seq: [thr(err('Error', 'plain'))] }, b: { seq: [ret('B')] } }],
  ['null rejection stops', [fn('a'), fn('b')], { a: { seq: [ret(ref('d1'))] }, b: { seq: [ret('B')] } }, [{ settle: 'd1', how: 'reject', with: null }]],
  ['string error stops', [fn('a'), fn('b')], { a: { seq: [thr('s')] }, b: { seq: [ret('B')] } }],
  ['object with tryNextLink', [fn('a'), fn('b')], { a: { seq: [thr(obj([['tryNextLink', 1]]))] }, b: { seq: [ret('B')] } }],
  ['all pass', [fn('a'), fn('b')], { a: { seq: [thr(ref('peTrue'))] }, b: { seq: [thr(obj([['tryNextLink', 'y'], ['n', 2]]))] } }],
  ['not a function', [5, fn('b')], { b: { seq: [ret('B')] } }],
  ['undefined provider', [U], {}],
  ['thenable', [fn('a')], { a: { seq: [ret(thenable('then'))] }, then: { seq: [{ callArg: 0, args: ['T'] }] } }],
  ['thenable rejecting', [fn('a'), fn('b')], { a: { seq: [ret(thenable('then'))] }, then: { seq: [{ callArg: 1, args: [ref('peTrue')] }] }, b: { seq: [ret('B')] } }],
  ['logged error', [fn('a')], { a: { seq: [thr(log('o', [['tryNextLink', 0]]))] } }],
]) {
  add({
    name: `chain ${n}`,
    vals: [['d1', deferred('d1')], ['d2', deferred('d2')]],
    fns,
    steps: [
      { new: 'property-provider/ProviderError', args: ['next', true], as: 'peTrue' },
      { new: 'property-provider/ProviderError', args: ['stop', false], as: 'peFalse' },
      { call: 'property-provider/chain', args: providers, as: 'c' },
      { invoke: 'c', args: [], as: 'r1' },
      { invoke: 'c', args: [], as: 'r2' },
      ...(extra || []),
    ],
  });
}
add({
  name: 'chain interleaved with other promises',
  vals: [['d1', deferred('d1')]],
  fns: { a: { seq: [ret(ref('d1'))] }, b: { seq: [ret('B')] }, x: { seq: [ret('X')] } },
  steps: [{ call: 'property-provider/chain', args: [fn('a'), fn('b')], as: 'c' }, { call: 'property-provider/fromStatic', args: ['S'], as: 's' },
    { invoke: 'c', args: [], as: 'r1' }, { invoke: 's', args: [], as: 'r2' }, { settle: 'd1', how: 'resolve', with: 'D' },
    { invoke: 'c', args: [], as: 'r3' }, { invoke: 's', args: [], as: 'r4' }],
});
for (const [n, v] of [['value', 'V'], ['undefined', U], ['promise', ref('d1')], ['thenable', thenable('then')]]) {
  add({
    name: `fromStatic ${n}`,
    vals: [['d1', deferred('d1')]],
    fns: { then: { seq: [{ callArg: 0, args: ['T'] }] } },
    steps: [{ call: 'property-provider/fromStatic', args: [v], as: 'p' }, { invoke: 'p', args: [], as: 'r1' },
      { invoke: 'p', args: [], as: 'r2' }, { same: ['r1', 'r2'] }, { settle: 'd1', how: 'resolve', with: 'D' }],
  });
}
// memoize programs
const MEM = (n, args, fns, steps) => add({ name: `memoize ${n}`, vals: [['d1', deferred('d1')], ['d2', deferred('d2')], ['d3', deferred('d3')]],
  fns, steps: [{ call: 'property-provider/memoize', args, as: 'm' }, ...steps] });
const inv = (as, args = []) => ({ invoke: 'm', args, as });
MEM('one value', [fn('p')], { p: { seq: [ret('A'), ret('B')] } }, [inv('r1'), inv('r2'), inv('r3', [obj([['forceRefresh', true]])]), inv('r4')]);
MEM('coalesced', [fn('p')], { p: { seq: [ret(ref('d1')), ret(ref('d2'))] } },
  [inv('r1'), inv('r2'), { settle: 'd1', how: 'resolve', with: 'D1' }, inv('r3'), inv('r4', [obj([['forceRefresh', 1]])]),
    inv('r5', [obj([['forceRefresh', 1]])]), { settle: 'd2', how: 'resolve', with: 'D2' }, inv('r6')]);
MEM('rejected then retried', [fn('p')], { p: { seq: [ret(ref('d1')), ret('B')] } },
  [inv('r1'), inv('r2'), { settle: 'd1', how: 'reject', with: 'E' }, inv('r3'), inv('r4')]);
MEM('throwing provider', [fn('p')], { p: { seq: [thr('T'), ret('B')] } }, [inv('r1'), inv('r2'), inv('r3')]);
MEM('falsy pending', [fn('p')], { p: { seq: [ret(0), ret('')] } }, [inv('r1'), inv('r2'), inv('r3'), inv('r4', [null])]);
MEM('not a function', [5], {}, [inv('r1')]);
MEM('options of every kind', [fn('p')], { p: { seq: [ret('A'), ret('B'), ret('C'), ret('D')] } },
  [inv('r1'), inv('r2', [null]), inv('r3', ['x']), inv('r4', [obj([['forceRefresh', 0]])]), inv('r5', [log('o', [['forceRefresh', 1]])]), inv('r6', [U])]);
MEM('isExpired', [fn('p'), fn('exp')], { p: { seq: [ret('A'), ret('B'), ret('C')] }, exp: { seq: [ret(false), ret(true), ret(0)] } },
  [inv('r1'), inv('r2'), inv('r3'), inv('r4')]);
MEM('isExpired with a pending refresh', [fn('p'), fn('exp')], { p: { seq: [ret('A'), ret(ref('d1'))] }, exp: { seq: [ret(true)] } },
  [inv('r1'), inv('r2'), inv('r3'), { settle: 'd1', how: 'resolve', with: 'D' }, inv('r4')]);
MEM('requiresRefresh false makes constant', [fn('p'), fn('exp'), fn('req')], { p: { seq: [ret('A'), ret('B')] }, exp: { seq: [ret(true)] }, req: { seq: [ret(false)] } },
  [inv('r1'), inv('r2'), inv('r3', [obj([['forceRefresh', true]])]), inv('r4')]);
MEM('requiresRefresh true', [fn('p'), fn('exp'), fn('req')], { p: { seq: [ret('A'), ret('B'), ret('C')] }, exp: { seq: [ret(true), ret(false)] }, req: { seq: [ret(1)] } },
  [inv('r1'), inv('r2'), inv('r3')]);
MEM('requiresRefresh not a function', [fn('p'), fn('exp'), 5], { p: { seq: [ret('A')] }, exp: { seq: [ret(true)] } }, [inv('r1')]);
MEM('requiresRefresh falsy value', [fn('p'), fn('exp'), 0], { p: { seq: [ret('A'), ret('B')] }, exp: { seq: [ret(true), ret(false)] } }, [inv('r1'), inv('r2')]);
MEM('isExpired null', [fn('p'), null], { p: { seq: [ret('A')] } }, [inv('r1'), inv('r2')]);
MEM('isExpired throwing', [fn('p'), fn('exp')], { p: { seq: [ret('A'), ret('B')] }, exp: { seq: [thr('X'), ret(false)] } }, [inv('r1'), inv('r2')]);
MEM('refresh rejecting', [fn('p'), fn('exp')], { p: { seq: [ret('A'), ret(ref('d1')), ret('C')] }, exp: { seq: [ret(true)] } },
  [inv('r1'), inv('r2'), { settle: 'd1', how: 'reject', with: 'E' }, inv('r3')]);
MEM('concurrent first calls with isExpired', [fn('p'), fn('exp')], { p: { seq: [ret(ref('d1')), ret(ref('d2')), ret('C')] }, exp: { seq: [ret(true), ret(false)] } },
  [inv('r1'), inv('r2'), inv('r3'), { settle: 'd1', how: 'resolve', with: 'D1' }, { settle: 'd2', how: 'resolve', with: 'D2' }, inv('r4')]);
// several calls in one macrotask: the microtask turns each await costs decide the order of their settlements
for (const [n, fns, group] of [
  ['chain and fromStatic', { a: { seq: [ret('A')] } }, [{ invoke: 'c', args: [], as: 'r1' }, { invoke: 's', args: [], as: 'r2' }]],
  ['fromStatic and chain', { a: { seq: [ret('A')] } }, [{ invoke: 's', args: [], as: 'r1' }, { invoke: 'c', args: [], as: 'r2' }]],
  ['chain of a promise and fromStatic of a thenable', { a: { seq: [ret(ref('d1'))] }, then: { seq: [{ callArg: 0, args: ['T'] }] } },
    [{ invoke: 'c', args: [], as: 'r1' }, { invoke: 't', args: [], as: 'r2' }]],
  ['memoize, chain and fromStatic', { a: { seq: [ret('A')] }, p: { seq: [ret('P'), ret('Q')] } },
    [{ invoke: 'm', args: [], as: 'r1' }, { invoke: 'c', args: [], as: 'r2' }, { invoke: 's', args: [], as: 'r3' },
      { invoke: 'm', args: [], as: 'r4' }]],
  ['memoize with a falsy pending value twice', { a: { seq: [ret('A')] }, p: { seq: [ret(0), ret('')] } },
    [{ invoke: 'm', args: [], as: 'r1' }, { invoke: 'm', args: [], as: 'r2' }, { invoke: 'm', args: [], as: 'r3' }]],
  ['memoize with isExpired twice', { a: { seq: [ret('A')] }, p: { seq: [ret('P'), ret('Q'), ret('R')] }, exp: { seq: [ret(true), ret(false)] } },
    [{ invoke: 'mx', args: [], as: 'r1' }, { invoke: 'mx', args: [], as: 'r2' }, { invoke: 's', args: [], as: 'r3' }]],
]) {
  add({
    name: `one macrotask: ${n}`,
    vals: [['d1', deferred('d1')]],
    fns: Object.assign({ then: { seq: [{ callArg: 0, args: ['T'] }] } }, fns),
    steps: [{ settle: 'd1', how: 'resolve', with: 'D' },
      { call: 'property-provider/chain', args: [fn('a')], as: 'c' }, { call: 'property-provider/fromStatic', args: ['S'], as: 's' },
      { call: 'property-provider/fromStatic', args: [thenable('then')], as: 't' },
      { call: 'property-provider/memoize', args: [fn(fns.p ? 'p' : 'a')], as: 'm' },
      ...(fns.exp ? [{ call: 'property-provider/memoize', args: [fn('p'), fn('exp')], as: 'mx' }] : []),
      { group }],
  });
}
MEM('thenable value', [fn('p')], { p: { seq: [ret(thenable('then'))] }, then: { seq: [{ callArg: 0, args: ['T'] }] } }, [inv('r1'), inv('r2')]);

// ---- @smithy/protocol-http ---------------------------------------------------------
for (const [n, o] of [['name only', obj([['name', 'Accept']])], ['all', obj([['name', 'n'], ['kind', 1], ['values', arr('a', 'b')]])],
  ['undefined', U], ['null', null], ['number', 5], ['string', 'abc'], ['empty', obj([])], ['null kind', obj([['name', 'n'], ['kind', null]])],
  ['logged', log('o', [['name', 'n'], ['kind', U], ['values', arr('v')]])]]) {
  add({ name: `new Field ${n}`, steps: [{ new: 'protocol-http/Field', args: [o] }] });
}
for (const [n, values, steps] of [
  ['add and get', arr('a'), [{ method: 'f', name: 'add', args: ['b'] }, { method: 'f', name: 'get', args: [] }]],
  ['add to a Go slice', slice('a'), [{ method: 'f', name: 'add', args: ['b'] }, { method: 'f', name: 'get', args: [] }]],
  ['add to a string', 'ab', [{ method: 'f', name: 'add', args: ['b'] }]],
  ['set', arr('a'), [{ method: 'f', name: 'set', args: [arr('x', 'y')] }, { method: 'f', name: 'toString', args: [] }]],
  ['remove', arr('a', 'b', 'a', 1, '1'), [{ method: 'f', name: 'remove', args: ['a'] }, { method: 'f', name: 'get', args: [] },
    { method: 'f', name: 'remove', args: [1] }, { method: 'f', name: 'get', args: [] }]],
  ['remove from a string', 'ab', [{ method: 'f', name: 'remove', args: ['a'] }]],
  ['toString', arr('a', 'b,c', 'd e', '', 'f'), [{ method: 'f', name: 'toString', args: [] }]],
  ['toString with arrays', arr(arr('a,b'), arr(','), arr(' ', 'x'), 'q'), [{ method: 'f', name: 'toString', args: [] }]],
  ['toString with null', arr('a', null), [{ method: 'f', name: 'toString', args: [] }]],
  ['toString with a number', arr(5), [{ method: 'f', name: 'toString', args: [] }]],
  ['toString of one-character values', arr(',', ' ', 'x', ''), [{ method: 'f', name: 'toString', args: [] }]],
  ['toString of a string', 'ab', [{ method: 'f', name: 'toString', args: [] }]],
  ['toString empty', arr(), [{ method: 'f', name: 'toString', args: [] }]],
  ['toString of a typed array', u8([1]), [{ method: 'f', name: 'toString', args: [] }]],
  ['toString of an empty typed array', u8([]), [{ method: 'f', name: 'toString', args: [] }]],
  ['toString with objects', arr(obj([['includes', fn('inc')]])), [{ method: 'f', name: 'toString', args: [] }]],
]) {
  add({
    name: `Field ${n}`,
    fns: { inc: { seq: [ret(true)] } },
    steps: [{ new: 'protocol-http/Field', args: [obj([['name', 'n'], ['values', values]])], as: 'f' }, ...steps],
    show: ['f'],
  });
}
for (const [n, fields, steps] of [
  ['basic', arr(ref('f1'), ref('f2')), [{ method: 'fs', name: 'getField', args: ['ACCEPT'] }, { method: 'fs', name: 'getField', args: ['x-trailer'] },
    { method: 'fs', name: 'getByType', args: [0] }, { method: 'fs', name: 'getByType', args: [1] }, { method: 'fs', name: 'getByType', args: ['0'] },
    { method: 'fs', name: 'removeField', args: ['accept'] }, { method: 'fs', name: 'getField', args: ['accept'] },
    { method: 'fs', name: 'setField', args: [ref('f1')] }]],
  ['inherited names', arr(ref('f1')), [{ method: 'fs', name: 'getField', args: ['toString'] }, { method: 'fs', name: 'getField', args: ['constructor'] },
    { method: 'fs', name: 'getField', args: ['__proto__'] }, { method: 'fs', name: 'getField', args: ['nope'] }]],
  ['__proto__ field', arr(ref('f1'), ref('fp')), [{ method: 'fs', name: 'getField', args: ['__proto__'] }, { method: 'fs', name: 'getField', args: ['name'] },
    { method: 'fs', name: 'getField', args: ['values'] }, { method: 'fs', name: 'getByType', args: [0] }, { method: 'fs', name: 'removeField', args: ['__PROTO__'] },
    { method: 'fs', name: 'getField', args: ['__proto__'] }]],
  ['plain object fields', arr(obj([['name', 'A'], ['kind', 0]]), obj([['name', 'b'], ['kind', 1]])), [{ method: 'fs', name: 'getByType', args: [1] }]],
  ['repeated names', arr(ref('f1'), obj([['name', 'accept'], ['kind', 2]])), [{ method: 'fs', name: 'getField', args: ['Accept'] }]],
  ['number name', arr(obj([['name', 5]])), []],
  ['undefined name', arr(obj([])), []],
  ['null field', arr(null), []],
  ['name with toLowerCase', arr(obj([['name', obj([['toLowerCase', fn('low')]])]])), [{ method: 'fs', name: 'getField', args: ['LOW'] }]],
  ['set of fields', set(ref('f1')), [{ method: 'fs', name: 'getField', args: ['accept'] }]],
  ['map of fields', map(['k', ref('f1')]), [{ method: 'fs', name: 'getField', args: ['accept'] }]],
  ['Go slice', slice(ref('f1')), [{ method: 'fs', name: 'getField', args: ['accept'] }]],
  ['fields not iterable', 5, []],
  ['getField of a number', arr(ref('f1')), [{ method: 'fs', name: 'getField', args: [5] }]],
  ['getField of undefined', arr(ref('f1')), [{ method: 'fs', name: 'getField', args: [U] }]],
]) {
  add({
    name: `Fields ${n}`,
    fns: { low: { seq: [ret('low')] } },
    steps: [{ new: 'protocol-http/Field', args: [obj([['name', 'Accept'], ['values', arr('a')]])], as: 'f1' },
      { new: 'protocol-http/Field', args: [obj([['name', 'X-Trailer'], ['kind', 1]])], as: 'f2' },
      { new: 'protocol-http/Field', args: [obj([['name', '__PROTO__'], ['values', arr('p')]])], as: 'fp' },
      { new: 'protocol-http/Fields', args: [obj([['fields', fields], ['encoding', 'latin1']])], as: 'fs' }, ...steps],
    show: ['fs'],
  });
}
for (const [n, o] of [['undefined', U], ['null', null], ['empty', obj([])], ['encoding only', obj([['encoding', 'x']])], ['number', 5]]) {
  add({ name: `new Fields ${n}`, steps: [{ new: 'protocol-http/Fields', args: [o] }] });
}
const REQS = [['empty', obj([])], ['full', obj([['method', 'POST'], ['protocol', 'http'], ['hostname', 'h'], ['port', 8080], ['path', 'p'],
  ['query', obj([['a', arr('1', '2')], ['b', 'c']])], ['headers', obj([['h', 'v']])], ['username', 'u'], ['password', 'pw'], ['fragment', 'f'], ['body', 'B']])],
['protocol with colon', obj([['protocol', 'https:'], ['path', '/x']])], ['falsy', obj([['method', ''], ['hostname', 0], ['query', null], ['headers', ''], ['protocol', ''], ['path', '']])],
['protocol array', obj([['protocol', arr('a', ':')]])], ['protocol number', obj([['protocol', 5]])], ['path number', obj([['path', 5]])],
['path array', obj([['path', arr('/')]])], ['protocol object', obj([['protocol', obj([['slice', fn('sl')]])]])],
['path object', obj([['path', obj([['charAt', fn('ca')]])]])], ['astral protocol', obj([['protocol', 'a😀']])],
['lone surrogate protocol', obj([['protocol', units([0x61, 0xD83D])]])], ['undefined', U], ['null', null], ['string', 'abc'],
['logged', log('o', [['method', 'GET'], ['protocol', 'http'], ['path', 'x'], ['query', obj([])]])],
['query string', obj([['query', 'ab']])], ['query array', obj([['query', arr('a')]])]];
for (const [n, o] of REQS) {
  add({
    name: `HttpRequest ${n}`,
    fns: { sl: { seq: [ret(':')] }, ca: { seq: [ret('/')] } },
    steps: [{ new: 'protocol-http/HttpRequest', args: [o], as: 'r' }, { call: 'protocol-http/HttpRequest.isInstance', args: [ref('r')] },
      { call: 'protocol-http/HttpRequest.clone', args: [ref('r')], as: 'c' }, { method: 'r', name: 'clone', args: [], as: 'c2' }],
  });
}
for (const [n, v] of [...OTHER, ['request-like', obj([['method', 1], ['protocol', 1], ['hostname', 1], ['path', 1], ['query', null], ['headers', obj([])]])],
  ['request-like with a string query', obj([['method', 1], ['protocol', 1], ['hostname', 1], ['path', 1], ['query', 'q'], ['headers', obj([])]])],
  ['missing path', obj([['method', 1], ['protocol', 1], ['hostname', 1], ['query', null], ['headers', obj([])]])],
  ['logged', log('o', [['method', 1], ['protocol', 1], ['hostname', 1], ['path', 1], ['query', obj([])], ['headers', obj([])]])],
  ['response-like', obj([['statusCode', 200], ['headers', obj([])]])], ['response with a string status', obj([['statusCode', '200'], ['headers', obj([])]])],
  ['response without headers', obj([['statusCode', 200]])], ['response with null headers', obj([['statusCode', NaN_], ['headers', null]])]]) {
  add({
    name: `isInstance ${n}`,
    fns: FNS,
    steps: [{ call: 'protocol-http/HttpRequest.isInstance', args: [v] }, { call: 'protocol-http/HttpResponse.isInstance', args: [v] }],
  });
}
// the `in` checks of isInstance on the ports' own objects
for (const [n, make] of [
  ['a Field', { new: 'protocol-http/Field', args: [obj([['name', 'n']])], as: 'x' }],
  ['an HttpResponse', { new: 'protocol-http/HttpResponse', args: [obj([['statusCode', 200]])], as: 'x' }],
  ['a ProviderError', { new: 'property-provider/ProviderError', args: ['m'], as: 'x' }],
  ['a client configuration', { call: 'types/getDefaultClientConfiguration', args: [obj([])], as: 'x' }],
  ['a handler configuration', { call: 'protocol-http/getHttpHandlerExtensionConfiguration', args: [obj([])], as: 'x' }],
  ['a URL', { new: 'node/URL', args: ['http://a/'], as: 'x' }],
]) {
  add({
    name: `isInstance of ${n}`,
    steps: [make, { call: 'protocol-http/HttpRequest.isInstance', args: [ref('x')] },
      { call: 'protocol-http/HttpResponse.isInstance', args: [ref('x')] }],
  });
}
add({
  name: 'ProviderError.from copies symbol keys twice over',
  vals: [['s', sym('k')]],
  steps: [{ call: 'property-provider/ProviderError.from', args: [obj([['message', 'm']], [['s', 1]])], as: 'a' },
    { call: 'property-provider/TokenProviderError.from', args: [ref('a')], as: 'b' }],
});
for (const [n, v] of [['object with a query', obj([['query', obj([['a', arr('1')], ['__proto__', 'p'], ['b', U]], [['s', 1]])], ['headers', obj([['x', 1]])]])],
  ['object with a string query', obj([['query', 'xy']])], ['null headers', obj([['headers', null]])], ['string', 'ab'],
  ['null', null], ['undefined', U], ['number', 5], ['array', arr('GET')],
  ['query from parseQueryString', obj([['query', ref('q')]])]]) {
  add({
    name: `HttpRequest.clone ${n}`,
    vals: [['s', sym('s')]],
    steps: [{ call: 'querystring-parser/parseQueryString', args: ['a=1&__proto__=x&toString=t&a=2'], as: 'q' },
      { call: 'protocol-http/HttpRequest.clone', args: [v], as: 'c' }, { show: 'c' }],
  });
}
for (const [n, o] of [['empty', obj([])], ['full', obj([['statusCode', 200], ['reason', 'OK'], ['headers', obj([['a', 'b']])], ['body', 'x']])],
  ['falsy headers', obj([['headers', 0]])], ['undefined', U], ['null', null], ['logged', log('o', [['statusCode', 1], ['headers', obj([])]])]]) {
  add({ name: `HttpResponse ${n}`, steps: [{ new: 'protocol-http/HttpResponse', args: [o], as: 'r' }, { call: 'protocol-http/HttpResponse.isInstance', args: [ref('r')] }] });
}
for (const [n, rc, steps] of [
  ['basic', obj([['httpHandler', ref('h')]]), [{ method: 'c', name: 'httpHandler', args: [] }, { method: 'c', name: 'httpHandlerConfigs', args: [] },
    { method: 'c', name: 'updateHttpClientConfig', args: ['k', 'v'] }, { method: 'c', name: 'setHttpHandler', args: [ref('h2')] },
    { method: 'c', name: 'httpHandler', args: [] }, { method: 'c', name: 'updateHttpClientConfig', args: ['k2', 1] }, { show: 'rc' },
    { call: 'protocol-http/resolveHttpHandlerRuntimeConfig', args: [ref('c')] }]],
  ['no handler', obj([]), [{ method: 'c', name: 'updateHttpClientConfig', args: ['k', 'v'] }, { method: 'c', name: 'httpHandlerConfigs', args: [] }]],
  ['null handler', obj([['httpHandler', null]]), [{ method: 'c', name: 'updateHttpClientConfig', args: ['k', 'v'] }, { method: 'c', name: 'httpHandler', args: [] }]],
  ['handler without methods', obj([['httpHandler', obj([])]]), [{ method: 'c', name: 'updateHttpClientConfig', args: ['k', 'v'] }, { method: 'c', name: 'httpHandlerConfigs', args: [] }]],
  ['number config', 5, [{ method: 'c', name: 'setHttpHandler', args: [ref('h')] }, { method: 'c', name: 'httpHandler', args: [] }]],
  ['string config', 'abc', [{ method: 'c', name: 'setHttpHandler', args: [ref('h')] }]],
  ['null config', null, [{ method: 'c', name: 'httpHandler', args: [] }, { method: 'c', name: 'setHttpHandler', args: [ref('h')] }]],
  ['logged config', log('o', [['httpHandler', ref('h')]]), [{ method: 'c', name: 'httpHandlerConfigs', args: [] }, { method: 'c', name: 'setHttpHandler', args: [5] }]],
]) {
  add({
    name: `getHttpHandlerExtensionConfiguration ${n}`,
    vals: [['h', obj([['updateHttpClientConfig', fn('upd')], ['httpHandlerConfigs', fn('cfgs')]])], ['h2', obj([['updateHttpClientConfig', fn('upd2')]])], ['rc', rc]],
    fns: { upd: { seq: [ret('ignored')] }, cfgs: { seq: [ret(obj([['c', 1]]))] }, upd2: { seq: [ret(U)] } },
    steps: [{ call: 'protocol-http/getHttpHandlerExtensionConfiguration', args: [ref('rc')], as: 'c' }, ...steps],
  });
}
for (const [n, v] of [['object', obj([['httpHandler', fn('h')]])], ['no method', obj([])], ['null', null]]) {
  call(`resolveHttpHandlerRuntimeConfig ${n}`, 'protocol-http/resolveHttpHandlerRuntimeConfig', [v], { fns: { h: { seq: [ret('H')] } } });
}
for (const s of ['example.com', 'a', 'ab', 'a.b', 'a-b', '-ab', 'ab-', 'a..b', 'A.com', 'xn--abc', '1.2.3.4', 'a_b', 'a b', 'ab\n', '\nab',
  'é.com', 'a😀b', '', '..', 'a.', '.a']) {
  call(`isValidHostname ${JSON.stringify(s)}`, 'protocol-http/isValidHostname', [s]);
}
for (const [n, v] of [['undefined', U], ['null', null], ['number', 12], ['array', arr('ab')], ['symbol', sym('h')], ['object', obj([])], ['true', true]]) {
  call(`isValidHostname of ${n}`, 'protocol-http/isValidHostname', [v]);
}

// ---- @smithy/querystring-parser ----------------------------------------------------
const QS = ['', '?', '??a', 'a', 'a=1', '?a=1&b=2', 'a=1&a=2&a=3', 'a=b=c', 'a=', '=b', '=', '&', '&&a&&', 'a&a', 'a=&a=',
  '%41=%42', 'a+b=c+d', 'a=%20', 'x=%E2%82%AC', 'x=%F0%9F%98%80', '%E2%82%AC=1', 'a=%', 'a=%4', '%=1', 'a=%E0%A4%A', 'a=%C0%80',
  'a=%ED%A0%80', '__proto__=x', '__proto__=x&__proto__=y', '__proto__&a=1', '?__proto__=a&__proto__=b&length=c&0=d&toString=e&push=f&constructor&x=1',
  'toString=1', 'constructor=1&constructor=2', 'hasOwnProperty', 'valueOf=&valueOf', '2=b&1=a&10=c', '0=a&0=b',
  '__proto__=a&0=b&1=c&length=d', '__proto__=a&__proto__=b&2=x', 'a=1&__proto__=b&a=2&push=z&map=m&at', 'é=ü', 'a😀=b',
  '__defineGetter__=1', 'isPrototypeOf&propertyIsEnumerable=2', '__lookupSetter__=s', 'toLocaleString=x&toLocaleString=y'];
for (const s of QS) call(`parseQueryString ${JSON.stringify(s)}`, 'querystring-parser/parseQueryString', [s]);
call('parseQueryString lone surrogate', 'querystring-parser/parseQueryString', [units([0x61, 0xD800, 0x3D, 0x62, 0xDC00])]);
for (const [n, v, fns] of [['undefined', U, {}], ['null', null, {}], ['number', 5, {}], ['array', arr('a=b'), {}],
  ['replace returning a string', obj([['replace', fn('r')]]), { r: { seq: [ret('a=1&b')] } }],
  ['replace returning empty', obj([['replace', fn('r')]]), { r: { seq: [ret('')] } }],
  ['replace returning 0', obj([['replace', fn('r')]]), { r: { seq: [ret(0)] } }],
  ['replace returning a number', obj([['replace', fn('r')]]), { r: { seq: [ret(5)] } }],
  ['replace returning an object', obj([['replace', fn('r')]]), { r: { seq: [ret(obj([]))] } }],
  ['split returning pairs', obj([['replace', fn('r')]]), { r: { seq: [ret(obj([['split', fn('s')]]))] }, s: { seq: [ret(arr('a=1', 'b', obj([['split', fn('p')]])))] }, p: { seq: [ret(arr('k', 'v', 'w'))] } }],
  ['split returning a number', obj([['replace', fn('r')]]), { r: { seq: [ret(obj([['split', fn('s')]]))] }, s: { seq: [ret(5)] } }],
  ['split returning a string', obj([['replace', fn('r')]]), { r: { seq: [ret(obj([['split', fn('s')]]))] }, s: { seq: [ret('ab')] } }],
  ['split returning an astral string', obj([['replace', fn('r')]]), { r: { seq: [ret(obj([['split', fn('s')]]))] }, s: { seq: [ret('a\u{1F600}b')] } }],
  ['pair split returning non-iterables', obj([['replace', fn('r')]]), { r: { seq: [ret(obj([['split', fn('s')]]))] },
    s: { seq: [ret(arr(obj([['split', fn('p')]]), obj([['split', fn('p')]]), obj([['split', fn('p')]]), obj([['split', fn('p')]])))] },
    p: { seq: [ret(arr()), ret('xy'), ret(set('k', 'v')), ret(map(['m', 1])), ret(7)] } }],
  ['pair split null', obj([['replace', fn('r')]]), { r: { seq: [ret(obj([['split', fn('s')]]))] }, s: { seq: [ret(arr(obj([['split', fn('p')]])))] }, p: { seq: [ret(null)] } }],
  ['pair split undefined', obj([['replace', fn('r')]]), { r: { seq: [ret(obj([['split', fn('s')]]))] }, s: { seq: [ret(arr(obj([['split', fn('p')]])))] }, p: { seq: [ret(U)] } }],
  ['pair split boolean', obj([['replace', fn('r')]]), { r: { seq: [ret(obj([['split', fn('s')]]))] }, s: { seq: [ret(arr(obj([['split', fn('p')]])))] }, p: { seq: [ret(true)] } }],
  ['pair split object', obj([['replace', fn('r')]]), { r: { seq: [ret(obj([['split', fn('s')]]))] }, s: { seq: [ret(arr(obj([['split', fn('p')]])))] }, p: { seq: [ret(obj([]))] } }],
  ['pair split function', obj([['replace', fn('r')]]), { r: { seq: [ret(obj([['split', fn('s')]]))] }, s: { seq: [ret(arr(obj([['split', fn('p')]])))] }, p: { seq: [ret(fn('x'))] } }],
  ['pair split bigint', obj([['replace', fn('r')]]), { r: { seq: [ret(obj([['split', fn('s')]]))] }, s: { seq: [ret(arr(obj([['split', fn('p')]])))] }, p: { seq: [ret(big(1))] } }],
  ['pair split symbol', obj([['replace', fn('r')]]), { r: { seq: [ret(obj([['split', fn('s')]]))] }, s: { seq: [ret(arr(obj([['split', fn('p')]])))] }, p: { seq: [ret(sym('q'))] } }],
  ['pair without split', obj([['replace', fn('r')]]), { r: { seq: [ret(obj([['split', fn('s')]]))] }, s: { seq: [ret(arr(5))] } }],
  ['keys of other values', obj([['replace', fn('r')]]), { r: { seq: [ret(obj([['split', fn('s')]]))] }, s: { seq: [ret(arr(obj([['split', fn('p')]])))] }, p: { seq: [ret(arr(5, obj([])))] } }],
  ['logged', log('o', [['replace', fn('r')]]), { r: { seq: [ret('a')] } }]]) {
  call(`parseQueryString of ${n}`, 'querystring-parser/parseQueryString', [v], { fns: Object.assign({ x: { seq: [ret(U)] } }, fns) });
}
const QPOOL = ['a', 'b', '=', '&', '%', '41', 'E2', '%2', '__proto__', 'toString', 'length', '0', '1', 'push', '?', '+', 'é'];
for (let i = 0; i < 300; i++) {
  let s = '';
  const n = rnd(10);
  for (let j = 0; j < n; j++) s += QPOOL[rnd(QPOOL.length)];
  call(`parseQueryString random ${i}`, 'querystring-parser/parseQueryString', [s]);
}


// ---- @smithy/url-parser -------------------------------------------------------------
const urlSpec = v => ({ $: 'url', v });
// accept keeps the URLs whose host needs no IDNA processing (which the Go port does not have; see PROGRESS): a URL
// that parses with no "xn--" in its host name, or one that fails and is all ASCII (with no percent escape of a byte
// above 0x7F, which would decode to a non-ASCII host, and no "xn--").
const accept = s => {
  try {
    return !new URL(s).hostname.includes('xn--');
  } catch {
    return /^[\x00-\x7f]*$/.test(s) && !/%[89a-fA-F]/.test(s) && !/xn--/i.test(s);
  }
};
const URLS = ['http://a/^x^', 'http://a/x y?q r#f g', 'a:b ?x', 'a:b  ?x', 'a:b  ', 'a:b c', 'a:  b', 'file://host/C|/x',
  'file:///C|/x', 'file:C|/x', 'file://localhost/x', 'file://LOCALHOST/x', 'http://%41.com/', 'http://a%2eb/',
  'http://1.2.3.4.5/', 'http://0x7f.1/', 'http://4294967296/', 'http://4294967295/', 'http://0x/', 'http://00/',
  'http://1.2.3.09/', 'http://a:0080/', 'http://a:80/', 'https://a:443/', 'https://a:80/', 'ws://a:80/', 'wss://a:443/',
  'ftp://a:21/', 'foo://a:80/', 'http://[::1]:80/', 'http://[1:0:0:0:0:0:0:1]/', 'http://[::ffff:1.2.3.4]/', 'http://a b/',
  'http:///a', 'http://@a', 'http://a@/', 'foo://', 'foo://a/b', 'foo:/a', 'foo:a', 'http:a', 'HTTP://A/', ' http://a/ ',
  'ht\ttp://a/', 'http://a/./b/../c/%2e%2E/d', 'http://a/x?\'"', 'ws://a/x?\'', 'foo://a/x?\'', 'http://a:65536/',
  'http://a:65535/', 'http://a:b/', 'http://a/\\b\\c', 'foo://a/\\b', 'http://user:pa:ss@a/', 'http://u@v@a/', 'http://a#x',
  'http://a?#', 'http://a/?', 'mailto:x@y', 'javascript:alert(1)', 'http://[::1', 'http://a\u0000b/', 'http://a%00b/',
  'http://a/\ud800', 'blob:http://a/b', 'data:text/plain,a b', 'http://a.b.c.0x10/', 'http://1.256/', 'http://1.2.3.256/',
  'http://a.1/', 'http://a.1./', 'http://0.0.0.0./', 'http://1..2/', 'file:///', 'file:', 'file:/x', 'file://a:80/',
  'file://[::1]/', 'non-spec:/.//p', 'non-spec://h/.//p', 'http://a/.//p', 'sc://ñ/', 'sc://%/', 'sc://a b/',
  'sc://[1::2]/', 'http://ab%zz.com/', 'http://a%25b/', 'http://%30/', 'http://0..0x300/', 'http://[0:0:0:0:0:0:13.1.68.3]/',
  'http://[::1.2.3.]/', 'http://[1:2:3:4:5:6:7:8:9]/', 'http://[::%31]/', 'http://a|b/', 'sc://a|b/', 'http://a^b/',
  'https://s3.us-east-1.amazonaws.com/bucket/key?versionId=1&x-id=GetObject', 'https://a.b:8443/p/a/t/h?q=1&q=2#frag',
  'http://a/?__proto__=x&toString=1', 'http://a/?a=%zz', 'http://a/?a=%E2%82%AC&b=%20', 'http://a/?x=é', 'http://a/é?é#é',
  '', ' ', '/x', '//a/b', '?x', '#x', 'a', '1a:b', 'a+b-c.d:e', 'http:\\\\a\\b', 'http:/\\/a', 'file:\\\\a\\b', 'file://\\a',
  'file:///a/../..', 'file:///C:/../..', 'file:///c|/x/../..', 'file://h/C|/..', 'http://a/b/c/../../../..', 'foo://a/b/../..',
  'foo:/b/../..', 'http://[::]/', 'http://[0::0]/', 'http://[::1:0:0:1]/', 'http://[1:0:0:1:0:0:0:1]/', 'http://[1:0:0:0:1:0:0:1]/',
  'http://[ffff::1.2.3.4]/', 'http://[:1]/', 'http://[1:]/', 'http://[1::2::3]/', 'http://[12345::]/', 'http://[::1.2.3.4.5]/',
  'http://[::256.0.0.1]/', 'http://[::01.2.3.4]/', 'http://[a:b]/', 'http://0.0x10.010.1/', 'http://0x100000000/', 'http://01777777777/',
  'http://037777777777/', 'http://040000000000/', 'http://999999999999999999999999/', 'http://1.2.3/', 'http://1.2/', 'http://1/',
  'http://0x1.0x2/', 'http://0xg/', 'http://09/', 'http://1.0x/', 'http://localhost/', 'http://LocalHost:8080/', 'http://a..b/',
  'http://.a/', 'http://a./', 'http://./', 'http://../', 'http://a:/', 'http://a:00000000000000000000080/', 'http://a:0/',
  'sc://:1/', 'sc://a:1x/', 'sc://@/', 'sc://u@/', 'sc://a/?\'', 'sc:/?x', 'sc:?x', 'sc:#x', 'sc:', 'sc://a b@c/',
  'http://a/`{}|^<>"', 'sc://a/`{}', 'http://a?`{}|<>"\'', 'http://a#`{}|<>" ', 'http://a/%zz%2', 'http://a/\u007f\u0001',
  'http://a/ab%2Fc', 'http://a/%2E/b', 'http://1.2.3.4.0/', 'http://[::1.2.3]/', 'http://1.2.3.4.0.0/', 'http://256.1.1.1/', 'http://[1:0:0:1:0:0:2:3]/', 'tel:+1 555', 'urn:isbn:0', 'http://u:p@[::1]:8080/x?y#z', 'https://x/y?q=a+b&r=%2B'];
for (const s of URLS) {
  if (!accept(s)) throw new Error('URL case needs IDNA: ' + s);
  const a = s.isWellFormed() ? s : units(Array.from({ length: s.length }, (_, i) => s.charCodeAt(i)));
  add({ name: `parseUrl ${JSON.stringify(s)}`, steps: [{ call: 'url-parser/parseUrl', args: [a] }, { new: 'node/URL', args: [a] }] });
}
for (const [n, v] of [['URL object', urlSpec('https://h:81/p?a=1')], ['URL object without a query', urlSpec('https://h/')],
  ['object', obj([['hostname', 'h'], ['pathname', '/p'], ['port', '0x10'], ['protocol', 'x:'], ['search', '?a=1']])],
  ['object with a port of every kind', obj([['port', ' 12abc']])], ['object with a NaN port', obj([['port', 'x']])],
  ['object with a number port', obj([['port', 8.9]])], ['object with a symbol port', obj([['port', sym('p')]])],
  ['object with a numeric search', obj([['search', 5]])], ['object with an object search', obj([['search', obj([['replace', fn('r')]])]])],
  ['empty object', obj([])], ['logged', log('o', [['hostname', 'h'], ['pathname', '/'], ['port', '1'], ['protocol', 'p:'], ['search', 'a=b']])],
  ['undefined', U], ['null', null], ['number', 5], ['true', true], ['array', arr('http://a/')], ['symbol', sym('u')]]) {
  call(`parseUrl of ${n}`, 'url-parser/parseUrl', [v], { fns: { r: { seq: [ret('k=v')] } } });
}
{
  const SCHEMES = ['http', 'https', 'HTTP', 'ws', 'wss', 'ftp', 'file', 'foo', 'sc', 'a+b', '', '1a'];
  const SEPS = [':', '://', ':/', ':///', ':\\\\', ':\\/', '://\t', ':// '];
  const USERS = ['', '', 'u@', 'u:p@', '@', 'a@b@', ':@', 'u%40@'];
  const HOSTS = ['a', 'A.B', '1.2.3.4', '0x7f.1', '[::1]', '[1:2::]', '%41', 'a%2e', '', 'a b', '999', '1.2.3.4.5', '0', 'a.1',
    'localhost', 'x_y', 'a-b', '[::1', 'C|', 'c:', '4294967296', '0.0.0.0', 'a..b', '%zz'];
  const PORTS = ['', '', ':', ':80', ':0080', ':65536', ':443', ':x', ':21', ':1'];
  const PATHS = ['', '/', '/a/b', '/./a/../b', '/%2e%2E', '/a b', '/^`{}', '\\x', '/C|/', '/é', '/..', '/a/./', '//', '/%2e/'];
  const QUERIES = ['', '', '?', '?a=1&b', '?a=%zz', "?'", '?__proto__=1&__proto__=2', '?a=1&a=2', '?x=é', '?a b'];
  const FRAGS = ['', '', '#', '#f g', '#é'];
  const pick = a => a[rnd(a.length)];
  let made = 0;
  while (made < 1500) {
    const s = pick(SCHEMES) + pick(SEPS) + pick(USERS) + pick(HOSTS) + pick(PORTS) + pick(PATHS) + pick(QUERIES) + pick(FRAGS);
    if (!accept(s)) continue;
    add({ name: `parseUrl random ${made}`, steps: [{ call: 'url-parser/parseUrl', args: [s] }, { new: 'node/URL', args: [s] }] });
    made++;
  }
}

// ---- cases added by the review of 2026-12-07 ---------------------------------------------
// Their names start with "R". The first block reads the packages through values the cases above do not give them
// (typed arrays, Sets and Maps where arrays are expected, host objects whose methods return other kinds of values,
// logged objects in more places, promise programs in one macrotask); the second runs the buffer, UTF-8 and base64
// packages over grids of offsets and lengths, views of every kind, objects that look like views, array-likes, and
// random strings and bytes.
{
  const M = (id, name, ...args) => ({ method: id, name, args });

  // ---- protocol-http: Field ------------------------------------------------------------
  const field = (n, values, steps, fns = {}) => add({
    name: `R Field ${n}`, fns,
    steps: [{ new: 'protocol-http/Field', args: [obj([['name', 'n'], ['values', values]])], as: 'f' }, ...steps],
  });
  field('remove from a typed array', u8([1, 2, 1]), [M('f', 'remove', 1), M('f', 'get')]);
  field('remove from bytes', bytes([1, 2, 1]), [M('f', 'remove', 1), M('f', 'get')]);
  field('remove from a set', set(1, 2), [M('f', 'remove', 1), M('f', 'get')]);
  field('remove NaN', arr(NaN_, 1, NZERO, 0), [M('f', 'remove', NaN_), M('f', 'get'), M('f', 'remove', 0), M('f', 'get')]);
  field('remove -0', arr(0, NZERO, '0'), [M('f', 'remove', NZERO), M('f', 'get')]);
  field('remove an object', arr(ref('f'), 1), [M('f', 'remove', ref('f')), M('f', 'get')]);
  field('remove from a Go slice', slice('a', 'b'), [M('f', 'remove', 'a'), M('f', 'get')]);
  field('remove from null', null, [M('f', 'remove', 'a')]);
  field('remove with a filter', obj([['filter', fn('flt')]]), [M('f', 'remove', 'a'), M('f', 'get')],
    { flt: { seq: [{ callArg: 0, args: ['a'], ret: 'filtered' }] } });
  field('toString with a typed array element', arr(u8([1, 2])), [M('f', 'toString')]);
  field('toString with a bytes element', arr(bytes([1, 2])), [M('f', 'toString')]);
  field('toString with an empty typed array element', arr(u8([])), [M('f', 'toString')]);
  field('toString with a set element', arr(set(1)), [M('f', 'toString')]);
  field('toString with a map element', arr(map([1, 2])), [M('f', 'toString')]);
  field('toString with an ArrayBuffer element', arr(ab([1])), [M('f', 'toString')]);
  field('toString with a boolean element', arr(true), [M('f', 'toString')]);
  field('toString with undefined', arr(U), [M('f', 'toString')]);
  field('toString with a nested array holding the comma', arr(arr(','), arr('x', ' '), arr(arr(','))), [M('f', 'toString')]);
  field('toString with a nested Go slice', arr(slice(','), slice('x')), [M('f', 'toString')]);
  field('toString with a map and join', obj([['map', fn('m')]]), [M('f', 'toString')],
    { m: { seq: [{ callArg: 0, args: ['a b'], ret: obj([['join', fn('j')]]) }] }, j: { seq: [ret(5)] } });
  field('toString with a map returning an array', obj([['map', fn('m')]]), [M('f', 'toString')],
    { m: { seq: [ret(arr('x', null, U, 1))] } });
  field('toString with a map returning a string', obj([['map', fn('m')]]), [M('f', 'toString')],
    { m: { seq: [ret('xy')] } });
  field('toString with a map returning undefined', obj([['map', fn('m')]]), [M('f', 'toString')],
    { m: { seq: [ret(U)] } });
  field('toString with a join returning an object', obj([['map', fn('m')]]), [M('f', 'toString')],
    { m: { seq: [ret(obj([['join', fn('j')]]))] }, j: { seq: [ret(obj([['k', 1]]))] } });
  field('toString includes returning values', arr(obj([['includes', fn('inc')]]), obj([['includes', fn('inc')]])), [M('f', 'toString')],
    { inc: { seq: [ret(0), ret('yes'), ret(null), ret(U)] } });
  field('toString of a set', set('a'), [M('f', 'toString')]);
  field('toString of null', null, [M('f', 'toString')]);
  field('toString of a Go slice', slice('a b', 'c'), [M('f', 'toString')]);
  field('toString of bytes', bytes([1]), [M('f', 'toString')]);
  field('toString of an empty Float64Array', ta('Float64Array', ab([]), 0), [M('f', 'toString')]);
  field('toString with a surrogate value', arr(units([0xD83D, 0x20]), units([0xDE00])), [M('f', 'toString')]);
  field('add to a typed array', u8([1]), [M('f', 'add', 2)]);
  field('add to null', null, [M('f', 'add', 2)]);
  field('add to a set', set(1), [M('f', 'add', 2)]);
  field('add with a push', obj([['push', fn('p')]]), [M('f', 'add', 2), M('f', 'get')], { p: { seq: [ret(7)] } });
  field('add then get is the same array', arr('a'), [{ method: 'f', name: 'get', args: [], as: 'g1' }, M('f', 'add', 'b'), { method: 'f', name: 'get', args: [], as: 'g2' }, { same: ['g1', 'g2'] }]);
  field('set undefined then add', arr('a'), [M('f', 'set', U), M('f', 'add', 'b')]);
  field('set then get', arr('a'), [M('f', 'set', 5), M('f', 'get'), M('f', 'toString')]);
  add({ name: 'R Field values null', steps: [{ new: 'protocol-http/Field', args: [obj([['name', 'n'], ['values', null], ['kind', U]])] }] });
  add({ name: 'R Field of an array', steps: [{ new: 'protocol-http/Field', args: [arr('a')] }] });
  add({ name: 'R Field of a Field', steps: [{ new: 'protocol-http/Field', args: [obj([['name', 'A'], ['kind', 1], ['values', arr('v')]])], as: 'f' },
    { new: 'protocol-http/Field', args: [ref('f')], as: 'g' }, { method: 'g', name: 'add', args: ['w'] }, M('f', 'get')] });
  add({ name: 'R Field symbol', steps: [{ new: 'protocol-http/Field', args: [sym('x')] }] });
  add({ name: 'R Field bigint', steps: [{ new: 'protocol-http/Field', args: [big(1)] }] });
  add({ name: 'R Field true', steps: [{ new: 'protocol-http/Field', args: [true] }] });
  add({ name: 'R Field none', steps: [{ new: 'protocol-http/Field', args: [] }] });
  // a collection's inherited values method is the field's values: a function, with none of an array's methods
  for (const [n, v] of [['an array', arr('a')], ['an empty array', arr()], ['a Go slice', slice('a')], ['a typed array', u8([1])], ['bytes', bytes([1])], ['a set', set(1)], ['a map', map([1, 2])],
    ['a Float64Array', ta('Float64Array', ab([0, 0, 0, 0, 0, 0, 0, 0]), 0)], ['an ArrayBuffer', ab([1])], ['a DataView', dv(ab([1]), 0)], ['an error', err('Error', 'e')], ['a function', fn('f')]]) {
    add({ name: `R Field of ${n} and its methods`, fns: { f: { seq: [ret(U)] } },
      steps: [{ new: 'protocol-http/Field', args: [v], as: 'f' }, { method: 'f', name: 'get', args: [], as: 'g1' }, { method: 'f', name: 'get', args: [], as: 'g2' }, { same: ['g1', 'g2'] },
        M('f', 'add', 'x'), M('f', 'remove', 'x'), M('f', 'toString'), M('f', 'get')] });
  }
  add({ name: 'R Field values methods are one function for each kind of collection',
    steps: [{ new: 'protocol-http/Field', args: [arr()], as: 'a1' }, { new: 'protocol-http/Field', args: [arr(1)], as: 'a2' }, { new: 'protocol-http/Field', args: [slice(1)], as: 'a3' },
      { new: 'protocol-http/Field', args: [set()], as: 's1' }, { new: 'protocol-http/Field', args: [set(1)], as: 's2' }, { new: 'protocol-http/Field', args: [map()], as: 'm1' },
      { new: 'protocol-http/Field', args: [u8([])], as: 't1' }, { new: 'protocol-http/Field', args: [ta('Int16Array', ab([0, 0]), 0)], as: 't2' }, { new: 'protocol-http/Field', args: [bytes([1])], as: 't3' },
      ...['a1', 'a2', 'a3', 's1', 's2', 'm1', 't1', 't2', 't3'].map(id => ({ method: id, name: 'get', args: [], as: 'v' + id })),
      { same: ['va1', 'va2'] }, { same: ['va1', 'va3'] }, { same: ['vs1', 'vs2'] }, { same: ['vt1', 'vt2'] }, { same: ['vt1', 'vt3'] }, { same: ['va1', 'vs1'] }, { same: ['vs1', 'vm1'] }, { same: ['va1', 'vt1'] }, { same: ['vm1', 'vt1'] }] });

  // ---- protocol-http: Fields ------------------------------------------------------------
  const fields = (n, flds, steps, fns = {}, vals = []) => add({
    name: `R Fields ${n}`, fns, vals,
    steps: [{ new: 'protocol-http/Field', args: [obj([['name', 'Accept'], ['values', arr('a')]])], as: 'f1' },
      { new: 'protocol-http/Field', args: [obj([['name', 'X'], ['kind', NaN_]])], as: 'fn' },
      { new: 'protocol-http/Field', args: [obj([['name', 'Z'], ['kind', NZERO]])], as: 'fz' },
      { new: 'protocol-http/Fields', args: [obj([['fields', flds]])], as: 'fs' }, ...steps],
  });
  fields('getByType NaN and zeros', arr(ref('f1'), ref('fn'), ref('fz')), [M('fs', 'getByType', NaN_), M('fs', 'getByType', 0), M('fs', 'getByType', NZERO), M('fs', 'getByType', U), M('fs', 'getByType')]);
  fields('index names order', arr(obj([['name', 'b']]), obj([['name', '2']]), obj([['name', '1']]), obj([['name', '-1']]), obj([['name', '01']])), [M('fs', 'getByType', U)]);
  fields('typed array of fields', u8([1]), []);
  fields('empty typed array of fields', u8([]), []);
  fields('string fields', 'ab', []);
  fields('null fields', null, []);
  fields('object with forEach', obj([['forEach', fn('fe')]]), [M('fs', 'getField', 'accept')], { fe: { seq: [{ callArg: 0, args: [ref('f1'), 0, 'x'], ret: U }] } });
  fields('logged field', arr(log('lf', [['name', 'L'], ['kind', 3]])), [M('fs', 'getByType', 3), M('fs', 'getField', 'l')]);
  fields('symbol name', arr(obj([['name', obj([['toLowerCase', fn('low')]])]])), [M('fs', 'getField', obj([['toLowerCase', fn('low')]])), M('fs', 'getByType', U),
    M('fs', 'removeField', obj([['toLowerCase', fn('low')]])), M('fs', 'getField', obj([['toLowerCase', fn('low')]]))], { low: { seq: [ret(ref('s'))] } }, [['s', sym('k')]]);
  fields('object key name', arr(obj([['name', obj([['toLowerCase', fn('low')]])]])), [M('fs', 'getField', '[object Object]'), M('fs', 'getField', 'null')], { low: { seq: [ret(obj([])), ret(null)] } });
  fields('number key name', arr(obj([['name', obj([['toLowerCase', fn('low')]])]]), obj([['name', obj([['toLowerCase', fn('low')]])]])), [M('fs', 'getField', '1.5'), M('fs', 'getField', 'undefined'), M('fs', 'getByType', U)], { low: { seq: [ret(1.5), ret(U)] } });
  fields('proto then names', arr(obj([['name', '__proto__'], ['x', 1], ['kind', 7]]), ref('f1')), [M('fs', 'getField', 'x'), M('fs', 'getField', 'kind'), M('fs', 'getField', '__proto__'), M('fs', 'getField', 'accept'), M('fs', 'getByType', 7),
    M('fs', 'getField', 'toString'), M('fs', 'getField', 'name')]);
  fields('proto set twice', arr(obj([['name', '__proto__'], ['x', 1]]), obj([['name', '__PROTO__'], ['y', 2]])), [M('fs', 'getField', 'x'), M('fs', 'getField', 'y'), M('fs', 'getField', '__proto__')]);
  fields('proto a primitive-named object then setField of own', arr(obj([['name', '__proto__'], ['x', 1]])), [M('fs', 'setField', obj([['name', 'X'], ['v', 2]])), M('fs', 'getField', 'x'), M('fs', 'removeField', 'x'), M('fs', 'getField', 'x')]);
  fields('proto a string name on a string field', arr(obj([['name', '__proto__']])), [M('fs', 'setField', 'str')]);
  fields('setField of a number', arr(), [M('fs', 'setField', 5)]);
  fields('setField of a string', arr(), [M('fs', 'setField', 'abc'), M('fs', 'getByType', U)]);
  fields('getField of null', arr(), [M('fs', 'getField', null)]);
  fields('getField of an array', arr(), [M('fs', 'getField', arr('A'))]);
  fields('removeField of a number', arr(), [M('fs', 'removeField', 5)]);
  fields('removeField inherited', arr(ref('f1')), [M('fs', 'removeField', 'toString'), M('fs', 'getField', 'toString'), M('fs', 'removeField', 'ACCEPT'), M('fs', 'getByType', 0)]);
  fields('upper case special', arr(obj([['name', 'İX']]), obj([['name', 'ΑΣ']]), obj([['name', 'ǅ']])), [M('fs', 'getByType', U), M('fs', 'getField', 'i̇x')]);
  fields('getByType with a null field kind read', arr(obj([['name', 'n'], ['kind', null]])), [M('fs', 'getByType', null), M('fs', 'getByType', U)]);
  add({ name: 'R Fields none', steps: [{ new: 'protocol-http/Fields', args: [] }] });
  add({ name: 'R Fields string', steps: [{ new: 'protocol-http/Fields', args: ['abc'] }] });
  add({ name: 'R Fields logged', steps: [{ new: 'protocol-http/Fields', args: [log('o', [['fields', arr()], ['encoding', null]])] }] });
  add({ name: 'R Fields encoding kinds', steps: [{ new: 'protocol-http/Fields', args: [obj([['encoding', null]])] }, { new: 'protocol-http/Fields', args: [obj([['encoding', 0]])] }, { new: 'protocol-http/Fields', args: [obj([['fields', null]])] }] });

  // ---- protocol-http: HttpRequest ---------------------------------------------------------
  const req = (n, o, fns = {}, vals = []) => add({
    name: `R HttpRequest ${n}`, fns, vals,
    steps: [{ new: 'protocol-http/HttpRequest', args: [o], as: 'r' }, { call: 'protocol-http/HttpRequest.clone', args: [ref('r')], as: 'c' }],
  });
  req('protocol typed array', obj([['protocol', u8([58])]]));
  req('protocol bytes', obj([['protocol', bytes([58])]]));
  req('protocol ArrayBuffer', obj([['protocol', ab([58])]]));
  req('protocol true', obj([['protocol', true]]));
  req('protocol symbol', obj([['protocol', sym('p')]]));
  req('protocol bigint', obj([['protocol', big(5)]]));
  req('protocol set', obj([['protocol', set(1)]]));
  req('protocol slice returning the colon', obj([['protocol', obj([['slice', fn('sl')]])]]), { sl: { seq: [ret(':')] } });
  req('protocol slice returning other', obj([['protocol', obj([['slice', fn('sl')]])]]), { sl: { seq: [ret('x')] } });
  req('protocol one colon', obj([['protocol', ':']]));
  req('protocol colons', obj([['protocol', 'a::']]));
  req('protocol Go slice', obj([['protocol', slice(':')]]));
  req('path typed array', obj([['path', u8([47])]]));
  req('path true', obj([['path', true]]));
  req('path charAt returning slash', obj([['path', obj([['charAt', fn('ca')]])]]), { ca: { seq: [ret('/')] } });
  req('path charAt returning other', obj([['path', obj([['charAt', fn('ca')]])]]), { ca: { seq: [ret(0)] } });
  req('path slashes', obj([['path', '//']]));
  req('path surrogate', obj([['path', units([0xD83D, 0x2F])]]));
  req('path astral', obj([['path', '😀/']]));
  req('logged query', obj([['query', log('q', [['a', arr('1')], ['b', 'c']])]]));
  req('logged headers', obj([['headers', log('h', [['x', '1'], ['y', U]])]]));
  req('query set', obj([['query', set(1)]]));
  req('query map', obj([['query', map(['k', 'v'])]]));
  req('query typed array', obj([['query', u8([7, 8])]]));
  req('query bytes', obj([['query', bytes([7, 8])]]));
  req('query number', obj([['query', 5]]));
  req('query true', obj([['query', true]]));
  req('query symbol', obj([['query', sym('q')]]));
  req('query bigint', obj([['query', big(2)]]));
  req('query function', obj([['query', fn('f')]]), { f: { seq: [ret(U)] } });
  req('query Go slice', obj([['query', slice('a', arr('b'))]]));
  req('query with index keys', obj([['query', obj([['b', '1'], ['2', arr('x')], ['1', slice('y')], ['a', U]])]]));
  req('query with a Go slice value', obj([['query', obj([['k', slice('1', '2')]])]]));
  req('query with typed array value', obj([['query', obj([['k', u8([1])]])]]));
  req('query surrogate string', obj([['query', units([0xD83D, 0xDE00, 0xD800])]]));
  req('headers string', obj([['headers', 'ab']]));
  req('headers array', obj([['headers', arr('a', 'b')]]));
  req('headers typed array', obj([['headers', u8([1])]]));
  req('headers number', obj([['headers', 7]]));
  req('headers with symbols', obj([['headers', obj([['a', 1]], [['s', 2]])]]), {}, [['s', sym('hk')]]);
  req('headers proto key', obj([['headers', obj([['__proto__', 'p'], ['a', 1]])]]));
  req('hostname and method values', obj([['method', 5], ['hostname', arr()], ['port', '80'], ['body', null], ['username', 0], ['password', false], ['fragment', obj([])]]));
  for (const [n, v, fns] of [['logged request', log('o', [['method', 'M'], ['headers', obj([['a', 1]])], ['query', obj([['q', arr(1)]])], ['path', '/p'], ['protocol', 'x:']]), {}],
    ['a Field', ref('f'), {}], ['a set', set(1), {}], ['a typed array', u8([1, 2]), {}], ['true', true, {}], ['symbol', sym('x'), {}], ['a function', fn('f0'), { f0: { seq: [ret(U)] } }],
    ['an object with proto key', obj([['__proto__', obj([['method', 'PM']])], ['method', 'X']]), {}],
    ['request with symbol', obj([['method', 'S']], [['s', 3]]), {}],
    ['an error', err('Error', 'e'), {}], ['a provider error', ref('pe'), {}], ['bigint', big(1), {}],
    ['object with null query', obj([['query', null], ['headers', U]]), {}], ['surrogate string', units([0x61, 0xD800]), {}]]) {
    add({ name: `R HttpRequest.clone of ${n}`, fns, vals: [['s', sym('rk')]],
      steps: [{ new: 'protocol-http/Field', args: [obj([['name', 'n']])], as: 'f' }, { new: 'property-provider/ProviderError', args: ['m'], as: 'pe' },
        { call: 'protocol-http/HttpRequest.clone', args: [v], as: 'c' }] });
  }
  add({ name: 'R HttpRequest.clone copies', steps: [{ new: 'protocol-http/HttpRequest', args: [obj([['query', obj([['a', arr('1')]])], ['headers', obj([['h', 'v']])]])], as: 'r' },
    { method: 'r', name: 'clone', args: [], as: 'c' }, { assign: 'r', key: 'method', value: 'CHANGED' }, { call: 'protocol-http/HttpRequest.isInstance', args: [ref('c')] }] });
  for (const [n, v] of [['typed array', u8([1])], ['bytes', bytes([1])], ['ArrayBuffer', ab([1])], ['DataView', dv(ab([1]), 0)], ['logged missing', log('o', [['method', 1]])],
    ['logged all', log('o', [['method', 1], ['protocol', 1], ['hostname', 1], ['path', 1], ['query', 5], ['headers', obj([])]])], ['regexp-like', obj([['method', U], ['protocol', U], ['hostname', U], ['path', U], ['query', arr()], ['headers', arr()]])],
    ['logged response', log('o', [['statusCode', 5], ['headers', null]])], ['logged response string', log('o', [['statusCode', '5'], ['headers', null]])]]) {
    add({ name: `R isInstance ${n}`, steps: [{ call: 'protocol-http/HttpRequest.isInstance', args: [v] }, { call: 'protocol-http/HttpResponse.isInstance', args: [v] }] });
  }
  for (const [n, o] of [['string', 'abc'], ['number', 5], ['true', true], ['symbol', sym('x')], ['array', arr(1)], ['headers array', obj([['headers', arr()]])], ['headers NaN', obj([['headers', NaN_]])], ['none', undefined]]) {
    add({ name: `R HttpResponse ${n}`, steps: [{ new: 'protocol-http/HttpResponse', args: o === undefined ? [] : [o] }] });
  }
  for (const [n, o] of [['string', 'abc'], ['number', 5], ['true', true], ['symbol', sym('x')], ['array', arr(1)], ['none', undefined], ['bigint', big(1)], ['typed array', u8([1])], ['set', set(1)]]) {
    add({ name: `R HttpRequest of ${n}`, steps: [{ new: 'protocol-http/HttpRequest', args: o === undefined ? [] : [o] }] });
  }
  for (const [n, v] of [['string', 'ab'], ['bigint', big(12)], ['-0', NZERO], ['1e21', 1e21], ['NaN', NaN_], ['array of two', arr('a', 'b')], ['nested', arr(arr('ab'))], ['false', false], ['typed array', u8([1, 2])], ['Go slice', slice('ab')], ['surrogates', units([0x61, 0xD800])],
    ['set', set(1)], ['error', err('Error', 'ab')], ['none', undefined], ['a0', 'a0'], ['00', '00'], ['a--', 'a--'], ['a-.-9', 'a-.-9'], ['A', 'aAa'], ['newline end', 'ab\n'], ['two', '9z']]) {
    add({ name: `R isValidHostname ${n}`, steps: [{ call: 'protocol-http/isValidHostname', args: v === undefined ? [] : [v] }] });
  }
  for (const [n, rc, steps, fns] of [
    ['handler a string', obj([['httpHandler', 'str']]), [M('c', 'updateHttpClientConfig', 'k', 'v'), M('c', 'httpHandlerConfigs')], {}],
    ['handler 0', obj([['httpHandler', 0]]), [M('c', 'updateHttpClientConfig', 'k', 'v'), M('c', 'httpHandlerConfigs')], {}],
    ['handler method not a function', obj([['httpHandler', obj([['updateHttpClientConfig', 5], ['httpHandlerConfigs', null]])]]), [M('c', 'updateHttpClientConfig', 'k', 'v'), M('c', 'httpHandlerConfigs')], {}],
    ['undefined config', U, [M('c', 'httpHandler'), M('c', 'setHttpHandler', 1), M('c', 'updateHttpClientConfig'), M('c', 'httpHandlerConfigs')], {}],
    ['symbol config', sym('c'), [M('c', 'setHttpHandler', 1), M('c', 'httpHandler')], {}],
    ['bigint config', big(7), [M('c', 'setHttpHandler', 1)], {}],
    ['true config', true, [M('c', 'setHttpHandler', 1)], {}],
    ['surrogate string config', units([0xD800]), [M('c', 'setHttpHandler', 1)], {}],
    ['NaN config', NaN_, [M('c', 'setHttpHandler', 1)], {}],
    ['-0 config', NZERO, [M('c', 'setHttpHandler', 1)], {}],
    ['long string config', 'x'.repeat(200), [M('c', 'setHttpHandler', 1)], {}],
    ['logged handler', obj([['httpHandler', log('h', [['updateHttpClientConfig', fn('u')], ['httpHandlerConfigs', fn('g')]])]]), [M('c', 'updateHttpClientConfig', 'k'), M('c', 'httpHandlerConfigs', 9)], { u: { seq: [ret(1)] }, g: { seq: [ret(2)] } }],
    ['resolve of itself', obj([['httpHandler', 7]]), [{ call: 'protocol-http/resolveHttpHandlerRuntimeConfig', args: [ref('c')] }], {}],
  ]) {
    add({ name: `R handler config ${n}`, vals: [['rc', rc]], fns, steps: [{ call: 'protocol-http/getHttpHandlerExtensionConfiguration', args: [ref('rc')], as: 'c' }, ...steps] });
  }
  for (const [n, v, fns] of [['number', 5, {}], ['undefined', U, {}], ['httpHandler not a function', obj([['httpHandler', 5]]), {}], ['logged', log('o', [['httpHandler', fn('h')]]), { h: { seq: [ret('H')] } }],
    ['throwing', obj([['httpHandler', fn('h')]]), { h: { seq: [thr('T')] } }]]) {
    call(`R resolveHttpHandlerRuntimeConfig ${n}`, 'protocol-http/resolveHttpHandlerRuntimeConfig', [v], { fns });
  }

  // ---- querystring-parser -----------------------------------------------------------------
  const qs = (n, v, fns = {}) => call(`R parseQueryString ${n}`, 'querystring-parser/parseQueryString', [v], { fns });
  const R = (splitRet) => ({ r: { seq: [ret(obj([['split', fn('s')]]))] }, s: { seq: [ret(splitRet)] } });
  const RP = (...pairRets) => Object.assign(R(arr(...pairRets.map(() => obj([['split', fn('p')]])))), { p: { seq: pairRets.map(ret) } });
  const rep = obj([['replace', fn('r')]]);
  qs('typed array', u8([1]));
  qs('true', true);
  qs('symbol', sym('q'));
  qs('bigint', big(1));
  qs('none', U);
  qs('replace not a function', obj([['replace', 5]]));
  qs('replace returning an array', rep, { r: { seq: [ret(arr('a=1'))] } });
  qs('replace returning true', rep, { r: { seq: [ret(true)] } });
  qs('replace returning a symbol', rep, { r: { seq: [ret(sym('x'))] } });
  qs('replace returning NaN', rep, { r: { seq: [ret(NaN_)] } });
  qs('replace returning null', rep, { r: { seq: [ret(null)] } });
  qs('replace returning a typed array', rep, { r: { seq: [ret(u8([1]))] } });
  qs('replace returning a string with ?', rep, { r: { seq: [ret('?a=1')] } });
  qs('split returning a typed array', rep, R(u8([1])));
  qs('split returning a set of strings', rep, R(set('a=1', 'b=2', 'a=3')));
  qs('split returning a map', rep, R(map(['a=1', 'b=2'])));
  qs('split returning a Go slice', rep, R(slice('x=1', 'y')));
  qs('split returning null', rep, R(null));
  qs('split returning undefined', rep, R(U));
  qs('split returning true', rep, R(true));
  qs('split returning an object', rep, R(obj([])));
  qs('split returning a function', rep, Object.assign(R(fn('g')), { g: { seq: [ret(U)] } }));
  qs('split returning a symbol', rep, R(sym('z')));
  qs('split returning a bigint', rep, R(big(3)));
  qs('split returning an empty string', rep, R(''));
  qs('split returning a surrogate string', rep, R(units([0xD83D, 0xDE00, 0xD83D, 0x61])));
  qs('split not a function', rep, { r: { seq: [ret(obj([['split', 5]]))] } });
  qs('split undefined on an object', rep, { r: { seq: [ret(obj([]))] } });
  qs('pair split typed array', rep, RP(u8([1, 2, 3])));
  qs('pair split bytes', rep, RP(bytes([4, 5])));
  qs('pair split bigint array', rep, RP(ta('BigInt64Array', ab([1, 0, 0, 0, 0, 0, 0, 0, 2, 0, 0, 0, 0, 0, 0, 0]), 0)));
  qs('pair split float array', rep, RP(ta('Float64Array', ab([0, 0, 0, 0, 0, 0, 0xF8, 0x3F, 0, 0, 0, 0, 0, 0, 0, 0]), 0)));
  qs('pair split values of every kind', rep, RP(arr('k0', 0), arr('k1', false), arr('k2', NaN_), arr('k3', ''), arr('k4', U), arr('k5', null), arr('k6', obj([])), arr('k7', arr('%41', 'b')),
    arr('k8', 12), arr('k9', true), arr('k10', big(0)), arr('k11', big(5)), arr('k12', NZERO)));
  qs('pair split symbol key', rep, RP(arr(sym('k'), 'v')));
  qs('pair split symbol value', rep, RP(arr('k', sym('v'))));
  qs('pair split null key', rep, RP(arr(null, 'v'), arr(U, 'w'), arr(), arr(true), arr(arr('a', 'b'))));
  qs('pair split percent key number', rep, RP(arr('%41', '%zz')));
  qs('pair split Go slice', rep, RP(slice('gk', 'gv')));
  qs('pair split set of one', rep, RP(set('only')));
  qs('pair split map', rep, RP(map(['mk', 'mv'], ['x', 'y'])));
  qs('pair split string of one', rep, RP('z'));
  qs('pair split empty string', rep, RP(''));
  qs('pair split surrogates', rep, RP(units([0xD83D, 0xDE00, 0xDE00])));
  qs('pair split lone high then low', rep, RP(units([0xD83D]), units([0xDE00, 0xD83D])));
  qs('pair split object with split', rep, RP(obj([['length', 2], ['0', 'a'], ['1', 'b']])));
  qs('pair split a deferred', rep, RP(ref('d')));
  qs('repeated values of kinds', rep, RP(arr('k', 0), arr('k', false), arr('k', 'x'), arr('__proto__', 0), arr('__proto__', 1), arr('1', 'one'), arr('length', 'L'), arr('0', 'zero'), arr('0', 'again')));
  for (const s of ['a=1&a', 'a&a=1&a', '__proto__', '__proto__&__proto__', '__proto__=1&__proto__&__proto__=3&2=x&3=y&length&length', '__proto__=a&at=1&concat&with=2&toSorted&findLast=3&values&keys=k&entries&constructor=c&constructor',
    '__proto__=a&hasOwnProperty=1&valueOf&valueOf=2&isPrototypeOf', '__proto__=a&__proto__=b&1&1=x&0&0', 'a=1&b=2&a=3&b=4&a=5', '%5F%5Fproto%5F%5F=x&__proto__=y', '__PROTO__=x', '?', '?&', '?=&=', 'a==b', 'a=b&=c&=d',
    '%E0%A4%A', '%ff', '%C3%28', 'a=%f0%9f%98%80', 'a=%F0%9F%98', '%u0041=1', 'a=1;b=2', 'a[]=1&a[]=2', ' a = b ', 'a\u0000=b', '=&=&=', '__proto__=%00', '__proto__=a&toString&toString=1&toString=2',
    '__proto__=a&group=1&groupBy=2&findLastIndex&flat&flatMap&copyWithin&fill&lastIndexOf&reduceRight&toReversed&toSpliced&toLocaleString&unshift&shift&splice&sort&reverse&pop&some&every&filter&forEach&join&includes&indexOf&slice&map&reduce&find&findIndex',
    '__proto__=a&__defineGetter__&__defineSetter__&__lookupGetter__&__lookupSetter__&propertyIsEnumerable&toLocaleString', 'length=1', 'push=1&pop', '0=a', '__proto__=a&-1=x&-0=y&01=z&1.5=w&4294967295=q&4294967294=r',
    '__proto__=a&__proto__=b&__proto__=c&3=x&2=y', 'a=%2525', 'a=%26&b=%3D', '+=+', 'a=1&&b=2&', 'A=1&a=2', 'É=1&é=2']) qs(`string ${JSON.stringify(s)}`, s);
  qs('surrogate halves', units([0xD83D, 0x3D, 0xDE00, 0x26, 0xD83D, 0x3D, 0xD83D, 0xDE00]));
  qs('surrogate across the split', units([0x61, 0x3D, 0xD83D, 0x26, 0xDE00]));
  qs('escape after a surrogate', units([0xD83D, 0x25, 0x34, 0x31, 0x3D, 0xDE00, 0x25, 0x34, 0x32]));

  // ---- url-parser ---------------------------------------------------------------------------
  const pu = (n, v, fns = {}) => call(`R parseUrl ${n}`, 'url-parser/parseUrl', [v], { fns });
  pu('none', U);
  pu('bigint', big(1));
  pu('function', fn('f'), { f: { seq: [ret(U)] } });
  pu('typed array', u8([1]));
  pu('set', set(1));
  pu('port 0', obj([['port', 0]]));
  pu('port "0"', obj([['port', '0']]));
  pu('port true', obj([['port', true]]));
  pu('port array', obj([['port', arr('12', '13')]]));
  pu('port object', obj([['port', obj([])]]));
  pu('port bigint', obj([['port', big(443)]]));
  pu('port hex', obj([['port', '0X1f']]));
  pu('port spaces', obj([['port', '\t\n 80 ']]));
  pu('port signs', obj([['port', '-80']]));
  pu('port plus', obj([['port', '+80x']]));
  pu('port huge', obj([['port', '99999999999999999999999']]));
  pu('port 1e3', obj([['port', 1e21]]));
  pu('port NaN number', obj([['port', NaN_]]));
  pu('port Infinity', obj([['port', INF]]));
  pu('port -0', obj([['port', NZERO]]));
  pu('port nbsp', obj([['port', '\u00a080']]));
  pu('port bom', obj([['port', '\ufeff80']]));
  pu('port 0.5', obj([['port', 0.5]]));
  pu('port 0b', obj([['port', '0b11']]));
  pu('port 1_000', obj([['port', '1_000']]));
  pu('search array', obj([['search', arr('?a=1')]]));
  pu('search true', obj([['search', true]]));
  pu('search symbol', obj([['search', sym('s')]]));
  pu('search "?"', obj([['search', '?']]));
  pu('search "a=1"', obj([['search', 'a=1']]));
  pu('search and port throwing order', obj([['search', 5], ['port', sym('p')]]));
  pu('string object order', log('o', [['search', '?a'], ['port', '8']]));
  pu('URL with everything', { $: 'url', v: 'https://u:p@h.example:8443/a/b?x=1&x=2&__proto__=z#frag' });
  pu('URL file', { $: 'url', v: 'file:///C:/x?y' });
  pu('URL opaque', { $: 'url', v: 'mailto:a@b?subject=s' });
  pu('URL ipv6', { $: 'url', v: 'http://[::ffff:1.2.3.4]:80/' });

  // ---- property-provider ----------------------------------------------------------------------
  const pe = (n, steps, fns = {}, vals = []) => add({ name: `R perr ${n}`, fns, vals, steps });
  const NEW = (cls, ...args) => ({ new: `property-provider/${cls}`, args });
  const FROM = (cls, ...args) => ({ call: `property-provider/${cls}.from`, args });
  pe('no arguments', [NEW('ProviderError')]);
  pe('message kinds', [NEW('ProviderError', true), NEW('ProviderError', arr(1, 2)), NEW('ProviderError', big(5)), NEW('ProviderError', NZERO), NEW('ProviderError', NaN_), NEW('ProviderError', units([0xD800])), NEW('ProviderError', err('Error', 'in'))]);
  pe('options kinds', [NEW('ProviderError', 'm', arr()), NEW('ProviderError', 'm', set(1)), NEW('ProviderError', 'm', sym('o')), NEW('ProviderError', 'm', big(0)), NEW('ProviderError', 'm', NaN_), NEW('ProviderError', 'm', 1),
    NEW('ProviderError', 'm', u8([1])), NEW('ProviderError', 'm', err('Error', 'x')), NEW('ProviderError', 'm', ref('L2'))], {}, [['L2', obj([['tryNextLink', U], ['logger', U]])]]);
  pe('tryNextLink values', [NEW('ProviderError', 'm', obj([['tryNextLink', NaN_]])), NEW('ProviderError', 'm', obj([['tryNextLink', '']])), NEW('ProviderError', 'm', obj([['tryNextLink', obj([])]])), NEW('ProviderError', 'm', obj([['tryNextLink', U]])),
    NEW('TokenProviderError', 'm', obj([['tryNextLink', sym('t')]]))]);
  pe('logger kinds', [NEW('ProviderError', 'm', obj([['logger', 5]])), NEW('ProviderError', 'm', obj([['logger', true]])), NEW('ProviderError', 'm', obj([['logger', sym('l')]])), NEW('ProviderError', 'm', obj([['logger', arr()]])),
    NEW('ProviderError', 'm', obj([['logger', fn('lf')]])), NEW('ProviderError', 'm', obj([['logger', obj([['debug', U]])]])), NEW('ProviderError', 'm', obj([['logger', obj([['debug', 0]])]])), NEW('ProviderError', 'm', obj([['logger', obj([['debug', '']])]])),
    NEW('ProviderError', 'm', obj([['logger', obj([['debug', obj([])]])]])), NEW('ProviderError', 'm', obj([['logger', 0]])), NEW('ProviderError', 'm', obj([['logger', '']])), NEW('ProviderError', 'm', obj([['logger', false]]))], { lf: { seq: [ret(U)] } });
  pe('logger debug with messages', [NEW('ProviderError', U, obj([['logger', ref('L')]])), NEW('ProviderError', null, obj([['logger', ref('L')], ['tryNextLink', 0]])), NEW('CredentialsProviderError', arr('a', 'b'), obj([['logger', ref('L')], ['tryNextLink', 'x']])),
    NEW('TokenProviderError', units([0xDC00]), obj([['logger', ref('L')]])), NEW('ProviderError', 5, obj([['logger', log('lg', [['debug', fn('debug')]])]]))], { debug: { seq: [ret(U)] } }, [['L', obj([['debug', fn('debug')]])]]);
  pe('logger debug throwing', [NEW('ProviderError', 'm', obj([['logger', ref('L')]]))], { debug: { seq: [thr('D')] } }, [['L', obj([['debug', fn('debug')]])]]);
  pe('symbol message with a logger', [NEW('ProviderError', sym('m'), log('o', [['logger', ref('L')]]))], { debug: { seq: [ret(U)] } }, [['L', obj([['debug', fn('debug')]])]]);
  pe('logged options false', [NEW('ProviderError', 'm', log('o', [['logger', null], ['tryNextLink', false]]))]);
  for (const [n, src, fns] of [['function', fn('f'), { f: { seq: [ret(U)] } }], ['set', set(1), {}], ['map', map([1, 2]), {}], ['typed array', u8([5, 6]), {}], ['bytes', bytes([5, 6]), {}], ['true', true, {}], ['symbol', sym('x'), {}], ['bigint', big(1), {}],
    ['Go slice', slice('x', 'y'), {}], ['RangeError', err('RangeError', 'r'), {}], ['surrogate string', units([0xD83D, 0xDE00, 0xD800]), {}], ['array with message index', arr('a'), {}],
    ['object with index keys', obj([['b', 1], ['1', 'one'], ['0', 'zero'], ['message', 'M'], ['name', 'NN']]), {}],
    ['object with a proto key', obj([['__proto__', 'p'], ['message', 'pm'], ['z', 1]]), {}],
    ['object with stack and message kinds', obj([['message', 5], ['stack', 7], ['name', null], ['tryNextLink', U]]), {}],
    ['object with message undefined', obj([['message', U], ['a', 1]]), {}],
    ['object with symbol message', obj([['message', sym('sm')]]), {}],
    ['object with toString-named keys', obj([['toString', 1], ['constructor', 2], ['hasOwnProperty', 3], ['message', 'm']]), {}],
    ['logged with extras', log('o', [['message', 'lm'], ['x', 1], ['name', 'LN'], ['stack', 's']]), {}],
    ['thenable', thenable('th'), { th: { seq: [ret(U)] } }], ['a URL', { $: 'url', v: 'http://a/' }, {}], ['a deferred', ref('d'), {}],
    ['an ArrayBuffer', ab([1]), {}], ['a DataView', dv(ab([1]), 0), {}], ['-0', NZERO, {}], ['empty string', '', {}]]) {
    add({ name: `R from ${n}`, fns, vals: [['d', deferred('d')]], steps: [FROM('ProviderError', src), FROM('CredentialsProviderError', src, false), FROM('TokenProviderError', src, obj([['tryNextLink', 0]]))] });
  }
  pe('from chain of errors', [{ new: 'property-provider/TokenProviderError', args: [U, false], as: 'a' }, { call: 'property-provider/ProviderError.from', args: [ref('a')], as: 'b' },
    { call: 'property-provider/CredentialsProviderError.from', args: [ref('b'), obj([['tryNextLink', null]])], as: 'c' }, { call: 'property-provider/ProviderError.from', args: [obj([['message', 'late'], ['q', 1]])], as: 'd' },
    { call: 'property-provider/TokenProviderError.from', args: [ref('d')], as: 'e' }, { call: 'protocol-http/HttpRequest.clone', args: [obj([['headers', ref('e')], ['query', ref('e')]])] }]);
  pe('from an error without a message then with one', [{ new: 'property-provider/ProviderError', args: [], as: 'a' }, { call: 'property-provider/ProviderError.from', args: [obj([['message', 'x']])], as: 'withm' },
    { call: 'property-provider/ProviderError.from', args: [ref('a')], as: 'b' }, { call: 'property-provider/ProviderError.from', args: [obj([['a', 1]])], as: 'nom' },
    { call: 'property-provider/ProviderError.from', args: [obj([['message', 'M2'], ['name', 'X']])], as: 'm2' }, { call: 'property-provider/ProviderError.from', args: [ref('nom')], as: 'c' },
    { call: 'property-provider/ProviderError.from', args: [ref('withm')], as: 'c3' }, { call: 'protocol-http/HttpRequest.isInstance', args: [ref('withm')] }]);
  // chain
  const CH = (n, providers, fns, extra = [], vals = []) => add({ name: `R chain ${n}`, vals: [['d1', deferred('d1')], ['d2', deferred('d2')], ...vals], fns,
    steps: [{ new: 'property-provider/ProviderError', args: ['next', true], as: 'peTrue' }, { call: 'property-provider/chain', args: providers, as: 'c' }, { invoke: 'c', args: [1, 2], as: 'r1' }, ...extra] });
  CH('throws undefined', [fn('a'), fn('b')], { a: { seq: [thr(U)] }, b: { seq: [ret('B')] } });
  CH('throws 0', [fn('a'), fn('b')], { a: { seq: [thr(0)] }, b: { seq: [ret('B')] } });
  CH('throws true', [fn('a'), fn('b')], { a: { seq: [thr(true)] }, b: { seq: [ret('B')] } });
  CH('throws a symbol', [fn('a'), fn('b')], { a: { seq: [thr(sym('e'))] }, b: { seq: [ret('B')] } });
  CH('throws an array', [fn('a'), fn('b')], { a: { seq: [thr(arr())] }, b: { seq: [ret('B')] } });
  CH('throws a credentials error', [fn('a'), fn('b')], { a: { seq: [thr(ref('ce'))] }, b: { seq: [ret('B')] } }, [], []);
  CH('rejects with a thenable', [fn('a'), fn('b')], { a: { seq: [ret(ref('d1'))] }, b: { seq: [ret('B')] }, th: { seq: [ret(U)] } }, [{ settle: 'd1', how: 'reject', with: obj([['tryNextLink', true]]) }]);
  CH('resolves with a promise', [fn('a')], { a: { seq: [ret(ref('d1'))] } }, [{ settle: 'd1', how: 'resolve', with: ref('d2') }, { settle: 'd2', how: 'resolve', with: 'inner' }]);
  CH('resolves with a rejected promise then next', [fn('a'), fn('b')], { a: { seq: [ret(ref('d1'))] }, b: { seq: [ret('B')] } }, [{ settle: 'd1', how: 'resolve', with: ref('d2') }, { settle: 'd2', how: 'reject', with: ref('peTrue') }]);
  CH('three providers', [fn('a'), fn('b'), fn('c')], { a: { seq: [thr(ref('peTrue'))] }, b: { seq: [ret(ref('d1'))] }, c: { seq: [ret('C')] } }, [{ settle: 'd1', how: 'reject', with: ref('peTrue') }, { invoke: 'c', args: [], as: 'r2' }]);
  CH('null and undefined providers', [null], {});
  CH('provider an object', [obj([])], {});
  CH('provider a string after a pass', [fn('a'), 'str'], { a: { seq: [thr(ref('peTrue'))] } });
  CH('logged error passing', [fn('a'), fn('b')], { a: { seq: [thr(log('o', [['tryNextLink', 'y']]))] }, b: { seq: [thr(log('o2', [['tryNextLink', U]]))] } });
  CH('error tryNextLink on plain error', [fn('a'), fn('b')], { a: { seq: [thr(err('TypeError', 't'))] }, b: { seq: [ret('B')] } });
  CH('provider returning a function', [fn('a')], { a: { seq: [ret(fn('b'))] }, b: { seq: [ret('B')] } });
  CH('provider returning undefined', [fn('a')], { a: { seq: [ret(U)] } });
  CH('thenable calling both', [fn('a'), fn('b')], { a: { seq: [ret(thenable('then'))] }, then: { seq: [{ callArg: 1, args: [ref('peTrue')], ret: U }] }, b: { seq: [ret(thenable('then2'))] }, then2: { seq: [{ callArg: 0, args: ['T2'], throw: 'ignored' }] } });
  CH('thenable throwing', [fn('a'), fn('b')], { a: { seq: [ret(thenable('then'))] }, then: { seq: [thr(ref('peTrue'))] }, b: { seq: [ret('B')] } });
  add({ name: 'R chain order of settlements', vals: [['d1', deferred('d1')], ['d2', deferred('d2')]], fns: { a: { seq: [ret(ref('d1')), ret('A2')] }, b: { seq: [ret(ref('d2'))] }, x: { seq: [ret(1)] } },
    steps: [{ call: 'property-provider/chain', args: [fn('a')], as: 'c1' }, { call: 'property-provider/chain', args: [fn('b')], as: 'c2' }, { call: 'property-provider/fromStatic', args: [ref('d1')], as: 's' },
      { call: 'util-middleware/normalizeProvider', args: [ref('d2')], as: 'np' },
      { group: [{ invoke: 'c1', args: [], as: 'r1' }, { invoke: 'c2', args: [], as: 'r2' }, { invoke: 's', args: [], as: 'r3' }, { invoke: 'np', args: [], as: 'r4' }, { invoke: 'c1', args: [], as: 'r5' }] },
      { group: [{ settle: 'd2', how: 'resolve', with: 'D2' }, { settle: 'd1', how: 'reject', with: 'D1' }] }] });
  // memoize
  const MEM = (n, args, fns, steps, vals = []) => add({ name: `R memoize ${n}`, vals: [['d1', deferred('d1')], ['d2', deferred('d2')], ['d3', deferred('d3')], ...vals], fns, steps: [{ call: 'property-provider/memoize', args, as: 'm' }, ...steps] });
  const inv = (as, args = []) => ({ invoke: 'm', args, as });
  MEM('undefined requiresRefresh explicit', [fn('p'), U, fn('req')], { p: { seq: [ret('A'), ret('B')] }, req: { seq: [ret(false)] } }, [inv('r1'), inv('r2')]);
  MEM('isExpired 0', [fn('p'), 0], { p: { seq: [ret('A')] } }, [inv('r1')]);
  MEM('isExpired false then call', [fn('p'), false, fn('req')], { p: { seq: [ret('A')] }, req: { seq: [ret(false)] } }, [inv('r1'), inv('r2')]);
  MEM('isExpired returns a promise', [fn('p'), fn('exp')], { p: { seq: [ret('A'), ret('B'), ret('C')] }, exp: { seq: [ret(ref('d1')), ret(0)] } }, [inv('r1'), inv('r2'), inv('r3')]);
  MEM('requiresRefresh throws', [fn('p'), fn('exp'), fn('req')], { p: { seq: [ret('A'), ret('B')] }, exp: { seq: [ret(false)] }, req: { seq: [thr('R'), ret(true)] } }, [inv('r1'), inv('r2'), inv('r3')]);
  MEM('requiresRefresh sees each value', [fn('p'), fn('exp'), fn('req')], { p: { seq: [ret('A'), ret('B'), ret('C')] }, exp: { seq: [ret(true), ret(true), ret(false)] }, req: { seq: [ret(true), ret('yes'), ret(0)] } }, [inv('r1'), inv('r2'), inv('r3'), inv('r4')]);
  MEM('constant then forced', [fn('p'), fn('exp'), fn('req')], { p: { seq: [ret('A'), ret('B'), ret('C')] }, exp: { seq: [ret(false)] }, req: { seq: [ret(false), ret(true)] } },
    [inv('r1'), inv('r2'), inv('r3', [obj([['forceRefresh', 'y']])]), inv('r4'), inv('r5', [obj([['forceRefresh', true]])])]);
  MEM('provider rejects first', [fn('p'), fn('exp')], { p: { seq: [ret(ref('d1')), ret('B')] }, exp: { seq: [ret(false)] } }, [inv('r1'), inv('r2'), { settle: 'd1', how: 'reject', with: 'E1' }, inv('r3'), inv('r4')]);
  MEM('provider throws with isExpired', [fn('p'), fn('exp')], { p: { seq: [thr('T'), ret('B')] }, exp: { seq: [ret(false)] } }, [inv('r1'), inv('r2')]);
  MEM('provider returns thenables', [fn('p')], { p: { seq: [ret(thenable('t1')), ret(thenable('t2'))] }, t1: { seq: [{ callArg: 1, args: ['TE'] }] }, t2: { seq: [{ callArg: 0, args: ['TV'] }] } }, [inv('r1'), inv('r2'), inv('r3')]);
  MEM('provider resolves undefined', [fn('p')], { p: { seq: [ret(U), ret('B')] } }, [inv('r1'), inv('r2'), inv('r3', [obj([['forceRefresh', 1]])])]);
  MEM('provider resolves to a promise of a promise', [fn('p')], { p: { seq: [ret(ref('d1'))] } }, [inv('r1'), { settle: 'd1', how: 'resolve', with: ref('d2') }, inv('r2'), { settle: 'd2', how: 'resolve', with: 'deep' }, inv('r3')]);
  MEM('forced during pending', [fn('p')], { p: { seq: [ret(ref('d1')), ret(ref('d2')), ret('C')] } },
    [inv('r1'), inv('r2', [obj([['forceRefresh', true]])]), { settle: 'd1', how: 'resolve', with: 'D1' }, inv('r3', [obj([['forceRefresh', true]])]), inv('r4'), { settle: 'd2', how: 'resolve', with: 'D2' }, inv('r5')]);
  MEM('group of four with isExpired', [fn('p'), fn('exp'), fn('req')], { p: { seq: [ret('A'), ret(ref('d1')), ret('C'), ret('D')] }, exp: { seq: [ret(true), ret(false), ret(true)] }, req: { seq: [ret(true)] } },
    [{ group: [inv('r1'), inv('r2'), inv('r3', [obj([['forceRefresh', 1]])]), inv('r4')] }, { group: [{ settle: 'd1', how: 'resolve', with: 'D1' }, inv('r5'), inv('r6')] }, inv('r7')]);
  MEM('group rejected refresh', [fn('p'), fn('exp')], { p: { seq: [ret('A'), ret(ref('d1')), ret(ref('d2'))] }, exp: { seq: [ret(true)] } },
    [{ group: [inv('r1'), inv('r2')] }, { group: [{ settle: 'd1', how: 'reject', with: 'E1' }, inv('r3')] }, { group: [inv('r4'), { settle: 'd2', how: 'resolve', with: 'D2' }] }, inv('r5')]);
  MEM('options kinds', [fn('p')], { p: { seq: [ret('A'), ret('B'), ret('C')] } }, [inv('r1', [5]), inv('r2', [true]), inv('r3', [sym('o')]), inv('r4', [arr()]), inv('r5', [obj([['forceRefresh', NaN_]])]), inv('r6', [obj([['forceRefresh', obj([])]])]), inv('r7', [fn('p')])]);
  MEM('no provider', [], {}, [inv('r1'), inv('r2')]);
  MEM('provider null with isExpired', [null, fn('exp')], { exp: { seq: [ret(true)] } }, [inv('r1')]);
  MEM('isExpired not a function', [fn('p'), 5], { p: { seq: [ret('A')] } }, [inv('r1'), inv('r2')]);
  MEM('isExpired a string and requiresRefresh false', [fn('p'), 'x', fn('req')], { p: { seq: [ret('A')] }, req: { seq: [ret(0)] } }, [inv('r1'), inv('r2')]);
  for (const [n, v, fns] of [['a function value', fn('g'), { g: { seq: [ret(1)] } }], ['a rejected deferred', ref('d1'), {}], ['a thenable throwing', thenable('th'), { th: { seq: [thr('X')] } }], ['null', null, {}], ['none', undefined, {}]]) {
    add({ name: `R fromStatic ${n}`, vals: [['d1', deferred('d1')]], fns, steps: [{ group: [{ call: 'property-provider/fromStatic', args: v === undefined ? [] : [v], as: 'p' }, { invoke: 'p', args: [], as: 'r1' }] },
      { settle: 'd1', how: n === 'a rejected deferred' ? 'reject' : 'resolve', with: 'no' }, { invoke: 'p', args: [], as: 'r2' }, { same: ['r1', 'r2'] }] });
    add({ name: `R normalizeProvider ${n}`, vals: [['d1', deferred('d1')]], fns, steps: [{ group: [{ call: 'util-middleware/normalizeProvider', args: v === undefined ? [] : [v], as: 'p' }, { invoke: 'p', args: [], as: 'r1' }] },
      { settle: 'd1', how: n === 'a rejected deferred' ? 'reject' : 'resolve', with: 'no' }, { invoke: 'p', args: [], as: 'r2' }, { same: ['r1', 'r2'] }] });
  }

  // ---- util-middleware, types ------------------------------------------------------------------
  for (const [n, v, fns] of [['array', arr(), {}], ['function', fn('f'), { f: { seq: [ret(U)] } }], ['set', set(), {}], ['typed array', u8([1]), {}], ['context NaN', obj([['__smithy_context', NaN_]]), {}],
    ['context null', obj([['__smithy_context', null]]), {}], ['context string', obj([['__smithy_context', 's']]), {}], ['empty string', '', {}], ['0', 0, {}], ['NaN', NaN_, {}], ['-0', NZERO, {}], ['false', false, {}],
    ['1e21', 1e21, {}], ['surrogate string', units([0xD800, 0x61]), {}], ['logged truthy', log('o', [['__smithy_context', 's']]), {}], ['logged missing', log('o', []), {}], ['a Field', ref('fld'), {}], ['none', undefined, {}]]) {
    add({ name: `R getSmithyContext ${n}`, fns, steps: [{ new: 'protocol-http/Field', args: [obj([['name', 'n']])], as: 'fld' }, { call: 'util-middleware/getSmithyContext', args: v === undefined ? [] : [v], as: 'a' }] });
  }
  for (const [n, rc] of [['array', arr()], ['true', true], ['symbol', sym('r')], ['bigint', big(1)], ['sha256 null md5 0', obj([['sha256', null], ['md5', 0]])], ['md5 false', obj([['md5', false]])], ['md5 NaN', obj([['md5', NaN_]])], ['none', undefined],
    ['typed array', u8([1])], ['sha256 undefined md5 null', obj([['sha256', U], ['md5', null]])]]) {
    add({ name: `R getDefaultClientConfiguration ${n}`, steps: [{ call: 'types/getDefaultClientConfiguration', args: rc === undefined ? [] : [rc], as: 'c' }, { method: 'c', name: 'checksumAlgorithms', args: [], as: 'list' },
      { call: 'types/resolveDefaultRuntimeConfig', args: [ref('c')], as: 'r' }, { method: 'c', name: 'addChecksumAlgorithm', args: [] }, { method: 'c', name: 'checksumAlgorithms', args: [] }, { call: 'types/resolveDefaultRuntimeConfig', args: [ref('c')] }] });
  }
  const ALG = (id, ctor) => obj([['algorithmId', fn(id)], ['checksumConstructor', fn(ctor)]]);
  for (const [n, list, fns] of [
    ['keys of kinds', arr(ALG('a', 'b'), ALG('a', 'b'), ALG('a', 'b'), ALG('a', 'b'), ALG('a', 'b'), ALG('a', 'b'), ALG('a', 'b'), ALG('a', 'b')), { a: { seq: [ret(1), ret(NZERO), ret(true), ret(NaN_), ret(arr(1, 2)), ret(big(7)), ret(1e21), ret('toString')] }, b: { seq: [ret(1), ret(2), ret(3), ret(4), ret(5), ret(6), ret(7), ret(8)] } }],
    ['proto key', arr(ALG('a', 'b'), ALG('a', 'b')), { a: { seq: [ret('__proto__'), ret('x')] }, b: { seq: [ret('str'), ret(2)] } }],
    ['index keys order', arr(ALG('a', 'b'), ALG('a', 'b'), ALG('a', 'b')), { a: { seq: [ret('b'), ret('10'), ret('9')] }, b: { seq: [ret(1), ret(2), ret(3)] } }],
    ['logged algorithm', arr(log('alg', [['algorithmId', fn('a')], ['checksumConstructor', fn('b')]])), { a: { seq: [ret('k')] }, b: { seq: [ret(1)] } }],
    ['id not a function', arr(obj([['algorithmId', 5], ['checksumConstructor', fn('b')]])), { b: { seq: [ret(1)] } }],
    ['constructor not a function', arr(obj([['algorithmId', fn('a')], ['checksumConstructor', 'x']])), { a: { seq: [ret('k')] } }],
    ['null element', arr(null), {}], ['list a number', 5, {}], ['list undefined', U, {}], ['list a function', fn('g'), { g: { seq: [ret(U)] } }], ['list bytes', bytes([1]), {}], ['empty set', set(), {}],
    ['forEach not a function', obj([['forEach', 5]]), {}], ['symbol key twice', arr(ALG('a', 'b'), ALG('a', 'b')), { a: { seq: [ret(ref('s'))] }, b: { seq: [ret(1), ret(2)] } }],
    ['key object throwing later', arr(ALG('a', 'b'), ALG('a', 'b')), { a: { seq: [ret(sym('fresh')), ret(ref('s'))] }, b: { seq: [ret(1), thr('ctor2')] } }],
  ]) {
    add({ name: `R resolveDefaultRuntimeConfig ${n}`, vals: [['s', sym('k')], ['cfg', obj([['checksumAlgorithms', fn('list')]])]], fns: Object.assign({ list: { seq: [ret(list)] } }, fns), steps: [{ call: 'types/resolveDefaultRuntimeConfig', args: [ref('cfg')] }] });
  }
  call('R resolveDefaultRuntimeConfig none', 'types/resolveDefaultRuntimeConfig', []);
  call('R resolveDefaultRuntimeConfig logged', 'types/resolveDefaultRuntimeConfig', [log('cfg', [['checksumAlgorithms', fn('list')]])], { fns: { list: { seq: [ret(arr())] } } });

}
{
  const pick = a => a[rnd(a.length)];
  const S = u => (String.fromCharCode(...u).isWellFormed() ? String.fromCharCode(...u) : units(u));

  // ---- fromArrayBuffer ---------------------------------------------------------------------
  const OFF = [['2**32', 2 ** 32], ['2**53', 2 ** 53], ['-2**53', -(2 ** 53)], ['1e308', 1e308], ['"0x2"', '0x2'], ['" 1 "', ' 1 '], ['"1e0"', '1e0'], ['""', ''], ['false', false], ['[]', arr()], ['[1,2]', arr(1, 2)], ['"abc"', 'abc'],
    ['3.999', 3.999], ['4.0001', 4.0001], ['0.5', 0.5], ['-0.9', -0.9], ['-1e-7', -1e-7], ['8', 8], ['Go slice', slice(1)], ['set', set(1)], ['fn', fn('f')], ['error', err('Error', 'e')], ['typed array', u8([2])], ['"-0"', '-0'], ['"Infinity"', 'Infinity']];
  const LEN = [['none'], ['2**32', 2 ** 32], ['2**53', 2 ** 53], ['-Infinity', NINF], ['"1e0"', '1e0'], ['""', ''], ['true', true], ['false', false], ['[]', arr()], ['[2]', arr(2)], ['"abc"', 'abc'], ['0.5', 0.5], ['3.5', 3.5], ['4.5', 4.5], ['-0.5', -0.5], ['{}', obj([])], ['NaN', NaN_], ['4', 4]];
  for (const [on, o] of OFF) for (const [ln, l] of LEN) {
    call(`R fromArrayBuffer offset ${on} length ${ln}`, 'util-buffer-from/fromArrayBuffer', ln === 'none' ? [ref('ab'), o] : [ref('ab'), o, l], { vals: [['ab', ab([10, 20, 30, 40])]], fns: { f: { seq: [ret(U)] } } });
  }
  for (const [on, o] of [['none'], ['0', 0], ['1', 1], ['-1', -1], ['NaN', NaN_], ['null', null], ['0.5', 0.5]]) for (const [ln, l] of [['none'], ['0', 0], ['1', 1], ['-1', -1], ['undefined', U], ['null', null]]) {
    if (on === 'none' && ln !== 'none') continue;
    call(`R fromArrayBuffer empty offset ${on} length ${ln}`, 'util-buffer-from/fromArrayBuffer', [ref('ab'), ...(on === 'none' ? [] : [o]), ...(ln === 'none' ? [] : [l])], { vals: [['ab', ab([])]] });
  }
  for (const [n, v] of [['logged', log('o', [['byteLength', 4]])], ['object with symbol byteLength', obj([['byteLength', sym('b')]])], ['object with string byteLength', obj([['byteLength', 'x']])], ['Float64Array', ta('Float64Array', ab([0, 0, 0, 0, 0, 0, 0, 0]), 0)],
    ['surrogate string', units([0xD800])], ['-0', NZERO], ['1e21', 1e21], ['nested array', arr(arr(1), arr(2, 3))], ['array with null', arr(null, U)], ['map', map([1, 2])], ['RangeError', err('RangeError', 'r')]]) {
    call(`R fromArrayBuffer of ${n}`, 'util-buffer-from/fromArrayBuffer', [v]);
    call(`R fromArrayBuffer of ${n} with a symbol offset`, 'util-buffer-from/fromArrayBuffer', [v, sym('o')]);
    call(`R fromArrayBuffer of ${n} with a bigint offset`, 'util-buffer-from/fromArrayBuffer', [v, big(1)]);
    call(`R fromArrayBuffer of ${n} with three`, 'util-buffer-from/fromArrayBuffer', [v, sym('o'), sym('l')]);
    call(`R fromString of ${n}`, 'util-buffer-from/fromString', [v, 'hex']);
  }
  // ---- fromString: random units through encodings (exact generator) ----------------------------
  const B64 = 'ABCDEFGHIJKLMNOPQRSTUVWXYZabcdefghijklmnopqrstuvwxyz0123456789+/-_';
  const HEX = '0123456789abcdefABCDEF';
  function unit(kind) {
    const k = rnd(100);
    if (kind === 'b64') return k < 70 ? B64.charCodeAt(rnd(B64.length)) : k < 80 ? 0x3D : k < 88 ? pick([0x20, 0x09, 0x0A, 0x0D, 0x0C, 0x0B, 0x00, 0xA0]) : k < 94 ? B64.charCodeAt(rnd(B64.length)) + 256 * (1 + rnd(255)) : k < 97 ? 0x3D + 256 * (1 + rnd(255)) : rnd(0x10000);
    if (kind === 'hex') return k < 85 ? HEX.charCodeAt(rnd(HEX.length)) : k < 92 ? HEX.charCodeAt(rnd(HEX.length)) + 256 * (1 + rnd(255)) : k < 96 ? pick([0x67, 0x47, 0x2F, 0x3A, 0x40, 0x60, 0x20]) : rnd(0x10000);
    return k < 40 ? 0x20 + rnd(0x5F) : k < 55 ? rnd(0x100) : k < 65 ? rnd(0x800) : k < 85 ? 0xD800 + rnd(0x800) : k < 95 ? pick([0xFFFD, 0xFFFE, 0xFFFF, 0xFEFF, 0x7F, 0x80, 0x7FF, 0x800, 0xD7FF, 0xE000]) : rnd(0x10000);
  }
  const ENC = ['utf8', 'ucs2', 'utf16le', 'latin1', 'ascii', 'base64', 'base64url', 'hex', 'BASE64', 'Hex', 'binary', 'utf-8', 'ucs-2', 'UTF-16LE'];
  for (let i = 0; i < 300; i++) {
    const kind = pick(['b64', 'b64', 'hex', 'any', 'any']);
    const len = rnd(18);
    const u = []; for (let j = 0; j < len; j++) u.push(unit(kind));
    const enc = kind === 'b64' ? pick(['base64', 'base64url', 'BASE64', 'latin1']) : kind === 'hex' ? pick(['hex', 'Hex', 'ucs2']) : pick(ENC);
    call(`R fromString random ${i}`, 'util-buffer-from/fromString', [S(u), enc]);
    if (kind === 'any') {
      call(`R node fromUtf8 random ${i}`, 'util-utf8/fromUtf8', [S(u)]);
      call(`R browser fromUtf8 random ${i}`, 'util-utf8 (browser)/fromUtf8', [S(u)]);
      call(`R node toBase64 string random ${i}`, 'util-base64/toBase64', [S(u)]);
      call(`R browser toBase64 string random ${i}`, 'util-base64 (browser)/toBase64', [S(u)]);
    }
    if (kind === 'b64') {
      call(`R node fromBase64 random ${i}`, 'util-base64/fromBase64', [S(u)]);
      call(`R browser fromBase64 random ${i}`, 'util-base64 (browser)/fromBase64', [S(u)]);
    }
  }
  // valid and nearly valid base64 of every shape
  for (let i = 0; i < 150; i++) {
    const groups = rnd(4);
    let s = '';
    for (let j = 0; j < groups * 4; j++) s += B64[rnd(64)];
    const tail = rnd(6);
    if (tail === 1) s += B64[rnd(64)] + B64[rnd(64)] + '==';
    if (tail === 2) s += B64[rnd(64)] + B64[rnd(64)] + B64[rnd(64)] + '=';
    if (tail === 3) s += B64[rnd(64)] + B64[rnd(64)];
    if (tail === 4) s += B64[rnd(64)] + '===';
    if (tail === 5) s += '====';
    if (rnd(5) === 0 && s.length) { const p = rnd(s.length); s = s.slice(0, p) + pick(['=', ' ', '-', '_', '\n', '.', 'é']) + s.slice(p + 1); }
    for (const pkg of ['util-base64', 'util-base64 (browser)']) call(`R ${pkg} fromBase64 shaped ${i}`, `${pkg}/fromBase64`, [s]);
  }
  // bytes
  function bytes_(len) {
    const b = [];
    while (b.length < len) {
      const k = rnd(100);
      if (k < 30) b.push(rnd(0x80));
      else if (k < 45) b.push(pick([0xC0, 0xC1, 0xC2, 0xDF, 0xE0, 0xE1, 0xEC, 0xED, 0xEE, 0xEF, 0xF0, 0xF1, 0xF3, 0xF4, 0xF5, 0xF7, 0xF8, 0xFB, 0xFC, 0xFD, 0xFE, 0xFF]));
      else if (k < 75) b.push(pick([0x80, 0x8F, 0x90, 0x9F, 0xA0, 0xBF]));
      else if (k < 80) b.push(0xEF, 0xBB, 0xBF);
      else if (k < 85) b.push(0xF0, 0x9F, 0x98, 0x80);
      else b.push(rnd(256));
    }
    return b.slice(0, len);
  }
  for (let i = 0; i < 200; i++) {
    const v = bytes_(rnd(14));
    for (const pkg of ['util-utf8', 'util-utf8 (browser)']) call(`R ${pkg} toUtf8 random ${i}`, `${pkg}/toUtf8`, [u8(v)]);
    for (const pkg of ['util-base64', 'util-base64 (browser)']) call(`R ${pkg} toBase64 random ${i}`, `${pkg}/toBase64`, [u8(v)]);
  }
  // views of every kind
  const buf16 = ab([1, 2, 3, 4, 5, 6, 7, 8, 9, 10, 11, 12, 13, 14, 15, 16]);
  const VIEWS = [];
  for (const kind of ['Int8Array', 'Uint8Array', 'Uint8ClampedArray', 'Int16Array', 'Uint16Array', 'Int32Array', 'Uint32Array', 'Float32Array', 'Float64Array', 'BigInt64Array', 'BigUint64Array']) {
    VIEWS.push([kind, ta(kind, buf16, 0)], [`${kind} at 8`, ta(kind, buf16, 8)], [`empty ${kind}`, ta(kind, buf16, 16)], [`negative ${kind}`, ta(kind, ab([255, 255, 255, 255, 255, 255, 255, 255, 0x80, 0, 0, 0x80, 0xF0, 0xBF, 0, 0xC0]), 0)]);
  }
  VIEWS.push(['DataView at 3 of 5', dv(buf16, 3, 5)], ['DataView at the end', dv(buf16, 16)], ['Uint8Array at 15', ta('Uint8Array', buf16, 15, 1)], ['Uint8Array of 0 at 16', ta('Uint8Array', buf16, 16, 0)]);
  for (const [n, v] of VIEWS) {
    for (const f of ['util-utf8/toUtf8', 'util-utf8 (browser)/toUtf8', 'util-utf8/toUint8Array', 'util-utf8 (browser)/toUint8Array', 'util-base64/toBase64', 'util-base64 (browser)/toBase64', 'util-base64/fromBase64', 'util-base64 (browser)/fromBase64',
      'util-utf8/fromUtf8', 'util-utf8 (browser)/fromUtf8', 'is-array-buffer/isArrayBuffer']) call(`R ${f} of ${n}`, f, [v]);
  }
  // objects that look like views
  const LIKE = [['numbers only', obj([['byteOffset', 0], ['byteLength', 0]])], ['with a typed-array buffer', obj([['byteOffset', 0], ['byteLength', 1], ['buffer', u8([65])]])], ['with a DataView buffer', obj([['byteOffset', 0], ['byteLength', 1], ['buffer', dv(ab([65]), 0)]])],
    ['fractional', obj([['byteOffset', 0.5], ['byteLength', 1.5], ['buffer', ab([65, 66, 67])]])], ['negative length', obj([['byteOffset', 1], ['byteLength', -1], ['buffer', ab([65, 66, 67])]])], ['Infinity length', obj([['byteOffset', 0], ['byteLength', INF], ['buffer', ab([65])]])],
    ['Infinity offset', obj([['byteOffset', INF], ['byteLength', 0], ['buffer', ab([65])]])], ['-0 offset', obj([['byteOffset', NZERO], ['byteLength', 1], ['buffer', ab([65])]])], ['buffer null', obj([['byteOffset', 0], ['byteLength', 0], ['buffer', null]])],
    ['buffer a string', obj([['byteOffset', 0], ['byteLength', 0], ['buffer', 'AAAA']])], ['buffer a symbol', obj([['byteOffset', 0], ['byteLength', 0], ['buffer', sym('b')]])], ['with length too', obj([['byteOffset', 0], ['byteLength', 2], ['buffer', ab([65, 66])], ['length', 1], ['0', 300]])],
    ['length a string', obj([['byteOffset', 0], ['byteLength', 0], ['length', '2'], ['0', 1], ['1', 2]])], ['length a bigint', obj([['byteOffset', 0], ['byteLength', 0], ['length', big(2)], ['0', 1]])], ['length an array', obj([['byteOffset', 0], ['byteLength', 0], ['length', arr(2)], ['0', 1], ['1', 2]])],
    ['length negative', obj([['length', -3], ['0', 1]])], ['length 2.5', obj([['length', 2.5], ['0', 1], ['1', 2], ['2', 3]])], ['length 3.5', obj([['length', 3.5], ['0', 1], ['1', 2], ['2', 3], ['3', 4]])], ['length 0.5', obj([['length', 0.5], ['0', 255]])],
    ['elements of kinds', obj([['length', 9], ['0', '65'], ['1', true], ['2', null], ['3', U], ['4', 1.9], ['5', -1], ['6', 2 ** 32 + 5], ['7', arr(7)], ['8', NaN_]])], ['bigint element', obj([['length', 1], ['0', big(1)]])], ['symbol element', obj([['length', 2], ['0', 1], ['1', sym('e')]])],
    ['object element', obj([['length', 1], ['0', obj([])]])], ['array of arrays', arr(arr(65), arr(), arr(1, 2))], ['array of strings', arr('65', '0x42', ' 67 ', 'x')], ['Go slice of numbers', slice(65, 66, 256)], ['set of numbers', set(65, 66)], ['map', map([65, 66])],
    ['logged', log('o', [['byteOffset', 0], ['byteLength', 2], ['length', 2], ['0', 65], ['1', 66], ['buffer', ab([65, 66])]])], ['logged array-like', log('o', [['length', 4], ['0', 1], ['1', 2], ['2', 3], ['3', 4]])], ['logged no numbers', log('o', [['byteOffset', '0']])]];
  for (const [n, v] of LIKE) for (const f of ['util-utf8/toUtf8', 'util-utf8 (browser)/toUtf8', 'util-utf8/toUint8Array', 'util-utf8 (browser)/toUint8Array', 'util-base64/toBase64', 'util-base64 (browser)/toBase64', 'util-base64/fromBase64', 'util-base64 (browser)/fromBase64']) {
    call(`R ${f} of object ${n}`, f, [v]);
  }
  // array-likes through the browser fromBase64
  const AL = [['letters', arr('Q', 'U', 'J', 'D')], ['eight', arr('Q', 'U', 'J', 'D', 'Q', 'Q', '=', '=')], ['numbers as letters', arr(1, 2, 3, 4)], ['mixed', arr('Q', 1, 'J', '=')], ['null', arr('Q', null, 'J', 'D')], ['object', arr('Q', obj([]), 'J', 'D')],
    ['two chars', arr('QU', 'J', 'D', 'A')], ['inherited names', arr('constructor', 'valueOf', '__proto__', 'hasOwnProperty')], ['toString then =', arr('toString', '=', '=', '=')], ['all =', arr('=', '=', '=', '=')], ['five', arr('Q', 'U', 'J', 'D', 'Q')], ['bool', arr(true, 'A', 'A', 'A')],
    ['Go slice letters', slice('Q', 'U', 'J', 'D')], ['Go slice short', slice('Q')], ['typed array digits', u8([1, 2, 3, 4])], ['typed array 8', u8([1, 2, 3, 4, 5, 6, 7, 8])], ['bytes digits', bytes([1, 2, 3, 4])], ['Float64Array', ta('Float64Array', ab([0, 0, 0, 0, 0, 0, 0xF0, 0x3F]), 0)],
    ['array-like with slice', obj([['length', 8], ['slice', fn('sl')], ['0', 'Q'], ['1', 'U'], ['2', 'J'], ['3', 'D'], ['4', 'Q'], ['5', 'Q'], ['6', '='], ['7', '=']])], ['array-like slice = then ==', obj([['length', 4], ['slice', fn('sl2')], ['0', 'Q'], ['1', 'U'], ['2', 'I'], ['3', '=']])],
    ['array-like slice not a function', obj([['length', 4], ['slice', 5]])], ['array-like no slice', obj([['length', 4]])], ['length 6 with slice', obj([['length', 6], ['slice', fn('sl3')], ['0', 'Q'], ['1', 'U'], ['2', 'J'], ['3', 'D'], ['4', 'Q'], ['5', 'Q']])],
    ['length -4 with slice', obj([['length', -4], ['slice', fn('sl3')]])], ['length NaN with slice', obj([['length', NaN_], ['slice', fn('sl3')]])], ['length "4" with slice', obj([['length', '4'], ['slice', fn('sl3')], ['0', 'Q'], ['1', 'U'], ['2', 'J'], ['3', 'D']])],
    ['length 1e300 with slice', obj([['length', 1e300], ['slice', fn('sl3')]])], ['length symbol', obj([['length', sym('l')], ['slice', fn('sl3')]])],
    ['slice returning objects', obj([['length', 4], ['slice', fn('sl4')], ['0', 'Q'], ['1', 'U'], ['2', 'J'], ['3', 'D']])]];
  for (const [n, v] of AL) for (const pkg of ['util-base64', 'util-base64 (browser)']) {
    call(`R ${pkg} fromBase64 of ${n}`, `${pkg}/fromBase64`, [v], { fns: { sl: { seq: [ret('=='), ret('=')] }, sl2: { seq: [ret('x='), ret('=')] }, sl3: { seq: [ret(''), ret('')] }, sl4: { seq: [ret(arr('=', '=')), ret(obj([]))] } } });
  }
  for (const s of ['=', '==', '===', '====', 'Q===', 'QQ==', 'QQQ=', 'QQQQ', '=QQQ', 'Q=QQ', 'QQ=Q', 'QQ=', 'Q==', 'QUJDQ', 'QUJDQQ', 'QUJDQQQ', 'QUJDQQ=', 'QUJD=', 'QUJD==', 'QUJD===', 'QUJD====', '=QUJ', '==QU', '===Q', 'Q=', 'QQ==QQ==', 'QQ=QQQ==', '\u{1F600}Q==', 'Q\u{1F600}', 'QQ\u{1F600}=']) {
    for (const pkg of ['util-base64', 'util-base64 (browser)']) call(`R ${pkg} fromBase64 pad ${JSON.stringify(s)}`, `${pkg}/fromBase64`, [s]);
  }
}
{
  // ---- what the review's mutation scan and its URL differential against Node showed uncovered ----
  // names that are no encoding, of each length getEncodingOps switches on, and each name in another case
  for (const e of ['x', 'he', 'heX', 'hey', 'hexx', 'utf9', 'ucs3', 'UCS3', 'utf-9', 'ascij', 'ucs-3', 'ASCIJ', 'latin2', 'binarz', 'base65', 'BASE65', 'utf16be', 'UTF16BE', 'utf-16be', 'UTF-16BE',
    'base64urk', 'BASE64URK', 'abcdefghij', 'Ascii', 'Ucs2', 'uCS-2', 'UTF16LE', 'Utf-16le', 'Latin1', 'BINARY', 'Base64Url', 'hEx', 'UTF-8', 'Base64', 'utf8\u0000', '\u212Aex', 'utf\u017F']) {
    call(`R fromString encoding ${JSON.stringify(e)}`, 'util-buffer-from/fromString', ['QUJD', e]);
  }
  // surrogates at the bounds of their ranges, alone and in pairs
  const SUR = [[0xD7FF], [0xD800], [0xDBFF], [0xDC00], [0xDFFF], [0xE000], [0xD800, 0xDC00], [0xD800, 0xDFFF], [0xDBFF, 0xDC00], [0xDBFF, 0xDFFF], [0xD7FF, 0xDC00], [0xD800, 0xE000],
    [0xD800, 0xDBFF], [0xDBFF, 0xDBFF], [0xDC00, 0xD800], [0xDFFF, 0xDC00], [0xDBFF, 0x41], [0x41, 0xDC00], [0xD800, 0xD800, 0xDC00], [0xD800, 0xDC00, 0xDC00], [0x41, 0xDBFF, 0xDFFF, 0x42],
    [0xDBFF, 0xDFFF, 0x3D, 0x3D], [0x51, 0x51, 0xDBFF, 0xDFFF], [0x3A, 0xD800], [0xDC00, 0x2F], [0xD800, 0x3A], [0x2F, 0xDC00],
    [0xDC00, 0xDC00], [0xDC00, 0xDFFF], [0xD800, 0xDC01], [0xD801, 0xDC00], [0xDBFE, 0xDFFE], [0x41, 0xD800],
    [0xDBFF, 0xE000], [0xD800, 0xFFFD], [0xD800, 0xDBFF, 0xE000], [0xD7FF, 0xDFFF]];
  for (const u of SUR) {
    const n = u.map(x => x.toString(16)).join(' ');
    const str = String.fromCharCode(...u);
    const v = str.isWellFormed() ? str : units(u);
    for (const e of ['utf8', 'ucs2', 'latin1', 'base64', 'hex']) call(`R fromString units ${n} ${e}`, 'util-buffer-from/fromString', [v, e]);
    for (const f of ['util-utf8/fromUtf8', 'util-utf8 (browser)/fromUtf8', 'util-utf8/toUint8Array', 'util-utf8 (browser)/toUint8Array', 'util-base64/toBase64', 'util-base64 (browser)/toBase64',
      'util-base64/fromBase64', 'util-base64 (browser)/fromBase64', 'querystring-parser/parseQueryString', 'protocol-http/isValidHostname']) call(`R ${f} of units ${n}`, f, [v]);
    add({ name: `R HttpRequest protocol and path of units ${n}`, steps: [{ new: 'protocol-http/HttpRequest', args: [obj([['protocol', v], ['path', v]])] }] });
  }
  // UTF-8 at the same bounds, and sequences cut at each length
  for (const b of [[0xED, 0x9F, 0xBF], [0xED, 0xA0, 0x80], [0xED, 0xAF, 0xBF], [0xED, 0xB0, 0x80], [0xED, 0xBF, 0xBF], [0xEE, 0x80, 0x80], [0xF4, 0x8F, 0xB0, 0x80], [0xF4, 0x8F, 0xBF, 0xBF],
    [0xF0, 0x90, 0x80, 0x80], [0xF0, 0x8F, 0x80, 0x80], [0xF4, 0x90], [0xF0, 0x90], [0xF0, 0x90, 0x80], [0xF0, 0x90, 0x80, 0x41], [0xE0, 0xA0], [0xE0, 0xA0, 0x41], [0xE0, 0x80, 0x80], [0xC2, 0x80],
    [0xC2, 0xC2, 0x80], [0xDF, 0x80, 0x80], [0xEF, 0xBB, 0xBF], [0xEF, 0xBB], [0xEF, 0xBB, 0xBF, 0xEF, 0xBB, 0xBF], [0x41, 0xEF, 0xBB, 0xBF], [0xF8, 0x88, 0x80, 0x80, 0x80], [0xC0, 0xAF], [0xE0, 0x9F, 0x80],
    [0x80, 0x80, 0x80], [0xF4, 0x8F, 0xBF, 0xC0], [0xF1, 0xC2, 0x80], [0xE1, 0xF0, 0x90, 0x80, 0x80]]) {
    for (const pkg of ['util-utf8', 'util-utf8 (browser)']) call(`R ${pkg} toUtf8 bytes ${b.map(x => x.toString(16)).join(' ')}`, `${pkg}/toUtf8`, [u8(b)]);
  }
  // URLs
  // sure: the generator's accept is cautious (it refuses a host that only holds "xn--" inside a label). A URL that
  // one of the lists below already gave is not added again.
  const url = (s, sure) => {
    if (!sure && !accept(s)) throw new Error('URL case needs IDNA: ' + JSON.stringify(s));
    const name = `R parseUrl ${JSON.stringify(s)}`;
    if (names.has(name)) return;
    const a = s.isWellFormed() ? s : units(Array.from({ length: s.length }, (_, i) => s.charCodeAt(i)));
    add({ name, steps: [{ call: 'url-parser/parseUrl', args: [a] }, { new: 'node/URL', args: [a] }] });
  };
  // Node keeps a file URL's only path segment when it starts with a drive letter (the URL Standard: when it is one)
  for (const s of ['file:///C:x/..', 'file:///C:x/../y', 'file:///a:b/%2e%2E/c', 'file:///c:x/y/../../..', 'file://host/C:x/..', 'file:C:x/..', 'file:/C:x/..', 'file:///C:/..', 'file:///C:/../x',
    'file:///C|x/..', 'file:///C|/x/../..', 'file:///ab:/..', 'file:///1:x/..', 'file:///C%3Ax/..', 'file:///C:x/./..', 'file:///C:x/%2e/%2E%2e/z', 'file:///C::/..', 'file:///C:/x/../../..',
    'file:///z:/../y/../../x', 'file:///C:x', 'file:///x/C:/..', 'file:///x/../C:y/..', 'file:///C:y/..?q#f', 'file://localhost/C:y/..', 'http://h/C:x/..', 'sc://h/C:x/..', 'sc:/C:x/..', 'ws://h/C:/..',
    'file:///C:x\\..', 'file:\\\\\\C:x\\..\\y', 'file:///C|', 'file:///C|x', 'file:///c|/', 'file://h/C|/..', 'file:C|/x/../..', 'file:c:', 'file:c|', 'file:c:/', 'file:/c|/x', 'file://c:/x', 'file://c|/x',
    'file://c:', 'file://C|', 'file://C|/', 'file://c:x/', 'file://ab|/', 'file:///cd|/..']) url(s);
  // hosts: IPv4 in every number form, IPv6, the forbidden code points, percent escapes
  const HOSTS = ['1.2.3.4', '0x7f.1', '0X7F.0x1', '017.0.0.1', '0x7f.0.0.0x1', '1.2.3', '1.2', '1', '0', '00', '0x', '0x.', '0X', '1.0x', '0x1.', '09', '08.1', '1.09', '0xffffffff', '0x100000000',
    '037777777777', '040000000000', '4294967295', '4294967296', '1.16777215', '1.16777216', '1.2.65535', '1.2.65536', '256.1.1.1', '1.256.1.1', '1.1.256.1', '1.1.1.256', '1.1.1.255.', '1.1.1.1..', '1.2.3.4.5',
    '1.2.3.4.', '0x1g', '1e2', '1_2', '+1', '-1', '1.-1', '..1', '0.', '0..', '00.00.00.00', '0x0.0x0', '1.2.3.0x', '1.2.3.08', '0xabcdefg', '99999999999999999999', '1.99999999999', '0x00000000000000001',
    '00000000000000001', '%31', '%30%78%31', '1%2e2', 'a.1', 'a.0x1', 'a.b.c.1', 'a.1.', 'a.01', 'a.0x', '1.a', '0x7f.a', 'a..1', 'A.B', 'EXAMPLE.COM.', 'a..b', '.', '..', '.a', 'a.', 'x_y', 'a-b', '-a', 'a-',
    'a_b.c', 'localhost', 'LOCALHOST', 'localhost.', 'xn', 'xn-', 'x.n--a', 'axn--b', '%41', 'a%2e', '%2E', 'a%2Fb', 'a%00b', 'a%09b', 'a%20b', 'a%23b', 'a%25b', 'a%2540', 'a%3Ab', 'a%40b', 'a%5Bb', 'a%7Cb',
    'A%5a', '%61%62', '%zz', '%', '%4', 'a%', '[::1]', '[1:2::]', '[::ffff:1.2.3.4]', '[1:2:3:4:5:6:7:8]', '[1:2:3:4:5:6:7::]', '[::1:2:3:4:5:6:7]', '[0:0:0:0:0:0:0:0]', '[1:0:0:2:0:0:0:3]', '[1::2:0:0:3]',
    '[1:0:0:0:2:0:0:3]', '[0:1:0:0:0:0:0:0]', '[1:0:0:0:0:0:0:0]', '[0:0:1:0:0:1:0:0]', '[::ffff:0:0]', '[1:2:3:4:5:6:1.2.3.4]', '[1:2:3:4:5:1.2.3.4]', '[1:2:3:4:5:6:7:1.2.3.4]', '[::1.2.3.4]', '[::1.2.3]',
    '[::1.2.3.4.5]', '[::1.2.3.256]', '[::01.2.3.4]', '[::1.2.3.04]', '[::1.2.3.]', '[::.1.2.3]', '[::1..2.3]', '[1.2.3.4]', '[1:1.2.3.4]', '[::1%25eth0]', '[::G]', '[:::]', '[::1]x', '[', ']', '[]', '[::]',
    '[:1]', '[1:]', '[1::2::3]', '[12345::]', '[1:2:3:4:5:6:7]', '[1:2:3:4:5:6:7:8:9]', '[::1:2:3:4:5:6:7:8]', '[FFFF::ffff]', '[0001:0002::]', '[::00000]', '[::0:0:0:0:0:0:0]', '[1::0:0:0:0:0:0]'];
  for (const h of HOSTS) for (const t of [`http://${h}/`, `sc://${h}/`, `file://${h}/x`, `http://${h}:8/p?q#f`]) url(t, h === 'axn--b');
  for (const c of ' !"#$%&\'()*+,-./:;<=>?@[\\]^_`{|}~\u0000\u0001\u0009\u000a\u000d\u001f\u007f') for (const t of [`http://a${c}b/`, `sc://a${c}b/`, `file://a${c}b/`]) if (!names.has(`R parseUrl ${JSON.stringify(t)}`)) url(t, c === '%');
  // every ASCII character in each other part of a URL (the percent-encode sets, the scheme, the port, the drive letter)
  for (let c = 0; c < 0x80; c++) {
    const ch = String.fromCharCode(c);
    const steps = [];
    for (const t of [`http://h/a${ch}b`, `sc://h/a${ch}b`, `sc:a${ch}b`, `http://h/?a${ch}b`, `sc://h/?a${ch}b`, `http://h/#a${ch}b`, `http://u${ch}v:p${ch}w@h/`, `sc://u${ch}v:p${ch}w@h/`, `h${ch}ttp://h/`, `${ch}http://h/`,
      `http://h/${ch}`, `http:${ch}//h/`, `http://h:8${ch}0/`, `file:///${ch}:/x/..`, `file:${ch}|/x`, `file://${ch}:/x`, `sc:x${ch}?y`, `sc:x${ch}#y`, `sc:x${ch}`, `sc:${ch}x`]) {
      if (!accept(t)) throw new Error('URL case needs IDNA: ' + JSON.stringify(t));
      steps.push({ call: 'url-parser/parseUrl', args: [t] }, { new: 'node/URL', args: [t] });
    }
    add({ name: `R parseUrl with the character ${c} in each part of a URL`, steps });
  }
  // schemes, separators, ports, credentials, paths, queries and fragments
  for (const s of ['HTTP://A/', 'hTtP://a/', 'Ws://a/', 'FTP://a:21/', 'wSS://a:443/x', 'a+B-c.D://h/', 'A1:x', 'a:', 'a::', 'a:?', 'a:#', 'http:', 'http:/', 'http://', 'http:///', 'http:////a', 'http:a/b', 'http:/a/b',
    'http:\\a', 'http:/\\a', 'http:\\/a', 'sc:\\\\a', 'sc:/\\a', 'sc://\\a', 'http://a:', 'http://a:/', 'http://a:0', 'http://a:00', 'http://a:080', 'http://a:65535', 'http://a:65536', 'http://a:99999999999999999999',
    'http://a:8 0', 'http://a:80a', 'http://a:-1', 'http://a:+1', 'http://a:80:80', 'https://a:443', 'https://a:0443', 'http://a:443', 'ws://a:80', 'ws://a:443', 'wss://a:80', 'ftp://a:21', 'ftp://a:80', 'sc://a:80',
    'sc://a:0', 'sc://a:', 'file://a:80/', 'file://:80/', 'http://:80/', 'http://@/', 'http://u@/', 'http://u:p@/', 'http://@a', 'http://:@a', 'http://u:@a', 'http://:p@a', 'http://u:p:q@a', 'http://u@v@a', 'http://u@@a',
    'http://u/p@a', 'http://u?p@a', 'http://u#p@a', 'http://u%40p@a', 'http://%zz@a', 'http://u p@a', 'http://[@a', 'sc://u:p@a', 'sc://@', 'sc://u@', 'file://u@a/', 'file://u:p@/', 'http://a/./b', 'http://a/../b',
    'http://a/b/..', 'http://a/b/.', 'http://a/b/./', 'http://a/b/../', 'http://a/b/..c', 'http://a/b/...', 'http://a/b/%2e', 'http://a/b/%2E/', 'http://a/b/%2e%2e', 'http://a/b/%2e%2E/', 'http://a/b/.%2e',
    'http://a/b/%2e.', 'http://a/b/%2e%2e%2e', 'http://a/b/..%2e', 'http://a/%2E%2E/%2E%2E/c', 'http://a//', 'http://a///b', 'http://a/b//..', 'http://a/b\\..\\c', 'sc://a/b\\..\\c', 'sc://a/b/../c', 'sc://a/..',
    'sc://a/.', 'sc://a', 'sc://a?q', 'sc://a#f', 'sc:/a/../b', 'sc:/..', 'sc:/.', 'sc:/', 'sc:/.//p', 'sc:/..//p', 'sc:/a/..//p', 'sc://h/..//p', 'sc:a/../b', 'sc:..', 'sc:a b', 'sc:a b ', 'sc:a b ?q', 'sc:a b #f',
    'sc:a  ?q#f ', 'sc: ?', 'sc: #', 'sc:  ', 'sc:\t a\n ?\rq', 'sc:a?b c', 'sc:a#b c', 'http://a/?', 'http://a/#', 'http://a/?#', 'http://a?q#f', 'http://a#f?q', 'http://a/??', 'http://a/##', 'http://a/?a=1&b=2#',
    'http://a/?q r', 'http://a/#f g', 'http://a/p q', 'ws://a/?\'', 'wss://a/?\'', 'ftp://a/?\'', 'file:///?\'', 'sc://a/?\'', 'sc:?\'', ' \t\n http://a/ \r\n', '\u0000http://a/\u001f', 'http://a/\u0020', 'ht\ntp:/\t/a\r/b',
    'http://a/b\tc?d\ne#f\rg']) url(s);
  // a pair's split that returns a number (V8 names the value in its TypeError), and iterables at their bounds
  {
    const rep = obj([['replace', fn('r')]]);
    const pairOf = v => ({ r: { seq: [ret(obj([['split', fn('s')]]))] }, s: { seq: [ret(arr(obj([['split', fn('p')]])))] }, p: { seq: [ret(v)] } });
    for (const [n, v] of [['7', 7], ['0', 0], ['-0', NZERO], ['NaN', NaN_], ['1.5', 1.5], ['-1', -1], ['Infinity', INF], ['1e21', 1e21], ['false', false], ['an empty typed array', u8([])],
      ['a typed array of one', u8([9])], ['a low surrogate twice', units([0xDC00, 0xDC00, 0x61])], ['a pair at the bounds', units([0xDBFF, 0xDC00, 0xDBFF, 0xDFFF, 0x62])],
      ['two high surrogates and a low', units([0xDBFF, 0xDBFF, 0xDC00])], ['a pair cut at the end', units([0x61, 0xD800])], ['an astral key', '\u{10000}\u{10FFFF}z'],
      ['a high surrogate before U+E000', units([0xD800, 0xE000, 0x61])], ['a high surrogate before U+FFFD', units([0xDBFF, 0xFFFD, 0x62])], ['a unit before a low surrogate', units([0xD7FF, 0xDC00, 0x63])]]) {
      call(`R parseQueryString pair split ${n}`, 'querystring-parser/parseQueryString', [rep], { fns: pairOf(v) });
    }
    for (const [n, v] of [['an empty typed array', u8([])], ['an empty array', arr()], ['an empty set', set()], ['an empty map', map()], ['an empty Go slice', slice()], ['0', 0], ['7', 7]]) {
      call(`R parseQueryString split returning ${n}`, 'querystring-parser/parseQueryString', [rep], { fns: { r: { seq: [ret(obj([['split', fn('s')]]))] }, s: { seq: [ret(v)] } } });
    }
  }
  // Field: a typed array from a host object's map is joined; remove on typed arrays of every element size
  {
    const M = (id, name, ...args) => ({ method: id, name, args });
    const F = (n, values, steps, fns = {}) => add({ name: `R Field ${n}`, fns, steps: [{ new: 'protocol-http/Field', args: [obj([['name', 'n'], ['values', values]])], as: 'f' }, ...steps] });
    const b8 = ab([1, 0, 2, 0, 1, 0, 3, 0, 1, 0, 0, 0, 0, 0, 0, 0]);
    for (const [n, v] of [['a typed array', u8([1, 2])], ['bytes', bytes([7])], ['an empty typed array', u8([])], ['an Int16Array', ta('Int16Array', b8, 0, 3)], ['a Float64Array', ta('Float64Array', ab([0, 0, 0, 0, 0, 0, 0xF8, 0x3F, 0, 0, 0, 0, 0, 0, 0xF8, 0x7F]), 0)],
      ['a BigInt64Array', ta('BigInt64Array', b8, 0)], ['a Go slice', slice('a', null, 1)], ['a set', set(1)], ['a DataView', dv(ab([1]), 0)], ['an ArrayBuffer', ab([1])]]) {
      F(`toString with a map returning ${n}`, obj([['map', fn('m')]]), [M('f', 'toString')], { m: { seq: [ret(v)] } });
    }
    F('remove from an Int16Array', ta('Int16Array', b8, 0, 5), [M('f', 'remove', 1), M('f', 'get'), M('f', 'remove', 3), M('f', 'get'), M('f', 'remove', '2'), M('f', 'get')]);
    F('remove from an Int16Array at an offset', ta('Int16Array', b8, 2, 3), [M('f', 'remove', 1), M('f', 'get')]);
    F('remove from a Uint32Array', ta('Uint32Array', b8, 0), [M('f', 'remove', 131073), M('f', 'get'), M('f', 'remove', 0), M('f', 'get')]);
    F('remove from a Float64Array', ta('Float64Array', ab([0, 0, 0, 0, 0, 0, 0xF8, 0x3F, 0, 0, 0, 0, 0, 0, 0xF8, 0x7F, 0, 0, 0, 0, 0, 0, 0, 0x80]), 0), [M('f', 'remove', NaN_), M('f', 'get'), M('f', 'remove', 0), M('f', 'get'), M('f', 'remove', 1.5), M('f', 'get')]);
    F('remove from a BigInt64Array', ta('BigInt64Array', b8, 0), [M('f', 'remove', 1), M('f', 'get'), M('f', 'remove', big(0)), M('f', 'get')]);
    F('remove from an empty typed array', u8([]), [M('f', 'remove', 1), M('f', 'get')]);
    F('remove all of a typed array', u8([5, 5]), [M('f', 'remove', 5), M('f', 'get'), M('f', 'toString')]);
    F('remove leaves the typed array it filtered', ta('Uint8Array', b8, 0, 3), [{ method: 'f', name: 'get', args: [], as: 'before' }, M('f', 'remove', 0), { method: 'f', name: 'get', args: [], as: 'after' }, { same: ['before', 'after'] }, { show: 'before' }]);
  }
  // URLs: surrogate pairs at their bounds, the digit 9, upper-case hexadecimal digits
  for (const u of [[0x10000], [0x10FFFF], [0xD800, 0xDC00, 0x41], [0x41, 0xDBFF, 0xDFFF], [0xDC00, 0xDC00], [0xD800, 0xD800, 0xDC00], [0xD800, 0xDC00, 0xDC00], [0xD801, 0xDC01], [0xDBFF], [0xDC00], [0x41, 0xD800],
    [0xD800, 0xE000], [0xDBFF, 0xE000], [0xD800, 0xFFFD], [0xD7FF, 0xDC00], [0xD800, 0xDFFF], [0xDBFF, 0xDC00], [0xD800, 0xDBFF], [0xDFFF, 0xDFFF], [0xDFFF], [0xD800]]) {
    const tail = u.map(x => (x > 0xFFFF ? String.fromCodePoint(x) : String.fromCharCode(x))).join('');
    for (const t of ['http://a/' + tail, 'http://a/?' + tail, 'http://a/#' + tail, 'sc:' + tail, 'http://u' + tail + '@a/']) url(t);
  }
  for (const s of ['http://a:9', 'http://a:9/', 'http://a:99', 'http://a:8999/x', 'http://a:19', 'http://a:90', 'sc://a:9', 'http://[::9]/', 'http://[9::]/', 'http://[::9.9.9.9]/', 'http://[::1.2.3.99]/', 'http://[::199.1.1.1]/',
    'http://[::1.2.3.249]/', 'http://[::259.1.1.1]/', 'http://9/', 'http://9.9.9.9/', 'http://09/', 'http://0x9/', 'http://019/', 'http://1.2.3.9/', 'http://0XAB.0xCD.0xeF.0x1/', 'http://0xABCDEF01/', 'http://0XA/', 'http://0xa/',
    'http://0xF.0xf.0XF.0Xf/', 'http://0xG/', 'http://[A:B:C:D:E:F:a:f]/', 'http://[::AbCd]/', 'http://[::g]/', 'http://[::G]/', 'file:///z:/..', 'file:///Z|/..', 'file://z:/x', 'file:Z|/x', 'z:x', 'Z:x', 'zZ9+-.:x', 'a9:x', '9a:x']) url(s);
  // ---- what the scan of every remaining mutant showed uncovered ----
  // base64 that leaves the fast path at a character outside the alphabets with six groups or more after it (the
  // groups are counted again there), and strings of "=" and of one character
  for (const s of ['=', '==', '===', 'A=', 'A', '=A', 'QUJD\nQUJDQUJDQUJDQUJDQUJDQUJDQUJD', 'Q*UJD' + 'QUJD'.repeat(6), 'QUJDQUJD ' + 'QUJD'.repeat(8), 'Q-UJD' + 'QUJD'.repeat(7) + 'QQ==',
    'QU\u0141D' + 'QUJD'.repeat(7), '!' + 'QUJD'.repeat(6), '\t' + 'QUJD'.repeat(7) + 'QUI=', 'QUJ*' + 'QUJD'.repeat(5) + '*' + 'QUJD'.repeat(6), '*'.repeat(5) + 'QUJD'.repeat(10) + 'QQ']) {
    for (const e of ['base64', 'base64url']) call(`R fromString ${e} ${JSON.stringify(s)}`, 'util-buffer-from/fromString', [s, e]);
  }
  // an IPv4 part of 255 that is not the last, and a piece of 255 in an IPv6 address; IPv6 addresses at the limits of
  // "::" (it stands for one piece at least; none may follow the eighth piece; a ":" may not end the address) and of
  // the IPv4 form (its pieces are split by "." only, there are four, and the address has room for them)
  for (const h of ['255.255.255.255', '255.1', '1.255.1', '255.255.255', '1.2.255.4', '0xff.1', '0377.0377.0377.0377', '255.255.255.256', '255.256', '256.255', '[::255.255.255.255]', '[::ffff:1.2.3.255]',
    '[::255.0.0.0]', '[::1.255.1.1]', '[::1.2.255.1]', '[::256.1.1.1]', '[::1.256.1.1]', '[:]', '[::1:]', '[1:2:3:4:5:6:7:8:]', '[1:2:3:4:5:6:7::8]', '[1::]', '[1:2:3:4:5:6::7]', '[1:2:3:4:5:6:7:]',
    '[1:2:3:4:5:6:7:8::]', '[::1:2:3:4:5:6:7:]', '[::1.2x3.4]', '[::1.2:3.4]', '[::1.2.3.4x]', '[::1.2.3x4]', '[1:2:3:4:5:6:1.2.3.4.5]', '[1:2:3:4:5:6:1.2.3.4.]', '[::1.2.3.4:]', '[::1:2:3:4:5:1.2.3.4]',
    '[::1:2:3:4:5:6:1.2.3.4]', '[1:2:3:4:5::1.2.3.4]', '[1:2:3:4:5:6::1.2.3.4]', '[1::2:3:4:5:6:7]', '[1:2::3:4:5:6:7]', '[1:2:3:4:5:6:7::]']) {
    for (const t of [`http://${h}/`, `sc://${h}/`, `file://${h}/x`, `http://${h}:8/p?q#f`]) url(t);
  }
  // a lone surrogate first: the URL is refused (so no host needs IDNA), and the error's input has U+FFFD for it
  for (const u of [[0xD800], [0xDFFF], [0xDBFF, 0x68], [0xDC00, 0xDC00], [0xD800, 0xE000]]) url(String.fromCharCode(...u) + 'http://a/', true);
}

process.stdout.write(JSON.stringify({ cases }) + '\n');
