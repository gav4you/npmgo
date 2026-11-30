// Generates parity/unist/cases.json, the cases of parity/oracle_unist.cjs (unist-util-is 6.0.1, unist-util-visit-parents
// 6.0.2 and unist-util-visit 5.1.0). The case language is documented in internal/unistspec/spec.go.
// Run: node tools/gen_unist_cases.cjs > parity/unist/cases.json
'use strict';

// ---- case-language helpers ------------------------------------------------
const U = { $: 'undef' };
const num = v => ({ $: 'num', v: String(v) });
const big = v => ({ $: 'big', v: String(v) });
const sym = d => ({ $: 'sym', d });
const obj = (props, id) => (id ? { $: 'obj', id, props } : { $: 'obj', props });
const arr = (items, id) => (id ? { $: 'arr', id, items } : { $: 'arr', items });
// A logged object: props are [key, spec, spec...], the values of a property's reads in turn.
const log = (props, id) => ({ $: 'log', id, props });
const ref = id => ({ $: 'ref', id });
const fn = id => ({ $: 'fn', id });
const check = (...args) => ({ $: 'check', args });
const val = r => ({ $: 'val', ref: r });
const ta = (kind, items) => ({ $: 'ta', kind, items });
const MAP = { $: 'map' };
const DATE = { $: 'date', ms: 0 };
const ERR = { $: 'err', msg: 'boom' };
const NaN_ = num('NaN');
const INF = num('Infinity');
const NINF = num('-Infinity');
const NZ = num('-0');

// Refs, for the actions of scripted functions.
const A = i => ({ arg: i });
const THIS = { this: true };
const ID = id => ({ id });
const GET = (r, k) => ({ get: [r, k] });
const LAST = r => ({ last: r });

// A scripted function: steps[k] is what its k-th call does ({do, ret, throw}); later calls do els (default: return
// undefined). count: record no call, only how many there were. plain: a function without this (in Go, a plain func).
const F = (steps = [], els = {}, opts = {}) => Object.assign({ steps, else: els }, opts);
const RET = v => ({ ret: v });

// A tree from a nested description: [type, props, children], where props is a list of [key, spec] pairs and children
// a list of descriptions (or other specs, used as they are), or a spec for the children value itself. Every object
// and children array gets an id: p1, p2, ... and p1c for the children of p1 (prefix p).
function tree(desc, prefix = 'n') {
  let k = 0;
  const build = d => {
    if (!Array.isArray(d)) return d;
    const [type, props = [], children] = d;
    const id = prefix + ++k;
    const ps = [];
    if (type !== null) ps.push(['type', type]);
    ps.push(...props);
    if (children !== undefined) {
      ps.push(['children', Array.isArray(children) ? arr(children.map(build), id + 'c') : children]);
    }
    return obj(ps, id);
  };
  return build(desc);
}

const cases = [];
const names = new Set();
function add(c) {
  if (names.has(c.name)) throw new Error('duplicate case name ' + c.name);
  names.add(c.name);
  cases.push(c);
}

// ---- unist-util-is: is ------------------------------------------------------
const isNodes = [
  ['node a', obj([['type', 'a']])],
  ['node b with value', obj([['type', 'b'], ['value', 1]])],
  ['empty type', obj([['type', '']])],
  ['no type', obj([])],
  ['undefined type', obj([['type', U]])],
  ['number type', obj([['type', 5]])],
  ['parent a', obj([['type', 'a'], ['children', arr([])]])],
  ['hast element', obj([['type', 'element'], ['tagName', 'div']])],
  ['null', null],
  ['undefined', U],
  ['string', 'a'],
  ['number', 5],
  ['true', true],
  ['array', arr([])],
  ['array with a node', arr([obj([['type', 'a']])])],
  ['function', fn('nodefn')],
  ['map', MAP],
  ['uint8array', ta('Uint8Array', [1])],
];
const fnTests = {
  'fn true': F([], RET(true)),
  'fn false': F([], RET(false)),
  'fn string': F([], RET('x')),
  'fn empty string': F([], RET('')),
  'fn zero': F([], RET(0)),
  'fn NaN': F([], RET(NaN_)),
  'fn undefined': F([], {}),
  'fn null': F([], RET(null)),
  'fn object': F([], RET(obj([]))),
  'fn plain true': F([], RET(true), { plain: true }),
};
const isTests = [
  ['absent', null, true],
  ['null', null],
  ['undefined', U],
  ['type a', 'a'],
  ['type b', 'b'],
  ['type "5"', '5'],
  ['type ""', ''],
  ['props type a', obj([['type', 'a']])],
  ['props empty', obj([])],
  ['props type and value', obj([['type', 'b'], ['value', 1]])],
  ['props value undefined', obj([['value', U]])],
  ['props value 1 as string', obj([['value', '1']])],
  ['props numeric key', obj([['0', 'x']])],
  ['props tagName', obj([['tagName', 'div']])],
  ['props toString undefined', obj([['toString', U]])],
  ['empty array', arr([])],
  ['array a', arr(['a'])],
  ['array b a', arr(['b', 'a'])],
  ['array props and string', arr([obj([['type', 'b']]), 'a'])],
  ['nested arrays', arr([arr([arr(['a'])])])],
  ['array with null', arr([null, 'zzz'])],
  ['check a', check('a')],
  ['check of nothing', check()],
  ['check of null', check(null)],
  ['map', MAP],
  ['date', DATE],
  ['error', ERR],
  ['uint8array', ta('Uint8Array', [1, 2])],
  ['float64array', ta('Float64Array', [5])],
  ['number 5', 5],
  ['true', true],
  ['false', false],
  ['NaN', NaN_],
  ['zero', 0],
  ['symbol', sym('s')],
  ['bigint', big(1)],
  ['array with a number', arr([5])],
  ['array with a and a number', arr(['a', 5])],
  ['nested array with true', arr([arr([true])])],
  ...Object.keys(fnTests).map(k => [k, fn('t'), false, k]),
];
for (const [nn, node] of isNodes) {
  for (const [tn, test, absent, fk] of isTests) {
    const c = { name: `is ${nn} / ${tn}`, op: 'is', fns: {}, vals: [], args: absent ? [node] : [node, test] };
    if (fk) c.fns.t = fnTests[fk];
    if (nn === 'function') c.fns.nodefn = F();
    add(c);
  }
}

