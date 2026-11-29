// Runs the ORIGINAL micromark 4.0.2 (parse, preprocess, postprocess) with micromark-core-commonmark 2.0.3, its
// factories and micromark-util-subtokenize 2.1.0 against parity/micromark-parse/cases.json and prints what they do,
// as JSON.
//
// Run: node parity/oracle_micromark_parse.cjs <root> parity/micromark-parse/cases.json > parity/micromark-parse/expected.json
//
// <root> holds a node_modules layout of micromark 4.0.2 and the packages it imports (each at the version in PACKAGES
// below). Treat the tarballs as untrusted data: extract each into its own new, empty directory and run nothing from
// them except through this oracle:
//   for p in <each name-version of PACKAGES>; do
//     mkdir -p <root>/node_modules/<name> && tar -xzf <name>-<version>.tgz --strip-components=1 -C <root>/node_modules/<name>
//   done
// (GNU tar on Windows needs --force-local for paths like C:/...). The packages are ES modules, loaded by name from
// <root> (require of an ES module), so their "exports" maps apply as they would in an application. Most have a
// "development" export condition (dev/, which asserts with devlop and, in micromark, writes debug lines) beside their
// default one. This script runs itself twice, once under each condition, in child processes started without
// NODE_OPTIONS and stopped after five minutes; checks, for each run, that every package that loads (PACKAGES: 20
// under the default condition, and devlop, dequal, debug, ms and micromark-util-symbol besides under the development
// one) is at its version and that <root> resolves it to the build it should; fails unless both runs give the same
// results where they should; and prints them once. The development run has DEBUG=micromark, DEBUG_HIDE_DATE=1 and
// DEBUG_COLORS=0, and records micromark's debug lines.
//
// Recorded:
//   - constructs: parse().constructs, each hook's record with its keys in order and, for each key, the constructs
//     (by name; "resolveText" for the text resolver, "#n" for an unnamed one) or values (codes, names);
//   - corpus: the events of each document of the cases' corpus after parse, write and postprocess: one line per event
//     (see eventLines) and, for each enter event, its token serialized (sliceSerialize of its context), with the
//     serialization with tabs expanded where it differs, and the number of its chunks (sliceStream); corpusRaw: the
//     hash of the events the document tokenizer gives, before postprocess;
//   - random: seeded pseudo-random documents made of the cases' alphabet, with a hash of their events (see digest);
//   - disable: for each configuration of names to turn off, the hash of the events of each corpus document;
//     disableSome: the same for the configurations over chosen documents of the cases;
//   - neverReturns: for each such case, "never returns" when it does not return within three seconds under either
//     build (both are checked, in child processes, and must agree), or the hash of its events (turning lineEnding off
//     makes micromark-util-subtokenize loop forever on text that goes on after a line ending);
//   - extensions: for named test extensions (built the same way by the Go tests), the hash of the events of each of
//     the cases' documents, or the error;
//   - streams: each corpus document written in parts (the parts split at seeded places: in UTF-16 code units, not
//     within a surrogate pair, and in UTF-8 bytes, anywhere), with the hash of the events;
//   - preprocess: the chunks each call of the cases' programs returns (strings, and bytes in the encodings given);
//   - decode: seeded pseudo-random byte strings preprocessed, with the chunks;
//   - misuse: what the cases' misuses of the API, and uses of the tokenizer's own API (skipMidLine), do under each
//     build (the events, or the error's name and message);
//   - interrupt: what a construct tried through effects.interrupt reads from its context (interrupt, previous and
//     the number of events, before and after a consume), on the cases' interrupt documents;
//   - debug: for the corpus and the random documents, the number of debug lines of the development build and their
//     hash (the default build writes none).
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
  // micromark's index loads its HTML compiler too, and with it these two.
  'micromark-util-encode': ['2.0.1', 'index.js', 'index.js'],
  'micromark-util-html-tag-name': ['2.0.1', 'index.js', 'index.js'],
  'micromark-util-normalize-identifier': ['2.0.1', 'index.js', 'dev/index.js'],
  'micromark-util-resolve-all': ['2.0.1', 'index.js', 'index.js'],
  'micromark-util-sanitize-uri': ['2.0.1', 'index.js', 'dev/index.js'],
  'micromark-util-subtokenize': ['2.1.0', 'index.js', 'dev/index.js'],
  'micromark-util-symbol': ['2.0.1', 'lib/default.js', 'lib/default.js'],
  'decode-named-character-reference': ['1.3.0', 'index.js', 'index.js'],
  'character-entities': ['2.0.2', 'index.js', 'index.js'],
  // What only the development builds load (the default ones have the asserts, the debug calls and
  // micromark-util-symbol's tables compiled out): devlop with its dequal, and debug with its ms. They are resolved
  // and checked under both conditions (dequal as require resolves it; devlop imports its dist/index.mjs).
  devlop: ['1.1.0', 'lib/default.js', 'lib/development.js'],
  dequal: ['2.0.3', 'dist/index.js', 'dist/index.js'],
  debug: ['4.4.3', 'src/index.js', 'src/index.js'],
  ms: ['2.1.3', 'index.js', 'index.js'],
};

const [rootArg, casesPath, mode] = process.argv.slice(2);
const root = path.resolve(rootArg);
const cases = JSON.parse(fs.readFileSync(path.resolve(casesPath), 'utf8'));

// A small seeded generator (mulberry32), so that the recording is the same on every run.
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

const sha = s => crypto.createHash('sha256').update(s).digest('hex').slice(0, 16);

// pt is a point as a line of the recording: line:column:offset:_index:_bufferIndex, or "none".
const pt = p => (p ? [p.line, p.column, p.offset, p._index, p._bufferIndex].join(':') : 'none');

