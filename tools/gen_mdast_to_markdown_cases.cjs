// Generates parity/mdast-to-markdown/cases.json, the cases of parity/oracle_mdast_to_markdown.cjs (zwitch 2.0.4,
// longest-streak 3.1.0, mdast-util-phrasing 4.1.0, mdast-util-to-markdown 2.1.2). The case language is documented in
// internal/tomarkdownspec/spec.go.
// Run: node tools/gen_mdast_to_markdown_cases.cjs > parity/mdast-to-markdown/cases.json
'use strict';

// ---- the value language -----------------------------------------------------------------------------------------------
const U = { $: 'undef' };
const num = v => ({ $: 'num', v: String(v) });
const big = v => ({ $: 'big', v: String(v) });
const sym = d => ({ $: 'sym', d });
const FN = { $: 'fn' };
const u8 = items => ({ $: 'u8', items });
const obj = (props, id) => (id ? { $: 'obj', id, props } : { $: 'obj', props });
const arr = (items, id) => (id ? { $: 'arr', id, items } : { $: 'arr', items });
const ref = id => ({ $: 'ref', id });
// A host: props are [key, spec, spec...], the values of a property's reads in turn.
const host = (id, props) => ({ $: 'host', id, props });
const NaN_ = num('NaN');
const INF = num('Infinity');
const NINF = num('-Infinity');
const NZ = num('-0');

// mdast nodes.
const node = (type, more = []) => obj([['type', type], ...more]);
const parent = (type, children = [], more = []) => obj([['type', type], ...more, ['children', arr(children)]]);
const text = value => obj([['type', 'text'], ['value', value]]);
const p = (...children) => parent('paragraph', children);
const root = (...children) => parent('root', children);
const em = (...children) => parent('emphasis', children);
const strong = (...children) => parent('strong', children);
const code = (value, more = []) => node('code', [...more, ['value', value]]);
const inline = value => node('inlineCode', [['value', value]]);
const brk = () => node('break');
const html = value => node('html', [['value', value]]);
const hr = () => node('thematicBreak');
const heading = (depth, ...children) => parent('heading', children, [['depth', depth]]);
const quote = (...children) => parent('blockquote', children);
const item = (children, more = []) => parent('listItem', children, more);
const list = (items, more = []) => parent('list', items, more);
const link = (url, children, title) => parent('link', children, title === undefined ? [['url', url]] : [['url', url], ['title', title]]);
const image = (url, alt, title) => node('image', [['url', url], ['alt', alt], ...(title === undefined ? [] : [['title', title]])]);
const def = (more) => node('definition', more);
const linkRef = (children, more) => parent('linkReference', children, more);
const imageRef = (more) => node('imageReference', more);

// ---- the round trips --------------------------------------------------------------------------------------------------

// Option sets for the corpus: "full" records the markdown of each document, the others its hash.
const optionSets = [
  { full: true, options: {} },
  {
    full: false,
    options: {
      bullet: '-', bulletOther: '+', bulletOrdered: ')', emphasis: '_', strong: '_', fence: '~', rule: '_',
      ruleRepetition: 5, ruleSpaces: true, quote: "'", closeAtx: true,
    },
  },
  {
    full: false,
    options: {
      setext: true, fences: false, listItemIndent: 'tab', incrementListMarker: false, tightDefinitions: true,
      resourceLink: true, bullet: '+',
    },
  },
  { full: false, options: { listItemIndent: 'mixed', rule: '-', bullet: '-', bulletOther: '+' } },
  { full: false, options: { fences: false, setext: true, emphasis: '_', bulletOther: '-', listItemIndent: 'one' } },
];

const randomOptionSets = [
  {},
  {
    bullet: '-', emphasis: '_', strong: '_', fence: '~', setext: true, fences: false, listItemIndent: 'mixed',
    rule: '_', ruleSpaces: true, quote: "'", closeAtx: true, tightDefinitions: true, incrementListMarker: false,
    resourceLink: true, bulletOrdered: ')', bulletOther: '+', ruleRepetition: 4,
  },
];

// ---- cases of toMarkdown ----------------------------------------------------------------------------------------------
const cases = [];
function add(name, c) {
  if (cases.some(x => x.name === name)) throw new Error('two cases named ' + name);
  cases.push({ name, ...c });
}

// Every node type, with typical values.
add('root of flow', { tree: root(p(text('a')), hr(), p(text('b'))) });
add('root of phrasing', { tree: root(text('a'), em(text('b'))) });
add('root empty', { tree: root() });
add('paragraph', { tree: p(text('a b')) });
add('text', { tree: text('a *b*') });
add('emphasis', { tree: p(text('a '), em(text('b')), text(' c')) });
add('strong', { tree: p(text('a '), strong(text('b')), text(' c')) });
add('inline code', { tree: p(inline('a')) });
add('break', { tree: p(text('a'), brk(), text('b')) });
add('html flow', { tree: root(html('<div>'), p(text('a'))) });
add('html phrasing', { tree: p(text('a '), html('<b>'), text(' c')) });
add('thematic break', { tree: hr() });
add('heading 1', { tree: heading(1, text('a')) });
add('heading 2 to 6', { tree: root(heading(2, text('b')), heading(3, text('c')), heading(4, text('d')), heading(5, text('e')), heading(6, text('f'))) });
add('blockquote', { tree: quote(p(text('a')), p(text('b'))) });
add('list unordered', { tree: list([item([p(text('a'))]), item([p(text('b'))])]) });
add('list ordered', { tree: list([item([p(text('a'))]), item([p(text('b'))])], [['ordered', true]]) });
add('list ordered start 5', { tree: list([item([p(text('a'))]), item([p(text('b'))])], [['ordered', true], ['start', 5]]) });
add('list spread', { tree: list([item([p(text('a'))]), item([p(text('b'))])], [['spread', true]]) });
add('list item spread', { tree: list([item([p(text('a')), p(text('b'))], [['spread', true]])]) });
add('list item tight', { tree: list([item([p(text('a')), p(text('b'))], [['spread', false]])]) });
add('code fenced', { tree: code('a\nb', [['lang', 'js'], ['meta', 'x y']]) });
add('code no lang', { tree: code('a') });
add('code with fences in it', { tree: code('```\na\n````', [['lang', 'md']]) });
add('code empty', { tree: code('') });
add('definition', { tree: def([['identifier', 'a'], ['label', 'A'], ['url', 'b'], ['title', 'c']]) });
add('definition no url', { tree: def([['identifier', 'a'], ['url', '']]) });
add('definition space url', { tree: def([['label', 'a'], ['url', 'b c']]) });
add('definition identifier only', { tree: def([['identifier', 'a\\*b&amp;'], ['url', 'u']]) });
add('link', { tree: p(link('a', [text('b')], 'c')) });
add('link autolink', { tree: p(link('http://a.b', [text('http://a.b')])) });
add('link mailto', { tree: p(link('mailto:a@b.c', [text('a@b.c')])) });
add('link empty url and title', { tree: p(link('', [text('a')], 't')) });
add('link control url', { tree: p(link('a\tb', [text('a')])) });
add('image', { tree: p(image('a', 'b', 'c')) });
add('image no url', { tree: p(image('', 'b', 'c')) });
add('link reference full', { tree: p(linkRef([text('a')], [['identifier', 'b'], ['label', 'B'], ['referenceType', 'full']])) });
add('link reference collapsed', { tree: p(linkRef([text('a')], [['identifier', 'a'], ['label', 'a'], ['referenceType', 'collapsed']])) });
add('link reference shortcut', { tree: p(linkRef([text('a')], [['identifier', 'a'], ['label', 'a'], ['referenceType', 'shortcut']])) });
add('link reference shortcut differs', { tree: p(linkRef([text('a')], [['identifier', 'b'], ['referenceType', 'shortcut']])) });
add('link reference empty text', { tree: p(linkRef([], [['identifier', 'b'], ['referenceType', 'shortcut']])) });
add('image reference full', { tree: p(imageRef([['alt', 'a'], ['identifier', 'b'], ['referenceType', 'full']])) });
add('image reference collapsed', { tree: p(imageRef([['alt', 'a'], ['identifier', 'a'], ['referenceType', 'collapsed']])) });
add('image reference shortcut', { tree: p(imageRef([['alt', 'a'], ['identifier', 'a'], ['referenceType', 'shortcut']])) });
add('image reference no alt', { tree: p(imageRef([['identifier', 'a'], ['referenceType', 'shortcut']])) });

// Escapes: what safe escapes where. (Here and below, strings that are whole CommonMark specification examples are
// avoided: the cases and their recording must hold none of the specification's text. A marker that is the default,
// such as "*", is left to the default where it would be such a string.)
const escapeTexts = [
  '*a*', '_a_', '`a`', '# a', 'a #', '1. a', '1) a', '- x', '+ a', '* a', '> a', '<a>', '<!x', '&amp;', '&#1;', 'a & b',
  '[a]', '![a]', '](a)', '\\', 'a\\', '\\a', '\\*', 'a\nb', 'a\n# b', 'a\n=', 'a\n-', 'a\n***', 'a\n1. b', 'a\n 2) b',
  '~~~', '~a', 'a\t', '\ta', 'a ', ' a', 'a\n b', 'a \nb', 'a\r\nb', 'a\rb', '!', '"', "'", '(', ')', ':', 'a]b',
  '\\\n', '1.', '12345678901.', 'a1. b', '#', '##', '=', '==', '-', '--', '_', '__', '+', '<', '>b', '[', ']',
];
escapeTexts.forEach((s, i) => add('escape ' + i, { tree: p(text(s)) }));
escapeTexts.forEach((s, i) => add('escape in heading ' + i, { tree: heading(1, text(s)) }));
['a"b', "a'b", 'a(b)c', 'a<b>c', 'a b', 'a\nb', 'a\\b', 'a\\)b', 'a]b', 'a[b', 'a`b'].forEach((s, i) => {
  add('escape in destination ' + i, { tree: p(link(s, [text('x')], 't')) });
  add('escape in title ' + i, { tree: p(link('u', [text('x')], s)) });
  add('escape in title apostrophe ' + i, { tree: p(link('u', [text('x')], s)), options: { quote: "'" } });
  add('escape in label ' + i, { tree: def([['label', s], ['url', 'u']]) });
  add('escape in code info ' + i, { tree: code('x', [['lang', s], ['meta', s]]) });
  add('escape in code info tilde ' + i, { tree: code('x', [['lang', s], ['meta', s]]), options: { fence: '~' } });
  add('escape in alt ' + i, { tree: p(image('u', s)) });
});

