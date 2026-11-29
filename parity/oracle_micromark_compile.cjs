// Runs the ORIGINAL micromark 4.0.2's HTML compiler (compile, and the micromark function) against
// parity/micromark-compile/cases.json and prints what it does, as JSON.
//
// Run: node parity/oracle_micromark_compile.cjs <root> parity/micromark-compile/cases.json > parity/micromark-compile/expected.json
//
// <root> holds a node_modules layout of micromark 4.0.2 and the packages it imports, as for
// parity/oracle_micromark_parse.cjs (see its header for the list, the versions and how to extract the tarballs, which
// are untrusted data: extract each into its own new, empty directory and run nothing from them except through the
// oracles). This script runs itself twice, once under each export condition, in child processes started without
// NODE_OPTIONS and stopped after five minutes; checks, for each run, that every package that loads (PACKAGES, the
// parse oracle's) is at its version and that <root> resolves it to the build it should; and records the default
// build's results, with the development build's where they differ.
//
// The documents are the corpus of parity/micromark-parse/cases.json (its path is the cases' "corpus") and the random
// documents its "random" settings make (made here as parity/oracle_micromark_parse.cjs makes them). Recorded:
//   - html: micromark's HTML of each corpus document with the default options; variants: where another option set of
//     the cases' (allowDangerousHtml, allowDangerousProtocol, defaultLineEnding) gives other HTML, [set, document,
//     HTML]; docs: the HTML of the cases' own documents with the default options and then each option set;
//   - parseExtensions: the HTML of documents with constructs turned off by a parse extension in micromark's options;
//   - random: for each random document, the hash of its HTML with the default options and with the dangerous ones;
//   - bytes: micromark of the cases' bytes in the encodings given (the HTML, or the error's name and message);
//   - extensions: for named test HTML extensions (built the same way by the Go tests), the HTML of each of the cases'
//     documents, or the error;
//   - twice: a compiler used for two documents in turn (it keeps its state): what the second call returns;
//   - misuse: misuses of the compiler's API under each build (handlers of an extension in place of the compiler's own,
//     a compiler used again after a handler threw, events made by hand): the result, or the error's name and message.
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
  'micromark-util-encode': ['2.0.1', 'index.js', 'index.js'],
  'micromark-util-html-tag-name': ['2.0.1', 'index.js', 'index.js'],
  'micromark-util-normalize-identifier': ['2.0.1', 'index.js', 'dev/index.js'],
  'micromark-util-resolve-all': ['2.0.1', 'index.js', 'index.js'],
  'micromark-util-sanitize-uri': ['2.0.1', 'index.js', 'dev/index.js'],
  'micromark-util-subtokenize': ['2.1.0', 'index.js', 'dev/index.js'],
  'micromark-util-symbol': ['2.0.1', 'lib/default.js', 'lib/default.js'],
  'decode-named-character-reference': ['1.3.0', 'index.js', 'index.js'],
  'character-entities': ['2.0.2', 'index.js', 'index.js'],
  // What only the development builds load: devlop with its dequal, and debug with its ms (see the parse oracle).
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

const describeError = e => ({ t: [e.name, String(e.message).split('\n')[0]] });
const outcome = f => {
  try {
    return { r: f() };
  } catch (e) {
    return describeError(e);
  }
};

