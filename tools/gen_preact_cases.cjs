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
const setState = (x, cb) => (cb ? mcall(self, 'setState', x, cb) : mcall(self, 'setState', x));
const keep = n => do_(gset(n, self)); // keep the instance in a global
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

process.stdout.write(JSON.stringify({ cases }, null, 1) + '\n');