// FLAGS are the token fields whose truth each event line records, with their letters.
const FLAGS = [
  ['_container', 'C'], ['_open', 'O'], ['_close', 'X'], ['_loose', 'L'], ['_inactive', 'I'], ['_balanced', 'B'],
  ['_isInFirstContentOfListItem', 'F'], ['_contentTypeTextTrailing', 'T'], ['_tokenizer', 'K'], ['previous', 'P'],
  ['next', 'N'],
];

// eventLines describes events: for an enter, "e <token> <type> <start> <end> <contentType|-> <flags|-> <context>",
// and for an exit, "x <token> <context>", where tokens and contexts are numbered in the order they first appear; and
// the text of each enter's token (sliceSerialize of the event's context, or "!" and the error's message), with the
// texts with tabs expanded where they differ ([index, text]), and the number of chunks of each enter's token
// (sliceStream's length, or "!" and the error's message).
function eventLines(events) {
  const tokens = new Map();
  const contexts = new Map();
  const id = (map, v) => {
    if (!map.has(v)) map.set(v, map.size);
    return map.get(v);
  };
  const lines = [];
  const texts = [];
  const expanded = [];
  const counts = [];
  for (const [kind, token, context] of events) {
    const t = id(tokens, token);
    const c = id(contexts, context);
    if (kind === 'enter') {
      const flags = FLAGS.filter(([k]) => token[k]).map(([, f]) => f).join('');
      lines.push(['e', t, token.type, pt(token.start), pt(token.end), token.contentType || '-', flags || '-', c].join(' '));
      let text;
      let wide;
      try {
        text = context.sliceSerialize(token);
        wide = context.sliceSerialize(token, true);
      } catch (e) {
        text = '!' + e.message;
        wide = text;
      }
      if (wide !== text) expanded.push([texts.length, wide]);
      texts.push(text);
      try {
        counts.push(String(context.sliceStream(token).length));
      } catch (e) {
        counts.push('!' + e.message);
      }
    } else {
      lines.push(['x', t, c].join(' '));
    }
  }
  return { lines, texts, expanded, counts };
}

// digest is the hash of what eventLines describes: the lines, then each text as its length (UTF-16 code units), a
// colon and the text, then each expanded text the same way after its index, then the numbers of chunks, all joined
// with line feeds (an empty line between the parts).
function digest(d) {
  const parts = [...d.lines, '', ...d.texts.map(t => t.length + ':' + t), '', ...d.expanded.map(([i, t]) => i + ' ' + t.length + ':' + t), '', ...d.counts];
  return sha(parts.join('\n'));
}

// pair is what the children record of the events of a hashed case: the digest (h), and the hash of the event lines
// alone (l), with which the parent checks that the builds give the same events where their texts differ.
const pair = d => ({ h: digest(d), l: sha(d.lines.join('\n')) });

function randomDocuments() {
  const r = rng(cases.random.seed);
  const alphabet = cases.random.alphabet;
  const docs = [];
  for (let i = 0; i < cases.random.count; i++) {
    const n = 1 + Math.floor(r() * cases.random.maxTokens);
    let s = '';
    for (let j = 0; j < n; j++) s += alphabet[Math.floor(r() * alphabet.length)];
    docs.push(s);
  }
  return docs;
}

// splits gives seeded split points for each corpus document: in UTF-16 code units (moved past the low surrogate when
// they fall within a pair) and in UTF-8 bytes.
function streamSplits(corpus) {
  const r = rng(cases.streams.seed);
  return corpus.map(doc => {
    const bytes = Buffer.from(doc, 'utf8').length;
    const pick = (n, inPair) => {
      const k = 1 + Math.floor(r() * cases.streams.maxSplits);
      const at = [];
      for (let i = 0; i < k; i++) {
        let p = Math.floor(r() * (n + 1));
        if (inPair && inPair(p)) p++;
        at.push(p);
      }
      return at.sort((a, b) => a - b);
    };
    const inPair = p => p > 0 && p < doc.length && /[\uD800-\uDBFF]/.test(doc[p - 1]) && /[\uDC00-\uDFFF]/.test(doc[p]);
    return { units: pick(doc.length, inPair), bytes: pick(bytes) };
  });
}

function randomBytes() {
  const r = rng(cases.decode.seed);
  const pool = cases.decode.pool.map(h => Buffer.from(h, 'hex'));
  const out = [];
  for (let i = 0; i < cases.decode.count; i++) {
    const n = 1 + Math.floor(r() * cases.decode.maxParts);
    const parts = [];
    for (let j = 0; j < n; j++) parts.push(pool[Math.floor(r() * pool.length)]);
    out.push(Buffer.concat(parts).toString('hex'));
  }
  return out;
}

// value builds a value of a preprocess call: {"s": string}, {"b": hex}, {"u": true} (undefined) or {"n": number}.
function value(spec) {
  if ('s' in spec) return spec.s;
  if ('b' in spec) return new Uint8Array(Buffer.from(spec.b, 'hex'));
  if ('u' in spec) return undefined;
  if ('n' in spec) return spec.n;
  throw new Error('bad value ' + JSON.stringify(spec));
}

const describeError = e => ({ t: [e.name, String(e.message).split('\n')[0]] });

