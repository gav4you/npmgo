// Generates parity/small-utils-1/cases.json, the cases of parity/oracle_small_utils_1.cjs (the small-utils-1 batch:
// slash, picocolors, clsx, strip-ansi, ansi-regex, nullthrows, invariant, escape-html, base64-js, is-glob, is-extglob,
// string-width, emoji-regex, is-fullwidth-code-point, jest-get-type, extend, flow-enums-runtime). The case language is
// documented in internal/smallutilsspec/spec.go.
//
// Run: node tools/gen_small_utils_1_cases.cjs <root> > parity/small-utils-1/cases.json
//
// <root> is the oracle's (see parity/oracle_small_utils_1.cjs): emoji-regex's expression is read from it as text, by
// tools/gen_emoji_regex.cjs, for the strings of its language. Strings are written as code points (no lone surrogate:
// a Go string cannot hold one).
'use strict';
const { compile, language } = require('./gen_emoji_regex.cjs');

// ---- the value language -----------------------------------------------------------------------------------------------
const U = { $: 'undef' };
const num = v => ({ $: 'num', v: String(v) });
const big = v => ({ $: 'big', v: String(v) });
const sym = (d, id) => (id ? { $: 'sym', d, id } : { $: 'sym', d });
const FN = { $: 'fn' };
const u8 = items => ({ $: 'u8', items });
const obj = (props, id, own) => Object.assign({ $: 'obj', props }, id ? { id } : {}, own ? { own: true } : {});
const arr = (items, id) => (id ? { $: 'arr', id, items } : { $: 'arr', items });
const ref = id => ({ $: 'ref', id });
const host = (id, props) => ({ $: 'host', id, props });
const re = (source, flags) => ({ $: 're', source, flags });
const map = entries => ({ $: 'map', entries });
const set = items => ({ $: 'set', items });
const date = t => ({ $: 'date', t });
const err = m => ({ $: 'err', m });
const NaN_ = num('NaN');
const INF = num('Infinity');
const NINF = num('-Infinity');
const NZ = num('-0');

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

// Values of every kind. STRINGY are those whose string the port makes as JavaScript does (not a Date, whose string
// the model does not have, a function, whose source text it does not have, or a host object, which JavaScript converts
// by reading its methods); ALL adds those.
const STRINGY = [
  ['undef', U], ['null', null], ['true', true], ['false', false], ['0', 0], ['-0', NZ], ['1', 1], ['1.5', 1.5],
  ['NaN', NaN_], ['Infinity', INF], ['-Infinity', NINF], ['1e21', 1e21], ['empty', ''], ['a', 'a'], ['abc', 'abc'],
  ['backslash', '\\'], ['e-acute', 'é'], ['astral', '😀'], ['big0', big(0)], ['big5', big(5)], ['sym', sym('s')],
  ['u8', u8([1, 2])], ['u8-empty', u8([])], ['obj-empty', obj([])], ['obj', obj([['a', 1], ['b', 0]])],
  ['arr-empty', arr([])], ['arr', arr([1, 'a', null])], ['re', re('a.b', 'g')], ['map', map([[1, 2]])],
  ['set', set([1])], ['err', err('boom')],
];
const ALL = [...STRINGY, ['fn', FN], ['date', date(0)]];

const calls = [];
const call = (name, fn, args, more = {}) => calls.push(Object.assign({ name: fn + ': ' + name, fn, args }, more));

// ---- slash ------------------------------------------------------------------------------------------------------------
for (const s of ['a\\b', 'c:\\a\\b\\c', '\\\\?\\c:\\x\\y', '\\\\?c:\\x', '\\\\server\\share', 'c:\\é\\x', 'a\u0080\\b',
  'a\u0081\\b', 'a\u007f\\b', '', '\\', '//', 'a/b\\c', '\\\\\\', '😀\\a', 'a\u4e00\\b', '\\\\?\\', 'x\\\\?\\y']) {
  call(JSON.stringify(s), 'slash', [s]);
}
for (const [n, v] of STRINGY) call(n, 'slash', [v]);
call('array-non-ascii', 'slash', [arr(['é\\x'])]);
call('array-extended', 'slash', [arr(['\\\\?\\x'])]);
call('arity-0', 'slash', []);

// ---- escape-html ------------------------------------------------------------------------------------------------------
for (const s of ['', 'abc', '"', '&', "'", '<', '>', '<a href="x">&amp;</a>', "it's", 'x&', '&x', 'a<b>c', '"""',
  'é<😀>é', '😀&😀', '&&&&', '<script>alert("x")</script>', 'no special é😀', 'a\u0000<b', '>\n<']) {
  call(JSON.stringify(s), 'escapeHtml', [s]);
}
for (const [n, v] of STRINGY) call(n, 'escapeHtml', [v]);
call('array-specials', 'escapeHtml', [arr(['<a>', '&'])]);
call('arity-0', 'escapeHtml', []);

// ---- nullthrows -------------------------------------------------------------------------------------------------------
for (const [n, v] of ALL) call(n, 'nullthrows', [v]);
for (const [n, v] of STRINGY) {
  call('null with message ' + n, 'nullthrows', [null, v]);
  call('undefined with message ' + n, 'nullthrows', [U, v]);
}
call('value with message', 'nullthrows', ['x', 'never used']);
call('arity-0', 'nullthrows', []);
call('three arguments', 'nullthrows', [null, 'm', 'extra']);
call('named object', 'nullthrows', [ref('o')], { vals: [obj([['a', 1]], 'o')] });

