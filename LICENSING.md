# Licensing

This repository contains **translations** of third-party open-source code. There is no single licence
for the whole repository:

- Each directory under `pkgs/` is a translation of the npm package of the same name and is distributed
  under that package's original licence, which is included as `LICENSE` in that directory together with
  the original copyright notice. A scoped package `@scope/name` is in `pkgs/scope/name` (Go import paths
  cannot contain `@`); subpackages for other entry points of a package (such as `react-dom/server` or
  `opentelemetry/semantic-conventions/incubating`) carry a copy of the same `LICENSE`.
- `pkgs/opentelemetry/api`, `core` and `semantic-conventions` (with `incubating`) translate
  @opentelemetry/api 1.9.0, @opentelemetry/core 2.11.0 and @opentelemetry/semantic-conventions 1.40.0,
  which are under the Apache License 2.0 (Copyright The OpenTelemetry Authors). None of the three tarballs
  ships a `NOTICE` file. As Apache-2.0 §4(b) requires for modified files, every Go file of these packages
  carries the original copyright line and SPDX identifier and states that it was translated to Go by the
  npmgo contributors, from which original files; the generated semantic-conventions files say they were
  generated from the original module by `tools/gen_semconv.cjs`, and their documentation comments are the
  original's.
- `pkgs/babel/types`, `pkgs/babel/helper-validator-identifier` and `pkgs/babel/helper-string-parser` translate
  @babel/types 7.29.0, @babel/helper-validator-identifier 7.28.5 and @babel/helper-string-parser 7.27.1, which are under the
  MIT licence (Copyright (c) 2014-present Sebastian McKenzie and other contributors); each directory has the package's
  `LICENSE`, and every translated Go file carries the copyright line and names the original files it translates (the few
  written for the port, such as the JavaScript object model, say so). The generated files (`*_gen.go` of
  `pkgs/babel/types`, `data.go` of helper-validator-identifier) are generated from the original packages by
  `tools/gen_babel_types.cjs` and `tools/gen_babel_identifier.cjs` and carry the same notice.
- `pkgs/preact` and its subpackages for the other entry points (`hooks`, `compat`, `compat/scheduler`, `jsx-runtime`,
  `test-utils`, `debug`, `devtools`) translate preact 10.28.4, which is under the MIT licence (Copyright (c)
  2015-present Jason Miller); each directory has the package's `LICENSE`, and every translated Go file carries the
  copyright line and names the original files it translates (the few written for the port, such as the property
  access of vnodes and components, say so). Two pieces of preact come from elsewhere, as its sources say; the tarball
  carries no notice for them, and theirs are reproduced at the top of the Go files: `compat`'s `useSyncExternalStore`
  is taken from React's use-sync-external-store shim (MIT, Copyright (c) Meta Platforms, Inc. and affiliates), in
  `pkgs/preact/compat/compat.go`, and `debug`'s `checkPropTypes` is adapted from prop-types (MIT, Copyright (c)
  2013-present, Facebook, Inc.), in `pkgs/preact/debug/debug.go`.
