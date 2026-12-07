// Generates parity/smithy/cases.json, the cases of the smithy-1 batch (the @smithy packages; see
// parity/oracle_smithy.cjs). The case language is documented in internal/smithyspec/spec.go.
//
// Run: node tools/gen_smithy_cases.cjs > parity/smithy/cases.json
//
// The random cases come from a fixed seed, so the file is the same at every run.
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
  seed = (seed * 1103515245 + 12345) % 2147483648;
  return seed % n;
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

process.stdout.write(JSON.stringify({ cases }) + '\n');