// ---- clsx and clsx/lite -----------------------------------------------------------------------------------------------
const clsxArgs = [
  ['none', []],
  ['strings', ['a', 'b', 'c']],
  ['falsy', ['', null, U, false, 0, NZ, NaN_, 'a']],
  ['numbers', [1, 2.5, -3, INF, NINF, 1e21, 1e-7, 'x']],
  ['objects', [obj([['a', true], ['b', false], ['c', 1], ['d', 0], ['e', ''], ['f', 'x'], ['g', null], ['h', U]])]],
  ['object key order', [obj([['b', 1], ['2', 1], ['a', 1], ['1', 1], ['10', 1], ['-1', 1], ['01', 1]])]],
  ['object values of every kind', [obj(ALL.map(([n, v]) => [n, v]))]],
  ['arrays', [arr(['a', arr(['b', arr(['c', U, null, '', 0])]), obj([['d', 1]])]), 'e']],
  ['array of every kind', [arr(ALL.map(([, v]) => v))]],
  ['nested empty', [arr([arr([]), arr([arr([])]), '']), obj([])]],
  ['booleans', [true, false, 'a', true]],
  ['functions', [FN, 'a', FN]],
  ['symbols and bigints', [sym('x'), big(1), big(0), 'a']],
  ['typed array', [u8([1, 0, 2]), u8([])]],
  ['map set date regexp error', [map([['a', 1]]), set(['b']), date(0), re('c', ''), err('e'), 'z']],
  ['host', [host('h', [['a', true]]), 'b']],
  ['proto key', [obj([['__proto__', 1], ['x', 1]], undefined, true)]],
  ['spaces', [' a ', ' ', 'b  c']],
  ['many', Array.from({ length: 30 }, (_, i) => (i % 3 ? 'c' + i : i % 2 ? obj([['o' + i, i]]) : arr(['a' + i, i])))],
  ['deep', [[1, 2, 3, 4, 5, 6, 7, 8].reduceRight((inner, i) => arr(['d' + i, inner]), 'core')]],
];
for (const [n, args] of clsxArgs) {
  call(n, 'clsx', args);
  call(n, 'clsxLite', args);
}
for (const [n, v] of ALL) {
  call(n, 'clsx', [v]);
  call(n, 'clsxLite', [v]);
}
call('array that holds itself', 'clsx', [ref('a')], { vals: [arr(['x', ref('a')], 'a')], overflow: true });
call('array that holds itself', 'clsxLite', [ref('a')], { vals: [arr(['x', ref('a')], 'a')] });
call('object that holds itself', 'clsx', [ref('o')], { vals: [obj([['x', ref('o')]], 'o')] });
{
  const r = rng(11);
  const atoms = ['a', 'b', '', 0, 1, null, U, true, false, NaN_, 'x y'];
  const gen = d => {
    const k = r();
    if (d > 3 || k < 0.5) return atoms[Math.floor(r() * atoms.length)];
    if (k < 0.75) return arr(Array.from({ length: Math.floor(r() * 4) }, () => gen(d + 1)));
    return obj(Array.from({ length: Math.floor(r() * 4) }, (_, i) => ['k' + Math.floor(r() * 5) + '_' + i, atoms[Math.floor(r() * atoms.length)]]));
  };
  for (let i = 0; i < 150; i++) {
    const args = Array.from({ length: Math.floor(r() * 5) }, () => gen(0));
    call('random ' + i, 'clsx', args);
    call('random ' + i, 'clsxLite', args);
  }
}

// ---- ansi strings, strip-ansi, ansi-regex -----------------------------------------------------------------------------
const E = '\u001b';
const C = '\u009b';
const ansi = [
  '', 'plain', E + '[31mred' + E + '[39m', E + '[1;31;42mx' + E + '[0m', E + '[38;5;196mx', E + '[38;2;1;2;3mx',
  C + '31mx', E + ']8;;https://example.com' + '\u0007link' + E + ']8;;\u0007', E + ']0;title\u0007', E + '[?25l',
  E + '[?25h', E + '[2J', E + '[H', E + '[10;20H', E + '[K', E + '(B', E + ')0', E + '#8', E + '[12345m',
  E + '[1;22222m', E + '[;m', E + '[;;;m', E + '[m', E + 'x', E, E + '[', E + '[31', E + '[31;', E + '[0;0;0;0;0m',
  'a' + E + '[31mb' + E + '[39mc' + E + '[1md', E + E + '[31m', E + '[' + E + '[31m', E + '[3' + E + '[1m',
  '😀' + E + '[31m😀' + E + '[39m😀', E + '[31m\u4e00\u4e8c' + E + '[39m', E + 'c', E + '[s', E + '[u',
  E + '[A' + E + '[B' + E + '[C' + E + '[D', E + '[1000D', E + '[Ow', E + '[Q', E + '[S', E + '[Z', E + '[e', E + '[p',
  E + '[=', E + '[>', E + '[<', E + '[~', E + '[#', E + ']52;c;YQ==\u0007', E + ']8;id=1;x\u0007', E + ']x;' + 'é' + '\u0007',
  E + '[\u00e9', E + '\u0007', E + '[;\u0007', E + ']a;b;\u0007', E + '[a;b\u0007', E + '[a?\u0007', E + 'Pq\u0007',
  '\u009b?25l', '\u009b2J', 'x\u009b', E + '[31m\n' + E + '[39m', E + '[1;2;3;4;5;6m', E + '[12345;1m', E + '[1;12345m',
];
{
  const r = rng(23);
  const alphabet = [E, C, '[', ']', ';', '?', '#', '(', ')', '\u0007', '0', '1', '3', '9', 'm', 'H', 'A', 'z', 'a', '/',
    ':', '=', '~', '_', ' ', 'é', '😀'];
  for (let i = 0; i < 600; i++) {
    let s = '';
    const n = 1 + Math.floor(r() * 12);
    for (let j = 0; j < n; j++) s += alphabet[Math.floor(r() * alphabet.length)];
    ansi.push(s);
  }
}
// Added in review: every printable ASCII character, and a few others, at each place of the expression (after the
// introducer, as a final, after digits and after a ;, in the parameters of each kind before the BEL, and alone before
// it), and the counts of digits at their bounds. They join the ansi strings at the end of this script, after the calls
// that take every n-th of those.
const ansiClasses = [];
for (const c of [...Array.from({ length: 0x7f - 0x20 }, (_, i) => String.fromCharCode(0x20 + i)), '\u0007', E, C, 'é', '\n']) {
  ansiClasses.push(E + c, E + '[' + c, E + '[1' + c, E + '[1;' + c, E + '[1;2' + c, E + ';a' + c + '\u0007',
    E + ';-' + c + '\u0007', E + 'a;' + c + '\u0007', E + 'a' + c + '\u0007', E + c + '\u0007', E + c + 'm', C + c);
}
ansiClasses.push(E + ';-;\u0007', E + ';:;\u0007', E + ';~\u0007', E + ';;\u0007', E + 'a;;\u0007', E + ';a;\u0007',
  E + '[1234m', E + '[1;1234m', E + '[1;;2m', E + '[1;22222;3m', E + '[12;34;56;78;90m', E + '[1234;5678m', E + '[12345;5678m');
for (const s of ansi.slice(0, 80)) call(JSON.stringify(s), 'stripAnsi', [s]);
for (const [n, v] of ALL) call(n, 'stripAnsi', [v]);
call('arity-0', 'stripAnsi', []);
for (const [n, v] of ALL) call(n, 'ansiRegex', [v]);
for (const [n, opts] of [
  ['onlyFirst true', obj([['onlyFirst', true]])], ['onlyFirst false', obj([['onlyFirst', false]])],
  ['onlyFirst 1', obj([['onlyFirst', 1]])], ['onlyFirst 0', obj([['onlyFirst', 0]])],
  ['onlyFirst ""', obj([['onlyFirst', '']])], ['onlyFirst "x"', obj([['onlyFirst', 'x']])],
  ['onlyFirst undefined', obj([['onlyFirst', U]])], ['onlyFirst null', obj([['onlyFirst', null]])],
  ['onlyFirst NaN', obj([['onlyFirst', NaN_]])], ['onlyFirst object', obj([['onlyFirst', obj([])]])],
  ['host', host('h', [['onlyFirst', true]])], ['host without', host('h', [])],
]) call(n, 'ansiRegex', [opts]);
call('arity-0', 'ansiRegex', []);
call('two arguments', 'ansiRegex', [U, obj([['onlyFirst', true]])]);