// Attention: the characters around and inside emphasis and strong, which encodeInfo decides to encode.
const sides = ['a', ' ', '.', '\u{1F600}', 'é', ' ', '', '*', '_', '\n'];
// The text before the run ends with the outside character and the text after it starts with it (a letter on the other
// side, which the run does not see).
const before = outside => (outside === '' ? '' : 'q' + outside);
const after = outside => (outside === '' ? '' : outside + 'q');
sides.forEach((outside, i) => sides.forEach((inside, j) => {
  add(`attention ${i} ${j}`, { tree: p(text(before(outside)), em(text(inside + 'x' + inside)), text(after(outside))) });
  add(`attention underscore ${i} ${j}`, {
    tree: p(text(before(outside)), strong(text(inside + 'x' + inside)), text(after(outside))),
    options: { strong: '_', emphasis: '_' },
  });
}));
add('attention empty', { tree: p(text('a'), em(), text('b')), options: { emphasis: '_' } });
add('attention empty text before', { tree: p(text(''), em(text('b'))), options: { emphasis: '_' } });
add('attention nested', { tree: p(em(strong(text('a'))), strong(em(text('b')))) });
add('attention adjacent', { tree: p(em(text('a')), em(text('b')), strong(text('c')), strong(text('d'))) });
add('attention astral after', { tree: p(text('a'), em(text('b')), text('\u{1F600}x')), options: { emphasis: '_' } });
add('attention astral inside', { tree: p(text('a'), em(text('\u{1F600}')), text('b')), options: { emphasis: '_' } });

// Inline code: sequences, padding, line endings and atBreak patterns.
['a`b', 'a``b', '`', '``', '`a', 'a`', ' a ', ' ', '  ', '\n', ' a', 'a ', '\na\n', 'a\n# b', 'a\r\n# b', 'a\r# b',
  'a\n- b', 'a\n1. b', 'a\n> b', 'a\n\n> b', 'a\n  * b', '\n#', 'a\n#\n#', 'a```b', 'a\n=\n-', '\t', '\ta\t',
].forEach((s, i) => add('inline code ' + i, { tree: p(inline(s)) }));

// Code: fences, indented code, values.
[['a'], ['a\n\nb'], [' a'], ['a '], ['\na'], ['a\n'], ['\ta'], ['  '], ['a\n  '], ['x```'], ['~~~'], ['a\r\nb']].forEach(([v], i) => {
  add('code indented ' + i, { tree: root(code(v)), options: { fences: false } });
  add('code tilde ' + i, { tree: root(code(v, [['lang', 'x']])), options: { fence: '~' } });
});
add('code indented after list', { tree: root(list([item([p(text('a'))])]), code('b')), options: { fences: false } });
add('code indented after indented', { tree: root(code('a'), code('b')), options: { fences: false } });
add('code indented after fenced', { tree: root(code('a', [['lang', 'x']]), code('b')), options: { fences: false } });

// Headings: setext, atx, ranks, values.
add('heading setext', { tree: heading(1, text('a')), options: { setext: true } });
add('heading setext 2', { tree: heading(2, text('a')), options: { setext: true } });
add('heading setext 3', { tree: heading(3, text('a')), options: { setext: true } });
add('heading with break', { tree: heading(1, text('a'), brk(), text('b')) });
add('heading with eol', { tree: heading(2, text('a\nbc')) });
add('heading with eol 3', { tree: heading(3, text('a\nb')) });
add('heading with cr', { tree: heading(1, text('ab\rc')) });
add('heading astral setext', { tree: heading(1, text('a\u{1F600}')), options: { setext: true } });
add('heading empty', { tree: heading(1) });
add('heading empty setext', { tree: heading(1), options: { setext: true } });
add('heading starts with space', { tree: heading(1, text(' a')) });
add('heading starts with tab', { tree: heading(1, text('\ta')) });
add('heading close atx', { tree: heading(3, text('a')), options: { closeAtx: true } });
add('heading close atx empty', { tree: heading(3), options: { closeAtx: true } });
add('heading in list setext join', { tree: list([item([p(text('a')), heading(1, text('b'))])]), options: { setext: true } });
[U, null, 0, NZ, -1, 1, 1.5, 2.5, 6, 7, 100, NaN_, INF, NINF, '2', '', 'x', true, false, obj([]), arr([3]), arr([]),
  big(2), sym('s')].forEach((d, i) => {
  add('heading depth ' + i, { tree: heading(d, text('x')) });
  add('heading depth setext ' + i, { tree: heading(d, text('x')), options: { setext: true } });
});

// Lists: bullets, markers, nesting, rules, starts.
add('list nested', { tree: list([item([p(text('a')), list([item([p(text('b'))])])])]) });
add('list in list empty first items', { tree: list([item([list([item([list([item([])])])])])]) });
add('list in list empty first items dash', { tree: list([item([list([item([list([item([])])])])])]), options: { bullet: '-' } });
add('list in list empty first items plus', { tree: list([item([list([item([list([item([])])])])])]), options: { bullet: '+' } });
add('list first item rule', { tree: list([item([hr()]), item([p(text('a'))])]) });
add('list first item rule dash', { tree: list([item([hr()])]), options: { bullet: '-', rule: '-' } });
add('list later item rule', { tree: list([item([p(text('a'))]), item([hr()])]) });
add('list item rule not first', { tree: list([item([p(text('a')), hr()])]) });
add('list adjacent', { tree: root(list([item([p(text('a'))])]), list([item([p(text('b'))])])) });
add('list adjacent ordered', { tree: root(list([item([p(text('a'))])], [['ordered', true]]), list([item([p(text('b'))])], [['ordered', true]])) });
add('list adjacent bullet other', { tree: root(list([item([p(text('a'))])]), list([item([p(text('b'))])])), options: { bulletOther: '+' } });
add('list adjacent ordered paren', { tree: root(list([item([p(text('a'))])], [['ordered', true]]), list([item([p(text('b'))])], [['ordered', true]])), options: { bulletOrdered: ')' } });
add('list after paragraph', { tree: root(p(text('a')), list([item([p(text('b'))])]), list([item([p(text('c'))])])) });
add('list empty items', { tree: list([item([]), item([])]) });
add('list item no children', { tree: list([node('listItem'), node('listItem')]) });
add('list no children', { tree: node('list') });
add('list item paragraphs', { tree: list([item([p(text('a')), p(text('b')), code('c')])]) });
add('list item definition', { tree: list([item([p(text('a')), def([['label', 'b'], ['url', 'c']])])]) });
add('list ordered no increment', { tree: list([item([p(text('a'))]), item([p(text('b'))])], [['ordered', true]]), options: { incrementListMarker: false } });
add('list tab', { tree: list([item([p(text('a'))]), item([p(text('b')), p(text('c'))])], [['ordered', true], ['start', 9]]), options: { listItemIndent: 'tab' } });
add('list mixed tight', { tree: list([item([p(text('a'))])]), options: { listItemIndent: 'mixed' } });
add('list mixed spread list', { tree: list([item([p(text('a'))])], [['spread', true]]), options: { listItemIndent: 'mixed' } });
add('list mixed spread item', { tree: list([item([p(text('a'))], [['spread', true]])]), options: { listItemIndent: 'mixed' } });
add('list item outside list', { tree: root(item([p(text('a'))])) });
add('list item ordered parent', { tree: root(item([p(text('a'))])), options: { bulletOrdered: ')' } });
[U, null, 0, NZ, -1, -2, 1, 2.5, 1e21, NaN_, INF, NINF, '2', true, obj([]), arr([3]), big(2), sym('s')].forEach((s, i) =>
  add('list start ' + i, { tree: list([item([p(text('a'))]), item([p(text('b'))])], [['ordered', true], ['start', s]]) }));
[U, null, 0, 1, '', 'x', true, false, obj([]), arr([]), FN, sym('s'), big(0), big(1)].forEach((v, i) => {
  add('list ordered value ' + i, { tree: list([item([p(text('a'))])], [['ordered', v]]) });
  add('list spread value ' + i, { tree: list([item([p(text('a'))]), item([p(text('b'))])], [['spread', v]]) });
  add('list item spread value ' + i, { tree: list([item([p(text('a')), p(text('b'))], [['spread', v]])]), options: { listItemIndent: 'mixed' } });
});

// Joins: tight definitions, paragraphs, setext headings, comments between.
add('definitions loose', { tree: root(def([['label', 'a'], ['url', 'b']]), def([['label', 'c'], ['url', 'd']])) });
add('definitions tight', { tree: root(def([['label', 'a'], ['url', 'b']]), def([['label', 'c'], ['url', 'd']]), p(text('e'))), options: { tightDefinitions: true } });
add('paragraphs in item', { tree: list([item([p(text('a')), p(text('b'))])]) });
add('paragraph heading in item', { tree: list([item([p(text('a')), heading(1, text('b'))])]) });
add('paragraph heading setext in item', { tree: list([item([p(text('a')), heading(1, text('b'))])]), options: { setext: true } });

// Html after a line ending in phrasing.
add('html after eol', { tree: p(text('a\n'), html('<b>')) });
add('html after crlf', { tree: p(text('a\r\n'), html('<b>')) });
add('html after cr', { tree: p(text('a\r'), html('<b>')) });
add('html after break', { tree: p(text('a'), brk(), html('<b>')) });
add('html first', { tree: p(html('<b>'), text('a\n')) });

