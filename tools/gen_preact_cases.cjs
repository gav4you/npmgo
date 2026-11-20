// Generates parity/preact/cases.json, the preact parity cases (the case language is documented in
// internal/preactspec/spec.go).
// Run: node tools/gen_preact_cases.cjs > parity/preact/cases.json
'use strict';

// ---- case-language helpers ------------------------------------------------
const isExpr = x => x !== null && typeof x === 'object' && !Array.isArray(x) && '$' in x;
const U = { $: 'undef' };
const num = v => ({ $: 'num', v: String(v) });
const big = v => ({ $: 'big', v: String(v) });
const sym = d => ({ $: 'sym', d });
const symfor = k => ({ $: 'symfor', k });
const o = obj => ({ $: 'obj', p: Object.entries(obj) });
const op = (...pairs) => ({ $: 'obj', p: pairs });
const arr = (...items) => ({ $: 'arr', items });
const props = p => (p === null || p === undefined ? null : isExpr(p) ? p : o(p));
const h = (t, p, ...c) => ({ $: 'h', t, p: props(p), c });
const C = n => ({ $: 'comp', n });
const frag = { $: 'frag' };
const ctx = n => ({ $: 'ctx', n });
const consumer = n => ({ $: 'consumer', n });
const val = n => ({ $: 'value', n });
const v = n => ({ $: 'var', n });
const self = { $: 'this' };
const get = (obj, k) => ({ $: 'get', o: obj, k });
const has = (obj, k) => ({ $: 'has', o: obj, k });
const call = (f, ...a) => ({ $: 'call', f, a });
const mcall = (obj, m, ...a) => ({ $: 'mcall', o: obj, m, a });
const api = (f, ...a) => ({ $: 'api', f, a });
const fn = (ps, ret, body, extra = {}) => Object.assign({ $: 'fn', ps }, body ? { body } : {}, ret === undefined ? {} : { ret }, extra);
const add = (a, b) => ({ $: 'add', a, b });
const sub = (a, b) => ({ $: 'sub', a, b });
const mul = (a, b) => ({ $: 'mul', a, b });
const eq = (a, b) => ({ $: 'eq', a, b });
const ne = (a, b) => ({ $: 'ne', a, b });
const leq = (a, b) => ({ $: 'leq', a, b });
const lt = (a, b) => ({ $: 'lt', a, b });
const gt = (a, b) => ({ $: 'gt', a, b });
const not = x => ({ $: 'not', v: x });
const and = (a, b) => ({ $: 'and', a, b });
const or = (a, b) => ({ $: 'or', a, b });
const cond = (c, t, f) => ({ $: 'cond', c, t, f });
const typeOf = x => ({ $: 'typeof', v: x });
const str = x => ({ $: 'str', v: x });
const cat = (...a) => ({ $: 'cat', a });
const len = x => ({ $: 'len', v: x });
const map = (a, f) => ({ $: 'map', a, f });
const g = n => ({ $: 'g', n });
const gset = (n, x) => ({ $: 'gset', n, v: x });
const promise = n => ({ $: 'promise', n });
const err = m => ({ $: 'error', m });
const typeErr = m => ({ $: 'typeerror', m });
const node = (c, ...path) => ({ $: 'node', c, path });
const container = n => ({ $: 'container', n });
const byid = id => ({ $: 'byid', id });
const logx = (x, label) => (label ? { $: 'log', v: x, label } : { $: 'log', v: x });
const seq = (...a) => ({ $: 'seq', a });
const vd = x => ({ $: 'vdump', v: x });
// statements
const let_ = (n, x) => ({ let: n, v: x });
const set_ = (n, x) => ({ set: n, v: x });
const pset = (obj, k, x) => ({ pset: [obj, k], v: x });
const do_ = x => ({ do: x });
const log_ = (x, label) => (label ? { log: x, label } : { log: x });
const if_ = (c, then, els) => (els ? { if: c, then, else: els } : { if: c, then });
const ret = x => ({ return: x });
const throw_ = x => ({ throw: x });
const try_ = (body, name, handle) => ({ try: body, catch: name, handle });
// shorthands
const P = k => get(v('props'), k);
const S = k => get(get(self, 'state'), k);
const TP = k => get(get(self, 'props'), k);
const setState = (x, cb) => (cb ? mcall(self, 'setState', x, cb) : mcall(self, 'setState', x));
const keep = n => do_(gset(n, self)); // keep the instance in a global
const psetx = (obj, k, x) => call(fn([], undefined, [pset(obj, k, x)])); // obj[k] = x as an expression
const pset_g = (n, k, x) => psetx(g(n), k, x);
// steps
const render = (x, into, replace) => Object.assign({ render: x }, into ? { into } : {}, replace ? { replace } : {});
const hydrate = (x, into) => Object.assign({ hydrate: x }, into ? { into } : {});
const doo = x => ({ do: x });
const logs = (x, label) => (label ? { log: x, label } : { log: x });
const flush = { flush: true };
const run = { run: true };
const advance = ms => ({ advance: ms });
const dispatch = (target, type, init) => Object.assign({ dispatch: target, type }, init ? { init } : {});
const dom = name => ({ dom: name || 'root' });
const resolve = (n, x) => (x === undefined ? { resolve: n } : { resolve: n, v: x });
const reject = (n, x) => (x === undefined ? { reject: n } : { reject: n, v: x });
const vdump = x => ({ vdump: x });
// components
const fc = (ret, body, extra = {}) => Object.assign({ kind: 'fn' }, body ? { body } : {}, { ret }, extra);
const cls = (methods, extra = {}) => Object.assign({ kind: 'class', methods: Object.entries(methods) }, extra);
const m = (ret, body, extra = {}) => Object.assign({}, body ? { body } : {}, ret === undefined ? {} : { ret }, extra);
const expr = x => ({ kind: 'expr', v: x });

const cases = [];
const names = new Set();
function add_(config, name, c) {
  const full = config + ': ' + name;
  if (names.has(full)) throw new Error('duplicate case ' + full);
  names.add(full);
  cases.push(Object.assign({ name: full, config }, c));
}
const core = (name, c) => add_('core', name, c);

// ---- smoke ------------------------------------------------------------------------
core('smoke: a div with text', { steps: [render(h('div', { id: 'a' }, 'hello')), dom()] });
core('smoke: raw DOM methods', { steps: [doo(mcall(container('root'), 'setAttribute', 'data-x', '1')), logs(mcall(container('root'), 'hasAttribute', 'data-x')), doo(mcall(container('root'), 'removeAttribute', 'id'))] });
core('smoke: re-render changes attributes', { steps: [
  render(h('div', { id: 'a', className: 'x', style: 'color: red' }, 'one')),
  render(h('div', { id: 'b', title: 't', style: o({ color: 'blue', width: 10 }) }, 'two')),
] });
core('smoke: function component with defaultProps', {
  comps: [['Greet', fc(h('span', null, 'Hi ', P('name'), ' ', P('punct')), null, { defaultProps: o({ punct: '!' }) })]],
  steps: [render(h(C('Greet'), { name: 'Ann' })), render(h(C('Greet'), { name: 'Bob', punct: '?' }))],
});
core('smoke: class component setState', {
  comps: [['Counter', cls({ render: m(h('b', null, S('n'))) }, { ctor: [pset(self, 'state', o({ n: 0 })), keep('c')] })]],
  steps: [render(h(C('Counter'))), doo(mcall(g('c'), 'setState', o({ n: 1 }))), logs(str('before flush')), flush, doo(mcall(g('c'), 'setState', fn(['s'], o({ n: add(get(v('s'), 'n'), 1) })))), flush],
});
core('smoke: keyed list reorder', { steps: [
  render(h('ul', null, ['a', 'b', 'c'].map(k => h('li', { key: k }, k)))),
  render(h('ul', null, ['c', 'a', 'b'].map(k => h('li', { key: k }, k)))),
  render(h('ul', null, ['b', 'd'].map(k => h('li', { key: k }, k)))),
] });
core('smoke: click handler', {
  comps: [['Btn', cls({ render: m(h('button', { onClick: fn(['e'], undefined, [log_(get(v('e'), 'type'), 'clicked'), do_(mcall(get(v('this'), 'x'), 'y'))]) }, 'n=', S('n'))) }, { ctor: [pset(self, 'state', o({ n: 0 }))] })]],
  steps: [render(h(C('Btn'))), dispatch(node('root', 0), 'click')],
});
core('smoke: context provider and consumer', {
  ctxs: [['theme', { default: 'light' }]],
  steps: [render(h('div', null, h(consumer('theme'), null, fn(['t'], h('i', null, v('t')))), h(ctx('theme'), { value: 'dark' }, h(consumer('theme'), null, fn(['t'], h('b', null, v('t'))))))) ],
});
core('smoke: error boundary', {
  comps: [
    ['Boom', fc(null, [throw_(err('boom'))])],
    ['Boundary', cls({ componentDidCatch: m(undefined, [do_(setState(o({ failed: true })))], { ps: ['e', 'info'] }), render: m(cond(S('failed'), 'failed', h(C('Boom')))) }, { ctor: [pset(self, 'state', o({}))] })],
  ],
  steps: [render(h(C('Boundary'))), flush],
});
core('smoke: unmount', {
  comps: [['Life', cls({ componentDidMount: m(), componentWillUnmount: m(), render: m(h('p', null, 'x')) })]],
  steps: [render(h(C('Life'))), render(null), render(h('div'))],
});

// ---- createElement, cloneElement, isValidElement, toChildArray, createRef ----------------------------------
const show = x => logs(x);
core('createElement: key and ref are taken out of props', { steps: [
  show(h('div', op(['key', 'k'], ['ref', null], ['id', 'x']))),
  show(h('div', op(['a', 1]), 'one')),
  show(h('div', op(['a', 1]), 'one', 'two', null)),
  show(h('div', op(['children', 'own']))),
  show(h('div', op(['children', 'own']), 'arg')),
  show(h('div', null, U)),
  show(api('createElement', 'p')),
  show(api('createElement', 'p', null)),
  show(api('h', 'p', U, 'x')),
  show(h('div', op(['key', 0]))),
  show(h('div', op(['key', U], ['ref', U]))),
] });
core('createElement: defaultProps fill undefined props only', {
  comps: [['D', fc(null, null, { defaultProps: o({ a: 1, b: 2, c: 3 }) })]],
  steps: [show(h(C('D'), op(['a', U], ['b', null]))), show(h(C('D'), null)), show(h(C('D'), op(['c', 0]), 'kid'))],
});
core('createElement: defaultProps on a class and null defaultProps', {
  comps: [['K', cls({}, { statics: { defaultProps: o({ x: 'dx' }) } })], ['N', fc(null, null, { defaultProps: null })]],
  steps: [show(h(C('K'), null)), show(h(C('N'), op(['y', 1])))],
});
core('createElement: vnode fields', { steps: [vdump(h('div', op(['key', 'a']), 'x')), vdump(h(frag, null)), logs(get(h('i', null), 'constructor')), logs(get(h('i', null), '__v'))] });
core('cloneElement: merges props, keeps key and ref unless given', {
  comps: [['D', fc(null, null, { defaultProps: o({ color: 'red' }) })]],
  steps: [
    doo(gset('a', h('div', op(['key', 'k'], ['ref', null], ['id', 'i'], ['title', 't']), 'kid'))),
    show(api('cloneElement', g('a'))),
    show(api('cloneElement', g('a'), op(['id', 'j'], ['key', 'k2']))),
    show(api('cloneElement', g('a'), null, 'new', 'kids')),
    show(api('cloneElement', g('a'), op(['title', U]))),
    show(api('cloneElement', h(C('D'), op(['color', 'blue'])), op(['color', U]))),
    show(api('cloneElement', g('a'), op(['key', 0]))),
    show(api('cloneElement', g('a'), op(['key', '']))),
    show(api('cloneElement', g('a'), U, U)),
  ],
});
core('isValidElement', { steps: [
  show(api('isValidElement', h('div', null))), show(api('isValidElement', null)), show(api('isValidElement', U)),
  show(api('isValidElement', 'str')), show(api('isValidElement', o({}))), show(api('isValidElement', o({ constructor: U }))),
  show(api('isValidElement', arr())), show(api('isValidElement', 0)), show(api('isValidElement', fn([], 1))),
] });
core('toChildArray flattens and drops null and booleans', { steps: [
  show(api('toChildArray', arr('a', arr('b', arr('c', null)), true, false, U, 0, '', h('i', null)))),
  show(api('toChildArray', null)), show(api('toChildArray', U)), show(api('toChildArray', 'x')), show(api('toChildArray', true)),
  show(api('toChildArray', arr())), show(api('toChildArray', 5)),
] });
core('createRef', { steps: [show(api('createRef')), show(eq(api('createRef'), api('createRef')))] });

// ---- text and children -----------------------------------------------------------------------------------
core('children: text, numbers, bigint and holes', { steps: [
  render(h('p', null, 'a', 1, num('-0'), num('NaN'), 1.5e21, big('12345678901234567890'), null, U, true, false, '')),
  render(h('p', null, 'a', 2, null, 'x', U, 'y')),
  render(h('p', null)),
] });
core('children: nested arrays become fragments', { steps: [
  render(h('div', null, arr('a', arr('b', 'c')), 'd')),
  render(h('div', null, arr('a'), arr('b', arr('c', 'e')), 'd')),
  render(h('div', null, 'd')),
] });
core('children: function children are skipped', { steps: [render(h('div', null, fn([], 'never'), 'x'))] });
core('children: objects that are not vnodes are skipped', { steps: [
  render(h('div', null, 'a', o({ type: 'b', props: o({}) }), 'c')),
  render(h('div', null, 'a', 'c')),
] });
core('children: a symbol child', { steps: [render(h('div', null, 'a', sym('s'), 'b')), render(h('div', null, 'a', 'b'))] });
core('children: the same vnode used twice is copied', { steps: [
  doo(gset('r', h('i', null, 'r'))),
  render(h('div', null, g('r'), h('b', null), g('r'))),
  vdump(g('r')),
  render(h('div', null, g('r'))),
] });
core('children: rendering the same vnode again is skipped', { steps: [
  doo(gset('v', h('div', null, 'same'))),
  render(g('v')), render(g('v')), vdump(g('v')),
] });
core('children: text replaced by element and back', { steps: [
  render(h('div', null, 'text')), render(h('div', null, h('span', null, 'el'))), render(h('div', null, 'text2')),
] });
core('children: element type change', { steps: [render(h('div', null, h('a', null, 'x'))), render(h('div', null, h('b', null, 'x')))] });

// ---- keyed and unkeyed diffs ------------------------------------------------------------------------------
const list = (keys, tag = 'li') => h('ul', null, keys.map(k => h(tag, op(['key', k]), String(k))));
const keyed = (name, ...seqs) => core('keys: ' + name, { steps: seqs.map(k => render(list(k))) });
keyed('append', ['a', 'b'], ['a', 'b', 'c']);
keyed('prepend', ['a', 'b'], ['z', 'a', 'b']);
keyed('insert in the middle', ['a', 'b', 'c'], ['a', 'x', 'b', 'c']);
keyed('remove first', ['a', 'b', 'c'], ['b', 'c']);
keyed('remove middle', ['a', 'b', 'c'], ['a', 'c']);
keyed('remove last', ['a', 'b', 'c'], ['a', 'b']);
keyed('swap two', ['a', 'b', 'c', 'd'], ['a', 'c', 'b', 'd']);
keyed('reverse', ['a', 'b', 'c', 'd', 'e'], ['e', 'd', 'c', 'b', 'a']);
keyed('move first to last', ['a', 'b', 'c', 'd'], ['b', 'c', 'd', 'a']);
keyed('move last to first', ['a', 'b', 'c', 'd'], ['d', 'a', 'b', 'c']);
keyed('replace all', ['a', 'b'], ['c', 'd']);
keyed('shuffle with insertions and removals', ['a', 'b', 'c', 'd', 'e', 'f'], ['f', 'x', 'b', 'e', 'y', 'a'], ['y', 'a', 'f']);
keyed('duplicate keys', ['a', 'a', 'b'], ['b', 'a', 'a', 'a']);
keyed('numeric and string keys compare loosely', [1, 2, 3], ['3', '1', '2']);
keyed('to empty and back', ['a', 'b'], [], ['b', 'a']);
core('keys: unkeyed children diff by position', { steps: [
  render(h('div', null, h('a', null), h('b', null), h('c', null))),
  render(h('div', null, h('b', null), h('c', null))),
  render(h('div', null, h('x', null), h('a', null), h('b', null), h('c', null))),
] });
core('keys: mixed keyed and unkeyed', { steps: [
  render(h('div', null, h('i', op(['key', 'a']), 'a'), h('i', null, 'u1'), h('i', op(['key', 'b']), 'b'), h('i', null, 'u2'))),
  render(h('div', null, h('i', op(['key', 'b']), 'b'), h('i', null, 'u2'), h('i', op(['key', 'a']), 'a'))),
] });
core('keys: same key different type', { steps: [
  render(h('div', null, h('a', op(['key', 'k']), 'x'), h('b', op(['key', 'j']), 'y'))),
  render(h('div', null, h('b', op(['key', 'k']), 'x'), h('a', op(['key', 'j']), 'y'))),
] });
core('keys: keyed components keep their instances', {
  comps: [['Item', cls({ componentDidMount: m(), componentWillUnmount: m(), render: m(h('li', null, TP('id'))) })]],
  steps: [
    render(h('ul', null, ['a', 'b', 'c'].map(k => h(C('Item'), op(['key', k], ['id', k]))))),
    render(h('ul', null, ['c', 'a'].map(k => h(C('Item'), op(['key', k], ['id', k]))))),
  ],
});

// ---- class components: lifecycles ---------------------------------------------------------------------
const lifecycle = {
  componentWillMount: m(), componentDidMount: m(),
  componentWillReceiveProps: m(undefined, undefined, { ps: ['p', 'c'] }),
  shouldComponentUpdate: m(true, undefined, { ps: ['p', 's', 'c'] }),
  componentWillUpdate: m(undefined, undefined, { ps: ['p', 's', 'c'] }),
  getSnapshotBeforeUpdate: m('snap', undefined, { ps: ['p', 's'] }),
  componentDidUpdate: m(undefined, undefined, { ps: ['p', 's', 'x'] }),
  componentWillUnmount: m(),
  render: m(h('div', null, TP('v'), h(C('Child'), op(['v', TP('v')])))),
};
const childLife = { componentDidMount: m(), componentDidUpdate: m(), componentWillUnmount: m(), render: m(h('span', null, TP('v'))) };
core('lifecycle: mount, update, unmount order', {
  comps: [['Child', cls(childLife)], ['Life', cls(lifecycle, { ctor: [keep('life')] })]],
  steps: [render(h(C('Life'), op(['v', 1]))), render(h(C('Life'), op(['v', 2]))), doo(mcall(g('life'), 'setState', o({ s: 1 }))), flush, render(null)],
});
core('lifecycle: shouldComponentUpdate false skips render but keeps props', {
  comps: [['Child', cls(childLife)], ['Gate', cls({ shouldComponentUpdate: m(eq(get(v('p'), 'v'), 9), undefined, { ps: ['p'] }), componentDidUpdate: m(), render: m(h(C('Child'), op(['v', TP('v')]))) }, { ctor: [keep('gate')] })]],
  steps: [render(h(C('Gate'), op(['v', 1]))), render(h(C('Gate'), op(['v', 2]))), logs(get(get(g('gate'), 'props'), 'v')), render(h(C('Gate'), op(['v', 9]))), doo(mcall(g('gate'), 'forceUpdate')), flush],
});
core('lifecycle: shouldComponentUpdate falsy but not false renders', {
  comps: [['Z', cls({ shouldComponentUpdate: m(0), render: m(TP('v')) })]],
  steps: [render(h(C('Z'), op(['v', 'a']))), render(h(C('Z'), op(['v', 'b'])))],
});
core('lifecycle: getDerivedStateFromProps replaces componentWillMount and componentWillReceiveProps', {
  comps: [['G', cls({ componentWillMount: m(), componentWillReceiveProps: m(), render: m(cat(S('fromProps'), '/', S('own'))) }, {
    ctor: [pset(self, 'state', o({ own: 'o' })), keep('g')],
    statics: { getDerivedStateFromProps: fn(['p', 's'], o({ fromProps: get(v('p'), 'v') })) },
  })]],
  steps: [render(h(C('G'), op(['v', 1]))), render(h(C('G'), op(['v', 2]))), doo(mcall(g('g'), 'setState', o({ own: 'x' }))), flush],
});
core('lifecycle: getDerivedStateFromProps returning null', {
  comps: [['G', cls({ render: m(str(S('n'))) }, { ctor: [pset(self, 'state', o({ n: 1 }))], statics: { getDerivedStateFromProps: fn(['p', 's'], null) } })]],
  steps: [render(h(C('G'), null)), render(h(C('G'), null))],
});
core('lifecycle: getSnapshotBeforeUpdate value reaches componentDidUpdate', {
  comps: [['S', cls({ getSnapshotBeforeUpdate: m(cat('was ', get(v('p'), 'v')), undefined, { ps: ['p', 's'] }), componentDidUpdate: m(undefined, undefined, { ps: ['p', 's', 'x'] }), render: m(TP('v')) })]],
  steps: [render(h(C('S'), op(['v', 1]))), render(h(C('S'), op(['v', 2])))],
});
core('lifecycle: componentWillReceiveProps only when props object changes', {
  comps: [['R', cls({ componentWillReceiveProps: m(undefined, undefined, { ps: ['p'] }), render: m(TP('v')) }, { ctor: [keep('r')] })]],
  steps: [render(h(C('R'), op(['v', 1]))), doo(mcall(g('r'), 'forceUpdate')), flush, render(h(C('R'), op(['v', 1])))],
});
core('lifecycle: componentDidMount of children before parents', {
  comps: [['A', cls({ componentDidMount: m(), render: m(h(C('B'), null)) })], ['B', cls({ componentDidMount: m(), render: m(h(C('Cc'), null)) })], ['Cc', cls({ componentDidMount: m(), render: m('leaf') })]],
  steps: [render(h(C('A'), null))],
});
core('lifecycle: componentWillUnmount order and DOM removal', {
  comps: [['A', cls({ componentWillUnmount: m(), render: m(h('div', null, h(C('B'), null), h(C('B2'), null))) })], ['B', cls({ componentWillUnmount: m(), render: m(h('i', null)) })], ['B2', cls({ componentWillUnmount: m(), render: m(null) })]],
  steps: [render(h(C('A'), null)), render(h('p', null))],
});

// ---- setState and forceUpdate ---------------------------------------------------------------------------------
const counter = (name, extra = {}) => [name, cls(Object.assign({ render: m(h('b', null, str(S('n')))) }, extra.methods || {}), { ctor: [pset(self, 'state', o({ n: 0 })), keep(name)], quiet: extra.quiet })];
core('setState: batching within one step', {
  comps: [counter('K')],
  steps: [render(h(C('K'), null)), doo(seq(mcall(g('K'), 'setState', o({ n: 1 })), mcall(g('K'), 'setState', o({ n: 2 })))), logs(get(g('K'), 'state')), flush, logs(get(g('K'), 'state'))],
});
core('setState: updater functions see pending state', {
  comps: [counter('K')],
  steps: [render(h(C('K'), null)), doo(seq(
    mcall(g('K'), 'setState', fn(['s', 'p'], o({ n: add(get(v('s'), 'n'), 1) }), [log_(v('s'), 'updater state'), log_(v('p'), 'updater props')])),
    mcall(g('K'), 'setState', fn(['s'], o({ n: add(get(v('s'), 'n'), 10) }))))), flush],
});
core('setState: callbacks run after the update with this', {
  comps: [counter('K')],
  steps: [render(h(C('K'), null)), doo(mcall(g('K'), 'setState', o({ n: 5 }), fn([], undefined, [log_(get(get(v('this'), 'state'), 'n'), 'cb')]))), flush],
});
core('setState: null and undefined updates', {
  comps: [counter('K')],
  steps: [render(h(C('K'), null)), doo(mcall(g('K'), 'setState', null)), doo(mcall(g('K'), 'setState', fn([], null))), flush, doo(mcall(g('K'), 'setState', U)), flush, doo(mcall(g('K'), 'setState', fn([], U))), flush],
});
core('setState: on an unmounted component does nothing', {
  comps: [counter('K')],
  steps: [render(h(C('K'), null)), render(null), doo(mcall(g('K'), 'setState', o({ n: 3 }))), flush, logs(get(g('K'), 'state'))],
});
core('setState: before mount (in the constructor) only merges', {
  comps: [['K', cls({ render: m(str(S('n'))) }, { ctor: [pset(self, 'state', o({ n: 0 })), do_(setState(o({ n: 7 })))] })]],
  steps: [render(h(C('K'), null)), flush],
});
core('setState: in componentWillMount', {
  comps: [['K', cls({ componentWillMount: m(undefined, [do_(setState(o({ n: 1 })))]), render: m(str(S('n'))) }, { ctor: [pset(self, 'state', o({ n: 0 }))] })]],
  steps: [render(h(C('K'), null)), flush],
});
core('setState: in componentDidMount re-renders after flush', {
  comps: [['K', cls({ componentDidMount: m(undefined, [do_(setState(o({ n: 1 })))]), componentDidUpdate: m(), render: m(str(S('n'))) }, { ctor: [pset(self, 'state', o({ n: 0 }))] })]],
  steps: [render(h(C('K'), null)), flush],
});
core('setState: re-renders run in depth order', {
  comps: [['Outer', cls({ render: m(h('div', null, str(S('n')), h(C('Inner'), null))) }, { ctor: [pset(self, 'state', o({ n: 0 })), keep('outer')] })], counter('Inner')],
  steps: [render(h(C('Outer'), null)), doo(seq(mcall(g('Inner'), 'setState', o({ n: 1 })), mcall(g('outer'), 'setState', o({ n: 1 })))), flush],
});
core('setState: a parent re-render covers the child', {
  comps: [['Outer', cls({ render: m(h('div', null, h(C('Inner'), op(['x', S('n')])))) }, { ctor: [pset(self, 'state', o({ n: 0 })), keep('outer')] })], ['Inner', cls({ render: m(cat(str(TP('x')), '-', str(S('n')))) }, { ctor: [pset(self, 'state', o({ n: 0 })), keep('inner')] })]],
  steps: [render(h(C('Outer'), null)), doo(seq(mcall(g('outer'), 'setState', o({ n: 1 })), mcall(g('inner'), 'setState', o({ n: 2 })))), flush],
});
core('forceUpdate: callback and no shouldComponentUpdate', {
  comps: [['F', cls({ shouldComponentUpdate: m(false), render: m(str(get(g('ext'), 'v'))) }, { ctor: [keep('f')] })]],
  steps: [doo(gset('ext', o({ v: 1 }))), render(h(C('F'), null)), doo(pset_g('ext', 'v', 2)), doo(mcall(g('f'), 'forceUpdate', fn([], undefined, [log_('forced')]))), flush],
});
core('setState: in render of a function component re-renders up to 25 times', {
  comps: [['Loop', fc(str(get(v('this'), 'n')), [
    pset(self, 'n', add(or(get(self, 'n'), 0), 1)),
    if_(lt(get(self, 'n'), 3), [do_(setState(o({})))]),
  ])], ['Loop30', fc(str(get(v('this'), 'n')), [
    pset(self, 'n', add(or(get(self, 'n'), 0), 1)),
    if_(lt(get(self, 'n'), 30), [do_(setState(o({})))]),
  ])]],
  steps: [render(h('div', null, h(C('Loop'), null))), render(h(C('Loop30'), null)), flush],
});
core('setState: a function component keeps state on this', {
  comps: [['F', fc(str(S('n')), [if_(not(get(self, 'state')), [])], {})]],
  steps: [render(h(C('F'), null))],
});