// is: index and parent validation, in its order.
const P = obj([['type', 'p'], ['children', arr([])]]);
const indexes = [
  ['absent', null, true], ['undefined', U], ['null', null], ['0', 0], ['1', 1], ['-1', -1], ['-0', NZ], ['NaN', NaN_],
  ['Infinity', INF], ['-Infinity', NINF], ['1.5', 1.5], ['"1"', '1'], ['true', true], ['2^53', num(2 ** 53)],
  ['1e308', 1e308], ['bigint', big(1)], ['object', obj([])], ['array', arr([0])],
];
const parents = [
  ['absent', null, true], ['undefined', U], ['null', null], ['parent', P],
  ['no children', obj([['type', 'p']])], ['children ""', obj([['type', 'p'], ['children', '']])],
  ['children 0', obj([['type', 'p'], ['children', 0]])], ['children null', obj([['type', 'p'], ['children', null]])],
  ['children "x"', obj([['type', 'p'], ['children', 'x']])], ['children {}', obj([['type', 'p'], ['children', obj([])]])],
  ['not a node', obj([['children', arr([])]])], ['string', 'p'], ['function', fn('pfn')], ['false', false],
];
for (const [inn, index, ia] of indexes) {
  for (const [pn, parent, pa] of parents) {
    let args = [obj([['type', 'a']]), 'a'];
    if (!ia || !pa) args.push(ia ? U : index);
    if (!pa) args.push(parent);
    add({ name: `is index ${inn} / parent ${pn}`, op: 'is', fns: { pfn: F() }, vals: [], args });
  }
}
add({ name: 'is bad test before a bad index', op: 'is', fns: {}, vals: [], args: [obj([['type', 'a']]), 5, -1, 'x'] });
add({ name: 'is bad index before a bad parent', op: 'is', fns: {}, vals: [], args: [obj([['type', 'a']]), 'a', -1, 'x'] });
add({ name: 'is no arguments', op: 'is', fns: {}, vals: [], args: [] });
add({ name: 'is a non-node with a bad parent', op: 'is', fns: {}, vals: [], args: [5, 'a', 0, obj([])] });

// is: the arguments and this a test function gets.
const contexts = [['absent', null, true], ['undefined', U], ['null', null], ['string', 'ctx'], ['number', 5],
  ['object', obj([['k', 1]], 'ctxobj')], ['array', arr([1], 'ctxarr')], ['function', fn('ctxfn')]];
const testShapes = [
  ['function', () => fn('t')],
  ['array of functions', () => arr([fn('t'), arr([fn('t2')])])],
  ['check of a function', () => check(fn('t'))],
  ['array with a check', () => arr([check(fn('t')), fn('t2')])],
];
const argSets = [
  ['no index', []],
  ['index 0 and parent', [0, P]],
  ['index NaN and parent', [NaN_, P]],
  ['index null and parent null', [null, null]],
  ['index 3 and parent with "x"', [3, obj([['type', 'p'], ['children', 'x']])]],
];
for (const [cn, ctx, ca] of contexts) {
  for (const [sn, shape] of testShapes) {
    for (const [an, rest] of argSets) {
      const args = [obj([['type', 'a']]), shape(), ...rest];
      if (!ca) {
        while (args.length < 4) args.push(U);
        args.push(ctx);
      }
      add({
        name: `is this ${cn} / ${sn} / ${an}`, op: 'is',
        fns: { t: F([RET(false)], RET(true)), t2: F([], RET(1)), ctxfn: F() }, vals: [], args,
      });
    }
  }
}
add({
  name: 'is array tests are tried in order until one passes', op: 'is',
  fns: { t1: F([], RET(0)), t2: F([], RET('yes')), t3: F([], RET(true)) }, vals: [],
  args: [obj([['type', 'a']]), arr([fn('t1'), 'b', fn('t2'), fn('t3')])],
});
add({
  name: 'is a test function that throws', op: 'is', fns: { t: F([{ throw: 'thrown' }]) }, vals: [],
  args: [obj([['type', 'a']]), fn('t')],
});
add({
  name: 'is a test function that changes the node', op: 'is',
  fns: { t: F([{ do: [['set', A(0), 'type', 'b']], ret: true }]) },
  vals: [obj([['type', 'a']], 'node')], args: [ref('node'), arr([fn('t'), 'b'])],
});

// is: the reads it makes, seen by logged objects.
for (const [n, args] of [
  ['a node / type a', [log([['type', 'a', 'b']], 'L'), 'a']],
  ['a node / type b', [log([['type', 'a', 'b']], 'L'), 'b']],
  ['a node / props', [log([['type', 'a'], ['value', 1], ['other', 'x']], 'L'), obj([['value', 1], ['type', 'a']])]],
  ['a node / props that differ', [log([['type', 'a'], ['value', 2]], 'L'), obj([['value', 1], ['type', 'a']])]],
  ['a node / array', [log([['type', 'b', 'a']], 'L'), arr(['a', 'b'])]],
  ['a node / function', [log([['type', 'a']], 'L'), fn('t')]],
  ['a node without type / type a', [log([['value', 1]], 'L'), 'a']],
  ['a props test', [obj([['type', 'a'], ['value', 1]]), log([['value', 1], ['type', 'a']], 'LP')]],
  ['a props test with a numeric key', [obj([['type', 'a'], ['1', 'x']]), log([['type', 'a'], ['1', 'x']], 'LP')]],
  ['a props test and a node', [log([['type', 'a'], ['value', 1]], 'L'), log([['value', 1], ['type', 'a']], 'LP')]],
  ['a parent', [obj([['type', 'a']]), 'a', 0, log([['type', 'p'], ['children', arr([], 'pc')]], 'LPar')]],
  ['a parent whose children are null first', [obj([['type', 'a']]), 'a', 0, log([['type', 'p'], ['children', null, arr([])]], 'LPar')]],
  ['a parent without children', [obj([['type', 'a']]), 'a', 0, log([['type', 'p']], 'LPar')]],
  ['a parent that is no node, whose children are not read', [obj([['type', 'a']]), 'a', 0, log([['children', arr([], 'pc')]], 'LPar')]],
  ['a parent and a function test', [obj([['type', 'a']]), fn('t'), 1, log([['type', 'p'], ['children', arr([], 'pc')]], 'LPar')]],
]) {
  add({ name: `is reads: ${n}`, op: 'is', fns: { t: F([], RET(true)) }, vals: [], args });
}

