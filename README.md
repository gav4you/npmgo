# npmgo

Native Go translations of npm packages and the Node.js APIs they depend on, verified against the
originals. No Node runtime, no embedded JavaScript engine.

Every port is checked with a **differential parity test**: the original JavaScript runs in Node, the Go
port runs on the same inputs, and the outputs are diffed. A package counts as done only when they match.

```sh
go test ./...
```

## Status

| Package | Version | Parity checks |
|---|---|---|
| [`ms`](pkgs/ms) | 2.1.3 | 154 |
| [`debug`](pkgs/debug) | 4.4.3 | colours, enable/disable matrix, log lines, extend, formatters, in 3 env modes |
| [Node `util.inspect` / `util.format`](internal/nodeutil) | Node v25.9.0 | 350 inspect, 145 format, ICU string width |
| [`react`](pkgs/react) | 19.2.4 | verified through react-dom/server's cases |
| [`react-dom`](pkgs/react-dom) server rendering ([`server`](pkgs/react-dom/server)) | 19.2.4 | 359 cases, 1021 checks: `renderToString`, `renderToStaticMarkup`, `renderToPipeableStream` |
| [`chalk`](pkgs/chalk) | 4.1.2 | 1,304: styles and colour models at every level, templates, 121 pinned environments |
| [`ansi-styles`](pkgs/ansi-styles) | 4.3.0 | 1,836 |
| [`supports-color`](pkgs/supports-color) | 7.2.0 | 726 (121 pinned environments) |
| [`has-flag`](pkgs/has-flag) | 4.0.0 | 25 |
| [`color-convert`](pkgs/color-convert) | 2.0.1 | 210 routes, 8,484 conversions |
| [`color-name`](pkgs/color-name) | 1.1.4 | 148 |
| [`graceful-fs`](pkgs/graceful-fs) | 4.2.11 | 193 cases, 11,771 checks: full traces on a virtual clock over a scripted fs module |
| [`@opentelemetry/core`](pkgs/opentelemetry/core) | 2.11.0 | 676 cases, 1,898 trace lines: W3C trace-context and baggage propagation, TraceState, time, attributes, merge, environment, error handler, promise utilities on a virtual clock |
| [`@opentelemetry/api`](pkgs/opentelemetry/api) | 1.9.0 | 250 cases, 838 trace lines: contexts, the global registry, diag, baggage, propagation, tracers, trace state, metrics |
| [`@opentelemetry/semantic-conventions`](pkgs/opentelemetry/semantic-conventions) | 1.40.0 | every export: 601, and 2,353 of `incubating` |
| [`@babel/types`](pkgs/babel/types) | 7.29.0 | 15,933 traces, and 13,263 with `BABEL_TYPES_8_BREAKING`: every definition table, 257 builders with valid, invalid and missing arguments, 308 `is*` and 308 `assert*` over 297 values, the other 75 exports |
| [`@babel/helper-validator-identifier`](pkgs/babel/helper-validator-identifier) | 7.28.5 | 2,228,784: every code point, names, reserved words |
| [`@babel/helper-string-parser`](pkgs/babel/helper-string-parser) | 7.27.1 | 3,606 cases: string and template contents, integers, code points |
| [`preact`](pkgs/preact) with [`hooks`](pkgs/preact/hooks), [`compat`](pkgs/preact/compat) (and its [`scheduler`](pkgs/preact/compat/scheduler)), [`jsx-runtime`](pkgs/preact/jsx-runtime), [`test-utils`](pkgs/preact/test-utils), [`debug`](pkgs/preact/debug), [`devtools`](pkgs/preact/devtools) | 10.28.4 | 455 cases, 12,215 trace lines in 8 configurations of the entry points: every DOM mutation, listener, option and console call over a fake DOM on a virtual clock |
| [`micromark-util-symbol`](pkgs/micromark-util-symbol) | 2.0.1 | 376: every key of the four tables in order, with its value |
| [`micromark-util-character`](pkgs/micromark-util-character) (with [`micromark-util-types`](pkgs/micromark-util-types)' `Code`) | 2.1.1 | 15,729,516: each check on every code unit, the negative codes and 72 special values, under both export conditions |
| [`dequal`](pkgs/dequal) (with [`dequal/lite`](pkgs/dequal/lite)) | 2.0.3 | 197,192: both entry points on every ordered pair of 314 values, cyclic ones included |
| [`devlop`](pkgs/devlop) | 1.1.0 | both builds (the build tag `npmgo_development` is Node's `development` condition): 1,033 assertions each, 9 deprecation programs with what they write to standard error |
| [`character-entities`](pkgs/character-entities) | 2.0.2 | 4,250: the 2,125 names in order, with their characters |
| [`decode-named-character-reference`](pkgs/decode-named-character-reference) | 1.3.0 | 2,190: every name, 54 other strings, decoding after the table is changed |
| [`micromark-util-encode`](pkgs/micromark-util-encode) | 2.0.1 | 3,014 strings |
| [`micromark-util-html-tag-name`](pkgs/micromark-util-html-tag-name) | 2.0.1 | 66: both lists in order |
| [`micromark-util-normalize-identifier`](pkgs/micromark-util-normalize-identifier) | 2.0.1 | 1,115,160: every code point, 3,079 strings, 10 programs that assign to `values.space` |
| [`micromark-util-decode-numeric-character-reference`](pkgs/micromark-util-decode-numeric-character-reference) | 2.0.2 | 2,228,396: every number to just past U+10FFFF in base 10 and 16, 98 values and bases, 15 programs that assign to the codes and the value it reads |
| [`micromark-util-decode-string`](pkgs/micromark-util-decode-string) | 2.0.1 | 5,366: 3,072 strings, every entity name, every ASCII escape, changes to the entity table |
| [`micromark-util-sanitize-uri`](pkgs/micromark-util-sanitize-uri) | 2.0.1 | 12,373: 3,091 URLs through `normalizeUri` and `sanitizeUri`, with the calls of the protocol |
| [`micromark-util-classify-character`](pkgs/micromark-util-classify-character) | 2.0.1 | 1,310,754: every integer from -131,072 to 0x11FFFF, 25 special values |
| [`micromark-util-chunked`](pkgs/micromark-util-chunked) | 2.0.1 | 36,474: splice and push over a grid of lists, items, starts and removes, aliased items, 25,000-item inserts, four chunk sizes |
| [`micromark-util-resolve-all`](pkgs/micromark-util-resolve-all) | 2.0.1 | 9 cases, every resolver call recorded |
| [`micromark-util-combine-extensions`](pkgs/micromark-util-combine-extensions) | 2.0.1 | 39 cases: key order, add before and after, `__proto__` keys and the prototypes they install, null elements |
| [`micromark-util-subtokenize`](pkgs/micromark-util-subtokenize) (`SpliceBuffer`; `subtokenize` with micromark, below) | 2.1.0 | 4,480 calls of seeded programs of every method |
| [`micromark`](pkgs/micromark) (`parse`, `preprocess`, `postprocess`, `compile`, `micromark`), with [`micromark-core-commonmark`](pkgs/micromark-core-commonmark), the five [`micromark-factory-*`](pkgs/micromark-factory-space) packages and `subtokenize` | 4.0.2, 2.0.3, 2.0.1 | under both export conditions: every event (with its token's fields, text and chunks) of 786 documents, before and after postprocess, and of 2,000 random ones; 9 configurations of turned-off constructs over all of them; 11 test extensions; every document written in parts, as strings and as bytes; preprocess (66 calls, 600 random byte strings); 56 misuses; the development build's debug lines (966,222 in 2,786 traces); the HTML of the 786 documents under 7 option sets and of the 2,000 random ones under 2; 43 test HTML extensions over 85 documents; 37 misuses of the compiler |
| [`unist-util-is`](pkgs/unist-util-is) | 6.0.1 | 1,344 cases: 18 kinds of node against 49 kinds of test, the index and parent `is` validates, the context of every shape of test, `convert`'s checks and their identity, every read of logged objects; 18 calls on host objects |
| [`unist-util-visit-parents`](pkgs/unist-util-visit-parents) (with [`do-not-use-color`](pkgs/unist-util-visit-parents/do-not-use-color)) | 6.0.2 | 983 walks: every argument shape and visitor result, changes to the tree during the walk, children of every kind of value, trees that hold themselves, 300 random walks, with every call of the visitor and the tests and every read of logged nodes; 16 walks over host objects, with every `in` check |
| [`unist-util-visit`](pkgs/unist-util-visit) | 5.1.0 (and 5.0.0, the same code) | 976 walks, as above, with the index each visitor gets |
| [`mdast-util-from-markdown`](pkgs/mdast-util-from-markdown) | 2.0.3 | under both builds: the trees of micromark's 786 corpus documents and 2,000 random ones, 12 byte strings, 18 syntax configurations over 213 documents, 182 scripted mdast extensions with everything they see logged |
| [`mdast-util-to-string`](pkgs/mdast-util-to-string) | 4.0.0 | 84 cases: nodes, lists and options of every kind, with every `in` check and read of host objects |
| [`unist-util-stringify-position`](pkgs/unist-util-stringify-position) | 4.0.0 (and 3.0.3, the same code) | 73 cases: nodes, positions and points of every kind, with every `in` check and read of host objects |
| [`zwitch`](pkgs/zwitch) | 2.0.4 | 16 cases, 114 calls: values of every kind against string and index keys, handlers that are no functions, `this` and parameters, every handler call and host-object read |
| [`longest-streak`](pkgs/longest-streak) | 3.1.0 | 47 cases: streaks, astral characters, values and substrings of every kind, the errors |
| [`mdast-util-phrasing`](pkgs/mdast-util-phrasing) | 4.1.0 | 45 cases: each of its types and types near them, values that are no node, host objects |
| [`mdast-util-to-markdown`](pkgs/mdast-util-to-markdown) | 2.1.2 | under both builds: the markdown of micromark's 786 corpus documents under 5 option sets and of 2,000 random ones under 2; 2,228 cases: every node type, escapes, attention, options, extensions, handlers, join functions and unsafe patterns from callers, 196 with scripted handlers (55 that call or change the state), host objects with every read logged |
| [`slash`](pkgs/slash) | 3.0.0 | 52 calls: paths of every kind, values of every kind |
| [`picocolors`](pkgs/picocolors) | 1.1.1 | 24 pinned environments × 41 formatters × 30 inputs, 14 `createColors` arguments |
| [`clsx`](pkgs/clsx) (with [`clsx/lite`](pkgs/clsx/lite)) | 2.1.1 | 409 calls through both the require and the import builds: strings, numbers, objects, nested arrays, values of every kind, 150 seeded random calls |
| [`strip-ansi`](pkgs/strip-ansi) | 6.0.1 | 114 calls |
| [`ansi-regex`](pkgs/ansi-regex) | 5.0.1 | 47 option values, 7 RegExp programs (exec, test, lastIndex), the matches in 1,881 strings |
| [`nullthrows`](pkgs/nullthrows) | 1.1.1 | 99 calls |
| [`invariant`](pkgs/invariant) | 2.2.4 | 53 calls in each of 24 pinned environments (NODE_ENV) |
| [`escape-html`](pkgs/escape-html) | 1.0.3 | 53 calls |
| [`base64-js`](pkgs/base64-js) | 1.5.1 | 892 calls: valid, invalid and URL-safe strings, array-likes of every kind with JavaScript's operators on their elements, the 16,383-byte chunks |
| [`is-glob`](pkgs/is-glob) | 4.0.3 | 3,425 calls: 1,673 patterns strict and relaxed, options of every kind |
| [`is-extglob`](pkgs/is-extglob) | 2.1.1 | 1,707 calls |
| [`string-width`](pkgs/string-width) | 4.2.3 | 1,061 calls: control, combining, fullwidth, ANSI and emoji strings |
| [`emoji-regex`](pkgs/emoji-regex) | 8.0.0 | the matches in all 4,270 strings of its language, 1,158 prefixes, 303 suffixes and 2,000 mixtures, every code point alone, 5 RegExp programs |
| [`is-fullwidth-code-point`](pkgs/is-fullwidth-code-point) | 3.0.0 | 144 calls: every bound of every range, strings, BigInts |
| [`jest-get-type`](pkgs/jest-get-type) | 29.6.3 | 78 calls |
| [`extend`](pkgs/extend) | 3.0.2 | 64 calls: shallow and deep, arrays, `__proto__`, own constructors, host objects, cycles, with every value after the call |
| [`flow-enums-runtime`](pkgs/flow-enums-runtime) | 0.0.6 | 51 enums, 3,101 calls of their methods |
| [`fast-deep-equal`](pkgs/fast-deep-equal) | 3.1.3 (and its `es6`, `react` and `es6/react` builds, below) | 2,964 pairs of values of every kind |
| [`content-type`](pkgs/content-type) | 1.0.5 | 427 calls |
| [`once`](pkgs/once) | 1.4.0 (with wrappy 1.0.2) | 8 programs, 92 ops |
| [`wrappy`](pkgs/wrappy) | 1.0.2 | through once's programs and its own |
| [`encodeurl`](pkgs/encodeurl) | 2.0.0 | 325 calls |
| [`classnames`](pkgs/classnames) | 2.5.1 (with `bind` and `dedupe`) | 462 calls |
| [`isarray`](pkgs/isarray) | 2.0.5 | 30 calls |
| [`statuses`](pkgs/statuses) | 2.0.2 | the tables, 418 calls |
| [`comma-separated-tokens`](pkgs/comma-separated-tokens) | 2.0.3 | 260 calls |
| [`space-separated-tokens`](pkgs/space-separated-tokens) | 2.0.2 | 234 calls |
| [`punycode`](pkgs/punycode) | 2.3.1 | 1,047 calls |
| [`deepmerge`](pkgs/deepmerge) | 4.3.1 | 384 calls, every call of the options' functions |
| [`normalize-path`](pkgs/normalize-path) | 3.0.0 | 285 calls |
| [`ieee754`](pkgs/ieee754) | 1.2.1 | 1,273 calls |
| [`escape-string-regexp`](pkgs/escape-string-regexp) | 4.0.0 | 84 calls |
| [`object-assign`](pkgs/object-assign) | 4.1.1 | 202 calls, Object.assign and the ponyfill |
| [`range-parser`](pkgs/range-parser) | 1.2.1 | 658 calls |
| [`fast-json-stable-stringify`](pkgs/fast-json-stable-stringify) | 2.1.0 | 479 calls, comparators called as V8's sort calls them |
| [`camelcase`](pkgs/camelcase) | 6.3.0 | 3,463 calls, 22 locales, 158 language tags |
| [`pathe`](pkgs/pathe) | 2.0.3 (with `pathe/utils`) | 4,730 calls in two processes through both builds, 18,406 glob matches |
| [`eventemitter3`](pkgs/eventemitter3) | 5.0.4 | 41 programs, 1,376 ops |
| [`@smithy/types`](pkgs/smithy/types), [`is-array-buffer`](pkgs/smithy/is-array-buffer), [`util-buffer-from`](pkgs/smithy/util-buffer-from), [`util-utf8`](pkgs/smithy/util-utf8), [`util-base64`](pkgs/smithy/util-base64) (both with their browser builds), [`util-middleware`](pkgs/smithy/util-middleware), [`property-provider`](pkgs/smithy/property-provider), [`protocol-http`](pkgs/smithy/protocol-http), [`querystring-parser`](pkgs/smithy/querystring-parser), [`url-parser`](pkgs/smithy/url-parser) | 4.13.0, 4.2.2, 4.2.2, 4.2.2, 4.3.2, 4.2.11, 4.2.11, 5.3.11, 4.2.11, 4.2.11 | 12,226 cases with every call, read and promise settlement traced: Buffer.from over every encoding, both builds of util-utf8 and util-base64, the provider promises, 5,406 URLs through Node's WHATWG parser (IDNA domains excepted) |
| [`json-schema`](pkgs/json-schema) (with [`lib/links`](pkgs/json-schema/links)) | 0.4.0 | 927 calls of the validator (schemas of every keyword, classes with their instances, coercion, filtering, patterns), 35 of links, 2 programs; internal/jsre on 321 expressions |
| [`domelementtype`](pkgs/domelementtype) | 2.3.0 | 50 calls through both builds, 1 program that changes the enum |
| [`domhandler`](pkgs/domhandler) | 5.0.3 | 10 programs, 254 ops through both builds (which differ in cloneNode), 17 calls of the two builds' cloneNode: parser events, options, callbacks, nodes and their clones |
| [`istanbul-lib-coverage`](pkgs/istanbul-lib-coverage) | 3.2.2 | 77 programs, 209 ops: maps, files and summaries made, merged, filtered and reset |
| [`is-stream`](pkgs/is-stream) | 2.0.1 | 280 calls |
| [`base-x`](pkgs/base-x) | 4.0.1 | 737 calls (alphabets of every kind, encode and decode); Math.log on 20,900 and more numbers |
| [`bs58`](pkgs/bs58) | 5.0.0 | 585 calls |
| [`yallist`](pkgs/yallist) | 4.0.0 | 66 programs, 449 ops: every method, lists and nodes a program changes |
| [`fast-safe-stringify`](pkgs/fast-safe-stringify) | 2.1.1 | 191 calls: circles, limits, replacers, toJSON, stable keys; internal/jsjson's JSON.stringify on 145 calls |
| [`natural-compare`](pkgs/natural-compare) | 1.4.0 | 2,190 calls, alphabets; 4 calls that never return |
| [`jest-regex-util`](pkgs/jest-regex-util) | 29.6.3 | 211 calls, in processes with `/` and `\` as `path.sep` |
| [`@emotion/memoize`](pkgs/emotion/memoize) | 0.9.0 | 12 programs, 56 ops |
| [`@emotion/utils`](pkgs/emotion/utils) | 1.4.2 | 140 calls in each of 8 processes (every export condition, a document, NODE_ENV) |
| [`uint8array-extras`](pkgs/uint8array-extras) | 1.5.0 | 1,701 calls: every function, encodings, Base64 and hex of every kind; Node's TextDecoder on 267 labels |
| [`universalify`](pkgs/universalify) | 2.0.1 | 43 programs, 195 ops on a microtask queue: callbacks, promises, rejections |
| [`web-namespaces`](pkgs/web-namespaces) | 2.0.1 | the object |
| [`module-details-from-path`](pkgs/module-details-from-path) | 1.0.4 | 53 calls, in processes with `/` and `\` as `path.sep` |
| [`strip-json-comments`](pkgs/strip-json-comments) | 3.1.1 | 125 calls |
| [`sisteransi`](pkgs/sisteransi) | 1.0.5 | 1,095 calls of the cursor, scroll and erase codes |
| [`json-stringify-safe`](pkgs/json-stringify-safe) | 5.0.1 | 92 calls, 1 program |
| [`@floating-ui/utils`](pkgs/floating-ui/utils) (with [`dom`](pkgs/floating-ui/utils/dom)) | 0.2.11 | 990 calls, 414 of `./dom` (Node behaviour: no window), 1 program, through both builds |
| [`fast-deep-equal`](pkgs/fast-deep-equal)'s [`es6`](pkgs/fast-deep-equal/es6), [`react`](pkgs/fast-deep-equal/react) and [`es6/react`](pkgs/fast-deep-equal/es6/react) | 3.1.3 | 6,231 pairs: Maps, Sets, typed arrays and DataViews, React elements; 4 calls that never return |

The full ledger is in [`PROGRESS.md`](PROGRESS.md) and the plan is in [`ROADMAP.md`](ROADMAP.md).
The pilot is the dependency tree of [Postiz](https://github.com/gitroomhq/postiz-app) (3,972 packages),
ported in order of how many other packages depend on each one.

## Layout

| Path | Contents |
|---|---|
| `pkgs/<name>/` | Go port + the original package's `LICENSE` (a scoped package `@scope/name` is in `pkgs/scope/name/`: Go import paths cannot contain `@`) |
| `internal/nodeutil/` | Node `util.inspect` / `util.format` port + Node.js `LICENSE` |
| `internal/jsvalue/`, `internal/jsloop/`, `internal/jspromise/` | JavaScript value semantics, a Node-like event loop (used by the React port), a virtual-clock loop with a microtask queue (used by the graceful-fs, OpenTelemetry and preact parity tests) and ECMAScript promises on a microtask queue |
| `internal/js/`, `internal/modstate/` | JavaScript property access, equality and calls (with V8's TypeErrors) for the preact and micromark ports; module-state resets between parity cases |
| `internal/preactspec/` | the preact parity cases' interpreter and fake DOM (Go twins of `parity/oracle_preact.cjs` and `parity/preact_dom.cjs`), which the preact packages' Go API tests also run on |
| `internal/micromarkspec/` | what the micromark ports' tests share: the recordings' readers, the description of events as the oracles write it, child processes for calls that never return |
| `internal/jsop/` | JavaScript's `+`, `<` and `>` as V8 answers them, property reads and for-in that know typed arrays, `indexOf` and calls with a `this`, for the unist ports |
| `internal/unistspec/` | the unist ports' parity cases and calls on host objects, run in Go (the twin of `parity/oracle_unist.cjs`'s interpreter) |
| `internal/mdastspec/` | the mdast ports' parity cases: the value language of `parity/oracle_mdast.cjs` (values built and described, host objects that log every `in` check and read) and its syntax extensions, run in Go |
| `internal/jsregexp/` | a JavaScript RegExp object (source, flags, lastIndex in UTF-16 code units, exec, test) over a Go expression with the JavaScript one's meaning, for ansi-regex and emoji-regex |
| `internal/smallutilsspec/` | the small-utils-1 batch's parity cases: the value language of `parity/oracle_small_utils_1.cjs` (values built and described, host objects that log every read), run in Go |
| `internal/smallutils2spec/` | the small-utils-2 batch's parity cases: internal/smallutilsspec's value language extended (scripted functions, symbol keys, hosts that log their keys and assignments, programs of ops), run in Go |
| `internal/jsfunc/`, `internal/jssort/`, `internal/jslocale/` | a function object with own properties; Array.prototype.sort as V8 runs it (TimSort); toLocaleLowerCase and toLocaleUpperCase as V8 and ICU run them |
| `internal/smallutils3spec/` | the small-utils-3 batch's parity cases: batch 2's value language extended (constructors, streams, ArrayBuffers, views, promises, functions that call back later; the ops new, apply, method, iter, json, settle and drain), run in Go |
| `internal/jsjson/`, `internal/jsglobal/`, `internal/jsre/` | JSON.stringify with a replacer and space, as V8 runs it; the global constructors, a value's constructor and its Object.prototype.toString tag; a JavaScript regular expression without the u flag (flags d, g, s and y) |
| `internal/tomarkdownspec/` | the mdast-util-to-markdown batch's parity cases: the value language of `parity/oracle_mdast_to_markdown.cjs` (values built and described, host objects that log every `in` check, own-property check and read), run in Go |
| `internal/nodebuf/`, `internal/nodeurl/` | parts of Node's `Buffer` (Buffer.from of strings and ArrayBuffers, toString), `TextEncoder` and `TextDecoder`, and Node's `URL` parser (the WHATWG basic URL parser, without IDNA), for the @smithy ports |
| `internal/jsx/` | JavaScript operations the @smithy ports need beyond `internal/js` and `internal/jsop`: typed-array properties, strict-mode assignment, method calls, the typed-array constructors |
| `internal/smithyspec/` | the @smithy batch's parity cases: the value language of `parity/oracle_smithy.cjs` (values built and described, scripted functions, logged objects, promise programs), run in Go |
| `parity/` | value specs, Node oracle scripts, test cases, recorded Node outputs |
| `tools/` | generators that derive data tables from Node, and the mutation checks of the parity tests (`mutate_*.cjs`) |

## The lab

[`lab`](lab) says how we find out whether a port is right, reliable and worth using: the questions, the steps of an
experiment, the rules and the order of operations. Its [board](lab/QUESTIONS.md) shows where npmgo stands and what comes
next, and GitHub repeats its [experiments](lab/experiments).

## Re-recording the originals' outputs

The `parity/oracle_*.cjs` scripts run the original JavaScript and write `parity/<pkg>/expected.json`.
Each script's header gives its command line. The original npm tarballs are not stored here; download
them from the npm registry.

## Licensing

See [`LICENSING.md`](LICENSING.md). Each translated package keeps its original licence.

---

## Sponsors

If this project saves you time, consider [sponsoring my work on GitHub](https://github.com/sponsors/gav4you) to help keep it actively maintained.

<p align="center">
  <a href="https://github.com/sponsors/gav4you">
    <img src="https://raw.githubusercontent.com/gav4you/sponsors/main/sponsors.svg" alt="Sponsors" />
  </a>
</p>
