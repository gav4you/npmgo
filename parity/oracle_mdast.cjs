// Runs the ORIGINAL mdast-util-from-markdown 2.0.3, mdast-util-to-string 4.0.0 and unist-util-stringify-position
// 4.0.0 against parity/mdast/cases.json and prints what they do, as JSON.
//
// Run: node parity/oracle_mdast.cjs <root> parity/mdast/cases.json > parity/mdast/expected.json
//
// <root> holds a node_modules layout of the three tarballs and of micromark 4.0.2 with the packages it imports (each at
// the version in PACKAGES below; parity/oracle_micromark_parse.cjs's root and these three). Treat the tarballs as
// untrusted data: extract each into its own new, empty directory and run nothing from them except through the oracles:
//   for p in <each name-version of PACKAGES>; do
//     mkdir -p <root>/node_modules/<name> && tar -xzf <name>-<version>.tgz --strip-components=1 -C <root>/node_modules/<name>
//   done
// (GNU tar on Windows needs --force-local for paths like C:/...; @types/mdast and @types/unist, which
// mdast-util-from-markdown also depends on, are types only). The packages are ES modules, loaded by name from <root>
// (require of an ES module), so their "exports" maps apply as they would in an application. mdast-util-from-markdown
// and micromark's packages have a "development" export condition (dev/, which asserts with devlop) beside their
// default one. This script runs itself twice, once under each condition, in child processes started without
// NODE_OPTIONS and DEBUG and stopped after five minutes; checks, for each run, that every package is at its version
// and that <root> resolves it to the build it should; fails unless both runs give the same results where they should
// (everything but the syntax configurations and the scripted cases, which may meet the development build's
// assertions); and prints them once.
//
// The documents are the corpus of parity/micromark-parse/cases.json (its path is the cases' "corpus"), the random
// documents its "random" settings make (made here as parity/oracle_micromark_parse.cjs makes them) and the cases' own.
// Recorded:
//   - corpus: the JSON of the tree of each corpus document (JSON.stringify), or the error's name and message;
//   - random: for each random document, the hash of the JSON of its tree; randomDocs: the hash of the documents;
//   - bytes: the tree of each of the cases' byte strings in the encodings given (or the error);
//   - syntax: for each of the cases' syntax configurations (none, constructs turned off, "percent", a text construct of
//     these cases at %, "dollar", a flow construct at $ whose token ends after its last child, "caret", a flow
//     construct at ^ whose container token is followed by a blank line of its own, and "blank", a flow construct at @
//     that gives blank lines' tokens side by side), the tree of each of its documents
//     (or the error) under the default build, and in syntaxDevelopment what the development build gives where it
//     differs (micromark's development build rejects the dollar construct);
//   - cases: for each scripted case, under each build: what fromMarkdown returns (the tree described as the value
//     language describes values) or throws, and the log the case's scripted mdast extensions write as they run;
//   - positions and toString: for each case, what stringifyPosition and toString return or throw, and every `in`
//     check and read of the case's host objects (Proxies), in order.
// The case language and the description of values are documented in internal/mdastspec/spec.go, which reads both for
// the Go parity tests.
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
// such a mistake fails the Go tests (internal/mdastspec's Fail).
class CaseError extends Error {}

// ---- the value language (see internal/mdastspec/spec.go) ---------------------------------------------------------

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
      return spec.d === null ? Symbol() : Symbol(spec.d);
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

// host is a Proxy that logs every `in` check and every read of a string key, and has the properties it is given and no
// others: the k-th read of a property gives its k-th value, and its last one after them.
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

// ---- the scripted mdast extensions (see internal/mdastspec/spec.go) ------------------------------------------------

// extensionOf builds an item of mdastExtensions from its spec: null, an extension, or an array of them.
function extensionOf(spec, c, st) {
  if (spec === null) return null;
  if (Array.isArray(spec)) return spec.map(s => extensionOf(s, c, st));
  const ext = {};
  for (const key of Object.keys(spec)) {
    const value = spec[key];
    switch (key) {
      case 'canContainEols':
        ext.canContainEols = value;
        break;
      case 'enter':
      case 'exit':
        if (value === null) {
          ext[key] = null;
          break;
        }
        ext[key] = {};
        for (const type of Object.keys(value)) {
          ext[key][type] = value[type] === null ? undefined : handle(value[type], c, st);
        }
        break;
      case 'transforms':
        ext.transforms = value === null ? null : value.map(id => transform(id, c, st));
        break;
      default:
        throw new CaseError('unknown extension key ' + key);
    }
  }
  return ext;
}

