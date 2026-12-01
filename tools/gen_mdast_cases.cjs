// Generates parity/mdast/cases.json, the cases of parity/oracle_mdast.cjs (mdast-util-from-markdown 2.0.3,
// mdast-util-to-string 4.0.0 and unist-util-stringify-position 4.0.0). The case language is documented in
// internal/mdastspec/spec.go.
// Run: node tools/gen_mdast_cases.cjs > parity/mdast/cases.json
'use strict';

// ---- the value language ---------------------------------------------------------------------------------------------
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

// ---- fromMarkdown: bytes and syntax extensions ----------------------------------------------------------------------
const hex = s => Buffer.from(s, 'utf8').toString('hex');
const bytes = [
  { hex: hex('# a *b*\n\n- c\n'), encoding: null },
  { hex: hex('# a *b*\n\n- c\n'), encoding: 'utf-8' },
  { hex: hex('a\r\nb\rc'), encoding: 'utf8' },
  { hex: hex('a\r\nb\rc'), encoding: ' UTF-8 ' },
  { hex: hex('x'), encoding: 'unicode-1-1-utf-8' },
  { hex: 'efbbbf' + hex('a *b*'), encoding: null },
  { hex: 'efbbbfefbbbf' + hex('a'), encoding: 'utf-8' },
  { hex: 'ff' + hex(' a ') + 'c3', encoding: null },
  { hex: hex('\u{1F600} *é*'), encoding: null },
  { hex: hex('`a\u0000b`'), encoding: null },
  { hex: '', encoding: null },
  { hex: hex('a'), encoding: 'latin2-x' },
];

// Documents for the syntax configurations: something of every construct the configurations turn off.
const syntaxDocs = [
  'a *b* **c** _d_',
  '    code\n\n```js\nfenced\n```',
  '# atx\n\nsetext\n===',
  '<div>\nx\n</div>\n\na <b> c <http://d.e> <f@g.h>',
  '&amp; &#65; \\* \\',
  '- a\n- b\n\n1. c',
  '> quote\n> more',
  '`code` text',
  '[a]: b\n\n[a] [c](d) ![e](f)',
  'a\\\nb  \nc\n\n***',
  'a %b% c',
];
const syntax = [
  ...[
    ['codeIndented'], ['codeFenced', 'codeText'], ['attention'], ['headingAtx', 'setextUnderline'],
    ['htmlFlow', 'htmlText', 'autolink'], ['characterReference', 'characterEscape'], ['list'], ['blockQuote'],
    ['definition'], ['hardBreakEscape', 'thematicBreak'], ['labelStartLink', 'labelStartImage'], ['labelEnd'],
  ].map(disable => ({ disable, docs: syntaxDocs })),
  {
    percent: true,
    docs: [...syntaxDocs, '%%', '%a', 'a %b\nc% d', '*%a%*', '[%a%](b)', '`%a%`', '%a%%b%', '%a *b* c%', '\\%a%'],
  },
  { percent: true, disable: ['attention'], docs: ['*%a%* %*b*%'] },
  { dollar: true, docs: ['$ab', 'a\n\n$b', '$a\nb', '$', '$a\n\n$b c', '> $a', '- $a', '$a\n', '$a\r\n\r\n'] },
  // prepareList reads a container's type and a blank line's: here they come together, which micromark's own
  // constructs never give (an item whose first blank line is the first line ending before the next item; a container
  // right after an item's marker, followed by a blank line).
  { caret: true, docs: ['- ^^\n- b', '- ^^\n  a\n- b', '^^', 'a\n\n^^', '> ^^', '1. ^^\n\n   c\n2. d', '- x\n  ^^\n- y', '^'] },
  // prepareList forgets an item's marker at a blank line, so that a later one counts: a second blank line right after
  // one at the marker, with nothing but prefixes between, is what shows it, and only the cases' construct at @ gives
  // one (the item of the first document is spread by its second @; that of the second document is not spread).
  { blank: true, docs: ['- @@\n  a\n- b', '- @\n  a\n- b', '@@@', '- a\n  @@\n- b', '> - @@\n>   a', '@a'] },
];

// Lists, for what prepareList does: blank lines between, in and after items, at the start of an item, in nested
// lists and in block quotes, lazy and indented lines, and line endings of every kind. They are parsed without
// extensions (a syntax configuration of none), and each again with handles that log every line ending's token (its
// type is what prepareList retypes) and the stack when it comes (an item's exit is put before its trailing line
// endings).
const listDocs = [
  '- a\n- b',
  '- a\n\n- b',
  '- a\n\n\n- b',
  '- a\n\n  b\n\n- c',
  '- a\n\n  b\n- c',
  '- a\n  \n- b',
  '- a\n  \n  b',
  '-\n\n- b',
  '-\n  a\n- b',
  '1.\n   a\n2. b',
  '1.\n\n   a',
  '1. a\n\n2. b\n3. c',
  '- a\n  - b\n\n  - c\n- d',
  '- a\n  - b\n\n- c',
  '> - a\n>\n> - b',
  '- > a\n\n  > b\n- c',
  '- > a\n>\n- b',
  '- a\n\n      code\n- b',
  '- ```\n  a\n  ```\n\n- b',
  '- ab\n\n\n',
  '- a\n\n- b\n\n',
  '* x\n*\n\n* y',
  '- a\n -  b\n  - c',
  '1) a\n\n   b\n2) c\n\n\n3) d',
  '- a\n\t\n- b',
  '10. a\n\n    b\n11. c',
  '- a\r\n\r\n- b\r\n',
  '- a\r\r- b',
  '- a\nlazy\n\n- b',
  '> - a\n> \n> - b\n\nc',
  '- - a\n\n  - b',
  '- a\n\n  > b\n\n- c',
  '1. a\n\n   1. b\n\n   2. c\n\n2. d',
  '- a\n    \n- b',
  '- a\n\n- b\n\n  c\n\n- d',
  '- > a\n\n- b',
  '- -\n\n  a\n- b',
];
syntax.push({ docs: listDocs });