- `pkgs/micromark-util-types`, `pkgs/micromark-util-symbol` and `pkgs/micromark-util-character` translate
  micromark-util-types 2.0.2, micromark-util-symbol 2.0.1 and micromark-util-character 2.1.1, which are under the MIT
  licence (Copyright (c) Titus Wormer); each directory has the package's `LICENSE`, and every translated Go file
  carries the copyright line and names the original files it translates. The generated files (`tables.go` of
  micromark-util-symbol, with the original's comments, and `data.go` of micromark-util-character) are generated from
  the original packages by `tools/gen_micromark.cjs` and carry the same notice.
- `pkgs/dequal` (with `pkgs/dequal/lite`), `pkgs/devlop`, `pkgs/character-entities` and
  `pkgs/decode-named-character-reference` translate dequal 2.0.3 (MIT, Copyright (c) Luke Edwards), devlop 1.1.0 (MIT,
  Copyright (c) 2023 Titus Wormer), character-entities 2.0.2 (MIT, Copyright (c) 2015 Titus Wormer) and
  decode-named-character-reference 1.3.0 (MIT, Copyright (c) Titus Wormer); each directory has the package's `LICENSE`
  (`pkgs/dequal/lite` a copy of dequal's), and every translated Go file carries the copyright line and names the
  original files it translates. character-entities' `table.go` is generated from the original package by
  `tools/gen_entities.cjs` and carries the same notice. The JavaScript value types added to `internal/jsvalue` for
  dequal (`builtins.go`) and `pkgs/dequal/internal/jsops`, the JavaScript operations dequal performs on them, are
  written for this project (the last item below).
- `pkgs/micromark-util-encode`, `pkgs/micromark-util-html-tag-name`, `pkgs/micromark-util-normalize-identifier`,
  `pkgs/micromark-util-decode-numeric-character-reference`, `pkgs/micromark-util-decode-string`,
  `pkgs/micromark-util-sanitize-uri` and `pkgs/micromark-util-classify-character` translate micromark-util-encode 2.0.1,
  micromark-util-html-tag-name 2.0.1, micromark-util-normalize-identifier 2.0.1,
  micromark-util-decode-numeric-character-reference 2.0.2, micromark-util-decode-string 2.0.1,
  micromark-util-sanitize-uri 2.0.1 and micromark-util-classify-character 2.0.1, which are under the MIT licence
  (Copyright (c) Titus Wormer); each directory has the package's `LICENSE`, and every translated Go file carries the
  copyright line and names the original files it translates.
- `pkgs/micromark-util-chunked`, `pkgs/micromark-util-resolve-all`, `pkgs/micromark-util-combine-extensions` and
  `pkgs/micromark-util-subtokenize` translate micromark-util-chunked 2.0.1, micromark-util-resolve-all 2.0.1,
  micromark-util-combine-extensions 2.0.1 and micromark-util-subtokenize 2.1.0, which are under the MIT licence
  (Copyright (c) Titus Wormer); each directory has the package's `LICENSE`, and every translated Go file carries the
  copyright line and names the original files it translates.
- `pkgs/micromark`, `pkgs/micromark-core-commonmark`, `pkgs/micromark-factory-space`,
  `pkgs/micromark-factory-whitespace`, `pkgs/micromark-factory-label`, `pkgs/micromark-factory-title` and
  `pkgs/micromark-factory-destination` translate micromark 4.0.2 (all but micromark/stream),
  micromark-core-commonmark 2.0.3 and the micromark-factory packages 2.0.1, which are under the MIT licence
  (Copyright (c) Titus Wormer); each directory has the package's `LICENSE`, and every translated Go file carries the
  copyright line and names the original files it translates. The CommonMark specification's examples
  (commonmark-spec, CC-BY-SA-4.0) were used only as an uncommitted check during development, and are not copied into
  this repository. A few trivial strings of a few characters (such as `===`, `>`, `*`, `- a`, `<>` and a code fence)
  appear in comments and tests because they are what the code handles, and happen to equal whole examples.
- `pkgs/unist-util-is`, `pkgs/unist-util-visit-parents` (with `pkgs/unist-util-visit-parents/do-not-use-color`) and
  `pkgs/unist-util-visit` translate unist-util-is 6.0.1 (MIT, Copyright (c) 2015 Titus Wormer),
  unist-util-visit-parents 6.0.2 (MIT, Copyright (c) 2016 Titus Wormer) and unist-util-visit 5.1.0 (MIT, Copyright (c)
  2015 Titus Wormer); each directory has the package's `LICENSE` (`do-not-use-color` a copy of
  unist-util-visit-parents'), and every translated Go file carries the copyright line and names the original files it
  translates. `internal/jsop`, the JavaScript operators they need, and `internal/unistspec`, their tests' case
  interpreter, are written for this project (the last item below).
- `pkgs/mdast-util-from-markdown`, `pkgs/mdast-util-to-string` and `pkgs/unist-util-stringify-position` translate
  mdast-util-from-markdown 2.0.3 (MIT, Copyright (c) Titus Wormer), mdast-util-to-string 4.0.0 (MIT, Copyright (c)
  2015 Titus Wormer) and unist-util-stringify-position 4.0.0 (MIT, Copyright (c) 2016 Titus Wormer); each directory
  has the package's `LICENSE`, and every translated Go file carries the copyright line and names the original files it
  translates. `Token.Spread` in `pkgs/micromark-util-types` translates the field mdast-util-from-markdown's
  `index.d.ts` declares on that package's Token. `internal/mdastspec`, their tests' case language, is written for this
  project (the last item below). The CommonMark specification's examples (commonmark-spec, CC-BY-SA-4.0) were used
  only as an uncommitted check during development, and are not copied into this repository.
- `pkgs/zwitch`, `pkgs/longest-streak`, `pkgs/mdast-util-phrasing` and `pkgs/mdast-util-to-markdown` translate zwitch
  2.0.4 (MIT, Copyright (c) 2016 Titus Wormer), longest-streak 3.1.0 (MIT, Copyright (c) 2015 Titus Wormer),
  mdast-util-phrasing 4.1.0 (MIT, Copyright (c) 2017 Titus Wormer, Copyright (c) 2017 Victor Felder) and
  mdast-util-to-markdown 2.1.2 (MIT, Copyright (c) Titus Wormer); each directory has the package's `LICENSE`, and every
  translated Go file carries the copyright line and names the original files it translates. `strings.go` in
  `pkgs/mdast-util-to-markdown` (JavaScript's string operations over Go strings) and `internal/tomarkdownspec`, the
  tests' case language, are written for this project (the last item below). The batch's recording
  (`parity/mdast-to-markdown/expected.json`) holds five serializer outputs of trivial trees, 1 to 7 characters each
  (`*`, `>`, an empty fenced code block and two one-letter code spans), that happen to equal whole CommonMark
  examples; nothing else from the specification is in it.
- `pkgs/slash`, `pkgs/picocolors`, `pkgs/clsx` (with `pkgs/clsx/lite`), `pkgs/strip-ansi`, `pkgs/ansi-regex`,
  `pkgs/nullthrows`, `pkgs/invariant`, `pkgs/escape-html`, `pkgs/base64-js`, `pkgs/is-glob`, `pkgs/is-extglob`,
  `pkgs/string-width`, `pkgs/emoji-regex`, `pkgs/is-fullwidth-code-point`, `pkgs/jest-get-type`, `pkgs/extend` and
  `pkgs/flow-enums-runtime` translate slash 3.0.0, strip-ansi 6.0.1, ansi-regex 5.0.1, string-width 4.2.3 and
  is-fullwidth-code-point 3.0.0 (MIT, Copyright (c) Sindre Sorhus), picocolors 1.1.1 (ISC, Copyright (c) 2021-2024
  Oleksii Raspopov, Kostiantyn Denysov, Anton Verinov), clsx 2.1.1 (MIT, Copyright (c) Luke Edwards), nullthrows 1.1.1
  (MIT, Copyright (c) 2016 Andres Suarez), invariant 2.2.4 (MIT, Copyright (c) 2013-present, Facebook, Inc.),
  escape-html 1.0.3 (MIT, Copyright (c) 2012-2013 TJ Holowaychuk, Copyright (c) 2015 Andreas Lubbe, Copyright (c) 2015
  Tiancheng "Timothy" Gu), base64-js 1.5.1 (MIT, Copyright (c) 2014 Jameson Little), is-glob 4.0.3 (MIT, Copyright (c)
  2014-2017, Jon Schlinkert), is-extglob 2.1.1 (MIT, Copyright (c) 2014-2016, Jon Schlinkert), emoji-regex 8.0.0 (MIT,
  Copyright Mathias Bynens), jest-get-type 29.6.3 (MIT, Copyright (c) Meta Platforms, Inc. and affiliates), extend
  3.0.2 (MIT, Copyright (c) 2014 Stefan Thomas) and flow-enums-runtime 0.0.6 (MIT, Copyright (c) Facebook, Inc. and its
  affiliates); each directory has the package's licence file as `LICENSE` (emoji-regex's is its `LICENSE-MIT.txt`, and
  `pkgs/clsx/lite` has a copy of clsx's), and every translated Go file carries the copyright line and names the original
  files it translates. emoji-regex's `regex.go` is generated from the original package by `tools/gen_emoji_regex.cjs`
  and carries the same notice. `internal/jsregexp`, the RegExp object of ansi-regex and emoji-regex, and
  `internal/smallutilsspec`, the tests' case language, are written for this project (the last item below).
- `pkgs/fast-deep-equal`, `pkgs/content-type`, `pkgs/once`, `pkgs/wrappy`, `pkgs/encodeurl`, `pkgs/classnames` (with
  `bind`, `dedupe` and `internal/tostring`), `pkgs/isarray`, `pkgs/statuses`, `pkgs/comma-separated-tokens`,
  `pkgs/space-separated-tokens`, `pkgs/punycode`, `pkgs/deepmerge`, `pkgs/normalize-path`, `pkgs/ieee754`,
  `pkgs/escape-string-regexp`, `pkgs/object-assign`, `pkgs/range-parser`, `pkgs/fast-json-stable-stringify`,
  `pkgs/camelcase`, `pkgs/pathe` (with `utils` and its internal packages) and `pkgs/eventemitter3` translate
  fast-deep-equal 3.1.3 (MIT, Copyright (c) 2017 Evgeny Poberezkin), content-type 1.0.5 (MIT, Copyright (c) 2015 Douglas
  Christopher Wilson), once 1.4.0 and wrappy 1.0.2 (ISC, Copyright (c) Isaac Z. Schlueter and Contributors), encodeurl
  2.0.0 (MIT, Copyright (c) 2016 Douglas Christopher Wilson), classnames 2.5.1 (MIT, Copyright (c) 2018 Jed Watson),
  isarray 2.0.5 (MIT, Copyright (c) 2013 Julian Gruber), statuses 2.0.2 (MIT, Copyright (c) 2014 Jonathan Ong, Copyright
  (c) 2016 Douglas Christopher Wilson), comma-separated-tokens 2.0.3 and space-separated-tokens 2.0.2 (MIT, Copyright
  (c) 2016 Titus Wormer), punycode 2.3.1 (MIT, Copyright Mathias Bynens), deepmerge 4.3.1 (MIT, Copyright (c) 2012 James
  Halliday, Josh Duff, and other contributors), normalize-path 3.0.0 (MIT, Copyright (c) 2014-2018, Jon Schlinkert),
  ieee754 1.2.1 (BSD-3-Clause, Copyright 2008 Fair Oaks Labs, Inc.), escape-string-regexp 4.0.0 and object-assign 4.1.1
  and camelcase 6.3.0 (MIT, Copyright (c) Sindre Sorhus), range-parser 1.2.1 (MIT, Copyright (c) 2012-2014 TJ
  Holowaychuk, Copyright (c) 2015-2016 Douglas Christopher Wilson), fast-json-stable-stringify 2.1.0 (MIT, Copyright (c)
  2017 Evgeny Poberezkin, Copyright (c) 2013 James Halliday), pathe 2.0.3 (MIT, Copyright (c) Pooya Parsa and Daniel
  Roe; its licence file also holds Node.js's notice and that of the zeptomatch it bundles, MIT, Copyright (c)
  2023-present Fabio Spampinato, whose bundle also holds grammex by the same author, for which the tarball carries no
  separate notice) and eventemitter3 5.0.4 (MIT, Copyright (c) 2014 Arnout Kazemier); each directory has the package's
  licence file as `LICENSE` (subpackages of an entry point a copy), and every translated Go file carries the copyright
  line and names the original files it translates. `pkgs/camelcase/tables.go` is generated from Node by
  `tools/gen_camelcase.cjs`.
- `pkgs/ieee754/log.go` is translated from fdlibm's `e_log.c`, which V8 uses for `Math.log` (Copyright (C) 1993 Sun
  Microsystems, Inc.; use, copying, modification and distribution freely granted provided the notice is preserved);
  its notice is reproduced at the top of that file, as `internal/jsnum/fdlibm.go` has it (below).
- `internal/jssort` translates V8's TimSort (`third_party/v8/builtins/array-sort.tq` of V8 14.1.146.11, the V8 of
  Node v25.9.0), which is under the PSF License Agreement (Copyright (c) 2001-2018 Python Software Foundation), kept as
  its `LICENSE`; V8's own licence (BSD-3-Clause, Copyright 2014 the V8 project authors) is kept as `LICENSE-V8`.
- `internal/jslocale` translates ICU 78.2's language-sensitive case mappings (`ucase.cpp`) and Greek uppercasing
  (`ustrcase.cpp`, with its data in `greek.go`), under the Unicode License V3 (Copyright © 2016 and later Unicode, Inc.
  and others), kept as its `LICENSE`, and V8's checks of language tags (`js-locale.cc`, `intl-objects.cc`), under V8's
  licence, kept as `LICENSE-V8`; its `tables.go` is generated from Node by `tools/gen_camelcase.cjs`. The rest of it is
  written for this project.
- `internal/jsfunc` and `internal/smallutils2spec` are written for this project (the last item below).
- `pkgs/smithy/types`, `is-array-buffer`, `util-buffer-from`, `util-utf8` (with `browser`), `util-base64` (with
  `browser`), `util-middleware`, `property-provider`, `protocol-http`, `querystring-parser` and `url-parser` translate
  @smithy/types 4.13.0, @smithy/is-array-buffer 4.2.2, @smithy/util-buffer-from 4.2.2, @smithy/util-utf8 4.2.2,
  @smithy/util-base64 4.3.2, @smithy/util-middleware 4.2.11, @smithy/property-provider 4.2.11, @smithy/protocol-http
  5.3.11, @smithy/querystring-parser 4.2.11 and @smithy/url-parser 4.2.11, which are under the Apache License 2.0
  (Copyright Amazon.com, Inc. or its affiliates; the years differ by package). None of the ten tarballs ships a
  `NOTICE` file. Each directory has its package's `LICENSE` byte for byte (the browser subpackages a copy of theirs),
  and, as Apache-2.0 §4(b) requires for modified files, every Go file carries the package's copyright line and SPDX
  identifier and states that it was translated to Go by the npmgo contributors, from which original files.
- `internal/nodebuf/` translates parts of Node.js v25.9.0 (`lib/buffer.js`, `lib/internal/encoding.js`,
  `src/string_bytes.cc`, `src/encoding_binding.cc` and `deps/nbytes`) and is distributed under the Node.js licence in
  `internal/nodebuf/LICENSE` (Node's own `LICENSE` file at v25.9.0, with its line ends as LF); its `units.go` is
  written for this project (the last item below).
  - nbytes is a library of the Node.js project that has a repository of its own, where it is under the MIT licence.
    Node's `LICENSE` has no entry of its own for `deps/nbytes`, so the functions translated from it (`Base64Decode`,
    `Base64DecodeGroupSlow`, `Base64DecodedSize`, `HexDecode` and their tables) are carried under Node's licence, as
    Node ships them.
  - Of `src/encoding_binding.cc`, only `EncodeUtf8String` and `DecodeUTF8` are translated. The file also holds code
    adapted from Cloudflare's workerd under the Apache License 2.0 (`findBestFit` and its helpers, which `EncodeInto`
    uses): none of that is translated.