function script(c, id) {
  if (!c.scripts || !Object.prototype.hasOwnProperty.call(c.scripts, id)) throw new CaseError(c.name + ': no script ' + id);
  return c.scripts[id];
}

// handle is a handle that logs ["h", id, token type] and runs its script with its this and token.
function handle(id, c, st) {
  const ops = script(c, id);
  return function (token) {
    st.log.push(['h', id, token.type]);
    run.call(this, ops, token, undefined, c, st);
  };
}

// onError is an error handler (OnEnterError or OnExitError) that logs ["e", id, left type or null, right type] and runs
// its script with its this and right as the token.
function onError(id, c, st) {
  const ops = script(c, id);
  return function (left, right) {
    st.log.push(['e', id, left ? left.type : null, right.type]);
    run.call(this, ops, right, undefined, c, st);
  };
}

// transform is a transform that logs ["t", id], runs its script (ops with the tree) and returns what its ret says.
function transform(id, c, st) {
  const t = script(c, id);
  return function (tree) {
    st.log.push(['t', id]);
    run.call(undefined, t.ops, undefined, tree, c, st);
    switch (t.ret) {
      case 'same':
        return tree;
      case 'undef':
        return undefined;
      case 'null':
        return null;
      case 'false':
        return false;
      case 'zero':
        return 0;
      case 'empty':
        return '';
      case 'new':
        return { type: 'root', children: [] };
    }
    throw new CaseError('unknown ret ' + t.ret);
  };
}

const point = p => [p.line, p.column, p.offset];

// isPlain reports whether v is a plain object (a node, of which the stack op logs the type).
const isPlain = v => v !== null && typeof v === 'object' && Object.getPrototypeOf(v) === Object.prototype;

// run runs the ops of a script with this (the context), token and tree (of a transform). Its property reads and calls
// are written as the Go interpreter makes them, so that V8's messages for what goes wrong in them are the same.
function run(ops, token, tree, c, st) {
  for (const op of ops) {
    switch (op[0]) {
      case 'enter':
        this.enter(build(op[1], st), token, op[2] ? onError(op[2], c, st) : undefined);
        break;
      case 'exit': {
        const t = op[2] === 'open' ? this.tokenStack[this.tokenStack.length - 1][0] : token;
        this.exit(t, op[1] ? onError(op[1], c, st) : undefined);
        break;
      }
      case 'buffer':
        this.buffer();
        break;
      case 'resume':
        st.log.push(['resume', describe(this.resume(), st)]);
        break;
      case 'slice':
        st.log.push(['slice', this.sliceSerialize(token, op[1] === true)]);
        break;
      case 'sliceInto':
        this.stack[this.stack.length - op[1]][op[2]] = this.sliceSerialize(token);
        break;
      case 'resumeInto': {
        const value = this.resume();
        this.stack[this.stack.length - op[1]][op[2]] = value;
        break;
      }
      case 'token':
        st.log.push(['token', token.type, point(token.start), point(token.end), token._spread === true]);
        break;
      case 'stack':
        st.log.push(['stack', this.stack.length, this.stack.map(n => (isPlain(n) ? describe(n.type, st) : describe(n, st)))]);
        break;
      case 'tokens':
        st.log.push(['tokens', this.tokenStack.map(t => [t[0].type, t[1] !== undefined])]);
        break;
      case 'data':
        st.log.push(['data', describe(this.data, st)]);
        break;
      case 'top':
        st.log.push(['top', describe(this.stack[this.stack.length - op[1]], st)]);
        break;
      case 'pop':
        this.stack.pop();
        break;
      case 'push':
        this.stack.push(build(op[1], st));
        break;
      case 'set':
        this.stack[this.stack.length - op[1]][op[2]] = build(op[3], st);
        break;
      case 'del':
        delete this.stack[this.stack.length - op[1]][op[2]];
        break;
      case 'setData':
        this.data[op[1]] = build(op[2], st);
        break;
      case 'call': {
        const t = op[3] === 'open' ? this.tokenStack[this.tokenStack.length - 1][0] : token;
        this.config[op[1]][op[2]].call(this, t);
        break;
      }
      case 'throw':
        throw new Error(op[1]);
      case 'setThis':
        this[op[1]] = build(op[2], st);
        break;
      case 'configSet':
        this.config[op[1]][op[2]] = op[3] === null ? undefined : handle(op[3], c, st);
        break;
      case 'configDel':
        delete this.config[op[1]][op[2]];
        break;
      case 'configEol':
        this.config.canContainEols.push(op[1]);
        break;
      case 'configKill':
        this.config[op[1]] = undefined;
        break;
      case 'configTransform':
        this.config.transforms.push(transform(op[1], c, st));
        break;
      case 'tokenPop':
        this.tokenStack.pop();
        break;
      case 'tokenPush':
        this.tokenStack.push([token, op[1] ? onError(op[1], c, st) : undefined]);
        break;
      case 'tree':
        st.log.push(['tree', describe(tree, st)]);
        break;
      case 'setRoot':
        tree[op[1]] = build(op[2], st);
        break;
      default:
        throw new CaseError('unknown op ' + op[0]);
    }
  }
}