// ---- emoji-regex ------------------------------------------------------------------------------------------------------
const root = process.argv[2];
const compiled = compile(root);
const lang = language(compiled.tree).map(cps => String.fromCodePoint(...cps));
const langSet = new Set(lang);
const prefixes = [];
{
  const seen = new Set();
  for (const s of lang) {
    const cps = [...s];
    for (let k = 1; k < cps.length; k++) {
      const p = cps.slice(0, k).join('');
      if (!seen.has(p) && !langSet.has(p)) {
        seen.add(p);
        prefixes.push(p);
      }
    }
  }
}
const suffixes = [];
{
  const seen = new Set();
  for (const s of lang) {
    const cps = [...s];
    for (let k = 1; k < cps.length; k++) {
      const p = cps.slice(k).join('');
      if (!seen.has(p) && !langSet.has(p)) {
        seen.add(p);
        suffixes.push(p);
      }
    }
  }
}
const mixed = [];
{
  const r = rng(37);
  const pieces = ['a', ' ', '\u200d', '\ufe0f', '\ufe0e', '\u20e3', '#', '*', '1', '\u{1f3fb}', '\u{1f3ff}', '\u4e00',
    '\u0301', '\u{e0067}', '\u{e007f}', '\u{1f1e6}', '\u{1f1fa}', '\u{1f468}', '\u{1f469}', '\u2764', '\u{1f48b}',
    '\u00a9', '\u{1f600}', '\ufffd', '\u{10ffff}', E + '[31m'];
  for (let i = 0; i < 2000; i++) {
    let s = '';
    const n = 1 + Math.floor(r() * 6);
    for (let j = 0; j < n; j++) {
      const k = r();
      if (k < 0.35) s += lang[Math.floor(r() * lang.length)];
      else if (k < 0.55) s += prefixes[Math.floor(r() * prefixes.length)];
      else if (k < 0.65) s += suffixes[Math.floor(r() * suffixes.length)];
      else s += pieces[Math.floor(r() * pieces.length)];
    }
    mixed.push(s);
  }
}
const emoji = { language: lang, prefixes, suffixes, mixed };

// string-width over the same strings (a part of each group) and its own.
for (const s of ['', 'abc', 'a\u0000b', '\u001f\u007f\u0080\u009f\u00a0', 'e\u0301', '\u0300\u036f\u0370',
  '\u4e00\u4e8c', '\uff21', '\u3000', '\u303f', '\u2329\u232a', '\uac00', '\u1100\u115f\u1160', '\u{20000}\u{3fffd}\u{3fffe}',
  '\u{1b000}\u{1b002}', '\u{1f200}\u{1f252}', E + '[31m\u4e00' + E + '[39m', E + '[31m' + E + '[39m', '😀', '👨‍👩‍👧',
  '\u{1f1fa}\u{1f1f8}', '\u{1f1fa}', '#\ufe0f\u20e3', '\u{1f44d}\u{1f3fb}', 'a😀b\u4e00c', '\ufffd', '\u{10ffff}',
  '\u{e0067}', 'tab\there', 'line\nbreak', '\u200d', '\ufe0f']) call(JSON.stringify(s), 'stringWidth', [s]);
for (const [n, v] of ALL) call(n, 'stringWidth', [v]);
call('arity-0', 'stringWidth', []);
lang.forEach((s, i) => { if (i % 7 === 0) call('language ' + i, 'stringWidth', [s]); });
prefixes.forEach((s, i) => { if (i % 23 === 0) call('prefix ' + i, 'stringWidth', [s]); });
mixed.forEach((s, i) => { if (i % 10 === 0) call('mixed ' + i, 'stringWidth', [s]); });
ansi.forEach((s, i) => { if (i % 5 === 0) call('ansi ' + i, 'stringWidth', [s]); });
call('emojiRegex', 'emojiRegex', []);
call('emojiRegex with an argument', 'emojiRegex', [1]);

// ---- is-fullwidth-code-point ------------------------------------------------------------------------------------------
{
  const bounds = [0x1100, 0x115f, 0x2329, 0x232a, 0x2e80, 0x3247, 0x303f, 0x3250, 0x4dbf, 0x4e00, 0xa4c6, 0xa960, 0xa97c,
    0xac00, 0xd7a3, 0xf900, 0xfaff, 0xfe10, 0xfe19, 0xfe30, 0xfe6b, 0xff01, 0xff60, 0xffe0, 0xffe6, 0x1b000, 0x1b001,
    0x1f200, 0x1f251, 0x20000, 0x3fffd];
  const seen = new Set();
  for (const b of bounds) for (const d of [-1, 0, 1]) if (!seen.has(b + d)) { seen.add(b + d); call(String(b + d), 'isFullwidthCodePoint', [b + d]); }
  for (const v of [0, -1, 0x10ffff, 0x110000, 0x1100 + 0.5, 0x115f + 0.5, 0x2329 + 0.8, 0x303f]) call('n ' + v, 'isFullwidthCodePoint', [v]);
  for (const v of ['4352', '9001', ' 4352 ', '0x1100', '', 'x', '12288']) call('string ' + JSON.stringify(v), 'isFullwidthCodePoint', [v]);
  for (const v of [0x1100, 0x2329, 0x232a, 0x303f, 0x3040, 0x20000, 5]) call('bigint ' + v, 'isFullwidthCodePoint', [big(v)]);
  for (const [n, v] of STRINGY) call(n, 'isFullwidthCodePoint', [v]);
  call('array of a number', 'isFullwidthCodePoint', [arr([0x4e00])]);
  call('arity-0', 'isFullwidthCodePoint', []);
}

// ---- is-glob, is-extglob ----------------------------------------------------------------------------------------------
const globs = ['', 'abc', '*', '*.js', '!foo', '!(foo)', '@(a|b)', '+(a)', '?(a)', '*(a)', 'a/**/b', 'a/b?', 'a?',
  '[abc]', '[]', '[a', 'a]', '{a,b}', '{}', '{a', 'a}', '(a|b)', '(a)', '(|)', '(a|)', '(?:a)', '(?!a)', '(?=a)', '(?:)',
  '\\*', '\\!', '\\[a]', '\\{a}', '\\(a)', '\\(a|b)', 'a\\', '\\', 'a.?', 'a+?', 'a)?', 'a]?', 'a.b', 'a+b', '\\!a',
  'a/\\[b]/!c', '\\[a\\]', '[a\\]', '{a\\}', '(a\\|b)', '(a|b\\)', '!', '\\(?:a)', '@(a\nb)', '+(\r)', '*(\u2028)',
  '!(a)\n', 'a\\\nb', '\\😀(a)', '😀*', '\\😀!', 'a\\(b)!', 'a[b]c\\d', '[\\a]', '{\\a}', '(a|\\b)', 'abc/def', 'a/(b|c)',
  'a/[b-c]', 'a/{b,c}', '(a|b', 'a|b)', '((a|b))', '[[a]]', '{{a}}', '\\a\\b\\c', 'x\\{y', 'x\\[y', 'x\\(y',
  '\\*(a)', '\\@(a|b)', 'a\\+(b)', '\\!(a)', '\\\\*(a)', '\\?(a)\\'];