// Breaks where line endings cannot be.
add('break in heading', { tree: heading(1, text('a'), brk(), text('b')), options: { setext: false } });
add('break after space in setext', { tree: heading(1, text('a '), brk(), text('b')) });
add('break in table-like construct', {
  tree: p(text('a'), brk(), text('b')),
  options: { unsafe: [{ character: '\n', inConstruct: 'phrasing' }] },
});
add('break after tab in construct', {
  tree: p(text('a\t'), brk(), text('b')),
  options: { unsafe: [{ character: '\n', inConstruct: 'paragraph' }] },
});

// Odd values in every field the handlers read. A function is left out where the original makes a string of it: its
// source text, which Go has not (the model writes "function () { [native code] }").
const odd = [U, null, 0, NZ, 1, 1.5, NaN_, INF, '', 'x', true, false, obj([]), arr([]), arr(['a\nb']), arr(['a', 'b']),
  sym('s'), big(1), u8([65, 10])];
odd.forEach((v, i) => {
  add('text value ' + i, { tree: p(text(v)) });
  add('inline code value ' + i, { tree: p(inline(v)) });
  add('html value ' + i, { tree: root(html(v)) });
  add('html value in phrasing ' + i, { tree: p(text('a'), html(v)) });
  add('code value ' + i, { tree: code(v) });
  add('code value indented ' + i, { tree: code(v), options: { fences: false } });
  add('code lang ' + i, { tree: code('x', [['lang', v]]) });
  add('code meta ' + i, { tree: code('x', [['lang', 'l'], ['meta', v]]) });
  add('link url ' + i, { tree: p(link(v, [text('x')])) });
  add('link title ' + i, { tree: p(link('u', [text('x')], v)) });
  add('image url ' + i, { tree: p(image(v, 'a')) });
  add('image alt ' + i, { tree: p(image('u', v)) });
  add('image title ' + i, { tree: p(image('u', 'a', v)) });
  add('definition url ' + i, { tree: def([['label', 'a'], ['url', v]]) });
  add('definition title ' + i, { tree: def([['label', 'a'], ['url', 'u'], ['title', v]]) });
  add('definition label ' + i, { tree: def([['label', v], ['identifier', 'id'], ['url', 'u']]) });
  add('definition identifier ' + i, { tree: def([['identifier', v], ['url', 'u']]) });
  add('reference type ' + i, { tree: p(linkRef([text('a')], [['identifier', 'a'], ['referenceType', v]])) });
  add('image reference type ' + i, { tree: p(imageRef([['alt', 'a'], ['identifier', 'a'], ['referenceType', v]])) });
  add('children ' + i, { tree: obj([['type', 'root'], ['children', v]]) });
  add('phrasing children ' + i, { tree: obj([['type', 'paragraph'], ['children', v]]) });
  add('child ' + i, { tree: root(v) });
  add('phrasing child ' + i, { tree: p(text('a'), v) });
  add('type ' + i, { tree: obj([['type', v]]) });
  add('tree ' + i, { tree: v });
});
add('inline code array with a line ending', { tree: p(inline(arr(['a\n#']))) });
add('inline code array with a line ending padded', { tree: p(inline(arr([' a\n# ']))) });
add('function as children', { tree: obj([['type', 'root'], ['children', FN]]) });
add('function as phrasing children', { tree: obj([['type', 'paragraph'], ['children', FN]]) });
add('identifier object with replace', { tree: def([['identifier', obj([['replace', FN]])], ['url', 'u']]) });
add('children length string', { tree: obj([['type', 'root'], ['children', obj([['length', '2'], ['0', text('a')], ['1', text('b')]])]]) });
add('phrasing children array-like', { tree: obj([['type', 'paragraph'], ['children', obj([['length', 2], ['0', text('a')], ['1', text('b')]])]]) });
add('children with some', { tree: obj([['type', 'root'], ['children', obj([['some', FN], ['length', 1], ['0', p(text('a'))]])]]) });
add('unknown type', { tree: root(node('unknown')) });
add('unknown type in phrasing', { tree: p(text('a'), node('unknown')) });
['constructor', '__defineGetter__', '__defineSetter__', 'hasOwnProperty', '__lookupGetter__', '__lookupSetter__',
  'isPrototypeOf', 'propertyIsEnumerable', 'toString', 'valueOf', '__proto__', 'toLocaleString'].forEach(n => {
  add('inherited type ' + n, { tree: root(node(n)) });
  add('inherited type peeked ' + n, { tree: p(text('a'), node(n)) });
});
add('type number peeked', { tree: p(text('a'), node(5)) });
add('type symbol peeked', { tree: p(text('a'), node(sym('t'))) });
add('type object peeked', { tree: p(text('a'), node(obj([]))) });

// Options and their invalid values.
const markerTree = root(
  list([item([p(text('a'), em(text('b')), strong(text('c')))]), item([hr()])]),
  list([item([p(text('d'))])], [['ordered', true]]),
  code('e', [['lang', 'f']]),
  p(link('g', [text('h')], 'i')),
  heading(1, text('j')),
);
const optionValues = {
  bullet: ['+', '-', '.', '', U, null, 5, 0, true, obj([]), arr(['-']), sym('b'), big(1)],
  bulletOrdered: ['.', ')', '%', '', U, null, 1, obj([]), sym('o')],
  bulletOther: ['+', '-', '.', '', U, null, 5, arr(['+']), sym('t')],
  closeAtx: [true, false, 1, 0, '', 'x', U, null],
  emphasis: ['_', '-', '', U, null, 5, obj([]), sym('e')],
  fence: ['`', '~', '-', '', U, null, 5, sym('f')],
  fences: [true, false, 0, '', U, null, 'false'],
  incrementListMarker: [true, false, 0, U, null],
  listItemIndent: ['tab', 'one', 'mixed', 'two', '', U, null, 1, sym('l')],
  quote: ['"', "'", '`', '', U, null, 5, sym('q')],
  resourceLink: [true, false, 1, U, null],
  // The last five are counts that repeat rejects and that are no numbers: V8's RangeError names the value as it was
  // given (a string as it is, an array "[object Array]").
  ruleRepetition: [3, 4, 2, 2.5, 3.5, 0, NZ, -1, NaN_, INF, 1e10, '4', 'x', '', true, obj([]), arr([5]), U, null,
    big(2), big(3), sym('r'), 'Infinity', ' Infinity ', '1e400', arr([INF]), arr(['Infinity'])],
  ruleSpaces: [true, false, 1, U, null],
  rule: ['-', '_', '+', '', U, null, 5, sym('r')],
  setext: [true, false, 1, U, null],
  strong: ['_', '-', '', U, null, 5, sym('s')],
  tightDefinitions: [true, false, 1, U, null],
};
for (const [option, values] of Object.entries(optionValues)) {
  values.forEach((v, i) => {
    add(`option ${option} ${i}`, { tree: markerTree, options: { [option]: v } });
  });
}
add('option bullet and other equal', { tree: root(list([item([p(text('a'))])]), list([item([p(text('b'))])])), options: { bullet: '-', bulletOther: '-' } });
add('option bullet other only', { tree: root(list([item([p(text('a'))])]), list([item([p(text('b'))])])), options: { bulletOther: '+' } });
add('option emphasis peeked', { tree: p(text('a'), em(text('b'))), options: { emphasis: 5 } });
add('option strong peeked', { tree: p(text('a'), strong(text('b'))), options: { strong: obj([]) } });
add('option emphasis peeked string', { tree: p(text('a'), em(text('b'))), options: { emphasis: 'xy' } });

// Extensions merged by configure.
add('extensions order', {
  tree: markerTree,
  options: { bullet: '+', extensions: [{ bullet: '-', emphasis: '_' }, { emphasis: U, strong: '_', extensions: [{ strong: '-', rule: '-' }] }] },
});
add('extensions undefined overrides', { tree: markerTree, options: { bullet: U, extensions: [{ bullet: '-' }] } });
add('extensions null overrides', { tree: markerTree, options: { bullet: null, extensions: [{ bullet: '-' }] } });
add('extensions null element', { tree: root(), options: { extensions: [null] } });
add('extensions empty', { tree: markerTree, options: { extensions: [] } });
add('extensions nested deep', { tree: markerTree, options: { extensions: [{ extensions: [{ extensions: [{ bullet: '-' }] }] }] } });
add('extensions handlers', {
  tree: p(text('a'), node('x'), text('b')),
  options: { extensions: [{ handlers: { x: { h: 'x1' } } }, { handlers: { x: { h: 'x2' } } }] },
  scripts: { x1: { ops: [], ret: { value: 'one' } }, x2: { ops: [], ret: { value: 'two' } } },
});
add('extensions handler replaced by options', {
  tree: p(node('x')),
  options: { handlers: { x: { h: 'x2' } }, extensions: [{ handlers: { x: { h: 'x1' } } }] },
  scripts: { x1: { ops: [], ret: { value: 'one' } }, x2: { ops: [], ret: { value: 'two' } } },
});
add('extensions join order', {
  tree: root(p(text('a')), p(text('b'))),
  options: { join: ['j1'], extensions: [{ join: ['j2'] }, { join: ['j3'] }] },
  scripts: { j1: { ops: [], ret: { value: U } }, j2: { ops: [], ret: { value: 2 } }, j3: { ops: [], ret: { value: U } } },
});
add('extensions unsafe', {
  tree: p(text('a|b|c')),
  options: { extensions: [{ unsafe: [{ character: '|', inConstruct: 'phrasing' }] }] },
});

