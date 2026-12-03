// Runs the ORIGINAL zwitch 2.0.4, longest-streak 3.1.0, mdast-util-phrasing 4.1.0 and mdast-util-to-markdown 2.1.2
// against parity/mdast-to-markdown/cases.json and prints what they do, as JSON. The trees of the round trips are made
// by the original mdast-util-from-markdown 2.0.3 (with micromark 4.0.2), as the Go tests make them with their ports.
//
// Run: node parity/oracle_mdast_to_markdown.cjs <root> parity/mdast-to-markdown/cases.json > parity/mdast-to-markdown/expected.json
//
// <root> holds a node_modules layout of the tarballs of PACKAGES below, each at its version (parity/oracle_mdast.cjs's
// root and the seven packages of this batch's tree). Treat the tarballs as untrusted data: extract each into its own
// new, empty directory and run nothing from them except through the oracles:
//   for p in <each name-version of PACKAGES>; do
//     mkdir -p <root>/node_modules/<name> && tar -xzf <name>-<version>.tgz --strip-components=1 -C <root>/node_modules/<name>
//   done
// (GNU tar on Windows needs --force-local for paths like C:/...; @types/mdast and @types/unist, which
// mdast-util-to-markdown and mdast-util-phrasing also depend on, are types only). The packages are ES modules (but
// zwitch and longest-streak, which have "main"), loaded by name from <root> (require of an ES module), so their
// "exports" maps apply as they would in an application. The four packages of the batch have no "development" export
// condition; mdast-util-from-markdown, micromark and two of mdast-util-to-markdown's dependencies
// (micromark-util-classify-character and micromark-util-decode-string) have one. This script runs itself twice, once
// under each condition, in child processes started without NODE_OPTIONS and DEBUG and stopped after ten minutes; checks,
// for each run, that every package is at its version, that <root> resolves it to the build it should, and that each of
// the batch's packages imports its dependencies from <root>; fails unless both runs give the same results; and prints
// them once.
//
// The documents of the round trips are the corpus of parity/micromark-parse/cases.json (its path is the cases'
// "corpus"), and the random documents its "random" settings make (made here as parity/oracle_micromark_parse.cjs makes
// them). Recorded:
//   - exports: each module's export names, with their typeof, and the length and name of the functions;
//   - corpus: for each of the cases' option sets, toMarkdown(fromMarkdown(doc), options) of each corpus document: the
//     JSON of the markdown, or of {"t": [name, message]}, for the sets marked "full", and the hash of that for the
//     others;
//   - random: for each of the cases' random option sets, the hash of the markdown of each random document; and
//     randomDocs, the hash of the documents;
//   - cases: for each case, what toMarkdown returns or throws, and the log of the case: the reads of its host objects
//     and what its scripted handlers, peeks, join and map functions see and do. For a case marked overflow (a tree that
//     holds itself), only what it throws;
//   - zwitch, longestStreak and phrasing: for each case, what each call returns or throws, and the log.
// Each record of a case is written as its JSON (JSON.stringify), as parity/oracle_mdast.cjs writes each tree: markdown
// that a case makes can be a whole example of the CommonMark specification (the markdown of an empty list item is
// "*"), which the repository must not hold as a string of its own.
// The case language and the description of values are documented in internal/tomarkdownspec/spec.go, which reads both
// for the Go parity tests.
//
// Between the cases, the script sets the lastIndex of the default unsafe patterns' expressions back to 0: a case that
// throws in the middle of the original's exec loop leaves that expression's lastIndex where the loop stopped, and the
// cases after it, in the same process, would search from there (see the limits in PROGRESS.md). The cases after which
// it was not 0 are recorded as "staleLastIndex". The expression of indentLines, the module's own, is set back and
// recorded the same way ("staleEol": a map function that throws leaves it in the middle of a value).
//
// Recorded with Node v25.9.0 on win32-x64; nothing in the recording depends on the machine.
'use strict';
const fs = require('fs');
const path = require('path');
const crypto = require('crypto');
const { createRequire } = require('module');
const { spawnSync } = require('child_process');