// ---- fromMarkdown: scripted mdast extensions --------------------------------------------------------------------
const cases = [];
function add(name, c) {
  if (cases.some(x => x.name === name)) throw new Error('two cases named ' + name);
  cases.push({ name, ...c });
}

// Extensions and their handles.
add('enter replaced', {
  doc: '# a\n\nb *c*',
  mdast: [{ enter: { paragraph: 'p' } }],
  scripts: { p: [['enter', parent('para')], ['stack'], ['tokens']] },
});
add('every data token logged', {
  doc: 'a *b* `c`\n\n- d\n\n<x>\ny',
  mdast: [{ exit: { data: 'd', codeTextData: 'd', htmlFlowData: 'h' } }],
  scripts: {
    d: [['token'], ['slice'], ['call', 'exit', 'htmlTextData']],
    h: [['token'], ['call', 'exit', 'htmlTextData']],
  },
});
add('slices with tabs expanded', {
  doc: '\ta\tb\n\n    c\td\n\n- \te',
  mdast: [{ exit: { codeFlowValue: 'v', data: 'w', linePrefix: 'x', listItemPrefixWhitespace: 'x' } }],
  scripts: {
    v: [['slice'], ['slice', true], ['call', 'exit', 'htmlFlowData']],
    w: [['slice', true], ['call', 'exit', 'htmlTextData']],
    x: [['token'], ['slice'], ['slice', true]],
  },
});
add('spread of lists and items', {
  doc: '- x\n- y\n\n- z\n\n1. d\n2. e\n\n  f\n\n* g\n\n  > h',
  mdast: [{ exit: { listItem: 'li', listOrdered: 'lo', listUnordered: 'lo' } }],
  scripts: { li: [['token'], ['call', 'exit', 'paragraph']], lo: [['token'], ['call', 'exit', 'blockQuote']] },
});
add('types that can contain line endings', {
  doc: '[a\nb](c)\n\n> d\ne\n\n# f\n\n*g\nh*',
  mdast: [{ canContainEols: ['link', 'blockquote', 'root'] }],
});
add('line endings in a type that cannot', {
  doc: '*a\nb* **c\nd**',
  mdast: [{ canContainEols: [] }, { exit: { emphasis: 'e' } }],
  scripts: { e: [['top', 1], ['call', 'exit', 'strong']] },
});
add('nested lists of extensions', {
  doc: '*a*',
  mdast: [null, [{ exit: { emphasis: 'e1' } }, [{ exit: { emphasis: 'e2' } }, null]],
    { enter: null, exit: null, canContainEols: null, transforms: null }],
  scripts: { e1: [['token']], e2: [['token'], ['call', 'exit', 'strong']] },
});
add('an extension of no handles', { doc: 'a', mdast: [{}, [], [[]]] });
add('a handle that is undefined', { doc: 'a', mdast: [{ enter: { paragraph: null } }] });
add('a handle that is undefined for a later token', { doc: 'a\n\n***', mdast: [{ exit: { thematicBreak: null } }] });
add('handles of a type micromark does not make', {
  doc: 'a',
  mdast: [{ enter: { nope: 'x' }, exit: { nope: 'x', constructor: 'x', toString: 'x' } }],
  scripts: { x: [['throw', 'never']] },
});

// Transforms.
add('transforms in turn', {
  doc: 'a',
  mdast: [{ transforms: ['t1', 't2'] }, { transforms: ['t3'] }, { transforms: ['t4'] }],
  scripts: {
    t1: { ops: [['tree'], ['setRoot', 'extra', 1]], ret: 'same' },
    t2: { ops: [['tree']], ret: 'undef' },
    t3: { ops: [['tree']], ret: 'new' },
    t4: { ops: [['tree'], ['setRoot', 'last', true]], ret: 'same' },
  },
});
for (const ret of ['null', 'false', 'zero', 'empty']) {
  add('a transform that returns ' + ret, {
    doc: 'a',
    mdast: [{ transforms: ['t', 'u'] }],
    scripts: { t: { ops: [], ret }, u: { ops: [['tree']], ret: 'same' } },
  });
}
add('a transform that throws', {
  doc: 'a',
  mdast: [{ transforms: ['t'] }],
  scripts: { t: { ops: [['throw', 'boom']], ret: 'same' } },
});
add('a transform of an empty document', {
  doc: '',
  mdast: [{ transforms: ['t'] }],
  scripts: { t: { ops: [['tree']], ret: 'same' } },
});
add('a transform added by a handle', {
  doc: 'a *b*',
  mdast: [{ exit: { emphasisSequence: 's' }, transforms: ['t1'] }],
  scripts: {
    s: [['configTransform', 't2']],
    t1: { ops: [['tree']], ret: 'same' },
    t2: { ops: [['setRoot', 'added', true]], ret: 'same' },
  },
});