// ---- the test syntax extensions ---------------------------------------------------------------------------------

// percent is a text construct at % (37): % value %, where the value is one or more characters that are no % on one
// line; it makes the tokens percent, percentMarker and percentValue.
const percent = {
  text: {
    37: {
      name: 'percent',
      tokenize(effects, ok, nok) {
        return start;
        function start(code) {
          effects.enter('percent');
          effects.enter('percentMarker');
          effects.consume(code);
          effects.exit('percentMarker');
          return valueStart;
        }
        function valueStart(code) {
          if (code === null || code < 0 || code === 37) return nok(code);
          effects.enter('percentValue');
          effects.consume(code);
          return inside;
        }
        function inside(code) {
          if (code === null || code < 0) return nok(code);
          if (code === 37) {
            effects.exit('percentValue');
            effects.enter('percentMarker');
            effects.consume(code);
            effects.exit('percentMarker');
            effects.exit('percent');
            return ok;
          }
          effects.consume(code);
          return inside;
        }
      },
    },
  },
};

// dollar is a flow construct at $ (36): a line that starts with $, which makes the token dollar, holding the token
// dollarMarker of the $ and then the rest of the line, which it takes without a token of its own: dollar ends after its
// last child, which the root's position shows when the document ends there (the compiler takes the end of the
// second-to-last event).
const dollar = {
  flow: {
    36: {
      name: 'dollar',
      tokenize(effects, ok) {
        return start;
        function start(code) {
          effects.enter('dollar');
          effects.enter('dollarMarker');
          effects.consume(code);
          effects.exit('dollarMarker');
          return rest;
        }
        function rest(code) {
          if (code === null || code < -2) {
            effects.exit('dollar');
            return ok(code);
          }
          effects.consume(code);
          return rest;
        }
      },
    },
  },
};

// caret is a flow construct at ^ (94): ^^ at the end of a line, which makes a token of a container's type, blockQuote,
// of the first ^ and a token lineEndingBlank of the second, with nothing between them, which micromark's own constructs
// never give (prepareList reads both types: a container resets its marker, a blank line can make an item spread).
const caret = {
  flow: {
    94: {
      name: 'caret',
      tokenize(effects, ok, nok) {
        return start;
        function start(code) {
          effects.enter('blockQuote');
          effects.consume(code);
          effects.exit('blockQuote');
          return second;
        }
        function second(code) {
          if (code !== 94) return nok(code);
          effects.enter('lineEndingBlank');
          effects.consume(code);
          effects.exit('lineEndingBlank');
          return end;
        }
        function end(code) {
          return code === null || code < -2 ? ok(code) : nok(code);
        }
      },
    },
  },
};

// blank is a flow construct at @ (64): a line of one or more @, each a token lineEndingBlank of its own with nothing
// between them, which micromark's own constructs never give (prepareList forgets an item's marker at a blank line:
// only a second blank line right after one at the marker shows that).
const blank = {
  flow: {
    64: {
      name: 'blank',
      tokenize(effects, ok, nok) {
        return start;
        function start(code) {
          effects.enter('lineEndingBlank');
          effects.consume(code);
          effects.exit('lineEndingBlank');
          return more;
        }
        function more(code) {
          if (code === 64) return start(code);
          return code === null || code < -2 ? ok(code) : nok(code);
        }
      },
    },
  },
};

// syntaxOf is micromark's extensions for a syntax configuration: {"disable": [names]}, {"percent": true}, {"dollar":
// true}, {"caret": true}, {"blank": true}, or several of them (none: no extensions).
function syntaxOf(s) {
  const extensions = [];
  if (s.disable) extensions.push({ disable: { null: s.disable } });
  if (s.percent) extensions.push(percent);
  if (s.dollar) extensions.push(dollar);
  if (s.caret) extensions.push(caret);
  if (s.blank) extensions.push(blank);
  return extensions;
}

function documentOf(doc) {
  if (typeof doc === 'string') return [doc, undefined];
  return [Buffer.from(doc.hex, 'hex'), doc.encoding === null ? undefined : doc.encoding];
}

// ---- one run ---------------------------------------------------------------------------------------------------