// ---- unist-util-is: convert and checks -----------------------------------------
const convertCalls = [
  { this: U, args: [obj([['type', 'a']])] },
  { this: U, args: [obj([['type', 'b'], ['value', 1]])] },
  { this: U, args: [5] },
  { this: U, args: [] },
  { this: 'ctx', args: [obj([['type', 'a']]), 'x', 0] },
  { this: null, args: [obj([['type', 'a']]), NaN_, ''] },
  { this: obj([], 'cthis'), args: [obj([['type', 'a']]), -1, P] },
  { this: U, args: [obj([['type', 'a']]), INF, obj([])] },
  { this: U, args: [obj([['type', 'a']]), 2, P, 'extra'] },
  { this: U, args: [obj([])] },
  { this: U, args: [arr([])] },
];
const convertTests = [
  ['absent', null, true], ['undefined', U], ['null', null], ['type a', 'a'], ['type ""', ''],
  ['props', obj([['type', 'b'], ['value', 1]])], ['array', arr(['b', obj([['type', 'a']])])],
  ['function', fn('t')], ['plain function', fn('tp')], ['check', check(fn('t'))], ['check of a check', check(check('a'))],
  ['number', 5], ['symbol', sym('x')], ['array with a symbol', arr(['a', sym('x')])], ['uint8array', ta('Uint8Array', [0])],
];
for (const [tn, test, absent] of convertTests) {
  add({
    name: `convert ${tn}`, op: 'convert',
    fns: { t: F([RET(1), RET(0), { throw: obj([['thrown', true]]) }], RET(true)), tp: F([], RET('y'), { plain: true }) },
    vals: [], args: absent ? [] : [test], calls: convertCalls,
  });
}
add({
  name: 'convert array tests are converted once', op: 'convert', fns: {},
  vals: [arr(['a'], 'tests')], args: [ref('tests')],
  calls: [{ this: U, args: [obj([['type', 'b']])] }, { do: [['push', ID('tests'), 'b'], ['set', ID('tests'), 0, 'c']] },
    { this: U, args: [obj([['type', 'b']])] }, { this: U, args: [obj([['type', 'a']])] }],
});
add({
  name: 'convert props tests are read when the check runs', op: 'convert', fns: {},
  vals: [obj([['type', 'a']], 'props')], args: [ref('props')],
  calls: [{ this: U, args: [obj([['type', 'b']])] }, { do: [['set', ID('props'), 'type', 'b']] },
    { this: U, args: [obj([['type', 'b']])] }, { do: [['del', ID('props'), 'type'], ['set', ID('props'), 'x', 1]] },
    { this: U, args: [obj([['type', 'b'], ['x', 1]])] }, { this: U, args: [obj([['type', 'b']])] }],
});
add({
  name: 'convert a props test of its node', op: 'convert', fns: {},
  vals: [obj([['type', 'a'], ['k', 1]], 'self')], args: [ref('self')],
  calls: [{ this: U, args: [ref('self')] }, { do: [['set', ID('self'), 'k', 2]] }, { this: U, args: [ref('self')] }],
});
add({
  name: 'convert reads: a logged props test, read at each call', op: 'convert', fns: {},
  vals: [log([['type', 'a', 'b'], ['1', 'x']], 'LP')], args: [ref('LP')],
  calls: [{ this: U, args: [obj([['type', 'a'], ['1', 'x']])] }, { this: U, args: [obj([['type', 'a'], ['1', 'x']])] },
    { this: U, args: [log([['type', 'b'], ['1', 'x', 'y']], 'L')] }, { this: U, args: [ref('L')] },
    { do: [['set', ID('LP'), 'type', 'c'], ['del', ID('LP'), '1']] }, { this: U, args: [5] }],
});
add({
  name: 'convert reads: a check of a logged node, with an index and a logged parent', op: 'convert', fns: {},
  vals: [log([['type', 'p'], ['children', null]], 'LPar')], args: ['a'],
  calls: [{ this: U, args: [log([['type', 'a']], 'L'), 0, ref('LPar')] }, { this: U, args: [log([['tagName', 'a']], 'L2')] }],
});
for (const [sa, sb] of [[[null], [U]], [[], [null]], [[], []], [['a'], ['a']], [[fn('t')], [fn('t')]],
  [[U, 'ignored'], [null]]]) {
  add({ name: `same ${JSON.stringify(sa)} ${JSON.stringify(sb)}`, op: 'same', fns: { t: F() }, vals: [], args: [sa, sb] });
}
// Deep and cyclic array tests.
const nested = { $: 'nest', n: 1000, inner: 'a' };
add({
  name: 'convert a test nested in 1000 arrays', op: 'convert', fns: {}, vals: [], args: [nested],
  calls: [{ this: U, args: [obj([['type', 'a']])] }, { this: U, args: [obj([['type', 'b']])] }],
});
add({
  name: 'convert an array test that holds itself', op: 'convert', fns: {}, overflow: true,
  vals: [arr(['a'], 'cyc'), { $: 'do', actions: [['push', ID('cyc'), ref('cyc')]] }], args: [ref('cyc')], calls: [],
});

// ---- the walks --------------------------------------------------------------
// The standard tree: root > [a > [text, b > [text]], c, a > [text]]
const stdTree = () =>
  tree(['root', [], [
    ['a', [], [['text', [['value', 'x']]], ['b', [], [['text', [['value', 'y']]]]]]],
    ['c', [['value', 'z']]],
    ['a', [], [['text', [['value', 'w']]]]],
  ]]);
const walkOps = ['visitParents', 'visit'];
// visitor ids: v (scripted); in visit the arguments are (node, index, parent), in visitParents (node, parents).
const parentRef = op => (op === 'visit' ? A(2) : LAST(A(1)));

function walk(op, name, args, fns, vals = [], extra = {}) {
  add(Object.assign({ name: `${op} ${name}`, op, fns, vals, args }, extra));
}

