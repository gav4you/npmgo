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
  call(fn + ' readable state a function', fn, [obj({ pipe: FN, _read: FN, _readableState: FN })]);
  call(fn + ' readable state a string', fn, [obj({ pipe: FN, _read: FN, _readableState: 'state' })]);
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

// ---- natural-compare --------------------------------------------------------------------------------------------------

const NATURAL = ['', 'a', 'a1', 'a2', 'a10', 'a01', 'a001', 'A', 'b', 'a-1', 'a.1', '1.5', '1.10', 'x9y', 'x10y',
  '\u00e9', 'z', '~', ' ', '-', '0', '00', '007', '7', '10', '9', 'img12.png', 'img10.png', 'IMG12', '\ud83d\ude00',
  'a\ud83d\ude001', '0x10', '1e3', 'ab', 'abc', 'abd', '\u0000', '\u007f', '\u0080', '+', '@'];
for (const a of NATURAL) for (const b of NATURAL) call('naturalCompare', 'naturalCompare', [a, b]);
for (const v of VALUES) {
  call('naturalCompare value a', 'naturalCompare', [v, 'a']);
  call('naturalCompare a value', 'naturalCompare', ['a', v]);
}
call('naturalCompare no arguments', 'naturalCompare', []);
call('naturalCompare one argument', 'naturalCompare', ['undefined']);
{
  const r = rng(11);
  const letters = ['a', 'b', '0', '1', '9', '.', '-', ' ', 'B', '\u00e4'];
  for (let k = 0; k < 300; k++) call('naturalCompare random', 'naturalCompare', [randomString(r, letters, 8), randomString(r, letters, 8)]);
}
const ALPHABETS = ['ABCDEFGHIJKLMNOPQRSTUVWXYZabcdefghijklmnopqrstuvwxyz', 'zyxa', '\u00e4a', 'ba', '0123456789', '-',
  arr(['b', 'a']), arr([]), U, num('NaN')];
for (const alphabet of ALPHABETS) {
  for (const [a, b] of [['a', 'b'], ['b', 'a'], ['za', 'ya'], ['\u00e4', 'a'], ['a1', 'a10'], ['a', 'aa'], ['ab', 'a'],
    ['x', 'y'], ['1', '2'], ['-', 'a'], ['A', 'a'], ['', 'a'], ['a', 'a']]) {
    // with a string alphabet, the end of a string reads as the alphabet's first character (indexOf('') is 0): two
    // strings that differ by a run of that character at the end never stop being compared
    if (typeof alphabet === 'string' && alphabet !== '') {
      const [short, long] = a.length < b.length ? [a, b] : [b, a];
      if (long.startsWith(short) && long.length > short.length &&
        long.slice(short.length).split('').every(c => c === alphabet[0])) continue;
    }
    call('naturalCompare.alphabet', 'naturalCompare.alphabet', [alphabet, a, b]);
  }
}
call('naturalCompare.alphabet not searchable', 'naturalCompare.alphabet', [5, 'a', 'b']);
call('naturalCompare.alphabet true', 'naturalCompare.alphabet', [true, 'a', 'b']);
// an alphabet character's code (76 for x) against A's (76 too): equal, so the next characters decide
call('naturalCompare.alphabet x against A', 'naturalCompare.alphabet', ['x', 'xb', 'Ac']);
call('naturalCompare.alphabet y against B', 'naturalCompare.alphabet', ['xy', 'yb', 'Bc']);
call('naturalCompare.alphabet null same', 'naturalCompare.alphabet', [null, 'a', 'a']);
call('naturalCompare.alphabet own indexOf', 'naturalCompare.alphabet',
  [obj({ indexOf: fnx({ id: 'io', rets: [-1, 3, -1, 2] }) }), 'a', 'b']);
call('naturalCompare.alphabet own indexOf string', 'naturalCompare.alphabet',
  [obj({ indexOf: fnx({ id: 'io', rets: ['1', -1, '0', 5] }) }), 'ab', 'ba']);
call('naturalCompare.alphabet host', 'naturalCompare.alphabet',
  [host('h', [['indexOf', fnx({ id: 'io', rets: [-1] })]]), 'a', 'b']);

// ---- strip-json-comments ----------------------------------------------------------------------------------------------

const JSONC = ['', '{}', '//comment\n{"a":"b"}', '/*//comment*/{"a":"b"}', '{"a":"b"//comment\n}', '{"a":"b"/*comment*/}',
  '{"a"/*\n\n\ncomment\r\n*/:"b"}', '/*!\n * comment\n */\n{"a":"b"}', '{/*comment*/"a":"b"}', '{"a": "b//c"}',
  '{"a": "b/*c*/"}', '{"/*a":"b"}', '{"\\"/*a":"b"}', '{"\\\\":"https://foobar.com"}',
  '{"foo\\"":"https://foobar.com"}', '//c\r\n{"a":1}', '{"a":1}//c', '{"a":1}/*c', '{"a":1}/*c*', '/', '//', '/*', '*/',
  '/**/', '/***/', '//\r', '//\r\n', '//a\rb\nc', '"a//b"//c', '"\\\\"//c', '"\\\\\\"//c"', '"unterminated //x',
  '{"a":1 /* \u00e9 \ud83d\ude00 \u00a0\u2028\ufeff\t */}', '// \ud83d\ude00\n1', '/* \u3000\u1680\u2000\u200a\u200b\u202f\u205f */',
  '{"a": "\ud83d\ude00"}// x', 'a/b', '1 / 2', '"/*" /* "*/" */', '\\"//x', '{\n  // c1\n  "a": 1, // c2\n  /* c3 */ "b": 2\n}'];
for (const s of JSONC) {
  call('stripJsonComments', 'stripJsonComments', [s]);
  call('stripJsonComments whitespace false', 'stripJsonComments', [s, obj({ whitespace: false })]);
}
for (const o of [U, null, true, 0, 'x', obj({}), obj({ whitespace: true }), obj({ whitespace: 0 }), obj({ whitespace: 'false' }),
  arr([]), FN, sym('o'), big(1), host('o', [['whitespace', false]])]) {
  call('stripJsonComments options', 'stripJsonComments', ['{"a":1}/*x*/', o]);
}
each('stripJsonComments', 'stripJsonComments value', VALUES, v => [v]);
call('stripJsonComments no argument', 'stripJsonComments', []);

// ---- base-x and bs58 ---------------------------------------------------------------------------------------------------

const B58 = '123456789ABCDEFGHJKLMNPQRSTUVWXYZabcdefghijkmnopqrstuvwxyz';
const BYTES = [[], [0], [0, 0], [0, 0, 1], [1], [255], [0, 255], [57], [58], [1, 0], [97, 98, 99],
  [0, 0, 0, 40, 127, 64, 152, 230, 98, 10, 24, 39, 101, 17, 59, 40, 40, 87, 87, 117, 0, 0, 0, 0],
  [255, 255, 255, 255, 255, 255, 255, 255, 255, 255, 255, 255, 255, 255, 255, 255]];
{
  const r = rng(5);
  for (let k = 0; k < 150; k++) {
    const n = Math.floor(r() * 40);
    const b = [];
    for (let i = 0; i < n; i++) b.push(r() < 0.15 ? 0 : Math.floor(r() * 256));
    BYTES.push(b);
  }
}
for (const b of BYTES) call('bs58.encode', 'bs58.encode', [u8(b)]);
call('bs58.encode array', 'bs58.encode', [arr([0, 1, 255, 256, -1, 1.7, '7', null, U, true, num('NaN'), num('Infinity'), -257.9])]);
call('bs58.encode array of a symbol', 'bs58.encode', [arr([1, sym('s')])]);
call('bs58.encode array of a BigInt', 'bs58.encode', [arr([1, big(2)])]);
call('bs58.encode array of objects', 'bs58.encode', [arr([obj({}), arr([7]), arr([])])]);
call('bs58.encode empty array', 'bs58.encode', [arr([])]);
call('bs58.encode Uint16Array', 'bs58.encode', [view('Uint16Array', ab([0, 1, 2, 3, 4, 5]), 2, 2)]);
call('bs58.encode Float64Array', 'bs58.encode', [view('Float64Array', ab([0, 0, 0, 0, 0, 0, 240, 63]))]);
call('bs58.encode DataView', 'bs58.encode', [view('DataView', ab([0, 0, 9, 8, 7]), 1, 3)]);
call('bs58.encode Uint8Array window', 'bs58.encode', [view('Uint8Array', ab([5, 0, 0, 1, 2]), 1, 3)]);
call('bs58.encode ArrayBuffer', 'bs58.encode', [ab([1, 2])]);
each('bs58.encode', 'bs58.encode value', VALUES, v => [v]);
const B58S = ['', '1', '11', '111z', '2', 'z', '21', '1112', 'Z', '0', 'O', 'I', 'l', ' ', '1 ', '\u00e9', '\u0100', '\ud83d\ude00',
  '3mJr7AoUXx2Wqd', '1111111111', 'zzzzzzzzzzzzzzzzzzzzzzzzzzzzzzz', 'StV1DL6CwTryKyV', '1\u0000', '\u0000'];
{
  const r = rng(6);
  for (let k = 0; k < 120; k++) B58S.push(randomString(r, B58.split(''), 30));
  for (let k = 0; k < 20; k++) B58S.push(randomString(r, (B58 + '0OIl+/').split(''), 12));
}
for (const s of B58S) {
  call('bs58.decode', 'bs58.decode', [s]);
  call('bs58.decodeUnsafe', 'bs58.decodeUnsafe', [s]);
}
each('bs58.decode', 'bs58.decode value', VALUES, v => [v]);
each('bs58.decodeUnsafe', 'bs58.decodeUnsafe value', VALUES, v => [v]);

const BX_ALPHABETS = ['01', '0123456789abcdef', '0123456789', 'ABCDEFGHIJKLMNOPQRSTUVWXYZabcdefghijklmnopqrstuvwxyz0123456789+/',
  '01234567', 'a', '', 'ab', ' !', '\u00e9\u00ff\u0000', 'aa', 'abca', '\u03a9', 'x\u0100', 'x'.repeat(254), 'x'.repeat(255),
  Array.from({ length: 254 }, (_, i) => String.fromCharCode(i)).join(''),
  Array.from({ length: 255 }, (_, i) => String.fromCharCode(i)).join('')];
for (const a of BX_ALPHABETS) {
  call('baseX.make', 'baseX.make', [a]);
  for (const b of [[], [0], [0, 0], [1], [0, 1], [255], [1, 2, 3], [0, 0, 255, 254, 1], [9, 8, 7, 6, 5, 4, 3, 2, 1, 0]]) {
    call('baseX.encode', 'baseX.encode', [a, u8(b)]);
  }
  for (const s of ['', '0', '00', '01', '10', 'ff', 'a', 'aa', 'ab', 'ba', '\u00e9', 'xyz', ' ! ', '\u00ff\u00e9', 'zz']) {
    call('baseX.decodeUnsafe', 'baseX.decodeUnsafe', [a, s]);
    call('baseX.decode', 'baseX.decode', [a, s]);
  }
}
for (const a of [U, null, 5, true, arr([]), arr(['a', 'b']), obj({}), obj({ length: 300 }), obj({ length: big(255) }),
  obj({ length: '255' }), obj({ length: 3 }), sym('s'), FN, host('h', [['length', 2]]), host('h0', [['length', 0]]),
  obj({ length: sym('l') }), arr(Array.from({ length: 255 }, () => 'a'))]) {
  call('baseX.make value', 'baseX.make', [a]);
}

// ---- module-details-from-path and jest-regex-util (in the path rows) --------------------------------------------------

const MODULE_PATHS = ['/foo/node_modules/bar/index.js', '/foo/node_modules/@scope/bar/lib/index.js',
  '/node_modules/a/node_modules/b/c.js', '/foo/node_modules/', '/foo/node_modules', 'node_modules/x', '/foo/bar.js', '',
  '/node_modules/@scope', '/node_modules/@scope/', '/node_modules/@/x', 'node_modules', '/node_modules//x',
  '/a/node_modules/b', '/a/node_modules/b/', '/a/node_modules/@s/b', 'C:\\foo\\node_modules\\bar\\index.js',
  'C:\\foo\\node_modules\\@scope\\bar\\lib\\a.js', 'C:\\node_modules\\@scope', '\\\\server\\share\\node_modules\\x\\y',
  'C:\\a\\node_modules\\b\\node_modules\\c\\d\\e.js', '/x/node_modules/\u00e9/\ud83d\ude00.js', 'node_modules\\x\\y'];
for (const p of MODULE_PATHS) call('moduleDetails', 'moduleDetails', [p]);
each('moduleDetails', 'moduleDetails value', VALUES, v => [v]);
call('moduleDetails no argument', 'moduleDetails', []);
call('moduleDetails host', 'moduleDetails', [host('h', [['split', 1]])]);

const REGEX_STRINGS = ['', 'a', '/', '\\', 'a/b', 'a\\b', 'C:\\Users\\x', '/home/x/', '\\\\server\\share', '[a]', '{b}', '(c)',
  '*+?', '.^$|', 'a.b', 'x\\.y', 'x\\[y', 'x\\\\y', '\\\\', '\\/', '/\\', 'a\n\\b', '\u2028\\x', '\ud83d\ude00\\x', 'a\\', '\\a',
  'C:\\a\\b.js', '/a/b/c.test.js', 'a|b', '\\$', '\\^', '\\)', '\\]', 'x\\ ', '\\\n', '\r\\', '\u2029\\\\'];
for (const fn of ['jestRegexUtil.escapePathForRegex', 'jestRegexUtil.escapeStrForRegex', 'jestRegexUtil.replacePathSepForRegex']) {
  for (const s of REGEX_STRINGS) call(fn, fn, [s]);
  each(fn, fn + ' value', VALUES, v => [v]);
}
{
  // every string of up to four of these characters
  const alphabet = ['/', '\\', 'a', '.', '\n', '\ud83d\ude00'];
  const all = [''];
  let level = [''];
  for (let n = 1; n <= 4; n++) {
    const next = [];
    for (const s of level) for (const c of alphabet) next.push(s + c);
    all.push(...next);
    level = next;
  }
  for (let k = 0; k < all.length; k += 200) {
    call('jestRegexUtil.replacePathSepForRegexEach', 'jestRegexUtil.replacePathSepForRegexEach', [arr(all.slice(k, k + 200))]);
    call('jestRegexUtil.escapePathForRegexEach', 'jestRegexUtil.escapePathForRegexEach', [arr(all.slice(k, k + 200))]);
  }
}

// ---- domelementtype ---------------------------------------------------------------------------------------------------

each('domelementtype.isTag', 'domelementtype.isTag value', VALUES, v => [v]);
for (const t of ['tag', 'script', 'style', 'text', 'root', 'directive', 'comment', 'cdata', 'doctype', 'Tag', 'TAG', '', U,
  null, 1, obj({}), arr(['tag'])]) {
  call('domelementtype.isTag type', 'domelementtype.isTag', [obj({ type: t })]);
}
call('domelementtype.isTag no argument', 'domelementtype.isTag', []);
call('domelementtype.isTag host', 'domelementtype.isTag', [host('h', [['type', 'text']])]);
call('domelementtype.isTag host script second', 'domelementtype.isTag', [host('h', [['type', 'text', 'script']])]);
call('domelementtype.isTag host style third', 'domelementtype.isTag', [host('h', [['type', 'x', 'y', 'style']])]);
call('domelementtype.isTag host tag', 'domelementtype.isTag', [host('h', [['type', 'tag', 'x']])]);
programs.push({ name: 'domelementtype enum changed', pkg: 'domelementtype', ops: [
  ['call', 'enum', [], 'ET'],
  ['keys', 'ET'],
  ['call', 'isTag', [obj({ type: 'tag' })]],
  ['set', 'ET', 'Tag', 'x'],
  ['call', 'isTag', [obj({ type: 'tag' })]],
  ['call', 'isTag', [obj({ type: 'x' })]],
  ['set', 'ET', 'Script', 'tag'],
  ['call', 'isTag', [obj({ type: 'tag' })]],
  ['set', 'ET', 'Tag', 'tag'],
  ['set', 'ET', 'Script', 'script'],
  ['call', 'isTag', [obj({ type: 'script' })]],
] });

// ---- JSON.stringify (internal/jsjson), json-stringify-safe, fast-safe-stringify -----------------------------------

// JSON_VALUES are values for JSON.stringify: VALUES and nested ones
const JSON_VALUES = [...VALUES, obj({ a: 1, b: arr([1, 'two', null, U, FN, sym('s'), num('NaN'), num('-0')]), c: U, d: FN }),
  objp([['__proto__', obj({ x: 1 })], ['y', 2]], { own: true }), objx([[sym('k'), 1], ['s', 'v']]), arr([arr([arr([])]), obj({})]),
  obj({ ' ': '\u0000\u001f"\\😀', '': '' }), date(1e12), date(NaN), arr([date(0), date(8.64e15 + 1)]),
  obj({ n: 1e21, m: 1e-7, i: num('-Infinity'), big: arr([big(1)]) }), u8([1, 2, 3]), view('Int16Array', ab([1, 0, 255, 255])),
  view('DataView', ab([1, 2])), ab([1]), obj({ 10: 'a', 2: 'b', x: 'c', 1: 'd' }), 1e300, -1e-300, 'é'];
const SPACES = [U, null, 0, 1, 2, 4, 10, 11, 100, -1, 2.9, num('NaN'), num('Infinity'), '', ' ', '\t', '--', 'abcdefghij', 'abcdefghijk', 'abcdefghijkl',
  '😀😀😀😀😀😀', true, obj({}), arr([2]), big(2)];
const NESTED = obj({ a: 1, b: arr([1, obj({ c: arr([]) , d: obj({}) })]), e: obj({ f: 'g' }) });
for (const v of JSON_VALUES) call('JSON.stringify', 'JSON.stringify', [v]);
for (const s of SPACES) {
  call('JSON.stringify space', 'JSON.stringify', [NESTED, U, s]);
  call('JSON.stringify space array', 'JSON.stringify', [arr([1, arr([2]), arr([])]), null, s]);
}
for (const r of [arr(['a', 'e']), arr(['b', 1, 'a', 'a']), arr([1, 'b']), arr([sym('a'), obj({}), null, U, true, 'f']), arr([]),
  arr([num('-0'), 1.5]), obj({}), 1, 'a', null]) {
  call('JSON.stringify replacer', 'JSON.stringify', [obj({ a: 1, b: obj({ a: 2, 1: 'one', f: 3 }), 1: 'x', '1.5': 'y', 0: 'z', e: arr([obj({ a: 4 })]) }), r]);
}
call('JSON.stringify replacer function', 'JSON.stringify', [NESTED, fnx({ id: 'r', op: 'tag' })]);
call('JSON.stringify replacer function space', 'JSON.stringify', [NESTED, fnx({ id: 'r', op: 'arg0' }), 2]);
call('JSON.stringify replacer gives undefined', 'JSON.stringify', [NESTED, fnx({ id: 'r', rets: [obj({ x: 1 }), U, 5] })]);
call('JSON.stringify replacer throws', 'JSON.stringify', [NESTED, fnx({ id: 'r', throw: 'stop' })]);
call('JSON.stringify replacer host', 'JSON.stringify', [hostx('h', [['a', 1], ['b', obj({ c: 2 })]]), fnx({ id: 'r', op: 'tag' })]);
call('JSON.stringify toJSON', 'JSON.stringify', [obj({ a: obj({ toJSON: fnx({ id: 't', rets: ['T'] }) }), b: 2 })]);
call('JSON.stringify toJSON top', 'JSON.stringify', [obj({ toJSON: fnx({ id: 't', rets: [U] }) })]);
call('JSON.stringify toJSON not a function', 'JSON.stringify', [obj({ toJSON: 1, a: 2 })]);
call('JSON.stringify toJSON in an array', 'JSON.stringify', [arr([obj({ toJSON: fnx({ id: 't', op: 'args' }) })])]);
call('JSON.stringify toJSON and replacer', 'JSON.stringify', [obj({ a: obj({ toJSON: fnx({ id: 't', rets: [7] }) }) }), fnx({ id: 'r', op: 'tag' })]);
call('JSON.stringify host', 'JSON.stringify', [hostx('h', [['a', 1], ['b', hostx('g', [['c', U]])], ['toJSON', U]])]);
call('JSON.stringify host with toJSON', 'JSON.stringify', [hostx('h', [['toJSON', fnx({ id: 't', rets: ['x'] })]])]);
call('JSON.stringify BigInt', 'JSON.stringify', [obj({ a: big(1) })]);
call('JSON.stringify BigInt replaced', 'JSON.stringify', [obj({ a: big(1) }), fnx({ id: 'r', rets: [obj({ a: big(1) }), 'one'] })]);
// circular structures
const circular = [
  ['self', [objp([['a', 1], ['self', ref('x')]], { id: 'x' })]],
  ['two', [objp([['b', objp([['back', ref('x')]])]], { id: 'x' })]],
  ['long', [objp([['a', obj({ b: obj({ c: obj({ d: obj({ e: objp([['f', ref('x')]]) }) }) }) })]], { id: 'x' })]],
  ['inner', [objp([['a', obj({ b: objp([['c', obj({ d: obj({ e: ref('y') }) })]], { id: 'y' }) })]], { id: 'x' })]],
  ['array', [arr([1, ref('x')], { id: 'x' })]],
  ['array in object', [objp([['list', arr([0, obj({ up: ref('x') })])]], { id: 'x' })]],
  ['empty key', [objp([['', ref('x')]], { id: 'x' })]],
  ['three', [objp([['a', obj({ b: objp([['c', ref('x')]]) })]], { id: 'x' })]],
  ['four', [objp([['a', obj({ b: obj({ c: objp([['d', ref('x')]]) }) })]], { id: 'x' })]],
];
for (const [n, vals] of circular) {
  calls.push({ name: 'JSON.stringify circular ' + n, fn: 'JSON.stringify', vals, args: [ref('x')] });
  calls.push({ name: 'jsonStringifySafe circular ' + n, fn: 'jsonStringifySafe', vals, args: [ref('x')] });
  calls.push({ name: 'jsonStringifySafe circular space ' + n, fn: 'jsonStringifySafe', vals, args: [ref('x'), null, 2] });
  calls.push({ name: 'fastSafeStringify circular ' + n, fn: 'fastSafeStringify', vals, args: [ref('x')] });
  calls.push({ name: 'fastSafeStringify.stable circular ' + n, fn: 'fastSafeStringify.stable', vals, args: [ref('x')] });
}
calls.push({ name: 'JSON.stringify shared not circular', fn: 'JSON.stringify', vals: [obj({ v: 1 }, { id: 's' })],
  args: [obj({ a: ref('s'), b: arr([ref('s'), ref('s')]) })] });