// name: [version, default entry, development entry]
const PACKAGES = {
  zwitch: ['2.0.4', 'index.js', 'index.js'],
  'longest-streak': ['3.1.0', 'index.js', 'index.js'],
  'mdast-util-phrasing': ['4.1.0', 'index.js', 'index.js'],
  'mdast-util-to-markdown': ['2.1.2', 'index.js', 'index.js'],
  'unist-util-is': ['6.0.1', 'index.js', 'index.js'],
  'unist-util-visit': ['5.1.0', 'index.js', 'index.js'],
  'unist-util-visit-parents': ['6.0.2', 'index.js', 'index.js'],
  'mdast-util-from-markdown': ['2.0.3', 'index.js', 'dev/index.js'],
  'mdast-util-to-string': ['4.0.0', 'index.js', 'index.js'],
  'unist-util-stringify-position': ['4.0.0', 'index.js', 'index.js'],
  micromark: ['4.0.2', 'index.js', 'dev/index.js'],
  'micromark-core-commonmark': ['2.0.3', 'index.js', 'dev/index.js'],
  'micromark-factory-destination': ['2.0.1', 'index.js', 'dev/index.js'],
  'micromark-factory-label': ['2.0.1', 'index.js', 'dev/index.js'],
  'micromark-factory-space': ['2.0.1', 'index.js', 'dev/index.js'],
  'micromark-factory-title': ['2.0.1', 'index.js', 'dev/index.js'],
  'micromark-factory-whitespace': ['2.0.1', 'index.js', 'dev/index.js'],
  'micromark-util-character': ['2.1.1', 'index.js', 'dev/index.js'],
  'micromark-util-chunked': ['2.0.1', 'index.js', 'dev/index.js'],
  'micromark-util-classify-character': ['2.0.1', 'index.js', 'dev/index.js'],
  'micromark-util-combine-extensions': ['2.0.1', 'index.js', 'index.js'],
  'micromark-util-decode-numeric-character-reference': ['2.0.2', 'index.js', 'dev/index.js'],
  'micromark-util-decode-string': ['2.0.1', 'index.js', 'dev/index.js'],
  'micromark-util-encode': ['2.0.1', 'index.js', 'index.js'],
  'micromark-util-html-tag-name': ['2.0.1', 'index.js', 'index.js'],
  'micromark-util-normalize-identifier': ['2.0.1', 'index.js', 'dev/index.js'],
  'micromark-util-resolve-all': ['2.0.1', 'index.js', 'index.js'],
  'micromark-util-sanitize-uri': ['2.0.1', 'index.js', 'dev/index.js'],
  'micromark-util-subtokenize': ['2.1.0', 'index.js', 'dev/index.js'],
  'micromark-util-symbol': ['2.0.1', 'lib/default.js', 'lib/default.js'],
  'decode-named-character-reference': ['1.3.0', 'index.js', 'index.js'],
  'character-entities': ['2.0.2', 'index.js', 'index.js'],
  devlop: ['1.1.0', 'lib/default.js', 'lib/development.js'],
  dequal: ['2.0.3', 'dist/index.js', 'dist/index.js'],
  debug: ['4.4.3', 'src/index.js', 'src/index.js'],
  ms: ['2.1.3', 'index.js', 'index.js'],
};

// What each package of the batch imports (each must resolve to the root's copy of the dependency).
const IMPORTS = {
  'mdast-util-to-markdown': ['longest-streak', 'mdast-util-phrasing', 'mdast-util-to-string',
    'micromark-util-classify-character', 'micromark-util-decode-string', 'unist-util-visit', 'zwitch'],
  'mdast-util-phrasing': ['unist-util-is'],
  'unist-util-visit': ['unist-util-is', 'unist-util-visit-parents'],
  'unist-util-visit-parents': ['unist-util-is'],
};

// The named options of mdast-util-to-markdown, in the order of the Go port's fields.
const OPTION_NAMES = ['bullet', 'bulletOrdered', 'bulletOther', 'closeAtx', 'emphasis', 'fence', 'fences',
  'incrementListMarker', 'listItemIndent', 'quote', 'resourceLink', 'ruleRepetition', 'ruleSpaces', 'rule', 'setext',
  'strong', 'tightDefinitions'];

const [rootArg, casesPath, mode] = process.argv.slice(2);
const root = path.resolve(rootArg);
const cases = JSON.parse(fs.readFileSync(path.resolve(casesPath), 'utf8'));
const parseCases = JSON.parse(fs.readFileSync(path.resolve(path.dirname(path.resolve(casesPath)), cases.corpus), 'utf8'));

