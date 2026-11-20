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

process.stdout.write(JSON.stringify({ cases }, null, 1) + '\n');