for (const fn of ['jsonStringifySafe', 'fastSafeStringify', 'fastSafeStringify.stable']) {
  for (const v of JSON_VALUES) call(fn, fn, [v]);
  calls.push({ name: fn + ' shared not circular', fn, vals: [obj({ v: 1 }, { id: 's' })],
    args: [obj({ a: ref('s'), b: arr([ref('s'), ref('s')]) })] });
  call(fn + ' replacer', fn, [NESTED, fnx({ id: 'r', op: 'tag' })]);
  call(fn + ' replacer array', fn, [NESTED, arr(['a', 'b'])]);
  call(fn + ' space', fn, [NESTED, null, '\t']);
  call(fn + ' replacer throws', fn, [NESTED, fnx({ id: 'r', throw: 'stop' })]);
  call(fn + ' BigInt', fn, [obj({ a: big(1) })]);
  call(fn + ' toJSON', fn, [obj({ a: obj({ toJSON: fnx({ id: 't', rets: ['T'] }), z: 1 }), b: date(0) })]);
  calls.push({ name: fn + ' toJSON makes a circle', fn, vals: [objp([['a', obj({ toJSON: fnx({ id: 't', rets: [ref('x')] }) })]], { id: 'x' })],
    args: [ref('x')] });
  calls.push({ name: fn + ' circular with replacer', fn, vals: [objp([['a', 1], ['self', ref('x')], ['b', obj({ c: ref('x') })]], { id: 'x' })],
    args: [ref('x'), fnx({ id: 'r', op: 'arg0' })] });
  calls.push({ name: fn + ' host circular', fn, vals: [objp([['h', hostx('h', [['a', 1], ['up', ref('x')], ['b', obj({ c: 2 })]])]], { id: 'x' })],
    args: [ref('x')] });
  calls.push({ name: fn + ' circular in array of objects', fn,
    vals: [objp([['items', arr([obj({ n: 1 }), objp([['parent', ref('x')]]), obj({ n: 3 })])]], { id: 'x' })], args: [ref('x')] });
}
call('jsonStringifySafe no arguments', 'jsonStringifySafe', []);
for (const cr of [fnx({ id: 'cr', rets: ['CYCLE'] }), fnx({ id: 'cr', rets: ['one', U, 3] }), 5, null, 'x', obj({})]) {
  calls.push({ name: 'jsonStringifySafe cycleReplacer', fn: 'jsonStringifySafe',
    vals: [objp([['a', obj({ b: ref('x') })], ['c', ref('x')]], { id: 'x' })], args: [ref('x'), null, null, cr] });
}
for (const r of [5, 'x', obj({}), true]) call('jsonStringifySafe replacer not a function', 'jsonStringifySafe', [obj({ a: 1 }), r]);
programs.push({ name: 'jsonStringifySafe getSerialize', pkg: 'jsonStringifySafe',
  vals: [obj({ k: 1 }, { id: 'o' }), obj({ k: 2 }, { id: 'p' }), obj({ k: 3 }, { id: 'q' })], ops: [
    ['call', 'getSerialize', [], 's'],
    ['apply', 's', U, ['', ref('o')]],
    ['apply', 's', ref('o'), ['a', ref('p')]],
    ['apply', 's', ref('p'), ['b', ref('o')]],
    ['apply', 's', ref('p'), ['c', ref('p')]],
    ['apply', 's', ref('o'), ['d', ref('q')]],
    ['apply', 's', ref('q'), ['e', ref('o')]],
    ['apply', 's', ref('q'), ['f', ref('q')]],
    ['apply', 's', ref('p'), ['g', 1]],
    ['call', 'getSerialize', [fnx({ id: 'r', op: 'args' }), fnx({ id: 'c', rets: ['C'] })], 't'],
    ['apply', 't', U, ['', ref('o')]],
    ['apply', 't', ref('o'), ['x', ref('o')]],
    ['apply', 't', ref('o'), ['y', 2]],
  ] });
for (const opts of [obj({ depthLimit: 1 }), obj({ depthLimit: 2 }), obj({ edgesLimit: 1 }), obj({ edgesLimit: 2 }),
  obj({ depthLimit: 2, edgesLimit: 1 }), obj({}), obj({ depthLimit: '2' }), obj({ depthLimit: U }), obj({ depthLimit: null }),
  obj({ depthLimit: num('NaN') }), obj({ edgesLimit: 0 }), obj({ depthLimit: big(2) }),
  hostx('opts', [['depthLimit', 2], ['edgesLimit', 2]]), null, U, 1]) {
  for (const fn of ['fastSafeStringify', 'fastSafeStringify.stable']) {
    call(fn + ' options', fn, [obj({ a: obj({ b: obj({ c: 1 }), d: arr([1, obj({}), arr([])]) }), e: 2, f: obj({ g: 3 }) }), null, null, opts]);
  }
}
for (const fn of ['fastSafeStringify', 'fastSafeStringify.stable']) {
  call(fn + ' depth 0 at the top', fn, [obj({ a: 1 }), null, null, obj({ depthLimit: 0 })]);
  call(fn + ' depth 0 of a primitive', fn, ['s', null, null, obj({ depthLimit: 0 })]);
  call(fn + ' edges 0 at the top', fn, [obj({ a: 1 }), null, null, obj({ edgesLimit: 0 })]);
  calls.push({ name: fn + ' limited, then restored', fn, vals: [obj({ a: obj({ b: obj({ c: 1 }) }) }, { id: 'x' })],
    args: [ref('x'), null, null, obj({ depthLimit: 2 })] });
  call(fn + ' sorted keys', fn, [obj({ b: 1, a: obj({ z: 1, y: arr([obj({ d: 1, c: 2 })]) }), 'é': 1, B: 2, 10: 3, 9: 4, '': 5 })]);
  call(fn + ' __proto__ key', fn, [objp([['__proto__', obj({ x: 1 })], ['b', obj({ c: 1 })]], { own: true })]);
}
calls.push({ name: 'fastSafeStringify.stable nested objects restored', fn: 'fastSafeStringify.stable',
  vals: [obj({ b: obj({ y: 1, x: 2 }, { id: 'inner' }), a: arr([obj({ d: 1, c: 2 }, { id: 'el' })]) }, { id: 'x' })], args: [ref('x')] });
calls.push({ name: 'fastSafeStringify.stable nested objects replacer', fn: 'fastSafeStringify.stable',
  vals: [obj({ b: obj({ y: 1, x: 2 }, { id: 'inner' }) }, { id: 'x' })], args: [ref('x'), fnx({ id: 'r', op: 'tag' })] });
calls.push({ name: 'fastSafeStringify.stable a Date in an object', fn: 'fastSafeStringify.stable',
  vals: [obj({ when: date(0), also: obj({ b: 1, a: date(1) }) }, { id: 'x' })], args: [ref('x')] });

// ---- universalify -----------------------------------------------------------------------------------------------------

const prom = (v, extra = {}) => ({ $: 'promise', fulfill: v, ...extra });
const rejected = (v, extra = {}) => ({ $: 'promise', reject: v, ...extra });
programs.push({ name: 'fromCallback', pkg: 'universalify', vals: [fnx({ id: 'f', name: 'myFn', callLast: [null, 'res'], rets: ['ignored'] })], ops: [
  ['call', 'fromCallback', [ref('f')], 'w'],
  ['get', 'w', 'name'],
  ['get', 'w', 'length'],
  ['apply', 'w', U, ['a', fnx({ id: 'cb' })]],
  ['apply', 'w', obj({ me: 1 }), ['a', 'b'], 'p'],
  ['settle', 'p'],
  ['drain'],
  ['apply', 'w', U, [], 'p2'],
  ['settle', 'p2'],
] });
for (const [n, cbArgs] of [['error', ['boom']], ['error object', [err('bad'), 'res']], ['undefined error', [U, 7]],
  ['zero error', [0, 7]], ['false error', [false, 7]], ['empty string error', ['', 7]], ['no arguments', []], ['null and a promise', [null, prom('inner')]]]) {
  for (const later of [false, true]) {
    programs.push({ name: 'fromCallback ' + n + (later ? ' later' : ''), pkg: 'universalify',
      vals: [fnx({ id: 'f', callLast: cbArgs, later })], ops: [
        ['call', 'fromCallback', [ref('f')], 'w'],
        ['apply', 'w', U, [1], 'p'],
        ['settle', 'p'],
        ['drain'],
        ['apply', 'w', U, [1, fnx({ id: 'cb' })]],
        ['drain'],
      ] });
  }
}
programs.push({ name: 'fromCallback throws', pkg: 'universalify', vals: [fnx({ id: 'f', throw: 'sync' })], ops: [
  ['call', 'fromCallback', [ref('f')], 'w'],
  ['apply', 'w', U, [1], 'p'],
  ['settle', 'p'],
  ['apply', 'w', U, [1, fnx({ id: 'cb' })]],
] });
programs.push({ name: 'fromCallback callback called twice', pkg: 'universalify',
  vals: [fnx({ id: 'f', callLast: [null, 1], do: [], rets: [] })], ops: [
    ['call', 'fromCallback', [ref('f')], 'w'],
    ['apply', 'w', U, [], 'p'],
    ['settle', 'p'],
    ['drain'],
  ] });
for (const f of [U, null]) {
  programs.push({ name: 'fromCallback of nothing', pkg: 'universalify', ops: [['call', 'fromCallback', [f], 'w']] });
  programs.push({ name: 'fromPromise of nothing', pkg: 'universalify', ops: [['call', 'fromPromise', [f], 'w']] });
}
for (const f of [5, 'str', obj({ name: 'named' }), obj({ name: 7, apply: 1 }), arr([])]) {
  programs.push({ name: 'fromCallback of no function', pkg: 'universalify', ops: [
    ['call', 'fromCallback', [f], 'w'],
    ['get', 'w', 'name'],
    ['apply', 'w', U, [1], 'p'],
    ['settle', 'p'],
    ['apply', 'w', U, [fnx({ id: 'cb' })]],
  ] });
}
programs.push({ name: 'fromCallback own apply', pkg: 'universalify',
  vals: [fnx({ id: 'f', name: 'g', props: [['apply', fnx({ id: 'ap', rets: ['applied'] })]] })], ops: [
    ['call', 'fromCallback', [ref('f')], 'w'],
    ['apply', 'w', obj({ t: 1 }), [1, fnx({ id: 'cb' })]],
  ] });
programs.push({ name: 'fromPromise', pkg: 'universalify', vals: [fnx({ id: 'f', name: 'pf', rets: [prom('one'), prom('two'), prom('three')] })], ops: [
  ['call', 'fromPromise', [ref('f')], 'w'],
  ['get', 'w', 'name'],
  ['get', 'w', 'length'],
  ['apply', 'w', U, [1, 2, fnx({ id: 'cb' })]],
  ['drain'],
  ['apply', 'w', obj({ me: 2 }), [1, 2], 'p'],
  ['settle', 'p'],
  ['apply', 'w', U, [3, 'not a callback']],
  ['drain'],
] });
programs.push({ name: 'fromPromise rejected', pkg: 'universalify', vals: [fnx({ id: 'f', rets: [rejected('no')] })], ops: [
  ['call', 'fromPromise', [ref('f')], 'w'],
  ['apply', 'w', U, [fnx({ id: 'cb', rets: ['cb result'] })]],
  ['drain'],
] });
programs.push({ name: 'fromPromise rejected with undefined', pkg: 'universalify', vals: [fnx({ id: 'f', rets: [rejected(U)] })], ops: [
  ['call', 'fromPromise', [ref('f')], 'w'],
  ['apply', 'w', U, [fnx({ id: 'cb' })]],
  ['drain'],
] });
programs.push({ name: 'fromPromise callback throws', pkg: 'universalify',
  vals: [fnx({ id: 'f', rets: [prom('v'), rejected('r')] }), fnx({ id: 'cb', throw: 'in callback' })], ops: [
    ['call', 'fromPromise', [ref('f')], 'w'],
    ['apply', 'w', U, [ref('cb')]],
    ['apply', 'w', U, [ref('cb')]],
    ['drain'],
  ] });
for (const r of [5, U, null, 'x', obj({}), obj({ then: 1 })]) {
  programs.push({ name: 'fromPromise result with no then', pkg: 'universalify', vals: [fnx({ id: 'f', rets: [r] })], ops: [
    ['call', 'fromPromise', [ref('f')], 'w'],
    ['apply', 'w', U, [fnx({ id: 'cb' })]],
    ['apply', 'w', U, []],
  ] });
}
programs.push({ name: 'fromPromise thenable', pkg: 'universalify',
  vals: [fnx({ id: 'f', rets: [obj({ then: fnx({ id: 'then', rets: ['then result'] }) })] })], ops: [
    ['call', 'fromPromise', [ref('f')], 'w'],
    ['apply', 'w', U, ['x', fnx({ id: 'cb' })]],
    ['drain'],
  ] });
programs.push({ name: 'fromPromise throws', pkg: 'universalify', vals: [fnx({ id: 'f', throw: 'sync' })], ops: [
  ['call', 'fromPromise', [ref('f')], 'w'],
  ['apply', 'w', U, [fnx({ id: 'cb' })]],
  ['apply', 'w', U, []],
] });
for (const f of [5, obj({ name: 'n' })]) {
  programs.push({ name: 'fromPromise of no function', pkg: 'universalify', ops: [
    ['call', 'fromPromise', [f], 'w'],
    ['get', 'w', 'name'],
    ['apply', 'w', U, [1]],
    ['apply', 'w', U, [fnx({ id: 'cb' })]],
  ] });
}

// ---- yallist ----------------------------------------------------------------------------------------------------------

const yl = (ops, vals = []) => ({ pkg: 'yallist', vals, ops });
const yp = (name, ops, vals) => programs.push({ name: 'yallist ' + name, ...yl(ops, vals) });
yp('basics', [
  ['new', 'Yallist', [arr([1, 2, 3])], 'l'],
  ['describe', 'l'],
  ['keys', 'l'],
  ['method', 'l', 'push', [4, 5]],
  ['method', 'l', 'unshift', [0, -1]],
  ['method', 'l', 'push', []],
  ['method', 'l', 'toArray', []],
  ['method', 'l', 'toArrayReverse', []],
  ['iter', 'l'],
  ['method', 'l', 'pop', []],
  ['method', 'l', 'shift', []],
  ['get', 'l', 'length'],
  ['method', 'l', 'get', [0]], ['method', 'l', 'get', [3]], ['method', 'l', 'get', [4]], ['method', 'l', 'get', [-1]],
  ['method', 'l', 'get', ['1']], ['method', 'l', 'get', [1.5]], ['method', 'l', 'get', []], ['method', 'l', 'get', [null]],
  ['method', 'l', 'getReverse', [0]], ['method', 'l', 'getReverse', [3]], ['method', 'l', 'getReverse', [9]],
  ['json', 'l'],
  ['get', 'l', 'head', 'h'],
  ['describe', 'h'],
  ['keys', 'h'],
  ['json', 'h'],
]);
yp('pop and shift to empty', [
  ['call', 'create', [1, 2], 'l'],
  ['method', 'l', 'pop', []], ['method', 'l', 'pop', []], ['method', 'l', 'pop', []],
  ['describe', 'l'],
  ['method', 'l', 'push', [3]],
  ['method', 'l', 'shift', []], ['method', 'l', 'shift', []],
  ['describe', 'l'],
  ['method', 'l', 'unshift', [4]],
  ['method', 'l', 'toArray', []],
]);
for (const [n, args] of [['none', []], ['one number', [5]], ['numbers', [1, 2, 3]], ['a string', ['abc']], ['null', [null]],
  ['zero and one', [0, 1]], ['undefined', [U]], ['an empty array', [arr([])]], ['a Map', [map([[1, 'a'], [2, 'b']])]],
  ['a Set', [set([3, 4])]], ['a Uint8Array', [u8([7, 8])]], ['an Int16Array', [view('Int16Array', ab([1, 0, 255, 255]))]],
  ['an object', [obj({ a: 1 })]], ['an object with forEach', [obj({ forEach: fnx({ id: 'fe', callLast: ['pushed', 'x'] }) })]],
  ['an object with forEach not a function', [obj({ forEach: 1 })]],
  ['a host with forEach', [host('h', [['forEach', fnx({ id: 'fe', callLast: ['p'] })]])]], ['an array and more', [arr([1]), 2]],
  ['nested arrays', [arr([arr([1]), arr([])])]]]) {
  yp('new from ' + n, [['new', 'Yallist', args, 'l'], ['method', 'l', 'toArray', []], ['get', 'l', 'length']]);
  yp('call from ' + n, [['call', 'call', args, 'l'], ['method', 'l', 'toArray', []]]);
}
yp('new from a list', [['new', 'Yallist', [arr([1, 2])], 'a'], ['new', 'Yallist', [ref('a')], 'b'], ['method', 'b', 'toArray', []],
  ['method', 'a', 'push', [3]], ['method', 'b', 'toArray', []]]);
yp('forEach and map', [
  ['new', 'Yallist', [arr(['a', 'b', 'c'])], 'l'],
  ['method', 'l', 'forEach', [fnx({ id: 'f', rets: ['r'] })]],
  ['method', 'l', 'forEach', [fnx({ id: 'g' }), obj({ ctx: 1 })]],
  ['method', 'l', 'forEach', [fnx({ id: 'z' }), 0]],
  ['method', 'l', 'forEachReverse', [fnx({ id: 'fr' })]],
  ['method', 'l', 'forEachReverse', [fnx({ id: 'fr2' }), 'thisp']],
  ['method', 'l', 'map', [fnx({ id: 'm', op: 'upper' })], 'mapped'],
  ['method', 'mapped', 'toArray', []],
  ['method', 'l', 'mapReverse', [fnx({ id: 'mr', op: 'upper' }), arr([])], 'mrl'],
  ['method', 'mrl', 'toArray', []],
  ['method', 'l', 'forEach', [5]],
  ['method', 'l', 'forEach', [U]],
  ['method', 'l', 'forEach', [obj({})]],
  ['method', 'l', 'map', [null]],
  ['method', 'l', 'forEachReverse', ['x']],
  ['method', 'l', 'mapReverse', [obj({ call: 1 })]],
]);
yp('forEach on an empty list', [['new', 'Yallist', [], 'l'], ['method', 'l', 'forEach', [5]], ['method', 'l', 'forEachReverse', [5]],
  ['method', 'l', 'map', [5], 'm'], ['describe', 'm']]);