const sha = s => crypto.createHash('sha256').update(s).digest('hex').slice(0, 16);

// rng and randomDocuments are parity/oracle_micromark_parse.cjs's.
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

function randomDocuments() {
  const r = rng(parseCases.random.seed);
  const alphabet = parseCases.random.alphabet;
  const docs = [];
  for (let i = 0; i < parseCases.random.count; i++) {
    const n = 1 + Math.floor(r() * parseCases.random.maxTokens);
    let s = '';
    for (let j = 0; j < n; j++) s += alphabet[Math.floor(r() * alphabet.length)];
    docs.push(s);
  }
  return docs;
}

const errorOf = e => [e.name, String(e.message)];

// CaseError is a mistake in a case (a spec, an op, a script or a name that is not of the case language): not an
// outcome of the packages. It is thrown again from where the outcomes are caught, so that it ends the recording, as
// such a mistake fails the Go tests (internal/tomarkdownspec's Fail).
class CaseError extends Error {}

// ---- the value language (see internal/tomarkdownspec/spec.go) ------------------------------------------------------

// A state holds the named values of a case, its hosts and its log.
function newState() {
  return { named: new Map(), hosts: new Map(), log: [] };
}

function build(spec, st) {
  if (spec === null || typeof spec !== 'object') return spec;
  if (Array.isArray(spec)) throw new CaseError('an array is no spec: ' + JSON.stringify(spec));
  switch (spec.$) {
    case 'undef':
      return undefined;
    case 'num':
      return Number(spec.v);
    case 'big':
      return BigInt(spec.v);
    case 'sym':
      if (spec.d === null) throw new CaseError('a symbol without description');
      return Symbol(spec.d);
    case 'fn':
      return function () {};
    case 'u8':
      return new Uint8Array(spec.items);
    case 'obj': {
      const o = {};
      if (spec.id !== undefined) name(st, spec.id, o);
      for (const [k, v] of spec.props) o[k] = build(v, st);
      return o;
    }
    case 'arr': {
      const a = [];
      if (spec.id !== undefined) name(st, spec.id, a);
      for (const v of spec.items) a.push(build(v, st));
      return a;
    }
    case 'ref':
      if (!st.named.has(spec.id)) throw new CaseError('no value named ' + spec.id);
      return st.named.get(spec.id);
    case 'host':
      return host(spec, st);
  }
  throw new CaseError('unknown spec ' + JSON.stringify(spec));
}

function name(st, id, v) {
  if (st.named.has(id)) throw new CaseError(id + ' named twice');
  st.named.set(id, v);
}

// host is a Proxy that logs every `in` check (["has", id, key]), every own-property check (["own", id, key]: what
// Object.prototype.hasOwnProperty asks) and every read of a string key (["get", id, key]), and has the properties it
// is given and no others: the k-th read of a property gives its k-th value, and its last one after them.
function host(spec, st) {
  const values = new Map();
  for (const [k, ...specs] of spec.props) values.set(k, specs.map(s => build(s, st)));
  const reads = new Map();
  const p = new Proxy(Object.create(null), {
    has(_, key) {
      if (typeof key !== 'string') return false;
      st.log.push(['has', spec.id, key]);
      return values.has(key);
    },
    getOwnPropertyDescriptor(_, key) {
      if (typeof key !== 'string') return undefined;
      st.log.push(['own', spec.id, key]);
      if (!values.has(key)) return undefined;
      return { value: undefined, writable: true, enumerable: true, configurable: true };
    },
    get(_, key) {
      if (typeof key !== 'string') return undefined;
      st.log.push(['get', spec.id, key]);
      const list = values.get(key);
      if (!list) return undefined;
      const n = reads.get(key) || 0;
      reads.set(key, n + 1);
      return list[Math.min(n, list.length - 1)];
    },
  });
  st.hosts.set(p, spec.id);
  name(st, spec.id, p);
  return p;
}