function run() {
  const req = createRequire(path.join(root, 'package.json'));
  const entry = {};
  for (const [name, [want]] of Object.entries(PACKAGES)) {
    const dir = path.join(root, 'node_modules', name);
    const found = JSON.parse(fs.readFileSync(path.join(dir, 'package.json'), 'utf8')).version;
    if (found !== want) throw new Error('expected ' + name + ' ' + want + ', found ' + found);
    entry[name] = path.relative(dir, req.resolve(name)).split(path.sep).join('/');
    if (path.isAbsolute(entry[name]) || entry[name].startsWith('..')) throw new Error(name + ' was not loaded from ' + dir);
  }
  const { compile, micromark, parse, postprocess, preprocess } = req('micromark');
  const events = doc => postprocess(parse().document().write(preprocess()(doc, undefined, true)));

  const corpus = Object.entries(parseCases.corpus).filter(([g]) => g !== 'comment').flatMap(([, list]) => list);

  const html = corpus.map(doc => micromark(doc));
  const docs = cases.docs.map(doc => [undefined, ...cases.optionSets].map(options => micromark(doc, options)));
  const parseExtensions = cases.parseExtensions.map(({ disable, docs }) =>
    docs.map(doc => micromark(doc, { extensions: [{ disable: { null: disable } }] })));
  const variants = [];
  cases.optionSets.forEach((options, set) => {
    corpus.forEach((doc, i) => {
      const h = micromark(doc, options);
      if (h !== html[i]) variants.push([set, i, h]);
    });
  });

  const random = randomDocuments().map(doc => [
    sha(micromark(doc)),
    sha(micromark(doc, { allowDangerousHtml: true, allowDangerousProtocol: true })),
  ]);

  const bytes = cases.bytes.map(([hex, encoding]) =>
    outcome(() => {
      const value = new Uint8Array(Buffer.from(hex, 'hex'));
      return encoding === null ? micromark(value) : micromark(value, encoding);
    }));

  // setFencesCountOnce is an extension that sets fencesCount to value at the opening fence of fenced code (to which
  // the compiler then adds 1 with `+` at each fence) and outputs it before each line of the code.
  const setFencesCountOnce = value => ({
    enter: { codeFlowValue() { this.raw('{' + this.getData('fencesCount') + '}'); } },
    exit: { codeFencedFenceSequence() { if (this.getData('fencesCount') === 0) this.setData('fencesCount', value); } },
  });

  // setFencesCountInCode is an extension that sets fencesCount to value at each line of code.
  const setFencesCountInCode = value => ({ enter: { codeFlowValue() { this.setData('fencesCount', value); } } });

  // Named test HTML extensions: they use each part of the compiler's context.
  const htmlExtensions = {
    documentHandles: () => ({
      enter: {
        null() {
          this.tag('<doc>');
          this.setData('count', 0);
        },
      },
      exit: {
        null() {
          this.lineEndingIfNeeded();
          this.tag('</doc data-count="' + this.getData('count') + '">');
        },
        data(token) {
          this.setData('count', this.getData('count') + 1);
          this.raw(this.encode(this.sliceSerialize(token)));
        },
      },
    }),
    emphasisAsI: () => ({
      enter: { emphasis() { this.tag('<i>'); } },
      exit: { emphasis() { this.tag('</i>'); } },
    }),
    paragraphLength: () => ({
      enter: { paragraph() { this.buffer(); } },
      exit: {
        paragraph() {
          const value = this.resume();
          this.lineEndingIfNeeded();
          this.tag('<p data-length="' + value.length + '">');
          this.raw(value);
          this.tag('</p>');
        },
      },
    }),
    headingSource: () => ({
      exit: {
        atxHeadingText(token) {
          this.raw('[' + this.encode(this.sliceSerialize(token, true)) + '|' + this.encode(this.sliceSerialize(token)) + ']');
        },
      },
    }),
    nullData: () => ({ exit: { data: null } }),
    tightPeek: () => ({
      enter: {
        listItemMarker() {
          this.raw('{' + this.getData('tightStack').length + '}');
        },
      },
    }),
    definitionKeys: () => ({
      exit: {
        null() {
          const definitions = this.getData('definitions');
          this.raw('[' + Object.keys(definitions).map(k => k + '=' + definitions[k].destination + ',' + definitions[k].title).join(';') + ']');
        },
      },
    }),
    strongRaw: () => ({
      enter: { strong() { this.setData('ignoreEncode', true); } },
      exit: { strong() { this.setData('ignoreEncode'); } },
    }),
    optionsPeek: () => ({
      enter: {
        null() {
          this.raw('<' + String(this.options.allowDangerousHtml) + '>');
        },
      },
    }),
    emptyTag: () => ({
      exit: {
        thematicBreak() {
          this.tag('');
          this.lineEndingIfNeeded();
          this.tag('<hr/>');
        },
      },
    }),
    // Values of other types where the compiler keeps numbers and its stack of containers.
    fencesCountString: () => ({
      enter: { codeFencedFenceSequence() { this.setData('fencesCount', '1'); } },
    }),
    fencesCountArray: () => setFencesCountOnce([1.5]),
    fencesCountObject: () => setFencesCountOnce({}),
    fencesCountBigInt: () => setFencesCountOnce(1n),
    fencesCountUndefined: () => setFencesCountOnce(undefined),
    fencesCountZeroBigInt: () => setFencesCountOnce(0n),
    // A BigInt count where no fence adds to it (indented code): the compiler compares it with 2.
    fencesCountBigIntIndented: () => setFencesCountInCode(1n),
    fencesCountTwoBigIntIndented: () => setFencesCountInCode(2n),
    tightStackString: () => ({
      enter: { null() { this.setData('tightStack', 'ab'); } },
    }),
    tightStackArray: () => ({
      enter: { null() { this.setData('tightStack', ['a']); } },
    }),
    tightStackNumber: () => ({
      enter: { null() { this.setData('tightStack', 1); } },
    }),
    tightStackNull: () => ({
      enter: { null() { this.setData('tightStack', null); } },
    }),
    tightStackObject: () => ({
      enter: { null() { this.setData('tightStack', { length: 1 }); } },
    }),
    tightStackObjectBigInt: () => ({
      enter: { null() { this.setData('tightStack', { length: 1n }); } },
    }),
    tightStackObjectZero: () => ({
      enter: { null() { this.setData('tightStack', { length: 0 }); } },
    }),
    tightStackObjectZeroBigInt: () => ({
      enter: { null() { this.setData('tightStack', { length: 0n }); } },
    }),
    // Bytes (a Uint8Array) there: `+` and `<` take its numbers joined with commas, and its length is read.
    fencesCountBytes: () => setFencesCountOnce(new Uint8Array([1, 2])),
    fencesCountOneByteIndented: () => setFencesCountInCode(new Uint8Array([1])),
    fencesCountTwoBytesIndented: () => setFencesCountInCode(new Uint8Array([1, 2])),
    fencesCountNoBytesIndented: () => setFencesCountInCode(new Uint8Array(0)),
    tightStackBytes: () => ({
      enter: { null() { this.setData('tightStack', new Uint8Array(1)); } },
    }),
    tightStackNoBytes: () => ({
      enter: { null() { this.setData('tightStack', new Uint8Array(0)); } },
    }),
    tightStackEmptyArray: () => ({
      enter: { null() { this.setData('tightStack', []); } },
    }),
    tightStackObjectBytes: () => ({
      enter: { null() { this.setData('tightStack', { length: new Uint8Array([1]) }); } },
    }),
    headingRankBytes: () => ({
      enter: { atxHeadingText() { this.setData('headingRank', new Uint8Array([3, 4])); } },
    }),
    // Handlers that only add tags (which the Go tests also give as each kind of Go func).
    tagDocument: () => ({
      enter: { null() { this.tag('<doc>'); }, emphasis() { this.tag('<i>'); } },
      exit: { null() { this.tag('</doc>'); }, emphasis() { this.tag('</i>'); } },
    }),
    // What the data holds for a key that is not set, then set to undefined, then set to null.
    dataUndefined: () => ({
      enter: {
        null() {
          const seen = [this.getData('unset')];
          this.setData('unset');
          seen.push(this.getData('unset'));
          this.setData('unset', null);
          seen.push(this.getData('unset'));
          this.raw('[' + seen.map(v => (v === null ? 'null' : typeof v)).join(',') + ']');
        },
      },
    }),
    // A token handler's context is its own (what the handler changes there is gone after it), and a document
    // handle's is the compiler's (what it changes there, later handlers get).
    thisPerEvent: () => ({
      enter: { emphasis() { this.tag('<i>'); this.tag = () => {}; } },
      exit: { emphasis() { this.tag('</i>'); } },
    }),
    thisOfDocument: () => ({
      enter: { null() { const tag = this.tag; this.tag = value => tag('[' + value + ']'); } },
      exit: { emphasis() { this.tag('</i>'); } },
    }),
    // A sliceSerialize that a document handle sets on the compiler's context comes after the event's in each token
    // handler's context (`{sliceSerialize: ..., ...context}`), so it is the one the handlers after it call: a
    // function, or undefined, which is not one (for a document handle either).
    sliceSerializeOfDocument: () => ({
      enter: { null() { this.sliceSerialize = token => '[' + token.type + ']'; } },
    }),
    noSliceSerializeOfDocument: () => ({
      enter: { null() { this.sliceSerialize = undefined; } },
    }),
    noSliceSerializeAtTheEnd: () => ({
      enter: { null() { this.sliceSerialize = undefined; } },
      exit: { null() { this.raw(this.sliceSerialize({})); } },
    }),
    // An image whose exit does nothing leaves tags off.
    noImageExit: () => ({ exit: { image() {} } }),
  };
  const extensions = cases.extensions.map(({ name, options, docs }) =>
    docs.map(doc => outcome(() => micromark(doc, { ...(options || {}), htmlExtensions: [htmlExtensions[name]()] }))));

  const twice = cases.twice.map(([a, b]) =>
    outcome(() => {
      const c = compile();
      c(events(a));
      return c(events(b));
    }));

  const misuses = {
    resumeTooMuch: () => micromark('a', { htmlExtensions: [{ exit: { null() { this.resume(); this.resume(); } } }] }),
    documentSliceSerialize: () =>
      micromark('a', { htmlExtensions: [{ enter: { null() { this.sliceSerialize({ start: {}, end: {} }); } } }] }),
    numberHandle: () => micromark('a', { htmlExtensions: [{ exit: { data: 5 } }] }),
    numberDocumentHandle: () => micromark('a', { htmlExtensions: [{ enter: { null: 5 } }] }),
    tightStackUndefined: () =>
      micromark('```\na', { htmlExtensions: [{ enter: { null() { this.setData('tightStack', undefined); } } }] }),
    rawAfterResumeAll: () =>
      micromark('a', { htmlExtensions: [{ exit: { null() { this.resume(); this.raw('x'); } } }] }),
    lineEndingAfterResumeAll: () =>
      micromark('a', { htmlExtensions: [{ exit: { null() { this.resume(); this.lineEndingIfNeeded(); } } }] }),
    resumeRoot: () => micromark('a', { htmlExtensions: [{ exit: { null() { this.resume(); } } }] }),
    // Handlers of an extension in place of those that keep the stack of media (links, images, definitions).
    labelTextWithoutMedia: () => micromark('[a](b)', { htmlExtensions: [{ enter: { link() {} } }] }),
    mediaWithoutMedia: () =>
      micromark('[a]: b\n\n[a]', { htmlExtensions: [{ enter: { link() {} }, exit: { labelText() {}, label() {} } }] }),
    definitionWithoutMedia: () =>
      micromark('[a]: <>', {
        htmlExtensions: [{ enter: { definition() { this.buffer(); } }, exit: { definitionLabelString() { this.resume(); } } }],
      }),
    mediaWithoutId: () => micromark('[a]: /u\n\n[a]', { htmlExtensions: [{ exit: { labelText() {} } }] }),
    definitionWithoutLabel: () =>
      micromark('[a]: /u', { htmlExtensions: [{ exit: { definitionLabelString() { this.resume(); } } }] }),
    mediaWithoutDefinition: () => micromark('[a]: /u\n\n[a]', { htmlExtensions: [{ exit: { definition() {} } }] }),
    mediaWithNullDefinition: () =>
      micromark('[a]: /u\n\n[a]', {
        htmlExtensions: [{ exit: { definition() { this.resume(); this.getData('definitions').A = null; } } }],
      }),
    mediaWithStringDefinition: () =>
      micromark('[a]: /u\n\n[a]', {
        htmlExtensions: [{ exit: { definition() { this.resume(); this.getData('definitions').A = 'x'; } } }],
      }),
    // Without the marker of a numeric character reference, its value is taken as a name, which decodes to false:
    // encode reads false.replace, or, with encoding off (in a destination, or by an extension), raw pushes false,
    // which joins as "false" and which lineEndingIfNeeded takes as no character.
    referenceWithoutMarker: () => micromark('a &#123; b', { htmlExtensions: [{ exit: { characterReferenceMarkerNumeric() {} } }] }),
    referenceWithoutMarkerInDestination: () =>
      micromark('[a](&#123;)', { htmlExtensions: [{ exit: { characterReferenceMarkerNumeric() {} } }] }),
    lineEndingAfterFalse: () =>
      micromark('&#123;b', {
        htmlExtensions: [{
          enter: { characterReference() { this.setData('ignoreEncode', true); } },
          exit: {
            characterReferenceMarkerNumeric() {},
            characterReference() {
              const seen = this.getData('lastWasTag');
              this.lineEndingIfNeeded();
              this.raw('[' + seen + ']');
            },
          },
        }],
      }),
    // A document handle's context is the compiler's, which has no sliceSerialize at the end either.
    exitDocumentSliceSerialize: () =>
      micromark('a', { htmlExtensions: [{ exit: { null() { this.sliceSerialize({ start: {}, end: {} }); } } }] }),
    // A buffer that an extension leaves open takes the rest of the output, which the compiler does not return.
    bufferNotResumed: () => micromark('a', { htmlExtensions: [{ enter: { null() { this.buffer(); } } }] }),
    // A compiler used again after a handler threw keeps its state, tags included.
    reuseAfterMediaError: () => {
      const c = compile({ htmlExtensions: [{ exit: { definition() { this.resume(); } } }] });
      return [outcome(() => c(events('[a]: /u\n\n![a]'))), c(events('c'))];
    },
    // Events made by hand.
    listExitFirst: () => compile()([['exit', { type: 'listOrdered' }, {}]]),
    unknownEventKind: () => compile()([['other', { type: 'paragraph' }, {}]]),
    eventWithoutContext: () => compile()([['enter', { type: 'paragraph' }]]),
    lineEndingWithoutSliceSerialize: () => compile()([['enter', { type: 'lineEnding' }, {}]]),
    eventWithoutSliceSerialize: () => compile()([['exit', { type: 'data' }, {}]]),
    holeEvent: () => compile()([undefined]),
    eventWithoutToken: () => compile()([['enter']]),
    listItemValueParseInt: () => {
      const values = [' 12abc', '99999999999999999999'];
      let i = 0;
      const context = { sliceSerialize: () => values[i++] };
      const list = () => [
        ['enter', { type: 'listOrdered' }, context],
        ['enter', { type: 'listItemValue' }, context],
        ['exit', { type: 'listOrdered' }, context],
      ];
      return compile()([...list(), ...list()]);
    },
    // An empty reference string (the parser makes none): the media's identifier is then its label's.
    emptyReferenceString: () => {
      const all = events('[a]: /a\n[b]: /b\n\n[a][b]');
      for (const event of all) if (event[1].type === 'referenceString') event[2] = { sliceSerialize: () => '' };
      return compile()(all);
    },
    // A heading sequence and a line ending whose text is not the parser's.
    atxHeadingSequenceMadeByHand: () => {
      const context = { sliceSerialize: () => '\u{1F600}' };
      return compile()([
        ['enter', { type: 'atxHeading' }, context],
        ['exit', { type: 'atxHeadingSequence' }, context],
        ['exit', { type: 'atxHeading' }, context],
      ]);
    },
    lineEndingMadeByHand: () => {
      const context = { sliceSerialize: () => '<\n' };
      return compile()([['enter', { type: 'lineEnding' }, context], ['exit', { type: 'lineEnding' }, context]]);
    },
    // A setext heading's sequence, and a text before a thematic break, whose first and last characters differ: the
    // heading's rank is read from the first, and whether a line ending is needed from the last.
    firstAndLastMadeByHand: () => {
      const context = { sliceSerialize: token => (token.type === 'data' ? 'b\n' : '=-') };
      return compile()([
        ['enter', { type: 'setextHeading' }, context],
        ['exit', { type: 'setextHeadingLineSequence' }, context],
        ['exit', { type: 'setextHeading' }, context],
        ['exit', { type: 'data' }, context],
        ['exit', { type: 'thematicBreak' }, context],
      ]);
    },
    // The handlers that write to the media on top of the stack, each alone, with no media there: the original reads
    // the right-hand side first (a resume takes the compiler's own buffer, which the compiler, used again, then
    // misses) and throws for the assignment.
    mediaFieldsWithoutMedia: () => {
      const context = { sliceSerialize: () => 'x' };
      return [
        ['exit', 'label'], ['exit', 'referenceString'], ['enter', 'resource'], ['exit', 'resourceDestinationString'],
        ['exit', 'resourceTitleString'], ['exit', 'definitionLabelString'], ['exit', 'definitionDestinationString'],
        ['exit', 'definitionTitleString'],
      ].map(([kind, type]) => {
        const c = compile();
        return [outcome(() => c([[kind, { type }, context]])), outcome(() => c([]))];
      });
    },
    // Setext headings whose sequence is empty (it has no first character: the rank is 2) and starts with a character
    // past U+FFFF (U+1003D, whose first code unit is a surrogate, not "=").
    emptyAndAstralMadeByHand: () => {
      const astral = { type: 'setextHeadingLineSequence' };
      const context = { sliceSerialize: token => (token === astral ? String.fromCodePoint(0x1003d) : '') };
      const heading = sequence => [
        ['enter', { type: 'setextHeading' }, context],
        ['exit', sequence, context],
        ['exit', { type: 'setextHeading' }, context],
      ];
      return compile()([...heading({ type: 'setextHeadingLineSequence' }), ...heading(astral)]);
    },
    // A list whose item's prefix is followed by a container's exit and then a blank line (which the parser never
    // gives: a line ending of its own comes between): the container's exit has made the item loose.
    listMadeByHand: () => {
      const context = { sliceSerialize: token => (token.type === 'data' ? 'a' : '\n') };
      const event = (kind, type, container) => [kind, container ? { type, _container: true } : { type }, context];
      return compile()([
        event('enter', 'listUnordered', true),
        event('enter', 'listItemPrefix'),
        event('enter', 'listItemMarker'),
        event('exit', 'listItemMarker'),
        event('exit', 'listItemPrefix'),
        event('enter', 'blockQuote', true),
        event('exit', 'blockQuote', true),
        event('enter', 'lineEndingBlank'),
        event('exit', 'lineEndingBlank'),
        event('enter', 'paragraph'),
        event('enter', 'data'),
        event('exit', 'data'),
        event('exit', 'paragraph'),
        event('exit', 'listUnordered', true),
      ]);
    },
  };
  const misuse = {};
  for (const name of cases.misuse) misuse[name] = outcome(misuses[name]);

  return { entry, result: { html, variants, docs, parseExtensions, random, bytes, extensions, twice }, misuse };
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
  process.stdout.write(JSON.stringify(run()));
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
  if (JSON.stringify(byDefault.result) !== JSON.stringify(development.result)) {
    throw new Error('the default and development builds disagree');
  }
  const versions = {};
  for (const [name, [version]] of Object.entries(PACKAGES)) versions[name] = version;
  const r = byDefault.result;
  process.stdout.write(emit({
    packages: versions,
    recordedWith: { node: process.version },
    html: r.html,
    variants: r.variants,
    docs: r.docs,
    parseExtensions: r.parseExtensions,
    random: r.random,
    bytes: r.bytes,
    extensions: r.extensions,
    twice: r.twice,
    misuse: Object.keys(byDefault.misuse).map(k => [k, byDefault.misuse[k], development.misuse[k]]),
  }));
}
