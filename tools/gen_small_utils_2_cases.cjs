// Writes the parity cases of the small-utils-2 batch (parity/small-utils-2/cases.json), which
// parity/oracle_small_utils_2.cjs runs against the original packages and the Go parity tests against the ports. The
// case language is documented in internal/smallutils2spec/spec.go.
//
// Run: node tools/gen_small_utils_2_cases.cjs > parity/small-utils-2/cases.json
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

// VALUES are values of every kind, for the parameters that take anything.
const VALUES = [
  U, null, true, false, 0, num('-0'), 1, 1.5, -1, num('NaN'), num('Infinity'), '', 'a', 'a b', big(0), big(1),
  sym('s'), FN, u8([1, 2]), obj({}), obj({ a: 1 }), arr([]), arr([1, 'x']), re('a', 'g'), map([[1, 2]]), set([1]),
  date(0), err('e'),
];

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
// STRING_VALUES are VALUES without the ones whose string the model does not give: a function's (its source text) and a
// Date's (which depends on the machine's time zone).
const STRING_VALUES = VALUES.filter(v => v !== FN && !(v && v.$ === 'date'));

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

// ---- isarray, escape-string-regexp, encodeurl, normalize-path ---------------------------------------------------------

each('isArray', 'isArray value', VALUES, v => [v]);
call('isArray no argument', 'isArray', []);
call('isArray host', 'isArray', [host('h', [['length', 0]])]);

each('escapeStringRegexp', 'escapeStringRegexp value', STRING_VALUES, v => [v]);
each('escapeStringRegexp', 'escapeStringRegexp string', [
  'How much $ for a 🦄?', '|\\{}()[]^$+*?.-', 'a-b-c', '\\x2d', '', 'plain', '\u2028\u0000', 'ü-ß-😀',
], v => [v]);

each('encodeUrl', 'encodeUrl value', STRING_VALUES, v => [v]);
each('encodeUrl', 'encodeUrl string', [
  'http://localhost/foo bar', 'http://localhost/%20', '%', '%2', '%2G', '%zz', '%%20', '100%', 'a%2', '%A',
  '/\u00e9\u00f1', '/😀/%F0%9F', '/\uFFFD', '[::1]', 'a"b<c>d`e{f}g|h\\i^j', 'http://[::1]:80/?a=b&c=d#e',
  '\u0000\u001f\u007f\u0080', ' ', '!#$&\'()*+,/:;=?@[]~', 'é%e9%E9', '\u2028', '',
], v => [v]);
call('encodeUrl symbol description', 'encodeUrl', [sym('a b')]);

each('normalizePath', 'normalizePath value', VALUES, v => [v]);
each('normalizePath', 'normalizePath string', [
  '', '/', '\\', 'a', '\\\\', '//', 'a/', 'a\\', 'a/b/', 'a//b', 'a\\\\b\\', '\\\\?\\C:\\a\\b', '\\\\.\\pipe\\x',
  '\\\\?\\', '\\\\?\\a', '//?/a/b', 'C:\\Users\\x\\', '../a/./b', '\\a', 'ü\\😀\\x/', '😀\\?\\x', 'é\\\\?\\x',
], v => [v]);
for (const s of ['a/b/', 'a\\', '/', 'a//', '\\\\?\\C:\\x\\']) {
  for (const strip of [U, true, false, null, 0, '', 'false']) call('normalizePath strip ' + JSON.stringify(s), 'normalizePath', [s, strip]);
}

// ---- statuses ---------------------------------------------------------------------------------------------------------

each('status', 'status value', VALUES, v => [v]);
each('status', 'status code', [100, 200, 204, 404, 418, 425, 511, 199, 600, 200.5, num('-0'), num('1e3'), 0, -200], v => [v]);
each('status', 'status string', [
  '200', '404', ' 404', '404abc', '0x10', '1e2', '-0', '+200', '200.9', 'OK', 'ok', 'not found', 'Not Found',
  "I'm a Teapot", "i'm a teapot", 'nope', 'constructor', '__proto__', 'toString', 'İ', 'NOT FOUND', '',
  'Internal Server Error', 'continue',
], v => [v]);
programs.push({ name: 'statuses tables changed', pkg: 'statuses', ops: [
  ['call', 'table', ['message'], 'message'],
  ['call', 'table', ['code'], 'code'],
  ['set', 'message', '999', 'Custom'],
  ['call', 'status', [999]],
  ['set', 'code', 'custom', 999],
  ['call', 'status', ['CUSTOM']],
  ['call', 'status', ['999']],
  ['set', 'code', 'teapot', 'x'],
  ['call', 'status', ['teapot']],
] });

// ---- comma-separated-tokens, space-separated-tokens ------------------------------------------------------------------

const TOKENS = ['', ' ', 'a', 'a,b', ' a , b ', 'a,', ',a', ',', ',,', 'a,,b', 'a, ,b', '\ta\n,\u00a0b\u2028',
  'a b c', '  a  b  ', 'a\tb\nc\rd\fe', 'a\u00a0b', 'a\vb', '😀,ü', 'a, b,'];
each('commaTokens.parse', 'commaTokens.parse value', STRING_VALUES, v => [v]);
each('commaTokens.parse', 'commaTokens.parse string', TOKENS, v => [v]);
each('spaceTokens.parse', 'spaceTokens.parse value', STRING_VALUES, v => [v]);
each('spaceTokens.parse', 'spaceTokens.parse string', TOKENS, v => [v]);
const TOKEN_LISTS = [arr([]), arr(['a']), arr(['a', 'b']), arr(['a', '']), arr(['', '']), arr(['']), arr([' a ', 'b ']),
  arr([1, null, U, 'x']), arr([arr(['a', 'b']), 'c']), u8([1, 2]), u8([]), 'ab', '', 5, null, U, true, sym('s'),
  big(1), obj({}), obj({ length: 1, 0: '' }), map([[1, 2]]), set(['a']), FN,
  objp([['join', fnx({ id: 'j', rets: [' x '] })]]), objp([['join', fnx({ id: 'j', rets: [5] })]]),
  objp([['join', fnx({ id: 'j', rets: [null] })]]), objp([['join', 'nope']]),
  host('h', [['length', 2], ['1', ''], ['join', fnx({ id: 'j', rets: ['a,b'] })]])];
each('commaTokens.stringify', 'commaTokens.stringify values', TOKEN_LISTS, v => [v]);
each('spaceTokens.stringify', 'spaceTokens.stringify values', TOKEN_LISTS, v => [v]);
for (const o of [U, null, obj({}), obj({ padLeft: false }), obj({ padRight: true }), obj({ padLeft: false, padRight: true }),
  obj({ padLeft: 0 }), obj({ padRight: 'x' }), 5, 'x', true, host('o', [['padLeft', false], ['padRight', 1]])]) {
  call('commaTokens.stringify options ' + JSON.stringify(o), 'commaTokens.stringify', [arr(['a', 'b', '']), o]);
  call('commaTokens.stringify options plain ' + JSON.stringify(o), 'commaTokens.stringify', [arr(['a', 'b']), o]);
}
call('commaTokens.stringify bigint length', 'commaTokens.stringify', [obj({ length: big(1) })]);
call('commaTokens.stringify symbol length', 'commaTokens.stringify', [objp([['length', sym('l')]])]);

// ---- content-type -----------------------------------------------------------------------------------------------------

each('contentType.parse', 'contentType.parse value', VALUES, v => [v]);
each('contentType.parse', 'contentType.parse string', [
  'text/html', 'text/html; charset=utf-8', 'TEXT/HTML; CHARSET=UTF-8', 'text/html;charset=utf-8',
  'text/html ; charset = utf-8 ', 'text/html; charset="utf-8"', 'text/html; charset="UTF\\-8"', 'a/b; x="\\"q\\""',
  'a/b; x="a\\\\b"', 'a/b; x=""', 'a/b; x=', 'a/b;', 'a/b; ', 'a/b; x', 'a/b; x=1; y=2', 'a/b; x=1;y=2', 'a/b; x=1 ;y=2',
  'a/b; x=1; x=2', 'a/b; __proto__=1', 'a/b; constructor=x', 'text', 'text/', '/html', 'text/html/x', ' text/html ',
  'text/htm l', 'a/b; x=é', 'a/b; x="é"', 'a/b; x="😀"', 'a/b; x="\u000b"', 'a/b; x="\t"', 'a/b; x=1 x', 'a/b x=1',
  'a/b;x=1;', '\u00a0a/b\u00a0', 'a/b; X-Y="z"; A=1',
], v => [v]);
each('contentType.parse', 'contentType.parse object', [
  objp([['headers', obj({ 'content-type': 'text/plain; a=b' })]]),
  objp([['headers', obj({})]]), objp([['headers', null]]), objp([['headers', 'x']]),
  objp([['getHeader', fnx({ id: 'g', rets: ['application/json'] })]]),
  objp([['getHeader', fnx({ id: 'g', rets: [5] })]]),
  objp([['getHeader', 'x'], ['headers', obj({ 'content-type': 'a/b' })]]),
  obj({}), arr([]), host('req', [['headers', obj({ 'content-type': 'a/b' })]]),
  host('res', [['getHeader', fnx({ id: 'g', rets: ['a/b; c=d'] })]]),
  map([[1, 2]]), date(0),
], v => [v]);
each('contentType.format', 'contentType.format value', VALUES, v => [v]);
each('contentType.format', 'contentType.format object', [
  obj({ type: 'text/html' }), obj({ type: 'text/html', parameters: obj({ charset: 'utf-8' }) }),
  obj({ type: 'text/html', parameters: obj({ b: 'x y', a: 'q"\\', c: '', d: 5, e: null, f: U }) }),
  obj({ type: 'TEXT/HTML' }), obj({ type: 'text' }), obj({ type: '' }), obj({}), obj({ type: 5 }),
  obj({ type: arr(['text/html']) }), obj({ type: arr(['text/html']), parameters: obj({ a: 'b' }) }),
  obj({ type: 'a/b', parameters: obj({ 'bad name': 'x' }) }), obj({ type: 'a/b', parameters: obj({ a: 'é' }) }),
  obj({ type: 'a/b', parameters: obj({ a: '😀' }) }), obj({ type: 'a/b', parameters: obj({ a: '\u0001' }) }),
  obj({ type: 'a/b', parameters: arr(['x', 'y']) }), obj({ type: 'a/b', parameters: 'str' }),
  obj({ type: 'a/b', parameters: obj({ B: 1, a: 2, '10': 3, '9': 4, 'é': 5, Z: 6 }) }),
  obj({ type: 'a/b', parameters: obj({ a: sym('s') }) }), obj({ type: sym('t') }),
  obj({ type: 'a/b', parameters: hostx('p', [['x', 'y'], ['a', 'b c']]) }),
  host('o', [['type', 'a/b'], ['parameters', obj({ k: 'v' })]]),
], v => [v]);

// ---- range-parser -----------------------------------------------------------------------------------------------------