// Tokens that are not closed, or closed by another one.
add('a token still open at the end', {
  doc: 'a',
  mdast: [{ exit: { paragraph: 'nothing' } }],
  scripts: { nothing: [['token']] },
});
add('tokens still open at the end, with an error handler', {
  doc: 'a\n\nb',
  mdast: [{ enter: { paragraph: 'p' }, exit: { paragraph: 'nothing' } }],
  scripts: { p: [['enter', parent('paragraph'), 'err']], nothing: [], err: [['tokens'], ['stack'], ['data'], ['slice']] },
});
add('an error handler at the end that closes the token', {
  doc: 'a',
  mdast: [{ enter: { paragraph: 'p' }, exit: { paragraph: 'nothing' } }],
  scripts: { p: [['enter', parent('paragraph'), 'err']], nothing: [], err: [['tokens'], ['tokenPop'], ['pop']] },
});
add('a token closed by another', {
  doc: '*a*',
  mdast: [{ enter: { emphasisText: 'et' } }],
  scripts: { et: [['enter', parent('x')]] },
});
add('a token closed by another, its error handler', {
  doc: '*a* b',
  mdast: [{ enter: { emphasisText: 'et' } }],
  scripts: { et: [['enter', parent('x'), 'err']], err: [['tokens'], ['stack'], ['slice'], ['tokenPop'], ['pop']] },
});
add('a token closed by another, an exit error handler', {
  doc: '*a*',
  mdast: [{ enter: { emphasisText: 'et' }, exit: { emphasis: 'ee' } }],
  scripts: {
    et: [['enter', parent('x'), 'never']],
    ee: [['exit', 'oe'], ['tokens'], ['stack']],
    oe: [['tokens'], ['slice'], ['exit', null, 'open']],
    never: [['throw', 'never']],
  },
});
add('a token closed by another of the same type', {
  doc: 'a\nb',
  mdast: [{ enter: { data: 'd1' }, exit: { data: 'x1' } }],
  scripts: {
    d1: [['token'], ['enter', parent('x')], ['configSet', 'enter', 'data', 'd2']],
    d2: [['token']],
    x1: [['configSet', 'exit', 'data', 'x2']],
    x2: [['token'], ['tokens'], ['exit', 'never'], ['tokens'], ['stack']],
    never: [['throw', 'never']],
  },
});
add('a token closed when nothing is open', {
  doc: '***',
  mdast: [{ exit: { thematicBreak: 'tb' } }],
  scripts: { tb: [['call', 'exit', 'paragraph'], ['call', 'exit', 'paragraph']] },
});
add('a token pushed by hand', {
  doc: 'a',
  mdast: [{ exit: { content: 'c' } }],
  scripts: { c: [['tokenPush']] },
});
add('a token pushed by hand, with an error handler', {
  doc: 'a *b*',
  mdast: [{ exit: { content: 'c' } }],
  scripts: { c: [['tokenPush', 'err']], err: [['tokens'], ['slice']] },
});
add('a token popped by hand', {
  doc: '*a*',
  mdast: [{ enter: { emphasisText: 'x' } }],
  scripts: { x: [['tokenPop']] },
});

// The stack.
add('the stack emptied', {
  doc: 'a',
  mdast: [{ enter: { paragraph: 'p' } }],
  scripts: { p: [['pop'], ['call', 'enter', 'blockQuote']] },
});
add('a primitive entered', {
  doc: 'a',
  mdast: [{ enter: { paragraph: 'p' } }],
  scripts: { p: [['enter', 'x']] },
});
for (const [label, value] of [['null', null], ['undefined', U], ['a number', 5], ['a symbol', sym('s')],
  ['a BigInt', big(7)], ['true', true]]) {
  add('enter ' + label, {
    doc: 'a',
    mdast: [{ enter: { paragraph: 'p' } }],
    scripts: { p: [['enter', value]] },
  });
}
add('a node without children entered', {
  doc: 'a',
  mdast: [{ enter: { paragraph: 'p' } }],
  scripts: { p: [['enter', node('leaf')]] },
});
for (const [label, children] of [
  ['a string', 'abc'],
  ['an array-like object', obj([['length', 1], ['0', text('x')]])],
  ['an array-like object of a string length', obj([['length', '1'], ['0', text('x')]])],
  ['an object with a push function', obj([['push', FN]])],
  ['an object without length', obj([])],
  ['null', null],
  ['a number', 3],
  ['a BigInt length', obj([['length', big(1)]])],
  ['a symbol length', obj([['length', sym('n')]])],
  ['an array of a non-text', arr([node('x')])],
  ['an array of a string', arr(['s'])],
  ['an array of a text', arr([text('t')])],
  ['bytes', u8([1, 2])],
  // lengths that are objects: `length - 1` converts them by their string
  ['an array-like object of an array length', obj([['length', arr([1])], ['0', text('x')]])],
  ['an array-like object of a length of bytes', obj([['length', u8([1])], ['0', text('x')]])],
  ['an array-like object of an object length', obj([['length', obj([])], ['push', FN]])],
  ['an array-like object of a function length', obj([['length', FN], ['push', FN]])],
  ['an array-like object of a length that holds a symbol', obj([['length', arr([sym('n')])]])],
  ['an array-like object of a true length', obj([['length', true], ['0', text('x')]])],
  ['an array-like object of a null length', obj([['length', null], ['push', FN]])],
]) {
  add('children that are ' + label, {
    doc: 'a',
    mdast: [{ enter: { paragraph: 'p' }, exit: { paragraph: 'q' } }],
    scripts: { p: [['enter', obj([['type', 'paragraph'], ['children', children]])]], q: [['top', 1], ['exit']] },
  });
}
add('a node entered under one without children', {
  doc: 'a',
  mdast: [{ enter: { paragraph: 'p' } }],
  scripts: { p: [['enter', node('leaf')], ['enter', parent('x')]] },
});
add('a node entered under one whose children are null', {
  doc: 'a',
  mdast: [{ enter: { paragraph: 'p' } }],
  scripts: { p: [['enter', obj([['type', 'leaf'], ['children', null]])], ['enter', parent('x')]] },
});
add('the stack pushed and popped', {
  doc: 'a *b*',
  mdast: [{ enter: { emphasisSequence: 's' }, exit: { emphasisSequence: 'u' } }],
  scripts: {
    s: [['push', text('x')], ['push', 5], ['push', arr([1])], ['push', FN], ['push', u8([1])], ['stack']],
    u: [['stack'], ['pop'], ['pop'], ['pop'], ['pop'], ['pop'], ['stack']],
  },
});