// describe writes a value as a spec is written: named values (and hosts) by their id, a plain object or an array
// inside itself as {"$": "cycle"}.
function describe(v, st, inside = new Set()) {
  if (v === undefined) return { $: 'undef' };
  if (v === null) return null;
  switch (typeof v) {
    case 'boolean':
    case 'string':
      return v;
    case 'number':
      if (Number.isNaN(v)) return { $: 'num', v: 'NaN' };
      if (v === Infinity) return { $: 'num', v: 'Infinity' };
      if (v === -Infinity) return { $: 'num', v: '-Infinity' };
      if (Object.is(v, -0)) return { $: 'num', v: '-0' };
      return v;
    case 'bigint':
      return { $: 'big', v: String(v) };
    case 'symbol':
      return { $: 'sym', d: v.description === undefined ? null : v.description };
    case 'function':
      return { $: 'fn' };
  }
  if (st.hosts.has(v)) return { $: 'host', id: st.hosts.get(v) };
  if (v instanceof Uint8Array) return { $: 'u8', items: Array.from(v) };
  if (inside.has(v)) return { $: 'cycle' };
  inside.add(v);
  let out;
  if (Array.isArray(v)) {
    out = { $: 'arr', items: v.map(x => describe(x, st, inside)) };
  } else {
    out = { $: 'obj', props: Object.keys(v).map(k => [k, describe(v[k], st, inside)]) };
  }
  inside.delete(v);
  return out;
}

// ---- options, handlers, join functions, unsafe patterns (see internal/tomarkdownspec/spec.go) -----------------------

function script(c, id) {
  if (!c.scripts || !Object.prototype.hasOwnProperty.call(c.scripts, id)) throw new CaseError(c.name + ': no script ' + id);
  return c.scripts[id];
}

// optionsOf builds an options object (or an extension) from its spec: null, or an object whose keys are named options
// (value specs), extensions (option specs), handlers, join and unsafe.
function optionsOf(spec, c, st, lib) {
  if (spec === null) return null;
  if (typeof spec !== 'object' || Array.isArray(spec)) throw new CaseError('bad options ' + JSON.stringify(spec));
  const o = {};
  for (const k of Object.keys(spec)) {
    const v = spec[k];
    switch (k) {
      case 'extensions':
        o.extensions = v.map(e => optionsOf(e, c, st, lib));
        break;
      case 'handlers':
        o.handlers = {};
        for (const type of Object.keys(v)) o.handlers[type] = handlerOf(v[type], c, st, lib);
        break;
      case 'join':
        o.join = v.map(id => (id === null ? null : joinOf(id, c, st, lib)));
        break;
      case 'unsafe':
        o.unsafe = v.map(p => patternOf(p, st));
        break;
      default:
        if (!OPTION_NAMES.includes(k)) throw new CaseError('unknown option ' + k);
        o[k] = build(v, st);
    }
  }
  return o;
}

// handlerOf builds a handler from its spec: null (undefined), {"h": id, "peek": id?} (a scripted function, with a
// scripted peek), {"default": name} (a default handler), {"peekOnly": id} (an object that is no function, with a
// scripted peek) or {"object": true} (an object that is no function and has no peek).
function handlerOf(spec, c, st, lib) {
  if (spec === null) return undefined;
  if (spec.default !== undefined) {
    if (!Object.prototype.hasOwnProperty.call(lib.defaultHandlers, spec.default)) throw new CaseError('no default ' + spec.default);
    return lib.defaultHandlers[spec.default];
  }
  if (spec.peekOnly !== undefined) return { peek: scripted(spec.peekOnly, 'p', c, st, lib) };
  if (spec.object === true) return {};
  if (spec.h === undefined) throw new CaseError('bad handler ' + JSON.stringify(spec));
  const fn = scripted(spec.h, 'h', c, st, lib);
  if (spec.peek !== undefined) fn.peek = scripted(spec.peek, 'p', c, st, lib);
  return fn;
}

// scripted is a handler (or a peek: kind "p") that logs [kind, id] and runs its script with its node, parent, state
// and info, then returns what the script's ret says.
function scripted(id, kind, c, st, lib) {
  const s = script(c, id);
  return function (node, parent, state, info) {
    st.log.push([kind, id]);
    return run(s, { node, parent, state, info }, c, st, lib);
  };
}

// joinOf is a join function that logs ["j", id, left's type, right's type, parent's type], runs its script with them
// and returns what its ret says.
function joinOf(id, c, st, lib) {
  const s = script(c, id);
  return function (left, right, parent, state) {
    st.log.push(['j', id, describe(left.type, st), describe(right.type, st), describe(parent.type, st)]);
    return run(s, { node: parent, parent: undefined, state, info: undefined, left, right }, c, st, lib);
  };
}