yp('reduce', [
  ['new', 'Yallist', [arr([1, 2, 3, 4])], 'l'],
  ['method', 'l', 'reduce', [fnx({ id: 'add1', op: 'add' })]],
  ['method', 'l', 'reduce', [fnx({ id: 'add2', op: 'add' }), 10]],
  ['method', 'l', 'reduce', [fnx({ id: 'args3', op: 'args' }), U]],
  ['method', 'l', 'reduceReverse', [fnx({ id: 'add4', op: 'add' })]],
  ['method', 'l', 'reduceReverse', [fnx({ id: 'add5', op: 'add' }), 'x']],
  ['method', 'l', 'reduceReverse', [fnx({ id: 'args6', op: 'args' }), null]],
  ['method', 'l', 'reduce', [5]],
  ['method', 'l', 'reduceReverse', [U, 1]],
  ['new', 'Yallist', [], 'e'],
  ['method', 'e', 'reduce', [fnx({ id: 'add7', op: 'add' })]],
  ['method', 'e', 'reduceReverse', [fnx({ id: 'add8', op: 'add' })]],
  ['method', 'e', 'reduce', [fnx({ id: 'add9', op: 'add' }), 7]],
  ['method', 'e', 'reduce', [5]],
], []);
{
  const sliceArgs = [[], [1], [1, 3], [-2], [0, -1], [2, 1], [-10], [10], [U, 2], ['1', '3'], ['-1'], [0, 0], [null, null],
    [1.5, 3.5], [-2, -1], [3, 10], [0, '2'], [big(1)], [true], [obj({})], [5, 5], [4, 5]];
  const ops = [['new', 'Yallist', [arr(['a', 'b', 'c', 'd', 'e'])], 'l']];
  sliceArgs.forEach((a, k) => {
    ops.push(['method', 'l', 'slice', a, 's' + k], ['method', 's' + k, 'toArray', []]);
    ops.push(['method', 'l', 'sliceReverse', a, 'r' + k], ['method', 'r' + k, 'toArray', []]);
  });
  yp('slice', ops);
}
{
  const spliceArgs = [[1, 1], [0, 0, 'x', 'y'], [10, 1], [-1, 1, 'z'], [2, 10], [0, 5], [1, 0], [5, 0, 'end'], [-10, 1],
    ['1', '2', 'q'], [U, 1], [1, U, 'w'], [1.5, 1], [0, 1, 'a', 'b', 'c'], [4, 1]];
  spliceArgs.forEach((a, k) => {
    yp('splice ' + k, [['new', 'Yallist', [arr([1, 2, 3, 4, 5])], 'l'], ['method', 'l', 'splice', a], ['method', 'l', 'toArray', []],
      ['method', 'l', 'toArrayReverse', []], ['get', 'l', 'length']]);
  });
  yp('splice empty', [['new', 'Yallist', [], 'l'], ['method', 'l', 'splice', [0, 0, 'a', 'b']], ['method', 'l', 'toArray', []],
    ['method', 'l', 'splice', [0, 1]], ['method', 'l', 'toArrayReverse', []], ['new', 'Yallist', [], 'm'],
    ['method', 'm', 'splice', [3, 0, 'a']], ['method', 'm', 'toArray', []]]);
  yp('splice one', [['new', 'Yallist', [arr([1])], 'l'], ['method', 'l', 'splice', [0, 1, 'a']], ['method', 'l', 'toArray', []],
    ['method', 'l', 'splice', [1, 0, 'b']], ['method', 'l', 'toArrayReverse', []]]);
}
yp('nodes', [
  ['new', 'Yallist', [arr([1, 2, 3])], 'a'],
  ['new', 'Yallist', [arr(['x', 'y'])], 'b'],
  ['get', 'a', 'head', 'a1'],
  ['get', 'a1', 'next', 'a2'],
  ['get', 'a', 'tail', 'a3'],
  ['get', 'b', 'head', 'b1'],
  ['method', 'a', 'removeNode', [ref('b1')]],
  ['method', 'a', 'removeNode', [ref('a2')]],
  ['method', 'a', 'toArray', []],
  ['describe', 'a2'],
  ['method', 'a', 'removeNode', [ref('a2')]],
  ['method', 'a', 'unshiftNode', [ref('a1')]],
  ['method', 'a', 'pushNode', [ref('a3')]],
  ['method', 'b', 'pushNode', [ref('a1')]],
  ['method', 'a', 'toArray', []],
  ['method', 'b', 'toArray', []],
  ['method', 'b', 'unshiftNode', [ref('a3')]],
  ['method', 'a', 'toArray', []],
  ['method', 'b', 'toArray', []],
  ['method', 'a', 'unshiftNode', [ref('a2')]],
  ['method', 'a', 'pushNode', [ref('a1')]],
  ['method', 'a', 'toArray', []],
  ['method', 'b', 'toArrayReverse', []],
  ['get', 'a', 'length'], ['get', 'b', 'length'],
  ['method', 'a', 'removeNode', [obj({ list: 1 })]],
  ['method', 'a', 'removeNode', [null]],
]);
// unshiftNode of the head and pushNode of the tail return at once, even where the node says it is another list's
yp('head and tail of a node that names another list', [
  ['new', 'Yallist', [arr([1, 2])], 'a'],
  ['new', 'Yallist', [arr([3])], 'b'],
  ['get', 'a', 'head', 'h'],
  ['get', 'a', 'tail', 't'],
  ['set', 'h', 'list', ref('b')],
  ['set', 't', 'list', ref('b')],
  ['method', 'a', 'unshiftNode', [ref('h')]],
  ['method', 'a', 'pushNode', [ref('t')]],
  // the links are read, not walked (a change that links a node to itself would make a walk run for ever)
  ['get', 'h', 'next'], ['get', 'h', 'prev'], ['get', 't', 'prev'], ['get', 't', 'next'], ['get', 'h', 'list'],
  ['get', 'a', 'head'], ['get', 'a', 'tail'], ['method', 'b', 'toArray', []],
  ['get', 'a', 'length'], ['get', 'b', 'length'],
]);
yp('node constructor', [
  ['new', 'Yallist', [], 'l'],
  ['new', 'Node', [1, null, null, ref('l')], 'n1'],
  ['describe', 'n1'],
  ['call', 'node', [2, ref('n1'), null, ref('l')], 'n2'],
  ['describe', 'n1'],
  ['new', 'Node', [0, null, ref('n1')], 'n0'],
  ['describe', 'n1'],
  ['keys', 'n0'],
  ['method', 'l', 'pushNode', [ref('n1')]],
  ['method', 'l', 'toArray', []],
  ['new', 'Node', [3, 5]],
  ['new', 'Node', [3, null, 'str']],
  ['new', 'Node', [3, obj({}, { id: 'o' }), obj({}, { id: 'p' })]],
  ['call', 'node', []],
]);
yp('reverse', [
  ['new', 'Yallist', [arr([1, 2, 3, 4])], 'l'],
  ['method', 'l', 'reverse', []],
  ['method', 'l', 'toArray', []],
  ['method', 'l', 'toArrayReverse', []],
  ['new', 'Yallist', [], 'e'], ['method', 'e', 'reverse', []], ['describe', 'e'],
  ['new', 'Yallist', [arr([9])], 'o'], ['method', 'o', 'reverse', []], ['method', 'o', 'toArray', []],
]);
yp('changed properties', [
  ['new', 'Yallist', [arr([1, 2])], 'l'],
  ['set', 'l', 'length', '3'],
  ['method', 'l', 'push', [3]],
  ['get', 'l', 'length'],
  ['method', 'l', 'forEachReverse', [fnx({ id: 'f' })]],
  ['method', 'l', 'slice', [-1], 's'], ['method', 's', 'toArray', []],
  ['set', 'l', 'length', big(2)],
  ['method', 'l', 'push', [4]],
  ['get', 'l', 'length'],
  ['method', 'l', 'pop', []],
  ['get', 'l', 'length'],
  ['method', 'l', 'forEachReverse', [fnx({ id: 'g' })]],
  ['set', 'l', 'length', 2.5],
  ['method', 'l', 'toArray', []],
  ['set', 'l', 'length', '2'],
  ['method', 'l', 'toArray', []],
  ['set', 'l', 'length', 1],
  ['method', 'l', 'toArray', []],
  ['set', 'l', 'length', -1],
  ['method', 'l', 'toArray', []],
  ['set', 'l', 'extra', 'x'],
  ['keys', 'l'],
  ['set', 'l', 'head', obj({ value: 'fake', next: null })],
  ['method', 'l', 'toArray', []],
  ['method', 'l', 'shift', []],
  ['set', 'l', 'head', obj({ value: 'no next' })],
  ['method', 'l', 'forEach', [fnx({ id: 'h' })]],
  ['iter', 'l'],
]);
yp('iterator stops at a falsy node', [['new', 'Yallist', [arr([1, 2, 3])], 'l'], ['get', 'l', 'head', 'h'], ['set', 'h', 'next', 0],
  ['iter', 'l'], ['method', 'l', 'toArray', []]]);

// ---- uint8array-extras ------------------------------------------------------------------------------------------------

{
  const U8 = ctor('Uint8Array');
  const AB = ctor('ArrayBuffer');
  const fake = obj({ constructor: U8, length: 2, 0: 1, 1: 255 });
  const BYTE_VALUES = [u8([]), u8([1, 2, 3]), view('Uint8Array', ab([9, 1, 2, 3, 9]), 1, 3), view('Uint16Array', ab([1, 2, 3, 4])),
    view('DataView', ab([1, 2])), ab([1, 2]), fake, obj({ constructor: AB }), arr([1, 2]), obj({ length: 0 }),
    hostx('h', [['constructor', U8], ['length', 1], ['0', 7]])];
  for (const fn of ['u8x.isUint8Array', 'u8x.assertUint8Array', 'u8x.assertUint8ArrayOrArrayBuffer', 'u8x.toUint8Array']) {
    each(fn, fn + ' value', [...VALUES, ...BYTE_VALUES], v => [v]);
  }
  call('u8x.toUint8Array shares the buffer', 'u8x.toUint8Array', [view('Int16Array', ab([1, 2, 3, 4], { id: 'buf' }), 2, 1)]);
  call('u8x.toUint8Array of a whole buffer', 'u8x.toUint8Array', [ab([5, 6], { id: 'buf' })]);
  const CONCAT = [arr([]), arr([u8([1]), u8([2, 3])]), arr([u8([1]), view('Uint8Array', ab([0, 4, 5]), 1)]), arr([u8([1]), arr([2])]),
    arr([u8([1]), ab([2])]), arr([fake]), arr([u8([1, 2]), fake]), obj({ length: 0 }), set([u8([7])]), 'ab', U, null, 5,
    arr([u8([1]), null])];
  for (const arrays of CONCAT) {
    call('u8x.concatUint8Arrays', 'u8x.concatUint8Arrays', [arrays]);
    for (const total of [0, 1, 2, 3, 5, -1, 1.5, '3', null, U, num('NaN'), big(2), sym('t')]) {
      call('u8x.concatUint8Arrays total', 'u8x.concatUint8Arrays', [arrays, total]);
    }
  }
  const PAIRS = [[u8([]), u8([])], [u8([1, 2]), u8([1, 2])], [u8([1, 2]), u8([1, 3])], [u8([1]), u8([1, 0])], [u8([2]), u8([1, 9])],
    [u8([1, 2, 3]), u8([1, 2])], [fake, u8([1, 255])], [fake, fake], [u8([1]), ab([1])], [arr([1]), u8([1])],
    [view('Uint8Array', ab([0, 1, 2]), 1), u8([1, 2])], [obj({ constructor: U8, length: '1', 0: 'a' }), obj({ constructor: U8, length: 1, 0: 'b' })],
    [obj({ constructor: U8, length: 1, 0: big(1) }), u8([1])], [obj({ constructor: U8, length: 2, 0: 1, 1: 'x' }), u8([1, 2])]];
  for (const [a, b] of PAIRS) {
    call('u8x.areUint8ArraysEqual', 'u8x.areUint8ArraysEqual', [a, b]);
    call('u8x.compareUint8Arrays', 'u8x.compareUint8Arrays', [a, b]);
    call('u8x.compareUint8Arrays reversed', 'u8x.compareUint8Arrays', [b, a]);
  }
  calls.push({ name: 'u8x.areUint8ArraysEqual same', fn: 'u8x.areUint8ArraysEqual', vals: [view('Uint8Array', ab([5, 5]), 0, 2, { id: 'v' })],
    args: [ref('v'), ref('v')] });
  const BYTES_TEXT = [[], [104, 105], [0xEF, 0xBB, 0xBF, 104], [0xC3, 0xA9], [0xC3], [0xE2, 0x82, 0xAC], [0xE2, 0x82], [0xF0, 0x9F, 0x98, 0x80],
    [0xF0, 0x9F, 0x98], [0xFF, 0xFE, 0x41, 0x00], [0xFE, 0xFF, 0x00, 0x41], [0x80, 0x9F, 0xA0, 0xFF], [0xED, 0xA0, 0x80],
    [0xC0, 0x80], [0xF4, 0x90, 0x80, 0x80], [0xE0, 0x80, 0x80], [0x3D, 0xD8, 0x00, 0xDE], [0x00, 0xD8], [0x41, 0x00, 0x42]];
  for (const b of BYTES_TEXT) {
    for (const enc of [U, 'utf8', 'utf-8', 'UTF-8', ' utf8 ', 'unicode-1-1-utf-8', 'utf-16le', 'utf-16', 'ucs-2', 'utf-16be',
      'latin1', 'windows-1252', 'ascii', 'ISO-8859-1']) {
      call('u8x.uint8ArrayToString', 'u8x.uint8ArrayToString', enc === U ? [u8(b)] : [u8(b), enc]);
    }
  }
  call('u8x.uint8ArrayToString of an ArrayBuffer', 'u8x.uint8ArrayToString', [ab([104, 105])]);
  call('u8x.uint8ArrayToString of a window', 'u8x.uint8ArrayToString', [view('Uint8Array', ab([65, 66, 67]), 1, 1)]);
  for (const enc of ['nope', '', 'constructor', 'toString', '__proto__', 'hasOwnProperty', sym('e'), obj({}), 1, null, 'utf 8', 'utf-32']) {
    call('u8x.uint8ArrayToString encoding', 'u8x.uint8ArrayToString', [u8([104]), enc]);
  }
  for (const v of [...VALUES, fake]) call('u8x.uint8ArrayToString value', 'u8x.uint8ArrayToString', [v]);
  for (const s of ['', 'hi', 'é', '😀', '\u0000', '�', 'a b']) {
    call('u8x.stringToUint8Array', 'u8x.stringToUint8Array', [s]);
    call('u8x.stringToBase64', 'u8x.stringToBase64', [s]);
    call('u8x.stringToBase64 urlSafe', 'u8x.stringToBase64', [s, obj({ urlSafe: true })]);
  }
  for (const v of VALUES.filter(v => typeof v !== 'string')) {
    call('u8x.stringToUint8Array value', 'u8x.stringToUint8Array', [v]);
    call('u8x.stringToBase64 value', 'u8x.stringToBase64', [v]);
    call('u8x.base64ToUint8Array value', 'u8x.base64ToUint8Array', [v]);
    call('u8x.base64ToString value', 'u8x.base64ToString', [v]);
    call('u8x.hexToUint8Array value', 'u8x.hexToUint8Array', [v]);
  }
  const B64_BYTES = [[], [0], [0xFF], [0xFB, 0xFF], [0xFB, 0xFF, 0xBF], [1, 2, 3, 4], [104, 101, 108, 108, 111]];
  for (const b of B64_BYTES) {
    call('u8x.uint8ArrayToBase64', 'u8x.uint8ArrayToBase64', [u8(b)]);
    for (const o of [obj({ urlSafe: true }), obj({ urlSafe: false }), obj({ urlSafe: 1 }), obj({}), null, U, 5, 'x',
      host('o', [['urlSafe', true]])]) {
      call('u8x.uint8ArrayToBase64 options', 'u8x.uint8ArrayToBase64', [u8(b), o]);
    }
  }
  {
    const big = [];
    for (let i = 0; i < 70000; i++) big.push((i * 7) % 256);
    call('u8x.uint8ArrayToBase64 two chunks', 'u8x.uint8ArrayToBase64', [u8(big)]);
  }
  for (const v of [...VALUES, fake, ab([1])]) call('u8x.uint8ArrayToBase64 value', 'u8x.uint8ArrayToBase64', [v]);
  call('u8x.uint8ArrayToBase64 value null options', 'u8x.uint8ArrayToBase64', [5, null]);
  for (const s of ['', 'AA', 'AA==', 'AAA', 'AAAA', 'A', 'AAAAA', '-_8', '-_-_', '+/+/', 'aGVsbG8', 'aGVsbG8=', 'aGVsbG8==',
    'a GVs\nbG8', ' aGVsbG8 ', 'a=b', '=', '==', '===', 'AB=C', 'A===', 'AAA=', 'AA=A', 'é', 'aGV*', '\tAAAA\f\r',
    'YQ', 'YWI', 'YWJj', '8J-YgA', '8J+YgA==', 'AB\u000bC', '////', '____', 'a   ', 'abcde   ', 'YQ  ']) {
    call('u8x.base64ToUint8Array', 'u8x.base64ToUint8Array', [s]);
    call('u8x.base64ToString', 'u8x.base64ToString', [s]);
  }
  for (const v of [...BYTE_VALUES, u8([0, 1, 15, 16, 255]), obj({ constructor: U8, length: 3, 0: 1.5, 1: 300, 2: 'length' })]) {
    call('u8x.uint8ArrayToHex', 'u8x.uint8ArrayToHex', [v]);
  }
  for (const v of VALUES) call('u8x.uint8ArrayToHex value', 'u8x.uint8ArrayToHex', [v]);
  for (const s of ['', '00', 'ff', 'FF', 'fF0a', '0', 'abc', 'zz', '0g', 'g0', '0a1', 'éé', '0x', 'xx', '  ', '00zz', '0000g0', '00x0']) {
    call('u8x.hexToUint8Array', 'u8x.hexToUint8Array', [s]);
  }
  for (const n of [0, 1, 2, 3, 4, 5, 6, 7]) {
    call('u8x.getUintBE', 'u8x.getUintBE', [view('DataView', ab([0xFF, 0xFE, 0x01, 0x80, 0x7F, 0x10, 0x20, 0x30]), 1, n)]);
  }
  for (const v of [U, null, 1, 'abc', obj({}), obj({ byteLength: 2 }), obj({ byteLength: 2, getUint16: fnx({ id: 'g', rets: [7] }) }),
    obj({ byteLength: 6, getUint16: fnx({ id: 'g', rets: [1] }), getUint32: fnx({ id: 'h', rets: [2] }) }),
    obj({ byteLength: 3, getUint8: fnx({ id: 'g', rets: ['x'] }), getUint16: fnx({ id: 'h', rets: [2] }) }),
    obj({ byteLength: 5, getUint8: fnx({ id: 'g', rets: [big(1)] }) }), u8([1, 2]), ab([1, 2]), host('v', [['byteLength', 1]])]) {
    call('u8x.getUintBE value', 'u8x.getUintBE', [v]);
  }
  for (const [a, b] of [[u8([1, 2, 3, 2, 3]), u8([2, 3])], [u8([1, 2]), u8([])], [u8([1]), u8([1, 2])], [u8([1, 2]), u8([3])],
    [u8([5, 5, 5]), u8([5, 5])], [u8([1, 2]), u8([1, 2])], ['abcab', 'ab'], [arr([1, '1', 1]), arr([1])], [arr(['a']), 'a'],
    [obj({ length: 2, 0: 'x', 1: 'y' }), arr(['y'])], [u8([1]), null], [null, u8([1])], [u8([]), u8([1])],
    [obj({ length: '3', 0: 1, 1: 2, 2: 3 }), arr([3])], [obj({ length: big(3) }), arr([1])]]) {
    call('u8x.indexOf', 'u8x.indexOf', [a, b]);
    call('u8x.includes', 'u8x.includes', [a, b]);
  }
}

// ---- fast-deep-equal's es6/index.js, react.js, es6/react.js -----------------------------------------------------------

{
  const reactEl = (owner, extra = {}) => obj(Object.assign({ $$typeof: symx('react.element', { for: true }), type: 'div', props: obj({ a: 1 }), _owner: owner }, extra));
  const EQ = [U, null, true, false, 0, num('-0'), 1, num('NaN'), '', 'a', big(1), sym('s'),
    obj({}), obj({ a: 1 }), obj({ a: 1 }), obj({ a: 1, b: 2 }), obj({ b: 2, a: 1 }), obj({ a: obj({ b: arr([1]) }) }),
    arr([]), arr([1, 2]), arr([1, 2]), arr([2, 1]), arr([1, arr([2])]),
    re('a', 'g'), re('a', 'g'), re('a', 'i'), date(0), date(0), date(1), err('e'), err('e'),
    map([]), map([[1, 'a']]), map([[1, 'a']]), map([[1, 'b']]), map([[2, 'a']]), map([[1, 'a'], [2, 'b']]), map([[2, 'b'], [1, 'a']]),
    map([[obj({}), 1]]), map([[num('NaN'), obj({ x: 1 })]]), map([[num('NaN'), obj({ x: 1 })]]),
    set([]), set([1, 2]), set([2, 1]), set([1]), set([obj({})]), set([num('-0')]), set([0]),
    u8([1, 2]), u8([1, 2]), u8([1, 3]), u8([1]), view('Int16Array', ab([1, 0, 2, 0])), view('Int16Array', ab([1, 0, 2, 0])),
    view('Uint16Array', ab([1, 0, 2, 0])), view('Float64Array', ab([0, 0, 0, 0, 0, 0, 248, 127])),
    view('Float64Array', ab([0, 0, 0, 0, 0, 0, 248, 127])), view('Float32Array', ab([0, 0, 0, 128])), view('Float32Array', ab([0, 0, 0, 0])),
    view('BigInt64Array', ab([1, 0, 0, 0, 0, 0, 0, 0])), view('BigInt64Array', ab([1, 0, 0, 0, 0, 0, 0, 0])), view('DataView', ab([1])),
    ab([1, 2]), ab([1, 2]),
    obj({ valueOf: fnx({ rets: [1] }) }), obj({ valueOf: fnx({ rets: [1] }) }),
    obj({ toString: fnx({ rets: ['x'] }) }), obj({ toString: fnx({ rets: ['y'] }) }),
    reactEl(obj({ x: 1 })), reactEl(obj({ x: 2 })), reactEl(1, { type: 'span' }), obj({ _owner: 1 }), obj({ _owner: 2 }),
    obj({ $$typeof: 0, _owner: 1 }), obj({ $$typeof: 0, _owner: 2 }), obj({ constructor: ctor('Map') }), obj({ constructor: ctor('Object') })];
  const isDataView = v => v && v.$ === 'view' && v.kind === 'DataView';
  for (let i = 0; i < EQ.length; i++) {
    for (let j = 0; j < EQ.length; j++) {
      if (isDataView(EQ[i]) && isDataView(EQ[j])) continue; // two DataViews never compare: see the hangs
      call('fde.es6', 'fde.es6', [EQ[i], EQ[j]]);
    }
  }
  const REACTISH = EQ.filter(v => v && v.$ === 'obj' && v.props.some(([k]) => k === '_owner' || k === '$$typeof' || k === 'a'));
  for (const fn of ['fde.react', 'fde.es6react', 'fde.main']) {
    for (const a of REACTISH) for (const b of REACTISH) call(fn, fn, [a, b]);
    for (const [a, b] of [[map([[1, 'a']]), map([[1, 'b']])], [set([1]), set([2])], [u8([1]), u8([2])], [arr([reactEl(1)]), arr([reactEl(2)])]]) {
      call(fn + ' es6 values', fn, [a, b]);
    }
  }
  call('fde.react host', 'fde.react', [hostx('a', [['$$typeof', 1], ['_owner', 2], ['k', 3]]), hostx('b', [['$$typeof', 1], ['_owner', 3], ['k', 3]])]);
  call('fde.es6react host', 'fde.es6react', [hostx('a', [['$$typeof', 0], ['_owner', 2]]), hostx('b', [['$$typeof', 0], ['_owner', 2]])]);
  call('fde.es6 Map of hosts', 'fde.es6', [map([[1, hostx('a', [['x', 1]])]]), map([[1, hostx('b', [['x', 1]])]])]);
  // other keys whose values are undefined (b.get of a missing key is undefined too): unequal by b.has
  for (const fn of ['fde.es6', 'fde.es6react']) {
    call(fn + ' Maps of other keys', fn, [map([[1, U]]), map([[2, U]])]);
    call(fn + ' Maps of other keys, more', fn, [map([['a', U], ['b', 1]]), map([['c', U], ['b', 1]])]);
  }
}