// Values of nodes that are not strings.
for (const [label, value] of [['5', 5], ['null', null], ['undefined', U], ['NaN', NaN_], ['a BigInt', big(1)],
  ['a symbol', sym('v')], ['an array', arr([1, arr([2, 3])])], ['an object', obj([])], ['true', true],
  ['bytes', u8([7, 8])]]) {
  add('a text value of ' + label, {
    doc: 'a',
    mdast: [{ enter: { data: 'd' } }],
    scripts: { d: [['call', 'enter', 'codeTextData'], ['set', 1, 'value', value]] },
  });
}
add('a type that is not a string', {
  doc: '[a]\n\n[a]: b',
  mdast: [{ enter: { label: 'l' } }],
  scripts: { l: [['set', 1, 'type', 5], ['call', 'enter', 'referenceString']] },
});
add('resume of values', {
  doc: 'a `b` c',
  mdast: [{ exit: { codeTextSequence: 'q' } }],
  scripts: {
    q: [
      ['push', obj([['value', 5]])], ['resume'],
      ['push', obj([['type', 'html'], ['value', '<x>']])], ['resume'],
      ['push', obj([['alt', 'b'], ['children', arr([text('c')])]])], ['resume'],
      ['push', arr([text('a'), text('b'), arr([text('c')])])], ['resume'],
      ['push', obj([['children', arr([obj([['value', U]]), obj([['value', null]]), obj([['value', 1]])])]])], ['resume'],
      ['buffer'], ['resume'],
      ['push', U], ['resume'],
      ['push', 'str'], ['resume'],
    ],
  },
});
add('a resumed value that is not a string', {
  doc: '```a\nb\n```',
  mdast: [{ enter: { codeFencedFenceInfo: 'i' } }],
  scripts: { i: [['push', obj([['value', 5]])]] },
});
for (const [label, value] of [['a number', 5], ['null', null], ['an array', arr([])], ['undefined', U]]) {
  add('a resumed value of ' + label + ' in fenced code', {
    doc: '```\nb\n```',
    mdast: [{ exit: { codeFlowValue: 'v' } }],
    scripts: { v: [['call', 'exit', 'data'], ['pop'], ['push', obj([['value', value]])]] },
  });
}
// A resumed value that is no string has its `replace` read before the TypeError: a host object sees the read.
for (const [label, doc] of [['fenced', '```\nb\n```'], ['indented', '- a\n\n      code\n- b']]) {
  add('a resumed value that is a host object in ' + label + ' code', {
    doc,
    mdast: [{ exit: { codeFlowValue: 'v' } }],
    scripts: { v: [['call', 'exit', 'data'], ['pop'], ['push', obj([['value', host('h', [['value', 'x']])]])]] },
  });
}
// A replace function of the value's own (an object's, or what a host object gives) is called, and what it returns is
// the code's value (undefined, for the function of these cases); a replace that is no function throws.
for (const [label, doc, value] of [
  ['an object with a replace function in fenced', '```\nb\n```', obj([['replace', FN]])],
  ['a host object with a replace function in indented', '- a\n\n      code\n- b', host('h', [['replace', FN]])],
  ['an object whose replace is no function in fenced', '```\nb\n```', obj([['replace', 5]])],
]) {
  add('a resumed value that is ' + label + ' code', {
    doc,
    mdast: [{ exit: { codeFlowValue: 'v' } }],
    scripts: { v: [['call', 'exit', 'data'], ['pop'], ['push', obj([['value', value]])]] },
  });
}

// The context: a copy for each handle, the defaults called with what a handle changed.
add('this is a copy', {
  doc: 'a *b*',
  mdast: [{ enter: { emphasisSequence: 's1' }, exit: { emphasisSequence: 's2' } }],
  scripts: {
    s1: [['setThis', 'stack', arr([text('x')])], ['stack'], ['setThis', 'data', obj([['x', 1]])], ['data'],
      ['setThis', 'tokenStack', arr([])], ['tokens']],
    s2: [['stack'], ['data'], ['tokens']],
  },
});
add('a default handle with no stack', {
  doc: 'a',
  mdast: [{ enter: { paragraph: 'p' } }],
  scripts: { p: [['setThis', 'stack', U], ['call', 'enter', 'blockQuote']] },
});
add('a default handle with another stack', {
  doc: 'a',
  mdast: [{ enter: { paragraph: 'p' } }],
  scripts: { p: [['setThis', 'stack', arr([parent('other')])], ['call', 'enter', 'blockQuote'], ['stack']] },
});
add('a default handle with no token stack', {
  doc: 'a',
  mdast: [{ enter: { paragraph: 'p' } }],
  scripts: { p: [['setThis', 'tokenStack', U], ['call', 'enter', 'blockQuote']] },
});
add('a default closer with no token stack', {
  doc: '*a*',
  mdast: [{ exit: { emphasisSequence: 's' } }],
  scripts: { s: [['setThis', 'tokenStack', U], ['call', 'exit', 'strong']] },
});
add('a default handle with no data', {
  doc: 'a\\\nb',
  mdast: [{ exit: { hardBreakEscape: 'h' } }],
  scripts: { h: [['setThis', 'data', U], ['call', 'exit', 'hardBreakTrailing']] },
});
add('a default handle reading no data', {
  doc: '[a](b)',
  mdast: [{ exit: { link: 'l' } }],
  scripts: { l: [['setThis', 'data', U], ['call', 'exit', 'image']] },
});
add('a default handle with no sliceSerialize', {
  doc: 'a',
  mdast: [{ exit: { data: 'd' } }],
  scripts: { d: [['setThis', 'sliceSerialize', U], ['call', 'exit', 'codeTextData']] },
});
add('a default handle with no config', {
  doc: 'a\nb',
  mdast: [{ exit: { lineEnding: 'l' } }],
  scripts: { l: [['setThis', 'config', U], ['tokens'], ['setThis', 'config', U]] },
});
add('the open token passed to a default handle', {
  doc: '*a*',
  mdast: [{ exit: { emphasisSequence: 's' } }],
  scripts: { s: [['tokens'], ['call', 'exit', 'strong', 'open'], ['tokens'], ['stack']] },
});