const RANGES = ['bytes=0-499', 'bytes=500-999', 'bytes=-500', 'bytes=9500-', 'bytes=0-0,-1', 'bytes=0-499,500-999',
  'bytes=0-1,1-2,4-5', 'bytes=5-6,0-1,2-3', 'bytes=0-100,50-60', 'bytes=1-0', 'bytes=-0', 'bytes=0-', 'bytes=',
  'bytes', '', '=', 'items=0-5', 'bytes=abc', 'bytes= 1-2', 'bytes=1 - 2', 'bytes=0-1000000', 'bytes=-1000000',
  'bytes=1.5-2.5', 'bytes=0x10-20', 'bytes=1e2-', 'bytes=-0-1', 'bytes=1-2-3', 'bytes=,0-1,', 'a=b=1-2',
  'bytes=200-100,0-10', 'bytes=0-9,10-19,30-39,20-29', 'bytes=9-9,8-8,7-7'];
for (const size of [1000, 0, 1, 10000, num('NaN'), '1000', U, null, num('Infinity'), -5, 1.5]) {
  for (const s of RANGES) call('rangeParser ' + JSON.stringify(size) + ' ' + s, 'rangeParser', [size, s]);
}
for (const s of RANGES.slice(0, 12).concat(['bytes=0-1,1-2,4-5', 'bytes=5-6,0-1,2-3', 'bytes=0-9,10-19,30-39,20-29',
  'bytes=9-9,8-8,7-7', 'bytes=0-100,50-60,90-200,300-'])) {
  call('rangeParser combine ' + s, 'rangeParser', [1000, s, obj({ combine: true })]);
}
each('rangeParser', 'rangeParser str value', VALUES, v => [100, v]);
for (const o of [U, null, obj({}), obj({ combine: 1 }), obj({ combine: '' }), 5, host('o', [['combine', true]])]) {
  call('rangeParser options ' + JSON.stringify(o), 'rangeParser', [1000, 'bytes=0-5,3-10', o]);
}
call('rangeParser bigint size', 'rangeParser', [big(100), 'bytes=0-5']);
call('rangeParser bigint size unsatisfiable', 'rangeParser', [big(100), 'bytes=x']);
call('rangeParser symbol size', 'rangeParser', [sym('s'), 'bytes=0-5']);

// ---- classnames -------------------------------------------------------------------------------------------------------

const CN_ARGS = [
  [], ['a'], ['a', 'b'], ['a', null, U, false, 0, '', 'b'], [1, 2, 0, num('NaN'), -1, 1.5, num('-0')],
  [obj({ a: true, b: false, c: 1, d: 0, e: 'x', f: '' })], [obj({ '2': 1, '1': 1, b: 1, a: 1 })],
  [arr(['a', arr(['b', obj({ c: true })]), 'a'])], ['a a', 'a'], ['  a  b  '], [' a', 'b\u00a0c', 'd\u2028e', '\ufeff'],
  [obj({ a: true }), obj({ a: false })], ['a', obj({ a: false })], [obj({ a: false }), 'a'],
  [objp([['toString', fnx({ id: 't', rets: ['custom'] })], ['x', true]])],
  [objp([['toString', fnx({ id: 't', rets: [5] })]])], [objp([['toString', fnx({ id: 't', rets: [U] })]])],
  [objp([['toString', fnx({ id: 't', rets: [sym('r')] })]])], [objp([['toString', FN]])],
  [objp([['toString', 5], ['a', 1]])], [objp([['toString', '[native code]'], ['a', 1]])], [objp([['toString', null]])],
  [objp([['toString', U]])], [objp([['toString', 'abc']])], [objp([['toString', true]])],
  [objp([['toString', arr(['[native code]'])], ['b', 1]])], [objp([['toString', obj({})]])],
  [objp([['toString', objp([['toString', fnx({ id: 'inner', rets: ['[native code]'] })]])], ['q', 1]])],
  [map([[1, 2]]), set([1]), date(0), re('x'), err('e')], [u8([1, 0, 2])], [FN, sym('s'), big(1), true],
  [objp([['__proto__', 1]])], [objp([['__proto__', true]], { own: true })], [host('h', [['a', 1]])],
  [arr([arr([arr([arr(['deep'])])])])], [arr([]), obj({}), arr([obj({})])], ['😀', 'é'],
];
CN_ARGS.forEach((args, i) => {
  call('classNames ' + i, 'classNames', args);
  call('classNamesDedupe ' + i, 'classNamesDedupe', args);
  call('classNamesBind no this ' + i, 'classNamesBind', [U, ...args]);
});
const STYLES = obj({ a: 'A', b: 'B', '1': 'one', c: 0, d: 'D D', 'a a': 'AA', e: arr(['x']), f: obj({}) });
CN_ARGS.forEach((args, i) => call('classNamesBind styles ' + i, 'classNamesBind', [STYLES, ...args]));
for (const self of [null, 'xyz', 5, true, arr(['zero', 'one']), u8([7, 8]), host('styles', [['a', 'A'], ['b', 0]])]) {
  call('classNamesBind this ' + JSON.stringify(self), 'classNamesBind', [self, 'a', 'b', 0, 1, obj({ a: 1, b: 1 })]);
}
calls.push({ name: 'classNames self array', fn: 'classNames', vals: [arr(['a'], { id: 's' })], args: [ref('s')], overflow: true });
calls.push({ name: 'classNamesDedupe self array', fn: 'classNamesDedupe', vals: [arr(['a'], { id: 's' })], args: [ref('s')], overflow: true });

// ---- object-assign ----------------------------------------------------------------------------------------------------

const ASSIGN = [
  [obj({ a: 1 }), obj({ b: 2 })], [obj({ a: 1 }), obj({ a: 2 }), obj({ a: 3, b: 4 })], [obj({}), null, U, 5, true],
  [obj({}), 'ab'], [obj({}), arr(['x', 'y'])], [obj({}), u8([5, 6])], [obj({}), objx([['a', 1], [symx('s'), 2]])],
  [obj({}), obj({ '2': 'b', '1': 'a', z: 1 })], [obj({}), objp([['__proto__', obj({ x: 1 })]], { own: true })],
  [arr(['a']), obj({ '0': 'b', '1': 'c' })], [arr([]), 'xyz'], [u8([0, 0]), arr([300, -1, 'x'])],
  [u8([0]), arr([1, 2, 3])], [obj({}), map([[1, 2]]), set([1]), date(5), re('x'), err('e'), FN],
  [fnx({ id: 'f' }), obj({ x: 1 })], [obj({ k: 0 }), hostx('src', [['a', 1], ['b', 2]])],
  [hostx('dst', [['a', 0]]), obj({ a: 1, b: 2 })], [obj({}), fnx({ id: 'g', props: [['p', 1]] })], [obj({})], [],
  [null], [U], [null, obj({})], [u8([1]), sym('x')], [obj({}), sym('x')],
  [obj({}), big(5)], [obj({}), '😀'],
];
ASSIGN.forEach((args, i) => {
  call('objectAssign ' + i, 'objectAssign', args);
  call('objectAssignPonyfill ' + i, 'objectAssignPonyfill', args);
});

// ---- punycode ---------------------------------------------------------------------------------------------------------

const PUNY_UNICODE = ['', 'a', 'abc', 'ü', 'bücher', 'Bücher', '日本語', 'ドメイン名例', 'MajiでKoiする5秒前', '😀',
  'a😀b', 'ü-x', '-', '--', 'a-b-ü', '\u0080', '\u007f', 'ÿ', '\uffff', '\uFFFD', 'xn--', 'ÉCOLE', 'ïåç', 'إختبار',
  '\u3002', 'ab\u0300c'];
each('punycode.encode', 'punycode.encode', PUNY_UNICODE, v => [v]);
const PUNY_CODES = ['', 'a', 'bcher-kva', 'Bcher-kva', 'wgv71a119e', '-> $1.00 <--', 'ls8h', 'a-', '-a', '--', 'xn--',
  'ü', 'a-ü', 'zz', '99999999', 'aaaaaaaaaaaaaaaaaaaaaaaaaaa9', '9999999999a', 'a-9999999999', 'ABC-', 'abc-DEF',
  'n3h', 'a!', 'a-b-c-dz', 'kva', 'z', 'zzzzzzzzzzz', '0', 'a-0a', 'egbpdaj6bu4bxfgehfvwxn', 'zcaa1', 'b19ga'];
each('punycode.decode', 'punycode.decode', PUNY_CODES, v => [v]);
const DOMAINS = ['', 'example.com', 'bücher.de', 'BÜCHER.DE', 'xn--bcher-kva.de', 'XN--BCHER-KVA.de', 'a.b.c',
  'mañana.com', 'user@bücher.de', 'üser@bücher.de', 'a@b@c', '@', 'ü@', 'a\u3002ü\uff0eb\uff61c', '..', 'ü..x',
  'xn--a.xn--zz', 'xn--99999999999.x', '😀.😀', 'xn--ls8h.la', 'ä.ö.ü', 'ab--c.xn--', 'xn--ab', 'XN--'];
each('punycode.toASCII', 'punycode.toASCII', DOMAINS, v => [v]);
each('punycode.toUnicode', 'punycode.toUnicode', DOMAINS, v => [v]);
for (const f of ['punycode.encode', 'punycode.decode', 'punycode.toASCII', 'punycode.toUnicode', 'punycode.ucs2.decode']) {
  each(f, f + ' value', VALUES, v => [v]);
  call(f + ' array', f, [arr(['a', '-', 'b'])]);
  call(f + ' array dash', f, [arr(['-'])]);
}
each('punycode.ucs2.decode', 'punycode.ucs2.decode string', ['', 'abc', '😀', 'a😀b', '\uFFFD', 'üñ'], v => [v]);
each('punycode.ucs2.encode', 'punycode.ucs2.encode', [
  arr([]), arr([97, 98]), arr([0x1f600]), arr([0xd83d, 0xde00]), arr([0x10ffff]), arr([0x110000]), arr([-1]),
  arr([1.5]), arr(['97']), arr(['a']), arr([null]), arr([U]), arr([true]), arr([big(1)]), arr([sym('s')]),
  arr([num('NaN')]), arr([num('-0')]), arr([num('Infinity')]), arr([1e21]), 'ab', '', u8([65, 66]), 5, null, U,
  obj({}), map([[1, 2]]), set([66]), arr([0xd800]), arr([0xdc00, 0xd800]), arr([arr([65])]),
], v => [v]);

// ---- ieee754 ----------------------------------------------------------------------------------------------------------

const zeros = n => u8(Array(n).fill(0));
const FLOATS = [0, num('-0'), 1, -1, 0.1, 1.5, -2.25, 3.4028234663852886e38, 3.5e38, 1e-45, 1.4e-45, 1e-46,
  1.17549435e-38, 5e-324, 2.2250738585072014e-308, 1.7976931348623157e308, num('Infinity'), num('-Infinity'), num('NaN'),
  123456789, 0.3, 65504, 65520, 6e-8, 1e300, -1e-300, 16777217, 9007199254740993];