// ---- context ------------------------------------------------------------------------------------------------
core('context: provider value updates consumers', {
  ctxs: [['c', { default: 'def' }]],
  comps: [['App', cls({ render: m(h(ctx('c'), op(['value', S('v')]), h(C('Mid'), null))) }, { ctor: [pset(self, 'state', o({ v: 'a' })), keep('app')] })],
    ['Mid', cls({ shouldComponentUpdate: m(false), render: m(h(consumer('c'), null, fn(['x'], h('i', null, v('x'))))) })]],
  steps: [render(h(C('App'), null)), doo(mcall(g('app'), 'setState', o({ v: 'b' }))), flush, doo(mcall(g('app'), 'setState', o({ v: 'b' }))), flush],
});
core('context: contextType on classes and functions', {
  ctxs: [['c', { default: 'def' }]],
  comps: [['K', cls({ render: m(cat('K:', str(get(self, 'context')))) }, { statics: { contextType: 'c' } })], ['F', fc(cat('F:', str(v('context'))), null, { contextType: 'c' })]],
  steps: [render(h('div', null, h(C('K'), null), h(C('F'), null), h(ctx('c'), op(['value', 'v']), h(C('K'), null), h(C('F'), null))))],
});
core('context: nested providers of the same context', {
  ctxs: [['c', { default: 0 }]],
  steps: [render(h(ctx('c'), op(['value', 1]), h(consumer('c'), null, fn(['x'], v('x'))), h(ctx('c'), op(['value', 2]), h(consumer('c'), null, fn(['x'], v('x'))))))],
});
core('context: legacy getChildContext', {
  comps: [['P', cls({ getChildContext: m(o({ color: 'red' })), render: m(h(C('Kid'), null)) })], ['Kid', fc(get(v('context'), 'color'))], ['KidC', cls({ render: m(get(get(self, 'context'), 'color')) })]],
  steps: [render(h(C('P'), null)), render(h('div', null, h(C('P'), null), h(C('KidC'), null)))],
});
core('context: unmounted consumers are unsubscribed', {
  ctxs: [['c', { default: 'd' }]],
  comps: [['Show', fc(h(consumer('c'), null, fn(['x'], v('x'))))]],
  steps: [render(h(ctx('c'), op(['value', 'a']), h(C('Show'), null))), render(h(ctx('c'), op(['value', 'b']))), render(h(ctx('c'), op(['value', 'c']), h(C('Show'), null))), render(null)],
});
core('context: Provider identity and fields', {
  ctxs: [['c', { default: 'd', displayName: 'Named' }]],
  steps: [logs(eq(get(ctx('c'), 'Provider'), ctx('c'))), logs(get(ctx('c'), 'displayName')), logs(get(get(ctx('c'), 'Consumer'), 'contextType')), logs(api('createContext', 5))],
});
core('context: consumer children must be a function', {
  ctxs: [['c', { default: 'd' }]],
  steps: [render(h(consumer('c'), null, 'not a function'))],
});

// ---- refs ------------------------------------------------------------------------------------------------
core('refs: object refs on elements and components', {
  comps: [['K', cls({ render: m('k') })]],
  steps: [
    doo(gset('r1', api('createRef'))), doo(gset('r2', api('createRef'))),
    render(h('div', op(['ref', g('r1')]), h(C('K'), op(['ref', g('r2')])))),
    logs(get(g('r1'), 'current')), logs(get(g('r2'), 'current')),
    render(h('div', null)), logs(get(g('r1'), 'current')), logs(get(g('r2'), 'current')),
  ],
});
core('refs: function refs and their cleanups', {
  steps: [
    doo(gset('f', fn(['el'], fn([], undefined, [log_(v('el'), 'cleanup of')]), [log_(v('el'), 'ref')]))),
    render(h('div', op(['ref', g('f')]), 'x')),
    render(h('div', op(['ref', g('f')]), 'y')),
    render(h('p', op(['ref', g('f')]))),
    render(null),
  ],
});
core('refs: function ref without cleanup', {
  steps: [
    doo(gset('f', fn(['el'], undefined, [log_(v('el'), 'ref')]))),
    render(h('div', op(['ref', g('f')]))), render(h('div', null)), render(h('div', op(['ref', g('f')]))), render(null),
  ],
});
core('refs: changing the ref', {
  steps: [
    doo(gset('a', fn(['el'], undefined, [log_(v('el'), 'a')]))), doo(gset('b', fn(['el'], undefined, [log_(v('el'), 'b')]))),
    render(h('div', op(['ref', g('a')]))), render(h('div', op(['ref', g('b')]))), render(h('div', op(['ref', g('b')]))),
  ],
});
core('refs: a ref that throws goes to the error boundary', {
  comps: [['B', cls({ componentDidCatch: m(undefined, undefined, { ps: ['e'] }), render: m(h('div', op(['ref', fn(['el'], undefined, [throw_(err('ref failed'))])]))) })]],
  steps: [render(h(C('B'), null))],
});
core('refs: unmount keeps a ref that points elsewhere', {
  steps: [doo(gset('r', api('createRef'))), render(h('div', null, h('i', op(['ref', g('r')])))), doo(pset_g('r', 'current', 'other')), render(h('div', null)), logs(get(g('r'), 'current'))],
});

// ---- errors ---------------------------------------------------------------------------------------------------
const boom = (msg) => fc(null, [throw_(err(msg))]);
core('errors: getDerivedStateFromError', {
  comps: [['Boom', boom('x')], ['B', cls({ render: m(cond(S('error'), cat('caught ', get(S('error'), 'message')), h(C('Boom'), null))) }, { ctor: [pset(self, 'state', o({}))], statics: { getDerivedStateFromError: fn(['e'], o({ error: v('e') })) } })]],
  steps: [render(h('div', null, h(C('B'), null), 'after'))],
});
core('errors: no boundary rethrows from render', {
  comps: [['Boom', boom('unhandled')]],
  steps: [render(h('div', null, h(C('Boom'), null))), logs('next'), render(h('div', null, 'ok'))],
});
core('errors: thrown non-errors', {
  comps: [['T1', fc(null, [throw_('a string')])], ['T2', fc(null, [throw_(null)])], ['T3', fc(null, [throw_(o({ then: 1 }))])], ['T4', fc(null, [throw_(U)])]],
  steps: [render(h(C('T1'), null)), render(h(C('T2'), null)), render(h(C('T3'), null)), render(h(C('T4'), null))],
});
core('errors: in componentDidMount and componentDidUpdate', {
  comps: [['Bad', cls({ componentDidMount: m(undefined, [throw_(err('mount'))]), componentDidUpdate: m(undefined, [throw_(err('update'))]), render: m('bad') })],
    ['B', cls({ componentDidCatch: m(undefined, [do_(setState(o({ n: add(or(S('n'), 0), 1) })))], { ps: ['e'] }), render: m(h('div', null, str(S('n')), cond(gt(S('n'), 1), null, h(C('Bad'), null)))) }, { ctor: [pset(self, 'state', o({})), keep('b')] })]],
  steps: [render(h(C('B'), null)), flush, flush],
});
core('errors: in componentWillUnmount', {
  comps: [['Bad', cls({ componentWillUnmount: m(undefined, [throw_(err('unmount'))]), render: m('bad') })], ['B', cls({ componentDidCatch: m(undefined, undefined, { ps: ['e'] }), render: m(cond(TP('show'), h(C('Bad'), null), 'gone')) })]],
  steps: [render(h(C('B'), op(['show', true]))), render(h(C('B'), op(['show', false]))), render(h('div', null, h(C('Bad'), null))), render(null)],
});
core('errors: a boundary that throws passes the error up', {
  comps: [['Boom', boom('inner')], ['Bad', cls({ componentDidCatch: m(undefined, [throw_(err('boundary failed'))], { ps: ['e'] }), render: m(h(C('Boom'), null)) })], ['Good', cls({ componentDidCatch: m(undefined, [do_(setState(o({ e: v('e') })))], { ps: ['e'] }), render: m(cond(S('e'), get(S('e'), 'message'), h(C('Bad'), null))) }, { ctor: [pset(self, 'state', o({}))] })]],
  steps: [render(h(C('Good'), null))],
});
core('errors: a boundary that does not set state does not handle', {
  comps: [['Boom', boom('x')], ['Quiet', cls({ componentDidCatch: m(undefined, undefined, { ps: ['e', 'info'] }), render: m(h(C('Boom'), null)) })]],
  steps: [render(h(C('Quiet'), null))],
});
core('errors: in event handlers are not caught by preact', {
  steps: [render(h('button', op(['onClick', fn(['e'], undefined, [throw_(err('handler'))])]), 'b')), dispatch(node('root', 0), 'click'), logs('after')],
});
core('errors: in a re-render without a boundary', {
  comps: [['K', cls({ render: m(cond(S('bad'), call(U), 'ok')) }, { ctor: [pset(self, 'state', o({})), keep('k')] })]],
  steps: [render(h(C('K'), null)), doo(mcall(g('k'), 'setState', o({ bad: true }))), flush, logs('after flush')],
});

// ---- props, attributes and properties --------------------------------------------------------------------
const el = (tag, ...seq) => seq.map(p => render(h(tag, p)));
core('props: properties versus attributes', { steps: el('div',
  op(['id', 'a'], ['title', 'T'], ['lang', 'en'], ['hidden', true], ['tabIndex', 3], ['data-x', 'd'], ['aria-label', 'L'], ['role', 'r'], ['unknownProp', 'u']),
  op(['id', null], ['title', U], ['lang', 'fr'], ['hidden', false], ['tabIndex', null], ['data-x', false], ['aria-label', false], ['role', null], ['unknownProp', false]),
  op(['draggable', true], ['spellcheck', false], ['contentEditable', 'true'], ['translate', 0], ['dir', 'rtl'], ['accessKey', 'k'], ['slot', 's'], ['part', 'p'], ['nonce', 'n']),
  null) });
core('props: the exceptions that are always attributes', { steps: el('a',
  op(['href', '/x'], ['download', 'f'], ['width', 10], ['height', 0], ['list', 'l'], ['form', 'f'], ['popover', true], ['rowSpan', 2], ['colSpan', 3]),
  op(['href', null], ['download', false], ['width', U], ['popover', 'auto'], ['rowSpan', false]),
  op(['popover', 1])) });
core('props: boolean and function values', { steps: el('div',
  op(['data-on', true], ['x-off', false], ['f', fn([], 1)], ['n', 0], ['s', ''], ['nan', num('NaN')]),
  op(['data-on', false], ['x-off', true], ['f', null], ['n', U], ['s', U], ['nan', 1])) });
core('props: className and class', { steps: el('div', op(['className', 'a b']), op(['class', 'c']), op(['className', 'd'], ['class', 'e']), op()) });
core('props: a throwing property setter falls back to an attribute', { steps: [
  render(h('input', op(['size', 0]))), render(h('input', op(['size', 5]))), render(h('input', op(['size', -1]))),
  render(h('progress', op(['value', num('Infinity')]))),
] });
core('props: read-only properties are set as attributes too', { steps: [render(h('div', op(['part', 'p']))), render(h('label', op(['form', 'f'], ['htmlFor', 'i']))), render(h('label', op(['htmlFor', 'j'])))] });
core('props: names that are not valid attribute names', { steps: [render(h('div', op(['a b', 'x']))), render(h('div', op(['1x', 'y']))), render(h('div', null))] });

// ---- style ---------------------------------------------------------------------------------------------------
const styled = (...seq) => ({ steps: seq.map(st => render(h('div', op(['style', st])))) });
core('style: object values, numbers get px except non-dimensional properties', styled(
  o({ width: 10, height: '5em', opacity: 0.5, zIndex: 3, flexGrow: 1, lineHeight: 2, order: 1, gridRow: 2, fontWeight: 700, zoom: 2, animationIterationCount: 3, padding: 0, fillOpacity: 0.3, WebkitLineClamp: 2, msFlex: 1, tabSize: 4, columnCount: 2, strokeMiterlimit: 4 }),
));
core('style: object to object updates and removals', styled(
  o({ color: 'red', width: 1, margin: '1px' }),
  o({ color: 'blue', margin: null }),
  o({ color: 'blue' }),
  o({}),
));
core('style: string and object switches', styled('color: red; width: 1px', o({ color: 'blue' }), 'margin: 2px', null, o({ width: 3 }), U, ''));
core('style: custom properties', styled(o({ '--main': 'red', '--n': 2 }), o({ '--main': null }), o({ '--other': 'x' })));
core('style: vendor prefixes and camel case', styled(o({ WebkitTransition: 'none', MozBoxSizing: 'border-box', backgroundColor: 'red', cssFloat: 'left' }), o({})));
core('style: falsy values', styled(o({ width: 0, height: '', color: false, margin: U }), o({ width: null })));

// ---- events ------------------------------------------------------------------------------------------------
const say = what => fn(['e'], undefined, [log_(cat(what, ' ', get(v('e'), 'type'), ' phase ', str(get(v('e'), 'eventPhase'))))]);
core('events: bubbling and capture handlers', { steps: [
  render(h('div', op(['onClick', say('outer')], ['onClickCapture', say('outer capture')]), h('button', op(['onClick', say('inner')], ['onClickCapture', say('inner capture')]), 'b'))),
  dispatch(node('root', 0, 0), 'click'),
] });
core('events: handler replaced and removed', { steps: [
  render(h('button', op(['onClick', say('first')]))), dispatch(node('root', 0), 'click'),
  render(h('button', op(['onClick', say('second')]))), dispatch(node('root', 0), 'click'),
  render(h('button', op(['onClick', null]))), dispatch(node('root', 0), 'click'),
  render(h('button', op(['onClick', say('third')]))), dispatch(node('root', 0), 'click'),
] });
core('events: name casing', { steps: [
  render(h('div', op(['onClick', say('a')], ['onDblClick', say('b')], ['onMouseEnter', say('c')], ['onCustomEvent', say('d')], ['oncustom', say('e')], ['onFocusIn', say('f')], ['onFocusOut', say('g')], ['onPointerCapture', say('h')], ['onGotPointerCapture', say('i')], ['onKeyDownCapture', say('j')], ['onTransitionEnd', say('k')]))),
  dispatch(node('root', 0), 'click'), dispatch(node('root', 0), 'dblclick'), dispatch(node('root', 0), 'mouseenter'), dispatch(node('root', 0), 'CustomEvent'),
  dispatch(node('root', 0), 'custom'), dispatch(node('root', 0), 'focusin'), dispatch(node('root', 0), 'focusout'), dispatch(node('root', 0), 'gotpointercapture'),
  dispatch(node('root', 0), 'PointerCapture'), dispatch(node('root', 0), 'keydown'), dispatch(node('root', 0), 'transitionend'),
] });
core('events: options.event wraps the event', {
  steps: [doo(api('setOption', 'event', fn(['e'], v('e'), [log_(get(v('e'), 'type'), 'option')]))), render(h('i', op(['onClick', say('h')]))), dispatch(node('root', 0), 'click')],
});
core('events: stopPropagation and preventDefault', { steps: [
  render(h('div', op(['onClick', say('outer')]), h('a', op(['onClick', fn(['e'], undefined, [do_(mcall(v('e'), 'stopPropagation')), do_(mcall(v('e'), 'preventDefault')), log_(get(v('e'), 'defaultPrevented'))])]), 'x'))),
  dispatch(node('root', 0, 0), 'click', { cancelable: true }),
] });
core('events: a handler that re-renders sees the new tree in the same dispatch', {
  comps: [['T', cls({ render: m(h('div', op(['onClick', fn([], undefined, [log_(get(get(g('t'), 'state'), 'n'), 'outer')])]), cond(S('n'), h('b', op(['onClick', say('new inner')]), 'b'), h('i', op(['onClick', fn([], undefined, [log_('inner'), do_(mcall(g('t'), 'setState', o({ n: 1 }))), do_(mcall(g('t'), 'forceUpdate'))])]), 'i')))) }, { ctor: [pset(self, 'state', o({ n: 0 })), keep('t')] })]],
  steps: [render(h(C('T'), null)), dispatch(node('root', 0, 0), 'click'), flush, dispatch(node('root', 0, 0), 'click')],
});
core('events: a handler added during dispatch on an ancestor does not run', {
  comps: [['T', cls({ render: m(h('div', op(['onClick', cond(S('n'), fn([], undefined, [log_('added handler ran')]), null)]), h('button', op(['onClick', fn([], undefined, [do_(mcall(g('t'), 'setState', o({ n: 1 }))), do_(mcall(g('t'), 'forceUpdate')), do_(api('render', h(C('T'), null), container('root')))])]), 'b'))) }, { ctor: [pset(self, 'state', o({ n: 0 })), keep('t')] })]],
  steps: [render(h(C('T'), null)), dispatch(node('root', 0, 0), 'click'), flush, dispatch(node('root', 0, 0), 'click')],
});
core('events: a shared handler function', { steps: [
  doo(gset('h', say('shared'))),
  render(h('div', op(['onClick', g('h')]), h('p', op(['onClick', g('h')]), 'p'))),
  dispatch(node('root', 0, 0), 'click'),
] });
core('events: non-function handlers', { steps: [
  render(h('div', op(['onClick', 'alert(1)']))), dispatch(node('root', 0), 'click'),
  render(h('div', op(['onClick', o({ handleEvent: fn([], 1) })]))), dispatch(node('root', 0), 'click'),
] });
core('events: handler return value and this', { steps: [
  render(h('div', op(['onClick', fn(['e'], false, [log_(typeOf(v('this')), 'this is')])]))), dispatch(node('root', 0), 'click'),
] });
core('events: dispatch without bubbling', { steps: [
  render(h('div', op(['onFocus', say('outer')]), h('input', op(['onFocus', say('inner')])))), dispatch(node('root', 0, 0), 'focus', { bubbles: false }),
] });

// ---- dangerouslySetInnerHTML ---------------------------------------------------------------------------------
core('innerHTML: set, keep, change and remove', { steps: [
  render(h('div', op(['dangerouslySetInnerHTML', o({ __html: '<b>x</b>' })]))),
  render(h('div', op(['dangerouslySetInnerHTML', o({ __html: '<b>x</b>' })]))),
  render(h('div', op(['dangerouslySetInnerHTML', o({ __html: '<i>y</i>' })]))),
  render(h('div', null, 'children again')),
  render(h('div', op(['dangerouslySetInnerHTML', o({ __html: 'z' })]), 'ignored child')),
  render(h('div', op(['dangerouslySetInnerHTML', null]), 'child')),
  render(h('div', op(['dangerouslySetInnerHTML', o({})]))),
] });

// ---- form values -----------------------------------------------------------------------------------------------
core('forms: input value and checked', { steps: [
  render(h('input', op(['value', 'a'], ['checked', true]))),
  render(h('input', op(['value', 'a'], ['checked', true]))),
  render(h('input', op(['value', 'b'], ['checked', false]))),
  render(h('input', op(['value', null], ['checked', null]))),
  render(h('input', op(['value', 0], ['type', 'number']))),
  render(h('input', op(['value', U]))),
] });
core('forms: value prop kept when the DOM value changed', { steps: [
  render(h('input', op(['value', 'v']))),
  doo(psetx(node('root', 0), 'value', 'typed')),
  render(h('input', op(['value', 'v']))),
] });
core('forms: defaultValue and defaultChecked', { steps: [
  render(h('input', op(['defaultValue', 'd'], ['defaultChecked', true]))),
  render(h('input', op(['value', 'v'], ['checked', true]))),
  render(h('input', op(['defaultValue', 'e'], ['defaultChecked', false]))),
] });
core('forms: textarea and select', { steps: [
  render(h('textarea', op(['value', 'text']))),
  render(h('select', op(['value', 'b']), h('option', op(['value', 'a']), 'A'), h('option', op(['value', 'b']), 'B'))),
  render(h('select', op(['value', 'a']), h('option', op(['value', 'a'], ['selected', true]), 'A'))),
] });
core('forms: option value is always set again', { steps: [render(h('option', op(['value', 'x']))), render(h('option', op(['value', 'x']))), render(h('option', op(['value', 'y'])))] });
core('forms: progress value', { steps: [
  render(h('progress', op(['value', 0]))), render(h('progress', op(['value', 0]))), render(h('progress', op(['value', 5]))), render(h('progress', null)), render(h('progress', op(['value', null]))),
] });

// ---- namespaces and special elements ------------------------------------------------------------------------
core('svg: namespace, class and xlink', { steps: [
  render(h('svg', op(['viewBox', '0 0 1 1'], ['className', 'c']), h('use', op(['xlinkHref', '#a'], ['xlink:href', '#b'])), h('circle', op(['r', 1], ['fill', 'red'], ['strokeWidth', 2])), h('foreignObject', null, h('div', op(['className', 'html']))))),
  render(h('svg', op(['className', 'd']), h('circle', op(['r', 2])))),
] });
core('svg: elements inside keep the namespace through components', {
  comps: [['Dot', fc(h('circle', op(['r', P('r')])))]],
  steps: [render(h('svg', null, h('g', null, h(C('Dot'), op(['r', 3])), h(frag, null, h('rect', null)))))],
});
core('math: namespace', { steps: [render(h('math', null, h('mi', null, 'x'))), render(h('div', null, h('math', null)))] });
core('template: children go into content', { steps: [render(h('template', null, h('p', null, 'in template'))), render(h('template', null, h('p', null, 'changed')))] });
core('is: customized built-in elements', { steps: [render(h('button', op(['is', 'fancy-button'], ['id', 'b']))), render(h('div', op(['is', ''])))] });
core('elements: invalid tag names throw', { steps: [render(h('div', null, h('not valid', null))), render(h('1abc', null)), render(h('div', null, 'ok'))] });
core('elements: custom elements', { steps: [render(h('my-element', op(['some-attr', 'x'], ['someProp', 'y']))), render(h('my-element', null))] });