// Handlers from callers: replaced, added, undefined, peeks, objects that are no function.
add('handler replaces text', {
  tree: p(text('a'), text('b')),
  options: { handlers: { text: { h: 't' } } },
  scripts: { t: { ops: [['type'], ['info'], ['state']], ret: { value: 'T' } } },
});
add('handler undefined in flow', { tree: root(p(text('a')), node('x'), p(text('b'))), options: { handlers: { x: null } } });
add('handler undefined in phrasing', { tree: p(text('a'), node('x')), options: { handlers: { x: null } } });
add('handler undefined peeked', { tree: p(text('a'), node('x')), options: { handlers: { x: null, text: { h: 't' } } }, scripts: { t: { ops: [['info']], ret: { value: '' } } } });
add('handler undefined root', { tree: node('x'), options: { handlers: { x: null } } });
for (const [name, v] of [['undefined', U], ['null', null], ['zero', 0], ['false', false], ['NaN', NaN_], ['empty', ''],
  ['number', 5], ['true', true], ['object', obj([])], ['array', arr(['a'])], ['function', FN], ['symbol', sym('s')],
  ['split', obj([['split', FN]])], ['slice', obj([['slice', FN]])], ['charCodeAt', obj([['charCodeAt', FN], ['length', 3]])],
  ['string newline', 'a\n'], ['string', 'a'], ['bigint', big(1)], ['bigint zero', big(0)]]) {
  add('handler returns ' + name + ' at root', { tree: node('x'), options: { handlers: { x: { h: 'x' } } }, scripts: { x: { ops: [], ret: { value: v } } } });
  add('handler returns ' + name + ' in flow', { tree: root(node('x'), node('x')), options: { handlers: { x: { h: 'x' } } }, scripts: { x: { ops: [], ret: { value: v } } } });
  add('handler returns ' + name + ' in phrasing', { tree: p(node('x'), text('a')), options: { handlers: { x: { h: 'x' } } }, scripts: { x: { ops: [], ret: { value: v } } } });
  add('handler returns ' + name + ' after encoding', {
    tree: p(em(text(' a')), node('x')),
    options: { handlers: { x: { h: 'x' } } },
    scripts: { x: { ops: [], ret: { value: v } } },
  });
  add('peek returns ' + name, {
    tree: p(text('a'), node('x')),
    options: { handlers: { x: { h: 'x', peek: 'k' } } },
    scripts: { x: { ops: [], ret: { value: 'x' } }, k: { ops: [], ret: { value: v } } },
  });
}
add('peek object handler', {
  tree: p(text('a'), node('x')),
  options: { handlers: { x: { peekOnly: 'k' } } },
  scripts: { k: { ops: [['info']], ret: { value: '~' } } },
});
add('peek used for emphasis after', {
  tree: p(em(text('a')), node('x')),
  options: { handlers: { x: { h: 'x', peek: 'k' } } },
  scripts: { x: { ops: [['info']], ret: { value: 'b' } }, k: { ops: [], ret: { value: 'b' } } },
});
add('peek is the handler', {
  tree: p(text('a'), node('x'), text('c')),
  options: { handlers: { x: { h: 'x' } } },
  scripts: { x: { ops: [['info'], ['state']], ret: { value: 'b' } } },
});
add('default handler as another type', { tree: p(node('x', [['value', 'a*b']])), options: { handlers: { x: { default: 'text' } } } });
add('default emphasis as handler', { tree: p(text('a'), parent('x', [text('b')])), options: { handlers: { x: { default: 'emphasis' } } } });

// Handlers that call the state's functions.
const ops = (...o) => o;
add('state phrasing', {
  tree: p(text('a'), parent('x', [text('*b*'), em(text('c'))]), text('d')),
  options: { handlers: { x: { h: 'x' } } },
  scripts: { x: { ops: ops(['phrasing', { before: 'q', after: '_' }]), ret: 'last' } },
});
add('state phrasing info', {
  tree: p(text('a'), parent('x', [text('b')])),
  options: { handlers: { x: { h: 'x' } } },
  scripts: { x: { ops: ops(['phrasing', 'info']), ret: 'last' } },
});
add('state flow', {
  tree: root(parent('x', [p(text('a')), p(text('b'))])),
  options: { handlers: { x: { h: 'x' } } },
  scripts: { x: { ops: ops(['flow'], ['state']), ret: 'last' } },
});
add('state safe', {
  tree: p(node('x')),
  options: { handlers: { x: { h: 'x' } } },
  scripts: {
    x: {
      ops: ops(
        ['safe', 'a*b_c`d', { before: '', after: '' }],
        ['safe', '_a_', { before: 'b', after: 'c', encode: ['_'] }],
        ['safe', 5, { before: '[', after: ']' }],
        ['safe', null, { before: '', after: '' }],
        ['safe', '#a', { before: '\n', after: '' }],
        ['safe', 'a\\', { before: '', after: '!' }],
        ['safe', 'a\\', { before: '', after: 'b' }],
        ['safe', '\\!\\\\', { before: '', after: '' }],
        ['enter', 'destinationLiteral'],
        ['safe', 'a<b>c(d)', { before: '<', after: '>x' }],
        ['exit'],
        ['enter', 'titleQuote'],
        ['safe', 'a"b\'c', { before: '"', after: '"' }],
        ['exit'],
      ),
      ret: 'last',
    },
  },
});
add('state enter and stack', {
  tree: p(node('x')),
  options: { handlers: { x: { h: 'x' } } },
  scripts: { x: { ops: ops(['enter', 'label'], ['state'], ['enter', 'reference'], ['state'], ['exit'], ['exit'], ['state']), ret: { value: '' } } },
});
add('state indent', {
  tree: root(node('x')),
  options: { handlers: { x: { h: 'x' } } },
  scripts: {
    x: { ops: ops(['indent', 'a\nb\r\nc\rd\n', 'm'], ['indent', '', 'm'], ['indent', 5, 'm'], ['indent', arr(['a\nb']), 'm']), ret: 'last' },
    m: { prefix: '> ' },
  },
});
add('state indent value no string', {
  tree: root(node('x')),
  options: { handlers: { x: { h: 'x' } } },
  scripts: { x: { ops: ops(['indent', obj([]), 'm']), ret: 'last' }, m: { prefix: '-' } },
});
add('state association', {
  tree: p(node('x', [['label', 'L'], ['identifier', 'i']]), node('x', [['identifier', 'a&amp;\\*b']]), node('x', [['label', '']])),
  options: { handlers: { x: { h: 'x' } } },
  scripts: { x: { ops: ops(['assoc']), ret: 'last' } },
});
add('state handle child', {
  tree: p(parent('x', [text('a'), em(text('b'))])),
  options: { handlers: { x: { h: 'x' } } },
  scripts: { x: { ops: ops(['handle', 0], ['handle', 1], ['handle', 2]), ret: 'last' } },
});
add('state default handlers', {
  tree: p(parent('x', [text('a')], [['url', 'http://b.c'], ['value', 'v'], ['alt', 'a'], ['identifier', 'i'], ['referenceType', 'full']])),
  options: { handlers: { x: { h: 'x' } } },
  scripts: {
    x: {
      ops: ops(['default', 'emphasis'], ['default', 'strong'], ['default', 'link'], ['default', 'linkReference'],
        ['default', 'imageReference'], ['default', 'image'], ['default', 'inlineCode'], ['default', 'text'],
        ['default', 'html'], ['default', 'break'], ['default', 'thematicBreak'], ['defaultPeek', 'emphasis'],
        ['defaultPeek', 'link'], ['defaultPeek', 'strong'], ['defaultPeek', 'image'], ['defaultPeek', 'html']),
      ret: 'last',
    },
  },
});
add('state tracker', {
  tree: root(p(text('ab')), node('x')),
  options: { handlers: { x: { h: 'x' } } },
  scripts: { x: { ops: ops(['info'], ['track', ['a', 'b\nc', 2, 'd\r\ne', '', 'f\rg\u{1F600}', 5, null]]), ret: { value: '' } } },
});
add('state matches', {
  tree: p(node('x')),
  options: { handlers: { x: { h: 'x' } } },
  scripts: { x: { ops: ops(['matches', 0, 'a\tb\t\nc\t\r'], ['matches', 16, 'a\n1)b\n 22)c'], ['matches', 22, '\n1.\n2. a.\n3.']), ret: { value: '' } } },
});
add('state options set', {
  tree: root(node('x'), list([item([p(text('a'))])]), node('y'), list([item([p(text('b'))])])),
  options: { handlers: { x: { h: 'x' }, y: { h: 'y' } } },
  scripts: {
    x: { ops: ops(['option', 'bullet'], ['setOption', 'bullet', '-'], ['option', 'bullet']), ret: { value: 'x' } },
    y: { ops: ops(['setOption', 'bullet', '%']), ret: { value: 'y' } },
  },
});
add('state options undefined', {
  tree: p(node('x'), em(text('a'))),
  options: { handlers: { x: { h: 'x' } } },
  scripts: { x: { ops: ops(['setState', 'options', null]), ret: { value: 'x' } } },
});
add('state stack undefined', {
  tree: p(node('x'), text('a')),
  options: { handlers: { x: { h: 'x' } } },
  scripts: { x: { ops: ops(['setState', 'stack', null]), ret: { value: 'x' } } },
});
add('state stack replaced', {
  tree: p(node('x'), text('a*b')),
  options: { handlers: { x: { h: 'x' } } },
  scripts: { x: { ops: ops(['setState', 'stack', ['destinationRaw']], ['state']), ret: { value: 'x' } } },
});
add('state index stack undefined', {
  tree: root(node('x'), p(text('a'))),
  options: { handlers: { x: { h: 'x' } } },
  scripts: { x: { ops: ops(['setState', 'indexStack', null]), ret: { value: 'x' } } },
});
add('state bullets', {
  tree: root(list([item([node('x'), p(text('a'))]), item([p(text('b'))])]), list([item([p(text('c'))])])),
  options: { handlers: { x: { h: 'x' } } },
  scripts: { x: { ops: ops(['state'], ['setState', 'bulletCurrent', '+'], ['setState', 'bulletLastUsed', '+']), ret: { value: 'x' } } },
});
add('state attention set', {
  tree: p(text('a'), node('x'), text('b')),
  options: { handlers: { x: { h: 'x' } } },
  scripts: { x: { ops: ops(['setState', 'attention', [true, true]]), ret: { value: 'x' } } },
});
add('state push unsafe', {
  tree: p(node('x'), text('a%b')),
  options: { handlers: { x: { h: 'x' } } },
  scripts: { x: { ops: ops(['counts'], ['pushUnsafe', { character: '%' }], ['counts']), ret: { value: 'x' } } },
});
add('state push join', {
  tree: root(node('x'), p(text('a')), p(text('b'))),
  options: { handlers: { x: { h: 'x' } } },
  scripts: { x: { ops: ops(['pushJoin', 'j']), ret: { value: 'x' } }, j: { ops: [['counts']], ret: { value: 0 } } },
});
add('handler throws', { tree: p(node('x')), options: { handlers: { x: { h: 'x' } } }, scripts: { x: { ops: [['throw', 'boom']], ret: 'last' } } });