for (const v of FLOATS) {
  for (const [mLen, nBytes] of [[23, 4], [52, 8], [10, 2], [7, 2], [3, 1]]) {
    for (const isLE of [true, false]) {
      call(`ieee754.write ${JSON.stringify(v)} ${mLen}/${nBytes} ${isLE}`, 'ieee754.write', [zeros(nBytes), v, 0, isLE, mLen, nBytes]);
    }
  }
}
const BYTES = [[0, 0, 0, 0], [0, 0, 128, 63], [63, 128, 0, 0], [255, 255, 255, 255], [127, 128, 0, 0], [0, 0, 128, 127],
  [1, 0, 0, 0], [0, 0, 0, 1], [0, 0, 192, 127], [0, 0, 0, 128], [0, 0, 0, 0, 0, 0, 240, 63], [63, 240, 0, 0, 0, 0, 0, 0],
  [255, 255, 255, 255, 255, 255, 239, 127], [1, 0, 0, 0, 0, 0, 0, 0], [0, 0, 0, 0, 0, 0, 248, 127], [0, 60], [60, 0],
  [255, 123], [1, 0], [0, 124], [0, 252]];
for (const b of BYTES) {
  const sizes = b.length === 8 ? [[52, 8]] : b.length === 4 ? [[23, 4]] : [[10, 2], [7, 2]];
  for (const [mLen, nBytes] of sizes) {
    for (const isLE of [true, false]) {
      call(`ieee754.read ${b.join(',')} ${mLen}/${nBytes} ${isLE}`, 'ieee754.read', [u8(b), 0, isLE, mLen, nBytes]);
    }
  }
}
call('ieee754.read offset', 'ieee754.read', [u8([9, 0, 0, 128, 63]), 1, true, 23, 4]);
call('ieee754.read offset string', 'ieee754.read', [u8([0, 0, 128, 63, 0, 0, 0, 0, 0, 0, 0, 0]), '1', true, 23, 4]);
call('ieee754.read past end', 'ieee754.read', [u8([0, 128, 63]), 0, true, 23, 4]);
call('ieee754.read array', 'ieee754.read', [arr([0, 0, 128, 63]), 0, true, 23, 4]);
call('ieee754.read array strings', 'ieee754.read', [arr(['0', '0', '128', '63']), 0, true, 23, 4]);
call('ieee754.read array big', 'ieee754.read', [arr([big(1), 0, 0, 0]), 0, true, 23, 4]);
call('ieee754.read array symbol', 'ieee754.read', [arr([0, 0, 0, sym('s')]), 0, true, 23, 4]);
call('ieee754.read object', 'ieee754.read', [obj({ '0': 0, '1': 0, '2': 128, '3': 63 }), 0, true, 23, 4]);
call('ieee754.read isLE string', 'ieee754.read', [u8([63, 128, 0, 0]), 0, 'yes', 23, 4]);
call('ieee754.read mLen string', 'ieee754.read', [u8([63, 128, 0, 0]), 0, false, '23', 4]);
call('ieee754.read nBytes string', 'ieee754.read', [u8([63, 128, 0, 0]), 0, false, 23, '4']);
call('ieee754.read nBytes big', 'ieee754.read', [u8([63, 128, 0, 0]), 0, false, 23, big(4)]);
call('ieee754.read mLen symbol', 'ieee754.read', [u8([63, 128, 0, 0]), 0, false, sym('m'), 4]);
call('ieee754.read null buffer', 'ieee754.read', [null, 0, false, 23, 4]);
call('ieee754.read 3 bytes', 'ieee754.read', [u8([1, 2, 3]), 0, false, 15, 3]);
call('ieee754.read 16 bytes', 'ieee754.read', [u8([63, 255, 128, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 1]), 0, false, 112, 16]);
call('ieee754.write offset', 'ieee754.write', [zeros(6), 1.5, 2, true, 23, 4]);
call('ieee754.write past end', 'ieee754.write', [zeros(2), 1.5, 0, true, 23, 4]);
call('ieee754.write array', 'ieee754.write', [arr([]), -1.5, 0, true, 23, 4]);
call('ieee754.write array be', 'ieee754.write', [arr([]), 1.5, 0, false, 52, 8]);
call('ieee754.write object', 'ieee754.write', [obj({}), 1.5, 0, true, 23, 4]);
call('ieee754.write value string', 'ieee754.write', [zeros(4), '2.5', 0, true, 23, 4]);
call('ieee754.write value -string', 'ieee754.write', [zeros(4), '-2.5', 0, true, 23, 4]);
call('ieee754.write value big', 'ieee754.write', [zeros(4), big(-1), 0, true, 23, 4]);
call('ieee754.write value symbol', 'ieee754.write', [zeros(4), sym('v'), 0, true, 23, 4]);
call('ieee754.write value undefined', 'ieee754.write', [zeros(4), U, 0, true, 23, 4]);
call('ieee754.write value null', 'ieee754.write', [zeros(4), null, 0, true, 23, 4]);
call('ieee754.write offset string', 'ieee754.write', [zeros(12), 1.5, '1', true, 23, 4]);
call('ieee754.write mLen string', 'ieee754.write', [zeros(4), 1.5, 0, true, '23', 4]);
call('ieee754.write 3 bytes', 'ieee754.write', [zeros(3), 1.5, 0, false, 15, 3]);
call('ieee754.write 16 bytes', 'ieee754.write', [zeros(16), 1.5, 0, false, 112, 16]);
call('ieee754.write null buffer', 'ieee754.write', [null, 1, 0, true, 23, 4]);
{
  const r = rng(754);
  for (let i = 0; i < 200; i++) {
    const bits = new Uint8Array(8).map(() => Math.floor(r() * 256));
    const d = new DataView(bits.buffer);
    const v = i % 2 ? d.getFloat64(0) : d.getFloat32(0);
    const spec = Number.isFinite(v) && !Object.is(v, -0) ? v : num(v);
    call('ieee754.write random ' + i, 'ieee754.write', [zeros(8), spec, 0, i % 3 === 0, i % 2 ? 52 : 23, i % 2 ? 8 : 4]);
    call('ieee754.read random ' + i, 'ieee754.read', [u8(Array.from(bits)), 0, i % 3 === 0, i % 2 ? 52 : 23, i % 2 ? 8 : 4]);
  }
}

// ---- fast-deep-equal --------------------------------------------------------------------------------------------------

const EQ = [
  U, null, 0, num('-0'), 1, num('NaN'), '', '1', true, false, big(1), sym('s'), FN, obj({}), obj({ a: 1 }), obj({ a: 1, b: 2 }),
  obj({ b: 2, a: 1 }), obj({ a: obj({ b: arr([1, 2]) }) }), obj({ a: obj({ b: arr([1, 3]) }) }), obj({ a: U }), obj({ b: U }),
  arr([]), arr([1, 2]), arr([2, 1]), arr([1, 2, 3]), arr([obj({ a: 1 })]), arr([obj({ a: 2 })]), arr([num('NaN')]),
  re('a', 'g'), re('a', 'i'), re('b', 'g'), date(0), date(1), date(8640000000000001), map([[1, 2]]), map([]), set([1]), set([]),
  err('x'), err('y'), u8([1, 2]), u8([1, 3]), u8([]), objp([['valueOf', fnx({ id: 'v', rets: [1] })]]),
  objp([['valueOf', fnx({ id: 'w', rets: [1] })], ['z', 1]]), objp([['toString', fnx({ id: 't', rets: ['s'] })]]),
  objp([['valueOf', 5]]), objp([['toString', 'x']]), objp([['constructor', FN]]), objp([['constructor', 'C'], ['a', 1]]),
  objp([['constructor', 'C'], ['a', 1]]), host('h', [['a', 1]]),
];
// relabel copies a spec with suffix added to each id, so that one spec can be built twice in a case.
const relabel = (spec, suffix) => JSON.parse(JSON.stringify(spec), (k, v) => (k === 'id' ? v + suffix : v));
EQ.forEach((a, i) => EQ.forEach((b, j) => call(`equal ${i} ${j}`, 'equal', [relabel(a, '1'), relabel(b, '2')])));
calls.push({ name: 'equal self', fn: 'equal', vals: [arr([1], { id: 'x' }), arr([1], { id: 'y' })], args: [ref('x'), ref('y')] });
calls.push({ name: 'equal cycle', fn: 'equal', vals: [obj({}, { id: 'x' }), obj({}, { id: 'y' })], args: [ref('x'), ref('y')] });
calls.push({ name: 'equal shared', fn: 'equal', vals: [obj({ v: 1 }, { id: 's' })], args: [arr([ref('s'), ref('s')]), arr([ref('s'), obj({ v: 1 })])] });
calls.push({ name: 'equal hosts', fn: 'equal', args: [hostx('a', [['x', 1], ['constructor', 'C']]), hostx('b', [['x', 1], ['constructor', 'C']])] });
calls.push({ name: 'equal host valueOf', fn: 'equal', args: [hostx('a', [['x', 1]]), hostx('b', [['x', 1]])] });
calls.push({ name: 'equal host keys', fn: 'equal', args: [
  hostx('a', [['x', 1], ['constructor', U], ['valueOf', U], ['toString', U]]),
  hostx('b', [['x', 1], ['constructor', U], ['valueOf', U], ['toString', U]])] });
calls.push({ name: 'equal host keys differ', fn: 'equal', args: [
  hostx('a', [['x', 1], ['y', 2], ['constructor', U], ['valueOf', U], ['toString', U]]),
  hostx('b', [['x', 1], ['z', 2], ['constructor', U], ['valueOf', U], ['toString', U]])] });

// ---- once, wrappy -----------------------------------------------------------------------------------------------------