// ---- @floating-ui/utils and its ./dom ---------------------------------------------------------------------------------

{
  const PLACEMENTS = ['top', 'top-start', 'top-end', 'right', 'right-start', 'right-end', 'bottom', 'bottom-start',
    'bottom-end', 'left', 'left-start', 'left-end', '', '-', 'top-', '-start', 'start', 'end', 'x', 'top-start-end',
    'top-end-start', 'tb', 'bt', 'constructor', 'toString-x', '__proto__', 'hasOwnProperty-start', 'é-start',
    'top-😀', '😀-end', 'top-startend'];
  const NON_STRINGS = [U, null, 1, true, arr(['top']), arr(['start']), obj({}), sym('p'), big(1), obj({ split: 1 }), host('h', [['0', 't']])];
  for (const fn of ['getSide', 'getAlignment', 'getSideAxis', 'getAlignmentAxis', 'getOppositePlacement',
    'getOppositeAlignmentPlacement', 'getExpandedPlacements']) {
    for (const p of PLACEMENTS) call('fui.' + fn, 'fui.' + fn, [p]);
    for (const v of NON_STRINGS) call('fui.' + fn + ' value', 'fui.' + fn, [v]);
  }
  for (const v of ['x', 'y', 'z', '', U, null, 1, arr(['x'])]) {
    call('fui.getOppositeAxis', 'fui.getOppositeAxis', [v]);
    call('fui.getAxisLength', 'fui.getAxisLength', [v]);
  }
  for (const p of PLACEMENTS.slice(0, 14)) {
    for (const rects of [obj({ reference: obj({ width: 10, height: 5 }), floating: obj({ width: 5, height: 10 }) }),
      obj({ reference: obj({ width: 5, height: 10 }), floating: obj({ width: 10, height: 5 }) }),
      obj({ reference: obj({}), floating: obj({}) })]) {
      for (const rtl of [U, true, false, 0, 'yes']) {
        call('fui.getAlignmentSides', 'fui.getAlignmentSides', rtl === U ? [p, rects] : [p, rects, rtl]);
      }
    }
    for (const flip of [false, true]) {
      for (const dir of ['start', 'end', U]) {
        for (const rtl of [false, true]) call('fui.getOppositeAxisPlacements', 'fui.getOppositeAxisPlacements', [p, flip, dir, rtl]);
      }
    }
  }
  for (const rects of [U, null, obj({}), obj({ reference: obj({ width: '10' }), floating: obj({ width: 9 }) }),
    host('r', [['reference', obj({ width: 1 })], ['floating', obj({ width: 2 })]])]) {
    call('fui.getAlignmentSides rects', 'fui.getAlignmentSides', ['top-start', rects]);
  }
  programs.push({ name: 'fui.getOppositeAxisPlacements gives the module list', pkg: 'floatingUi', ops: [
    ['call', 'getOppositeAxisPlacements', ['top', false, 'start', false], 'l1'],
    ['call', 'getOppositeAxisPlacements', ['bottom', true, 'start', false], 'l2'],
    ['set', 'l1', '0', 'changed'],
    ['call', 'getOppositeAxisPlacements', ['top', false, 'start', false]],
    ['call', 'getOppositeAxisPlacements', ['top-start', true, 'start', false]],
    ['set', 'l1', '0', 'left'],
    ['call', 'sides', [], 'sides'],
    ['call', 'placements', [], 'placements'],
    ['call', 'alignments', [], 'alignments'],
  ] });
  const NUMS = [U, null, 0, num('-0'), 1, -1, 2.5, -2.5, 0.5, -0.5, num('NaN'), num('Infinity'), num('-Infinity'), '3', '', 'x',
    true, arr([4]), obj({}), big(1), sym('n')];
  for (const a of NUMS) {
    call('fui.round', 'fui.round', [a]);
    call('fui.floor', 'fui.floor', [a]);
    call('fui.min', 'fui.min', [a, 1]);
    call('fui.max', 'fui.max', [a, 1]);
    call('fui.max -0', 'fui.max', [a, num('-0')]);
    call('fui.min -0', 'fui.min', [num('-0'), a]);
    call('fui.clamp', 'fui.clamp', [0, a, 10]);
    call('fui.clamp start', 'fui.clamp', [a, 5, 10]);
    call('fui.clamp end', 'fui.clamp', [0, 5, a]);
    call('fui.createCoords', 'fui.createCoords', [a]);
    call('fui.getPaddingObject', 'fui.getPaddingObject', [a]);
  }
  call('fui.min none', 'fui.min', []);
  call('fui.max none', 'fui.max', []);
  call('fui.min many', 'fui.min', [3, 1, 2, num('NaN'), sym('late')]);
  call('fui.max many', 'fui.max', [3, num('-0'), 0, 5]);
  call('fui.min 0 and -0', 'fui.min', [0, num('-0')]);
  call('fui.min -0 between', 'fui.min', [1, 0, num('-0'), 2]);
  call('fui.max -0 and 0', 'fui.max', [num('-0'), 0]);
  call('fui.round none', 'fui.round', []);
  for (const p of [obj({ top: 1 }), obj({ left: 2, extra: 3 }), objp([['__proto__', 1], ['right', 4]], { own: true }), 'ab', arr([7, 8]),
    objx([[symx('s'), 1], ['bottom', 5]]), u8([1]), map([[1, 2]]), hostx('p', [['top', 9], ['z', 1]]), obj({ 2: 'two', top: 'x' })]) {
    call('fui.expandPaddingObject', 'fui.expandPaddingObject', [p]);
    call('fui.getPaddingObject object', 'fui.getPaddingObject', [p]);
  }
  for (const v of [fnx({ id: 'f', op: 'arg0' }), 1, 'x', obj({}), U]) {
    call('fui.evaluate', 'fui.evaluate', [v, 'param']);
  }
  for (const r of [obj({ x: 1, y: 2, width: 3, height: 4 }), obj({}), obj({ x: '1', y: 2, width: '3', height: U }),
    obj({ x: big(1), y: big(2), width: big(3), height: big(4) }), obj({ x: big(1), width: 1, y: 0, height: 0 }), U, null, 'str',
    host('r', [['x', 1], ['y', 2], ['width', 3], ['height', 4]])]) {
    call('fui.rectToClientRect', 'fui.rectToClientRect', [r]);
  }

  // the dom entry point, in a process with no window: mocks of a page's objects
  // (the body's own ownerDocument leads to the window, as getWindow(body) reads it; before are the values that winExtra
  // refers to)
  const page = (styleProps = { overflow: 'auto', overflowX: 'visible', overflowY: 'visible', display: 'block' }, winExtra = {}, before = []) => [
    ...before,
    obj(Object.assign({ getComputedStyle: fnx({ id: 'gcs', rets: [obj(styleProps)] }), visualViewport: obj({ vv: 1 }), parent: null },
      winExtra), { id: 'win' }),
    obj({ ownerDocument: obj({ defaultView: ref('win') }) }, { id: 'body' }),
    obj({ defaultView: ref('win'), body: ref('body'), documentElement: obj({ de: 1 }, { id: 'de' }) }, { id: 'doc' }),
  ];
  // a frame: its window, and its body, which leads to that window
  const frame = [
    obj({ getComputedStyle: fnx({ id: 'fgcs', rets: [obj({ overflow: 'scroll' })] }), parent: null, visualViewport: 'fvv' }, { id: 'fwin' }),
    obj({ ownerDocument: obj({ defaultView: ref('fwin') }) }, { id: 'fbody' }),
  ];
  const frameExtra = { parent: obj({}), frameElement: obj({ parentNode: obj({}), ownerDocument: obj({ body: ref('fbody'), defaultView: ref('fwin') }) }) };
  const DOM_ARGS = [U, null, 1, 'str', obj({}), obj({ ownerDocument: null }), obj({ ownerDocument: obj({ defaultView: 0 }) }),
    obj({ document: obj({ documentElement: 'el' }) }), obj({ assignedSlot: 'slot' }), obj({ parentNode: 'parent' }),
    obj({ scrollX: 3, scrollY: 4, scrollLeft: 1 }), obj({ body: 'b' }), host('n', [['ownerDocument', U], ['document', U]]),
    obj({ matches: fnx({ id: 'm', rets: [true] }) }), obj({ matches: fnx({ id: 'm', rets: [0, 'modal'] }) }),
    obj({ matches: fnx({ id: 'm', throw: 'bad selector' }) }), obj({ nodeName: 'TABLE' })];
  for (const fn of ['getNodeName', 'getWindow', 'getDocumentElement', 'isNode', 'isElement', 'isHTMLElement', 'isShadowRoot',
    'isTableElement', 'isTopLayer', 'getContainingBlock', 'isWebKit', 'isLastTraversableNode', 'getNodeScroll', 'getParentNode',
    'getNearestOverflowAncestor', 'getFrameElement', 'getComputedStyle', 'isOverflowElement', 'getOverflowAncestors']) {
    for (const a of DOM_ARGS) call('fuidom.' + fn, 'fuidom.' + fn, [a]);
    calls.push({ name: 'fuidom.' + fn + ' page node', fn: 'fuidom.' + fn, vals: page(),
      args: [obj({ ownerDocument: ref('doc'), parentNode: obj({ pn: 1 }) })] });
  }
  for (const css of [obj({}), obj({ transform: 'none' }), obj({ transform: 'matrix(1)' }), obj({ translate: '1px' }), obj({ scale: 'none' }),
    obj({ rotate: 0 }), obj({ perspective: '' }), obj({ filter: 'blur(1px)' }), obj({ backdropFilter: 'none' }),
    obj({ willChange: 'transform' }), obj({ willChange: 'opacity' }), obj({ willChange: 'filter, top' }), obj({ contain: 'paint' }),
    obj({ contain: 'none' }), obj({ contain: 'strict' }), obj({ willChange: arr(['scale']) }), obj({ contain: 0 }), U, null,
    hostx('css', [['transform', 'none'], ['filter', 'none'], ['willChange', ''], ['contain', 'layout']])]) {
    call('fuidom.isContainingBlock', 'fuidom.isContainingBlock', [css]);
  }
  for (const style of [{ overflow: 'auto' }, { overflowY: 'scroll' }, { overflowX: 'clip', display: 'inline' }, { overflow: 'hidden', display: 'contents' },
    { overflow: 'visible' }, {}, { overflow: 'overlay', display: 'flex' }, { overflowX: 'clip' }, { overflowY: 'hidden clip', display: 'block' }]) {
    calls.push({ name: 'fuidom.isOverflowElement style', fn: 'fuidom.isOverflowElement', vals: page(style),
      args: [obj({ ownerDocument: ref('doc') })] });
  }
  calls.push({ name: 'fuidom.isOverflowElement no style', fn: 'fuidom.isOverflowElement',
    vals: [obj({ getComputedStyle: fnx({ id: 'gcs' }) }, { id: 'win' })], args: [obj({ ownerDocument: obj({ defaultView: ref('win') }) })] });
  calls.push({ name: 'fuidom.getComputedStyle not a function', fn: 'fuidom.getComputedStyle',
    vals: [obj({ getComputedStyle: 'x' }, { id: 'win' })], args: [obj({ ownerDocument: obj({ defaultView: ref('win') }) })] });
  for (const [n, winExtra, traverse, before = [], style = undefined] of [['no parent', {}, U], ['parent with a frame', frameExtra, U, frame],
    ['parent with a frame, traversed', frameExtra, true, frame], ['parent with a frame, not traversed', frameExtra, false, frame],
    ['parent with a frame, traverse 0', frameExtra, 0, frame], ['parent host', { parent: host('p', []), frameElement: 'never read' }, U],
    ['visual viewport falsy', { visualViewport: 0 }, U], ['body not overflowing', {}, U, [], { overflow: 'visible' }]]) {
    calls.push({ name: 'fuidom.getOverflowAncestors ' + n, fn: 'fuidom.getOverflowAncestors', vals: page(style, winExtra, before),
      args: [obj({ ownerDocument: ref('doc'), parentNode: obj({}) }), arr(['first'], { id: 'list' }), traverse] });
    calls.push({ name: 'fuidom.getOverflowAncestors ' + n + ', no list', fn: 'fuidom.getOverflowAncestors', vals: page(style, winExtra, before),
      args: [obj({ ownerDocument: ref('doc'), parentNode: obj({}) })] });
    calls.push({ name: 'fuidom.getFrameElement ' + n, fn: 'fuidom.getFrameElement', vals: page(style, winExtra, before), args: [ref('win')] });
  }
  calls.push({ name: 'fuidom.getOverflowAncestors a body elsewhere', fn: 'fuidom.getOverflowAncestors',
    vals: page(), args: [obj({ ownerDocument: obj({ body: 'other', defaultView: ref('win') }), parentNode: obj({}) }), U] });
  calls.push({ name: 'fuidom.getOverflowAncestors list not an array', fn: 'fuidom.getOverflowAncestors',
    vals: page(), args: [obj({ ownerDocument: ref('doc'), parentNode: obj({}) }), obj({})] });
  calls.push({ name: 'fuidom.getOverflowAncestors no body', fn: 'fuidom.getOverflowAncestors', vals: page(), args: [obj({ body: ref('body'), parentNode: obj({}) })] });
  // with no parent node, getParentNode falls back to the global window's document
  calls.push({ name: 'fuidom.getOverflowAncestors no parent node', fn: 'fuidom.getOverflowAncestors', vals: page(),
    args: [obj({ ownerDocument: ref('doc') })] });
}

// ---- istanbul-lib-coverage --------------------------------------------------------------------------------------------