- `pkgs/json-schema` (with `links`), `pkgs/domelementtype`, `pkgs/domhandler`, `pkgs/istanbul-lib-coverage`,
  `pkgs/is-stream`, `pkgs/bs58`, `pkgs/base-x`, `pkgs/yallist`, `pkgs/fast-safe-stringify`, `pkgs/natural-compare`,
  `pkgs/jest-regex-util`, `pkgs/emotion/memoize`, `pkgs/emotion/utils`, `pkgs/uint8array-extras`, `pkgs/universalify`,
  `pkgs/web-namespaces`, `pkgs/module-details-from-path`, `pkgs/strip-json-comments`, `pkgs/sisteransi`,
  `pkgs/json-stringify-safe`, `pkgs/floating-ui/utils` (with `dom`) and `pkgs/fast-deep-equal`'s `es6`, `react`,
  `es6/react` and `internal/variant` translate json-schema 0.4.0 (Copyright (c) 2005-2015, The Dojo Foundation; dual
  licensed AFL-2.1 OR BSD-3-Clause, and this translation is distributed under the BSD-3-Clause option; its licence file
  holds both texts and is kept byte for byte, CRLF line ends included), domelementtype 2.3.0 and domhandler 5.0.3
  (BSD-2-Clause, Copyright (c) Felix Böhm), istanbul-lib-coverage 3.2.2 (BSD-3-Clause, Copyright 2012-2015 Yahoo!
  Inc.), is-stream 2.0.1, strip-json-comments 3.1.1 and uint8array-extras 1.5.0 (MIT, Copyright (c) Sindre Sorhus),
  bs58 5.0.0 (MIT, Copyright (c) 2018 cryptocoinjs), base-x 4.0.1 (MIT, Copyright (c) 2018 base-x contributors,
  Copyright (c) 2014-2018 The Bitcoin Core developers; its `LICENSE.md` kept as `LICENSE`), yallist 4.0.0 and
  json-stringify-safe 5.0.1 (ISC, Copyright (c) Isaac Z. Schlueter and Contributors), fast-safe-stringify 2.1.1 (MIT,
  Copyright (c) 2016 David Mark Clements, Copyright (c) 2017 David Mark Clements & Matteo Collina, Copyright (c) 2018
  David Mark Clements, Matteo Collina & Ruben Bridgewater), jest-regex-util
  29.6.3 (MIT, Copyright (c) Meta Platforms, Inc. and affiliates), @emotion/memoize 0.9.0 and @emotion/utils 1.4.2 (MIT,
  Copyright (c) Emotion team and other contributors), universalify 2.0.1 (MIT, Copyright (c) 2017, Ryan Zimmerman),
  web-namespaces 2.0.1 (MIT, Copyright (c) 2016 Titus Wormer), module-details-from-path 1.0.4 (MIT, Copyright (c)
  2016-2025 Thomas Watson Steen), sisteransi 1.0.5 (MIT, Copyright (c) 2018 Terkel Gjervig Nielsen), @floating-ui/utils
  0.2.11 (MIT, Copyright (c) 2021-present Floating UI contributors) and fast-deep-equal 3.1.3 (as above); each directory
  has the package's licence file as `LICENSE` (subpackages of an entry point a copy), and every translated Go file
  carries the copyright line and names the original files it translates.