// ---- fragments, arrays and component output ----------------------------------------------------------------
core('fragments: keyed and unkeyed fragments', { steps: [
  render(h('div', null, h(frag, op(['key', 'a']), 'a1', 'a2'), h(frag, op(['key', 'b']), 'b1'))),
  render(h('div', null, h(frag, op(['key', 'b']), 'b1'), h(frag, op(['key', 'a']), 'a1', 'a2'))),
  render(h('div', null, h(frag, null, 'x'), h(frag, null))),
] });
core('fragments: a component returning a fragment, an array, null', {
  comps: [['F', fc(cond(eq(P('mode'), 'frag'), h(frag, null, h('i', null, 'f1'), h('i', null, 'f2')), cond(eq(P('mode'), 'arr'), arr(h('b', null, 'a1'), 'a2'), cond(eq(P('mode'), 'keyed'), h(frag, op(['key', 'k']), 'kf'), null))))]],
  steps: ['frag', 'arr', 'none', 'keyed', 'frag'].map(mode => render(h('div', null, 'start', h(C('F'), op(['mode', mode])), 'end'))),
});
core('fragments: siblings placed after a component that renders nothing', {
  comps: [['Maybe', fc(cond(P('on'), h('span', null, 'on'), null))]],
  steps: [render(h('div', null, h(C('Maybe'), op(['on', false])), h('p', null, 'p'))), render(h('div', null, h(C('Maybe'), op(['on', true])), h('p', null, 'p'))), render(h('div', null, h(C('Maybe'), op(['on', false])), h('p', null, 'p')))],
});
core('fragments: a component growing in the middle of siblings', {
  comps: [['N', cls({ render: m(map(arr(...[1, 2, 3, 4]), fn(['x', 'i'], cond(lt(v('i'), v('n')), h('li', null, str(v('x'))), null))), [let_('n', S('n'))]) }, { ctor: [pset(self, 'state', o({ n: 1 })), keep('n')] })]],
  steps: [render(h('ul', null, h('li', null, 'first'), h(C('N'), null), h('li', null, 'last'))), doo(mcall(g('n'), 'setState', o({ n: 3 }))), flush, doo(mcall(g('n'), 'setState', o({ n: 0 }))), flush, doo(mcall(g('n'), 'setState', o({ n: 2 }))), flush],
});
core('fragments: nested fragments and components', {
  comps: [['A', fc(h(frag, null, h(frag, null, 'a'), h(C('B'), null)))], ['B', fc(arr('b1', arr('b2')))]],
  steps: [render(h(C('A'), null)), render(h('div', null, h(C('A'), null), h(C('B'), null))), render(h(C('B'), null))],
});
core('components: switching component types at one position', {
  comps: [['X', cls({ componentWillUnmount: m(), render: m('x') })], ['Y', fc('y')]],
  steps: [render(h(C('X'), null)), render(h(C('Y'), null)), render(h('div', null)), render(h(C('X'), null))],
});
core('components: rendering Component itself and Fragment', { steps: [render(h(val('Component'), null, 'child of Component')), render(h(val('Fragment'), null, 'child of Fragment'))] });
core('components: render returns undefined, booleans and numbers', {
  comps: [['R', fc(P('out'))]],
  steps: [render(h(C('R'), op(['out', U]))), render(h(C('R'), op(['out', true]))), render(h(C('R'), op(['out', 0]))), render(h(C('R'), op(['out', 'text'])))],
});
core('components: props children passed through', {
  comps: [['Wrap', fc(h('section', null, P('children')))]],
  steps: [render(h(C('Wrap'), null, h('p', null, '1'), h('p', null, '2'))), render(h(C('Wrap'), null, 'only'))],
});
core('components: an element type that is an object', { steps: [render(h(o({}), null)), render(h(U, null)), render(h(null, null))] });
core('components: class without render method renders children', {
  comps: [['K', cls({})]],
  steps: [render(h(C('K'), null, 'kid'))],
});
core('components: setState on a parent from a child lifecycle', {
  comps: [['P', cls({ render: m(h('div', null, str(S('n')), h(C('Kid'), op(['bump', fn([], undefined, [do_(mcall(g('p'), 'setState', o({ n: 1 })))])])))) }, { ctor: [pset(self, 'state', o({ n: 0 })), keep('p')] })],
    ['Kid', cls({ componentDidMount: m(undefined, [do_(call(TP('bump')))]), render: m('kid') })]],
  steps: [render(h(C('P'), null)), flush],
});

// ---- render(): roots, replaceNode, document --------------------------------------------------------------
core('render: into a container with existing children', {
  dom: [['root', ['div', [['id', 'root']], ['p', [['class', 'old']], 'old'], 'text', { '#comment': 'c' }]]],
  steps: [render(h('div', null, 'new')), render(h('div', null, 'newer'))],
});
core('render: replaceNode reuses a node', {
  dom: [['root', ['div', [['id', 'root']], ['section', [['id', 's'], ['class', 'x']], ['span', null, 'old span']], ['footer', null]]]],
  steps: [render(h('section', op(['id', 's2']), h('span', null, 'new span')), 'root', byid('s')), render(h('section', op(['id', 's3'])), 'root', byid('s2')), logs(get(container('root'), 'childNodes'))],
});
core('render: replaceNode of another type', {
  dom: [['root', ['div', [['id', 'root']], ['p', [['id', 'p']], 'para'], ['i', null]]]],
  steps: [render(h('b', null, 'bold'), 'root', byid('p'))],
});
core('render: into the document', { dom: [], steps: [doo(api('render', h('p', null, 'doc'), { $: 'doc' }))] });
core('render: into two containers independently', {
  dom: [['a', ['div', null]], ['b', ['div', null]]],
  steps: [render(h('i', null, 'A'), 'a'), render(h('i', null, 'B'), 'b'), render(null, 'a'), render(h('b', null, 'B2'), 'b')],
});
// (render into undefined or into an object that is not a node cannot be expressed in Go: parentDom is a Node)
core('render: errors from bad containers', { steps: [doo(api('render', h('p', null), null)), doo(api('hydrate', h('p', null), null))] });
core('render: re-render the root from inside a component', {
  comps: [['Re', fc('x', [if_(not(g('done')), [do_(gset('done', true)), do_(api('render', h('b', null, 'nested'), container('root')))])])]],
  steps: [render(h('div', null, h(C('Re'), null)))],
});

// ---- hydrate ----------------------------------------------------------------------------------------------------
core('hydrate: reuses matching DOM without diffing props', {
  dom: [['root', ['div', [['id', 'root']], ['div', [['class', 'server'], ['data-x', 'srv']], ['span', null, 'hello'], ' world']]]],
  steps: [hydrate(h('div', op(['className', 'client'], ['onClick', say('clicked')]), h('span', null, 'hello'), ' world')), dispatch(node('root', 0), 'click'), render(h('div', op(['className', 'client2']), h('span', null, 'hi'), ' world'))],
});
core('hydrate: text split from merged server text', {
  dom: [['root', ['div', [['id', 'root']], ['p', null, 'ab']]]],
  steps: [hydrate(h('p', null, 'a', 'b'))],
});
core('hydrate: mismatched element is created and extra nodes removed', {
  dom: [['root', ['div', [['id', 'root']], ['div', null, ['b', null, 'x'], ['i', null, 'extra']], ['footer', null]]]],
  spy: ['hydrationMismatch'],
  steps: [hydrate(h('div', null, h('u', null, 'x')))],
});
core('hydrate: components and fragments', {
  dom: [['root', ['div', [['id', 'root']], ['h1', null, 'title'], ['ul', null, ['li', null, 'a'], ['li', null, 'b']]]]],
  comps: [['List', fc(h('ul', null, map(P('items'), fn(['x'], h('li', null, v('x'))))))], ['Page', fc(h(frag, null, h('h1', null, 'title'), h(C('List'), op(['items', arr('a', 'b')]))))]],
  steps: [hydrate(h(C('Page'), null)), dom()],
});
core('hydrate: a component that throws a promise during hydration', {
  dom: [['root', ['div', [['id', 'root']], ['p', null, 'server']]]],
  promises: [{ n: 'p' }],
  comps: [['Lazy', fc('loaded', [if_(not(g('ready')), [throw_(promise('p'))])])],
    ['B', cls({ componentDidCatch: m(undefined, undefined, { ps: ['e'] }), render: m(h(C('Lazy'), null)) })]],
  steps: [hydrate(h(C('B'), null)), dom(), doo(gset('ready', true)), resolve('p'), flush, render(h(C('B'), null))],
});
core('hydrate: comments are skipped', {
  dom: [['root', ['div', [['id', 'root']], { '#comment': 'x' }, ['p', null, 't']]]],
  steps: [hydrate(h('p', null, 't')), dom()],
});

// ---- options -----------------------------------------------------------------------------------------------------
core('options: the hooks preact calls while rendering', {
  comps: [['K', cls({ render: m(h('b', null, TP('v'))) }, { ctor: [keep('k')] })]],
  spy: ['vnode', 'root', 'diff', 'render', 'diffed', 'commit', 'unmount'],
  steps: [render(h('div', null, h(C('K'), op(['v', 1])), 'text')), doo(mcall(g('k'), 'forceUpdate')), flush, render(null)],
});
core('options: catchError sees the error first', {
  comps: [['Boom', boom('x')], ['B', cls({ componentDidCatch: m(undefined, [do_(setState(o({ e: true })))], { ps: ['e'] }), render: m(cond(S('e'), 'caught', h(C('Boom'), null))) }, { ctor: [pset(self, 'state', o({}))] })]],
  spy: ['catchError'],
  steps: [render(h(C('B'), null)), render(h(C('Boom'), null))],
});
core('options: debounceRendering replaces the microtask', {
  comps: [counter('K')],
  steps: [
    doo(api('setOption', 'debounceRendering', fn(['cb'], undefined, [log_('debounced'), do_(gset('cb', v('cb')))]))),
    render(h(C('K'), null)), doo(mcall(g('K'), 'setState', o({ n: 1 }))), doo(mcall(g('K'), 'setState', o({ n: 2 }))), flush, logs('calling'), doo(call(g('cb'))),
    doo(api('setOption', 'debounceRendering', U)), doo(mcall(g('K'), 'setState', o({ n: 3 }))), flush,
  ],
});
core('options: a new debounceRendering reschedules', {
  comps: [counter('K')],
  steps: [
    render(h(C('K'), null)),
    doo(api('setOption', 'debounceRendering', fn(['cb'], undefined, [log_('first')]))), doo(mcall(g('K'), 'setState', o({ n: 1 }))),
    doo(api('setOption', 'debounceRendering', fn(['cb'], undefined, [log_('second'), do_(call(v('cb')))]))), doo(mcall(g('K'), 'setState', o({ n: 2 }))), flush,
  ],
});
core('options: vnode hook can change vnodes', {
  steps: [doo(api('setOption', 'vnode', fn(['vn'], undefined, [if_(eq(get(v('vn'), 'type'), 'b'), [pset(v('vn'), 'type', 'strong')])]))), render(h('div', null, h('b', null, 'bold'))), logs(typeOf(api('getOption', 'vnode')))],
});

// ---- core suspension without compat -------------------------------------------------------------------------------
core('suspend: a thrown promise without a boundary', {
  promises: [{ n: 'p' }],
  comps: [['S', fc('never', [throw_(promise('p'))])]],
  steps: [render(h('div', null, h(C('S'), null))), resolve('p'), flush],
});
core('suspend: a thrown thenable reaches componentDidCatch', {
  promises: [{ n: 'p' }],
  comps: [['S', fc('ok', [if_(not(g('ok')), [throw_(promise('p'))])])], ['B', cls({ componentDidCatch: m(undefined, [log_(typeOf(get(v('e'), 'then')), 'then is'), do_(setState(o({ c: 1 })))], { ps: ['e'] }), render: m(h('div', null, str(S('c')), h(C('S'), null))) }, { ctor: [pset(self, 'state', o({ c: 0 })), keep('b')] })]],
  steps: [render(h(C('B'), null)), flush, doo(gset('ok', true)), doo(mcall(g('b'), 'forceUpdate')), flush],
});

// ---- unmounting -----------------------------------------------------------------------------------------------
core('unmount: removes nested DOM once', {
  comps: [['Kid', cls({ componentWillUnmount: m(), render: m(h('span', null, h('i', null))) })]],
  spy: ['unmount'],
  steps: [render(h('div', null, h('p', null, h(C('Kid'), null)), 'x')), render(h('div', null, 'x'))],
});
core('unmount: render null clears the container', { steps: [render(arr(h('a', null), h('b', null))), render(null), render(U), render(false), render('')] });

// ==== hooks =========================================================================================================
const hk = (name, c) => add_('hooks', name, c);
const useState = (...a) => api('useState', ...a);
const setter = (s, x) => call(get(v(s), 1), x);
const stateOf = s => get(v(s), 0);
const effect = (kind, label, deps, withCleanup = true) => do_(api(kind, fn([], withCleanup ? fn([], undefined, [log_(cat(label, ' cleanup'))]) : U, [log_(cat(label, ' effect'))]), ...(deps === undefined ? [] : [deps])));
const click = (target) => dispatch(target, 'click');
const btn = (onClick, ...c) => h('button', op(['onClick', onClick]), ...c);

hk('useState: initial value, updates and bail-out on the same value', {
  comps: [['Counter', fc(btn(fn([], undefined, [do_(setter('s', add(stateOf('s'), 1)))]), str(stateOf('s'))), [let_('s', useState(0)), do_(gset('set', get(v('s'), 1)))])]],
  steps: [render(h(C('Counter'), null)), click(node('root', 0)), flush, doo(call(g('set'), 1)), flush, doo(call(g('set'), 5)), doo(call(g('set'), 1)), flush, doo(call(g('set'), fn(['x'], add(v('x'), 10)))), flush],
});
hk('useState: lazy initializer runs once and setter identity is stable', {
  comps: [['L', fc(str(stateOf('s')), [let_('s', useState(fn([], 7, [log_('init')]))), if_(g('prev'), [log_(eq(g('prev'), get(v('s'), 1)), 'same setter')]), do_(gset('prev', get(v('s'), 1)))])]],
  steps: [render(h(C('L'), null)), render(h(C('L'), op(['x', 1]))), doo(call(g('prev'), 8)), flush],
});
hk('useState: several states and updates in one step', {
  comps: [['Two', fc(cat(str(stateOf('a')), ',', str(stateOf('b'))), [let_('a', useState('a0')), let_('b', useState('b0')), do_(gset('a', get(v('a'), 1))), do_(gset('b', get(v('b'), 1)))])]],
  steps: [render(h(C('Two'), null)), doo(seq(call(g('a'), 'a1'), call(g('b'), 'b1'), call(g('a'), 'a2'))), flush, doo(seq(call(g('a'), 'x'), call(g('a'), 'a2'))), flush],
});
hk('useState: setter during render', {
  comps: [['R', fc(str(stateOf('s')), [let_('s', useState(0)), if_(lt(stateOf('s'), 3), [do_(setter('s', add(stateOf('s'), 1)))])])]],
  steps: [render(h(C('R'), null)), flush],
});
hk('useState: update on an unmounted component', {
  comps: [['U', fc(str(stateOf('s')), [let_('s', useState(0)), do_(gset('set', get(v('s'), 1)))])]],
  steps: [render(h(C('U'), null)), render(null), doo(call(g('set'), 1)), flush],
});
hk('useReducer: reducer, init function and dispatch', {
  comps: [['Red', fc(str(get(v('r'), 0)), [
    let_('r', api('useReducer', fn(['state', 'action'], cond(eq(v('action'), 'inc'), add(v('state'), 1), cond(eq(v('action'), 'same'), v('state'), 0)), [log_(cat('reduce ', str(v('state')), ' ', str(v('action'))))]), 10, fn(['x'], add(v('x'), 5)))),
    do_(gset('d', get(v('r'), 1))),
  ])]],
  steps: [render(h(C('Red'), null)), doo(call(g('d'), 'inc')), doo(call(g('d'), 'inc')), flush, doo(call(g('d'), 'same')), flush, doo(call(g('d'), 'reset')), flush],
});
hk('useReducer: the latest reducer is used', {
  comps: [['Red', fc(str(get(v('r'), 0)), [let_('r', api('useReducer', fn(['s', 'a'], add(v('s'), P('step'))), 0)), do_(gset('d', get(v('r'), 1)))])]],
  steps: [render(h(C('Red'), op(['step', 1]))), render(h(C('Red'), op(['step', 10]))), doo(call(g('d'), 'x')), flush],
});
hk('useEffect: runs after paint, cleanups before the next run and on unmount', {
  comps: [['E', fc(str(P('v')), [effect('useEffect', 'every'), effect('useEffect', 'once', arr()), effect('useEffect', 'on v', arr(P('v')))])]],
  steps: [render(h(C('E'), op(['v', 1]))), logs('rendered'), run, render(h(C('E'), op(['v', 1]))), run, render(h(C('E'), op(['v', 2]))), run, render(null), run],
});
hk('useEffect: pending effects run before the next render', {
  comps: [['E', fc(str(P('v')), [effect('useEffect', 'e', arr(P('v')))])]],
  steps: [render(h(C('E'), op(['v', 1]))), render(h(C('E'), op(['v', 2]))), render(h(C('E'), op(['v', 3]))), run],
});
hk('useEffect: the effect timeline on the virtual clock', {
  comps: [['E', fc('e', [effect('useEffect', 'e', arr())])]],
  steps: [render(h(C('E'), null)), advance(34), logs('34ms'), advance(1), logs('35ms'), advance(1), logs('36ms')],
});
hk('useLayoutEffect: runs at commit, before useEffect', {
  comps: [['L', fc(h('div', null, str(P('v'))), [effect('useEffect', 'passive', arr(P('v'))), effect('useLayoutEffect', 'layout', arr(P('v'))), effect('useLayoutEffect', 'layout always')])]],
  spy: ['commit'],
  steps: [render(h(C('L'), op(['v', 1]))), logs('after render'), run, render(h(C('L'), op(['v', 2]))), run, render(null)],
});
hk('useLayoutEffect: children before parents, and setState in a layout effect', {
  comps: [['Kid', fc('kid', [effect('useLayoutEffect', 'kid', arr())])],
    ['Par', fc(h('div', null, str(stateOf('s')), h(C('Kid'), null)), [let_('s', useState(0)), do_(api('useLayoutEffect', fn([], U, [log_('parent layout'), do_(setter('s', 1))]), arr()))])]],
  steps: [render(h(C('Par'), null)), flush, run],
});
hk('useEffect: an effect that sets state', {
  comps: [['F', fc(str(stateOf('s')), [let_('s', useState('initial')), do_(api('useEffect', fn([], U, [do_(setter('s', 'from effect'))]), arr()))])]],
  steps: [render(h(C('F'), null)), run],
});
hk('useEffect: dependencies compared with ===', {
  comps: [['D', fc('d', [effect('useEffect', 'deps', P('deps'), false)])]],
  steps: [
    render(h(C('D'), op(['deps', arr(1, 'a', null)]))), run,
    render(h(C('D'), op(['deps', arr(1, 'a', null)]))), run,
    render(h(C('D'), op(['deps', arr(num('NaN'))]))), run,
    render(h(C('D'), op(['deps', arr(num('NaN'))]))), run,
    render(h(C('D'), op(['deps', arr(1)]))), run,
    render(h(C('D'), op(['deps', arr(1, 2)]))), run,
    render(h(C('D'), op(['deps', U]))), run,
  ],
});
hk('useEffect: an effect that throws reaches the error boundary', {
  comps: [['Bad', fc('bad', [do_(api('useEffect', fn([], U, [throw_(err('effect failed'))]), arr()))])],
    ['B', cls({ componentDidCatch: m(undefined, [do_(setState(o({ e: get(v('e'), 'message') })))], { ps: ['e'] }), render: m(cond(S('e'), S('e'), h(C('Bad'), null))) }, { ctor: [pset(self, 'state', o({}))] })]],
  steps: [render(h(C('B'), null)), run],
});
hk('useEffect: an effect that throws without a boundary is uncaught', {
  comps: [['Bad', fc('bad', [do_(api('useEffect', fn([], U, [throw_(err('effect failed'))]), arr()))])], ['Ok', fc('ok', [effect('useEffect', 'ok', arr())])]],
  steps: [render(h('div', null, h(C('Bad'), null), h(C('Ok'), null))), run],
});
hk('useEffect: a cleanup that throws on unmount', {
  comps: [['Bad', fc('bad', [do_(api('useEffect', fn([], fn([], U, [throw_(err('cleanup failed'))])), arr()))])],
    ['B', cls({ componentDidCatch: m(undefined, undefined, { ps: ['e'] }), render: m(cond(TP('show'), h(C('Bad'), null), 'none')) })]],
  steps: [render(h(C('B'), op(['show', true]))), run, render(h(C('B'), op(['show', false]))), run],
});
hk('useLayoutEffect: a layout effect that throws', {
  comps: [['Bad', fc('bad', [do_(api('useLayoutEffect', fn([], U, [throw_(err('layout failed'))])))])], ['Good', cls({ componentDidMount: m(), render: m('good') })]],
  steps: [render(h('div', null, h(C('Good'), null), h(C('Bad'), null)))],
});
hk('useRef: persists and is mutable', {
  comps: [['R', fc(str(get(v('r'), 'current')), [let_('r', api('useRef', 0)), pset(v('r'), 'current', add(get(v('r'), 'current'), 1)), if_(g('ref'), [log_(eq(g('ref'), v('r')), 'same ref')]), do_(gset('ref', v('r')))])]],
  steps: [render(h(C('R'), null)), render(h(C('R'), null)), logs(g('ref')), logs(api('createRef'))],
});
hk('useRef: as a DOM ref', {
  comps: [['D', fc(h('input', op(['ref', v('r')])), [let_('r', api('useRef')), do_(api('useLayoutEffect', fn([], U, [log_(get(v('r'), 'current'), 'layout sees')]), arr()))])]],
  steps: [render(h(C('D'), null))],
});
hk('useMemo and useCallback: recomputed when dependencies change', {
  comps: [['M', fc(str(v('x')), [
    let_('x', api('useMemo', fn([], mul(P('a'), 2), [log_('compute')]), arr(P('a')))),
    let_('cb', api('useCallback', fn([], P('a')), arr(P('a')))),
    if_(g('cb'), [log_(eq(g('cb'), v('cb')), 'same callback')]), do_(gset('cb', v('cb'))),
    let_('nodeps', api('useMemo', fn([], 'n', [log_('no deps compute')]))),
  ])]],
  steps: [render(h(C('M'), op(['a', 1]))), render(h(C('M'), op(['a', 1]))), render(h(C('M'), op(['a', 2])))],
});
hk('useContext: reads the nearest provider and re-renders on change', {
  ctxs: [['theme', { default: 'light' }]],
  comps: [['T', fc(h('i', null, api('useContext', ctx('theme'))))], ['Frozen', cls({ shouldComponentUpdate: m(false), render: m(h(C('T'), null)) })],
    ['App', fc(h(ctx('theme'), op(['value', stateOf('s')]), h(C('Frozen'), null)), [let_('s', useState('dark')), do_(gset('set', get(v('s'), 1)))])]],
  steps: [render(h('div', null, h(C('T'), null), h(C('App'), null))), doo(call(g('set'), 'blue')), flush, render(h('div', null, h(C('T'), null)))],
});
hk('useImperativeHandle: object and function refs', {
  comps: [['H', fc('h', [do_(api('useImperativeHandle', P('r'), fn([], o({ focus: P('n') }), [log_('create handle')]), arr(P('n'))))])]],
  steps: [
    doo(gset('obj', api('createRef'))),
    render(h(C('H'), op(['r', g('obj')], ['n', 1]))), logs(get(g('obj'), 'current')),
    render(h(C('H'), op(['r', g('obj')], ['n', 2]))), logs(get(g('obj'), 'current')),
    doo(gset('f', fn(['x'], fn([], U, [log_('function ref cleanup')]), [log_(v('x'), 'function ref')]))),
    render(h(C('H'), op(['r', g('f')], ['n', 3]))), render(null), logs(get(g('obj'), 'current')),
  ],
});
hk('useImperativeHandle: without dependencies', {
  comps: [['H', fc('h', [do_(api('useImperativeHandle', P('r'), fn([], P('n'))))])]],
  steps: [doo(gset('obj', api('createRef'))), render(h(C('H'), op(['r', g('obj')], ['n', 1]))), render(h(C('H'), op(['r', g('obj')], ['n', 2]))), logs(get(g('obj'), 'current')), render(h(C('H'), op(['r', null], ['n', 3])))],
});
hk('useErrorBoundary: catches, reports and resets', {
  comps: [['Boom', fc(null, [throw_(err('child failed'))])],
    ['EB', fc(cond(get(v('eb'), 0), h('p', null, cat('error: ', get(get(v('eb'), 0), 'message'))), h(C('Boom'), null)), [
      let_('eb', api('useErrorBoundary', fn(['e', 'info'], U, [log_(get(v('e'), 'message'), 'callback')]))), do_(gset('reset', get(v('eb'), 1)))])]],
  steps: [render(h(C('EB'), null)), flush, doo(call(g('reset'))), flush],
});
hk('useErrorBoundary: without a callback', {
  comps: [['Boom', fc(null, [throw_('plain')])], ['EB', fc(cond(get(v('eb'), 0), cat('caught ', get(v('eb'), 0)), h(C('Boom'), null)), [let_('eb', api('useErrorBoundary'))])]],
  steps: [render(h(C('EB'), null)), flush],
});
hk('useId: unique and stable ids', {
  comps: [['Id', fc(h('span', op(['id', v('id')]), v('id')), [let_('id', api('useId'))])], ['Two', fc(h('div', null, h(C('Id'), null), h(C('Id'), null), v('a')), [let_('a', api('useId')), let_('b', api('useId'))])]],
  steps: [render(h('div', null, h(C('Id'), null), h(C('Two'), null))), render(h('div', null, h(C('Id'), null), h(C('Two'), null), h(C('Id'), null))), render(h(C('Id'), null), 'other')],
  dom: [['root', ['div', null]], ['other', ['div', null]]],
});
hk('useId: ids continue after re-rendering the root', {
  comps: [['Id', fc(api('useId'))]],
  steps: [render(h(C('Id'), null)), render(h('div', null, h(C('Id'), null), h(C('Id'), op(['key', 'x'])))), render(null), render(h(C('Id'), null))],
});
hk('useDebugValue: with and without a formatter', {
  comps: [['D', fc('d', [do_(api('useDebugValue', 'plain')), do_(api('useDebugValue', 5, fn(['x'], cat('fmt ', str(v('x'))))))])]],
  spy: ['useDebugValue'],
  steps: [render(h(C('D'), null))],
});
hk('options._hook: hook indices and kinds', {
  ctxs: [['c', { default: 1 }]],
  comps: [['All', fc('all', [
    do_(useState(0)), do_(api('useReducer', fn(['s'], v('s')), 0)), do_(api('useEffect', fn([], U))), do_(api('useLayoutEffect', fn([], U))),
    do_(api('useRef')), do_(api('useImperativeHandle', null, fn([], 1))), do_(api('useMemo', fn([], 1), arr())), do_(api('useCallback', fn([], 1), arr())),
    do_(api('useContext', ctx('c'))), do_(api('useErrorBoundary')), do_(api('useId')),
  ])]],
  spy: ['hook'],
  steps: [render(h(C('All'), null))],
});
hk('hooks outside of rendering throw', { steps: [doo(useState(0)), render(h('div', null)), doo(useState(0)), doo(api('useId')), doo(api('useEffect', fn([], U)))] });
hk('hooks: requestAnimationFrame option schedules effects', {
  comps: [['E', fc('e', [effect('useEffect', 'e', arr(P('v')))])]],
  steps: [doo(api('setOption', 'requestAnimationFrame', fn(['cb'], U, [log_('raf'), do_(gset('raf', v('cb')))]))), render(h(C('E'), op(['v', 1]))), render(h(C('E'), op(['v', 2]))), run, logs('calling raf'), doo(call(g('raf')))],
});
hk('hooks: state update with a forced parent update', {
  ctxs: [['c', { default: 0 }]],
  comps: [['Kid', fc(cat(str(stateOf('s')), '/', str(api('useContext', ctx('c')))), [let_('s', useState(0)), do_(gset('kid', get(v('s'), 1)))])],
    ['Memo', cls({ shouldComponentUpdate: m(false), render: m(h(C('Kid'), null)) })],
    ['App', fc(h(ctx('c'), op(['value', stateOf('v')]), h(C('Memo'), null)), [let_('v', useState(0)), do_(gset('app', get(v('v'), 1)))])]],
  steps: [render(h(C('App'), null)), doo(seq(call(g('kid'), 1), call(g('app'), 1))), flush, doo(call(g('kid'), 1)), flush, doo(seq(call(g('kid'), 2), call(g('kid'), 1))), flush],
});
hk('hooks: class components with hooks state', {
  comps: [['K', cls({ render: m(str(get(api('useState', 'class state'), 0))) })]],
  steps: [render(h(C('K'), null)), render(h(C('K'), null))],
});
hk('hooks: unmounting runs every cleanup', {
  comps: [['U', fc('u', [effect('useEffect', 'a', arr()), effect('useLayoutEffect', 'b', arr()), effect('useEffect', 'c')])]],
  spy: ['unmount'],
  steps: [render(h(C('U'), null)), run, render(h('p', null)), run],
});
hk('hooks: effects of a component unmounted before the paint', {
  comps: [['U', fc('u', [effect('useEffect', 'never', arr())])]],
  steps: [render(h(C('U'), null)), render(null), run],
});