function run(condition) {
  const req = createRequire(path.join(root, 'package.json'));
  const entry = {};
  for (const [name, [want]] of Object.entries(PACKAGES)) {
    const dir = path.join(root, 'node_modules', name);
    const found = JSON.parse(fs.readFileSync(path.join(dir, 'package.json'), 'utf8')).version;
    if (found !== want) throw new Error('expected ' + name + ' ' + want + ', found ' + found);
    entry[name] = path.relative(dir, req.resolve(name)).split(path.sep).join('/');
    if (path.isAbsolute(entry[name]) || entry[name].startsWith('..')) throw new Error(name + ' was not loaded from ' + dir);
  }
  const { parse, postprocess, preprocess } = req('micromark');
  const { markdownLineEnding } = req('micromark-util-character');

  // Debug lines, captured from standard error while a document is parsed.
  let captured = null;
  const stderrWrite = process.stderr.write.bind(process.stderr);
  process.stderr.write = (chunk, ...rest) => {
    if (captured) {
      captured.push(String(chunk));
      return true;
    }
    return stderrWrite(chunk, ...rest);
  };
  const withDebug = f => {
    captured = [];
    try {
      f();
    } finally {
      const text = captured.join('');
      captured = null;
      const lines = text === '' ? [] : text.replace(/\n$/, '').split('\n');
      return [lines.length, sha(lines.join('\n'))];
    }
  };

  const events = (doc, options) => postprocess(parse(options).document().write(preprocess()(doc, undefined, true)));

  // constructs: parse().constructs described.
  const resolveText = parse().constructs.insideSpan.null[1];
  const unnamed = new Map();
  const describe = v => {
    if (v === resolveText) return 'resolveText';
    if (v && typeof v === 'object' && 'tokenize' in v) {
      if (v.name) return v.name;
      if (!unnamed.has(v)) unnamed.set(v, '#' + unnamed.size);
      return unnamed.get(v);
    }
    return v;
  };
  const constructs = Object.entries(parse().constructs).map(([hook, rec]) => [
    hook,
    Object.entries(rec).map(([code, list]) => [code, list.map(describe)]),
  ]);

  const corpusGroups = Object.entries(cases.corpus).filter(([g]) => g !== 'comment');
  const corpus = corpusGroups.flatMap(([, list]) => list);

  // The corpus's events, and also those the document tokenizer gives before postprocess (whose positions of container
  // exits, for one, postprocess changes).
  const debugCorpus = [];
  const corpusRaw = [];
  const corpusEvents = corpus.map(doc => {
    let d;
    debugCorpus.push(withDebug(() => {
      const raw = parse().document().write(preprocess()(doc, undefined, true));
      corpusRaw.push(pair(eventLines(raw)));
      d = eventLines(postprocess(raw));
    }));
    return d;
  });

  const randomDocs = randomDocuments();
  const debugRandom = [];
  const random = randomDocs.map(doc => {
    let h;
    debugRandom.push(withDebug(() => { h = pair(eventLines(events(doc))); }));
    return h;
  });

  const disable = cases.disable.map(names => corpus.map(doc => pair(eventLines(events(doc, { extensions: [{ disable: { null: names } }] })))));
  const disableSome = cases.disableSome.map(({ names, docs }) =>
    docs.map(doc => pair(eventLines(events(doc, { extensions: [{ disable: { null: names } }] })))));

  const splits = streamSplits(corpus);
  const streams = corpus.map((doc, i) => {
    const s = splits[i];
    const byUnits = () => {
      const pre = preprocess();
      const tokenizer = parse().document();
      let from = 0;
      let out;
      for (const at of s.units) {
        out = tokenizer.write(pre(doc.slice(from, at), undefined, false));
        if (out.length !== 0) throw new Error('events before the end');
        from = at;
      }
      out = tokenizer.write(pre(doc.slice(from), undefined, true));
      return pair(eventLines(postprocess(out)));
    };
    const byBytes = () => {
      const bytes = Buffer.from(doc, 'utf8');
      const pre = preprocess();
      const tokenizer = parse().document();
      let from = 0;
      for (const at of s.bytes) {
        tokenizer.write(pre(new Uint8Array(bytes.subarray(from, at)), 'utf8', false));
        from = at;
      }
      return pair(eventLines(postprocess(tokenizer.write(pre(new Uint8Array(bytes.subarray(from)), 'utf8', true)))));
    };
    return [s.units, byUnits(), s.bytes, byBytes()];
  });

  const chunksOf = list => list.map(c => (typeof c === 'string' ? c : c));
  const preprocessed = cases.preprocess.map(program => {
    const pre = preprocess();
    return program.map(([spec, encoding, end]) => {
      try {
        return { r: chunksOf(pre(value(spec), encoding === null ? undefined : encoding, end)) };
      } catch (e) {
        return describeError(e);
      }
    });
  });

  const decodeInputs = randomBytes();
  const decode = decodeInputs.map(hex => preprocess()(new Uint8Array(Buffer.from(hex, 'hex')), undefined, true));

  // Misuses of the API, through test-only constructs with anonymous states, as the facts probe has them.
  const textAt42 = (name, tokenize) => ({ text: { 42: { name, tokenize } } });
  // hand is the events of doc with the parser's constructs changed by edit.
  const hand = (doc, edit) => {
    const parser = parse();
    edit(parser.constructs);
    return eventLines(postprocess(parser.document().write(preprocess()(doc, undefined, true))));
  };
  const misuses = {
    writeAfterEof() {
      const doc = parse().document();
      doc.write(preprocess()('a', undefined, true));
      return doc.write(preprocess()('b', undefined, true)).length;
    },
    exitWithoutOpen() {
      const ext = textAt42('bad', (effects, ok) => code => { effects.exit('nothing'); return ok(code); });
      return eventLines(events('a*b', { extensions: [ext] }));
    },
    consumeTwice() {
      const ext = textAt42('twice', (effects, ok) => code => {
        effects.enter('x');
        effects.consume(code);
        effects.consume(code);
        effects.exit('x');
        return ok;
      });
      return eventLines(events('a*b', { extensions: [ext] }));
    },
    emptyToken() {
      const ext = textAt42('empty', (effects, ok) => code => { effects.enter('x'); effects.exit('x'); return ok(code); });
      return eventLines(events('a*b', { extensions: [ext] }));
    },
    emptyType() {
      const ext = textAt42('emptyType', (effects, ok) => code => {
        effects.enter('');
        effects.consume(code);
        effects.exit('');
        return ok;
      });
      return eventLines(events('a*b', { extensions: [ext] }));
    },
    exitMismatch() {
      const ext = textAt42('mismatch', (effects, ok) => code => {
        effects.enter('x');
        effects.consume(code);
        effects.exit('y');
        return ok;
      });
      return eventLines(events('a*b', { extensions: [ext] }));
    },
    postprocessEmpty() {
      return postprocess([]).length;
    },
    consumeOutside() {
      const ext = textAt42('outside', (effects, ok) => code => {
        effects.consume(code);
        return ok;
      });
      return eventLines(events('a*b', { extensions: [ext] }));
    },
    enterEmptyThenNok() {
      const ext = textAt42('enterEmpty', (effects, ok, nok) => code => {
        effects.enter('');
        return nok(code);
      });
      return eventLines(events('a*b', { extensions: [ext] }));
    },
    // A construct that says nok, consumes, and says nok again: the first restore made the stored point the current
    // one, which the consume then moved, so the second restore leaves the tokenizer where the consume put it.
    nokConsumeNok() {
      const ext = textAt42('twice', (effects, ok, nok) => code => {
        nok(code);
        effects.consume(code);
        return nok(code);
      });
      return eventLines(events('*a*', { extensions: [ext] }));
    },
    // The attention construct at two codes of its own that are not ASCII (U+2022 and U+2023, whose UTF-8 starts with
    // the same byte): a sequence of one opens and a sequence of the other does not close it, as their first code
    // units differ. The development build asserts that the code is an asterisk or an underscore.
    attentionAtOtherCodes() {
      const { attention } = req('micromark-core-commonmark');
      return eventLines(events('\u2022a\u2023 \u2022b\u2022', { extensions: [{ text: { 8226: attention, 8227: attention } }] }));
    },
    // A flow construct that takes all up to the end, line endings too, as one token of text: its text then has more
    // line endings than it has tokens, and subtokenize goes past the last token.
    tokenAcrossLines() {
      const ext = {
        flow: {
          58: {
            name: 'all',
            tokenize(effects, ok) {
              function rest(code) {
                if (code === null) {
                  effects.exit('allContent');
                  return ok(code);
                }
                effects.consume(code);
                return rest;
              }
              return code => {
                effects.enter('allMarker');
                effects.consume(code);
                effects.exit('allMarker');
                effects.enter('allContent', { contentType: 'text' });
                return rest;
              };
            },
          },
        },
      };
      return eventLines(events(':a\nb\n', { extensions: [ext] }));
    },
    // A construct at the start of content whose resolveTo gives a new array: subtokenize holds the array that the
    // content tokenizer had before, finds fewer line endings in it than the content has lines, and so gives no jump
    // from the first line's event (its loop then ends, on an index that is undefined).
    resolveToNewArray() {
      const ext = {
        contentInitial: {
          36: {
            name: 'first',
            resolveTo: all => all.slice(),
            tokenize(effects, ok) {
              return code => {
                effects.enter('first');
                effects.consume(code);
                effects.exit('first');
                return ok;
              };
            },
          },
        },
      };
      return eventLines(events('> $\n> a', { extensions: [ext] }));
    },
    // The parser's constructs changed by hand to what parse never makes (a hook or a list that is not there, null, a
    // string or a number for a list), and a value that is not a construct in an extension's list: the TypeErrors the
    // default build throws where the development build asserts, and what a string does (its includes takes the names
    // it contains).
    handNoDisable() {
      return hand('a', constructs => { delete constructs.disable; });
    },
    handNoInsideSpan() {
      return hand('*a*', constructs => { delete constructs.insideSpan; });
    },
    handNoInsideSpanList() {
      return hand('*a*', constructs => { delete constructs.insideSpan.null; });
    },
    handNoInsideSpanListAtLabelEnd() {
      return hand('[a](b)', constructs => { delete constructs.insideSpan.null; });
    },
    handNoAttentionMarkersList() {
      return hand('a* b', constructs => { delete constructs.attentionMarkers.null; });
    },
    handNullAttentionMarkers() {
      return hand('a* b', constructs => { constructs.attentionMarkers = null; });
    },
    handNullFlow() {
      return hand('a', constructs => { constructs.flow = null; });
    },
    handDisableString() {
      return hand('    a *b* `c`', constructs => { constructs.disable.null = 'codeIndented,attention'; });
    },
    handDisableNumber() {
      return hand('a', constructs => { constructs.disable.null = 5; });
    },
    handTextString() {
      return hand('a*b', constructs => { constructs.text[42] = 'x'; });
    },
    stringInAList() {
      return eventLines(events('a~b', { extensions: [{ text: { 126: 'x' } }] }));
    },
    // More of the same. The list that attention reads: a string (its includes takes the codes whose digits it
    // contains: 12, a form feed, in '126', and the end, null, in 'null'), a number (which has no includes), and
    // values in the list that are not codes (null there is the end's code). The names in a string that the
    // constructs read (codeIndented in 'xcodeIndentedx'). A list of names that is not there. Values in insideSpan's
    // list that are not constructs, and null there and in a list of text's.
    handAttentionMarkersString() {
      const doc = 'a ~*b\n\n' + String.fromCharCode(12) + '*c';
      return hand(doc, constructs => { constructs.attentionMarkers.null = '126'; });
    },
    handAttentionMarkersStringOfNull() {
      return hand('*a\n\nb*', constructs => { constructs.attentionMarkers.null = 'null'; });
    },
    handAttentionMarkersNumber() {
      return hand('a* b', constructs => { constructs.attentionMarkers.null = 5; });
    },
    handAttentionMarkersOfOtherValues() {
      return hand('*a\n\nb*', constructs => { constructs.attentionMarkers.null.push(undefined, '42', true, null); });
    },
    handAttentionMarkersOfNoCodes() {
      return hand('*a\n\nb*\n\nc* d', constructs => { constructs.attentionMarkers.null.push(undefined, 'null', false, NaN); });
    },
    handDisableStringInConstructs() {
      const doc = 'a\n     b\n\n>     c\n\n-     d\n\n     ```\n     e\n\nf <b\n     g>';
      return hand(doc, constructs => { constructs.disable.null = 'xcodeIndentedx'; });
    },
    handNoDisableList() {
      return hand('a', constructs => { delete constructs.disable.null; });
    },
    stringInInsideSpan() {
      return eventLines(events('*a*', { extensions: [{ insideSpan: { null: ['x'] } }] }));
    },
    handNullInInsideSpan() {
      return hand('*a*', constructs => { constructs.insideSpan.null.push(null); });
    },
    handNullInATextList() {
      return hand('a~b', constructs => { constructs.text[126] = [null]; });
    },
    handTextNumber() {
      return hand('a*b', constructs => { constructs.text[42] = 5; });
    },
    // Attempts of what the tokenizer's own callers never give: a record made by hand whose null key holds one
    // construct, a record with nothing for the code and no state to go to, undefined and null in a list, a construct
    // whose tokenize is not there, and one whose tokenize returns nothing.
    attemptOfARecordByHand() {
      const inner = { tokenize: (effects, ok) => code => { effects.enter('x'); effects.consume(code); effects.exit('x'); return ok; } };
      const ext = textAt42('record', (effects, ok, nok) => effects.attempt({ null: inner }, ok, nok));
      return eventLines(events('a*b', { extensions: [ext] }));
    },
    attemptOfNothing() {
      const ext = textAt42('nothing', (effects, ok) => effects.attempt({}, ok));
      return eventLines(events('a*b', { extensions: [ext] }));
    },
    undefinedInAnAttempt() {
      const ext = textAt42('list', (effects, ok, nok) => effects.attempt([undefined], ok, nok));
      return eventLines(events('a*b', { extensions: [ext] }));
    },
    nullInAnAttempt() {
      const ext = textAt42('list', (effects, ok, nok) => effects.attempt([null], ok, nok));
      return eventLines(events('a*b', { extensions: [ext] }));
    },
    constructWithoutTokenize() {
      return eventLines(events('a*b', { extensions: [{ text: { 42: { name: 'x', tokenize: undefined } } }] }));
    },
    tokenizeReturnsNothing() {
      return eventLines(events('a*b', { extensions: [textAt42('x', () => undefined)] }));
    },
    // A consume outside any token with no event before it: the development build's assert reads the last event.
    consumeOutsideAtTheStart() {
      const ext = textAt42('outside', (effects, ok) => code => {
        effects.consume(code);
        return ok;
      });
      return eventLines(events('*b', { extensions: [ext] }));
    },
    // Containers (constructs of the document) without an exit and without a continuation.
    containerWithoutExit() {
      const tokenize = (effects, ok) => code => { effects.enter('c'); effects.consume(code); effects.exit('c'); return ok; };
      const ext = { document: { 37: { name: 'c', tokenize, continuation: { tokenize: (effects, ok, nok) => nok } } } };
      return eventLines(events('%a', { extensions: [ext] }));
    },
    containerWithoutContinuation() {
      const tokenize = (effects, ok) => code => { effects.enter('c'); effects.consume(code); effects.exit('c'); return ok; };
      const ext = { document: { 37: { name: 'c', tokenize, exit() {} } } };
      return eventLines(events('%a\nb', { extensions: [ext] }));
    },
    // A token whose content type has no tokenizer.
    bogusContentType() {
      const ext = textAt42('bogus', (effects, ok) => code => {
        effects.enter('x', { contentType: 'bogus' });
        effects.consume(code);
        effects.exit('x');
        return ok;
      });
      return eventLines(events('a*b', { extensions: [ext] }));
    },
    // sliceSerialize of tokens made by hand, in a document of the chunks "a", a tab (-2, -1, -1), "b" and the end:
    // at no chunk, at a code, at the end, from a code (which is dropped) to within a string, and to within a code and
    // the end.
    sliceSerializeOfNoChunk() {
      const tokenizer = parse().document();
      tokenizer.write(preprocess()('a\tb', undefined, true));
      return tokenizer.sliceSerialize({ start: { _index: 6, _bufferIndex: 0 }, end: { _index: 6, _bufferIndex: 1 } });
    },
    sliceSerializeOfACode() {
      const tokenizer = parse().document();
      tokenizer.write(preprocess()('a\tb', undefined, true));
      return tokenizer.sliceSerialize({ start: { _index: 1, _bufferIndex: 0 }, end: { _index: 1, _bufferIndex: 1 } });
    },
    sliceSerializeOfTheEnd() {
      const tokenizer = parse().document();
      tokenizer.write(preprocess()('a\tb', undefined, true));
      return tokenizer.sliceSerialize({ start: { _index: 5, _bufferIndex: 0 }, end: { _index: 5, _bufferIndex: 1 } });
    },
    sliceSerializeFromACode() {
      const tokenizer = parse().document();
      tokenizer.write(preprocess()('a\tb', undefined, true));
      return tokenizer.sliceSerialize({ start: { _index: 1, _bufferIndex: 0 }, end: { _index: 4, _bufferIndex: 1 } });
    },
    sliceSerializeToACode() {
      const tokenizer = parse().document();
      tokenizer.write(preprocess()('a\tb', undefined, true));
      return tokenizer.sliceSerialize({ start: { _index: 0, _bufferIndex: 0 }, end: { _index: 1, _bufferIndex: 1 } });
    },
    sliceSerializeToTheEnd() {
      const tokenizer = parse().document();
      tokenizer.write(preprocess()('a\tb', undefined, true));
      return tokenizer.sliceSerialize({ start: { _index: 4, _bufferIndex: 0 }, end: { _index: 5, _bufferIndex: 1 } });
    },
    // Codes written by hand that preprocess never gives: one past 0xFFFF, which sliceSerialize takes as
    // String.fromCharCode does (it wraps: 65634 is "b"), and NaN (U+0000 there), which the development build's
    // asserts take for a code that was not expected (NaN equals nothing). A code below the line endings' (-7) counts
    // as a line ending and wraps too (U+FFF9) in the document tokenizer's events; postprocess never returns on them,
    // under either build, so they are recorded as the tokenizer gives them.
    otherCodesWritten() {
      return eventLines(postprocess(parse().document().write(['a', 65634, 'c', null])));
    },
    negativeCodeWritten() {
      return eventLines(parse().document().write(['a', -7, 'c', null]));
    },
    nanWritten() {
      return eventLines(postprocess(parse().document().write(['a', NaN, null])));
    },
    // A construct that removes an event and says nok: the restore sets the events' length past their end, which
    // leaves a hole, as the construct tried after it finds (it puts the event back: a resolver that reads a hole
    // throws).
    eventsShortenedThenNok() {
      let removed;
      const shorten = {
        name: 'shorten',
        tokenize(effects, ok, nok) {
          const self = this;
          return code => { removed = self.events.pop(); return nok(code); };
        },
      };
      const look = {
        name: 'look',
        tokenize(effects, ok) {
          const self = this;
          return code => {
            const last = self.events.length - 1;
            const type = 'events' + self.events.length + (self.events[last] === undefined ? 'undefined' : 'event');
            self.events[last] = removed;
            effects.enter(type);
            effects.consume(code);
            effects.exit(type);
            return ok;
          };
        },
      };
      return eventLines(events('a*b', { extensions: [{ text: { 42: [shorten, look] } }] }));
    },
    // The tokenizer's API used directly: a skip defined for a line while an attempt that started at its first
    // column is pending (the restore moves the point to the skip).
    skipMidLine() {
      const tokenizer = parse().flow({ line: 1, column: 1, offset: 0 });
      tokenizer.write(['  ']);
      tokenizer.defineSkip({ line: 1, column: 3, offset: 2 });
      return eventLines(tokenizer.write(['a', null]));
    },
  };
  const misuse = {};
  for (const name of cases.misuse) {
    // The default build of emptyToken never returns: it tries the construct at the same code forever.
    if (name === 'emptyToken' && condition === 'default') {
      misuse[name] = 'never returns';
      continue;
    }
    try {
      misuse[name] = { r: misuses[name]() };
    } catch (e) {
      misuse[name] = describeError(e);
    }
  }

  // Named test extensions, over the cases' documents: they take the tokenizer down paths the default constructs do
  // not (codes as numbers in attentionMarkers, _hiddenFootnoteSupport, constructs under a record's null key, an
  // attempt of an array, tokens with _contentTypeTextTrailing and with the flow and document content types, a check
  // of a construct that reads interrupt, the hook for the GFM task list extension).
  const toEol = (effects, ok, type, fields) => {
    function rest(code) {
      if (code === null || markdownLineEnding(code)) {
        effects.exit(type);
        return ok(code);
      }
      effects.consume(code);
      return rest;
    }
    return code => {
      effects.enter(type, fields);
      return rest(code);
    };
  };
  const extensionCases = {
    attentionMarkersNumber: () => ({ attentionMarkers: { null: [126] } }),
    hiddenFootnote: () => ({ _hiddenFootnoteSupport: {} }),
    // Text tries the constructs of its record (its null key's too) only at the codes that have constructs of their
    // own: the run of grave accents is taken where code text is not.
    textNull: () => ({
      text: {
        null: {
          name: 'tick',
          tokenize(effects, ok, nok) {
            function more(code) {
              if (code === 96) {
                effects.consume(code);
                return more;
              }
              effects.exit('tick');
              return ok(code);
            }
            return code => {
              if (code !== 96) return nok(code);
              effects.enter('tick');
              effects.consume(code);
              return more;
            };
          },
        },
      },
    }),
    // At a tilde, a construct that takes it and fails, then one that reads the previous code (which the failure's
    // restore puts back) into its token's type.
    previousAfterRestore: () => ({
      text: {
        126: [
          {
            name: 'tildeNok',
            tokenize(effects, ok, nok) {
              return code => {
                effects.enter('tildeNok');
                effects.consume(code);
                return next => nok(next);
              };
            },
          },
          {
            name: 'tildePrevious',
            tokenize(effects, ok) {
              const self = this;
              return code => {
                const type = 'tildePrevious' + String(self.previous);
                effects.enter(type);
                effects.consume(code);
                effects.exit(type);
                return ok;
              };
            },
          },
        ],
      },
    }),
    // Flow tries its null key at each line: a line that starts with a tilde, where fenced code is not.
    flowNull: () => ({
      flow: {
        null: {
          name: 'tildeLine',
          tokenize(effects, ok, nok) {
            return code => (code === 126 ? toEol(effects, ok, 'tildeLine')(code) : nok(code));
          },
        },
      },
    }),
    listAttempt: () => {
      const double = {
        tokenize(effects, ok, nok) {
          return code => {
            effects.enter('percentDouble');
            effects.consume(code);
            return second => {
              if (second !== 37) return nok(second);
              effects.consume(second);
              return after => {
                if (after !== null && !markdownLineEnding(after)) return nok(after);
                effects.exit('percentDouble');
                return ok(after);
              };
            };
          };
        },
      };
      const single = { tokenize: (effects, ok) => toEol(effects, ok, 'percentSingle') };
      return {
        flow: {
          37: {
            name: 'percent',
            tokenize(effects, ok, nok) {
              return effects.attempt([double, single], ok, nok);
            },
          },
        },
      };
    },
    trailing: () => ({
      flow: {
        36: {
          name: 'trailing',
          tokenize: (effects, ok) =>
            toEol(effects, ok, 'trailingText', { contentType: 'text', _contentTypeTextTrailing: true }),
        },
      },
    }),
    nestedFlow: () => ({
      flow: {
        94: {
          name: 'nestedFlow',
          tokenize(effects, ok) {
            return code => {
              effects.enter('nestedMarker');
              effects.consume(code);
              effects.exit('nestedMarker');
              return next => {
                if (next === null || markdownLineEnding(next)) return ok(next);
                return toEol(effects, ok, 'nestedContent', { contentType: 'flow' })(next);
              };
            };
          },
        },
      },
    }),
    nestedDocument: () => ({
      flow: {
        33: {
          name: 'nestedDocument',
          tokenize(effects, ok) {
            return code => {
              effects.enter('nestedMarker');
              effects.consume(code);
              effects.exit('nestedMarker');
              return next => {
                if (next === null || markdownLineEnding(next)) return ok(next);
                return toEol(effects, ok, 'nestedContent', { contentType: 'document' })(next);
              };
            };
          },
        },
      },
    }),
    // A construct tried through effects.check reads the tokenizer's own interrupt (a check does not interrupt, where
    // effects.interrupt gives its construct an interrupt of true): a construct at a tilde checks one that notes what
    // it reads, and puts the note in its token's type.
    checkKeepsInterrupt: () => {
      let seen;
      const probe = { partial: true, tokenize(effects, ok) { seen = String(this.interrupt); return ok; } };
      return {
        text: {
          126: {
            name: 'tilde',
            tokenize(effects, ok, nok) {
              const after = code => {
                const type = 'check' + seen;
                effects.enter(type);
                effects.consume(code);
                effects.exit(type);
                return ok;
              };
              return effects.check(probe, after, nok);
            },
          },
        },
      };
    },
    // The hook for the GFM task list extension: subtokenize marks the chunks of text in the first content of a list
    // item, and their tokenizer has `_gfmTasklistFirstContentOfListItem` while it takes them. A construct at a tilde
    // puts what it reads there in its token's type.
    tasklistHook: () => ({
      text: {
        126: {
          name: 'tilde',
          tokenize(effects, ok) {
            const self = this;
            return code => {
              const type = 'tilde' + String(self._gfmTasklistFirstContentOfListItem);
              effects.enter(type);
              effects.consume(code);
              effects.exit(type);
              return ok;
            };
          },
        },
      },
    }),
  };
  const extensions = cases.extensions.map(({ name, docs }) =>
    docs.map(doc => {
      try {
        return pair(eventLines(events(doc, { extensions: [extensionCases[name]()] })));
      } catch (e) {
        const text = 'error: ' + e.name + ': ' + String(e.message).split('\n')[0];
        return { h: text, l: text };
      }
    }));

  // A construct tried through effects.interrupt (content's continuation tries flow constructs that way) reads the
  // context: interrupt is true, and previous and the events are the live context's.
  const interrupt = cases.interrupt.map(doc => {
    const log = [];
    const pin = {
      name: 'pin',
      tokenize(effects, ok, nok) {
        const self = this;
        return start;
        function start(code) {
          log.push(['start', Boolean(self.interrupt), code, self.previous, self.events.length]);
          effects.enter('pin');
          effects.consume(code);
          log.push(['consumed', Boolean(self.interrupt), self.previous, self.events.length]);
          return inside;
        }
        function inside(code) {
          if (code === null || markdownLineEnding(code)) {
            effects.exit('pin');
            log.push(['end', Boolean(self.interrupt), code, self.previous, self.events.length]);
            return ok(code);
          }
          effects.consume(code);
          return inside;
        }
      },
    };
    const d = eventLines(events(doc, { extensions: [{ flow: { 64: pin } }] }));
    return { log, events: pair(d) };
  });

  process.stderr.write = stderrWrite;

  return {
    entry,
    result: {
      constructs,
      corpus: corpusEvents,
      corpusRaw,
      randomDocs,
      random,
      disable,
      disableSome,
      extensions,
      streams,
      preprocess: preprocessed,
      decodeInputs,
      decode,
      interrupt,
    },
    misuse,
    debug: { corpus: debugCorpus, random: debugRandom },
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

// never runs a case of neverReturns and prints the digest of its events (when it returns).
function never(index) {
  const req = createRequire(path.join(root, 'package.json'));
  const { parse, postprocess, preprocess } = req('micromark');
  const { names, doc } = cases.neverReturns[index];
  const tokenizer = parse({ extensions: [{ disable: { null: names } }] }).document();
  process.stdout.write(JSON.stringify(digest(eventLines(postprocess(tokenizer.write(preprocess()(doc, undefined, true)))))));
}

if (mode === '--child-default' || mode === '--child-development') {
  process.stdout.write(JSON.stringify(run(mode === '--child-development' ? 'development' : 'default')));
} else if (mode === '--never') {
  never(Number(process.argv[5]));
} else {
  const base = Object.assign({}, process.env);
  for (const name of Object.keys(base)) {
    if (name.toUpperCase() === 'NODE_OPTIONS' || name.toUpperCase().startsWith('DEBUG')) delete base[name];
  }
  const runs = [
    ['default', [], 1, base],
    ['development', ['--conditions=development'], 2, { ...base, DEBUG: 'micromark', DEBUG_HIDE_DATE: '1', DEBUG_COLORS: '0' }],
  ].map(([condition, flags, column, env]) => {
    const r = spawnSync(process.execPath, [...flags, __filename, root, path.resolve(casesPath), '--child-' + condition],
      { encoding: 'utf8', maxBuffer: 1 << 30, env, timeout: 300000 });
    if (r.status !== 0) throw new Error(condition + ' run failed (' + (r.signal || r.status) + '): ' + r.stderr);
    const out = JSON.parse(r.stdout);
    for (const [name, want] of Object.entries(PACKAGES)) {
      if (out.entry[name] !== want[column]) throw new Error(condition + ' run loaded ' + name + '/' + out.entry[name] + ', want ' + want[column]);
    }
    return out;
  });
  const [byDefault, development] = runs;
  // The builds give the same events. They serialize some tokens differently: a container token can end at chunk
  // index 0 with buffer index -1, which the development build's sliceSerialize asserts against and the default build
  // slices as JavaScript does (counting from the end). Where the texts differ, the development build's are recorded
  // too: the texts of the corpus (developmentTexts, developmentExpanded) and the hashes (developmentHashes).
  const a = byDefault.result;
  const b = development.result;
  for (const k of ['constructs', 'randomDocs', 'preprocess', 'decodeInputs', 'decode']) {
    if (JSON.stringify(a[k]) !== JSON.stringify(b[k])) throw new Error('the builds disagree on ' + k);
  }
  const developmentTexts = [];
  const developmentExpanded = [];
  const developmentCounts = [];
  a.corpus.forEach((d, i) => {
    const e = b.corpus[i];
    if (JSON.stringify(d.lines) !== JSON.stringify(e.lines) || d.texts.length !== e.texts.length) {
      throw new Error('the builds disagree on the events of corpus ' + i);
    }
    d.texts.forEach((t, j) => { if (t !== e.texts[j]) developmentTexts.push([i, j, e.texts[j]]); });
    if (JSON.stringify(d.expanded) !== JSON.stringify(e.expanded)) developmentExpanded.push([i, e.expanded]);
    d.counts.forEach((n, j) => { if (n !== e.counts[j]) developmentCounts.push([i, j, e.counts[j]]); });
  });
  // same checks two pairs (see pair) and returns whether their digests differ.
  const same = (x, y, what) => {
    if (x.l !== y.l) throw new Error('the builds disagree on the events of ' + what);
    return x.h === y.h;
  };
  const developmentHashes = {
    corpusRaw: [], random: [], disable: [], disableSome: [], extensions: [], streams: [], interrupt: [],
  };
  a.corpusRaw.forEach((x, i) => {
    if (!same(x, b.corpusRaw[i], 'corpus ' + i + ' before postprocess')) developmentHashes.corpusRaw.push([i, b.corpusRaw[i].h]);
  });
  a.random.forEach((x, i) => { if (!same(x, b.random[i], 'random ' + i)) developmentHashes.random.push([i, b.random[i].h]); });
  for (const k of ['disable', 'disableSome', 'extensions']) {
    a[k].forEach((list, j) => list.forEach((x, i) => {
      if (!same(x, b[k][j][i], k + ' ' + j + ' ' + i)) developmentHashes[k].push([j, i, b[k][j][i].h]);
    }));
  }
  a.streams.forEach((s, i) => {
    const t = b.streams[i];
    if (JSON.stringify(s[0]) !== JSON.stringify(t[0]) || JSON.stringify(s[2]) !== JSON.stringify(t[2])) {
      throw new Error('the builds split stream ' + i + ' differently');
    }
    const units = same(s[1], t[1], 'stream ' + i);
    const bytes = same(s[3], t[3], 'stream ' + i + ' (bytes)');
    if (!units || !bytes) developmentHashes.streams.push([i, t[1].h, t[3].h]);
  });
  a.interrupt.forEach((x, i) => {
    const y = b.interrupt[i];
    if (JSON.stringify(x.log) !== JSON.stringify(y.log)) throw new Error('the builds disagree on interrupt ' + i);
    if (!same(x.events, y.events, 'interrupt ' + i)) developmentHashes.interrupt.push([i, y.events.h]);
  });
  if (byDefault.debug.corpus.some(([n]) => n !== 0) || byDefault.debug.random.some(([n]) => n !== 0)) {
    throw new Error('the default build wrote debug lines');
  }
  // Each case of neverReturns, under each build, in a child process that is stopped after three seconds (the calls
  // return in milliseconds when they return).
  const neverReturns = cases.neverReturns.map((c, i) => {
    const outcomes = [[], ['--conditions=development']].map(flags => {
      const r = spawnSync(process.execPath, [...flags, __filename, root, path.resolve(casesPath), '--never', String(i)],
        { encoding: 'utf8', env: base, timeout: 3000 });
      if (r.error && r.error.code === 'ETIMEDOUT') return 'never returns';
      if (r.status !== 0) throw new Error('neverReturns ' + i + ' failed (' + (r.signal || r.status) + '): ' + r.stderr);
      return JSON.parse(r.stdout);
    });
    if (outcomes[0] !== outcomes[1]) throw new Error('neverReturns ' + i + ': the builds disagree: ' + outcomes.join(', '));
    return outcomes[0];
  });
  const versions = {};
  for (const [name, [version]] of Object.entries(PACKAGES)) versions[name] = version;
  process.stdout.write(emit({
    packages: versions,
    recordedWith: { node: process.version },
    constructs: a.constructs,
    corpus: a.corpus,
    developmentTexts,
    developmentExpanded,
    developmentCounts,
    corpusRaw: a.corpusRaw.map(x => x.h),
    randomDocs: a.randomDocs,
    random: a.random.map(x => x.h),
    disable: a.disable.map(list => list.map(x => x.h)),
    disableSome: a.disableSome.map(list => list.map(x => x.h)),
    extensions: a.extensions.map(list => list.map(x => x.h)),
    neverReturns,
    streams: a.streams.map(s => [s[0], s[1].h, s[2], s[3].h]),
    preprocess: a.preprocess,
    decodeInputs: a.decodeInputs,
    decode: a.decode,
    interrupt: a.interrupt.map(x => ({ log: x.log, events: x.events.h })),
    developmentHashes,
    misuse: Object.keys(byDefault.misuse).map(k => [k, byDefault.misuse[k], development.misuse[k]]),
    debugCorpus: development.debug.corpus,
    debugRandom: development.debug.random,
  }));
}