programs.push({ name: 'once basic', pkg: 'once', ops: [
  ['call', 'once', [fnx({ id: 'fn', rets: ['first', 'second'] })], 'f'],
  ['keys', 'f'], ['get', 'f', 'called'], ['apply', 'f', obj({ self: 0 }), [1, 2]], ['get', 'f', 'called'], ['get', 'f', 'value'],
  ['apply', 'f', obj({ t: 1 }), [3]], ['set', 'f', 'called', false], ['apply', 'f', obj({ self: 0 }), []], ['get', 'f', 'value'],
  ['keys', 'f'],
] });
programs.push({ name: 'once throws', pkg: 'once', ops: [
  ['call', 'once', [fnx({ id: 'fn', throw: 'boom' })], 'f'],
  ['apply', 'f', U, []], ['get', 'f', 'called'], ['apply', 'f', obj({ self: 0 }), []], ['keys', 'f'],
] });
programs.push({ name: 'once props copied', pkg: 'once', ops: [
  ['call', 'once', [fnx({ id: 'fn', props: [['x', 1], ['called', true], ['value', 'pre']], rets: ['r'] })], 'f'],
  ['keys', 'f'], ['apply', 'f', obj({ self: 0 }), []], ['get', 'f', 'x'],
] });
programs.push({ name: 'once last argument', pkg: 'once', ops: [
  ['call', 'once', [fnx({ id: 'fn', rets: [1] }), obj({ k: 'v', called: 1 })], 'f'], ['keys', 'f'], ['apply', 'f', obj({ self: 0 }), []],
  ['call', 'once', [fnx({ id: 'fn2' }), 'ab'], 'g'], ['keys', 'g'],
  ['call', 'once', [fnx({ id: 'fn3' }), U], 'h'],
  ['call', 'once', [fnx({ id: 'fn4' }), null]],
  ['call', 'once', [fnx({ id: 'fn5' }), 5], 'k'], ['keys', 'k'],
  ['call', 'once', [fnx({ id: 'fn6' }), hostx('hh', [['a', 1]])], 'm'], ['keys', 'm'],
] });
programs.push({ name: 'once values', pkg: 'once', ops: [
  ['call', 'once', [], 'f0'], ['call', 'once', [5], 'f1'], ['apply', 'f1', obj({ self: 0 }), []], ['call', 'once', [null]],
  ['call', 'once', [obj({ a: 1 })], 'f2'], ['apply', 'f2', obj({ self: 0 }), []], ['call', 'once', ['str'], 'f3'], ['keys', 'f3'],
  ['apply', 'f3', obj({ self: 0 }), []], ['call', 'once', [FN], 'f4'], ['apply', 'f4', obj({ self: 0 }), [1]], ['get', 'f4', 'value'],
] });
programs.push({ name: 'once strict', pkg: 'once', ops: [
  ['call', 'strict', [fnx({ id: 'fn', name: 'named', rets: [7] })], 'f'], ['keys', 'f'], ['get', 'f', 'onceError'],
  ['apply', 'f', obj({ self: 0 }), ['a']], ['apply', 'f', obj({ self: 0 }), ['b']], ['set', 'f', 'onceError', U], ['apply', 'f', obj({ self: 0 }), []],
  ['set', 'f', 'onceError', 42], ['apply', 'f', obj({ self: 0 }), []], ['set', 'f', 'onceError', sym('e')], ['apply', 'f', obj({ self: 0 }), []],
  ['set', 'f', 'called', 0], ['apply', 'f', obj({ self: 0 }), ['c']],
] });
programs.push({ name: 'once strict names', pkg: 'once', ops: [
  ['call', 'strict', [fnx({ id: 'anon' })], 'a'], ['get', 'a', 'onceError'],
  ['call', 'strict', [obj({ name: 'obj' })], 'c'], ['get', 'c', 'onceError'], ['apply', 'c', obj({ self: 0 }), []],
  ['call', 'strict', [null]], ['call', 'strict', [U]], ['call', 'strict', ['s'], 'd'], ['get', 'd', 'onceError'],
  ['call', 'strict', [obj({ name: sym('x') })]],
  ['call', 'strict', [fnx({ id: 'fn', name: 'x' }), obj({ onceError: 'mine' })], 'e'], ['get', 'e', 'onceError'],
] });
programs.push({ name: 'wrappy', pkg: 'wrappy', ops: [
  ['call', 'wrappy', [fnx({ id: 'w', props: [['wp', 1]], rets: [fnx({ id: 'ret', props: [['r', 1]] })] })], 'wrapper'],
  ['keys', 'wrapper'], ['get', 'wrapper', 'wp'],
  ['apply', 'wrapper', obj({ self: 1 }), [fnx({ id: 'cb', props: [['c1', 1], ['r', 2]] })]], ['keys', 'ret'],
  ['apply', 'wrapper', U, []], ['apply', 'wrapper', null, [obj({})]],
  ['apply', 'wrapper', obj({ self: 0 }), [obj({ z: 26 })]], ['keys', 'ret'],
  ['call', 'wrappy', [5]], ['call', 'wrappy', [obj({})]], ['call', 'wrappy', [U]],
  ['call', 'wrappy', [fnx({ id: 'w2', rets: [fnx({ id: 'r2' })] }), fnx({ id: 'cb2', props: [['k', 'v']] })], 'out'],
  ['keys', 'r2'],
  ['call', 'wrappy', [fnx({ id: 'w3', rets: [5] })], 'w3w'], ['apply', 'w3w', obj({ self: 0 }), [obj({ a: 1 })]],
  ['call', 'wrappy', [fnx({ id: 'w4', op: 'arg0' })], 'w4w'], ['apply', 'w4w', obj({ self: 0 }), [fnx({ id: 'same', props: [['s', 1]] })]],
  ['call', 'wrappy', [fnx({ id: 'w5', throw: 'nope' })], 'w5w'], ['apply', 'w5w', obj({ self: 0 }), []],
  ['call', 'wrappy', [fnx({ id: 'w6', rets: [fnx({ id: 'r6' })] })], 'w6w'], ['apply', 'w6w', obj({ self: 0 }), ['str']], ['keys', 'r6'],
  ['apply', 'w6w', obj({ self: 0 }), [null]],
] });


// ---- fast-json-stable-stringify ---------------------------------------------------------------------------------------

each('stableStringify', 'stableStringify value', VALUES.filter(v => v !== FN || true), v => [v]);
each('stableStringify', 'stableStringify json', [
  obj({ b: 1, a: 2, c: obj({ z: 1, y: arr([3, obj({ q: 1, p: 2 })]) }) }), obj({ '10': 1, '9': 2, b: 3, B: 4, 'é': 5, '': 6 }),
  arr([U, FN, sym('s'), num('NaN'), num('Infinity'), null, num('-0')]), obj({ u: U, f: FN, s: sym('x'), n: null }),
  obj({ d: date(0), bad: date(8640000000000001), far: date(8640000000000000), neg: date(-62198755200000), old: date(-1e14) }),
  objp([['toJSON', fnx({ id: 't', rets: [obj({ b: 1, a: 1 })] })]]), objp([['toJSON', fnx({ id: 't', rets: [U] })]]),
  objp([['toJSON', 5]]), arr([objp([['toJSON', fnx({ id: 't', rets: ['x'] })]])]), obj({ k: big(1) }),
  'a"b\c\n\u0001\u2028😀', obj({ '"q"': 1, 'a\nb': 2 }), map([[1, 2]]), set([1]), re('x'), err('e'), u8([3, 1]),
  arr([arr([]), obj({})]), host('h', [['toJSON', fnx({ id: 'hj', rets: [1] })]]),
  hostx('hx', [['b', 1], ['a', 2], ['toJSON', U]]), date(1e12),
], v => [v]);
for (const o of [U, null, 0, '', false, num('NaN'), true, 5, 'x', obj({}), obj({ cycles: true }), obj({ cycles: 1 }),
  obj({ cmp: 0 }), obj({ cmp: null }), obj({ cmp: '' }), obj({ cmp: 5 }), obj({ cmp: false }), obj({ cmp: num('NaN') }),
  obj({ cmp: 'x' }), host('o', [['cycles', true], ['cmp', U]])]) {
  call('stableStringify opts ' + JSON.stringify(o), 'stableStringify', [obj({ b: 1, a: 2 }), o]);
}
calls.push({ name: 'stableStringify cycle', fn: 'stableStringify', vals: [obj({ a: 1 }, { id: 'x' })], args: [objp([['x', ref('x')]])] });
calls.push({ name: 'stableStringify cycle self', fn: 'stableStringify', vals: [obj({ a: 1 }, { id: 'x' })], args: [ref('x')] });
{
  const cyc = obj({ a: 1 }, { id: 'c' });
  calls.push({ name: 'stableStringify cycles', fn: 'stableStringify', vals: [cyc], args: [ref('c'), obj({ cycles: true })] });
  calls.push({ name: 'stableStringify shared', fn: 'stableStringify', vals: [obj({ v: 1 }, { id: 's' })], args: [arr([ref('s'), ref('s')])] });
}
calls.push({ name: 'stableStringify array cycle', fn: 'stableStringify', vals: [arr([1], { id: 'a' })], args: [ref('a')], overflow: true });
for (const [name, cmp] of [['cmpkey', fnx({ id: 'c', op: 'cmpkey' })], ['cmpkeyrev', fnx({ id: 'c', op: 'cmpkeyrev' })],
  ['opts cmpkeyrev', obj({ cmp: fnx({ id: 'c', op: 'cmpkeyrev' }) })], ['throws', fnx({ id: 'c', throw: 'no' })],
  ['symbol', fnx({ id: 'c', rets: [sym('r')] })], ['bigint', fnx({ id: 'c', rets: [big(1)] })],
  ['strings', fnx({ id: 'c', rets: ['1', '-1', 'x', ''] })]]) {
  call('stableStringify cmp ' + name, 'stableStringify', [obj({ c: 1, a: 2, b: 3, d: obj({ y: 1, x: 2 }) }), cmp]);
}
{
  const r = rng(2026);
  const RESULTS = [-1, 0, 1, 0.5, -2, num('NaN'), '1', '-1', null, true, U, 1e300, num('-0')];
  for (const n of [2, 3, 4, 5, 8, 13, 31, 32, 33, 63, 64, 65, 100, 127, 128, 129, 200, 257]) {
    const props = [];
    const used = new Set();
    while (props.length < n) {
      const k = randomString(r, 'abcdefghij', 4);
      if (used.has(k) || String(Number(k)) === k) continue;
      used.add(k);
      props.push([k, props.length]);
    }
    for (const kind of ['cmpkey', 'cmpkeyrev', 'random']) {
      const cmp = kind === 'random'
        ? fnx({ id: 'c', rets: Array.from({ length: 4000 }, () => pick(r, RESULTS)) })
        : fnx({ id: 'c', op: kind });
      call(`stableStringify sort ${n} ${kind}`, 'stableStringify', [objp(props), cmp]);
    }
    call(`stableStringify sort ${n} default`, 'stableStringify', [objp(props)]);
  }
}


// ---- deepmerge --------------------------------------------------------------------------------------------------------