// ==== jsx-runtime ===================================================================================================
const jx = (name, c) => add_('jsx', name, c);
const jsx = (...a) => api('jsx', ...a);
jx('jsx: props object is the vnode props, ref is copied out', {
  comps: [['D', fc(null, null, { defaultProps: o({ a: 'da', b: 'db' }) })]],
  steps: [
    doo(gset('p', o({ id: 'x', children: 'c' }))), doo(gset('v', jsx('div', g('p'), 'k'))), vdump(g('v')), logs(eq(get(g('v'), 'props'), g('p'))),
    logs(get(g('v'), '__source')), logs(has(g('v'), '__self')),
    doo(gset('r', o({ ref: 'theRef', id: 'y' }))), doo(gset('w', api('jsxs', 'p', g('r')))), logs(g('w')), logs(eq(get(g('w'), 'props'), g('r'))),
    doo(gset('q', o({ b: U }))), doo(gset('dv', api('jsxDEV', C('D'), g('q'), U, false, o({ fileName: 'f.js', lineNumber: 3 }), 'self'))), logs(g('dv')), logs(g('q')),
    logs(get(g('dv'), '__source')), logs(get(g('dv'), '__self')),
    logs(jsx('i', null)), logs(jsx('i', U, 0)), logs(jsx('i', false)),
  ],
});
jx('jsx: vnodes render and get negative originals', {
  spy: ['vnode'],
  steps: [render(jsx('ul', o({ children: arr(jsx('li', o({ children: 'a' }), 'a'), jsx('li', o({ children: 'b' }), 'b')) }))), render(jsx('ul', o({ children: arr(jsx('li', o({ children: 'b' }), 'b'), jsx('li', o({ children: 'a' }), 'a')) }))), vdump(jsx('b', null)), vdump(h('i', null))],
});
jx('jsx: components and Fragment', {
  comps: [['Hello', fc(jsx(val('Fragment'), o({ children: arr('hi ', P('name')) })))]],
  steps: [render(jsx(C('Hello'), o({ name: 'there' }))), render(jsx('div', o({ ref: fn(['el'], U, [log_(v('el'), 'ref')]), children: 'r' })))],
});
jx('jsx: props that are not objects', { steps: [doo(jsx('i', 'str')), doo(jsx('i', 5))] });
jx('jsxTemplate: a fragment keyed by its id', {
  steps: [doo(gset('t', api('jsxTemplate', arr('<p>', '</p>'), 'x', 1))), logs(g('t')), vdump(g('t'))],
});
jx('jsxAttr: values', { steps: [
  logs(api('jsxAttr', 'id', 'a"b&c<d>')), logs(api('jsxAttr', 'disabled', true)), logs(api('jsxAttr', 'x', false)), logs(api('jsxAttr', 'x', null)),
  logs(api('jsxAttr', 'x', U)), logs(api('jsxAttr', 'x', 0)), logs(api('jsxAttr', 'x', num('-0'))), logs(api('jsxAttr', 'x', 1.5e21)), logs(api('jsxAttr', 'x', fn([], 1))),
  logs(api('jsxAttr', 'x', o({}))), logs(api('jsxAttr', 'x', arr(1))), logs(api('jsxAttr', 'key', 'k')), logs(api('jsxAttr', 'ref', 'r')),
  logs(api('jsxAttr', 'x', o({ valueOf: fn([], 'unwrapped') }))), logs(api('jsxAttr', 'x', big('7'))), logs(api('jsxAttr', 'x', '')),
] });
jx('jsxAttr: style objects', { steps: [
  logs(api('jsxAttr', 'style', o({ color: 'red', fontSize: 12, lineHeight: 1.5, WebkitTransition: 'none', '--custom': 4, msFlex: 1, zIndex: 2, empty: '', nil: null, gridColumn: 2, flex: 1 }))),
  logs(api('jsxAttr', 'style', o({ fontSize: 3 }))), logs(api('jsxAttr', 'style', o({}))), logs(api('jsxAttr', 'style', 'color: red')), logs(api('jsxAttr', 'style', o({ content: '"&<' }))),
  logs(api('jsxAttr', 'style', null)),
] });
jx('jsxAttr: options.attr', { steps: [
  doo(api('setOption', 'attr', fn(['name', 'value'], cond(eq(v('name'), 'custom'), 'custom="from option"', U), [log_(cat('attr ', v('name')))]))),
  logs(api('jsxAttr', 'custom', 1)), logs(api('jsxAttr', 'other', 2)),
] });
jx('jsxEscape: values', { steps: [
  logs(api('jsxEscape', 'a<b&"c"')), logs(api('jsxEscape', null)), logs(api('jsxEscape', U)), logs(api('jsxEscape', true)), logs(api('jsxEscape', fn([], 1))),
  logs(api('jsxEscape', 3)), logs(api('jsxEscape', h('b', null))), logs(api('jsxEscape', o({ a: 1 }))),
  doo(gset('a', arr('<', arr('&', null), false, h('i', null)))), logs(api('jsxEscape', g('a'))), logs(g('a')),
] });
jx('jsxEscape: a symbol throws', { steps: [doo(api('jsxEscape', sym('s')))] });

// ==== compat =======================================================================================================
const cp = (name, c) => add_('compat', name, c);
const crender = (x, into) => doo(api('compat.render', x, container(into || 'root')));
cp('render: clears the container on the first render and returns the component', {
  dom: [['root', ['div', [['id', 'root']], ['p', null, 'server content']]]],
  comps: [['K', cls({ render: m('k') })]],
  steps: [logs(api('compat.render', h(C('K'), null), container('root'), fn([], U, [log_('callback')]))), logs(api('compat.render', h('div', null), container('root'))), logs(api('compat.render', 'text', container('root'))), logs(api('compat.render', null, container('root')))],
});
cp('hydrate: returns the component and calls the callback', {
  dom: [['root', ['div', [['id', 'root']], ['b', null, 'x']]]],
  comps: [['B', fc(h('b', null, 'x'))]],
  steps: [logs(api('compat.hydrate', h(C('B'), null), container('root'), fn([], U, [log_('hydrated')])))],
});
cp('props: class and className', { steps: [
  logs(h('div', op(['class', 'a']))), logs(get(get(h('div', op(['class', 'a'])), 'props'), 'className')), logs(has(get(h('div', op(['class', 'a'])), 'props'), 'className')),
  logs(h('div', op(['className', 'b']))), logs(h('div', op(['className', 'c'], ['class', 'd']))), logs(h('div', op(['className', ''], ['class', 'e']))),
  render(h('div', op(['class', 'one']))), render(h('div', op(['className', 'two']))), render(h('div', null)),
] });
cp('props: event names are normalised', { steps: [
  logs(h('input', op(['onChange', fn([], 1)], ['onDoubleClick', fn([], 1)], ['onFocus', fn([], 1)], ['onBlur', fn([], 1)], ['onAnimationStart', fn([], 1)], ['onTransitionEnd', fn([], 1)], ['onTouchStart', fn([], 1)], ['onBeforeInput', fn([], 1)], ['onCompositionEnd', fn([], 1)], ['onClick', fn([], 1)]))),
  logs(h('input', op(['type', 'checkbox'], ['onChange', fn([], 1)]))), logs(h('input', op(['type', 'file'], ['onChange', fn([], 1)]))), logs(h('input', op(['type', 'radio'], ['onChange', fn([], 1)]))),
  logs(h('textarea', op(['onChange', fn([], 1)], ['onInput', fn([], 2)]))), logs(h('select', op(['onChange', fn([], 1)]))), logs(h('input', op(['onInput', fn([], 1)], ['onChange', fn([], 2)]))),
] });
cp('props: svg camelCase attributes', { steps: [
  logs(h('svg', op(['strokeWidth', 2], ['clipPath', 'u'], ['clipPathUnits', 'x'], ['glyphRef', 'g'], ['vectorEffect', 'v'], ['textLength', 1], ['markerHeight', 1], ['markerEnd', 'm'], ['xChannelSelector', 'R'], ['xHeight', 1], ['fillOpacity', 0.5], ['viewBox', '0'], ['imageRendering', 'a'], ['vAlphabetic', 1], ['unicodeBidi', 'x'], ['strokeDasharray', '1 2']))),
  logs(h('my-el', op(['strokeWidth', 2]))),
  render(h('svg', op(['strokeWidth', 2], ['fillOpacity', 0.5]), h('path', op(['strokeLinecap', 'round'])))),
] });
cp('props: download, translate, null values and defaultValue', { steps: [
  logs(h('a', op(['download', true]))), logs(h('a', op(['download', 'f.txt']))), logs(h('div', op(['translate', 'no']))), logs(h('div', op(['translate', 'yes']))),
  logs(h('div', op(['title', null], ['id', U]))), logs(h('input', op(['value', null], ['defaultValue', 'd']))), logs(h('input', op(['defaultValue', 'd'], ['value', U]))), logs(h('input', op(['defaultValue', 'd']))),
  render(h('input', op(['value', null], ['defaultValue', 'dv']))),
] });
cp('props: select value arrays and defaultValue', { steps: [
  doo(gset('opts', arr(h('option', op(['value', 'a']), 'A'), h('option', op(['value', 'b']), 'B'), h('option', op(['value', 'c']), 'C')))),
  logs(h('select', op(['multiple', true], ['value', arr('a', 'c')]), g('opts'))),
  logs(h('select', op(['defaultValue', 'b']), g('opts'))),
  logs(h('select', op(['multiple', true], ['defaultValue', arr('b')]), g('opts'))),
  render(h('select', op(['multiple', true], ['value', arr('b')]), h('option', op(['value', 'a']), 'A'), h('option', op(['value', 'b']), 'B'))),
  doo(h('select', op(['multiple', true], ['value', arr('a')]), 'text child')),
] });
cp('props: noscript children are dropped', { steps: [render(h('noscript', null, h('p', null, 'no script')))] });
cp('vnodes: $$typeof and the element checks', {
  comps: [['F', fc('f')]],
  steps: [
    logs(get(h('div', null), '$$typeof')), logs(api('compat.isValidElement', h('div', null))), logs(api('compat.isValidElement', o({ $$typeof: symfor('react.element') }))),
    logs(api('compat.isValidElement', 'x')), logs(api('compat.isValidElement', null)), logs(api('isElement', h(C('F'), null))),
    logs(api('isFragment', h(frag, null))), logs(api('isFragment', h('div', null))), logs(api('isFragment', null)),
    logs(api('isMemo', api('memo', C('F')))), logs(api('isMemo', C('F'))), logs(api('isMemo', null)), logs(api('isMemo', o({ displayName: 'Memo(x)' }))),
    logs(api('compat.cloneElement', 'not an element', o({ a: 1 }))), logs(api('compat.cloneElement', h('i', op(['a', 1])), o({ b: 2 }), 'kid')),
    logs(val('version')), logs(eq(val('StrictMode'), frag)),
  ],
});
cp('events: React event methods', {
  steps: [render(h('button', op(['onClick', fn(['e'], U, [log_(mcall(v('e'), 'isPropagationStopped'), 'stopped'), do_(mcall(v('e'), 'stopPropagation')), log_(mcall(v('e'), 'isPropagationStopped'), 'stopped'), log_(mcall(v('e'), 'isDefaultPrevented'), 'prevented'), log_(eq(get(v('e'), 'nativeEvent'), v('e')), 'native'), do_(mcall(v('e'), 'persist'))])]))), dispatch(node('root', 0), 'click', { cancelable: true })],
});
cp('textarea: value kept in sync after diff', { steps: [render(h('textarea', op(['value', 'one']))), doo(psetx(node('root', 0), 'value', 'typed')), render(h('textarea', op(['value', 'one']))), render(h('textarea', op(['value', null])))] });
cp('UNSAFE_ lifecycle methods', {
  comps: [['U', cls({ UNSAFE_componentWillMount: m(), UNSAFE_componentWillReceiveProps: m(undefined, undefined, { ps: ['p'] }), UNSAFE_componentWillUpdate: m(undefined, undefined, { ps: ['p'] }), render: m(TP('v')) })],
    ['Both', cls({ componentWillMount: m(), UNSAFE_componentWillMount: m(), render: m('both') })]],
  steps: [render(h(C('U'), op(['v', 1]))), render(h(C('U'), op(['v', 2]))), render(h(C('Both'), null))],
});
cp('PureComponent: shallow props and state comparison', {
  comps: [['P', cls({ render: m(cat(TP('a'), ':', str(S('n')))) }, { extends: 'PureComponent', ctor: [pset(self, 'state', o({ n: 0 })), keep('p')] })]],
  steps: [render(h(C('P'), op(['a', 'x']))), render(h(C('P'), op(['a', 'x']))), render(h(C('P'), op(['a', 'y']))), doo(mcall(g('p'), 'setState', o({ n: 0 }))), flush, doo(mcall(g('p'), 'setState', o({ n: 1 }))), flush, logs(get(g('p'), 'isPureReactComponent')), render(h(val('PureComponent'), null, 'direct'))],
});
cp('memo: shallow and custom comparison', {
  comps: [['Inner', fc(cat(P('a'), ',', P('b')))], ['M', expr(api('memo', C('Inner')))], ['MC', expr(api('memo', C('Inner'), fn(['prev', 'next'], eq(get(v('prev'), 'a'), get(v('next'), 'a')), [log_('compare')])))]],
  steps: [render(h('div', null, h(C('M'), op(['a', '1'], ['b', '1'])), h(C('MC'), op(['a', '1'], ['b', '1'])))), render(h('div', null, h(C('M'), op(['a', '1'], ['b', '1'])), h(C('MC'), op(['a', '1'], ['b', '2'])))), render(h('div', null, h(C('M'), op(['a', '2'], ['b', '1'])), h(C('MC'), op(['a', '2'], ['b', '2'])))), logs(C('M')), logs(get(C('M'), 'displayName'))],
});
cp('memo: refs are forwarded and nulled on change', {
  comps: [['Inner', expr(api('forwardRef', fn(['props', 'ref'], h('input', op(['ref', v('ref')])))))], ['M', expr(api('memo', C('Inner')))]],
  steps: [doo(gset('r1', api('createRef'))), doo(gset('r2', api('createRef'))), render(h(C('M'), op(['ref', g('r1')]))), logs(get(g('r1'), 'current')), render(h(C('M'), op(['ref', g('r2')]))), logs(get(g('r1'), 'current')), logs(get(g('r2'), 'current'))],
});
cp('forwardRef: the ref reaches the render function', {
  comps: [['FR', expr(api('forwardRef', fn(['props', 'ref'], h('b', op(['ref', v('ref')]), get(v('props'), 'label')), [log_(v('props'), 'props'), log_(v('ref'), 'ref')], { name: 'Fancy' })))]],
  steps: [doo(gset('r', api('createRef'))), render(h(C('FR'), op(['label', 'L'], ['ref', g('r')]))), logs(get(g('r'), 'current')), logs(get(C('FR'), 'displayName')), logs(get(C('FR'), '$$typeof')), logs(eq(get(C('FR'), 'render'), get(C('FR'), 'render'))), render(h(C('FR'), op(['label', 'none'])))],
});
cp('Children: map, forEach, count, only, toArray', { steps: [
  doo(gset('kids', arr('a', arr('b', null, h('i', null)), false, 3))),
  logs(api('Children.map', g('kids'), fn(['c', 'i'], cat(str(v('i')), ':', typeOf(v('c')))))), logs(api('Children.forEach', g('kids'), fn(['c'], U))),
  logs(api('Children.map', null, fn([], 1))), logs(api('Children.map', U, fn([], 1))), logs(api('Children.map', 'one', fn(['c', 'i', 'all'], v('all')))),
  logs(api('Children.count', g('kids'))), logs(api('Children.count', null)), logs(api('Children.count', 0)), logs(api('Children.count', 'x')),
  logs(api('Children.only', h('b', null))), doo(api('Children.only', arr(1, 2))), doo(api('Children.only', null)),
  logs(api('Children.toArray', g('kids'))),
] });
cp('createFactory, flushSync, batched updates, transitions', {
  steps: [
    doo(gset('f', api('createFactory', 'li'))), logs(call(g('f'), o({ id: 'x' }), 'a', 'b')), logs(call(g('f'))),
    logs(api('flushSync', fn(['x'], add(v('x'), 1)), 1)), logs(api('unstable_batchedUpdates', fn(['x'], cat('b', v('x'))), 'y')),
    doo(api('startTransition', fn([], U, [log_('in transition')]))), logs(api('useDeferredValue', 5)),
  ],
});
cp('findDOMNode and unmountComponentAtNode', {
  comps: [['K', cls({ render: m(h('section', null, 's')) }, { ctor: [keep('k')] })]],
  steps: [
    render(h(C('K'), null)), logs(api('findDOMNode', g('k'))), logs(api('findDOMNode', node('root', 0))), logs(api('findDOMNode', null)), logs(api('findDOMNode', o({ nodeType: 3 }))),
    logs(api('unmountComponentAtNode', container('root'))), logs(api('unmountComponentAtNode', container('root'))), logs(api('unmountComponentAtNode', container('other'))),
  ],
  dom: [['root', ['div', null]], ['other', ['div', null]]],
});
cp('hooks: useTransition and useInsertionEffect', {
  comps: [['T', fc(str(get(v('t'), 0)), [let_('t', api('useTransition')), do_(call(get(v('t'), 1), fn([], U, [log_('transition callback')]))), do_(api('useInsertionEffect', fn([], U, [log_('insertion effect')]), arr()))])]],
  steps: [render(h(C('T'), null))],
});
cp('useSyncExternalStore: subscribes and re-renders on change', {
  comps: [['S', fc(str(v('v')), [let_('v', api('useSyncExternalStore', g('subscribe'), g('getSnapshot')))])]],
  steps: [
    doo(gset('value', 1)),
    doo(gset('subscribe', fn(['cb'], fn([], U, [log_('unsubscribed')]), [log_('subscribed'), do_(gset('notify', v('cb')))]))),
    doo(gset('getSnapshot', fn([], g('value')))),
    render(h(C('S'), null)), run,
    doo(gset('value', 2)), doo(call(g('notify'))), flush,
    doo(call(g('notify'))), flush,
    doo(gset('value', num('NaN'))), doo(call(g('notify'))), flush, doo(call(g('notify'))), flush,
    render(null), run,
  ],
});
cp('useSyncExternalStore: snapshot that throws counts as a change', {
  comps: [['S', fc(str(v('v')), [let_('v', api('useSyncExternalStore', g('subscribe'), fn([], cond(g('boom'), call(U), 'ok'))))])]],
  steps: [doo(gset('subscribe', fn(['cb'], U, [do_(gset('notify', v('cb')))]))), render(h(C('S'), null)), run, doo(gset('boom', true)), doo(call(g('notify'))), flush],
});
cp('readContext: the value of the provider above the rendering component', {
  ctxs: [['c', { default: 'def' }]],
  comps: [['R', fc(str(api('readContext', ctx('c'))))]],
  steps: [render(h(ctx('c'), op(['value', 'provided']), h(C('R'), null))), doo(api('readContext', ctx('c'))), render(h(C('R'), null))],
});
cp('createRoot and hydrateRoot', {
  dom: [['root', ['div', null]], ['h', ['div', null, ['i', null, 'server']]]],
  steps: [
    doo(gset('root', api('createRoot', container('root')))), doo(mcall(g('root'), 'render', h('p', null, 'one'))), doo(mcall(g('root'), 'render', h('p', null, 'two'))), doo(mcall(g('root'), 'unmount')),
    doo(gset('hr', api('hydrateRoot', container('h'), h('i', null, 'server')))), doo(mcall(g('hr'), 'render', h('i', null, 'client'))),
  ],
});

// ---- Suspense and lazy ----------------------------------------------------------------------------------
const Sus = (fallback, ...c) => h(val('Suspense'), op(['fallback', fallback]), ...c);
const suspender = (n, text) => fc(text, [if_(not(g('ready_' + n)), [throw_(promise(n))])]);
cp('Suspense: fallback until the promise resolves', {
  promises: [{ n: 'p' }],
  comps: [['S', suspender('p', 'loaded')]],
  steps: [render(h('div', null, Sus(h('i', null, 'loading...'), h('b', null, 'before'), h(C('S'), null), h('b', null, 'after')))), dom(), doo(gset('ready_p', true)), resolve('p'), flush, flush, run],
});
cp('Suspense: two suspenders resolve in turn', {
  promises: [{ n: 'a' }, { n: 'b' }],
  comps: [['A', suspender('a', 'A')], ['B', suspender('b', 'B')]],
  steps: [render(Sus('wait', h(C('A'), null), h(C('B'), null))), doo(gset('ready_a', true)), resolve('a'), flush, dom(), doo(gset('ready_b', true)), resolve('b'), flush, flush],
});
cp('Suspense: state of components around a suspender is kept', {
  promises: [{ n: 'p' }],
  comps: [['S', suspender('p', 'S')], ['Count', cls({ componentWillUnmount: m(), render: m(str(S('n'))) }, { ctor: [pset(self, 'state', o({ n: 7 })), keep('count')] })],
    ['App', cls({ render: m(Sus('fb', h(C('Count'), null), cond(S('show'), h(C('S'), null), null))) }, { ctor: [pset(self, 'state', o({ show: false })), keep('app')] })]],
  steps: [render(h(C('App'), null)), doo(mcall(g('app'), 'setState', o({ show: true }))), flush, dom(), doo(gset('ready_p', true)), resolve('p'), flush, flush, dom()],
});
cp('Suspense: a rejected promise also unsuspends', {
  promises: [{ n: 'p' }],
  comps: [['S', suspender('p', 'after rejection')]],
  steps: [render(Sus('fb', h(C('S'), null))), doo(gset('ready_p', true)), reject('p', err('nope')), flush, flush],
});
cp('Suspense: unmounted while suspended', {
  promises: [{ n: 'p' }],
  comps: [['S', suspender('p', 'S')]],
  steps: [render(Sus('fb', h(C('S'), null))), render(h('div', null, 'gone')), doo(gset('ready_p', true)), resolve('p'), flush, flush],
});
cp('Suspense: nested boundaries', {
  promises: [{ n: 'inner' }, { n: 'outer' }],
  comps: [['I', suspender('inner', 'inner')], ['O', suspender('outer', 'outer')]],
  steps: [render(Sus('outer fb', h(C('O'), null), Sus('inner fb', h(C('I'), null)))), doo(gset('ready_inner', true)), resolve('inner'), flush, flush, doo(gset('ready_outer', true)), resolve('outer'), flush, flush],
});
cp('Suspense: hooks state survives suspension and effects are cleaned up', {
  promises: [{ n: 'p' }],
  comps: [['Eff', fc(str(get(v('s'), 0)), [let_('s', api('useState', 'kept')), do_(api('useEffect', fn([], fn([], U, [log_('effect cleanup')]), [log_('effect')]), arr()))])], ['S', suspender('p', 'S')],
    ['App', cls({ render: m(Sus('fb', h(C('Eff'), null), cond(S('show'), h(C('S'), null), null))) }, { ctor: [pset(self, 'state', o({})), keep('app')] })]],
  steps: [render(h(C('App'), null)), run, doo(mcall(g('app'), 'setState', o({ show: true }))), flush, run, doo(gset('ready_p', true)), resolve('p'), flush, flush, run],
});
cp('lazy: loads a component', {
  promises: [{ n: 'mod' }],
  comps: [['Real', fc(cat('real ', P('x')))], ['L', expr(api('lazy', fn([], promise('mod'), [log_('loader called')])))]],
  steps: [render(Sus('loading', h(C('L'), op(['x', 1])))), render(Sus('loading', h(C('L'), op(['x', 2])))), resolve('mod', o({ default: C('Real') })), flush, flush, render(Sus('loading', h(C('L'), op(['x', 3])))), logs(get(C('L'), 'displayName'))],
});
cp('lazy: a module without default and a rejected loader', {
  promises: [{ n: 'mod' }, { n: 'bad' }],
  comps: [['Real', fc('module itself')], ['L', expr(api('lazy', fn([], promise('mod'))))], ['Bad', expr(api('lazy', fn([], promise('bad'))))],
    ['B', cls({ componentDidCatch: m(U, [do_(setState(o({ e: get(v('e'), 'message') })))], { ps: ['e'] }), render: m(cond(S('e'), S('e'), Sus('fb', h(C('Bad'), null)))) }, { ctor: [pset(self, 'state', o({}))] })]],
  steps: [render(h('div', null, Sus('fb', h(C('L'), null)), h(C('B'), null))), resolve('mod', C('Real')), reject('bad', err('load failed')), flush, flush, flush],
});
cp('lazy: loader returning null resolves to nothing', {
  promises: [{ n: 'mod' }],
  comps: [['L', expr(api('lazy', fn([], promise('mod'))))]],
  steps: [render(Sus('fb', h(C('L'), null))), resolve('mod', null), flush, flush],
});
cp('Suspense: during hydration the server markup stays', {
  dom: [['root', ['div', [['id', 'root']], ['p', null, 'server text']]]],
  promises: [{ n: 'p' }],
  comps: [['S', fc(h('p', null, 'server text'), [if_(not(g('ready_p')), [throw_(promise('p'))])])]],
  steps: [hydrate(Sus('fb', h(C('S'), null))), dom(), doo(gset('ready_p', true)), resolve('p'), flush, flush],
});
cp('SuspenseList: forwards reveals in order', {
  promises: [{ n: 'a' }, { n: 'b' }],
  comps: [['A', suspender('a', 'A')], ['B', suspender('b', 'B')]],
  steps: [
    render(h(val('SuspenseList'), op(['revealOrder', 'forwards']), Sus('fa', h(C('A'), null)), Sus('fb', h(C('B'), null)))),
    doo(gset('ready_b', true)), resolve('b'), flush, flush, dom(), doo(gset('ready_a', true)), resolve('a'), flush, flush, flush,
  ],
});
cp('SuspenseList: backwards and together', {
  promises: [{ n: 'a' }, { n: 'b' }, { n: 'c' }, { n: 'd' }],
  comps: [['A', suspender('a', 'A')], ['B', suspender('b', 'B')], ['Cc', suspender('c', 'C')], ['D', suspender('d', 'D')]],
  dom: [['back', ['div', null]], ['tog', ['div', null]]],
  steps: [
    render(h(val('SuspenseList'), op(['revealOrder', 'backwards']), Sus('fa', h(C('A'), null)), Sus('fb', h(C('B'), null))), 'back'),
    render(h(val('SuspenseList'), op(['revealOrder', 'together']), Sus('fc', h(C('Cc'), null)), Sus('fd', h(C('D'), null))), 'tog'),
    doo(gset('ready_a', true)), resolve('a'), flush, flush, doo(gset('ready_c', true)), resolve('c'), flush, flush, dom('back'), dom('tog'),
    doo(gset('ready_b', true)), resolve('b'), flush, flush, flush, doo(gset('ready_d', true)), resolve('d'), flush, flush, flush,
  ],
});
cp('SuspenseList: no revealOrder', {
  promises: [{ n: 'a' }],
  comps: [['A', suspender('a', 'A')]],
  steps: [render(h(val('SuspenseList'), null, Sus('fa', h(C('A'), null)), 'plain')), doo(gset('ready_a', true)), resolve('a'), flush, flush],
});