{
  const loc = (sl, sc, el, ec) => obj({ start: obj({ line: sl, column: sc }), end: obj({ line: el, column: ec }) });
  const data = (path, s, extra = {}) => obj(Object.assign({
    path,
    statementMap: obj({ 0: loc(1, 0, 1, 10), 1: loc(2, 0, 2, 5), 2: loc(2, 6, 2, 9), 3: loc(10, 0, 12, 1) }),
    fnMap: obj({ 0: obj({ name: 'f', decl: loc(1, 0, 1, 3), loc: loc(1, 0, 3, 1), line: 1 }) }),
    branchMap: obj({ 0: obj({ loc: loc(2, 0, 2, 9), type: 'if', locations: arr([loc(2, 0, 2, 4), loc(2, 5, 2, 9)]), line: 2 }),
      1: obj({ loc: loc(10, 0, 10, 9), type: 'cond', locations: arr([loc(10, 0, 10, 4), loc(10, 5, 10, 9)]) }) }),
    s: obj(s), f: obj({ 0: 2 }), b: obj({ 0: arr([1, 0]), 1: arr([0, 0]) }),
  }, extra));
  const ip = (name, ops, vals = []) => programs.push({ name: 'istanbul ' + name, pkg: 'istanbul', vals, ops });
  ip('empty file coverage', [
    ['call', 'createFileCoverage', ['a.js'], 'fc'],
    ['describe', 'fc'],
    ['get', 'fc', 'path'], ['get', 'fc', 'bT'], ['get', 'fc', 'all'],
    ['new', 'FileCoverage', ['b.js', true], 'fc2'],
    ['describe', 'fc2'],
    ['new', 'FileCoverage', ['c.js', 0], 'fc3'],
    ['get', 'fc3', 'bT'],
    ['method', 'fc', 'toSummary', [], 'sum'],
    ['describe', 'sum'],
    ['method', 'sum', 'isEmpty', []],
    ['json', 'fc'],
    ['keys', 'fc'],
    ['call', 'createFileCoverage', [ref('fc')], 'same'],
    ['new', 'FileCoverage', [ref('fc')], 'other'],
    ['describe', 'other'],
  ]);
  ip('a file coverage', [
    ['call', 'createFileCoverage', [data('a.js', { 0: 1, 1: 0, 2: 3, 3: 0 })], 'fc'],
    ['method', 'fc', 'getLineCoverage', []],
    ['method', 'fc', 'getUncoveredLines', []],
    ['method', 'fc', 'getBranchCoverageByLine', []],
    ['method', 'fc', 'toSummary', [], 'sum'],
    ['describe', 'sum'],
    ['get', 'sum', 'lines'], ['get', 'sum', 'branchesTrue'],
    ['method', 'sum', 'isEmpty', []],
    ['method', 'fc', 'computeSimpleTotals', ['s']],
    ['method', 'fc', 'computeBranchTotals', ['b']],
    ['method', 'fc', 'resetHits', []],
    ['describe', 'fc'],
    ['method', 'fc', 'toSummary', []],
  ]);
  ip('line coverage keys and counts', [
    ['call', 'createFileCoverage', [data('a.js', { 3: 5, 0: 1, 1: 'x', 2: null, 9: 7 }, {
      statementMap: obj({ 0: loc(10, 0, 10, 1), 1: loc(2, 0, 2, 1), 2: loc(1, 0, 1, 1), 3: loc(2, 3, 2, 4), 9: obj({ start: obj({ line: 'L' }) }) }) })], 'fc'],
    ['method', 'fc', 'getLineCoverage', [], 'lc'],
    ['describe', 'lc'],
    ['get', 'lc', 'toString'],
    ['method', 'fc', 'getUncoveredLines', []],
    ['method', 'fc', 'toSummary', []],
  ]);
  ip('line coverage of a statement with no start', [
    ['call', 'createFileCoverage', [data('a.js', { 0: 1 }, { statementMap: obj({ 0: obj({}) }) })], 'fc'],
    ['method', 'fc', 'getLineCoverage', []],
  ]);
  ip('branch coverage of no branch data', [
    ['call', 'createFileCoverage', [data('a.js', { 0: 1 }, { b: obj({ 0: arr([1]) }) })], 'fc'],
    ['method', 'fc', 'getBranchCoverageByLine', []],
  ]);
  ip('branch coverage of a number', [
    ['call', 'createFileCoverage', [data('a.js', { 0: 1 }, { b: obj({ 0: 5, 1: arr([1]) }) })], 'fc'],
    ['method', 'fc', 'getBranchCoverageByLine', []],
  ]);
  ip('branch coverage of a string and an object', [
    ['call', 'createFileCoverage', [data('a.js', { 0: 1 }, { b: obj({ 0: 'ab', 1: obj({}) }) })], 'fc'],
    ['method', 'fc', 'getBranchCoverageByLine', []],
  ]);
  ip('branch totals of no array', [
    ['call', 'createFileCoverage', [data('a.js', { 0: 1 }, { b: obj({ 0: 5 }) })], 'fc'],
    ['method', 'fc', 'computeBranchTotals', ['b']],
    ['method', 'fc', 'resetHits', []],
  ]);
  ip('merge', [
    ['call', 'createFileCoverage', [data('a.js', { 0: 1, 1: 0, 2: 3, 3: 0 })], 'a'],
    ['call', 'createFileCoverage', [data('a.js', { 0: 2, 1: 5, 2: 0, 3: 1 })], 'b'],
    ['method', 'a', 'merge', [ref('b')]],
    ['describe', 'a'],
    ['method', 'a', 'toSummary', []],
  ]);
  ip('merge nested ranges', [
    ['call', 'createFileCoverage', [data('a.js', { 0: 1 }, { statementMap: obj({ 0: loc(1, 0, 5, 0) }) })], 'a'],
    ['call', 'createFileCoverage', [data('a.js', { 0: 0, 1: 0, 2: 4 }, { statementMap: obj({ 0: loc(2, 0, 2, 5), 1: loc(7, 0, 8, 0), 2: loc(1, 0, 5, 0) }) })], 'b'],
    ['method', 'a', 'merge', [ref('b')]],
    ['describe', 'a'],
    ['call', 'createFileCoverage', [data('a.js', { 0: 0, 1: 0 }, { statementMap: obj({ 0: loc(2, 1, 2, 3), 1: loc(1, 0, 9, 9) }) })], 'c'],
    ['call', 'createFileCoverage', [data('a.js', { 0: 6, 1: 2, 2: 1 }, { statementMap: obj({ 0: loc(1, 0, 9, 9), 1: loc(2, 0, 2, 5), 2: loc(1, 5, 3, 0) }) })], 'd'],
    ['method', 'c', 'merge', [ref('d')]],
    ['describe', 'c'],
  ]);
  ip('merge all', [
    ['call', 'createFileCoverage', [data('a.js', { 0: 1 }, { all: true })], 'a'],
    ['call', 'createFileCoverage', [data('a.js', { 0: 2 })], 'b'],
    ['method', 'b', 'merge', [ref('a')]],
    ['describe', 'b'],
    ['method', 'a', 'merge', [ref('b')]],
    ['describe', 'a'],
    ['call', 'createFileCoverage', [data('a.js', { 0: 1 }, { all: true })], 'c'],
    ['method', 'c', 'merge', [obj({ data: 'raw data' })]],
    ['describe', 'c'],
    ['call', 'createFileCoverage', [data('a.js', { 0: 1 }, { all: 'true' })], 'd'],
    ['method', 'd', 'merge', [ref('b')]],
  ]);
  ip('merge bT', [
    ['call', 'createFileCoverage', [data('a.js', { 0: 1 }, { bT: obj({ 0: arr([1, 1]), 1: arr([0, 2]) }) })], 'a'],
    ['call', 'createFileCoverage', [data('a.js', { 0: 1 }, { bT: obj({ 0: arr([0, 3]) }) })], 'b'],
    ['method', 'a', 'merge', [ref('b')]],
    ['describe', 'a'],
    ['method', 'a', 'toSummary', []],
    ['method', 'a', 'resetHits', []],
    ['describe', 'a'],
  ]);
  ip('merge of no locations', [
    ['call', 'createFileCoverage', [data('a.js', { 0: 1, 5: 2 })], 'a'],
    ['call', 'createFileCoverage', [data('a.js', { 0: 1 })], 'b'],
    ['method', 'a', 'merge', [ref('b')]],
  ]);
  ip('merge hits of other kinds', [
    ['call', 'createFileCoverage', [data('a.js', { 0: '1', 1: null, 2: arr([1, 2]) })], 'a'],
    ['call', 'createFileCoverage', [data('a.js', { 0: 2, 1: 3, 2: arr([4]) })], 'b'],
    ['method', 'a', 'merge', [ref('b')]],
    ['describe', 'a'],
  ]);
  for (const v of [U, null, 0, '', false, 5, true, sym('s'), FN, obj({}), obj({ path: 'p' }), arr([]), hostx('h', [['path', 'p'], ['s', 1]])]) {
    ip('file coverage of a value', [['call', 'createFileCoverage', [v]]]);
    ip('file coverage of a value by new', [['new', 'FileCoverage', [v]]]);
  }
  ip('a host as data', [
    ['call', 'createFileCoverage', [hostx('d', [['path', 'h.js'], ['statementMap', obj({ 0: loc(1, 0, 1, 1) })], ['fnMap', obj({})],
      ['branchMap', obj({})], ['s', hostx('s', [['0', 4]])], ['f', obj({})], ['b', obj({})]])], 'fc'],
    ['method', 'fc', 'getLineCoverage', []],
    ['method', 'fc', 'toSummary', []],
    ['method', 'fc', 'resetHits', []],
  ]);
  ip('coverage map', [
    ['call', 'createCoverageMap', [obj({ 'a.js': data('a.js', { 0: 1, 1: 0, 2: 3, 3: 0 }), 'b.js': data('b.js', { 0: 0 }) })], 'm'],
    ['describe', 'm'],
    ['method', 'm', 'files', []],
    ['method', 'm', 'fileCoverageFor', ['a.js'], 'fa'],
    ['method', 'm', 'fileCoverageFor', ['x.js']],
    ['method', 'm', 'fileCoverageFor', ['__proto__']],
    ['method', 'm', 'fileCoverageFor', ['toString']],
    ['method', 'm', 'addFileCoverage', [data('a.js', { 0: 5, 1: 5, 2: 5, 3: 5 })]],
    ['method', 'm', 'addFileCoverage', [data('c.js', { 0: 1 })]],
    ['method', 'm', 'files', []],
    ['method', 'm', 'getCoverageSummary', [], 'sum'],
    ['describe', 'sum'],
    ['method', 'm', 'filter', [fnx({ id: 'keep', rets: [true, false, 1] })]],
    ['method', 'm', 'files', []],
    ['json', 'm'],
    ['call', 'createCoverageMap', [ref('m')], 'same'],
    ['new', 'CoverageMap', [ref('m')], 'shared'],
    ['method', 'shared', 'files', []],
    ['call', 'createCoverageMap', [], 'empty'],
    ['describe', 'empty'],
    ['method', 'empty', 'merge', [ref('m')]],
    ['method', 'empty', 'files', []],
    ['method', 'empty', 'merge', [obj({ 'z.js': data('z.js', { 0: 9 }) })]],
    ['method', 'empty', 'files', []],
    ['method', 'empty', 'getCoverageSummary', []],
  ]);
  for (const v of [null, 0, '', 'str', obj({ 'a.js': 5 }), obj({ 'a.js': null })]) {
    ip('coverage map of a value', [['call', 'createCoverageMap', [v]]]);
  }
  ip('coverage map filter not a function', [['call', 'createCoverageMap', [obj({ 'a.js': data('a.js', { 0: 1 }) })], 'm'],
    ['method', 'm', 'filter', [5]]]);
  ip('coverage summaries', [
    ['call', 'createCoverageSummary', [], 's'],
    ['describe', 's'],
    ['method', 's', 'isEmpty', []],
    ['call', 'createCoverageSummary', [obj({ lines: obj({ total: 10, covered: 5, skipped: 0, pct: 50 }), statements: obj({ total: 4, covered: 4, skipped: 1, pct: 100 }),
      functions: obj({ total: 0, covered: 0, skipped: 0, pct: 100 }), branches: obj({ total: 3, covered: 1, skipped: 0, pct: 33.33 }) })], 't'],
    ['method', 's', 'merge', [ref('t')]],
    ['describe', 's'],
    ['method', 's', 'merge', [obj({ lines: obj({ total: '2', covered: 1, skipped: 0 }) })]],
    ['describe', 's'],
    ['method', 't', 'merge', [ref('s')]],
    ['method', 's', 'isEmpty', []],
    ['call', 'createCoverageSummary', [ref('t')], 'same'],
    ['new', 'CoverageSummary', [ref('t')], 'shared'],
    ['method', 's', 'toJSON', []],
    ['json', 's'],
    ['keys', 's'],
  ]);
  // a map made of file coverages keeps them (the same objects)
  ip('coverage map of file coverages', [
    ['call', 'createFileCoverage', [data('a.js', { 0: 1 })], 'fc'],
    ['call', 'createCoverageMap', [obj({ 'a.js': ref('fc'), 'b.js': data('b.js', { 0: 2 }) })], 'm'],
    ['method', 'm', 'fileCoverageFor', ['a.js']],
    ['method', 'm', 'fileCoverageFor', ['b.js']],
  ]);
  for (const v of [obj({}), obj({ lines: 1 }), obj({ lines: 1, statements: 1, functions: 1, branches: 0 }), 5, 'x', null, arr([1])]) {
    ip('coverage summary of a value', [['call', 'createCoverageSummary', [v]]]);
  }
  ip('summary percent', [
    ['call', 'createCoverageSummary', [], 's'],
    ['method', 's', 'merge', [obj({ lines: obj({ total: 3, covered: 1, skipped: 0 }), statements: obj({ total: 7, covered: 7, skipped: 0 }),
      functions: obj({ total: 0, covered: 0, skipped: 2 }), branches: obj({ total: -1, covered: 1, skipped: 0 }),
      branchesTrue: obj({ total: 1e9, covered: 333333333, skipped: 0 }) })]],
    ['describe', 's'],
    ['method', 's', 'merge', [obj({ lines: obj({ total: big(1), covered: 0, skipped: 0 }) })]],
  ]);
  for (const [a, b] of [[loc(2, 0, 2, 5), obj({ 0: loc(1, 0, 3, 0), 1: loc(2, 0, 2, 9), 2: loc(2, 0, 2, 5) })],
    [loc(2, 0, 2, 5), obj({ 0: loc(3, 0, 4, 0) })], [obj({ loc: loc(5, 1, 5, 2) }), obj({ a: obj({ loc: loc(1, 0, 9, 0) }), b: loc(4, 0, 6, 0) })],
    [obj({}), obj({ 0: loc(1, 0, 2, 0) })], [loc(1, 1, 1, 2), obj({ 0: 5, 1: null, 2: obj({ start: 1 }) })],
    [loc(2, 3, 2, 4), obj({ 0: loc(2, 0, 2, 9), 1: loc(1, 9, 2, 9), 2: loc(2, 3, 3, 0) })],
    // the same start, a nearer end (line, then column): the later one is closer
    [loc(2, 0, 3, 0), obj({ 0: loc(1, 0, 10, 0), 1: loc(1, 0, 5, 0) })], [loc(2, 0, 3, 1), obj({ 0: loc(1, 0, 3, 9), 1: loc(1, 0, 3, 4) })]]) {
    ip('findNearestContainer', [['call', 'findNearestContainer', [a, b]], ['call', 'addNearestContainerHits', [a, 7, b, obj({ 0: 1, 1: 2, 2: 3, a: 4, b: 5 })]]]);
  }
  ip('findNearestContainer of null', [['call', 'findNearestContainer', [null, obj({})]]]);
  for (const [a, b] of [[1, 2], [arr([1, null, U]), arr([2, 3])], [arr([1]), arr([])], [1, arr([1])], ['1', 2], [arr(['a']), arr(['b'])], [null, null]]) {
    ip('addHits', [['call', 'addHits', [a, b]]]);
  }
}

// ---- domhandler -------------------------------------------------------------------------------------------------------

{
  const dp = (name, ops, vals = []) => programs.push({ name: 'domhandler ' + name, pkg: 'domhandler', vals, ops });
  dp('a document', [
    ['new', 'DomHandler', [fnx({ id: 'cb' })], 'h'],
    ['method', 'h', 'onparserinit', [obj({ startIndex: 0, endIndex: 4 }, { id: 'parser' })]],
    ['method', 'h', 'onopentag', ['div', obj({ id: 'x', class: 'y' })]],
    ['method', 'h', 'ontext', ['hello ']],
    ['method', 'h', 'ontext', ['world']],
    ['method', 'h', 'onopentag', ['script', obj({})]],
    ['method', 'h', 'onclosetag', []],
    ['method', 'h', 'oncomment', [' a ']],
    ['method', 'h', 'oncomment', ['b']],
    ['method', 'h', 'oncommentend', []],
    ['method', 'h', 'oncomment', ['c']],
    ['method', 'h', 'oncdatastart', []],
    ['method', 'h', 'ontext', ['cdata text']],
    ['method', 'h', 'oncdataend', []],
    ['method', 'h', 'onprocessinginstruction', ['!doctype', '!DOCTYPE html']],
    ['method', 'h', 'onclosetag', []],
    ['method', 'h', 'onend', []],
    ['method', 'h', 'onend', []],
    ['get', 'h', 'root', 'root'],
    ['describe', 'root'],
    ['get', 'h', 'dom', 'dom'],
    ['keys', 'h'],
    ['get', 'h', 'done'],
    ['method', 'h', 'onreset', []],
    ['get', 'h', 'dom'],
    ['get', 'h', 'parser'],
  ]);
  dp('indices and xmlMode', [
    ['new', 'DomHandler', [fnx({ id: 'cb' }), obj({ withStartIndices: true, withEndIndices: true, xmlMode: true }), fnx({ id: 'ecb' })], 'h'],
    ['method', 'h', 'onparserinit', [hostx('p', [['startIndex', 1, 5, 9, 12], ['endIndex', 3, 7, 11, 14, 20]])]],
    ['method', 'h', 'onopentag', ['script', obj({ a: '1' })]],
    ['method', 'h', 'ontext', ['x']],
    ['method', 'h', 'ontext', ['y']],
    ['method', 'h', 'onclosetag', []],
    ['method', 'h', 'onopentag', ['style', obj({})]],
    ['method', 'h', 'onclosetag', []],
    ['method', 'h', 'onclosetag', []],
    ['method', 'h', 'onend', []],
    ['get', 'h', 'dom', 'dom'],
    ['describe', 'dom'],
  ]);
  dp('constructor arguments', [
    ['new', 'DomHandler', [], 'a'], ['get', 'a', 'callback'], ['get', 'a', 'options', 'defaults'], ['get', 'a', 'elementCB'],
    ['new', 'DomHandler', [obj({ xmlMode: true })], 'b'], ['get', 'b', 'callback'], ['get', 'b', 'options'],
    ['new', 'DomHandler', [fnx({ id: 'cb' }), fnx({ id: 'ecb' })], 'c'], ['get', 'c', 'options'], ['get', 'c', 'elementCB'],
    ['new', 'DomHandler', [null, obj({ withStartIndices: 1 })], 'd'], ['get', 'd', 'callback'], ['get', 'd', 'options'],
    ['new', 'DomHandler', [5, 'opts', 7], 'e'], ['get', 'e', 'callback'], ['get', 'e', 'options'], ['get', 'e', 'elementCB'],
    ['new', 'DomHandler', [obj({ a: 1 }), fnx({ id: 'ecb2' })], 'f'], ['get', 'f', 'options'], ['get', 'f', 'elementCB'],
    ['new', 'DomHandler', [U, U, null], 'g'], ['get', 'g', 'options'],
    ['new', 'DomHandler', [], 'h2'], ['get', 'h2', 'options', 'defaults2'],
  ]);
  dp('errors', [
    ['new', 'DomHandler', [], 'h'],
    ['method', 'h', 'onerror', [err('bad')]],
    ['method', 'h', 'onerror', [null]],
    ['method', 'h', 'onerror', ['a string']],
    ['method', 'h', 'onerror', [0]],
    ['method', 'h', 'onend', []],
    ['new', 'DomHandler', [fnx({ id: 'cb' })], 'k'],
    ['method', 'k', 'onerror', [err('handled')]],
    ['new', 'DomHandler', [fnx({ id: 'thrower', throw: 'cb threw' })], 'm'],
    ['method', 'm', 'onend', []],
    ['get', 'm', 'done'],
  ]);
  dp('stack misuse', [
    ['new', 'DomHandler', [U, obj({ withEndIndices: true })], 'h'],
    ['method', 'h', 'onclosetag', []],
    ['method', 'h', 'onclosetag', []],
    ['method', 'h', 'ontext', ['x']],
    ['new', 'DomHandler', [U, U, fnx({ id: 'ecb' })], 'k'],
    ['method', 'k', 'onclosetag', []],
    ['method', 'k', 'onclosetag', []],
    ['method', 'k', 'ontext', ['after']],
    ['set', 'k', 'tagStack', 'not an array'],
    ['method', 'k', 'onopentag', ['p', obj({})]],
    ['new', 'DomHandler', [U, U, 'not a function'], 'n'],
    ['method', 'n', 'onclosetag', []],
  ]);
  dp('text after a changed lastNode', [
    ['new', 'DomHandler', [], 'h'],
    ['set', 'h', 'lastNode', obj({ type: 'text', data: 1 }, { id: 'fake' })],
    ['method', 'h', 'ontext', [2]],
    ['set', 'h', 'lastNode', obj({ type: 'comment', data: 'c' }, { id: 'fake2' })],
    ['method', 'h', 'oncomment', ['d']],
    ['method', 'h', 'ontext', [obj({})]],
    ['method', 'h', 'ontext', [sym('s')]],
  ]);
  dp('nodes and their accessors', [
    ['new', 'Text', ['t'], 't'],
    ['describe', 't'],
    ['get', 't', 'nodeType'], ['get', 't', 'nodeValue'], ['get', 't', 'parentNode'], ['get', 't', 'previousSibling'],
    ['get', 't', 'nextSibling'], ['get', 't', 'firstChild'], ['get', 't', 'tagName'], ['get', 't', 'attributes'],
    ['set', 't', 'nodeValue', 'u'], ['get', 't', 'data'],
    ['set', 't', 'parentNode', 'p'], ['set', 't', 'previousSibling', 'q'], ['set', 't', 'nextSibling', 'r'],
    ['set', 't', 'nodeType', 7],
    ['describe', 't'],
    ['new', 'Comment', ['c'], 'c'], ['get', 'c', 'nodeType'],
    ['new', 'ProcessingInstruction', ['!x', 'data'], 'pi'], ['describe', 'pi'], ['get', 'pi', 'nodeType'],
    ['new', 'CDATA', [arr([1, 2])], 'cd'], ['get', 'cd', 'nodeType'], ['get', 'cd', 'firstChild'], ['get', 'cd', 'lastChild'],
    ['new', 'Document', [arr([])], 'doc'], ['get', 'doc', 'nodeType'], ['get', 'doc', 'firstChild'], ['get', 'doc', 'lastChild'],
    ['set', 'doc', 'childNodes', arr(['x'])], ['get', 'doc', 'children'], ['get', 'doc', 'firstChild'],
    ['new', 'Element', ['div', obj({ a: '1', b: '2' })], 'el'],
    ['describe', 'el'],
    ['get', 'el', 'tagName'], ['get', 'el', 'nodeType'], ['get', 'el', 'attributes'],
    ['set', 'el', 'x-attribsNamespace', obj({ a: 'ns' })], ['set', 'el', 'x-attribsPrefix', obj({ b: 'pre' })],
    ['get', 'el', 'attributes'],
    ['set', 'el', 'tagName', 'span'], ['get', 'el', 'name'],
    ['set', 'el', 'attributes', 1],
    ['new', 'Element', ['script', obj({})], 's'], ['get', 's', 'type'],
    ['new', 'Element', ['style', obj({}), U, 'custom'], 'st'], ['get', 'st', 'type'],
    ['new', 'Element', ['x', null], 'nul'], ['get', 'nul', 'attributes'],
    ['new', 'Node', [], 'n'], ['describe', 'n'], ['get', 'n', 'nodeType'],
    ['new', 'DataNode', [5], 'dn'], ['describe', 'dn'], ['get', 'dn', 'nodeValue'], ['get', 'dn', 'nodeType'],
    ['new', 'NodeWithChildren', [arr([])], 'nw'], ['get', 'nw', 'childNodes'], ['get', 'nw', 'nodeType'],
  ]);
  dp('is functions', [
    ['new', 'Text', ['t'], 't'], ['new', 'Comment', ['c'], 'c'], ['new', 'Element', ['p', obj({})], 'e'],
    ['new', 'CDATA', [arr([])], 'cd'], ['new', 'Document', [arr([])], 'd'], ['new', 'ProcessingInstruction', ['n', 'd'], 'pi'],
    ...['isTag', 'isCDATA', 'isText', 'isComment', 'isDirective', 'isDocument', 'hasChildren'].flatMap(f =>
      ['t', 'c', 'e', 'cd', 'd', 'pi'].map(n => ['call', f, [ref(n)]])),
    ['call', 'hasChildren', [obj({ children: U })]], ['call', 'hasChildren', [obj({})]], ['call', 'hasChildren', ['str']],
    ['call', 'hasChildren', [null]], ['call', 'hasChildren', [hostx('h', [['children', 1]])]],
    ['call', 'isText', [obj({ type: 'text' })]], ['call', 'isText', [null]], ['call', 'isDocument', [obj({ type: 'root' })]],
  ]);
  dp('cloneNode', [
    ['new', 'DomHandler', [], 'h'],
    ['method', 'h', 'onopentag', ['div', obj({ a: '1' })]],
    ['method', 'h', 'ontext', ['one']],
    ['method', 'h', 'onopentag', ['b', obj({})]],
    ['method', 'h', 'ontext', ['two']],
    ['method', 'h', 'onclosetag', []],
    ['method', 'h', 'oncomment', ['c']],
    ['method', 'h', 'onclosetag', []],
    ['method', 'h', 'oncdatastart', []],
    ['method', 'h', 'ontext', ['cd']],
    ['method', 'h', 'onprocessinginstruction', ['!doctype', '!doctype html']],
    ['get', 'h', 'root', 'root'],
    ['call', 'cloneNode', [ref('root')], 'shallow'],
    ['describe', 'shallow'],
    ['call', 'cloneNode', [ref('root'), true], 'deep'],
    ['describe', 'deep'],
    ['get', 'root', 'children', 'kids'],
    ['method', 'root', 'cloneNode', [1], 'deep2'],
    ['get', 'deep2', 'children'],
  ]);
  dp('cloneNode extras', [
    ['new', 'Element', ['div', obj({ a: '1' })], 'el'],
    ['set', 'el', 'namespace', 'http://ns'], ['set', 'el', 'x-attribsNamespace', obj({ a: 'n' })], ['set', 'el', 'x-attribsPrefix', obj({ a: 'p' })],
    ['set', 'el', 'startIndex', 3], ['set', 'el', 'endIndex', 9], ['set', 'el', 'sourceCodeLocation', obj({ line: 1 })],
    ['call', 'cloneNode', [ref('el')], 'c1'], ['describe', 'c1'],
    ['new', 'Document', [arr([])], 'doc'], ['set', 'doc', 'x-mode', 'quirks'], ['call', 'cloneNode', [ref('doc')], 'c2'], ['describe', 'c2'],
    ['new', 'ProcessingInstruction', ['!doctype', 'd'], 'pi'], ['set', 'pi', 'x-name', 'html'], ['set', 'pi', 'x-publicId', 'pub'],
    ['call', 'cloneNode', [ref('pi')], 'c3'], ['describe', 'c3'],
    ['new', 'Node', [], 'n'], ['call', 'cloneNode', [ref('n')]],
    ['call', 'cloneNode', [obj({ type: 'unknown' })]], ['call', 'cloneNode', [obj({ type: sym('t') })]], ['call', 'cloneNode', [null]],
    ['call', 'cloneNode', [obj({ type: 'tag', name: 'x', attribs: 'ab', children: arr([5]) }), true]],
    ['call', 'cloneNode', [obj({ type: 'tag', name: 'x', attribs: null, children: 'not an array' }), true]],
    ['call', 'cloneNode', [obj({ type: 'text', data: 'd', startIndex: 1, sourceCodeLocation: null })]],
    ['call', 'cloneNode', [hostx('hn', [['type', 'tag'], ['name', 'h'], ['attribs', hostx('ha', [['k', 'v']])], ['children', arr([])]]), true]],
  ]);
  // the require build's Object.assign of an own __proto__ sets the copy's prototype, which the model has not: only the
  // import build's spread is recorded for it (see the API test)
  call('domhandler.cloneNodeImport own __proto__ attribs', 'domhandler.cloneNodeImport',
    [objp([['type', 'tag'], ['name', 'p'], ['attribs', objp([['__proto__', obj({ x: 1 })], ['k', 'v']], { own: true })]])]);
  for (const fn of ['domhandler.cloneNode', 'domhandler.cloneNodeImport']) {
    call(fn + ' symbol attribs', fn, [objp([['type', 'tag'], ['name', 'p'], ['attribs', objx([[symx('k'), 1], ['k', 'v']])]])]);
    call(fn + ' plain attribs', fn, [obj({ type: 'tag', name: 'p', attribs: obj({ k: 'v' }) })]);
  }
}