// The config, changed by handles.
add('config.enter undefined', {
  doc: 'a',
  mdast: [{ enter: { content: 'c' } }],
  scripts: { c: [['configKill', 'enter']] },
});
add('config.exit undefined', {
  doc: 'a',
  mdast: [{ enter: { content: 'c' } }],
  scripts: { c: [['configKill', 'exit']] },
});
add('config.canContainEols undefined', {
  doc: 'a\nb',
  mdast: [{ enter: { content: 'c' } }],
  scripts: { c: [['configKill', 'canContainEols']] },
});
add('config.transforms undefined', {
  doc: 'a',
  mdast: [{ enter: { content: 'c' } }],
  scripts: { c: [['configKill', 'transforms']] },
});
add('config.canContainEols undefined at a line ending without a node', {
  doc: '`a`',
  mdast: [{ exit: { codeTextData: 'd' } }],
  scripts: { d: [['call', 'exit', 'data'], ['configKill', 'canContainEols'], ['setThis', 'stack', arr([])], ['call', 'exit', 'lineEnding']] },
});
add('an image whose label is not handled', {
  doc: '![a](b) ![c]',
  mdast: [{ exit: { label: 'l' } }],
  scripts: { l: [['resume']] },
});
add('null on the stack at the exit of a link', {
  doc: '[a](b)',
  mdast: [{ exit: { resource: 'r' } }],
  scripts: { r: [['push', null], ['setData', 'inReference', U]] },
});
add('a handle set by a handle', {
  doc: 'a *b* *c*',
  mdast: [{ exit: { emphasisSequence: 's' } }],
  scripts: { s: [['configSet', 'exit', 'emphasisText', 'et']], et: [['token']] },
});
add('a default handle deleted by a handle', {
  doc: 'a *b* *c*',
  mdast: [{ exit: { emphasisSequence: 's' } }],
  scripts: { s: [['configDel', 'exit', 'emphasis']] },
});
add('a handle set to undefined by a handle', {
  doc: 'a *b*',
  mdast: [{ exit: { emphasisSequence: 's' } }],
  scripts: { s: [['configSet', 'enter', 'data', null]] },
});
add('a line ending type added by a handle', {
  doc: '> a\n> b\n\nc\nd',
  mdast: [{ enter: { blockQuote: 'b' } }],
  scripts: { b: [['call', 'enter', 'listUnordered'], ['set', 1, 'type', 'blockquote'], ['configEol', 'blockquote']] },
});
add('a handle calling an undefined default', {
  doc: 'a',
  mdast: [{ enter: { paragraph: 'p' } }],
  scripts: { p: [['call', 'enter', 'nope']] },
});

// Nodes changed by handles.
add('properties set on nodes', {
  doc: '[a](b "c")',
  mdast: [{ exit: { resource: 'r' } }],
  scripts: { r: [['top', 1], ['set', 1, 'extra', obj([['k', arr([1, NaN_, U, NZ, INF])]])]] },
});
add('a property deleted', {
  doc: '[a]: b',
  mdast: [{ exit: { definitionDestinationString: 'd' } }],
  scripts: { d: [['call', 'exit', 'resourceDestinationString'], ['del', 1, 'label'], ['top', 1]] },
});
for (const [label, value] of [['a string', 'abc'], ['a number', 5], ['null', null], ['undefined', U], ['NaN', NaN_],
  ['-0', NZ], ['a symbol', sym('t')], ['a BigInt', big(3)], ['true', true], ['an array', arr([])]]) {
  add('a property set and deleted on ' + label, {
    doc: 'a',
    mdast: [{ exit: { content: 'c' } }],
    scripts: { c: [['push', value], ['del', 1, 'url'], ['set', 1, 'x', 1], ['pop']] },
  });
}
// A symbol in V8's messages: its description is written whole up to 128 UTF-16 code units, and past that as its first
// 56, "...<omitted>..." and its last 56. The messages are those of an assignment to a symbol (the compiler's, of a
// node's position, and the cases' own set) and of the development build's `'children' in` a symbol.
const described = n => sym(Array.from({ length: n }, (_, i) => String.fromCharCode(97 + (i % 26))).join(''));
for (const n of [128, 129]) {
  add('a symbol of a description of ' + n + ' entered', {
    doc: 'a',
    mdast: [{ enter: { paragraph: 'p' } }],
    scripts: { p: [['enter', described(n)]] },
  });
  add('a symbol of a description of ' + n + ' as a parent', {
    doc: 'a',
    mdast: [{ enter: { paragraph: 'p' } }],
    scripts: { p: [['push', described(n)], ['call', 'enter', 'blockQuote']] },
  });
  add('a property set on a symbol of a description of ' + n, {
    doc: 'a',
    mdast: [{ exit: { content: 'c' } }],
    scripts: { c: [['push', described(n)], ['set', 1, 'x', 1]] },
  });
}
add('a symbol of a description of 400 entered', {
  doc: 'a',
  mdast: [{ enter: { paragraph: 'p' } }],
  scripts: { p: [['enter', described(400)]] },
});
add('sliced and resumed into nodes', {
  doc: 'a %b% c %d *e*%',
  syntax: { percent: true },
  mdast: [{
    enter: { percent: 'pe', percentValue: 'buf' },
    exit: { percent: 'px', percentValue: 'pvx', percentMarker: 'pm' },
  }],
  scripts: {
    pe: [['enter', obj([['type', 'percent'], ['value', ''], ['marker', '']])]],
    buf: [['buffer']],
    pvx: [['resumeInto', 1, 'value']],
    pm: [['sliceInto', 1, 'marker']],
    px: [['call', 'exit', 'paragraph']],
  },
});