- natural-compare 1.4.0 (`pkgs/natural-compare`; MIT, by Lauri Rooden) ships no licence file: its package.json declares
  MIT, and its index.js carries an `@license MIT License` header naming the author, which is reproduced at the top of
  `naturalcompare.go`. There is no `LICENSE` file in that directory, since the package has none to copy.
- `pkgs/base-x/log.go` is translated from fdlibm's `e_log.c` (the logarithm V8 computes Math.log with; Copyright (C)
  1993 Sun Microsystems, Inc.; use, copying, modification and distribution freely granted provided the notice is
  preserved); its notice is reproduced at the top of that file.
- `pkgs/uint8array-extras/labels.go` lists the labels of the WHATWG Encoding Standard with the names of their
  encodings. It was generated from the table of Node v25.9.0's own `lib/internal/encoding.js`, as its binary carries
  it (Node.js is MIT licensed; the table is the Standard's list of labels), and the recording checks it against
  Node's TextDecoder.
- `internal/jsjson`, `internal/jsglobal`, `internal/jsre` (a copy, extended, of pathe's zeptomatch matcher in
  `pkgs/pathe/internal/zeptomatch`, which was written for this project) and `internal/smallutils3spec` are written for
  this project (the last item below).
- `pkgs/opentelemetry/core/merge.go`'s `isPlainObject` is translated from core's `utils/lodash.merge.js`,
  which is based on lodash (MIT, Copyright OpenJS Foundation and other contributors); lodash's notice is
  reproduced at the top of that file.
- `internal/nodeutil/` is a translation of parts of Node.js (`lib/internal/util/inspect.js`,
  `lib/internal/url.js`, `src/node_i18n.cc`) and is distributed under the Node.js licence in
  `internal/nodeutil/LICENSE`. `width_table.go` is generated from Node's ICU data.
- `pkgs/react-dom/server/murmurhash.go` is translated from the MurmurHash3 implementation bundled in
  react-dom (MIT, Copyright (c) 2011 Gary Court); its notice is reproduced at the top of that file.
- `pkgs/graceful-fs/errcode_windows.go` translates libuv's `uv_translate_sys_error` (libuv 1.51.0,
  `src/win/error.c`, MIT, Copyright Joyent, Inc. and other Node contributors); its notice is reproduced at the
  top of that file.