function run1() {
  const req = createRequire(path.join(root, 'package.json'));
  const entry = {};
  for (const [name, [want]] of Object.entries(PACKAGES)) {
    const dir = path.join(root, 'node_modules', name);
    const found = JSON.parse(fs.readFileSync(path.join(dir, 'package.json'), 'utf8')).version;
    if (found !== want) throw new Error('expected ' + name + ' ' + want + ', found ' + found);
    entry[name] = path.relative(dir, req.resolve(name)).split(path.sep).join('/');
    if (path.isAbsolute(entry[name]) || entry[name].startsWith('..')) throw new Error(name + ' was not loaded from ' + dir);
  }
  const { fromMarkdown } = req('mdast-util-from-markdown');
  const { toString } = req('mdast-util-to-string');
  const { stringifyPosition } = req('unist-util-stringify-position');

  const json = (value, encoding, options) => {
    try {
      return JSON.stringify(fromMarkdown(value, encoding, options));
    } catch (e) {
      return { t: errorOf(e) };
    }
  };

  const corpus = Object.entries(parseCases.corpus).filter(([g]) => g !== 'comment').flatMap(([, list]) => list)
    .map(doc => json(doc));
  const docs = randomDocuments();
  const random = docs.map(doc => sha(JSON.stringify(fromMarkdown(doc))));
  const bytes = cases.bytes.map(b => json(...documentOf(b)));
  const syntax = cases.syntax.map(s => s.docs.map(doc => json(...documentOf(doc), { extensions: syntaxOf(s) })));

  const scripted = cases.cases.map(c => {
    const st = newState();
    const out = { log: st.log };
    try {
      const options = {};
      if (c.syntax) options.extensions = syntaxOf(c.syntax);
      if (c.mdast !== undefined) options.mdastExtensions = c.mdast.map(s => extensionOf(s, c, st));
      out.tree = describe(fromMarkdown(c.doc, options), st);
    } catch (e) {
      if (e instanceof CaseError) throw e;
      out.throw = errorOf(e);
    }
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
    if (!c.overflow) out.log = st.log;
    return out;
  };
  const positions = cases.positions.map(c => valueCase(c, stringifyPosition));
  const strings = cases.toString.map(c => valueCase(c, toString));

  return {
    entry,
    same: { corpus, randomDocs: sha(JSON.stringify(docs)), random, bytes, positions, toString: strings },
    syntax,
    scripted,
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
  for (const name of Object.keys(base)) {
    if (name.toUpperCase() === 'NODE_OPTIONS' || name.toUpperCase().startsWith('DEBUG')) delete base[name];
  }
  const [byDefault, development] = [['default', [], 1], ['development', ['--conditions=development'], 2]].map(
    ([condition, flags, column]) => {
      const r = spawnSync(process.execPath, [...flags, __filename, root, path.resolve(casesPath), '--child'],
        { encoding: 'utf8', maxBuffer: 1 << 30, env: base, timeout: 300000 });
      if (r.status !== 0) throw new Error(condition + ' run failed (' + (r.signal || r.status) + '): ' + r.stderr);
      const out = JSON.parse(r.stdout);
      for (const [name, want] of Object.entries(PACKAGES)) {
        if (out.entry[name] !== want[column]) throw new Error(condition + ' run loaded ' + name + '/' + out.entry[name] + ', want ' + want[column]);
      }
      return out;
    });
  if (JSON.stringify(byDefault.same) !== JSON.stringify(development.same)) {
    throw new Error('the default and development builds disagree');
  }
  const versions = {};
  for (const [name, [version]] of Object.entries(PACKAGES)) versions[name] = version;
  const r = byDefault.same;
  process.stdout.write(emit({
    packages: versions,
    recordedWith: { node: process.version },
    corpus: r.corpus,
    randomDocs: r.randomDocs,
    random: r.random,
    bytes: r.bytes,
    syntax: byDefault.syntax,
    // Where the development build gives another tree or error for a document of the syntax configurations: [index of
    // the configuration, index of the document, what it gives] (micromark's development build asserts what a
    // construct must not do, such as consuming after a child token has closed, which the dollar construct does).
    syntaxDevelopment: byDefault.syntax.flatMap((list, i) => list.flatMap((value, j) =>
      JSON.stringify(value) === JSON.stringify(development.syntax[i][j]) ? [] : [[i, j, development.syntax[i][j]]])),
    cases: cases.cases.map((c, i) => [c.name, byDefault.scripted[i], development.scripted[i]]),
    positions: cases.positions.map((c, i) => [c.name, r.positions[i]]),
    toString: cases.toString.map((c, i) => [c.name, r.toString[i]]),
  }));
}
