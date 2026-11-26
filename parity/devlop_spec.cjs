// Builds JavaScript values from the value specs of parity/devlop/cases.json (its "comment" describes them), for
// parity/oracle_devlop.cjs and parity/oracle_jsbuiltins.cjs. internal/devlopspec is the Go twin.
'use strict';

// builder returns a function that builds the value of a spec. refs, syms and fns are shared by the specs one builder
// builds, so that ids name one value.
function builder() {
  const refs = {}, syms = {}, fns = {};
  const bytes = list => new Uint8Array(list).buffer;
  function build(spec) {
    if (spec === null || typeof spec !== 'object') return spec;
    switch (spec.$) {
      case 'undef': return undefined;
      case 'num': {
        const n = Number(spec.v);
        if (String(n) !== spec.v && !(spec.v === '-0' && Object.is(n, -0))) throw new Error('bad number ' + spec.v);
        return n;
      }
      case 'big': return BigInt(spec.v);
      case 'sym': return syms[spec.id] || (syms[spec.id] = Symbol(spec.id));
      case 'fn': return fns[spec.id] || (fns[spec.id] = function () {});
      case 'ref':
        if (!(spec.id in refs)) throw new Error('unknown ref ' + spec.id);
        return refs[spec.id];
      case 'obj': {
        const o = {};
        if (spec.id) refs[spec.id] = o;
        for (const [k, v] of spec.props) {
          Object.defineProperty(o, k, { value: build(v), writable: true, enumerable: true, configurable: true });
        }
        return o;
      }
      case 'arr': {
        const a = [];
        if (spec.id) refs[spec.id] = a;
        for (const v of spec.items) a.push(build(v));
        return a;
      }
      case 'map': {
        const m = new Map();
        if (spec.id) refs[spec.id] = m;
        for (const [k, v] of spec.entries) m.set(build(k), build(v));
        return m;
      }
      case 'set': {
        const s = new Set();
        if (spec.id) refs[spec.id] = s;
        for (const v of spec.items) s.add(build(v));
        return s;
      }
      case 'nest': {
        let v = build(spec.leaf);
        for (let i = 0; i < spec.depth; i++) v = [v];
        return v;
      }
      case 'cyc': {
        const o = {};
        o.self = o;
        return o;
      }
      case 'date': return new Date(build(spec.ms));
      case 're': {
        const r = new RegExp(spec.src, spec.flags);
        if (r.source !== spec.src || r.flags !== spec.flags) throw new Error('RegExp gives ' + String(r));
        return r;
      }
      case 'err': return new { Error, TypeError, RangeError }[spec.kind](spec.msg);
      case 'buf': return bytes(spec.bytes);
      case 'ta': {
        const C = globalThis[spec.kind];
        if (!/^(Big)?[A-Z][a-z]+\d+(Clamped)?Array$/.test(spec.kind) || typeof C !== 'function' || !(C.BYTES_PER_ELEMENT > 0)) {
          throw new Error('not a typed array ' + spec.kind);
        }
        return spec.len === undefined ? new C(bytes(spec.bytes), spec.off) : new C(bytes(spec.bytes), spec.off, spec.len);
      }
      case 'dv':
        return spec.len === undefined ? new DataView(bytes(spec.bytes), spec.off) :
          new DataView(bytes(spec.bytes), spec.off, spec.len);
      default: throw new Error('unknown spec ' + JSON.stringify(spec));
    }
  }
  return build;
}

module.exports = { builder };