for (const op of walkOps) {
  const T = stdTree();
  const v = F();
  // Argument shapes.
  walk(op, 'visitor only', [T, fn('v')], { v });
  walk(op, 'visitor and reverse true', [T, fn('v'), true], { v });
  walk(op, 'visitor and reverse "yes"', [T, fn('v'), 'yes'], { v });
  walk(op, 'visitor and reverse 0', [T, fn('v'), 0], { v });
  walk(op, 'visitor and reverse object', [T, fn('v'), obj([])], { v });
  walk(op, 'test a', [T, 'a', fn('v')], { v });
  walk(op, 'test a and reverse', [T, 'a', fn('v'), 1], { v });
  walk(op, 'test text and reverse null', [T, 'text', fn('v'), null], { v });
  walk(op, 'test null', [T, null, fn('v')], { v });
  walk(op, 'test undefined', [T, U, fn('v')], { v });
  walk(op, 'test ""', [T, '', fn('v')], { v });
  walk(op, 'test zero', [T, 0, fn('v')], { v });
  walk(op, 'test false', [T, false, fn('v')], { v });
  walk(op, 'test props', [T, obj([['type', 'text'], ['value', 'y']]), fn('v')], { v });
  walk(op, 'test array', [T, arr(['c', obj([['type', 'b']])]), fn('v')], { v });
  walk(op, 'test function', [T, fn('t'), fn('v')], { v, t: F([RET(true), RET(false), RET(1), RET('')], RET(true)) });
  walk(op, 'test function, reverse', [T, fn('t'), fn('v'), true], { v, t: F([RET(false)], RET(true)) });
  walk(op, 'test check', [T, check('text'), fn('v')], { v });
  walk(op, 'test function and no visitor', [T, fn('v'), U, true], { v });
  walk(op, 'tree only', [T], {});
  walk(op, 'test that no node passes and no visitor', [T, 'zzz'], {});
  walk(op, 'test a and no visitor', [T, 'a'], {});
  walk(op, 'test a and a number as visitor', [T, 'a', 5], {});
  walk(op, 'test a and a string as visitor', [T, 'a', 'v'], {});
  walk(op, 'a number as test and a visitor', [T, 5, fn('v')], { v });
  walk(op, 'plain visitor', [T, fn('pv')], { pv: F([], RET(U), { plain: true }) });
  walk(op, 'plain test', [T, fn('pt'), fn('v')], { v, pt: F([], RET(true), { plain: true }) });

  // What the visitor returns.
  const results = [
    ['undefined', U], ['null', null], ['true', true], ['false', false], ['"skip"', 'skip'], ['"exit"', 'exit'],
    ['0', 0], ['1', 1], ['2', 2], ['-1', -1], ['NaN', NaN_], ['1.5', 1.5], ['Infinity', INF], ['-0', NZ],
    ['empty array', arr([])], ['[false]', arr([false])], ['[true]', arr([true])], ['["skip"]', arr(['skip'])],
    ['["skip", 2]', arr(['skip', 2])], ['[true, 3]', arr([true, 3])], ['[undefined, 0]', arr([U, 0])],
    ['[false, 1]', arr([false, 1])], ['["2"]', arr([U, '2'])], ['object', obj([])], ['bigint', big(1)],
    ['[0]', arr([0])], ['[null, -1]', arr([null, -1])], ['[true, 1.5]', arr([true, 1.5])],
  ];
  for (const at of [0, 1, 2, 4, 7]) {
    for (const [rn, r] of results) {
      for (const rev of [false, true]) {
        const steps = [];
        steps[at] = RET(r);
        for (let i = 0; i < at; i++) steps[i] = {};
        walk(op, `returns ${rn} at call ${at}${rev ? ', reverse' : ''}`, rev ? [stdTree(), fn('v'), true] : [stdTree(), fn('v')],
          { v: F(steps) });
      }
    }
  }
}