// Paths the cases above leave out.
add('inline code crlf at the end', { tree: p(inline('a\r\n#')) });
add('inline code crlf then another break', { tree: p(inline('a\r\n#\n#')) });
add('inline code crlf then another break at once', { tree: p(inline('a\r\n#\n#\r\n>b\n-\n')) });
add('text around the surrogates', { tree: p(text('a퟿bc'), em(text('퟿')), text('')), options: { emphasis: '_' } });
for (const [name, v] of [['bigint', big(2)], ['symbol', sym('l')], ['object', obj([])], ['string', '2']]) {
  add('handler returns a length ' + name + ' at root', {
    tree: node('x'),
    options: { handlers: { x: { h: 'x' } } },
    scripts: { x: { ops: [], ret: { value: obj([['length', v]]) } } },
  });
}
add('state stack undefined then enter', {
  tree: p(node('x'), em(text('a'))),
  options: { handlers: { x: { h: 'x' } } },
  scripts: { x: { ops: ops(['setState', 'stack', null]), ret: { value: 'x' } } },
});
add('state exit with the stack undefined', {
  tree: p(node('x')),
  options: { handlers: { x: { h: 'x' } } },
  scripts: { x: { ops: ops(['enter', 'label'], ['setState', 'stack', null], ['exit']), ret: { value: 'x' } } },
});
add('join null', { tree: root(p(text('a')), p(text('b'))), options: { join: [null] } });
add('join null after one', {
  tree: root(p(text('a')), p(text('b'))),
  options: { join: [null, 'j'] },
  scripts: { j: { ops: [], ret: { value: U } } },
});
add('handler object peeked', { tree: p(text('a'), node('x')), options: { handlers: { x: { object: true } } } });
add('handler object handled', { tree: p(node('x')), options: { handlers: { x: { object: true } } } });
for (const [name, v] of [['an array', arr(['b'])], ['an empty array', arr([])], ['bytes', u8([98])], ['empty bytes', u8([])],
  ['a number', 5], ['null', null], ['a string', ' b'], ['another string', 'b']]) {
  add('handler returns ' + name + ' where its start is encoded', {
    tree: p(em(text(' a ')), node('x')),
    options: { handlers: { x: { h: 'x', peek: 'k' } } },
    scripts: { x: { ops: [], ret: { value: v } }, k: { ops: [], ret: { value: ' ' } } },
  });
}
add('state safe after a backslash', {
  tree: p(node('x')),
  options: { handlers: { x: { h: 'x' } } },
  scripts: {
    x: {
      ops: ops(['safe', 'a', { before: '', after: '\\!' }], ['safe', 'a\\', { before: 'b', after: '\\\\' }],
        ['safe', '\\', { before: '', after: '' }], ['safe', 'a', { before: '', after: '\\\\!' }]),
      ret: 'last',
    },
  },
});
add('state indent nested', {
  tree: root(node('x')),
  options: { handlers: { x: { h: 'x' } } },
  scripts: {
    x: { ops: ops(['indent', 'a\nb\nc', 'm'], ['indent', 'd\re', 'm']), ret: 'last' },
    m: { prefix: '> ', nested: ['x', 'n', 0] },
    n: { prefix: '- ' },
  },
});
add('state indent nested longer', {
  tree: root(node('x')),
  options: { handlers: { x: { h: 'x' } } },
  scripts: {
    x: { ops: ops(['indent', 'a\nb\nc\nd', 'm']), ret: 'last' },
    m: { prefix: '> ', nested: ['x\ny\r\nz', 'n', 1] },
    n: { prefix: '- ' },
  },
});
// A map function that throws (its nested indentLines is given a symbol, which the expression cannot make a string)
// leaves the search of the outer value in the middle: the module's expression keeps its lastIndex, which the oracle
// sets back and records, so that the cases after this one are not searched from there.
add('state indent left in the middle of a value', {
  tree: root(node('x')),
  options: { handlers: { x: { h: 'x' } } },
  scripts: {
    x: { ops: ops(['indent', 'ab\ncd\nef', 'm']), ret: 'last' },
    m: { prefix: '> ', nested: [sym('s'), 'n', 0] },
    n: { prefix: '- ' },
  },
});
// The first line ending of this value is before the lastIndex that the case above leaves (3): a search from there
// would find none, and give the value as one line.
add('state indent after a value left in the middle', {
  tree: root(node('x')),
  options: { handlers: { x: { h: 'x' } } },
  scripts: { x: { ops: ops(['indent', 'a\nb', 'n']), ret: 'last' }, n: { prefix: '- ' } },
});
add('list default in faked list items', {
  tree: root(parent('x', [item([])])),
  options: { handlers: { x: { h: 'x' } } },
  scripts: { x: { ops: ops(['setState', 'stack', ['listItem', 'list', 'listItem']], ['state'], ['default', 'list']), ret: 'last' } },
});
add('handler returns a string with a carriage return', { tree: node('x'), options: { handlers: { x: { h: 'x' } } }, scripts: { x: { ops: [], ret: { value: 'a\r' } } } });
add('join returns minus two and a half', {
  tree: root(p(text('a')), p(text('b'))),
  options: { join: ['j'] },
  scripts: { j: { ops: [], ret: { value: -2.5 } } },
});
add('unsafe before non-ASCII', { tree: p(text('éb\u{1F600}bxb')), options: { unsafe: [{ character: 'b', before: 'é|\u{1F600}' }] } });
add('unsafe after non-ASCII', { tree: p(text('béb\u{1F600}bx')), options: { unsafe: [{ character: 'b', after: 'é|\u{1F600}' }] } });
add('tracker after html after eol', {
  tree: p(text('ab\ncd\n'), html('<b>'), node('x')),
  options: { handlers: { x: { h: 'x' } } },
  scripts: { x: { ops: [['info']], ret: { value: 'x' } } },
});
add('link autolink upper-case protocol', { tree: p(link('HTTP://A.B', [text('HTTP://A.B')])) });
add('link autolink long s protocol', { tree: p(link('ſx:y', [text('ſx:y')])) });
add('link autolink kelvin protocol', { tree: p(link('Kx:y', [text('Kx:y')])) });
add('list default in faked first list items', {
  tree: root(list([item([list([item([parent('x', [item([])])])])])])),
  options: { handlers: { x: { h: 'x' } } },
  scripts: { x: { ops: ops(['state'], ['default', 'list']), ret: 'last' } },
});