// ---- portals ---------------------------------------------------------------------------------------------
cp('createPortal: renders into another container and unmounts', {
  dom: [['root', ['div', null]], ['modal', ['div', null, ['p', null, 'existing']]]],
  steps: [
    render(h('div', null, 'app', api('createPortal', h('b', null, 'in portal'), container('modal')))),
    logs(api('createPortal', 'x', container('modal'))),
    render(h('div', null, 'app', api('createPortal', h('b', null, 'changed'), container('modal')))),
    render(h('div', null, 'no portal')),
  ],
});
cp('createPortal: context and events pass through', {
  dom: [['root', ['div', null]], ['modal', ['div', null]]],
  ctxs: [['c', { default: 'def' }]],
  comps: [['Show', fc(h('button', op(['onClick', fn([], U, [log_('portal button')])]), api('useContext', ctx('c'))))]],
  steps: [render(h(ctx('c'), op(['value', 'provided']), h('div', op(['onClick', fn([], U, [log_('outer div')])]), api('createPortal', h(C('Show'), null), container('modal'))))), dispatch(node('modal', 0), 'click')],
});
cp('createPortal: moving to another container', {
  dom: [['root', ['div', null]], ['a', ['div', null]], ['b', ['div', null]]],
  comps: [['P', fc(api('createPortal', h('i', null, 'moved'), P('to')))]],
  steps: [render(h(C('P'), op(['to', container('a')]))), render(h(C('P'), op(['to', container('b')]))), render(null)],
});
cp('createPortal: useId inside a portal', {
  dom: [['root', ['div', null]], ['modal', ['div', null]]],
  comps: [['Id', fc(api('useId'))]],
  steps: [render(h('div', null, h(C('Id'), null), api('createPortal', h(C('Id'), null), container('modal')), h(C('Id'), null)))],
});

// ==== test-utils ====================================================================================================
const tu = (name, c) => add_('testutils', name, c);
const counterHook = ['Counter', fc(h('button', op(['onClick', fn([], U, [do_(call(get(v('s'), 1), add(get(v('s'), 0), 1)))])]), str(get(v('s'), 0))), [
  let_('s', api('useState', 0)), do_(gset('set', get(v('s'), 1))),
  do_(api('useEffect', fn([], fn([], U, [log_(cat('cleanup ', str(get(v('s'), 0))))]), [log_(cat('effect ', str(get(v('s'), 0))))]))),
  do_(api('useLayoutEffect', fn([], U, [log_(cat('layout ', str(get(v('s'), 0))))]))),
])];
tu('act: flushes renders and effects synchronously', {
  comps: [counterHook],
  steps: [
    logs(api('act', fn([], U, [do_(api('render', h(C('Counter'), null), container('root')))]))), logs('after first act'),
    doo(api('act', fn([], U, [do_(call(g('set'), 5))]))), logs('after second act'),
    doo(api('act', fn([], U, [do_(api('render', null, container('root')))]))),
  ],
});
tu('act: without act, effects wait for the clock', {
  comps: [counterHook],
  steps: [render(h(C('Counter'), null)), logs('rendered'), doo(call(g('set'), 1)), logs('set'), flush, logs('flushed'), run],
});
tu('act: a callback that throws still flushes, then rethrows', {
  comps: [counterHook],
  steps: [doo(api('act', fn([], U, [do_(api('render', h(C('Counter'), null), container('root'))), throw_(err('in act'))]))), logs('after'), logs(typeOf(api('getOption', 'debounceRendering')))],
});
tu('act: nested calls flush once', {
  comps: [counterHook],
  steps: [doo(api('act', fn([], U, [do_(api('render', h(C('Counter'), null), container('root'))), do_(api('act', fn([], U, [do_(call(g('set'), 2)), log_('inner act done')]))), log_('outer callback done')])))],
});
tu('act: nested call that throws', {
  steps: [doo(api('act', fn([], U, [try_([do_(api('act', fn([], U, [throw_(err('inner'))])))], 'e', [log_(v('e'), 'caught')]), log_('outer continues')])))],
});
tu('act: an async callback flushes when its promise settles', {
  comps: [counterHook],
  promises: [{ n: 'p' }],
  steps: [
    doo(gset('result', api('act', fn([], promise('p'), [do_(api('render', h(C('Counter'), null), container('root'))), log_('callback ran')])))),
    logs(g('result')), logs('before resolve'), resolve('p'), flush, logs('after resolve'),
  ],
});
tu('act: an async callback that rejects', {
  comps: [counterHook],
  promises: [{ n: 'p' }],
  steps: [
    doo(gset('result', api('act', fn([], promise('p'), [do_(api('render', h(C('Counter'), null), container('root')))])))),
    doo(mcall(g('result'), 'then', fn([], U, [log_('fulfilled')]), fn(['e'], U, [log_(v('e'), 'rejected with')]))),
    reject('p', err('async failure')), flush,
  ],
});
tu('setupRerender and teardown', {
  comps: [counterHook],
  steps: [
    doo(gset('rerender', api('setupRerender'))), render(h(C('Counter'), null)), doo(call(g('set'), 3)), flush, logs('not rendered yet'), doo(call(g('rerender'))), logs('rerendered'),
    doo(call(g('set'), 4)), doo(api('teardown')), logs(typeOf(api('getOption', 'debounceRendering'))), doo(call(g('set'), 5)), flush, run,
  ],
});
tu('teardown restores a previous debounceRendering', {
  comps: [counterHook],
  steps: [
    doo(api('setOption', 'debounceRendering', fn(['cb'], U, [log_('custom debounce'), do_(call(v('cb')))]))),
    doo(gset('rerender', api('setupRerender'))), render(h(C('Counter'), null)), doo(call(g('set'), 1)), doo(api('teardown')),
    doo(call(g('set'), 2)), flush, doo(api('teardown')), logs(typeOf(api('getOption', 'debounceRendering'))),
  ],
});
tu('act: restores requestAnimationFrame', {
  steps: [doo(api('setOption', 'requestAnimationFrame', fn(['cb'], U, [log_('custom raf')]))), doo(api('act', fn([], U))), logs(typeOf(api('getOption', 'requestAnimationFrame')))],
});
tu('act: effects that schedule more renders and effects', {
  comps: [['Chain', fc(str(get(v('s'), 0)), [
    let_('s', api('useState', 0)),
    do_(api('useEffect', fn([], U, [log_(cat('effect at ', str(get(v('s'), 0)))), if_(lt(get(v('s'), 0), 3), [do_(call(get(v('s'), 1), add(get(v('s'), 0), 1)))])]), arr(get(v('s'), 0)))),
  ])]],
  steps: [doo(api('act', fn([], U, [do_(api('render', h(C('Chain'), null), container('root')))]))), dom()],
});

// ==== debug, debugcompat, devtools ==================================================================================
const dbg = (name, c) => add_('debug', name, c);
const dbc = (name, c) => add_('debugcompat', name, c);
const dvt = (name, c) => add_('devtools', name, c);
const src = (file, line) => o({ fileName: file, lineNumber: line });
dbg('invalid element types throw with the component stack', {
  comps: [['Parent', fc(h('div', null, h(P('t'), null)))]],
  steps: [
    render(h(C('Parent'), op(['t', U]))), render(h(C('Parent'), op(['t', o({ a: 1 })]))), render(h(C('Parent'), op(['t', arr()]))),
    render(h(C('Parent'), op(['t', h('span', op(['id', 'x'], ['onClick', fn([], 1, [], { name: 'handler' })]), 'kid')]))), render(h(U, op(['__source', src('app.js', 7)]))),
  ],
});
dbg('refs and event props of the wrong type', { steps: [
  render(h('div', op(['ref', 'stringRef']))), render(h('div', op(['ref', 5]))), render(h('div', op(['onClick', 'alert(1)'], ['title', 't']))), render(h('div', op(['onClick', null], ['onInput', U]))),
] });
dbg('prop types are checked and each message logged once', {
  comps: [['Typed', fc(P('name'), null, { propTypes: o({
    name: fn(['props', 'propName', 'componentName', 'location', 'n', 'secret'], cond(eq(typeOf(get(v('props'), v('propName'))), 'string'), null, err(cat('Invalid ', v('location'), ' `', v('propName'), '` supplied to `', v('componentName'), '`.'))), [log_(v('secret'), 'secret')]),
    other: fn([], U, [throw_(err('checker threw'))]),
  }) })]],
  steps: [render(h(C('Typed'), op(['name', 1]))), render(h(C('Typed'), op(['name', 2]))), doo(api('resetPropWarnings')), render(h(C('Typed'), op(['name', 3]))), render(h(C('Typed'), op(['name', 'ok'], ['__source', src('t.jsx', 12)])))],
});
dbg('hooks can only be called while rendering', {
  comps: [['E', fc('e', [do_(api('useEffect', fn([], U, [try_([do_(api('useState', 1))], 'e', [log_(v('e'), 'in effect')])]), arr()))])]],
  steps: [doo(api('useState', 0)), render(h(C('E'), null)), run, doo(api('useRef'))],
});
dbg('too many re-renders', {
  comps: [['Loop', fc('x', [let_('s', api('useState', 0)), do_(call(get(v('s'), 1), add(get(v('s'), 0), 1)))])]],
  steps: [render(h('div', null, h(C('Loop'), null)))],
});
dbg('objects are not valid as children', { steps: [render(h('div', null, 'a', o({ foo: 1, bar: 'x' }))), render(h('div', null, h('p', null, o({}))))] });
dbg('improper nesting of tables, paragraphs and interactive content', {
  comps: [['Row', fc(h('tr', null, h('td', null, 'c')))]],
  steps: [
    render(h('table', null, h('tbody', null, h('tr', null, h('td', null, 'ok'))))),
    render(h('table', null, h('tr', null, h('td', null, 'x')))),
    render(h('div', null, h('td', null, 'x'), h('tbody', null), h(C('Row'), null), h('th', null))),
    render(h('table', null, h('tbody', null, h('tr', null, h('td', null, h('table', null)))), h('table', null))),
    render(h('p', null, h('div', null), h('span', null, h('section', null)), h('h1', null))),
    render(h('div', null, h('a', null, h('span', null, h('a', null))), h('button', null, h('button', null)))),
    render(h('div', null, h('a', null, h('a', null)), h('button', null, h('i', null, h('button', null))))),
  ],
  dom: [['root', ['div', null]]],
});
dbg('nesting is checked against the container', {
  dom: [['root', ['table', null]]],
  steps: [render(h('tr', null, h('td', null, 'cell')))],
});
dbg('duplicate keys are reported once per parent', {
  steps: [render(h('ul', null, h('li', op(['key', 'a'])), h('li', op(['key', 'b'])), h('li', op(['key', 'a'])), h('li', op(['key', 'a'])))), render(h('ul', null, h('li', op(['key', 1])), h('li', op(['key', '1']))))],
});
dbg('NaN in hook dependencies', {
  comps: [['N', fc('n', [do_(api('useMemo', fn([], 1), arr(1, num('NaN')))), do_(api('useEffect', fn([], U), arr(num('NaN')))), do_(api('useCallback', fn([], 1), arr(num('NaN'), num('NaN'))))])]],
  steps: [render(h(C('N'), null)), run, render(h(C('N'), null)), run],
});
dbg('setState and forceUpdate in the constructor and after unmount', {
  comps: [['K', cls({ render: m('k') }, { ctor: [do_(setState(o({ a: 1 }))), do_(mcall(self, 'forceUpdate')), pset(self, 'state', o({})), do_(setState(o({ b: 2 }))), keep('k')] })]],
  steps: [render(h('div', null, h(C('K'), op(['__source', src('k.js', 1)])))), render(null), doo(mcall(g('k'), 'forceUpdate')), doo(mcall(g('k'), 'setState', o({ c: 3 }))), flush],
});
dbg('a thrown promise without Suspense', {
  promises: [{ n: 'p' }],
  comps: [['S', fc('s', [throw_(promise('p'))])], ['B', cls({ componentDidCatch: m(U, [log_(get(v('e'), 'message'), 'caught'), do_(setState(o({ e: 1 })))], { ps: ['e'] }), render: m(cond(S('e'), 'recovered', h(C('S'), null))) }, { ctor: [pset(self, 'state', o({}))] })]],
  steps: [render(h(C('S'), null)), render(h(C('B'), null)), run],
});
dbg('error boundaries get the component stack and the error is rethrown later', {
  comps: [['Boom', fc(null, [throw_(err('boom'))])], ['Mid', fc(h('section', null, h(C('Boom'), op(['__source', src('boom.js', 3)]))))],
    ['B', cls({ componentDidCatch: m(U, [log_(v('info'), 'info'), do_(setState(o({ e: true })))], { ps: ['e', 'info'] }), render: m(cond(S('e'), 'caught', h(C('Mid'), null))) }, { ctor: [pset(self, 'state', o({}))] })]],
  steps: [render(h(C('B'), null)), logs('before the clock'), run],
});
dbg('render validates its container', {
  dom: [['root', ['div', null, 'text']]],
  comps: [['Named', fc('n')]],
  steps: [doo(api('render', h('p', null), null)), doo(api('render', h(C('Named'), null), node('root', 0))), doo(api('render', 'str', node('root', 0))), doo(api('render', null, node('root', 0))), render(h('b', null, 'fine'))],
});
dbg('hydration mismatch is reported', {
  dom: [['root', ['div', [['id', 'root']], ['div', null, ['b', null, 'x'], ['i', null, 'y']]]]],
  comps: [['App', fc(h('div', null, h('u', null, 'x')))]],
  steps: [hydrate(h(C('App'), null))],
});
dbg('getDisplayName, getOwnerStack and getCurrentVNode', {
  ctxs: [['c', { default: 1 }]],
  comps: [['Inner', fc('inner', [log_(api('getDisplayName', api('getCurrentVNode')), 'current'), log_(api('getOwnerStack', api('getCurrentVNode')), 'stack')])], ['Outer', fc(h('div', null, h(C('Inner'), op(['__source', src('outer.js', 9)]))))],
    ['K', cls({ render: m('k') }, { statics: { displayName: 'KlassName' } })]],
  steps: [
    render(h(C('Outer'), null)), logs(api('getCurrentVNode')),
    logs(api('getDisplayName', h('div', null))), logs(api('getDisplayName', h(frag, null))), logs(api('getDisplayName', h(C('K'), null))), logs(api('getDisplayName', h(C('Inner'), null))),
    logs(api('getDisplayName', h(ctx('c'), null))), logs(api('getDisplayName', h(consumer('c'), null))), logs(api('getDisplayName', h(val('Component'), null))), logs(api('getDisplayName', 'text')),
    doo(api('getOwnerStack', null)),
  ],
});
dbg('__source and __self props move onto the vnode', {
  steps: [logs(h('div', op(['id', 'a'], ['__source', src('s.js', 1)], ['__self', 'me']))), logs(get(h('div', op(['__source', src('s.js', 1)])), '__source')), logs(get(h('div', null), '__source'))],
});
dbg('deprecated vnode properties warn once', {
  steps: [doo(gset('v', h('div', op(['id', 'x']), 'kid'))), logs(get(g('v'), 'nodeName')), logs(get(g('v'), 'nodeName')), logs(get(g('v'), 'attributes')), logs(get(g('v'), 'children')), doo(psetx(g('v'), 'children', 'new')), doo(psetx(g('v'), 'children', 'again')), logs(has(g('v'), 'nodeName'))],
});
dbg('error in a rerender caught by a boundary', {
  comps: [['K', fc(cond(get(v('s'), 0), call(U), 'fine'), [let_('s', api('useState', false)), do_(gset('set', get(v('s'), 1)))])], ['B', cls({ componentDidCatch: m(U, [do_(setState(o({ e: get(v('e'), 'message') })))], { ps: ['e'] }), render: m(cond(S('e'), S('e'), h(C('K'), null))) }, { ctor: [pset(self, 'state', o({}))] })]],
  steps: [render(h(C('B'), null)), doo(call(g('set'), true)), flush, run],
});
dbg('a thrown null is reported after the boundary handled it', {
  comps: [['T', fc(null, [throw_(null)])], ['B', cls({ componentDidCatch: m(U, [do_(setState(o({ e: 1 })))], { ps: ['e'] }), render: m(cond(S('e'), 'x', h(C('T'), null))) }, { ctor: [pset(self, 'state', o({}))] })]],
  steps: [render(h(C('B'), null))],
});
dbg('hooks called from effects run synchronously after diffing', {
  // E renders no child, so preact/hooks still has E as its current component when the effects run inside diffed
  comps: [['E', fc(null, [do_(api('useEffect', fn([], U, [try_([do_(api('useState', 1)), log_('hook allowed')], 'e', [log_(v('e'), 'in effect')])])))])]],
  steps: [doo(api('setOption', 'requestAnimationFrame', fn(['cb'], U, [log_('raf'), do_(call(v('cb')))]))), render(h(C('E'), null)), render(h(C('E'), null))],
});
dbg('addHookName with and without the devtools option', {
  steps: [logs(api('addHookName', 'value', 'Name')), doo(api('setOption', 'addHookName', fn(['n'], U, [log_(v('n'), 'hook name')]))), logs(api('addHookName', 5, 'Named'))],
});
dbg('the devtools hook is attached when installed', { devtoolsHook: true, steps: [render(h('i', null))] });
dbc('string refs are allowed with compat', { steps: [render(h('div', op(['ref', 'legacy']))), logs(h('div', op(['ref', 'x'])))] });
dbc('a thrown promise under Suspense is not an error', {
  promises: [{ n: 'p' }],
  comps: [['S', fc('loaded', [if_(not(g('ready')), [throw_(promise('p'))])])]],
  steps: [render(h(val('Suspense'), op(['fallback', 'wait']), h(C('S'), null))), doo(gset('ready', true)), resolve('p'), flush, flush, run],
});
dbc('propTypes on a lazy component', {
  promises: [{ n: 'mod' }],
  comps: [['Real', fc('real', null, { displayName: 'RealThing' })], ['L', expr(api('lazy', fn([], promise('mod'))))]],
  steps: [
    doo(psetx(C('L'), 'propTypes', o({ x: fn([], null) }))),
    render(h(val('Suspense'), op(['fallback', 'wait']), h(C('L'), op(['x', 1])))), resolve('mod', o({ default: C('Real') })), flush, flush,
    render(h(val('Suspense'), op(['fallback', 'wait']), h(C('L'), op(['x', 2])))), render(h(val('Suspense'), op(['fallback', 'wait']), h(C('L'), op(['x', 3])))),
  ],
});
dbc('forwardRef propTypes see props without ref', {
  comps: [['F', expr(api('forwardRef', fn(['props', 'ref'], 'f')))]],
  steps: [doo(psetx(C('F'), 'propTypes', o({ a: fn(['props'], err(cat('keys ', call(fn(['p'], str(has(v('p'), 'ref'))), v('props'))))) }))), render(h(C('F'), op(['a', 1], ['ref', api('createRef')])))],
});
dbc('memo and compat elements in the component stack', {
  comps: [['Boom', fc(null, [throw_(err('x'))])], ['M', expr(api('memo', C('Boom')))], ['B', cls({ componentDidCatch: m(U, [log_(get(v('info'), 'componentStack'), 'stack'), do_(setState(o({ e: 1 })))], { ps: ['e', 'info'] }), render: m(cond(S('e'), 'x', h(C('M'), null))) }, { ctor: [pset(self, 'state', o({}))] })]],
  steps: [render(h(C('B'), null)), run],
});
dvt('addHookName', { steps: [logs(api('addHookName', o({ a: 1 }), 'n')), doo(api('setOption', 'addHookName', fn(['n'], U, [log_(v('n'), 'named')]))), logs(api('addHookName', 'v', 'useThing')), render(h('p', null, 'x'))] });
dvt('attachPreact is called when the hook is installed', { devtoolsHook: true, steps: [render(h('p', null))] });
dvt('no hook installed', { steps: [render(h('p', null))] });

// ---- loose and strict equality where preact uses each ---------------------------------------------------------
core('context: provider updates compare values with ==', {
  ctxs: [['c', { default: 0 }]],
  comps: [['Show', cls({ shouldComponentUpdate: m(false), render: m(h(consumer('c'), null, fn(['x'], cat(typeOf(v('x')), ':', str(v('x')))))) })]],
  steps: [render(h(ctx('c'), op(['value', 1]), h(C('Show'), null))), render(h(ctx('c'), op(['value', '1']), h(C('Show'), null))), flush, render(h(ctx('c'), op(['value', 2]), h(C('Show'), null))), flush],
});
keyed('keys equal under == but not as strings', [0, 1, 2], ['', '1.0', ' 2 '], [0, 1, 2], ['0', 1, '2'], [0, 1, 2]);
hk('useMemo: dependencies equal under == recompute', {
  comps: [['M', fc(str(api('useMemo', fn([], P('d'), [log_('compute')]), arr(P('d')))))]],
  steps: [render(h(C('M'), op(['d', 1]))), render(h(C('M'), op(['d', '1']))), render(h(C('M'), op(['d', true])))],
});
hk('useReducer: the same state bails out before diffing', {
  comps: [['R', fc(str(get(v('r'), 0)), [let_('r', api('useReducer', fn(['s', 'a'], v('a')), 'x')), do_(gset('d', get(v('r'), 1)))])]],
  spy: ['diff'],
  steps: [render(h(C('R'), null)), doo(call(g('d'), 'x')), flush, doo(call(g('d'), 'y')), flush],
});
cp('memo: props equal under == still update', {
  comps: [['Inner', fc(cat(typeOf(P('a')), ':', str(P('a'))))], ['M', expr(api('memo', C('Inner')))]],
  steps: [render(h(C('M'), op(['a', 1]))), render(h(C('M'), op(['a', '1']))), render(h(C('M'), op(['a', '1'])))],
});
core('keys: unkeyed children of one type after an insertion at the front', { steps: [
  render(h('div', null, h('i', null, 'one'), h('i', null, 'two'))),
  render(h('div', null, h('b', null, 'new'), h('i', null, 'one'), h('i', null, 'two'))),
  render(h('div', null, h('i', null, 'one'), h('i', null, 'two'))),
  render(h('div', null, h('b', null, 'x'), h('b', null, 'y'), h('i', null, 'one'), h('i', null, 'two'), h('i', null, 'three'))),
] });