// mapOf is a map function of indentLines that logs ["m", id, line, index, blank] and returns its prefix + the line.
// With "nested": [spec, map id, line], for the line of that index it first calls state.indentLines(value, that map)
// again (the state of the op that called indentLines) and logs ["r", its result].
function mapOf(id, c, st, state) {
  const s = script(c, id);
  return function (line, index, blank) {
    st.log.push(['m', id, describe(line, st), index, blank]);
    if (s.nested && index === s.nested[2]) {
      st.log.push(['r', describe(state.indentLines(build(s.nested[0], st), mapOf(s.nested[1], c, st, state)), st)]);
    }
    return s.prefix + line;
  };
}

// patternOf builds an unsafe pattern from its spec: null, or an object of character (a string), atBreak (a boolean),
// before and after (value specs: a key that the spec has is there, with its value), inConstruct and notInConstruct (a
// string, an array of strings, or null).
function patternOf(spec, st) {
  if (spec === null) return null;
  const p = {};
  for (const k of Object.keys(spec)) {
    switch (k) {
      case 'character':
      case 'atBreak':
      case 'inConstruct':
      case 'notInConstruct':
        p[k] = spec[k];
        break;
      case 'before':
      case 'after':
        p[k] = build(spec[k], st);
        break;
      default:
        throw new CaseError('unknown pattern key ' + k);
    }
  }
  return p;
}

// infoOf is the info a script passes on: its own ("info"), or {before, after} with the tracking info of the handler's
// info.
function infoOf(spec, ctx) {
  if (spec === 'info') return ctx.info;
  return { before: spec.before, after: spec.after, now: ctx.info.now, lineShift: ctx.info.lineShift };
}

// run runs the ops of a script with its context ({node, parent, state, info}) and returns what its ret says: "last"
// (what the last op that gives a value gave), or {"value": spec}. Its property reads and calls are written as the Go
// interpreter makes them, so that the hosts see the same reads.
function run(s, ctx, c, st, lib) {
  const { state } = ctx;
  let last;
  const exits = [];
  for (const op of s.ops || []) {
    switch (op[0]) {
      case 'type':
        st.log.push(['type', describe(ctx.node.type, st)]);
        break;
      case 'info':
        st.log.push(['info', ctx.info.before, ctx.info.after, ctx.info.now.line, ctx.info.now.column, ctx.info.lineShift]);
        break;
      case 'state':
        st.log.push(['state', state.stack.slice(), state.indexStack.slice(),
          state.bulletCurrent === undefined ? null : state.bulletCurrent,
          state.bulletLastUsed === undefined ? null : state.bulletLastUsed,
          state.attentionEncodeSurroundingInfo === undefined ? null
            : [state.attentionEncodeSurroundingInfo.before, state.attentionEncodeSurroundingInfo.after]]);
        break;
      case 'option':
        st.log.push(['option', op[1], describe(state.options[op[1]], st)]);
        break;
      case 'counts':
        st.log.push(['counts', state.unsafe.length, state.join.length]);
        break;
      case 'phrasing':
        last = state.containerPhrasing(ctx.node, infoOf(op[1], ctx));
        st.log.push(['r', describe(last, st)]);
        break;
      case 'flow':
        last = state.containerFlow(ctx.node, ctx.info);
        st.log.push(['r', describe(last, st)]);
        break;
      case 'safe':
        last = state.safe(build(op[1], st), { before: op[2].before, after: op[2].after, encode: op[2].encode });
        st.log.push(['r', describe(last, st)]);
        break;
      case 'enter':
        exits.push(state.enter(op[1]));
        break;
      case 'exit':
        exits.pop()();
        break;
      case 'indent':
        last = state.indentLines(op[1] === 'last' ? last : build(op[1], st), mapOf(op[2], c, st, state));
        st.log.push(['r', describe(last, st)]);
        break;
      case 'assoc':
        last = state.associationId(ctx.node);
        st.log.push(['r', describe(last, st)]);
        break;
      case 'handle':
        last = state.handle(ctx.node.children[op[1]], ctx.node, state, ctx.info);
        st.log.push(['r', describe(last, st)]);
        break;
      case 'default':
        last = lib.defaultHandlers[op[1]](ctx.node, ctx.parent, state, ctx.info);
        st.log.push(['r', describe(last, st)]);
        break;
      case 'defaultPeek':
        last = lib.defaultHandlers[op[1]].peek(ctx.node, ctx.parent, state, ctx.info);
        st.log.push(['r', describe(last, st)]);
        break;
      case 'track': {
        const tracker = state.createTracker(ctx.info);
        for (const step of op[1]) {
          if (typeof step === 'number') tracker.shift(step);
          else st.log.push(['move', tracker.move(build(step, st))]);
        }
        const now = tracker.current();
        st.log.push(['current', now.now.line, now.now.column, now.lineShift]);
        break;
      }
      case 'matches': {
        const expression = state.compilePattern(state.unsafe[op[1]]);
        const found = [];
        let match;
        while ((match = expression.exec(op[2]))) found.push(match.index);
        st.log.push(['matches', found]);
        break;
      }
      case 'setOption':
        state.options[op[1]] = build(op[2], st);
        break;
      case 'setState':
        switch (op[1]) {
          case 'bulletCurrent':
          case 'bulletLastUsed':
            state[op[1]] = op[2] === null ? undefined : op[2];
            break;
          case 'stack':
            state.stack = op[2] === null ? undefined : op[2].slice();
            break;
          case 'indexStack':
            state.indexStack = op[2] === null ? undefined : op[2].slice();
            break;
          case 'attention':
            state.attentionEncodeSurroundingInfo = op[2] === null ? undefined : { before: op[2][0], after: op[2][1] };
            break;
          case 'options':
            state.options = undefined;
            break;
          case 'indentLines': {
            const result = op[2];
            state.indentLines = () => result;
            break;
          }
          case 'handle':
            state.handle = undefined;
            break;
          case 'handlers':
            state.handle.handlers = undefined;
            break;
          default:
            throw new CaseError('setState ' + op[1]);
        }
        break;
      case 'pushUnsafe':
        state.unsafe.push(patternOf(op[1], st));
        break;
      case 'pushJoin':
        state.join.push(joinOf(op[1], c, st, lib));
        break;
      case 'throw':
        throw new Error(op[1]);
      default:
        throw new CaseError('unknown op ' + op[0]);
    }
  }
  if (s.ret === 'last') return last;
  if (s.ret && typeof s.ret === 'object' && 'value' in s.ret) return build(s.ret.value, st);
  throw new CaseError('bad ret ' + JSON.stringify(s.ret));
}