// Decisions that the mutation check found no case to tell apart.
add('options unsafe keeps the defaults', { tree: p(text('a*bq')), options: { unsafe: [{ character: 'q' }] } });
add('asterisk before a letter at a break outside phrasing', { tree: root(text('*axq')) });
add('state safe in a reference in phrasing', {
  tree: p(node('x')),
  options: { handlers: { x: { h: 'x' } } },
  scripts: {
    x: {
      ops: ops(['enter', 'reference'], ['safe', 'a_b', { before: 'c', after: 'd' }], ['exit'],
        ['enter', 'label'], ['safe', 'a_b', { before: 'c', after: 'd' }], ['exit']),
      ret: 'last',
    },
  },
});
add('state association of falsy labels', {
  tree: p(node('x', [['label', 0]]), node('x', [['label', null]]), node('x', [['label', false], ['identifier', '']]), node('x', [['label', NaN_]])),
  options: { handlers: { x: { h: 'x' } } },
  scripts: { x: { ops: ops(['assoc']), ret: { value: 'x' } } },
});
add('html after an eol with a handler of its own', {
  tree: p(text('a\n'), html('<b>')),
  options: { handlers: { html: { h: 'h' } } },
  scripts: { h: { ops: [['info']], ret: { value: '<b>' } } },
});
add('attention encoded after once', { tree: p(em(text('ax')), text('by'), text('bz')), options: { emphasis: '_' } });
add('emphasis after a longer before', {
  tree: p(parent('x', [em(text('b'))])),
  options: { emphasis: '_', handlers: { x: { h: 'x' } } },
  scripts: { x: { ops: ops(['phrasing', { before: 'a ', after: ' ' }]), ret: 'last' } },
});
add('peek of a symbol type with a handler of its name', {
  tree: p(text('x&'), node(sym('q'))),
  options: { handlers: { 'Symbol(q)': { h: 's' } } },
  scripts: { s: { ops: [], ret: { value: 'qq' } } },
});
add('inline code of spaces around a tab', { tree: p(inline(' \t ')) });
add('link one-letter protocol', { tree: p(link('a:b', [text('a:b')])) });
add('link autolink with an angle bracket', { tree: p(link('ab:c>d', [text('ab:c>d')])) });
add('link url with DEL', { tree: p(link('a\u007fb', [text('t')])) });
add('host definition titled', { tree: host('d', [['type', 'definition'], ['identifier', 'a'], ['url', 'u'], ['title', 't']]) });
add('state default peeks', {
  tree: p(parent('x', [text('a')], [['alt', 'a'], ['identifier', 'i'], ['referenceType', 'full']])),
  options: { handlers: { x: { h: 'x' } } },
  scripts: { x: { ops: ops(['defaultPeek', 'inlineCode'], ['defaultPeek', 'imageReference'], ['defaultPeek', 'linkReference']), ret: 'last' } },
});
add('list default without a parent after a list', {
  tree: parent('x', [item([p(text('aqz'))])]),
  options: { bullet: '-', handlers: { x: { h: 'x' } } },
  scripts: { x: { ops: ops(['setState', 'bulletLastUsed', '-'], ['default', 'list']), ret: 'last' } },
});
add('unsafe after present empty', { tree: p(text('aq*b')), options: { unsafe: [{ character: 'q', after: '', inConstruct: 'phrasing' }] } });
add('info in a block quote and a list item', {
  tree: root(quote(p(text('aé'), node('x'), text('\nbé'), node('x'))), list([item([p(text('é'), node('x'))])])),
  options: { handlers: { x: { h: 'x' } } },
  scripts: { x: { ops: [['info']], ret: { value: 'x' } } },
});
add('indentLines replaced inside a block quote', {
  tree: root(quote(node('x')), quote(p(text('a')))),
  options: { handlers: { x: { h: 'x' } } },
  scripts: { x: { ops: ops(['setState', 'indentLines', 'replaced']), ret: { value: 'x' } } },
});
add('indentLines replaced inside a list item', {
  tree: list([item([node('x')]), item([p(text('a'))])]),
  options: { handlers: { x: { h: 'x' } } },
  scripts: { x: { ops: ops(['setState', 'indentLines', 'replaced']), ret: { value: 'x' } } },
});
add('host children peeked by an object handler', {
  tree: obj([['type', 'paragraph'], ['children', host('c', [['length', 2], ['0', text('a')], ['1', node('x')]])]]),
  options: { handlers: { x: { object: true } } },
});
for (const [name, field, next] of [['handle removed', 'handle', text('b')], ['handlers removed', 'handlers', text('b')],
  ['handlers removed before a symbol type', 'handlers', node(sym('q'))]]) {
  add(name + ' before a peek', {
    tree: obj([['type', 'paragraph'], ['children', host('c', [['length', 3], ['0', node('x')], ['1', text('a')], ['2', next]])]]),
    options: { handlers: { x: { h: 'x' } } },
    scripts: { x: { ops: ops(['setState', field, null]), ret: { value: 'x' } } },
  });
}
for (const [name, type] of [['an object', obj([])], ['an object with a toString of its own', obj([['toString', FN]])],
  ['an array', arr([1])], ['bytes', u8([1])], ['a number', 5], ['null', null], ['true', true], ['undefined', U],
  ['a BigInt', big(1)], ['an object with a constructor of its own', obj([['constructor', 5]])],
  ['an object with a function as its constructor', obj([['constructor', FN]])], ['a host object', host('t', [['a', 1]])],
  // V8 writes a symbol whose description is longer than 128 units as its first 56 and its last 56.
  ['a symbol of 128 units', sym('q'.repeat(72) + 'r'.repeat(56))], ['a symbol of 129 units', sym('q'.repeat(73) + 'r'.repeat(56))],
  ['a symbol of 100 units that are no ASCII', sym('é'.repeat(100))]]) {
  add('handlers removed before a peek of a type that is ' + name, {
    tree: p(node('x'), text('a'), node(type)),
    options: { handlers: { x: { h: 'x' } } },
    scripts: { x: { ops: ops(['setState', 'handlers', null]), ret: { value: 'x' } } },
  });
}
add('peek of a type every object inherits as the after of the child before it', {
  tree: p(node('x'), node('toString')),
  options: { handlers: { x: { h: 'x' } } },
  scripts: { x: { ops: [['info']], ret: { value: 'x' } } },
});

// The value that V8's TypeError of the in operator names: a child of a heading that is a symbol (a long description
// is shortened as above).
add('heading with a child that is a symbol', { tree: heading(1, sym('s')) });
add('heading with a child that is a symbol of 129 units', { tree: heading(1, sym('q'.repeat(73) + 'r'.repeat(56))) });

// Where an expression searches beside the half of an astral character, or from inside one (found by the review). A
// pattern of a caller's with a negated class meets the half that containerPhrasing keeps as before, or peeks as after;
// inline code's value gets one unit shorter under the expression's lastIndex when a CR LF becomes a space, which puts
// the next search between the two halves of an astral character that follows the match.
const colon = { character: ':', before: '[^:]', after: '[A-Za-z]', inConstruct: 'phrasing' };
add('unsafe negated class before, after the half of an astral character', { tree: p(text('a\u{1F600}'), text(':bcd')), options: { unsafe: [colon] } });
add('unsafe negated class before, after an astral character', { tree: p(text('a\u{1F600}:bcd :e')), options: { unsafe: [colon] } });
add('unsafe negated class after, before the half of an astral character', {
  tree: p(text('a:'), text('\u{1F600}bq')),
  options: { unsafe: [{ character: ':', after: '[^x]', inConstruct: 'phrasing' }] },
});
add('inline code crlf then an astral character and another break', { tree: p(inline('a\r\n#\u{1F600}\n#b')) });
add('inline code crlf then a dash, an astral character and another break', { tree: p(inline('x\r\n- \u{1F600} a\n- \u{1F600} b')) });
add('inline code crlf then two astral characters and more breaks', { tree: p(inline('a\r\n#\u{1F600}\u{1F600}\n#b\n#\u{1F600}')) });

// Join functions from callers.
for (const [name, v] of [['undefined', U], ['null', null], ['true', true], ['one', 1], ['false', false], ['zero', 0],
  ['two', 2], ['minus one', -1], ['minus two', -2], ['half', 0.5], ['NaN', NaN_], ['Infinity', INF], ['huge', 1e10],
  ['string', '1'], ['object', obj([])], ['bigint', big(1)]]) {
  add('join returns ' + name, {
    tree: root(p(text('a')), p(text('b')), list([item([p(text('c'))])]), code('d')),
    options: { join: ['j'], fences: false },
    scripts: { j: { ops: [['counts']], ret: { value: v } } },
  });
}
add('join sees state', {
  tree: list([item([p(text('a')), p(text('b'))])]),
  options: { join: ['j'] },
  scripts: { j: { ops: [['state']], ret: { value: U } } },
});

// Unsafe patterns from callers.
add('unsafe character', { tree: p(text('a|b')), options: { unsafe: [{ character: '|' }] } });
add('unsafe character regex special', { tree: p(text('a.b+c?d(e)f')), options: { unsafe: [{ character: '.' }, { character: '+' }, { character: '?' }] } });
add('unsafe before', { tree: p(text('ab cb')), options: { unsafe: [{ character: 'b', before: 'a' }] } });
add('unsafe after', { tree: p(text('ab ac')), options: { unsafe: [{ character: 'a', after: 'c' }] } });
add('unsafe at break', { tree: p(text('a\n%b')), options: { unsafe: [{ character: '%', atBreak: true }] } });
add('unsafe at break inline code', { tree: p(inline('a\n%b\r\n%c')), options: { unsafe: [{ character: '%', atBreak: true }] } });
add('unsafe in construct', { tree: p(text('a%'), em(text('b%'))), options: { unsafe: [{ character: '%', inConstruct: 'emphasis' }] } });
add('unsafe not in construct', { tree: p(text('a%'), em(text('b%'))), options: { unsafe: [{ character: '%', notInConstruct: ['emphasis'] }] } });
add('unsafe in construct list', { tree: p(text('a%'), em(text('b%'))), options: { unsafe: [{ character: '%', inConstruct: ['emphasis', 'strong'] }] } });
add('unsafe in construct empty', { tree: p(text('a%')), options: { unsafe: [{ character: '%', inConstruct: [] }] } });
add('unsafe in construct empty string', { tree: p(text('a%')), options: { unsafe: [{ character: '%', inConstruct: '' }] } });
add('unsafe in construct null', { tree: p(text('a%')), options: { unsafe: [{ character: '%', inConstruct: null }] } });
add('unsafe encode', { tree: p(text('aéb')), options: { unsafe: [{ character: 'é' }] } });
add('unsafe astral', { tree: p(text('a\u{1F600}b')), options: { unsafe: [{ character: '\u{1F600}' }] } });
add('unsafe before present undefined', { tree: p(text('a%')), options: { unsafe: [{ character: '%', before: U }] } });
add('unsafe before empty', { tree: p(text('a%')), options: { unsafe: [{ character: '%', before: '' }] } });
add('unsafe before null', { tree: p(text('a%')), options: { unsafe: [{ character: '%', before: null }] } });
add('unsafe after present undefined', { tree: p(text('a%b')), options: { unsafe: [{ character: '%', after: U }] } });
add('unsafe before number', { tree: p(text('5%')), options: { unsafe: [{ character: '%', before: 5 }] } });
add('unsafe null', { tree: p(text('a')), options: { unsafe: [null] } });
add('unsafe null in inline code', { tree: p(inline('a')), options: { unsafe: [null] } });
add('unsafe null in break', { tree: p(text('a'), brk(), text('b')), options: { unsafe: [null] } });
add('unsafe adjacent escapes', { tree: p(text('%%a')), options: { unsafe: [{ character: '%', after: '%' }, { character: '%', before: '%' }] } });
add('unsafe after then before', { tree: p(text('a%%b')), options: { unsafe: [{ character: '%', after: '%' }, { character: '%' }] } });