const DM = [
  [obj({ a: 1 }), obj({ b: 2 })], [obj({ a: obj({ x: 1 }) }), obj({ a: obj({ y: 2 }) })], [obj({ a: arr([1]) }), obj({ a: arr([2]) })],
  [arr([1, obj({ a: 1 })]), arr([2])], [arr([1]), obj({ a: 1 })], [obj({ a: 1 }), arr([1])], [obj({ a: obj({}) }), obj({ a: 5 })],
  [obj({ a: 5 }), obj({ a: obj({ b: 1 }) })], [obj({ d: date(0), r: re('x') }), obj({ d: date(5), r: re('y') })],
  [obj({}), obj({ d: date(5), r: re('y'), m: map([[1, 2]]), s: set([1]), u8: u8([1]), e: err('x') })],
  [obj({}), objx([['k', 1], [symx('s', { id: 'S' }), obj({ deep: 1 })]])],
  [objx([[symx('s', { id: 'S' }), obj({ a: 1 })]]), objx([[ref('S'), obj({ b: 2 })]])],
  [obj({}), objp([['__proto__', obj({ polluted: 1 })]], { own: true })], [obj({}), obj({ toString: 1, constructor: 2 })],
  [obj({ toString: 1 }), obj({ toString: 2 })], [5, obj({ a: 1 })], [null, obj({ a: 1 })], [obj({ a: 1 }), null],
  [obj({ a: 1 }), U], [obj({ a: 1 }), 'ab'], ['ab', obj({ '0': 'x' })], [obj({ a: 1 }), 5], [U, U], [null, null],
  [obj({ a: objx([[symx('r', { for: true }), 1]]) }), obj({ a: objx([['$$typeof', symx('react.element', { for: true })], ['p', 1]]) })],
  [obj({}), obj({ el: objp([['$$typeof', symx('react.element', { for: true })], ['p', 1]]) })],
  [obj({ '2': 1, b: 1 }), obj({ '1': 2, a: 2 })], [fnx({ id: 'ft', props: [['p', 1]] }), obj({ q: 2 })],
  [obj({}), fnx({ id: 'fs', props: [['p', obj({ z: 1 })]] })], [hostx('ht', [['a', obj({ x: 1 })]]), obj({ a: obj({ y: 1 }), b: 2 })],
  [obj({ a: obj({ x: 1 }) }), hostx('hs', [['a', obj({ y: 1 })], ['b', 2]])], [arr([]), arr([])], [arr([U, null]), arr([arr([1])])],
  [obj({ a: obj({ b: obj({ c: arr([1, obj({ d: 1 })]) }) }) }), obj({ a: obj({ b: obj({ c: arr([obj({ e: 2 })]) }) }) })],
];
DM.forEach((args, i) => {
  call('deepmerge ' + i, 'deepmerge', args);
  call('deepmerge clone false ' + i, 'deepmerge', [...args, obj({ clone: false }, { id: 'o' })]);
});
const DM_OPTIONS = [
  obj({ arrayMerge: fnx({ id: 'am', rets: [arr(['merged'])] }) }, { id: 'o' }),
  obj({ arrayMerge: fnx({ id: 'am', op: 'arg0' }) }, { id: 'o' }),
  obj({ isMergeableObject: fnx({ id: 'im', rets: [true, false, true, true, false] }) }, { id: 'o' }),
  obj({ isMergeableObject: fnx({ id: 'im', rets: [0] }) }, { id: 'o' }),
  obj({ customMerge: fnx({ id: 'cm', rets: [U, fnx({ id: 'merger', rets: ['custom'] }), 5] }) }, { id: 'o' }),
  obj({ customMerge: fnx({ id: 'cm', throw: 'cm' }) }, { id: 'o' }),
  obj({ arrayMerge: 5 }, { id: 'o' }), obj({ isMergeableObject: 'x' }, { id: 'o' }), obj({ clone: 0 }, { id: 'o' }),
  hostx('ho', [['clone', true]]), 5, 'opts', true, null, U, obj({ arrayMerge: null, isMergeableObject: 0 }, { id: 'o' }),
];
DM_OPTIONS.forEach((o, i) => {
  call('deepmerge options ' + i, 'deepmerge', [obj({ a: arr([1]), b: obj({ x: 1 }), c: 1 }), obj({ a: arr([2]), b: obj({ y: 2 }), d: obj({ z: 1 }) }), o]);
  call('deepmerge options arrays ' + i, 'deepmerge', [arr([obj({ p: 1 })]), arr([obj({ q: 1 })]), o]);
});
for (const a of [arr([]), arr([obj({ a: 1 }), obj({ b: 2 }), obj({ a: obj({ c: 3 }) })]), arr([arr([1]), arr([2])]),
  arr([obj({ a: 1 }), null]), arr([5, obj({ a: 1 })]), obj({}), 'abc', null, U, arr([obj({ a: arr([1]) }), obj({ a: arr([2]) })])]) {
  call('deepmerge.all ' + JSON.stringify(a), 'deepmerge.all', [a]);
  call('deepmerge.all clone ' + JSON.stringify(a), 'deepmerge.all', [a, obj({ clone: false }, { id: 'o' })]);
}
calls.push({ name: 'deepmerge cycle', fn: 'deepmerge', vals: [obj({ a: 1 }, { id: 'c' })], args: [obj({}), objp([['c', ref('c')]])] });
calls[calls.length - 1].vals[0].props.push(['self', ref('c')]);
calls[calls.length - 1].overflow = true;
calls.push({ name: 'deepmerge shared', fn: 'deepmerge', vals: [obj({ v: 1 }, { id: 's' })], args: [obj({ x: ref('s') }), obj({ y: ref('s') }), obj({ clone: false }, { id: 'o' })] });
calls.push({ name: 'deepmerge options cloneUnlessOtherwiseSpecified called', fn: 'deepmerge', args: [arr([1]), arr([obj({ k: 1 })]),
  obj({ arrayMerge: fnx({ id: 'am', rets: ['from custom'] }) }, { id: 'o' })] });


// ---- eventemitter3 ----------------------------------------------------------------------------------------------------

const EE = 'eventemitter3';
const ee = (name, ops, vals) => programs.push({ name: 'eventemitter3 ' + name, pkg: EE, vals, ops: [['new', 'EventEmitter', [], 'e'], ...ops] });
const L = (id, extra = {}) => fnx({ id, ...extra });
const M = (method, ...args) => ['method', 'e', method, args];
ee('basic', [
  M('eventNames'), M('on', 'a', L('f1')), M('on', 'a', L('f2'), obj({ ctx: 1 }, { id: 'ctx' })),
  M('emit', 'a', 1, 2), M('listeners', 'a'), M('listenerCount', 'a'),
  M('eventNames'), M('emit', 'b'), M('off', 'a', ref('f1')),
  M('emit', 'a', 3), M('listeners', 'a'), M('removeAllListeners', 'a'),
  M('eventNames'), M('listeners', 'a'), M('listenerCount', 'a'), M('emit', 'a'),
]);
ee('arguments', [
  M('on', 'x', L('f')),
  ...[0, 1, 2, 3, 4, 5, 6, 7].map(n => M('emit', 'x', ...Array.from({ length: n }, (_, i) => i))),
  M('on', 'x', L('g')),
  ...[0, 1, 2, 3, 4, 5, 6, 7].map(n => M('emit', 'x', ...Array.from({ length: n }, (_, i) => i))),
  M('emit', 'x', U),
]);
ee('once', [
  M('once', 'a', L('f')), M('once', 'b', L('g')), M('on', 'b', L('h')), M('once', 'b', L('k')), M('emit', 'a', 1),
  M('emit', 'a', 2), M('emit', 'b', 3), M('listeners', 'b'), M('emit', 'b', 4), M('eventNames'),
]);
ee('names', [
  ...['b', '2', 1, 'a', '10', '01', sym('s'), symx('t', { for: true }), U, null, true, 1.5, num('-0'), '', obj({}), arr([1, 2]), big(3)]
    .map((n, i) => M('on', n, L('f' + i))),
  M('eventNames'), M('emit', 2), M('emit', '1,2'), M('emit', U), M('emit', 'undefined'), M('emit', symx('t', { for: true })),
  M('emit', sym('s')), M('listenerCount', '[object Object]'), M('removeAllListeners', 0), M('eventNames'),
  M('on', '__proto__', L('p')), M('on', 'constructor', L('c')), M('eventNames'), M('emit', '__proto__', 'x'),
  M('listenerCount', 'toString'), M('emit', 'hasOwnProperty'),
]);
ee('removeListener', [
  M('on', 'a', L('f')), M('on', 'a', L('g')), M('on', 'a', ref('f'), obj({}, { id: 'c1' })), M('once', 'a', ref('f')),
  M('on', 'a', ref('g'), ref('c1')), M('removeListener', 'a', ref('f'), U, true), M('listeners', 'a'),
  M('removeListener', 'a', ref('f'), ref('c1')), M('listeners', 'a'), M('removeListener', 'a', ref('g'), obj({})),
  M('listeners', 'a'), M('removeListener', 'a', ref('g')), M('listeners', 'a'), M('listenerCount', 'a'),
  M('removeListener', 'a', L('other')), M('removeListener', 'a', ref('f'), obj({})), M('removeListener', 'a', ref('f'), U, true),
  M('listeners', 'a'), M('removeListener', 'a', ref('f')), M('eventNames'), M('removeListener', 'zz', ref('f')),
  M('on', 'b', ref('f')), M('on', 'c', ref('f')), M('removeListener', 'b'), M('eventNames'), M('removeListener', 'c', 0),
  M('eventNames'), M('on', 'd', ref('f')), M('once', 'd', ref('g')), M('removeListener', 'd', ref('f'), U, 1),
  M('listeners', 'd'), M('off', 'd', ref('g'), U, 1), M('eventNames'),
]);
ee('context', [
  M('on', 'a', L('f'), 0), M('on', 'a', ref('f'), ''), M('on', 'a', ref('f'), 'str'), M('on', 'a', ref('f'), 5),
  M('on', 'a', ref('f'), null), M('addListener', 'a', ref('f'), obj({ k: 1 })), M('emit', 'a', 'x'),
  M('removeListener', 'a', ref('f'), 'str'), M('listenerCount', 'a'), M('removeListener', 'a', ref('f'), 5), M('listenerCount', 'a'),
]);
ee('errors', [
  M('on', 'a', 5), M('on', 'a'), M('once', 'a', obj({})), M('on', 'a', 'f'), M('eventNames'),
  M('once', 't', L('thrower', { throw: 'boom' })), M('emit', 't'), M('eventNames'), M('on', 'u', L('t1', { throw: 'first' })),
  M('on', 'u', L('t2')), M('emit', 'u'), M('listenerCount', 'u'), M('on', 'v', FN), M('emit', 'v', 1),
]);
ee('changes during emit', [
  M('on', 'a', L('adder', { do: [M('on', 'a', fnx({ name: 'added' }))] })), M('on', 'a', L('second')), M('emit', 'a', 1), M('listeners', 'a'),
  M('emit', 'a', 2),
  M('on', 'b', L('remover', { do: [M('off', 'b', ref('victim'))] })), M('on', 'b', L('victim')), M('emit', 'b'), M('listeners', 'b'),
  M('on', 'c', L('clearer', { do: [M('removeAllListeners')] })), M('on', 'c', L('after')), M('emit', 'c'), M('eventNames'),
  M('once', 'd', L('reonce', { do: [M('emit', 'd', 'inner')] })), M('emit', 'd', 'outer'),
  M('on', 'f', L('f1')), M('on', 'f', L('adder2', { do: [M('off', 'f', ref('f1')), M('on', 'f', fnx({ name: 'late' }))] })),
  M('on', 'f', L('f3')), M('emit', 'f'), M('listeners', 'f'), M('emit', 'f'),
]);
ee('two emitters', [
  ['new', 'EventEmitter', [], 'e2'], M('on', 'a', L('f')), ['method', 'e2', 'on', ['a', ref('f')]],
  ['method', 'e2', 'emit', ['a']], M('emit', 'a'), ['method', 'e2', 'once', ['a', ref('f'), ref('e')]],
  ['method', 'e2', 'emit', ['a', 9]], ['method', 'e2', 'removeAllListeners', []], ['method', 'e2', 'eventNames', []],
  ['method', 'e2', 'emit', ['a']],
]);


// ---- camelcase --------------------------------------------------------------------------------------------------------