// ---- zwitch's cases --------------------------------------------------------------------------------------------------

// zwitchHandler is a handler of a zwitch case: a function that logs ["z", id, this, the arguments] and returns its
// spec's value, or (for a spec {"value": spec}) that value itself, which need not be a function.
function zwitchHandler(spec, c, st) {
  if (spec === null) return undefined;
  if (spec.value !== undefined) return build(spec.value, st);
  const s = script(c, spec.fn);
  return function (...args) {
    st.log.push(['z', spec.fn, describe(this, st), args.map(a => describe(a, st))]);
    if (s.throw !== undefined) throw new Error(s.throw);
    return build(s.ret, st);
  };
}

// ---- one run ---------------------------------------------------------------------------------------------------------

function run1() {
  const req = createRequire(path.join(root, 'package.json'));
  const entry = {};
  for (const [pkg, [want]] of Object.entries(PACKAGES)) {
    const dir = path.join(root, 'node_modules', pkg);
    const found = JSON.parse(fs.readFileSync(path.join(dir, 'package.json'), 'utf8')).version;
    if (found !== want) throw new Error('expected ' + pkg + ' ' + want + ', found ' + found);
    entry[pkg] = path.relative(dir, req.resolve(pkg)).split(path.sep).join('/');
    if (path.isAbsolute(entry[pkg]) || entry[pkg].startsWith('..')) throw new Error(pkg + ' was not loaded from ' + dir);
  }
  for (const [importer, deps] of Object.entries(IMPORTS)) {
    const from = createRequire(path.join(root, 'node_modules', importer, 'package.json'));
    for (const dep of deps) {
      const got = path.relative(path.join(root, 'node_modules', dep), from.resolve(dep));
      if (path.isAbsolute(got) || got.startsWith('..')) throw new Error(importer + ' does not import ' + dep + ' from the root');
    }
  }

  const { zwitch } = req('zwitch');
  const { longestStreak } = req('longest-streak');
  const { phrasing } = req('mdast-util-phrasing');
  const toMarkdownModule = req('mdast-util-to-markdown');
  const { toMarkdown, defaultHandlers } = toMarkdownModule;
  const { fromMarkdown } = req('mdast-util-from-markdown');
  const lib = { defaultHandlers };

  const exportsOf = m => Object.keys(m).sort().map(k => [k, typeof m[k],
    typeof m[k] === 'function' ? [m[k].length, m[k].name] : null]);
  const exportList = {
    zwitch: exportsOf(req('zwitch')),
    'longest-streak': exportsOf(req('longest-streak')),
    'mdast-util-phrasing': exportsOf(req('mdast-util-phrasing')),
    'mdast-util-to-markdown': exportsOf(toMarkdownModule),
    defaultHandlers: Object.keys(defaultHandlers).map(k => [k, typeof defaultHandlers[k], defaultHandlers[k].name,
      defaultHandlers[k].length, typeof defaultHandlers[k].peek === 'function']),
  };

  // The default patterns' expressions, which the cases' handlers can reach through the state, to set their lastIndex
  // back to 0 between the cases.
  let defaultPatterns = [];
  let indentLines;
  toMarkdown({ type: 'x' }, { handlers: { x(_, _1, state) { defaultPatterns = state.unsafe.slice(); indentLines = state.indentLines; return ''; } } });
  const resetLastIndex = () => {
    let stale = false;
    for (const p of defaultPatterns) {
      if (p._compiled && p._compiled.lastIndex !== 0) {
        stale = true;
        p._compiled.lastIndex = 0;
      }
    }
    return stale;
  };
  // The expression of indentLines is the module's own (/\r?\n|\r/g), which nothing outside the module reaches; a map
  // function that throws leaves its lastIndex where the search was. resetEol tells whether it was not 0 and sets it
  // back, by indenting a value of line feeds alone: only a search from 0 gives an empty first line, and the search
  // that finds no more line endings sets lastIndex to 0.
  const resetEol = () => {
    let first;
    indentLines('\n\n\n\n', (line, index) => {
      if (index === 0) first = line;
      return '';
    });
    return first !== '';
  };

  const markdown = (tree, options) => {
    try {
      return toMarkdown(tree, options);
    } catch (e) {
      if (e instanceof CaseError) throw e;
      return { t: errorOf(e) };
    }
  };
  const plainOptions = spec => optionsOf(spec, { name: 'options', scripts: {} }, newState(), lib);

  const corpusDocs = Object.entries(parseCases.corpus).filter(([g]) => g !== 'comment').flatMap(([, list]) => list);
  const corpus = cases.optionSets.map(set => corpusDocs.map(doc => {
    const out = JSON.stringify(markdown(fromMarkdown(doc), plainOptions(set.options)));
    return set.full ? out : sha(out);
  }));
  const docs = randomDocuments();
  const random = cases.randomOptionSets.map(set => docs.map(doc =>
    sha(JSON.stringify(markdown(fromMarkdown(doc), plainOptions(set))))));

  const stale = [];
  const staleEol = [];
  const scriptedCases = cases.cases.map(c => {
    const st = newState();
    const out = {};
    try {
      for (const v of c.vals || []) build(v, st);
      const tree = build(c.tree, st);
      const options = c.options === undefined ? undefined : optionsOf(c.options, c, st, lib);
      out.ret = describe(toMarkdown(tree, options), st);
    } catch (e) {
      if (e instanceof CaseError) throw e;
      out.throw = errorOf(e);
    }
    if (!c.overflow) out.log = st.log;
    if (resetLastIndex()) stale.push(c.name);
    if (resetEol()) staleEol.push(c.name);
    return out;
  });

  const zwitchCases = cases.zwitch.map(c => {
    const st = newState();
    const out = { calls: [] };
    for (const v of c.vals || []) build(v, st);
    const options = c.options === null ? undefined : {};
    if (c.options !== null) {
      for (const k of Object.keys(c.options)) {
        if (k === 'handlers') {
          if (c.options.handlers === null) {
            options.handlers = undefined;
          } else {
            options.handlers = {};
            for (const id of Object.keys(c.options.handlers)) options.handlers[id] = zwitchHandler(c.options.handlers[id], c, st);
          }
        } else if (k === 'invalid' || k === 'unknown') {
          options[k] = zwitchHandler(c.options[k], c, st);
        } else {
          throw new CaseError('unknown zwitch option ' + k);
        }
      }
    }
    const one = zwitch(c.key, options);
    out.props = [one.length, one.name, typeof one.handlers, typeof one.invalid, typeof one.unknown];
    for (const call of c.calls) {
      if (call.set) {
        // ["set", property, handlers spec]: one[property] = what the spec builds.
        const [property, spec] = call.set;
        if (property === 'handlers') {
          if (spec === null) {
            one.handlers = undefined;
          } else {
            one.handlers = {};
            for (const id of Object.keys(spec)) one.handlers[id] = zwitchHandler(spec[id], c, st);
          }
        } else {
          one[property] = zwitchHandler(spec, c, st);
        }
        continue;
      }
      try {
        const thisValue = build(call.this, st);
        const args = call.args.map(a => build(a, st));
        out.calls.push({ ret: describe(one.call(thisValue, ...args), st) });
      } catch (e) {
        if (e instanceof CaseError) throw e;
        out.calls.push({ throw: errorOf(e) });
      }
    }
    out.log = st.log;
    return out;
  });

  const valueCase = (c, f) => {
    const st = newState();
    const out = {};
    try {
      for (const v of c.vals || []) build(v, st);
      const args = c.args.map(a => build(a, st));
      out.ret = describe(f(...args), st);
    } catch (e) {
      if (e instanceof CaseError) throw e;
      out.throw = errorOf(e);
    }
    out.log = st.log;
    return out;
  };
  const streaks = cases.longestStreak.map(c => valueCase(c, longestStreak));
  const phrasings = cases.phrasing.map(c => valueCase(c, phrasing));
  const phrasingProps = [phrasing.length, phrasing.name];

  return {
    entry,
    out: {
      exports: exportList,
      corpus,
      randomDocs: sha(JSON.stringify(docs)),
      random,
      cases: scriptedCases,
      staleLastIndex: stale,
      staleEol,
      zwitch: zwitchCases,
      longestStreak: streaks,
      phrasing: phrasings,
      phrasingProps,
    },
  };
}