// Changes to the tree during the walk.
for (const op of walkOps) {
  const pr = parentRef(op);
  const mut = (name, steps, args = rev => (rev ? [stdTree(), fn('v'), true] : [stdTree(), fn('v')])) => {
    for (const rev of [false, true]) walk(op, `changes: ${name}${rev ? ', reverse' : ''}`, args(rev), { v: F(steps) });
  };
  mut('remove the node at call 2', [{}, {}, { do: [['splice', GET(pr, 'children'), 0, 1]] }]);
  mut('remove the node at call 2 and return its index', [{}, {}, { do: [['splice', GET(pr, 'children'), 0, 1]], ret: 0 }]);
  mut('insert a node before at call 1', [{}, { do: [['splice', GET(pr, 'children'), 0, 0, obj([['type', 'new']], 'new1')]] }]);
  mut('insert a node after at call 1', [{}, { do: [['splice', GET(pr, 'children'), 1, 0, obj([['type', 'new']], 'new1')]] }]);
  mut('replace the parent\'s children at call 2', [{}, {}, { do: [['set', pr, 'children', arr([obj([['type', 'x']], 'x1'), obj([['type', 'y']], 'y1')], 'xs')]] }]);
  mut('empty the parent\'s children at call 1', [{}, { do: [['set', pr, 'children', arr([], 'none')]] }]);
  mut('set the parent\'s children to null at call 1', [{}, { do: [['set', pr, 'children', null]] }]);
  mut('set the parent\'s children to a string at call 1', [{}, { do: [['set', pr, 'children', 'abc']] }]);
  mut('delete the parent\'s children at call 1', [{}, { do: [['del', pr, 'children']] }]);
  mut('set the node\'s children to null at call 0', [{ do: [['set', A(0), 'children', null]] }]);
  mut('set the node\'s children to a number at call 0', [{ do: [['set', A(0), 'children', 7]] }]);
  mut('give a leaf children at call 2', [{}, {}, { do: [['set', A(0), 'children', arr([obj([['type', 'leafchild']], 'lc')], 'lcs')]] }]);
  mut('change the type of the next node at call 1', [{}, { do: [['set', ID('n5'), 'type', 'changed']] }]);
  mut('append to the root\'s children at call 3', [{}, {}, {}, { do: [['push', ID('n1c'), obj([['type', 'tail']], 't1')]] }]);
  mut('move the node to the end at call 1', [{}, { do: [['splice', GET(pr, 'children'), 0, 1], ['push', GET(pr, 'children'), val(A(0))]] }]);
  mut('put the node in twice at call 1', [{}, { do: [['push', GET(pr, 'children'), val(A(0))]] }]);
  if (op === 'visitParents') {
    mut('push to the parents at call 1', [{}, { do: [['push', A(1), obj([['type', 'fake'], ['children', arr([])]], 'fake')]] }]);
    mut('empty the parents at call 2', [{}, {}, { do: [['splice', A(1), 0, 5]] }]);
    mut('push to the root\'s parents at call 0', [{ do: [['push', A(1), 'junk']] }]);
    walk(op, 'changes: a test sees the parents a visitor changed',
      [stdTree(), fn('t'), fn('v')], { t: F([], RET(true)), v: F([{}, { do: [['push', A(1), obj([['type', 'p'], ['children', arr([])]], 'fakep')]] }]) });
  }
  walk(op, 'changes: a test removes the node',
    [stdTree(), fn('t'), fn('v')], { t: F([{}, { do: [['splice', GET(A(2), 'children'), 0, 1]], ret: true }], RET(true)), v: F() });
  walk(op, 'changes: a test replaces the parent\'s children with a string',
    [stdTree(), fn('t'), fn('v')], { t: F([{}, { do: [['set', A(2), 'children', 'zz']], ret: true }], RET(true)), v: F() });
  walk(op, 'changes: a test sets the parent\'s children to null',
    [stdTree(), fn('t'), fn('v')], { t: F([{}, { do: [['set', A(2), 'children', null]], ret: true }], RET(true)), v: F() });
  walk(op, 'changes: a test gives the parent an indexOf',
    [stdTree(), fn('t'), fn('v')], {
      t: F([{}, { do: [['set', A(2), 'children', obj([['length', 3], ['0', ref('n2')], ['indexOf', fn('io')]], 'fakechildren')]], ret: true }], RET(true)),
      v: F(), io: F([], RET(42)),
    });
  walk(op, 'changes: a test sets the parent\'s children to a number',
    [stdTree(), fn('t'), fn('v')], { t: F([{}, { do: [['set', A(2), 'children', 5]], ret: true }], RET(true)), v: F() });
  walk(op, 'throws: the visitor throws at call 3', [stdTree(), fn('v')], { v: F([{}, {}, {}, { throw: 'thrown' }]) });
  walk(op, 'throws: a test throws', [stdTree(), fn('t'), fn('v')], { t: F([{}, {}, { throw: obj([['k', 1]]) }]), v: F() });
}