// ---- cases added in the pre-push review -----------------------------------------------------------------------
// undefined and null: preact leaves _dom undefined where nothing was rendered and after an unmount, and tells it
// from null in places
core('refs: the ref of a component whose constructor threw receives undefined', {
  comps: [['Bad', cls({ render: m('bad') }, { ctor: [throw_(err('ctor'))] })],
    ['B', cls({ componentDidCatch: m(undefined, [do_(setState(o({ failed: true })))], { ps: ['e'] }), render: m(cond(S('failed'), 'failed', h('div', null, h(C('Bad'), op(['ref', fn(['x'], undefined, [log_(v('x'), 'ref')])])), h(C('Bad'), op(['ref', g('r')]))))) }, { ctor: [pset(self, 'state', o({}))] })]],
  steps: [doo(gset('r', api('createRef'))), render(h(C('B'), null)), logs(get(g('r'), 'current')), flush, logs(get(g('r'), 'current'))],
});
core('components: base and _dom are undefined for a component that renders nothing', {
  comps: [['N', cls({ componentDidMount: m(undefined, [log_(get(self, 'base'), 'base')]), render: m(cond(TP('show'), h('i', null), null)) }, { ctor: [keep('n')] })],
    ['F', fc(null, [do_(gset('f', self))])]],
  steps: [
    render(h('div', null, h(C('N'), null), h(C('F'), null))), logs(get(g('n'), 'base')), logs(get(g('f'), 'base')), vdump(get(g('n'), '__v')), vdump(get(container('root'), '__k')),
    render(h('div', null, h(C('N'), op(['show', true])), h(C('F'), null))), logs(get(g('n'), 'base')),
    render(h('div', null, h(C('N'), null), h(C('F'), null))), logs(get(g('n'), 'base')),
    render(null), logs(get(g('n'), 'base')), vdump(get(container('root'), '__k')),
  ],
});
core('unmount: _dom, _parent and _component become undefined', {
  comps: [['K', cls({ render: m(h('b', null)) }, { ctor: [keep('k')] })]],
  steps: [
    doo(gset('v', h('i', null, 'x'))), doo(gset('kv', h(C('K'), null))), render(h('div', null, g('v'), g('kv'))), vdump(g('v')), logs(typeOf(get(g('kv'), '__c'))),
    render(h('div', null)), vdump(g('v')), logs(get(g('v'), '__')), logs(get(g('v'), '__c')), logs(get(g('v'), '__e')), logs(get(g('kv'), '__c')), logs(get(g('kv'), '__')), logs(get(g('k'), 'base')),
  ],
});
core('children: a component that renders a symbol leaves the place of the next sibling alone', {
  comps: [['Sym', fc(g('s'))]],
  steps: [doo(gset('s', sym('s'))), render(h('div', null, h(C('Sym'), null), h('b', null))), render(h('div', null, h(C('Sym'), null), h('i', null), h('b', null))), dom(), render(h('div', null, h('u', null), h(C('Sym'), null), h('i', null), h('b', null))), dom()],
});
core('forceUpdate: on the component of the root fragment', {
  steps: [render(h('p', null, 'x')), doo(mcall(get(get(container('root'), '__k'), '__c'), 'forceUpdate')), flush, logs('after'), render(h('p', null, 'y'))],
});

// a provider's subscribers are a Set: forEach visits a member added during the walk and skips one deleted before
// its turn, which a synchronous debounceRendering makes happen (the consumers re-render inside the walk)
core('context: consumers mounted and unmounted while the provider notifies its subscribers', {
  ctxs: [['c', { default: 0 }]],
  comps: [
    ['Late', fc(cat('late:', str(v('context'))), null, { contextType: 'c' })],
    ['Gone', fc(cat('gone:', str(v('context'))), null, { contextType: 'c' })],
    ['First', fc(arr(cat('first:', str(v('context'))), cond(g('late'), h(C('Late'), null), null), cond(g('drop'), null, h(C('Gone'), null))), null, { contextType: 'c' })],
    ['Gate', cls({ shouldComponentUpdate: m(false), render: m(h('div', null, h(C('First'), null))) })],
  ],
  steps: [
    doo(api('setOption', 'debounceRendering', fn(['cb'], U, [do_(call(v('cb')))]))),
    render(h(ctx('c'), op(['value', 1]), h(C('Gate'), null))),
    doo(gset('late', true)), doo(gset('drop', true)),
    render(h(ctx('c'), op(['value', 2]), h(C('Gate'), null))),
    render(h(ctx('c'), op(['value', 3]), h(C('Gate'), null))),
    flush,
  ],
});
// /i without the u flag folds case in ASCII only: U+017F (long s) is not an s, U+0130 (dotted I) not an i
core('style: non-dimensional names and Capture suffixes fold case in ASCII only', { steps: [
  render(h('div', op(['style', o({ 'owſ': 5, 'exſ': 3, 'flexGrow': 2, 'OWS': 1, 'EXN': 7, 'gRiD': 9 })], ['onGotPoİnterCapture', fn([], 1)], ['onClicKCapture', fn([], 2)], ['onLostPOINTERCAPTURE', fn([], 3)], ['onKeyDownCAPTURE', fn([], 4)]))),
] });

// hooks: null is a value like any other; dependencies that are not arrays
hk('useMemo and useCallback: null and undefined values', {
  comps: [['M', fc(null, [log_(api('useMemo', fn([], null), arr()), 'memo'), log_(api('useCallback', null, arr()), 'cb'), log_(api('useMemo', fn([], U), arr()), 'undef'), log_(api('useMemo', fn([], 0), arr()), 'zero'), log_(get(api('useRef', null), 'current'), 'ref'), log_(get(api('useRef'), 'current'), 'ref undef')])]],
  steps: [render(h(C('M'), null)), render(h(C('M'), null))],
});
hk('useEffect: dependencies that are a string cannot be compared', {
  comps: [['E', fc('e', [do_(api('useEffect', fn([], U, [log_('effect')]), P('d')))])]],
  steps: [render(h(C('E'), op(['d', 'ab']))), run, render(h(C('E'), op(['d', 'ab']))), run, render(h(C('E'), op(['d', 'abc']))), run],
});
hk('useMemo: dependencies that are a number cannot be compared', {
  comps: [['M', fc(str(api('useMemo', fn([], 1, [log_('compute')]), P('d'))))]],
  steps: [render(h(C('M'), op(['d', 5]))), render(h(C('M'), op(['d', 5])))],
});
hk('useMemo: dependencies that change kind, and that go missing', {
  comps: [['M', fc(str(api('useMemo', fn([], 1, [log_('compute')]), P('d'))))]],
  steps: [render(h(C('M'), op(['d', 'ab']))), render(h(C('M'), op(['d', arr('a', 'b')]))), render(h(C('M'), op(['d', arr('a', 'c')]))), render(h(C('M'), op(['d', 7]))), render(h(C('M'), op(['d', arr(1)]))), render(h(C('M'), op(['d', o({ length: 1, 0: 1 })]))), render(h(C('M'), op(['d', arr(1)]))), render(h(C('M'), op(['d', U])))],
});
hk('useLayoutEffect: null dependencies run every time, missing ones after a list throw', {
  comps: [['L', fc('l', [do_(api('useLayoutEffect', fn([], U, [log_('layout')]), P('d')))])]],
  steps: [render(h(C('L'), op(['d', null]))), render(h(C('L'), op(['d', null]))), render(h(C('L'), op(['d', arr()]))), render(h(C('L'), op(['d', arr()]))), render(h(C('L'), op(['d', null])))],
});
hk('useImperativeHandle: string dependencies are concatenated with the ref', {
  comps: [['I', fc('i', [do_(api('useImperativeHandle', g('r'), fn([], 'handle', [log_('create')]), P('d')))])]],
  steps: [doo(gset('r', api('createRef'))), render(h(C('I'), op(['d', 'ab']))), logs(get(g('r'), 'current')), render(h(C('I'), op(['d', 'abc']))), render(h(C('I'), op(['d', 'abc'])))],
});
hk('useImperativeHandle: dependencies without concat', {
  comps: [['I', fc('i', [do_(api('useImperativeHandle', g('r'), fn([], 'handle', [log_('create')]), P('d')))])]],
  steps: [doo(gset('r', api('createRef'))), render(h(C('I'), op(['d', 5]))), render(h(C('I'), op(['d', o({})]))), render(h(C('I'), op(['d', true])))],
});

// compat: messages and comparisons as the dist build makes them
cp('props: a select whose defaultValue is a string, and one that has no indexOf', {
  steps: [render(h('select', op(['multiple', true], ['defaultValue', 'abc']), h('option', op(['value', 'b'])), h('option', op(['value', 'x'])), h('option', op(['value', ''])))), render(h('select', op(['multiple', true], ['defaultValue', 5]), h('option', op(['value', 'a'])))), render(h('select', op(['multiple', true], ['defaultValue', 5]), 'text'))],
});
cp('Children: map and forEach with a callback that is not a function', { steps: [
  logs(api('Children.map', arr('a'), U)), logs(api('Children.map', arr(), U)), logs(api('Children.forEach', 'x', 5)), logs(api('Children.map', 'x', o({}))), logs(api('Children.map', 'x', 'str')), logs(api('Children.map', 'x', null)), logs(api('Children.map', 'x', true)), logs(api('Children.forEach', true, false)), logs(api('Children.map', 'x', arr(1, 2))), logs(api('Children.map', 'x', sym('s'))), logs(api('Children.map', null, U)), logs(api('Children.map', U, 5)), logs(api('Children.map', 'x', num('NaN'))), logs(api('Children.map', 'x', num('-0'))), logs(api('Children.map', 'x', 1e21)), logs(api('Children.map', 'x', big('5'))), logs(api('Children.map', 'x', h('div', null))),
  logs(api('Children.map', 'x', 'y'.repeat(100))), logs(api('Children.map', 'x', 'y'.repeat(101))), logs(api('Children.map', 'x', 'a"b\n')),
] });
cp('findDOMNode: an element is a value whose nodeType is exactly 1', { steps: [logs(api('findDOMNode', o({ nodeType: '1' }))), logs(api('findDOMNode', o({ nodeType: 1 }))), logs(api('findDOMNode', o({ nodeType: true }))), logs(api('findDOMNode', o({ base: 0, nodeType: 1 })))] });
cp('props: the camel-case pattern matches image!S, as written, and not image', { steps: [logs(h('div', op(['image!SRendering', 'x'], ['imageRendering', 'y'], ['clipPath', 'c'], ['clipPathUnits', 'u'], ['glyphRef', 'g'], ['glyphOrientationVertical', 'v'], ['markerEnd', 'm'], ['markerHeight', 'h'], ['markerWidth', 'w'], ['markerUnits', 'mu'], ['textLength', 'tl'], ['textAnchor', 'ta'], ['xChannelSelector', 'xc'], ['xHeight', 'xh'], ['vAlphabetic', 'va'], ['vertAdvY', 'vy'], ['vectorEffect', 've'], ['unitsPerEm', 'upe'], ['x1', 1], ['fillOpacity', 0.5], ['strokeWidth', 2])))] });
cp('readContext: there is no component before the first render, and none between renders', { ctxs: [['c', { default: 1 }]], steps: [logs(api('readContext', ctx('c'))), render(h('p', null)), logs(api('readContext', ctx('c')))] });

// debug: messages of failed checks
dbg('prop types: a checker that is not a function is reported as the call that failed', {
  comps: [['P', fc('p', null, { propTypes: o({ a: 5, b: 'str', c: null }) })]],
  steps: [render(h(C('P'), op(['a', 1]))), render(h(C('P'), op(['a', 2])))],
});
dbg('prop types: messages that an empty object inherits are never logged', {
  comps: [['P', fc('p', null, { propTypes: o({ a: fn([], err('toString')), b: fn([], err('constructor')), c: fn([], err('real')), d: fn([], 'a string'), e: fn([], o({ message: 'obj' })), f: fn([], U, [throw_('thrown string')]) }) })]],
  steps: [render(h(C('P'), null))],
});
dbg('invalid element types: an unmounted vnode is not taken for a JSX literal', {
  steps: [
    doo(gset('v', h('span', op(['id', 'x'])))), render(h('div', null, h(g('v'), null))),
    render(h('div', null, g('v'))), render(h('div', null)), render(h('div', null, h(g('v'), null))),
  ],
});
dbg('serializeVNode: children that are functions, strings, arrays and vnodes', {
  comps: [['Comp', fc(null)]],
  steps: [
    render(h(C('Comp'), op(['ref', 'r1']), fn(['value'], null))), render(h(C('Comp'), op(['ref', 'r2']), fn([], null))), render(h(C('Comp'), op(['ref', 'r3']), fn(['a', 'b'], null), 'x')),
    render(h(C('Comp'), op(['ref', 'r4']), 'text')), render(h(C('Comp'), op(['ref', 'r5']), '')), render(h(C('Comp'), op(['ref', 'r6']), h('i', null))), render(h(C('Comp'), op(['ref', 'r7'], ['children', arr()]))), render(h(C('Comp'), op(['ref', 'r8']), 5)),
    render(h(C('Comp'), op(['ref', 'r9'], ['fn', fn(['a'], 1, [], { name: 'named' })], ['obj', o({ a: 1 })], ['arr', arr(1, 'b')], ['nul', null], ['und', U], ['num', num('-0')], ['bool', false], ['vnode', h('b', null)], ['big', big('12')]))),
  ],
});
dbc('propTypes on a lazy component that loads nothing', {
  promises: [{ n: 'mod' }],
  comps: [['L', expr(api('lazy', fn([], promise('mod'))))]],
  steps: [
    doo(psetx(C('L'), 'propTypes', o({ x: fn([], null) }))),
    render(h(val('Suspense'), op(['fallback', 'wait']), h(C('L'), op(['x', 1])))), resolve('mod'), flush, flush,
    render(h(val('Suspense'), op(['fallback', 'wait']), h(C('L'), op(['x', 2])))), dom(),
  ],
});
// jsx-runtime: the style-name cache is a plain object
jx('jsxAttr: style names that an empty object inherits', { steps: [
  logs(api('jsxAttr', 'style', o({ constructor: 'x', color: 'red' }))), logs(api('jsxAttr', 'style', o({ valueOf: 'v', hasOwnProperty: 'h', toLocaleString: 't', isPrototypeOf: true, propertyIsEnumerable: null, __defineGetter__: '', __lookupSetter__: big('1') }))),
  logs(api('jsxAttr', 'style', o({ toString: 1 }))), logs(api('jsxAttr', 'style', o({ color: 'red', constructor: 0 }))), logs(api('jsxAttr', 'style', o({ '-constructor': 1, '--toString': 2 }))),
] });

// core: paths the first cases did not reach
core('suspend: a component that suspended before it rendered bails out with no children to adopt', {
  promises: [{ n: 'p' }],
  comps: [['S', cls({ shouldComponentUpdate: m(false), render: m('ok', [if_(not(g('ready')), [throw_(promise('p'))])]) })],
    ['B', cls({ componentDidCatch: m(U, [do_(setState(o({ n: add(or(S('n'), 0), 1) })))], { ps: ['e'] }), render: m(cond(gt(S('n'), 1), 'gave up', h(C('S'), op(['n', S('n')])))) }, { ctor: [pset(self, 'state', o({}))] })]],
  steps: [render(h(C('B'), null)), flush, flush, flush, logs('end')],
});
core('setState: a callback runs although shouldComponentUpdate bails out', {
  comps: [['K', cls({ shouldComponentUpdate: m(false), render: m(str(S('n'))) }, { ctor: [pset(self, 'state', o({ n: 0 })), keep('k')] })]],
  steps: [render(h(C('K'), null)), doo(mcall(g('k'), 'setState', o({ n: 1 }), fn([], U, [log_(get(self, 'state'), 'callback state')]))), flush, logs(get(g('k'), 'state')), dom()],
});
core('lifecycle: componentDidUpdate and render that are no longer functions', {
  comps: [['K', cls({ componentDidUpdate: m(), render: m('k', [if_(TP('drop'), [pset(self, 'componentDidUpdate', null)])]) })],
    ['R', cls({ render: m('r') }, { ctor: [pset(self, 'render', null)] })], ['R2', cls({ render: m('r2') }, { ctor: [pset(self, 'render', 5)] })]],
  steps: [render(h(C('K'), null)), render(h(C('K'), op(['drop', true]))), render(h(C('R'), null)), render(h(C('R2'), null))],
});
core('setState and forceUpdate: callbacks that are not functions fail at commit', {
  comps: [counter('K')],
  steps: [render(h(C('K'), null)), doo(mcall(g('K'), 'forceUpdate', 'not a function')), flush, doo(mcall(g('K'), 'setState', o({ n: 1 }), 5)), flush, doo(mcall(g('K'), 'setState', o({ n: 2 }), 0)), flush, dom()],
});
core('hydrate: a component that throws into an empty container', {
  promises: [{ n: 'p' }],
  dom: [['root', ['div', null]], ['two', ['div', null]]],
  comps: [['Boom', boom('hydration failed')], ['Susp', fc('s', [throw_(promise('p'))])]],
  steps: [hydrate(h(C('Boom'), null)), hydrate(h(C('Susp'), null), 'two'), dom('root'), dom('two')],
});
core('hydrate: an error removes the server nodes and the boundary renders again', {
  dom: [['root', ['div', [['id', 'root']], ['p', null, 'server'], ['i', null, 'more']]]],
  comps: [['Bad', fc(h('p', null, 'client'), [if_(not(g('ok')), [throw_(err('no'))])])],
    ['B', cls({ componentDidCatch: m(U, [do_(gset('ok', true)), do_(setState(o({ e: 1 })))], { ps: ['e'] }), render: m(h(C('Bad'), null)) }, { ctor: [pset(self, 'state', o({}))] })]],
  steps: [hydrate(h(C('B'), null)), dom(), flush, dom()],
});
core('render: replaceNode with a component that suspends', {
  dom: [['root', ['div', [['id', 'root']], ['p', null, 'old'], ['b', null, 'keep']]]],
  promises: [{ n: 'p' }],
  comps: [['S', fc(h('p', null, 'new'), [if_(not(g('ready')), [throw_(promise('p'))])])],
    ['B', cls({ componentDidCatch: m(U, undefined, { ps: ['e'] }), render: m(h(C('S'), null)) }, { ctor: [keep('b')] })]],
  steps: [render(h(C('B'), null), 'root', node('root', 0)), dom(), vdump(get(container('root'), '__k')), doo(gset('ready', true)), doo(mcall(g('b'), 'forceUpdate')), flush, dom()],
});
core('hydrate: a suspended component is rendered again from its server node, past comments', {
  dom: [['root', ['div', [['id', 'root']], { '#comment': 'a' }, { '#comment': 'b' }, ['p', null, 'server'], ['u', null]]]],
  promises: [{ n: 'p' }],
  comps: [['S', cls({ render: m(h('p', null, 'server'), [if_(not(g('ready')), [throw_(promise('p'))])]) }, { ctor: [keep('s')] })],
    ['B', cls({ componentDidCatch: m(U, undefined, { ps: ['e'] }), render: m(arr(h(C('S'), null), h('u', null))) })]],
  steps: [hydrate(h(C('B'), null)), vdump(get(g('s'), '__v')), doo(gset('ready', true)), doo(mcall(g('s'), 'forceUpdate')), flush, dom(), vdump(get(g('s'), '__v'))],
});
core('hydrate: an element without child nodes, and children the server did not send', {
  dom: [['root', ['div', [['id', 'root']], ['ul', null], ['p', null]]]],
  comps: [['Nothing', fc(null)]],
  steps: [hydrate(arr(h('ul', null, h(C('Nothing'), null), h('li', null, 'a')), h('p', null))), dom()],
});
core('context: a legacy context entry under a context id is used as its provider', {
  ctxs: [['c', { default: 'default' }]],
  comps: [['Legacy', cls({ getChildContext: m(o({ __cC0: o({ props: o({ value: 'from legacy' }), sub: fn(['c'], U, [log_(typeOf(v('c')), 'sub called with')]) }) })), render: m(arr(h(C('Kid'), null), h(consumer('c'), null, fn(['x'], v('x'))))) })],
    ['Kid', cls({ render: m(cat('kid:', str(get(self, 'context')))) }, { statics: { contextType: 'c' } })],
    ['Broken', cls({ getChildContext: m(o({ __cC0: o({ props: o({ value: 1 }) }) })), render: m(h(C('Kid'), null)) })]],
  steps: [render(h(C('Legacy'), null)), render(h(C('Broken'), null))],
});
core('context: a class consumer keeps its own componentWillUnmount, and a provider after its unmount', {
  ctxs: [['c', { default: 'd' }]],
  comps: [['K', cls({ componentWillUnmount: m(), render: m(str(get(self, 'context'))) }, { statics: { contextType: 'c' }, ctor: [keep('k')] })],
    ['Peek', cls({ render: m(null, [do_(gset('prov', get(get(self, 'context'), '__cC0')))]) })]],
  steps: [
    render(h(ctx('c'), op(['value', 'v']), h(C('K'), null), h(C('Peek'), null))), logs(typeOf(get(g('prov'), 'sub'))),
    doo(mcall(g('prov'), 'sub', g('k'))), render(h(ctx('c'), op(['value', 'w']), h(C('K'), null), h(C('Peek'), null))), flush,
    render(null), doo(mcall(g('prov'), 'shouldComponentUpdate', o({ value: 'x' }))), doo(mcall(g('prov'), 'sub', g('k'))), doo(mcall(g('prov'), 'shouldComponentUpdate', o({ value: 'w' }))),
  ],
});
core('errors: getDerivedStateFromError on a function component', {
  comps: [['Boom', boom('inner')], ['F', fc(cond(get(get(self, 'state'), 'failed'), 'function boundary', h(C('Boom'), null)))]],
  steps: [doo(psetx(C('F'), 'getDerivedStateFromError', fn(['e'], o({ failed: get(v('e'), 'message') })))), render(h(C('F'), null)), flush, dom()],
});
core('options: a catchError that swallows, and none at all', {
  comps: [['Boom', boom('x')], ['K', cls({ componentDidMount: m(U, [throw_(err('mount'))]), render: m('k') })]],
  steps: [
    doo(gset('old', api('getOption', 'catchError'))), doo(api('setOption', 'catchError', fn(['e', 'vn', 'old', 'info'], U, [log_(v('e'), 'swallowed'), log_(v('old'), 'old vnode'), log_(v('info'), 'info')]))),
    render(h('div', null, h(C('Boom'), null), 'after')), dom(), render(h(C('K'), null)),
    doo(api('setOption', 'catchError', U)), render(h('div', null, h(C('Boom'), null))), render(h('p', null, 'still works')),
  ],
});
core('options: commit and root receive the tree, and a root that throws stops the render', {
  comps: [['K', cls({ componentDidMount: m(), render: m('k') })]],
  steps: [
    doo(api('setOption', 'commit', fn(['root', 'queue'], U, [log_(get(v('root'), 'type'), 'commit root'), log_(v('queue'), 'queue')]))),
    doo(api('setOption', 'root', fn(['vn', 'parent'], U, [log_(v('vn'), 'root vnode'), log_(v('parent'), 'parent'), if_(eq(v('vn'), 'stop'), [throw_(err('stopped'))])]))),
    render(h(C('K'), null)), render('stop'), dom(),
  ],
});
core('fragments: a component returning a keyless fragment of a used vnode and of plain objects', {
  comps: [['F', fc(h(frag, null, P('kid')))], ['Keyed', fc(h(frag, op(['key', 'k']), P('kid')))]],
  steps: [
    doo(gset('used', h('i', null, 'used'))), render(h('div', null, g('used'))), doo(gset('obj', o({ a: 1 }))),
    render(h('div', null, h(C('F'), op(['kid', g('used')])), h(C('F'), op(['kid', g('obj')])), h(C('F'), op(['kid', arr('x', g('obj'), arr(g('used')))])))), logs(g('obj')), logs(has(g('obj'), '__')), dom(),
    render(h('div', null, h(C('Keyed'), op(['kid', g('obj')])))), logs(has(g('obj'), '__')), logs(get(g('obj'), '__b')), logs(get(g('obj'), '__i')), logs(get(g('obj'), '__u')),
  ],
});
core('render: into a document fragment, which has no namespace', {
  dom: [['root', ['div', null, ['template', null]]]],
  steps: [doo(gset('frag', get(node('root', 0), 'content'))), logs(get(g('frag'), 'namespaceURI')), doo(api('render', h('p', null, 'in fragment', h('svg', null, h('g', null))), g('frag'))), dom(), doo(api('render', null, g('frag'))), dom()],
});
core('children: a vnode with a ref used twice', {
  steps: [
    doo(gset('f', fn(['el'], U, [log_(v('el'), 'ref')]))), doo(gset('r', h('i', op(['ref', g('f')])))), doo(gset('n', h('b', op(['ref', null])))),
    render(h('div', null, g('r'), g('n'))), render(h('div', null, g('r'), g('n'), g('r'))), render(h('div', null, g('n'))),
  ],
});
core('isValidElement: other values', {
  comps: [['K', cls({ render: m('k') }, { ctor: [keep('k')] })]],
  steps: [
    show(api('isValidElement', true)), show(api('isValidElement', false)), show(api('isValidElement', sym('s'))), show(api('isValidElement', big('1'))), show(api('isValidElement', num('NaN'))),
    render(h(C('K'), null)), show(api('isValidElement', g('k'))), show(api('isValidElement', container('root'))), show(api('isValidElement', C('K'))), show(api('isValidElement', api('createRef'))),
    show(api('isValidElement', get(container('root'), '__k'))), show(api('isValidElement', '')), show(api('isValidElement', 0)),
  ],
});
core('props: names with astral characters', { steps: [
  render(h('div', op(['a😀b-c', false], ['😀', 'x'], ['o😀n', 'y'], ['data😀', false]))),
  render(h('div', op(['a😀b-c', true]))),
] });
core('events: the listeners object, and a handler that is gone when the event arrives', {
  steps: [
    render(h('div', op(['onClick', say('outer')]), h('button', op(['onClick', say('inner')], ['onClickCapture', say('capture')]), 'b'))),
    logs(get(node('root', 0), 'l')), logs(has(get(node('root', 0, 0), 'l'), 'clicktrue')), logs(has(get(node('root', 0, 0), 'l'), 'keydownfalse')),
    doo(psetx(get(node('root', 0), 'l'), 'clickfalse', U)), dispatch(node('root', 0, 0), 'click'), dispatch(node('root', 0), 'click'),
    doo(psetx(node('root', 0, 0), 'l', null)), dispatch(node('root', 0, 0), 'click'),
  ],
});
core('context: Consumer, Provider and toChildArray results as values', {
  ctxs: [['c', { default: 1 }]],
  steps: [
    logs(get(consumer('c'), 'name')), logs(get(ctx('c'), 'name')), logs(typeOf(ctx('c'))), logs(get(consumer('c'), 'displayName')), logs(get(get(ctx('c'), 'Consumer'), 'defaultProps')),
    logs(api('toChildArray', arr(arr(arr()), arr(null, arr(false, 'x'))))), logs(len(api('toChildArray', h('i', null)))),
  ],
});
core('children: a DOM node is not a vnode', {
  dom: [['root', ['div', null]], ['other', ['p', null, 'x']]],
  steps: [render(h('div', null, container('other'), 'text')), dom(), logs(get(container('other'), '__b')), render(h('div', null, 'text', container('other'))), dom(), render(h('div', null, container('other'))), dom('root'), dom('other')],
});