// Added in review, after the random ones below (so that the earlier calls keep their places): every line terminator
// after a backslash and inside a group (is-extglob's `.`), escapes before characters that are not ASCII, and the
// searches of the strict check from the places it keeps (a ) before the |, a (?: after a | with no ) after it).
const globsMore = ['\\\r*(a)', '\\\u2028+(a)', '+(a\u2029)', '\\\r', 'a\\\r!', '\\\u2028!', '@(\\\r)', '\\\n+(a)', '+(a\\\n)',
  '\\\u2029@(a)', '+(\\\u2028)', '\\\r\\\n!(a)', '!(a\r)', '?(\u2028)', '\\\r!', '\\\r(a|b)', '\\\u2028[a]', '\\\u2029{a,b}',
  '*\r', '\r*', '\\+(a)\r+(b)', '+(a)\\', '\\\\+(a\r)', '\\😀+(a)', '\\😀\\+(a)', '\\😀\r+(a)', '+(😀)', '+(\\😀\r)',
  '\\(\r)!', '\\[\u2028]!', '\\{\u2029}!', 'é\\é!', '\\é!', 'é!', '\\!é', '\\é\\!', 'é\\(é)!', 'é\\(é)é!', '\\\\!',
  '\\\\\\!', 'a\\\\', '\\(', '\\()', '\\()!', '\\(x', '\\[', '\\[]!', '\\{}', '\\{}!', '\\{!', '\\{!}', '\\{!}!',
  '(a)x|b)', '(a)|b)', '(a)(b|c)', '(a)x|b', '(a)|b\\)', '((?:a)|', '(x(?:a)|', '((?:a)|b', '(|(?:a)', '(a|(?:b)', '((?=a)|',
  '(?:a)|', '(a(?!b)|', '{a[b]c\\d}', '{a\\b}[c]', '[a]{b\\}', '(a|b\\)[c]', '[a\\]b]', '[a]\\', '{a}\\', '(a|b)\\',
  '(?:a)\\', '(?:a\\)', '(?:\\a)b)', '(a|b)(c|d\\)', '(a\\|b)(c|d)', '[[a]', '[a][b\\]', '{a}{b\\}', '{{a}', '(?:(?:a)',
  // a backslash found after the | counts for a [ before it, though another is inside the brackets
  '([\\a]|\\)', '(a[\\b]c|d\\)', '([\\a]|\\)x', '([\\a]|b)', '([\\a]|\\', '(x|\\)[\\a]'];
{
  const r = rng(53);
  const alphabet = ['*', '?', '{', '}', '(', ')', '[', ']', '!', '|', '\\', '.', '+', '@', ':', '=', 'a', 'b', '/', '\n', '😀'];
  for (let i = 0; i < 1500; i++) {
    let s = '';
    const n = 1 + Math.floor(r() * 8);
    for (let j = 0; j < n; j++) s += alphabet[Math.floor(r() * alphabet.length)];
    globs.push(s);
  }
}
globs.push(...globsMore);
for (const s of globs) {
  call(JSON.stringify(s), 'isExtglob', [s]);
  call(JSON.stringify(s), 'isGlob', [s]);
  call(JSON.stringify(s) + ' relaxed', 'isGlob', [s, obj([['strict', false]])]);
}
for (const [n, v] of ALL) {
  call(n, 'isExtglob', [v]);
  call(n, 'isGlob', [v]);
  call('options ' + n, 'isGlob', ['(a|b)', v]);
}
for (const [n, opts] of [['strict true', obj([['strict', true]])], ['strict 0', obj([['strict', 0]])],
  ['strict "false"', obj([['strict', 'false']])], ['strict undefined', obj([['strict', U]])],
  ['host strict false', host('h', [['strict', false]])], ['host', host('h', [])]]) {
  call(n, 'isGlob', ['a?', opts]);
  call(n + ' 2', 'isGlob', ['(a)', opts]);
}
call('arity-0', 'isGlob', []);
call('arity-0', 'isExtglob', []);

// ---- jest-get-type ----------------------------------------------------------------------------------------------------
for (const [n, v] of ALL) {
  call(n, 'getType', [v]);
  call(n, 'isPrimitive', [v]);
}
for (const [n, v] of [['host', host('h', [['constructor', 1]])], ['host without', host('h', [])],
  ['own constructor', obj([['constructor', FN]])], ['u8 long', u8([1, 2, 3])], ['nested array', arr([arr([])])]]) {
  call(n, 'getType', [v]);
  call(n, 'isPrimitive', [v]);
}
call('arity-0', 'getType', []);
call('arity-0', 'isPrimitive', []);