const CAMEL = ['foo', 'foo-bar', 'foo-bar-baz', 'foo--bar', '--foo-bar', '__foo__bar__', 'foo.bar', 'foo bar', '  foo  ',
  'Foo-Bar', 'fooBar', 'FooBar', 'FOOBAR', 'FOO-BAR', 'fooBAR', 'FOObar', 'XMLHttpRequest', 'ajaxXMLHttpRequest', 'h2w',
  'foo-2-bar', 'foo2bar', 'foo-bar2', '123', '1a2b3c', 'a1-2', 'b2b_registration_request', 'b2b-registration', '-', '--',
  '_', 'F', 'f', 'É', 'ß', 'ǅ', 'İstanbul', 'ISTANBUL', 'istanbul', 'ıi', 'Iı', 'Σ', 'ΣΑΣ', 'σας', 'ΆΣΣΟΣ', 'άσσος',
  'Ήρθε ή όχι', 'ή', 'Ή', 'ΐ', 'Θες', 'ΔΙΑΣΤΗΜΑ', 'αυτόματος', 'ἀϋλία', 'ᾳ', 'ᾼ', 'Ἀ', 'Ω', 'Ω', 'IJ', 'Ì', 'İa', 'iI',
  'i̇X', 'JJ', 'Į', 'ǰ', 'ﬃ', 'ŉ', 'Ǆa', 'ǅa', 'ǆa', '😀', 'a😀b', '😀A', '𝐀𝐁c', '𝐚-𝐛', 'a-😀', 'foo-!bar', 'a-_!b',
  'a__!', 'a.-_.-x', 'a-.!', 'foo_1st', '1st_foo', '42-foo', 'x²y', 'a-²', '٣-a', 'foo-ⅷ', 'Δ-δ', 'FOO_bar-BAZ', 'a b',
  'a\tb', 'Ǳ', 'ǲabc', 'a-ǳ', 'ÀÉÎ', 'ÄpfelÖl', 'café-noir', 'été-Été', 'mañana-MAÑANA', 'foo-ß', 'x-ﬁ', 'x-ŉ', 'abcDEF-GHI',
  'ABC1DEF', 'A1b', 'àB', 'a-̀', 'Ab', 'aB', 'AB', 'ABc', 'aBC', 'aBc'];
for (const s of CAMEL) {
  call('camelCase ' + JSON.stringify(s), 'camelCase', [s]);
  call('camelCase pascal ' + JSON.stringify(s), 'camelCase', [s, obj({ pascalCase: true })]);
  call('camelCase consecutive ' + JSON.stringify(s), 'camelCase', [s, obj({ preserveConsecutiveUppercase: true })]);
  call('camelCase pascal consecutive ' + JSON.stringify(s), 'camelCase', [s, obj({ pascalCase: true, preserveConsecutiveUppercase: true })]);
  call('camelCase no locale ' + JSON.stringify(s), 'camelCase', [s, obj({ locale: false })]);
}
const LOCALE_STRINGS = ['İstanbul', 'ISTANBUL', 'istanbul-ırmak', 'Iİiı', 'İa', 'Ì̇x', 'İ̖',
  'Iİiıİ̇İJį̇Ì', 'JJ̀', 'Į́', 'ÌÍĨ', 'i̇́', 'i̖̇', 'ΆΣΣΟΣ', 'άσσος', 'Ήρθε ή όχι',
  'ή', 'ὈΔΥΣΣΕΎΣ', 'άι', 'άϊ', 'ᾳ', 'ᾼ', 'ᾈ', 'άι', 'ή-ή', 'x-ή', 'Ω', 'aἐ', 'ΐ', 'ΐ', 'ῥ', 'ϋ̈́',
  'ά̈', 'ἀΐ', 'Θες-ήΤ', 'ὴ', 'ῌ', 'ᾟ', 'ᾴ', 'ϐϑ', 'abc', 'foo-bar', 'ß-ß', 'ǰ-ǰ', 'i', 'I', 'ı', 'ü', 'σ'];
const LOCALES = ['tr', 'az', 'lt', 'el', 'en', 'en-US', 'TR', 'tr-TR', 'tur', 'aze', 'azj', 'lit', 'ell', 'gre', 'az-Latn',
  'el-polyton', 'de', 'und', 'zh-Hant-TW', 'lt-x-tr', 'tr-u-co-trad', 'en-t-tr'];
for (const loc of LOCALES) {
  for (const s of LOCALE_STRINGS) {
    call(`camelCase locale ${loc} ${JSON.stringify(s)}`, 'camelCase', [s, obj({ locale: loc })]);
    call(`camelCase locale pascal ${loc} ${JSON.stringify(s)}`, 'camelCase', [s, obj({ locale: loc, pascalCase: true })]);
  }
}
const BAD_LOCALES = ['', 'x', 'root', 'Latn', 'tr_TR', 'en-u', 'en-u-c-x', 'x-tr', 'en-variant-variant', 'en-a-x-a-x',
  'en-a-b-a-c', 'en-US-US', 'en-x', 'en--US', '-en', 'en-', 'abcdefghi', 'de-1996-1996', 'i-klingon', 'en-gb-oed',
  'sgn-be-fr', 'en-u-a', 'zh-min', 'i-default', 'en-1234', 'en-12345', 'en-123', 'en-t-tr', 'en-t-a1-foo', 'en-u-ca',
  'abcde', 'art-lojban', 'cel-gaulish', 'en-u-attr-ca-buddhist', 'en-u-ca-x-a', 'en-a-bbb-x-a-ccc', 'en-t-a1', 'en-t',
  'en-t-tr-t0-abc', 'en-t-tr-tr', 'tr-Latn-TR-1996-abcdef-u-co-trad-t-de-x-q', 'EL-gr', 'ÉN', 'en ', ' en', 'en-Latn-Latn',
  'en-a-ab', 'en-a-abcdefghi', 'en-u-ab-abcdefghi', 'en-x-abcdefghi', 'en-x-a-b', '1en', 'e1', 'en-t-a1-ab', 'en-u-1a',
  'en-u-a1', 'en-u-a1-ab', 'en-0abc', 'en-0ab', 'en-abcde-ABCDE'];
for (const loc of BAD_LOCALES) {
  call('camelCase validity ' + JSON.stringify(loc), 'camelCase', ['ii-II', obj({ locale: loc })]);
}
for (const loc of [U, null, 5, true, sym('l'), big(1), arr([]), arr(['tr', 'en']), arr(['en', 'tr']), arr([5]), arr([null]),
  arr([arr(['tr'])]), arr(['x!']), arr([obj({})]), obj({ length: 1, '0': 'tr' }), obj({ length: '1', '0': 'el' }),
  obj({ length: 2, '1': 'tr' }), obj({ length: -1, '0': 'tr' }), map([[1, 2]]), 'tr', host('loc', [['length', 1], ['0', 'tr']]),
  host('loc', [['length', 2], ['0', 'lt']]), u8([1])]) {
  call('camelCase locale value ' + JSON.stringify(loc), 'camelCase', ['Iİ-ii-σΣ', obj({ locale: loc })]);
  call('camelCase locale value short ' + JSON.stringify(loc), 'camelCase', ['I', obj({ locale: loc })]);
  call('camelCase locale value empty ' + JSON.stringify(loc), 'camelCase', ['--', obj({ locale: loc, pascalCase: true })]);
}
each('camelCase', 'camelCase input', VALUES, v => [v]);
for (const a of [arr([]), arr(['foo', 'bar']), arr([' foo ', '', '  ', 'Bar']), arr(['FOO', 'BAR']), arr([null]), arr([U]),
  arr([5]), arr(['a', 5]), arr([arr(['x'])]), arr([obj({})]), arr(['a-b', 'c_d'])]) {
  call('camelCase array ' + JSON.stringify(a), 'camelCase', [a]);
}
for (const o of [U, null, 5, 'xy', true, obj({}), obj({ pascalCase: 1 }), obj({ pascalCase: '' }), obj({ locale: 0 }),
  obj({ preserveConsecutiveUppercase: 'yes' }), hostx('opts', [['pascalCase', true], ['locale', 'tr']]), arr([true]),
  objp([['__proto__', obj({ pascalCase: true })]], { own: true })]) {
  call('camelCase options ' + JSON.stringify(o), 'camelCase', ['foo-BAR-baz', o]);
}


// ---- pathe ------------------------------------------------------------------------------------------------------------

const PATHS = ['', '.', '..', '/', '//', '///', 'a', 'a/', 'a//b', '/a/b/', 'a/./b', 'a/../b', '../a', '../../a/b', 'a/b/../../..',
  '/a/../..', '/..', './', './/', 'C:', 'C:/', 'C:\\', 'c:\\a\\b', 'c:/a/../..', 'C:a', '\\\\server\\share\\x', '//server/share',
  '\\\\?\\C:\\x', '\\\\.\\pipe', '//./x', 'a\\b\\c', '\\a', '/a/b.txt', 'a/b.tar.gz', '.bashrc', 'a/.b', 'a.', 'a..', '...',
  'a/b/c/', 'file:///x', 'é/ü/😀.x', 'a b/c d', 'a/\n/b', '/a/b/c/d/e/../../f', 'x/y/.', 'x/y/..', '/../a', 'a/../../..',
  '\u2028/a', 'C:/a/b', 'z:/', 'D:/../x', '../../..'];