// Trees of other shapes.
const oddChildren = [
  ['non-object children', ['root', [], [['a'], 'str', ['b']]]],
  ['a number child', ['root', [], [['a'], 7]]],
  ['a null child', ['root', [], [null]]],
  ['an undefined child', ['root', [], [U]]],
  ['a symbol child', ['root', [], [sym('s')]]],
  ['a bigint child', ['root', [], [big(3)]]],
  ['a NaN child', ['root', [], [NaN_]]],
  ['a -0 child', ['root', [], [NZ]]],
  ['a true child', ['root', [], [true]]],
  ['an array child', ['root', [], [arr([obj([['type', 'x']])])]]],
  ['a function child', ['root', [], [fn('fc')]]],
  ['a map child', ['root', [], [MAP]]],
  ['a uint8array child', ['root', [], [ta('Uint8Array', [1]), ['x']]]],
  ['children a string', ['root', [], 'ab']],
  ['children an empty string', ['root', [], '']],
  ['children a long string', ['root', [], 'x'.repeat(120)]],
  ['children an emoji string', ['root', [], 'a\u{1F600}b']],
  ['children a number', ['root', [], 3]],
  ['children 0', ['root', [], 0]],
  ['children true', ['root', [], true]],
  ['children null', ['root', [], null]],
  ['children an object', ['root', [], obj([])]],
  ['children array-like', ['root', [], obj([['length', 2], ['0', obj([['type', 'x']])], ['1', obj([['type', 'y']])]])]],
  ['children array-like with a string length', ['root', [], obj([['length', '2'], ['0', obj([['type', 'x']])], ['1', obj([['type', 'y']])]])]],
  ['children array-like with length 1.5', ['root', [], obj([['length', 1.5], ['0', obj([['type', 'x']])], ['1', obj([['type', 'y']])]])]],
  ['children array-like with length -1', ['root', [], obj([['length', -1]])]],
  ['children array-like with length NaN', ['root', [], obj([['length', NaN_]])]],
  ['children array-like with length true', ['root', [], obj([['length', true], ['0', obj([['type', 'x']])]])]],
  ['children array-like with length null', ['root', [], obj([['length', null]])]],
  ['children array-like with a bigint length', ['root', [], obj([['length', big(2)], ['0', obj([['type', 'x']])], ['1', obj([['type', 'y']])]])]],
  ['children array-like with a symbol length', ['root', [], obj([['length', sym('l')]])]],
  ['children array-like with an object length', ['root', [], obj([['length', obj([])]])]],
  ['children array-like with an array length', ['root', [], obj([['length', arr([2])], ['0', obj([['type', 'x']])]])]],
  ['children array-like with a uint8array length', ['root', [], obj([['length', ta('Uint8Array', [2])], ['0', obj([['type', 'x']])], ['1', obj([['type', 'y']])]])]],
  ['children array-like with an Infinity length', ['root', [], obj([['length', INF], ['0', obj([['type', 'x']])], ['1', NaN_]])]],
  ['children array-like with a "1.5" key', ['root', [], obj([['length', 2], ['0', obj([['type', 'x']])], ['1', obj([['type', 'y']])], ['1.5', obj([['type', 'half']])]])]],
  ['children a uint8array', ['root', [], ta('Uint8Array', [1, 2])]],
  ['children an empty uint8array', ['root', [], ta('Uint8Array', [])]],
  ['children a function', ['root', [], fn('fc')]],
  // A check is a function of three parameters: its length is 3, and the walk reads three children that are not there.
  // The check of no test, function ok(), has none.
  ['children a check', ['root', [], check('a')]],
  ['children the check of no test', ['root', [], check()]],
  ['children a map', ['root', [], MAP]],
  ['duplicate children', null],
  ['no type anywhere', [null, [], [[null], [null, [], [[null]]]]]],
  ['hast and xast nodes', ['root', [], [['element', [['tagName', 'p']], [['text']]], ['element', [['name', 'x']]], ['element', [['tagName', 5]]]]]],
];
for (const op of walkOps) {
  for (const [on, desc] of oddChildren) {
    let T;
    let vals = [];
    if (desc === null) {
      // The same node twice in its parent's children, and in two parents.
      vals = [obj([['type', 'dup'], ['children', arr([obj([['type', 'inner']], 'inner')], 'dupc')]], 'dup')];
      T = obj([['type', 'root'], ['children', arr([ref('dup'), obj([['type', 'mid'], ['children', arr([ref('dup')], 'midc')]], 'mid'), ref('dup')], 'rootc')]], 'root');
    } else {
      T = tree(desc);
    }
    const fns = { v: F(), t: F([], RET(true)), fc: F() };
    for (const rev of [false, true]) {
      walk(op, `odd tree: ${on}${rev ? ', reverse' : ''}`, rev ? [T, fn('v'), true] : [T, fn('v')], fns, vals);
      walk(op, `odd tree with a test: ${on}${rev ? ', reverse' : ''}`, rev ? [T, 'x', fn('v'), true] : [T, 'x', fn('v')], fns, vals);
    }
    walk(op, `odd tree with a test function: ${on}`, [T, fn('t'), fn('v')], fns, vals);
  }
  // A visitor that returns indexes outside the children, fractions, and indexes into an array-like.
  walk(op, 'jumps: to 1.5 in an array-like', [tree(['root', [], obj([['length', 3], ['0', obj([['type', 'x']])], ['1.5', obj([['type', 'half']])], ['2', obj([['type', 'z']])]])]), 'x', fn('v')],
    { v: F([RET(1.5)]) });
  walk(op, 'jumps: to 1.5 in an array', [stdTree(), fn('v')], { v: F([{}, RET(1.5)]) });
  walk(op, 'jumps: back to 0 twice', [stdTree(), fn('v')], { v: F([{}, {}, RET(0), {}, RET(0)]) });
  walk(op, 'jumps: to -0', [stdTree(), 'c', fn('v')], { v: F([RET(NZ)]) });
  walk(op, 'jumps: to 2^53', [stdTree(), fn('v')], { v: F([{}, RET(num(2 ** 53))]) });
  walk(op, 'jumps: to 1e21', [stdTree(), fn('v')], { v: F([{}, RET(1e21)]) });
  walk(op, 'jumps: to -Infinity in reverse', [stdTree(), fn('v'), true], { v: F([{}, RET(NINF)]) });
  // Deep and cyclic trees.
  const chain = { $: 'chain', n: 2001, type: 'k' };
  walk(op, 'a chain of 2001 nodes', [chain, fn('v')], { v: F([], {}, { count: true }) });
  walk(op, 'a chain of 2001 nodes, with a test', [chain, 'k', fn('v')], { v: F([], {}, { count: true }) });
  walk(op, 'a tree that holds itself', [ref('cyc'), 'zzz'], {},
    [obj([['type', 'r'], ['children', arr([], 'cycc')]], 'cyc'), { $: 'do', actions: [['push', ID('cycc'), ref('cyc')]] }],
    { overflow: true });
  walk(op, 'a tree that holds itself, with a visitor', [ref('cyc'), fn('v')], { v: F([], {}, { count: true }) },
    [obj([['type', 'r'], ['children', arr([], 'cycc')]], 'cyc'), { $: 'do', actions: [['push', ID('cycc'), ref('cyc')]] }],
    { overflow: true });
  walk(op, 'a tree that holds itself, exited', [ref('cyc'), fn('v')], { v: F([{}, {}, {}, RET(false)]) },
    [obj([['type', 'r'], ['children', arr([], 'cycc')]], 'cyc'), { $: 'do', actions: [['push', ID('cycc'), ref('cyc')]] }]);
  walk(op, 'a tree that holds itself, skipped', [ref('cyc'), fn('v')], { v: F([{}, {}, RET('skip')], RET(false)) },
    [obj([['type', 'r'], ['children', arr([], 'cycc')]], 'cyc'), { $: 'do', actions: [['push', ID('cycc'), ref('cyc')]] }]);
  // Roots that are not nodes.
  for (const [rn, root] of [['undefined', U], ['null', null], ['a string', 'r'], ['a number', 1], ['an array', arr([obj([['type', 'a']])])],
    ['an empty object', obj([])], ['a function', fn('fc')], ['a map', MAP], ['true', true]]) {
    walk(op, `root ${rn}`, [root, fn('v')], { v: F(), fc: F() });
    walk(op, `root ${rn}, with a test`, [root, 'a', fn('v')], { v: F(), fc: F() });
  }
}

// The reads the walks make, seen by logged objects: the naming of the function that visits a node (type, tagName,
// name, type again), the two reads of children before its children are walked, their length and elements at each
// step, and parent.children in visit. A property's values in turn show which read sees which value.
const loggedTree = () =>
  log([['type', 'root'], ['children', arr([
    log([['type', 'element'], ['tagName', 'p'], ['children', arr([log([['type', 'leaf'], ['tagName', 5], ['name', 'n']], 'L5')], 'L2c')]], 'L2'),
    log([['type', 'element'], ['name', 'x']], 'L3'),
    log([['type', 'text'], ['value', 'v']], 'L4'),
    log([['type', 5], ['tagName', 'q']], 'L6'),
    obj([['type', 'plain'], ['tagName', 'div']], 'P7'),
  ], 'L1c')]], 'L1');