// ---- internal/jsglobal: Object.prototype.toString and the constructor of values of every kind ---------------------------

for (const v of [U, null, true, 1, num('-0'), num('NaN'), 'a', big(1), sym('s'), obj({}), obj({ constructor: 5 }),
  obj({ constructor: ctor('Map') }), objp([['constructor', U]]), arr([]), arr([1, 2]), fnx(), map([]), set([1]), date(0), re('a', 'g'),
  err('e'), u8([1]), view('Int8Array', ab([1])), view('Uint8Array', ab([1])), view('Uint8ClampedArray', ab([1])),
  view('Int16Array', ab([1, 0])), view('Uint16Array', ab([1, 0])), view('Int32Array', ab([1, 0, 0, 0])),
  view('Uint32Array', ab([1, 0, 0, 0])), view('Float16Array', ab([0, 60])), view('Float32Array', ab([0, 0, 0, 0])), view('Float64Array', ab([0, 0, 0, 0, 0, 0, 0, 0])),
  view('BigInt64Array', ab([1, 0, 0, 0, 0, 0, 0, 0])), view('BigUint64Array', ab([1, 0, 0, 0, 0, 0, 0, 0])),
  view('DataView', ab([1])), ab([1]), host('h', [['constructor', 1]]), host('g', []), ctor('Array')]) {
  call('jsglobal.tag', 'jsglobal.tag', [v]);
  call('jsglobal.constructor', 'jsglobal.constructor', [v]);
}

// ---- internal/jsre, json-schema and its lib/links.js ------------------------------------------------------------------

{
  const STRS = arr(['', 'a', 'abc', 'ABC', 'a\nb', 'a\rb', 'a b', '\n', 'x.y', '1.234', '12', '{3,}', 'a{NaN,}', 'é',
    '😀', 'aaa', 'ab12cd', ' ', '-', '_']);
  for (const [source, flags] of [['a', ''], ['^a', ''], ['a$', ''], ['a.b', ''], ['a.b', 's'], ['.', ''], ['^.$', ''], ['^.$', 's'],
    ['\\d+', ''], ['^\\w+$', ''], ['\\s', ''], ['[a-c]', ''], ['[^a-z]', ''], ['a|b', 'g'], ['b', 'y'], ['a', 'y'], ['^a', 'gy'],
    ['x', 'd'], ['\\.[0-9]{3,}', ''], ['\\.[0-9]{NaN,}', ''], ['\\.[0-9]{-4,}', ''], ['\\.[0-9]{Infinity,}', ''], ['\\.[0-9]{1.5,}', ''],
    ['(a)(b)?', ''], ['(?:ab)+', ''], ['a(?=b)', ''], ['a(?!b)', ''], ['\\bab', ''], ['\\u00e9', ''], ['\\x41', ''], ['[\\d.]+', ''],
    ['(', ''], ['(', 'g'], ['[', ''], ['[', 'sy'], ['a**', 'd'], ['a**', ''], ['?', ''], [')', ''], ['a{2,1}', ''], ['\\', ''], ['a', 'gg'], ['a', 'z'],
    ['[z-a]', ''], ['\\c', ''], ['a{,2}', ''], ['^$', ''], ['\\B', ''], ['[\\b]', ''], ['\\0', ''], ['\\8', '']]) {
    call('jsre.test', 'jsre.test', [source, flags, STRS]);
  }

  // json-schema
  const ST = (props) => obj(props);
  const V = ['', 'abc', 0, 1, 1.5, -2, num('NaN'), true, null, U, obj({}), arr([]), arr([1, 'a']), sym('s'), big(1)];
  const TYPES = ['string', 'number', 'integer', 'boolean', 'object', 'array', 'null', 'any', 'date', 'undefined', 'function', 'bigint', 'nope',
    arr(['string', 'number']), arr([]), arr(['null', obj({ type: 'number', minimum: 1 })]), obj({ type: 'string' }), obj({ type: obj({ type: 'number' }) })];
  for (const t of TYPES) for (const v of V) call('jsonSchema', 'jsonSchema', [v, ST({ type: t })]);
  for (const [n, schema, values] of [
    ['required', ST({ required: true }), [U, 1]],
    ['properties', ST({ type: 'object', properties: ST({ a: ST({ type: 'number' }), b: ST({ required: true }), c: ST({ type: 'string', default: 'dflt' }) }) }),
      [obj({}), obj({ a: 'x' }), obj({ a: 1, b: 2 }), obj({ a: 1, b: 2, c: 3, d: 4 }), 'str', arr([1]), null, 5, obj({ __proto__x: 1 })]],
    ['additionalProperties false', ST({ properties: ST({ a: ST({}) }), additionalProperties: false }),
      [obj({ a: 1 }), obj({ a: 1, b: 2, __c: 3, _d: 4 }), obj({ toString: 1, constructor: 2 })]],
    ['additionalProperties schema', ST({ properties: ST({ a: ST({}) }), additionalProperties: ST({ type: 'number' }) }),
      [obj({ a: 'x', b: 2, c: 'y' }), obj({})]],
    ['additionalProperties only', ST({ additionalProperties: ST({ type: 'string' }) }), [obj({ a: 'x', b: 2 }), arr(['x', 1]), 'str']],
    ['requires', ST({ properties: ST({ a: ST({ requires: 'b' }), b: ST({}) }) }), [obj({ a: 1 }), obj({ a: 1, b: 2 }), obj({ b: 1 })]],
    ['items', ST({ items: ST({ type: 'number' }), minItems: 2, maxItems: 3 }), [arr([]), arr([1, 'a']), arr([1, 2, 3, 4]), arr([1, 2])]],
    ['items tuple', ST({ items: arr([ST({ type: 'string' }), ST({ type: 'number' })]) }), [arr(['a', 1]), arr([1, 'a', true])]],
    ['pattern', ST({ pattern: '^[a-z]+$' }), ['abc', 'ABC', '', 5, 'a\nb']],
    ['pattern regexp', ST({ pattern: re('^a.c$', 's') }), ['abc', 'a\nc', 'xbc']],
    ['pattern regexp global', ST({ pattern: re('b', 'g') }), ['abc', 'xyz']],
    ['pattern number', ST({ pattern: 5 }), ['a5', 'abc']],
    ['pattern invalid', ST({ pattern: '(' }), ['abc', 1]],
    ['pattern dot', ST({ pattern: 'a.c' }), ['a\nc', 'abc']],
    ['lengths', ST({ maxLength: 3, minLength: 2 }), ['a', 'ab', 'abcd', 5, arr([1, 2, 3, 4])]],
    ['minimum maximum', ST({ minimum: 1, maximum: 3 }), [0, 1, 3, 4, '0', num('NaN')]],
    ['minimum string', ST({ minimum: 'b', maximum: 'd' }), ['a', 'c', 'e', 1]],
    ['enum', ST({ enum: arr([1, 'a', null, obj({})]) }), [1, 'a', null, 2, obj({}), U, '1', true, ' 1 ', 0, false, '']],
    ['enum loose', ST({ enum: arr([0, '']) }), [false, '0', '', 0, null, arr([])]],
    // disallow by a schema (an object type), after an error of the type: the errors so far are kept
    ['disallow object', ST({ type: 'number', disallow: obj({ maximum: 0 }) }), ['x', 5, -1]],
    ['disallow object union', ST({ type: 'number', disallow: arr(['boolean', obj({ minimum: 3 })]) }), ['x', 5, 1, true]],
    ['maxDecimal exact', ST({ maxDecimal: 2 }), [1.25, '0.12', 0.125, 3]],
    ['enum string', ST({ enum: 'abc' }), ['a', 'x']],
    ['maxDecimal', ST({ maxDecimal: 2 }), [1.5, 1.234, 10, '1.999', 'x.12345', true, arr([1.234])]],
    ['maxDecimal odd', ST({ maxDecimal: num('NaN') }), [1.23456, 'a{NaN,}']],
    ['maxDecimal negative', ST({ maxDecimal: -5 }), [1.2]],
    ['disallow', ST({ disallow: 'string' }), ['a', 1]],
    ['disallow union', ST({ disallow: arr(['number', 'boolean']) }), [1, true, 'a']],
    ['extends', ST({ type: 'number', extends: ST({ minimum: 5 }) }), [1, 7, 'a']],
    ['readonly', ST({ readonly: true }), [1]],
    ['constructor schema', ctor('String'), ['a', 1]],
    ['constructor Date', ctor('Date'), [date(0), 'x']],
    ['constructor Array', ctor('Array'), [arr([]), 'x']],
    ['constructor Object', ctor('Object'), [obj({}), 1, host('h', [['a', 1]]), arr([]), map([]), date(0)]],
    // the global Object as a property's schema is the type "object" (it is one of primitiveConstructors), not instanceof
    ['property constructor Object', ST({ properties: ST({ a: ctor('Object') }) }),
      [obj({ a: host('h', [['x', 1]]) }), obj({ a: obj({}) }), obj({ a: arr([]) }), obj({ a: 1 }), obj({ a: map([]) })]],
    ['function schema', fnx({ id: 'F', name: 'Thing' }), [obj({})]],
    ['invalid schema', 5, [1]],
    ['invalid schema string', 'abc', [1]],
    ['invalid schema array', arr([1, 2]), [1]],
    ['property constructor', ST({ properties: ST({ a: ctor('Number'), b: ctor('Array'), c: fnx({ name: 'C' }), d: 'x', e: arr([1]) }) }),
      [obj({ a: 1, b: arr([]), c: 1, d: 1, e: 1 })]],
    ['$schema', ST({ properties: ST({ a: ST({}) }) }), [obj({ a: obj({ $schema: ST({ type: 'string' }) }) })]],
  ]) {
    for (const v of values) {
      call('jsonSchema ' + n, 'jsonSchema', [v, schema]);
      call('jsonSchema.checkPropertyChange ' + n, 'jsonSchema.checkPropertyChange', [v, schema, 'prop']);
    }
  }
  call('jsonSchema instance $schema', 'jsonSchema', [obj({ $schema: ST({ type: 'object', properties: ST({ a: ST({ type: 'number' }) }) }), a: 'x' })]);
  call('jsonSchema no schema', 'jsonSchema', [5]);
  call('jsonSchema.checkPropertyChange no property', 'jsonSchema.checkPropertyChange', [1, ST({ readonly: true, type: 'string' })]);
  for (const opts of [U, null, obj({}), obj({ changing: 'p' }), obj({ filter: true }), obj({ existingOnly: true }),
    obj({ coerce: fnx({ id: 'co', op: 'args' }) }), obj({ coerce: fnx({ id: 'co', rets: ['coerced'] }), filter: 1 })]) {
    call('jsonSchema._validate', 'jsonSchema._validate',
      [obj({ a: 1, x: 2, arr: arr([1, 2]) }, { id: 'inst' }), ST({ properties: ST({ a: ST({ type: 'string' }), b: ST({ default: 'B' }),
        arr: ST({ items: ST({ type: 'number' }) }) }), additionalProperties: false }), opts]);
  }
  call('jsonSchema._validate coerce additional', 'jsonSchema._validate',
    [obj({ a: 1 }, { id: 'inst' }), ST({ additionalProperties: ST({ type: 'string' }) }), obj({ coerce: fnx({ id: 'co', rets: ['s'] }) })]);
  call('jsonSchema._validate coerce primitive', 'jsonSchema._validate',
    ['str', ST({ properties: ST({ a: ST({}) }) }), obj({ coerce: fnx({ id: 'co' }) })]);
  call('jsonSchema._validate default on a primitive', 'jsonSchema._validate', [5, ST({ properties: ST({ length: ST({ default: 3 }) }) })]);
  call('jsonSchema._validate host schema', 'jsonSchema._validate',
    [obj({ a: 1 }), host('hs', [['type', 'object'], ['properties', U], ['additionalProperties', U], ['pattern', U], ['maxLength', U],
      ['minLength', U], ['minimum', U], ['maximum', U], ['enum', U], ['maxDecimal', U], ['disallow', U], ['extends', U], ['readonly', U], ['required', U], ['name', U]])]);
  call('jsonSchema host instance', 'jsonSchema', [host('hi', [['$schema', U], ['x', 1]]), ST({ type: 'object', properties: ST({ a: ST({}) }) })]);
  call('jsonSchema host maxDecimal', 'jsonSchema', [host('hi', [['$schema', U]]), ST({ maxDecimal: 1 })]);
  call('jsonSchema symbol message', 'jsonSchema', [sym('s'), ST({ type: 'string' })]);
  call('jsonSchema BigInt integer', 'jsonSchema', [big(2), ST({ type: 'integer' })]);
  for (const r of [obj({ valid: true, errors: arr([]) }), obj({ valid: false, errors: arr([obj({ property: 'a', message: 'm' }), obj({ property: '', message: 'n' })]) }),
    obj({ valid: false, errors: arr([null]) }), obj({ valid: false, errors: 'x' }), obj({ valid: 0, errors: arr([]) }), null]) {
    call('jsonSchema.mustBeValid', 'jsonSchema.mustBeValid', [r]);
  }
  call('jsonSchema.mustBeValid of a validation with null', 'jsonSchema.mustBeValidOf',
    [obj({ a: obj({ $schema: ST({}) }) }), ST({ properties: ST({ a: ST({}) }) })]);
  programs.push({ name: 'jsonSchema Integer', pkg: 'jsonSchema', ops: [['call', 'Integer', [], 'I'], ['call', 'validate', [1.5, ref('I')]],
    ['call', 'validate', [2, ref('I')]], ['set', 'I', 'type', 'string'], ['call', 'validate', [2, ref('I')]], ['set', 'I', 'type', 'integer']] });

  // lib/links.js
  const schemaL = (id) => obj({ links: arr([obj({ rel: 'self', href: '/item/{id}' }), obj({ rel: 'list', href: '/t/{ids}/{a%20b}' }),
    obj({ rel: 'odd', href: '{x}{y}{' }), obj({ rel: 'bad', href: '/{%E0%A4%A}' }), obj({ rel: 'none', href: '' }), obj({ rel: 'num', href: 5 })]) }, { id });
  for (const rel of ['self', 'list', 'odd', 'bad', 'none', 'missing', 'num', 'constructor', '__proto__']) {
    calls.push({ name: 'links.getLink ' + rel, fn: 'links.getLink', vals: [schemaL('s')],
      args: [rel, obj({ id: 7, ids: arr([4, 5, 8]), 'a b': 'space', x: U, y: obj({}) }), ref('s')] });
  }
  for (const schema of [obj({}), obj({ links: 'x' }), obj({ links: arr([]) }), obj({ __linkTemplates: obj({ self: '{a}' }) }), 'str', null, U,
    obj({ links: arr([null]) })]) {
    call('links.getLink schema', 'links.getLink', ['self', obj({ a: 1 }), schema]);
  }
  for (const t of ['', '{a}', '{}', '{{a}}', 'x{a}y{b}z', '{a', 'a}', '{é}', '{%C3%A9}', '{%}', '{😀}', '{a}{a}']) {
    call('links.substitute', 'links.substitute', [t, obj({ a: arr([1, 2]), b: null, 'é': 'e', '': 'empty', '😀': 'smile' })]);
  }
  for (const t of [5, null, U, arr(['{a}'])]) call('links.substitute template', 'links.substitute', [t, obj({})]);
  call('links.substitute instance null', 'links.substitute', ['{a}', null]);
  call('links.substitute symbol', 'links.substitute', ['{a}', obj({ a: sym('s') })]);
  programs.push({ name: 'links cacheLinks', pkg: 'links', vals: [obj({ links: arr([obj({ rel: 'r', href: 'one' })]) }, { id: 's' })], ops: [
    ['call', 'getLink', ['r', obj({}), ref('s')]],
    ['get', 's', '__linkTemplates'],
    ['set', 's', 'links', arr([obj({ rel: 'r', href: 'two' })])],
    ['call', 'getLink', ['r', obj({}), ref('s')]],
    ['call', 'setCacheLinks', [false]],
    ['call', 'getLink', ['r', obj({}), obj({ links: arr([obj({ rel: 'r', href: 'three' })]) }, { id: 't' })]],
    ['get', 't', '__linkTemplates'],
    ['call', 'setCacheLinks', [true]],
  ] });
}

// ---- cases that never return, each run in a child process of its own ------------------------------------------------

const hangs = [];
hangs.push({ name: 'fde.es6 two DataViews', fn: 'fde.es6', args: [view('DataView', ab([1])), view('DataView', ab([1]))] });
hangs.push({ name: 'fde.es6react two DataViews', fn: 'fde.es6react', args: [view('DataView', ab([1, 2]), 1), view('DataView', ab([3]))] });
hangs.push({ name: 'fde.es6 a DataView in an array', fn: 'fde.es6', args: [arr([view('DataView', ab([]))]), arr([view('DataView', ab([]))])] });
hangs.push({ name: 'naturalCompare alphabet ba: ab and a', fn: 'naturalCompare.alphabet', args: ['ba', 'ab', 'a'] });
hangs.push({ name: 'naturalCompare alphabet null', fn: 'naturalCompare.alphabet', args: [null, 'a', 'b'] });
hangs.push({ name: 'naturalCompare alphabet empty', fn: 'naturalCompare.alphabet', args: ['', 'x', 'y'] });
hangs.push({ name: 'naturalCompare alphabet zero', fn: 'naturalCompare.alphabet', args: [0, 'x', 'y'] });
hangs.push({ name: 'fde.es6 two DataViews that differ', fn: 'fde.es6', args: [view('DataView', ab([1])), view('DataView', ab([2]))] });

// ---- @emotion/memoize -------------------------------------------------------------------------------------------------

programs.push({ name: 'memoize upper', pkg: 'emotionMemoize', vals: [fnx({ id: 'f', op: 'upper' })], ops: [
  ['call', 'memoize', [ref('f')], 'm'],
  ['apply', 'm', U, ['a']],
  ['apply', 'm', U, ['a']],
  ['apply', 'm', U, ['b']],
  ['apply', 'm', U, [1]],
  ['apply', 'm', U, ['1']],
  ['apply', 'm', U, [true]],
  ['apply', 'm', U, ['true']],
  ['apply', 'm', U, [obj({})]],
  ['apply', 'm', U, ['[object Object]']],
  ['apply', 'm', U, [arr([1, 2])]],
  ['apply', 'm', U, ['1,2']],
  ['apply', 'm', U, []],
  ['apply', 'm', U, ['undefined']],
  ['apply', 'm', U, [null]],
  ['apply', 'm', U, ['__proto__']],
  ['apply', 'm', U, ['__proto__']],
  ['apply', 'm', U, ['constructor']],
  ['apply', 'm', U, ['toString']],
  ['apply', 'm', U, [big(5)]],
  ['apply', 'm', U, ['5']],
  ['apply', 'm', U, [num('-0')]],
  ['apply', 'm', U, ['0']],
  ['apply', 'm', obj({ this: 1 }), ['a']],
  ['get', 'm', 'length'],
  ['get', 'm', 'name'],
] });
programs.push({ name: 'memoize symbols', pkg: 'emotionMemoize', vals: [fnx({ id: 'f', rets: [1, 2, 3, 4] }),
  symx('s', { id: 's' }), symx('s', { id: 't' })], ops: [
  ['call', 'memoize', [ref('f')], 'm'],
  ['apply', 'm', U, [ref('s')]],
  ['apply', 'm', U, [ref('s')]],
  ['apply', 'm', U, [ref('t')]],
  ['apply', 'm', U, ['Symbol(s)']],
  ['apply', 'm', U, [ref('t')]],
] });
programs.push({ name: 'memoize undefined results', pkg: 'emotionMemoize', vals: [fnx({ id: 'f', rets: [U, U, null, 0] })], ops: [
  ['call', 'memoize', [ref('f')], 'm'],
  ['apply', 'm', U, ['a']],
  ['apply', 'm', U, ['a']],
  ['apply', 'm', U, ['a']],
  ['apply', 'm', U, ['a']],
  ['apply', 'm', U, ['b']],
] });
programs.push({ name: 'memoize throws', pkg: 'emotionMemoize', vals: [fnx({ id: 'f', throw: 'boom' })], ops: [
  ['call', 'memoize', [ref('f')], 'm'],
  ['apply', 'm', U, ['a']],
  ['apply', 'm', U, ['a']],
] });
for (const f of [U, null, 1, 'f', obj({}), arr([])]) {
  programs.push({ name: 'memoize no function', pkg: 'emotionMemoize', ops: [
    ['call', 'memoize', [f], 'm'],
    ['apply', 'm', U, ['a']],
  ] });
}
programs.push({ name: 'memoize symbol to a string key', pkg: 'emotionMemoize', vals: [fnx({ id: 'f', op: 'arg0' })], ops: [
  ['call', 'memoize', [ref('f')], 'm'],
  ['apply', 'm', U, [sym('x')]],
] });
programs.push({ name: 'memoize recursive', pkg: 'emotionMemoize', vals: [fnx({ id: 'f', op: 'arg0', do: [['apply', 'm', U, ['inner']]] })], ops: [
  ['call', 'memoize', [ref('f')], 'm'],
] });

// ---- @emotion/utils (in the emotion rows) -----------------------------------------------------------------------------