// ---- extend -----------------------------------------------------------------------------------------------------------
{
  const o = (id, props, own) => obj(props, id, own);
  const cases = [
    ['none', [], []],
    ['target only', [o('t', [['a', 1]])], [ref('t')]],
    ['shallow', [o('t', [['a', 1], ['b', 2]]), o('s', [['b', 3], ['c', o('n', [['x', 1]])]])], [ref('t'), ref('s')]],
    ['shallow several', [o('t', []), o('s1', [['a', 1]]), o('s2', [['a', 2], ['b', U]])], [ref('t'), ref('s1'), null, U, ref('s2')]],
    ['deep', [o('t', [['a', o('ta', [['x', 1], ['y', 2]])]]), o('s', [['a', o('sa', [['y', 3], ['z', 4]])]])], [true, ref('t'), ref('s')]],
    ['deep false', [o('t', [['a', o('ta', [['x', 1]])]]), o('s', [['a', o('sa', [['y', 3]])]])], [false, ref('t'), ref('s')]],
    ['deep arrays', [o('t', [['a', arr([1, 2, 3], 'ta')]]), o('s', [['a', arr([9], 'sa')]])], [true, ref('t'), ref('s')]],
    ['deep array into object', [o('t', [['a', o('ta', [['0', 'x'], ['k', 1]])]]), o('s', [['a', arr([9], 'sa')]])], [true, ref('t'), ref('s')]],
    ['deep object into array', [o('t', [['a', arr([1], 'ta')]]), o('s', [['a', o('sa', [['0', 5]])]])], [true, ref('t'), ref('s')]],
    ['deep new target', [o('s', [['a', o('sa', [['b', arr([1, o('c', [['d', 1]])], 'sab')]])]])], [true, U, ref('s')]],
    ['deep null target', [o('s', [['a', 1]])], [true, null, ref('s')]],
    ['deep falsy target', [o('s', [['a', 1]])], [true, 0, ref('s')]],
    ['primitive target', [o('s', [['a', 1]])], ['str', ref('s')]],
    ['number target', [o('s', [['a', 1]])], [5, ref('s')]],
    ['string source', [o('t', [])], [ref('t'), 'abc']],
    ['array source into object', [o('t', [])], [ref('t'), arr(['x', 'y'])]],
    ['array target', [arr(['a', 'b'], 't')], [ref('t'), arr(['c'])]],
    ['array target, string source', [arr([], 't')], [ref('t'), 'xyz']],
    ['self reference skipped', [o('t', [['a', 1]])], [ref('t'), o('s', [['self', ref('t')], ['b', 2]])]],
    ['deep self reference skipped', [o('t', [['a', 1]])], [true, ref('t'), o('s', [['self', ref('t')], ['b', obj([['c', 1]])]])]],
    ['undefined values', [o('t', [['a', 1]])], [ref('t'), o('s', [['a', U], ['b', U], ['c', null]])]],
    ['deep undefined values', [o('t', [['a', 1]])], [true, ref('t'), o('s', [['a', U], ['b', null], ['c', 0], ['d', '']])]],
    ['deep array with an undefined element', [o('t', [])], [true, ref('t'), obj([['a', arr([U, 1, U, 2])]])]],
    ['array with an undefined element into an array', [arr([], 't')], [ref('t'), arr([U, 1])]],
    ['index past the end of an array', [arr(['a'], 't')], [ref('t'), obj([['3', 'd']])]],
    ['__proto__ own source', [o('t', [])], [ref('t'), obj([['__proto__', obj([['polluted', 1]])], ['x', 1]], 's', true)]],
    ['deep __proto__ own source', [o('t', [])], [true, ref('t'), obj([['__proto__', obj([['polluted', 1]])], ['x', 1]], 's', true)]],
    ['__proto__ own target', [obj([['__proto__', obj([['p', 1]])]], 't', true)], [true, ref('t'), obj([['__proto__', obj([['q', 2]])]], 's', true)]],
    ['deep values of every kind', [o('t', [])], [true, ref('t'), obj(ALL.map(([n, v]) => [n, v]))]],
    ['shallow values of every kind', [o('t', [])], [ref('t'), obj(ALL.map(([n, v]) => [n, v]))]],
    ['deep into values of every kind', [o('t', ALL.map(([n, v]) => [n, v]))], [true, ref('t'), obj(ALL.map(([n]) => [n, obj([['x', 1]])]))]],
    ['deep arrays into values of every kind', [o('t', ALL.map(([n, v]) => [n, v]))], [true, ref('t'), obj(ALL.map(([n]) => [n, arr([1])]))]],
    ['key order', [o('t', [['b', 1]])], [ref('t'), obj([['z', 1], ['2', 1], ['a', 1], ['1', 1]])]],
    ['own constructor', [o('t', [])], [true, ref('t'), obj([['a', obj([['constructor', FN], ['x', 1]])]])]],
    ['own constructor plain', [o('t', [])], [true, ref('t'), obj([['a', obj([['constructor', obj([])], ['x', 1]])]])]],
    ['host source', [o('t', [])], [ref('t'), host('h', [['a', 1]])]],
    ['deep host value', [o('t', [])], [true, ref('t'), obj([['h', host('h', [['a', 1], ['constructor', U]])]])]],
    ['deep host value with constructor', [o('t', [])], [true, ref('t'), obj([['h', host('h', [['constructor', 1]])]])]],
    ['deep into host-valued target', [o('t', [['h', host('h', [])]])], [true, ref('t'), obj([['h', obj([])]])]],
    ['boolean only', [], [true]],
    ['boolean and source', [o('s', [['a', obj([['b', 1]])]])], [true, ref('s')]],
    ['nested shared', [o('n', [['x', 1]])], [true, obj([]), obj([['a', ref('n')], ['b', ref('n')]])]],
    ['shallow keeps references', [o('n', [['x', 1]]), o('t', [])], [ref('t'), obj([['a', ref('n')]])]],
    ['u8 source', [o('t', [])], [ref('t'), u8([7, 8])]],
    ['deep u8 value', [o('t', [])], [true, ref('t'), obj([['u', u8([7])]])]],
    ['deep date and regexp values', [o('t', [])], [true, ref('t'), obj([['d', date(5)], ['r', re('x', 'g')], ['m', map([])]])]],
    ['deep string onto array', [o('t', [['a', arr(['x', 'y', 'z'], 'ta')]])], [true, ref('t'), obj([['a', arr(['q'])]])]],
    ['two-level deep merge', [o('t', [['a', o('ta', [['b', o('tab', [['c', 1]])]])]])], [true, ref('t'), obj([['a', obj([['b', obj([['d', 2]])]])]])]],
    // Added in review: a host whose constructor is a function (its prototype is read, so the constructor a third
    // time), an array value before a plain object in one source and in two, and names that every object inherits.
    ['deep host constructor fn', [o('t', [])], [true, ref('t'), obj([['h', host('h', [['constructor', FN]])]])]],
    ['deep host constructor fn then undefined', [o('t', [])], [true, ref('t'), obj([['h', host('h', [['constructor', FN, FN, FN, U]])]])]],
    ['deep array then object', [o('t', [])], [true, ref('t'), obj([['a', arr([1])], ['b', obj([['x', 1]])], ['c', arr([2])], ['d', obj([])]])]],
    ['deep array then object in two sources', [o('t', [])], [true, ref('t'), obj([['a', arr([1])]]), obj([['b', obj([['x', 1]])]])]],
    ['deep inherited names', [o('t', [])], [true, ref('t'), obj([['toString', obj([['a', 1]])], ['valueOf', 1], ['hasOwnProperty', arr([1])], ['constructor', obj([['c', 1]])]])]],
    // a source's own __proto__ onto targets that are no plain object, which have none of their own: its value is
    // undefined or the target itself, so that nothing is assigned
    ['__proto__ undefined onto an array', [arr(['a'], 't')], [ref('t'), obj([['__proto__', U], ['0', 'b']], 's', true)]],
    ['__proto__ that is the target onto an array', [arr(['a'], 't')], [ref('t'), obj([['__proto__', ref('t')]], 's', true)]],
    ['deep __proto__ undefined onto an array', [arr([arr([1], 'in')], 't')], [true, ref('t'), obj([['__proto__', U]], 's', true)]],
    ['__proto__ undefined onto a function', [], [FN, obj([['__proto__', U]], 's', true)]],
    ['__proto__ undefined onto a typed array', [], [u8([1]), obj([['__proto__', U]], 's', true)]],
    ['__proto__ undefined onto a host', [], [host('h', []), obj([['__proto__', U]], 's', true)]],
    // a constructor of the value's own whose prototype is no object
    ['deep constructor with a string prototype', [o('t', [])], [true, ref('t'), obj([['a', obj([['constructor', obj([['prototype', 'isPrototypeOf']])], ['x', 1]])]])]],
    ['deep constructor with an array prototype', [o('t', [])], [true, ref('t'), obj([['a', obj([['constructor', obj([['prototype', arr(['isPrototypeOf'])]])], ['x', 1]])]])]],
    ['deep constructor with a typed array prototype', [o('t', [])], [true, ref('t'), obj([['a', obj([['constructor', obj([['prototype', u8([1])]])], ['x', 1]])]])]],
  ];
  for (const [n, vals, args] of cases) call(n, 'extend', args, { vals });
  call('deep source that holds itself', 'extend', [true, obj([]), ref('c')], { vals: [obj([['self', ref('c')]], 'c')], overflow: true });
  call('shallow source that holds itself', 'extend', [obj([], 't'), ref('c')], { vals: [obj([['self', ref('c')]], 'c')] });
}