const one = (props, extra = []) => log([...props, ...extra], 'L');
const kids = (...specs) => ['children', ...specs];
const readCases = [
  ['a tree of logged nodes', loggedTree()],
  ['a type that becomes a symbol', one([['type', 'a', sym('s')]])],
  ['a type that becomes a number', one([['type', 'a', 7]])],
  ['a type that becomes an object', one([['type', 'a', obj([])]])],
  ['a type that becomes a bigint', one([['type', 'a', big(1)]])],
  ['a type that becomes a string', one([['type', 5, 'a']])],
  ['a tagName that becomes a symbol', one([['type', 'a'], ['tagName', 'p', sym('t')]])],
  ['a tagName that becomes ""', one([['type', 'a'], ['tagName', 'p', '']])],
  ['a tagName that becomes a number', one([['type', 'a'], ['tagName', 'p', 3]])],
  ['a name that becomes a symbol', one([['type', 'a'], ['tagName', 1], ['name', 'x', sym('n')]])],
  ['a name that becomes an object', one([['type', 'a'], ['name', 'x', obj([])]])],
  ['a tagName "" and a name', one([['type', 'a'], ['tagName', ''], ['name', 'x']])],
  ['children that become null', one([['type', 'root'], kids(arr([obj([['type', 'a']], 'a1')], 'c1'), null)])],
  ['children that become undefined', one([['type', 'root'], kids(arr([obj([['type', 'a']], 'a1')], 'c1'), U)])],
  ['children that are null first', one([['type', 'root'], kids(null, arr([obj([['type', 'a']], 'a1')], 'c1'))])],
  ['children that become another array', one([['type', 'root'],
    kids(arr([obj([['type', 'a']], 'a1'), obj([['type', 'b']], 'b1')], 'c1'), ref('c1'), arr([obj([['type', 'c']], 'c2x')], 'c2'))])],
  ['children that become a string', one([['type', 'root'], kids(arr([obj([['type', 'a']], 'a1')], 'c1'), 'xy')])],
  ['logged children', one([['type', 'root'],
    kids(log([['length', 2], ['0', obj([['type', 'a']], 'a1')], ['1', obj([['type', 'b']], 'b1')]], 'LC'))])],
  ['logged children with an indexOf', one([['type', 'root'],
    kids(log([['length', 2], ['0', obj([['type', 'a']], 'a1')], ['1', obj([['type', 'b']], 'b1')], ['indexOf', fn('io')]], 'LC'))])],
  ['logged children whose length changes', one([['type', 'root'],
    kids(log([['length', 2, 2, 1], ['0', obj([['type', 'a']], 'a1')], ['1', obj([['type', 'b']], 'b1')]], 'LC'))])],
  ['logged children whose elements change', one([['type', 'root'],
    kids(log([['length', 2], ['0', obj([['type', 'a']], 'a1'), obj([['type', 'z']], 'z1')], ['1', 5, obj([['type', 'b']], 'b1')]], 'LC'))])],
  ['a parent whose children become null', obj([['type', 'root'], ['children', arr([
    one([['type', 'mid'], kids(arr([obj([['type', 'a']], 'a1')], 'c1'), ref('c1'), ref('c1'), null)]),
  ], 'rootc')]], 'root')],
];
for (const op of walkOps) {
  for (const [rn, T] of readCases) {
    const fns = { v: F(), t: F([], RET(true)), io: F([], RET(42)) };
    walk(op, `reads: ${rn}`, [T, fn('v')], fns);
    walk(op, `reads: ${rn}, reverse`, [T, fn('v'), true], fns);
    walk(op, `reads: ${rn}, with no node passing`, [T, 'zzz'], fns);
  }
  const T = loggedTree();
  const fns = { v: F(), t: F([], RET(true)) };
  walk(op, 'reads: a tree of logged nodes, with a test', [T, 'element', fn('v')], fns);
  walk(op, 'reads: a tree of logged nodes, with a props test', [T, obj([['type', 'text'], ['value', 'v']]), fn('v')], fns);
  walk(op, 'reads: a tree of logged nodes, with a test function', [T, fn('t'), fn('v')], fns);
  walk(op, 'reads: a tree of logged nodes, skipped', [T, fn('v')], { v: F([{}, RET('skip')]) });
  walk(op, 'reads: a tree of logged nodes, exited', [T, fn('v')], { v: F([{}, {}, RET(false)]) });
  walk(op, 'reads: a tree of logged nodes, jumping back', [T, fn('v')], { v: F([{}, {}, {}, RET(0)]) });
  walk(op, 'reads: a tree of logged nodes, which a visitor changes', [T, fn('v')],
    { v: F([{}, { do: [['set', A(0), 'type', 'x'], ['splice', ID('L1c'), 1, 1], ['set', ID('P7'), 'children', arr([], 'P7c')]] }]) });
  // A length that is an array holding itself: its string is "" (join gives "" for an array it is joining already), so
  // it compares as 0, and the walk goes on from the -0.5 that the visitor returns, to a child that is not there.
  walk(op, 'reads: logged children whose length becomes an array that holds itself',
    [one([['type', 'root'], kids(log([['length', 1, arr([ref('selflen')], 'selflen')], ['0', obj([['type', 'a']], 'a1')], ['indexOf', fn('io')]], 'LC'))]), fn('v')],
    { v: F([{}, RET(-0.5)]), io: F([], RET(0)) });
}

// ---- random walks ---------------------------------------------------------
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
const r = rng(20261129);
const pick = list => list[Math.floor(r() * list.length)];
const chance = p => r() < p;
const types = ['root', 'a', 'b', 'c', 'text'];
// A random tree; with logP, each node is a logged object with that chance (and the random numbers drawn without it
// are the same, so the trees of the first random walks do not depend on the later ones).
function randomTree(logP = 0) {
  let k = 0;
  const node = depth => {
    const id = 'r' + ++k;
    const props = [['type', pick(types)]];
    if (chance(0.3)) props.push(['value', pick(['v', 1, U])]);
    if (depth < 4 && chance(depth === 0 ? 1 : 0.55)) {
      const n = Math.floor(r() * 4) + (depth === 0 ? 1 : 0);
      const items = [];
      for (let i = 0; i < n; i++) items.push(chance(0.03) ? pick(['s', 3, null, U]) : node(depth + 1));
      props.push(['children', arr(items, id + 'c')]);
    }
    if (logP && chance(logP)) {
      // A logged node: its type may change at the second read, its children (read twice before they are walked, then
      // at every step) may become empty or null; it may have a tagName or a name.
      const lp = props.map(([key, spec]) => {
        if (key === 'type' && chance(0.15)) return [key, spec, pick([...types, 5])];
        if (key === 'children' && chance(0.2)) return [key, spec, ref(id + 'c'), pick([null, arr([]), ref(id + 'c')])];
        return [key, spec];
      });
      if (chance(0.3)) lp.push(['tagName', pick(['p', 'div', '', 5])]);
      if (chance(0.3)) lp.push(['name', pick(['x', ''])]);
      return log(lp, id);
    }
    return obj(props, id);
  };
  const root = node(0);
  return [root, k];
}
const randomResults = [U, U, U, null, true, false, 'skip', 'skip', 0, 1, 2, -1, NaN_, 1.5, arr([false]), arr(['skip']),
  arr(['skip', 1]), arr([true, 0]), arr([U, 2]), arr([]), 'exit', obj([])];