// hooks: components with lifecycle methods of their own, state that is pending while the component renders
hk('hooks: state updates pass through a component\'s own shouldComponentUpdate and componentWillUpdate', {
  comps: [['K', cls({
    shouldComponentUpdate: m(not(get(v('p'), 'frozen')), undefined, { ps: ['p', 's', 'c'] }),
    componentWillUpdate: m(undefined, undefined, { ps: ['p', 's', 'c'] }),
    render: m(str(get(v('s'), 0)), [let_('s', api('useState', 0)), do_(gset('set', get(v('s'), 1)))]),
  }, { ctor: [keep('k')] })]],
  steps: [
    render(h(C('K'), null)), doo(call(g('set'), 1)), flush, doo(call(g('set'), 1)), flush,
    render(h(C('K'), op(['frozen', true]))), doo(call(g('set'), 2)), flush, dom(), doo(mcall(g('k'), 'forceUpdate')), flush, dom(),
    doo(call(g('set'), 3)), doo(mcall(g('k'), 'forceUpdate')), flush, dom(),
  ],
});
hk('useState: a setter called during render before its hook returns the pending state', {
  comps: [['F', fc(str(get(v('s'), 0)), [if_(and(g('set'), not(g('done'))), [do_(gset('done', true)), do_(call(g('set'), 'pending'))]), let_('s', api('useState', 'initial')), log_(get(v('s'), 0), 'state'), do_(gset('set', get(v('s'), 1)))])]],
  steps: [render(h(C('F'), null)), render(h(C('F'), null)), flush, dom()],
});
hk('hooks: a shouldComponentUpdate assigned on every render replaces the one hooks installed', {
  comps: [['F', fc(str(get(v('s'), 0)), [pset(self, 'shouldComponentUpdate', fn(['p'], true, [log_('own shouldComponentUpdate')])), let_('s', api('useState', 0)), log_(get(v('s'), 0), 'state'), do_(gset('set', get(v('s'), 1)))])]],
  steps: [render(h(C('F'), null)), doo(call(g('set'), 1)), flush, doo(call(g('set'), 2)), flush, render(h(C('F'), null)), dom()],
});
hk('useReducer: an init function, a reducer that is not a function, and dispatch after unmount', {
  comps: [['R', fc(str(get(v('r'), 0)), [let_('r', api('useReducer', P('reducer'), 5, fn(['x'], mul(v('x'), 2)))), do_(gset('dispatch', get(v('r'), 1)))])]],
  steps: [render(h(C('R'), op(['reducer', fn(['s', 'a'], add(v('s'), v('a')))]))), doo(call(g('dispatch'), 1)), flush, render(h(C('R'), op(['reducer', 'not a function']))), doo(call(g('dispatch'), 1)), render(null), doo(call(g('dispatch'), 1))],
});
hk('useContext: the same context twice subscribes once, and a provider that appears later is not seen', {
  ctxs: [['c', { default: 'default' }]],
  comps: [['U', fc(cat(str(api('useContext', ctx('c'))), '/', str(api('useContext', ctx('c')))))], ['Gate', cls({ shouldComponentUpdate: m(false), render: m(h(C('U'), null)) })]],
  spy: ['hook'],
  steps: [render(h(ctx('c'), op(['value', 'a']), h(C('Gate'), null))), render(h(ctx('c'), op(['value', 'b']), h(C('Gate'), null))), flush, render(h(C('U'), null))],
});
// compat
cp('PureComponent and memo: a prop that goes away is a change', {
  comps: [['P', cls({ render: m(str(TP('a'))) }, { extends: 'PureComponent' })], ['Inner', fc(str(P('a')))], ['M', expr(api('memo', C('Inner')))]],
  steps: [render(h('div', null, h(C('P'), op(['a', U], ['b', 1])), h(C('M'), op(['a', U], ['b', 1])))), render(h('div', null, h(C('P'), op(['a', U])), h(C('M'), op(['a', U])))), render(h('div', null, h(C('P'), op(['a', U])), h(C('M'), op(['a', U]))))],
});
cp('cloneElement: one argument, and values that are not elements', {
  steps: [doo(gset('a', h('div', op(['id', 'i'], ['key', 'k']), 'kid'))), logs(api('compat.cloneElement', g('a'))), logs(api('compat.cloneElement', g('a'), op(['id', 'j']), 'x', 'y')), logs(api('compat.cloneElement', 'text')), logs(api('compat.cloneElement', null)), logs(api('compat.cloneElement', o({ type: 'div' }), op(['id', 'j']))), logs(api('compat.cloneElement'))],
});
cp('instances: isReactComponent and the methods compat aliases', {
  comps: [['K', cls({ render: m('k') }, { ctor: [keep('k')] })], ['F', fc('f', [do_(gset('f', self))])], ['P', cls({ render: m('p') }, { extends: 'PureComponent', ctor: [keep('p')] })]],
  steps: [
    render(h('div', null, h(C('K'), null), h(C('F'), null), h(C('P'), null))), logs(get(g('k'), 'isReactComponent')), logs(eq(get(g('k'), 'isReactComponent'), get(g('f'), 'isReactComponent'))), logs(has(g('p'), 'isReactComponent')),
    logs(get(g('k'), 'componentWillMount')), logs(has(g('k'), 'isPureReactComponent')), logs(has(g('p'), 'isPureReactComponent')),
  ],
});
cp('useSyncExternalStore: a store that changes between the render and the effects', {
  comps: [['S', fc(str(v('v')), [let_('v', api('useSyncExternalStore', g('subscribe'), g('getSnapshot'))), log_(v('v'), 'rendered with'), if_(eq(g('value'), 1), [do_(gset('value', 2))])])],
    ['L', fc(str(v('v')), [let_('v', api('useSyncExternalStore', g('subscribe'), g('getSnapshot2'))), log_(v('v'), 'L rendered with'), do_(api('useLayoutEffect', fn([], U, [if_(eq(g('value2'), 'a'), [do_(gset('value2', 'b'))])]), arr()))])]],
  steps: [
    doo(gset('value', 1)), doo(gset('value2', 'a')),
    doo(gset('subscribe', fn(['cb'], fn([], U, [log_('unsubscribed')]), [log_('subscribed')]))),
    doo(gset('getSnapshot', fn([], g('value')))), doo(gset('getSnapshot2', fn([], g('value2')))),
    render(h('div', null, h(C('S'), null), h(C('L'), null))), flush, run, dom(),
  ],
});
cp('props: a select sets selected on options whose props have a class', {
  steps: [render(h('select', op(['value', arr('b')], ['multiple', true]), h('option', op(['class', 'x'], ['value', 'a'])), h('option', op(['className', 'y'], ['value', 'b'])))), dom()],
});
cp('errors: null and promises thrown from componentDidMount', {
  promises: [{ n: 'p' }],
  comps: [['N', cls({ componentDidMount: m(U, [throw_(null)]), render: m('n') })], ['Empty', cls({ componentDidMount: m(U, [throw_(promise('p'))]), render: m(null) })],
    ['Dom', cls({ componentDidMount: m(U, [if_(not(g('once')), [do_(gset('once', true)), throw_(promise('p'))])]), render: m(h('b', null, 'dom')) })]],
  dom: [['root', ['div', null]], ['two', ['div', null]], ['three', ['div', null]]],
  steps: [render(h(C('N'), null)), render(Sus('fb', h(C('Empty'), null)), 'two'), render(Sus('fb', h(C('Dom'), null)), 'three'), dom('three'), resolve('p'), flush, flush, dom('three')],
});
cp('Suspense: a thrown promise without a boundary, and a class whose constructor throws one', {
  promises: [{ n: 'p' }],
  comps: [['S', suspender('p', 'S')], ['Ctor', cls({ render: m('never') }, { ctor: [throw_(promise('p'))] })],
    ['B', cls({ componentDidCatch: m(U, [log_(typeOf(get(v('e'), 'then')), 'boundary got then'), do_(setState(o({ e: 1 })))], { ps: ['e'] }), render: m(cond(S('e'), 'recovered', h(C('S'), null))) }, { ctor: [pset(self, 'state', o({}))] })]],
  dom: [['root', ['div', null]], ['two', ['div', null]], ['three', ['div', null]]],
  steps: [render(h(C('S'), null)), render(h(C('B'), null), 'two'), flush, render(Sus('fb', h(C('Ctor'), null)), 'three'), dom('three')],
});
cp('Suspense: unmounted while its hydration is suspended', {
  dom: [['root', ['div', [['id', 'root']], ['p', null, 'server text'], ['i', null, 'tail']]]],
  promises: [{ n: 'p' }],
  comps: [['S', fc(h('p', null, 'server text'), [if_(not(g('ready_p')), [throw_(promise('p'))])])]],
  spy: ['unmount'],
  steps: [hydrate(arr(Sus('fb', h(C('S'), null)), h('i', null, 'tail'))), dom(), render(arr(h('i', null, 'tail'))), dom(), doo(gset('ready_p', true)), resolve('p'), flush, flush],
});
cp('SuspenseList: a list that renders again, children given twice, and odd revealOrders', {
  promises: [{ n: 'a' }, { n: 'b' }],
  comps: [['A', suspender('a', 'A')], ['B', suspender('b', 'B')],
    ['App', cls({ render: m(h(val('SuspenseList'), op(['revealOrder', S('order')]), Sus('fa', h(C('A'), null)), 'text', 'text', Sus('fb', h(C('B'), null)))) }, { ctor: [pset(self, 'state', o({ order: arr('b') })), keep('app')] })]],
  steps: [
    render(h(C('App'), null)), dom(), doo(gset('ready_a', true)), resolve('a'), flush, flush, dom(),
    doo(mcall(g('app'), 'setState', o({ order: true }))), flush, doo(gset('ready_b', true)), resolve('b'), flush, flush, flush, dom(),
    doo(mcall(g('app'), 'setState', o({ order: '' }))), flush, dom(),
  ],
});
cp('SuspenseList: a list inside a list', {
  promises: [{ n: 'a' }, { n: 'b' }, { n: 'c' }],
  comps: [['A', suspender('a', 'A')], ['B', suspender('b', 'B')], ['Cc', suspender('c', 'C')]],
  steps: [
    render(h(val('SuspenseList'), op(['revealOrder', 'forwards']), Sus('fa', h(C('A'), null)), h(val('SuspenseList'), op(['revealOrder', 'backwards']), Sus('fb', h(C('B'), null)), Sus('fc', h(C('Cc'), null))))), dom(),
    doo(gset('ready_b', true)), resolve('b'), flush, flush, dom(), doo(gset('ready_c', true)), resolve('c'), flush, flush, dom(), doo(gset('ready_a', true)), resolve('a'), flush, flush, flush, dom(),
  ],
});
cp('SuspenseList: a child that suspends after the list mounted has no entry left in the list', {
  // componentDidMount resolves and deletes the entry of every child that did not suspend while the list rendered
  promises: [{ n: 'a' }],
  comps: [['A', cls({ render: m('A', [if_(g('suspend'), [throw_(promise('a'))])]) }, { ctor: [keep('a')] })]],
  steps: [
    render(h(val('SuspenseList'), op(['revealOrder', 'forwards']), Sus('fa', h(C('A'), null)))), doo(gset('suspend', true)), doo(mcall(g('a'), 'forceUpdate')), flush, dom(),
  ],
});
// debug
dbg('improper nesting found through components, and against the container after a re-render', {
  dom: [['root', ['div', null]], ['two', ['section', null]]],
  comps: [['Block', fc(h('div', null, 'block'))], ['Cell', cls({ render: m(h('td', null, str(S('n')))) }, { ctor: [pset(self, 'state', o({ n: 0 })), keep('cell')] })]],
  steps: [render(h('p', null, h(C('Block'), null), h('span', null, h(C('Block'), null)))), render(h(C('Cell'), null), 'two'), doo(mcall(g('cell'), 'setState', o({ n: 1 }))), flush],
});
dbg('errors: null thrown from componentDidMount, and render without a parent', {
  comps: [['N', cls({ componentDidMount: m(U, [throw_(null)]), render: m('n') })]],
  steps: [render(h(C('N'), null)), doo(api('render', null, null)), doo(api('render', U, U)), doo(api('render', h('p', null), null))],
});
dbg('serializeVNode: a prop without toString', {
  steps: [render(h('div', op(['ref', 'bad'], ['a', o({ toString: null })], ['b', o({ toString: 0, x: 1 })])))],
});
dbg('hydration mismatch after a matching sibling', {
  dom: [['root', ['div', [['id', 'root']], ['div', null, ['b', null, 'x'], ['i', null, 'y'], 'text']]]],
  steps: [hydrate(h('div', null, h('b', null, 'x'), h('u', null, 'y')))],
});
dbc('serializeVNode: props that compat gave a class alias', {
  steps: [render(h('div', op(['ref', 5], ['class', 'a'], ['title', 't']))), render(h('div', op(['onClick', 'str'], ['class', 'c']))), render(h('div', op(['onInput', 5], ['className', 'b'], ['class', 'c']), 'kid'))],
});
// test-utils
tu('act: a callback that returns a thenable that is not a promise', {
  comps: [counterHook],
  steps: [
    doo(gset('thenable', o({ then: fn(['ok', 'fail'], 'then result', [log_('then called'), do_(gset('settle', v('ok')))]) }))),
    logs(api('act', fn([], g('thenable'), [do_(api('render', h(C('Counter'), null), container('root')))]))), logs('before settle'), doo(call(g('settle'), 'value')), logs('settled'), logs(typeOf(api('getOption', 'debounceRendering'))),
  ],
});
tu('act: a nested call whose callback is asynchronous', {
  comps: [counterHook],
  promises: [{ n: 'inner' }, { n: 'bad' }],
  steps: [
    doo(api('act', fn([], U, [do_(api('render', h(C('Counter'), null), container('root'))), do_(gset('innerResult', api('act', fn([], promise('inner'), [do_(call(g('set'), 7))])))), log_('outer callback done')]))),
    logs('outer act done'), resolve('inner'), flush, logs('inner settled'),
    doo(api('act', fn([], U, [do_(gset('badResult', api('act', fn([], promise('bad'))))), do_(mcall(g('badResult'), 'then', fn([], U, [log_('fulfilled')]), fn(['e'], U, [log_(v('e'), 'inner rejected')])))]))), reject('bad', err('inner failure')), flush,
    doo(api('act', fn([], U, [do_(call(g('set'), 9))]))), dom(),
  ],
});
tu('act: an effect that throws while act flushes', {
  comps: [['E', fc('e', [do_(api('useEffect', fn([], U, [throw_(err('effect failed'))]), arr()))])]],
  steps: [doo(api('act', fn([], U, [do_(api('render', h(C('E'), null), container('root')))]))), logs('after'), logs(typeOf(api('getOption', 'debounceRendering'))), logs(typeOf(api('getOption', 'requestAnimationFrame')))],
});
// devtools: the hook is attached with preact's own options and exports
dvt('attachPreact receives preact\'s options, Fragment and Component', { devtoolsHook: true, steps: [logs(api('devtoolsAttached'))] });
dvt('devtoolsAttached without a hook', { steps: [logs(api('devtoolsAttached'))] });
dbg('the devtools hook receives preact\'s options, Fragment and Component', { devtoolsHook: true, steps: [logs(api('devtoolsAttached'))] });
// core: seeded sequences of child lists (moves, insertions and removals of keyed elements, components and fragments,
// with unkeyed children, text and holes between them)
{
  let seed = 20261120;
  const rnd = n => { seed = (Math.imul(seed, 1103515245) + 12345) >>> 0; return (seed >>> 8) % n; };
  const kid = (k, kind) => {
    switch (kind) {
      case 0: case 1: case 2: return h('li', op(['key', k]), k);
      case 3: return h(C('Item'), op(['key', k], ['id', k]));
      case 4: return h(frag, op(['key', k]), h('i', null, k), h('b', null, k));
      case 5: return h('u', null, k);
      case 6: return null;
      case 7: return k;
      default: return h(C('Fn'), op(['key', k], ['id', k]));
    }
  };
  for (let c = 1; c <= 10; c++) {
    const kinds = {};
    const steps = [];
    for (let s = 0; s < 6; s++) {
      const left = 'abcdefgh'.split('');
      const kids = [];
      for (let n = rnd(8); n > 0 && left.length; n--) {
        const k = left.splice(rnd(left.length), 1)[0];
        // a key mostly keeps its kind of child; in the later cases it sometimes changes it
        if (kinds[k] === undefined || (c > 6 && rnd(5) === 0)) kinds[k] = rnd(9);
        kids.push(kid(k, kinds[k]));
      }
      steps.push(render(h('ul', null, kids)));
    }
    core('keys: seeded sequence ' + c, {
      comps: [['Item', cls({ componentDidMount: m(), componentWillUnmount: m(), render: m(h('li', null, TP('id'))) })], ['Fn', fc(cond(eq(P('id'), 'a'), null, arr(P('id'), h('s', null))))]],
      steps: steps.concat([dom()]),
    });
  }
}