// ---- base64-js --------------------------------------------------------------------------------------------------------
{
  const b64 = ['', 'AA==', 'AAA=', 'AAAA', 'Zm9v', 'Zm9vYg==', 'Zm9vYmE=', 'Zm9vYmFy', '////', '----', '____', '+/-_',
    'AAAA====', '====', '=AAA', 'A===', 'AA=A', 'A=AA', 'Zm9=YmFy', 'Zm9vYg', 'Zm9', 'Z', 'Zm9vY', '!!!!', 'éééé',
    '😀😀', 'AB😀', 'aGVsbG8gd29ybGQ=', 'YQ', 'YQ=', ' AAA', 'AA\nA', 'AAAAAAAA========', 'A'.repeat(64), '\u0000\u0000\u0000\u0000'];
  const r = rng(71);
  const chars = 'ABCDEFGHIJKLMNOPQRSTUVWXYZabcdefghijklmnopqrstuvwxyz0123456789+/-_=!é😀';
  const cps = [...chars];
  for (let i = 0; i < 200; i++) {
    let s = '';
    const n = Math.floor(r() * 13);
    for (let j = 0; j < n; j++) s += cps[Math.floor(r() * cps.length)];
    b64.push(s);
  }
  for (let i = 0; i < 100; i++) {
    const bytes = Array.from({ length: Math.floor(r() * 20) }, () => Math.floor(r() * 256));
    b64.push(Buffer.from(bytes).toString('base64'));
  }
  for (const s of b64) {
    call(JSON.stringify(s), 'byteLength', [s]);
    call(JSON.stringify(s), 'toByteArray', [s]);
  }
  for (const [n, v] of STRINGY) {
    call(n, 'byteLength', [v]);
    call(n, 'toByteArray', [v]);
    call(n, 'fromByteArray', [v]);
  }
  const objs = [
    ['array of 4 strings', arr(['A', 'A', 'A', 'A'])], ['array with =', arr(['A', '=', 'A', 'A'])],
    ['array of 3', arr(['A', 'A', 'A'])],
    ['host', host('h', [['length', 4], ['indexOf', FN], ['charCodeAt', FN]])],
    ['host no indexOf', host('h', [['length', 4]])], ['host bad length', host('h', [['length', 3]])],
    ['host length string', host('h', [['length', '8'], ['indexOf', FN], ['charCodeAt', FN]])],
    ['host length big', host('h', [['length', big(4)]])], ['host length sym', host('h', [['length', sym('l')]])],
    ['object length 0', obj([['length', 0]])], ['object length "4" with indexOf', obj([['length', '4'], ['indexOf', FN]])],
  ];
  for (const [n, v] of objs) {
    call(n, 'byteLength', [v]);
    call(n, 'toByteArray', [v]);
  }
  call('arity-0', 'byteLength', []);
  call('arity-0', 'toByteArray', []);
  const arrays = [
    ['u8 0', u8([])], ['u8 1', u8([0])], ['u8 2', u8([255, 1])], ['u8 3', u8([1, 2, 3])], ['u8 4', u8([1, 2, 3, 4])],
    ['u8 5', u8([250, 251, 252, 253, 254])], ['plain big values', arr([256, 1024, 65535])], ['plain one big', arr([1024])],
    ['plain two big', arr([1024, 4096])], ['plain negative', arr([-1])], ['plain negative two', arr([-1, -2])],
    ['plain fractions', arr([1.5, 2.7, 255.9, 0.1])], ['plain strings', arr(['1', '2'])], ['plain string tail', arr([1, '2'])],
    ['plain undefined', arr([U, U])], ['plain nulls', arr([null, null, null, null])], ['plain NaN', arr([NaN_])],
    ['plain big', arr([big(1)])], ['plain big middle', arr([1, big(1), 2])], ['plain sym', arr([sym('x')])],
    ['plain bool', arr([true, false, true])], ['plain objects', arr([obj([]), arr([5]), arr([300])])],
    ['plain huge', arr([2 ** 32 + 5, 2 ** 31, -(2 ** 31), 1e21])], ['plain infinity', arr([INF, NINF])],
    ['plain one above 2^31', arr([2 ** 31 + 100])], ['plain two, the second above 2^31', arr([0, 2 ** 31 + 5120])],
    ['plain one above 2^32', arr([2 ** 32 + 100])], ['plain one below -2^31', arr([-(2 ** 31) - 100])],
    ['string', 'abcd'], ['string 1', 'a'], ['string 2', '12'],
    ['host', host('h', [['length', 4], ['0', 1], ['1', 2], ['2', 3], ['3', 4]])],
    ['host length 2 strings', host('h', [['length', 2], ['0', '1'], ['1', '2']])],
    ['host length string', host('h', [['length', '5'], ['4', 9]])], ['host no length', host('h', [])],
    ['object', obj([['length', 2], ['0', 255], ['1', 255]])], ['object length -1', obj([['length', -1]])],
    ['object length 1.5', obj([['length', 1.5], ['0', 1]])], ['object length big', obj([['length', big(3)]])],
  ];
  for (const [n, v] of arrays) call(n, 'fromByteArray', [v]);
  for (let i = 0; i < 60; i++) call('random u8 ' + i, 'fromByteArray', [u8(Array.from({ length: Math.floor(r() * 40) }, () => Math.floor(r() * 256)))]);
  for (const n of [16383, 16384, 16385, 32767]) {
    call('u8 of ' + n, 'fromByteArray', [u8(Array.from({ length: n }, (_, i) => (i * 7) & 255))]);
  }
  call('arity-0', 'fromByteArray', []);
  call('round trip', 'toByteArray', [Buffer.from(Array.from({ length: 40000 }, (_, i) => (i * 13) & 255)).toString('base64')]);
}