const randomTests = () => pick([null, 'a', 'b', 'text', '', arr(['a', 'c']), obj([['type', 'b']]), obj([['value', 'v']]),
  fn('t'), arr([fn('t'), 'c']), check('a'), check(fn('t'))]);
function randomStep(op, k) {
  const step = {};
  const pr = parentRef(op);
  if (chance(0.5)) step.ret = pick(randomResults);
  if (chance(0.25)) {
    const acts = [];
    const nacts = 1 + Math.floor(r() * 2);
    for (let i = 0; i < nacts; i++) {
      const what = Math.floor(r() * 9);
      if (what === 0) acts.push(['splice', GET(pr, 'children'), Math.floor(r() * 3), 1]);
      else if (what === 1) acts.push(['splice', GET(pr, 'children'), Math.floor(r() * 3), 0, obj([['type', pick(types)]], `new${k}x${i}`)]);
      else if (what === 2) acts.push(['set', A(0), 'children', pick([null, arr([], `e${k}x${i}`), 'ab', 2])]);
      else if (what === 3) acts.push(['set', A(0), 'type', pick(types)]);
      else if (what === 4) acts.push(['push', GET(pr, 'children'), val(A(0))]);
      else if (what === 5) acts.push(['del', A(0), 'children']);
      else if (what === 6) acts.push(['set', pr, 'children', arr([obj([['type', 'a']], `s${k}x${i}`)], `sc${k}x${i}`)]);
      else if (what === 7 && op === 'visitParents') acts.push(['push', A(1), obj([['type', 'p'], ['children', arr([])]], `fp${k}x${i}`)]);
      else acts.push(['set', A(0), 'value', pick(['v', 2])]);
    }
    step.do = acts;
  }
  if (chance(0.02)) step.throw = 'thrown';
  return step;
}
for (const op of walkOps) {
  for (let i = 0; i < 220; i++) {
    const [T] = randomTree();
    const steps = [];
    const n = Math.floor(r() * 10);
    for (let k = 0; k < n; k++) steps.push(randomStep(op, k));
    const fns = { v: F(steps) };
    const shape = Math.floor(r() * 4);
    let args;
    if (shape === 0) args = [T, fn('v')];
    else if (shape === 1) args = [T, fn('v'), pick([true, false, 1, null])];
    else if (shape === 2) args = [T, randomTests(), fn('v')];
    else args = [T, randomTests(), fn('v'), pick([true, false, 'r', U])];
    fns.t = F(Array.from({ length: 6 }, () => RET(pick([true, false, 1, 0, U, 'x']))), RET(true));
    walk(op, `random ${i}`, args, fns);
  }
}
// Random walks over trees with logged nodes, after the others (so that adding them changed none of those).
for (const op of walkOps) {
  for (let i = 0; i < 80; i++) {
    const [T] = randomTree(0.5);
    const steps = [];
    const n = Math.floor(r() * 10);
    for (let k = 0; k < n; k++) steps.push(randomStep(op, k));
    const fns = { v: F(steps) };
    const shape = Math.floor(r() * 4);
    let args;
    if (shape === 0) args = [T, fn('v')];
    else if (shape === 1) args = [T, fn('v'), pick([true, false, 1, null])];
    else if (shape === 2) args = [T, randomTests(), fn('v')];
    else args = [T, randomTests(), fn('v'), pick([true, false, 'r', U])];
    fns.t = F(Array.from({ length: 6 }, () => RET(pick([true, false, 1, 0, U, 'x']))), RET(true));
    walk(op, `random reads ${i}`, args, fns);
  }
}

// ---- color ------------------------------------------------------------------
const colors = ['', 'x', 'root', 'element<div>', 'a\u001b[0mb', '\u65e5\u672c', 'a\u{1F600}', 'line\nbreak'];

// ---- the operators of internal/jsop -------------------------------------------------
// Each pair of operands through a + b, a < b and a > b; each receiver's indexOf of each operand.
const operands = [
  U, null, true, false, 0, NZ, 1, -1, 1.5, 2, NaN_, INF, NINF, num(2 ** 53), 1e21,
  '', '0', '1', '-1', '2', 'abc', 'abd', 'ab', '1e', '1e-1', ' 2 ', '0x10', '-0x10', '0x-1', '0b11', '0o7', '+5', '-', ' 0x1F ', 'Infinity', '\uffff', '\u{1F600}',
  big(0), big(1), big(-1), big(2), big('18446744073709551616'), sym('s'),
  obj([]), arr([]), arr([2]), arr(['a', 'b']), arr([null, U]), ta('Uint8Array', [1, 2]), MAP, ERR,
  // arrays that hold themselves: join gives "" for an array it is joining already ("" and "1,,2")
  arr([ref('self')], 'self'), arr([1, ref('self1'), 2], 'self1'),
  // an object on the right of a BigInt: V8 compares the number of the object's string, not its BigInt (0n < [1.5],
  // 9007199254740993n > ["9007199254740993"]), though it compares a string itself as the specification says
  big('9007199254740993'), '1.5', '9007199254740993', arr([1.5]), arr(['9007199254740993']), arr(['Infinity']), ta('Float64Array', [0.5]),
];
const receivers = [
  arr([]), arr([1, '1', NaN_, null, U, 2, 1]), arr([NZ, false, '', big(1), 'abc']), 'abc', 'a\u{1F600}b2', '',
  'undefinednull[object Object]', ta('Uint8Array', [0, 1, 2]), ta('Float64Array', [5]), ta('BigInt64Array', [1]),
];

process.stdout.write(JSON.stringify({
  comment: 'Generated by tools/gen_unist_cases.cjs; the case language is documented in internal/unistspec/spec.go.',
  colors,
  operands,
  receivers,
  cases,
}, null, 0) + '\n');