// emit prints the recording with one entry per line for the long lists.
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

if (mode === '--child') {
  process.stdout.write(JSON.stringify(run1()));
} else {
  const base = Object.assign({}, process.env);
  for (const key of Object.keys(base)) {
    if (key.toUpperCase() === 'NODE_OPTIONS' || key.toUpperCase().startsWith('DEBUG')) delete base[key];
  }
  const [byDefault, development] = [['default', [], 1], ['development', ['--conditions=development'], 2]].map(
    ([condition, flags, column]) => {
      const r = spawnSync(process.execPath, [...flags, __filename, root, path.resolve(casesPath), '--child'],
        { encoding: 'utf8', maxBuffer: 1 << 30, env: base, timeout: 600000 });
      if (r.status !== 0) throw new Error(condition + ' run failed (' + (r.signal || r.status) + '): ' + r.stderr);
      const out = JSON.parse(r.stdout);
      for (const [pkg, want] of Object.entries(PACKAGES)) {
        if (out.entry[pkg] !== want[column]) throw new Error(condition + ' run loaded ' + pkg + '/' + out.entry[pkg] + ', want ' + want[column]);
      }
      return out;
    });
  if (JSON.stringify(byDefault.out) !== JSON.stringify(development.out)) {
    throw new Error('the default and development builds disagree');
  }
  const versions = {};
  for (const [pkg, [version]] of Object.entries(PACKAGES)) versions[pkg] = version;
  const r = byDefault.out;
  process.stdout.write(emit({
    packages: versions,
    recordedWith: { node: process.version },
    exports: r.exports,
    corpus: r.corpus,
    randomDocs: r.randomDocs,
    random: r.random,
    cases: cases.cases.map((c, i) => [c.name, JSON.stringify(r.cases[i])]),
    staleLastIndex: r.staleLastIndex,
    staleEol: r.staleEol,
    zwitch: cases.zwitch.map((c, i) => [c.name, JSON.stringify(r.zwitch[i])]),
    longestStreak: cases.longestStreak.map((c, i) => [c.name, JSON.stringify(r.longestStreak[i])]),
    phrasing: cases.phrasing.map((c, i) => [c.name, JSON.stringify(r.phrasing[i])]),
    phrasingProps: r.phrasingProps,
  }));
}