// ---- picocolors -------------------------------------------------------------------------------------------------------
const picoInputs = ['', 'a', 'x' + E + '[39my', E + '[39m inner ' + E + '[39m', 'x' + E + '[22my', E + '[22m' + E + '[22m',
  'x' + E + '[0my', 'é' + E + '[39m😀' + E + '[39m', '😀😀' + E + '[39m', 'a😀😀' + E + '[39m', '😀😀😀' + E + '[49m',
  E + '[39', E + '[3' + E + '[39m', 1, 0, NZ, null, U, true, big(3), sym('q'), arr(['a', 1]), obj([]), u8([1]), err('e'),
  re('x', 'g'), map([]),
  // Added in review: every closing code three times after the longest opening code's length, so that each formatter
  // replaces more than one; two closes after an astral character and one before the opening code's length.
  ['abcdef', 'x', 'é😀'].map(t => t + [22, 23, 24, 27, 28, 29, 39, 49, 0].map(n => E + '[' + n + 'm').join('')).join(''),
  '😀' + E + '[39m' + E + '[39m😀' + E + '[39m', 'abcdef' + E + '[22m' + E + '[22m' + E + '[49m' + E + '[49m'];
const env = [];
const row = (name, e, more = {}) => env.push(Object.assign({ name, env: e, argv: ['node', '/app/index.js'], platform: 'linux', stdoutTTY: false }, more));
row('nothing', {});
row('tty', {}, { stdoutTTY: true });
row('tty dumb', { TERM: 'dumb' }, { stdoutTTY: true });
row('dumb', { TERM: 'dumb' });
row('tty xterm', { TERM: 'xterm' }, { stdoutTTY: true });
row('win32', {}, { platform: 'win32' });
row('win32 NO_COLOR', { NO_COLOR: '1' }, { platform: 'win32' });
row('NO_COLOR empty', { NO_COLOR: '' }, { platform: 'win32' });
row('FORCE_COLOR', { FORCE_COLOR: '1' });
row('FORCE_COLOR 0', { FORCE_COLOR: '0' });
row('FORCE_COLOR empty', { FORCE_COLOR: '' });
row('CI', { CI: 'true' });
row('CI empty', { CI: '' });
row('--color', {}, { argv: ['node', '/app/index.js', '--color'] });
row('--no-color', { FORCE_COLOR: '1' }, { argv: ['node', '/app/index.js', '--no-color'] });
row('--no-color=x', {}, { argv: ['node', '/app/index.js', '--no-color=x'], stdoutTTY: true });
row('--colors', {}, { argv: ['node', '/app/index.js', '--colors'] });
row('NO_COLOR and FORCE_COLOR', { NO_COLOR: 'x', FORCE_COLOR: '1' }, { stdoutTTY: true });
row('darwin tty', {}, { platform: 'darwin', stdoutTTY: true });
row('NODE_ENV production', { NODE_ENV: 'production' });
row('NODE_ENV development', { NODE_ENV: 'development' });
row('NODE_ENV empty', { NODE_ENV: '' });
row('NODE_ENV PRODUCTION', { NODE_ENV: 'PRODUCTION' });
row('NODE_ENV production tty', { NODE_ENV: 'production' }, { stdoutTTY: true });

const picoCreate = [];
for (const [n, v] of [['true', true], ['false', false], ['1', 1], ['0', 0], ['empty', ''], ['x', 'x'], ['null', null],
  ['undefined', U], ['NaN', NaN_], ['object', obj([])], ['big0', big(0)], ['sym', sym('e')]]) {
  picoCreate.push({ name: n, args: [v] });
}
picoCreate.push({ name: 'none', args: [] });
picoCreate.push({ name: 'two', args: [false, true] });

const invariantCalls = [];
const inv = (name, args) => invariantCalls.push({ name, fn: 'invariant', args });
inv('true with format', [true, 'never']);
inv('true without format', [true]);
inv('false without format', [false]);
inv('false with format', [false, 'broken']);
inv('false with %s', [false, 'a %s b %s c', 'x', 2]);
inv('false with too few', [false, '%s %s %s', 'one']);
inv('false with seven %s', [false, '%s%s%s%s%s%s%s', 1, 2, 3, 4, 5, 6, 7]);
inv('false with %%s', [false, '%%s %s', 'x']);
inv('false with %S', [false, '%S %s', 'x']);
inv('false with sym arg', [false, '%s', sym('a')]);
inv('false with sym arg unused', [false, 'none', sym('a')]);
inv('false with object args', [false, '%s|%s|%s|%s', obj([]), arr([1, 2]), null, U]);
inv('false with number format', [false, 5]);
inv('false with null format', [false, null]);
inv('false with array format', [false, arr(['%s'])]);
inv('true with null format', [true, null]);
inv('true with number format', [true, 5]);
inv('false with empty format', [false, '']);
inv('false with astral', [false, '😀%s😀', '😀']);
inv('arity-0', []);
for (const [n, v] of ALL) inv('condition ' + n, [v, 'cond %s', n]);

// ---- flow-enums-runtime -----------------------------------------------------------------------------------------------
const enums = [];
const allOps = values => [['names'], ['members'], ...values.flatMap(v => [['isValid', v], ['cast', v], ['getName', v]]),
  ['get', 'isValid'], ['get', 'cast'], ['get', 'members'], ['get', 'getName'], ['get', 'toString'], ['get', '__proto__'],
  ['get', 'A'], ['get', '1']];