// Data, read and written by handles.
add('data seen by the handles', {
  doc: '`a` [b][c] [d] [e][]\n\n[c]: f\n\n1. g\n\n```h\ni\n```\n\nj\\\nk\n\nl\n=\n\n&#65; &#x41; &amp;',
  mdast: [{
    exit: {
      codeTextSequence: 'q', labelMarker: 'q', listItemMarker: 'q', codeFencedFenceSequence: 'q',
      hardBreakEscape: 'h', setextHeadingLineSequence: 'q', characterReferenceMarker: 'q',
      characterReferenceMarkerNumeric: 'n',
    },
  }],
  scripts: {
    q: [['data']],
    h: [['data'], ['call', 'exit', 'hardBreakTrailing'], ['data']],
    n: [['call', 'exit', 'characterReferenceMarkerHexadecimal'], ['data']],
  },
});
add('a reference type set by hand', {
  doc: '[a](b) [c] ![d](e)',
  mdast: [{ exit: { resource: 'r', labelEnd: 'le' } }],
  scripts: { r: [['setData', 'referenceType', 'full']], le: [['setData', 'inReference', true]] },
});
add('a character reference type set by hand', {
  doc: '&amp; &#65; &#x41; &copy;',
  mdast: [{ exit: { characterReferenceMarker: 'm', characterReferenceMarkerNumeric: 'n' } }],
  scripts: {
    m: [['setData', 'characterReferenceType', 'characterReferenceMarkerHexadecimal']],
    n: [['setData', 'characterReferenceType', 5]],
  },
});
add('a numeric reference decoded as a named one', {
  doc: '&#65; &#x42; &amp;',
  mdast: [{ exit: { characterReferenceMarkerNumeric: 'n', characterReferenceMarkerHexadecimal: 'n' } }],
  scripts: { n: [['data']] },
});
add('a list item value expected again', {
  doc: '3. a\n4. b\n\n- c',
  mdast: [{ exit: { listItemMarker: 'm' } }],
  scripts: { m: [['setData', 'expectingFirstListItemValue', true]] },
});
add('a list item value expected outside an ordered list', {
  doc: '> 1. a',
  mdast: [{ enter: { listOrdered: 'o' } }],
  scripts: { o: [['setData', 'expectingFirstListItemValue', 'yes'], ['call', 'enter', 'blockQuote']] },
});
add('a hard break expected by hand', {
  doc: 'a\nb\n\nc\n=',
  mdast: [{ enter: { lineEnding: 'l' } }],
  scripts: { l: [['setData', 'atHardBreak', 1]] },
});
add('a hard break expected in an empty node', {
  doc: 'a\nb',
  mdast: [{ enter: { lineEnding: 'l' } }],
  scripts: { l: [['setData', 'atHardBreak', true], ['enter', parent('empty')], ['tokenPop']] },
});
add('a line ending slurped by hand', {
  doc: 'a\nb\n\n*c\nd*',
  mdast: [{ enter: { lineEnding: 'l' } }],
  scripts: { l: [['setData', 'setextHeadingSlurpLineEnding', 'x']] },
});
add('fenced code inside by hand', {
  doc: '```a\nb\n```\n\n~~~\nc',
  mdast: [{ enter: { codeFencedFence: 'c' } }],
  scripts: { c: [['setData', 'flowCodeInside', true]] },
});
add('fenced code without content', {
  doc: '```a\n```\n\n~~~',
  mdast: [{ exit: { codeFencedFenceSequence: 'c' } }],
  scripts: { c: [['data'], ['stack']] },
});
add('a heading depth from a longer token', {
  doc: 'a *b* **c** _d_',
  mdast: [{ exit: { paragraph: 'p' } }],
  scripts: {
    p: [['push', obj([['type', 'heading'], ['depth', 0]])], ['call', 'exit', 'atxHeadingSequence'], ['top', 1], ['pop'],
      ['call', 'exit', 'blockQuote']],
  },
});
add('a hard break expected under children of an array length', {
  doc: 'a\nb',
  mdast: [{ enter: { lineEnding: 'l' } }],
  scripts: {
    l: [['setData', 'atHardBreak', true],
      ['set', 1, 'children', obj([['length', arr([1])], ['0', obj([['position', obj([])]])]])], ['top', 1]],
  },
});
add('a heading depth set by hand', {
  doc: '## a\n\nb\n-',
  mdast: [{ enter: { atxHeadingSequence: 's', setextHeadingLineSequence: 's' } }],
  scripts: { s: [['set', 1, 'depth', 9], ['top', 1]] },
});

// Throws.
add('a handle that throws', {
  doc: 'a',
  mdast: [{ exit: { data: 't' } }],
  scripts: { t: [['token'], ['throw', 'handle failed']] },
});
add('an error handler that throws', {
  doc: 'a',
  mdast: [{ exit: { paragraph: 'nothing' }, enter: { paragraph: 'p' } }],
  scripts: { p: [['enter', parent('paragraph'), 'err']], nothing: [], err: [['throw', 'handler failed']] },
});