- `internal/jsnum/fdlibm.go` is translated from fdlibm, the math library V8 uses for `Math.atan2`,
  `Math.sin` and `Math.cos` (Copyright (C) 1993 Sun Microsystems, Inc.; use, copying, modification
  and distribution freely granted provided the notice is preserved); its notice is reproduced at
  the top of that file.
- `lab/` and `.github/workflows/lab.yml` are a copy from
  [Golang-Development-Project](https://github.com/gav4you/Golang-Development-Project) and keep its licence, the
  MPL-2.0, but for the board (`lab/QUESTIONS.md`) and the experiments, which are written for this project (the item
  below).
- Files written for this project (`parity/`, `tools/`, `internal/jsnum/`, `internal/jsvalue/`,
  `internal/jsloop/`, `internal/jspromise/`, `internal/js/`, `internal/modstate/`, `internal/parityspec/`,
  `internal/reactspec/`, `internal/preactspec/`, `internal/devlopspec/`, `internal/micromarkspec/`, `internal/jsop/`,
  `internal/unistspec/`, `internal/mdastspec/`, `internal/tomarkdownspec/`, `internal/jsregexp/`, `internal/smallutilsspec/`, `internal/smallutils2spec/`, `internal/jsfunc/`, `internal/smallutils3spec/`, `internal/jsjson/`, `internal/jsglobal/`, `internal/jsre/`,
  `internal/jsx/`, `internal/nodeurl/` (written from the algorithms of the WHATWG URL Standard, of which no text is
  copied, and in one place from what Node's parser was seen to do; no source of that parser, Ada, was read),
  `internal/smithyspec/`, `internal/nodebuf/units.go`, `pkgs/dequal/internal/jsops/`, docs)
  are released under the MIT licence:

  > Copyright (c) 2026 npmgo contributors
  >
  > Permission is hereby granted, free of charge, to any person obtaining a copy of this software and
  > associated documentation files (the "Software"), to deal in the Software without restriction,
  > including without limitation the rights to use, copy, modify, merge, publish, distribute,
  > sublicense, and/or sell copies of the Software, and to permit persons to whom the Software is
  > furnished to do so, subject to the following conditions:
  >
  > The above copyright notice and this permission notice shall be included in all copies or
  > substantial portions of the Software.
  >
  > THE SOFTWARE IS PROVIDED "AS IS", WITHOUT WARRANTY OF ANY KIND, EXPRESS OR IMPLIED, INCLUDING BUT
  > NOT LIMITED TO THE WARRANTIES OF MERCHANTABILITY, FITNESS FOR A PARTICULAR PURPOSE AND
  > NONINFRINGEMENT. IN NO EVENT SHALL THE AUTHORS OR COPYRIGHT HOLDERS BE LIABLE FOR ANY CLAIM, DAMAGES
  > OR OTHER LIABILITY, WHETHER IN AN ACTION OF CONTRACT, TORT OR OTHERWISE, ARISING FROM, OUT OF OR IN
  > CONNECTION WITH THE SOFTWARE OR THE USE OR OTHER DEALINGS IN THE SOFTWARE.

Packages whose licence does not allow redistribution of modified versions (no licence, `UNLICENSED`,
proprietary) are **not** translated or published here; see the licence gate in `ROADMAP.md`.