// Hosts: nodes that log every `in` check, own-property check and read.
const hostText = (id, value) => host(id, [['type', 'text'], ['value', value]]);
add('host paragraph', { tree: host('p', [['type', 'paragraph'], ['children', arr([hostText('t', 'a*b'), hostText('u', 'c')])]]) });
add('host root', { tree: host('r', [['type', 'root'], ['children', arr([host('p', [['type', 'paragraph'], ['children', arr([hostText('t', 'a')])]])])]]) });
add('host values change', { tree: p(host('t', [['type', 'text'], ['value', 'a', 'b', 'c']]), text('x')) });
add('host type changes', { tree: p(text('a'), host('t', [['type', 'emphasis', 'text', 'text'], ['value', 'q'], ['children', arr([text('b')])]]), text('c')) });
add('host heading', { tree: host('h', [['type', 'heading'], ['depth', 2], ['children', arr([hostText('t', 'a\nb')])]]) });
add('host code', { tree: host('c', [['type', 'code'], ['value', 'a\nb'], ['lang', 'js'], ['meta', 'm']]) });
add('host code indented', { tree: host('c', [['type', 'code'], ['value', 'a']]), options: { fences: false } });
add('host link', { tree: p(host('l', [['type', 'link'], ['url', 'http://a.b'], ['children', arr([hostText('t', 'http://a.b')])]])) });
add('host link titled', { tree: p(host('l', [['type', 'link'], ['url', 'a b'], ['title', 't'], ['children', arr([hostText('t', 'x')])]])) });
add('host image', { tree: p(host('i', [['type', 'image'], ['url', 'u'], ['alt', 'a'], ['title', 't']])) });
add('host definition', { tree: host('d', [['type', 'definition'], ['identifier', 'a&amp;'], ['url', '']]) });
add('host references', {
  tree: p(host('l', [['type', 'linkReference'], ['referenceType', 'full'], ['label', 'a'], ['children', arr([text('b')])]]),
    host('i', [['type', 'imageReference'], ['referenceType', 'collapsed'], ['alt', 'a'], ['identifier', 'a']])),
});
add('host list', {
  tree: host('l', [['type', 'list'], ['ordered', true], ['start', 3], ['spread', false],
    ['children', arr([host('i', [['type', 'listItem'], ['spread', true], ['children', arr([p(text('a'))])]]), item([hr()])])]]),
  options: { listItemIndent: 'mixed' },
});
add('host list unordered', {
  tree: host('l', [['type', 'list'], ['children', arr([host('i', [['type', 'listItem'], ['children', arr([hr()])]])])]]),
});
add('host inline code', { tree: p(host('c', [['type', 'inlineCode'], ['value', 'a`b\n#']])) });
add('host html', { tree: p(text('a\n'), host('h', [['type', 'html'], ['value', '<b>']])) });
add('host blockquote', { tree: host('q', [['type', 'blockquote'], ['children', arr([p(text('a'))])]]) });
add('host emphasis', { tree: p(text('a'), host('e', [['type', 'emphasis'], ['children', arr([text(' b')])]]), text('c')) });
add('host children', { tree: obj([['type', 'paragraph'], ['children', host('c', [['length', 2], ['0', text('a')], ['1', text('b')]])]]) });
add('host children in flow', { tree: obj([['type', 'blockquote'], ['children', host('c', [['length', 2], ['0', p(text('a'))], ['1', p(text('b'))]])]]) });
add('host children of root', { tree: obj([['type', 'root'], ['children', host('c', [['length', 1], ['0', p(text('a'))]])]]) });
add('host parent spread', {
  tree: host('l', [['type', 'list'], ['spread', true, 'x'], ['children', arr([item([p(text('a')), p(text('b'))]), item([p(text('c'))])])]]),
});
add('host join reads', {
  tree: root(host('a', [['type', 'paragraph'], ['children', arr([text('a')])]]), host('b', [['type', 'code'], ['value', 'x']])),
  options: { fences: false },
});
add('host thematic break', { tree: host('t', [['type', 'thematicBreak']]) });
add('host break', { tree: p(text('a'), host('b', [['type', 'break']]), text('c')) });
add('host strong', { tree: p(host('s', [['type', 'strong'], ['children', arr([text('a')])]])) });

// Trees that hold themselves (only the RangeError is compared).
add('overflow root', { tree: obj([['type', 'root'], ['children', arr([ref('r')])]], 'r'), overflow: true });
add('overflow paragraph', { tree: obj([['type', 'paragraph'], ['children', arr([ref('p')])]], 'p'), overflow: true });
add('overflow blockquote', { tree: obj([['type', 'blockquote'], ['children', arr([ref('q')])]], 'q'), overflow: true });
add('overflow link', { tree: obj([['type', 'link'], ['url', 'x'], ['children', arr([ref('l')])]], 'l'), overflow: true });
add('overflow heading', { tree: obj([['type', 'heading'], ['depth', 1], ['children', arr([ref('h')])]], 'h'), overflow: true });

// ---- random trees -----------------------------------------------------------------------------------------------------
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
const r = rng(20261202);
const pick = list => list[Math.floor(r() * list.length)];
const alphabet = ['a', 'b', ' ', '  ', '\t', '\n', '\r\n', '\r', '*', '**', '_', '`', '``', '#', '# ', '-', '- ', '+',
  '1.', '1)', '12. ', '[', ']', '(', ')', '![', '<', '>', '&', '&amp;', '&#x41;', '\\', '~', '~~~', '=', '|', '\u{1F600}',
  'é', ' ', ':', '"', "'", 'http://a.b', 'mailto:a@b.c', '@', '.', '!', '{', '}', '<div>', '<!--', '　'];
// randomString is "" or at least 4 characters (short strings, which hand-made cases cover, are where whole
// specification examples would be).
function randomString(max) {
  const n = Math.floor(r() * (max + 1));
  let s = '';
  for (let i = 0; i < n; i++) s += pick(alphabet);
  while (s !== '' && s.length < 4) s += pick(alphabet);
  return s;
}
function randomPhrasing(depth) {
  const kinds = ['text', 'text', 'text', 'emphasis', 'strong', 'inlineCode', 'break', 'link', 'linkReference', 'image',
    'imageReference', 'html'];
  const kind = depth > 3 ? 'text' : pick(kinds);
  const children = () => Array.from({ length: Math.floor(r() * 3) }, () => randomPhrasing(depth + 1));
  switch (kind) {
    case 'text':
      return text(randomString(4));
    case 'emphasis':
      return em(...children());
    case 'strong':
      return strong(...children());
    case 'inlineCode':
      return inline(randomString(3));
    case 'break':
      return brk();
    case 'link':
      return r() < 0.3 ? link('http://a.b', [text('http://a.b')]) : link(randomString(2), children(), r() < 0.5 ? undefined : randomString(2));
    case 'linkReference':
      return linkRef(children(), [['identifier', randomString(2)], ['label', randomString(2)], ['referenceType', pick(['full', 'collapsed', 'shortcut'])]]);
    case 'image':
      return image(randomString(2), randomString(2), r() < 0.5 ? undefined : randomString(2));
    case 'imageReference':
      return imageRef([['alt', randomString(2)], ['identifier', randomString(2)], ['referenceType', pick(['full', 'collapsed', 'shortcut'])]]);
    default:
      return html(randomString(2));
  }
}
function randomFlow(depth) {
  const kinds = ['paragraph', 'paragraph', 'heading', 'code', 'blockquote', 'list', 'thematicBreak', 'html', 'definition'];
  const kind = depth > 3 ? 'paragraph' : pick(kinds);
  const phrasing = () => Array.from({ length: 1 + Math.floor(r() * 3) }, () => randomPhrasing(0));
  const flow = () => Array.from({ length: Math.floor(r() * 3) }, () => randomFlow(depth + 1));
  switch (kind) {
    case 'paragraph':
      return p(...phrasing());
    case 'heading':
      return heading(1 + Math.floor(r() * 6), ...phrasing());
    case 'code':
      return code(randomString(4), r() < 0.5 ? [] : [['lang', randomString(1)], ['meta', randomString(2)]]);
    case 'blockquote':
      return quote(...flow());
    case 'list':
      return list(Array.from({ length: 1 + Math.floor(r() * 3) }, () => item(flow(), [['spread', r() < 0.5]])),
        [['ordered', r() < 0.5], ['start', Math.floor(r() * 12)], ['spread', r() < 0.5]]);
    case 'thematicBreak':
      return hr();
    case 'html':
      return html(randomString(3));
    default:
      return def([['identifier', randomString(2)], ['label', randomString(2)], ['url', randomString(2)], ['title', randomString(1)]]);
  }
}
const randomOptionValues = {
  bullet: ['+', '-'], bulletOrdered: ['.', ')'], emphasis: ['_'], strong: ['_'], fence: ['`', '~'],
  fences: [true, false], listItemIndent: ['one', 'tab', 'mixed'], quote: ['"', "'"], rule: ['-', '_'],
  setext: [true, false], closeAtx: [true, false], ruleSpaces: [true, false], tightDefinitions: [true, false],
  incrementListMarker: [true, false], resourceLink: [true, false],
};
for (let i = 0; i < 600; i++) {
  const options = {};
  for (const [k, values] of Object.entries(randomOptionValues)) if (r() < 0.3) options[k] = pick(values);
  if (options.bullet && r() < 0.5) options.bulletOther = options.bullet === '+' ? '-' : '+';
  add('random ' + i, { tree: root(...Array.from({ length: 1 + Math.floor(r() * 4) }, () => randomFlow(0))), options });
}

// ---- zwitch -----------------------------------------------------------------------------------------------------------
const zwitchCases = [];
function addZwitch(name, c) {
  if (zwitchCases.some(x => x.name === name)) throw new Error('two zwitch cases named ' + name);
  zwitchCases.push({ name, ...c });
}
const zfns = { a: { ret: 'A' }, b: { ret: 'B' }, i: { ret: 'I' }, u: { ret: 'U' }, t: { throw: 'boom' }, n: { ret: U } };
const zvalues = [U, null, 0, 1, '', 'x', 'type', true, FN, obj([]), obj([['type', 'a']]), obj([['type', 'b']]),
  obj([['type', 'c']]), obj([['type', U]]), obj([['type', null]]), obj([['type', 5]]), obj([['type', sym('s')]]),
  obj([['type', obj([])]]), obj([['type', arr(['a'])]]), obj([['type', 'toString']]), obj([['type', 'hasOwnProperty']]),
  obj([['type', '__proto__']]), obj([['type', 'constructor']]), obj([['other', 'a']]), arr(['a']), u8([1]),
  big(1), sym('v'), host('h', [['type', 'a']]), host('g', [['other', 'a']])];