const P = (fn, args) => call(`pathe.${fn} ${JSON.stringify(args)}`, 'pathe.' + fn, args);
for (const p of PATHS) {
  for (const fn of ['normalize', 'dirname', 'extname', 'isAbsolute', 'toNamespacedPath', 'parse']) P(fn, [p]);
  P('basename', [p]);
  P('resolve', [p]);
  P('join', [p]);
  P('normalizeString', [p, true]);
  P('normalizeString', [p, false]);
  P('utils.filename', [p]);
}
for (const p of ['a/b.txt', 'a/b.txt/', 'b.txt', '.txt', 'x.txt.txt', 'a/b', 'ab']) {
  for (const e of ['.txt', 'txt', 't', '', 'b.txt', 5, U, null, re('x'), sym('e'), arr(['.txt']), 'xx.txt']) P('basename', [p, e]);
}
for (const v of VALUES) {
  for (const fn of ['normalize', 'dirname', 'extname', 'isAbsolute', 'toNamespacedPath', 'parse', 'basename', 'resolve',
    'join', 'normalizeString', 'utils.filename']) {
    if (v === FN || (v && v.$ === 'date')) continue;
    // normalizeString of an array or a typed array (a value with a length that is no string) is not modelled
    if (fn === 'normalizeString' && v && (v.$ === 'arr' || v.$ === 'u8')) continue;
    P(fn, [v]);
  }
  P('relative', [v, 'a']);
  P('relative', ['a', v]);
  P('matchesGlob', [v, '*']);
}
for (const args of [[], ['a', 'b', 'c'], ['/a', 'b', '/c'], ['a/', '/b'], ['a/', 'b'], ['a', '/b'], ['', 'a', '', 'b'], ['a', null, 'b'],
  ['a', 0, 'b'], ['a', 5], [5, 'a'], ['a', arr(['/x'])], ['a/', arr(['/x', 'y'])], ['a', arr(['x'])], ['a', sym('s')], ['a', obj({})],
  ['/', '/'], ['//', 'a'], ['a\\', '\\b'], ['C:\\', 'x'], ['..', 'a'], ['a', '..', '..', 'b'], ['a', U, 'b']]) {
  P('join', args);
  P('resolve', args);
}
for (const [from, to] of [['/a/b', '/a/c'], ['/a/b/c', '/a'], ['/a', '/a/b/c'], ['a', 'b'], ['/', '/'], ['C:/a', 'D:/b'],
  ['C:/a/b', 'C:/a/c'], ['c:/a', 'C:/a'], ['/a/b', 'a/b'], ['', ''], ['.', '..'], ['/x/y', '/x/y'], ['C:/', 'C:/a'],
  ['/C:', '/C:/x'], ['//a/b', '/a/c'], ['a/b/c', 'a/b/c/d'], ['a/b/c/d', 'a/b']]) {
  P('relative', [from, to]);
}
for (const p of [obj({ root: '/', dir: '/a', base: 'b.txt' }), obj({ dir: 'a', name: 'b', ext: 'txt' }), obj({ dir: 'a', name: 'b', ext: '.txt' }),
  obj({ name: 'b', ext: 'txt' }), obj({ root: '/', name: 'x' }), obj({ root: 'C:\\', dir: 'C:\\a', base: 'b' }), obj({ base: 'only' }),
  obj({}), obj({ ext: 5 }), obj({ ext: '.x', name: null, base: null }), obj({ dir: 5, base: 6 }), obj({ root: 'r', dir: 'd', base: 'b' }),
  obj({ dir: 'a', base: U, name: U, ext: 'e' }), obj({ dir: sym('d') }), null, U, 'str', 5, arr([]),
  host('p', [['ext', 'js', 'ts'], ['root', '', '/'], ['dir', 'a'], ['base', U], ['name', 'n']])]) {
  P('format', [p]);
}
const GLOBS = ['*', '**', '***', '****', '*.js', '**/*.js', '**/*', '**/a', '**/*a', '**/a.js', '**/*.{js,ts}', '**/{a,b}', '**/x{a,b}',
  'a/**', 'a/**/b', 'a/**/**/b', '**/**/a', '/**/', 'a/**/', '**a', 'a**', 'a**b', 'a/**b', '**/', 'a/*/b', '*/', '*/**/', 'a?c', '???',
  '[abc]', '[!abc]', '[^abc]', '[a-c]', '[c-a]', '[A-z]', '[z-A]', '[0-9]', '[9-0]', '[a-]', '[-a]', '[--%]', '[%--]', '[]', '[!]',
  '[\\]]', '[\\d]', '[\\d-a]', '[a-\\d]', '[\\w]', '[\\s]', '[\\b]', '[\\B]', '[\\c]', '[\\cA]', '[\\c1]', '[\\x41]', '[\\u0041]',
  '[\\101]', '[\\0]', '[^/]', '[/]', 'a[/]', '[[]', '[{]', '[}]', '[.]', '[$]', '[|]', '[(]', '[)]', '[\\-]', '[a\\-z]', '[\\\\]', '[',
  ']', 'a]', '{a,b}', '{a,b,}', '{,a}', '{a}', '{}', '{a,{b,c}}', '{a,*}', '{a,?}', '{a,[bc]}', '{a,**}', '{a,b}/{c,d}', '{1..3}',
  '{3..1}', '{01..3}', '{1..03}', '{a..c}', '{c..a}', '{A..C}', '{a..C}', '{aa..ad}', '{y..ab}', '{1..3}x', 'x{0..10}', '{a,b',
  'a,b}', '{a,\\}}', '{a\\,b}', '{$,^}', '{.,(}', '{a,]}', '{a,[}', '{a,b}c{d,e}', '!a', '!!a', '!!!a', '!!!!a', '!', '!!', '!*',
  '!*.js', '!**/a', '!{a,b}', 'a!', '!a!', '\\*', '\\?', '\\a', '\\1', '\\8', '\\0', '\\07', '\\377', '\\400', '\\d', '\\D', '\\w',
  '\\W', '\\s', '\\S', '\\b', '\\B', '\\bx', 'x\\b', '\\cA', '\\c', '\\c1', '\\x41', '\\x4', '\\u0041', '\\u004', '\\u{41}', '\\k',
  '\\p{L}', '\\.', '\\\\', '\\/', 'a\\', '\\', '!a\\', 'a\\b', '$', '^', '.', '+', '(', ')', '|', 'a|b', '(a)', 'a+', 'a{2}', '{2}',
  'a.b', 'a\nb', '\n', 'a\r', 'a\u2028b', '\n**x', 'a**\n', 'é', '😀', '?😀', '??', '[😀]', '*😀', '{😀,x}', 'constructor', 'toString',
  '__proto__', 'valueOf', 'hasOwnProperty', '!constructor', '!toString', '!__proto__', '{constructor,x}', 'function Object() { [native code] }',
  '', ' ', 'a b', '**/a b', '**/a{b, c}', 'a/b/c', '/a', 'a/', '//a', 'a//b', '*.{js,ts,}', '**/*.{,js}', '**/*{a}', '**/{a,b}.js'];
const GLOB_PATHS = ['a', 'b', 'c', 'ab', 'abc', 'a.js', 'x/a.js', 'x/y/a.js', '.a.js', 'a/b', 'a/x/b', 'a/x/y/b', 'a/', 'a//b', '/a', '/',
  '', '*', '?', '[', ']', '{', '}', '!a', 'a!', '\\', 'a\\b', 'a/b/c', '1', '2', '01', '10', 'aa', 'ad', 'x', 'X', 'A', 'B', 'é', '😀',
  'a$', 'a b', 'x/a b', '-', '%', '9', 'a\nb', 'z', 'Z', '.', '..', 'a.b', 'ab.js', 'a.ts', 'x/ab', 'x/a', 'ac', 'abc.js', 'xa',
  'function Object() { [native code] }', 'A1', '_'];
for (const g of GLOBS) {
  call(`pathe.matchesGlobEach ${JSON.stringify(g)}`, 'pathe.matchesGlobEach', [arr(GLOB_PATHS.slice()), g]);
}
for (const g of GLOBS) {
  for (const p of ['a', 'a.js', 'x/a.js', 'a/b', '/a', 'ab', '']) {
    call(`pathe.matchesGlob ${JSON.stringify(p)} ${JSON.stringify(g)}`, 'pathe.matchesGlob', [p, g]);
  }
}
for (const g of [arr([]), arr(['a', 'b']), arr(['**/', 'a']), arr(['a/', 'b/**']), arr(['x/', '[/]']), arr([5]), arr(['5', 5]), 5, null, U,
  true, arr([arr(['a'])]), arr([arr(['ab'])]), arr([null]), arr([U]), sym('g'), arr(['[z-a]', 'a']), arr(['a', '[z-a]']), obj({}),
  re('a'), arr([obj({})])]) {
  for (const p of ['a', 'a/', 'a/b', '5', 'null', 'undefined', 'true', 'b/', '[object Object]', '/a/']) {
    call(`pathe.matchesGlob value ${JSON.stringify(g)} ${p}`, 'pathe.matchesGlob', [p, g]);
  }
}
for (const name of ['delimiter', 'posix', 'win32', 'basename', 'sep', 'join', 'toString', 'constructor', 'hasOwnProperty',
  'valueOf', '__proto__', 'nope', 'matchesGlob', 'normalizeWindowsPath', 'default']) {
  for (const v of ['posix', 'win32', 'default']) call(`pathe.${v}.get ${name}`, `pathe.${v}.get`, [name]);
}
const ALIASES = [
  obj({ '@': '/src', '@/components': '@/comp', '~': '/home', '~/x': '~/y/x', '#a': '#b', '#b': '/b' }),
  obj({ a: 'b', 'a/b': 'a/c', 'a/b/c': 'x' }), obj({ '1': 'one', '0': '/zero', b: '1/x', a: '0/y' }),
  obj({ x: 5, y: 'x/q' }), obj({ x: null, y: 'x' }), obj({ x: U }), obj({ '@': '@/x' }), obj({ '@/': '/src/', 'b': '@/c' }),
  obj({ __proto__: 'z' }), objp([['__proto__', '/p']], { own: true }), obj({}), 'str', arr(['a/', 'b']),
  hostx('al', [['@', '/src'], ['x', '@/y']]), objx([['a', '/a'], [symx('pathe:normalizedAlias', { for: true }), true]]),
  objx([['a', '/a'], [symx('pathe:normalizedAlias', { for: true }), 0]]),
];
ALIASES.forEach((a, i) => {
  call('pathe.utils.normalizeAliases ' + i, 'pathe.utils.normalizeAliases', [a]);
  for (const p of ['@/components/x', '@/x', '@', '@x', '~/x/z', '~', 'a/b/c/d', 'a/bc', 'a', '#a/q', '1/z', '0', 'x/w', 'y/v',
    'C:\\a\\b', '/src/a', '/home/u', 'b/q', '/p/x', 'str', '0/x']) {
    call(`pathe.utils.resolveAlias ${i} ${p}`, 'pathe.utils.resolveAlias', [p, relabel(a, '')]);
    call(`pathe.utils.reverseResolveAlias ${i} ${p}`, 'pathe.utils.reverseResolveAlias', [p, relabel(a, '')]);
  }
});
for (const a of [null, U, 5]) {
  call('pathe.utils.normalizeAliases ' + JSON.stringify(a), 'pathe.utils.normalizeAliases', [a]);
  call('pathe.utils.resolveAlias ' + JSON.stringify(a), 'pathe.utils.resolveAlias', ['a', a]);
}
for (const p of [0, 5, null, U, '', true]) {
  call('pathe.utils.resolveAlias path ' + JSON.stringify(p), 'pathe.utils.resolveAlias', [p, obj({ a: 'b' })]);
  call('pathe.utils.resolveAlias path no aliases ' + JSON.stringify(p), 'pathe.utils.resolveAlias', [p, obj({})]);
  call('pathe.utils.reverseResolveAlias path ' + JSON.stringify(p), 'pathe.utils.reverseResolveAlias', [p, obj({ a: 'b' })]);
}
for (const v of [5, re('/'), sym('s'), arr(['/x/']), null, arr(['/', '/'])]) {
  call('pathe.utils.reverseResolveAlias value ' + JSON.stringify(v), 'pathe.utils.reverseResolveAlias', ['/x/y', objp([['a', v]])]);
}
calls.push({ name: 'pathe.utils.normalizeAliases twice', fn: 'pathe.utils.normalizeAliases', vals: [], args: [obj({ a: 'b' })] });
{
  // regular expressions as V8 parses and matches them, for the matcher of matchesGlob
  const SOURCES = ['^a$', '^(?:a|b)$', '^[^/]*$', '^.*$', '^(?!^a$).*?$', '^(?!^(?!^$).*?$).*?$', '^a\\$', '^\\1$', '^\\8$',
    '^\\07$', '^\\400$', '^[\\d-a]$', '^\\b.\\B$', '^(?:^|.*/)a$', '^(?:/.+/|/)$', '^x(?:/.*|$)$', '^[\\c]$', '^\\c$', '^\\cA$',
    '^[\\b]$', '^\\u0041\\x41$', '^\\u004$', '^function Object() { [native code] }$', '^a{2}$', '^a{2,}$', '^a{,2}$', '^a{2,1}$',
    '^{$', '^}$', '^]$', '^*$', '^a**$', '^(?=a)*a$', '^(?a)$', '^(a$', '^a)$', '^[a$', '^[z-a]$', '^\\', '^[\\w-]$', '^\\k$', '^(?:a|)$',
    '^(?:)*$', '^(?:a*)*b$', '^\\s\\S\\w\\W\\d\\D$', '^[^]$', '^[]$', '^.$', '^..$'];
  const STRINGS = ['', 'a', 'b', 'aa', 'ab', 'a/b', '/', '//', 'x/y/a', 'x', 'x/', 'x/y', '$', 'a$', '\u0001', '\u0007', '\u0020',
    '8', '\u0008', '\\c', 'c', 'AA', '{', '}', ']', '*', 'aaa', 'a\nb', '\n', '😀', ' \u00a0_!5x', 'function Object() { [native code] }',
    'function Object  [native code] }', '-', 'w', 'k', 'é'];
  for (const src of SOURCES) call('regex.test ' + src, 'regex.test', [src, arr(STRINGS.slice())]);
}