{
  const reg = (props, id = 'reg') => obj(props, { id });
  call('emotion.getRegisteredStyles', 'emotion.getRegisteredStyles', [reg({ a: 'color:red', b: 'x' }), arr([], { id: 'rs' }), 'a b c']);
  for (const names of ['', ' ', 'a  b', 'c', 'a a', ' a', 'a ', 'c d', 'b', 'é a']) {
    call('emotion.getRegisteredStyles names', 'emotion.getRegisteredStyles', [reg({ a: 'color:red', b: 'x', '': 'empty' }), arr([1], { id: 'rs' }), names]);
  }
  call('emotion.getRegisteredStyles values', 'emotion.getRegisteredStyles',
    [reg({ a: 1, b: null, c: U, d: obj({}), e: arr([1, 2]), f: true, g: big(3) }), arr([], { id: 'rs' }), 'a b c d e f g h']);
  // empty names (two spaces, a space at either end) where '' is not registered: left out
  for (const names of ['a  b', ' c ', ' ', 'x  '])
    call('emotion.getRegisteredStyles empty names', 'emotion.getRegisteredStyles', [reg({ a: 'color:red' }), arr([], { id: 'rs' }), names]);
  call('emotion.getRegisteredStyles symbol', 'emotion.getRegisteredStyles', [reg({ a: sym('s') }), arr([], { id: 'rs' }), 'a']);
  call('emotion.getRegisteredStyles host', 'emotion.getRegisteredStyles',
    [host('h', [['a', 'x'], ['b', U]]), arr([], { id: 'rs' }), 'a b c']);
  call('emotion.getRegisteredStyles push host', 'emotion.getRegisteredStyles',
    [reg({ a: 'x' }), host('rs', [['push', fnx({ id: 'push', rets: [9] })]]), 'a b a']);
  call('emotion.getRegisteredStyles push object', 'emotion.getRegisteredStyles',
    [reg({ a: 'x' }), obj({ push: fnx({ id: 'push' }) }, { id: 'rs' }), 'a']);
  for (const rs of [U, null, obj({}), 1, 'x']) {
    call('emotion.getRegisteredStyles registeredStyles', 'emotion.getRegisteredStyles', [reg({ a: 'x' }), rs, 'a']);
    call('emotion.getRegisteredStyles registeredStyles unused', 'emotion.getRegisteredStyles', [reg({ a: 'x' }), rs, 'b']);
  }
  for (const r of [U, null, 1, 'abc', arr(['x'])]) {
    call('emotion.getRegisteredStyles registered', 'emotion.getRegisteredStyles', [r, arr([], { id: 'rs' }), 'a 0 length']);
  }
  for (const v of VALUES.filter(v => typeof v !== 'string')) {
    call('emotion.getRegisteredStyles classNames', 'emotion.getRegisteredStyles', [reg({}), arr([], { id: 'rs' }), v]);
  }

  // the cache and the serialized styles; insert logs its calls (with this) and gives rets
  const cache = (extra = {}, rets = ['ssr;']) => obj(Object.assign({
    key: 'css', registered: obj({}, { id: 'registered' }), inserted: obj({}, { id: 'inserted' }),
    sheet: obj({ sheet: 1 }), insert: fnx({ id: 'insert', rets }) }, extra), { id: 'cache' });
  const ser = (name, styles, next) => objp([['name', name], ['styles', styles], ...(next ? [['next', next]] : [])]);
  for (const fn of ['emotion.registerStyles', 'emotion.insertStyles']) {
    for (const tag of [false, true, U, 0, null, 'false']) {
      call(fn + ' tag', fn, [cache(), ser('abc', 'color:red'), tag]);
      call(fn + ' tag compat', fn, [cache({ compat: true }), ser('abc', 'color:red'), tag]);
      call(fn + ' tag compat false', fn, [cache({ compat: false }), ser('abc', 'color:red'), tag]);
    }
    call(fn + ' registered already', fn, [cache({ registered: obj({ 'css-abc': 'old' }, { id: 'registered' }) }), ser('abc', 'color:red'), false]);
    call(fn + ' registered null', fn, [cache({ registered: null }), ser('abc', 'color:red'), false]);
    call(fn + ' registered a string', fn, [cache({ registered: 'str' }), ser('abc', 'color:red'), false]);
    call(fn + ' registered a number', fn, [cache({ registered: 7 }), ser('abc', 'color:red'), false]);
    call(fn + ' registered a host', fn, [cache({ registered: hostx('registered', []) }), ser('abc', 'color:red'), false]);
    call(fn + ' host cache', fn, [hostx('cache', [['key', 'css'], ['registered', hostx('registered', [['css-x', U]])],
      ['inserted', hostx('inserted', [])], ['sheet', 's'], ['insert', fnx({ id: 'insert', rets: ['a', U, 'c'] })],
      ['compat', true]]), ser('x', 'y', ser('n1', 's1', ser('n2', 's2'))), true]);
    call(fn + ' host serialized', fn, [cache(), hostx('ser', [['name', 'q'], ['styles', 's'], ['next', U]]), false]);
    for (const c of [U, null, 1, obj({}), obj({ key: 'k' })]) call(fn + ' cache', fn, [c, ser('a', 'b'), false]);
    call(fn + ' serialized null', fn, [cache(), null, false]);
    call(fn + ' key and name of other kinds', fn, [cache({ key: 1 }), ser(null, 2), false]);
    call(fn + ' key a symbol', fn, [cache({ key: sym('k') }), ser('a', 'b'), false]);
  }
  call('emotion.insertStyles chain', 'emotion.insertStyles', [cache({}, ['one;', U, 3]),
    ser('a', 's0', ser('b', 's1', ser('c', 's2', ser('d', 's3')))), true]);
  call('emotion.insertStyles chain compat', 'emotion.insertStyles', [cache({ compat: true }, ['one;', 'two;']),
    ser('a', 's0', ser('b', 's1')), true]);
  call('emotion.insertStyles no styles', 'emotion.insertStyles', [cache({}, [U]), ser('a', 's0', ser('b', 's1')), false]);
  call('emotion.insertStyles empty styles', 'emotion.insertStyles', [cache({}, ['', '']), ser('a', 's0', ser('b', 's1')), false]);
  call('emotion.insertStyles styles of other kinds', 'emotion.insertStyles', [cache({}, [1, null, obj({}), true]),
    ser('a', 's0', ser('b', 's1', ser('c', 's2', ser('d', 's3')))), false]);
  call('emotion.insertStyles inserted already', 'emotion.insertStyles', [cache({ inserted: obj({ abc: true }) }), ser('abc', 'x'), false]);
  call('emotion.insertStyles inserted falsy', 'emotion.insertStyles', [cache({ inserted: obj({ abc: false }) }), ser('abc', 'x'), false]);
  call('emotion.insertStyles insert not a function', 'emotion.insertStyles', [cache({ insert: 5 }), ser('abc', 'x'), false]);
  call('emotion.insertStyles insert throws', 'emotion.insertStyles', [cache({ insert: fnx({ id: 'insert', throw: 'no' }) }), ser('abc', 'x'), false]);
  call('emotion.insertStyles next null', 'emotion.insertStyles', [cache(), ser('a', 's0', null), false]);
  call('emotion.insertStyles symbol styles', 'emotion.insertStyles', [cache({}, [sym('s')]), ser('a', 's0'), false]);
}

// ---- cases of the review (2026-12-10) ---------------------------------------------------------------------------------