// The line endings of lists, as prepareList leaves them (see listDocs).
listDocs.forEach((doc, i) => {
  add('list events ' + i, {
    doc,
    mdast: [{ enter: { lineEnding: 'l', lineEndingBlank: 'l' } }],
    scripts: { l: [['token'], ['stack']] },
  });
});

// Syntax extensions with mdast extensions.
add('percent tokens without handles', { doc: 'a %b% c', syntax: { percent: true } });
add('percent tokens with data handles', {
  doc: 'a %b% c',
  syntax: { percent: true },
  mdast: [{ enter: { percentValue: 'd' }, exit: { percentValue: 'x' } }],
  scripts: { d: [['call', 'enter', 'data']], x: [['call', 'exit', 'data']] },
});
add('constructs turned off with mdast handles', {
  doc: '*a* `b`',
  syntax: { disable: ['attention'] },
  mdast: [{ exit: { data: 'd' } }],
  scripts: { d: [['slice'], ['call', 'exit', 'codeTextData']] },
});

// ---- stringifyPosition --------------------------------------------------------------------------------------------
const positions = [];
function pos(name, args, vals) {
  positions.push(vals ? { name, vals, args } : { name, args });
}
const pt = (line, column) => obj([['line', line], ['column', column]]);
pos('no argument', []);
for (const [label, v] of [['undefined', U], ['null', null], ['true', true], ['false', false], ['0', 0], ['1', 1],
  ['NaN', NaN_], ['empty string', ''], ['string', 'line'], ['symbol', sym('p')], ['BigInt', big(1)], ['function', FN],
  ['empty object', obj([])], ['empty array', arr([])], ['array', arr([1, 2])], ['bytes', u8([1])]]) {
  pos(label, [v]);
}
pos('a node', [obj([['type', 'x'], ['position', obj([['start', pt(2, 3)], ['end', pt(4, 5)]])]])]);
pos('a node without position', [node('x')]);
pos('a node whose position is null', [obj([['type', 'x'], ['position', null]])]);
pos('a node whose position is 5', [obj([['position', 5]])]);
pos('a node whose position is a string', [obj([['position', 'ab']])]);
pos('a node whose position is empty', [obj([['position', obj([])]])]);
pos('a position', [obj([['start', pt(1, 1)], ['end', pt(1, 2)]])]);
pos('a position without end', [obj([['start', pt(3, 4)]])]);
pos('a position of nulls', [obj([['start', null], ['end', U]])]);
pos('a point', [pt(2, 3)]);
pos('a point with a line', [obj([['line', 2]])]);
pos('a point with a column', [obj([['column', 3]])]);
pos('a point with an offset', [obj([['offset', 3]])]);
for (const [label, v] of [['0', 0], ['-1', -1], ['1.5', 1.5], ['NaN', NaN_], ['Infinity', INF], ['-Infinity', NINF],
  ['-0', NZ], ['1e21', 1e21], ['2 ** 53', num(2 ** 53)], ['a string', '2'], ['a BigInt', big(2)], ['true', true],
  ['an object', obj([])], ['null', null], ['undefined', U], ['a symbol', sym('l')], ['an array', arr([2])]]) {
  pos('a line of ' + label, [pt(v, 7)]);
  pos('a column of ' + label + ' in a node', [obj([['type', 'x'], ['position', obj([['start', pt(1, v)], ['end', pt(v, 1)]])]])]);
}
// Hosts: every `in` check and read, in order.
pos('a host node', [host('n', [['type', 'x'], ['position', obj([['start', pt(5, 6)]])]])]);
pos('a host node of a host position', [host('n', [['position', host('p', [['start', host('s', [['line', 2], ['column', 3]])], ['end', host('e', [['line', 4]])]])]])]);
pos('a host node without type', [host('n', [['position', U]])]);
pos('a host position', [host('p', [['start', U], ['end', host('e', [['column', 9]])]])]);
pos('a host point', [host('q', [['line', 8], ['column', 0]])]);
pos('a host point with a column only', [host('q', [['column', 2]])]);
pos('a host of nothing', [host('h', [['offset', 1]])]);
pos('a host whose reads change', [host('n', [['type', 'x'], ['position', host('p', [['start', 1], ['end', 2]])]])]);
pos('a host position of nothing', [obj([['position', host('p', [])]])]);

// ---- toString ---------------------------------------------------------------------------------------------------
const strings = [];
function ts(name, args, more) {
  strings.push({ name, args, ...more });
}
ts('no argument', []);
for (const [label, v] of [['undefined', U], ['null', null], ['true', true], ['0', 0], ['NaN', NaN_], ['a string', 'abc'],
  ['a symbol', sym('x')], ['a BigInt', big(3)], ['a function', FN], ['bytes', u8([1, 2])], ['empty object', obj([])],
  ['empty array', arr([])]]) {
  ts(label, [v]);
}
for (const [label, v] of [['a string', 'v'], ['a number', 5], ['undefined', U], ['null', null], ['an object', obj([['a', 1]])],
  ['an array', arr([1, 2])], ['a symbol', sym('s')], ['NaN', NaN_], ['false', false]]) {
  ts('a value of ' + label, [obj([['type', 'text'], ['value', v]])]);
  ts('a value of ' + label + ' in a list', [arr([text('a'), obj([['value', v]]), text('b')])]);
}
ts('html', [obj([['type', 'html'], ['value', '<a>']])]);
ts('html without html', [obj([['type', 'html'], ['value', '<a>']]), obj([['includeHtml', false]])]);
ts('html without html in children', [parent('p', [text('a'), obj([['type', 'html'], ['value', '<b>']]), text('c')]),
  obj([['includeHtml', false]])]);