// ---- internal/jslocale and internal/jssort, directly ------------------------------------------------------------------

{
  // toLocaleUpperCase and toLocaleLowerCase of strings of the characters that the four languages map their own way,
  // with combining marks of every kind of class around them (U+0316: 220, U+0315: 232, U+0345: 240, U+0301 and U+0307:
  // 230, U+0308, U+0342, U+0344, U+0313, U+0314, U+0343, U+0304, U+0306, U+0311, U+0302, U+0303)
  const ALPHABET = ['I', 'i', 'İ', 'ı', 'J', 'j', 'Į', 'į', 'Ì', 'Í', 'Ĩ', 'ì', 'í', 'ĩ', '̇', '̀', '́', '̖',
    '̕', 'ͅ', '̈', '͂', '̈́', '̓', '̔', '̓', '̄', '̆', '̑', '̂', '̃',
    'α', 'ά', 'ε', 'έ', 'η', 'ή', 'ι', 'ί', 'ϊ', 'ΐ', 'ο', 'ό', 'υ', 'ύ', 'ϋ', 'ΰ', 'ω', 'ώ', 'Ά', 'Ή', 'Ί', 'Ϊ', 'Ό', 'Ύ', 'Ϋ', 'Ώ',
    'ᾳ', 'ῃ', 'ῳ', 'ᾼ', 'ῌ', 'ῼ', 'ἀ', 'ἄ', 'ᾀ', 'ᾄ', 'ὴ', 'ῆ', 'ῇ', 'ϐ', 'ς', 'σ', 'Σ', 'Ω', 'Ω', 'ß', 'ŉ', 'ǰ', 'a', 'Z', ' ',
    '.', '-', '­', '‍', '😀', '𝐀', 'ǅ', 'ﬁ', 'İ̇', 'ϒ', 'ϓ', 'ϔ'];
  const r = rng(4242);
  const strings = ['', 'I', 'i', 'İ', 'Iİiı', 'İ', 'İ̖', 'İ̕', 'Ì̇', 'i̇', 'i̖̇',
    'j̇́', 'J́', 'J̖́', 'Į̀', 'ÌÍĨ', 'ΆΣΣΟΣ', 'άσσος', 'Ήρθε ή όχι', 'ή', 'ή', 'ῄ',
    'ὈΔΥΣΣΕΎΣ', 'άι', 'άϊ', 'άι', 'ά̈ι', 'ᾳ', 'ᾼ', 'ᾴ', 'ᾈͅ', 'ϋ̈́', 'ΐ', 'ΐ', 'x ή y',
    'aή', 'ή.', '­ή', 'ή­', 'ῆ', 'ἤ', 'ω̑', 'αί', 'αύ', 'εύ', 'ά́ι'];
  for (let i = 0; i < 1500; i++) strings.push(randomString(r, ALPHABET, 8));
  for (const loc of ['tr', 'az', 'lt', 'el', 'en']) {
    call(`toLocaleUpperCase ${loc}`, 'toLocaleUpperCase', [arr(strings.slice()), loc]);
    call(`toLocaleLowerCase ${loc}`, 'toLocaleLowerCase', [arr(strings.slice()), loc]);
  }
}
{
  // Array.prototype.sort with comparators of each kind over structured and random orders: the sorted array, the number
  // of comparator calls and a hash of their pairs
  const r = rng(1234);
  const orders = n => ({
    random: Array.from({ length: n }, () => Math.floor(r() * n)),
    sorted: Array.from({ length: n }, (_, i) => i),
    reversed: Array.from({ length: n }, (_, i) => n - i),
    halves: Array.from({ length: n }, (_, i) => (i < n / 2 ? i * 2 : (i - n / 2) * 2 + 1)),
    sawtooth: Array.from({ length: n }, (_, i) => i % 7),
    equal: Array.from({ length: n }, () => 3),
    runs: Array.from({ length: n }, (_, i) => (Math.floor(i / 40) % 2 ? 1000 - i : i)),
  });
  for (const n of [0, 1, 2, 7, 8, 9, 31, 32, 33, 63, 64, 65, 100, 127, 128, 129, 255, 256, 257, 500, 1000, 2000]) {
    for (const [order, items] of Object.entries(orders(n))) {
      for (const kind of ['sub', 'rev', 'zero', 'random', 'default']) {
        call(`sort ${n} ${order} ${kind}`, 'sort', [arr(items), kind]);
      }
    }
  }
}


// ---- cases that the first mutation run asked for ----------------------------------------------------------------------

call('contentType.parse a parameter after text', 'contentType.parse', ['a/b; x=1 junk; y=2']);
call('classNames toString a Map', 'classNames', [objp([['toString', map([[1, 2]])]])]);
call('classNamesDedupe toString a Map', 'classNamesDedupe', [objp([['toString', map([[1, 2]])]])]);
call('punycode.decode not basic', 'punycode.decode', ['\u00e9-abc']);
call('punycode.toUnicode upper case', 'punycode.toUnicode', ['xn--Bcher-kva.de']);
call('punycode.toASCII DEL', 'punycode.toASCII', [String.fromCharCode(0x61, 0x7f) + '.com']);
call('deepmerge own __proto__ target', 'deepmerge', [objp([['__proto__', obj({ x: 1 })], ['a', 1]], { own: true }), obj({ b: 2 })]);
for (const [mLen, nBytes] of [[23, 8], [10, 8], [3, 6]]) {
  for (const isLE of [true, false]) {
    call(`ieee754.write 1.5 ${mLen}/${nBytes} ${isLE}`, 'ieee754.write', [zeros(nBytes), 1.5, 0, isLE, mLen, nBytes]);
    call(`ieee754.read ${mLen}/${nBytes} ${isLE}`, 'ieee754.read', [u8([63, 248, 1, 2, 3, 4, 5, 6].slice(0, nBytes)), 0, isLE, mLen, nBytes]);
  }
}
call('rangeParser combine index', 'rangeParser', [1000, 'bytes=2-3,10-11,0-1', obj({ combine: true })]);
call('camelCase array of other white space', 'camelCase', [arr(['\tfoo\n', 'bar'])]);
call('camelCase host locale astral', 'camelCase', ['a\ud83d\ude00B', obj({ locale: host('loc', [['length', 1], ['0', 'en']]) })]);
for (const tag of ['en-a-bbb-a-ccc', 'EN-A-BBB-A-CCC', 'en-b-bbb-b-ccc']) call('camelCase validity ' + tag, 'camelCase', ['ii-II', obj({ locale: tag })]);
{
  // runs of lengths that drive TimSort's merges through each branch of its invariant
  const lengths = [300, 120, 90, 70, 65, 200, 64, 500, 66, 80, 150, 64, 64, 300, 70];
  const items = [];
  let v = 0;
  lengths.forEach((n, k) => {
    for (let i = 0; i < n; i++) items.push(k % 2 ? 100000 - (v++) : v++);
  });
  for (const kind of ['sub', 'rev', 'random']) call('sort varied runs ' + kind, 'sort', [arr(items), kind]);
  for (const kind of ['sub', 'rev']) call('sort varied runs reversed ' + kind, 'sort', [arr(items.slice().reverse()), kind]);
}
for (const p of ['C:/x', 'c:\\x', 'D:']) call('pathe.dirname ' + p, 'pathe.dirname', [p]);
call('pathe.basename NaN length', 'pathe.basename', ['a5', 5]);
call('pathe.utils.reverseResolveAlias two', 'pathe.utils.reverseResolveAlias', ['/x/y/z', obj({ b: '/x/y', a: '/x' })]);
call('pathe.utils.reverseResolveAlias two reversed', 'pathe.utils.reverseResolveAlias', ['/x/y/z', obj({ a: '/x', b: '/x/y' })]);
call('regex.test \\s', 'regex.test', ['^\\s$', arr([String.fromCharCode(0xfeff), ' ', 'x'])]);
for (const src of ['b', 'a|^b', '{2}', 'a|{1}', 'x{1}{', '$a|b']) call('regex.test ' + src, 'regex.test', [src, arr(['ab', 'b', 'xa', 'a', '{', ''])]);


// ---- cases that the second mutation run asked for ---------------------------------------------------------------------

call('classNames toString that gives an array', 'classNames',
  [objp([['toString', objp([['toString', fnx({ id: 't', rets: [arr(['[native code]'])] })]])], ['q', 1]])]);
call('punycode.toUnicode two bad labels', 'punycode.toUnicode', ['xn--a!.xn--99999999999']);
calls.push({ name: 'stableStringify cycles of an object', fn: 'stableStringify',
  vals: [objp([['a', 1], ['self', ref('x')]], { id: 'x' })], args: [ref('x'), obj({ cycles: true })] });
{
  // run lengths for which TimSort's second invariant check decides a merge (found by a search over random lengths)
  const items = [];
  let v = 0;
  [291, 375, 429, 125, 116, 154, 230, 441].forEach((n, k) => {
    for (let i = 0; i < n; i++) items.push(k % 2 ? 1000000 - (v++) : v++);
  });
  call('sort runs of the second invariant', 'sort', [arr(items), 'sub']);
}
for (const g of ['!![\n**]', '{01..03}', '{001..10}', '{10..001}']) {
  call(`pathe.matchesGlobEach ${JSON.stringify(g)}`, 'pathe.matchesGlobEach', [arr(['\n', '!!\n', 'x', '01', '1', '003', '010', '10', '*']), g]);
}

// ---- output -----------------------------------------------------------------------------------------------------------

const patheEnv = [
  { name: 'linux', platform: 'linux', cwd: '/work/app' },
  { name: 'win32', platform: 'win32', cwd: 'C:\\work\\app' },
];

process.stdout.write(JSON.stringify({ calls, programs, patheEnv }, null, 0)
  .replace(/\},\{"name"/g, '},\n{"name"') + '\n');