const probes = ['A', 'B', 'a', 1, '1', 0, NZ, NaN_, null, U, true, 'isValid', 'toString', 2, '2', big(1)];
const en = (name, members, mirrored, ops = allOps(probes), vals) => enums.push(Object.assign({ name, members, mirrored, ops }, vals ? { vals } : {}));
en('strings', obj([['A', 'a'], ['B', 'b']]), false);
en('numbers', obj([['A', 1], ['B', 2], ['C', 0]]), false);
en('duplicate values', obj([['A', 1], ['B', 1], ['C', 2]]), false);
en('NaN and -0', obj([['A', NaN_], ['B', NZ], ['C', 0]]), false);
en('index keys', obj([['b', 'x'], ['2', 'two'], ['a', 'y'], ['1', 'one']]), false);
en('member named isValid', obj([['isValid', 1], ['A', 'a']]), false);
en('member isValid function', obj([['isValid', FN], ['A', 'a']]), false);
en('member named cast', obj([['cast', 1], ['A', 'a']]), false);
en('__proto__ member', obj([['__proto__', 'p'], ['A', 'a']], undefined, true), false);
en('empty', obj([]), false);
en('null members', null, false);
en('undefined members', U, false);
en('string members', 'ab', false);
en('array members', arr(['x', 'y']), false);
en('host members', host('h', [['A', 1]]), false);
en('number members', 5, false);
en('values of every kind', obj(ALL.map(([n, v]) => [n, v])), false, allOps([...ALL.map(([, v]) => v), ...ALL.map(([n]) => n)]));
en('object value', obj([['A', ref('v')]]), false, allOps([ref('v'), obj([])]), [obj([['x', 1]], 'v')]);
en('mirrored', arr(['A', 'B']), true);
en('mirrored index names', arr(['b', '2', 'a', '1']), true);
en('mirrored duplicate', arr(['A', 'A']), true);
en('mirrored number and string', arr([1, '1']), true);
en('mirrored string and number', arr(['1', 1]), true);
en('mirrored number', arr([1, 2]), true);
en('mirrored NaN twice', arr([NaN_, NaN_]), true);
en('mirrored symbol', arr([sym('s'), 'A']), true);
en('mirrored isValid', arr(['isValid', 'A']), true);
en('mirrored cast', arr(['cast', 'A']), true);
en('mirrored __proto__', arr(['__proto__']), true);
en('mirrored empty', arr([]), true);
en('mirrored null', null, true);
en('mirrored undefined', U, true);
en('mirrored string', 'abc', true);
en('mirrored string repeated', 'aba', true);
en('mirrored object', obj([['length', 2], ['0', 'x'], ['1', 'y']]), true);
en('mirrored object length string', obj([['length', '2'], ['0', 'x'], ['1', 'y']]), true);
en('mirrored host', host('h', [['length', 2], ['0', 'p', 'q'], ['1', 'r']]), true);
en('mirrored values', arr([null, true, U, big(1)]), true);
en('mirrored objects', arr([obj([]), arr([1])]), true);
en('mirrored no length', obj([]), true);
// Added in review: 0 and -0 (one key, two values); a symbol named so that it is met again (a member twice, a key that
// a host gives twice with two values, with a description that V8 shortens in its message); a symbol as a value.
const LONG = 'x'.repeat(100) + 'é😀' + 'y'.repeat(100);
const symOps = id => [...allOps(probes), ['get', ref(id)], ['isValid', ref(id)], ['cast', ref(id)], ['getName', ref(id)], ['get', sym('s')]];
en('mirrored 0 and -0', arr([0, NZ]), true);
en('mirrored -0 and 0', arr([NZ, 0]), true);
en('mirrored -0 twice', arr([NZ, NZ]), true);
en('mirrored symbol twice', arr([ref('S'), 'A', ref('S')]), true, symOps('S'), [sym('s', 'S')]);
en('mirrored symbol redefined', host('h', [['length', 2], ['0', ref('S'), 'x'], ['1', ref('S'), 'y']]), true, symOps('S'), [sym('s', 'S')]);
en('mirrored symbol defined again', host('h', [['length', 2], ['0', ref('S'), 'x'], ['1', ref('S'), 'x']]), true, symOps('S'), [sym('s', 'S')]);
en('mirrored long symbol redefined', host('h', [['length', 2], ['0', ref('S'), 'x'], ['1', ref('S'), 'y']]), true, symOps('S'), [sym(LONG, 'S')]);
en('mirrored symbol of 128 units redefined', host('h', [['length', 2], ['0', ref('S'), 1], ['1', ref('S'), 2]]), true, symOps('S'), [sym('z'.repeat(128), 'S')]);
en('mirrored symbol of 129 units redefined', host('h', [['length', 2], ['0', ref('S'), 1], ['1', ref('S'), 2]]), true, symOps('S'), [sym('z'.repeat(129), 'S')]);
en('mirrored long string redefined', host('h', [['length', 2], ['0', LONG, 'x'], ['1', LONG, 'y']]), true);
en('symbol value', obj([['A', ref('S')], ['B', 1]]), false, symOps('S'), [sym('s', 'S')]);

// ---- RegExp programs ----------------------------------------------------------------------------------------------
const regex = [];
const prog = (name, fn, options, ops) => regex.push({ name, fn, options, ops });
const s1 = 'a' + E + '[31mb' + E + '[39m😀' + E + '[1m';
prog('ansi exec loop', 'ansi', U, [['props'], ['exec', s1], ['exec', s1], ['exec', s1], ['exec', s1], ['props']]);
prog('ansi onlyFirst', 'ansi', obj([['onlyFirst', true]]), [['props'], ['exec', s1], ['exec', s1], ['lastIndex', 5], ['exec', s1], ['props'], ['test', s1], ['test', 'x']]);
prog('ansi lastIndex', 'ansi', U, [['lastIndex', 2], ['exec', s1], ['lastIndex', 100], ['exec', s1], ['props'], ['lastIndex', -3], ['exec', s1]]);
prog('ansi lastIndex mid pair', 'ansi', U, [['lastIndex', 13], ['exec', s1], ['lastIndex', 14], ['exec', s1], ['lastIndex', 15], ['exec', s1]]);
prog('ansi test', 'ansi', U, [['test', s1], ['props'], ['test', s1], ['test', s1], ['test', s1], ['props'], ['test', 'plain'], ['props']]);
prog('ansi end', 'ansi', U, [['lastIndex', s1.length], ['exec', s1], ['props']]);
const s2 = 'x👍🏻y👨‍👩‍👧z🇺🇸#️⃣';
prog('emoji exec loop', 'emoji', U, [['props'], ['exec', s2], ['exec', s2], ['exec', s2], ['exec', s2], ['exec', s2], ['props']]);
prog('emoji lastIndex mid pair', 'emoji', U, [['lastIndex', 2], ['exec', s2], ['lastIndex', 6], ['exec', s2], ['lastIndex', 7], ['exec', s2]]);
prog('emoji test', 'emoji', U, [['test', s2], ['props'], ['test', 'none'], ['props']]);
// Added in review: emoji-regex's lastIndex at, past and just before the end, and a lastIndex kept from one string to
// the next.
prog('emoji end', 'emoji', U, [['lastIndex', s2.length], ['exec', s2], ['props'], ['lastIndex', s2.length + 1], ['exec', s2], ['props'], ['lastIndex', s2.length - 1], ['exec', s2], ['props']]);
prog('emoji carry over', 'emoji', U, [['exec', s2], ['exec', 'a👍'], ['props'], ['exec', s2], ['exec', s2], ['exec', ''], ['props'], ['test', '👍'], ['test', '👍'], ['props']]);
prog('ansi carry over', 'ansi', U, [['exec', s1], ['exec', E + '[1m'], ['props'], ['exec', s1], ['exec', ''], ['props']]);

ansi.push(...ansiClasses);
process.stdout.write(JSON.stringify({ calls, env, picoInputs, picoCreate, invariantCalls, enums, regex, emoji, ansi }, null, 0)
  .replace(/\},\{"name"/g, '},\n{"name"') + '\n');