ts('a value preferred to alt and children', [obj([['value', 'v'], ['alt', 'a'], ['children', arr([text('c')])]])]);
ts('alt', [obj([['type', 'image'], ['alt', 'an image']])]);
ts('alt without alt', [obj([['type', 'image'], ['alt', 'an image']]), obj([['includeImageAlt', false]])]);
ts('alt preferred to children', [obj([['alt', 'a'], ['children', arr([text('c')])]])]);
ts('falsy alt and children', [obj([['alt', ''], ['children', arr([text('c')])]])]);
ts('falsy alt', [obj([['alt', 0]])]);
ts('alt of an object', [obj([['alt', obj([['x', 1]])]])]);
ts('alt of an object in a list', [arr([obj([['alt', arr([1, 2])]])])]);
for (const [label, options] of [['null', null], ['undefined', U], ['an empty object', obj([])],
  ['a number', 5], ['a string', 'x'], ['true', true], ['an array', arr([])], ['a symbol', sym('o')],
  ['non-booleans', obj([['includeImageAlt', 0], ['includeHtml', 'no']])],
  ['false and true', obj([['includeImageAlt', false], ['includeHtml', true]])]]) {
  ts('options of ' + label, [arr([obj([['alt', 'a']]), obj([['type', 'html'], ['value', 'h']])]), options]);
}
ts('children', [parent('root', [parent('p', [text('a'), parent('em', [text('b')]), text('c')]), text('d')])]);
ts('children of a string', [obj([['children', 'abc']])]);
ts('children of an array-like object', [obj([['children', obj([['length', 2], ['0', text('a')], ['1', text('b')]])]])]);
ts('children of a string length', [obj([['children', obj([['length', '2'], ['0', text('a')], ['1', text('b')]])]])]);
ts('children of a BigInt length', [obj([['children', obj([['length', big(1)], ['0', text('a')]])]])]);
ts('children of a symbol length', [obj([['children', obj([['length', sym('n')]])]])]);
ts('children of a length of 1.5', [obj([['children', obj([['length', 1.5], ['0', text('a')], ['1', text('b')]])]])]);
ts('children of a negative length', [obj([['children', obj([['length', -1], ['0', text('a')]])]])]);
ts('children of NaN length', [obj([['children', obj([['length', NaN_], ['0', text('a')]])]])]);
ts('children of an array length', [obj([['children', obj([['length', arr([2])], ['0', text('a')], ['1', text('b')]])]])]);
ts('children of bytes', [obj([['children', u8([65, 66])]])]);
ts('children undefined', [obj([['children', U]])]);
ts('children null', [obj([['children', null]])]);
ts('children of a number', [obj([['children', 5]])]);
ts('children of a function', [obj([['children', FN]])]);
ts('nested arrays', [arr([arr([text('a'), arr([text('b')])]), 'c', 5, null])]);
ts('joined values', [arr([obj([['value', 1]]), obj([['value', null]]), obj([['value', U]]), obj([['value', true]]),
  obj([['value', big(2)]]), obj([['value', arr([1, arr([2, null]), U])]]), obj([['value', obj([])]]), obj([['value', NZ]])])]);
ts('a joined value that holds itself', [arr([obj([['value', arr([1, ref('self'), 2], 'self')]])])]);
ts('a joined value of bytes', [arr([obj([['value', u8([1, 2])]])])]);
// Hosts: every `in` check and read, in order.
ts('a host node with a value', [host('n', [['type', 'text'], ['value', 'v']])]);
ts('a host html node', [host('n', [['type', 'html'], ['value', 'v']]), obj([['includeHtml', false]])]);
ts('a host node with alt', [host('n', [['alt', 'a', 'b']])]);
ts('a host node with falsy alt', [host('n', [['alt', 0, 'b'], ['children', arr([text('c')])]])]);
ts('a host node with children', [host('n', [['children', arr([host('m', [['value', 'x']]), text('y')])]])]);
ts('a host node of nothing', [host('n', [['type', 'x']])]);
ts('host children', [obj([['children', host('c', [['length', 2, 2, 0], ['0', text('a')], ['1', text('b')]])]])]);
ts('host children whose length grows', [obj([['children', host('c', [['length', 1, 2, 3, 0], ['0', text('a')], ['1', text('b')], ['2', text('c')]])]])]);
ts('host options', [obj([['alt', 'a']]), host('o', [['includeImageAlt', false], ['includeHtml', true]])]);
ts('host options read twice', [arr([obj([['alt', 'a']]), obj([['type', 'html'], ['value', 'h']])]),
  host('o', [['includeImageAlt', true, 0], ['includeHtml', false, 'yes']])]);
ts('host options of non-booleans', [obj([['alt', 'a']]), host('o', [['includeImageAlt', 'x'], ['includeHtml', null]])]);
// Values that hold themselves: V8 runs out of stack; only the outcome is compared.
ts('a node that holds itself', [obj([['type', 'x'], ['children', arr([ref('self')])]], 'self')], { overflow: true });
ts('an array that holds itself', [arr([text('a'), ref('self')], 'self')], { overflow: true });

process.stdout.write(JSON.stringify({
  comment: [
    'Generated by tools/gen_mdast_cases.cjs; the case language is documented in internal/mdastspec/spec.go.',
    'corpus is the path of the micromark cases whose corpus and random documents are parsed (npmgo\'s own corpus, not the CommonMark spec\'s examples).',
  ],
  corpus: '../micromark-parse/cases.json',
  bytes,
  syntax,
  cases,
  positions,
  toString: strings,
}) + '\n');