{
  // sisteransi: a count that V8's RangeError writes as an object ("[object Array]"), not by the string that made it a
  // number
  for (const fn of ['cursor.nextLine', 'scroll.up', 'erase.down']) {
    for (const v of [arr([-1]), arr(['-3']), arr([num('Infinity')]), arr([arr([-2])]), view('Int8Array', ab([255])), '-Infinity', ' -7 ', -1.5]) {
      call(fn + ' count the error writes', fn, [v]);
    }
  }

  // JSON.stringify: a space between 0 and 1 is a gap of no spaces in V8 (line breaks and ": ", no indentation)
  for (const s of [0.9, 0.5, 5e-324, 0.999999, 1e-7, 1, 1.5]) {
    call('JSON.stringify space below 1', 'JSON.stringify', [NESTED, U, s]);
    call('JSON.stringify space below 1 array', 'JSON.stringify', [arr([1, arr([2]), arr([]), obj({})]), null, s]);
    call('jsonStringifySafe space below 1', 'jsonStringifySafe', [NESTED, null, s]);
    call('fastSafeStringify space below 1', 'fastSafeStringify', [NESTED, U, s]);
    call('fastSafeStringify.stable space below 1', 'fastSafeStringify.stable', [NESTED, U, s]);
  }
  call('JSON.stringify replacer names an own __proto__', 'JSON.stringify',
    [objp([['__proto__', 5], ['x', 3], ['y', arr([objp([['__proto__', 'own'], ['x', 4]], { own: true })])]], { own: true }), arr(['__proto__', 'y', 'x'])]);

  // uint8array-extras: atob's two errors (one character more than whole groups of four, whatever padding follows it,
  // is "not correctly encoded"; the package pads by the length with the whitespace), on every string of up to three
  // of these characters and on longer ones
  const all = (alphabet, length, prefix, f) => {
    if (length === 0) { f(prefix); return; }
    for (const c of alphabet) all(alphabet, length - 1, prefix + c, f);
  };
  for (let length = 1; length <= 3; length++) {
    all(['A', '/', '=', ' ', '\n', '-', 'é'], length, '', s => call('u8x.base64ToUint8Array short ' + JSON.stringify(s), 'u8x.base64ToUint8Array', [s]));
  }
  for (const s of ['AAAAA=', 'AAAAA==', 'AAAAA ==', 'AAAAA  =', 'AAAAA===', 'A=\n\n', 'A  =', 'AAAAAA=', 'AAAAAA==', 'AAAAAAA=', 'AAAAAAA==', 'AAAAAAAA=',
    'AAAA=', 'AAAA==', 'A ', 'A\u000b==', 'AAAAAĀ', 'AAAAA=A', 'AAAAA==A', 'A = =', 'AAAAAAAAA', 'AAAAAAAAA  =', 'A\t\r\f=']) {
    call('u8x.base64ToUint8Array padding ' + JSON.stringify(s), 'u8x.base64ToUint8Array', [s]);
    call('u8x.base64ToString padding ' + JSON.stringify(s), 'u8x.base64ToString', [s]);
  }

  // uint8array-extras: utf-16, a lead surrogate as the last whole unit with an odd byte after it (one U+FFFD)
  for (const b of [[0x00, 0xD8, 0x41], [0xD8, 0x00, 0x41], [0x3D, 0xD8, 0x00], [0xD8, 0x3D, 0x00], [0x41, 0x00, 0x00, 0xD8, 0x41], [0x00, 0x41, 0xD8, 0x00, 0x41],
    [0x00, 0xD8, 0x00, 0xD8, 0x41], [0xD8, 0x00, 0xD8, 0x00, 0x41], [0x00, 0xDC, 0x41], [0xDC, 0x00, 0x41], [0x3D, 0xD8, 0x00, 0xDE, 0x41], [0xD8, 0x3D, 0xDE, 0x00, 0x41],
    [0xFF, 0xFE, 0x00, 0xD8, 0x41], [0xFE, 0xFF, 0xD8, 0x00, 0x41], [0x41], [0xFF, 0xDB, 0xFF], [0xDB, 0xFF, 0xFF], [0x00, 0xD8], [0xD8, 0x00]]) {
    for (const enc of ['utf-16le', 'utf-16be']) call('u8x.uint8ArrayToString utf-16 ends', 'u8x.uint8ArrayToString', [u8(b), enc]);
  }

  // uint8array-extras: every label Node v25.9.0's TextDecoder knows, with its encoding (the table of its own
  // lib/internal/encoding.js, the WHATWG Encoding Standard's); what new TextDecoder(label).encoding is for each, and
  // for labels in other cases, with whitespace, and unknown; and the decoders of the labels this batch decodes
  const LABELS = [
    ['unicode-1-1-utf-8', 'utf-8'], ['unicode11utf8', 'utf-8'], ['unicode20utf8', 'utf-8'], ['utf8', 'utf-8'],
    ['utf-8', 'utf-8'], ['x-unicode20utf8', 'utf-8'], ['866', 'ibm866'], ['cp866', 'ibm866'], ['csibm866', 'ibm866'],
    ['ibm866', 'ibm866'], ['csisolatin2', 'iso-8859-2'], ['iso-8859-2', 'iso-8859-2'], ['iso-ir-101', 'iso-8859-2'],
    ['iso8859-2', 'iso-8859-2'], ['iso88592', 'iso-8859-2'], ['iso_8859-2', 'iso-8859-2'],
    ['iso_8859-2:1987', 'iso-8859-2'], ['l2', 'iso-8859-2'], ['latin2', 'iso-8859-2'], ['csisolatin3', 'iso-8859-3'],
    ['iso-8859-3', 'iso-8859-3'], ['iso-ir-109', 'iso-8859-3'], ['iso8859-3', 'iso-8859-3'],
    ['iso88593', 'iso-8859-3'], ['iso_8859-3', 'iso-8859-3'], ['iso_8859-3:1988', 'iso-8859-3'],
    ['l3', 'iso-8859-3'], ['latin3', 'iso-8859-3'], ['csisolatin4', 'iso-8859-4'], ['iso-8859-4', 'iso-8859-4'],
    ['iso-ir-110', 'iso-8859-4'], ['iso8859-4', 'iso-8859-4'], ['iso88594', 'iso-8859-4'],
    ['iso_8859-4', 'iso-8859-4'], ['iso_8859-4:1988', 'iso-8859-4'], ['l4', 'iso-8859-4'], ['latin4', 'iso-8859-4'],
    ['csisolatincyrillic', 'iso-8859-5'], ['cyrillic', 'iso-8859-5'], ['iso-8859-5', 'iso-8859-5'],
    ['iso-ir-144', 'iso-8859-5'], ['iso8859-5', 'iso-8859-5'], ['iso88595', 'iso-8859-5'],
    ['iso_8859-5', 'iso-8859-5'], ['iso_8859-5:1988', 'iso-8859-5'], ['arabic', 'iso-8859-6'],
    ['asmo-708', 'iso-8859-6'], ['csiso88596e', 'iso-8859-6'], ['csiso88596i', 'iso-8859-6'],
    ['csisolatinarabic', 'iso-8859-6'], ['ecma-114', 'iso-8859-6'], ['iso-8859-6', 'iso-8859-6'],
    ['iso-8859-6-e', 'iso-8859-6'], ['iso-8859-6-i', 'iso-8859-6'], ['iso-ir-127', 'iso-8859-6'],
    ['iso8859-6', 'iso-8859-6'], ['iso88596', 'iso-8859-6'], ['iso_8859-6', 'iso-8859-6'],
    ['iso_8859-6:1987', 'iso-8859-6'], ['csisolatingreek', 'iso-8859-7'], ['ecma-118', 'iso-8859-7'],
    ['elot_928', 'iso-8859-7'], ['greek', 'iso-8859-7'], ['greek8', 'iso-8859-7'], ['iso-8859-7', 'iso-8859-7'],
    ['iso-ir-126', 'iso-8859-7'], ['iso8859-7', 'iso-8859-7'], ['iso88597', 'iso-8859-7'],
    ['iso_8859-7', 'iso-8859-7'], ['iso_8859-7:1987', 'iso-8859-7'], ['sun_eu_greek', 'iso-8859-7'],
    ['csiso88598e', 'iso-8859-8'], ['csisolatinhebrew', 'iso-8859-8'], ['hebrew', 'iso-8859-8'],
    ['iso-8859-8', 'iso-8859-8'], ['iso-8859-8-e', 'iso-8859-8'], ['iso-ir-138', 'iso-8859-8'],
    ['iso8859-8', 'iso-8859-8'], ['iso88598', 'iso-8859-8'], ['iso_8859-8', 'iso-8859-8'],
    ['iso_8859-8:1988', 'iso-8859-8'], ['visual', 'iso-8859-8'], ['csiso88598i', 'iso-8859-8-i'],
    ['iso-8859-8-i', 'iso-8859-8-i'], ['logical', 'iso-8859-8-i'], ['csisolatin6', 'iso-8859-10'],
    ['iso-8859-10', 'iso-8859-10'], ['iso-ir-157', 'iso-8859-10'], ['iso8859-10', 'iso-8859-10'],
    ['iso885910', 'iso-8859-10'], ['l6', 'iso-8859-10'], ['latin6', 'iso-8859-10'], ['iso-8859-13', 'iso-8859-13'],
    ['iso8859-13', 'iso-8859-13'], ['iso885913', 'iso-8859-13'], ['iso-8859-14', 'iso-8859-14'],
    ['iso8859-14', 'iso-8859-14'], ['iso885914', 'iso-8859-14'], ['csisolatin9', 'iso-8859-15'],
    ['iso-8859-15', 'iso-8859-15'], ['iso8859-15', 'iso-8859-15'], ['iso885915', 'iso-8859-15'],
    ['iso_8859-15', 'iso-8859-15'], ['l9', 'iso-8859-15'], ['iso-8859-16', 'iso-8859-16'], ['cskoi8r', 'koi8-r'],
    ['koi', 'koi8-r'], ['koi8', 'koi8-r'], ['koi8-r', 'koi8-r'], ['koi8_r', 'koi8-r'], ['koi8-ru', 'koi8-u'],
    ['koi8-u', 'koi8-u'], ['csmacintosh', 'macintosh'], ['mac', 'macintosh'], ['macintosh', 'macintosh'],
    ['x-mac-roman', 'macintosh'], ['dos-874', 'windows-874'], ['iso-8859-11', 'windows-874'],
    ['iso8859-11', 'windows-874'], ['iso885911', 'windows-874'], ['tis-620', 'windows-874'],
    ['windows-874', 'windows-874'], ['cp1250', 'windows-1250'], ['windows-1250', 'windows-1250'],
    ['x-cp1250', 'windows-1250'], ['cp1251', 'windows-1251'], ['windows-1251', 'windows-1251'],
    ['x-cp1251', 'windows-1251'], ['ansi_x3.4-1968', 'windows-1252'], ['ascii', 'windows-1252'],
    ['cp1252', 'windows-1252'], ['cp819', 'windows-1252'], ['csisolatin1', 'windows-1252'],
    ['ibm819', 'windows-1252'], ['iso-8859-1', 'windows-1252'], ['iso-ir-100', 'windows-1252'],
    ['iso8859-1', 'windows-1252'], ['iso88591', 'windows-1252'], ['iso_8859-1', 'windows-1252'],
    ['iso_8859-1:1987', 'windows-1252'], ['l1', 'windows-1252'], ['latin1', 'windows-1252'],
    ['us-ascii', 'windows-1252'], ['windows-1252', 'windows-1252'], ['x-cp1252', 'windows-1252'],
    ['cp1253', 'windows-1253'], ['windows-1253', 'windows-1253'], ['x-cp1253', 'windows-1253'],
    ['cp1254', 'windows-1254'], ['csisolatin5', 'windows-1254'], ['iso-8859-9', 'windows-1254'],
    ['iso-ir-148', 'windows-1254'], ['iso8859-9', 'windows-1254'], ['iso88599', 'windows-1254'],
    ['iso_8859-9', 'windows-1254'], ['iso_8859-9:1989', 'windows-1254'], ['l5', 'windows-1254'],
    ['latin5', 'windows-1254'], ['windows-1254', 'windows-1254'], ['x-cp1254', 'windows-1254'],
    ['cp1255', 'windows-1255'], ['windows-1255', 'windows-1255'], ['x-cp1255', 'windows-1255'],
    ['cp1256', 'windows-1256'], ['windows-1256', 'windows-1256'], ['x-cp1256', 'windows-1256'],
    ['cp1257', 'windows-1257'], ['windows-1257', 'windows-1257'], ['x-cp1257', 'windows-1257'],
    ['cp1258', 'windows-1258'], ['windows-1258', 'windows-1258'], ['x-cp1258', 'windows-1258'],
    ['x-mac-cyrillic', 'x-mac-cyrillic'], ['x-mac-ukrainian', 'x-mac-cyrillic'], ['chinese', 'gbk'],
    ['csgb2312', 'gbk'], ['csiso58gb231280', 'gbk'], ['gb2312', 'gbk'], ['gb_2312', 'gbk'], ['gb_2312-80', 'gbk'],
    ['gbk', 'gbk'], ['iso-ir-58', 'gbk'], ['x-gbk', 'gbk'], ['gb18030', 'gb18030'], ['big5', 'big5'],
    ['big5-hkscs', 'big5'], ['cn-big5', 'big5'], ['csbig5', 'big5'], ['x-x-big5', 'big5'],
    ['cseucpkdfmtjapanese', 'euc-jp'], ['euc-jp', 'euc-jp'], ['x-euc-jp', 'euc-jp'], ['csiso2022jp', 'iso-2022-jp'],
    ['iso-2022-jp', 'iso-2022-jp'], ['csshiftjis', 'shift_jis'], ['ms932', 'shift_jis'], ['ms_kanji', 'shift_jis'],
    ['shift-jis', 'shift_jis'], ['shift_jis', 'shift_jis'], ['sjis', 'shift_jis'], ['windows-31j', 'shift_jis'],
    ['x-sjis', 'shift_jis'], ['cseuckr', 'euc-kr'], ['csksc56011987', 'euc-kr'], ['euc-kr', 'euc-kr'],
    ['iso-ir-149', 'euc-kr'], ['korean', 'euc-kr'], ['ks_c_5601-1987', 'euc-kr'], ['ks_c_5601-1989', 'euc-kr'],
    ['ksc5601', 'euc-kr'], ['ksc_5601', 'euc-kr'], ['windows-949', 'euc-kr'], ['csiso2022kr', 'replacement'],
    ['hz-gb-2312', 'replacement'], ['iso-2022-cn', 'replacement'], ['iso-2022-cn-ext', 'replacement'],
    ['iso-2022-kr', 'replacement'], ['replacement', 'replacement'], ['unicodefffe', 'utf-16be'],
    ['utf-16be', 'utf-16be'], ['csunicode', 'utf-16le'], ['iso-10646-ucs-2', 'utf-16le'], ['ucs-2', 'utf-16le'],
    ['unicode', 'utf-16le'], ['unicodefeff', 'utf-16le'], ['utf-16le', 'utf-16le'], ['utf-16', 'utf-16le'],
    ['x-user-defined', 'x-user-defined'],
  ];
  const MODELLED = ['utf-8', 'utf-16le', 'utf-16be', 'windows-1252', 'replacement'];
  for (const [label, encoding] of LABELS) {
    call('TextDecoder.encoding ' + label, 'TextDecoder.encoding', [label]);
    if (MODELLED.includes(encoding)) call('u8x.uint8ArrayToString label ' + label, 'u8x.uint8ArrayToString', [u8([0xE9, 0x41, 0x80, 0x00]), label]);
  }
  for (const label of ['L2', ' l2\n', '\tLatin5\f\r', '\u000bl2', 'l2 ', 'İso-8859-1', 'İso-8859-1', 'Koi8-r', 'KOI8-R', 'nope', '', ' ', 'utf8 ', 'UTF-16', 'Utf-16BE',
    'replacement', ' ISO-2022-KR ', 'HZ-GB-2312', 'unicode', 'UNICODEFFFE', 'x-user-defined', 'X-SJIS', 'utf-7', 'utf-32', 'latin-1', 'iso-8859-12', 'binary', 'hex', 'ucs2', 'l 2',
    'iso_8859-1:1987', 'ISO_8859-1:1987 ', 'csisolatin1\n\n', ' utf-8', 'utf-8 ', 'utf-8', 'ſjis', 'SJIS', '﻿utf-8']) {
    call('TextDecoder.encoding of ' + JSON.stringify(label), 'TextDecoder.encoding', [label]);
  }
  for (const label of [' ISO-2022-KR ', 'replacement', 'HZ-GB-2312', ' Latin1 ', 'UTF-16', '\tUnicodeFFFE\n', 'utf-7']) {
    call('u8x.uint8ArrayToString label of ' + JSON.stringify(label), 'u8x.uint8ArrayToString', [u8([0x41, 0x00]), label]);
  }

  // json-schema: a constructor as a schema, with instances and other values of every kind (instanceof, which reads no
  // property: an object whose own constructor is the class is no instance, and a host is asked nothing)
  const INSTANCES = [re('a', 'g'), map([[1, 2]]), set([1]), err('e'), FN, fnx(), u8([1]), view('Int16Array', ab([1, 0])), view('Uint8Array', ab([1, 2, 3]), 1, 1), ab([1]),
    view('DataView', ab([1])), obj({}), arr([1]), date(0), 'str', 5, true, null, big(1), sym('s'), obj({ constructor: ctor('RegExp') }), obj({ constructor: ctor('Uint8Array') }),
    obj({ constructor: ctor('ArrayBuffer') }), obj({ constructor: ctor('Promise') }), obj({ constructor: ctor('Map') }), host('h', [['a', 1]])];
  for (const c of ['RegExp', 'Function', 'Map', 'Set', 'Error', 'Uint8Array', 'ArrayBuffer', 'Promise']) {
    INSTANCES.forEach((v, i) => {
      call(`jsonSchema instance of ${c} ${i}`, 'jsonSchema', [obj({ p: v }), obj({ properties: obj({ p: ctor(c) }) })]);
      if (i % 3 === 0) call(`jsonSchema item instance of ${c} ${i}`, 'jsonSchema', [arr([v]), obj({ items: ctor(c) })]);
      if (i % 3 === 1) call(`jsonSchema additional instance of ${c} ${i}`, 'jsonSchema', [obj({ q: v }), obj({ additionalProperties: ctor(c) })]);
    });
  }

  // @emotion/utils: registeredStyles.push is read before registered[className] is read the second time
  call('emotion.getRegisteredStyles hosts', 'emotion.getRegisteredStyles',
    [host('h', [['a', 'x'], ['b', 'y']]), host('rs', [['push', fnx({ id: 'push' })]]), 'a c b']);
  call('emotion.getRegisteredStyles host and no push', 'emotion.getRegisteredStyles', [host('h', [['a', 'x']]), null, 'a']);
  call('emotion.getRegisteredStyles host and a push that is no function', 'emotion.getRegisteredStyles', [host('h', [['a', sym('s')]]), obj({ push: 1 }), 'a']);
  // ---- cases that the review's mutations asked for ---------------------------------------------------------------------
  // natural-compare: equal numbers of several digits with more after them (the position past each number)
  for (const [a, b] of [['x10y', 'x10z'], ['x10z', 'x10y'], ['a12b', 'a12a'], ['a100', 'a100b'], ['v1.10.2', 'v1.10.10'], ['10a', '10b'], ['a10b20c', 'a10b20d'],
    ['a10b20d', 'a10b20c'], ['file123.txt', 'file123.png'], ['a123b45', 'a123b6'], ['12ab', '12'], ['a12', 'a12 '], ['x100y', 'x10y'], ['x12a', 'x12b3'], ['n20a9', 'n20a10']]) {
    call('naturalCompare numbers then more', 'naturalCompare', [a, b]);
  }
  // JSON.stringify: an element of a replacer array that is no string and no number names nothing (not the empty name)
  call('JSON.stringify replacer items of other kinds', 'JSON.stringify', [obj({ '': 1, a: 2, b: obj({ '': 3 }) }), arr([true, null, obj({}), 'a', U, 'b'])]);
  // uint8array-extras: utf-8 bytes at the bounds of each lead byte's second byte; windows-1252's every byte
  for (const b of [[0xE2, 0xA0, 0x80], [0xEF, 0xBF, 0xBD], [0xEE, 0xA0, 0x80], [0xE1, 0x80, 0x80], [0xE1, 0xBF, 0xBF], [0xED, 0x9F, 0xBF], [0xED, 0xA0, 0x80], [0xE0, 0x9F, 0xBF],
    [0xE0, 0xA0, 0x80], [0xF1, 0x80, 0x80, 0x80], [0xF3, 0x8F, 0xBF, 0xBF], [0xF3, 0xB0, 0x80, 0x80], [0xF0, 0xBF, 0xBF, 0xBF], [0xF0, 0x8F, 0xBF, 0xBF], [0xF0, 0x90, 0x80, 0x80],
    [0xF4, 0x8F, 0xBF, 0xBF], [0xF4, 0x90, 0x80, 0x80], [0xF5, 0x80, 0x80, 0x80], [0xC2, 0x80], [0xDF, 0xBF], [0xC1, 0xBF], [0xE2, 0x82, 0x41], [0xF1, 0x80, 0x41, 0x80]]) {
    call('u8x.uint8ArrayToString utf-8 bounds', 'u8x.uint8ArrayToString', [u8(b)]);
  }
  call('u8x.uint8ArrayToString windows-1252 every byte', 'u8x.uint8ArrayToString', [u8(Array.from({ length: 256 }, (_, i) => i)), 'windows-1252']);
  call('u8x.uint8ArrayToString utf-8 every ASCII byte', 'u8x.uint8ArrayToString', [u8(Array.from({ length: 128 }, (_, i) => i))]);
  // uint8array-extras: a total length that is no number, and an offset below 0 (an object that passes for a Uint8Array
  // with a negative length)
  for (const total of [num('NaN'), 'x', 1.9, '2', -0.5]) call('u8x.concatUint8Arrays total of another kind', 'u8x.concatUint8Arrays', [arr([u8([7])]), total]);
  call('u8x.concatUint8Arrays negative offset', 'u8x.concatUint8Arrays',
    [arr([obj({ constructor: ctor('Uint8Array'), length: -1 }), u8([1])]), 5]);
  for (const n of [5, 3, 6, 2]) {
    call('u8x.getUintBE of an object with its methods ' + n, 'u8x.getUintBE',
      [obj({ byteLength: n, getUint8: fnx({ id: 'g8', rets: [1] }), getUint16: fnx({ id: 'g16', rets: [2] }), getUint32: fnx({ id: 'g32', rets: [3] }) })]);
  }
  // @floating-ui/utils: a side that names a property of Object.prototype (the map of opposite sides is a plain object)
  for (const name of ['constructor', '__defineGetter__', '__defineSetter__', 'hasOwnProperty', '__lookupGetter__', '__lookupSetter__', 'isPrototypeOf', 'propertyIsEnumerable',
    'toString', 'valueOf', '__proto__', 'toLocaleString']) {
    call('fui.getOppositePlacement of ' + name, 'fui.getOppositePlacement', [name + '-start']);
    call('fui.getExpandedPlacements of ' + name, 'fui.getExpandedPlacements', [name]);
  }
  // @floating-ui/utils/dom: every word of the two expressions of isContainingBlock; a chain of frames that never ends
  for (const word of ['transform', 'translate', 'scale', 'rotate', 'perspective', 'filter']) call('fuidom.isContainingBlock will change ' + word, 'fuidom.isContainingBlock', [obj({ willChange: 'x ' + word })]);
  for (const word of ['paint', 'layout', 'strict', 'content', 'conten', 'size']) call('fuidom.isContainingBlock contain ' + word, 'fuidom.isContainingBlock', [obj({ contain: word + ' x' })]);
  calls.push({ name: 'fuidom.getOverflowAncestors frames without end', fn: 'fuidom.getOverflowAncestors', overflow: true,
    vals: [objp([['getComputedStyle', fnx({ rets: [obj({ overflow: 'visible' })] })], ['visualViewport', 0], ['parent', obj({})],
      ['frameElement', objp([['parentNode', obj({})], ['ownerDocument', objp([['defaultView', ref('win')],
        ['body', objp([['ownerDocument', objp([['defaultView', ref('win')]])]], { id: 'body' })]], { id: 'doc' })]])]], { id: 'win' })],
    args: [obj({ ownerDocument: ref('doc'), parentNode: obj({}) })] });
  // istanbul-lib-coverage: a statement with a count and no entry in the statement map; a summary with a BigInt total
  // (the percentage divides a number by it)
  const loc = (sl, sc, el, ec) => obj({ start: obj({ line: sl, column: sc }), end: obj({ line: el, column: ec }) });
  programs.push({ name: 'istanbul review: a statement the map lacks', pkg: 'istanbul', vals: [], ops: [
    ['call', 'createFileCoverage', [obj({ path: 'a.js', statementMap: obj({ 0: loc(1, 0, 1, 5) }), fnMap: obj({}), branchMap: obj({}), s: obj({ 0: 2, 7: 3 }), f: obj({}), b: obj({}) })], 'fc'],
    ['method', 'fc', 'getLineCoverage', []],
    ['method', 'fc', 'getUncoveredLines', []],
  ] });
  const part = total => obj({ total, covered: 2, skipped: 0, pct: 50 });
  programs.push({ name: 'istanbul review: a summary with a BigInt total', pkg: 'istanbul', vals: [], ops: [
    ['call', 'createCoverageSummary', [obj({ lines: part(big(4)), statements: part(4), functions: part(4), branches: part(4) })], 's'],
    ['method', 's', 'merge', [obj({ lines: part(big(4)), statements: part(4), functions: part(4), branches: part(4) })]],
    ['method', 's', 'toJSON', []],
  ] });
  // domhandler: attribs of other kinds copied by each build (a string by its units, an array by its indices)
  for (const attribs of ['ab', arr(['x', 'y']), 5, true, obj({ a: '1' }), 'é']) {
    for (const fn of ['domhandler.cloneNode', 'domhandler.cloneNodeImport']) {
      call(fn + ' attribs of another kind', fn, [objp([['type', 'tag'], ['name', 'p'], ['attribs', attribs]])]);
    }
  }

  // internal/jsre: forms that end early or need the count of groups (a quantifier's digits at the end of the pattern,
  // \c with more after it, \x and \u without their digits, a decimal escape after groups that capture nothing, a
  // word boundary with more after it)
  const RE_SUBJECTS = ['', 'a', 'aa', 'aaa', 'ab', 'b', 'a{2', 'a{2,', 'a{2,3', 'x{12', 'a{2}{', 'aa{', '{2', '\u0001B', '\u0001\u0002', '\u0002B', 'x4', 'xg', 'x', 'x4g', 'u004', 'u',
    'u00g0', 'a\u0001', 'a\u0002', 'ab c', 'xab', 'a b', 'A', 'A', 'Ab', '{', 'a{', '12', 'x12',
    '\u001a', '\u0019', '\u0010', '\u001f', '\u0000', '\u001b', '\\', 'c', '!', '9', '_', 'z', '-', ',', '+', '\\c', 'c@', '\\c@', '\\c[', 'cZ',
    '\u0000a', '8a', '\na', '\u0001a', '\u0007', 'ÿ', ' 0', ' 0', 'aab', 'c', 'abc', 'bbc', 'x', 'aax',
    '0', '9', ' ', '\n3', 'S4', 'ba', 'baa', '\n', 'a\nb', '\t', ' ', '﻿', ' ', '/', ':', '@', '[', '`', '{', 'é'];
  for (const source of ['a{2', 'a{2,', 'a{2,3', 'x{12', 'a{2}{', '{2', 'a{2,3}{', 'a{12', '\\cAB', '\\cA\\cB', '[\\cA-\\cC]B', '\\cA', '\\x4', '\\xg', '\\x', '\\x4g', '\\x41b', '\\u004',
    '\\u', '\\u00g0', '\\u0041b', '(?:a)\\1', '(?=a)a\\1', '(?!b)a\\1', '(?:a)(?:b)\\2', '(a)(?:b)\\2', '\\bab', 'a\\Bb', '\\b\\w+\\b c', 'x\\b', '\\Bb', 'a{1', 'a{1,2', '\\d{2', 'x\\d{1,',
    '\\cZ', '\\cz', '\\ca', '\\c@', '\\c[', '[\\c9]', '[\\c0]', '[\\c_]', '[\\c!]', '[\\c]', '[\\cA]', '[\\cZ]', '[a\\-z]', '[\\-a]', '[+\\--]', '[\\--a]',
    '\\0a', '\\8a', '\\12a', '\\1a', '\\00a', '\\07', '\\377', '\\400', '(a*)*', '(a*)*b', '(a|b*)*c', '(?:a?)*b', '(a*)+$', '(?:a*)*?b', '(a?){2,}x',
    'a*', 'ba*', '^a*$', 'a*?b', '[ab]*c', '.*', '^.*$', 'a+?', '^a+?$', 'a??b', 'a{2}?', '\\0123', '\\1234', '\\D', '^\\D$', '^\\d$', '\\S', '^\\S$', '\\W', '^\\W$', '^\\w$', '^\\s$']) {
    call('jsre.test ' + JSON.stringify(source), 'jsre.test', [source, '', arr(RE_SUBJECTS)]);
    call('jsre.test sticky ' + JSON.stringify(source), 'jsre.test', [source, 'y', arr(RE_SUBJECTS)]);
  }

  // internal/jsre: the review's expressions of every form of Annex B, on its strings (without the forms that are not
  // modelled: lookbehinds, named groups, modifiers, backreferences)
  const REVIEW_PATTERNS = ['a', '^a', 'a$', '^a$', 'a|b', 'a*', 'a+?', '(a)(b)?', '[a-c]', '[^a-c]', '\\d+', '\\w', '\\s', '\\b', '\\B', '.', 'a.c', '^$', '', 'a{2}', 'a{2,}', 'a{2,3}', 'a{,3}', 'a{', '{', '}', ']',
    '(?:a)', '(?=a)', '(?!a)', '(?<=a)b', '(?<!a)b', '(?<n>a)', '\\1', '(a)\\1', '\\2(a)', '\\0', '\\00', '\\012', '\\8', '\\x41', '\\x4', '\\u0041', '\\u004', '\\cA', '\\c', '\\ca', '[\\b]', '[\\d-x]', '[a-\\d]',
    '[z-a]', '(', ')', '[', 'a**', '?', '+', '*', 'a|*', '\\', '(?<a', '\\k<a>', '(?<a>x)\\k<a>', '\\/', '/', 'a\\-b', '[\\-]', '\\t\\n\\r\\f\\v', '\\p{L}', '\\P{L}', '\\u{41}', '\\d{2,}?x', '(a|ab)(c|bcd)(d*)',
    '^(?:a|b)+$', '(a*)*', '(a+)+b', '^[\\w.+-]+@\\w+\\.\\w{2,}$', '^\\d{3}-\\d{4}$', '[\\s\\S]', '[^]', '[]', '\\S+', 'é', '😀', '[😀]', '\\ud83d', '^.$', '\\.', 'A', '(?i)a', '$^', 'x*?y', '\\W', '\\D', 'a{0}', 'a{1,0}',
    'a{2147483648}', 'a{99999999999999999999}', '(?:)', '()', '(|a)', 'a||b', '[a-]', '[-a]', '[a-b-c]', '\\_', '\\e', '\\-', '\\ ', '^*', '$*', '\\b*', '(?=a)*', '(?!a)+', '(?<=a)*', 'a{1}{2}', 'a{1}?', 'a?*'];
  const REVIEW_SUBJECTS = ['', 'a', 'b', 'ab', 'abc', 'aa', 'aaa', 'aaab', 'A', '1', '12', '123-4567', 'a b', 'a\nb', '\n', ' ', 'x@y.zz', 'é', '😀', 'a.c', 'axc', '{', '}', ']', '-', '\\', '/', 'a-b', '\t\n\r\f\v', '\u0000',
    '\n1', '8', 'u0041', 'cA', '\u0001', 'x', 'xy', 'xxy', 'abcd', 'abbcd', 'a{', 'a{,3}', 'aa{2,}', '_', 'e', 'k<a>', 'xx', 'a*', '*'];
  const NOT_MODELLED = ['(?<=a)b', '(?<!a)b', '(?<n>a)', '(a)\\1', '(?<a', '(?<a>x)\\k<a>', '(?<=a)*', '(?i)a'];
  for (const source of REVIEW_PATTERNS.concat(['\\ug041', '\\u0g41', '\\u00g1', '\\u004g', '\\u00e9x', '\\xg1', '\\x4g'])) {
    if (NOT_MODELLED.includes(source)) continue;
    call('jsre.test of the review ' + JSON.stringify(source), 'jsre.test', [source, '', arr(REVIEW_SUBJECTS.concat(['ug041', 'u0g41', 'u00g1', 'u004g', 'éx', 'xg1', 'x4g']))]);
  }
  for (const [source, flags] of [['a.c', 's'], ['^.$', 's'], ['a', 'gy'], ['b', 'y'], ['a|b', 'dgsy'], ['x*?y', 'y'], ['(a|ab)(c|bcd)(d*)', 'g'], ['^$', 'y'], ['\\S+', 's']]) {
    call('jsre.test of the review ' + JSON.stringify(source) + ' ' + flags, 'jsre.test', [source, flags, arr(REVIEW_SUBJECTS)]);
  }

  // json-schema: a type that is falsy is no type
  for (const type of ['', 0, null, false, num('NaN')]) {
    call('jsonSchema falsy type', 'jsonSchema', [1, obj({ type })]);
    call('jsonSchema falsy type in a union', 'jsonSchema', ['s', obj({ type: arr(['number', type]) })]);
  }
  // json-schema: the own properties of a string and of an array that is checked as an object
  for (const instance of ['abc', arr([7, 8]), 5]) {
    call('jsonSchema own properties of a primitive', 'jsonSchema', [instance,
      obj({ properties: obj({ length: obj({ type: 'number' }), 0: obj({ type: 'string' }), 5: obj({ required: true }), x: obj({ required: true }) }) })]);
  }
  // cases that the tool's new mutations asked for: \c with a digit or an underscore outside a class (no control
  // character there), and an own length that is not what its schema asks
  for (const source of ['\\c9', '\\c_', '\\c0x', 'a\\c_b']) {
    call('jsre.test control escape of ' + JSON.stringify(source), 'jsre.test', [source, '', arr(['\\c9', '\u0019', '\\c_', '\u001f', '\\c0x', '\u0010x', 'a\\c_b', 'a\u001fb', 'c9', '9', '_'])]);
  }
  for (const instance of ['abc', arr([7, 8])]) {
    call('jsonSchema own length of another type', 'jsonSchema', [instance, obj({ properties: obj({ length: obj({ type: 'string' }) }) })]);
  }
}

// ---- output -----------------------------------------------------------------------------------------------------------

const rows = [
  { name: 'path posix', kind: 'path', sep: '/', fns: ['jestRegexUtil.', 'moduleDetails'] },
  { name: 'path win32', kind: 'path', sep: '\\', fns: ['jestRegexUtil.', 'moduleDetails'] },
  { name: 'emotion default', kind: 'emotion', fns: ['emotion.'], pkgs: ['emotionMemoize'] },
  { name: 'emotion document', kind: 'emotion', document: true, fns: ['emotion.'], pkgs: [] },
  { name: 'emotion production', kind: 'emotion', env: { NODE_ENV: 'production' }, fns: ['emotion.'], pkgs: ['emotionMemoize'] },
  { name: 'emotion browser', kind: 'emotion', conditions: ['browser'], fns: ['emotion.'], pkgs: ['emotionMemoize'] },
  { name: 'emotion edge-light', kind: 'emotion', conditions: ['edge-light'], fns: ['emotion.'], pkgs: [] },
  { name: 'emotion worker', kind: 'emotion', conditions: ['worker'], fns: ['emotion.'], pkgs: [] },
  { name: 'emotion workerd', kind: 'emotion', conditions: ['workerd'], fns: ['emotion.'], pkgs: [] },
  { name: 'emotion module', kind: 'emotion', conditions: ['module'], fns: ['emotion.'], pkgs: ['emotionMemoize'] },
];

calls.forEach((c, i) => {
  if (calls.findIndex(d => d.name === c.name) !== i) c.name += ' #' + i;
});

process.stdout.write(JSON.stringify({ calls, programs, rows, hangs }, null, 0)
  .replace(/\},\{"name"/g, '},\n{"name"') + '\n');