// core: seeded sequences of props on one element (properties, attributes, styles, handlers, form values and
// innerHTML appearing, changing kind and going away)
{
  let seed = 4810;
  const rnd = n => { seed = (Math.imul(seed, 1103515245) + 12345) >>> 0; return (seed >>> 8) % n; };
  const pick = list => list[rnd(list.length)];
  const scalars = ['a', 'b', '', 0, 1, num('-1.5'), num('NaN'), true, false, null, U];
  const pools = {
    id: scalars, className: scalars, class: ['x', 'y z', null, U, false], title: scalars, hidden: scalars, tabIndex: [0, 3, '2', null, U, 'x', false],
    value: ['v', 'w', '', 0, 5, 0.5, null, U, true, false, num('NaN')], checked: [true, false, null, U, 'yes', 0],
    defaultValue: ['d', '', null, U, 7], defaultChecked: [true, false, U], type: ['text', 'checkbox', U, null, 'range'], size: [0, 3, null, U, 'x'],
    style: ['color: red', 'color: blue; margin: 1px', '', null, U, o({ color: 'red', width: 5 }), o({ '--x': 1, opacity: 0.5, width: null }), o({ zIndex: 2, color: '' }), o({ lineHeight: 1, flexGrow: 0, top: 0 })],
    onClick: [g('h1'), g('h2'), null, U, false], onInputCapture: [g('h1'), g('h2'), null, U], onGotPointerCapture: [g('h1'), null, U],
    'data-x': scalars, 'aria-label': scalars, href: ['#a', '', null, U, false], download: [true, 'file', '', false, null], role: ['button', null, U, false],
    width: [10, '20', null, U, 0], height: [10, null, U], list: ['l', null, U], form: ['f', U], draggable: [true, false, 'true', null, U], spellcheck: [true, false, null, U],
    popover: [true, false, 'auto', '', null, U, 1], contentEditable: ['true', 'false', true, null, U], unknownProp: scalars, max: [10, '5', null, U],
    dangerouslySetInnerHTML: [o({ __html: '<b>x</b>' }), o({ __html: '<i>y</i>' }), o({ __html: '' }), null, U, o({})],
    children: ['kid', U, null, 5],
  };
  const names = Object.keys(pools);
  const tags = ['div', 'input', 'input', 'a', 'progress', 'textarea', 'select', 'svg', 'option', 'button', 'my-element', 'img'];
  for (let c = 1; c <= 12; c++) {
    const tag = tags[c - 1];
    const steps = [doo(gset('h1', fn(['e'], U, [log_('h1')], { name: 'h1' }))), doo(gset('h2', fn(['e'], U, [log_('h2')], { name: 'h2' })))];
    for (let s = 0; s < 7; s++) {
      const pairs = [];
      const used = new Set();
      for (let n = rnd(9); n > 0; n--) {
        const name = pick(names);
        if (used.has(name)) continue;
        used.add(name);
        pairs.push([name, pick(pools[name])]);
      }
      // children and innerHTML together make preact drop the children; keep at most one of them
      if (used.has('children') && used.has('dangerouslySetInnerHTML')) pairs.splice(pairs.findIndex(p => p[0] === 'children'), 1);
      steps.push(render(h(tag, op(...pairs))));
    }
    steps.push(dom(), dispatch(node('root', 0), 'click'), dispatch(node('root', 0), 'input'));
    core('props: seeded sequence ' + c + ' on <' + tag + '>', { steps });
  }
}
// compat: seeded sets of props through the vnode hook's normalisation (event names, value and defaultValue,
// download and translate, camel-case SVG names, class and className, select values), rendered and updated
{
  let seed = 9029;
  const rnd = n => { seed = (Math.imul(seed, 1103515245) + 12345) >>> 0; return (seed >>> 8) % n; };
  const pick = list => list[rnd(list.length)];
  const handlers = [g('h1'), g('h2'), null, U];
  const scalars = ['a', 'b', '', 0, 1, true, false, null, U];
  const pools = {
    onChange: handlers, onDoubleClick: handlers, onFocus: handlers, onBlur: handlers, onInput: handlers, oninput: handlers, onAnimationEnd: handlers,
    onTransitionEnd: handlers, onTouchStart: handlers, onBeforeInput: handlers, onCompositionEnd: handlers, onClick: handlers, onChangeCapture: handlers,
    value: ['v', '', 0, null, U, arr('a'), arr('b', 'c'), arr()], defaultValue: ['d', '', null, U, 'b', arr('a', 'c')], download: [true, false, 'file', '', null, U],
    translate: ['no', 'yes', true, false, null, U], Translate: ['no', 'yes'], class: ['x', '', null, U, false, 0], className: ['y', '', null, U, false],
    strokeWidth: [2, '3', null, U], fillOpacity: [0.5, null], clipPath: ['url(#c)', U], clipPathUnits: ['userSpaceOnUse', U], textAnchor: ['middle', null], xHeight: [1, U],
    'aria-label': scalars, title: scalars, type: ['checkbox', 'file', 'radio', 'range', 'text', U, null, 5], multiple: [true, false, U, 1, ''],
    children: ['kid', U, null, arr(h('option', op(['value', 'a']), 'A'), h('option', op(['value', 'b'], ['class', 'o']), 'B'), h('option', op(['value', 'c']))), h('option', op(['value', 'a']))],
  };
  const names = Object.keys(pools);
  const tags = ['input', 'textarea', 'select', 'select', 'div', 'svg', 'my-el', 'noscript', 'input', 'select'];
  for (let c = 1; c <= 10; c++) {
    const tag = tags[c - 1];
    const steps = [doo(gset('h1', fn(['e'], U, [log_('h1')], { name: 'h1' }))), doo(gset('h2', fn(['e'], U, [log_('h2')], { name: 'h2' })))];
    for (let s = 0; s < 6; s++) {
      const pairs = [];
      const used = new Set();
      for (let n = 1 + rnd(8); n > 0; n--) {
        const name = pick(names);
        if (used.has(name)) continue;
        used.add(name);
        pairs.push([name, pick(pools[name])]);
      }
      steps.push(doo(gset('v', h(tag, op(...pairs)))), logs(g('v')), logs(get(get(g('v'), 'props'), 'className')), render(g('v')));
    }
    steps.push(dom(), dispatch(node('root', 0), 'input'), dispatch(node('root', 0), 'focusin'), dispatch(node('root', 0), 'dblclick'));
    cp('props: seeded sequence ' + c + ' on <' + tag + '>', { steps });
  }
}
// core: seeded component trees. Every node is one class that renders a div or a fragment with its id, its state
// and its children (keyed by id), or nothing while its state is 'gone'; between renders of a new random forest
// over the same ids, random nodes get setState or forceUpdate (several before one flush, unmounted ones too).
{
  let seed = 271828;
  const rnd = n => { seed = (Math.imul(seed, 1103515245) + 12345) >>> 0; return (seed >>> 8) % n; };
  const kidOf = k => h(C('T'), op(['key', get(v('k'), 'id')], ['id', get(v('k'), 'id')], ['frag', get(v('k'), 'frag')], ['kids', get(v('k'), 'kids')]));
  const label = cat(TP('id'), ':', str(S('n')));
  const kidsOf = map(TP('kids'), fn(['k'], kidOf()));
  const T = cls({
    componentDidMount: m(U, [log_(cat('mounted ', TP('id')))]),
    componentDidUpdate: m(U, [log_(cat('updated ', TP('id')))]),
    componentWillUnmount: m(U, [log_(cat('unmounting ', TP('id')))]),
    shouldComponentUpdate: m(not(eq(get(v('s'), 'n'), 'skip')), undefined, { ps: ['p', 's'] }),
    render: m(cond(eq(S('n'), 'gone'), null, cond(TP('frag'), h(frag, null, label, kidsOf), h('div', null, label, kidsOf))), [log_(cat('render ', TP('id')))]),
  }, { quiet: true, ctor: [pset(self, 'state', o({ n: 0 })), pset(g('inst'), TP('id'), self)] });
  const mk = (pool, depth) => {
    const id = pool.splice(rnd(pool.length), 1)[0];
    const node = { id, frag: rnd(3) === 0, kids: [] };
    if (depth < 2) for (let n = rnd(3); n > 0 && pool.length; n--) node.kids.push(mk(pool, depth + 1));
    return node;
  };
  const toExpr = n => o({ id: n.id, frag: n.frag, kids: arr(...n.kids.map(toExpr)) });
  const idsOf = n => [n.id].concat(...n.kids.map(idsOf));
  for (let c = 1; c <= 12; c++) {
    const steps = [doo(gset('inst', o({})))];
    const mounted = [];
    for (let r = 0; r < 4; r++) {
      const pool = 'abcdefgh'.split('');
      const roots = [];
      for (let n = 1 + rnd(3); n > 0 && pool.length; n--) roots.push(mk(pool, 0));
      steps.push(render(h('main', null, ...roots.map(n => h(C('T'), op(['key', n.id], ['id', n.id], ['frag', n.frag], ['kids', arr(...n.kids.map(toExpr))]))))));
      for (const n of roots) for (const id of idsOf(n)) if (!mounted.includes(id)) mounted.push(id);
      for (let ops = 1 + rnd(3); ops > 0; ops--) {
        for (let k = 1 + rnd(3); k > 0; k--) {
          const target = get(g('inst'), mounted[rnd(mounted.length)]);
          steps.push(doo(rnd(5) === 0 ? mcall(target, 'forceUpdate') : mcall(target, 'setState', o({ n: [1, 2, 'gone', 'gone', 0, 'skip'][rnd(6)] }))));
        }
        steps.push(flush);
      }
      steps.push(dom());
    }
    core('components: seeded tree ' + c, { comps: [['T', T]], steps });
  }
}
// hooks: seeded trees of one function component with state, a memo, a layout effect and an effect (each with a
// cleanup, keyed on the state); between renders of a new random forest over the same ids, random setters are
// called (several before one flush, those of unmounted components too), and the clock runs only sometimes, so
// that effects are still pending when the next render or unmount comes.
{
  let seed = 314159;
  const rnd = n => { seed = (Math.imul(seed, 1103515245) + 12345) >>> 0; return (seed >>> 8) % n; };
  const tag = (what) => cat(what, ' ', P('id'), ':', str(get(v('s'), 0)));
  const F = fc(cond(P('frag'), arr(cat(P('id'), ':', str(get(v('s'), 0)), '/', str(v('m'))), map(P('kids'), fn(['k'], h(C('F'), op(['key', get(v('k'), 'id')], ['id', get(v('k'), 'id')], ['frag', get(v('k'), 'frag')], ['kids', get(v('k'), 'kids')]))))),
    h('div', null, cat(P('id'), ':', str(get(v('s'), 0)), '/', str(v('m'))), map(P('kids'), fn(['k'], h(C('F'), op(['key', get(v('k'), 'id')], ['id', get(v('k'), 'id')], ['frag', get(v('k'), 'frag')], ['kids', get(v('k'), 'kids')])))))), [
    let_('s', api('useState', 0)),
    do_(psetx(g('set'), P('id'), get(v('s'), 1))),
    let_('m', api('useMemo', fn([], mul(get(v('s'), 0), 10), [log_(tag('memo'))]), arr(get(v('s'), 0)))),
    do_(api('useLayoutEffect', fn([], fn([], U, [log_(tag('layout cleanup'))]), [log_(tag('layout'))]), arr(get(v('s'), 0)))),
    do_(api('useEffect', fn([], fn([], U, [log_(tag('effect cleanup'))]), [log_(tag('effect'))]), arr(get(v('s'), 0)))),
  ], { quiet: true });
  const mk = (pool, depth) => {
    const id = pool.splice(rnd(pool.length), 1)[0];
    const node = { id, frag: rnd(3) === 0, kids: [] };
    if (depth < 2) for (let n = rnd(3); n > 0 && pool.length; n--) node.kids.push(mk(pool, depth + 1));
    return node;
  };
  const toExpr = n => o({ id: n.id, frag: n.frag, kids: arr(...n.kids.map(toExpr)) });
  const idsOf = n => [n.id].concat(...n.kids.map(idsOf));
  for (let c = 1; c <= 10; c++) {
    const steps = [doo(gset('set', o({})))];
    const mounted = [];
    for (let r = 0; r < 4; r++) {
      const pool = 'abcdef'.split('');
      const roots = [];
      for (let n = 1 + rnd(2); n > 0 && pool.length; n--) roots.push(mk(pool, 0));
      steps.push(render(h('main', null, ...roots.map(n => h(C('F'), op(['key', n.id], ['id', n.id], ['frag', n.frag], ['kids', arr(...n.kids.map(toExpr))]))))));
      for (const n of roots) for (const id of idsOf(n)) if (!mounted.includes(id)) mounted.push(id);
      if (rnd(3) > 0) steps.push(run);
      for (let ops = rnd(3); ops > 0; ops--) {
        for (let k = 1 + rnd(2); k > 0; k--) steps.push(doo(call(get(g('set'), mounted[rnd(mounted.length)]), [1, 2, 3, fn(['x'], add(v('x'), 1))][rnd(4)])));
        steps.push(rnd(2) ? flush : run);
      }
      steps.push(dom());
    }
    hk('hooks: seeded tree ' + c, { comps: [['F', F]], steps });
  }
}
// hooks: _commit's catch block empties its own queue variable, so a second layout effect throwing in the same
// commit clears no callbacks: those a nested render left on the later components (it threw before committing)
// still run, and the one that threw stays for core's commitRoot, which cannot call it.
hk('layout effects: a second throw in one commit clears no callbacks', {
  comps: [
    ['A', fc(h('i', null, 'a'), [do_(api('useLayoutEffect', fn([], U, [log_('A layout'), if_(g('throwA'), [do_(gset('throwA', false)), throw_(err('A boom'))])])))])],
    ['Y', fc(h('i', null, 'y'), [do_(api('useLayoutEffect', fn([], U, [log_('Y layout'), if_(g('throwY'), [do_(gset('throwY', false)), throw_(err('Y boom'))])])))])],
    ['Z', fc(h('i', null, 'z'), [do_(api('useLayoutEffect', fn([], U, [log_('Z layout')])))])],
    ['T', fc(h('i', null, 't'), [if_(P('boom'), [throw_(err('T boom'))])])],
    ['B', cls({
      componentDidCatch: m(undefined, [
        if_(not(g('nested')), [
          do_(gset('nested', true)), do_(gset('throwY', true)),
          try_([do_(api('render', h(frag, null, h(C('B'), null, h(C('A')), h(C('Y')), h(C('Z'))), h(C('T'), { boom: true })), container('root')))], 'x', [log_(get(v('x'), 'message'), 'nested render threw')]),
        ]),
        do_(setState(o({ n: 1 }))),
      ], { ps: ['e'] }),
      render: m(TP('children')),
    }, { ctor: [pset(self, 'state', o({}))] })],
  ],
  steps: [
    doo(gset('throwA', true)),
    render(h(frag, null, h(C('B'), null, h(C('A')), h(C('Y')), h(C('Z'))), h(C('T'), { boom: false }))),
    flush, run, dom(),
  ],
});
// hooks: while options._skipEffects is set (preact-render-to-string sets it), useEffect and useLayoutEffect
// register nothing, and the dependencies they remember stay those of the last effects that ran.
hk('options._skipEffects: no effect is registered while it is set', {
  comps: [['E', fc(h('p', null, P('n')), [
    do_(api('useEffect', fn([], fn([], U, [log_(cat('effect cleanup ', str(P('n'))))]), [log_(cat('effect ', str(P('n'))))]), arr(P('n')))),
    do_(api('useLayoutEffect', fn([], fn([], U, [log_(cat('layout cleanup ', str(P('n'))))]), [log_(cat('layout ', str(P('n'))))]), arr(P('n')))),
  ])]],
  steps: [
    render(h(C('E'), { n: 1 })), run,
    doo(api('setOption', 'skipEffects', true)),
    render(h(C('E'), { n: 2 })), run,
    logs(api('getOption', 'skipEffects')),
    doo(api('setOption', 'skipEffects', false)),
    render(h(C('E'), { n: 2 })), run,
    render(h(C('E'), { n: 3 })), run,
    render(null), run,
  ],
});
// `this` of the functions preact calls as methods of an object: a Consumer's children function (its props), an
// option that preact calls as options.name(...) (the options object; _diff, _render and diffed are read into a
// variable first and called without one), an effect, a reducer and useErrorBoundary's callback (their hook slot; a
// cleanup and a memo factory are called plainly), useSyncExternalStore's getSnapshot when the store is checked (the
// store instance; plainly at render), an effect cleanup that Suspense runs for a suspended tree (the hook slot), and
// a prop type checker (the propTypes object).
core('this: a Consumer calls its children function as a method of its props', {
  ctxs: [['theme', { default: 'light' }]],
  steps: [render(h(consumer('theme'), { id: 'p' }, fn(['t'], h('i', null, v('t'), ' ', typeOf(self), ' ', str(get(self, 'id'))))))],
});
core('this: the options preact calls as methods of the options object, and those it calls plainly', {
  steps: [
    ...['vnode', 'diff', 'render', 'diffed', 'commit', 'unmount', 'root', 'event'].map(name =>
      doo(api('setOption', name, fn(['x'], name === 'event' ? v('x') : U, [log_(typeOf(self), name + ' this')])))),
    render(h(C('Btn'))), dispatch(node('root', 0), 'click'), render(null),
  ],
  comps: [['Btn', fc(h('button', { onClick: fn([], U) }, 'b'), null, { quiet: true })]],
});
hk('this: an effect, a reducer and an error boundary callback are called as methods of their hook slot', {
  comps: [
    ['T', fc(h('p', null, get(v('r'), 0)), [
      let_('r', api('useReducer', fn(['s', 'a'], add(v('s'), v('a')), [log_(typeOf(self), 'reducer this')]), 0)),
      do_(gset('dispatch', get(v('r'), 1))),
      do_(api('useEffect', fn([], U, [log_(typeOf(self), 'effect this'), if_(g('slot'), [log_(eq(self, g('slot')), 'the same slot')]), do_(gset('slot', self))]))),
      do_(api('useLayoutEffect', fn([], fn([], U, [log_(typeOf(self), 'cleanup this')]), [log_(typeOf(self), 'layout effect this')]))),
      do_(api('useMemo', fn([], 1, [log_(typeOf(self), 'factory this')]), arr())),
    ])],
    ['Boom', fc(null, [throw_(err('boom'))])],
    ['EB', fc(cond(get(v('eb'), 0), 'failed', h(C('Boom'))), [let_('eb', api('useErrorBoundary', fn(['e'], U, [log_(typeOf(self), 'boundary callback this')])))])],
  ],
  steps: [render(h(C('T'))), run, doo(call(g('dispatch'), 2)), flush, run, render(h(C('EB'))), flush, run],
});
cp('this: getSnapshot is called as a method of the store instance when the store is checked', {
  comps: [['S', fc(h('p', null, v('x')), [
    let_('x', api('useSyncExternalStore', fn(['cb'], fn([], U)), fn([], 'snap', [log_(cond(eq(typeOf(self), 'object'), cat('the instance, whose value is ', str(get(self, '__'))), typeOf(self)), 'getSnapshot this')]))),
  ])]],
  steps: [render(h(C('S'))), run],
});
cp('this: Suspense runs the effect cleanups of a suspended tree as methods of their hook slots', {
  promises: [{ n: 'p' }],
  comps: [['Eff', fc('eff', [do_(api('useEffect', fn([], fn([], U, [log_(typeOf(self), 'cleanup this')]), [log_('effect')]), arr()))])], ['S', suspender('p', 'S')],
    ['App', cls({ render: m(Sus('fb', h(C('Eff'), null), cond(S('show'), h(C('S'), null), null))) }, { ctor: [pset(self, 'state', o({})), keep('app')] })]],
  steps: [render(h(C('App'), null)), run, doo(mcall(g('app'), 'setState', o({ show: true }))), flush, run, doo(gset('ready_p', true)), resolve('p'), flush, flush, run],
});
dbg('this: a prop type checker is called as a method of the propTypes object', {
  comps: [['P', fc('p', null, { propTypes: o({ a: fn(['props', 'name'], null, [log_(cat(typeOf(self), ' ', str(has(self, 'a')), ' ', v('name')), 'checker this')]) }) })]],
  steps: [render(h(C('P'), { a: 1 }))],
});

// compat: a lazy loader that returns no promise. undefined has no then to read (and the loader is asked again at the
// next render); a number or an object without a then method has none to call, and is then thrown itself, as the
// promise would be.
cp('lazy: a loader that returns no thenable', {
  comps: [
    ['LU', expr(api('lazy', fn([], U, [log_('the undefined loader is called')])))],
    ['LN', expr(api('lazy', fn([], 5, [log_('the number loader is called')])))],
    ['LO', expr(api('lazy', fn([], o({ then: 1 }), [log_('the object loader is called')])))],
    ['B', cls({ componentDidCatch: m(undefined, [do_(setState(o({ e: cat('caught ', str(v('e'))) })))], { ps: ['e'] }), render: m(cond(S('e'), S('e'), TP('children'))) }, { ctor: [pset(self, 'state', o({}))] })],
  ],
  steps: [
    render(h(C('B'), { key: 1 }, Sus('wait', h(C('LU'))))), flush, dom(),
    render(h(C('B'), { key: 2 }, Sus('wait', h(C('LU'))))), flush, dom(),
    render(h(C('B'), { key: 3 }, Sus('wait', h(C('LN'))))), flush, dom(),
    render(h(C('B'), { key: 4 }, Sus('wait', h(C('LN'))))), flush, dom(),
    render(h(C('B'), { key: 5 }, Sus('wait', h(C('LO'))))), flush, dom(),
  ],
});
// cases for behaviour the mutation check showed nothing was looking at
core('context: getChildContext adds to the context from above', {
  comps: [
    ['Outer', cls({ getChildContext: m(o({ a: 'outer a', b: 'outer b' })), render: m(TP('children')) }, { quiet: true })],
    ['Inner', cls({ getChildContext: m(o({ b: 'inner b' })), render: m(TP('children')) }, { quiet: true })],
    ['Leaf', fc(h('p', null, str(get(v('context'), 'a')), ' / ', str(get(v('context'), 'b'))), null, { quiet: true })],
  ],
  steps: [render(h(C('Outer'), null, h(C('Leaf')), h(C('Inner'), null, h(C('Leaf'))))), dom()],
});
core('errors: a component whose render threw is forced at the next render, past its shouldComponentUpdate', {
  comps: [
    ['T', cls({ shouldComponentUpdate: m(not(g('block'))), render: m(h('p', null, 't'), [if_(g('boom'), [do_(gset('boom', false)), do_(gset('block', true)), throw_(err('boom'))])]) }, { ctor: [keep('t')] })],
    ['B', cls({ componentDidCatch: m(undefined, [do_(setState(o({ n: 1 })))], { ps: ['e'] }), render: m(h(C('T'))) }, { ctor: [pset(self, 'state', o({}))] })],
  ],
  steps: [render(h(C('B'))), doo(gset('boom', true)), doo(mcall(g('t'), 'setState', o({}))), flush, flush, dom(),
    doo(mcall(g('t'), 'setState', o({}))), flush, dom()],
});
core('hydrate: comments between the server nodes are stepped over, and a comment is not taken for a text node', {
  dom: [['root', ['div', [['id', 'root']], ['p', null, 'a'], { '#comment': 'between' }, ['p', null, 'b'], { '#comment': 'before the text' }, 'tail']]],
  steps: [hydrate(arr(h('p', null, 'a'), h('p', null, 'b'), 'tail')), dom(), render(arr(h('p', null, 'a'), h('p', null, 'b'), 'end')), dom()],
});
hk('effects: a render that sets state runs again, and only the effects of the last pass run', {
  comps: [['R', fc(h('p', null, get(v('s'), 0)), [
    let_('s', api('useState', 0)),
    do_(api('useEffect', fn([], fn([], U, [log_(cat('effect cleanup ', str(get(v('s'), 0))))]), [log_(cat('effect ', str(get(v('s'), 0))))]))),
    do_(api('useLayoutEffect', fn([], U, [log_(cat('layout ', str(get(v('s'), 0))))]))),
    if_(lt(get(v('s'), 0), 2), [do_(call(get(v('s'), 1), add(get(v('s'), 0), 1)))]),
  ])]],
  steps: [render(h(C('R'))), run, dom()],
});
hk('effects: a cleanup runs once, also when the effect that follows it throws', {
  comps: [
    ['E', fc(h('p', null, P('n')), [do_(api('useLayoutEffect', fn([], fn([], U, [log_(cat('cleanup ', str(P('n'))))]), [log_(cat('effect ', str(P('n')))), if_(eq(P('n'), 1), [throw_(err('effect failed'))])]), arr(P('n'))))])],
    ['B', cls({ componentDidCatch: m(undefined, [do_(setState(o({ failed: true })))], { ps: ['e'] }), render: m(cond(S('failed'), 'failed', TP('children'))) }, { ctor: [pset(self, 'state', o({}))] })],
  ],
  steps: [render(h(C('B'), null, h(C('E'), { n: 0 }))), render(h(C('B'), null, h(C('E'), { n: 1 }))), flush, run, dom()],
});
// The component's pending effect, run when its next render starts, renders null into the same container: that
// unmounts the tree being built, the component's own new vnode included, whose _parent is then undefined. useId's
// walk to the root goes on past an undefined parent (only null ends it) and reads _mask of undefined.
hk('useId: after an effect of the rendering component unmounted the tree, the walk to the root reads past an undefined parent', {
  comps: [['C', fc(h('p', null, v('id')), [
    do_(api('useEffect', fn([], U, [if_(g('nuke'), [do_(gset('nuke', false)), log_('unmounting from the effect'), do_(api('render', null, container('root')))])]))),
    let_('id', cond(P('withId'), api('useId'), 'none')),
  ])]],
  steps: [render(h(C('C'), { withId: false })), doo(gset('nuke', true)), render(h(C('C'), { withId: true })), dom(), run, render(h(C('C'), { withId: true })), dom(), run],
});
cp('useSyncExternalStore: 0 and -0 are different snapshots, NaN is the same snapshot as NaN', {
  comps: [['S', fc(h('p', null, 'store'), [do_(api('useSyncExternalStore', g('subscribe'), g('getSnapshot')))])]],
  steps: [
    doo(gset('subscribe', fn(['cb'], fn([], U), [do_(gset('notify', v('cb')))]))), doo(gset('getSnapshot', fn([], g('snap')))), doo(gset('snap', 0)),
    render(h(C('S'))), run,
    doo(gset('snap', num('-0'))), doo(call(g('notify'))), flush, run,
    doo(gset('snap', num('NaN'))), doo(call(g('notify'))), flush, run,
    doo(call(g('notify'))), flush, run,
  ],
});
cp('Suspense: an effect registered before a suspended hydration waits for the component to resume', {
  dom: [['root', ['div', [['id', 'root']], ['p', null, 'server']]]],
  promises: [{ n: 'p' }],
  comps: [['S', fc(h('p', null, 'server'), [do_(api('useEffect', fn([], U, [log_('effect')]))), if_(not(g('ready_p')), [throw_(promise('p'))])])]],
  steps: [hydrate(Sus('fb', h(C('S'), null))), run, dom(), doo(gset('ready_p', true)), resolve('p'), flush, flush, run, dom()],
});
cp('memo: a comparer that says equal does not stop an update that changes the ref', {
  comps: [['Inner', fc(h('p', null, P('x')))], ['M', expr(api('memo', C('Inner'), fn(['a', 'b'], true, [log_('compared')])))]],
  steps: [
    doo(gset('r1', api('createRef'))), doo(gset('r2', api('createRef'))),
    render(h(C('M'), op(['x', 1], ['ref', g('r1')]))),
    render(h(C('M'), op(['x', 2], ['ref', g('r1')]))),
    render(h(C('M'), op(['x', 3], ['ref', g('r2')]))),
    logs(get(g('r1'), 'current')), logs(typeOf(get(g('r2'), 'current'))), dom(),
  ],
});
cp('Suspense: resolving after it was unmounted moves nothing back', {
  promises: [{ n: 'p' }],
  comps: [['S', suspender('p', 'S')]],
  steps: [render(h('div', null, Sus('fb', h('b', null, 'before'), h(C('S'), null)))), flush, dom(), render(h('div', null, 'gone')), doo(gset('ready_p', true)), resolve('p'), flush, flush, run, dom()],
});
cp('Suspense: a vnode unmounted while its hydration is suspended loses its type', {
  dom: [['root', ['div', [['id', 'root']], ['p', null, 'server']]]],
  promises: [{ n: 'p' }],
  comps: [['S', suspender('p', 'S')]],
  steps: [doo(gset('v', h(C('S'), null))), hydrate(Sus('fb', g('v'))), logs(typeOf(get(g('v'), 'type'))), render(null), logs(get(g('v'), 'type')), logs(typeOf(get(g('v'), '__c'))), dom()],
});
jx('jsx: defaultProps fill the props that are undefined, not those that are null', {
  comps: [['D', fc(null, null, { defaultProps: o({ a: 'da', b: 'db', c: 'dc' }) })]],
  steps: [logs(get(api('jsx', C('D'), op(['a', null], ['b', U])), 'props'))],
});
tu('teardown forgets the queued flush once it ran it', {
  comps: [['C', cls({ render: m(h('p', null, S('n'))) }, { ctor: [pset(self, 'state', o({ n: 0 })), keep('c')] })]],
  steps: [
    render(h(C('C'))),
    doo(api('act', fn([], U, [do_(mcall(g('c'), 'setState', o({ n: 1 })))]))),
    doo(mcall(g('c'), 'setState', o({ n: 2 }))), logs(str('before teardown')), doo(api('teardown')), logs(str('after teardown')), flush, dom(),
  ],
});
dbg('a hook called while a class component is constructed is reported', {
  comps: [['K', cls({ render: m('k') }, { ctor: [do_(api('useState', 0))] })]],
  steps: [render(h(C('K')))],
});
// preact/compat/scheduler: the shims of React's scheduler
cp('scheduler: the priority levels and the names of the exports', { steps: [logs(val('scheduler')), logs(val('schedulerExports'))] });
cp('scheduler: unstable_runWithPriority calls the callback without arguments and returns its result', {
  steps: [
    logs(api('scheduler.unstable_runWithPriority', 1, fn(['a'], cat('result ', typeOf(v('a')), ' ', typeOf(self)), [log_('called')]))),
    logs(api('scheduler.unstable_runWithPriority', U, fn([], U))),
    doo(api('scheduler.unstable_runWithPriority', 3, fn([], U, [throw_(err('from the callback'))]))),
    doo(api('scheduler.unstable_runWithPriority', 3, 'not a function')),
    doo(api('scheduler.unstable_runWithPriority', 3)),
    doo(api('scheduler.unstable_runWithPriority', 3, null)),
  ],
});
cp('scheduler: unstable_now is a clock in milliseconds that does not run backwards', {
  steps: [logs(typeOf(api('scheduler.unstable_now'))), logs(lt(api('scheduler.unstable_now'), 0)), logs(gt(api('scheduler.unstable_now'), api('scheduler.unstable_now')))],
});
// three branches the coverage of the merged configurations showed no case took
hk('useImperativeHandle: a ref that is an array is spread into the dependencies', {
  comps: [['I', fc(h('p', null, P('x')), [do_(api('useImperativeHandle', arr(P('x')), fn([], o({}), [log_('handle created')]), arr(1)))])]],
  steps: [render(h(C('I'), { x: 'a' })), render(h(C('I'), { x: 'a' })), render(h(C('I'), { x: 'b' })), render(null)],
});
dbg('nesting: a child component that rendered nothing because it threw has no DOM children to check', {
  comps: [
    ['Boom', fc(h('div', null, 'never'), [throw_(err('boom'))])],
    ['B', cls({ componentDidCatch: m(undefined, [do_(setState(o({ failed: true })))], { ps: ['e'] }), render: m(cond(S('failed'), 'failed', h('p', null, h(C('Boom')), h('i', null, 'i')))) }, { ctor: [pset(self, 'state', o({}))] })],
  ],
  steps: [render(h(C('B'))), flush, run, dom()],
});
cp('SuspenseList: children that are the same number share one entry, and the list waits for the other for ever', {
  promises: [{ n: 'p' }],
  comps: [['S', suspender('p', 'loaded')]],
  steps: [
    render(h(val('SuspenseList'), { revealOrder: 'forwards' }, 7, 7, Sus('wait', h(C('S'))))), flush, dom(),
    doo(gset('ready_p', true)), resolve('p'), flush, flush, run, dom(),
  ],
});
process.stdout.write(JSON.stringify({ cases }, null, 1) + '\n');