addZwitch('values', {
  key: 'type',
  options: { handlers: { a: { fn: 'a' }, b: { fn: 'b' } }, invalid: { fn: 'i' }, unknown: { fn: 'u' } },
  scripts: zfns,
  calls: zvalues.map(v => ({ this: U, args: [v] })),
});
addZwitch('values without invalid and unknown', {
  key: 'type',
  options: { handlers: { a: { fn: 'a' } } },
  scripts: zfns,
  calls: zvalues.map(v => ({ this: U, args: [v] })),
});
addZwitch('no options', { key: 'type', options: null, scripts: zfns, calls: [{ this: U, args: [obj([['type', 'a']])] }, { this: U, args: [5] }] });
addZwitch('handlers null', { key: 'type', options: { handlers: null, invalid: { fn: 'i' } }, scripts: zfns, calls: [{ this: U, args: [obj([['type', 'a']])] }] });
addZwitch('this and parameters', {
  key: 'type',
  options: { handlers: { a: { fn: 'a' } }, invalid: { fn: 'i' }, unknown: { fn: 'u' } },
  scripts: zfns,
  calls: [
    { this: obj([['t', 1]]), args: [obj([['type', 'a']]), 1, 'two', null] },
    { this: 5, args: [obj([['type', 'b']]), U] },
    { this: U, args: [] },
    { this: null, args: [5, 6, 7] },
  ],
});
addZwitch('other keys', {
  key: 'length',
  options: { handlers: { '1': { fn: 'a' }, '3': { fn: 'b' } }, unknown: { fn: 'u' }, invalid: { fn: 'i' } },
  scripts: zfns,
  calls: [{ this: U, args: ['x'] }, { this: U, args: ['abc'] }, { this: U, args: [arr([1])] }, { this: U, args: [FN] },
    { this: U, args: [obj([['length', 3]])] }, { this: U, args: [u8([1, 2, 3])] }, { this: U, args: [5] },
    { this: U, args: [''] }, { this: U, args: [0] }, { this: U, args: [arr([])] }],
});
addZwitch('the name of a function', {
  key: 'name',
  options: { handlers: { '': { fn: 'a' }, undefined: { fn: 'b' } }, unknown: { fn: 'u' }, invalid: { fn: 'i' } },
  scripts: zfns,
  calls: [{ this: U, args: [FN] }, { this: U, args: [obj([['name', U]])] }, { this: U, args: [obj([['name', '']])] }, { this: U, args: ['x'] }],
});
addZwitch('index keys past the end', {
  key: '1',
  options: { handlers: { b: { fn: 'b' } }, unknown: { fn: 'u' }, invalid: { fn: 'i' } },
  scripts: zfns,
  calls: [{ this: U, args: ['a'] }, { this: U, args: ['ab'] }, { this: U, args: [arr(['a'])] }, { this: U, args: [arr(['a', 'b'])] },
    { this: U, args: [u8([1])] }, { this: U, args: [u8([1, 98])] }, { this: U, args: ['\u{1F600}'] }],
});
addZwitch('index keys past the end of non-ASCII strings', {
  key: '1',
  options: { handlers: { b: { fn: 'b' } }, unknown: { fn: 'u' }, invalid: { fn: 'i' } },
  scripts: zfns,
  calls: [{ this: U, args: ['é'] }, { this: U, args: ['éb'] }],
});
addZwitch('index keys past the end of an astral character', {
  key: '2',
  options: { handlers: { b: { fn: 'b' } }, unknown: { fn: 'u' }, invalid: { fn: 'i' } },
  scripts: zfns,
  calls: [{ this: U, args: ['\u{1F600}'] }, { this: U, args: ['\u{1F600}b'] }],
});
addZwitch('symbol types', {
  key: 'type',
  options: { handlers: { 'Symbol(s)': { fn: 'a' }, s: { fn: 'b' } }, unknown: { fn: 'u' } },
  scripts: zfns,
  calls: [{ this: U, args: [obj([['type', sym('s')]])] }, { this: U, args: [obj([['type', 'Symbol(s)']])] }],
});
addZwitch('a handler undefined with unknown', {
  key: 'type',
  options: { handlers: { a: null }, unknown: { fn: 'u' }, invalid: { fn: 'i' } },
  scripts: zfns,
  calls: [{ this: U, args: [obj([['type', 'a']])] }, { this: U, args: [obj([['type', 'b']])] }],
});
addZwitch('index keys', {
  key: '0',
  options: { handlers: { a: { fn: 'a' } }, unknown: { fn: 'u' }, invalid: { fn: 'i' } },
  scripts: zfns,
  calls: [{ this: U, args: ['a'] }, { this: U, args: [arr(['a'])] }, { this: U, args: [u8([97])] }, { this: U, args: [obj([['0', 'a']])] }],
});
addZwitch('handlers that are no functions', {
  key: 'type',
  options: { handlers: { five: { value: 5 }, zero: { value: 0 }, string: { value: 'x' }, object: { value: obj([]) }, nul: { value: null }, undef: null } },
  scripts: zfns,
  calls: ['five', 'zero', 'string', 'object', 'nul', 'undef'].map(t => ({ this: U, args: [obj([['type', t]])] })),
});
addZwitch('handler throws', { key: 'type', options: { handlers: { a: { fn: 't' } } }, scripts: zfns, calls: [{ this: U, args: [obj([['type', 'a']])] }] });
addZwitch('properties set', {
  key: 'type',
  options: { handlers: { a: { fn: 'a' } } },
  scripts: zfns,
  calls: [
    { this: U, args: [obj([['type', 'b']])] },
    { set: ['unknown', { fn: 'u' }] },
    { this: U, args: [obj([['type', 'b']])] },
    { set: ['handlers', { b: { fn: 'b' } }] },
    { this: U, args: [obj([['type', 'b']])] },
    { this: U, args: [obj([['type', 'a']])] },
    { set: ['invalid', { value: 1 }] },
    { this: U, args: [5] },
    { set: ['handlers', null] },
    { this: U, args: [obj([['type', 'a']])] },
    { this: U, args: [5] },
  ],
});

// ---- longest-streak ---------------------------------------------------------------------------------------------------
const streakCases = [];
function addStreak(name, args) {
  if (streakCases.some(x => x.name === name)) throw new Error('two streak cases named ' + name);
  streakCases.push({ name, args });
}
[
  ['a', 'a'], ['aa', 'a'], ['aaba', 'a'], ['abaaab', 'a'], ['', 'a'], ['bbb', 'a'], ['`a``b```', '`'], ['a```', '``'],
  ['````', '``'], ['abab', 'ab'], ['ababab x ab', 'ab'], ['aaaa', 'aa'], ['\u{1F600}\u{1F600}x\u{1F600}', '\u{1F600}'],
  ['\u{1F600}\u{1F600}', 'a'], ['a\u{1F600}a', 'a'], ['ééé', 'é'], ['undefined', U], ['nullnull', null], ['55', 5],
  ['5', 5], ['truetrue', true], ['a', sym('s')], ['a', obj([])], ['[object Object]', obj([])], ['a', arr(['a'])],
  ['a,a', arr(['a', 'a'])], [U, 'undefined'], [U, 'u'], [null, 'l'], [5, '5'], [123, '1'], [NaN_, 'N'], [INF, 'I'],
  [true, 'r'], [obj([]), 'o'], [arr(['b', 'b']), 'b'], [arr(['b', 'b']), ','], [sym('x'), 'S'], [sym('x'), 'x'],
  [big(77), '7'], [FN, 'n'], [u8([1, 1]), '1'], ['a', U], ['a', null], ['a', 1], ['a', big(1)], ['a', FN],
].forEach(([value, sub], i) => addStreak('streak ' + i, [value, sub]));

// ---- mdast-util-phrasing ----------------------------------------------------------------------------------------------
const phrasingCases = [];
function addPhrasing(name, c) {
  if (phrasingCases.some(x => x.name === name)) throw new Error('two phrasing cases named ' + name);
  phrasingCases.push({ name, ...c });
}
['break', 'delete', 'emphasis', 'footnote', 'footnoteReference', 'image', 'imageReference', 'inlineCode', 'inlineMath',
  'link', 'linkReference', 'mdxJsxTextElement', 'mdxTextExpression', 'strong', 'text', 'textDirective', 'html',
  'paragraph', 'root', 'heading', 'list', 'Text', '', 'textDirective ', 'toString'].forEach(t =>
  addPhrasing('type ' + JSON.stringify(t), { args: [node(t)] }));
[U, null, 0, 'text', true, FN, arr([]), obj([]), obj([['type', U]]), obj([['type', 5]]), obj([['type', sym('t')]]),
  obj([['type', obj([])]]), big(1), sym('s'), u8([1])].forEach((v, i) => addPhrasing('value ' + i, { args: [v] }));
addPhrasing('host text', { args: [host('h', [['type', 'text']])] });
addPhrasing('host html', { args: [host('h', [['type', 'html']])] });
addPhrasing('host changing type', { args: [host('h', [['type', 'x', 'y', 'z', 'strong', 'q']])] });
addPhrasing('host no type', { args: [host('h', [['value', 'x']])] });
addPhrasing('extra arguments', { args: [node('text'), 1, obj([['type', 'root'], ['children', arr([])]])] });

// emit writes the cases with one entry per line for the lists.
function emit(o) {
  const lines = ['{'];
  const keys = Object.keys(o);
  keys.forEach((k, i) => {
    const comma = i < keys.length - 1 ? ',' : '';
    const v = o[k];
    if (Array.isArray(v) && v.length > 0) {
      lines.push(' ' + JSON.stringify(k) + ': [');
      v.forEach((w, j) => lines.push('  ' + JSON.stringify(w) + (j < v.length - 1 ? ',' : '')));
      lines.push(' ]' + comma);
    } else {
      lines.push(' ' + JSON.stringify(k) + ': ' + JSON.stringify(v) + comma);
    }
  });
  lines.push('}');
  return lines.join('\n') + '\n';
}

process.stdout.write(emit({
  comment: [
    'Cases of parity/oracle_mdast_to_markdown.cjs, written by tools/gen_mdast_to_markdown_cases.cjs (do not edit).',
    'The case language is documented in internal/tomarkdownspec/spec.go.',
  ],
  corpus: '../micromark-parse/cases.json',
  optionSets,
  randomOptionSets,
  cases,
  zwitch: zwitchCases,
  longestStreak: streakCases,
  phrasing: phrasingCases,
}));
