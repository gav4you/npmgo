# Postiz npm -> Go port: progress

Order: `parity/criticality-ranking.tsv` (number of Postiz packages that depend on each one).
Method: translate the original source (its license kept in the package folder), then run the
ORIGINAL code with Node on the same cases (`parity/oracle_*.cjs` -> `parity/<pkg>/expected.json`)
and diff the Go output against it (`go test ./...`). Test values are written once as JSON specs and
built as real JS values (`parity/build.cjs`) and as Go values (`internal/parityspec`).

Run all checks: `go test ./...`  ·  Re-record a package's originals: see the header of its `parity/oracle_*.cjs`.

| Pkg | Version | License | Status | Parity checks |
|---|---|---|---|---|
| ms | 2.1.3 | MIT | ✅ match (reviewed) | 65 parse (+1 over-length), 43 short, 43 long, 2 errors |
| Node `util.inspect` / `util.format` (dependency of debug) | Node v25.9.0 | MIT (Node.js) | ✅ match (reviewed) | 350 inspect, 145 format, ICU string-width suite (58 strings ×2 modes, 22 code points): proxies, custom inspect, Promise, WeakMap/WeakSet, iterators, coloured stack traces, RegExp highlighting, prototype chains, ArrayBuffer/SharedArrayBuffer/DataView, all typed-array kinds, URL/URLSearchParams, module namespaces incl. TDZ, AggregateError, getters modes, custom sort, every numeric option at Infinity / NaN / negative / fractional values, non-string error stacks, showHidden own properties, %s/%d/%i/%f/%j coercions |
| debug | 4.4.3 | MIT | ✅ match (reviewed) | ×3 env modes (plain, colored, every DEBUG_* coercion): 14 colors, 18×16 enable matrix, 18 disable, 36 log lines (incl. per-instance inspectOpts snapshot vs global), extend, custom formatter, enabled override |
| tslib | 2.8.1 | 0BSD | N/A: TypeScript compiler helpers (`__extends`, `__awaiter`…); Go has these natively | - |
| react | 19.2.4 | MIT | ✅ match (server rendering) | verified through react-dom/server below: elements, `Children`, `cloneElement`, context, every hook React serves on the server, `forwardRef`, `memo`, `lazy`, class components, promises / thenables |
| react-dom (server: `renderToString`, `renderToStaticMarkup`, `renderToPipeableStream`; resource hints, form hooks, `flushSync`, `createPortal`) | 19.2.4 | MIT | ✅ match (server stage; client renderer not started) | 359 cases → 1021 checks: 332 `renderToString`, 332 `renderToStaticMarkup`, 357 `renderToPipeableStream` (HTML + callback order, with scripted promise resolution, pipe timing and aborts); 181 error results. 310 of the stream cases are also rendered through the public `Pipe` / `Wait` API. Plus Go API tests (`api_test.go`, clean under `-race`) |
| scheduler | 0.27.0 | MIT | N/A for this stage: only `react-dom/client` requires it (neither server build does); deferred to the client-renderer stage | - |
| chalk | 4.1.2 | MIT | ✅ match (reviewed) | 1,304 checks: `require('chalk')` in 121 pinned environments (level, supportsColor, stderr, `new Instance()`), level option, 44 styles + visible × 4 levels, 8 colour models × fg/bg × 4 levels over edge values (736), 87 calls (long chains, nesting with embedded codes, LF / CRLF, empty strings, argument coercion and joining, the level setter), 150 templates (nesting, `~`, arguments, escapes, every error), util.js |
| ansi-styles | 4.3.0 | MIT | ✅ match (reviewed) | 1,836 checks: every style's codes, groups, `codes`, the six dynamic tables × 15 models over the color-convert inputs |
| supports-color | 7.2.0 | MIT | ✅ match (reviewed) | 121 pinned environments × stdout, stderr and `supportsColor(stream)` for 4 streams = 726 checks |
| has-flag | 4.0.0 | MIT | ✅ match (reviewed) | 25 cases |
| color-convert | 2.0.1 | MIT | ✅ match (reviewed; `**` routes within 1e-9) | 210 routes (`.conversion`), 8,484 conversions (303 inputs through every route, rounded and raw): 3,894 input/route pairs exact, 348 on `**` routes within 1e-9 (largest deviation 1.8e-12) |
| color-name | 1.1.4 | MIT | ✅ match (reviewed) | 148 colours in key order |
| graceful-fs | 4.2.11 | ISC | ✅ match (reviewed) | 193 cases, 11,771 checks: the whole trace of each case on a virtual clock (10,746 events: every call graceful-fs makes to a scripted fs module, every callback, step result, exception and stream event), end time, timer fires (count and hash of their times), the queue left over and the functions of the loaded module (965), and 7 scheduler programs (60 events) |
| es-errors | 1.3.0 | MIT | N/A: re-export of the built-in Error constructors (`Error`, `TypeError`, …); Go returns its own error values | - |
| call-bind | 1.0.8 | MIT | N/A: intrinsic shim, `Function.prototype.call.bind(fn)` with a corrected `length`; Go calls functions and methods directly | - |
| call-bound | 1.0.4 | MIT | N/A: intrinsic shim, call-bound built-ins by name (`%String.prototype.indexOf%` …); Go calls the operation directly | - |
| call-bind-apply-helpers | 1.0.2 | MIT | N/A: intrinsic shim, the `call` / `apply` / `bind` helpers behind call-bind | - |
| get-intrinsic | 1.3.0 | MIT | N/A: intrinsic shim, JS built-ins cached by name against later monkey-patching; Go has no mutable built-ins | - |
| es-object-atoms | 1.1.1 | MIT | N/A: re-export of `Object`, `ToObject`, `RequireObjectCoercible` | - |
| gopd | 1.2.0 | MIT | N/A: intrinsic shim, `Object.getOwnPropertyDescriptor` (IE 8 workaround) | - |
| hasown | 2.0.2 | MIT | N/A: intrinsic shim, call-bound `Object.prototype.hasOwnProperty`; Go uses map lookups and struct fields | - |
| hasown | 2.0.4 | MIT | N/A: as 2.0.2 (same `index.js`) | - |
| has-symbols | 1.1.0 | MIT | N/A: engine probe, whether `Symbol` exists (always on supported Node) | - |
| has-tostringtag | 1.0.2 | MIT | N/A: engine probe, whether `Symbol.toStringTag` exists | - |
| get-proto | 1.0.1 | MIT | N/A: intrinsic shim, `[[Prototype]]` through `Reflect.getPrototypeOf` / `__proto__`; Go types have no prototype chain | - |
| function-bind | 1.1.2 | MIT | N/A: intrinsic shim, `Function.prototype.bind` or its polyfill; Go uses closures and method values | - |
| has-property-descriptors | 1.0.2 | MIT | N/A: engine probe, whether `Object.defineProperty` works (IE 8 bug check) | - |
| es-set-tostringtag | 2.1.0 | MIT | N/A: intrinsic shim, defines `Symbol.toStringTag` on an object | - |
| es-define-property | 1.0.1 | MIT | N/A: intrinsic shim, `Object.defineProperty` (IE 8 workaround) | - |
| define-data-property | 1.1.4 | MIT | N/A: intrinsic shim, `Object.defineProperty` for a data property, falling back to assignment | - |
| math-intrinsics | 1.1.0 | MIT | N/A: intrinsic shim, cached `Math` / `Number` built-ins (`abs`, `floor`, `isNaN`, `MAX_SAFE_INTEGER` …) and one-line helpers on them; Go uses `math` | - |
| dunder-proto | 1.0.1 | MIT | N/A: intrinsic shim, call-bound `__proto__` getter and setter | - |
| set-function-length | 1.2.2 | MIT | N/A: intrinsic shim, sets a function's `length` property; Go functions have none | - |
| safe-buffer | 5.2.1 | MIT | N/A: re-export of Node's `buffer` (a polyfill on old Node); covered by a future Phase 1b `Buffer` port (begun in `internal/nodebuf` for the @smithy ports: Buffer.from of a string and of an ArrayBuffer, and toString in two encodings) | - |
| safe-buffer | 5.1.2 | MIT | N/A: as 5.2.1 (re-export of `buffer`); covered by the future Phase 1b `Buffer` port (begun in `internal/nodebuf`) | - |
| @jest/types | 29.6.3 | MIT | N/A: types-only (`build/index.js` is just `'use strict'`) | - |
| inherits | 2.0.4 | ISC | N/A: re-export of Node's `util.inherits` (prototype-chain wiring, with a browser fallback); Go types have no prototype chain | - |
| define-properties | 1.2.1 | MIT | N/A: intrinsic shim, defines non-enumerable data properties unless a predicate says otherwise (used by es-shim polyfills); Go has no mutable built-ins | - |
| @opentelemetry/api (`pkgs/opentelemetry/api`) | 1.9.0 | Apache-2.0 | ✅ match (reviewed; `experimental` entry point not ported) | 250 cases, 838 trace lines and checks: contexts and keys, the globalThis registry (with records of other versions), 133 semver pairs, 31 diag set-ups (every level, NaN / fractional / out-of-range levels, override messages, the self-logger error, component loggers, DiagConsoleLogger over 4 consoles), baggage, the propagation API and default getter / setter, 16 id checks, 13 tracer programs (no-op, proxy and delegate tracers, every startActiveSpan arity), 27 TraceState programs, no-op metrics, enums, exports |
| @opentelemetry/core (`pkgs/opentelemetry/core`) | 2.11.0 | Apache-2.0 | ✅ match (reviewed) | 676 cases, 1,898 trace lines: 223 traceparent strings, trace-context extract (42) and inject (28), 28 TraceState programs, baggage extract (61) and inject (46) at every W3C limit, 43 composite runs, attributes, 44 merges (cycles, sharing, 25 levels), time utilities, environment readers, the error handlers over 21 exception kinds, the anchored clock, and 30 promise programs (callWithTimeout, BindOnceFuture, internal._export) on a virtual clock |
| @opentelemetry/semantic-conventions (`pkgs/opentelemetry/semantic-conventions`) | 1.40.0 | Apache-2.0 | ✅ match (reviewed) | every export: 601 of the main entry point, 2,353 of `incubating` (template functions over 5 sample keys) |
| @babel/types (`pkgs/babel/types`) | 7.29.0 | MIT | ✅ match (reviewed) | 15,933 traces in the default environment and 13,263 with `BABEL_TYPES_8_BREAKING`: the 1,356 exports, every table entry (1,183 lines, with the sharing of arrays, objects and validators), 308 `is*` and 308 `assert*` over 297 values (182,952 outcomes, 4,620 messages), 676 option checks, 8,710 builder calls (257 builders under 596 names: valid, each argument invalid, missing), 3,364 calls of the other exports, 27 deprecation warnings |
| @babel/helper-validator-identifier (`pkgs/babel/helper-validator-identifier`) | 7.28.5 | MIT | ✅ match (reviewed) | 2,228,784 checks: isIdentifierStart / isIdentifierChar on every code point and 32 other numbers, isIdentifierName on 48 strings, the keyword predicates on 60 words |
| @babel/helper-string-parser (`pkgs/babel/helper-string-parser`) | 7.27.1 | MIT | ✅ match (reviewed) | 3,606 cases: readStringContents (1,751: template, double and single quotes, 1,500 of them fuzzed), readInt (1,827), readCodePoint (28), with every call to the errors object |
| preact (`pkgs/preact` with `hooks`, `compat`, `compat/scheduler`, `jsx-runtime`, `test-utils`, `debug`, `devtools`) | 10.28.4 | MIT | ✅ match (reviewed) | 455 cases, 12,215 trace lines in 8 configurations (core 233, hooks 67, compat 81, jsx-runtime 12, test-utils 15, debug 35, debug with compat 7, devtools 5), 54 of them seeded: every DOM mutation, `in` check, listener call, option call, console call, timer exception and unhandled rejection over a fake DOM on a virtual clock; 187/187 mutations caught. Plus Go API tests with plain Go funcs (`api_test.go`, clean under `-race`) |
| micromark-util-types (`pkgs/micromark-util-types`) | 2.0.2 | MIT | ✅ types only (reviewed): nothing runs (`index.js` is `export {}`, recorded as no exports); its `Code` (number \| null) is declared in Go for the micromark ports, with what micromark's tokenizer and HTML compiler declare (`Event`, `Token`, `TokenizeContext`, `Construct`, `Resolver`, the extension records, `CompileContext`, `CompileOptions`, `Definition`, the handles; see the micromark section) | export list (empty), plus Go API tests of `Code` |
| micromark-util-symbol (`pkgs/micromark-util-symbol`) | 2.0.1 | MIT | ✅ match (reviewed) | 376 checks: the 4 exports, and every key of `codes` (136), `constants` (34), `types` (103) and `values` (99) in key order, with its value and kind |
| micromark-util-character (`pkgs/micromark-util-character`) | 2.1.1 | MIT | ✅ match (reviewed) | 15,729,516 checks, the same under both export conditions (`default` and `development`): the 12 exports, each check on every integer from -131,072 to 0x11FFFF (every code unit, the negative virtual codes, and the wrap of `String.fromCharCode` above 0xFFFF) and on 72 special values (null, NaN, ±Infinity, -0, fractions at every bound, numbers past 2^16, 2^32, 2^53 and 2^63); plus 5 assignments to `codes` with 60 calls, recorded under each condition (the port answers as the development build, which reads `codes` when a check runs); 40/40 mutations caught |
| dequal (`pkgs/dequal`, with `dequal/lite` in `pkgs/dequal/lite`) | 2.0.3 | MIT | ✅ match (reviewed) | 197,192 checks: `dequal` and `dequal/lite` on every ordered pair of 314 values (98,596 each): primitives, symbols, functions, plain objects (own `constructor` properties, key order, `__proto__` as an own key), arrays, nested and cyclic values, Dates, RegExps, Maps and Sets (NaN and -0 keys, object keys found by deep equality, matches that hold one way only), ArrayBuffers, DataViews, the 12 typed-array kinds, errors; 125/125 mutations caught (with the three packages below and the jsvalue types, which are also diffed against a recording of Node's own built-ins) |
| devlop (`pkgs/devlop`) | 1.1.0 | MIT | ✅ match (reviewed) | both builds, chosen by the build tag `npmgo_development` as by Node's `development` export condition: 1,033 assertions each (`ok` on 26 values with 35 messages, `equal` on 14 pairs with 8, `unreachable` with 11) and 9 `deprecate` programs (59 checks each: whether each wrapper is the function, what each call returns or throws, and what standard error shows, stack frames collapsed) |
| character-entities (`pkgs/character-entities`) | 2.0.2 | MIT | ✅ match (reviewed) | 4,250 checks: the 2,125 names in key order, with their characters |
| decode-named-character-reference (`pkgs/decode-named-character-reference`) | 1.3.0 | MIT | ✅ match (reviewed; the Node build; the browser build is not ported) | 2,190 checks: every name, 54 other strings (Object.prototype's members, case and semicolon variants, numeric references, ""), and 11 decodes after a program that changes `characterEntities` |
| micromark-util-encode (`pkgs/micromark-util-encode`) | 2.0.1 | MIT | ✅ match (reviewed) | 3,014 checks: the cases' strings and 3,000 seeded pseudo-random ones; 117/117 mutations caught (with the six packages below) |
| micromark-util-html-tag-name (`pkgs/micromark-util-html-tag-name`) | 2.0.1 | MIT | ✅ match (reviewed) | 66 checks: the 62 block names and the 4 raw names, in order |
| micromark-util-normalize-identifier (`pkgs/micromark-util-normalize-identifier`) | 2.0.1 | MIT | ✅ match (reviewed) | 1,115,160 checks: every code point but the surrogates (1,112,064), the cases' strings and 3,000 random ones (3,079), and 10 programs that assign to micromark-util-symbol's `values` (17 calls, recorded under both export conditions; 8 of the programs assign a replacement pattern, `$&` and its kind) |
| micromark-util-decode-numeric-character-reference (`pkgs/micromark-util-decode-numeric-character-reference`) | 2.0.2 | MIT | ✅ match (reviewed) | 2,228,396 checks: every integer from 0 to 0x10FFFF + 16 written in base 10 and in base 16 (2,228,256), 98 values and bases (white space, signs, prefixes, every conversion of the radix, the NaN that reaches `String.fromCodePoint`), and 15 programs that assign to `codes` and `values` (42 calls: numbers, null and NaN as codes, and negative numbers that then reach the noncharacter tests and `String.fromCodePoint`) |
| micromark-util-decode-string (`pkgs/micromark-util-decode-string`) | 2.0.1 | MIT | ✅ match (reviewed) | 5,366 checks: the cases' strings and 3,000 random ones (3,072), `&name;` for every name of character-entities (2,125), a backslash before each ASCII character (128), 9 programs that change character-entities' table (25 calls; two of them add the empty name, and names with U+017F and U+212A, none of which the expression matches), and 8 that assign to micromark-util-symbol's tables (16 calls) |
| micromark-util-sanitize-uri (`pkgs/micromark-util-sanitize-uri`) | 2.0.1 | MIT | ✅ match (reviewed) | 12,373 checks: `normalizeUri`, and `sanitizeUri` without a protocol and with one that answers true, then false (with the arguments it is called with), of the cases' strings and 3,000 random ones (3,091 × 4); `null` and `undefined`; 3 programs that assign to `codes` (6 calls) |
| micromark-util-classify-character (`pkgs/micromark-util-classify-character`) | 2.0.1 | MIT | ✅ match (reviewed) | 1,310,754 checks: every integer from -131,072 to 0x11FFFF (1,310,720), 25 special values (null, NaN, ±Infinity, -0, fractions, numbers past 2^16, 2^32 and 2^53), and 3 programs that assign to `codes` and `constants` (9 calls) |
| micromark-util-chunked (`pkgs/micromark-util-chunked`) | 2.0.1 | MIT | ✅ match (reviewed) | 36,474 checks: `splice` on every list of 0 to 5 items with 0 to 7 items, at 17 starts (±Infinity among them) and 8 removes, and with the list itself as its items; `push` and which array it returns; 9,999 to 25,000 items into lists of 0, 3 and 20,000; the same grid with chunk sizes 3, NaN, Infinity and 1 assigned to `constants.v8MaxSafeChunkSize`, as the development build answers (its 1,098 calls that never return, 1,094 insertions of a list into itself and 4 pushes of one onto itself, are listed, not run; `TestNeverReturns` runs five calls that never return, each in a child process that must not end by itself); 115/115 mutations caught (with the three packages below and `jsvalue.Array.Ref`) |
| micromark-util-resolve-all (`pkgs/micromark-util-resolve-all`) | 2.0.1 | MIT | ✅ match (reviewed) | 9 cases: resolvers shared by constructs and distinct ones, resolvers that change, copy, replace or drop the events, constructs without one, a null construct; every call recorded (which resolver, the array it was given, its length, the context) |
| micromark-util-combine-extensions (`pkgs/micromark-util-combine-extensions`) | 2.0.1 | MIT | ✅ match (reviewed) | 39 cases (16 of `combineExtensions`, 23 of `combineHtmlExtensions`): add before and after, single constructs, arrays, falsy values, codes as values (NaN among them), the key order of codes, hooks and token types, `__proto__` keys and what the prototypes they install do to the assignments after them, an extension combined twice, null and undefined elements; the result's keys in order and each value, or the TypeError |
| micromark-util-subtokenize (`pkgs/micromark-util-subtokenize`) | 2.1.0 | MIT | ✅ match (reviewed; `subtokenize` is tested through micromark, below, whose tokenizer it needs) | 4,480 calls: 160 seeded programs of every method of `SpliceBuffer` on buffers of numbers, and the first 40 again with each chunk size, each call with its result and the buffer's two halves after it; `subtokenize` through micromark's checks |
| micromark (`pkgs/micromark`) | 4.0.2 | MIT | ✅ match (reviewed; all but micromark/stream: the parser — `parse`, `preprocess`, `postprocess` — the HTML compiler `compile` and the `micromark` function) | under both export conditions: the events of 786 documents (14,838 events, each with its token's fields, text, text with tabs expanded and number of chunks), also as the document tokenizer gives them before postprocess, and of 2,000 seeded random ones; 9 configurations of turned-off constructs over all 786, 16 documents with the others (lineEnding, a nameless construct, an empty name); 11 test extensions over 68 documents; every document written in two to four parts, as strings and as UTF-8 bytes; 54 preprocess programs (66 calls: tabs, line endings across calls, NUL, byte order marks, invalid UTF-8, encoding labels) and 600 random byte strings; 56 misuses and uses of the tokenizer's API (the default build's TypeErrors and the development build's asserts; the parser's constructs changed by hand; attempts, tokens and codes made by hand); what a construct tried through `effects.interrupt` reads; 5 calls that never return, run in child processes; the development build's debug lines (966,222 lines in 2,786 traces); the HTML of the 786 documents under 7 option sets (5,502) and of the 2,000 random ones under 2, of 27 documents of its own under the 7, of 2 with a parse extension and of 13 byte strings; 43 test HTML extensions over 85 documents (3 also in other Go forms); 6 compilers used twice; 37 misuses of the compiler (handlers left out or replaced, a compiler used after a throw, events made by hand); see the micromark section |
| micromark-core-commonmark (`pkgs/micromark-core-commonmark`) | 2.0.3 | MIT | ✅ match (reviewed; all 22 constructs) | through micromark's checks, above |
| micromark-factory-space, -whitespace, -label, -title, -destination (`pkgs/micromark-factory-*`) | 2.0.1 | MIT | ✅ match (reviewed) | through micromark's checks, above |
| unist-util-is (`pkgs/unist-util-is`) | 6.0.1 | MIT | ✅ match (reviewed) | 1,344 cases: `is` (1,316: 18 kinds of node against 49 kinds of test, functions returning every kind of value among them; 252 pairs of index and parent, which it validates; the context in every shape of test; the reads it makes of logged objects), `convert` (22, with 183 calls of the checks it makes, and changes to the tests between them) and the identity of its checks (6); 18 calls on host objects, with every `in` check and read; see the unist section |
| unist-util-visit-parents (`pkgs/unist-util-visit-parents`, with `do-not-use-color`) | 6.0.2 | MIT | ✅ match (reviewed) | 983 walks: every argument shape, 28 visitor results at five points in both directions, 44 changes to the tree and the ancestors during the walk, 45 shapes of children, roots that are not nodes, a chain of 2,001 nodes, trees that hold themselves, trees of logged nodes, 300 seeded random walks; every call of the visitor and the tests with its `this` and arguments, every read of a logged node, and the tree after; 16 walks over host objects, with every `in` check and read; `color` on 8 strings |
| unist-util-visit (`pkgs/unist-util-visit`) | 5.1.0 | MIT | ✅ match (reviewed) | 976 walks, as visitParents's (37 changes to the tree), with the index the visitor gets (`indexOf`); 16 walks over host objects |
| unist-util-visit | 5.0.0 | MIT | ✅ as 5.1.0: its `lib/index.js` differs from 5.1.0's in JSDoc type comments only, and `index.js` is the same, so `pkgs/unist-util-visit` is its port | through 5.1.0's checks |
| @types/unist | 3.0.3 | MIT | N/A: types only (`index.d.ts`; `main` is empty) | - |
| mdast-util-from-markdown (`pkgs/mdast-util-from-markdown`) | 2.0.3 | MIT | ✅ match (reviewed) | under both builds: the tree of each of micromark's 786 corpus documents and the hash of the tree of its 2,000 random ones, 12 byte strings in encodings, 18 syntax configurations over 213 documents (37 of them lists without extensions), 182 scripted mdast extensions (handles, error handlers and transforms acting on the context and the tree, with everything they see logged); see the mdast section |
| mdast-util-to-string (`pkgs/mdast-util-to-string`) | 4.0.0 | MIT | ✅ match (reviewed) | 84 cases: nodes, lists and options of every kind, values joined, host objects with every `in` check and read |
| unist-util-stringify-position (`pkgs/unist-util-stringify-position`) | 4.0.0 | MIT | ✅ match (reviewed) | 73 cases: nodes, positions and points, lines and columns of every kind, host objects with every `in` check and read |
| unist-util-stringify-position | 3.0.3 | MIT | ✅ as 4.0.0: its `lib/index.js` differs from 4.0.0's in JSDoc type comments only, and `index.js` is the same (its package.json has `main` where 4.0.0 has `exports`), so `pkgs/unist-util-stringify-position` is its port | through 4.0.0's checks |
| @types/mdast | 4.0.4 | MIT | N/A: types only (`index.d.ts`; `main` is empty) | - |
| zwitch (`pkgs/zwitch`) | 2.0.4 | MIT | ✅ match (reviewed) | 16 cases, 114 calls: values of every kind against the key `type`, index keys of strings, arrays and typed arrays (past the end, of non-ASCII strings), `length`, a function's `name`, symbol types and inherited names; handlers that are no functions or null, no options, `this` and parameters, the switch's properties set between calls; every handler call with its `this` and arguments, every read and own-property check of host objects |
| longest-streak (`pkgs/longest-streak`) | 3.1.0 | MIT | ✅ match (reviewed) | 47 cases: streaks of one and more units, astral characters, values and substrings of every kind (undefined, null, numbers, booleans, symbols, BigInts, objects, arrays, functions, bytes) and the errors, in the order of the conversions; the empty substring, which never returns, in a child process |
| mdast-util-phrasing (`pkgs/mdast-util-phrasing`) | 4.1.0 | MIT | ✅ match (reviewed) | 45 cases: each of the 16 types and types near them (case, spaces, inherited names), values that are no node, host objects with every read |
| mdast-util-to-markdown (`pkgs/mdast-util-to-markdown`) | 2.1.2 | MIT | ✅ match (reviewed) | under both builds: the markdown of micromark's 786 corpus documents under 5 option sets (one as JSON text, four hashed) and of its 2,000 random documents under 2; 2,228 cases (600 seeded random trees): every node type, escapes, attention, options and their invalid values, extensions, handlers, join functions and unsafe patterns from callers, 196 with scripted handlers, peeks, joins and maps (55 of which call the state's functions or change the state), 32 with host objects that log every `in` check, own-property check and read; see the mdast-util-to-markdown section |
| @types/node | 18.16.9 | MIT | N/A: types only (`index.d.ts`; `main` is empty; no JavaScript) | - |
| @types/react | 19.1.8 | MIT | N/A: types only (`index.d.ts`; `main` is empty; no JavaScript) | - |
| @types/hast | 3.0.4 | MIT | N/A: types only (`index.d.ts`; `main` is empty; no JavaScript) | - |
| @types/react-dom | 19.1.6 | MIT | N/A: types only (`index.d.ts`; `main` is empty; no JavaScript) | - |
| @types/unist | 2.0.11 | MIT | N/A: types only (`index.d.ts`; `main` is empty; no JavaScript) | - |
| @types/json-schema | 7.0.15 | MIT | N/A: types only (`index.d.ts`; `main` is empty; no JavaScript) | - |
| @types/d3-selection | 3.0.12 | MIT | N/A: types only (`index.d.ts`; `main` is empty; no JavaScript) | - |
| @types/estree | 1.0.8 | MIT | N/A: types only (`index.d.ts`; `main` is empty; no JavaScript) | - |
| @types/hast | 2.3.10 | MIT | N/A: types only (`index.d.ts`; `main` is empty; no JavaScript) | - |
| @types/mdast | 3.0.15 | MIT | N/A: types only (`index.d.ts`; `main` is empty; no JavaScript) | - |
| @types/estree | 1.0.9 | MIT | N/A: types only (`index.d.ts`; `main` is empty; no JavaScript) | - |
| @types/istanbul-lib-coverage | 2.0.6 | MIT | N/A: types only (`index.d.ts`; `main` is empty; no JavaScript) | - |
| @types/debug | 4.1.12 | MIT | N/A: types only (`index.d.ts`; `main` is empty; no JavaScript) | - |
| @types/express | 4.17.25 | MIT | N/A: types only (`index.d.ts`; `main` is empty; no JavaScript) | - |
| @types/node-fetch | 2.6.13 | MIT | N/A: types only (`index.d.ts`; `main` is empty; no JavaScript) | - |
| @types/prop-types | 15.7.15 | MIT | N/A: types only (`index.d.ts`; `main` is empty; no JavaScript) | - |
| @types/connect | 3.4.38 | MIT | N/A: types only (`index.d.ts`; `main` is empty; no JavaScript) | - |
| @types/express | 5.0.6 | MIT | N/A: types only (`index.d.ts`; `main` is empty; no JavaScript) | - |
| @types/qs | 6.15.0 | MIT | N/A: types only (`index.d.ts`; `main` is empty; no JavaScript) | - |
| @types/tough-cookie | 4.0.5 | MIT | N/A: types only (`index.d.ts`; `main` is empty; no JavaScript) | - |
| @types/babel__core | 7.20.5 | MIT | N/A: types only (`index.d.ts`; `main` is empty; no JavaScript) | - |
| @types/trusted-types | 2.0.7 | MIT | N/A: types only (`index.d.ts`; `main` is empty; no JavaScript) | - |
| @types/estree-jsx | 1.0.5 | MIT | N/A: types only (`index.d.ts`; `main` is empty; no JavaScript) | - |
| @types/cors | 2.8.19 | MIT | N/A: types only (`index.d.ts`; `main` is empty; no JavaScript) | - |
| @types/uuid | 10.0.0 | MIT | N/A: types only (`index.d.ts`; `main` is empty; no JavaScript) | - |
| @types/ws | 8.18.1 | MIT | N/A: types only (`index.d.ts`; `main` is empty; no JavaScript) | - |
| @types/retry | 0.12.0 | MIT | N/A: types only (`index`; `main` is empty; no JavaScript) | - |
| @types/babel__traverse | 7.28.0 | MIT | N/A: types only (`index.d.ts`; `main` is empty; no JavaScript) | - |
| @types/responselike | 1.0.3 | MIT | N/A: types only (`index.d.ts`; `main` is empty; no JavaScript) | - |
| @types/d3-array | 3.2.2 | MIT | N/A: types only (`index.d.ts`; `main` is empty; no JavaScript) | - |
| @types/geojson | 7946.0.16 | MIT | N/A: types only (`index.d.ts`; `main` is empty; no JavaScript) | - |
| @types/d3-dsv | 3.0.7 | MIT | N/A: types only (`index.d.ts`; `main` is empty; no JavaScript) | - |
| @types/d3-color | 3.1.3 | MIT | N/A: types only (`index.d.ts`; `main` is empty; no JavaScript) | - |
| @types/d3-time | 3.0.4 | MIT | N/A: types only (`index.d.ts`; `main` is empty; no JavaScript) | - |
| @types/d3-path | 3.1.1 | MIT | N/A: types only (`index.d.ts`; `main` is empty; no JavaScript) | - |
| @types/d3-interpolate | 3.0.4 | MIT | N/A: types only (`index.d.ts`; `main` is empty; no JavaScript) | - |
| @types/ms | 2.1.0 | MIT | N/A: types only (`index.d.ts`; `main` is empty; no JavaScript) | - |
| @types/dom-webcodecs | 0.1.13 | MIT | N/A: types only (`index.d.ts`; `main` is empty; no JavaScript) | - |
| @types/range-parser | 1.2.7 | MIT | N/A: types only (`index.d.ts`; `main` is empty; no JavaScript) | - |
| @types/send | 1.2.1 | MIT | N/A: types only (`index.d.ts`; `main` is empty; no JavaScript) | - |
| @types/body-parser | 1.19.6 | MIT | N/A: types only (`index.d.ts`; `main` is empty; no JavaScript) | - |
| @types/http-errors | 2.0.5 | MIT | N/A: types only (`index.d.ts`; `main` is empty; no JavaScript) | - |
| @types/katex | 0.16.8 | MIT | N/A: types only (`index.d.ts`; `main` is empty; no JavaScript) | - |
| @types/prismjs | 1.26.6 | MIT | N/A: types only (`index.d.ts`; `main` is empty; no JavaScript) | - |
| @types/eslint-scope | 3.7.7 | MIT | N/A: types only (`index.d.ts`; `main` is empty; no JavaScript) | - |
| @types/gensync | 1.0.5 | MIT | N/A: types only (`index.d.ts`; `main` is empty; no JavaScript) | - |
| @types/jsesc | 2.5.1 | MIT | N/A: types only (`index.d.ts`; `main` is empty; no JavaScript) | - |
| @types/mute-stream | 0.0.4 | MIT | N/A: types only (`index.d.ts`; `main` is empty; no JavaScript) | - |
| @types/node | 20.19.37 | MIT | N/A: types only (`index.d.ts`; `main` is empty; no JavaScript) | - |
| @types/wrap-ansi | 3.0.0 | MIT | N/A: types only (`index.d.ts`, which package.json does not name: it has no `types` field; `main` is empty; no JavaScript) | - |
| @types/istanbul-reports | 3.0.4 | MIT | N/A: types only (`index.d.ts`; `main` is empty; no JavaScript) | - |
| @types/yargs | 17.0.35 | MIT | N/A: types only (`index.d.ts`; `main` is empty; no JavaScript) | - |
| @types/react-transition-group | 4.4.12 | MIT | N/A: types only (`index.d.ts`; `main` is empty; no JavaScript) | - |
| @types/aws-lambda | 8.10.152 | MIT | N/A: types only (`index.d.ts`; `main` is empty; no JavaScript) | - |
| @types/bunyan | 1.8.11 | MIT | N/A: types only (`index.d.ts`; `main` is empty; no JavaScript) | - |
| @types/memcached | 2.2.10 | MIT | N/A: types only (`index.d.ts`; `main` is empty; no JavaScript) | - |
| @types/mysql | 2.15.27 | MIT | N/A: types only (`index.d.ts`; `main` is empty; no JavaScript) | - |
| @types/oracledb | 6.5.2 | MIT | N/A: types only (`index.d.ts`; `main` is empty; no JavaScript) | - |
| @types/pg | 8.15.5 | MIT | N/A: types only (`index.d.ts`; `main` is empty; no JavaScript) | - |
| @types/pg-pool | 2.0.6 | MIT | N/A: types only (`index.d.ts`; `main` is empty; no JavaScript) | - |
| @types/tedious | 4.0.14 | MIT | N/A: types only (`index.d.ts`; `main` is empty; no JavaScript) | - |
| @types/resolve | 1.20.2 | MIT | N/A: types only (`index.d.ts`; `main` is empty; no JavaScript) | - |
| @types/jsonwebtoken | 9.0.10 | MIT | N/A: types only (`index.d.ts`; `main` is empty; no JavaScript) | - |
| @types/aria-query | 5.0.4 | MIT | N/A: types only (`index.d.ts`; `main` is empty; no JavaScript) | - |
| @types/use-sync-external-store | 0.0.6 | MIT | N/A: types only (`index.d.ts`; `main` is empty; no JavaScript) | - |
| @types/babel__generator | 7.27.0 | MIT | N/A: types only (`index.d.ts`; `main` is empty; no JavaScript) | - |
| @types/babel__template | 7.4.4 | MIT | N/A: types only (`index.d.ts`; `main` is empty; no JavaScript) | - |
| @types/cache-manager | 5.0.0 | MIT | N/A: a deprecated stub of a types package (no declaration file and no `types` field: cache-manager has its own types, and is the stub's one dependency; `main` is empty; no JavaScript) | - |
| @types/redis | 2.8.32 | MIT | N/A: types only (`index.d.ts`; `main` is empty; no JavaScript) | - |
| @types/http-cache-semantics | 4.2.0 | MIT | N/A: types only (`index.d.ts`; `main` is empty; no JavaScript) | - |
| @types/keyv | 3.1.4 | MIT | N/A: types only (`index.d.ts`; `main` is empty; no JavaScript) | - |
| @types/filesystem | 0.0.36 | MIT | N/A: types only (`index.d.ts`; `main` is empty; no JavaScript) | - |
| @types/har-format | 1.2.16 | MIT | N/A: types only (`index.d.ts`; `main` is empty; no JavaScript) | - |
| @types/d3-axis | 3.0.6 | MIT | N/A: types only (`index.d.ts`; `main` is empty; no JavaScript) | - |
| @types/d3-brush | 3.0.6 | MIT | N/A: types only (`index.d.ts`; `main` is empty; no JavaScript) | - |
| @types/d3-chord | 3.0.6 | MIT | N/A: types only (`index.d.ts`; `main` is empty; no JavaScript) | - |
| @types/d3-contour | 3.0.6 | MIT | N/A: types only (`index.d.ts`; `main` is empty; no JavaScript) | - |
| @types/d3-delaunay | 6.0.4 | MIT | N/A: types only (`index.d.ts`; `main` is empty; no JavaScript) | - |
| @types/d3-dispatch | 3.0.7 | MIT | N/A: types only (`index.d.ts`; `main` is empty; no JavaScript) | - |
| @types/d3-drag | 3.0.7 | MIT | N/A: types only (`index.d.ts`; `main` is empty; no JavaScript) | - |
| @types/d3-ease | 3.0.2 | MIT | N/A: types only (`index.d.ts`; `main` is empty; no JavaScript) | - |
| @types/d3-fetch | 3.0.7 | MIT | N/A: types only (`index.d.ts`; `main` is empty; no JavaScript) | - |
| @types/d3-force | 3.0.10 | MIT | N/A: types only (`index.d.ts`; `main` is empty; no JavaScript) | - |
| @types/d3-format | 3.0.4 | MIT | N/A: types only (`index.d.ts`; `main` is empty; no JavaScript) | - |
| @types/d3-geo | 3.1.1 | MIT | N/A: types only (`index.d.ts`; `main` is empty; no JavaScript) | - |
| @types/d3-hierarchy | 3.1.7 | MIT | N/A: types only (`index.d.ts`; `main` is empty; no JavaScript) | - |
| @types/d3-polygon | 3.0.2 | MIT | N/A: types only (`index.d.ts`; `main` is empty; no JavaScript) | - |
| @types/d3-quadtree | 3.0.6 | MIT | N/A: types only (`index.d.ts`; `main` is empty; no JavaScript) | - |
| @types/d3-random | 3.0.4 | MIT | N/A: types only (`index.d.ts`; `main` is empty; no JavaScript) | - |
| @types/d3-scale | 4.0.9 | MIT | N/A: types only (`index.d.ts`; `main` is empty; no JavaScript) | - |
| @types/d3-scale-chromatic | 3.1.0 | MIT | N/A: types only (`index.d.ts`; `main` is empty; no JavaScript) | - |
| @types/d3-shape | 3.2.0 | MIT | N/A: types only (`index.d.ts`; `main` is empty; no JavaScript) | - |
| @types/d3-time-format | 4.0.3 | MIT | N/A: types only (`index.d.ts`; `main` is empty; no JavaScript) | - |
| @types/d3-timer | 3.0.2 | MIT | N/A: types only (`index.d.ts`; `main` is empty; no JavaScript) | - |
| @types/d3-transition | 3.0.9 | MIT | N/A: types only (`index.d.ts`; `main` is empty; no JavaScript) | - |
| @types/d3-zoom | 3.0.8 | MIT | N/A: types only (`index.d.ts`; `main` is empty; no JavaScript) | - |
| @types/eslint | 9.6.1 | MIT | N/A: types only (`index.d.ts`; `main` is empty; no JavaScript) | - |
| @types/express-serve-static-core | 4.19.8 | MIT | N/A: types only (`index.d.ts`; `main` is empty; no JavaScript) | - |
| @types/serve-static | 1.15.10 | MIT | N/A: types only (`index.d.ts`; `main` is empty; no JavaScript) | - |
| @types/express-serve-static-core | 5.1.1 | MIT | N/A: types only (`index.d.ts`; `main` is empty; no JavaScript) | - |
| @types/serve-static | 2.2.0 | MIT | N/A: types only (`index.d.ts`; `main` is empty; no JavaScript) | - |
| @types/filewriter | 0.0.33 | MIT | N/A: types only (`index.d.ts`; `main` is empty; no JavaScript) | - |
| @types/istanbul-lib-report | 3.0.3 | MIT | N/A: types only (`index.d.ts`; `main` is empty; no JavaScript) | - |
| @types/linkify-it | 5.0.0 | MIT | N/A: types only (`index.d.ts`; `main` is empty; no JavaScript) | - |
| @types/mdurl | 2.0.0 | MIT | N/A: types only (`index.d.ts`; `main` is empty; no JavaScript) | - |
| @types/request | 2.48.13 | MIT | N/A: types only (`index.d.ts`; `main` is empty; no JavaScript) | - |
| @types/pg | 8.15.6 | MIT | N/A: types only (`index.d.ts`; `main` is empty; no JavaScript) | - |
| @types/caseless | 0.12.5 | MIT | N/A: types only (`index.d.ts`; `main` is empty; no JavaScript) | - |
| @types/mime | 1.3.5 | MIT | N/A: types only (`index.d.ts`; `main` is empty; no JavaScript) | - |
| @types/send | 0.17.6 | MIT | N/A: types only (`index.d.ts`; `main` is empty; no JavaScript) | - |
| @types/yargs-parser | 21.0.3 | MIT | N/A: types only (`index.d.ts`; `main` is empty; no JavaScript) | - |
| @types/validator | 13.15.10 | MIT | N/A: types only (`index.d.ts`; `main` is empty; no JavaScript) | - |
| @types/parse-json | 4.0.2 | MIT | N/A: types only (`index.d.ts`; `main` is empty; no JavaScript) | - |
| @types/luxon | 3.7.1 | MIT | N/A: types only (`index.d.ts`; `main` is empty; no JavaScript) | - |
| @types/cacheable-request | 6.0.3 | MIT | N/A: types only (`index.d.ts`; `main` is empty; no JavaScript) | - |
| @types/node | 18.19.130 | MIT | N/A: types only (`index.d.ts`; `main` is empty; no JavaScript) | - |
| @types/react-reconciler | 0.28.9 | MIT | N/A: types only (`index.d.ts`; `main` is empty; no JavaScript) | - |
| @types/node | 12.20.55 | MIT | N/A: types only (`index.d.ts`; `main` is empty; no JavaScript) | - |
| @types/ws | 7.4.7 | MIT | N/A: types only (`index.d.ts`; `main` is empty; no JavaScript) | - |
| @types/jsdom | 20.0.1 | MIT | N/A: types only (`index.d.ts`; `main` is empty; no JavaScript) | - |
| @types/graceful-fs | 4.1.9 | MIT | N/A: types only (`index.d.ts`; `main` is empty; no JavaScript) | - |
| @types/stack-utils | 2.0.3 | MIT | N/A: types only (`index.d.ts`; `main` is empty; no JavaScript) | - |
| @types/diff-match-patch | 1.0.36 | MIT | N/A: types only (`index.d.ts`; `main` is empty; no JavaScript) | - |
| @types/dom-mediacapture-transform | 0.1.11 | MIT | N/A: types only (`index.d.ts`; `main` is empty; no JavaScript) | - |
| @types/d3 | 7.4.3 | MIT | N/A: types only (`index.d.ts`; `main` is empty; no JavaScript) | - |
| @types/retry | 0.12.2 | MIT | N/A: types only (`index.d.ts`; `main` is empty; no JavaScript) | - |
| @types/markdown-it | 14.1.2 | MIT | N/A: types only (`index.d.ts`; `main` is empty; no JavaScript) | - |
| @types/react-reconciler | 0.33.0 | MIT | N/A: types only (`index.d.ts`; `main` is empty; no JavaScript) | - |
| @types/sortablejs | 1.15.9 | MIT | N/A: types only (`index.d.ts`; `main` is empty; no JavaScript) | - |
| @types/is-hotkey | 0.1.10 | MIT | N/A: types only (`index.d.ts`; `main` is empty; no JavaScript) | - |
| @types/lodash | 4.17.24 | MIT | N/A: types only (`index.d.ts`; `main` is empty; no JavaScript) | - |
| @types/multipipe | 3.0.5 | MIT | N/A: types only (`index.d.ts`; `main` is empty; no JavaScript) | - |
| @types/readable-stream | 4.0.23 | MIT | N/A: types only (`index.d.ts`; `main` is empty; no JavaScript) | - |
| @types/json5 | 0.0.29 | MIT | N/A: types only (`index.d.ts`; `main` is empty; no JavaScript); the tarball has no licence file (package.json: MIT) | - |
| @types/semver | 7.7.1 | MIT | N/A: types only (`index.d.ts`; `main` is empty; no JavaScript) | - |
| @types/uuid | 8.3.4 | MIT | N/A: types only (`index.d.ts`; `main` is empty; no JavaScript) | - |

| slash (`pkgs/slash`) | 3.0.0 | MIT | ✅ match (reviewed) | 52 calls: backslash, extended-length and non-ASCII paths, values of every kind and V8's TypeErrors; 221/221 mutations caught, 9 changes equivalent (with the 16 packages below and internal/jsregexp) |
| picocolors (`pkgs/picocolors`) | 1.1.1 | ISC | ✅ match (reviewed; the Node build; the browser build is not ported) | 24 pinned environments (NO_COLOR, FORCE_COLOR, TERM, CI, --color, --no-color, platform, stdout's TTY): isColorSupported, the keys and the 41 formatters over 30 inputs each (29,520 outputs; a closing code before the opening code's length, once after it and several times); createColors with 14 arguments (17,220 outputs) |
| clsx (`pkgs/clsx`, with `clsx/lite` in `pkgs/clsx/lite`) | 2.1.1 | MIT | ✅ match (reviewed; both entry points, both builds) | 409 calls (205 of `clsx`, 204 of `clsx/lite`), each through the require and the import build, which the oracle requires to agree: strings, numbers, falsy values, objects and their key order, nested arrays, values of every kind, an array that holds itself, 150 seeded random calls |
| strip-ansi (`pkgs/strip-ansi`) | 6.0.1 | MIT | ✅ match (reviewed) | 114 calls |
| ansi-regex (`pkgs/ansi-regex`) | 5.0.1 | MIT | ✅ match (reviewed) | 47 calls (options of every kind, host objects), the source, 7 RegExp programs (exec, test, lastIndex before, at and past the end, between the halves of an astral character, kept from one string to the next), the matches in 1,881 strings (600 seeded; 1,213 with every printable ASCII character at each place of the expression, and its counts of digits at their bounds) |
| nullthrows (`pkgs/nullthrows`) | 1.1.1 | MIT | ✅ match (reviewed) | 99 calls: values of every kind, messages of every kind, framesToPop |
| invariant (`pkgs/invariant`) | 2.2.4 | MIT | ✅ match (reviewed; the Node build; the browser build is not ported) | 53 calls in each of the 24 pinned environments (NODE_ENV unset, production, development, empty, PRODUCTION): 1,272 |
| loose-envify | 1.4.0 | MIT | N/A: listed in invariant's dependencies, but no build of invariant requires it; it is the browserify transform that invariant's package.json names, which inlines `process.env.NODE_ENV` when a bundle is built | - |
| escape-html (`pkgs/escape-html`) | 1.0.3 | MIT | ✅ match (reviewed) | 53 calls |
| base64-js (`pkgs/base64-js`) | 1.5.1 | MIT | ✅ match (reviewed) | 892 calls: 335 strings through byteLength and toByteArray (valid, padded, URL-safe, invalid, odd lengths, 200 seeded, 100 encodings of random bytes, a 40,000-byte round trip), array-likes of every kind through fromByteArray (elements above 255, 2^31 and 2^32, negative, fractional, strings, BigInts, symbols, host objects; the 16,383-byte chunks), values of every kind |
| is-glob (`pkgs/is-glob`) | 4.0.3 | MIT | ✅ match (reviewed) | 3,425 calls: 1,673 patterns (1,500 seeded; 89 for the strict check's searches, escapes and line terminators), strict and relaxed, options of every kind |
| is-extglob (`pkgs/is-extglob`) | 2.1.1 | MIT | ✅ match (reviewed) | 1,707 calls: the 1,673 patterns of is-glob (every line terminator after a backslash and inside a group among them), values of every kind |
| string-width (`pkgs/string-width`) | 4.2.3 | MIT | ✅ match (reviewed) | 1,061 calls: control, combining, fullwidth, ANSI and emoji strings, parts of the emoji corpus |
| emoji-regex (`pkgs/emoji-regex`) | 8.0.0 | MIT | ✅ match (reviewed; its "main"; `text.js` and the `es2015` builds are not ported) | the matches of the expression in all 4,270 strings of its language, 1,158 prefixes and 303 suffixes of them, 2,000 seeded mixtures; every code point alone (1,102 matched, in 84 runs); 5 RegExp programs; the source |
| is-fullwidth-code-point (`pkgs/is-fullwidth-code-point`) | 3.0.0 | MIT | ✅ match (reviewed) | 144 calls: every bound of every range and its neighbours, fractions, numeric strings, BigInts, values of every kind |
| jest-get-type (`pkgs/jest-get-type`) | 29.6.3 | MIT | ✅ match (reviewed) | 78 calls of getType and isPrimitive, host objects with every read of constructor |
| extend (`pkgs/extend`) | 3.0.2 | MIT | ✅ match (reviewed) | 64 calls: shallow and deep, arrays into objects and back, arrays with undefined elements and indices past the end, an array value before a plain object, string sources, `__proto__` as an own key (also onto an array, a function, a typed array and a host object), own constructors (with prototypes that are no objects), host objects (one whose constructor is a function), values of every kind, a source that holds itself; every named value after the call |
| flow-enums-runtime (`pkgs/flow-enums-runtime`) | 0.0.6 | MIT | ✅ match (reviewed) | 51 enums (19 `Enum`, 32 `Enum.Mirrored`) and 3,101 calls of their methods: duplicate values, NaN, 0 and -0, index keys, members named like the methods, symbol members, redefinitions (of a symbol whose description V8 shortens too), host objects |
| fast-deep-equal (`pkgs/fast-deep-equal`, with `es6`, `react` and `es6/react`) | 3.1.3 | MIT | ✅ match (every build: its "main", and since batch 3 `es6/index.js`, `react.js` and `es6/react.js`) | 2,964 calls: every ordered pair of 52 values (primitives, NaN, objects, arrays, RegExps, Dates, Maps, Sets, errors, Uint8Arrays, own valueOf and toString, own constructors, host objects), 7 more (shared values, hosts), 250 random values against changed copies of themselves, 3 that hold themselves; host objects' keys and the kinds only Go builds by API tests; 460/460 mutations caught, 11 changes equivalent (with the 20 packages below and internal/jsfunc, jssort and jslocale); reviewed; batch 3: 5,931 calls of `es6` (ordered pairs of values of every kind, with Maps, Sets, typed arrays and DataViews), 149 of `react` and 151 of `es6/react` (React elements with owners), 148 of the "main" beside them, and 4 calls of `es6` and `es6/react` that never return (two DataViews) |
| content-type (`pkgs/content-type`) | 1.0.5 | MIT | ✅ match | 427 calls: headers of every shape, request- and response-like objects, format of objects and their parameters, values of every kind, 300 random headers and objects; reviewed |
| once (`pkgs/once`) | 1.4.0 | ISC | ✅ match | 7 programs, 68 ops: once and strict, calls with and without this (globalThis), the properties of the function and of the last argument, values of every kind; reviewed |
| wrappy (`pkgs/wrappy`) | 1.0.2 | ISC | ✅ match | 1 program, 24 ops: wrapper and callback properties, both arguments, callbacks of every kind (those only Go builds by API tests); reviewed |
| encodeurl (`pkgs/encodeurl`) | 2.0.0 | MIT | ✅ match | 325 calls: each character after a % that begins no percent-encoding, 150 random strings; reviewed |
| classnames (`pkgs/classnames`, with `bind` and `dedupe`) | 2.5.1 | MIT | ✅ match (all three entry points) | 462 calls: strings, numbers, objects, nested arrays (and arrays that hold themselves), own toString methods of every kind, `this` of every kind for bind, each name that an object inherits, 240 random calls; reviewed |
| isarray (`pkgs/isarray`) | 2.0.5 | MIT | ✅ match (the module is Array.isArray) | 30 calls; reviewed |
| statuses (`pkgs/statuses`) | 2.0.2 | MIT | ✅ match | the six tables, 418 calls (every number from 197 to 512), 1 program that changes the tables; reviewed |
| comma-separated-tokens (`pkgs/comma-separated-tokens`) | 2.0.3 | MIT | ✅ match | 260 calls; reviewed |
| space-separated-tokens (`pkgs/space-separated-tokens`) | 2.0.2 | MIT | ✅ match | 234 calls; reviewed |
| punycode (`pkgs/punycode`) | 2.3.1 | MIT | ✅ match | 1,047 calls: encode and decode (each overflow check, invalid input), toASCII and toUnicode of domains and email addresses, ucs2, values of every kind, 720 random calls; reviewed |
| deepmerge (`pkgs/deepmerge`) | 4.3.1 | MIT | ✅ match (its "main", `dist/cjs.js`) | 384 calls: objects, arrays, symbols, `__proto__`, React elements, options with scripted functions (every call logged), clone false, `all`, a function target, 240 random merges; the bound on nesting, per call and beside other goroutines, by API tests; reviewed |
| normalize-path (`pkgs/normalize-path`) | 3.0.0 | MIT | ✅ match | 285 calls; reviewed |
| ieee754 (`pkgs/ieee754`) | 1.2.1 | BSD-3-Clause | ✅ match | 1,273 calls: read and write of 30 numbers in 5 formats both ways, random numbers and bit patterns in 12 formats, subnormal numbers in 5 formats wider than a double's, buffers and arguments of every kind; Math.log against V8's by a table; reviewed |
| escape-string-regexp (`pkgs/escape-string-regexp`) | 4.0.0 | MIT | ✅ match | 84 calls; reviewed |
| object-assign (`pkgs/object-assign`) | 4.1.1 | MIT | ✅ match (the module is Object.assign; its ponyfill too) | 202 calls: 101 through Object.assign and 101 through the ponyfill; the targets and sources only Go builds by API tests; reviewed |
| range-parser (`pkgs/range-parser`) | 1.2.1 | MIT | ✅ match | 658 calls: 32 headers against 11 sizes, combine, values of every kind, 250 random headers; reviewed |
| fast-json-stable-stringify (`pkgs/fast-json-stable-stringify`) | 2.1.0 | MIT | ✅ match | 479 calls: JSON of every kind, toJSON, Dates, cycles (and arrays that hold themselves), comparators of the caller's (consistent and not, every call logged) up to 257 keys, options of every kind, 222 random calls; reviewed |
| camelcase (`pkgs/camelcase`) | 6.3.0 | MIT | ✅ match | 3,463 calls: 130 strings with each option, 49 strings in 22 locales, 158 language tags (ICU's limits among them), locale lists of every kind, options of every kind, 450 random strings; plus internal/jslocale's 15,756 mappings in 5 languages; reviewed |
| pathe (`pkgs/pathe`, with `pathe/utils`) | 2.0.3 | MIT | ✅ match (both builds of both entry points) | 4,730 calls in a Linux and a Windows process, each through both builds: every function on 53 paths, on random paths and on values of every kind, matchesGlob of 327 globs (18,406 path matches; UNC paths among them), aliases, the Proxies; plus 56 regular expressions as V8 parses and matches them; reviewed |
| eventemitter3 (`pkgs/eventemitter3`) | 5.0.4 | MIT | ✅ match (both builds) | 41 programs, 1,376 ops (30 of the programs random): names of every kind, contexts, once, removal by function, context and once, listeners that change the emitter during emit; reviewed |
| @smithy/types (`pkgs/smithy/types`) | 4.13.0 | Apache-2.0 | ✅ match (reviewed) | 64 cases: the seven enums and SMITHY_CONTEXT_KEY as recorded exports, 291/291 mutations caught (with the nine packages below and internal/nodebuf, jsx and nodeurl); getDefaultClientConfiguration over runtime configurations of every kind and a program that changes one (the constructors read late), resolveDefaultRuntimeConfig over lists of algorithms of every kind (keys of every type, Sets, Maps, throwing and missing methods) and configurations without the method; see the @smithy section |
| @smithy/is-array-buffer (`pkgs/smithy/is-array-buffer`) | 4.2.2 | Apache-2.0 | ✅ match (reviewed) | 77 cases: values of every kind, views of every typed-array kind |
| @smithy/util-buffer-from (`pkgs/smithy/util-buffer-from`) | 4.2.2 | Apache-2.0 | ✅ match (reviewed) | 2,993 cases: fromArrayBuffer over two grids of offsets and lengths and of other inputs with no, one and two more arguments (aliasing checked); fromString of strings under encoding names in every case, falsy ones and unknown ones of each length, long strings, random ones, surrogates at the bounds of their ranges, and values that are no string |
| @smithy/util-utf8 (`pkgs/smithy/util-utf8`, browser build `browser`) | 4.2.2 | Apache-2.0 | ✅ match (reviewed) | 1,000 cases under each build: fromUtf8, toUint8Array (views of every kind, ArrayBuffers, arrays, array-likes, primitives; aliasing checked) and toUtf8 (views, objects that look like views, logged reads, random byte strings and the bounds of the UTF-8 decoder) |
| @smithy/util-base64 (`pkgs/smithy/util-base64`, browser build `browser`) | 4.3.2 | Apache-2.0 | ✅ match (reviewed) | 1,312 cases of the Node build, 1,313 of the browser build (the react-native composition checked to give the same): strings of every padding shape to bytes, values of every kind to bytes and to base64, array-likes, random strings and random byte strings, logged reads |
| @smithy/util-middleware (`pkgs/smithy/util-middleware`) | 4.2.11 | Apache-2.0 | ✅ match (reviewed) | 45 cases: getSmithyContext of contexts of every kind (strict-mode assignment), normalizeProvider of values with the promises it returns |
| @smithy/property-provider (`pkgs/smithy/property-provider`) | 4.2.11 | Apache-2.0 | ✅ match (reviewed) | 368 cases: the three error classes over messages and options (the logger's debug call), `from` over sources of every kind, chain, fromStatic and memoize programs, groups of calls in one macrotask, with every promise settlement in order |
| @smithy/protocol-http (`pkgs/smithy/protocol-http`) | 5.3.11 | Apache-2.0 | ✅ match (reviewed) | 473 cases: Field and its methods (over arrays, typed arrays, collections and host objects), Fields (inherited names, a "__proto__" field), HttpRequest over options of every kind with clone and isInstance, HttpResponse, the handler extension configuration, isValidHostname |
| @smithy/querystring-parser (`pkgs/smithy/querystring-parser`) | 4.2.11 | Apache-2.0 | ✅ match (reviewed) | 535 cases: query strings (inherited names, "__proto__" and the prototype it makes, malformed escapes, lone surrogates), values used through their methods (what replace and split return, of every kind), random strings, and clones of HttpRequest that read queries |
| @smithy/url-parser (`pkgs/smithy/url-parser`) | 4.2.11 | Apache-2.0 | ✅ match (reviewed) | 3,092 cases: 5,406 URLs (each also through `new URL(s)`, Node's parser, ported as `internal/nodeurl`; domains that need IDNA are not ported), values destructured |
| json-schema (`pkgs/json-schema`, with `lib/links.js` in `pkgs/json-schema/links`) | 0.4.0 | AFL-2.1 OR BSD-3-Clause (ported under BSD-3-Clause) | ✅ match | 927 calls of validate, checkPropertyChange and mustBeValid: every keyword of the early drafts, union types, constructors as types and as classes with instances of every kind, tuples, additionalProperties, coercion, existingOnly, filtering, patterns (internal/jsre, checked on 321 expressions), host objects; 35 calls and 1 program of links (getLink, substitute, the cache); 336/336 mutations caught, 9 changes equivalent (with the other ports of batch 3, fast-deep-equal's three builds among them, and internal/jsjson, jsglobal and jsre); reviewed |
| @standard-schema/spec | 1.1.0 | MIT | N/A: exports nothing at run time (its require build only `__esModule`, its import build nothing; both recorded); the rest is TypeScript types | - |
| domelementtype (`pkgs/domelementtype`) | 2.3.0 | BSD-2-Clause | ✅ match (both builds) | 50 calls of isTag, the enum and its constants, 1 program that changes the enum; reviewed |
| domhandler (`pkgs/domhandler`) | 5.0.3 | BSD-2-Clause | ✅ match (both builds; they differ in cloneNode, both ported) | 10 programs, 254 ops: every parser event, options of every kind, callbacks and elementCB with their this, errors, nodes made and changed, the node classes' getters and setters, cloneNode deep and shallow (17 calls of the two builds' cloneNode, attribs of every kind); reviewed |
| @tokenizer/token | 0.3.0 | MIT | N/A: types only (`index.d.ts`; "main" is empty, so its require fails with MODULE_NOT_FOUND, recorded); the tarball has no licence file | - |
| istanbul-lib-coverage (`pkgs/istanbul-lib-coverage`) | 3.2.2 | BSD-3-Clause | ✅ match | 77 programs, 209 ops: coverage maps, file coverages and summaries made from data of every kind, merged (with branch-true counts), filtered, reset, line and branch coverage, the nearest containers, host objects; reviewed |
| is-stream (`pkgs/is-stream`) | 2.0.1 | MIT | ✅ match | 280 calls of the five checks: stream shapes, states of every type, host objects; reviewed |
| bs58 (`pkgs/bs58`) | 5.0.0 | MIT | ✅ match | 585 calls of encode, decode and decodeUnsafe; reviewed |
| base-x (`pkgs/base-x`) | 4.0.1 | MIT | ✅ match | 737 calls: alphabets of every kind and length (ambiguous, too long, non-strings), encode of arrays, typed arrays and views, decode of strings of every kind; Math.log (fdlibm's, as V8's) on 900 and more numbers, the ratio of every base and 20,000 bit patterns around its branches; reviewed |
| yallist (`pkgs/yallist`) | 4.0.0 | ISC | ✅ match | 66 programs, 449 ops: every method, with and without new, lists made from arrays, Maps and iterables, nodes and lengths a program changes, thisp of every kind; reviewed |
| fast-safe-stringify (`pkgs/fast-safe-stringify`) | 2.1.1 | MIT | ✅ match | 191 calls of stringify and stable: circles, depth and edge limits, replacers, toJSON, sorted keys, values that cannot be serialized, host objects with every assignment logged; internal/jsjson's JSON.stringify on 145 calls; reviewed |
| natural-compare (`pkgs/natural-compare`) | 1.4.0 | MIT (no licence file: the notice of its index.js is kept in the Go file) | ✅ match | 2,190 calls: strings of letters and numbers, alphabets (`String.alphabet`), values of every kind; 4 calls that never return, as in the original; reviewed |
| jest-regex-util (`pkgs/jest-regex-util`) | 29.6.3 | MIT | ✅ match | 211 calls, in processes with `/` and with `\` as `path.sep`; reviewed |
| @emotion/memoize (`pkgs/emotion/memoize`) | 0.9.0 | MIT | ✅ match (both builds) | 12 programs, 56 ops: keys of every kind (symbols, Object.prototype's names), results cached and not; reviewed |
| @emotion/utils (`pkgs/emotion/utils`) | 1.4.2 | MIT | ✅ match (every build: default, browser, edge-light, worker, workerd, import) | 140 calls of getRegisteredStyles, registerStyles and insertStyles in each of 8 processes (the export conditions, a global document, NODE_ENV production), caches of every kind with every insert logged; reviewed |
| uint8array-extras (`pkgs/uint8array-extras`) | 1.5.0 | MIT | ✅ match | 1,701 calls of its 18 functions: checks of every kind of value, concatenation, comparison, 4 encodings, Base64 (URL-safe, padding, invalid input of every short form), hex; 267 calls of Node's TextDecoder for the encoding of each of its 228 labels and of others; reviewed |
| universalify (`pkgs/universalify`) | 2.0.1 | MIT | ✅ match | 43 programs, 195 ops on a microtask queue: fromCallback and fromPromise with and without callbacks, resolutions and rejections, callbacks that throw (the unhandled rejection), this, names and own apply methods; reviewed |
| web-namespaces (`pkgs/web-namespaces`) | 2.0.1 | MIT | ✅ match (both builds) | the object, in key order; reviewed |
| module-details-from-path (`pkgs/module-details-from-path`) | 1.0.4 | MIT | ✅ match | 53 calls, in processes with `/` and with `\` as `path.sep`; reviewed |
| strip-json-comments (`pkgs/strip-json-comments`) | 3.1.1 | MIT | ✅ match | 125 calls: comments of both kinds, in and out of strings, escapes, CRLF, whitespace option; reviewed |
| sisteransi (`pkgs/sisteransi`) | 1.0.5 | MIT | ✅ match | 1,095 calls of the cursor, scroll and erase codes with counts and positions of every kind (BigInts, huge and infinite counts, V8's RangeErrors); reviewed |
| json-stringify-safe (`pkgs/json-stringify-safe`) | 5.0.1 | ISC | ✅ match | 92 calls and 1 program of stringify and getSerialize: circles, replacers and cycle replacers with their this (sloppy code), spaces; reviewed |
| @floating-ui/utils (`pkgs/floating-ui/utils`, with `./dom` in `pkgs/floating-ui/utils/dom`) | 0.2.11 | MIT | ✅ match (both builds of both entry points; `./dom`: Node behaviour only, no window) | 990 calls of the main entry point's functions (placements, sides, alignments, rects, padding, clamps of every kind), 1 program; 414 calls of `./dom` as it runs in Node (no window: its checks false, the window fallbacks' ReferenceError) on mock nodes, windows and styles; reviewed |

Licences of the N/A rows were checked in each tarball (`LICENSE` with the MIT/ISC text and copyright, and the
`package.json` licence field). For the 136 `@types` rows added on 2026-12-06, a script read each tarball's package.json
and file list: each says MIT and holds no JavaScript, and each but @types/json5 0.0.29 has a licence file. A row quotes
the package's `types` (or `typings`) field. Two packages have none: @types/wrap-ansi 3.0.0, whose `index.d.ts`
TypeScript finds by default, and @types/cache-manager 5.0.0, a deprecated stub with no declaration file at all, since
cache-manager (7.2.8 in the ranking) has its own types. The review of 2026-12-07 extracted the 136 tarballs and checked
each row against its package.json and files: the name, version and licence, an empty `main`, no file but declarations
(`.d.ts`, `.d.mts`), package.json, the README and the licence (and @types/json5's `types-metadata.json`), and every
`exports` and `typesVersions` target a declaration file, `./package.json` or a pattern over those files (`./*`, and
`ts4.8/*`, `ts5.0/*` and `ts5.6/*` in `typesVersions`). Other versions of the chalk family in the ranking are not yet
ported: chalk 5.6.2,
ansi-styles 5.2.0 and 6.2.3, supports-color 5.5.0 and 8.1.1, has-flag 3.0.0. Nor are the Babel 8 versions in the ranking:
@babel/types 8.0.5, @babel/helper-validator-identifier 8.0.4, @babel/helper-string-parser 8.0.0. Nor are the 1.x
micromark-util versions in the ranking: micromark-util-types 1.1.0, micromark-util-symbol 1.1.0, micromark-util-character
1.2.0, micromark-util-encode 1.1.0, micromark-util-html-tag-name 1.2.0, micromark-util-normalize-identifier 1.1.0,
micromark-util-decode-numeric-character-reference 1.1.0, micromark-util-decode-string 1.1.0, micromark-util-sanitize-uri
1.2.0, micromark-util-classify-character 1.1.0, micromark-util-chunked 1.1.0, micromark-util-resolve-all 1.1.0,
micromark-util-combine-extensions 1.1.0, micromark-util-subtokenize 1.1.0. Nor are micromark 3.2.0,
micromark-core-commonmark 1.1.0 and the micromark-factory packages 1.1.0 (`space`, `whitespace`, `label`, `title`,
`destination`). Nor are the earlier majors of the unist utilities in the ranking: unist-util-visit 4.1.2,
unist-util-visit-parents 5.1.3 and unist-util-is 5.2.1. Nor are those of the mdast utilities: mdast-util-from-markdown
1.3.1 and mdast-util-to-string 3.2.0 (@types/mdast 3.0.15 is types only). Nor are the other versions of the small
utilities of batch 1 in the lockfile: clsx 1.1.1 and 1.2.1, strip-ansi 7.2.0, ansi-regex 6.2.2, base64-js 0.0.8,
string-width 5.1.2 and emoji-regex 9.2.2. Nor are base-x 3.0.11 and 5.0.1, the other versions of base-x in the
ranking.

## Adapters (Go stand-ins for V8 internals) — `internal/nodeutil/adapters.go`
- `Proxy{Target, Handler, Revoked}` — what getProxyDetails returns.
- `Promise{State, Result}`, `WeakSet{Items}`, `WeakMap{Keys, Values}`, `MapIterator`, `SetIterator` — what
  getPromiseDetails / previewEntries return.
- `CustomInspector` interface = `[util.inspect.custom]`; optional `JSModeler` gives the plain-object form used
  when the hook is off or returns itself.
- `Cwd` and `BuiltinModules` feed stack-trace colouring.

## Remaining gaps in nodeutil
Not modelled (the value model has no field for it):
- Functions' own hidden properties (`length`, `name`, `prototype`, and the `Symbol.toStringTag` of
  async / generator functions) and arguments objects' `callee` / `Symbol.iterator`, so `showHidden`
  and `%o` print `[Function: f]` where Node adds `{ [length]: 0, [name]: 'f', [prototype]: … }`.
- The prototype getters Node lists with `showHidden` for `Float16Array` and `SharedArrayBuffer`
  (their constructors are not in `builtInObjects`, see below).
- V8's internal constructor name for a null-prototype object: `Object.setPrototypeOf(new Foo(), null)`
  prints `[Foo: null prototype]` in Node and `[Object: null prototype]` here; an own *enumerable*
  `Symbol.toStringTag` likewise names the prefix in Node. Built-in prototype objects themselves
  (`Array.prototype` → `Object(0) []`, `Map.prototype` → `Object [Map] {}`).
- `Date` / `RegExp` / `Error` values whose constructor name is `Object` take Node's plain-object
  branch; the Go types always print as their kind.
- User `toString` / `Symbol.toPrimitive` methods cannot run: `%s` on such an object prints
  `[object Object]`; `String(date)` uses Go's zone abbreviation, not ICU's long zone name (only the
  NaN-ness matters for `%i` / `%f`).
- `depth: null` cannot be passed to a custom inspector (Go has no null; it receives `+Inf`); an error's
  non-string `stack` is formatted with Node's NaN recursion depth (`ctx.nanDepth`).
- A getter that returns a function: Node's `formatPrimitive` throws and prints
  `<Inspection threw (TypeError … with a V8 stack)>`; Go prints the function.
Deliberate differences:
- A `node_modules/<name>` stack frame with no separator after the module name makes Node loop
  forever in `markNodeModules` (verified: `at f (/a/node_modules/foo)` hangs); the Go port returns the
  line with the module name underlined.
- A fractional or NaN `maxArrayLength` on typed arrays, iterators and weak collections throws
  `RangeError: Invalid array length` in Node (`new Array(maxLength)`); Go prints `floor(maxLength)`
  entries. Arrays, Sets, Maps, ArrayBuffers and strings follow Node exactly (`… 1.5 more items`).
- `highlightRegExp` with an empty or invalid `RegExpColors` palette throws in Node and panics here.
- A `%j` of a BigInt throws in Node and panics here (`TypeError: Do not know how to serialize a BigInt`).
Cannot be verified / reproduced:
- External values are translated but cannot be verified against Node without a native addon.
- Cross-context (vm) objects: the stripped options object passed to their custom hooks.
- "Maximum call stack size exceeded" interruption (Go recursion depth differs from V8).
- Mutating `inspect.defaultOptions` / `inspect.styles` / `inspect.colors`, and the legacy positional
  `inspect(obj, showHidden, depth, colors)` form.
- Lone UTF-16 surrogates in strings (Go strings cannot hold them).
- NFC normalisation before the ICU width uses golang.org/x/text (Unicode 15.0); Node's ICU 78 is
  Unicode 17.0, so a string containing a composition added after Unicode 15 may differ in width.
  The per-code-point width table itself is generated from Node's ICU.
Review notes:
- `builtInObjects` (proto.go) is the set inspect.js captures when it loads, before Node installs
  Buffer, the web globals, SharedArrayBuffer, Float16Array and WebAssembly; `tools/builtin_objects.cjs`
  measures it through `util.format('%s')`. It decides `%s` (inspect vs `String()`), when prototype
  properties are listed, and where the prototype walk stops.
- Numeric options in `parity/nodeutil/cases.json` may be the strings `"Infinity"` / `"NaN"`; an
  error spec's `stack` may be any spec (object, `false`, `0`, `null`); `nullProto`, `lastIndex`,
  iterator `props` and `id` on `fn` / `err` specs are supported by both builders.

## debug
- Each Debugger copies `InspectOpts` when created (`createDebug.init`); `%o` / `%O` format with that
  copy after setting its `colors` to the instance's `UseColors`, while the final
  `util.formatWithOptions` call and `hideDate` read the live global, exactly as in `node.js`. The
  parity "snap" / "mix" / "nocolor" log lines pin this down.
- `DEBUG_*` coercions follow `node.js` + `util.inspect`'s comparisons: booleans count as 0 / 1 where a
  number is expected, `null` is Infinity for depth / maxArrayLength / maxStringLength but 0 for
  breakLength, `null` or NaN compact disables the compact layout, `getters` only for `true`. A
  non-integer `compact` is truncated.
- The optional `supports-color` 256-colour palette isn't used (Postiz doesn't install it); the deprecated
  `destroy()` stub is omitted. `Debugger.Log` receives the formatted line (Node's `log(...args)`
  receives the raw arguments and formats them itself).
- Go: `Enable`, `Disable`, `Enabled` and a Debugger's methods are safe for concurrent use (checked
  under `-race`); `Formatters`, `InspectOpts`, `Log` and `Now` are process-wide settings to configure
  before logging from several goroutines. A `Formatter` runs with the Debugger locked, so it must not
  log through that Debugger. `Print` copies its argument slice (Node splices its own array).

## ms
- Matches on every case, including case-folding (`1 S`, `1 ſ`), over-length and non-ASCII input.
  `Parse` counts the 100-character limit in UTF-16 code units like `String.prototype.length`.

## chalk
chalk 4.1.2 and its dependency tree: `pkgs/chalk`, `pkgs/ansi-styles`, `pkgs/supports-color`, `pkgs/has-flag`,
`pkgs/color-convert`, `pkgs/color-name`.

Verification: `parity/oracle_chalk.cjs` loads the six original packages from a `node_modules` layout and records
`parity/chalk/expected.json` (Node v25.9.0, win32-x64); each package's `parity_test.go` diffs its section. Results are
encoded so that `-0`, `NaN`, `undefined` and thrown errors (name and V8 message) are compared as well. supports-color's
and chalk's load-time state is recorded in a fresh child process per environment row, with `process.argv`,
`process.env` (a plain, case-sensitive object), `process.platform`, `os.release()` and `tty.isatty()` pinned before
anything is required, so nothing of the recording machine reaches the expected output; every other chalk case creates
its instance with an explicit level.

Go API: getters are methods (`c.Red().Bold()`, `c.RGB(…)`, `c.BgHex(…)`, `c.Visible()`), calling is `Sprint`, the tagged
template is `Tag(literals, values...)` or `Template(text)`, `new chalk.Instance(options)` is `c.Instance(…)` / `New(…)`,
`require('chalk')` is `Default` (`Load(supportscolor.Stdout, supportscolor.Stderr)`). `Instance()` without options
detects the level (JavaScript's `undefined` or `{}`); `Instance(Options{})` is `{level: 0}`. supports-color's inputs are
an explicit `Env`: `Load(env)` is the module body as a pure function and `ProcessEnv()` reads the real process. Where
JavaScript throws, Go panics with the same message (the level option, colour models that cannot convert or whose level
is outside 0 to 3); templates return their errors.

Numbers follow V8 through `internal/jsnum`: `Math.round`, `%`, the bitwise operators (`ToInt32`), `parseInt(s, 10)`
(`FORCE_COLOR=0x3` is 0), `Number()` and number-to-string. `Math.atan2`, `Math.sin` and `Math.cos` (lab ↔ lch) are a
translation of fdlibm, which V8 uses on every platform; it matched V8 bit for bit on 193,468 inputs across the double
range, huge arguments included. Products that feed an addition are wrapped in `float64()`, and the arm64, ppc64le,
s390x and riscv64 assembly of `internal/jsnum` and `pkgs/color-convert` contains no fused multiply-add, so the exact
routes hold on those architectures too.

Limits and deviations:
- `**` (color-convert's rgb.xyz, rgb.lab, xyz.rgb, xyz.lab and lab.xyz, and the routes through them): V8 computes it
  with the C library's pow (its default `--use-std-math-pow`; the UCRT on Windows, glibc on Linux; on an 80,000-input
  probe these agreed with each other in 99.86% of cases and with fdlibm in 91%), so Node's own last bits depend on the
  platform. Go uses `math.Pow`. 348 of the 4,242 input/route pairs on these routes differ in the last bits (largest
  1.8e-12 relative to max(1, |x|)) and are compared within 1e-9; their rounded results are equal, and so are the
  ansi-styles codes computed from xyz, lab and lch. All 348 are pow's rounding: with a correctly rounded pow (math/big,
  tried in review) every pair matches bit for bit, so the UCRT's results on these inputs are the correctly rounded
  ones. A correctly rounded pow is not adopted because the C libraries are not correctly rounded either (on a
  79,000-input probe the UCRT missed the correctly rounded result in 0.02-0.6% of cases, so a tolerance would stay) and
  it would be far slower; the deviation grows with the input (2.8e-10 at channels of 1e21), hence 1e-9. On these
  routes the hue of an achromatic colour (chroma or saturation below 1e-6) is the angle of rounding noise and is not
  compared (none differed in this recording). Re-recording on another platform may move these last bits.
- The nearest-keyword distance squares with `** 2`, which V8's std-pow path evaluates as `x * x` (it special-cases the
  exponents 2 and 0.5 before calling pow); Go's `d*d` is the same operation.
- Colour-model values are typed. JavaScript's loose arguments are not modelled: a string given to a numeric model
  (read character by character), a one-element array argument (a one-element `[]float64` reads as its number here),
  missing channels (which leave `undefined` in raw results; here they read as NaN).
- color-name's object also answers to `Object.prototype` members (`constructor`, `toString`, `__proto__` …), so a
  JavaScript keyword lookup of such a name finds a function or an object and yields NaN codes or other TypeErrors; in
  Go they are unknown keywords. `keyword → rgb` returns a copy (JavaScript returns the shared table array).
- color-convert's labels of rgb … lch are strings in JavaScript; `Labels` splits them, one per channel.
- ansi-styles assembles a fresh object on every `require`; the Go tables are shared and read-only. `Codes` is a Go map
  (JavaScript's `Map` also keeps insertion order). The dynamic tables take typed values (JavaScript's
  `color.ansi.ansi('31')` concatenates to `\x1b[310m`, `color.ansi16m.rgb(1)` writes `undefined`).
- supports-color: `Env.Env` is case-sensitive (Node's `process.env` is not on Windows, so `ProcessEnv` upper-cases
  the names there); `ProcessEnv` fills `OSRelease` only on Windows (it is read only for win32), takes `os.Args` for
  `process.argv` (which starts with node and the script) and `golang.org/x/term` for `tty.isatty`. A level beyond the
  int range (a FORCE_COLOR of 19 or more digits) saturates. `browser.js` is not ported. has-flag's `Has` reads `os.Args`.
- chalk levels are `int`. JavaScript accepts any value through its truthiness check and the unchecked setter
  (`{level: NaN}`, `chalk.level = 1.5`, which styles but breaks the colour models).
- Argument coercion (`'' + arg`, `join(' ')`) follows `jsvalue.ToString`: numbers as JavaScript prints them, `nil` as
  `null`, slices joined with commas, errors as `Error: …`, `fmt.Stringer`s through `String`, anything else
  `[object Object]`. A JavaScript object's own `toString` / `valueOf` cannot run, and symbols cannot be passed.
- Templates: a style name that is another property of a chalk object (`level`, `constructor`, `template`, `Instance`,
  `supportsColor`, `stderr`, `name`, `length`, `call`, `_styler` …) reports `Unknown Chalk style` here, where
  JavaScript reads the property (a TypeError, the deprecation error or, on a builder, the `Function` constructor). A
  colour model given arguments that JavaScript passes on unchecked (fewer than three numbers for rgb / hsl / hsv /
  hwb, a string first argument for a numeric model) returns an error instead of codes such as
  `38;2;0;undefined;undefined`. Escapes that produce a lone surrogate give U+FFFD in the returned string; halves that
  meet are joined, as in JavaScript.
- A colour model used without arguments in a template (`{rgb text}`) throws in JavaScript, with a message the port
  reproduces: the `_styler` read, or the conversion's TypeError for an unknown keyword and for an hsv text whose first
  character is not a digit or whitespace (the keyword caveat above applies).
- `Instance` is also a method of builders (JavaScript builders have none); `SupportsColor` and `Stderr` are fields of
  every `*Chalk` but are set only on `Load`'s results; `chalk.template` (the instance itself) and the deprecated
  `chalk.constructor()` are not ported. JavaScript caches each getter's builder on its object; Go builds a new one per
  call, which the output cannot show.
- `Default` is initialised from the real process. Where `require('chalk')` throws (FORCE_COLOR=-1 with nothing else
  detected makes stderr's level −1), importing the package panics.
- Go: a `*Chalk` is safe for concurrent use (the level is atomic, builders are immutable; checked under `-race`).

Cannot be verified: the real-process conveniences (`supportscolor.ProcessEnv`, `Stdout`, `Stderr`, `chalk.Default`,
`hasflag.Has`) depend on the machine and are covered by Go API tests only.

Review notes:
- Reviewed line by line against the originals and with further cases outside the recording, run through the same
  originals: 14 has-flag calls (terminators, multi-unit flags); 76 environments (FORCE_COLOR and TERM_PROGRAM_VERSION
  coercions, the TEAMCITY and TERM expressions, win32 release strings, flag precedence); 52 calls (nested reopen
  chains, CRLF runs, number, array, object and symbol arguments); 118 templates (key order of numeric style names, `~`
  on colour models, whitespace and escape edge cases, 60 spellings of numeric arguments, model errors at every level);
  5,488 color-convert checks on boundary, huge, subnormal and -0 inputs; jsnum's Number, parseInt, String, round and
  ToInt32, and 20,899 atan2 / sin / cos calls. Only the documented deviations differed (FORCE_COLOR beyond the int
  range, string arguments to a numeric model in a template, Object.prototype names as keywords).

## graceful-fs
graceful-fs 4.2.11 in `pkgs/graceful-fs` (Go package `gracefulfs`, named like the other ports), translated from
`graceful-fs.js`, `polyfills.js` and `clone.js`.

Verification: a deterministic trace diff, which checks graceful-fs's own logic against a scripted fs module and a
virtual clock rather than the real disk. `parity/oracle_gracefulfs.cjs` loads the original afresh for every case (a
clean `require.cache`) over a fake fs module injected with a `Module._load` hook (graceful-fs captures fs's functions
when it loads), with `Date.now`, `setTimeout`, `clearTimeout` and `process.nextTick` replaced by one virtual scheduler;
`parity_test.go` runs the same cases through the Go port over the same fake on `internal/jsloop`'s `Virtual`, the Go
twin of that scheduler (ticks before tasks and after every task, except that after an uncaught exception they wait
for the task due now, if any, to complete, as Node runs them from the no-op setImmediate it queues then; tasks by due
time then scheduling order; Node's setTimeout clamp: 0 ms runs after 1 ms). The fake completes each asynchronous call as a task `ms` later (never
synchronously) with the next scripted outcome for that function, and each error carries the number of the call that
produced it, so the trace shows which error reached a callback. Compared per case: every call to the fs module (its
arguments and virtual time), every user callback and its arguments, step results and exceptions, uncaught exceptions,
stream events, the end time, the queue left over, the functions the loaded module has, and the timer fires as a count
and an FNV-1a hash of their times (an entry in 100 ms backoff fires the retry timer every millisecond, so they are not
listed). The scheduler models are also diffed on their own (7 programs). Cases come from
`tools/gen_gracefulfs_cases.cjs`; recorded with Node v25.9.0 on win32-x64 (nothing in the recording depends on the
machine). The oracle refuses a case whose script runs out, even where graceful-fs swallows the exception itself
(lutimesSync's closeSync).

Covered: N EMFILE / ENFILE then success through open, readFile, writeFile, appendFile, copyFile, readdir and the
streams; several entries rotating through the queue under backoff; the 60 s cutoff (59999 retries, 60000 fails with
the latest error, failures delivered after 60 s, the cutoff counted from the first failure, not the first call); a
clock at 0, where `startTime || Date.now()` restarts the window; a successful close, closeSync, close or closeSync
through the underlying module, and lutimes's close resetting the queue (the next attempt still waits 2 ms), failed or
throwing ones not; a reset while the call is in flight; re-entrancy (a timeout callback calling closeSync); a retried
call or a timeout callback that throws, which stops the retry timer until the next reset; two loaded copies over one
fs module and over two (one queue, two retry timers, only the first copy patches close); every argument shape of the
optional options / mode / flags / callback; readdir sorting by UTF-16 code units (astral against U+E000–U+FFFF),
Buffers by their WHATWG UTF-8 decoding (maximal subparts), Dirents never reordered, mixed values, errors that come
with names; chown, fchown, lchown, chmod, fchmod, lchmod and their Sync forms as root, non-root and without getuid
over EPERM, EINVAL, ENOSYS and other errors; the no-op lchmod, lchown and lutimes (and when they stay absent); the
O_SYMLINK lutimes and lutimesSync (open through the queue, error precedence); statFix on stat, fstat, lstat and the
Sync forms, with the two- or three-argument call decided by the truthiness of options; win32 rename (backoff 1, 10, …
100 ms, the stat of the destination, the 59999 / 60000 window, a missing callback throwing, GRACEFUL_FS_PLATFORM
overriding process.platform, empty or not); read and readSync after 10 and 11 EAGAINs, and the short form `read(fd,
cb)`, which graceful-fs does not retry. A mutation check of the harness (39 deliberate changes to the port: `>` for
`>=`, factor 1.25, cap 99, every copy patching close, an unstable sort, root counted as non-root …) failed the parity
test for all but three: `setTimeout(retry, 1)` and a control, which change nothing (the clamp makes 0 and 1 equal),
and sort keys taken from Go's decoding of a string, which differs only for strings that are not valid UTF-8 (not
expressible in the JSON cases) and fails `TestSortInvalidUTF8`.

Go API: `(*Runtime).Load(base)` is `require('graceful-fs')` where `require('fs')` is `base`, an `FS` (a struct of the
functions graceful-fs reads, nil where the module has none), on a `Host` (the clock, timers and nextTick) with
`Runtime.Platform`, `Getuid` and `OSymlink` for process.platform / GRACEFUL_FS_PLATFORM, process.getuid and
constants.O_SYMLINK. Each `Load` is a freshly loaded copy with its own retry timer; the first copy over a base patches
its `Close` / `CloseSync` in place (once), so a close made anywhere through the module resets the queue, and every copy
uses that base's queue. The translation keeps JavaScript's shapes: values graceful-fs does not inspect are `any` (null
is nil, undefined `jsvalue.Undefined{}`), a callback passed in the place of an optional argument is moved as in
JavaScript (recognised by the operation's callback type), and a Runtime with the FS values loaded on it is
single-threaded like JavaScript. For ordinary Go code the blocking functions (`Open`, `Close`, `ReadFile`, `WriteFile`,
`AppendFile`, `ReadDir`, `ReadDirEntries`, `Stat`, `Lstat`, `Fstat`, `Chmod`, `Fchmod`, `Lchmod`, `Chown`, `Fchown`,
`Lchown`, `Rename`, `Read`, `CreateReadStream`, `CreateWriteStream`) run graceful-fs over package os on one internal
event-loop goroutine and may be called from any goroutine.

Not ported (unreachable on supported Node, or with no Go counterpart):
- `legacy-streams.js` (Node 0.8), the `lchmod` back-port of polyfills.js (Node 0.5 and 0.6.0 to 0.6.2), readdir
  without options (Node 0 to 5), and queue entries without a startTime, which only older graceful-fs versions sharing
  the queue push (`retry` would run them at once).
- `gracefulify(fs)` and `TEST_GRACEFUL_FS_GLOBAL_PATCH`, which patch an fs module in place: Go has no global fs module
  to patch, and `Load` returns a patched copy (patching the base's close in place, as graceful-fs patches
  `require('fs')`). Copies of other graceful-fs versions sharing the queue are not modelled.
- process.cwd caching: loading polyfills.js replaces `process.cwd` by a version that caches its first result and
  `process.chdir` by one that clears the cache. graceful-fs never calls `process.cwd` itself, so nothing it does depends
  on this; it changes a process-wide Node API Go does not have (`os.Getwd` is Go's own). The oracle restores both
  after every case.
- The `gfs4` debug log (NODE_DEBUG=gfs4: ENQUEUE / RETRY / TIMEOUT messages and an exit-time assertion that the queue
  is empty); the oracle refuses to run with it set.
- Node's ReadStream / WriteStream internals: only the open method graceful-fs installs is ported (`FS.ReadStream` and
  `FS.WriteStream` take the stream's open method, the `Stream` interface is the part of a stream it uses). The JS class
  mechanics (the ReadStream / WriteStream getters and setters, the FileReadStream / FileWriteStream aliases, calling
  without `new`, `instanceof`) are not modelled.

Deviations in the value model (none is reachable through Node's own fs):
- A nil error stands for null, undefined and a missing error argument (the no-op lchmod, lchown and lutimes call back
  with no argument, real functions with null); the trace records them alike. Callbacks receive their operation's
  values; JavaScript's `cb.apply(this, arguments)` also passes `this` and any extra arguments the fs module gave.
- Synchronous functions return an error instead of throwing, and the ones without a result return nothing (JavaScript
  returns whatever the fs module returned). An fs function that throws synchronously (Node's argument checks) is a
  panic from the backend, which propagates as the exception does (a retried call that throws stops the retry timer
  in both).
- `Stats.Uid` / `Gid` are int64; Node's bigint stats, where graceful-fs's `stats.uid += 0x100000000` throws on a
  negative BigInt, are not modelled.
- readdir's sort compares strings and `[]byte` (Buffers) by their UTF-16 forms, nil as "null", numbers and booleans by
  their JavaScript string forms, anything else as "[object Object]"; `jsvalue.Undefined{}` goes last. Values with their
  own `toString` are not modelled, and lone surrogates cannot be represented. A Go string that is not valid UTF-8 (a
  raw Unix file name) sorts as Node would have decoded it (Node returns the replaced name itself).
- A function passed in the place of an optional argument is moved only when it has the operation's callback type;
  JavaScript moves any function.

The real file system (blocking functions):
- The fs module is package os where it matches Node's, and libuv's behaviour where package os differs: names in
  strcmp order on Unix (libuv's scandir sorts them; Windows keeps directory order, and graceful-fs leaves Dirents in
  it), chown / fchown / lchown succeed without doing anything on Windows, a read at the end of a file is 0 bytes (the
  blocking `Read` returns `io.EOF`), uid and gid are 0 on Windows. Flags are `os.O_*` values and modes
  `os.FileMode`; Node's flag strings and option objects are not interpreted. There is no copyFile, lchmod (so
  graceful-fs's no-op applies, also on macOS where Node has one), futimes or lutimes. `Fchmod` on Windows needs a
  handle opened for writing (Node reopens the handle for attribute access); on a read-only handle the EPERM is
  ignored, as graceful-fs ignores it for every non-root process. A file closed directly (`f.Close()`) does not reset
  the queue.
- err.code of a real error: on Unix the errno's name (the nine codes graceful-fs reads); on Windows libuv 1.51.0's
  `uv_translate_sys_error` (all 100 mappings, through x/sys/windows's constants; Go's invented errno values come out
  as UNKNOWN). libuv's fs-layer special cases (such as EISDIR for ERROR_FILE_EXISTS on an O_CREAT open) are not
  reproduced.
- Machine-dependent, so covered by Go API tests rather than parity: real files and directories, a real Windows sharing
  violation retried by rename until the handle closes, and a real-time EMFILE limit with 40 goroutines. They ran with
  `-race` on Windows and on Linux (the golang:1.26.5 image, as root and as uid 1000, where chown to root fails with
  EPERM and graceful-fs ignores it); macOS and the other targets were only compiled (`go vet`, tests included, for
  linux, darwin, freebsd, openbsd, netbsd, dragonfly, solaris, illumos, aix, android, plan9, js and wasip1 besides
  windows; ios needs cgo).

Review notes:
- Reviewed line by line against graceful-fs.js, polyfills.js and clone.js: the queue (enqueue, retry and resetQueue,
  the 1.2 factor in floating point, the floor of 1 ms and the cap of 100 ms, the 60 s cutoff with the stored error and
  `args.pop`, `startTime || Date.now()`, one retry timer per loaded copy, only the first copy patching close, closeSync
  resetting only when it does not throw), the six EMFILE / ENFILE wrappers and their optional-argument shuffles, the
  readdir sort, chownErOk and the Sync fixes, statFix's two- and three-argument calls, the win32 rename (its codes,
  backoff, the stat of the destination, the window), read and readSync's EAGAIN cap, and the lchmod, lchown and
  lutimes fallbacks. The generator and the oracle, re-run, reproduce cases.json and expected.json byte for byte. The
  Windows error table was diffed entry by entry against libuv 1.51.0's src/win/error.c (all 100 mappings, in the same
  order, with x/sys/windows's values). A further 13 mutations of the port (the cutoff comparison, the factor, cap and
  floor, a reset that keeps lastTime, a retry that leaves its timer, startTime counted as set at 0, every copy
  patching close, the EAGAIN and backoff caps, no getuid counted as root, statFix passing falsy options, an unstable
  sort) each failed the parity test.
- The scheduler model was checked against Node v25.9.0 itself with probe programs: the setTimeout clamp (negative, 0,
  NaN and above 2^31-1 all run after 1 ms, in scheduling order), timers of different durations due at the same time
  (scheduling order, also for one scheduled from a timer callback) and the ticks between the timers of one list all
  matched. One deviation was found and fixed on both sides: when a callback throws, Node skips its tick queue
  (`InternalCallbackScope::Close` returns on failure) and queues a no-op setImmediate, so the pending ticks run after
  the next callback that completes, and `processTimers` is re-entered for the timers still due; both models ran them
  at once. They now wait for the task due now, if any (`Virtual.held`). The 193 case traces are unchanged (re-recorded
  identical: no case has a tick pending across a throw); the scheduler program's recording changed and a new program
  covers the rule. The order of a timer and an I/O completion due in the same millisecond stays an abstraction (Node
  runs its timers phase before its poll phase, but a completion does not arrive on a whole millisecond): scheduling
  order, on both sides.
- Fixed in review: the tests did not build on plan9 (`syscall.Errno`; the errno cases are now in
  errcode_posix_test.go), and TestRealHost compared independent timers 19 ms apart, which a stalled machine can
  reorder; it now schedules each timer from the previous one and checks the delays instead.

## OpenTelemetry (`pkgs/opentelemetry/api`, `core`, `semantic-conventions`)
@opentelemetry/core 2.11.0 with what it needs: @opentelemetry/api 1.9.0 (whole main entry point) and
@opentelemetry/semantic-conventions 1.40.0 (both entry points). A scoped package `@scope/name` lives in `pkgs/scope/name`:
Go import paths cannot contain `@`. Translated from the CommonJS builds (`build/src`); core as Node loads it (the node
platform). The Go packages are `api`, `core`, `semanticconventions` and `incubating`.

Versions: core 2.11.0 declares `@opentelemetry/api >=1.0.0 <1.10.0` (a peer dependency) and
`@opentelemetry/semantic-conventions ^1.29.0`; the Postiz tree has api 1.9.0 and 1.9.1 and semantic-conventions 1.40.0
only. api 1.9.0 is the one the ranking counts most dependents for (98, against 12) and the one `ai` pins exactly; 1.9.1
is required (`^1.9.1`) only by the @sentry packages. Postiz's lockfile at commit `c0fee9e` (2026-10-13), whose
packages are exactly this tree, resolves core 2.11.0 twice: once with api 1.9.0 and once with 1.9.1, so core meets
both. The port and its parity tests pair core with api 1.9.0. The oracle run with api 1.9.1 in place of 1.9.0 records
core identically except for the api's own version number inside two of its debug messages ("Registered a global for
context v1.9.1."), and semantic-conventions identically. api 1.9.1 differs from 1.9.0 (not ported): DiagConsoleLogger captures the console methods when the module
loads (1.9.0 reads them on every call), a global record must have exactly its version (1.9.0 accepts 1.9.0 itself, so
the recorded registry case with a 1.9.0 record differs), NoopTracer's span-context check guards against null (1.9.0
would throw reading a property of null, which getSpanContext never returns), isValidTraceId / isValidSpanId check with
a table instead of a regular expression (the same result for strings), and its messages carry its version; the rest is
comments.

Verification: `parity/oracle_opentelemetry.cjs` loads the three originals from a `node_modules` layout (core finds api and
semantic-conventions there, as in an application) and runs the cases of `parity/opentelemetry/cases.json` (generated by
`tools/gen_opentelemetry_cases.cjs`); each package's `parity_test.go` replays them and diffs the whole trace of each case
line by line. A trace holds every result (encoded so that -0, NaN, undefined, errors and object key order count) and
everything observable meanwhile: the messages that reach the diag logger (a recorder registered at level ALL before each
case, after the global state is reset), every get and set of the text-map getters and setters, console calls, and, for
the promise utilities, timers, their clearing and every settlement on a virtual clock: the oracle replaces setTimeout /
clearTimeout and yields to V8's microtask queue after every task; Go runs the same programs on `jsloop.Virtual`, whose
microtask queue is drained at the same points, with promises from `internal/jspromise`. Every promise case also runs a
chain of six microtasks beside the code under test and puts two listeners on its promise, so the traces pin how many
microtask turns each step takes and the order reactions run in. Recorded with Node v25.9.0 on win32-x64; nothing depends
on the machine (performance, process.env and the timers are faked). Normalisations, all in the encoders: V8 stack frames
("\n    at ...") are cut from messages that carry a stack, isRemote is read as a boolean, an empty RPC route reads as none,
and in merge results empty arrays get no identity (Go's empty slices cannot keep one).

semantic-conventions is generated: `tools/gen_semconv.cjs` loads the original module, reads each `exports.NAME = ...` of
`build/src/*.js` as text to translate how it is written (a literal, a `TMP_` constant, a `createConstMap([...])` call, an
object literal or a ``(key) => `prefix${key}` `` function), checks every value against the loaded module, and takes the
documentation from the `.d.ts` files (`@deprecated` becomes Go's `Deprecated:`). The parity tests check every export of
both entry points against the recording, through generated tables of all names.

Go API (JavaScript-shaped, see the ROADMAP's Phase 2 question):
- Names are the JavaScript ones, capitalised where needed: functions and classes (`ParseTraceParent`,
  `W3CBaggagePropagator`), SCREAMING_CASE constants as they are (`ROOT_CONTEXT`, `TRACE_PARENT_HEADER`, `SDK_INFO`,
  every semantic convention), enum members as `Enum_MEMBER` (`TraceFlags_SAMPLED`, `DiagLogLevel_ALL`). The api
  singletons `context`, `diag`, `metrics`, `propagation` and `trace` are `api.Ctx` (`api.Context` is the context interface),
  `api.Diag`, `api.Metrics`, `api.Propagation` and `api.Trace`; core's `internal._export` is `core.Internal.Export`.
- Numbers are float64; numeric enums are float64 types (`TraceFlags`, `DiagLogLevel`, `SpanKind`, …), so any number is
  accepted as in JavaScript (traceparent flags of 255 inject as `0ff`, a NaN log level lets nothing through). Their
  reverse mappings (`TraceFlags[1]` is "SAMPLED") are checked by the parity test but not exported. Plain objects
  (attributes, records, `SDK_INFO`) are `*jsvalue.Object`, which keeps JavaScript's key order; undefined is
  `jsvalue.Undefined{}` or a nil interface; an optional result is `(value, ok)`; context keys are `jsvalue.Symbol`
  (Symbol.for). Where JavaScript throws, Go panics with the V8 message (a `*jsvalue.TypeError` and so on).
- Process state: core reads `core.ProcessEnv` (os.LookupEnv by default, case-insensitive on Windows like Node's
  process.env) and `core.Otperformance` (timeOrigin and now()); the api writes DiagConsoleLogger's output to `api.Console`.
  Tests replace them; set them before use from several goroutines.
- Promise-based functions take a `core.Host` (the microtask queue and setTimeout / clearTimeout) or a microtask queue, and
  return `*jspromise.Promise` (ECMAScript promise semantics, reactions as microtasks on that queue).
- Concurrency: contexts, baggage and trace states are immutable (core's TraceState parses lazily under a lock); the
  registry, the diag API, the proxy tracer provider and tracers and the global error handler are safe for concurrent use
  (checked under -race); promises are not (use them on the goroutine running their host).

Deviations (none is reachable through the TypeScript types):
- A value of another type stored under the span, baggage or RPC-metadata context key reads as none (nil); JavaScript
  returns the value itself (`getSpanContext` then throws calling `spanContext()` on it).
- `SpanContext.IsRemote` is false and `TraceState` nil where JavaScript leaves them undefined, and `Span.SpanContext()`
  returns a copy (JavaScript returns its object, so a change through it is shared). An empty version (`GetTracer`,
  `GetMeter`) and an empty `RPCMetadata.Route` stand for undefined.
- Stack traces: messages that carry an error's stack in JavaScript (the self-logger error, duplicate or mismatched
  registrations, "Current logger will be overwritten from …") end where the V8 frames would start.
- Go functions have no receiver: ContextManager.With has no thisArg and BindOnceFuture no `that` (bind with a method
  value).
- Interfaces are complete: a DiagLogger has all five methods (JavaScript skips missing ones; implement them as no-ops), a
  message is a string, and a TextMapPropagator has Fields (a propagator without fields, which CompositePropagator treats
  as having none, is one whose Fields returns nil). `StartActiveSpan`'s fn is a `func(Span) any`; anything else panics
  with the TypeError the no-op context manager raises.
- Carriers (DefaultTextMapGetter / Setter): `*jsvalue.Object`, `map[string]string`, `map[string][]string` (the setter
  writes a one-element list) and `map[string]any`; inherited properties (`carrier['toString']`) are not modelled; a Go map
  lists its keys sorted (array-index keys first, then by UTF-16 code units), having no insertion order. Since the
  @babel/types port fixed `jsvalue.Object.Put`, the setter assigns a `*jsvalue.Object` carrier's own `__proto__` property,
  as JavaScript does (it used to drop it); two propagation cases set `__proto__` through the default setter, on a carrier
  with an own `__proto__` property and on one without.
- `CreateBaggage` takes the record as its property assignments in order (pairs); they are ordered as a JavaScript object
  orders them, and a `__proto__` assignment creates no property.
- merge: plain objects are `*jsvalue.Object`, arrays Go slices, a Date a `time.Time` (or pointer), a RegExp a
  `*regexp.Regexp`; any other Go value is an object that is not plain. Not modelled: named (non-index) properties of an
  array (merging an object into an array assigns only its index keys; indices past the end are filled with undefined, not
  holes) and the prototype that copying an own `__proto__` property sets. Inherited Object.prototype methods are modelled
  (`merge({}, {toString: {a: 1}})` gives `{toString: undefined}`, as in JavaScript).
- The logging error handler flattens an exception along its prototype chain; modelled for strings, null, undefined (its
  TypeError is swallowed by globalErrorHandler), Go errors (an Error without a stack: message, then name TypeError,
  RangeError or URIError for the jsvalue errors and Error otherwise), `*jsvalue.Object`, numbers (their prototype's
  toExponential, toFixed and toPrecision) and booleans. Anything else counts as an object without properties. A
  JavaScript Error with a stack also lists "stack" (the parity cases delete stacks).
- `UrlMatches` takes a `*regexp.Regexp` for a RegExp (Go's RE2 syntax: no lookaround or backreferences, no sticky or global
  lastIndex state); any other value is compiled from its string as `new RegExp(value)` would be (undefined matches all).
- Case mapping (getBooleanFromEnv's toLowerCase, diagLogLevelFromString's toUpperCase) uses golang.org/x/text (Unicode
  15.0) with the 55 + 55 simple mappings Node's ICU (Unicode 17.0) has added since, the Latin and Cyrillic letters of
  Unicode 16 and the Garay and Beria Erfe scripts (`internal/jsvalue/casemap_supplement.go`, derived by
  `tools/gen_casemap.go` from `parity/jsvalue/casemap.json`, Node's mapping of every code point, against which
  `TestCaseMappingParity` checks ToUpperCase and ToLowerCase of every code point). x/text does not know those letters as
  cased, which only the final-sigma rule reads: a Σ whose only neighbouring cased letter is one of them lower-cases to σ
  here, where ICU gives ς.
- TimeInput: a `time.Time` stands for a Date (getTime() is its milliseconds, rounded down); an invalid Date cannot be
  expressed. `TimeInputToHrTime` returns an HrTime by value (JavaScript returns the input array itself).
- Timers: a fractional timeout is truncated to whole milliseconds, as Node's timers list it (checked against Node v25.9.0:
  a 30.9 ms timer fires with the 30 ms ones; not covered by the recording, whose virtual clock takes whole milliseconds);
  Node's TimeoutOverflowWarning above 2^31-1 ms is not emitted. Unhandled
  promise rejections are not tracked (Node reports them and exits).
- `Otperformance`'s real clock starts when the package is initialised (Go has no record of the process start) and reads Go's
  monotonic clock. `SDK_INFO` reports the Node platform's values (runtime "node", language "nodejs"), as the original does.
- The default `api.Console` writes `util.format(...args)` (internal/nodeutil) and a newline to standard output or error,
  without colours; console.trace's "Trace: " line has no stack trace after it.

Not ported:
- `@opentelemetry/api/experimental` (`SugaredTracer`, `wrapTracer`): a separate entry point core does not use.
- api 1.9.1's differences (above).
- N/A: the browser platform (`platform/browser`, chosen by bundlers through the `browser` field), the ESM builds (`build/esm`,
  `build/esnext`: the same code), the TypeScript types-only modules, core's `_globalThis` (the deprecated re-export of
  globalThis) and the api's `default` export (an ES-module object of the five singletons). core's `otperformance`
  re-exports Node's `performance`; `core.Otperformance` stands in for the two members core reads.

Limits:
- `internal/jspromise` and `internal/jsloop` are internal, and no real-time Host exists yet: `CallWithTimeout`,
  `BindOnceFuture` and `Internal.Export` can only be used inside this module (with `jsloop.Virtual`, or a Host a later
  port provides), which is what the SDK ports that call them will be.
- Values of internal types (`*jsvalue.Object`, `jsvalue.Symbol`, `jsvalue.Undefined`) appear in the exported API, as in
  the earlier ports.

New helpers: `jsnum.StringRadix` (Number.prototype.toString(radix): V8's DoubleToRadixCString, which matched V8 on 70,175
calls across the double range), `jsvalue.EncodeURIComponent` / `DecodeURIComponent` (URIError), `ToUpperCase` /
`ToLowerCase` (full case mapping, checked on every code point against Node's ICU, `parity/jsvalue/casemap.json`, and on
32 contextual strings; 3,000 encodes and 6,000 decodes matched V8), `Len16`, `Object.Put` (assignment semantics for `__proto__`), `ArrayIndex`,
`jsloop.Virtual.QueueMicrotask` (drained after the ticks, as Node's processTicksAndRejections does; the ordering checked
against Node), `internal/jspromise` (resolution, adoption of promises and thenables through NewPromiseResolveThenableJob,
then / catch, Promise.resolve / reject / race; seven programs match V8's job order) and `parityspec.BuildJS` / `Enc`.

Review notes:
- A mutation check of the harness: 42 deliberate changes (23 to core, 11 to the api, 3 to semantic-conventions, 2 to
  jspromise, one to jsloop and two to jsvalue: limits off by one, bytes counted for UTF-16 units, the version-00 rule, flags
  in decimal, merge's level cap and inherited methods, rounding, the registry's override and version checks, the semver
  comparison, the NaN level, the TraceState truncation order, no thenable job, reactions in reverse order, no microtask
  drain, …). The first run caught 32: seven survived for want of cases (a header of exactly 8192 units, metadata that
  fits in UTF-16 units but not in bytes, TraceState sets and unsets exactly at 512, an exact negative half nanosecond,
  promise steps whose microtask turns and reaction order nothing observed), one was equivalent and one did not build.
  With those cases added and the two mutations fixed, all fail the parity tests. `node tools/mutate_opentelemetry.cjs`
  re-runs the check (on a clean tree: it restores each file with git checkout).
- Re-running the generator and the oracle reproduces cases.json and expected.json byte for byte, and `tools/gen_semconv.cjs`
  reproduces the generated Go files.
- Two lines of the api parity test are asserted from the Go types rather than computed: the metadata brand ("branded")
  and the TimeoutError static row (name Error, an Error, no enumerable properties). They are not independent checks.
- Reviewed line by line against the originals, every export of the three packages: core's traceparent match (the regular
  expression written out for Go's regexp, with JavaScript's `\s` and `.` sets), both TraceState classes' length and
  truncation accounting (the api's reversed order of a list cut at 32 members), the baggage limits in UTF-16 units and the
  record's assignment semantics, the composite propagator's warnings, the time utilities' operation order and rounding,
  the environment readers over process.env's inherited names (checked against Node: `process.env.toString` is inherited
  there too, and "raw.trim is not a function" / "process.env[key]?.trim is not a function" are V8's messages), merge's
  cycle records and inherited methods, flattenException's prototype walks (the own-property orders of Number.prototype,
  Boolean.prototype, Error.prototype and TypeError.prototype checked against V8), the promise utilities' job order; the
  api's registry and semver check, the diag set-up and filter, the context, baggage and propagation helpers, the no-op,
  proxy and non-recording trace objects with startActiveSpan's arities, the no-op metrics; and the generated semantic
  conventions, whose generator reproduces every Go file. The case generator and the oracle, re-run, reproduce cases.json
  and expected.json byte for byte.
- Fixed in review: `decodeURIComponent` rejected the valid escape of U+FFFD (`%EF%BF%BD`), which a baggage header may
  carry, because Go's decoder reports that sequence as RuneError; a fractional timeout was rounded up where Node
  truncates it; and the Unicode 16 and 17 case pairs are now supplemented from Node's ICU (above). Parity cases were
  added for these (the escape in a baggage header and in parseKeyPairsIntoRecord, Garay and Beria Erfe capitals through
  getBooleanFromEnv) and a 42nd mutation (the supplement off); all 42 fail the parity tests. (A 43rd came with the
  review of the shared-code fixes, 2026-12-07: a tracestate header joined from its items. A Go test catches it,
  since the parity cases cannot hold an array that holds itself.)
- The other listed deviations were judged unavoidable without widening the Go types: a value of another type under the
  span, baggage or RPC-metadata key cannot come back through a `Span`, `Baggage` or `*RPCMetadata` result; undefined
  fields have no Go form but a zero value or nil; and a `this` argument has no Go counterpart (a method value binds it).

## @babel/types (`pkgs/babel/types`, `pkgs/babel/helper-validator-identifier`, `pkgs/babel/helper-string-parser`)
@babel/types 7.29.0 with its two runtime dependencies, @babel/helper-validator-identifier 7.28.5 and
@babel/helper-string-parser 7.27.1 (its package.json asks for `^7.28.5` and `^7.27.1`; those are the versions in the Postiz
tree). The ranking also has @babel/types 8.0.5 (12 dependents, against 27 for 7.29.0), helper-validator-identifier 8.0.4 and
helper-string-parser 8.0.0; they are not ported. The Go packages are `types`, `helpervalidatoridentifier` and
`helperstringparser`. Translated from the CommonJS builds (`lib/`).

How it is translated:
- **Generated from the original** by `tools/gen_babel_types.cjs` (which reproduces its output byte for byte):
  `definitions_gen.go` replays every `defineType` call that loading `lib/definitions` makes (253), in load order, with the
  options as they were passed. The generator intercepts `defineType` / `defineAliasedType` while Node loads the package and
  snapshots each options object before `defineType` mutates it, keeping object identity: an options object, field object,
  array or validator passed more than once is one Go value, so the same mutations happen to it in Go
  (`TSCallSignatureDeclaration` and `TSConstructSignatureDeclaration` share their options, the `importAttributes` fields are
  shared by five types, `fnOrCtrBase`'s arrays by two). It records where `definitions/placeholders.js` loads (between
  `jsx.js` and `misc.js`). Each validator closure is classified by its source text against a fresh instance of each factory
  of `definitions/utils.js` and replayed as that factory's call with the arguments its properties hold. The closures no
  factory makes are listed in the generator with their site and exact source text (34 sites: 15 in both environments, 3
  no-op validators only in the default one, 10 field validators and 6 parent validations only with
  `BABEL_TYPES_8_BREAKING`) and call 31 hand-written translations (`custom.go`: the three class-key sites share one, as do
  the two BindExpression no-ops). The replay is recorded twice, in child processes without and with
  `BABEL_TYPES_8_BREAKING`. `builders_gen.go`, `validators_gen.go`, `asserts_gen.go` and `constants_gen.go` are generated
  from `lib/builders/generated`, `lib/validators/generated`, `lib/asserts/generated` and `lib/constants/generated`, whose
  function bodies the generator parses strictly (it fails on a body of an unknown shape), and `exports_gen.go` lists the
  1,356 export names in `Object.keys` order with their Go values. The generator also checks a SHA-256 of the 73 modules
  translated by hand, so a changed original cannot be regenerated without a review. `tools/gen_babel_identifier.cjs` copies
  the two character-class strings and the two astral tables of helper-validator-identifier's `lib/identifier.js` into
  `data.go` (checked against the loaded module on every BMP code unit, with a SHA-256 of the code around the data).
- **Translated by hand**: `defineType` / `defineAliasedType` and the rest of `definitions/utils.js` (the validator
  factories and their messages), `placeholders.js`, `deprecated-aliases.js`, the end of `definitions/index.js` (deprecated
  aliases, the expansion of every `assertNodeType` set, `TYPES`), `validators/validate.js` and every other module: clone,
  comments, constants, converters, modifications, retrievers, traverse, utils, the remaining validators, the flow /
  TypeScript / React builders; and the two helpers.

`BABEL_TYPES_8_BREAKING` (read when the package is initialised, as Node reads it when `lib/index.js` loads): both
environments are ported and verified. The default one is used unless the variable is set and non-empty. With it set, the
package prints lib/index.js's notice through `ConsoleWarn` while it is initialised (so before any importer can replace
`ConsoleWarn`: the notice always goes to standard error), and that environment's definitions apply: 10 field validators
and the 6 parent validations (`NODE_PARENT_VALIDATIONS`) that no factory makes, factory validators in place of the
default environment's 3 no-op ones, and assertEach's validation of each element against its parent.

Verification: `parity/oracle_babel_types.cjs` loads the three originals from a `node_modules` layout and records
`parity/babel-types/expected.json` from `parity/babel-types/cases.json` (generated by `tools/gen_babel_types_cases.cjs`,
which derives the builder cases from the original's field definitions and checks each valid argument list by calling the
original builder); a child process records the `BABEL_TYPES_8_BREAKING` section (a trace equal to the default one is
recorded as "="). Each package's `parity_test.go` replays its part; `TestParityBreaking8` re-runs the test binary with the
variable set. Values are built from JSON specs on both sides (`parity/babel_spec.cjs`, `harness_test.go`), and every result
is encoded together with the arguments as they are after the call (so the mutation of inputs shows), with the order of
keys (symbol keys too), keys whose value is undefined, -0, NaN, BigInts and the identity of every object, array and
function: an object met twice is labelled, so the sharing of arrays between tables (BUILDER_KEYS[t] is VISITOR_KEYS[t]
where a type has no builder keys, an inheriting type shares its parent's, `PLACEHOLDERS_ALIAS.Identifier` is
`ALIAS_KEYS.Identifier`, the alias constants are `FLIPPED_ALIAS_KEYS`'s arrays), of nodes between arguments and results (a
shallow clone shares its children) and of comments cloned once is compared. Recorded with Node v25.9.0 on win32-x64;
nothing depends on the machine (the stack lines of deprecation warnings are counted, not recorded).

Checks:
- @babel/types: 15,933 traces in the default environment and 13,263 with `BABEL_TYPES_8_BREAKING` (167 table lines, 478
  builder calls and 203 other calls differ from the default): the 1,356 export names and kinds; every entry of every table
  (1,183 lines: VISITOR_KEYS, ALIAS_KEYS, FLIPPED_ALIAS_KEYS, NODE_FIELDS with each field's `validate` / `optional` /
  `default` / `deprecated` in key order and each validator's name, length and properties, BUILDER_KEYS, DEPRECATED_KEYS,
  NODE_PARENT_VALIDATIONS, NODE_UNION_SHAPES__PRIVATE, the placeholder tables, TYPES, every constant,
  `getBindingIdentifiers.keys`, `traverseFast.skip` / `stop`, `toKeyAlias.uid`); the 308 generated `is*` and 308 `assert*`
  functions on 297 sample values (every node type, deprecated types, aliases, placeholders of every kind, odd values:
  182,952 outcomes and 4,620 assert messages) and 676 option checks; 8,710 builder calls (the 257 builders under all 596
  export names with valid arguments; every argument replaced in turn by 16 to 20 invalid values, 7,660 calls, the
  validators' messages compared exactly; every shorter argument list, 454); 3,364 calls of the other 75 exports and of
  builders in particular states (cloneNode and its variants, the comment helpers, every converter, valueToNode over 41
  values, the modifications, ensureBlock, inherits and removeProperties on nodes with an own `__proto__` property,
  removeTypeDuplicates for flow and TypeScript, cyclic structures (the original's RangeError), the retrievers over 32 node shapes, traverse and traverseFast with every
  handler form, is / isType / isPlaceholderType including names of Object.prototype, the other validators,
  matchesPattern, shallowEqual on validators read from NODE_FIELDS (their name, length and properties), the React
  helpers, 621 validate calls including every validator only `BABEL_TYPES_8_BREAKING` uses); 27 deprecation warnings from
  callers inside and outside a Babel package.
- helper-validator-identifier: 2,228,784 checks: isIdentifierStart and isIdentifierChar on every code point (as ranges) and
  on 32 other numbers (fractions, NaN, ±Infinity, -0, beyond 0x10FFFF), isIdentifierName on 48 strings, the five keyword
  predicates on 60 words.
- helper-string-parser: 3,606 cases, with every call to the errors object and the result or exception of each:
  readStringContents on 1,751 inputs (template, double and single quotes; every escape kind, line terminators, start
  positions; handlers that return and handlers that throw; 1,500 fuzzed strings), readInt on 1,827 combinations of input,
  radix, length, forceLen, separators and bailOnError, readCodePoint on 28.

Go API (JavaScript-shaped, see the ROADMAP's Phase 2 question):
- Nodes are `*jsvalue.Object` (ordered, with symbol-keyed properties); the arrays the port makes are `*jsvalue.Array`, which
  has JavaScript's reference semantics (`addComments` pushes onto the node's own array, `removeTypeDuplicates` onto the
  existing type parameters, and every holder sees it). Go slices are accepted wherever an array is read (a builder keeps the
  slice it is given), but have no identity: pushing onto one gives the node a longer slice instead.
- Names are the JavaScript ones, capitalised: builders by their node type (`ArrayExpression`, `JSXAttribute`,
  `TSAnyKeyword`, `Super`, `Import`; the lowercase spellings' other forms `JsxAttribute`, `TsAnyKeyword` too), `IsX`,
  `AssertX`, the utilities (`CloneNode`, `ToIdentifier`, `Is`, `Traverse`, ...), and the tables and constants as they are
  (`VISITOR_KEYS`, `EXPRESSION_TYPES`). `__internal__deprecationWarning` is `InternalDeprecationWarning`,
  `getBindingIdentifiers.keys` `GetBindingIdentifiersKeys`, `traverseFast.skip` / `.stop` `TraverseFastSkip` /
  `TraverseFastStop`, `toKeyAlias.uid` / `.increment` `ToKeyAliasUid`, `SetToKeyAliasUid` and `ToKeyAliasIncrement`,
  `react` the `React` struct. `Export(name)` and `ExportNames()` look exports up by their JavaScript name (as JavaScript code
  does with `t["is" + type]`). The generated `isImmutable` of `lib/validators/generated`, which the main entry point
  shadows with the utility, is unexported.
- Builders and the `is*` / `assert*` functions take `...any`: a missing argument is undefined, so defaults apply as in
  JavaScript; builders return `*jsvalue.Object`. The other functions take `any` where JavaScript inspects values, and the
  TypeScript types' `boolean` or `string` where they say so (trailing optional booleans as `...bool`). Where JavaScript
  returns a value that is not a boolean or a string, so does Go (`any`): `IsLet` and `IsBlockScoped` return the node's
  BLOCK_SCOPED_SYMBOL property for a plain var (undefined), `ToKeyAlias` an identifier's name as it is, `CloneNode` a
  falsy node itself.
- Where JavaScript throws, Go panics with the V8 message: `*jsvalue.TypeError`, `*jsvalue.Error` (`new Error`) or
  `*jsvalue.RangeError`, including V8's own messages for reading a property of null or undefined, destructuring, calling a
  non-function, `in` on a primitive, spreading a non-iterable and `JSON.stringify` of a BigInt or a circular structure.
- The tables are `*jsvalue.Object` / `*jsvalue.Array` and inherit Object.prototype as JavaScript's do: a type name that is
  one of its properties (`toString`, `constructor`, `__proto__`, ...) finds a function or Object.prototype there, with
  JavaScript's consequences (`isNode({type: "toString"})` is true, `is("Expression", {type: "Placeholder", expectedNode:
  "toString"})` throws `aliases.includes is not a function`, a parent validation of type `__proto__` throws
  `_NODE_PARENT_VALIDATI.call is not a function` and one of type `__defineGetter__` V8's "Expecting function"). The tables
  can be changed, as in JavaScript; the package reads them when it uses them.
- `NODE_FIELDS[t][f].validate` and `NODE_PARENT_VALIDATIONS[t]` are `*Validator` values (typeof "function") with
  JavaScript's name and length (`Name()`, `Length()`) and properties (`Props()`), callable with `Call`. The validator
  factories of `definitions/utils.js`, which only a deep import reaches, are not exported.
- `ConsoleWarn` is console.warn (standard error by default). Deprecation warnings are given once per name, as in
  JavaScript, unless the caller of the deprecated function is itself in a Babel package (`pkgs/babel/...`, the Go form of
  the `/@babel/` file-name test); the two lines of stack after the message are Go frames.
- Concurrency: building, cloning, validating and the other functions can be used from several goroutines on separate
  nodes; `toKeyAlias`'s counter and the deprecation cache are locked (checked under `-race`). Changing the tables, or a node
  another goroutine uses, is a data race.

Deviations that well-typed code can meet (the TypeScript types allow these inputs; Go behaves differently):
- A lone UTF-16 surrogate in a result becomes U+FFFD, since a Go string cannot hold one: the cooked value of a template
  whose raw text has an escape such as `\uD83D` on its own (`templateElement({raw: "\\uD83D"})`), a readStringContents
  result for such an escape, and the message of the `BABEL_TYPES_8_BREAKING` RegExp-flags check (which reads code units).
  The harnesses compare such results with U+FFFD in place of the lone surrogate and say how many they compared so: 2
  traces of @babel/types in each environment and 6 string-parser results.
- A cyclic AST (a node that contains itself) makes cloneNode, the traversals, isNodesEquivalent, valueToNode,
  toSequenceExpression and removeTypeDuplicates recurse without end: V8 throws "RangeError: Maximum call stack size
  exceeded" where its stack runs out (2,000 to 4,000 levels for these functions in Node v25 with its default stack); the
  port raises the same RangeError, as a recoverable panic, at 10,000 levels (`maxCallDepth`), so a finite tree deeper than
  V8's limit but within 10,000 levels succeeds here and throws there. (JSON.stringify of a circular structure, in
  toKeyAlias and the validators' messages, throws V8's TypeError with its description of the circle, as in JavaScript.)
- helper-string-parser: positions, line numbers and radixes are ints, where the TypeScript types say number (a fraction
  is accepted by JavaScript).

Inputs the Go API cannot express (the port has no counterpart for them; most are outside the TypeScript types):
- Lone surrogates in input strings (a Go string's invalid UTF-8 reads as U+FFFD).
- Prototypes: an object is an ordinary object or a null-prototype one (getBindingIdentifiers' and getAssignmentIdentifiers'
  results) only by how the port treats it (`__proto__` or `constructor` is an own property of those results, as in
  JavaScript); an object made with another prototype cannot be passed. An assignment to `__proto__` sets the object's own
  `__proto__` property if it has one, as in JavaScript, and otherwise creates nothing, where JavaScript's accessor would
  make an object value the prototype (`inherits` from a parent with an own object-valued `__proto__`; Object.assign, which
  copies `extra` in cloneNode, assigns the same way). A class instance,
  Date, Map or Go map is not a plain object for valueToNode, as in JavaScript.
- Named properties of arrays and functions: `removeComments` on an array or a function sets nothing (JavaScript sets the
  three comment properties on it). A validator's `prototype`, and the `call` / `apply` / `bind` of Function.prototype, are
  not modelled (a validator reads Object.prototype's members only).
- A value that claims to be a RegExp through Symbol.toStringTag. A RegExp is `*jsvalue.RegExp` (its source and flags as
  JavaScript reports them); a `*regexp.Regexp` gives valueToNode its Go pattern and no flags.
- Functions passed as values are Go funcs; `TraverseFast`'s enter is typed (`func(node, opts any) any`), so a non-function
  enter cannot be passed. traverse's ancestors are a `*jsvalue.Array` of `{node, key, index}` objects, the array traverse
  keeps, as in JavaScript.
- The TypeScript types' booleans and strings (cloneNode's deep and withoutLoc, isValidIdentifier's reserved, ensureBlock's
  key, ...) cannot receive other JavaScript values; for the booleans JavaScript reads only their truthiness.
- helper-string-parser: an errors object is a struct of funcs (a nil one is a missing method: "errors.unterminated is not
  a function"), and invalidDigit returns a bool. As in JavaScript, an unterminated handler that returns, met at a newline in
  a string literal, is called again forever (the harness's throws on its second call).
- helper-validator-identifier: code points are float64 (any number, as in JavaScript); strings are read as UTF-16 code
  units.

Not ported:
- `lib/builders/validateNode.js`: not exported, and no module uses it.
- The TypeScript and Flow declarations (`lib/index.d.ts`, `lib/index-legacy.d.ts`, `lib/index.js.flow`) and
  `lib/ast-types/generated` (an empty module): types only.

Limits:
- Values of internal types (`*jsvalue.Object`, `*jsvalue.Array`, `jsvalue.Symbol`, `jsvalue.Undefined`) appear in the
  exported API, as in the earlier ports.
- `BABEL_TYPES_8_BREAKING` is read once, when the package is initialised, and its notice is printed then, through
  `ConsoleWarn`'s default (standard error): a Go program cannot silence or redirect it, as a Node program can by replacing
  console.warn before it loads the package. 7.29.0 itself calls the variable unsupported ("BABEL_TYPES_8_BREAKING is not
  supported anymore. Use the latest Babel 8.0.0 pre-release instead!"); its environment is ported because the package
  still has the code for it.
- The internal / external test of the deprecation warnings is a Go analog: Node looks for `/@babel/` in the file names of
  the stack, Go at the package path of the deprecated function's caller.
- The table checks compare the Go tables with the original's, but `definitions_gen.go` is generated from the same
  definitions, so they mainly check the replay and the hand-translated parts (defineType, placeholders, deprecated
  aliases, the type expansion). The independent check of each definition is behavioural: the builder calls and validate
  calls run every validator on valid and invalid values.

New helpers: `jsvalue.Array` (an array with reference semantics: `Push`, `Unshift`, `Pop`, `Shift`, `SetAt`, `Includes`,
`IndexOf`), symbol-keyed properties of `jsvalue.Object` (`SetSymbol`, `GetSymbol`, `SymbolKeys`, copied by `Clone` and
`Assign`), `jsvalue.Error`, `jsvalue.RegExp`, `jsvalue.SameValueZero`, `jsvalue.SymbolKeyFor`, and a `JSONStringify` that
throws V8's TypeError for a circular structure, with V8's description of the circle (checked against Node's messages in
`array_test.go`); `parityspec.CallFromOutside` (a caller outside the Babel packages, for the deprecation warnings).
`jsvalue.Object.Put` (the assignment `o[k] = v`) now assigns an own `__proto__` property, as JavaScript does; it used to
drop every `__proto__` assignment, which is right only for an object without one. The other users of `Put` assign to
objects they have just made, except the OpenTelemetry text-map setter on a caller's carrier, which now also behaves as in
JavaScript. `Object.Assign` (Object.assign) copies by that assignment too, so a source's own `__proto__` makes no property
on an ordinary target (fixed in the pre-push review; it used to create one).

Review notes:
- A mutation check of the harness: `node tools/mutate_babel_types.cjs` (on a clean tree; an argument selects mutations by
  description) applies 56 deliberate changes: to the generated builders, validators, asserts, definitions and constants,
  the definer (alias order, inherited fields, the shared builder keys, placeholders, deprecated aliases, the type
  expansion), the validators (placeholders, assertShape, the `BABEL_TYPES_8_BREAKING` assertEach, optional-chain walk,
  a chain's length, RestElement and Identifier checks), the customs, the Object.prototype tables, the Map keys, the
  utilities, the deprecation warnings, jsvalue (unshift, Object.assign's symbols, an own `__proto__`, the circular
  message) and the two helpers. The first run caught 48 of 52: two mutations did not build (they left a variable unused;
  rewritten), one was equivalent (Map keys of -0 and +0: Go map keys already compare floats with ==; replaced by BigInt
  keys by identity), and one survived for want of a case: `BABEL_TYPES_8_BREAKING`'s validation of each array element
  against its parent is only visible where the element validator does not validate the child itself, which only
  `File.tokens`'s does not; `file()` cases with a RestElement and a VariableDeclaration among the tokens were added. Two
  mutations were added after the first review (a chain validator's length, an own `__proto__`) and two in the pre-push
  review (Object.assign creating an own `__proto__`; the depth limit off, so that a cycle overflows the Go stack). All 56
  are caught. (58 since the review of the shared-code fixes, 2026-12-07, added two for a long symbol in the two
  TypeErrors that name a value. A Go test catches each, since the parity cases have short symbols only.)
- After a first review: validators carry the JavaScript function's length, which the encoding compares for every
  validator in the tables, and cases read validators through NODE_FIELDS; cases with an own `__proto__` property found
  that `jsvalue.Object.Put` dropped its assignment (3 mismatches in each environment until `Put` was fixed); cases for
  traverseFast on an unknown type and `is` with a symbol type were added for coverage.
- Re-running the generators and the oracle reproduces `definitions_gen.go`, `builders_gen.go`, `validators_gen.go`,
  `asserts_gen.go`, `constants_gen.go`, `exports_gen.go`, `data.go`, `cases.json` and `expected.json` byte for byte.
- Coverage (Go's block coverage of `pkgs/babel/types`, the two environments merged): the parity tests reach 4,128 of
  4,223 blocks, and with `api_test.go` (the Go-only paths: Go slices, `Pusher` scopes, `*regexp.Regexp`, the typed
  handler forms, the export table, cyclic and 5,000-level trees) 4,148. The 75 left: 9 that no input reaches in
  JavaScript either (toIdentifier's final `|| "_"`, gatherSequenceExpressions' `indexOf` of a node from its own list, the
  internal-error handlers of the TemplateElement check, the push onto a duplicates list that is always an array, a shape
  validator's non-TypeError); 7 errors of `defineType` and `chain` for options no definition has; 13 for table contents
  the original tables never hold (a string or a symbol where a list of names is, a parent validation that is not a
  function), which a program can only reach by changing the exported tables; 20 Go-only guards (typed nils, Map keys of
  other Go kinds, a nil `*big.Int`, a short stack, the `String` / `JSTypeOf` methods of Object.prototype's functions); and
  26 branches of the object-model helpers (getProp, setProp, objectKeys, arrayFrom, hasIn, hasOwn) for receivers no call
  site passes. The pre-push review re-derived this list and added cases for the four blocks JavaScript could reach
  (removeTypeDuplicates of undefined and of a number, getFunctionName of a validator).
- Pre-push review (Fable 5.1, 2026-10-16), line by line against fresh extractions of the three tarballs: the generator's
  replay of the definitions (the identity of shared options, the classification of validator closures against fresh
  factory instances, the 34 custom sites' source text against `custom.go`, the hash of the 73 hand-translated modules)
  and the generated builders, validators, asserts, constants and export table; defineType, defineAliasedType, the
  validator factories with their messages and validate.js; every utility (cloneNode's deep, shallow and withoutLoc paths
  and its comment cache, the comment helpers and inherit's Set, valueToNode over -0, NaN, ±Infinity, BigInts, RegExps and
  `__proto__` keys, toIdentifier's `\s` set and code-unit `.`, toKeyAlias's counter, getBindingIdentifiers and its
  null-prototype result, traverse and traverseFast, the React helpers and cleanJSXElementLiteralChild, both
  removeTypeDuplicates, matchesPattern, toComputedKey, toStatement, toExpression, gatherSequenceExpressions, inherits,
  removeProperties, removeComments), and the deprecation warnings' stack walk; the identifier helper (the tables are the
  original's and cover Unicode 17.0: the Sidetic, Tolong Siki, Beria Erfe and Tai Yo scripts answer true; the generator
  checks the classes against the module on every BMP unit and the parity test every code point) and the keyword sets;
  the string parser's escape reading (the position `res` captures, the `out += null` of a second invalid escape, the
  fall-through of \8 and \9, NaN positions). The generators, the case generator and the oracle, re-run, reproduced every
  generated file, cases.json and expected.json byte for byte before the new cases were added; so did OpenTelemetry's.
  Licences, authorship, `go vet`, `gofmt`, `go mod tidy`, the suite under `-race` and both mutation checks pass.
- Found and fixed in that review: `jsvalue.Object.Assign` (Object.assign) created an own `__proto__` property from a
  source's own one, where Object.assign assigns through Object.prototype's accessor (reachable through cloneNode of a
  node whose `extra` came from JSON.parse; a parity case covers it, and the React and OpenTelemetry callers of Assign are
  Object.assign calls too); matchesPattern with a null or undefined match said "match.split is not a function" where V8
  says "Cannot read properties of undefined (reading 'split')"; a cyclic AST overflowed the Go stack (a fatal error) where
  V8 throws a RangeError, now raised at 10,000 levels and verified by parity cases on cycles through eight functions
  (traverse and traverseFast, whose handlers would record every level, by the Go API tests); and
  `BABEL_TYPES_8_BREAKING=1 go test ./pkgs/babel/types/` failed because TestParity and TestValidatorValues compared the
  default environment's recording (they skip now; TestParityBreaking8 covers that environment). Judged unavoidable: a
  lone surrogate as U+FFFD (Go strings cannot hold one), the package-path analogue of the `/@babel/` file-name test (Go
  stacks carry no node_modules paths) and the `BABEL_TYPES_8_BREAKING` notice at initialisation (a Node program replaces
  console.warn before requiring the package; a Go program runs nothing before init).
- The shared `Put` change of the first review was checked against JavaScript's [[Set]]: on an object with Object.prototype
  and no own `__proto__`, the assignment reaches the accessor (an object or null value changes the prototype, a primitive
  nothing) and creates no property; with an own `__proto__` data property (JSON.parse, Object.defineProperty, a computed
  key in a literal) it is overwritten; a null-prototype object (Object.create(null)) would create one, which
  `jsvalue.Object` does not model (getBindingIdentifiers' results use Set directly). OpenTelemetry's parity still matches
  (838 lines), with two propagation cases that set `__proto__` through the default text-map setter on a carrier with and
  one without an own `__proto__` property, and its 42 mutations are all caught.

## React (`pkgs/react`, `pkgs/react-dom`, `pkgs/react-dom/server`)
Translated from the production CJS builds: `react.production.js`, `react-dom.production.js`,
`react-dom-server-legacy.node.production.js` (renderToString / renderToStaticMarkup) and
`react-dom-server.node.production.js` (renderToPipeableStream). The two server builds share one Go
renderer with a legacy / stream flavour switch for every place they differ (static markup, doctype,
outlining, preamble state, md5 vs MurmurHash3 action keys, scheduling).

Verification: `parity/oracle_react.cjs` renders each case in `parity/react/cases.json` (generated by
`tools/gen_react_cases.cjs`) with the original packages, loaded from a `node_modules` layout of the
three tarballs with `NODE_ENV=production`; `internal/reactspec` builds the same trees in Go from the
same JSON; `pkgs/react-dom/server/parity_test.go` diffs HTML, errors and stream callback order.
Streaming cases resolve promises in numbered steps applied when the event loop is idle, so both sides
see the same interleaving. `TestReactParity` drives every stream through an internal test driver
(attach a recording destination, run the event loop to idle, apply the step, repeat; aborts are
applied synchronously, as the oracle calls `abort()`). `TestReactParityPublicStream` additionally
renders each stream case without scripted steps or aborts (301 of 339) through the public
`RenderToPipeableStream(...).Pipe(w)` / `Wait()` path into a `bytes.Buffer`; there the destination's
end / destroy is inferred from what `Pipe` / `Wait` return. Cases with steps or aborts cannot be
timed deterministically through the public API, so they are checked through the internal driver
only, and the public `Abort` (asynchronous, see below) is covered by the Go API tests, not by parity.
Review note: a case whose expected output is an error that the case did not mean to provoke is a
void case (both sides fail the same way). The generator now refuses an element expression used as
an element type, the mistake that had voided 18 Suspense cases; `parity/react/expected.json`
should be scanned for unintended errors when cases are added.

Go API: components receive a `react.Hooks` value (`h.UseState(0)`, `h.UseId()`, `h.Use(p)`…) instead
of reaching a global dispatcher, and all render state is per request, so renders on different
goroutines are independent. `react.Promise` models a JavaScript promise; the streaming renderer runs a
small Node-like event loop (`internal/jsloop`) on the goroutine that calls `Pipe` / `Wait`.
JavaScript value semantics (typeof, ToString, ToNumber, Object.is, ordered objects…) live in
`internal/jsvalue`.

### Known limits
Not ported (out of scope for this stage, or unreachable from the three entry points):
- The client renderer (`react-dom/client`, reconciliation, hydration) and therefore `scheduler`.
- `prerender`, `prerenderToNodeStream`, `resume`, `resumeAndPrerender`, `resumeToPipeableStream` and the
  replay / postpone machinery behind them (`trackedPostpones`, replay tasks, `getPostponedState`);
  `renderToReadableStream` (web streams); `react-dom/static`; the React Server Components builds
  (`*.react-server.js`); the jsx-runtime entry points (use `CreateElement`); `test-utils`; profiling
  builds; development-only warnings and checks; `unstable_externalRuntimeSrc`.
- Node stream integration: backpressure (`drain`) is not modelled (Go writers block); the
  destination's `close` event (client went away) has no `io.Writer` equivalent, so callers abort
  (`PipeableStream.Abort`, e.g. on request-context cancellation). A write error aborts the render
  with React's "The destination stream errored while writing data." and `Pipe` returns it.
- The "Maximum call stack size exceeded" recovery path (React re-schedules the task on a fresh stack):
  Go stacks grow, and a runaway recursion is fatal.

Behaviour that differs, by design or because Go cannot reproduce it (the parity cases do not exercise
these differences):
- Hooks are methods of the `react.Hooks` handle. A stale handle used after its component returned
  throws React's "Invalid hook call" error; in JavaScript the call goes to whatever render is active.
  Context values are stored per request rather than on the shared context object, and a
  `RenderToString` nested inside a component does not reset the outer component's hook state (in
  JavaScript it does).
- `RenderToPipeableStream` starts rendering when the stream is driven by `Pipe` or `Wait` (Node: in a
  microtask). Output equals Node's pattern of piping right after creating the stream.
- The public `Abort` is asynchronous: it queues the abort on the stream's event loop (so it is safe
  from any goroutine) and takes effect after the current task; Node's `abort()` runs synchronously.
  The parity tests apply aborts through the internal synchronous `abort`.
- `ErrorInfo.ComponentStack` lists component names only (`\n    at Name (<anonymous>)`); V8 source
  locations cannot be reproduced. Plain Go funcs have no name: wrap them in `react.FunctionComponent`.
  It is built for every error (JavaScript builds it when `componentStack` is read), so a lazy type
  in the stack is described as the component it resolved to, or as `Lazy`; building the stack never
  runs a loader. Component stacks are not parity-checked.
- `react.CloneElement(nil)` reports "you passed null." (JavaScript distinguishes `undefined`).
- Functions have no source text: where JavaScript would stringify a function (an `<option>` /
  `<textarea>` function child, `String(fn)` in the `use()` error) Go prints a placeholder.
- Strings cannot hold lone UTF-16 surrogates; `toLowerCase` special cases (e.g. U+0130) differ in the
  `data-` / `aria-` prefix check of non-ASCII attribute names.
- `Object.is` on Go closures, slices and maps (e.g. `useMemo` deps) compares code / data pointers.
- `react.Promise` reactions registered by user code with `Then` run on the settling goroutine (or, for
  an already-settled promise, when a render next waits on it), not as microtasks; promise adoption
  (`resolve(otherPromise)`) is not modelled. React's own reactions are delivered on the render's
  event loop exactly as in Node.
- Errors reported globally (`startTransition`) go to `react.ReportGlobalError`; the streaming
  renderer's default `onError` prints with `fmt` (`server.ConsoleError`), not `console.error`'s format.
- `StreamOptions` zero values mean "not passed" (so `progressiveChunkSize: 0` cannot be expressed).
- Byte boundaries of individual writes to the destination are not verified (the HTML is).

## preact (`pkgs/preact`, `hooks`, `compat`, `compat/scheduler`, `jsx-runtime`, `test-utils`, `debug`, `devtools`)
Translated from preact 10.28.4's sources (`src/`, `hooks/src`, `compat/src`, `compat/client.js`, `compat/scheduler.js`,
`jsx-runtime/src`, `test-utils/src`, `debug/src`, `devtools/src`), checked against the behaviour of the CommonJS dist
builds that `require('preact')` loads. Each entry point is its own Go package; importing one installs its option hooks on
`preact.Options` (and compat's and debug's changes to `Component.prototype`, held in `preact.ComponentPrototype`), as
loading the module does, in the order the dist builds apply them.

Verification: `parity/oracle_preact.cjs` runs each case of `parity/preact/cases.json` (generated by
`tools/gen_preact_cases.cjs`) with the original modules, loaded afresh for every case over a deterministic fake DOM
(`parity/preact_dom.cjs`, property schema `parity/preact/dom.json`) and a virtual clock, and records every DOM
mutation, `in` check, recorded property read, listener call, option call the case spies on, console call, timer
exception and unhandled rejection. `internal/preactspec` interprets the same case language in Go over the Go twin of
the fake DOM (`dom.go`) and a `jsloop.Virtual`; the case language is documented in `internal/preactspec/spec.go`.
A case runs in one of 8 configurations, each a set of entry points; in Go each configuration is one test binary that
links exactly those packages (Go initialises them in the order the oracle loads the modules), and the module state is
put back before every case (`internal/modstate` resets, then `Options` and `ComponentPrototype` as they were after
every package's init). Steps that do not flush run synchronously, so the microtasks they queue (preact's debounced
re-render) wait for the next flush step, in both.

| Configuration | Entry points | Test | Cases | Trace lines |
|---|---|---|---|---|
| core | preact | `pkgs/preact` | 233 | 7,022 |
| hooks | + preact/hooks | `pkgs/preact/hooks` | 67 | 2,287 |
| compat | + preact/hooks, preact/compat (and preact/compat/client, preact/compat/scheduler) | `pkgs/preact/compat` | 81 | 1,941 |
| jsx | + preact/jsx-runtime | `pkgs/preact/jsx-runtime` | 12 | 123 |
| testutils | + preact/hooks, preact/test-utils | `pkgs/preact/test-utils` | 15 | 250 |
| debug | + preact/devtools, preact/debug, preact/hooks | `pkgs/preact/debug` | 35 | 501 |
| debugcompat | + preact/devtools, preact/debug, preact/hooks, preact/compat | `internal/preactspec/debugcompat` | 7 | 66 |
| devtools | + preact/devtools | `pkgs/preact/devtools` | 5 | 25 |

Total: 455 cases, 12,215 trace lines, 0 mismatches (Node v25.9.0, win32-x64). 54 of the cases are generated from a seed,
as a differential fuzz of the reconciler: 10 sequences of keyed, unkeyed and mixed child lists, 12 sequences of props on
one element, 10 sequences of props through compat's normalisation, 12 forests of class components that are rendered
again, set state, force updates and unmount in random order, and 10 forests of function components with state, memos,
layout effects and effects whose timers run only sometimes. Statement coverage of each package by the tests of its own
configuration (the parity cases and the package's Go API tests): core 80.8%, hooks 97.4%, compat 89.9%,
compat/scheduler 100%, jsx-runtime 97.8%, test-utils 100%, debug 90.6%, devtools 100%; by all configurations
together: core 87.1%, hooks 98.8%, compat 90.0%, debug 95.0%. The review notes say what the rest is.

Mutation check: `node tools/mutate_preact.cjs` (on a clean tree; an argument selects mutations by a regular expression
over their descriptions) applies 187 deliberate changes and runs the targeted configuration's parity test: 63 to the
core (the diff of components and elements, children reconciliation and placement, hydration, props and events, the
render queue, refs, context, error boundaries, undefined against null pointers), 23 to hooks, 39 to compat and its
scheduler, 13 to the jsx runtime, 7 to test-utils, 27 to debug, 3 to devtools, and 12 to what the port runs on
(`internal/js` 5, `internal/jsvalue` 1, `internal/jsloop` 2, `internal/modstate` 1, the Go side's case interpreter 1
and its fake DOM 2). 187/187 are caught: 183 by a trace that differs, three by the test's 60 s timeout (the mutated
render never ends) and one by a case the interpreter cannot go on with.

Shared runtime: `internal/jsloop`'s `Virtual` gained `UnhandledRejection` / `OnUnhandledRejection` (Node's
'unhandledRejection', reported once the tick and microtask queues are empty, as `processTicksAndRejections` does),
`RunMicrotasks` and `RunUntil`; the graceful-fs and OpenTelemetry parity tests, which use `Virtual`, are unchanged
and pass. `internal/jsnum` gained `ToUint32` (tested against Node's `x >>> 0`, and in review on 40,000 doubles).
`internal/js` (property reads, `in`, `===`, `==` and `Object.is`, for-in and calls, with V8's TypeErrors) and
`internal/modstate` (module-state resets for the parity tests) are new; `internal/js` has unit tests against Node's
results (the three equalities over 31 values, function identity, V8's not-callable messages, a function's length).
One change to a package the earlier ports use: `jsvalue.ToString` printed every error as `Error: message`; it now prints
a `*TypeError` and a `*RangeError` with their names, and the name alone for an empty message, as
`Error.prototype.toString` does (preact renders such strings as text and attributes; no recorded case of the earlier
packages stringifies one, and their parity tests pass unchanged).

Go API: JavaScript-shaped, as the other Phase 1 ports. Values are `any` in the `internal/jsvalue` model (props and
state are `*jsvalue.Object`, arrays `[]any` or `*jsvalue.Array`, undefined `jsvalue.Undefined{}`, null `nil`).
`preact.CreateElement` / `H`, `Render`, `Hydrate`, `CloneElement`, `CreateContext`, `CreateRef`, `ToChildArray`,
`IsValidElement`, `Fragment`, `Options`; components are `*preact.Func` (a function and its properties:
`DisplayName`, `DefaultProps`, `ContextType`...) or `*preact.Class` (a constructor that sets the lifecycle methods
on the instance, a `*preact.Component`, whose fields are `this.props`, `this.state`, `render`,
`componentDidMount`...), or plain Go funcs. The hooks are package functions (`hooks.UseState`, `UseEffect`...), as in
JavaScript. The DOM is an interface (`preact.Node`, `preact.Document`; `preact.CurrentDocument` is the global
`document`), and the microtask queue and timers preact schedules on are a `preact.Host` (`preact.CurrentHost`).
The parity cases reach the API through the case language's function objects; `api_test.go` in `pkgs/preact`, `hooks`,
`compat` and `compat/scheduler` call it as a Go program does, with plain Go funcs as components, handlers, refs,
reducers, effects, loaders and stores (`preactspec.NewTestEnv` gives them the fake DOM and a virtual clock), and cover
what only Go funcs reach: the side tables for a ref's cleanup and a handler's attach time, identity of closures, and a
host with `requestAnimationFrame`.

### Known limits
Not ported:
- `preact/compat/server` (`renderToString`, `renderToPipeableStream`...): it only re-exports the separate
  `preact-render-to-string` package, which is not part of the tarball (and throws without it).
- compat's `default` export object (the same functions as the named exports) and the re-exports under other module
  names, which are the same code: `preact/jsx-dev-runtime` (`jsxruntime.JsxDEV`), `preact/compat/jsx-runtime` and
  `preact/compat/jsx-dev-runtime` (import `compat` and `jsx-runtime`), `preact/compat/test-utils` (`test-utils`).
- The UMD and ES module builds (the same code as the CommonJS builds).

Behaviour that differs, by design or because Go cannot reproduce it:
- The order in which the entry points wrap `preact.Options` is Go's initialisation order, fixed by the import graph:
  preact, devtools, debug, hooks, compat (whichever of them a program links). A JavaScript application can load them
  in another order (compat before debug, for example) by ordering its imports; a Go program cannot. One consequence:
  debug's search for a Suspense above a thrown promise in its `_catchError` is unreachable with compat linked, because
  compat's `_catchError`, which runs first, hands such a promise to the Suspense.
- Vnodes, component instances, refs, hook slots and the options object are Go structs, not objects with a table of
  properties. A vnode has the properties preact and its entry points give it: an assignment of any other property
  does nothing (`VNode.Set` writes `type`, `props`, `key` and `ref`), `VNode.Keys` (for-in over a vnode) lists the
  properties other entry points add in a fixed order (`__source`, `__self`, `__o`, `$$typeof`, `containerInfo`, `__m`;
  JavaScript lists them in the order they were set), `__source` and `__self` exist together (debug sets each when its
  prop is there), and a `containerInfo` that is null reads as absent. A ref made by `createRef` holds `current` only.
  An instance's lifecycle methods are fields of the instance (JavaScript has a class's methods on its prototype), and
  a function assigned to one is wrapped, so reading the property back gives another function value; its other own
  properties are kept as assigned. The private state of compat's Suspense and SuspenseList instances (`__u`, `o`,
  `__b`, `i`, `l`) is not readable as properties of the instance. A hook slot keeps `_component` and `_cleanup` apart
  (the dist build stores both as `__c`; they differ only if a component changes the order of its hooks between
  renders). Where preact calls a function as a method of a slot (an effect, a reducer, `useErrorBoundary`'s callback)
  or of the options object (an option), the function gets that struct as `this` and can compare it, but it has no
  properties to read. An option is a field that holds a function or nil, so an option set to null is an absent one
  (preact/hooks compares `requestAnimationFrame` with `!==` and would schedule its effects once more after such a
  change; everything else treats the two alike). A `setState` or `forceUpdate` callback that is an object is never
  taken for a hook slot (JavaScript's `_commit` of preact/hooks would run its `__` property as an effect).
- preact keeps a function ref's cleanup on the ref function (`ref._unmount`) and an event handler's attach time on
  the handler (`handler._attached`). A function value that can hold properties (`preact.FuncProps`, which the case
  language's functions implement) holds them exactly as in JavaScript; a plain Go func cannot, so preact keeps them
  in side tables: a ref's cleanup is forgotten once it ran for a null ref (JavaScript keeps it and calls it again if
  the same function is used as a ref again), and a handler's attach time is kept per node and event (JavaScript keeps
  one per function, shared by every node the function handles). A plain Go func has no `this` either: the receiver
  preact calls a function with reaches only a function value that takes one (`preact.ThisCaller`).
- compat's `IS_DOM` (`typeof document !== 'undefined'`, which decides whether `<noscript>` children are dropped) and
  preact/hooks' `HAS_RAF` are evaluated when used, not when the module loads: Go's `init` runs before a program sets
  `preact.CurrentDocument` or `preact.CurrentHost`.
- `Render` / `Hydrate` take a `preact.Node`: rendering into `undefined` or into an object that is not a node cannot be
  expressed (JavaScript throws a TypeError naming `undefined`; a nil node gives the one naming `null`).
- Names the traces can show are the dist builds' minified names, as Node prints them: `Fragment` is `m`, `Component`
  `b`, a context's Provider `l`; compat's `Memoed` `o`, `Forwarded` `t`, `Lazy` `i`, `Portal` `w`, `ContextProvider`
  `O`, `PureComponent` `a`, `Suspense` `g`, `SuspenseList` `C`, the event methods `F`, `V`, `W`. V8's TypeErrors are
  reproduced with the dist builds' variable names (`u is not a function`, `Cannot read properties of null (reading
  '__k')`); an error's `stack` is not modelled (it reads undefined).
- compat's `CAMEL_PROPS` regular expression has lookaheads, which Go's RE2 lacks; `isCamelProp` applies them by hand.
  The props whose `className` compat turns into a non-enumerable getter for `class` are a `classNameProps` wrapper
  (a `*jsvalue.Object` cannot have accessors).
- Conversion of an object to a string runs an own `toString` that is a Go func (`func() string`, `func() any`), not
  one that is another kind of function value, and neither `valueOf` (which `'' + object` asks first) nor
  `Symbol.toPrimitive`; where JavaScript throws "Cannot convert object to primitive value" the port prints
  `[object Object]`. Functions have no source text: where JavaScript would put one into a string (a function as the
  ref of `useImperativeHandle` when its dependencies are a string) Go has a placeholder.
- Promises: `internal/jspromise` does not track unhandled rejections; the rejections of preact's own render debounce
  (an exception escaping a re-render) are reported to the host (`preact.RejectionTracker`), others (a rejected
  promise returned by `testutils.Act` and not handled) are not.
- preact/devtools' global hook (`globalThis.__PREACT_DEVTOOLS__`) is the package variable `devtools.PREACT_DEVTOOLS`;
  preact/debug's console is `debug.ConsoleError` / `debug.ConsoleWarn` (standard error by default).
- `scheduler.UnstableNow` is the milliseconds since the program started on Go's monotonic clock, as `performance.now`
  is Node's; the two clocks are not compared, only that it is a number that does not run backwards.
- Like JavaScript, the port keeps its state in packages (`Options`, the render queue, the component being rendered):
  renders, hooks and event dispatches must not run on several goroutines at once.
- Strings cannot hold lone UTF-16 surrogates; `Object.is` and `===` on Go closures compare function objects (each
  evaluation of a capturing func literal is a new function, a non-capturing one is always the same function), and two
  empty Go slices are the same array (use `*jsvalue.Array` where an array's identity matters).

Not verified by parity: a real browser DOM (the cases run over the fake DOM, whose two twins agree with each other;
`dom.json` lists the properties it models and how), the devtools extension itself, and what only a Go program can
reach, which the Go API tests cover instead: a host with `requestAnimationFrame` / `cancelAnimationFrame`
(`preact.AnimationFrameHost`: Node has none, so the cases' effects run after preact/hooks' 35 ms timeout), plain Go
funcs in every role, and a SuspenseList whose children are Go closures. Nothing verifies the calls of an option that
an entry point replaced where no entry point before it installs one (debug's component stack and its `_hook`,
preact/hooks' `_commit` and `unmount`, compat's `event`): with the fixed initialisation order they are absent in
every configuration.

Review notes:
- The WIP judged against the sources: function refs' stale cleanups and shared handlers' attach times were moved
  onto the function (they were per-node / deleted), `Component` gained property writes, `EMPTY_OBJ` is reset per case,
  the oracle's steps no longer yield to the microtask queue between steps, and console calls are recorded.
- The case generator's own mistakes void cases silently (a step that throws for the case's fault looks like a
  result): the spec and the oracle reject a statement list that is not an array, an unknown container and an unknown
  name; `parity/preact/expected.json` should still be scanned for unintended `throws` lines when cases are added.
- Pre-push review (Fable 5.2, 2026-11-20), function by function against a fresh extraction of the tarball (the sources
  and, for every name, coercion and call form, the dist builds): the core (createElement, cloneElement, the diff of
  components and elements with its catch block, children reconciliation with the skew, findMatchingIndex, insert and
  getDomSibling, refs, unmount, setProperty with styles and events, the render queue, context, catchError, render and
  hydrate), hooks (every hook, the `_diff`, `_render`, `diffed`, `_commit` and `unmount` options, the effect queues),
  compat (the prop normalisation, memo, forwardRef, PureComponent, portals, Suspense, SuspenseList, lazy, Children, the
  store hook, the client and scheduler entries), the jsx runtime, test-utils, debug and devtools; then the oracle, the
  fake DOM and their Go twins. Before any change the case generator and the oracle, re-run with Node v25.9.0,
  reproduced `cases.json` and `expected.json` byte for byte (298 cases, 4,560 lines, all matching), and they do again
  after the last one.
- Found and fixed in that review, each with a case that mismatched before (the numbers are the cases added):
  - core (5): preact leaves `_dom` undefined on a vnode that rendered no DOM node, sets `_dom`, `_parent` and
    `_component` to undefined when it unmounts one, and starts a first diff with an undefined `oldDom`; the port kept
    them all as nil. A component that rendered a symbol (or another child that is not a vnode) returned that
    undefined and reset the place of what followed: a sibling mounted after it was appended at the end of the parent
    instead of before the existing nodes. The ref of a component whose constructor threw received null, `this.base`
    read null for a component that rendered nothing, and an unmounted vnode's pointers read null.
  - core (2): a context provider notified a snapshot of its subscribers where `Set.prototype.forEach` also visits a
    member added during the walk (a consumer mounted by a re-render that a synchronous `debounceRendering` runs at
    once) and skips one deleted before its turn. `IS_NON_DIMENSIONAL` and the `Capture` suffix are `/i` expressions
    without `u`, which fold case in ASCII only: Go's `(?i)` and `strings.ToLower` took U+017F for `s` and U+0130 for
    `i` (checked against Node on 30,000 random names).
  - core (22 cases, 2 of them mismatching): a function component's `this.state` is undefined after its first render
    (it read null); a lifecycle method or `render` that is not a function threw "this.constructor is not a function"
    instead of V8's text for the call (`h.render`, `n.call`...).
  - hooks (7): `useMemo(() => null)` and `useCallback(null)` returned undefined; dependencies that are not an array
    counted as unchanged where JavaScript throws "t.some is not a function"; `useImperativeHandle` with string
    dependencies threw where JavaScript concatenates; a hook's index advanced after `getHookState` was called.
  - hooks (1): `_commit` empties its own queue variable in its catch block, and the loop that clears the components'
    callbacks reads that variable, so a second layout effect that throws in one commit clears nothing; the port walked
    the original queue both times (visible when a nested render that threw left callbacks behind).
  - compat (5): `Children.map` / `forEach` with a callback that is not a function threw "e is not a function", and
    nothing for an empty list (`Array.prototype.map` checks first and V8 describes the value: "number 5 is not a
    function"); a multiple select's `defaultValue` without `indexOf` named `u.value.indexOf`; `findDOMNode` took a
    `nodeType` of `"1"` for an element; `CAMEL_PROPS`' `image(!S)` is a literal, not a lookahead; `readContext` before
    the first render read the component of null, not of undefined.
  - compat: `Object.is` (the store hook's snapshot comparison) and the keys of a SuspenseList's Map compared Go
    closures by their code, so two closures of one literal were one snapshot and one key: a store that went from one
    to the other did not update, and a Suspense after two such children never revealed its content (Go API tests; the
    case language's functions are not Go closures).
  - compat (1): a `lazy` loader that returns a value without a `then` method throws "e.then is not a function" (the
    port said "(intermediate value).then"; the limits listed it as not checked).
  - debug (5) and jsx-runtime (1): a prop type that is not a function was reported as `t[n]` (the dist build calls
    `n[o]`); a lazy component with `propTypes` that loaded nothing made the render throw where JavaScript's try
    block catches it; `serializeVNode` printed an array prop as `[object Object]` and ignored the length of a
    function passed as children; a style name that `Object.prototype` has (`constructor`, `toString`) reads that
    built-in from jsxAttr's cache object.
  - every entry point (6): the functions preact calls as methods got no receiver: a Consumer's children function
    (`this` is its props), a provider's `sub`, a thenable's `then`, an effect, a reducer and `useErrorBoundary`'s
    callback (their hook slot), an effect cleanup that Suspense runs for a suspended tree (the slot),
    `getSnapshot` when the store is checked (the store instance), a prop type checker (the `propTypes` object).
    `preact.CallMethod` passes it; the case language's `setOption` passes the options object to the options that
    preact calls as methods (`_diff`, `_render` and `diffed` it calls plainly).
  - `jsvalue.ToString` of a TypeError (above), found by the lazy case.
- Found in the harness: the oracle's fake DOM nodes had no `constructor`, so preact took a node used as a child for a
  vnode (a real node has one); the Go fake DOM refused astral characters in names that the JavaScript one accepts; the
  Go devtools hook's trace line asserted what it was attached with instead of comparing it; nothing could set
  `options._skipEffects`, `_catchError`, `_commit` or `_root`, so those branches were never taken (the case language's
  `setOption` knows them now). No bug was found that both sides share: the oracle's interpreter and fake DOM were read
  side by side with their Go twins (the encoders tell null from undefined, -0 from 0 and a TypeError from an Error),
  the 153 recorded `throws`, `uncaught` and `unhandledRejection` lines were read for cases voided by a mistake of their
  own (none), and three mutations of the Go twins (insertBefore's reference node, bubbling, an option's receiver)
  show that the traces depend on them.
- Added in that review: `preact/compat/scheduler` (it was listed as not ported for its clock; its constants and
  `unstable_runWithPriority` are verified, 3 cases); the notices of React's use-sync-external-store shim and of
  prop-types, from which preact says `useSyncExternalStore` and `checkPropTypes` are taken (see LICENSING.md); 157
  cases in all (298 to 455, 4,560 to 12,215 trace lines), 54 of them seeded; the Go API tests; and this section's
  limits, four of which had been written into the React section.
- The mutation check was extended from 54 mutations (all caught at the start of the review; one of them no longer
  applied after the comparison of hook dependencies was rewritten) to 187. The first full run of the longer list
  caught 157 of 178. Two verdicts were wrong: a trace containing "undefined:" was read as a build error (the check
  now looks for go's "[build failed]" alone). One mutation did not build (it left a variable unused; rewritten). Two
  were not for parity to catch and were dropped: the length of a plain Go func (the case language's functions carry
  their own; a unit test of `internal/js` covers it) and a node inserted before itself (preact never does that). One
  had its case in another configuration. And 15 survived for want of a case; 14 cases were added: `getChildContext`
  merging into the context above, components forced after an error, comments in hydrated markup (stepped over when
  placing and never taken for a text node: two mutations), a re-render started by `setState` in render dropping the
  first pass's effects, a cleanup that must not run again when the next effect throws, `useId`'s walk past an
  undefined parent, `Object.is` on -0, an effect registered before a suspended hydration, memo's comparer with a
  changed ref, a Suspense resolved after it was unmounted, the type of a vnode unmounted mid-hydration, jsx
  `defaultProps` for null, the queue `teardown` forgets, and a hook called while a class is constructed. All 187 are
  caught now.
- What the tests do not reach (the merged coverage, read block by block): the accessors of vnodes, instances, portal
  parents and types for property names no case reads (most of the rest of the core's and compat's); the guards that
  throw V8's TypeError for states preact cannot be in without a program corrupting its vnodes (`_children` of null in
  getDomSibling, a commit queue entry without a vnode); the calls of replaced options that no configuration has (see
  above); debug's Suspense search, its check of a vnode without a type as a child (its `_diff` throws first) and the
  parent name of an element without a parent; a null entry in Suspense's `_suspenders`; `getDomSibling` from a child
  that is not a vnode; and the exported wrappers the other entry points do not call.
- Judged unavoidable: the limits above. `go vet`, `gofmt`, the whole suite and the suite under `-race` pass.

## micromark-util (`pkgs/micromark-util-types`, `pkgs/micromark-util-symbol`, `pkgs/micromark-util-character`)
The first three packages of micromark, the markdown parser of the unified ecosystem. All three are ES modules only; the
oracle loads them by name from a node_modules layout (`require` of an ES module, as Node v22.12 and later allow; `import`
gives the same namespace objects), so their `exports` maps apply as they would in an application.

- **micromark-util-types 2.0.2** is TypeScript declarations only: `index.js` is `export {}` (the recording checks that
  the module exports nothing). The Go package holds the declarations the other ports need, so far `Code`
  (`number | null`): a value with a float64 and a null flag, made with `Num` or `Null`, which `==` compares as
  JavaScript's `===` compares (null equals only null, NaN equals nothing, -0 equals 0). Its zero value is the number
  0, not null.
- **micromark-util-symbol 2.0.1**: the four tables (`codes`, `constants`, `types`, `values`) are struct values, one
  field per key in key order, with the key in the field's `js` tag. `tools/gen_micromark.cjs` generates them
  (`tables.go`) with the original comments, reading the keys and comments from the source text and the values from the
  loaded module, and fails unless the two agree. Codes are `Code`s; a constant is a float64 or a string as its value is.
- **micromark-util-character 2.1.1** translates `dev/index.js` (the authored source; `index.js` is its build, with
  micromark-util-symbol's numbers inlined). The checks that compare numbers are translated as written. The others are
  `regexCheck(regex)`: not null, above -1, and the expression matches `String.fromCharCode(code)`, the one UTF-16 code
  unit the number converts to (`jsnum.ToUint16`, added for this: truncated and wrapped modulo 2^16). The ASCII
  expressions are translated as their character classes; `unicodePunctuation`'s `/\p{P}|\p{S}/u` and
  `unicodeWhitespace`'s `/\s/` use tables of the code units V8 matches in Node v25.9.0 (Unicode 17.0), generated by
  `tools/gen_micromark.cjs` (`data.go`) from the loaded module and checked against the expressions themselves.

Verification: `parity/oracle_micromark.cjs` runs itself twice, under the default export condition and under
`--conditions=development`, checks that each run loaded the three packages at these versions from the given root and the
build it should (`index.js`, `dev/index.js`), and fails unless both give the same results. It records the packages'
versions and exports, the four tables, each of the 12 checks on every integer of the cases' domain (-131,072 to 0x11FFFF,
as ranges: every code unit, the negative virtual codes, and eighteen periods of `String.fromCharCode`'s wrap) and on the
72 special values of `parity/micromark/cases.json`, and the Node and Unicode versions. The one thing the two builds
differ in is recorded for each of them: 5 programs assign to micromark-util-symbol's `codes` (numbers, null, NaN, -0,
-Infinity, a fraction), call checks (60 calls) and put the codes back. The development build reads the table when a
check runs, so 30 of its 60 answers change; the default build has the numbers inlined and answers as it does without the
assignment. The Go tests (`parity_test.go` of each package) diff the ports against the recording, and the port answers
as the development build does (`TestParityAssignedCodes`). The two generated Unicode tables are also compared with a
second source, Go's own Unicode tables (the general categories P and S; JavaScript's white space), when those are of the
recording's Unicode version, as Go 1.27's are (`TestUnicodeTables`, skipped otherwise). The types package also has Go
API tests of `Code` and jsnum a test of `ToUint16` against Node. `tools/mutate_micromark.cjs` applies 40 mutations to
the ports, the generated tables, `Code` and `ToUint16`, and all 40 are caught; its header lists the changes it leaves
out, each applied once to see that no test fails: two that no input can tell from the original (equivalent mutants)
and two that an amd64 machine cannot.

What the original's descriptions leave out, and the port follows the expressions: `asciiAtext`'s range `\--9` runs from
`-` to `9`, so it matches `.` too; `unicodePunctuation` matches the symbols (category S) as well as punctuation;
`unicodeWhitespace`'s `\s` also matches U+000B, U+2028, U+2029 and U+FEFF; and `asciiControl` answers true for every
negative number (micromark's virtual codes), as the comment inside it says. The Go doc comments say so.

### Known limits
- The checks take a `Code`, which holds what the declared type allows (a number or null). A JavaScript caller can pass
  any value, which the original then coerces (`asciiControl('5')` is true, `asciiAlpha('A')` false); the Go API has no
  such inputs. Nor can a code of the table be assigned anything but a number or null.
- `unicodePunctuation` and `unicodeWhitespace` answer as Node v25.9.0 does (Unicode 17.0). Another Node version
  answers differently for code units whose category changes between Unicode versions; `tools/gen_micromark.cjs`
  regenerates the tables (it refuses any Node version but the one the recording is made with, and the parity test
  fails if the tables and the recording ever disagree).
- The tables are Go struct values, not JavaScript objects: no lookup by a key computed at run time (use the `js`
  tags), no prototype, and no other keys. Assigning to them is possible, as it is in JavaScript. The checks read
  `Codes` when they run, as the development build does, so an assignment to `Codes` changes them; with the default
  build (numbers inlined) it does not. Both are recorded; the port cannot be both, and follows the source it
  translates.
- The checks are Go funcs, with no `name` or `length` (in JavaScript the regular-expression checks are all named
  `check`).
- `micromarkutiltypes.Null` is a variable (Go has no constants of a struct type), so a program can assign to it, which
  JavaScript's `null` does not allow. A `Code`'s zero value is the number 0: a port has to write `codes.eof` wherever
  micromark does (a tokenizer's `code` and `previous` start as null).

Review notes:
- Pre-push review (Fable 5.2, 2026-11-25), against a fresh extraction of the three tarballs (each into its own empty
  directory). Read line by line against the Go: character's `dev/index.js` and `index.js` (they differ only in the
  inlined numbers) with its `exports` map, symbol's four tables and `default.js`, and types' `index.js` and its `Code`
  declaration. For each check: the expression's flags and class (none is global or sticky, so `test` keeps no state;
  `\d` and `\s` without `u`; `\p{P}|\p{S}` with `u`, where a lone surrogate is a code point of category Cs), every
  comparison for null, NaN, -0, fractions and the infinities, and `String.fromCharCode`'s conversion against
  ECMAScript's ToUint16. Before any change the oracle and the generator, re-run with Node v25.9.0, reproduced
  `expected.json`, `tables.go` and `data.go`, and all 26 mutations were caught; they reproduce again after the last one.
- Checked outside the recording: 6,000,034 seeded random doubles (any bit pattern, fractions around every bound, wraps
  of `String.fromCharCode` up to 2^52 and next to every power of two from 2^53 to 2^68, integers from 2^52 to 2^71,
  subnormals) through the originals under both conditions and through the port, with no mismatch. `import` and
  `require` give the same namespace objects under both conditions. Every key and comment line of the four tables is in
  `tables.go` in the original's order (read from the source text by a separate script; the one comment not carried
  over is the maintenance note above `types`). The facts this section states about the originals were probed in Node:
  the tables are not frozen, the names and lengths of the checks, the coercion of strings, what `\s` and
  `\p{P}|\p{S}` match, and what an assignment to `codes` does to each build. None of the 53 micromark tarballs of the
  Postiz tree assigns to a property of the four tables (a text search of the 100 files that import them). The
  licences are the tarballs' files byte for byte, and the tarballs' SHA-512 are the npm registry's integrity values.
- No difference in behaviour was found. Found and fixed in the tests, the tools and the docs:
  - `ToUint16` converting through int64 passed every test (the parity test's 15,729,420 checks and jsnum's own),
    while 13,910 of 3,000,017 random doubles came out wrong: the huge values recorded (1e21, 1.5e300, the largest
    double) all end in sixteen zero bits. Four numbers past 2^63 whose low 16 bits are a matched code unit were added
    as special values, with a negative one and three fractions past 2^16, and sixteen values to jsnum's test.
  - The docs said the checks read `Codes` when they run, as the development build does, and nothing checked it: each
    of the four checks that compare numbers passed every test with its numbers inlined. The oracle now records the
    assignments under each condition (above). They also make the null checks of `markdownLineEnding` and
    `markdownLineEndingOrSpace` observable, which they are not with the original codes (null < -2 and null < 0 are
    false).
  - The mutation check's header called truncating a code before an integer bound an equivalent mutant. Before
    `< -2` and `< 0` it never was: the special values -2.5 and -0.5 tell it apart, and the tests did. Before `< 32`
    it is one only while `codes.space` is 32 (with the bound assigned 0, -0.5 crosses it). Every change the header
    calls indistinguishable has now been applied, with all the tests of the four packages run. 14 mutations were
    added (26 to 40), 8 of which the tests before the review let through: the four inlinings, the two null checks,
    the truncation before `< 32` and the int64 conversion.
  - micromark-util-symbol's parity test did not compile with the classic encoding/json (it called a method that only
    encoding/json v2's `RawMessage` has; `GOEXPERIMENT=nojsonv2 go vet ./...` failed on it alone).
  - The oracle did not check which versions it loaded; it checks them, that they come from the given root, and records
    them. The generated Unicode tables were checked against Node only, which they are generated from; they have a
    second source now (above).
  - Docs: the three ledger rows stood outside the table, after a blank line; the package doc of character said NaN
    converts to U+0000 (NaN is not above -1 and never gets that far; +Infinity does); LICENSING.md said every Go file
    carries the copyright line (the translated and generated ones do; the tests are written for this project); the
    limits said the generator's refusal of other Node versions keeps the tables and the recording together (the
    parity test does).
- `Code`'s design was judged against the tokenizer ports that will call these checks for every character, and kept. It
  has to hold any number: micromark-util-sanitize-uri passes `charCodeAt` past the end of a string (NaN) to
  `asciiAlphanumeric`, and micromark-extension-cjk-friendly-util passes code points above 0xFFFF to
  `markdownLineEndingOrSpace` (both read in their tarballs). As a comparable struct, `code === codes.eof`
  translates to `==` with JavaScript's meaning, which a float64 with a NaN for null would not give (NaN == NaN is
  false). A comparison with a code of the table or a check that compares numbers costs about 2 ns on the review
  machine. The regular-expression checks cost about 10 ns, most of it `ToUint16`'s Trunc and Mod; `ToUint16` now takes
  a number that is already a code unit directly (about 5 ns; the conversion of the other numbers is unchanged).
- Judged unavoidable: the limits above. `go vet` (with either encoding/json), `gofmt`, the whole suite and the suite
  under `-race` pass, and so do the touched packages' tests with the classic encoding/json.

## dequal, devlop, character-entities, decode-named-character-reference
Four dependencies of micromark: `devlop` gives micromark's development builds their assertions (the default builds have
them compiled out), `dequal` is devlop's deep equality, and `decode-named-character-reference` (with its table,
`character-entities`) decodes character references for micromark-util-decode-string, micromark-core-commonmark and
micromark. devlop, character-entities and decode-named-character-reference are ES modules only; the oracles load every
package by name from a node_modules layout, so their `exports` maps apply as they would in an application, and check
the versions and the files that loaded.

- **character-entities 2.0.2**: `Names` (the 2,125 names in the object's key order, which is the source's: mostly ASCII
  order, not quite) and `CharacterEntities` (the map from name to characters), from `table.go`, which
  `tools/gen_entities.cjs` generates from the loaded module. Every value is a string of one or two code points;
  invisible and combining characters are written as `\u` escapes.
- **decode-named-character-reference 1.3.0** translates `index.js`, the build of every export condition but
  `browser`: an own-property lookup in characterEntities, read when it runs, so a change to the map is decoded (the
  oracle's program sets, defines, deletes and puts back; `__proto__` and `constructor` included). The result
  `string | false` is `(string, bool)`, as `ms.Parse` gives `number | undefined`.
- **dequal 2.0.3**: `Dequal` translates `dist/index.js` and `lite.Dequal` `lite/index.js` (the `.mjs` builds, which
  devlop's own `import` loads, are the same code but for the export statement; the oracle checks it). The values are
  npmgo's model of JavaScript values (`internal/jsvalue`), to which this port adds `Date`, `Map`, `Set`, `ArrayBuffer`,
  `DataView` and `TypedArray` (the 12 kinds of Node v25, Float16Array included), in `builtins.go`: Map keys and Set
  values compare by SameValueZero and store -0 as +0, Dates are TimeClip'd, typed arrays read little-endian, the view
  constructors panic with V8's RangeErrors in the specification's order, and `String(value)` is JavaScript's (a Date's
  excepted). The JavaScript operations dequal performs (`constructor`, `typeof`, `ArrayBuffer.isView`, for-in,
  `hasOwnProperty`, `in`, a property read, `Object.keys`) are in `pkgs/dequal/internal/jsops`; a plain object's own
  `constructor` property is its constructor, compared with `===` (and with no Go `==`, which would panic on a slice or
  a func). `pkgs/dequal` re-exports the types and their constructors (`Obj`, `NewMap`, `NewTypedArray`, …), as preact
  re-exports `Object`, and from jsops the panic value `Unsupported` and the recursion bound `MaxDepth`.
- **devlop 1.1.0** has two builds, chosen by Node's export conditions: `lib/development.js` under
  `--conditions=development` and `lib/default.js` otherwise, in which every function does nothing (`deprecate`
  returns its function). Both are compiled here; the build tag `npmgo_development` selects the development build
  through the constant `Development` (see ROADMAP: the tag is the condition, for every port). `Ok`, `Equal` and
  `Unreachable` panic with an `*AssertionError` (name, code, message, actual, expected, generated, operator), or with
  the message itself when it is an error (JavaScript's `instanceof Error`); a symbol message panics with the TypeError
  the Error constructor throws. `Deprecate` wraps a func of any type (`reflect.MakeFunc`); the first call of a wrapper
  writes `console.error(new DeprecationError(message, code))` through `ConsoleError`: `nodeutil.Format` of the error,
  whose stack lists the Go frames from the wrapper up (at most 10). The codes warned for are module state
  (`modstate` resets them) and are checked and added in one step under a lock, so that two goroutines cannot both
  warn for one code; a code is taken back if `ConsoleError` panics, as JavaScript never adds it then.

Verification: `parity/oracle_entities.cjs` records the table, the decoding of every name and of the cases' 54 other
strings, and the cases' program (`parity/entities/`). `parity/oracle_devlop.cjs` runs itself under the default
condition and under `--conditions=development`, in child processes started without `NODE_OPTIONS` and the colour
variables of the environment; it records `dequal` and `dequal/lite` on every ordered pair of the cases' pool of 314
values (t, f, or R for the RangeError of a stack overflow; the two runs must agree), devlop's assertions under each
condition (what each call returns or throws, with an AssertionError's fields), and each `deprecate` program in a new
process under each condition, with what the process writes to standard error and every run of stack-frame lines made
one line (`parity/devlop/`). `parity/oracle_jsbuiltins.cjs` records what Node's own built-ins do for the types added to
jsvalue (`parity/jsvalue/builtins.json`): 13,728 constructions of a DataView or a typed array of every kind over a grid
of buffer lengths, offsets and lengths (the view, or V8's RangeError), `getInt8`, the 65,536 binary16 patterns of a
Float16Array, elements of every kind, TimeClip, `String(value)`, and 60 programs of Map and Set operations over keys
that include NaN, -0, BigInts, symbols, objects and functions. The Go value specs are built by `internal/devlopspec`
(`parity/devlop_spec.cjs` in the oracles). Plain `go test ./...` checks both of devlop's builds against their
recordings (`parity_test.go` calls the two implementations) and that the exported functions are the default build's
(`dispatch_default_test.go`); `go test -tags npmgo_development ./pkgs/devlop/` checks that they are the development
build's. Go API tests cover what the cases do not build: Go slices and funcs, Go values outside the model, own
`constructor` properties that are slices or funcs, the recursion bound (`pkgs/dequal/api_test.go`); Deprecate over
named, variadic and boxed func types, values that are not funcs, 64 goroutines, the frames of the warning's stack, a
`ConsoleError` that panics or calls wrappers itself, and a message that is a nil pointer of an error type
(`pkgs/devlop/api_test.go`, clean under `-race`); offsets and lengths that only a 64-bit int can hold, and keys that
Go cannot compare (`internal/jsvalue/builtins_test.go`). `tools/mutate_devlop.cjs` applies 153 mutations to the four
packages and the jsvalue types, and all 153 are caught (125 until the shared-code fixes of 2026-12-06 and their review
added 28 for the identity, the join and the number of a function); its header lists five changes that no value of the
model can tell from the original (equivalent mutants), each applied once to see that no test fails, and one that only
a 32-bit machine can tell apart.

### Known limits
- dequal compares the values of npmgo's model. Left out: prototype chains (an object from `Object.create(proto)`, with
  inherited enumerable properties, or with a null prototype), class instances, boxed primitives (`new Number(1)`),
  holes in arrays, extra properties on arrays, functions and the built-in objects (`m.foo = 1`), non-enumerable and
  symbol-keyed properties, getters and Proxies, Node's `Buffer` and other subclasses of the built-ins,
  `SharedArrayBuffer`, and resizable or detached buffers. A Go value with no counterpart in the model (a struct, a Go
  map, a `[]byte`) panics with `*dequal.Unsupported` when dequal must look inside it, rather than answer for a value
  JavaScript does not have. It is still equal to itself (`===` needs no model): since the shared-code fixes of
  2026-12-06, a struct that holds a slice, a map or a func (in an interface field too, where Go's `==` panicked) is
  compared part by part, its slices by address and length and its funcs by closure, so it is the same as itself and
  as a copy of it, also when it holds a NaN (see the section on those fixes).
- A cyclic value makes dequal recurse without end. V8 throws `RangeError: Maximum call stack size exceeded` where its
  stack runs out, which depends on the thread's stack and on how V8 has compiled dequal by then: measured in Node
  v25.9.0 (win32-x64) by bisection, each probe in a new process, the deepest nesting that still compares is 2,607
  levels (nested Sets or Map keys, in a process's first call) to 12,517 (nested arrays, once the function is
  optimised) on the main thread, and 10,381 to 49,835 in a worker thread, whose stack is 4 MB by default (the figures
  move by a few levels with the script that measures). The port panics with the same RangeError at 25,000 levels
  (`dequal.MaxDepth`). So a finite value nested more deeply than V8's limit but within 25,000 levels is compared here
  where Node throws, and one nested more deeply than 25,000 levels panics here where a worker thread (or a main thread
  with a larger `--stack-size`) compares it. A level costs about 0.5 KB of Go stack: a cyclic value takes 16 MB of
  stack and 4 to 9 ms on the review machine before it panics.
- Map and Set lookups are linear in the number of entries (JavaScript's are constant time); results are the same.
  Building a Set of n values and comparing two are quadratic for it: two Sets of 10,000 numbers take 0.3 s to build
  and 0.15 s to compare on the review machine, of 30,000 numbers 2.7 s and 1.3 s (Node: about a millisecond each).
- Typed arrays and DataViews are built over bytes (`NewTypedArray(kind, buffer, offset, length)`), as
  `new Float64Array(buffer, offset, length)` builds them; there is no constructor from numbers (which would need the
  conversions of each element type), and the order is little-endian.
- devlop's `Deprecate`: the wrapper has the type of the func it wraps; JavaScript's also passes `this`, can be called
  with `new` (`Reflect.construct`) and inherits the function's own properties (`Object.setPrototypeOf`), none of which
  a Go func has. A value that is not a func panics: with JavaScript's TypeError for undefined and the primitives, with a
  Go message for anything else (JavaScript wraps an object or null and throws when the wrapper is called; a nil func
  is that null, and its wrapper panics with V8's TypeError after warning).
- The deprecation warning's stack lists Go frames where V8 lists JavaScript's, and is never coloured, where Node colours
  it when standard error is a colour terminal (or `FORCE_COLOR` says so). Messages and codes are strings, as the
  original's types say (`""` is a code of its own, as in JavaScript); JavaScript also takes other values (a numeric
  code is printed, and never remembered). JavaScript adds a code after `console.error` returns, so a `ConsoleError`
  that calls another wrapper with the same code warns again there and not here.
- An assertion's message that is a Go error (a value with an `Error` method, not nil) stands for JavaScript's Error
  instance and is panicked as it is. The `AssertionError`'s `Error()` is its message (JavaScript's `String(error)` is
  `Assertion: message`), and it has no stack. A message of another type is converted as jsvalue converts a value to a
  string, which is JavaScript's conversion for the primitives, plain objects, arrays, RegExps, Maps, Sets, buffers,
  views and typed arrays, and is not for a function (JavaScript gives its source text), a Date (the local time), a
  plain object with an own `toString` that is not a `func() string` or a `func() any` (JavaScript calls any function,
  and throws a TypeError when there is none to call), and an array that contains itself (JavaScript leaves the inner
  one out; jsvalue's conversion recurses until the stack is used up, which ends the program). The original's types
  allow a string, an Error, null and undefined.
- The default build's assertions do nothing, but Go evaluates their arguments; a port that needs them not evaluated,
  as micromark's default build never evaluates them, guards the call with `if devlop.Development`. The default
  build's `Deprecate` returns a nil func as it is, and calling a nil func is the caller's own failure (Go's runtime
  panic for a nil dereference).
- character-entities' map holds strings (a JavaScript program can store any value), and `Names` is the original
  order, not a view of the map. `CharacterEntities["__proto__"] = v` adds a name, as `Object.defineProperty` does;
  JavaScript's assignment `characterEntities.__proto__ = v` adds none. decode-named-character-reference's browser
  build (`index.dom.js`, which asks a DOM's HTML parser and also decodes numeric references such as `#123`) is not
  ported.

### Review notes
- Pre-push review (Fable 5.2, 2026-11-25), against a fresh extraction of the four tarballs (each into its own empty
  directory; their SHA-512 are the npm registry's integrity values, and the four LICENSE files are the tarballs' byte
  for byte). Read line by line against the Go: dequal's `dist/index.js` and `lite/index.js` (the order of every
  comparison, `find`'s arguments, `get` with the found key, the `len--` loops, `!ctor ||`, for-in with the own and `in`
  checks, the final NaN test), devlop's `lib/development.js` and `lib/default.js` (the message's coercion,
  `instanceof Error`, `generated`, `codesWarned` with the empty and the missing code, `code || undefined`, the header
  of an empty message), decode's `index.js`, and the four `exports` maps. Before any change, both oracles and the
  generator, re-run with Node v25.9.0, reproduced the recordings and `table.go`, and all 73 mutations were caught.
- Checked outside the recordings, each against the originals in Node:
  - dequal and dequal/lite on every ordered pair of 13 seeded random pools (27,490,000 pairs for each entry point:
    values in families of near-copies, with shared and cyclic objects, every typed-array kind, own `constructor`,
    `__proto__` and index keys), with no mismatch;
  - the jsvalue types on 147,030 constructions of views (offsets and lengths up to 2^53-1), every binary16 pattern,
    4,800 elements, 333 dates and 6,921 Map and Set operations, with no mismatch; a reduced grid is now recorded and
    tested (above);
  - 193 deprecate programs with awkward messages and codes (both quote kinds, newlines, control characters, text that
    looks like a stack frame, 100-character strings), with no mismatch: `nodeutil.Format` prints them as
    `console.error` does;
  - `table.go` against the source text of `index.js`, read as text by a separate script (2,125 entries, no
    difference);
  - the facts this section and the Go doc comments state about the originals (that the two builds of dequal are one
    code, which file devlop's import loads, the messages of V8's TypeErrors and RangeErrors, what a console.error that
    throws or calls a wrapper does to `codesWarned`, the first frame and the length of the warning's stack, `String`
    of every kind of value, assignment to `__proto__`). Of devlop, the 55 micromark and mdast-util-from-markdown
    tarballs of the Postiz tree import only `ok` (43 import lines): 39 in development builds, whose default builds
    have the calls removed, and 4 in micromark-extension-cjk-friendly and its gfm-strikethrough companion, whose one
    build keeps the calls (devlop's default build then makes them do nothing, with their arguments evaluated).
- No difference in dequal's or decode's results was found. Found and fixed in the ports:
  - `NewTypedArray` and `NewDataView` added the offset to the length (times the element size) before comparing with
    the buffer, and the sum wraps for a length near the top of an int: `NewTypedArray(Int16Array, buffer, 0,
    math.MaxInt)` gave a view of 2^63-1 elements with a byteLength of -2, where JavaScript throws a RangeError. The
    comparisons no longer add; an offset or length past 2^53-1 fails first, as ToIndex does, and the messages print
    the JavaScript number an int is.
  - `jsvalue.ToString` gave `[object Object]` for the new built-in objects: as an assertion's message, 123 of the 244
    pool values tried (all but the two cyclic arrays) gave a message that Node does not give. A Map, a Set, an
    ArrayBuffer, a DataView and a typed array now convert as in JavaScript; the 16 that remain (functions, Dates,
    objects with an own `toString` that is not callable) are limits, listed above with the cyclic array, which the
    pre-existing conversion of arrays does not survive (it is not changed here: other ports use it).
  - The documentation named `*jsops.Unsupported` and `jsops.MaxDepth`, which no caller outside `pkgs/dequal` can
    import (devlop cannot), so the panic could not be told from another by its type. Package dequal re-exports both.
  - A `ConsoleError` that panics left its code remembered, where JavaScript, which adds the code after
    `console.error` returns, never adds it (the next wrapper with that code warns in Node). The code is now taken
    back. The other difference of adding first, a `ConsoleError` that calls a wrapper with the same code, was
    documented and stays.
  - A Map key or Set value that is a Go struct holding a slice in an interface field made `==` panic; it is now a key
    of its own, as a struct with a slice field was. (dequal itself still meets that panic in `js.Same`, which other
    ports use; the limits say so.)
  - `pkgs/dequal/lite` had no LICENSE (every other subpackage for an entry point carries one).
- Found and fixed in the tests and the tools:
  - With `FORCE_COLOR` set, as CI systems set it, the oracle recorded the deprecation warnings with colour codes and
    with the frame lines of Node's own modules, which the colour hides from the normalisation; `NODE_OPTIONS` could
    change the recording too. Its child processes now start without those variables.
  - devlop's development build imports dequal's `dist/index.mjs`, not the `dist/index.js` the oracle records; the
    oracle now fails unless the two are the same code but for the export statement.
  - Changes to the ports that passed every test: a Set element that `find` misses counted as no mismatch when the
    other Set holds undefined; byte 0 of a DataView never compared; the arguments of the nested `dequal` calls the
    other way round (for a Map's values in dequal, and everywhere in dequal/lite); own constructors compared with
    SameValueZero; `getInt8` reading unsigned; `Map.Delete` leaving the value; every symbol the same Map key; a
    big-endian Uint16Array; a nil pointer of an error type thrown as the message; the skip count and the limit of the
    warning's stack (the recording folds the frames into one line). The pool gained 68 values (246 to 314), devlop's
    cases 751 assertions for each build and two programs, jsvalue the recording above, and the API tests the stack,
    the sinks and the nil message; the mutation check gained 52 mutations (73 to 125).
  - The mutation check's four equivalent mutants were each applied, with all the tests of the five packages and a
    random pool of 1,500 values: none can be told from the original, as its header argues. A fifth is listed (the
    class name given for the DeprecationError, which util.inspect does not show). The review's own first addition to
    that list was wrong and is withdrawn: the order of the arguments of dequal/lite's nested calls does not change
    what lite returns, but with cyclic values it changes whether a comparison ends in a RangeError or in false, by
    whose keys the for-in loop follows. Seven values now pin that for both entry points.
  - devlop's parity test called the nil func that the default build's `deprecate` returns for a null function and
    compared the runtime error it recovered with the recorded TypeError. It now takes the nil wrapper as the outcome
    and does not call it. (This came up when the batch's tests were run as 32-bit binaries, `GOARCH=386`: on the
    review machine a nil dereference ends a windows/386 binary built with Go 1.27.4 instead of panicking, a pointer's
    as well as a func's, in a test of a few lines outside npmgo too. The other tests of the batch pass there, and the
    new jsvalue recording leaves out, on a 32-bit platform, the constructions whose numbers an int cannot hold.)
- The design decisions were judged and kept:
  - The build tag `npmgo_development` with both builds compiled: Node's condition is fixed for a process when it
    starts and applies to every package, as a build tag is fixed for a binary and applies to every package; a
    constant lets the compiler remove guarded assertions as micromark's build removes them, and compiling both builds
    in every configuration lets plain `go test ./...` diff both against their recordings.
  - dequal's value model and the `Unsupported` panic: answering false for a Go struct or map would be an answer
    JavaScript never gives.
  - `MaxDepth` 25,000: above the main thread's limit in every state measured (12,517 at most). It is below the
    deepest a worker thread reaches (49,835), which the limits now say; a bound of 100,000 would have a cyclic value
    take 64 MB of stack instead of 16 before it panics.
  - Linear Map and Set lookups: right in every result, and slow for large collections (the limits give the times); a
    hash index for primitives and pointers would remove that.
  - decode's `(string, bool)`, as `ms.Parse`; `Deprecate` panicking with a Go message for a value that is not a
    func, since a Go wrapper needs a func type; and adding a code before the warning is written, which keeps one
    warning for a code among goroutines at the price of the documented difference for a re-entrant sink.
- Judged unavoidable: the limits above. `gofmt`, `go vet` and the whole suite pass with and without the
  `npmgo_development` tag; the batch's packages also pass under `-race`, with the classic encoding/json
  (`GOEXPERIMENT=nojsonv2`) and as 32-bit binaries.

## micromark-util strings (`pkgs/micromark-util-encode`, `-html-tag-name`, `-normalize-identifier`, `-decode-numeric-character-reference`, `-decode-string`, `-sanitize-uri`, `-classify-character`)
Seven micromark-util 2.x packages that take and give strings and character codes, for micromark-core-commonmark and
micromark: none of them needs the types of micromark's tokenizer (events, tokens, constructs). They are ES modules only;
the oracle loads them by name from a node_modules layout, so their `exports` maps apply as they would in an
application, and checks the versions and the files that loaded.

- **micromark-util-encode 2.0.1**: `Encode` is `value.replace(/["&<>]/g, …)`. The four characters are ASCII, which no
  byte of a multi-byte UTF-8 sequence is, so the port reads bytes, and keeps a byte that is not valid UTF-8.
- **micromark-util-html-tag-name 2.0.1**: `HtmlBlockNames` and `HtmlRawNames` are slices, which a program can change as
  it can change the JavaScript arrays (micromark only reads them).
- **micromark-util-normalize-identifier 2.0.1**: `NormalizeIdentifier` collapses each run of `[\t\n\r ]` into
  `values.space`, removes a space at each end (the original's `/^ | $/g`, whose two matches never overlap), and maps
  the case with `jsvalue.ToLowerCase` and `jsvalue.ToUpperCase`, JavaScript's full mappings as Node's ICU computes them
  (ß becomes SS, İ becomes I and U+0307). Every code point is checked. The final-sigma limit of `jsvalue.ToLowerCase`
  does not reach the result: σ and ς both uppercase to Σ. `values.space` is the replacement that the original gives to
  `replace`, which JavaScript reads as a pattern, so the port substitutes `$$`, `$&`, `` $` `` and `$'` in it as
  JavaScript does (a program that assigns `$&` gets every run of whitespace back as it was).
- **micromark-util-decode-numeric-character-reference 2.0.2**: `DecodeNumericCharacterReference(value string, base
  float64) string` reads value with `jsnum.ParseIntRadix`, the radix converted as parseInt converts it (ToInt32, 0
  meaning 10), and replaces as the original does (C0 and C1 controls but tab, line feed, form feed and carriage return;
  surrogates; noncharacters; negative numbers and numbers above U+10FFFF). NaN, which parseInt gives for a value with no
  digit of base, and for any value when the converted base is neither 0 nor from 2 to 36, passes every test and reaches
  `String.fromCodePoint`, which throws `RangeError: Invalid code point NaN`: the port panics with that `*RangeError`,
  which the package names (`RangeError`, an alias of jsvalue's).
- **micromark-util-decode-string 2.0.1**: `DecodeString` runs the original's expression in Go's syntax, with the
  letters written in both cases in place of the `i` flag: JavaScript's `i` without `u` matches ASCII letters only,
  where Go's `(?i)` also folds U+017F with s and U+212A with k (recorded: with each of the two characters added to the
  entity table as a name, the original leaves a reference to it as it is, and so does the port). Every atom is ASCII,
  so the UTF-8 bytes match where the UTF-16 units do, and Go's leftmost-first matching picks the alternative
  JavaScript's backtracking picks. A named reference falls back to its text when decode-named-character-reference has
  no such name or maps it to "" (the original's `||`); what the numeric decoding panics with passes through
  (`RangeError` is named here too).
- **micromark-util-sanitize-uri 2.0.1**: `NormalizeUri` walks the UTF-16 code units of the value as the original does
  (a character above U+FFFF is a surrogate pair, encoded together) and maps the units back to the Go string's bytes; a
  `%` followed by two ASCII letters or digits (not only hexadecimal ones) is kept. `SanitizeUri(url string, protocol
  func(string) bool)`: url `""` stands for the original's `null` and `undefined` (it reads `url || ""`), and protocol
  for its `RegExp`, of which it calls `test`: the func is called at most once, with the text before the first colon,
  when no `/`, `?` or `#` comes before that colon; `nil` is `null` and `undefined`. A `*regexp.Regexp`'s `MatchString`
  serves, and so does any func, which can keep state as a RegExp with the `g` or `y` flag keeps its `lastIndex` (an API
  test does so).
- **micromark-util-classify-character 2.0.1**: `ClassifyCharacter(code Code) (group float64, ok bool)` returns
  `constants.characterGroupWhitespace` (1) or `constants.characterGroupPunctuation` (2) with ok true, and ok false
  where the original returns undefined, as `ms.Parse` gives `number | undefined`.

Builds: five of the seven (and micromark-util-character) have a `development` export condition, `dev/index.js`, which
reads micromark-util-symbol's `codes`, `constants` and `values` when it runs; the default build, `index.js`, has the
values inlined. As micromark-util-character's port does, these ports read the Go tables (`symbol.Codes`,
`symbol.Constants`, `symbol.Values`) when they run, which is the development build's behaviour, with and without the
`npmgo_development` tag. The builds differ only for a program that assigns to those tables, which micromark never does
(its own build inlines the values); the recording holds both builds' answers to such programs.

Verification: `parity/oracle_micromark_util.cjs` runs itself twice, under the default condition and under
`--conditions=development`, in child processes started without `NODE_OPTIONS`; checks that each run loaded the eleven
packages at their versions from the given root and the builds it should; fails unless both runs agree outside the
assignments; and records once (`parity/micromark-util/`): the exports; the functions on the cases' strings and on
seeded pseudo-random strings made of tokens chosen for each function; normalizeIdentifier of every code point;
decodeNumericCharacterReference of every integer to 0x10FFFF + 16 in base 10 and in base 16; decodeString of every
entity name and every ASCII escape; classifyCharacter of every integer from -131,072 to 0x11FFFF; the programs that
change character-entities' table; and 39 programs that assign to micromark-util-symbol's tables (90 calls), with the
default build's answers and the development build's (70 of the 90 differ), and what the same calls answer without the
assignments. Each call is recorded with what it returns, or the name and message of what it throws. The Go side reads
the recording through `internal/micromarkspec`, which also makes the programs' assignments to the Go tables (by the
fields' `js` tags) and checks that the port answers as the development build: each package's test runs the programs
that call its functions, and `internal/micromarkspec`'s own test runs every program with all the ports at once, so
that none is left out. Go API tests pin what JavaScript cannot express: bytes that are not valid UTF-8 (kept by
`Encode`, `NormalizeIdentifier` and `DecodeString`, each one `%EF%BF%BD` in `NormalizeUri`), the `RangeError` aliases
with `errors.As`, a `*regexp.Regexp` (written both with the letters in both cases and with `(?i)`) and a stateful func
as the protocol, and what the protocol is given. `tools/mutate_micromark_util.cjs` applies 117 mutations to the seven
ports, and all 117 are caught; it also applies the 13 changes its header calls equivalent (no input can tell them from
the original) and requires that each survives.

### Known limits
- Go strings cannot hold a lone surrogate, which a JavaScript string can: such inputs cannot be passed (the original's
  normalizeUri encodes `values.replacementCharacter` in its place). A byte that is not valid UTF-8, which no JavaScript
  string holds, is kept by `Encode`, `NormalizeIdentifier` and `DecodeString`, and is one unit, U+FFFD, for
  `NormalizeUri` (a surrogate written in UTF-8, three such bytes, becomes three `%EF%BF%BD`).
- The arguments have the declared types: strings, a float64 base, a `Code`, and a func for the protocol. A JavaScript
  caller can pass other values, which the originals coerce or throw on (`decodeNumericCharacterReference(65, 10)`
  converts 65 to "65"; `encode(5)` throws a TypeError); the Go API has no such inputs. A protocol that is a JavaScript
  object without a callable `test` throws there; a Go func is always callable.
- The protocol func is the caller's regular expression, in Go's syntax where it is a `*regexp.Regexp`. The two
  syntaxes differ (Go's `(?i)` also folds U+017F, the long s, with s and U+212A, the Kelvin sign, with k, which
  JavaScript's `i` without `u` does not), but not for what the protocol is given, which is ASCII: normalizeUri has
  percent-encoded every other character, so the long s of `httpſ:` reaches the protocol as `http%C5%BF` (recorded for
  both characters). An API test runs `/^(https?|ircs?|mailto|xmpp)$/i` written with the letters in both cases and
  with `(?i)`, with the same results. Only a program that has assigned `codes.percentSign` a code above 127 can get
  another character through.
- micromark-util-symbol's tables hold Go types (a `Code`, a float64, a string): a program can assign only values of
  those types, where JavaScript can assign anything (a string to a code, an object to a value).
- The ports answer as the development builds when a program has assigned to micromark-util-symbol's tables; the
  default builds have the values inlined and do not change (see Builds above). The tables are package variables: a
  program that assigns to one while another goroutine runs a port has a data race, which JavaScript, with its one
  thread, cannot have.
- `DecodeNumericCharacterReference` in a base that is neither 10 nor a power of two (micromark passes 10 and 16): an
  integer past 2^53 is read rounded to nearest (`jsnum.ParseIntRadix`), where V8's parseInt adds up rounded partial
  products, an approximation that ECMAScript allows there. Of 20,000 random strings of digits in each such base,
  between 2,674 (base 3) and 8,131 (base 36) are read differently, by up to 9 units in the last place, none of them at
  or below 2^53 (Node v25.9.0 on win32-x64; other processors were not measured). Every such number is negative or above
  U+10FFFF and becomes U+FFFD in both, so it shows only after a program has assigned `codes.ht` so that negative
  numbers pass the first test. The `RangeError` then names a number whose last digits can differ
  (`-11913968639360887000` here, `-11913968639360889000` in Node, for `-1n8f4a01e6O11R` in base 28), and a number can
  count as a noncharacter in one and not in the other (`-1121202011211211122211110112021212` in base 3 is
  -9007199254806530, U+FFFD here by its low 16 bits; Node reads -9007199254806528 and throws).
- `NormalizeIdentifier`'s case mappings and `ClassifyCharacter`'s whitespace and punctuation are those of Node v25.9.0
  (ICU 78.2, Unicode 17.0); another Node version can map or classify the characters its Unicode version changed
  differently.

### Review notes
- Pre-push review (Fable 5.2, 2026-11-26), against a fresh extraction of the eleven tarballs (the seven, and
  micromark-util-symbol, micromark-util-character, decode-named-character-reference and character-entities), each into
  its own empty directory; their SHA-512 are the npm registry's integrity values, and the seven LICENSE files are the
  tarballs' byte for byte. Read line by line against the Go: `index.js` of encode and of html-tag-name, and both
  `dev/index.js` and `index.js` of the other five (the builds differ in the inlined values and the layout only), with
  the `exports` maps: the flags and the class of each expression; what each `replace` is given (a function in encode
  and in decode-string, a string twice in normalize-identifier); each comparison with a code (`<` and `>` convert null
  to 0, `===` converts nothing); the order of sanitizeUri's tests (the protocol's `test` comes last, and is not called
  once an earlier one holds); `charCodeAt` past the end, `url || ''` and `if (replace)`. Before any change the oracle,
  re-run with Node v25.9.0 on that extraction, reproduced `expected.json` byte for byte, and all 74 mutations were
  caught with the six equivalent changes surviving; after the last change it reproduces the recording again, and 117
  mutations are caught with 13 surviving.
- Checked outside the recording, against the originals in Node under both export conditions (they agree wherever
  nothing is assigned; where tables are assigned, the ports are compared with the development build):
  - 127,390,289 enumerated inputs, compared in blocks by hash. Through decodeString (79.7 million): every string of up
    to 7 of the ten characters its expression tells apart, of 8 and 9 over seven, runs of 0 to 9 digits and names of 29
    to 63 characters with what precedes and follows them, every ASCII string of up to 3, and every code point in six
    positions. Through normalizeIdentifier (29 million): every code point in 25 contexts (before and after Σ, between
    cased letters, with combining marks and the dot above), and every string of up to 6 of eight characters. Through
    normalizeUri and sanitizeUri, without a protocol and with three (7.2 million): every string of up to 6 of ten
    characters, `%` before every pair of ASCII characters, and every code point in five positions. Through
    decodeNumericCharacterReference (10.1 million): every string of up to 4 of the sixteen characters parseInt tells
    apart, in 19 bases. Through encode, 1.4 million. 7,772,802 of them with tables assigned.
  - 2,600,774 seeded random strings; 520 long ones (18.4 million code units); 60,000 random programs that assign to
    the tables (677,682 calls: numbers, null, NaN, the infinities, -0 and fractions as codes and constants,
    replacement patterns and other strings as values); every replacement pattern of up to 5 of eleven tokens as
    `values.space` (177,156 patterns, 1,240,092 calls); and classifyCharacter of 6,000,000 random doubles.
  - The Go ports alone, on 400,000 strings with bytes that are not valid UTF-8: an invalid sequence splits the text,
    is kept by `Encode`, `DecodeString` and `NormalizeIdentifier`, and is one `%EF%BF%BD` for each of its bytes in
    `NormalizeUri`.
  - The facts this section and the doc comments state about the originals, probed in Node: what each function does
    with a number in place of a string, the code units that the `i` flag lets decode-string's expression match (the
    ASCII letters only), the ASCII characters that normalizeUri keeps and those that encodeURIComponent leaves, what a
    lone surrogate becomes, the white space that parseInt skips (that of `\s`), that the tables and the lists are not
    frozen, and what a protocol with the `g` flag does. How the 122 markdown packages of the Postiz tree use the seven
    was read by text search: the two lists are only read (`includes`), the base is 10 or 16, and nothing assigns to
    the tables.
- One difference in behaviour was found, and fixed in the port. The development build gives `values.space` to
  `replace` as its replacement, which JavaScript reads as a pattern, and the port wrote the string as it is: with `$&`
  assigned, `normalizeIdentifier(" a\tb ")` is `A\tB` in the development build and was `$&A$&B$&` here. 4,346 of the
  60,000 random programs differed, every one of them in this (the two programs the batch recorded assigned `_` and two
  spaces). `NormalizeIdentifier` now substitutes `$$`, `$&`, `` $` `` and `$'` as JavaScript does for an expression
  without groups, 8 programs record it, and nothing differs. The default build, and a program that assigns nothing,
  never saw the difference.
- Found and fixed in the tests and the tools:
  - The reason given for writing decode-string's letters in both cases (Go's `(?i)` also folds U+017F and U+212A) was
    checked by nothing: with `(?i)` every test passed, because a name with one of those characters is in no entity
    table and falls back to its own text either way. So did an expression that matches an empty name. Two programs now
    add such names to the table, and the original leaves the references to them alone.
  - With the codes as they are, a negative number never gets past decodeNumericCharacterReference's first test, so
    five changes passed every test: `fromCodePoint` taking a negative number, a message that always says NaN, each of
    the two noncharacter tests on a Go conversion in place of ToInt32, and `codes.vt` compared as a number (a null one
    then equals 0). 7 programs assign -5 and NaN to `codes.ht`, and null to each of the other codes it reads.
  - `RunPrograms` leaves out a program that calls a function it was not given, and each package counted the programs
    of its own functions: a program calling functions of two packages would have been recorded and checked by no
    test. `internal/micromarkspec` has a test now that runs them all.
  - The mutation check gained 43 mutations (74 to 117: the seven changes above, which survived at the batch's last
    commit, 8 of the new substitution, and 28 that the tests caught and the tool did not try) and 7 equivalent changes
    (6 to 13), each applied: `fromCodePoint` without its upper bound, `!` and `_` left out of the characters
    normalizeUri keeps, its ASCII branch ending before DEL or taking U+0080, and a surrogate pair recognised without
    either of two bounds that the units of a Go string always satisfy.
- Found and fixed in the docs:
  - The limits said that a `*regexp.Regexp` with `(?i)` differs from JavaScript's `i` flag as a protocol, "which an
    API test shows". The test passed unchanged with the protocol written with `(?i)`: the protocol is given ASCII
    only, since normalizeUri has percent-encoded everything else (two URLs now record what `test` is called with).
    The same lines wrote the Kelvin sign as an ASCII K, and so did a line that this review added in c477730, corrected
    in the commit after it.
  - NaN reaches `String.fromCodePoint` for any value when the converted base is neither 0 nor from 2 to 36, not only
    for a value with no digit; a `RangeError` comes through decodeString in more ways than the one described; the
    port never gives encodeURIComponent a string that is not well-formed (a comment said that it panics); and the
    original encodes `values.replacementCharacter` in place of a lone surrogate.
  - A limit was not stated: parseInt past 2^53 in the bases where ECMAScript allows an approximation (above, with the
    measurements and an example of each consequence). `jsnum.ParseIntRadix` agrees with V8 on all 120,000 random
    strings in bases 2, 4, 8, 10, 16 and 32, and in the other bases on every string whose value is at most 2^53; it is
    not changed.
  - The note under the ledger named the 1.x versions of types, symbol and character as not yet ported; the ranking
    also has a 1.x version of each of the seven (encode 1.1.0 to classify-character 1.1.0), which it names now.
- The design decisions were judged and kept:
  - Reading micromark-util-symbol's tables when a port runs, with and without the tag: the two builds agree on every
    input above when nothing is assigned, so the choice shows only to a program that assigns, and it is the choice of
    micromark-util-character's port. It commits a port to using each value of the tables the way the original uses
    it, which the batch had missed for `values.space`.
  - `SanitizeUri`'s protocol as a `func(string) bool`: the original calls nothing of the RegExp but `test`, at most
    once, and the recording has the argument of each call; what it is given is ASCII, so an expression in Go's syntax
    stands in exactly.
  - `ClassifyCharacter`'s `(float64, bool)`: the callers in the tree compare the result with the two constants, test
    it for truth, or `&` it, and each reads off the pair (the group is 0 when ok is false, as undefined is 0 to `&`).
  - The base as a float64: decode-string passes `constants.numericBaseDecimal` and `numericBaseHexadecimal`, which a
    program can assign any number, and parseInt's conversion of the radix is recorded for 19 bases.
  - Bytes that are not valid UTF-8 kept, and one unit each for normalizeUri: the property above holds on the 400,000
    strings.
  - decode-string's expression in Go's syntax: every atom is ASCII, the alternatives exclude one another by their
    first character, and a shorter run of digits or letters never lets the `;` match, so there is one match at most at
    each position, whichever way it is searched for; the 79.7 million enumerated inputs agree.
- Judged unavoidable: the limits above. `gofmt`, `go vet` and the whole suite pass with and without the
  `npmgo_development` tag; the seven packages and `internal/micromarkspec` also pass under `-race`, as 32-bit binaries
  and with the classic encoding/json (`GOEXPERIMENT=nojsonv2`).

## micromark-util lists (`pkgs/micromark-util-chunked`, `-resolve-all`, `-combine-extensions`, `-subtokenize`'s `SpliceBuffer`)
The micromark-util 2.x packages that work on micromark's arrays, events and extensions, and the declarations of
micromark-util-types they need. They are ES modules only, loaded by name from a node_modules layout.

- **micromark-util-types 2.0.2** gains the kinds of micromark's values, with only the fields the ports so far read
  (the micromark port adds the rest): `Event` (the tuple `[kind, token, context]`) is a struct held by pointer, as
  setext-underline replaces a tuple's token in place and arrays of events share tuples; arrays of events are
  `*[]*Event`, so that every holder sees a change; `Token` and `TokenizeContext` are held by pointer; `Construct` by
  pointer (micromark compares constructs by identity), with `Add` and `ResolveAll`; `Resolver` is a func, compared by
  closure identity as JavaScript compares functions. Extensions and their records are JavaScript objects, the model's
  `jsvalue.Object` (re-exported as `Object`, `Extension`, `ConstructRecord`, `NormalizedExtension`, `HtmlExtension`,
  `Handles`), and lists in them the model's `jsvalue.Array` (`Array`).
- **micromark-util-chunked 2.0.1**: `Splice(list *[]T, start, remove int, items *[]T)` and `Push(list, items *[]T)
  *[]T`, over pointers to slices: the original changes the array it is given, and `push` returns `items` itself when
  `list` is empty. The index arithmetic is done on float64s, as on JavaScript's numbers, with `math.MaxInt` and
  `math.MinInt` standing for ±Infinity (subtokenize passes `Number.POSITIVE_INFINITY`), so that nothing overflows.
  `items` is a pointer because an insertion in chunks reads the items after it has spliced the list: when they are the
  same array, each chunk is read from the list as the earlier ones left it, and when the list still holds a chunk's
  worth after the removal, the original never returns, and neither does the port. `jsvalue.Array.Ref`, added for
  this, gives the pointer to an *Array's storage, so that `Splice` changes a JavaScript array of the model in place.
- **micromark-util-subtokenize 2.1.0**'s `SpliceBuffer` is a generic type with the original's public `Left` and
  `Right`; `Shift` and `Pop` give `(item, ok)` where the original gives `T | undefined`; `UnshiftMany` reverses its
  argument in place, as the original's `items.reverse()` does. `subtokenize` itself needs micromark's tokenizer and
  comes with it. Outside the buffer the port follows the original's code, not its descriptions, which promise the
  clamping of `Array.prototype`'s methods: a negative index counts back from the cursor and not from the end
  (`setCursor(-1)` moves one item over); a cursor set past the length by k moves k items of the right half;
  `splice` with r items after the cursor and a count of r+1 to 2r-1 removes count-r of them; `slice(8)` of a buffer
  of 7 with the cursor at 3 gives its last three items. Only the infinities reach the two ends. The Go doc comments
  of `SetCursor`, `Slice` and `Splice` say so.
- **micromark-util-resolve-all 2.0.1**: `ResolveAll` calls each construct's `ResolveAll` once per resolver, comparing
  resolvers with `js.Same` (the closure object), and panics with the original's TypeError for a nil construct.
- **micromark-util-combine-extensions 2.0.1** translates `combineExtensions` and `combineHtmlExtensions` over the
  object model: for-in is an object's keys (an array's indices), the records it builds keep JavaScript's key order
  (array indices ascending, then insertion order), and an assignment to an own `"__proto__"` hook, code or token type
  adds no key, as in JavaScript it changes the prototype instead. In `combineExtensions` that is the whole of it (the
  model's `Put`): the prototypes its assignments install are records and arrays of its own making, which change
  nothing afterwards. In `combineHtmlExtensions` the prototype is the extension's own value, and the port follows
  what it does to the assignments after it in the same call: after a function, the token types `name`, `length`,
  `caller` and `arguments` throw the original's TypeError; after null, or an object with an own `"__proto__"`, a later
  `"__proto__"` is an own key; and a `"__proto__"` hook, whose record becomes the prototype of the result, does the
  same to the hooks after it. An element's `add` is a `Construct`'s `Add` or an object's own `add`; a micromark `Code`
  is the number or null it is (null and undefined elements throw the original's TypeError); a Go value whose keys or
  `add` the port does not read, where the original reads them, panics with `*Unsupported` (see the limits).

Builds: chunked and subtokenize have a `development` export condition, which reads `constants.v8MaxSafeChunkSize`
from micromark-util-symbol when it runs; the default builds have 10000 inlined. The ports read the Go table, as the
development builds do (as the other micromark ports read micromark-util-symbol's tables). A positive size changes no
result but for the aliased insertions above. With NaN nothing is inserted or pushed as an array: chunked still
removes, and SpliceBuffer loses the items its cursor moves. With a size of 0 or below an insertion or push of one
item or more never returns, and one of none returns. The recording has the development build's answers with sizes 3,
NaN, Infinity and 1 assigned.

Verification: `parity/oracle_micromark_lists.cjs` runs itself under both conditions (child processes without
`NODE_OPTIONS`, stopped after a minute), checks the versions and the files that loaded (those of devlop and dequal
too, which subtokenize's development build brings in), fails unless both runs agree, and records the grids, programs
and cases above (`parity/micromark-lists/`). With each chunk size assigned it checks that the default build answers
as without, and records the development build's answers where they differ. Calls that the original never returns
from are listed as such by the oracle's predicate, which the Go test recomputes, and are run by neither; seven calls
that never return are run by `TestNeverReturns` of chunked and of subtokenize, each in a child process that must
still be running a quarter of a second later (`micromarkspec.NeverReturns`). `internal/micromarkspec/lists.go` reads
the recording and builds the cases' values (constructs, functions and objects shared by id) and describes results as
the oracle does. Go API tests: Splice and Push on a `*Array` through `Ref` (and `Ref` in jsvalue's own tests),
indices near the ends of an int, a chunk size of 0 or below with nothing to insert; resolver identity (one func on
two constructs, two closures from one factory, a literal that captures nothing, a method value), a nil construct; Go
slices as arrays of constructs, the `*Unsupported` values, null elements, each kind of value as a `"__proto__"` token
type; SpliceBuffer copying its initial items and returning new arrays. `tools/mutate_micromark_lists.cjs` applies 115
mutations, and all are caught; it also applies the 19 changes its header calls equivalent and requires that each
survives.

### Known limits
- Indices are ints: the originals also take fractions and NaN (truncated, or read as 0), which an int cannot hold.
  `math.MaxInt` and `math.MinInt` are the infinities and nothing else, and an int past 2^53 stands for the nearest
  JavaScript number (`SpliceBuffer.Get` prints it so in its message).
- chunked's `list` and `items` must not be nil pointers: a nil one is Go's nil dereference, where the original throws
  a TypeError for null (`Push` of an empty list returns a nil `items` as it is, as the original returns null). A Go
  slice that shares the list's storage without being the list (such as `(*list)[1:3]`) is not a JavaScript array of
  its own: an insertion in chunks reads it after the removal and the earlier chunks have moved the list's items under
  it. Copy it first (an insertion at once copies the items itself).
- The items given to SpliceBuffer's `PushMany`, `UnshiftMany` and `Splice` must not be the buffer's own `Left` or
  `Right`. The original reads that array as its move of the cursor leaves it (`pushMany(buffer.left)` on 1,2 | 3,4
  gives 1,2,3,4,1,2,3,4, and a push in chunks of an array onto itself never returns); the port has a Go slice of the
  storage as it was before the move (it gives 1,2,3,4,1,2), and `UnshiftMany` reverses it in place, items of the
  buffer included.
- Two Go func values are one resolver when they are one closure. A func literal that captures nothing can be one
  value however often it is evaluated, where JavaScript makes a new function each time; and a method value (`x.M`) is
  a new value each time it is evaluated, where JavaScript's `x.m` is one function (keep it in a variable to have one
  resolver). An API test shows both. `ResolveAll` reads its list of constructs as it is when called (a Go slice): a
  resolver that adds a construct to the caller's list is not seen, where the original reads the array's length again
  before each construct and calls it too.
- The object model has no prototypes. The for-in of combineExtensions and combineHtmlExtensions does not see
  inherited enumerable keys. A result has the original's own keys but not the prototypes that `"__proto__"` keys
  install in the original: a for-in over it later, as when a combined extension is combined again, lists its own keys
  only, where the original also lists those of the prototypes (the codes of a `"__proto__"` hook's record come back
  as hooks). Within a call of combineHtmlExtensions the prototypes are followed for an object, an array, a function, a
  primitive and null. A Go func stands for an ordinary function (a class as a prototype also refuses the token type
  `prototype`, and V8 names an async or a generator function in its message), and any other Go value as a prototype
  panics with `*Unsupported`.
- Where the original reads the keys or the `add` of a value, the port reads those of an object, an array, a `Code`,
  a primitive or a func, and a `*Construct`'s `Add`. Any other Go value there panics with `*Unsupported`: a struct or
  a Go map; the model's other objects (a Map, a Set, a Date or a RegExp, of which JavaScript's for-in lists nothing,
  and a typed array, of which it lists the indices); a `*Construct` as a hook's value and a non-empty string as one
  (for-in lists the construct's properties and the string's characters).
- Calls that never return are faithful: an insertion of a list into itself in chunks while it keeps a chunk's worth,
  a push of a list onto itself in chunks, and an insertion or push of one item or more with a chunk size of 0 or
  below go on for ever, as the originals do.

### Review notes
- Pre-push review (Fable 5.2, 2026-11-26), against a fresh extraction of the eight tarballs (the four, and
  micromark-util-symbol, micromark-util-types, devlop and dequal), each into its own empty directory; their SHA-512 are
  the npm registry's integrity values, and the five LICENSE files are the tarballs' byte for byte. Read line by line
  against the Go: chunked's `dev/index.js` and `index.js` (they differ in the inlined 10000 and the layout only),
  subtokenize's `dev/lib/splice-buffer.js` and `lib/splice-buffer.js` (the same), resolve-all's and
  combine-extensions' `index.js`, the `exports` maps, and the declarations of `index.d.ts` that `tokenizer.go`
  translates: each clamp of `start` and `remove`, what `Array.prototype.splice` and `slice` make of a number
  (truncated, counted from the end when negative, clamped), each comparison with a length, `deleteCount || 0`,
  `if (items)`, `initial ? [...initial] : []`, the order of `setCursor`'s tests, `called.includes`, for-in with
  `hasOwnProperty.call`, `maybe || (all[hook] = {})`, `list[index].add === 'after'`. Before any change the oracle,
  re-run with Node v25.9.0 on that extraction, reproduced `expected.json` byte for byte (also with `NODE_OPTIONS`,
  `FORCE_COLOR`, `NODE_ENV` and `TZ` set, from another directory), and all 50 mutations were caught with the 4
  equivalent changes surviving; after the last change it reproduces the recording again, and 115 mutations are
  caught with 19 surviving.
- Checked outside the recording, against the originals in Node under both export conditions (they agree wherever
  no chunk size is assigned; with one assigned, the ports are compared with the development build):
  - chunked: 619,200 enumerated calls (every list of 0 to 7 items with 0 to 7 items or with itself, at 33 starts and
    13 removes, ±2^31, 2^53, 2^62 and the infinities among them, under 20 chunk sizes: integers, fractions, NaN, the
    infinities, 0 and negative ones) and 1,205 of 9,999 to 30,001 items into lists of up to 25,000, with no
    difference. Node ran each call with a guard that tells the calls that never return (121,072 of them), which the
    Go side does not run; 210 of them, from each of the 15 chunk sizes that have any, were run in child processes:
    with a positive size the list grew past 20,000 items each time, with a size of 0 or below the call went on
    without growing, and none came back;
  - the oracle's predicate for those calls, against guarded runs of the original: 59,136 insertions of a list into
    itself and pushes onto itself (lists of 0 to 13 items, chunk sizes 1 to 10) with no disagreement, 4,223 of them
    on the boundary that keep exactly a chunk and never return, and 3,231 that keep one item fewer and return;
  - SpliceBuffer: 18,000 seeded programs (432,000 calls of every method, with indices around the buffer and the
    cursor, far outside both, from ±2^31 to 2^63-1024 and the infinities; 31,615 RangeErrors) under 9 chunk sizes,
    with no difference;
  - resolveAll: 40,000 seeded lists of constructs (shared resolvers, constructs without one, null constructs) with
    seven resolver behaviours (the array changed, a copy, a new array, an empty one, undefined, the first events
    again, the context's own array), with every call's arguments and the arrays afterwards (62,555 calls, 5,844
    TypeErrors), with no difference;
  - combineExtensions and combineHtmlExtensions: 120,004 seeded lists of extensions (hooks, codes and token types
    from pools with `__proto__`, `constructor`, `length`, `name` and numeric-looking keys, in every order; constructs
    with every `add`, objects with an `add` of any kind, arrays, arrays and extensions shared between positions,
    falsy and odd values, null and undefined elements; and four lists of up to 25,000 constructs), and 968,170 lists
    of HTML extensions built around `__proto__` keys (every pair of 1,070 small extensions whose first has one, and
    400,000 random lists of three to seven). One difference, below;
  - the facts this section and the doc comments state about the originals, probed in Node: what a chunk size of 0
    or below, NaN and Infinity do; the TypeErrors for null arguments; what SpliceBuffer does with indices outside the
    buffer, with its own arrays as arguments and with NaN as the size; that a resolver that adds a construct has it
    called; what for-in lists of a string, a function, a Map, a typed array and a construct; the key order of codes
    (array indices up to 2^32-2 first); and what each kind of value does as a prototype;
  - how micromark uses the four (text search of the 55 micromark and mdast-util-from-markdown tarballs of the Postiz
    tree, nothing run): `events[content][1] = heading` in setext-underline (an event's token replaced in place),
    `resolveAllConstructs.includes(construct)` in micromark's tokenizer (constructs by identity), `chunks =
    push(chunks, slice)` and `nextEvents = push(nextEvents, resolveAll(...))` (what `push` returns is the list or the
    items themselves, and is pushed to again), `splice(eventsArray, 0, Number.POSITIVE_INFINITY, ...)` in subtokenize;
    no call site gives a list as its own items, and nothing but subtokenize uses SpliceBuffer.
- One difference in behaviour was found, and fixed in the port (01e52da). combineHtmlExtensions sets handlers by
  assignment, so a token type `__proto__` that is an own key of an extension changes the prototype of the combined
  record to its value, and the assignments after it go through that prototype. The port made the assignment do
  nothing and went on as before. On values the batch's own cases build it differed: after a function, the token types
  `name` and `length` (read-only properties of the function) and `caller` and `arguments` (Function.prototype's
  throwing accessors) throw a TypeError in the original and were set here; after null (which ends the prototype
  chain before Object.prototype's `__proto__` accessor) and after an object with an own `__proto__`, a later
  `__proto__` is an own key in the original and was dropped here; and a `__proto__` hook does the same one level up,
  its record being the prototype of the result. 2,860 of the 120,004 random lists differed (all of them HTML ones,
  2,842 where the original throws) and 164,133 of the 968,170 built around `__proto__`. CombineHtmlExtensions now
  keeps, for the call, the prototype of each object it made, and assigns as JavaScript does along that chain; 18
  cases record it (13 fail on the code before), and both runs agree on every case. combineExtensions needed no
  change: the prototypes its own assignments install are the records and arrays it makes itself (the 80,000 random
  lists of syntax extensions agreed before and after).
- Found and fixed in the tests and the tools:
  - Two of the four changes that the mutation check called equivalent ("cannot be told from the original by any
    input") are not: chunked's slice without the clamp of its end to its start, and the negative branch of its
    index. With a positive chunk size nothing tells them apart; with a size of -1 and two items to insert, Splice
    goes on for ever, as the original does, and each change panics instead. They are mutations now.
  - The calls that never return were told by a predicate and run by nothing on the Go side. `TestNeverReturns` of
    chunked and of subtokenize runs seven of them in child processes (`micromarkspec.NeverReturns`), which is what
    catches the two changes above; and chunked's parity test runs its grid with a deadline, so that a port that goes
    on for ever where the original returns fails in ten seconds (the first of the batch's mutations was still
    running after five minutes, to be caught by go test's own timeout).
  - Changes to the ports that passed every test: SpliceBuffer's `Slice` returning a view of `Left` (before the
    cursor, and as the start of a slice across it) and `Splice` a view of `Right`, which only go wrong when the
    buffer changes afterwards; one more round of the loop over the chunks in both packages, which only shows with a
    chunk size of 0 or below and nothing to insert (the original returns); a NaN code counted as true; and
    `jsvalue.Array.Ref` returning a pointer to a copy, which jsvalue's own tests did not notice (those of chunked
    and combine-extensions did). API tests and one recorded case close them.
  - The mutation check gained 65 mutations (50 to 115: the changes above, 17 of the assignments of
    combineHtmlExtensions along the prototypes, and others that the tests caught and the tool did not try) and 17
    equivalent changes (4, less the 2 above, to 19), each applied, and each also run against the whole differential
    run: the mapping of `math.MaxInt` and `math.MinInt` to the infinities in chunked (2^63 is clamped as Infinity
    is; in SpliceBuffer, whose `Get` prints the index, the same change is caught), the original's
    `remove > 0 ? remove : 0`, `Trunc` wherever the number is an int, the copies of the items and of each chunk in
    chunked, three of `Slice`'s branch bounds, and the tests of a hook's value for truth before a for-in.
  - The oracle checked five of the seven packages it names: devlop and dequal, which subtokenize's development
    build brings in, are resolved and checked too. The comment of its predicate named a function that does not exist
    and did not say that it holds for positive sizes only (with a size of 0 or below it is wrong for an insertion
    that leaves the list empty, which returns; the cases assign no such size).
- Found and fixed in the docs:
  - The 36,478 checks of chunked counted 4 pushes of a list onto itself that never return and are not run: 36,474
    are run, and 1,098 calls are listed and not run (the 1,094 that were named, and those 4).
  - "A chunk size of 0 or below never returns" (this section, the limits and two package comments): it returns when
    there is nothing to insert or push, in the original as in the port.
  - SpliceBuffer's doc comments described `Splice` as removing "fewer at the end of the buffer" and `SetCursor` as
    moving the cursor to n, and the section said nothing of what happens outside the buffer, where the original's
    code and its own descriptions part (above).
  - The limit about SpliceBuffer's own arrays as arguments gave the original's side as "its chunked push of its own
    array never returns", which is the case of 10,000 items or more; below that the original returns another buffer
    than the port's (`pushMany(buffer.left)`). The limit about Go slices that share the list's storage named the
    removal only (a chunk inserted in place moves the items too); nil pointers were not mentioned.
  - "A Go value outside the model panics with `*Unsupported`": so do values of the model (a Map, a Date, a typed
    array) and a `*Construct` as a hook's value, and the error's text said of them that they are not values of the
    model. The limits list what is read, and the text is "cannot read the keys or the properties of a Go value of
    type T".
  - "The result's own keys are the original's" was not so for combineHtmlExtensions (above), and is now; that a
    result combined again differs when the first combination installed prototypes was not said.
  - `NormalizedExtension` was described as `index.d.ts`'s type "whose every record value is an array", which is
    what combine-extensions makes and not what the declaration says; a method value as a resolver, and a resolver
    that adds a construct to the list, were limits not stated; the note under the ledger did not name the 1.x
    versions of the four packages, which are in the ranking; ROADMAP's status line kept the date of the day before.
- The design decisions were judged:
  - `*[]T` for the arrays the originals share or change, and `Ref` for an array of the model: kept. micromark's own
    calls need it (what `push` returns is pushed to again), aliasing is reproduced down to the calls that never
    return, and the differential runs agree. A nil pointer and a slice that shares the list's storage are the
    price, and are limits.
  - `Event`, `Token`, `TokenizeContext` and `Construct` by pointer and resolvers by closure identity: kept, on
    micromark's own uses (above). `ResolveAll` takes a Go slice of constructs: micromark gives it a local array and
    the `insideSpan.null` array of a combined extension, whose elements a caller converts.
  - combineExtensions over the object model: kept for combineExtensions; changed for combineHtmlExtensions, whose
    assignments now follow the prototypes they install (above). `*Unsupported` for the values that are not read:
    kept, with what it covers stated.
  - `SpliceBuffer[T]` with public `Left` and `Right`, `(item, ok)` and an `UnshiftMany` that reverses in place:
    kept. The items stay Go slices (`[]T`), which is why the buffer's own halves cannot be given as items (a limit;
    subtokenize never does).
  - The chunk size read from the table when the port runs, with and without the tag: kept, as in the other
    micromark ports; both builds' answers are recorded.
  - Calls that never return told by a predicate and not run: kept for the recording (neither side can record
    them), with the predicate checked against the original on the boundary and a sample now run in child processes.
- Judged unavoidable: the limits above. `gofmt`, `go vet` and the whole suite pass with and without the
  `npmgo_development` tag; the four packages, micromark-util-types, `internal/jsvalue` and `internal/micromarkspec`
  also pass under `-race` and as 32-bit binaries, and the differential runs agree as 32-bit binaries too, on the
  cases whose indices an int32 holds (244,119 of chunked's calls and 284,376 of SpliceBuffer's, and all the others).

## micromark (`pkgs/micromark`, `pkgs/micromark-core-commonmark`, `pkgs/micromark-factory-*`, `-subtokenize`'s `subtokenize`)
micromark 4.0.2, from the development builds (dev/): the parser (the tokenizer and what it is made of), then the HTML
compiler and the `micromark` function, which puts the two together. micromark/stream (Node streams) is not in scope.

- **micromark 4.0.2** (`pkgs/micromark`): `Preprocess` (markdown to chunks), `Parse` (a parser whose `Document`,
  `Flow`, `Content`, `String` and `Text` make tokenizers), `Postprocess` (subtokenize until nothing is left), and,
  unexported, `createTokenizer`, the five initializers (`document`, `flow`, `content`, `string`, `text`, with text's
  resolvers) and the default constructs (`constructs.js`, a module namespace: its hooks in sorted order). Each state
  is a `micromarkutiltypes.State` that carries the name of the original's function, so the development build writes
  the original's debug lines (`DEBUG=micromark`, through `pkgs/debug`). The tokenizer's point and its stack of open
  tokens are held by pointer, as the original's objects are: a restore makes the stored point the current one, which
  the tokenizer then moves on. `events.length = n` truncates, or adds holes (nil events) where n is past the end.
  Attempts take a `*Construct`, a list (a `*jsvalue.Array`, read live, or a Go slice) or a record (`*jsvalue.Object`,
  keyed by code, with its `null` key), and panic with V8's TypeErrors where the original's default build throws:
  "state is not a function" for a write after the end, "Cannot set properties of undefined (setting 'end')" for an
  exit with nothing open, the `in` operator's message for a missing record. A parser's constructs (the hooks, their
  records and lists, `disable.null`, `attentionMarkers.null`, `insideSpan.null`) are read as JavaScript reads
  properties, so a parser changed by hand to what `Parse` never makes does what the original does: a hook or a list
  that is not there throws the TypeError (after the development build's assert, where there is one), a string in
  place of a list has `String.prototype.includes` and a length, and a value in a list that is not a construct is an
  object without a construct's fields.
- **Preprocess** works on UTF-16 code units, as the original's strings: a Go string's runes are encoded as UTF-16 (an
  invalid UTF-8 byte is U+FFFD). Bytes are decoded as the original decodes them, with a new TextDecoder for each value:
  the Encoding Standard's UTF-8 decoder (each maximal subpart of an invalid sequence is one U+FFFD; a leading byte
  order mark is removed, and preprocess removes one more at the start of the document), for the six UTF-8 labels,
  lower-cased and trimmed as Node trims them. A value is a string, bytes or undefined (nil, or the model's
  `jsvalue.Undefined{}`), which decodes to nothing.
- **micromark-core-commonmark 2.0.3**: the 22 constructs, one file for each of the original's, each a `*Construct`
  variable (`BlockQuote` and `List`, whose continuations refer to themselves, get them in `init`). JavaScript's tests
  for truth (`if (open)`, `marker || code`, `index ? a : b`), its post-increments and `while (x--)` loops are written
  out as they behave, and a serialized marker is read as `charCodeAt` reads it, by its UTF-16 code unit (an extension
  can put attention at a code that is not ASCII). The doc comments' examples are the original's (a script compared
  them).
- **The micromark-factory packages 2.0.1**: `FactorySpace(effects, ok, type, max...)` (no max, or 0, is none),
  `FactoryWhitespace`, `FactoryLabel`, `FactoryTitle`, `FactoryDestination`, each state with the original's
  description and example.
- **micromark-util-subtokenize 2.1.0**'s `Subtokenize(events *[]*Event) bool`, which needs the tokenizer and is tested
  through it.
- **micromark-util-types 2.0.2** gains the rest of what the tokenizer declares: `Point` (a value: offsets, columns
  and buffer indices count UTF-16 code units), `Chunk` (a code, or UTF-16 code units), the whole of `Token`, `State`,
  `Effects`, `ContainerState`, `ParseContext`, `TokenizeContext` and `Construct` (with `Initialize` for an initial
  construct). A `TokenizeContext` is a pointer to shared state with its own `Interrupt`: the original runs a
  construct tried through `effects.interrupt` with `Object.create(context)` and `interrupt: true`, which reads the
  live context through its prototype and is written to only for `interrupt`.
- **The HTML compiler** (`pkgs/micromark/compile.go`): `Compile(options)` makes the original's compile function, which
  keeps its state from call to call (a second call returns the first's output with its own after it); `Micromark`
  and `MicromarkBytes` are the original's `micromark` for a string and for bytes in an encoding, which make the
  compiler first, as the original does. Handlers get a `CompileContext` (micromark-util-types), a struct of funcs with
  the original's names: each token handler gets its own copy, with its event's `SliceSerialize` (what it changes there
  is gone after it, as the original makes a new object for each), and the document handlers get the compiler's (what
  they change there, later handlers get, `SliceSerialize` too: the original spreads the compiler's context over each
  event's, so one that a document handle sets is every later handler's, in place of its event's; the compiler's has
  none to start with, and calling it throws the original's TypeError). The data is a store of any values, undefined
  being `jsvalue.Undefined{}`: "definitions" is an ordered `*Object` of `*Definition` (in JavaScript's key order) and
  "tightStack" a `*[]bool`, and the compiler reads the data as the original does, so an extension that changes it
  changes what the compiler does as it would in the original (fencesCount plus one is JavaScript's `+`, and
  fencesCount, the heading's rank and tightStack's length are read as JavaScript reads them: a BigInt as an integer,
  an object's `length`, bytes (`[]byte`) as the Uint8Array they are). An HTML extension is
  an `*Object` of `enter` and `exit` records whose handlers are a `Handle`, a `DocumentHandle` (under `null`) or the
  same funcs unnamed, each kind called as the original calls a function, wherever it is; another value throws
  "handle.call is not a function". A buffer holds strings and the false that a character reference's name that does
  not decode gives (it joins as "false"). Protocols are compared as the original's regular expressions compare them
  (the `i` flag without `u`: ASCII letters only).

Builds: every package of the batch has a development build, which asserts (devlop's `ok`) and, in micromark, writes
debug lines; the default builds have both removed. The ports do both only when built with `npmgo_development`. Where
an assert's own expression can throw (reading the last event of none), the port evaluates it in the development build
only. Both builds read micromark-util-symbol's tables, as the other micromark ports do.

Verification: `parity/oracle_micromark_parse.cjs` runs micromark under both conditions (child processes without
`NODE_OPTIONS`, the development one with `DEBUG=micromark`, `DEBUG_HIDE_DATE=1` and `DEBUG_COLORS=0`), checks the
versions and the files that loaded (25 packages: the 20 of micromark's tree that load under the default condition,
and devlop, dequal, debug, ms and micromark-util-symbol, which the development builds bring in), and records
(`parity/micromark-parse/`):
- the events of npmgo's corpus (786 documents in 33 groups: one or more for each construct, edge cases, size limits at
  and past each limit, and 73 for branches the others did not take): each event's kind, token (by identity), type,
  start and end points (line, column, offset, `_index`, `_bufferIndex`), content type, the truth of each underscore
  field and of `previous`, `next` and `_tokenizer`, the context (by identity), and each token's text, text with tabs
  expanded and number of chunks; and a digest of the events the document tokenizer gives before postprocess;
- digests of the same for 2,000 seeded random documents, for 9 configurations of turned-off constructs over the
  whole corpus, for 16 documents with lineEnding, the nameless content and an empty name turned off, for 11 test
  extensions over 68 documents (codes as numbers in `attentionMarkers`, `_hiddenFootnoteSupport`, constructs under a
  record's `null` key in text and in flow, an attempt of an array, a failed attempt followed by a construct that reads
  `previous`, tokens with `_contentTypeTextTrailing` and with the flow and document content types, what a construct
  tried through `effects.check` reads of `interrupt`, the hook for the GFM task list extension), and for every
  corpus document written in two to four parts at seeded places, as strings (never within a surrogate pair) and as
  UTF-8 bytes (anywhere: each part is decoded on its own);
- preprocess's chunks for 54 programs (66 calls) and 600 seeded random byte strings;
- 56 misuses and uses of the tokenizer's API, under each build: a write after the end, an exit with nothing open, a
  consume twice and one outside any token, empty tokens and token types, a mismatched exit, postprocess of no events,
  a skip defined while an attempt at the line's start is pending; a construct that says nok, consumes and says nok
  again; attention at codes that are not ASCII; content tokens whose line endings and linked tokens do not match
  (a token across lines, a `resolveTo` that gives a new array); the parser's constructs changed by hand (hooks and
  lists that are not there, null, strings and numbers in their place, values in a list that are not constructs or
  not codes); attempts of a record made by hand, of nothing, of undefined and null in a list, of a construct without
  `tokenize` and of one whose `tokenize` returns nothing; containers without an exit or a continuation; a content
  type without a tokenizer; `sliceSerialize` of tokens made by hand; codes written by hand (past 0xFFFF, NaN, below
  the line endings'); a construct that removes an event and says nok, which leaves a hole;
- what a construct tried through `effects.interrupt` reads (`interrupt`, `previous`, the number of events, before and
  after a consume), on 8 documents;
- 5 calls that never return (below), each checked in a child process stopped after three seconds;
- the development build's debug lines (966,222 lines in 2,786 traces, as counts and hashes).
The builds give the same events everywhere. They serialize a few tokens differently, which the recording keeps for
each: a container token can end at chunk index 0 with buffer index -1, which the development build's `sliceSerialize`
asserts against and the default build slices as JavaScript does, counting from the end.

The Go tests (`pkgs/micromark/parity_test.go`, with `internal/micromarkspec/parse.go`, which describes events as the
oracle does) check all of it under each build; the never-returning calls run in child processes
(`micromarkspec.NeverReturns`), and the debug lines are captured through the debug port. With the compiler's checks
(below), the tests of `pkgs/micromark` reach 97.3% of the statements of the eight packages under the default build
and 98.0% under the development one (the parser's checks reached 95.7% and 97.1% while the parser was the whole of
the package). Neither build reaches 50 of the 3,650 statements: 31 in SpliceBuffer's own methods, which have their
own tests, and 19 in guards of states that the tokenizer is not in unless an extension changes its events or its
constructs while it runs (a character reference with no test, code without an event before it, a label end without
its start, a lazy line without a flow chunk before it, a chunk that is not a string where a point says it is, a list
of names or a record that is gone after the tokenizer read it, a tokenizer without an initial construct).
`tools/mutate_micromark_parse.cjs` applies 266 mutations, and all are caught (each run under both builds); it also
applies the 7 changes its header calls equivalent and requires that each survives. Outside the
recording, the CommonMark specification's 652 examples (commonmark-spec 0.31.2, CC-BY-SA-4.0) gave the same events
in Node and in the port under both builds; as the user decided, they were used only as that check, and nothing from
them is in the repository.

- **Found in the original**: with `lineEnding` turned off (`disable: {null: ['lineEnding']}`), micromark never returns
  on text that goes on after a line ending. Text then takes the line ending as data, a data token spans the break
  between two chunks of text, and subtokenize records a jump from the second chunk's position back to the one before
  it, which its `while (index in jumps)` follows for ever. The port does the same; the oracle and the tests check
  five such calls in child processes.
- **Found and fixed while porting**: subtokenize (ported in the list batch, untested until the tokenizer existed)
  copied the child tokenizer's array of events before writing to it, where the original holds the array, which the
  writes add to: the port saw none of the child's events. It now holds the pointer and reads them once the writes are
  done.

The compiler: `parity/oracle_micromark_compile.cjs` runs it under both conditions (as the parse oracle does, with
the same 25 packages checked) and records (`parity/micromark-compile/`):
- the HTML of the parse corpus with the default options and 6 option sets (5,502 documents, of which 592 differ from
  the default), and the hashes of the HTML of the 2,000 random documents with the default and the dangerous options;
- 27 documents of its own (each protocol and its case in links, images and autolinks, fenced code in containers and
  not closed in one, empty titles, a first line ending that is a blank line's, headings in turn and in a block quote,
  a block quote of a definition only in a list item, indented code after fenced code that is not closed, a tight list
  item's text that ends with a character that is not ASCII before a list of its own) under the 7; 2 with a parse
  extension in micromark's options; 13 byte strings in encodings;
- 43 test HTML extensions over 85 documents, built the same way in Go, three of them also in other Go forms (an
  array as a Go slice; the handlers as each kind of Go func, and each kind in the other's place): document handlers
  (one that sets `sliceSerialize`, or takes it away, for the handlers after it), the data (undefined and null,
  strings, arrays, empty and not, objects, BigInts and bytes where the compiler keeps a number or its stack of
  containers), the options, the context of each kind of handler, an image whose exit does nothing (tags stay off);
- 6 compilers used for two documents in turn (the state a document leaves, which the next one's definitions see);
- 37 misuses under each build: handlers of an extension in place of those that keep the stack of media, a character
  reference's marker or a buffer; a compiler used again after a handler threw; events made by hand (a hole, events
  without a token or a context, a kind of event without handlers, each handler that writes to the media with no media
  there, texts the parser does not make: a setext sequence and a text whose first and last characters differ, an
  empty sequence and one that starts past U+FFFF; a blank line right after a container's exit).
The builds give the same HTML; misuses differ where the development build asserts. The Go tests
(`pkgs/micromark/compile_parity_test.go`, with `internal/micromarkspec/compile.go`) check all of it under each build.
They reach every statement of compile.go under each build but the other build's (the development build's assert,
and the default build's TypeErrors where it asserts) and one guard (the last code unit of an empty string, which its
caller tests for first): `Compile` is at 99.8% under the default build and 99.3% under the development one, the
package at 97.4% and 98.4%. `tools/mutate_micromark_compile.cjs` applies 204 mutations, and all are caught (each run
under both builds); it also applies 9 changes claimed equivalent (208 and 5 until the shared-code fixes of 2026-12-06
made 4 of the mutations equivalent) and requires that each survives. Its runs while the
batch was written had 11 survivors and 4 changes that did not build: the cases above that show them were added, and
the changes were made to build. Outside the recording, the CommonMark specification's 652 examples gave the same
HTML in Node and in the port under 4 option sets and both builds, and with the dangerous options on that HTML is the
specification's own (used only as that check, as for the parser).

- **Found and fixed while porting the compiler** (each with the recorded cases that show it):
  - a reference to a definition that is not there threw before turning tags back on, where the original reads the
    definition's destination after: a compiler used again after the TypeError wrote no tags;
  - events made by hand: a hole, an event without a token or a context, and a context without `SliceSerialize`, were
    Go's nil dereference, and a kind of event without handlers threw reading 'null', where the original throws its
    TypeErrors (reading '1', 'type', 'sliceSerialize', "is not a function", and the token's type);
  - a list item's value was read with strconv, which gives NaN where `Number.parseInt(value, 10)` reads " 12abc" as 12
    and a number past int64 as a double;
  - fencesCount plus one added an object, an array or a BigInt as a number, where JavaScript's `+` joins the first two
    with "1" ([1.5] + 1 is "1.51") and throws for the last;
  - `count < 2` and `tightStack.length > 0` took a BigInt as a number (a panic) and an object as having no length,
    where JavaScript compares a BigInt as an integer (1n < 2) and reads an object's `length`;
  - a character reference whose marker an extension left out decoded to "", where the original's name lookup gives
    false, which encode throws for and which, with encoding off, joins as "false";
  - the data's undefined was nil, which is null.

### Known limits
- A Go string cannot hold a lone surrogate. `Preprocess` takes a string's runes (an invalid UTF-8 byte is U+FFFD),
  and a token whose text ends between the two halves of a surrogate pair (none of the core constructs makes one) is
  serialized with U+FFFD where the original keeps the half.
- Bytes are decoded as UTF-8 only: another encoding label panics with Node's RangeError ('The "x" encoding is not
  supported'), which Node throws only for a label it does not know (it decodes UTF-16 and the legacy encodings too;
  micromark-util-types' `Encoding` names utf-16le and utf-16be beside utf-8). A value other than a string, bytes or
  undefined panics with the TypeError Node's TextDecoder throws, also for the typed arrays other than bytes, which
  Node would decode. Undefined is nil or `jsvalue.Undefined{}`: JavaScript's null, which the TextDecoder throws for,
  has no counterpart there.
- `Write` takes a Go slice: the original pushes later writes onto the array of the first one, which its caller then
  sees grow; a Go caller does not (it sees changes to the elements while the tokenizer keeps them).
- A construct is a `*Construct`. Another value in a list or under a record's key is read as the original reads a
  value with none of a construct's fields (a string, a number: the TypeError reading 'call'), also when it is an
  `*Object` with keys named like them, which the original would run as a construct; and it does not become the
  context's `CurrentConstruct` on the way to the TypeError. A `*Construct` has every field: one without `Tokenize`
  is the original's `{tokenize: undefined}` (the TypeError reading 'call'), not an object without the key, which
  the original takes for a record when it is attempted by itself. A Go slice given to an attempt is read when the
  attempt starts; a `*jsvalue.Array` is read live, as the original reads its array.
- A construct tried through `effects.interrupt` gets a context that shares every field but `Interrupt` with the
  tokenizer's: what it assigns to another field there (the core constructs assign none), the tokenizer has, where
  the original's assignment makes a property of the derived object alone.
- A `Point` is a value: tokens that share one point object in the original (HTML after a line prefix and its first
  data take their start from the prefix's) have copies, so code of an extension that changes a point in place
  changes it for one token (the original's own code changes none in place).
- Misuse beyond the recorded cases: where the original throws a TypeError in a place the port does not model, the
  port panics with Go's runtime error. A resolver that reads an event that is not there is one (a hole, which a
  construct leaves by removing events before it says nok: the tokenizer sets the events' length back, as recorded).
- A token's end is unset when its `End.Line` is 0 (a real point is on line 1 or later): a point made by hand with
  line 0 counts as no end where the original's `!token.end` sees an object.
- Calls that never return are faithful: with lineEnding turned off (above); a construct that leaves an empty
  token in the default build, which the original tries again at the same code for ever, growing the events until
  memory runs out (the development build asserts; the tests run the default build's case in neither, and the review
  ran it in both by hand); and postprocess of the events of a code below the line endings' (-7, which counts as a
  line ending) written by hand as a chunk.
- An option left out of `CompileOptions` is Go's zero value: an extension that reads the options sees false and ""
  where the original sees undefined (the compiler itself treats the two the same).
- The compiler's data and its handlers are records of their own keys. The original's are plain objects, which also
  read Object.prototype's properties: `getData('constructor')` gives a function, setting `__proto__` sets the data's
  prototype, and a kind of event or a token type named like one of them reads it from the handlers.
- A handler is a Go func of the kinds above; the original also calls a value of another kind that has a `call`
  method.
- A definition is a `*Definition` (`Destination` and `Title`, as micromark-util-types declares it); the original's
  definitions are its media objects, which also have `labelId`. A value of another type that an extension puts in the
  record of definitions has no destination or title, as a string, number or boolean has none in the original, which
  reads an object's.
- A func set in the data where the compiler reads a number or a length: the original joins a function's source text
  with "1" (fencesCount) and reads its number of parameters as its length (tightStack); the port adds 1 to NaN and
  takes it as having no length.
- The `TokenizeContext` of an event made by hand must come from `NewTokenizeContext`: a zero one panics with Go's
  nil dereference.

### Review notes
- Pre-push review (Fable 5.2, 2026-11-28) of both batches, the parser and the compiler, against a fresh extraction of
  27 tarballs (the 25 packages that load, micromark-util-types and commonmark-spec), each downloaded into its own
  empty directory and extracted into another; their SHA-512 are the npm registry's integrity values, and the nine
  LICENSE files are the tarballs' byte for byte. Read line by line against the development builds, and the default
  ones where they differ: every Go file of the two batches (micromark's create-tokenizer, initializers, constructs,
  parse, preprocess, postprocess, compile and index; the 22 constructs, state by state; the five factories;
  subtokenize; the declarations that `tokenizer.go` and `compile.go` translate), both oracles,
  `internal/micromarkspec`, both test files and both mutation tools. Scripts checked what a read lets through: the
  token streams of the 42 files of dev/ against the default builds' (they differ by the assert and debug calls and
  the inlined tables, and by nothing else); the 118 asserts of dev/ (106 are development checks of their own in the
  port, 8 go through its helpers for `disable.null` and `insideSpan.null`, 4 test with `typeof` what Go's types
  say); the 226 states (each Go variable holds the state of its name, and the names are the original's functions)
  and their 180 doc examples; the 760 reads of micromark-util-symbol's tables. Before any change both generators
  reproduced the cases, both oracles, re-run with Node v25.9.0 on that extraction, reproduced the recordings byte for
  byte (also with `NODE_OPTIONS`, `FORCE_COLOR`, `TZ`, `DEBUG`, `DEBUG_COLORS`, `DEBUG_HIDE_DATE`, `NODE_ENV` and
  `NO_COLOR` set, from another directory), and the mutation tools caught 192 of 192 and 180 of 180 with the 8 and 5
  equivalent changes surviving; after the last change the oracles reproduce the recordings again, and the tools
  catch 266 and 208 with 7 and 5 surviving.
- Checked outside the recordings, against the originals in Node under both export conditions. Each job ran on four
  sides (the original and the port, under each build), the port's through a test file given to `go test -overlay`
  and kept outside the repository, in child processes with deadlines, so that a call that does not return in time is
  told on each side:
  - three seeded runs of 200,715 jobs: the events, before and after postprocess, of 18,000 random documents
    (markers among other scripts and astral symbols, tabs, CR/LF mixes and NUL; nested containers with lazy lines;
    corpus documents changed at random), 6,000 more written in parts as strings and 6,000 as bytes, and 4,139 debug
    traces; every split position of short documents, as strings and as bytes (20,388 writes); random sets of
    constructs turned off (the events of 7,500 documents and the HTML of 3,730); 12,000 preprocess programs
    (strings, bytes split anywhere, encodings, the end flag midway); the HTML of 12,000 documents under the 7 option
    sets and of 1,200 byte inputs; 9,724 documents with programs of HTML extensions (handlers at random token types
    and for the document that write tags and raw text, buffer and resume in any order, read and set the keys of the
    data to values of every type, change the stack of containers and the definitions, replace or remove
    `sliceSerialize`, with compilers used for three documents in turn, after errors too); 27,000 jobs with programs
    of parse extensions (spans in text and string with content types, `partial`, `previous`, the three resolvers
    and `add`; lines in flow, flowInitial and contentInitial with tokens of each content type, linked and
    `concrete`; containers in the document; attempts, checks and interrupts of constructs, lists and records, with
    the order of the calls logged; lists of numbers, strings and other values; the core constructs at other codes),
    as events, HTML and debug traces; and 1,034 documents with lineEnding turned off, 69 of which do not return, on
    every side. The first run showed two of the differences below. The other two, after the fixes of the
    constructs, show none, nor does the last one run again as 32-bit binaries after the change to `Preprocess`, and
    once more on the final code (67,200 jobs each time);
  - made by hand for what the read suspected: 454 programs of linked content tokens and of constructs that say nok
    and consume in every order, 108 of attention at codes that are not ASCII, 18,340 that set each of the 11 keys of
    the data that the compiler reads to 70 values of every type right before each read, 1,760 parsers whose
    constructs are changed by hand (a hook, a record's key or a list deleted or replaced by a value of every type),
    and the empty token of the default build, which nothing had run: it never returns in the original (out of
    memory, after a minute with a small heap) or in the port, and asserts in both development builds;
  - 342 deep and long documents, as events and as HTML: 10 to 30,000 nested block quotes, lists, emphasis, brackets,
    links and images, lines of up to 900,000 characters, up to 90,000 lines. The original never throws for the depth
    of its stack. On the 658 of the 684 jobs that it answers within two minutes the port gives the same (6 of them
    compared under the default build only); 20 take it longer, 6 give more events than the harness could describe
    in one string, and the port was not run on those 26;
  - the CommonMark specification's 652 examples, from the tarball, as an uncommitted check: the events before and
    after postprocess, the debug traces, and the HTML under 4 option sets, with no difference; and with the
    dangerous options on, the HTML of the original and of the port, under each build, is the specification's own;
  - whether the tests read what the recordings hold: 239 single values, the first, the middle, the last and five
    seeded ones of each of the 34 sections of the two recordings, changed one at a time, with both builds' tests run
    on each. 224 failed a test. Of the 15 that did not, 11 were versions of packages (below), and 4 were the places
    where a document is split for a write, which are inputs: any split gives the same events;
  - the statements no test reached, under either build (86 of 3,648 at the start), each read for whether a call can
    reach it (below);
  - mechanical mutations, each run against the tests of both builds in clones outside the repository: the
    comparisons turned around or widened, the && and || swapped, ++ and --, +1 and -1, true and false, break and
    continue that a search of the lines of the eight packages' Go files finds, SpliceBuffer's apart (1,194 changes,
    as the files stood before the cases below). 1,060 failed a test, 4 did not build, and 130 passed. 35 of those
    showed branches that no case took and fail a test now (below). Of the 95 left, 87 change nothing that a document
    can tell (a bound that is never met, tabs expanded where there are none or where the identifier is normalized
    after, a guard of Go's typed nils, an assert that valid input cannot fail, a construct marked partial whose
    turn as the current construct nothing reads, a flag that is set again before it is read), and 8 could only be
    told by an extension that writes the tokenizer's own fields, by a misuse that is not recorded, or where a NaN
    converts to another integer than on this machine.
- Eight differences in behaviour were found, and fixed in the port, each with cases that record it and with
  mutations (the cases fail on the code before, but for the tables, which only a program that assigns to them
  could tell):
  - subtokenize pairs the line endings it finds in a child tokenizer's events with the linked tokens it wrote.
    With fewer of them than tokens (a construct at the start of content whose `resolveTo` gives a new array), the
    original's `index = jumps[index]` is undefined and its loop ends; the port read 0 from its map and went on from
    the second event. With more (a flow construct that takes lines to the end as one token of text), the original
    throws "Cannot set properties of undefined (setting '_tokenizer')" and the port dereferenced nil;
  - a document handle that sets `this.sliceSerialize` sets it for every handler after it, as the compiler's own
    keys come after the event's in the object each handler gets (`{sliceSerialize, ...context}`); the port always
    gave the event's. 7 of the first run's 3,238 programs of HTML extensions showed it;
  - attention matched an opening sequence with a closing one by the first byte of the Go string, where the
    original compares `charCodeAt(0)`: with attention at two codes that are not ASCII and whose UTF-8 starts with
    the same byte (U+2022 and U+2023), one closed the other. 30 of the 108 programs;
  - seven reads of micromark-util-symbol's tables were literals in the port (the line feed, the carriage return
    and the end, twice, that `lineEndingIfNeeded` compares with, the equals sign of a setext heading, the base of a
    list item's value, the end that ends a write), and the null that the document writes to its flow, a literal in
    the original, was a read: a program that assigns to the tables changed the original's development build there
    and not the port, or the port and not the original;
  - bytes (`[]byte`, the model's Uint8Array) set in the data where the compiler reads a number or a length were
    read as an object without either: a Uint8Array is joined with commas by `+` and by a heading's tag, is a number
    for `<` when it has one byte or none, and has a length. 98 of the 18,340 programs;
  - a parser whose constructs are changed by hand: a hook or a list that is not there went on without it where the
    original throws; a string in a list or in place of one threw another TypeError, was read as no list, or never
    returned; null was reported as undefined; the development build's assert at a label end had attention's
    message. 273 of the 1,760 programs under the default build and 204 under the development one. The hooks and
    their lists are read with JavaScript's property access now;
  - `Preprocess` took the model's own undefined (`jsvalue.Undefined{}`) for a value of another type and panicked
    with the TextDecoder's TypeError, where the original decodes undefined to nothing;
  - a nil `*jsvalue.Array` given to an attempt was null in the TypeError's message, where a nil `*Construct` and a
    nil `*Object`, which a Go caller gives as well when it has none, are undefined.
- Found and fixed in the tests and the tools:
  - one of the 8 changes that the parse mutation tool called equivalent is not: a restore that copies the stored
    point, in place of making it the current one, is told by a construct that says nok, consumes and says nok again
    (24 of 212 programs made by hand). It is a mutation now, with a recorded misuse;
  - the parse oracle named 21 packages and the compile oracle 14, where 25 load (20 under the default condition):
    micromark-util-encode, micromark-util-sanitize-uri, dequal and ms loaded unchecked, and a root built from the
    oracle's own list did not run. Both list and check the 25. The Go tests checked 12 and 3 of the recorded
    versions, so that another package's version changed in a recording passed: both check the 25;
  - the markdown of 17 of the specification's examples was among the recorded strings: seven corpus documents were
    its own sentences and two more used its words, and of the ten that are single markers or the least a case can
    be, three were longer than a marker (a named reference without its semicolon, indented code of a thematic
    break's markers, an HTML doctype). All twelve are documents of npmgo's own now; what remains is `>`, `*`,
    `- a`, `<>`, `===`, a fence and an empty fenced block. Every recorded HTML that is also an example's HTML was
    traced to the document that gives it: none but those seven is an example's markdown. So that no version in the
    repository's history holds the twelve, the two batches and this review were published as one commit;
  - of the 86 statements that no test reached, 36 could be reached: most are the TypeErrors and the JavaScript
    semantics that the port models for misuse, with no case that recorded them. 31 misuses of the parser, 4
    documents and a misuse of the compiler and Go tests of a list set by hand as a Go slice and of typed
    nils now do. The port did what the original does in every one of them. The rest are SpliceBuffer's and the
    guards (above);
  - the branches that the mechanical mutations showed no case took, in which the port does what the original does
    (the differential runs agree, and so do the cases now recorded): a setext heading after another paragraph,
    whose resolver looks back for the start of its content (every recorded heading was its document's first
    block); HTML whose attribute's name starts with a colon or an underscore; a label with a caret at the start of
    a later line, and labels and images that start with one, with and without the hidden footnote extension; a
    label at the size limit with an escape in it; a list that ends after a line of its item's indent alone, and an
    item whose prefix has a tab; what a construct tried through `effects.check` reads of `interrupt`, and the hook
    for the GFM task list extension, neither of which a test read (two test extensions do); the media's fields set
    with no media on the stack, and what a compiler used again then has; an empty array and a BigInt of zero where
    the compiler reads a length; an encoding label of white space alone;
  - a mutation of the parse tool whose text the change to `Preprocess` had rewritten was reported as not applied;
  - the mutation tools gained 74 and 28 mutations (192 to 266, 180 to 208),
    every one caught.
- Found and fixed in the docs:
  - the three factories that have states (label, title, destination) had no doc comments on them, where the
    constructs' states have the original's descriptions and examples: 14 states; micromark-util-types'
    package comment was from before the batches, and `Compile`'s said nothing of bytes in the data;
  - this section's numbers: "22 packages" and "14 packages loaded" (the oracles named 21 and 14, and 25 load);
    "95.7% and 97.1% of the statements of the eight packages", which was the parser batch's figure alone (96.3% and
    97.4% with the compiler's tests at the batch's head, 97.3% and 98.0% now); the counts of documents, misuses, test
    extensions, mutations and debug lines, which follow the cases added and the documents replaced; the same in the
    ledger and the README, whose layout did not name what the micromark ports use;
  - limits that were not stated: an `*Object` with a construct's keys is not a construct, and a `*Construct`
    without `Tokenize` is not a record; what a construct tried through `effects.interrupt` assigns to its context;
    points shared between tokens; Go's runtime error where a misuse that is not modelled throws a TypeError; the
    code below the line endings' on which postprocess never returns; that the declaration of `Encoding` names
    utf-16le and utf-16be; that null has no counterpart for `Preprocess`;
  - ROADMAP's status line kept the date of the parser batch.
- The design decisions were judged:
  - `State` as a pointer to a func with the original's name: kept. The development build's debug lines print the
    names, a nil state is the original's undefined ("state is not a function"), and a script and 966,222 recorded
    lines hold the names to the original's.
  - `TokenizeContext` as shared fields behind a pointer with its own `Interrupt`: kept. It is what the original's
    `Object.create(context)` is for every read, and for the only write the core constructs make. A write to another
    field through it is a limit (above).
  - The point and the stack of open tokens by pointer: needed, as the restore that copies shows (above). `Point` by
    value in tokens: kept; the original copies a point wherever it then changes one, and the tokens that share one
    are a limit.
  - Chunks of UTF-16 code units: kept. Indices and offsets are the original's, and a write split inside a
    surrogate pair is the original's (every split position was compared); the price is the lone surrogate that a Go
    string cannot hold.
  - Records and lists as `*jsvalue.Object` and `*jsvalue.Array`, read with JavaScript's property access: kept, and
    extended to the hooks and lists that were read as Go types (above). A construct stays a `*Construct`.
  - `Preprocess`'s value as `any` (a string, bytes or undefined): kept, with the model's undefined accepted. UTF-8
    only: an honest limit, stated with Node's own RangeError; the two UTF-16 encodings that the declaration names
    are the first to add if bytes in another encoding are ever needed.
  - `CompileContext` as a struct of funcs copied for each token handler: kept, with `SliceSerialize` told apart
    (none, or set by a document handle). The data as a store of any values with the model's conversions where the
    compiler reads them: kept; bytes were the one type it did not read as the original does. A buffer's pieces
    (strings and the one false) and `Definition` as micromark-util-types declares it: kept, the second with its
    limit.
- Judged unavoidable: the limits above. `gofmt`, `go vet` and the whole suite pass with and without the
  `npmgo_development` tag; the eight packages, micromark-util-types and `internal/micromarkspec` also pass under
  `-race` and as 32-bit binaries.
- Not checked: the oracles under another Node than v25.9.0 or on another system than win32-x64 (the recordings say
  that nothing in them depends on the machine); the 20 deep documents that take the original more than two minutes
  and the 6 whose events the harness could not describe; the development build of the original on 6 more of them,
  which it did not answer; micromark/stream, which is not ported.

## unist utilities (`pkgs/unist-util-is`, `pkgs/unist-util-visit-parents` with `do-not-use-color`, `pkgs/unist-util-visit`)
The utilities that check and walk unist syntax trees (mdast, hast, xast), which the mdast utilities and micromark's
extensions build on. They are ES modules only, loaded by name from a node_modules layout, and have one build each
(the `development` export condition loads the same files). Their other dependency, @types/unist 3.0.3, is types only.

They take any JavaScript value: a node is anything that is an object and has a `type`, and the walk reads `children`,
their `length` and their elements from whatever it is given. The ports take the values of npmgo's model (`jsvalue`:
`Undefined{}`, nil for null, float64 and the other Go number types, strings, `*Object`, `*Array` and Go slices, Go
funcs, and the model's other objects), and do with each what the original does, with V8's TypeErrors where it throws
them.

- **unist-util-is 6.0.1**: `Is(node, args...)` (the original's `is(node, test, index, parent, context)`; a missing
  argument is undefined) and `Convert(test) *Check`. A `*Check` is a function value of the model: `Call(node, index,
  parent)`, `CallThis(this, args...)`, `CallJS(args...)` and `JSTypeOf`, with the `length` and the `name` of the
  original's function (`Get`: 3 and `check`, or 0 and `ok` for the check of no test). `Convert(nil)` and
  `Convert(Undefined{})` return one check, as the original returns its function `ok` for both. A function test is a Go
  func, which `jsvalue.Call` calls with the arguments it declares and no `this`, or a value of another Go type whose
  `JSTypeOf` method reports "function": with a `CallThis` method (a `ThisCaller`) it gets the context. An array test
  is converted when `Convert` runs; a props test is read when the check runs (a for-in over it, each key compared with
  `===`). `MaxDepth` bounds the nesting of array tests (see the limits).
- **unist-util-visit-parents 6.0.2**: `VisitParents(tree, args...)` (`test`, `visitor` and `reverse`, the test
  optional as in the original), `CONTINUE`, `EXIT`, `SKIP` and `MaxDepth`. The walk reads a node's `children` again
  wherever the original does (before each child, with their `length`), so a visitor or a test that splices, replaces
  or empties them changes what is visited next; the ancestors are an `*Array` shared by the children of one parent, as
  the original's `parents.concat(node)` is. What a visitor returns is read as the original reads it (an array, a
  number, null and undefined, anything else). A value the walk reaches that is not an object panics with V8's TypeError
  (`'children' in node`), after the visitor has seen it when there is no test. The `+` of a length and the step, and
  the `<` and `>` of the offset, are JavaScript's (`internal/jsop`): a string length makes the offset a string, a
  BigInt length compares as a BigInt and throws when added to, a symbol throws. The original names the function that
  visits a node for V8's stack traces (`node (` + the type in yellow + `)`), from the node's `type`, its `tagName` or
  `name`, and its `type` read again. Go has no function names to set, and the port keeps no name, but it makes those
  reads and their `+` before each visit: a getter sees them (a host object's `Get`, in Go), and the `+` throws V8's
  TypeError when a second read gives a symbol.
- **do-not-use-color** (the export `./do-not-use-color` of unist-util-visit-parents): `Color(d)`, of
  `lib/color.node.js`, which Node's `node` condition always selects (the other build, for browsers, returns `d`).
- **unist-util-visit 5.1.0**: `Visit(tree, args...)` (`testOrVisitor`, `visitorOrReverse` and `maybeReverse`) and the
  three actions: visitParents's walk with a visitor that gets the node, `parent.children.indexOf(node)` (the first
  index at which the node is there, or -1, as a float64; String.prototype's, a typed array's or an object's own
  `indexOf` when the children are one of those) and the parent. unist-util-visit 5.0.0, also in the ranking, runs the
  same code.
- **internal/jsop** (new, for these ports): `Add`, `Less` and `Greater` (`+`, `<` and `>` with ToPrimitive, the
  comparison of strings by UTF-16 code units, BigInts compared with numbers and strings, and V8's TypeErrors), `Get`
  and `ForIn` (internal/js's, with the typed arrays' length, elements and indices; a `[]byte` is a Uint8Array),
  `IndexOf` (strict equality in which each Go closure is a function of its own), `Key` and `Call` (a call with a `this`
  for a `ThisCaller`). Where V8 leaves the specification, the comparisons follow V8: with a BigInt on the left and an
  object on the right it compares the number of the object's string, not its BigInt, so `0n < [1.5]` is true though
  `0n < "1.5"` is false (no walk has a BigInt on the left). The string of an object is jsvalue's. Until the
  shared-code fixes of 2026-12-06 jsop made two strings itself, which jsvalue makes now: a `[]byte`'s (its bytes
  joined with commas, as a Uint8Array's), and an array's, joined with JavaScript's check for an array that holds
  itself (`""` where it meets itself). jsop is new code beside internal/js and jsvalue.

Verification: `parity/oracle_unist.cjs` checks that each package loaded from the root at its version, that each
imports the others from it, and that `./do-not-use-color` is `lib/color.node.js`; runs itself under the default and
the development conditions (child processes without `NODE_OPTIONS`, stopped after five minutes), fails unless the two
agree, and records `parity/unist/expected.json`. The 3,303 cases (`parity/unist/cases.json`, which
`tools/gen_unist_cases.cjs` writes) are 1,316 of `is`, 22 of `convert` (with 183 calls of the checks and changes to
the tests between them), 6 of the identity of checks, and 983 and 976 walks of `visitParents` and `visit`. They hold
18 kinds of node against 49 kinds of test (functions returning every kind of value among them), 252 pairs of index and
parent that `is` validates, the context in every shape of test (160), every argument shape of the walks, 28 visitor
results at five points of a walk in both directions, 44 and 37 changes to the tree (and the ancestors) during a walk,
by visitors and by tests, 45 shapes of children (values that are not objects, strings, array-likes with every kind of
length, typed arrays, functions and checks, duplicates), roots that are not nodes, a chain of 2,001 nodes, trees and
tests that hold themselves, and 220 seeded random walks of each. Logged objects, whose properties are getters in Node
and a host object in Go, record every read of them in order, with values that may change from one read to the next:
294 cases record 4,428 reads (the type a test reads, the parent's children that `is` validates, props tests read when
the check runs, the naming of each visit, the two reads of `children` before they are walked, their `length` and
elements at each step, `parent.children` in `visit`, and 80 seeded random walks of each over trees with logged nodes).
A case records what the call returns or throws, every call of its scripted functions with its `this` and arguments,
every read of its logged objects, and its named values after the call; the 5 that end in V8's RangeError record only
that. A getter cannot see an `in` check, which a host object's `Has` sees in Go, so the oracle also makes 50 calls on
Proxies that log every `in` check and every read, in order: both walks over a tree of three hosts with seven kinds of
test (none, a string, an array, props, a function, a check, nested arrays) in both directions, and over a function
with properties; `is` with each test, with and without a host parent, on a host without a type and on a function
(which reads as `{}` to the naming of its visit and is no node to a test). The oracle also records `a + b`, `a < b`
and `a > b` for each pair of 60 operands (10,800 results) and `r.indexOf(b)` for 10 receivers (600), which
`internal/jsop`'s parity test compares. `internal/unistspec` runs the same cases and the same calls on host objects in
Go and describes values as the oracle does (it stops a case that describes more than 250,000 values, as a walk
without end would), and each package's parity test runs its own. Go API tests, for what the cases cannot build:
`MaxDepth` exactly (a chain of MaxDepth nodes and one of one more; a test nested just within it), Go funcs of other
signatures as tests and visitors, Go number types as indexes and results, what makes a value of another Go type a
function (its `JSTypeOf`; with `CallThis` alone it is an object), Go closures of one func literal as children (each
found at its own index), a check's `this`, `length` and `name`, host objects (internal/js's Getter and Haser; a
function with a `type` is no node), a `[]byte` as children, as a child, as a length and as a test, Go slices that hold
themselves, the order in which the operators convert their operands (Node's, probed with objects that have a
`toString`), a nil typed array, and parallel walks and checks (`-race`). `tools/mutate_unist.cjs` applies 141
mutations (143 until the shared-code fixes of 2026-12-06 made 2 of them equivalent), and all are caught (two of
them, since 2026-11-30, change internal/js's values of the inherited properties,
and internal/js's own tests catch them); it also applies the 12 changes its header calls equivalent and requires that
each survives.

### Known limits
- Depth. The walk panics with V8's RangeError when it reaches a node with `MaxDepth` ancestors, 6,300: on its main
  thread Node v25.9.0 walks a chain of 6,270 nodes at most (6,269 with visit), whether V8 has compiled the walk or not,
  and a worker thread, whose stack is four times as large by default, goes deeper. The bound is just above the main
  thread's, and not above a worker's as dequal's is, because the walk's memory grows with the square of the depth: each
  node's ancestors are an array of their own (the original's `parents.concat(node)`), and all of them are held until
  the walk comes back up (0.32 GB at 6,300, measured; 25,000 would take about 5 GB). `Convert` panics when array
  tests are nested in 25,000 (unist-util-is's `MaxDepth`, as dequal's: its memory grows with the depth only): Node
  converts tests nested in 4,700 to 17,300 arrays, by how V8 has compiled `convert` by then. Between those depths Go
  returns where Node throws, and a tree that holds itself is walked further before the RangeError (the parity cases
  compare only the error). A check used as the test of a check, nested many times, has no bound in Go, where V8
  throws; nor has the string of arrays nested many times (as a children's `length`). The open question of dequal's
  MaxDepth, in HANDOFF.md, covers these two bounds too.
- The model has no prototypes: a node whose `type` is inherited is no node in Go, and a for-in over a props test lists
  its own keys only (an object's inherited keys are those of Object.prototype, which internal/js gives as built-ins).
  Its plain objects have no getters; a host object's `Get` and `Has` see every read and `in` check, and the ports make
  those the originals make, in their order (the logged cases check the reads, the calls on host objects the `in`
  checks too). A for-in lists its keys before the loop, so a key that a host's `Get` deletes from a props test during
  the check is still compared, where JavaScript skips it. Holes in arrays are not modelled.
- Arrays have no named properties (an array with `children`), and a function has no properties but the `length` of a
  Go func (its parameters) and the `length` and `name` of a `*Check`: a function with a `type`, or one whose own
  `call` replaces Function.prototype's, is not modelled. A Map, a Set, a Date, an error and a typed array carry
  nothing that a program could add to them, so none can be a node or have children.
- Objects convert to primitives by their string form, as internal/js converts them. Not modelled: an object's own
  `valueOf`, and a `toString` of its own that is not a Go `func() string` or `func() any` (which jsvalue calls); those
  of a host object, which JavaScript reads and calls and the ports do not read; a Date's time value, which is what `<`
  and `>` compare in JavaScript (a Date as a children's `length` walks as many children as its milliseconds there,
  and none here), and its string, which depends on the time zone; and a function's source text (Go has none; jsvalue
  gives "function () { [native code] }"). An object reaches such a conversion as a children's `length`, and as a
  `type`, a `tagName` or a `name` that the naming of a visit reads again, where nothing is kept of the result.
- A Go func gets no `this`: a test that needs the context must be a `ThisCaller`. A value of a Go type that is no func
  is a function only if its `JSTypeOf` method says so; with a `CallThis` method alone it is an object (a props test,
  or a visitor that is no function). A number that a visitor returns as an index reaches the test of the next child in
  the Go type it was given (an `int8` stays one).
- A node that is a Go struct value (not a pointer to one) with a slice in an interface field made `Visit` panic with
  Go's runtime error "comparing uncomparable type" (`parent.children.indexOf(node)` compares through internal/js's
  `Same`, which gave such a value to Go's `==`). Fixed by the shared-code fixes of 2026-12-06: such a value is
  compared part by part, so it is found at its index, as a copy of it is.
- Typed arrays: `internal/jsop` knows their `length`, elements, indices (for-in) and `indexOf`; their other properties
  read as undefined. A `[]byte` is a Uint8Array to these ports (a named type of byte slices, such as
  `json.RawMessage`, is an array of numbers, as it is to jsvalue).
- A string as a node's children is read one UTF-16 code unit at a time, as in JavaScript, where a character above
  U+FFFF gives two children that are lone surrogates. A Go string cannot hold one: the port gives U+FFFD for each (the
  visitor sees it when there is no test, and the walk then throws the TypeError of `'children' in` a string, with that
  character in its message).
- The walk shares nothing between calls, so separate trees can be walked in parallel (internal/js makes its values of
  the inherited properties when it starts, so that no goroutine writes its map of them); a tree that another goroutine
  changes during a walk is a data race, as in any Go program.

### Review notes
- Pre-push review (Fable 5.2, 2026-11-30) against a fresh extraction of five tarballs (the three packages,
  unist-util-visit 5.0.0 and @types/unist 3.0.3), each downloaded into its own empty directory and extracted into
  another; their SHA-512 are the npm registry's integrity values, and the four LICENSE files are the tarballs' byte for
  byte. unist-util-visit 5.0.0's `index.js` is 5.1.0's and its `lib/index.js` differs in two JSDoc comments only;
  @types/unist has `index.d.ts` and an empty `main`. Read line by line against the originals: the five Go files of the
  batch (`is.go`, `visitparents.go`, `visit.go`, `color.go`, `jsop.go`), the oracle, `internal/unistspec`, the
  generator, the tests and the mutation tool. Before any change the generator reproduced the cases and the oracle,
  re-run with Node v25.9.0 on that extraction, reproduced the recording byte for byte (also with `NODE_OPTIONS`,
  `FORCE_COLOR`, `TZ`, `NO_COLOR`, `NODE_ENV`, `DEBUG` and a Turkish locale set, from another directory, with a
  relative root); the design's three probes gave their facts again (the messages, 6,270 and 6,269 nodes in a fresh
  process, the reads a Proxy sees). After the last change both reproduce the new files, and the mutation tool catches
  141 of 141 with the 10 equivalent changes surviving (118 and 6 before).
- Checked outside the recordings, against the originals in Node. The port's side ran through a test file given to `go
  test -overlay` and kept outside the repository; the oracle's heap was capped and the Go side had a watchdog, since a
  walk that does not end takes memory fast (two generated cases did not end in the original: a test function taken
  for the visitor, whose answers sent the walk back to one index for ever, and a visitor that put a node into its own
  children; the generator makes neither since):
  - seeded cases in the case language, 2,000 to a seed: walks over trees of plain and logged nodes whose values change
    from one read to the next, array-likes with 36 kinds of length, children shared between nodes, every kind of
    visitor result (the ancestors themselves, and an array that a later call changes, among them), changes to the
    node, its parent, the ancestors and any named value at every call, by visitors, by tests and by `indexOf`
    functions, tests of every kind nested four deep, checks of checks and logged props tests; `is` with every index,
    parent and context; `convert` with calls and changes between them. 40,000 before any change, without Dates as
    lengths and checks as children (two limits then stated), showed no difference, and 20,000 with them 126, all of
    those two kinds. On the final code: 80,000 with checks as children and 40,000 of a deeper and wider kind (trees of
    up to 199 nodes, 15 deep, scripts of up to 59 steps) show none; 60,000 with Dates as lengths too show 123, each in
    a case with a Date as a length (the limit above); 38,000 of the first two kinds, run as 32-bit binaries, show
    none;
  - the operators on 47,305 pairs of operands (`+`, `<` and `>` of each) and 8,596 calls of `indexOf`: numbers at the
    edges of precision, 113 strings (white space of every kind, signs, prefixes, exponents, digits of other scripts,
    astral characters), BigInts of up to 401 digits, arrays and typed arrays. 16 pairs differed, all a BigInt on the
    left of an object (below); none after the fix, as 32-bit binaries too;
  - by hand, for what the read suspected: Go closures of one func literal as children, a `[]byte` wherever a
    Uint8Array can stand, an array that holds itself as a length, checks from two goroutines under `-race`, the `in`
    checks and reads that Proxies see over a tree with each kind of test (the oracle's own calls on host objects
    now), the order in which the operators convert their operands, and V8's answers for a BigInt beside an object with
    `--no-opt`, `--jitless` and `--always-sparkplug` and in loops hot enough to be optimised (the same everywhere);
  - whether the tests read what the recording holds: 193 single values, the first, the middle, the last and five
    seeded ones of each of its 30 sections, changed one at a time in a clone outside the repository. Every one failed a
    test;
  - mechanical mutations of the five Go files in such a clone (each comparison, `&&` and `||`, constant, negation and
    condition changed alone, but for the lines whose change makes the tests run without end): 326 changes. 247 failed
    a test, 5 were ended by the watchdog (a walk without end, below), 29 did not build, and 45 passed. 33 of those
    change nothing that can be told (null where the original treats null and undefined alike, a check that internal/js
    makes again, a NaN that Go's `<` answers as JavaScript's, an infinity that big.Float orders); 12 showed what no
    test asked, and fail a test now (below). Run again on the final code, 331 changes: 269 fail a test, none
    needs the watchdog, 29 do not build, and the 33 that pass are those;
  - the statements no test reached: 6 of the 303 of the five files at the start. Five were jsop's and are reached
    now; the sixth is the one of the 340 that is still not, `typeFactory`'s answer for a falsy node, which no call
    can give it (the mutation tool checks that the change survives).
- Six defects were found in the port and fixed, five differences in behaviour and a data race, each with cases or Go
  tests that fail on the code before, and with mutations (but for the race, which only `-race` shows, and the
  mutation tool runs without it):
  - `visit`'s `parent.children.indexOf(node)` took the Go closures of one func literal for one function (jsvalue's
    strict equality compared the code they share), so that functions made in a loop were all found at the index of the
    first. In JavaScript each is a function of its own. `IndexOf` compares with internal/js's `Same` now (`5d3b9e0`);
  - a `[]byte`, which is a Uint8Array to these ports, was "[object Object]" as an operand of `+`, `<` and `>`, where a
    Uint8Array is its bytes joined with commas: as a children's `length`, `[]byte{2}` walked no child, where Node
    walks two (`f03acf8`);
  - an array that holds itself, as a children's `length`, ended the program: jsvalue's join has no check for it, and
    Go does not survive the stack overflow. JavaScript's join gives "" for an array that it is joining already, so
    that such a length compares as 0. jsop made the string itself, with that check (`f03acf8`), until jsvalue's own
    fix (2026-12-06, see the section on the shared-code fixes);
  - two goroutines that checked or walked at the same time raced when a props test had a key that every object
    inherits (`toString`, `constructor`): internal/js makes the value of such a property on first use, in a map
    without a lock, and this section said that trees can be walked in parallel. jsop reads the twelve of them when the
    program starts (`2b33a12`); making them at its own start is internal/js's fix, for every port that reads through
    it, and is for HANDOFF.md's list;
  - `Less` and `Greater` followed the specification where V8 does not: with a BigInt on the left and an object on the
    right, V8 compares the number of the object's string (`0n < [1.5]` is true, `0n < "1.5"` false). No walk can
    tell, the left operand of its comparisons being an offset; another caller of internal/jsop could (`b8d8e2f`);
  - a `*Check` as a node's children: the original's check is a function of three parameters, so the walk reads three
    children that are not there (the visitor sees undefined, then the TypeError), and none for the check of no test.
    The port walked none for either, which this section listed as a limit. A check has its `length` and its `name`
    now (`4eb5415`, a commit of its own).
- Found and fixed in the tests and the tools:
  - the `in` checks, which a host object's `Has` sees, were tested by one Go test against sequences copied by hand
    from a probe outside the repository (a root with empty children, with and without one test). The oracle records
    them itself now, 50 calls on Proxies, and each package's `TestHostReads` runs them (`c5c46b1`). The ports ask what
    the originals ask, in their order, in all 50;
  - the oracle recorded a mistake in a case as an outcome when a scripted function made it inside a check call of a
    `convert` case, where it fails for every other mistake (the Go twin panics there, so the two could not agree).
    It fails now; the recording did not change (`a4fd8cb`);
  - a mutation that drops the visitor's EXIT lets the tree that holds itself be walked down to `MaxDepth`, and each
    recorded call describes all its ancestors: about twenty million values, several GB (two entries of the mutation
    tool do that, and the scan's watchdog saw the machine's free memory fall under 6 GB). `internal/unistspec` stops
    a case that describes more than 250,000 values (`0aae0a3`);
  - what the mechanical mutations showed, with tests now: the `this` of a check called without one; any property of
    a typed array that is no index read as its first element; the element after a `[]byte`'s last; a `[]byte` that
    does not hold what `indexOf` looks for; a nil typed array; the order of the operands' conversions; and that a
    value with `CallThis` but no `JSTypeOf` is no function (jsop.Call's own check, which looked redundant, is what
    keeps the walk from calling it) (`4315b59`);
  - the mutation tool's header said that the check of no test is never called. It is, when the visitor stands where
    the test would; it takes no arguments, so the change it was said of is equivalent all the same. The tool gained 23
    mutations and 4 equivalent changes, among them two that only the host objects' logs catch.
- Found and fixed in the docs: README's rows and the ledger's still had the counts from before the logged objects
  (1,327 cases, 809 and 802 walks, 20 cases of `convert` with 176 calls), where this section had the new ones; the
  package comments said that a value with a `CallThis` method is a function, where it also needs a `JSTypeOf` that
  says so; limits that were not stated (lone surrogates in a string of children; a host object's `valueOf` and
  `toString`, which the ports do not read; that objects reach a conversion through the naming of a visit as well as
  through a `length`, which the limit said was the only way; a number passed on in its Go type); ROADMAP's status
  line kept the date of the batch's first day.
- The design decisions were judged:
  - the values of npmgo's model, not Go types for nodes: kept. The originals take any value, and what they do with
    one that is no node is their behaviour (the TypeErrors, array-likes, strings as children, changes during the
    walk); 220,000 generated cases live on that.
  - optional arguments as Go variadics: kept. A missing argument is undefined in JavaScript, and the originals look at
    the types of their arguments, never at how many there are.
  - `ThisCaller` for a function that needs `this`: kept, as preact's. What makes such a value a function is its
    `JSTypeOf`, now said.
  - `Check` as a struct behind a pointer: kept. It gives a check an identity (`Convert(nil) == Convert(Undefined{})`),
    typed calls for Go callers, and now the properties of the original's function.
  - jsop as new code beside internal/js: kept for this batch, since a change to internal/js or jsvalue needs every
    port's tests and mutation checks run again. Its price shows: jsop now carries three things that belong to the
    shared code (the join that ends on an array that holds itself, the string of a `[]byte`, the map of inherited
    properties made before goroutines read it), and jsvalue's strict equality still takes closures of one literal for
    one function. They are listed for HANDOFF.md. (All four are fixed in the shared code: the map on 2026-11-30, the
    others by the shared-code fixes of 2026-12-06.)
  - `MaxDepth` 25,000 for `Convert` and 6,300 for the walk: kept. The walk's memory is the square of its depth (0.32
    GB at 6,300, about 5 GB at 25,000), and 6,300 is just above what Node's main thread walks (6,270), so that Go
    walks every tree that it walks.
  - a `[]byte` as a Uint8Array: kept, as micromark's ports have it, and made true of its string.
- Judged unavoidable: the limits above. A Date as a children's `length` is the one that generated cases still show
  (123 of 60,000); modelling a Date's time value would narrow that limit without ending it, since an object's own
  `valueOf` and a Date's string would stay out, so it is left as it is, for the owner to decide. `gofmt`, `go vet`
  and the whole suite pass with and without the `npmgo_development` tag; the five packages of the batch also pass
  under `-race` and as 32-bit binaries.
- Not checked: the oracle under another Node than v25.9.0 or on another system than win32-x64 (the recording says
  that nothing in it depends on the machine); the depths a worker thread reaches; walks of thousands of levels beyond
  `TestMaxDepth`, the recorded chain of 2,001 nodes and the trees that hold themselves (for the machine's memory: the
  generated trees are 15 deep at most).
- After the push (2026-11-30): internal/js makes the values of the twelve inherited properties when it starts
  (`e0104ef`), the fix that the race above left for HANDOFF.md, so that every port that reads through it can read them
  from several goroutines; its `TestBuiltinsMadeAtStart` fails on the old code every time, and its
  `TestBuiltinsInParallel` under `-race`. jsop's `init`, which made them for these ports, is gone: jsop's
  `TestParallelReads` and unist-util-is's `TestConcurrent` pass under `-race` without it, and fail with internal/js's
  old code. The five files now hold 337 statements (the 340 above counted the `init`'s three); one is still unreached,
  `typeFactory`'s. The mutation tool has two entries for the fix (143 now): the values made when first read, as before,
  and a new function for each read; internal/js's own tests catch both without `-race`.
  - Pre-push review of this fix (Fable 5.2, 2026-11-30): `f6f2a3b..2474e7b` read whole, with internal/js,
    internal/jsop and the callers of `js.Get`. It found no defect in the fix. A program of one goroutine sees what it
    saw before, the same value at each read of a name, for objects and errors alike; the twelve values are now made
    whether or not a program reads one.
  - Who can reach the map: 42 of the module's 79 packages reach internal/js, through their build (31) or through
    their tests alone (11), the same 42 with the `npmgo_development` tag; 30 of them have tests. 13 call `js.Get` or
    what wraps it (`js.Assign`, `jsop.Get`, `jsop.IndexOf`) outside their tests. With internal/js instrumented
    (`-coverpkg`), the tests of four packages read such a value, in both builds: internal/js's own (of objects and of
    errors), and jsop's, unist-util-is's and preact/jsx-runtime's (of objects). micromark and dequal cannot reach the
    map: micromark's four calls of `js.Get` read the key `null`, and dequal calls `js.Same` and reads the table of
    names only. `e0104ef`'s message counts micromark among the readers, and HANDOFF.md micromark and dequal: the ports
    that could race were preact's entry points and the unist ports.
  - The tests against the code before, put back by `go test -overlay`, each run a new process of a test binary built
    once: `TestBuiltinsMadeAtStart` fails 40 runs of 40, with `-race` and without. `TestBuiltinsInParallel` fails 60
    of 60 under `-race` by itself and 40 of 40 among its package's tests (data races on the map's read and write in
    `builtin()`, reached through objects and through errors; in 12 of the 60 one name also had two functions), and 73
    of 200 without `-race` (the runtime's "concurrent map" fatal error), which is why the first test is there. jsop's
    `TestParallelReads` and unist-util-is's `TestConcurrent` each fail 40 of 40 under `-race` with the old internal/js
    and without jsop's `init` (86 and 53 of 100 without `-race`), and pass 30 of 30 with the `init`, as at `f6f2a3b`.
    On the new code the four pass every run: 40, 40, 30 and 30 under `-race`, by themselves, among their packages'
    tests, shuffled, and on 1, 2, 4 and 16 CPUs.
  - The order in which packages start, probed with files added by `-overlay`: an initializer of internal/js that
    calls `Get`, in a file that sorts before js.go, reads the one function, since Go orders it after the map; one that
    reaches `Get` through an interface, which Go's ordering does not follow, reads undefined before the fix and after
    it (the table of names is not made yet either). A package that imports internal/js starts after it. The exported
    table of names, which nothing in the module changes: a name deleted at run time reads undefined as before; a name
    added reads as null (a nil `*Builtin`), where the code before made a function for it.
  - Other state of the shared code: a scan of the 569 package-level variables of the module's packages (their test
    files left out), of the 928 places where one is written, has its address taken, has a method called on it or is
    passed on, and of the 427 writes of a receiver's field, the same in both builds. In internal/js, jsop, jsvalue,
    jsnum, jsloop, jspromise, modstate and nodeutil no other package-level state is written after the start without a
    lock, a `sync.Map` or a `sync.Pool`; nor in the ports, but for preact's packages, whose state is the original's
    module state and whose limit says so. A probe under `-race`, 16 goroutines on values of their own, 5 runs in each
    build: micromark over 6 documents with 2 sets of options, decode-named-character-reference and four of
    micromark-util's string packages (decode-string, encode, normalize-identifier, sanitize-uri), jsvalue's case
    mapping, symbol registry and JSON, jsnum, nodeutil's inspect and format, jsop's and internal/js's operators and
    reads on 13 values, dequal and dequal/lite on 15, and the three unist ports with 8 kinds of test. No race, and
    every goroutine has the same results; with the old internal/js the probe reports this race and no other.
  - The numbers: Object.prototype has twelve own properties in Node v25.9.0, those of the table. The five files hold
    337 statements with one unreached (jsop.go 173, is.go 72, visitparents.go 72, visit.go 19, color.go 1), and 340 at
    `f6f2a3b` (jsop.go 176), counted in a copy of that commit: with Go 1.27.4, `go test -cover` counted jsop.go as it
    is on disk, not the file that `-overlay` put in its place. The mutation tool has 143 entries and 10 equivalent
    changes: it catches 143 of 143 and the 10 survive.
  - Found and fixed (`802f44e` and `c698947`; comments and a test's messages, nothing that a caller can observe): the
    comment of `ObjectPrototypeNames` says that nothing may change it after the start; those of `builtins` and
    `errorProp` say what the model gives where JavaScript differs (below); and `TestBuiltinsInParallel` reported a
    second function for a name as `read toString as &js.Builtin{Name:"toString"}`, which reads as the right answer:
    it now says that the function is another one than goroutine 0 read, and reports a nil `*Builtin` where it
    dereferenced it.
  - Judged. The values made by a package-level initializer, not behind a lock or a `sync.Once`: kept. A read takes no
    lock, an importer cannot see the map half made, and `TestBuiltinsMadeAtStart` holds the code to it without
    `-race`. jsop's `init` removed: right, it did nothing else. The two mutation entries, and the fifth element that
    names their packages: kept; both fail internal/js's tests in every run (the count at the start, and the identity
    of the values). The table of names left exported and without a lock: kept, with the comment; five packages read
    it and none writes it.
  - For HANDOFF.md: its item on this race is done, and its list of the readers is to be corrected (above). Seen and
    left, as limits of the model and not of this fix: an error reads an object's values, where JavaScript gives it
    Error.prototype's `toString`, its own `constructor` and, as `__proto__`, its own prototype; and an object's
    `__proto__` reads as a function, where JavaScript's is Object.prototype (`typeof` gives "object"). The model has
    had both since the preact port; `TestBuiltinsInParallel` (one function for objects and errors) and jsop's
    `TestParallelReads` (`typeof` gives "function" for all twelve) hold it to them.
  - Verified on `c698947`: `gofmt`; `go vet` and the whole suite with and without the tag (57 packages with tests, 22
    without); the whole suite under `-race -p 1` in both builds, the 37 packages that do not reach internal/js
    included (jsvalue, jsnum, jsloop, jspromise and nodeutil, with their own tests, are among them); the 42 packages
    as 32-bit binaries in both builds; and the mutation tool. preact's tool, which has five entries on internal/js,
    caught 187 of 187 on `802f44e`, and those five again here.
  - Not checked: another system than win32-x64 and another Go than 1.27.4; what the scan cannot see (a write through
    a local copy of a pointer or through a pointer that a function returns, and the state of single objects, which
    the probe and the tests under `-race` cover only as far as they go); the mutation tools of the other batches but
    preact's (none of them changes internal/js); oracles, fuzzing and mechanical mutation scans (nothing under
    `parity/` changes, and nothing that one goroutine can observe); preact from several goroutines, which its limits
    exclude.

## mdast utilities (`pkgs/mdast-util-from-markdown`, `pkgs/mdast-util-to-string`, `pkgs/unist-util-stringify-position`)
mdast-util-from-markdown turns markdown into an mdast syntax tree with micromark, and is what remark and the
`mdast-util-*` extensions build on; it needs mdast-util-to-string (the text content of a node) and
unist-util-stringify-position (the position of a node, a position or a point, in its errors). The three are ES
modules only, loaded by name from a node_modules layout. mdast-util-from-markdown has a `development` export condition
(dev/, which asserts with devlop and reads micromark-util-symbol's tables) beside its default one; the other two have
one build. Their other dependencies, @types/mdast 4.0.4 and @types/unist 3.0.3, are types only.

- **unist-util-stringify-position 4.0.0**: `StringifyPosition(value)`, "ls:cs-le:ce" for a node (a value with a
  `position` or a `type`, by the `in` operator) or a position (`start` or `end`), "l:c" for a point (`line` or
  `column`), "" for anything else; a line or column that is not a number, or is 0 or NaN, is 1, any other number is
  written as JavaScript writes it. It takes any value of npmgo's model, as the unist ports do, and makes the `in`
  checks and reads the original makes, in its order.
- **mdast-util-to-string 4.0.0**: `ToString(value, options...)` returns `any`: a node's `value` is returned as it is
  (a number stays a number), but `""` for HTML when `includeHtml` is false; then a truthy `alt` when `includeImageAlt`
  is true; then the node's `children`, or the array itself, as a list, whose length is read again before each element
  and whose results are joined as `Array.prototype.join` joins them (null and undefined as ""; an array that holds
  itself as "" where it meets itself, by internal/jsop's string of an array). The options count only as booleans,
  read twice when they are one (the original's `typeof settings.x === 'boolean' ? settings.x : true`), so a getter
  can give a non-boolean the second time, and that value is used. `MaxDepth` (25,000) bounds the nesting, and
  `MaxLength` (2^27, the most elements V8's array of the results holds) a list's elements.
- **mdast-util-from-markdown 2.0.3**: `FromMarkdown(value, *Options)` and `FromMarkdownBytes(value, encoding,
  *Options)` return the tree, an `*Object` of the model whose nodes have the original's keys in its order, numbers as
  float64 and null as nil. `Options` is micromark's `ParseOptions` (syntax extensions) and `MdastExtensions`, each an
  `*Extension` or an `Extensions` list (configured in order at any depth, as the original's arrays; `MaxDepth` bounds
  the nesting). An `Extension` has `CanContainEols`, `Enter` and `Exit` (`Handles`, a map of token types to `Handle`
  funcs; a nil Handle is the original's own property whose value is undefined) and `Transforms` (a `Transform` returns
  the new tree, or nil for the same). A handle gets a `CompileContext`: a copy for each event, as the original's
  `this` is a new object, with the event's tokenizer's `SliceSerialize`; its `Stack` (an `*Array` of any values),
  `TokenStack`, `Data` (an `*Object`, open to the extensions' keys) and `Config` are the compiler's own, behind
  pointers, and a nil field is undefined. `Enter`, `Exit`, `Buffer` and `Resume` are methods, as the original's work
  on their `this`; `Resume` returns `any` (mdast-util-to-string's result). The error handler of a token still open at
  the end gets the compiler's own context, whose `SliceSerialize` throws "this.sliceSerialize is not a function", and
  nil for the left token. Where the original throws, the port panics with the same error: an `*Error` with its
  message for a token closed by another or not open, V8's `*TypeError` for what an extension's values make the
  strict-mode code throw, and the development build's `*AssertionError`.
- **micromark-util-types**: `Token.Spread`, a `*bool`, is from-markdown's `_spread`, which its index.d.ts declares on
  micromark-util-types' Token (Go has no augmentation). nil is undefined: a list node made from a token the compiler
  never prepared has an undefined `spread`, as in the original. micromark does not use the field.
- **internal/mdastspec** (new): the batch's case language, run in Go (the twin of `parity/oracle_mdast.cjs`'s value
  language: values built and described, host objects that log every `in` check and read, the cases' syntax
  extensions); the scripted mdast extensions are interpreted by from-markdown's parity test.

Verification: `parity/oracle_mdast.cjs` checks that each of the 29 packages in its list is at its version and resolves
from the root to the build it should; runs itself under the default and the development conditions (child processes
without `NODE_OPTIONS` and `DEBUG`, stopped after five minutes), fails unless the two agree on everything but the
syntax configurations and the scripted cases, and records `parity/mdast/expected.json` from `parity/mdast/cases.json`
(which `tools/gen_mdast_cases.cjs` writes). Recorded: the JSON of the tree of each of the 786 documents of micromark's
corpus (npmgo's own, not the CommonMark spec's), the hash of the tree of each of its 2,000 random documents (and of the
documents, which the Go test takes from micromark's recording), 12 byte strings in encodings (UTF-8 by default and by
label, BOMs, invalid UTF-8, an unknown label), and 18 syntax configurations over 213 documents: constructs turned off,
a text construct at % written for these cases (alone and with attention off), a flow construct at $ whose token ends
after its last child (the root's end is the second-to-last event's; micromark's development build rejects the
construct, "expected last token to be open", and the recording has both builds' results for its 9 documents, 8 of
which differ), a flow construct at ^ that gives a container's token and a blank line together (`^^`: what
prepareList reads, which micromark's own constructs never put side by side), a flow construct at @ that gives blank
lines' tokens side by side (`@@` after an item's marker: the second one shows that prepareList forgets the marker at a
blank line, which no other construct shows), and 37 lists without extensions (blank
lines between, in, after and at the start of items, nested lists, block quotes, lazy and indented lines, every kind of
line ending). 182 scripted cases give mdast extensions
whose handles, error handlers and transforms run ops on the context and the tree and log what they see (the token and
its text, the stack, the token stack, the data, resumed values): handles replaced, added and undefined, line ending
types, nested and null extensions, transforms returning every kind of value, tokens left open, closed by another (of
another type, and of the same type) or by nothing, error handlers at the end and on exit, the stack and the token
stack changed by hand, nodes and values of every kind (primitives entered, children that are no array or whose
length is an object, values that are no string, resumed values that are host objects or have a replace function,
symbols of 128 and more code units in V8's messages), the copy of the context and the defaults called with what a
handle changed in it (no stack, no token stack, no data), the config changed
during the compile, the data set by hand, syntax extensions with mdast handles, and the 37 lists again with every
line ending's token and the stack logged (prepareList retypes line endings and puts an item's exit before its trailing
ones, which the tree does not show); 22 of them differ between the builds, by the development build's assertions.
The oracle fails on a mistake in a case (a script, an op, a spec or a name that is not of the case language), as the
Go twin does: it does not record one as an outcome.
73 cases of `stringifyPosition` and 84 of `toString` give values of every kind, and host objects (Proxies in Node,
internal/js's Haser and Getter in Go) that log every `in` check and read, 46 and 46 in all; the two that hold
themselves record only V8's RangeError. Each package's parity test
runs its cases, under both builds for from-markdown. Go API tests, for what the cases cannot build: the package
doc's example, bytes, nil and empty options and extensions, `MaxDepth` exactly (and a list of extensions that holds
itself), an extension written in Go, the context copies, the error handler at the end, the default errors and a
handle's panic passing through, `Spread`, nil functions (a transform, a tokenizer's context without
`SliceSerialize`), resolvers that take an event's context or a list's enter away, an assertion of the development
build, Go number types and slices, a host object with `Set` and `Delete` as a node, nil pointers as nodes and as
children, a Go slice as children, a nil token wherever the compiler reads one, the compiler on events made by hand (a
hole, an event without a token, a single event, an event taken away while it runs), the arguments a resumed value's
replace function gets, `MaxLength` with a small bound passed to the serializer (the count, the message, the read of
the element past it), and parallel calls (`-race`). Outside the repository, the 652 examples of the
CommonMark specification (CC-BY-SA-4.0, never committed) give the same trees in Go as in Node under both builds.
`tools/mutate_mdast.cjs` applies 207 mutations under both builds (208 until the shared-code fixes of 2026-12-06 made one
equivalent), and all are caught; it also applies the 11 changes
its header calls equivalent and requires that each survives. Its first run found the gaps the lists, the constructs
at $ and ^ and three scripted cases close (12 mutations survived it), and one of its mutations made a loop of toString
endless for a NaN length, which grew a test binary to 22 GB before it was killed (the mutation is another now).

### Known limits
- Depth. `ToString` panics with V8's RangeError at 25,000 levels of nesting (`MaxDepth`, as dequal's): on Node's main
  thread V8 runs out of stack at 3,126 to 10,411 levels, by what it has compiled of the recursion (probe in the design
  notes), and a worker thread goes deeper. Between those depths Go returns where Node throws; a value that holds itself
  throws in both (the cases compare only the error). The same goes for a list of extensions nested in 25,000 lists.
  The open question of dequal's MaxDepth, in HANDOFF.md, covers these bounds too.
- Length. `ToString` panics with V8's RangeError "Invalid array length" for a list of more than 134,217,728 elements
  (`MaxLength`, 2^27): the original keeps what it serializes of a list in an array until it joins it, and Node v25.9.0
  returns for an array-like of that length and throws for one of one more (found by bisection through the oracle, on
  win32-x64, for elements without text; a list whose results are all numbers, which V8 keeps in an array of another
  kind, was not measured). The port checks the bound once it has read and serialized the element past it, as the
  original's assignment throws once its right side is evaluated, and keeps no empty string among its results, so that
  such a list takes time (about eight seconds here, two in Node) and no memory. The joined string has no bound here,
  where V8 throws "Invalid string length" past 2^29 - 24 code units.
- The context's `Enter`, `Exit`, `Buffer` and `Resume` are methods. The original's default handles call enter, exit
  and buffer directly, whatever a handle has assigned to its `this` (probed through the oracle); they call
  `this.resume()` (fourteen of them) and, the handle of a code fence, `this.buffer()`: a handle that assigns another
  function to those two before it calls a default handle changes what that handle does in JavaScript, and cannot in
  Go. The context's other fields are the original's, copy and all.
- The model's limits (see the unist section): no prototypes, getters only on host objects, objects converted to
  primitives by their string form (a host object that the compiler's `+=` or `length - 1`, or toString's join,
  converts is not read, where JavaScript reads its `valueOf` and `toString` and throws; a function's source text is
  Go's). An assignment to a property of an array, a function or bytes does nothing here, where JavaScript creates the
  property: such a value entered as a node gets no position, so its exit throws V8's TypeError for the undefined
  position (the development build's assertion), where JavaScript goes on. A Go slice as a node's children cannot
  grow, so a node pushed onto it is lost (use an `*Array`).
- `Handles` is a Go map, and an entry for the type `__proto__` is a handle like any other. In JavaScript no assignment
  gives the configuration's handles a property of that name: `Object.assign` and `config.enter[type] = f` reach
  Object.prototype's setter, which makes the function the prototype of the handles and adds no property, and a later
  handle named `length`, `name`, `caller` or `arguments` cannot be assigned (`Object.assign` throws a TypeError;
  probed in Node without the packages). So a token of that type, which a syntax extension can make, is never handled
  there: that is from reading the original, since the oracle's constructs make no such token.
- Events that only a resolver can make. For an event whose kind is neither `enter` nor `exit` the port throws the
  TypeError of a configuration without such handles, where JavaScript reads `config[kind]` (its `transforms` or
  `canContainEols`, or what every object inherits under that name). A token's start and end are structs: a list item
  whose exit the compiler never placed (a list whose events are unbalanced) keeps the zero point as its end, where the
  original leaves it undefined (both are written 1:1 in an error). From reading the original.
- Bytes are UTF-8 only, as micromark's port decodes them (see the micromark section): another label that Node knows
  (UTF-16, the legacy encodings) panics with the RangeError that Node has for a label it does not know.
- micromark-util-symbol's tables are read at run time in both builds, as npmgo's micromark ports read them (the
  original's default build has the values inlined): a program that changes them changes both builds here.
- Strings are Go strings: the text of a token is micromark's `SliceSerialize`, which gives U+FFFD for a lone surrogate.
- Concurrency: each call builds its own tree and context, so separate calls can run in parallel; a tree that another
  goroutine changes is a data race, as in any Go program.

### Review notes
- Pre-push review (Fable 5.2, 2026-11-30) against a fresh extraction of 33 tarballs (the 29 of the oracle's list,
  unist-util-stringify-position 3.0.3, @types/mdast 4.0.4 and 3.0.15, @types/unist 3.0.3), each downloaded into its own
  empty directory and extracted into another; their SHA-512 are the npm registry's integrity values, and the three
  LICENSE files are the tarballs' byte for byte. unist-util-stringify-position 3.0.3's `index.js` is 4.0.0's and its
  `lib/index.js` differs in JSDoc alone (the order of two typedefs and of a parameter's types); both versions of
  @types/mdast have `index.d.ts` and an empty `main`. mdast-util-from-markdown's two builds were compared token by
  token (comments, quotes and semicolons apart): 70 differences, which are the import of devlop with its 67
  assertions, the import of micromark-util-symbol with the constants it names (inlined in the default build), and
  parentheses. Read line by line against the originals: the four Go files of the ports, `Token.Spread`, the oracle,
  `internal/mdastspec`, the generator, the tests and the mutation tool. Before any change the generator reproduced the
  cases and the oracle, re-run with Node v25.9.0 on that extraction, reproduced the recording byte for byte (also with
  `NODE_OPTIONS=--conditions=development`, `DEBUG`, `FORCE_COLOR`, `NO_COLOR`, `TZ`, `NODE_ENV`, `NODE_DEBUG` and a
  Turkish locale set, from another directory, with a relative root), and the mutation tool caught 168 of 168 with its
  4 equivalent changes surviving. Every number of README, of this section and of the oracle's header was derived again
  from the cases and the recording, and was right; so were the 116 cases and the 12 survivors that the commit messages
  give. After the last change the generator and the oracle reproduce the new files, and the mutation tool catches 208
  of 208 with the 10 equivalent changes surviving.
- Checked outside the recordings, against the originals in Node. The cases were made in the case language by a
  generator kept outside the repository, recorded by the repository's oracle and replayed by a test file given to `go
  test -overlay`, under both builds; no length was past a thousand, and no script could call itself (Go does not
  survive the overflow that Node reports). Everything was run on the code as it was, and again with other seeds on the
  final code (the figures below are the final run's, 326,052 comparisons in each build that the limits do not touch):
  - every event the compiler sees, after prepareList: handles on all 109 token types that log each token's type,
    points and spread, over 6,673 documents (21 of the review's, the 652 examples of the CommonMark specification,
    6,000 random ones under random syntax configurations, the constructs at %, $, ^ and @ among them): 307,796 events
    in the default build and 300,858 in the development one (micromark's rejects the construct at $ in 127 documents),
    none different; and 1,521 documents with every token's text sliced, plain and with tabs expanded;
  - trees: the 652 examples under 24 syntax configurations and 20,000 random documents under 40 (35,648 trees), and
    30,000 documents built around labels, identifiers and titles in the characters whose case mapping is special,
    code that is trimmed, list numbers, headings and hard breaks: none different. Of 476 byte strings, the 32 in the 16
    encodings that Node decodes and the port does not differ (micromark's stated limit);
  - `stringifyPosition` and `toString`: 20,000 generated values each, with 50,897 and 34,113 logged `in` checks and
    reads of host objects whose values change from one read to the next: none different. With a host object or a
    function where a value is converted to a string (20,000 more of each), 110 differ: 75 by the host object that
    JavaScript reads and the port does not, 35 by a function's source text, the two stated limits;
  - scripted extensions: 60,000 random cases (one to three scripted handles at token types with and without a default
    handle, before or after the default where another type has the same one, with error handlers, transforms, nested
    extensions; 46,040 throw in the default build, 46,758 in the development one), and a sweep of 150,711 cases, 634
    op templates (every op, with values of every kind, and every default handle called with the token and with the
    open one) at each of 174 points (a token type's enter or exit) in up to two documents: none different. With what
    the limits exclude (arrays, functions and bytes as nodes, host objects in the tree), 30,000 random cases:
    30 differ in the default build and 17 in the development one. Each such case was run again with the excluded
    values replaced by plain ones, and then agreed, so the limits are what made them differ;
  - by hand, through the oracle: which of the context's functions the default handles read from `this`; what the
    oracle did with a mistake in a case; an array, a function and bytes entered and exited; and without it (no package
    loaded): how V8 writes a symbol in its messages by the length of its description, V8's longest string, and the
    design notes' probe of strict-mode messages, which gave its facts again. The probe of depths, which loads
    mdast-util-to-string directly, gave 3,515, 3,126 and 10,411 again, and 4,687 where the notes have 5,948 (nine
    runs);
  - the greatest list: by bisection through the oracle, `toString` returns for an array-like of 134,217,728 elements
    and throws for one of 134,217,729, in about two seconds; the port, checked once at full scale outside the suite,
    returns and panics at the same two lengths (and at 1e21 and Infinity) in eight seconds and 19 MB;
  - the claim that only the cases' constructs can tell some changes of prepareList: with each of the two mutations
    that the construct at ^ catches applied (by `-overlay`), the events of 20,668 documents parsed with micromark's own
    constructs were the same as Node's, in both builds, and those of documents with the construct were not;
  - the statements no test reached, by a coverage profile of the three packages under both builds: 20 blocks (21
    statements) at the start that neither build reached (an assignment to, and a delete on, a host object; nil
    pointers; a Go slice as children; a children's length that is an object; a nil token; holes among the events; a
    closer with no token stack). Each is reached now: 605 statements, of which the default build leaves 42 (the
    assertions) and the development build 4 (which an assertion precedes there);
  - mechanical mutations of the three Go files in a clone outside the repository (each comparison, `&&` and `||`,
    boolean, small constant and negation changed alone, but for the loops' own lines): 191 changes at the start, of
    which 175 failed a test, 1 did not build and 15 passed: 7 that no input can tell from the original, 1 that only
    tokens nested improperly in a blank line's token could tell (the message of `560a909` counts it among the first),
    1 that only a construct no case had could tell, and 6 that no test asked. On the final code, 195 changes: 186
    fail a test, 1 does not build, and the 8 that pass are 7 of the equivalent changes that the mutation tool
    applies and the one that only improperly nested tokens could tell.
- Three defects were found in the ports and fixed, each with cases or Go tests that fail on the code before, and with
  mutations:
  - `toString` read a list for as long as its length said. An array-like or a host object whose length is Infinity,
    or 1e21, was read until memory ran out, which Go does not survive, where V8 throws RangeError "Invalid array
    length" once the array of the results is full. It has V8's bound now, `MaxLength`, and keeps no empty string
    among the results (`5876ab4`, `8330d68`);
  - the compiler's `data.replace(...)` of a resumed value that is no string was not read, so a host object did not
    see the read that a Proxy sees (`44b1b51`); and a value with a replace function of its own, which JavaScript
    calls, threw "data.replace is not a function", a limit this section stated: the function is called now, on the
    value, with a regular expression of the original's source and "" (`c22736d`, `4d7b73f`);
  - V8 shortens a symbol whose description is longer than 128 UTF-16 code units in its messages (the first 56,
    "...<omitted>...", the last 56). The compiler's "Cannot create property" and the development build's "Cannot use
    'in' operator" wrote it whole (`511c2ca`). internal/js's `Describe`, which the unist ports and preact read
    through, still did then; it shortens it since the shared-code fixes of 2026-12-06.
- Found and fixed in the oracle, the tests and the tools:
  - the oracle recorded a mistake in a case (an unknown op, spec, script, extension key or name) as an outcome,
    `["Error", "unknown op ..."]`, where the Go twin fails. It fails now; the recording did not change (`520ff45`);
  - the gaps above: twelve scripted cases and five Go tests (`560a909`), and two checks of the port that changed
    nothing, which the scan showed (`caeb3b8`);
  - a third change of prepareList that only a construct can tell (the marker forgotten at a blank line): the cases
    have a flow construct at @ for it, as they have the one at ^ for the other two (`c59bd4d`);
  - the mutation tool: 40 more mutations and 6 more equivalent changes with their reasons; one of the new entries did
    not apply when it was committed and was corrected (`8cde87f`).
- Found and fixed in the docs (`30d1964`, `075ffa0`): the limit of the context's methods named `this.enter`, which no
  default handle reads (only `this.resume()` and one `this.buffer()` are); the comment of `MaxDepth` in
  mdast-util-to-string was off by one against its code and test, and its fourth figure was the 5,948 above; limits
  that were not stated (what follows from an array, a function or bytes entered as a node; a handle keyed
  `__proto__`; events that only a resolver can make; bytes in another encoding).
- The design decisions were judged:
  - the values of npmgo's model for the two small packages, and `any` as toString's result: kept. The originals take
    any value, the compiler depends on a node's value coming back as it is, and 80,000 generated values live on it.
  - the typed API of mdast-util-from-markdown over the model's nodes: kept. It was read against what the extensions
    to be ported do (mdast-util-gfm's five, math, directive, frontmatter, mdx-jsx): `enter` and `exit` with error
    handlers, `buffer` and `resume`, `data` of any values, the stack, `config.enter.x.call(this, token)`, transforms,
    line ending types and `sliceSerialize` are all there. `Resume` returns `any`, which follows from toString; a
    transform returns a tree or nil, where JavaScript takes any truthy value as the new tree.
  - the context as a struct copied for each event, with nil fields as undefined and the four functions as methods:
    kept; what a method cannot do is now said exactly.
  - `Token.Spread` as a `*bool` in micromark-util-types: kept. nil is told from false by a list node made from a
    token the compiler never prepared (a case and a mutation hold the port to it); the field is one pointer in a
    struct micromark does not read it from, and only list and list item tokens point anywhere. The extensions to come
    declare more such fields (gfm-table's `_align`): whether each becomes a field, as here, is the owner's call.
  - `MaxDepth` 25,000 for toString and for nested lists of extensions: kept, as dequal's. `MaxLength` is V8's own
    figure, so there Go and Node part at no length.
  - the cases' syntax extensions that give what micromark's own constructs never give: right. They are the only way
    to hold the port to lines of prepareList that the original has, and the review found that a third change needed
    one too.
- Judged unavoidable, or left: the limits above. Two asymmetries of the harness are left as they are, since each
  shows as a failing test, not as agreement: the oracle accepts ops that the Go twin fails on by design (an assignment
  to a host object, an op that needs `this` in a transform, `setThis` of another field, a symbol without description),
  and a `call` of a name that every object inherits finds Object.prototype's function in the oracle and nothing in
  Go. A number in a commit message is wrong and was not changed: the message of `94492fc` says that the re-run caught
  27 of the 29 mutations the first run left, which left 19 (12 that survived and 7 that did not build). The design
  notes, outside the repository, had 16 configurations over 199 documents, 11 survivors and the 5,948 above; they were
  corrected before the push.
- Verified on `075ffa0`, the last commit before these notes: `gofmt`; `go vet` and the whole suite with and without
  the `npmgo_development` tag (60 packages with tests, 23 without); `go test -race -p 1` under both builds on the 26
  packages that are the batch's or whose build or tests reach micromark-util-types under either tag (19 with tests);
  the batch's five packages (the three ports, internal/mdastspec and micromark-util-types) as 32-bit binaries under
  both builds; and the mutation tool on a clean tree.
- Checked after the review, before the push: V8's greatest array, probed without the packages by filling an array
  from index 0 as `all` fills its results, is 2^27 elements whether they are strings, small integers or doubles, so
  `MaxLength` holds for a list whose results are numbers too.
- Not checked: the oracle under another Node than v25.9.0 or on another system than win32-x64; the depths and the
  greatest list on a worker thread; a document of more than 2^29 code units; the mutation tools of the other batches
  (nothing they mutate changed). From reading the original, not run: what the compiler does with events that only a
  resolver can make, and with a token of the type `__proto__`. Nothing in the suite holds `ToString` to passing
  `MaxLength` itself to the serializer (a bound one less would pass): that was checked once at full scale.

## mdast-util-to-markdown (`pkgs/mdast-util-to-markdown`, with `pkgs/zwitch`, `pkgs/longest-streak`, `pkgs/mdast-util-phrasing`)
mdast-util-to-markdown turns an mdast syntax tree into markdown: it is remark-stringify's serializer, and the
`mdast-util-*` extensions (GFM, math, directives, MDX, frontmatter) add their handlers, joins and unsafe patterns to it.
It needs three packages not yet ported: zwitch (handles a value by the value of one of its properties), longest-streak
(the longest streak of a substring) and mdast-util-phrasing (whether a node is phrasing content); its other
dependencies (mdast-util-to-string, micromark-util-classify-character, micromark-util-decode-string, unist-util-visit)
are ported, and @types/mdast 4.0.4 and @types/unist 3.0.3 are types only. The four are ES modules (zwitch and
longest-streak with `main`), with one build each; of their dependencies, micromark-util-classify-character and
micromark-util-decode-string have a development build, which answers as their default one.

- **zwitch 2.0.4**: `Zwitch[H](key, *Options[H]) *Switch[H]`, generic over the handlers' type. A `*Switch` is the
  original's function `one(value, ...parameters)`: `Call`, `CallThis` (with `this`), `CallJS` and `JSTypeOf` make it a
  function of npmgo's model, `Get` gives its length (1), name ("one") and properties, and `Handlers`, `Invalid` and
  `Unknown` are fields it reads at each call. A call makes the original's checks: the value's truth and
  hasOwnProperty of the key (an object's own keys, a string's and an array's indices and length, a Uint8Array's indices,
  a function's length and name, and a host object's answer through `HasOwnProperty`, the interface `OwnPropertyHaser`),
  `String()` of the key's value (a symbol is "Symbol(...)"), hasOwnProperty of the handlers (a Go map), and
  `fn.call(this, value, ...parameters)` through internal/jsop's `Call` ("fn.call is not a function" for a truthy value
  that is no function); a falsy handler is the original's undefined, and nothing is called.
- **longest-streak 3.1.0**: `LongestStreak(value, substring any) float64` counts in UTF-16 code units; `String(value)`
  and the substring's `"" + substring` (indexOf's conversion, before the check, so that a symbol substring throws its
  TypeError before "Expected substring"). An empty substring is found at the same index for ever: the original never
  returns, and neither does the port.
- **mdast-util-phrasing 4.1.0**: `Phrasing`, unist-util-is's `Convert` of the original's 16 types, made when the
  package starts (a `*Check`).
- **mdast-util-to-markdown 2.1.2**: `ToMarkdown(tree any, options *Options) any` and `DefaultHandlers` (the original's
  `defaultHandlers`; break and hardBreak are one `*Handler`). The tree is made of values of npmgo's model, and the port
  makes the property reads, `in` checks and own-property checks of them that the original makes, in its order.
  - `Options` has the original's 17 named options as `any` fields: nil is an absent key, and any other value
    (`Undefined{}` and typed nils, which are null, among them) is present, so that it replaces an extension's value as
    the original's key does; each is checked when it is used, with the original's errors, and V8's TypeError or
    RangeError where the engine throws (a symbol made a string, a count `repeat` cannot repeat). `Extensions
    []*Options` (configured first, in order, at any depth), `Handlers`, `Join []Join` and `Unsafe []*Unsafe`.
  - `Handle func(node, parent any, state *State, info *Info) any`: a handler returns any value, which the serializer
    reads as the original reads it (html returns a node's value as it is). `Handler{Handle, Peek}` is the original's
    function with its `peek`; in `Handlers` a nil `*Handler` is an own property whose value is undefined, and a
    `*Handler` with a nil `Handle` is an object that is no function. `Join` returns any value (a number of blank lines,
    true or 1, false, or anything that lets the next join decide); `Map` gets the line as any value (indentLines slices
    a value that is no string by its own slice).
  - `Unsafe`: `Character`, `AtBreak`, `Before` and `After` (any: nil is an absent key, which `safe` asks about with
    `in`; otherwise their truth decides the expression), `InConstruct` and `NotInConstruct` (a name, a list, or nil),
    and `Compiled`, a Go regexp (the original's `_compiled`).
  - `State` has the original's fields. Its functions are fields: the default handlers call them through the state, so a
    handler can replace one for the handlers after it, and each is read where the original reads it (in
    `state.indentLines(state.containerFlow(...))` and `state.safe(state.associationId(node))`, before the inner call,
    so that a function that the inner call replaces is not the one called; a nil one panics with V8's TypeError at the
    call); containerPhrasing, containerFlow and safe, which use `this` in the original, are closures over the state
    that ToMarkdown makes. `Stack` and `IndexStack` are references to their slices, as the original's arrays are;
    `Handle` is the zwitch (`*zwitch.Switch[*Handler]`), whose `Handlers` containerPhrasing reads for peeks;
    `BulletCurrent` and `BulletLastUsed` are strings ("" for undefined); `AttentionEncodeSurroundingInfo` is a pointer.
    `Info`, `SafeConfig`, `TrackFields` and `Tracker` follow the original's declarations (strings and ints).
  - Regular expressions: the package's own are Go regexps with JavaScript's meaning, which every atom of them, ASCII,
    keeps on UTF-8 (the autolink's `/^[a-z][a-z+.-]+:/i` is written without the i flag: JavaScript's i without u folds
    no U+017F or U+212A, where Go's `(?i)` does; escapeBackslashes' lookahead is a loop). compilePattern makes the
    original's source and compiles it with Go's regexp: the default patterns' sources mean the same in RE2, and a
    caller's `Before` and `After` are RE2 syntax (a source RE2 rejects panics with a `*SyntaxError`). The original's
    exec loops are searches from the expression's lastIndex, made on the text from there on.
  - Strings: the original works in UTF-16 code units and cuts astral characters in two (emphasis and strong encode the
    first or last unit of what they hold; containerPhrasing keeps the last unit of each child and peeks at the first of
    the next) and then classifies and encodes those units by their own value. The port keeps such a lone surrogate,
    while it works, as its generalized UTF-8 (three bytes, ED A0..BF xx), which its string functions read as one unit;
    another byte that is not part of valid UTF-8 is U+FFFD, one unit, as jsvalue.Len16 reads it. ToMarkdown's result
    has U+FFFD for each lone surrogate, and halves of a pair side by side are the character.
  - `MaxDepth` (25,000) bounds the nested calls of containerFlow and containerPhrasing and of extensions in extensions.
- **internal/tomarkdownspec** (new): the batch's case language, run in Go (the twin of
  `parity/oracle_mdast_to_markdown.cjs`'s: values built and described, host objects that log every `in` check,
  own-property check and read); the scripted handlers, peeks, joins and maps are run by mdast-util-to-markdown's parity
  test.

Verification: `parity/oracle_mdast_to_markdown.cjs` checks that each of the 36 packages in its list is at its version
and resolves from the root to the build it should, and that each of the batch's four packages imports its dependencies
from the root; runs itself under the default and the development conditions (child processes without `NODE_OPTIONS` and
`DEBUG`, stopped after ten minutes), fails unless the two agree, and records `parity/mdast-to-markdown/expected.json`
from `parity/mdast-to-markdown/cases.json` (which `tools/gen_mdast_to_markdown_cases.cjs` writes). Recorded: the export
names of the four modules; the markdown of micromark's 786 corpus documents (npmgo's own, not the CommonMark spec's;
each tree made by the original mdast-util-from-markdown, and in Go by its port) under 5 option sets, one recorded as its
JSON text and four as hashes, and the hash of the markdown of its 2,000 random documents under 2 option sets; 2,228
cases of toMarkdown, 600 of them seeded random trees: every node type with typical values, what safe escapes where, the
characters around and inside emphasis and strong (encodeInfo's grid), inline code, code, headings, lists (bullets,
markers, nesting, rules, starts), joins, html after a line ending, breaks where line endings cannot be, odd values in
every field the handlers read, every option with valid and invalid values, extensions, handlers from callers (replaced,
added, undefined, peeks, objects that are no function, results of every kind), 196 cases with scripted handlers, peeks,
join and map functions, in 55 of which a script calls the state's functions or changes the state and logs what it sees
(containerPhrasing, containerFlow, safe, enter, indentLines, associationId, handle, the default handlers and peeks,
trackers, compiled patterns, options and state fields changed by hand, the state's functions and the zwitch's handlers
taken away), join functions returning every kind of value, unsafe patterns from callers (a negated class beside half
an astral character among them), 32 cases with host objects that log every `in` check, own-property check and read,
and 5 trees that hold themselves (only V8's RangeError is compared); 16 zwitch cases (114 calls and 4 changes of the
switch's properties, each handler call with its `this` and arguments), 47 of longestStreak and 45 of phrasing. Each
record is written as its JSON text, as `parity/oracle_mdast.cjs` writes each tree: markdown that a case makes can be a
whole example of the CommonMark specification. Decoded, five strings in the records are such examples, of one to seven
characters, which the serializer makes of trivial trees (an empty list item, an empty block quote, empty fenced code,
two inline codes); no longer example is in any file (an uncommitted check). The oracle fails on a mistake in a case, as
the Go twin does. After each case it sets back what the original keeps between calls, the lastIndex of the default
patterns' expressions and of indentLines' own, and records the cases after which one was not 0 (one of each). Each
package's parity test runs its cases (mdast-util-to-markdown's under both builds); the cases compare which lone
surrogate a string holds, which JSON's decoder alone would make U+FFFD of. Go API tests, for what the cases cannot
build: the package doc's example, the port's loops by themselves, with values that a wrong loop still leaves (the line
endings that indentLines finds in turn, the slice that inline code builds each value with, inline code's replacement
of a line ending before a break, exec from a lastIndex, beside half an astral character and from inside one), results
that are no string, option presence, the shared `DefaultHandlers` (to a copy of which a call adds a caller's
handlers), `Handler` as a function of the model, the state's functions replaced, read before the arguments of their
call (an associationId that replaces safe, a handler that replaces indentLines), set to nil and returning nil, peeks
without handlers and the name V8 gives a Map, a Set, an ArrayBuffer, a DataView and an error as a type, `MaxDepth`
exactly (containers, flow containers alone, extensions, side by side), patterns RE2 rejects, compiled by the caller,
kept, compiled by inline code and compiled when the package starts, a nil pattern that a caller's CompilePattern takes,
a search past the end of a shortened value, the decode function and the `this` of an identifier's replace, values with
methods of their own (an inline code value's charCodeAt, a result's charCodeAt with a null length), trackers'
defaults, `repeat`'s bound and the typed array it names, what is not modelled, Go values in trees, zwitch's `this` and
own-property checks, and parallel calls that share options whose patterns are not compiled yet (`-race`); two calls
that never return (longestStreak with "", a pattern whose character is "") run in child processes. Outside the
repository, the 652 examples of the CommonMark specification (CC-BY-SA-4.0, never committed) were round-tripped
(fromMarkdown, then toMarkdown under the default options and under one set that changes every option) by the originals
and by the ports, under both builds: the same markdown for all 1,304. `tools/mutate_mdast_to_markdown.cjs` applies 452
mutations, each under the default build and, if its tests pass there, under the development one. Each makes a test
fail under the default build already (a run of every mutation by overlay showed the failed test) but one,
"compilePattern: the character not escaped", with which the default patterns do not compile and the package panics
when it starts, before any test runs. It also applies the 10 changes its header calls equivalent, under both builds,
and requires that each survives. Its first run, of 412 mutations, left 59 unexpected: 42 survived (7 are equivalent,
now listed with their reasons; one showed a redundant check, toNumber's own for a BigInt, which jsvalue.ToNumber makes,
now removed; 23 cases, 2 zwitch cases and API tests catch the other 34), 15 did not build (their changes keep the code
compiling now), and 2 of the changes it claimed equivalent were caught (they are mutations now). A third claim was
false too, as a second look at the claims found: the "[" of toString's peek is the after that the handler of the child
before it gets (a mutation now, with a case). A run of the new and changed ones found two tests that could not see
their mutation (fixed). That round also found that the port read two of the state's functions after the arguments of
their call, a peek's reads in another order than the original's, and V8's message for a type it cannot look up naming
an object otherwise than the port did (all fixed, with cases and tests). A watchdog that ends a test binary past 4 GB
runs beside the tool. Before the review the tool counted every run that ended with an error as caught. Of the 427
mutations at `b038d79`, run again under a verdict that asks for a failed test, ten had none: the tests' timeout ended
five (one check of an expression that matches the empty string at the end of an inline code's value, which each of the
five made inline code's loop find for ever), the watchdog two (indentLines finding the first line ending of its value
again and again; `repeat` without its bound, whose test built strings of 512 MB and passed 4 GB in some runs only), a
stack overflow two (the default handlers shared, so that a handler that calls the default one of its type called
itself; the depth of nested extensions not counted, where the test went on to an extension that holds itself), and one
stops the package when it starts (above). The review's own test of inline code's loop then made an eleventh: a slice
from the start, which a test of results had failed until then, makes inline code's value twice as long at each turn,
and the watchdog ended it in the first full run under the new verdicts. Each fails a test within seconds now, but the
one that stops the package, and the tool takes a run that its timeout ends, or that ends with neither a failed test nor
a panic, for unexpected (see the review notes).

### Known limits
- Regular expressions of callers. An unsafe pattern's `Before` and `After` are Go regexp syntax (RE2), joined into one
  expression as the original joins its sources: where RE2 and JavaScript differ (`\s`, `.`, lookarounds,
  backreferences, Unicode case folding, a negated class or `.` against half of a surrogate pair, which RE2 matches as a
  whole character), the port follows RE2, and a source RE2 rejects panics with a `*SyntaxError` whose message is not
  V8's. A lone surrogate, the half of an astral character that the serializer keeps as the before or peeks as the
  after of a text, is given to the expression as U+FFFD: one character, which a negated class, a dot, `\S`, `\W` or
  `\D` matches as JavaScript's matches the surrogate (an expression that names U+FFFD itself matches it too). The
  original's exec loops search from the expression's lastIndex: the port searches the text from there on, so `^`, `\b`
  and `\B` of a caller's expression do not see what is before that point (no default pattern has them); a lastIndex
  between the two halves of an astral character, which inline code's search has after it made a CR LF one space,
  searches from after the character, where the original searches from its second half (no expression that
  compilePattern makes for a pattern at a break, the only ones inline code searches with, starts there). `Compiled` is
  a Go regexp, used as the original uses its global expression: it has no lastIndex and no flags. The package's own
  expressions are exact (their atoms are ASCII). The unsafe patterns of the to-markdown extensions in Postiz's tree, as
  their published sources give them (mdast-util-gfm-strikethrough 2.0.0, -task-list-item 2.0.0, -autolink-literal
  2.0.1, -table 2.0.0 and -footnote 2.1.0, mdast-util-math 3.0.0, mdast-util-mdx-jsx 3.2.0 and -mdx-expression 2.0.1;
  mdast-util-mdxjs-esm 2.0.1 has none), are sources that RE2 takes and that mean the same in it: ASCII classes and
  escapes, none negated; math's `after` that is there and undefined is `After: Undefined{}`. mdast-util-directive and
  mdast-util-frontmatter are not in that tree (the review notes say what was read of them).
- State the original keeps between calls. The original caches each pattern's expression on the pattern, and the default
  patterns are shared by every call of a process: a call that throws in the middle of an exec loop (inline code whose
  value is an array with a line ending, a pattern with a present but empty before) leaves that expression's lastIndex
  where the loop stopped, and later calls search from there. The port's searches start at 0 in each loop (shared state
  would race between goroutines); the oracle sets the default patterns' lastIndex back to 0 after each case and records
  the case after which it was not (one). indentLines' module-level expression keeps its lastIndex between calls: the
  port keeps it per call of ToMarkdown, so that a map function that calls indentLines again sees what the original sees
  (two cases record it), and a ToMarkdown inside a map function does not share it; a map function that throws leaves
  it in the middle of a value for the calls after it, in the original only (the oracle sets it back after each case
  too, and records the case after which it was not 0: one, and the case after that one indents a value that a search
  from there would give as one line). The default patterns are compiled
  when the package starts, where the original compiles each when it is first used (a handler that reads a default
  pattern's `_compiled` before then sees undefined); DefaultHandlers is one map for every call, as the original's module
  object is, which a program must not change while another goroutine serializes.
- Strings. A Go string cannot hold a lone surrogate: ToMarkdown's result has U+FFFD for each one the original's holds.
  The default handlers make one where they put a character reference in the place of one unit of an astral character:
  beside or at the edge of an emphasis or strong, where the original encodes a character so that the markers still
  open and close (after an emoji, an emphasis that starts with a strong, with punctuation or with a space; with the
  underscore markers, one that starts with a letter too). The original's result is damaged there itself, a lone half
  beside a reference to the other half. Written as UTF-8 (Node's Buffer, TextEncoder and file writes, or
  `toWellFormed`) it is the port's result byte for byte; `JSON.stringify` writes the half as an escape, and a
  JavaScript program that reads the string's units sees it. A plain document gets there with every default, for one
  with an emoji, or a letter outside the first plane, right before or after text that three asterisks make both
  strong and emphasized. The parser takes half a character for a letter and opens the run; the serializer finds the
  inner marker, punctuation, at the edge of the emphasis and encodes the half outside it.
  While it works the port holds one as its generalized UTF-8, and the strings a Go handler gets (an Info's Before and
  After, what ContainerPhrasing returns) can hold those three bytes, which Go's own string functions read as invalid
  UTF-8. A tree's strings are read as jsvalue reads them (a byte that is not part of valid UTF-8 is U+FFFD), but for
  the generalized UTF-8 of a surrogate, which the port reads as that surrogate; such a byte is written as U+FFFD where
  the port cuts the string (safe cuts each text), and kept where nothing cuts it.
- Types the original's TypeScript declares. The options' keys that the original does not name, which it copies into
  `state.options` for handlers, have no field (an extension's handler takes its settings from where it is made, as the
  original's extensions do). A nil element of `Extensions` is null (the original's undefined gives "of undefined" in the
  message). `Info`, `SafeConfig`, `TrackFields` and `Tracker` hold strings and ints, and `BulletCurrent` and
  `BulletLastUsed` strings: a handler cannot put other values there, and an undefined config's `after`, which the
  original joins to a value as "undefined", is "" (which escapes the same); an `Info` has no `encode`, which the
  original's text handler would pass on to safe from an info that a handler made with one. `Unsafe` and `Join` are
  slices: a nil one is an empty list, where the original's undefined throws at its length. `Handle`, `Join` and `Map`
  are Go funcs: a handler has no other property than its peek, and a `Map` gets its line as `any` (the original gives
  it what the value's own slice gave). The state's bound functions are closures over the state ToMarkdown made: called
  on a copy of the state, they work on the original one, where JavaScript's work on their this. A handler of a zwitch
  that is nil is undefined: null, which is as falsy but an object to typeof, is not told from it.
- Not modelled (panics with an `*Error` that says so): a handler's result that has a split function of its own that
  returns something (one that returns undefined or null is modelled), and a peek's result whose own charAt gives no
  string. The decode function that an identifier's own replace gets is the original's for string arguments; for a
  reference that is no string it reads its charCodeAt and throws V8's TypeError.
- The model's limits (see the unist section): no prototypes (a node whose type is inherited is no node, and a handler
  keyed `__proto__` is a handler like any other, where JavaScript's Object.assign makes it the handlers' prototype);
  getters only on host objects; objects converted to primitives by their string form (a host object that the original
  makes a string, as the invalid handler's message does, is not read, where JavaScript reads its valueOf and toString
  and throws; a function's source text is Go's); a typed array other than a `[]byte` (the cases' Uint8Array), such as
  jsvalue's `*TypedArray`, has its length and elements only, and its methods (`some`, `slice`) read as undefined, where
  the original calls TypedArray.prototype's. zwitch asks a value for a key of its own: the model's functions have their
  length and their name (read as "" where the model has none), not the prototype that a JavaScript function declared
  with `function` has (a Go func is as an arrow function there); an error has no stack or message of its own and a
  RegExp no lastIndex; and half of an astral character read by an index key of a string is U+FFFD. A handler that
  empties the index stack of a running container: the original then assigns to the element "-1" of the array, a
  property, which `list` reads back; nothing is done here.
  The peek of a type that is a name every object inherits follows the original as probed (Object.prototype's function
  called with an undefined this: toString's "[" is the after the handler of the child before it gets, and the node
  then throws "Cannot handle unknown node"). V8's message for a type it cannot look up in undefined handlers names the
  type as V8 does without side effects (probe7, probe8, and a V8-only run of 35 kinds of value in the review):
  "#<Object>" for a plain object, "#<Map>", "#<Set>", "#<ArrayBuffer>" and "#<DataView>" for those, an error's string,
  a symbol with a description longer than 128 units shortened to its first and last 56, "[object Object]" for a host
  object (V8's name of a Proxy over an object without a prototype, which the cases' host objects are), no name for an
  array, a typed array, a Date, a RegExp or a plain object with a toString or constructor of its own, and a function's
  source text, which is the model's here; a constructor of its own that is a named function, which V8 writes
  "#<Name>", cannot be made (the model's functions have no names). The count that `repeat`'s RangeError names is the
  value as it was given (a string as it is, an array "[object Array]", a typed array by its kind); an object with a
  valueOf of its own, which V8 names "#<Object>" there, is no count in the model.
- Depth. ToMarkdown panics with V8's RangeError at `MaxDepth`, 25,000 nested containers (or extensions). Node runs out
  of stack far sooner, at a depth that depends on the kind of node and on what V8 has compiled, and that moves within a
  process and from one process to the next: in the probes of the design notes and of the review, Node v25.9.0 ran out
  of stack at depths from 782 (lists in list items) up and serialized chains of up to 2,712 (roots), and 2,500 nested
  block quotes serialized in one process where 2,000 did not in another. Between Node's depth and `MaxDepth`, Go
  returns the markdown where Node throws, and a document gets there: the original parser read 4,000 block quote
  markers in a row, and 2,000 list markers, into trees that the original serializer then did not write, and the ports
  read and wrote them. A tree that holds itself throws in both (the cases compare only the error). The open question
  of dequal's MaxDepth, in HANDOFF.md, covers this bound too.
- Calls that never return. As in the original, `LongestStreak` with an empty substring, and an unsafe pattern whose
  expression matches the empty string (a character "" and nothing else), never return.
- Go callers: a nil `*State` or `*Info` given to a default handler is a Go nil dereference, where JavaScript throws a
  TypeError at the first read of it (but for a nil info of a handler that does not read it).
- Concurrency: each call has its own state, so separate trees can be serialized in parallel (the default patterns and
  handlers are only read); a tree, or an option, that another goroutine changes is a data race, as in any Go program.
  The one thing of its options that a call writes is the expression that a pattern keeps (`Compiled`), the first time
  it needs it: that is done under a lock of the package's, so that calls on several goroutines can share one set of
  options, an extension's patterns among them; a program that reads or writes `Compiled` itself while calls run is not
  guarded.

### Review notes
- Pre-push review (Fable 5.2, 2026-12-03 and 2026-12-07; Opus 5.5 carried it on in between, on 2026-12-06, and its
  part is marked "Opus:") against a fresh extraction of 38 tarballs (the 36 of the oracle's list, @types/mdast 4.0.4
  and @types/unist 3.0.3), each downloaded into its own empty directory and extracted into another; their SHA-512 are
  the npm registry's integrity values, the four LICENSE files are the tarballs' byte for byte, and the two @types
  packages have `index.d.ts` and an empty `main`. Read line by line against the originals: the eight Go files of the
  ports, the oracle, `internal/tomarkdownspec`, the generator, the tests and the mutation tool; the 40 default unsafe
  patterns, the 20 default handlers and the 11 messages of the 10 option checks were compared one for one, and the Go
  types with `lib/types.d.ts` (the 17 named options and the four lists, the 18 fields of the state, the 27 construct
  names). Before any change the generator reproduced the cases and the oracle, re-run with Node v25.9.0 on that
  extraction, reproduced the recording byte for byte (also with `NODE_OPTIONS=--conditions=development`, `DEBUG`,
  `FORCE_COLOR`, `NO_COLOR`, `TZ`, `NODE_ENV`, `NODE_DEBUG` and a Turkish locale set, from another directory, and with
  a relative root). What `b1b6e21` says of Postiz's lockfile was checked against the lockfile at `c0fee9e` alone: 3,972
  packages (every package of the ranking among them), core 2.11.0 once with api 1.9.0 and once with api 1.9.1, which
  the @sentry packages bring; its importers are the apps that `ea2ba5d` names. LICENSING.md's paragraph agrees with the
  files (the copyright lines, the translated files' headers, `strings.go` and `internal/tomarkdownspec` written for
  the project).
- Checked outside the recording, against the originals in Node. The cases were made in the case language by
  generators kept outside the repository, recorded by the repository's oracle and replayed by a test file given to
  `go test -overlay`, which compares each record strictly (which lone surrogate a string holds, too). On the final
  code, under both builds, 394,490 cases (25,590 throw) and 69,216 documents give 1 difference, a stated limit (a
  caller's negated classes on both sides of an astral character):
  - 63,000 random trees with odd values in every field, options, scripted handlers, peeks, joins and maps, astral
    characters and callers' unsafe patterns; 15,000 with host objects; 20,000 misshapen trees (children that are no
    arrays or no nodes, odd and inherited types); 4,680 changes of the state by a handler (65 changes at 3 placements
    in each of 24 nodes); 60 cases written by hand for what the reading asked;
  - sweeps of every short sequence of tokens, and random longer ones: 202,510 cases over inline code, texts, code,
    attention and the nodes' fields;
  - the unsafe patterns of the extensions (see below): 20,000 random cases, and 69,240 that cut texts into adjacent
    nodes at every position;
  - documents round-tripped through mdast-util-from-markdown, each result compared as its exact JSON text: 8,000
    random ones and, locally only, the 652 examples of the CommonMark specification, under 8 option sets.
  The options that take "*" get it explicitly in 61,162 of those cases and in 5 of the 8 option sets (the committed
  cases leave it to the default, to keep a string that equals an example out of the recording). The harness is
  sensitive: on the code as it was (`b038d79`) the sweep of inline code gives 39 differences and the extensions'
  sweep 39. Beside that corpus: 6,000 cases of callers' expressions that RE2 reads otherwise (negated classes, `.`,
  `\S`, `\W`, `\D`) give 1 difference, the stated limit of `\s` (U+00A0); zwitch (12,000 cases with 66,057 calls),
  longestStreak (40,000) and phrasing (12,000) give none (a first run of zwitch had 40 in 6,000 cases, all from two
  shapes that the value model cannot hold: an object given a property named `__proto__`, and a handler that is
  null). Without the packages: how V8 names 35 kinds of value in its messages, which the design notes had left to a
  reading of V8, and how Node writes a lone surrogate as UTF-8.
- Six defects were found in the ports and fixed, each with cases or Go tests that fail on the code before, and with
  mutations:
  - exec's indices (`6c06bec`). A search that starts between the two halves of an astral character was counted from
    the wrong unit: with the default patterns, the inline code "a", CR LF, "#", U+1F600, LF, "#b" kept a line ending
    and lost the character. And a lone surrogate was given to Go's regexp as three invalid bytes: with a caller's
    negated class before the character (mdast-util-directive 3.0.0's `[^:]` before a colon) the wrong character was
    escaped, and with a `before` of `.` safe never returned;
  - the count that `repeat`'s RangeError names is the value as it was given, not its number (`1bd04c8`);
  - V8's names for a Map, a Set, an ArrayBuffer, a DataView and an error where it cannot read a property of
    undefined, and its shortening of a symbol longer than 128 units, there and in the message of `in` (`96a9c15`);
  - a nil pattern that a caller's CompilePattern takes was a Go nil dereference in inline code, and is V8's TypeError
    now (`be1d96f`);
  - zwitch read a function's name as undefined, where JavaScript has "" (`222eb48`);
  - a data race: compilePattern wrote the expression of a caller's pattern without a lock, so calls on several
    goroutines that shared one set of options raced. TestConcurrent shows it under `-race` (`57b8e61`).
- Found and fixed in the oracle and the tests:
  - the parity test compared every lone surrogate as U+FFFD, so a port that wrote U+FFFD too early passed. It
    compares which surrogate now, in the 23 cases whose records hold one (`7549659`);
  - the oracle did not set back the expression that indentLines keeps between calls. It does, and records the case
    after which it was not at 0, with two cases (`dc78fad`).
- The mutation tool. At `b038d79` it reported 427 of 427 caught, counting every run that ended with an error, and six
  of those runs were known to have ended with no failed test (five by the tests' timeout, one by the watchdog). Run
  again at `b038d79` by overlay, on a copy of that tree, under a verdict that asks for a failed test, ten of the 427
  have none: those six (the five hang at one check, of an expression that matches the empty string at the end of an
  inline code's value, which inline code's loop then finds for ever; the sixth is indentLines finding the first line
  ending of its value again and again); two that a stack overflow ends (the default handlers shared, so that a
  handler that calls the default one of its type calls itself; the depth of nested extensions not counted, where
  TestMaxDepth went on to an extension that holds itself); `repeat` without its bound, whose test built strings of
  512 MB, which the watchdog ended in this run and in an earlier one of the review's, but not in the tool's full run
  at `b038d79`; and one that stops the package when it starts.
  - `d1d58ae` and `57b8e61`: TestEolExec, TestInlineCodeLoop and TestExec check the loops by themselves, with values
    that a wrong loop still leaves, before the tests that it would not leave; TestRepeat and TestMaxDepth stop at
    their first failed check. The tool takes a run that its timeout ends, or that ends with neither a failed test nor
    a panic, for unexpected; its output buffer is 64 MB; and `MUTATE_CHECK` says how many changes apply, where it said
    that all were caught.
  - Opus: the first full run under those verdicts, at `2893e16`, left 2 of 452 unexpected: the stack overflow of the
    shared defaults, which the review had not found, and a slice from the start, which `d1d58ae`'s test of inline
    code's loop had turned from a failed test of results into a value twice as long at each turn (the watchdog ended
    it). `0bd46b9` gives TestDefaultHandlers a check that a call adds a caller's handlers to a copy of the defaults,
    and puts TestSliceOf before the loop's test. Fable read both against the original (its `{...handlers}` and
    `Object.assign`, and inline code's two slices), ran the check's tree through the oracle (the original gives the
    same result, and the call after it has the default handlers again), and saw each of the two mutations fail its
    test within seconds.
  - Opus: the full run at `2c2494e`: 452 of 452 caught, the 10 claimed equivalents survive, 0 unexpected, no timeout
    and no watchdog kill; and a run of every mutation with no test, which showed the one that stops the package when
    it starts (`fa84aa2`).
  - Fable, at `fa84aa2`: every mutation by overlay with the tests of the four packages under the default build: 451
    have a failed test, that one has its panic, and the 10 claimed equivalents pass.
  - The 10 claimed equivalents hold against the original by reading, and each, applied by overlay, replays the corpus
    above with no other difference than the stated one.
- The docs. The numbers of the porter's commit messages and mutation logs were recounted, and are right. Three in
  README and in this section were wrong at `b038d79`: 31 cases with host objects (32), zwitch's "114 calls" (110
  calls and 4 changes of the switch's properties), and "191 scripted cases whose handlers call the state's functions"
  (191 cases had scripts, and in 50 of them a script called or changed the state). `2893e16` brought the Known limits
  up to date with what the review found. Opus: `2c2494e` gave the verification paragraph (from Fable's draft), the
  ledger and README the counts of HEAD, and `fa84aa2` corrected a sentence of it. Fable read both on 2026-12-07 and
  recounted every number from the files: right, but for the count of the mutations that no test had caught (above),
  which `b567850` corrects. `bae34f3` words three limits to what was checked (the extensions' patterns, strings and
  depth), and `e022ca6` does the same for MaxDepth's comment, whose depths were the ends of two bisections of the
  design notes' probe, not bounds.
- The unsafe patterns of the extensions. The review's generators hold the patterns of the to-markdown extensions
  (GFM's five, math, MDX's two, directive, frontmatter) as Fable wrote them from memory, and `2893e16` said of all of
  them that they mean the same in RE2, which nothing had checked against a source. Checked since, field for field,
  against the published sources: equal for mdast-util-gfm-strikethrough 2.0.0, -task-list-item 2.0.0,
  -autolink-literal 2.0.1, -table 2.0.0 and -footnote 2.1.0, mdast-util-math 3.0.0, mdast-util-mdx-jsx 3.2.0 and
  -mdx-expression 2.0.1, the versions of Postiz's lockfile (Opus: with the tarballs of Postiz's local store; Fable:
  with tarballs from the registry, whose SHA-512 are the registry's values and the lockfile's); mdast-util-mdxjs-esm
  2.0.1 and mdast-util-gfm 3.1.0 have none. mdast-util-directive and mdast-util-frontmatter are not in that lockfile.
  Read from the registry's tarballs all the same: frontmatter 2.0.1 computes its patterns from each matter's fence,
  which gives the generators' two for its yaml and toml presets; directive 3.0.0 and 3.1.0 have the generators' four,
  and 3.1.1 and 3.2.1 have others, with fields that this version of the original does not read (`unicode`,
  `afterNode`) and a source with `\s` (3.2.0 and 3.2.1 depend on mdast-util-to-markdown ^2.2.0; the registry's latest
  is 2.2.6, and the port is of 2.1.2, the lockfile's).
- The design decisions were judged:
  - the package's own expressions as Go regexps with JavaScript's meaning: kept. Their atoms are ASCII; they have no
    `.`, `\s`, `\w` or `\b`, and a negated class only where a whole value is tested; the one `i` flag (the protocol
    of an autolink) is written out as classes, since Go's would fold U+017F and U+212A in. Of the 40 default patterns
    16 have a before or an after, none negated. The two defects of `6c06bec` were in exec's offsets, not in an
    expression;
  - a caller's `Before` and `After` in RE2 syntax: kept, as OpenTelemetry's `UrlMatches` takes a Go regexp. The
    differences are stated, and no pattern of the extensions in Postiz's tree meets one;
  - exec loops that search the rest of the text from a lastIndex that each loop keeps: kept. What is lost is `^`,
    `\b` and `\B` at the start of a search, which no default pattern and none of those extensions has. The original
    leaves a lastIndex behind only when a loop's body throws (an inline code's value that is no string, a caller's
    pattern without its group, a caller's map function), and sharing it would race between goroutines;
  - lone surrogates held as generalized UTF-8 while the port works, and U+FFFD in the result: kept. Nothing else lets
    the port classify and encode half a character as the original does, and a result with the three bytes would be
    invalid UTF-8 to every Go caller;
  - `MaxDepth` 25,000: kept, as dequal's; the open question in HANDOFF.md covers it;
  - the API, shaped as the original's and typed where its TypeScript declares a shape, with zwitch's `Switch` generic
    over its handlers: kept for Phase 1. Everything that the extensions of Postiz's tree use of the state is exported
    (read in their sources: containerPhrasing, containerFlow, createTracker, enter, associationId, indentLines, safe,
    compilePattern, unsafe, handle, indexStack, stack, bulletLastUsed, and the default handlers of list items and
    inline code). Two gaps are left for when they are ported: mdast-util-math's inline math runs its own exec loop
    over `state.compilePattern(pattern)`, and the port's exec and UTF-16 helpers are unexported; a `Map` gets its line
    as `any`;
  - what is not modelled (a result with a split of its own that returns something, a peek's result whose charAt
    gives no string): kept. Each panics with an error that says so, and needs a value with methods of its own where
    mdast has a string.
- Does a limit hide a difference that a real caller meets with the default handlers and patterns? Two can be met,
  and their limits say where:
  - a lone surrogate in the original's result, which is U+FFFD in the port's. A plain document gives one with every
    default: an emoji, or a letter outside the first plane, right before or after an emphasis that begins or ends
    with a strong, or a strong with an emphasis, as three asterisks around a word make them (8 such documents; the
    port holds the half that the original holds in each). The round trips of random documents had not met it: none
    of the 43,260 under the asterisk markers gave one, and 4 of the 25,956 under an underscore marker did. A tree
    that the original parser does not make gives one too, such as an emoji before a strong that starts with
    punctuation, which a program that converts HTML can build (11 such trees). Written as UTF-8 the two results are
    the same bytes; a JavaScript program that reads units, or writes JSON, sees the half. The original has changed
    there since: the registry's latest, 2.2.6, takes and encodes these characters by code point (read in its
    `lib/util/character.js` and `container-phrasing.js`, not run);
  - a tree nested deeper than V8's stack allows, which Node cannot serialize and the port can: four kilobytes of
    block quote or list markers parse to one. Of 22 such documents the 11 that Node serialized are the same in Go,
    and the port returned the markdown of the 11 at which Node threw.
  The other limits need what such a caller does not give: a value that is no string where mdast has one (which is
  what leaves a lastIndex behind), a caller's own expression, map function or handler, a host object, or a value
  with no JavaScript counterpart (a byte that is not UTF-8).
- Left as they are. The message of `2c2494e` counts the slice among the mutations that no test had caught until the
  review, as its paragraph did. compilePattern takes the package's lock for each pattern of each text, about 40 a
  text: if a profile ever shows goroutines waiting there, the default patterns, which nothing writes once the package
  has started, could be read without it. How to record the recording's five short strings that are whole examples of
  the specification (below) is the owner's to decide.
- Spec text. Over the 36 commits from 2701c2c to `b567850`: spec_history.py finds no example, and history_scan.py no
  problem in 14,661 added lines. In the two JSON files spec_deep.py finds none in the cases and, in the recording,
  the five short whole strings that the section names above (examples 130, 239, 284, 330 and 332, which the
  serializer makes of trivial trees). Opus: the same for the two files at each of the 12 commits that changed them.
- Verified on `e022ca6`, the last commit that changes a Go file (those after it change this file alone): `gofmt`;
  `go vet` and the whole suite with and without the `npmgo_development` tag (64 packages with tests, 24 without);
  `go test -race -p 1` under both builds on the batch's four packages and `internal/tomarkdownspec`; those five as
  32-bit binaries under both builds, built, vetted and tested; the generator and the oracle reproduce the cases and
  the recording byte for byte; the mutation tool's 462 changes apply, and it catches the 54 mutations whose names
  begin as those of `tomarkdown.go`'s 51 do, the one equivalent among them surviving. Opus: the same gate on
  `2c2494e`, and the generator and the oracle on both extractions.
- Not checked: the date of `c0fee9e`, which the lockfile does not hold; the oracle under another Node than v25.9.0 or
  on another system than win32-x64; the depths on a worker thread; the later versions of the original (2.1.3 to
  2.2.6), but for the two files of 2.2.6 named above. The mutation tool was not run in full after `e022ca6`, which
  changes a comment: its last full run is Opus's at `2c2494e`, read in its log, and Fable's run of every mutation at
  `fa84aa2` was by overlay, under the default build.

## Shared-code fixes (`internal/jsvalue`, `internal/js`, `internal/jsop`; 2026-12-06)
The reviews of micromark's dependencies, of the unist utilities and of the mdast batch found five differences from
JavaScript in the shared code that every port stands on. Each was left for later, because a change there needs every
port's tests and mutation checks run again. All five are fixed, each against V8 (Node v25.9.0; the probe is in the
design notes of the fixes). A review of the fixes on 2026-12-07 found a sixth difference, the number of a function,
and made the changes that are marked as the review's below:

The commits named in this section are as rebased onto `90b7e13` on 2026-12-07. The runs below it were made at the same
commits before the rebase, on `fa84aa2`; between the two bases only docs and one comment in `tomarkdown.go` changed, and
the tests, `check_tools.cjs` and the to-markdown tool were run again after the rebase.

- **One identity** (`jsvalue.Identical`, `39aeb6e`). jsvalue's `ObjectIs` sits behind `===`, `Object.is`,
  `SameValueZero`, and an `*Array`'s `indexOf` and `includes`. It compared Go funcs by their code, so the closures of
  one func literal were one function. A JavaScript function expression gives a function of its own each time it is
  evaluated. internal/js's `Same` and jsvalue's Map and Set keys already compared the function object.
  - A Go struct value that `==` cannot compare (it holds a slice, a map or a func) behaved differently by where that
    part was:
    - in an interface field, it made `Same` and `ObjectIs` panic with Go's "comparing uncomparable type".
      unist-util-visit reached this through `indexOf`;
    - in a field of its own type, it was never the same, not even as itself;
    - as a Map or Set key, each such value was a key of its own, never found again.
  - Now there is one comparison, and the three use it:
    - pointers, maps and channels by their address;
    - slices by their first element's address and their length;
    - funcs by their function object;
    - a value that `==` can compare as `==` does;
    - anything else part by part, by the same rules.

    A struct value that holds a slice is therefore the same as itself, and as a copy of it, as a comparable struct
    value's copy already was.
  - The review (`b767f77`) found three more things in the comparison part by part:
    - a func reached through an interface field that is not exported was compared by its code, so two struct values
      that held two closures of one func literal there were the same. Its closure is read now, wherever the func is;
    - a struct or array value that holds a NaN was not the same as itself, since Go's `==` tells a NaN from itself.
      A NaN in such a value is now the same as a NaN in the other. `+0` and `-0` stay the same there, as `==` has them;
    - a blank field was compared, which `==` does not compare. It is no part of the value now.
- **The join of an array that holds itself** (`2389327`). jsvalue's join had no check for an array it is joining
  already, so `ToString`, `String`, `ToNumber` and `Join` of an array that holds itself never returned: a Go stack
  overflow, which a program does not survive.
  - V8 keeps a stack of the arrays it is joining. It gives "" for an array met again while that array is being joined,
    and joins again one met after its join has ended:
    - `[1, a, 2]` with `a` itself gives "1,,2";
    - `[b, b]` gives "1,1";
    - two arrays that hold each other give "" each;
    - `a.join('-')` of `[1, a]` gives "1-".
  - `ToString` now keeps that stack. The new `JoinArray(v, sep)` knows the array it joins; `Join(items, sep)` does not,
    so an item that is that very array is joined once more before the check meets it.
  - The review made two changes. The stack holds each array by pointer, which keeps it alive while it is joined
    (`3bfe8a0`). And OpenTelemetry's `extract`, which joined a tracestate header array from its items, calls
    `JoinArray` (`5b7b04b`): a header that holds itself between two members was joined once more than V8 joins it,
    and the member after it could be left out of the trace state for want of room.
- **The string of a `[]byte`** (`2389327`). A `[]byte` is a Uint8Array to the ports, but its string was
  "[object Object]".
  - Its string is now its bytes joined with commas ("1,2,255"), also as an element of an array.
  - Its number follows from that string: 5 for one byte of 5, 0 for none, NaN for more.
  - internal/jsop's own join, which had both of these fixes, is now jsvalue's.
  - micromark's compiler still makes a `*TypedArray` of bytes before it converts them (`typedArray`). That is redundant
    now, and kept, since its mutations name it.
- **A long symbol in V8's TypeErrors** (`dfd4a52`). V8 writes a symbol whose description is longer than 128 UTF-16 code
  units as its first 56 and its last 56 units, with "...<omitted>..." between them. It does this in the `in`
  operator's TypeError and in "Cannot create property".
  - internal/js's `Describe` wrote such a symbol whole, so `js.Has`'s message differed from Node's. It shortens it now.
  - mdast-util-from-markdown's `describe` and internal/mdastspec's `messageString` call it, where each made the cut
    itself before.
  - mdast-util-to-markdown has a copy of its own, which stays until that package can change.
  - @babel/types has copies of the two messages too, which wrote the symbol whole. The review made them call
    `Describe` (`a92b9dd`): the original gives the shortened messages from `addComment` and `getFunctionName` of a
    symbol of 129 units.
- **The number of a function** (`ae0b115`, found by the review). A function is an object, and its number is the number
  of its string: in V8 `Number(f)` is 5 for a function whose own `toString` returns "5", and NaN for one without,
  whose string is its source text. jsvalue's `ToNumber` gave NaN for every function, whatever its string. It
  converts a function through `ToString` now, as it converts any object.
  - This is what `3810588` had missed when it called from-markdown's own conversion in minusOne redundant: a Go func
    with a `String` method that returns "5" was 4 there and NaN without it. With the fix the two agree, and the
    mutation is equivalent.

Known limits:
- An element whose own string joins the array it is in never returns: an `*Object`'s `toString`, or a `String` method,
  that calls `ToString` or `JoinArray` on that array. V8 knows the arrays being joined across calls and gives "" for
  the array there (`[1, {toString() { return a.join('|') }}, 3]` is "1,,3"). `ToString` knows them for one call,
  since Go has no state of a goroutine to keep them in. The result is a Go stack overflow, which a program does not
  survive.
- Go has one function object for a func literal that captures no variable, however often it is evaluated, where
  each evaluation of a JavaScript function expression is a function of its own. And Go makes a new function object
  each time a method value (`x.M`) is evaluated, where JavaScript reads one function from `x.m` each time.
- Two empty Go slices at one address are one array (two `[]any{}` are), since Go cannot tell them apart. An `*Array`
  has an identity of its own.
- micromark's `plusOne` (`value + 1`, of a value in the compiler's data) adds a function as a number, where JavaScript
  joins the function's string with "1". Seen in the review and left as it is.

Verification:
- **Tests.** New tests in internal/jsvalue (`identity_test.go`, `join_test.go`, `number_test.go`) and internal/js
  (`describe_test.go`) hold the probes' values, and Go tests in OpenTelemetry's core and @babel/types hold the two
  ports' cases. Every test of the module passes in both builds.
- **Mutation tools.** Every text of the 12 tools still applies (`check_tools.cjs` in the design notes). The tools'
  entries were updated where the code moved or a mutation became equivalent:
  - the unist tool's mutations of jsop's join now target jsvalue's. Two of its mutations are now equivalent and are
    listed as such: indexOf by jsvalue's strict equality, and by jsvalue's string of the value;
  - the devlop tool's mutations of the identity follow it into `identity.go`. It gains 8 mutations of the comparison
    part by part and 3 of the join of bytes, run with the new tests, and with the review 16 more: 15 of the identity
    and one of the number of a function;
  - the OpenTelemetry tool gains one mutation and the babel/types tool two, each run with the Go test that shows it;
  - the mdast tool's 4 mutations of the cut follow it into internal/js;
  - the to-markdown tool's mutation that put `js.Describe` in place of its `describe` became equivalent. It puts
    jsvalue's `String` there now.
- **Full runs.** Each of the 12 tools ran in full at `a86dc65` on 2026-12-07, after the review's fixes, one at a time
  and under a watchdog that ends a test binary above 2 GB (it ended none). Every mutation of every tool was caught,
  and every claimed equivalent survived:
  - babel/types 58; devlop 153; to-markdown 452 (10 equivalent); micromark 40;
  - micromark-lists 115 (19); micromark-parse 266 (7); micromark-util 117; OpenTelemetry 43; preact 187; unist 141 (12);
  - mdast 207 (11) and micromark-compile 204 (9). On 2026-12-06 these two had run only before `3810588` moved to
    their equivalent lists the five mutations that survived there: micromark's `typedArray` before plusOne,
    lessThanTwo, aboveZero and headingRank, and from-markdown's own conversion of an object in minusOne. The first
    four were equivalent then. The fifth became so with `ae0b115` (above).

  Every entry that the runs of 2026-12-06 also had (at `dfd4a52`, `3810588` and `158a8cf`) was caught, or survived,
  there as it was here.

  On 2026-12-06 a first attempt at micromark-lists was voided: the machine ran out of memory while a mutated test
  binary grew to 6 GB, the tool's restores failed, and its mutations stacked in the tree, which was restored from git.
  The re-run of that day, under the same watchdog, needed no kill either.

## small utilities, batch 1 (`pkgs/slash`, `picocolors`, `clsx` with `clsx/lite`, `strip-ansi`, `ansi-regex`, `nullthrows`, `invariant`, `escape-html`, `base64-js`, `is-glob`, `is-extglob`, `string-width`, `emoji-regex`, `is-fullwidth-code-point`, `jest-get-type`, `extend`, `flow-enums-runtime`)
Seventeen small packages of the ranking, at the versions Postiz's lockfile resolves, each in its own package under
`pkgs/`. Every one is MIT but picocolors (ISC), and each tarball has its licence file, copied as `LICENSE` (emoji-regex's
is `LICENSE-MIT.txt`, the same bytes). Their dependencies are within the batch (strip-ansi on ansi-regex; string-width on
strip-ansi, is-fullwidth-code-point and emoji-regex; is-glob on is-extglob), but for invariant's loose-envify 1.4.0: it
is in invariant's `dependencies`, but neither of invariant's builds requires it; the package names it as a browserify
transform (`"browserify": {"transform": ["loose-envify"]}`), which inlines `process.env.NODE_ENV` when a bundle is
built. It is no runtime dependency and is not ported.

One oracle (`parity/oracle_small_utils_1.cjs`), one generator of cases (`tools/gen_small_utils_1_cases.cjs`), one case
language (`internal/smallutilsspec`) and one mutation tool (`tools/mutate_small_utils_1.cjs`) cover the batch. The oracle
loads the packages by name from a node_modules root, checks each version and the file its "main" or "exports" resolves
to, and runs its work in child processes with process.argv, process.env, process.platform and process.stdout pinned
first: one for the cases (a Linux process with no environment variables and no terminal) and one for each of 24
environment rows, under which picocolors and invariant are loaded. clsx's calls run through its require build and its
import build (`dist/clsx.mjs`, `dist/lite.mjs`), and the oracle fails unless they agree. Values of every kind are given
at every parameter (the value language has undefined, numbers by name, BigInts, symbols, which can be named and met
again, functions, Uint8Arrays, plain objects, arrays, RegExps, Maps, Sets, Dates, errors and host objects that log every
read), and each call records what it returns or throws, every read of its host objects, and its named values after the
call.

- **Regular expressions.** ansi-regex, emoji-regex, is-glob, is-extglob, slash, escape-html and invariant use JavaScript
  ones. Each is a Go expression with the JavaScript one's meaning, written once:
  - ansi-regex's atoms are ASCII and three single code units, the same characters in Go;
  - is-extglob's `.` (no s flag) is written `[^\n\r\x{2028}\x{2029}]`, as Go's `.` matches \r, U+2028 and U+2029;
    after a backslash, JavaScript's `.` takes one code unit of an astral character and Go's the whole character, and
    the original's search then finds what Go's finds (no match starts with a low surrogate);
  - is-glob's expressions test one code unit, or undefined past the end, which they test as "undefined": they are
    tests of the unit;
  - emoji-regex's expression (10 KB, no u flag) is generated by `tools/gen_emoji_regex.cjs`, which reads it as text,
    parses it, and checks that every surrogate in it is half of a pair (a high atom followed by a low one, neither
    quantified alone; 270 pairs), that no class mixes surrogates with other units, that it has no U+FFFD, no
    lookaround, no capture and no repetition but `?`, and matches no empty string. Each pair becomes a class of astral
    characters; alternatives keep their order (Go's regexp picks among them as a backtracking engine does). Its language
    is finite (4,270 strings).
  - `internal/jsregexp` is the RegExp object that ansi-regex and emoji-regex return: its source and flags as
    JavaScript gives them, lastIndex in UTF-16 code units, exec and test as RegExpBuiltinExec, and `Regexp()`, the Go
    expression, for Go's own operations (strip-ansi and string-width replace with it).
- **Strings.** Positions are UTF-16 code units where the originals count them: picocolors' search for the closing code
  from open.length, is-glob's indices, base64-js' length and charCodeAt, string-width's codePointAt, jsregexp's
  lastIndex and indices. A byte that is not part of valid UTF-8 is one unit, U+FFFD, as `jsvalue.Len16` reads it and
  as Go's regexp reads it.
- **Environment.** picocolors reads process.env (NO_COLOR, FORCE_COLOR, TERM, CI), process.argv (--no-color,
  --color), process.platform and process.stdout.isTTY when it is loaded; invariant reads process.env.NODE_ENV. Both
  follow supports-color's shape: `Load(env)` is the module body as a function of the environment, and `Default`
  (picocolors) and `Invariant` (invariant) are the modules of this process when the package is initialised.
- **JavaScript operators.** base64-js applies `<<`, `>>`, `&`, `+`, `%` and array reads to whatever it is given;
  is-fullwidth-code-point compares any value with `<=` and `>=` (strings and BigInts by their values, `===` strict);
  extend reads `constructor` and `prototype` to tell plain objects; flow-enums-runtime's `cast` calls `this.isValid`,
  an own member of that name first. These are translated with the batch's own helpers on internal/jsop and
  internal/jsvalue; the shared code is unchanged.

Per package:
- **slash 3.0.0**: `Slash(path any) any`.
- **picocolors 1.1.1**: `Env`, `ProcessEnv`, `Load(env) *Module` (a `*Colors` and `CreateColors`), `Default`,
  `CreateColors(enabled ...any) *Colors`; a `Colors` has `IsColorSupported any` (createColors keeps its argument as it
  is) and the 41 formatters (`Formatter func(input any) string`), with `Names` and `Get(name)`.
- **clsx 2.1.1**: `clsx.Clsx(inputs ...any) string` and `lite.Clsx` (`pkgs/clsx/lite`), each both builds.
- **strip-ansi 6.0.1**: `StripAnsi(value any) any`. **ansi-regex 5.0.1**: `AnsiRegex(options ...any) *RegExp`, `Source`.
- **nullthrows 1.1.1**: `Nullthrows(x any, message ...any) any`, panicking with `*Error{Message, FramesToPop}`.
- **invariant 2.2.4**: `Load(env map[string]string) Func`, `Invariant`; `*Error{Name, Message, FramesToPop}`, and a
  `*jsvalue.Error` (no framesToPop) for "invariant requires an error message argument".
- **escape-html 1.0.3**: `EscapeHtml(value any) string`.
- **base64-js 1.5.1**: `ByteLength(b64 any) float64`, `ToByteArray(b64 any) []byte`, `FromByteArray(uint8 any) string`.
- **is-glob 4.0.3**: `IsGlob(value any, options ...any) bool`. **is-extglob 2.1.1**: `IsExtglob(value any) bool`.
- **string-width 4.2.3**: `StringWidth(value any) float64`. **emoji-regex 8.0.0**: `EmojiRegex() *RegExp`, `Source`.
- **is-fullwidth-code-point 3.0.0**: `IsFullwidthCodePoint(codePoint any) bool`.
- **jest-get-type 29.6.3**: `GetType(value any) string`, `IsPrimitive(value any) bool`.
- **extend 3.0.2**: `Extend(arguments ...any) any`, `MaxDepth`.
- **flow-enums-runtime 0.0.6**: `New(members any) *Enum` (the module's `Enum`), `Mirrored(members any) *Enum`; an
  `*Enum` has `IsValid`, `Cast`, `Members`, `GetName` (the prototype's methods called on it), `Get(key)` and
  `OwnPropertyNames()`.

### Known limits
- **Entry points not ported.** picocolors' and invariant's "browser" builds (`picocolors.browser.js`, `browser.js`),
  which only bundlers read; base64-js' `base64js.min.js`, which nothing loads; emoji-regex's files outside its "main"
  (it has no "exports"), which a program loads only by path: `text.js` (one `️` made optional) and the `es2015`
  builds of both expressions (the u flag).
- **The process (picocolors, invariant).** Not modelled: a `process` that is missing or whose argv or env is missing
  (`process || {}`, `p.argv || []`, which Node never needs); the stream that reading process.stdout creates; the first
  two entries of process.argv, which are Node's path and the script's in Node and `os.Args[0]` here (only the entries
  "--no-color" and "--color" are read). On Windows the environment's names are upper-cased, as Node's process.env reads
  them without regard to case. The modules read the process once, when the package is initialised, as the originals
  do when they are loaded; `Load` gives a module of any environment.
- **Regular expressions.** The Go expressions match on Go strings, which hold no lone surrogate. A JavaScript string's
  lone surrogate is in no match of ansi-regex's or emoji-regex's expression (checked for emoji-regex by the generator:
  a high surrogate only with a low one after it, a low one only after a high one), and the port's U+FFFD, which neither
  expression has, is in none either. jsregexp's `LastIndex` is an int (a value that ToLength would convert, such as a
  string or a fraction, has no Go form); a lastIndex between the two halves of an astral character searches from after
  it, as no match of these expressions starts with a low surrogate. The RegExp has exec and test; its other methods
  (and String.prototype's replace, match and split with it) are JavaScript's built-ins, for which `Regexp()` gives
  the Go expression.
- **Values (the model of internal/js).** Objects are converted to primitives by their string form: a Date's time value
  (is-fullwidth-code-point's `>=`), an object's own valueOf or toString, and the reads that JavaScript makes of a host
  object's methods when it converts one (slash, escape-html, picocolors, invariant, nullthrows) are not modelled. A
  function's string is the model's, not its source text; the cases give no Date, function or host object where a
  string is made of it. A method of a value's own that the original calls as `x.replace` (slash's path, invariant's
  format) panics with an Error that says it is not modelled; base64-js calls an own `indexOf` and `charCodeAt`. A Go
  func is a function expression, as the oracle's functions are: extend, which reads the prototype of an object's
  constructor, reads an object there (without an own isPrototypeOf); an arrow function, which has no prototype, has no
  Go form.
- **clsx and extend.** `MaxDepth` (25,000) bounds the arrays in arrays that clsx follows and the nested calls of a deep
  extend; past it they panic with V8's RangeError, where Node runs out of stack at some thousands (the open question of
  dequal's MaxDepth, in HANDOFF.md, covers these bounds too). A cyclic case compares only the error. extend cannot
  assign to a target that the model cannot hold a property on (a function, a Map, a Set, a Date, a RegExp, an error, a
  typed array, a host object, a name that is no index on an array, an index more than `MaxGap` (65,536) past the end
  of an array, an index past the end of a `[]any`), nor read the own `__proto__` of a value that is no plain object: it
  panics with an Error that says so. An index past the end of an array leaves undefined elements before it, where
  JavaScript leaves holes (which read as undefined, but which a later for-in skips). A for-in over a host object lists
  no keys (the oracle's Proxies have none of their own).
- **base64-js.** A Uint8Array longer than 2^32 (which only an object with a forged length asks for) panics with an Error
  that says it is not modelled; V8 makes it, memory permitting.
- **jest-get-type.** A value's constructor is the model's: a RegExp, a Map, a Set and a Date have theirs; no other value
  can have one of those four as its constructor (an own `constructor` property that is the RegExp constructor, which
  JavaScript allows, has no form in the model).
- **flow-enums-runtime.** The prototype's methods are Go methods called on the enum; called with another this (which
  JavaScript allows by `.call`), they have no Go form. `Members()` gives the values the original's iterator gives, as a
  slice. `Get` of a method name gives the method bound to the enum, where JavaScript gives the prototype's unbound
  function. The reverse map is made once per enum (the original keeps it in a WeakMap), under a sync.Once.
- **invariant.** The arguments after the sixth are ignored, as the original's `a` to `f` are.
- **Go callers.** Go number types are numbers, Go slices arrays (a `[]byte` a Uint8Array), a Go map an object with no
  properties, a nil pointer null. Two empty slices of no backing array are one value to the model's identity (the
  cases build theirs with one).
- **Nil pointers of three types (the shared code).** A nil pointer is null, and reading a property of null panics with
  V8's TypeError. internal/js's read does that for a nil pointer of every type but `*jsvalue.Error`,
  `*jsvalue.TypeError` and `*jsvalue.RangeError`, whose pointer it dereferences: a Go runtime panic. The review found
  it and left it, as a change of the shared code needs every port's tests and mutation checks again. In this batch
  slash, invariant and ansi-regex check for null themselves and are right for those values (API tests); base64-js'
  three functions and `Mirrored`, which read `length` first, end in the runtime panic for one. Likewise
  `jsvalue.ToNumber` of a nil `*big.Int` panics with the TypeError of a BigInt where null is 0, which an element of
  `FromByteArray`'s array that is one reaches.
- **picocolors' environment on Windows.** Of two environment strings whose names differ in case only, which Windows'
  own functions do not make, the first is the one read; what Node reads there was not recorded.

### Verification
0 mismatches against the recording in both builds; the oracle and the generators (cases, emoji-regex's
`regex.go`) reproduce their outputs byte for byte. `tools/mutate_small_utils_1.cjs` (221 mutations of the 17 ports and
internal/jsregexp, each run in both builds with the tests of the mutated package and of the batch's packages that
import it) caught every mutation, and each of its 9 claimed equivalents survived, with no timeout and no binary ended
by the 2 GB watchdog (2026-12-07, after the review below; before it the tool had 169 mutations and 13 claimed
equivalents). The porter's first full run found 17 mutations that did not build, 2 more equivalents and 5 that wanted
a case or a test, which were added; the second, picocolors' UTF-16 length of the ASCII opening codes, which became
their length in bytes. The porter's check of the equivalents against Go-only values then found one that was not
(flow-enums-runtime's hasOwnProperty of a key that a host's Keys lists, now an API test and a mutation), and extend's
assignment past the end of an array, which panicked as not modelled, now leaves undefined elements (3 cases added).

### Review notes
- Pre-push review (Fable 5.2, 2026-12-07), after the batch was rebased onto the shared-code fixes, against a fresh
  extraction of 18 tarballs (the 17 packages and loose-envify 1.4.0), each into its own empty directory. The 18
  `LICENSE` files (`pkgs/clsx/lite`'s too) are the tarballs' licence files byte for byte, compared as git blobs. Each
  package.json's `main`, `exports`, `module`, `browser` and `dependencies` were read: the entry points and the
  dependencies are what this section says. Read against the originals: the 18 Go files of the ports, `regex.go`'s
  generator, `internal/jsregexp`, `internal/smallutilsspec`, the oracle, the cases generator, the tests and the
  mutation tool. Before any change the cases generator, the oracle (Node v25.9.0 on that extraction) and the
  emoji-regex generator reproduced the three committed files byte for byte, also with FORCE_COLOR, NO_COLOR, CI, TERM,
  NODE_ENV and `NODE_OPTIONS=--conditions=development` set and from another directory; every number of README and of
  this section was derived again from the cases and was right. After the last change they reproduce the new files, and
  the numbers are those of the new cases.
- Checked outside the recording, against the originals in Node. The cases were made in the case language by a
  generator kept outside the repository and recorded by the repository's oracle (nothing of the tarballs ran
  otherwise): 15,411 calls (4,053 patterns, 4,000 of them seeded, with every line terminator, escapes and characters
  that are not ASCII, through is-extglob and is-glob, strict and relaxed; 1,500 seeded strings over the bounds of every
  width class through string-width, and through strip-ansi, escape-html and slash; extend, base64-js, clsx,
  is-fullwidth-code-point, jest-get-type and nullthrows with more shapes), 42 enums with 3,507 calls, 7 RegExp
  programs (every lastIndex of two strings), 20 invariant calls and 23 picocolors inputs in each of the 24
  environments. One call differed, extend's below (a createColors argument that is a function differed by the
  harness alone, as the oracle calls an isColorSupported that is a function as a formatter: left out); after the fixes
  none does.
- Two differences from the originals, fixed:
  - extend read the prototype of a constructor that is a function as undefined. The original reads an object there
    (the prototype of a function expression, which has no own isPrototypeOf) and so reads the constructor once more
    before its last check: a host object's log showed 3 reads of `constructor` where Node makes 4. A Go func has a
    prototype object now. The result of a call was the same.
  - flow-enums-runtime wrote a symbol whole in "Cannot redefine property: Symbol(...)". V8 shortens a description
    longer than 128 UTF-16 code units there (its first 56 units, "...<omitted>...", its last 56), as it does in the
    messages that internal/js's `Describe` serves. A symbol key gets two values only from a host object whose reads
    differ; the case language can now name a symbol so that it is met again, and the recording has such enums.
- The mutation tool's 13 equivalence claims were checked against values that only Go can give. Four were false and
  are mutations with API tests now: base64-js' write past the end of the array (an own indexOf that gives 4.5 makes
  2 bytes and 3 writes; the header's count held for strings only), and the null checks of slash, invariant and
  ansi-regex (the nil pointers of the limit above). The other nine hold, also against the cases above. The tool
  changes the first occurrence of each text: every text is found once in its file but two, of which one is meant
  (emoji-regex's first joiner) and one hid a gap (the relaxed check's escape had no mutation, as the strict check's
  was found first).
- The cases were weaker than the tool showed. 117 mutations of the reviewer's own, run on a copy, left 42 uncaught: 24
  real gaps (the four false claims among them) and 18 equivalent changes, each with its reason in the review's notes.
  Cases, tests and mutations were added for each gap, and for the statements that no test ran:
  - picocolors: no input had two closing codes after the opening code's length, so the loop that replaces them took
    one turn in every test; the environment strings (names' case on Windows, the first of two names, values with an
    =) and the package's `CreateColors` had no test, and `Default` one that tells only where colours are on (its
    reading of the environment strings is a function of its own now, which tests give strings of both kinds of
    platform, and child processes with FORCE_COLOR and with NO_COLOR check the module of a process);
  - ansi-regex: two of its classes lost a member unseen, and a `+` became a `*` (1,213 strings now tell every member
    of each class);
  - is-glob: the strict check's searches from a place it keeps (a `)` before the `|`, a `(?:` after a `|` with no `)`
    after it, a backslash found after the `|` for a `[` before it);
  - extend: the reset of copyIsArray (an array value before a plain object); the `__proto__` that a target which is
    no plain object does not have (an array, a function, a typed array, a host: the original reads undefined of
    them, and assigns nothing when the source's is undefined or the target itself); a prototype that is a string, an
    array or a typed array; MaxDepth's boundary, also in clsx;
  - base64-js: ToInt32 of an element above 2^31; a code from an own charCodeAt that is a symbol, a boolean or an
    array; flow-enums-runtime: a symbol member read back, an own isValid that returns a value that is no boolean;
    invariant: the variable it reads; jsregexp: a flag that is not g.
- Every statement of the ports and of internal/jsregexp runs in their tests but four, which nothing reaches: the
  original's throw for a value of no type (jest-get-type), a string's code past its end (base64-js: every read is
  before the first placeholder), and the `length` of a string and of an array as an own property (extend asks them
  for `isPrototypeOf` and `__proto__` only).
- The review's first full run of the tool, before any change, caught 165 of 169: two mutations did not build and two
  ended without a failing test, in the seconds in which the watchdog's log has the system's out-of-memory errors
  (other work ran on the machine). The tool rightly did not count them as caught; run again alone, the four were.

## small utilities, batch 2 (`pkgs/fast-deep-equal`, `content-type`, `once`, `wrappy`, `encodeurl`, `classnames` with `bind` and `dedupe`, `isarray`, `statuses`, `comma-separated-tokens`, `space-separated-tokens`, `punycode`, `deepmerge`, `normalize-path`, `ieee754`, `escape-string-regexp`, `object-assign`, `range-parser`, `fast-json-stable-stringify`, `camelcase`, `pathe` with `pathe/utils`, `eventemitter3`)
Twenty-one packages, each in its own package under `pkgs/`. All are MIT but once and wrappy (ISC) and ieee754
(BSD-3-Clause); each tarball has its licence file, copied as `LICENSE` byte for byte (pathe's also holds the notices of
Node.js and of the zeptomatch it bundles). The only dependency is once's on wrappy, in the batch. deepmerge's `index.js`
requires is-mergeable-object, which is no dependency of the package: `index.js` is no entry point, and the "main",
`dist/cjs.js`, has it bundled.

One oracle (`parity/oracle_small_utils_2.cjs`), one generator of cases (`tools/gen_small_utils_2_cases.cjs`), one case
language (`internal/smallutils2spec`) and one mutation tool (`tools/mutate_small_utils_2.cjs`) cover the batch. The case
language is internal/smallutilsspec's, extended through a new hook of that package (`Ext`: an additive change, after
which batch 1's tests and its mutation tool were run again: 169/169 caught, 13 equivalents survived): scripted
functions that log their calls with this and arguments (and may run program ops: a listener that adds listeners), symbol
keys, hosts that log ownKeys and assignments, and programs of ops over named values (once, wrappy, eventemitter3,
statuses). The oracle runs the cases in a Linux process with no environment, and pathe's again in a Linux and a Windows
process with pinned working directories, through both of pathe's builds. Packages with import builds are imported
(comma- and space-separated-tokens are ES modules; eventemitter3's import build is checked to re-export the require
build); punycode is loaded as `punycode/`, since `require('punycode')` is Node's own module; object-assign is loaded
a second time with `Object.assign` deleted, which makes its module the ponyfill.

New shared internal packages (no existing shared code changed but the hook):
- `internal/jsfunc`: a function object with own properties (once's and wrappy's functions, scripted functions), and
  `GlobalThis` for the this of sloppy code (once.js and wrappy.js).
- `internal/jssort`: Array.prototype.sort as V8 14.1 runs it (TimSort; fewer than 8 elements by binary insertion
  alone), translated from `third_party/v8/builtins/array-sort.tq` (PSF licence, kept as its `LICENSE`), so that a
  comparator of the caller's (fast-json-stable-stringify's cmp) is called with the same pairs in the same order, and an
  inconsistent one gives V8's order. Checked directly on 770 sorts of up to 2,000 numbers in seven orders with five
  comparators, and by the review against Node's own sort on 101,623 more (Review notes). `Sort` is given the elements
  that are neither holes nor undefined (the model has no holes; the two ports that call it sort strings and pairs).
  When the comparator panics the slice is left as the sort had it, where V8 leaves the array as it was (it sorts a
  copy): neither caller shows that slice.
- `internal/jslocale`: toLocaleLowerCase and toLocaleUpperCase as V8 runs them: the locale list read as V8 reads it for
  these methods (its first element only), the tag checked in V8's two stages with V8's messages (the first on the tag
  as given, the second on it in lower case; a tag's UTF-8 bytes written one character each, a U+0000 as a space; ICU's
  limits on a tag that the grammar allows: 179 characters of variants, 25 keywords), and ICU 78.2's
  language-sensitive mappings of tr, az, lt and el translated (Turkic dotted and dotless i, Lithuanian dots under accents,
  the Greek uppercasing's state machine and data), over tables read from Node by `tools/gen_camelcase.cjs` (Cased,
  Case_Ignorable, Soft_Dotted, combining classes 230 and others). ICU's licence (Unicode License V3) is kept as its
  `LICENSE`, V8's as `LICENSE-V8`.

Per package (the Go API; the exports and their identities are checked against the recording):
- fast-deep-equal 3.1.3: `Equal(a, b) bool`, `MaxDepth`.
- content-type 1.0.5: `Parse(string any) *ContentType`, `Format(obj any) any`.
- once 1.4.0: `Module` (wrappy(once) with `strict`), `Once(args ...any)`, `Strict(args ...any)`. wrappy 1.0.2:
  `Wrappy(fn any, cb ...any) any`, `ObjectKeys`.
- encodeurl 2.0.0: `EncodeUrl(url any) string`.
- classnames 2.5.1: `ClassNames(args ...any) string`; bind: `Call(this, args...)`, `Bind(this)`, `ClassNames`; dedupe:
  `ClassNames`.
- isarray 2.0.5: `IsArray(arr any) bool` (the module is Array.isArray).
- statuses 2.0.2: `Status(code any) any`, `Message`, `Code`, `Codes`, `Redirect`, `Empty`, `Retry`.
- comma-separated-tokens 2.0.3 and space-separated-tokens 2.0.2: `Parse`, `Stringify`.
- punycode 2.3.1: `Decode`, `Encode`, `ToASCII`, `ToUnicode`, `Ucs2Decode`, `Ucs2Encode`, `Version`.
- deepmerge 4.3.1: `Deepmerge(target, source, options any) any`, `All(array, options any) any`, `MaxDepth`.
- normalize-path 3.0.0: `NormalizePath(path, stripTrailing any) string`.
- ieee754 1.2.1: `Read(buffer, offset, isLE, mLen, nBytes any) any`, `Write(buffer, value, offset, isLE, mLen, nBytes any)`.
- escape-string-regexp 4.0.0: `EscapeStringRegexp(value any) string`.
- object-assign 4.1.1: `ObjectAssign(target any, sources ...any) any` (the module is Object.assign), `Ponyfill`.
- range-parser 1.2.1: `RangeParser(size, str, options any) any` (-2, -1 or `*Ranges`).
- fast-json-stable-stringify 2.1.0: `Stringify(data, opts any) any`.
- camelcase 6.3.0: `CamelCase(input, options any) string`.
- pathe 2.0.3: the path functions, `Sep`, `Delimiter`, `DelimiterFor`, `Platform`, `Cwd`, `Posix`, `Win32`,
  `Default` (*Path, the Proxies); pathe/utils: `Filename`, `NormalizeAliases`, `ResolveAlias`, `ReverseResolveAlias`.
- eventemitter3 5.0.4: `New() *EventEmitter` with the prototype's methods, `Prefixed`, `EE`, `Events()`,
  `EventsCount()`.

### Known limits
- **Entry points not ported.** fast-deep-equal's `es6/index.js`, `react.js` and `es6/react.js`, which its "main" does not
  load (the package has no "exports"; a program loads them by path); eventemitter3's `dist/` browser bundles, which no
  entry point names; punycode's `punycode.es6.js` is the same code as `punycode.js` (its "module" field, which only
  bundlers read).
- **Sloppy code (once, wrappy).** A call with this undefined or null passes `jsfunc.GlobalThis`; a primitive this, which
  sloppy code wraps in an object, is passed as it is. once.js's `once.proto` is unreachable (assigned after wrappy copied
  once's keys) and not ported. A returned Go func cannot hold the callback's properties (an *Error says so); an object
  whose own apply is a function is not modelled. The names prototype, caller and arguments are ordinary properties of
  a *jsfunc.Func: JavaScript keeps a function's prototype out of its keys, and an assignment to caller or arguments
  does nothing on a sloppy function (they read as null) and throws on a strict one, so a callback with keys of those
  names gives the function that once and wrappy return three enumerable properties that the original's does not get.
- **Values (the model of internal/js).** Objects are converted to primitives by their string form; a function's string
  is the model's and a Date's depends on the time zone, so the cases give neither where a string is made of one. A Go
  map or struct is an object with no own properties that inherits Object.prototype.
- **object-assign.** A target that is a primitive (which JavaScript wraps in an object), or that cannot hold the key
  (another kind of target, a symbol key on what is no plain object, a name that is no index on an array or a typed
  array), is not modelled.
- **classnames.** A Go func and a *jsfunc.Func that is not Native are taken for functions written in JavaScript (their
  source text holds no "[native code]"); a Date in a toString position is not modelled. bind reads of its this what
  internal/jsop reads: a plain object's own properties and the functions it inherits from Object.prototype (class
  names as their source text; constructor is Object). A this of another kind (an array, a function, a Map, a Set, a
  RegExp, a Date, an error, a typed array, a primitive) gives its elements, its length and an error's name and
  message, not the methods and accessors of its own prototype (an array's join, a Map's size, a RegExp's source).
- **content-type, punycode, pathe, comma/space tokens.** A String method called on a value that is no string throws
  V8's TypeError; an object with an own method of that name (which the original would call) is not modelled.
  pathe's normalizeString of an array or another value with a length that is no string is not modelled.
- **Strings.** Lone surrogates have no Go form: an invalid UTF-8 byte is one U+FFFD unit (encodeurl encodes it as
  %EF%BF%BD, as the original a lone surrogate); punycode's decode and ucs2.encode give U+FFFD for a lone surrogate they
  make. zeptomatch's rules that match one code unit keep it (in WTF-8) until the halves are joined again.
- **ieee754.** Its loops run as long as the original's (with an infinite mLen or nBytes they do not end); Math.pow of
  a non-integer mLen may differ from V8's in the last bit (the cases use integers). Math.log is V8's own: `log.go`
  translates fdlibm's, since the original's first guess of the exponent, `Math.floor(Math.log(value) / Math.LN2)`,
  decides the bytes of a subnormal number in a format wider than a double's, and Go's math.Log is not V8's (on the
  toolchain of this module, Go 1.27.4 on windows/amd64, it is off for subnormal numbers, by up to 35: -709.09 for
  5e-324, where V8 gives -744.44; of 2,000,000 random subnormal numbers none had V8's value).
- **deepmerge.** `MaxDepth` (25,000) bounds the nested merges of one call: the clones of values, the default merge
  function of a key and the default arrayMerge are counted from the call that makes them, whatever other goroutines
  do. A function of the caller's (a custom arrayMerge, a customMerge's function, an isMergeableObject) that calls back
  into the package begins a count of its own, as the package cannot follow a call through it; for those, the calls
  of the exported functions and of the function values that are running at one time, on every goroutine together,
  are bounded by MaxDepth too. V8 overflows at some thousands. Symbol keys are all enumerable in the model.
  `key in target` knows the names of Object.prototype (and a function's name, length, call, apply and bind) only: for
  a target that is a Map, a Set, a Date, a RegExp, an error or a typed array, a source's key that names a member of
  the target's own prototype (get, size, getTime, source, flags, length, ...) or one of its own properties that are
  not enumerable (an error's message and stack, a RegExp's lastIndex, a function's prototype) is merged, where the
  original skips it as unsafe. A *jsfunc.Func's name and length are skipped, as the original skips them.
- **camelcase / jslocale.** The default locale is taken to be en-US (V8 reads the machine's; the oracle checks it is
  en-US). The tag check of ICU's second stage is UTS #35's grammar with no duplicate variant or singleton, within the
  two limits that ICU 78.2 was measured to have (the variants of a language, joined, are 179 characters at most; a tag
  has 25 keywords at most); compared with Node on 426,405 tags, but ICU's parser may differ for others. Language
  aliases to tr, az, lt and el are those of 2 and 3 letters that Node canonicalizes so. A list of locales is read to
  2^53-1 elements, where V8 stops at 2^32-1. A capital sigma that only characters both cased and case-ignorable
  precede (U+0345, the modifier letters: 268 code points) is a final sigma to internal/jsvalue's `ToLowerCase`, which
  every language's mapping here goes through, and σ to V8: ICU skips such characters as case-ignorable (shared code,
  found by the review; not changed on this branch).
- **V8's limit on arguments.** classnames spreads an array into a call (`classNames.apply(null, arg)`) and punycode
  the code points of a string (`String.fromCodePoint(...codePoints)`): V8 throws a RangeError for some hundred
  thousand of them (by its stack); the ports take any number.
- **fast-json-stable-stringify.** An object's own valueOf/toString in ToNumber of a comparator's result is not modelled.
- **pathe.** zeptomatch's caches are module state, as in the original (a non-string glob finds a string's earlier
  result; Object.prototype's names find those properties); `zeptomatch.Reset` is for tests. The RegExp matcher models
  the flag s only and no backreference (no glob can make one). The utils' mark of a normalized object is kept beside it
  (a weak reference), as the model has no non-enumerable symbol properties. The Go package answers as the require build
  (the import build's TypeErrors name `_path` where the require build's name `_path$1`).
- **eventemitter3.** `new` is `New()`; emit with no arguments at all (whose listeners V8 would give `new Array(-1)`) has
  no Go form; methods called on another this have none.
- **Cases left out of the generator** (not modelled): primitive Object.assign targets, function and Date strings,
  normalizeString of arrays, assigning `name` to a scripted function (strict mode throws).

### Verification
After the review (2026-12-10; Review notes below): 0 mismatches against the recording in both builds (18,715 call
cases, 50 programs, pathe's 4,730 calls in two processes through both builds); every case's function is run by a test;
the oracle, the cases generator and `tools/gen_camelcase.cjs` reproduce their outputs byte for byte; gofmt, vet and the
module's tests in both builds, -race on the batch's packages in both builds. `tools/mutate_small_utils_2.cjs` has 460
mutations (of the 21 ports, eventemitter3 now among them, of internal/jsfunc, jssort and jslocale and of
`pkgs/ieee754/log.go`) and 11 claimed equivalents: it caught 460 of 460, and each of the 11 survived, with no timeout
and no test binary ended for its memory (2026-12-10, with the batch's code, cases and tools as they are at its tip,
beside a watchdog that the review corrected: the one of the runs below could end no binary, see the Review notes).

Before the review (the porter's runs):
0 mismatches against the recording in both builds (12,823 call cases, 18 programs, pathe's calls in two processes
through both builds); every case's function is run by a test (`TestEveryCaseIsRun`); the oracle, the cases generator and
`tools/gen_camelcase.cjs` reproduce their outputs byte for byte; gofmt, vet and the module's tests in both builds; -race
on the batch's packages in both builds, with API tests that use deepmerge, zeptomatch's caches and pathe/utils' marks
from several goroutines. `tools/mutate_small_utils_2.cjs` (290 mutations, of 20 of the 21 ports, as it had none of
eventemitter3, and of internal/jsfunc, jssort and jslocale, each run in both builds with the tests of the mutated
package and of the batch's packages that import it) caught every mutation, and each of its 17 claimed equivalents
survived, with no timeout and no binary ended by the 2 GB watchdog (2026-12-07, run 3). Run 1 found 31 mutations that
did not build, 15 equivalents and 18 that wanted a case; run 2, 6 more cases (among them run lengths for TimSort's
second invariant check, found by a search), 2 more equivalents, and one claimed equivalent that a host locale's reads
catch. The change to internal/smallutilsspec (the Ext hook) was checked by running batch 1's tests and its mutation
tool again: 169/169 caught, 13 equivalents survived.

These runs were made before the batch was rebased onto main (the reviewed shared-code fixes and the reviewed batch 1,
whose review changed internal/smallutilsspec: a symbol can be named). After the rebase (2026-12-07), at this batch's
tip: gofmt, vet and the module's tests in both builds; at the end of the rebased chain, with batches 3 and 4 on top:
the oracle reproduces the recording byte for byte, `tools/mutate_small_utils_2.cjs` caught 290 of 290 mutations with
its 17 claimed equivalents surviving, and batch 1's tool, run again over the Ext hook on the reviewed
internal/smallutilsspec, caught 221 of 221 with its 9 claimed equivalents surviving, with no binary ended by the 2 GB
watchdog. No case of this batch gives a `sym` an id (the symbols it names are its own `symx`), so batch 1's named
symbols change none of its cases.

### Review notes
- Pre-push review (Fable 5.2, 2026-12-08 to 2026-12-10), after the batch was rebased onto the reviewed batch 1,
  against a fresh extraction of the 21 tarballs, each into its own empty directory (their SHA-512 are the lockfile's).
  The 24 `LICENSE` files under `pkgs/` (those of `bind`, `dedupe` and `utils` too) are the tarballs' licence files
  byte for byte, compared as git blobs. Each package.json's `main`, `module`, `exports` and `browser` were read: only
  classnames, eventemitter3 and pathe have `exports`, and the entry points are what this section says. Before any
  change, the tool at this batch's own tip caught 290 of 290 with its 17 claims surviving, and the cases generator, the
  oracle (Node v25.9.0 on that extraction) and `tools/gen_camelcase.cjs` reproduced the four committed files byte for
  byte, also with FORCE_COLOR, NO_COLOR, CI, TERM, NODE_ENV, LANG, TZ and `NODE_OPTIONS=--conditions=development` set
  and from another directory. After the last change they reproduce the new files, and the numbers of README and of
  this section are those of the new cases.
- internal/jssort against Node's own `Array.prototype.sort` (built-ins only): 99,843 sorts of up to 4,097 numbers
  (every permutation of up to 8 elements with a consistent comparator, every permutation of up to 6 and samples of 7
  and 8 with inconsistent ones; each length to 300 in 13 orders; comparators that subtract, compare keys, give a
  constant (NaN, -0, the infinities, subnormal numbers), hash their arguments and the call's number, give booleans,
  flip part way, and throw at a given call) and 1,780 of 8,191 to 131,073 numbers (among them 400 sequences of runs
  for the run stack): the same number of calls, the same pairs in the same order, the same result, and a throw at the
  same call, in every one. The statements they did not run are V8's guards against the overflow of a small integer,
  a branch of mergeHigh that needs a run of no elements, and a branch of the last collapse that the invariant of the
  run stack excludes.
- internal/jslocale against Node's own `toLocaleLowerCase` and `toLocaleUpperCase`: every code point but the
  surrogates in tr, az, lt, el and no language, both ways: no difference. 771,855 strings of up to 5 of the characters
  that the rules read (I, i, J, their dotted, dotless and accented forms, soft-dotted letters, U+0307, accents above
  and others, case-ignorable characters, sigmas, Greek vowels with and without accents, the Greek diacritics): 2,407
  differ, all by the one sigma of the limit above, in every language (shared code); nothing of the Turkic, Lithuanian
  or Greek rules differs. 426,405 tags: before the fixes, a tag with a U+0000 (V8's message has a space), tags whose
  variants are longer than 179 characters and tags of more than 25 keywords (V8 throws; the port mapped in their
  language); after them, none.
- Checked outside the recording, against the originals in Node: 109,612 calls and 321 programs (the recording's own
  among them), made in the case language by a generator kept outside the repository and recorded by the repository's
  oracle (nothing of the tarballs ran otherwise): seeded random inputs of every package (among them 4,000 pairs of
  values for fast-deep-equal, 5,500 headers and objects for content-type, 16,100 calls of punycode, 6,500 headers for
  range-parser, 9,800 strings for camelcase, 11,524 path calls, 2,500 globs against 39 paths each and 300 emitter
  programs) and cases aimed at what the reading of each port against its original had left in doubt. A part of them
  is in the recording now.
- Differences from the originals that the probes found, fixed:
  - ieee754 wrote another exponent than the original for a subnormal double in a format wider than a double's (5e-324
    with a mantissa of 64 bits in 10 bytes: the original's last two bytes are CE 3B, the port's were 00 3C). The
    original's first guess, `Math.floor(Math.log(value) / Math.LN2)`, decides it there (2**-e overflows, so the two
    corrections that this section said would make up for math.Log do not apply), and Go's math.Log gave -709.09 for
    5e-324 where V8 gives -744.44. `log.go` is fdlibm's logarithm, as V8 has it: the same bits as Node on 3,352,464
    values, on 319,766 of which math.Log differed. The usual formats (4 and 8 bytes) were right.
  - deepmerge counted the nesting of every goroutine's merges together: a merge 20 deep failed with "Maximum call
    stack size exceeded" while another goroutine was inside a merge 24,990 deep. The count is each call's own now
    (the limit above says what remains shared).
  - classnames/bind wrote an inherited `constructor` as "function constructor() { [native code] }"; it is Object.
  - camelcase did not spread the properties of an options value that is a function.
  - deepmerge merged a source's `name` and `length` into a *jsfunc.Func target; they are unsafe keys.
  - jslocale: the three differences of tags above.
- Differences left as limits, stated above: the members of the prototype of a target or of a this that is no plain
  object (deepmerge, classnames/bind), the names prototype, caller and arguments on a function (once, wrappy), the
  sigma of shared code.
- The mutation tool. Its 17 equivalence claims were tried against inputs of every kind. Six were false and are
  mutations now, with the cases and tests that catch them: encodeurl's # (a % before it takes it into the run that
  encodeURI gets: "%#" is "%25#"), pathe's join with a slash always (`join("/", "a")` would be the UNC path "//a") and
  zeptomatch's slashes not collapsed (normalize keeps the two slashes of a UNC path), which the originals show; and
  three that values of the Go API show: classnames' toString read again (a host object that inherits
  Object.prototype's), wrappy's copy onto the callback itself (a function that lists its keys), object-assign's null
  sources (a nil *jsfunc.Func). The tool had no mutation of eventemitter3, though this section said it mutated the 21
  ports: it has 48 now. Every text of the tool is found once in its file. Three texts no longer applied after the
  fixes and were renewed; its list of tests for internal/jsfunc lacked object-assign.
- The cases were weaker than the tool showed in places. Three cases marked as overflowing did not: the array of
  'classNames self array', 'classNamesDedupe self array' and 'stableStringify array cycle' was named but never put
  inside itself, and each was recorded as {}; with none for bind and fast-deep-equal either, no test reached MaxDepth
  in five packages. 177 mutations of the reviewer's own (51 of eventemitter3), run on a copy, left 23 uncaught: gaps
  in punycode (decode's overflow check of n and both of encode's were reached by no case, and damp could be 701),
  eventemitter3 (an event named by a symbol removed while others stay; a once listener among several that throws),
  camelcase (digits before what is no identifier, which only a host locale's reads show) and the review's own new
  tests, and 10 equivalent changes, each with its reason in the review's notes. The statements that no test of a
  package ran (fast-deep-equal 75% covered, wrappy 77%, comma-separated-tokens 82%) were the values that only Go
  builds and the panics for what is not modelled: they have API tests now. Left unreachable:
  comma-separated-tokens' spread of a string or a typed array (their last element is never ""), fast-deep-equal's
  keys of a function and of a typed array (compared before by their kind and their string).
- The watchdog, and two tests of the review's own. The script that was to end a test binary above 2 GB beside each
  run of a mutation tool asked tasklist for the image name `*.test.exe`, a filter that tasklist rejects (a wildcard
  may only end the value): it saw no process and could end none, so "no binary ended by the 2 GB watchdog" says
  nothing of the runs above that it watched (the porter's, and the review's first). The review found it when two
  tests of its own made a mutation allocate without end. They nest 25,000 merges through the default merge function
  with clone false; 'deepmerge: clone false ignored' makes each of those merges copy what is left of its target (312
  million objects), and the test binary reached 19 GB beside five such watchdogs. The two tests now end at once when
  clone false is not kept, and the review's last run of the tool was beside a corrected copy of the script (every
  process listed, the test binaries kept by name; it does end a binary, as a run of that mutation showed), which
  ended none.
- The porter's disclosures. The probe that loaded pathe outside the oracle (read, not run) asked for 16 globs on two
  paths, the alias functions and the path functions on numbers, and 20 locale values: each is a recorded case. What
  came of the fetched V8, ICU and Node sources is checked above against Node itself. LICENSE-V8 is whole in Node's
  own LICENSE file; internal/jslocale's LICENSE is the fetched ICU file, 70 of whose 72 paragraphs are in Node's own
  (the other two are ICU's notice of pkg.m4 in another wording); internal/jssort's LICENSE (the PSF's) has no copy on
  this machine to compare with byte for byte: 39 of its 44 paragraphs are in the local Python's, and the other five
  are those that change with Python's version.
- Not checked: tests on another OS or on 386; the default locale of another machine; lone surrogates (no Go string
  holds one); tags against another ICU than 78.2; internal/smallutilsspec cannot describe an invalid Date in a log
  (62 of the review's probes of fast-json-stable-stringify passed one to a comparator and could not be compared).

## @smithy foundation (`pkgs/smithy/*`, with `internal/nodebuf`, `internal/jsx`, `internal/nodeurl`; smithy-1, 2026-12-06, reviewed 2026-12-10)
Ten packages of the Smithy TypeScript runtime, the base of the AWS SDK for JavaScript v3: `@smithy/types` (ranked #10)
and nine small packages that stand on it or on Node's `Buffer` and `URL`. All ten are Apache-2.0, with a LICENSE file
each (four texts: their copyright lines differ) and no NOTICE file; their only other dependency is tslib (N/A, above),
and no file of any build imports it or inlines a helper (the builds are ES2022: native classes, fields, `async`, `?.`
and `??`). None has an "exports" field: Node loads "main" (dist-cjs), a bundler "module" (dist-es), which holds the same
code (the oracle checks it, statement by statement). util-utf8 and util-base64 also have a browser build (their
"browser" field), ported as the subpackage `browser` of each; the package itself is the build Node loads.

- **types 4.13.0**: the package is almost all TypeScript types; its JavaScript exports seven enums, as Go typed
  constants named `Enum_MEMBER` as in the OpenTelemetry ports (`FieldPosition` is a float64 enum whose `String` is the
  reverse mapping), `SMITHY_CONTEXT_KEY`, and `GetDefaultClientConfiguration` and `ResolveDefaultRuntimeConfig` (the
  checksum configuration: SHA256 when `sha256 !== undefined`, MD5 when `md5 != undefined`, each constructor read when
  it is called; the resolved key made a property key after both calls, as V8 does). `Enums()` lists the enum objects
  as JavaScript orders their keys.
- **is-array-buffer 4.2.2**: `IsArrayBuffer`, true for a `*jsvalue.ArrayBuffer`.
- **util-buffer-from 4.2.2**: `FromArrayBuffer(input, offset?, length?)` (the default length computed before the
  check, as the original's default parameter is) and `FromString(input, encoding?)`, over `internal/nodebuf`.
- **util-utf8 4.2.2**: `FromUtf8`, `ToUint8Array`, `ToUtf8`. The Node build goes through Buffer, the browser build
  through TextEncoder and TextDecoder: they differ for a value that is no string (TextEncoder makes it a string), for a
  leading byte order mark (TextDecoder drops it) and for an object that is no ArrayBuffer or view.
- **util-base64 4.3.2**: `FromBase64`, `ToBase64`. The Node build checks the padding and `/^[A-Za-z0-9+/]*={0,2}$/` and
  decodes with Buffer; the browser build works the bits out with its own table (not `atob`/`btoa`), checks no padding,
  writes with `DataView.setUint8`, and encodes any array-like object.
- **util-middleware 4.2.11**: `GetSmithyContext` (strict-mode assignment: a primitive throws) and
  `NormalizeProvider(q, input)`.
- **property-provider 4.2.11**: `ProviderError`, `CredentialsProviderError` and `TokenProviderError` as one Go type
  `*ProviderError` (its `Constructor()` names the class; it is a Go error and a host object with the original's own
  properties: the fields `name` and `tryNextLink`, Error's non-enumerable `message`, what `from`'s `Object.assign`
  copies), the logger's `debug` call, `From`, and `Chain`, `FromStatic` and `Memoize`, whose async functions are written
  step by step on `internal/jspromise`, so that each `await` costs V8's microtask turns.
- **protocol-http 5.3.11**: `Field`, `Fields` (whose entries read what they inherit, and whose prototype a field named
  "__proto__" becomes), `HttpRequest` (with `CloneHttpRequest`, `IsHttpRequest`), `HttpResponse` (`IsHttpResponse`),
  `GetHttpHandlerExtensionConfiguration`, `ResolveHttpHandlerRuntimeConfig` and `IsValidHostname`. The instances are
  host objects, so that clone's spread and isInstance's `in` checks see the original's own properties. `Field`'s
  methods take a typed array where JavaScript does (`remove` filters one, a value that is one has an `includes`);
  `ToString` is `toString()`, which returns what the values' `join` returns (a string, unless the values are an object
  with a `map` of its own), and `String` is its string; `new Field` of an array, a typed array, a Set or a Map has the
  collection's inherited `values` method as the field's values (a `*Method`), as in JavaScript.
- **querystring-parser 4.2.11**: `ParseQueryString` gives a `*Query`, the result object with its prototype: `key in
  query` finds the names an object inherits, and the first "__proto__" key makes the prototype an array
  (`[Object.prototype, value]`, onto which a later "__proto__" pushes), through which `in` and the reads then go
  (`length`, the indices, Array.prototype's methods) — as in JavaScript.
- **url-parser 4.2.11**: `ParseUrl`; a string goes through `internal/nodeurl`.

Three internal packages carry what the ports stand on, none shared before (no existing package changed):
- `internal/nodebuf` translates from Node v25.9.0 Buffer.from(string, encoding) (every encoding name, the pool's write
  limits and the long-string path, the writers of `StringBytes::Write`: UTF-8 with lone surrogates as U+FFFD, UCS-2,
  latin1 and ascii by the low byte, hex and nbytes' lenient base64, which read a two-byte unit by its low byte),
  Buffer.from(arrayBuffer, offset, length), `toString("utf8")` and `("base64")`, TextEncoder.encode and the "utf-8"
  TextDecoder.decode. The JavaScript and C++ sources at the tag v25.9.0 were read (lib/buffer.js,
  lib/internal/encoding.js, src/string_bytes.cc, deps/nbytes, src/encoding_binding.cc); V8's UTF-8 writer and reader,
  and simdutf, are written to their observed behaviour (the WHATWG decoder; simdutf's forgiving base64, which gives
  nbytes' bytes whenever it succeeds) and checked by differential tests.
- `internal/jsx`: reads of a typed array's, DataView's and ArrayBuffer's properties, strings in UTF-16 units,
  strict-mode assignment, method calls with a this, forEach, `-` and `<<` with V8's TypeErrors, `new Uint8Array(...)`,
  `new ArrayBuffer(n)`, `setUint8`, the spread.
- `internal/nodeurl`: Node's `new URL(input)` without a base, written from the WHATWG URL Standard as Ada runs it: the
  basic URL parser's state machine, the host parser (IPv4 in every number form, IPv6 with an embedded IPv4, opaque
  hosts), the percent-encode sets ("^" in paths, as the current standard has it) and the serializers, with the getters
  href, protocol, hostname, port, pathname and search. In one place Node does not do what the standard says, and Node
  is followed: a file URL's only path segment is kept by ".." when it starts with a drive letter
  (`new URL("file:///C:x/..").href` is "file:///C:x/"), where the standard keeps it only when it is one.

Verification: `parity/oracle_smithy.cjs` loads the ten packages by name from a node_modules layout (each at its
version, each importing the others from there), checks that every dist-es file holds the same statements as dist-cjs,
and loads the browser builds as a bundler composes them for a browser (the dist-es files the "browser" field maps to,
imported from data: URLs with their imports pointed where the browser condition resolves them); util-base64's
"react-native" composition (its dist-cjs .browser.js files, with util-utf8's Node build) runs every browser case too
and must give the same trace. It runs `tools/gen_smithy_cases.cjs`'s 12,226 cases (seeded random ones among them) under
the default and the development conditions, which must agree, and records every outcome, scripted-function call (with
its this and arguments), read and `in` check of logged objects (Proxies; host objects in Go), and promise settlement,
in order (22,775 trace entries, `parity/smithy/`); a show step records what a named value holds at that moment, and
an invalid URL's error its `input`. `internal/smithyspec` is its Go twin, and each package's parity test runs the cases
that call it, with 0 mismatches in both builds: types 64, is-array-buffer 77, util-buffer-from 2,993, util-utf8 1,000 and its
browser build 1,000, util-base64 1,312 and its browser build 1,313, util-middleware 45, property-provider 368,
protocol-http 473, querystring-parser 535, url-parser 3,092 (5,406 URLs, each also through `new URL(s)`). API tests cover
what the cases cannot build (Go slices and funcs, `[]byte` views and their aliasing, `in` and method reads on the ports'
own objects, the limits below). `tools/mutate_smithy.cjs` applies 291 mutations to the ten ports and the three internal
packages: all are caught, and the 12 changes its header lists as equivalent survive (six of them are nodebuf's write
limits and nbytes' decoded size, which never cut what the writers give: Node's limits size the Buffer's own memory,
which the model does not have; see the limits). A case runs with a deadline (as does nodebuf's UTF-8 fuzz test), so that
a mutation making a loop endless fails a test, as the tool's one such mutation shows. The other tests of
`internal/nodebuf`, and those of `internal/jsx` and `internal/nodeurl`, have no deadline of their own: a change that
makes a loop endless on an input they use is ended by the run's timeout, which the tool reports as TIMEOUT and not as
caught (17 of the review's mechanical changes ended so, none of the tool's).

### Known limits
- **Buffer.** A Buffer is returned as the Uint8Array it is (`*jsvalue.TypedArray`): its own methods and
  `Buffer.isBuffer` are not modelled. Here every Buffer made from a string has a buffer of its own, as long as its
  bytes, at offset 0 (the cases record such a buffer's bytes, not its offset or its buffer). Node does that for the
  empty string. It also gives a buffer of its own, at offset 0, to the Buffer of a string of 4,096 units or more, and
  of one of 1,024 units or more whose encoding's `byteLength(string)` is 4,096 or more, but that buffer is as long as
  the byteLength, which is more than the Buffer's bytes when the write stops early (hex at a character that is no
  digit, base64 with characters outside the alphabet or after a "="); its bytes past the written ones are not
  initialized. The Buffer of any other string is cut from an 8 KiB pool, at an offset that depends on everything the
  process allocated before. Only the encodings' writers that Buffer.from(string) uses and `toString("utf8")` and
  `("base64")` are ported, not the rest of Buffer.
- **Lengths.** `new Uint8Array(n)`, `new ArrayBuffer(n)` and a typed array from an array-like are made up to 2^32-1
  elements, whatever the memory, and panic above that with V8's RangeError for memory it cannot have ("Array buffer
  allocation failed"), before anything is allocated. The bound is the model's: V8 takes any length up to 2^53-1 and
  throws that error only when the allocation fails (Node v25.9.0 makes `new Uint8Array(2 ** 33)` on a machine with the
  memory, and throws for `2 ** 37` on one without).
- **Bytes.** A `[]byte` is a Uint8Array over a buffer of its own bytes: its `buffer` is a new `*jsvalue.ArrayBuffer`
  at each read (sharing the bytes, but not the same object twice), and a sub-slice of a larger array is not seen at its
  offset in it.
- **Strings.** A lone surrogate is held as its generalized UTF-8 (WTF-8), as the mdast-util-to-markdown port holds one;
  any other byte that is not valid UTF-8 reads as U+FFFD. A function's string is the model's (`function () { [native
  code] }`), not its source text; the cases leave such conversions out. A Go func has no `name` (`new Field(fn)` reads
  undefined where JavaScript reads the function's name).
- **is-array-buffer.** Its second clause (`Object.prototype.toString` is "[object ArrayBuffer]") also holds in
  JavaScript for an object whose `Symbol.toStringTag` is "ArrayBuffer" and for an ArrayBuffer of another realm; the
  model has neither, and no SharedArrayBuffer.
- **Prototypes.** querystring-parser's result and protocol-http's Fields model their prototype; elsewhere an assignment
  to "__proto__" (`resolveDefaultRuntimeConfig` with an algorithm id "__proto__", `ProviderError.from` of a source with
  an own enumerable "__proto__") creates no property and changes no prototype the model has. An assignment is kept on a
  `*jsvalue.Object` and on a host object with a Set method; on an array, a function or another Go value it is not
  (`getSmithyContext` makes a new object at each call on one, `setHttpHandler` on one does nothing), where JavaScript
  adds a property. The classes' prototypes are modelled as far as their methods: `constructor` reads Object's, a
  property a program adds to an instance is not kept (a ProviderError too: `error.statusCode = 500` is lost), and
  `HttpRequest`'s `clone` is a new function at each read. A method that an array, a typed array, a Set or a Map inherits
  reads as undefined when a port reads it as a property, `values` in `new Field` excepted.
- **Collections.** `forEach` of a Set or a Map visits the entries it held when the call started (JavaScript also
  visits entries added during the call).
- **Promises.** The async functions take the microtask queue they run on (`q`); an object whose `then` is a function is
  a thenable only when it is a `jspromise.Thenable` (internal/jspromise's limit).
- **Errors.** A ProviderError's `stack` is not modelled (it reads undefined unless assigned, and an assignment is kept
  as no enumerable property, as V8's own `stack` is); Node's errors are `*nodebuf.Error` and `*nodeurl.Error` (name,
  code, message; `*nodeurl.Error` also the input), whose string is their message.
- **Enums.** JavaScript's enum objects can be changed by a program (`AlgorithmId.SHA256 = "x"`, which
  getDefaultClientConfiguration's algorithmId would then return); Go constants cannot.
- **URLs.** A domain that is not all ASCII after percent-decoding, or that has a label starting with "xn--", needs
  UTS #46 (its mapping table, Punycode and validity rules), which is not ported: `nodeurl.Parse` and `ParseUrl` panic
  with `*nodeurl.Unsupported`, where Node gives the ASCII form or throws (the cases leave such URLs out, by asking Node).
  A URL object's other getters (username, password, host, origin, hash, searchParams) and its setters are not modelled;
  `new URL(input, base)` is not ported.
- **Endless inputs.** The browser `toBase64` of an object whose length is Infinity never returns, in Node as here
  (its string grows until memory runs out).

### Review notes (2026-12-07 to 2026-12-10)
The review read each original against its port (both builds of util-utf8 and util-base64, and dist-es against dist-cjs
line by line), ran its own cases through the oracle (probe sets of 455 and 9,676 cases, and 13,500 random programs of
providers and promises), compared `internal/nodebuf` and `internal/nodeurl` with Node's built-ins outside the
recordings, and ran the tests on every mechanical single-token change of the batch's code. The numbers above are the
batch's after it.

- **Where the ports differed** (fixed, with cases):
  - `internal/nodeurl` followed the URL Standard where Node does not: ".." keeps a file URL's only path segment when
    the segment starts with a drive letter ("file:///C:x/.." is "file:///C:x/" in Node v25.9.0, "file:///" by the
    standard's steps). It was the one kind of difference in 513,347 URLs (189 of them).
  - `Field.Remove` threw "this.values.filter is not a function" for a typed array (a `[]byte` too), which JavaScript
    filters; `Field.String` threw for a typed array among the values (it has an `includes`), and for an array that a
    host object's `map` returns (it has a `join`), and made what `join` returns a string (`ToString` returns it as it
    is); `new Field(array)` had an empty array for its values, where JavaScript reads the array's inherited `values`
    method.
  - `HttpRequest.clone` read each value of a host object's query twice (`Object.keys` reads none).
  - `ProviderError.HasOwnMessage` was false for an error made without a message to which `from` then assigned one.
  - `jsx.NewUint8Array` panicked "Invalid array length" past 2^32-1, which V8 does not say there; the comments said V8
    stops at 2^32, which was the porter's machine on the day (see the Lengths limit).
- **The cases' generator repeated itself.** Its `rnd` multiplied two 31-bit numbers as doubles; the product lost its
  low bits, and the sequence fell into a cycle of 10,466 values. Of the 400 "random" fromString cases 347 were
  distinct, of the 150 random fromBase64 strings 46, of the 1,500 random URLs 1,293. The checks "outside the
  recordings" that this section first reported used the same `rnd`: their 30,300 strings were 1,187 distinct ones,
  their 30,000 byte strings 8, their 60,000 URLs 1,618. The generator multiplies with `Math.imul` now; with nothing
  else changed, three of its 1,500 URLs showed the file-URL difference above.
- **A show step recorded nothing.** The oracle described a named value as a reference to itself, so 48 of the 60 show
  records were `{"$":"ref"}` of their own name: the bytes after a poke, a Field after its methods, a context after
  getSmithyContext were not compared. A show step now describes what the value holds, in the oracle and its Go twin.
  The oracle also reads a provider error's class from its prototype (an own "constructor" key that `from` copies hid
  it) and records an invalid URL's `input`.
- **Written but not recorded.** querystring-parser's "number 7 is not iterable (cannot read property
  Symbol(Symbol.iterator))" had no case (its scripted function was never called a fifth time); V8 says it, for every
  number tried.
- **Outside the recordings**, against Node v25.9.0 with an exact generator, and with no difference left:
  Buffer.from(string, encoding) over 60,000 strings of every encoding (lone surrogates, characters whose low byte is a
  base64 or hexadecimal digit, lengths about the pool's bounds), TextEncoder over a quarter of them, and
  `toString("utf8")`, TextDecoder and `toString("base64")` over 60,000 byte strings (101,847 distinct records in all);
  every sequence of one, two and three bytes and grids of four and five through both UTF-8 decoders, by SHA-256;
  513,347 distinct URLs through `new URL` (href, protocol, hostname, port, pathname, search, or the error with its
  input): 497,995 compared, the other 15,352 needing IDNA.
- **The mutation tool.** Its verdicts are strict as written (a timeout, and a run that ends without a failing test, are
  unexpected). Three of its texts occur more than once in their file, and two entries changed only the first
  occurrence while their names said more ("ucs2 is utf8" left three other returns of UCS-2; the scheme's lower-casing,
  its later letters): entries for the others were added. The nine changes it claimed equivalent hold, by reading and
  on a tree that runs the batch over Node's own results (the differentials above and 20,238 recorded cases).
- **Every single-token change.** The review made each change of 27 mechanical kinds (a comparison moved by one,
  `&&` for `||`, a constant changed, a condition made true or false, a statement removed, and so on) to the batch's 21
  Go files, 3,260 in all, and ran the batch's tests on each, in two passes (a sample of 698, then, after the cases that
  the sample asked for, the rest): 273 do not build, 2,719 failed a test, 17 ran into the time limit (a loop made
  endless) and 251 failed none. The two passes showed what the cases did not hold: an encoding name of nine units
  could be made base64url unseen; U+DBFF, U+DC00 and U+DFFF at the bounds of the surrogate ranges, and a high
  surrogate before U+E000, wherever surrogates are paired; the digit 9, the letters z and Z; a drive letter in a file
  URL's host position; U+001F in a domain; "[" in credentials; IPv4 parts and IPv4-in-IPv6 pieces of exactly 255;
  IPv6 addresses at the limits of "::" ("[1:2:3:4:5:6:7::8]" and "[::1:]" are refused, "[:]" must not be read past
  its end); base64 with six groups or more after a character outside the alphabets (Buffer's decoder counts its
  groups again there, and a wrong count lost the last of them); a typed array from a host object's `map`. Each has
  cases now, and what only Go reaches has API tests (`in` and method reads on the ports' own objects, nil typed
  pointers, the order of setUint8's checks, lengths at 2^53-1). None of these gaps hid a defect: the code passes every
  case and test added for them as it was. 181 changes still fail no test, and each was read. 173 pass every test:
  they are equivalent (the claims of the tool's header met again in other tokens; Go's `utf8.AppendRune` writing
  U+FFFD for a surrogate by itself; a check that a later check repeats; values returned beside a failure; sentinels;
  code of the standard that no input reaches, such as the step back at "path start" for a URL that is not special),
  or differ only for a nil pointer of a Go type, which no JavaScript value is, or cannot be told apart here (the
  2^32-1 bound moved by one, which a test would need 4 GB to see; `jsx`'s guard for NaN and the infinities in ToUint8,
  which another architecture needs). The other 8 remove the 2^32-1 bound, and the tests then allocate until the run's
  memory limit ends them, which is no failing test. The 243 of the second pass that ran to their end were also run
  over Node's own results (the differentials above and 22,047 recorded cases): 13 differ, each one of the gaps above,
  and the other 230 agree with Node on all of it. The tool
  has 291 mutations now (291 of 291 caught), and 12 changes claimed equivalent: the nine it had and three that
  the scans met (the IPv4 number parser's upper-case digits and "0X", which the lower-casing of a domain keeps from
  it, and "^" in the userinfo set, which the path set already has).
- **Memory.** A mechanical mutant can make a loop endless while it appends: one in `nodebuf.Units` took 63 GB of
  commit within minutes, in a test binary whose tests have no deadline. The watchdog beside it ended nothing (it had a
  fault then, found and fixed since: it saw no process, so "no kills" in a watchdog log of this review says nothing).
  The review's later runs were made in a job object that limits each process to 3 GB, which did act. None of the
  tool's mutations allocates so, and its header now advises a limit that the system enforces beside the watchdog.
- **Licences.** The twelve LICENSE files equal the tarballs' byte for byte, and `internal/nodebuf/LICENSE` equals
  Node v25.9.0's own (with LF line ends). LICENSING.md now says that nbytes is MIT in its own repository and is
  carried under Node's licence here, and that the Cloudflare-licensed part of `src/encoding_binding.cc` is not
  translated.
- **Not checked.** URLs whose domain needs IDNA (not ported); a platform other than windows/amd64 (vet passes for 386;
  `jsx`'s guard for NaN and the infinities in ToUint8 is what another architecture would need); allocations between
  2 GB and the 2^32-1 bound; the shared packages this batch stands on (`internal/js`, `jsvalue`, `jsop`, `jspromise`),
  reviewed with their own batches.

## small utilities, batch 3 (`pkgs/json-schema` with `links`, `domelementtype`, `domhandler`, `istanbul-lib-coverage`, `is-stream`, `bs58`, `base-x`, `yallist`, `fast-safe-stringify`, `natural-compare`, `jest-regex-util`, `emotion/memoize`, `emotion/utils`, `uint8array-extras`, `universalify`, `web-namespaces`, `module-details-from-path`, `strip-json-comments`, `sisteransi`, `json-stringify-safe`, `floating-ui/utils` with `dom`, and fast-deep-equal's `es6`, `react` and `es6/react`)
Twenty-one packages ported, each in its own package under `pkgs/` (a scoped package `@scope/name` in
`pkgs/scope/name`), and fast-deep-equal's three other builds added beside its "main" (which is unchanged). Two
packages of the batch have nothing to port: @standard-schema/spec 1.1.0 (its require build exports only `__esModule`,
its import build nothing; both recorded) and @tokenizer/token 0.3.0 (types only: `index.d.ts`, an empty "main", whose
require fails with MODULE_NOT_FOUND).

Licences: MIT but domelementtype and domhandler (BSD-2-Clause), istanbul-lib-coverage (BSD-3-Clause), yallist and
json-stringify-safe (ISC) and json-schema (AFL-2.1 OR BSD-3-Clause: the port takes the BSD-3-Clause option; its
`LICENSE`, the Dojo Foundation's text of both, has CRLF line ends and is kept byte for byte by `.gitattributes`). Each
tarball's licence file is copied as `LICENSE` byte for byte (base-x's is its `LICENSE.md`; subpackages of an entry
point have a copy), but natural-compare 1.4.0's: the tarball has none (its package.json says MIT, its index.js has an
`@license MIT License` header), and that header is kept at the top of its Go file. The dependencies are bs58's on
base-x 4.0.1 and domhandler's on domelementtype, both in the batch.

One oracle (`parity/oracle_small_utils_3.cjs`), one generator of cases (`tools/gen_small_utils_3_cases.cjs`), one case
language (`internal/smallutils3spec`, internal/smallutilsspec's through its `Ext` hook, which is unchanged) and one
mutation tool (`tools/mutate_small_utils_3.cjs`) cover the batch. The case language adds to batch 2's scripted
functions (which may now return their last argument or call it later), hosts and programs: constructors, streams,
ArrayBuffers, views and promises as values, and the program ops new, apply, method, iter, json, settle and drain (a
microtask queue run to its end, for universalify). The oracle runs the cases in a Linux process with no environment;
jest-regex-util's and module-details-from-path's again in processes whose `require('path').sep` is pinned to `/` and
to `\`; @emotion/utils's in one process per build (`--conditions` browser, edge-light, worker, workerd and module, a
global document, NODE_ENV production); and each call that never returns in a child process of its own with a 5-second
timeout, recorded as "never returned". Packages with import builds are imported too, and the oracle fails unless the
import build answers as the require build (`both`), but for domhandler, whose two builds differ (below) and are both
recorded.

New shared internal packages (no existing shared code changed):
- `internal/jsjson`: JSON.stringify(value, replacer, space) as V8 runs it, over the model's values: a replacer
  function called with the holder as this, a replacer array, space, toJSON, V8's TypeErrors (BigInt; a circular
  structure, with V8's description of the circle) and RangeError past `MaxDepth`. (jsvalue.JSONStringify, the
  replacer-less one of the React and preact ports, is unchanged.) Checked directly on 145 calls.
- `internal/jsglobal`: the global constructors (String, Number, Boolean, Object, Array, Date, RegExp, Map, Set, the
  typed arrays, ...) as values, a value's constructor as JavaScript reads it (`ConstructorOf`) and its
  Object.prototype.toString tag (`Tag`), for uint8array-extras, fast-deep-equal's es6 builds and json-schema. Checked directly on 78 calls
  (Object.prototype.toString and the constructor of 39 values of every kind).
- `internal/jsre`: a JavaScript regular expression without the u flag, as V8 parses and matches it, for json-schema's
  `pattern`: a copy of pathe's zeptomatch matcher (which stays as it is), extended with the flags d, g, s and y.
  Checked directly on 321 expressions.
- `pkgs/fast-deep-equal/internal/variant`: the deep equality of the four builds of fast-deep-equal but "main" (es6:
  Maps, Sets and ArrayBuffer views; react: a React element's `_owner` skipped).

Per package (the Go API; the exports and their identities are checked against the recording):
- json-schema 0.4.0: `Validate(instance, schema any) *jsvalue.Object` (also its `validate`), `CheckPropertyChange`,
  `MustBeValid`, `ValidateOptions` (its `_validate`), `Integer`; json-schema/lib/links: `GetLink`, `Substitute`,
  `CacheLinks`.
- domelementtype 2.3.0: `ElementType` (the enum object), its constants, `IsTag`.
- domhandler 5.0.3: `NewDomHandler(callback, options, elementCB any) *DomHandler` with the handler's methods, the node
  classes (`NewText`, `NewComment`, `NewProcessingInstruction`, `NewCDATA`, `NewDocument`, `NewElement`, ...),
  `IsTag`, `IsCDATA`, `IsText`, `IsComment`, `IsDirective`, `IsDocument`, `HasChildren`, `CloneNode` (the require
  build's) and `CloneNodeImport` (the import build's), `DefaultOptions`.
- istanbul-lib-coverage 3.2.2: `NewCoverageMap`, `NewFileCoverage`, `NewCoverageSummary` with their methods,
  `FindNearestContainer`, `AddHits`, `AddNearestContainerHits` (the package's `classes`).
- is-stream 2.0.1: `IsStream`, `Writable`, `Readable`, `Duplex`, `Transform`.
- base-x 4.0.1: `Base(alphabet any) *Codec` with `Encode`, `DecodeUnsafe`, `Decode`. bs58 5.0.0: `Module`, `Encode`,
  `DecodeUnsafe`, `Decode`.
- yallist 4.0.0: `New(args ...any) *Yallist` (also `create`) with the prototype's methods, `NewNode`.
- fast-safe-stringify 2.1.1: `Stringify(obj, replacer, spacer, options any) any`, `Stable` (also `stableStringify`).
- natural-compare 1.4.0: `NaturalCompare(a, b any) float64`, `Alphabet` (the original's `String.alphabet`).
- jest-regex-util 29.6.3: `EscapePathForRegex`, `EscapeStrForRegex`, `ReplacePathSepForRegex`, `Sep`, `ForSep(sep)`.
- @emotion/memoize 0.9.0: `Memoize(fn any) *jsfunc.Func`. @emotion/utils 1.4.2: `GetRegisteredStyles`, `RegisterStyles`,
  `InsertStyles` (a Node process's build, `Default`), `Browser`, `EdgeLight`, `Load(isBrowser bool) *Module`.
- uint8array-extras 1.5.0: its 18 functions (`IsUint8Array` ... `Includes`).
- universalify 2.0.1: `FromCallback(q, fn any) *Wrapper`, `FromPromise(q, fn any) *Wrapper`.
- web-namespaces 2.0.1: `WebNamespaces`. module-details-from-path 1.0.4: `ModuleDetailsFromPath`, `Sep`, `Load(sep)`.
- strip-json-comments 3.1.1: `StripJSONComments(jsonString, options any) string`.
- sisteransi 1.0.5: `Cursor`, `Scroll`, `Erase` (with `Lines`), `Beep`.
- json-stringify-safe 5.0.1: `Stringify(obj, replacer, spaces, cycleReplacer any) any`, `GetSerialize`.
- @floating-ui/utils 0.2.11: its 21 functions and constants (`Min`, `Max`, `Round`, `Floor`, `CreateCoords`, `Clamp`,
  `Evaluate`, `GetSide` ... `RectToClientRect`); `./dom`: its 20 functions (`GetNodeName` ...
  `GetFrameElement`) and `MaxDepth`.
- fast-deep-equal 3.1.3's `es6/index.js`, `react.js` and `es6/react.js`: `Equal(a, b any) bool` and `MaxDepth` in
  `pkgs/fast-deep-equal/es6`, `react` and `es6/react`.

### Known limits
- **@floating-ui/utils/dom: Node behaviour only.** The module is ported as it runs in Node: no window (typeof window
  is "undefined"), no Node, Element, HTMLElement or ShadowRoot classes, no CSS. So isNode, isElement, isHTMLElement
  and isShadowRoot are false for every value, getNodeName is "#document", isWebKit is false, and a function that falls
  back to the global window throws V8's ReferenceError. A process with a window (a browser, jsdom's globals) is not
  modelled (the code past each window check panics with an Error that says so). Whether to model one is for the owner,
  with the question of browser builds.
- **@emotion/utils.** One port of the three builds, parameterised by isBrowser (`Load`): Node's default build has no
  document, so it is the edge-light build; a document defined before the module loads (which makes the default build
  the browser one) is `Load(true)`. Checked in 8 processes (every condition, a document, NODE_ENV production).
- **domhandler: two builds.** cloneNode copies an element's attribs with Object.assign in the require build and with an
  object spread in the import build: they differ for an own `__proto__` key (Object.assign sets the copy's prototype,
  which the model does not hold, so the require build's clone of an own `__proto__` is left out of the recording).
  `CloneNode` is the require build's, `CloneNodeImport` the import build's. Calling a class without new has no Go form.
- **Calls that never return.** natural-compare with a string alphabet loops for ever on two strings that differ by
  trailing characters equal to the alphabet's first (the end of a string reads as indexOf('') = 0), and with the
  falsy alphabets null, false, 0 and ""; fast-deep-equal's es6 builds loop for ever on two distinct DataViews (their
  loop counts down from a length that a DataView does not have). The ports do the same; 8 such cases are recorded as
  "never returned" and run in child processes (`micromarkspec.NeverReturns`).
- **Sloppy code (json-stringify-safe, json-schema).** A this of undefined or null is `jsfunc.GlobalThis`; an
  assignment to a primitive does nothing in json-schema (sloppy) and throws V8's TypeError in @emotion/utils (strict).
- **universalify.** The microtask queue is a parameter (`q`): JavaScript has one queue, and a Go program passes the
  one it runs. This belongs with the owner's open question on asynchronous APIs. An unhandled rejection (a callback
  that throws inside fromPromise's then) is reported to q's UnhandledRejection where q has one (jsloop.Virtual's, as
  Node reports it), and otherwise panics in a microtask of its own, as Node's default raises it. A JavaScript object
  with a then method is not adopted as a promise.
- **base-x.** Math.log is fdlibm's `e_log.c` (V8's), translated in `log.go`, since Go's math.Log differs from V8's in
  the last bit for some alphabet lengths (14, 176, 185 and 220 among them), and the two ratios decide the sizes of the
  buffers (a size differs only where a length times the ratio is within that last bit of a whole number: no case of
  the recording or of the review's probes gives another result with math.Log, so only the direct checks of Math.log
  tell the two apart). It was translated from memory of fdlibm's source, not from a local copy; the recording checks
  it against V8's Math.log on 900 and more numbers of every range, on the ratio of every base from 0 to 255 and on
  20,000 bit patterns around its branches, and the review checked it on 3,352,464 more (below). Every product that
  feeds a sum is rounded first, so that a fused multiply-add cannot change the last bit (arm64, ppc64le, s390x,
  riscv64, amd64 with GOAMD64=v3). It is the routine that `pkgs/ieee754` translates too: the two should become one.
- **uint8array-extras.** TextDecoder's encodings are utf-8, utf-16le, utf-16be and windows-1252. The labels are Node
  v25.9.0's 228 (`labels.go`; the recording holds the encoding Node gives for each): the 190 labels of the 35 other
  encodings that Node decodes panic with an Error that says the encoding is not modelled, and the 6 of "replacement"
  throw Node's RangeError. atob is Node v25.9.0's forgiving Base64 with its DOMException and its two messages; it was
  first written from the specification as recalled, not from a local copy of Node's source, and the review checked it
  against Node's own atob on 3,098,035 strings (below). new Uint8Array of a plain object (its elements) is not modelled,
  nor is Node's Buffer (a subclass of Uint8Array, whose constructor is Buffer and whose tag is Uint8Array, which the
  original's tag check accepts).
- **fast-safe-stringify.** The parts for accessor properties are not ported: the model has no getters, so a replaced
  value is always assigned (replaceGetterValues is never called). Stringify and Stable share the module's lists, as
  the original does, and are not safe for use by several goroutines at once.
- **json-schema.** A host object stands for a Proxy of an object with no prototype: it has no hasOwnProperty and is
  no instance of Object; a for-in over one is not modelled. A schema's constructor type is checked with instanceof
  against internal/jsglobal's constructors; any other function has a prototype chain no value of the model has.
  Patterns use internal/jsre: the flags i, m, u and v, backreferences, lookbehinds, named groups and groups of
  modifiers ((?i:x)) are not modelled (Compile panics with an Error that says so, also where V8 would refuse a
  malformed one). A pattern that is a RegExp with the y flag keeps its lastIndex from one match to the next in
  JavaScript; the model's RegExp has none, and each match starts at 0. A Date's string depends on the time zone, so no
  case makes one.
- **Values (the model of internal/js).** As in batches 1 and 2: objects are converted to primitives by their string
  form (a host object too: "[object Object]", where the Proxy it stands for throws V8's TypeError after reads of
  valueOf and toString), a Go map or struct is an object with no own properties, symbol keys are all enumerable. The
  model has no prototypes: where JSON.stringify's replacer array names `__proto__`, JavaScript reads each object's
  prototype and internal/jsjson leaves the key out (an own `__proto__` property is written). Where an original
  calls a method of a value (split, replace, charAt, concat, reduce, subarray, toString, call, apply), a value with
  its own method of that name is not modelled (an *Error says so), and a value with none throws V8's TypeError.
- **Lone surrogates.** As in batch 2: an invalid UTF-8 byte is one U+FFFD unit.
- **sisteransi.** `erase.lines(count)` with a huge count: the general loop is the original's; the port has a fast
  path for an erase (the package's, or a copy with another line) and a number, with its own check of V8's string
  length limit (`maxStringLength`, a variable so that a test can
  lower it).
- **Cases left out of the generator** (not modelled, checked by API tests where there is a Go form): base-x's alphabet
  with its own charAt, module-details-from-path's file with its own split, jest-regex-util's string with its own
  replace, the require build's clone of an own `__proto__`, a Date's string in json-schema's messages.

### Verification
0 mismatches against the recording in both builds (17,059 call cases, 213 programs of 1,210 ops, 10 rows in pinned
processes, 8 calls that never return; the review added 1,631 of the calls and 2 of the programs); every case's function
and program is run by a test (`TestEveryCaseIsRun`, the hangs included); the oracle and the cases generator reproduce
their outputs byte for byte, and the recording holds no local path; gofmt, vet and the module's tests in both builds;
-race on the batch's packages in both builds. Before the review, `tools/mutate_small_utils_3.cjs` (267 mutations of the
21 ports, fast-deep-equal's three builds and its variant and internal/jsjson, jsglobal and jsre, each run in both builds
with the tests of the mutated package and of the batch's packages that import it) caught every mutation, and each of its
9 claimed equivalents survived (their reasons are in the tool's header), with no timeout (2026-12-07, run 3; the 2 GB
watchdog beside it watched nothing, as the last paragraph says, so that it ended no binary says nothing). After the
review it has 336 mutations: see the Review notes. Run 1 found 21 mutations that did not build, 2 that made
natural-compare loop in the test process (its parity calls now fail after a minute), 5 equivalents, a claimed equivalent
that a test catches, a change whose text hit a comment, 4 changes to fdlibm's log that its values did not tell apart,
and 21 that wanted a case or a test: among them floating-ui/utils/dom's page mocks, whose body did not lead to its
window (so getOverflowAncestors never got past it), React elements whose $$typeof was not one registered symbol (so the
react builds never reached `_owner`), and internal/jsglobal, which had no cases of its own. Run 2 found 2 more
equivalents (one of them in fdlibm's log), a yallist case that a change made cyclic, 2 cases that still did not reach
their branch, and 2 log changes below the last bit, which were replaced (with ln2Lo's, which the new bit patterns did
catch) by changes that move the result.

These runs were made before the batch was rebased onto main (the reviewed shared-code fixes and the reviewed batch 1,
whose review changed internal/smallutilsspec: a symbol can be named) and onto the rebased batch 2. After the rebase
(2026-12-07), at this batch's tip: gofmt, vet and the module's tests in both builds; at the end of the rebased chain,
with batch 4 on top: the oracle reproduces the recording byte for byte, and the full run of
`tools/mutate_small_utils_3.cjs` caught 267 of 268 mutations, with its 8 claimed equivalents surviving (batch 4 made one
claimed equivalent, "jsre: lazy quantifiers greedy", a mutation that its tests catch); the 2 GB watchdog of that day
watched nothing either. The one left, "emotion: undefined styles added", ended after three seconds without a failing
test, in the second in which Windows logged a low virtual memory condition (a test binary of other work on the machine
used 46 GB of virtual memory); run again alone four times, it was caught each time. No case of this batch gives a `sym`
an id (the symbols it names are batch 2's `symx`), so batch 1's named symbols change none of its cases.

On 2026-12-10 the batch was rebased again, onto main at the reviewed batch 2 (whose review changed batch 2's ports,
internal/jslocale's checks of long tags and its recordings, but no exported signature, and neither internal/jsfunc
nor internal/jssort). The runs above, and the checks after the first rebase, were made before it. After it, at this
batch's tip: gofmt, vet and the module's tests in both builds, and the oracle reproduces the recording byte for byte;
with batch 4 on top, the full run of `tools/mutate_small_utils_3.cjs` caught 268 of 268 mutations, with its 8 claimed
equivalents surviving, under the 2 GB watchdog as fixed that day, which ended none of its binaries. Until that day
the watchdog listed no process at all (tasklist rejected its filter), so where the runs above say that it ended no
binary, none was watched. The ledger's fast-deep-equal row keeps batch 2's reviewed count of the "main" (2,964 calls)
and its mark of review, with this batch's builds after them.

### Review notes
- Pre-push review (Fable 5.2, 2026-12-10), after the batch was rebased onto the reviewed batch 2, against a fresh
  extraction of the 24 tarballs, each into its own empty directory (their SHA-512 are the lockfile's). The 25
  `LICENSE` files the batch adds are the tarballs' licence files byte for byte, compared as git blobs (json-schema's
  with its CRLF line ends, twice); each tarball has one licence file, and natural-compare's and @tokenizer/token's
  have none. Before any change, the tool at this batch's own tip caught 267 of 267 with its 9 claims surviving, and
  the cases generator and the oracle (Node v25.9.0 on that extraction) reproduced the two committed files byte for
  byte, also with FORCE_COLOR, NO_COLOR, CI, TERM, NODE_ENV, LANG, TZ and `NODE_OPTIONS=--conditions=development` set
  and from another directory. After the last change they reproduce the new files, and the numbers of README and of
  this section are those of the new cases.
- What was written from memory, against Node itself (built-ins only, nothing of the tarballs):
  - base-x's `log.go` on 3,352,464 values (every power of two and its neighbours, the thresholds of fdlibm's
    branches at every exponent, 300,000 subnormal numbers, 2,700,000 random ones): V8's bits on every one in the
    default build, as main's translation of the same routine in `pkgs/ieee754` has; Go's own math.Log differs on
    319,766. But it was not safe against fused multiply-add, though its header said so: four products that feed a sum
    were not rounded first, and built with GOAMD64=v3 it differed from V8 on 562 of those values (32 of the
    recording's 20,000). They are rounded now, as in ieee754's (and the two sizes in `basex.go`), and both builds
    agree with V8 on all of them. The two translations are one algorithm and should become one package.
  - uint8array-extras' atob on every string of up to 5 units over 19 representatives (the alphabet, both paddings,
    each ASCII whitespace, a vertical tab, NUL, a no-break space, Latin-1 and other characters) and of 6 to 8 over 5,
    3,098,035 strings: 10,225 differed, all of one kind. Node v25.9.0 (simdutf's decoder) says "The string to be
    decoded is not correctly encoded." for one character more than whole groups of four whatever padding follows it;
    the port, written after Node's older JavaScript atob, said "Invalid character" where padding followed. The
    package reaches it by its own padding: `base64ToUint8Array("A ")`. Fixed; none differ.
  - its decoders on 1,665,187 byte sequences: utf-8 (every sequence of up to 4 bytes over 26 representatives, of 5
    and 6 over 9) and windows-1252 agreed; utf-16 gave two U+FFFD where Node gives one for a lead surrogate that ends
    the whole units with an odd byte after it (16,640 of 599,186 sequences). Fixed; none differ.
  - its labels: Node's own table (lib/internal/encoding.js as the binary carries it, read as data) has 228 labels of
    40 encodings, and its TextDecoder was asked about each. The port knew the 32 labels of its four encodings and 47
    others as "not modelled"; the 143 others that Node decodes (l2, latin5, cp1250, tis-620, x-sjis, ms932) got
    Node's RangeError 'The "l2" encoding is not supported' from it, a statement about Node that is false, and five
    of the six labels of "replacement" an error that named the label, where Node's names the encoding. `labels.go`
    is Node's table now, and the recording holds what `new TextDecoder(label).encoding` is for each label.
- internal/jsjson against V8: 2,500 random values (keys of every kind: indices in every order, the empty name,
  quotes, line separators; numbers of every form; dates beyond year 9999; typed arrays, Maps, RegExps) with replacers
  and spaces of every kind, every character below U+0100 in a string, inherited properties named by a replacer array,
  and 12 circles through arrays, long chains and inner objects in 5 forms each. One difference: a space that is a
  number between 0 and 1 is, in V8, a gap of no spaces (line breaks and ": ", no indentation), where the
  specification has no gap; fixed. One limit, stated above: a replacer array that names `__proto__`.
- internal/jsre against V8: 118 expressions (Annex B's forms among them: braces that make no quantifier, octal and
  identity escapes, classes with escapes at the ends of a range, quantified lookaheads) on 49 strings, 379 calls
  with the flags d, g, s and y: no difference in what matches or in a SyntaxError's message, but that a lookbehind, a
  named group and a group of modifiers, which V8 accepts, were its SyntaxError "Invalid group" here. They are Errors
  that say what is not modelled now (limits, above). The 51 expressions of the recording had no working `*`
  quantifier (a change that made the star no quantifier passed every test), no quantifier or escape that ends early
  and no decimal escape after groups that capture nothing: the recording has 321 now (an expression with its flags;
  357 calls).
- Checked outside the recording, against the originals in Node: 119,030 calls (the recording's own 15,428 among
  them), made in the case language by a generator kept outside the repository and recorded by the repository's
  oracle: seeded random inputs (7,800 calls of natural-compare without a string alphabet, 6,000 strings for
  strip-json-comments with and without its option, 8,928 calls of base-x with alphabets of every length and 4,000 of
  bs58, 3,000 pairs through each of fast-deep-equal's four builds, 700 graphs with shared and circular references
  through the three safe stringifiers, 48,938 calls of uint8array-extras, 3,291 of json-schema) and cases aimed at
  what the reading of each port against its original had left in doubt. A part of them is in the recording now.
- Differences from the originals that the probes and the reading found, fixed (with the ones above):
  - sisteransi wrote a count that is an array by its string in V8's RangeError ("Invalid count value: -1" for
    `nextLine([-1])`); V8 writes "[object Array]". Its loop of `erase.lines` for a number took the line of the
    package's erase, not of the erase it was called on (a Go program's copy with another line), and nothing checked
    the length where `cursor.left` is added last.
  - json-schema's instanceof read the value's `constructor` for the classes Uint8Array, ArrayBuffer and Promise (a
    read that a host object logs, and an own property that made any object an instance); it goes by the value's kind.
  - @emotion/utils read `registered[className]` a second time before `registeredStyles.push`; JavaScript reads the
    function first.
  - fast-safe-stringify's stable walk let an error of reading a value's toJSON through; the original catches it and
    leaves the value alone.
  - universalify's fromCallback wrapper could write its callback into the slice of the Go caller's arguments.
- The mutation tool. Its 9 equivalence claims were tried by analysis and against the probes' recording. One was
  false before the fix above (sisteransi's general loop gave another line than the loop of erase for an erase with
  another line) and holds now; the others hold. Three texts occurred twice in their files, so that the second place
  was not mutated (base-x's DataView, the stable walk's two limits): each has its own mutation now. A mechanical
  scan (621 single-token changes, a seeded sample over the batch's 27 files, each run against the tests of its
  package and of the batch's packages that import it) found what no case told apart, and the cases and tests were
  added: natural-compare's position past a number of several digits (no case had equal numbers with more after
  them), internal/jsjson's replacer items of other kinds and the depth of nested arrays, utf-8's bounds of the
  second byte after each lead byte, windows-1252's table beyond the euro, a total length that is no number, the
  names of Object.prototype as sides of @floating-ui/utils, the words of ./dom's two expressions, its bound on a
  chain of frames, istanbul-lib-coverage's statement that the map lacks and its arithmetic on a BigInt, domhandler's
  attribs of other kinds, and json-schema's instanceof, which no case had asked of an instance. The tool has
  336 mutations now.
- Export conditions. Each package.json's `main`, `module` and `exports` were read, and the builds compared as text:
  @emotion/utils' browser build is its default build with a document and its edge-light build the default without
  one; @emotion/memoize's development and production builds are one text; @floating-ui/utils' `.esm.js` and `.mjs`
  are the same bytes for both entry points, and its UMD files differ from them by the wrapper and the exports;
  domhandler's two builds differ in cloneNode's copy of attribs (above) and in nothing else that a call can see.
- After these changes, at the batch's tip: gofmt, vet and the module's tests in both builds; the generator and the
  oracle reproduce the new files byte for byte, also in the noisy environment; and the full run of
  `tools/mutate_small_utils_3.cjs` caught 336 of 336 mutations, with its 9 claimed equivalents surviving, no timeout,
  and no binary ended by the 2 GB watchdog (the corrected one, which lists the processes). The review's runs before
  it ended one binary of other work on the machine and none of this batch's.
- Not checked: another operating system, a 32-bit build, or another architecture than amd64 by running (the
  logarithm's rounding was tried with GOAMD64=v3 on this machine); istanbul-lib-coverage, yallist, domhandler's
  handler and the second half of json-schema's validator were read in part only, and rest on the recording, on the
  random probes and on the scan.
