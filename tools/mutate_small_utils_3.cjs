// Mutation check of the parity and API tests of the small-utils-3 batch (json-schema with lib/links.js, domelementtype,
// domhandler, istanbul-lib-coverage, is-stream, bs58, base-x, yallist, fast-safe-stringify, natural-compare,
// jest-regex-util, @emotion/memoize, @emotion/utils, uint8array-extras, universalify, web-namespaces,
// module-details-from-path, strip-json-comments, sisteransi, json-stringify-safe, @floating-ui/utils with ./dom,
// fast-deep-equal's es6, react and es6/react builds, and the new internal/jsjson, internal/jsre and internal/jsglobal):
// applies each deliberate change below, runs the tests of the mutated package and of the batch's packages that import
// it under the default build and, when they pass, under the development one (-tags npmgo_development), and restores
// the file with `git checkout -- <file>`. Every mutation should make a test fail ("caught").
//
// Run from the repository root, on a clean tree (it refuses otherwise, since it restores files from git):
//   node tools/mutate_small_utils_3.cjs [pattern]
// With an argument, only the mutations whose description matches that regular expression run. With the environment
// variable MUTATE_CHECK=1, it only checks that each change applies (its text is found), without running tests, and
// says so in its summary.
// It exits with status 1 when a mutation survives, does not apply, does not build, or ends the tests otherwise than
// by a test that fails.
//
// Each test run has a timeout, and a watchdog that ends a test binary whose memory grows past 2 GB should run beside
// the tool. Neither counts as caught: a run that the timeout ends is "TIMEOUT", and one that ends without a failing
// test or a panic is "ENDED WITHOUT A FAILING TEST", both unexpected. No mutation below removes a loop's guard (which would make a
// test never end); the two that remove sisteransi's length checks of a repeated string are caught by the test that
// lowers maxStringLength, before a string grows large.
//
// The changes in EQUIVALENT cannot be told from the original by any input of the Go API, and the tool applies them too
// and requires that each survives (so that the claim is checked, not only made):
//   - dom: isNode past its window check: with no window (the module as it runs in Node, the only one ported) the check
//     returns false first, and what follows it is never reached (the same holds for isElement, isHTMLElement and
//     isShadowRoot);
//   - log: i >= 0 for i > 0: i is (hx - 0x6147a) | (0x6b851 - hx), which is 0 only where both are, and they cannot
//     both be (0x6147a != 0x6b851), so the two tests agree for every x;
//   - jsonSchema: a host an Object: instanceOf(value, Object) is never reached: checkProp applies instanceof only to a
//     function schema for which getType gives nothing, and getType(Object) is "object" (Object is one of
//     primitiveConstructors, whose names are compared with ==), so the global Object is always a type;
//   - jsre: lazy quantifiers greedy: Test asks only whether a match exists, which the order of the tries cannot change
//     (no caller reads a capture);
//   - sisteransi: erase.lines by the general loop for every finite count: the loop of an erase builds the same string
//     as the general loop of Lines, from the line of the erase it is called on, and throws for the same lengths, only
//     faster (before the review it took the package's line, and the claim was false for a copy of Erase with another
//     line);
//   - stripJsonComments: CRLF as LF: the \r\n branch strips the comment up to and with the \r and keeps the \n; the \n
//     branch strips up to the \n, the \r included, and keeps the \n; strip keeps a whitespace character as it is, so
//     the \r is kept either way;
//   - jestRegexUtil: a dot that matches line terminators: a line terminator c taken as (.) before a backslash gives c
//     followed by \\\\, the text that leaving c and replacing the backslash alone gives;
//   - links: no match stops the scan: a { with no } after it means that no later { has one either, so no later match
//     exists;
//   - u8x: the tag not read: Object.prototype.toString is read only for a value whose constructor is not the type's
//     (Uint8Array, or ArrayBuffer for assertUint8ArrayOrArrayBuffer), and no value of the model has the tag of either
//     without its constructor (a typed array, a []byte and an ArrayBuffer have no own properties, so no other
//     constructor; Node's Buffer and values of other realms are not modelled).
//
// natural-compare's parity test runs its calls in a goroutine and fails when they do not return within a minute, so
// that the mutations that make two codes stay equal (where the original loops for ever) are caught, not TIMEOUTs.
//
// Where a text occurs twice in its file, the first is the one changed, and the second has a mutation of its own with
// the lines before it (base-x's DataView after its typed array, the stable walk's limits after the plain walk's).
// Changes that the review found equivalent, and that are therefore not here: base-x's two loops that skip leading
// zeroes (the top byte written is never 0) and its `i < length` (a turn more writes zeroes that are skipped), jsre's
// refusal of an iteration that matches nothing (Test reads only whether a match exists; the refusal is what ends the
// search), json-schema's own length of an array (an array is never checked as an object, and a for-in over a schema's
// properties that are an array does not list length), universalify's own name of a wrapper (the function it asks has
// one too), and guards that internal/jsop repeats (a null check before a read).
'use strict';
const fs = require('fs');
const path = require('path');
const { spawnSync } = require('child_process');

const root = process.cwd();
const status = spawnSync('git', ['status', '--porcelain'], { cwd: root, encoding: 'utf8' });
if (status.status !== 0) throw new Error('git status failed: ' + status.stderr);
if (status.stdout.trim() !== '') throw new Error('the working tree is not clean: commit or set aside your changes first');

const IS = 'pkgs/is-stream/isstream.go';
const SA = 'pkgs/sisteransi/sisteransi.go';
const WN = 'pkgs/web-namespaces/webnamespaces.go';
const NC = 'pkgs/natural-compare/naturalcompare.go';
const SJ = 'pkgs/strip-json-comments/stripjsoncomments.go';
const BX = 'pkgs/base-x/basex.go';
const LG = 'pkgs/base-x/log.go';
const BS = 'pkgs/bs58/bs58.go';
const MD = 'pkgs/module-details-from-path/moduledetailsfrompath.go';
const JR = 'pkgs/jest-regex-util/jestregexutil.go';
const EM = 'pkgs/emotion/memoize/memoize.go';
const EU = 'pkgs/emotion/utils/utils.go';
const DE = 'pkgs/domelementtype/domelementtype.go';
const JJ = 'internal/jsjson/jsjson.go';
const JSS = 'pkgs/json-stringify-safe/stringify.go';
const FSS = 'pkgs/fast-safe-stringify/fastsafestringify.go';
const UN = 'pkgs/universalify/universalify.go';
const YL = 'pkgs/yallist/yallist.go';
const JG = 'internal/jsglobal/jsglobal.go';
const U8 = 'pkgs/uint8array-extras/uint8arrayextras.go';
const UL = 'pkgs/uint8array-extras/labels.go';
const FV = 'pkgs/fast-deep-equal/internal/variant/variant.go';
const F6 = 'pkgs/fast-deep-equal/es6/es6.go';
const FR = 'pkgs/fast-deep-equal/react/react.go';
const F6R = 'pkgs/fast-deep-equal/es6/react/react.go';
const FU = 'pkgs/floating-ui/utils/utils.go';
const FD = 'pkgs/floating-ui/utils/dom/dom.go';
const IC = 'pkgs/istanbul-lib-coverage/coverage.go';
const IO = 'pkgs/istanbul-lib-coverage/object.go';
const DN = 'pkgs/domhandler/node.go';
const DH = 'pkgs/domhandler/domhandler.go';
const RE = 'internal/jsre/jsre.go';
const JS = 'pkgs/json-schema/validate.go';
const LK = 'pkgs/json-schema/links/links.go';

const FDE = ['./pkgs/fast-deep-equal/es6/', './pkgs/fast-deep-equal/react/', './pkgs/fast-deep-equal/es6/react/'];

// The packages whose tests run for a mutation of a file: its own and those of the batch that import it.
const TESTS = {
  [IS]: ['./pkgs/is-stream/'],
  [SA]: ['./pkgs/sisteransi/'],
  [WN]: ['./pkgs/web-namespaces/'],
  [NC]: ['./pkgs/natural-compare/'],
  [SJ]: ['./pkgs/strip-json-comments/'],
  [BX]: ['./pkgs/base-x/', './pkgs/bs58/'],
  [LG]: ['./pkgs/base-x/', './pkgs/bs58/'],
  [BS]: ['./pkgs/bs58/'],
  [MD]: ['./pkgs/module-details-from-path/'],
  [JR]: ['./pkgs/jest-regex-util/'],
  [EM]: ['./pkgs/emotion/memoize/'],
  [EU]: ['./pkgs/emotion/utils/'],
  [DE]: ['./pkgs/domelementtype/', './pkgs/domhandler/'],
  [JJ]: ['./internal/jsjson/', './pkgs/json-stringify-safe/', './pkgs/fast-safe-stringify/', './pkgs/yallist/', './pkgs/istanbul-lib-coverage/'],
  [JSS]: ['./pkgs/json-stringify-safe/'],
  [FSS]: ['./pkgs/fast-safe-stringify/'],
  [UN]: ['./pkgs/universalify/'],
  [YL]: ['./pkgs/yallist/'],
  [JG]: ['./internal/jsglobal/', './internal/smallutils3spec/', './pkgs/uint8array-extras/', './pkgs/json-schema/', ...FDE],
  [U8]: ['./pkgs/uint8array-extras/'],
  [UL]: ['./pkgs/uint8array-extras/'],
  [FV]: FDE,
  [F6]: ['./pkgs/fast-deep-equal/es6/'],
  [FR]: ['./pkgs/fast-deep-equal/react/'],
  [F6R]: ['./pkgs/fast-deep-equal/es6/react/'],
  [FU]: ['./pkgs/floating-ui/utils/'],
  [FD]: ['./pkgs/floating-ui/utils/dom/'],
  [IC]: ['./pkgs/istanbul-lib-coverage/'],
  [IO]: ['./pkgs/istanbul-lib-coverage/'],
  [DN]: ['./pkgs/domhandler/'],
  [DH]: ['./pkgs/domhandler/'],
  [RE]: ['./internal/jsre/', './pkgs/json-schema/'],
  [JS]: ['./pkgs/json-schema/'],
  [LK]: ['./pkgs/json-schema/links/'],
};

// [description, file, old text, new text, (old, new)...]
const MUTATIONS = [
  // is-stream
  ['isStream: null accepted', IS, '!js.Same(stream, nil) &&', 'true &&'],
  ['isStream: pipe not checked', IS, 'js.TypeOf(jsop.Get(stream, "pipe")) == "function"', 'true'],
  ['writable: false accepted', IS, '!js.Same(jsop.Get(stream, "writable"), false) &&', 'true &&'],
  ['writable: _write not checked', IS, 'js.TypeOf(jsop.Get(stream, "_write")) == "function"', 'true'],
  ['writable: state of any type', IS, 'js.TypeOf(jsop.Get(stream, "_writableState")) == "object"', 'true'],
  ['readable: false accepted', IS, '!js.Same(jsop.Get(stream, "readable"), false) &&', 'true &&'],
  ['readable: state of any type', IS, 'js.TypeOf(jsop.Get(stream, "_readableState")) == "object"', 'true'],
  ['duplex: readable not required', IS, 'return Writable(stream) &&\n\t\tReadable(stream)', 'return Writable(stream)'],
  ['transform: _transform not checked', IS, 'js.TypeOf(jsop.Get(stream, "_transform")) == "function"', 'true'],
  // sisteransi
  ['to: y ignored', SA, '\tif !jsvalue.Truthy(y) {', '\tif true {'],
  ['to: x not plus one', SA, 'return csi + template(jsop.Add(x, 1.0)) + "G"', 'return csi + template(x) + "G"'],
  ['move: negative x not negated', SA, 'ret += csi + template(negate(x)) + "D"', 'ret += csi + template(x) + "D"'],
  ['move: y below 0 as above', SA, '\tif jsop.Less(y, 0.0) {', '\tif jsop.Greater(y, 0.0) {'],
  ['count: undefined not 1', SA, 'if len(c) == 0 || jsvalue.IsUndefined(c[0]) {', 'if len(c) == 0 {'],
  ['repeat: a negative count allowed', SA, 'if n < 0 || math.IsInf(n, 1) {', 'if n < -1 || math.IsInf(n, 1) {'],
  ['repeat: the count message', SA, '"Invalid count value: " + countText(count)', '"Invalid count value"'],
  ['repeat: an array count by its string', SA, '\tif jsvalue.IsArray(count) {\n\t\treturn "[object Array]"', '\tif false {\n\t\treturn "[object Array]"'],
  ['repeat: a typed array count by its string', SA, '\tif t, ok := count.(*jsvalue.TypedArray); ok && t != nil {', '\tif t, ok := count.(*jsvalue.TypedArray); ok && t != nil && false {'],
  ['lines: every line followed by up', SA, '\t\tif jsop.Less(i, minusOne(count)) {', '\t\tif true {'],
  ['lines: the general length unchecked', SA, '\t\tif units += jsvalue.Len16(part); float64(units) > maxStringLength {', '\t\tif units += jsvalue.Len16(part); false {'],
  ['eraseLines: the last line followed by up', SA, '\t\tif i < count-1 {', '\t\tif i < count {'],
  ['eraseLines: left for every count', SA, '\tleft := count != 0 && !math.IsNaN(count)', '\tleft := true || count != 0 && !math.IsNaN(count)'],
  ['eraseLines: cursor.left not counted', SA, '\t\tunits += float64(jsvalue.Len16(Cursor.Left))', '\t\tunits += 0'],
  ['eraseLines: the package\'s line', SA, '\t\t\treturn eraseLines(l, c)', '\t\t\treturn eraseLines(Erase.Line+l[:0], c)'],
  ['lines: cursor.left unchecked', SA, '\t\tif float64(units+jsvalue.Len16(Cursor.Left)) > maxStringLength {', '\t\tif false {'],
  ['eraseLines: its own length check removed', SA, '\tif units > maxStringLength {\n\t\tpanic(&RangeError{Message: "Invalid string length"})\n\t}\n\tvar clear', '\tif math.IsInf(units, 1) {\n\t\tpanic(&RangeError{Message: "Invalid string length"})\n\t}\n\tvar clear'],
  ['negate: a BigInt as a number', SA, '\tcase *big.Int:\n\t\treturn new(big.Int).Neg(n)', '\tcase *big.Int:\n\t\treturn -jsvalue.ToNumber(n)'],
  // web-namespaces
  ['webNamespaces: xlink', WN, '"xlink", "http://www.w3.org/1999/xlink",', '"xlink", "http://www.w3.org/1999/xlink/",'],
  // natural-compare
  ['naturalCompare: no digit runs', NC, 'if jsop.Less(codeA, 76.0) && jsop.Less(codeB, 76.0) && jsop.Greater(codeA, 66.0) && jsop.Greater(codeB, 66.0) {', 'if false {'],
  ['naturalCompare: 0 starts a run', NC, 'jsop.Greater(codeA, 66.0) && jsop.Greater(codeB, 66.0)', 'jsop.Greater(codeA, 65.0) && jsop.Greater(codeB, 65.0)'],
  ['naturalCompare: the code of -', NC, 'return 65.0 // -', 'return 66.0 // -'],
  ['naturalCompare: the codes of A-Z', NC, 'return c + 11 // A-Z', 'return c + 12 // A-Z'],
  ['naturalCompare: the run from its first digit', NC, 'return jsvalue.ToNumber(slice(str, pos-1, i))', 'return jsvalue.ToNumber(slice(str, pos, i))'],
  ['naturalCompare: the sign', NC, '\t\t\t\tif jsop.Less(codeA, codeB) {\n\t\t\t\t\treturn -1', '\t\t\t\tif jsop.Greater(codeA, codeB) {\n\t\t\t\t\treturn -1'],
  ['naturalCompare: alphabet ignored', NC, '\t\tif jsvalue.Truthy(alphabet) {\n\t\t\tcode = jsop.IndexOf(', '\t\tif false {\n\t\t\tcode = jsop.IndexOf('],
  ['naturalCompare: alphabet codes after 76', NC, 'return jsop.Add(code, 76.0)', 'return jsop.Add(code, 77.0)'],
  ['naturalCompare: the position in a not moved past the number', NC, '\t\t\t\tposA = i\n', '\t\t\t\t_ = i\n'],
  ['naturalCompare: the position in b not moved past the number', NC, '\t\t\t\tposB = i\n', '\t\t\t\t_ = i\n'],
  // strip-json-comments
  ['stripJsonComments: escaped quote ignored', SJ, 'escaped := isEscaped(s, i)', 'escaped := false'],
  ['stripJsonComments: backslashes counted not by parity', SJ, 'return backslashCount%2 != 0', 'return backslashCount > 0'],
  ['stripJsonComments: no space above U+2000', SJ, 'return u >= 0x2000 && u <= 0x200A', 'return false'],
  ['stripJsonComments: whitespace false ignored', SJ, 'if js.Same(jsop.Get(opts, "whitespace"), false) {', 'if _ = jsop.Get(opts, "whitespace"); false {'],
  ['stripJsonComments: unterminated comment kept', SJ, '\tif insideComment != none {', '\tif false {'],
  ['stripJsonComments: the end of a block comment kept', SJ, '\t\t\toffset = i + 1\n\t\t\tcontinue', '\t\t\toffset = i\n\t\t\tcontinue'],
  // base-x and its log
  ['base-x: 255 not too long', BX, 'jsop.Greater(length, 255.0) || js.Loose(length, 255.0)', 'jsop.Greater(length, 255.0)'],
  ['base-x: leading zeros as nothing', BX, 'out = append(out, c.leader...)', 'out = append(out, c.alphabet[:0]...)'],
  ['base-x: leading 1s not skipped', BX, 'if !ok || len(c.leader) == 0 || u != c.leader[0] {', 'if _, _ = u, ok; true {'],
  ['base-x: codes above 255 decoded', BX, '\t\tif charCode > 255 {\n\t\t\treturn Undefined{}', '\t\tif charCode > 255 {\n\t\t\treturn []byte{}'],
  ['base-x: the decode message', BX, '"Non-base" + js.Number(c.base) + " character"', '"Non-base character"'],
  ['base-x: array elements not modulo 256', BX, 'return byte(int64(math.Mod(math.Trunc(f), 256)) & 0xff)', 'return byte(int64(math.Trunc(f)) % 255)'],
  ['base-x: a view from its start', BX, '[s.ByteOffset() : s.ByteOffset()+s.ByteLength()]', '[:s.ByteLength()]'],
  ['base-x: a DataView from its start', BX, 'case *jsvalue.DataView:\n\t\tif s == nil {\n\t\t\tpanic(&TypeError{Message: "Expected Uint8Array"})\n\t\t}\n\t\tsrc = s.Buffer().Bytes()[s.ByteOffset() : s.ByteOffset()+s.ByteLength()]', 'case *jsvalue.DataView:\n\t\tif s == nil {\n\t\t\tpanic(&TypeError{Message: "Expected Uint8Array"})\n\t\t}\n\t\tsrc = s.Buffer().Bytes()[:s.ByteLength()]'],
  ['base-x: ambiguous characters accepted', BX, 'if xc > 255 || c.baseMap[xc] != 255 {', 'if xc > 255 {'],
  ['log: the small-f polynomial', LG, 'R := float64(float64(f*f) * (0.5 - float64(0.33333333333333333*f)))', 'R := float64(float64(f*f) * (0.25 - float64(0.33333333333333333*f)))'],
  ['log: the i > 0 branch never taken', LG, '\tif i > 0 {\n\t\thfsq', '\tif i > 0 && false {\n\t\thfsq'],
  ['log: subnormal scaling', LG, 'k -= 54', 'k -= 53'],
  ['log: Lg7', LG, 'lg7   = 1.479819860511658591e-01', 'lg7   = 1.479819860511658591e-02'],
  ['log: ln2Lo', LG, 'ln2Lo = 1.90821492927058770002e-10', 'ln2Lo = 1.90821492927058770002e-09'],
  ['log: f == 0 with k', LG, '\t\t\treturn float64(dk*ln2Hi) + float64(dk*ln2Lo)', '\t\t\treturn float64(dk * ln2Hi)'],
  // bs58
  ['bs58: alphabet', BS, '"123456789ABCDEFGHJKLMNPQRSTUVWXYZabcdefghijkmnopqrstuvwxyz"', '"123456789ABCDEFGHJKLMNPQRSTUVWXYZabcdefghijkmnopqrstuvwxzy"'],
  // module-details-from-path
  ['moduleDetails: scoped not detected', MD, "scoped := first != \"\" && first[0] == '@'", 'scoped := false'],
  ['moduleDetails: lastIndexOf from the start', MD, 'for i := len(segments) - 1; i >= 0; i-- {', 'for i := 0; i < len(segments); i++ {'],
  ['moduleDetails: the base directory by slashes', MD, 'basedir += jsvalue.ToString(at(segments, i)) + sep', 'basedir += jsvalue.ToString(at(segments, i)) + "/"'],
  ['moduleDetails: the path with a last sep', MD, '\t\t\t\tpath += segments[i2]\n', '\t\t\t\tpath += segments[i2] + sep\n'],
  // jest-regex-util
  ['jestRegexUtil: win32 backslashes not replaced', JR, '\tif f.sep == "\\\\" {\n\t\t// Replace', '\tif false {\n\t\t// Replace'],
  ['jestRegexUtil: backslash not escaped', JR, "if special(u) || u == '\\\\' {", 'if special(u) {'],
  ['jestRegexUtil: | not special', JR, "'.', '^', '$', '|':", "'.', '^', '$':"],
  ['jestRegexUtil: slash alternative', JR, "\t\tif s[i] == '/' {", '\t\tif false {'],
  ['jestRegexUtil: a backslash p2 kept', JR, "if p2 := s[i]; p2 != '\\\\' {", 'if p2 := s[i]; true {'],
  ['jestRegexUtil: lookahead of no backslash', JR, "!(special(s[i]) || s[i] == '\\\\') }", '!special(s[i]) }'],
  ['jestRegexUtil: posix replaced', JR, '\tif f.sep != "\\\\" {\n\t\treturn str', '\tif false {\n\t\treturn str'],
  // @emotion/memoize
  ['memoize: symbols by one key', EM, 'symbols[s] = v', 'symbols[jsvalue.NewSymbol("")] = v; _ = s'],
  ['memoize: undefined results cached', EM, 'if jsvalue.IsUndefined(get()) {', 'if _, ok := cache[jsvalue.String(arg)]; !ok {'],
  ['memoize: fn called with this null', EM, 'jsop.Call(fn, jsvalue.Undefined{}, "fn", arg)', 'jsop.Call(fn, nil, "fn", arg)'],
  // @emotion/utils
  ['emotion: compat read in the browser', EU, '!m.isBrowser && !jsvalue.IsUndefined(jsop.Get(cache, "compat"))', '!jsvalue.IsUndefined(jsop.Get(cache, "compat"))'],
  ['emotion: isStringTag by truthiness', EU, 'js.Same(isStringTag, false) ||', '!jsvalue.Truthy(isStringTag) ||'],
  ['emotion: registered overwritten', EU, 'jsvalue.IsUndefined(jsop.Get(jsop.Get(cache, "registered"), jsop.Key(className))) {', 'true {'],
  ['emotion: undefined styles added', EU, 'if !m.isBrowser && !jsvalue.IsUndefined(maybeStyles) {', 'if !m.isBrowser {'],
  ['emotion: a selector for every part', EU, '\t\t\tif js.Same(serialized, current) {', '\t\t\tif true {'],
  ['emotion: empty class names kept', EU, '} else if className != "" {', '} else {'],
  ['emotion: empty styles given', EU, 'if !m.isBrowser && jsvalue.Len16(stylesForSSR.(string)) != 0 {', 'if !m.isBrowser {'],
  ['emotion: insert with this undefined', EU, 'jsop.Call(insert, cache, "cache.insert"', 'jsop.Call(insert, jsvalue.Undefined{}, "cache.insert"'],
  ['emotion: a primitive registered silently', EU, '\tpanic(js.TypeError("Cannot create property \'" + key', '\treturn\n\tpanic(js.TypeError("Cannot create property \'" + key'],
  ['emotion: push read after its argument', EU, '\t\t\tpush := pushOf(registeredStyles) // registeredStyles.push is read before its argument is made\n\t\t\tpush(jsop.Add(jsop.Get(registered, className), ";"))', '\t\t\tvalue := jsop.Add(jsop.Get(registered, className), ";")\n\t\t\tpushOf(registeredStyles)(value)'],
  // domelementtype
  ['isTag: script not a tag', DE, 'js.Same(jsop.Get(elem, "type"), ElementType.Get("Script")) ||', 'false ||'],
  ['isTag: the constant, not the enum', DE, 'js.Same(jsop.Get(elem, "type"), ElementType.Get("Tag")) ||', 'js.Same(jsop.Get(elem, "type"), Tag) ||'],
  ['isTag: type read once', DE, 'js.Same(jsop.Get(elem, "type"), ElementType.Get("Style"))', 'false'],
  // internal/jsjson
  ['jsjson: replacer this undefined', JJ, 'jsop.Call(st.replacerFunction, holder, "replacer"', 'jsop.Call(st.replacerFunction, jsvalue.Undefined{}, "replacer"'],
  ['jsjson: property list duplicates', JJ, '\t\t\t\tif !seen[item] {', '\t\t\t\tif true {'],
  ['jsjson: gap of 11', JJ, 'st.gap = strings.Repeat(" ", int(math.Min(f, 10)))', 'st.gap = strings.Repeat(" ", int(math.Min(f, 11)))'],
  ['jsjson: a space below 1 no gap', JJ, 'if f := jsvalue.Float(space); f > 0 {', 'if f := jsvalue.Float(space); f >= 1 {'],
  ['jsjson: an empty string a gap', JJ, '\t\tst.hasGap = len(units) > 0', '\t\tst.hasGap = true'],
  ['jsjson: other replacer items as the empty name', JJ, '\t\t\t\tdefault:\n\t\t\t\t\tcontinue\n\t\t\t\t}', '\t\t\t\tdefault:\n\t\t\t\t}'],
  ['jsjson: arrays not counted in the depth', JJ, 'return st.serializeArray(key, value, depth+1), true', 'return st.serializeArray(key, value, depth), true'],
  ['jsjson: objects not counted in the depth', JJ, 'return st.serializeObject(key, value, depth+1), true', 'return st.serializeObject(key, value, depth), true'],
  ['jsjson: string gap of 11 units', JJ, 'if len(units) > 10 {', 'if len(units) > 11 {'],
  ['jsjson: toJSON without its key', JJ, 'return jsop.Call(toJSON, value, "toJSON", key)', 'return jsop.Call(toJSON, value, "toJSON", "")'],
  ['jsjson: an invalid Date as a string', JJ, '\t\tif math.IsNaN(t) || math.IsInf(t, 0) {\n\t\t\treturn nil', '\t\tif false {\n\t\t\treturn nil'],
  ['jsjson: circle prefix of 3', JJ, 'const prefixCount, postfixCount = 2, 1', 'const prefixCount, postfixCount = 3, 1'],
  ['jsjson: undefined array elements', JJ, '\t\t\tstrP = "null"', '\t\t\tstrP = "undefined"'],
  ['jsjson: a member without space', JJ, '\t\tif st.hasGap {\n\t\t\tmember += " "', '\t\tif false {\n\t\t\tmember += " "'],
  ['jsjson: BigInt serialized', JJ, 'panic(js.TypeError("Do not know how to serialize a BigInt"))', 'return "0", true'],
  ['jsjson: number replacer items', JJ, '\t\t\t\tcase jsvalue.IsNumber(v):\n\t\t\t\t\titem = jsvalue.ToString(v)', '\t\t\t\tcase false:\n\t\t\t\t\titem = jsvalue.ToString(v)'],
  ['jsjson: host keys not filtered', JJ, '\t\t\tif x.HasOwnProperty(k) {\n\t\t\t\tout = append(out, k)', '\t\t\tif true {\n\t\t\t\tout = append(out, k)'],
  // json-stringify-safe
  ['jsonStringifySafe: the top not [Circular ~]', JSS, '\t\t\tif js.Same(stack[0], value) {', '\t\t\tif false {'],
  ['jsonStringifySafe: the stack cut one short', JSS, 'stack = stack[:thisPos+1]', 'stack = stack[:thisPos]'],
  ['jsonStringifySafe: keys never cut', JSS, 'keys = append(keys[:min(thisPos, len(keys))], key)', 'keys = append(keys, key)'],
  ['jsonStringifySafe: strict this', JSS, 'this = jsfunc.SloppyThis(this)', '_ = jsfunc.SloppyThis'],
  ['jsonStringifySafe: replacer this undefined', JSS, 'return call(replacer, "replacer", this, key, value)', 'return call(replacer, "replacer", jsvalue.Undefined{}, key, value)'],
  ['jsonStringifySafe: the call message', JSS, 'panic(js.NotAFunction(expr + ".call"))', 'panic(js.NotAFunction(expr))'],
  // fast-safe-stringify
  ['fastSafeStringify: not restored', FSS, '\t\t\tassign(p.parent, p.key, p.value)', '\t\t\t_ = p'],
  ['fastSafeStringify: errors not caught', FSS, '\t\t\tres = unserializable', '\t\t\tpanic(r)'],
  ['fastSafeStringify: no depth limit', FSS, '\t\tif limit(options, "depthLimit", depth) {', '\t\tif false {'],
  ['fastSafeStringify: edges limit off by one', FSS, 'if limit(options, "edgesLimit", edgeIndex+1) {', 'if limit(options, "edgesLimit", edgeIndex) {'],
  ['fastSafeStringify: stable keys not sorted', FSS, 'sort.SliceStable(keys, func(i, j int) bool { return compareFunction(keys[i], keys[j]) < 0 })', '_, _ = keys, sort.SliceStable'],
  ['fastSafeStringify: stable toJSON walked', FSS, '\t\tif hasToJSON(val) {', '\t\tif false {'],
  ['fastSafeStringify: stable copy not assigned', FSS, '\t\t\t\tassign(parent, k, tmp)', '\t\t\t\t_ = tmp'],
  ['fastSafeStringify: no descriptor of undefined', FSS, 'panic(js.TypeError("Cannot convert undefined or null to object"))', 'return'],
  ['fastSafeStringify: keys of equal prefix', FSS, '\treturn len(x) - len(y)', '\treturn 0'],
  ['fastSafeStringify: a Date has no toJSON', FSS, '\tif _, ok := val.(*jsvalue.Date); ok {\n\t\treturn true', '\tif _, ok := val.(*jsvalue.Date); ok {\n\t\treturn false'],
  ['fastSafeStringify: a toJSON read that throws not caught', FSS, '\t\t\tleave = true', '\t\t\tpanic(r)'],
  ['fastSafeStringify: a failure of Go caught', FSS, '\t\t\tif !isJSError(r) {\n\t\t\t\tpanic(r)\n\t\t\t}\n\t\t\tres = unserializable', '\t\t\tres = unserializable'],
  ['fastSafeStringify: stable no depth limit', FSS, '\t\t\treturn jsvalue.Undefined{}\n\t\t}\n\n\t\tif limit(options, "depthLimit", depth) {', '\t\t\treturn jsvalue.Undefined{}\n\t\t}\n\n\t\tif false {'],
  ['fastSafeStringify: stable edges limit off by one', FSS, '\t\t\treturn jsvalue.Undefined{}\n\t\t}\n\n\t\tif limit(options, "edgesLimit", edgeIndex+1) {', '\t\t\treturn jsvalue.Undefined{}\n\t\t}\n\n\t\tif limit(options, "edgesLimit", edgeIndex) {'],
  // universalify
  ['universalify: no callback path', UN, 'if len(args) > 0 && js.IsFunction(args[len(args)-1]) {', 'if false {'],
  ['universalify: a falsy error rejects not', UN, '\t\t\t\tif !jsvalue.IsNullish(err) {', '\t\t\t\tif jsvalue.Truthy(err) {'],
  ['universalify: own apply ignored', UN, 'if own, ok := f.Props.Lookup("apply"); ok {', 'if own, ok := f.Props.Lookup("apply"); ok && false {'],
  ['universalify: cb without null', UN, 'return jsop.Call(cb, jsvalue.Undefined{}, "cb", nil, arg(a, 0))', 'return jsop.Call(cb, jsvalue.Undefined{}, "cb", arg(a, 0))'],
  ['universalify: unhandled not reported', UN, '\t\t\t\tu.UnhandledRejection(reason)', '\t\t\t\t_ = u'],
  ['universalify: the then message', UN, 'panic(js.NotAFunction("fn.apply(...).then"))', 'panic(js.NotAFunction("then"))'],
  ['universalify: the name not copied', UN, '\treturn &Wrapper{Name: name, call: func(this any, args ...any) any {\n\t\tif len(args) > 0', '\t_ = name\n\treturn &Wrapper{Name: "", call: func(this any, args ...any) any {\n\t\tif len(args) > 0'],
  ['universalify: unhandled without reporter not raised', UN, '\t\t\tq.QueueMicrotask(func() { panic(reason) })', '\t\t\t_ = q'],
  ['universalify: the callback appended in place', UN, 'args = append(args[:len(args):len(args)], ', 'args = append(args, '],
  ['universalify: the callback of another length', UN, 'args = append(args[:len(args):len(args)], jsfunc.New("", 2, ', 'args = append(args[:len(args):len(args)], jsfunc.New("", 3, '],
  // yallist
  ['yallist: removeNode of a foreign node', YL, '\tif !js.Same(get(node, "list"), y) {', '\tif false {'],
  ['yallist: removeNode keeps the head', YL, '\tif js.Same(node, y.Get("head")) {\n\t\ty.Set("head", next)', '\tif false {\n\t\ty.Set("head", next)'],
  ['yallist: push sets the length to 1', YL, '\tself.Set("length", inc(self.Get("length")))\n}\n\nfunc unshift', '\tself.Set("length", 1.0)\n}\n\nfunc unshift'],
  ['yallist: pop leaves next', YL, '\t\tset(y.Get("tail"), "next", nil)', '\t\tset(y.Get("tail"), "next", 0.0)'],
  ['yallist: a falsy thisp kept', YL, 'if len(thisp) > 0 && jsvalue.Truthy(thisp[0]) {', 'if len(thisp) > 0 {'],
  ['yallist: get by loose equality', YL, '\tif js.Same(i, n) && !isNull(walker) {\n\t\treturn get(walker, "value")\n\t}\n\treturn jsvalue.Undefined{}\n}\n\n// GetReverse', '\tif js.Loose(i, n) && !isNull(walker) {\n\t\treturn get(walker, "value")\n\t}\n\treturn jsvalue.Undefined{}\n}\n\n// GetReverse'],
  ['yallist: reduce of undefined initial', YL, '\tif len(initial) > 0 {\n\t\tacc = initial[0]\n\t} else if jsvalue.Truthy(y.Get("head")) {', '\tif len(initial) > 0 && !jsvalue.IsUndefined(initial[0]) {\n\t\tacc = initial[0]\n\t} else if jsvalue.Truthy(y.Get("head")) {'],
  ['yallist: slice of a negative to', YL, '\t\tto = jsop.Add(to, y.Get("length"))', '\t\tto = 0.0'],
  ['yallist: splice past the length', YL, '\t\tstart = sub(y.Get("length"), 1)', '\t\tstart = y.Get("length")'],
  ['yallist: reverse keeps the ends', YL, '\ty.Set("head", tail)\n\ty.Set("tail", head)', '\ty.Set("head", head)\n\ty.Set("tail", tail)'],
  ['yallist: iterator to null', YL, 'for walker := y.Get("head"); jsvalue.Truthy(walker); walker = get(walker, "next") {', 'for walker := y.Get("head"); !isNull(walker); walker = get(walker, "next") {'],
  ['yallist: one argument pushed', YL, '\t} else if len(args) > 0 {\n\t\tfor _, a := range args {', '\t} else if len(args) > 1 {\n\t\tfor _, a := range args {'],
  ['yallist: any array length', YL, 'if f < 0 || f > math.MaxUint32 || f != math.Trunc(f) {', 'if f < 0 || math.IsNaN(0) {'],
  ['yallist: insert at the head as after', YL, '\tif js.Same(node, self.Get("head")) {\n\t\tinserted = NewNode(value, nil, node, self)', '\tif false {\n\t\tinserted = NewNode(value, nil, node, self)'],
  ['yallist: a Map by its keys', YL, '\tcase *jsvalue.Map:\n\t\tfor _, v := range l.Values() {', '\tcase *jsvalue.Map:\n\t\tfor _, v := range l.Keys() {'],
  ['yallist: unshiftNode of the head', YL, '\tif js.Same(node, y.Get("head")) {\n\t\treturn\n\t}', '\tif false {\n\t\treturn\n\t}'],
  // internal/jsglobal
  ['jsglobal: typed array tag', JG, '\t\ttag = x.Kind().String()', '\t\ttag = "Object"'],
  ['jsglobal: own constructor ignored', JG, '\t\t\tif c, ok := x.Lookup("constructor"); ok {\n\t\t\t\treturn c\n\t\t\t}\n\t\t\treturn constructors["Object"]', '\t\t\tif c, ok := x.Lookup("constructor"); ok && false {\n\t\t\t\treturn c\n\t\t\t}\n\t\t\treturn constructors["Object"]'],
  ['jsglobal: arrays of Object', JG, '\tif jsvalue.IsArray(v) {\n\t\treturn constructors["Array"]', '\tif jsvalue.IsArray(v) {\n\t\treturn constructors["Object"]'],
  // uint8array-extras
  ['u8x: the constructor not read', U8, '\tif js.Same(jsglobal.ConstructorOf(value), jsglobal.Get(typeConstructor)) {', '\tif false {'],
  ['u8x: UTF-8 BOM kept', U8, 'if len(b) >= 3 && b[0] == 0xEF && b[1] == 0xBB && b[2] == 0xBF {', 'if false {'],
  ['u8x: E0 overlong accepted', U8, '\t\t\t\t\tlower = 0xA0', '\t\t\t\t\tlower = 0x80'],
  ['u8x: an ill-formed byte not read again', U8, '\t\t\tout.WriteRune(utf8.RuneError)\n\t\t\tcontinue // the byte is read again', '\t\t\tout.WriteRune(utf8.RuneError)\n\t\t\ti++\n\t\t\tcontinue'],
  ['u8x: UTF-16 BOM kept', U8, 'if len(units) > 0 && units[0] == 0xFEFF {', 'if false {'],
  ['u8x: odd last byte dropped', U8, '\tif len(b)%2 == 1 && !pendingLead {', '\tif false && !pendingLead {'],
  ['u8x: a lead surrogate and an odd byte twice', U8, '\tif len(b)%2 == 1 && !pendingLead {', '\tif len(b)%2 == 1 && (true || !pendingLead) {'],
  ['u8x: cp1252 euro', U8, '0x20AC, 0x0081', '0x0080, 0x0081'],
  ['u8x: = inside allowed', U8, '\t\t\tif equals > 0 {\n\t\t\t\t// The `=` char', '\t\t\tif false {\n\t\t\t\t// The `=` char'],
  ['u8x: a remainder of 1 decoded', U8, '\tif remainder == 1 {', '\tif remainder == 5 {'],
  ['u8x: a remainder of 1 with padding an invalid character', U8, '\tif remainder == 1 {', '\tif remainder == 1 && equals == 0 {'],
  ['u8x: padding that completes no group accepted', U8, '\tif equals > 0 && remainder+equals != 4 {', '\tif false {'],
  ['u8x: labels in their own case only', U8, 'encodingLabels[strings.Trim(jsvalue.ToLowerCase(label), ', 'encodingLabels[strings.Trim((label), '],
  ['u8x: labels with whitespace unknown', U8, 'strings.Trim(jsvalue.ToLowerCase(label), "\\t\\n\\f\\r ")', 'jsvalue.ToLowerCase(label)'],
  ['u8x: a vertical tab trimmed from a label', U8, 'jsvalue.ToLowerCase(label), "\\t\\n\\f\\r ")', 'jsvalue.ToLowerCase(label), "\\t\\n\\v\\f\\r ")'],
  ['u8x: replacement not modelled', U8, '\tif name == "replacement" {', '\tif false {'],
  ['u8x: an unknown label without its name', U8, 'panic(&RangeError{Message: `The "` + label + `" encoding is not supported`})', 'panic(&RangeError{Message: `The "` + name + `" encoding is not supported`})'],
  ['u8x: utf-16be as utf-16le', U8, 'return func(b []byte) string { return decodeUTF16(b, true) }', 'return func(b []byte) string { return decodeUTF16(b, false) }'],
  ['u8x: a label of another encoding', UL, '	"latin1": ', '	"latin1": "iso-8859-2", "latin1x": '],
  ['u8x: a label left out', UL, '	"x-user-defined": ', '	"x-user-defined-": '],
  ['u8x: no padding added', U8, 'padding := (4 - (jsvalue.Len16(base64) % 4)) % 4', 'padding := 0'],
  ['u8x: url-safe keeps =', U8, '\treturn strings.TrimRight(s, "=")', '\treturn s'],
  ['u8x: the hex position', U8, '"Invalid Hex character encountered at position " + strconv.Itoa(index*2)', '"Invalid Hex character encountered at position " + strconv.Itoa(index)'],
  ['u8x: equal prefixes compare equal', U8, '\treturn sign(sub(get(a, "length"), get(b, "length")))', '\treturn 0'],
  ['u8x: indexOf misses the last offset', U8, 'jsop.Less(float64(index), validOffsetLength) || js.Loose(float64(index), validOffsetLength)', 'jsop.Less(float64(index), validOffsetLength)'],
  ['u8x: getUintBE of 6 bytes', U8, '\t\treturn jsop.Add(mul(method(view, "getUint16", 0, 2), math.Pow(2, 32)), method(view, "getUint32", 2, 4))', '\t\treturn method(view, "getUint32", 2, 4)'],
  ['u8x: concat at offset 0', U8, '\t\toffset = jsop.Add(offset, get(array, "length"))', '\t\t_ = offset'],
  ['u8x: prototype encodings decoded', U8, '\tif js.ObjectPrototypeNames[key] {', '\tif false {'],
  ['u8x: the urlSafe option ignored', U8, '\tif jsvalue.Truthy(urlSafe) {\n\t\treturn base64ToBase64Url', '\tif _ = urlSafe; false {\n\t\treturn base64ToBase64Url'],
  ['u8x: ED\'s bound for every lead of three bytes', U8, '\t\t\t\tif c == 0xED {', '\t\t\t\tif true {'],
  ['u8x: F0\'s bound for every lead of four bytes', U8, '\t\t\t\tif c == 0xF0 {', '\t\t\t\tif true {'],
  ['u8x: F4\'s bound for every lead of four bytes', U8, '\t\t\t\tif c == 0xF4 {', '\t\t\t\tif true {'],
  ['u8x: a total that is no number of one byte', U8, '\tif math.IsNaN(f) {\n\t\treturn 0\n\t}\n\treturn math.Trunc(f) + 0', '\tif math.IsNaN(f) {\n\t\treturn 1\n\t}\n\treturn math.Trunc(f) + 0'],
  ['u8x: cp1252 at 0x9F', U8, '0x017E, 0x0178,', '0x017E, 0x0179,'],
  ['u8x: cp1252 at 0x8E', U8, '0x008D, 0x017D,', '0x008D, 0x017E,'],
  ['u8x: a negative offset allowed', U8, '\tif off < 0 {\n\t\tpanic(&RangeError{Message: "offset is out of bounds"})\n\t}', '\tif off < 0 {\n\t\toff = 0\n\t}'],
  // fast-deep-equal's builds
  ['variant: Map values not compared', FV, '\t\t\t\t\tif !e.equal(values[i], bm.Get(keys[i]), depth+1) {', '\t\t\t\t\tif _, _ = values, i; false {'],
  ['variant: Map keys not looked up', FV, '\t\t\t\t\tif !bm.Has(k) {', '\t\t\t\t\tif _ = k; false {'],
  ['variant: Set values not looked up', FV, '\t\t\t\t\tif !bs.Has(v) {', '\t\t\t\t\tif _ = v; false {'],
  ['variant: Map sizes not compared', FV, '\t\t\t\tif am.Size() != bm.Size() {', '\t\t\t\tif false {'],
  ['variant: view elements not compared', FV, '\t\t\t\t\tif !js.Same(jsop.Get(a, k), jsop.Get(b, k)) {', '\t\t\t\t\tif _ = k; false {'],
  ['variant: view lengths not compared', FV, '\t\t\t\tif !js.Loose(length, jsop.Get(b, "length")) {', '\t\t\t\tif false {'],
  ['variant: _owner of any object skipped', FV, 'if e.React && key == "_owner" && jsvalue.Truthy(jsop.Get(a, "$$typeof")) {', 'if e.React && key == "_owner" {'],
  ['variant: constructors not compared', FV, '\t\tif !js.Same(get(a, "constructor"), get(b, "constructor")) {', '\t\tif false {'],
  ['variant: RegExp flags not compared', FV, '&& js.Same(get(a, "flags"), get(b, "flags"))', ''],
  ['es6: not es6', F6, 'variant.Equal{ES6: true}', 'variant.Equal{}'],
  ['react: not react', FR, 'variant.Equal{React: true}', 'variant.Equal{}'],
  ['es6/react: not react', F6R, 'variant.Equal{ES6: true, React: true}', 'variant.Equal{ES6: true}'],
  // @floating-ui/utils
  ['fui: b not a y side', FU, 'if js.Same(firstChar, "t") || js.Same(firstChar, "b") {', 'if js.Same(firstChar, "t") {'],
  ['fui: rtl ignored', FU, '\t\t\tstart = "end"', '\t\t\tstart = "start"'],
  ['fui: rects compared the other way', FU, '\tif jsop.Greater(jsop.Get(jsop.Get(rects, "reference"), length)', '\tif jsop.Less(jsop.Get(jsop.Get(rects, "reference"), length)'],
  ['fui: end not made start', FU, '\treturn strings.Replace(s, "end", "start", 1)', '\treturn s'],
  ['fui: rtl side list', FU, '\t\tif jsvalue.Truthy(rtl) {\n\t\t\tif isStart {', '\t\tif false {\n\t\t\tif isStart {'],
  ['fui: no flipped alignments', FU, '\t\tif jsvalue.Truthy(flipAlignment) {', '\t\tif false {'],
  ['fui: the string of Object', FU, '"constructor":          "function Object() { [native code] }",', '"constructor":          "undefined",'],
  ['fui: min of -0 and 0', FU, '(f < result || (f == 0 && result == 0 && math.Signbit(f)))', '(f < result)'],
  ['fui: max of NaN', FU, 'result = f\n\t\t} else if !math.IsNaN(result) && (f > result', 'result = result\n\t\t} else if !math.IsNaN(result) && (f > result'],
  ['fui: spread by assignment', FU, '\t\tfor _, k := range x.Keys() {\n\t\t\ttarget.Set(k, x.Get(k))', '\t\tfor _, k := range x.Keys() {\n\t\t\ttarget.Put(k, x.Get(k))'],
  ['fui: right is width', FU, '"right", jsop.Add(x, width),', '"right", width,'],
  ['fui: the module list copied', FU, '\tlist := getSideList(GetSide(placement), js.Same(direction, "start"), rtl)\n\tif jsvalue.Truthy(alignment) {', '\tlist := jsvalue.NewArray(getSideList(GetSide(placement), js.Same(direction, "start"), rtl).Items()...)\n\tif jsvalue.Truthy(alignment) {'],
  // @floating-ui/utils/dom
  ['dom: defaultView ignored', FD, '\tif jsvalue.Truthy(view) {\n\t\treturn view', '\tif false {\n\t\treturn view'],
  ['dom: no window document', FD, '\t\tref = jsop.Get(window(), "document")', '\t\tref = nil'],
  ['dom: clip no overflow', FD, '[]string{"auto", "scroll", "overlay", "hidden", "clip"}', '[]string{"auto", "scroll", "overlay", "hidden"}'],
  ['dom: inline displays overflow', FD, '!js.Same(display, "inline") &&', 'true &&'],
  ['dom: the modal result a boolean', FD, '\treturn modal\n', '\treturn jsvalue.Truthy(modal)\n'],
  ['dom: WebKit filters', FD, '!IsWebKit() && (', 'IsWebKit() && ('],
  ['dom: assignedSlot ignored', FD, 'if v := jsop.Get(node, "assignedSlot"); jsvalue.Truthy(v) {', 'if v := jsop.Get(node, "assignedSlot"); false {'],
  ['dom: the body of the node', FD, '\t\tif ownerDocument := jsop.Get(node, "ownerDocument"); jsvalue.Truthy(ownerDocument) {', '\t\tif ownerDocument := jsop.Get(node, "ownerDocument"); false && jsvalue.Truthy(ownerDocument) {'],
  ['dom: arrays not spread', FD, '\t\tif jsvalue.IsArray(item) {\n\t\t\tout.Push(jsvalue.Items(item)...)', '\t\tif false {\n\t\t\tout.Push(jsvalue.Items(item)...)'],
  ['dom: frames always traversed', FD, 'if jsvalue.Truthy(frameElement) && jsvalue.Truthy(traverseIframes) {', 'if jsvalue.Truthy(frameElement) {'],
  ['dom: a host has a prototype', FD, '\treturn !host\n', '\treturn !host || true\n'],
  ['dom: the window message', FD, 'panic(&ReferenceError{Message: "window is not defined"})', 'panic(&ReferenceError{Message: "window"})'],
  ['dom: willChange words', FD, '"perspective", "filter"}', '"perspective"}'],
  ['dom: contain words', FD, '"strict", "content"}', '"strict"}'],
  // istanbul-lib-coverage
  ['istanbul: percent not floored', IO, '\t\treturn math.Floor(tmp/10) / 100', '\t\treturn tmp/1000 + 0*math.Floor(0)'],
  ['istanbul: summary pct elsewhere', IC, 'set(target, "pct", percent(', 'set(target, "pct2", percent('],
  ['istanbul: closer after ignored', IC, 'closerAfter := distance[2] < containerDistance[2] ||', 'closerAfter := false ||'],
  ['istanbul: end containment unchecked', IC, 'if distance[0] < 0 || distance[2] < 0 ||', 'if distance[0] < 0 ||'],
  ['istanbul: array hits not added', IC, 'out.Push(jsop.Add(or(a, 0.0), or(b, 0.0)))', 'out.Push(a); _ = b'],
  ['istanbul: other all ignored', IC, '\tif js.Same(get(other, "all"), true) {\n\t\treturn', '\tif false {\n\t\treturn'],
  ['istanbul: all keeps its data', IC, 'set(f, "data", get(other, "data"))', 'set(f, "data", f.Data)'],
  ['istanbul: bT not merged', IC, '\tif jsvalue.Truthy(f.Get("bT")) && jsvalue.Truthy(get(other, "bT")) {\n\t\thits, _ =', '\tif false {\n\t\thits, _ ='],
  ['istanbul: the last count of a line', IC, 'if jsvalue.IsUndefined(prevVal) || jsop.Less(prevVal, count) {', 'if _ = prevVal; true {'],
  ['istanbul: uncovered of any number', IC, '\t\tif js.Same(e[1], 0.0) {', '\t\tif jsvalue.IsNumber(e[1]) {'],
  ['istanbul: branch line not from loc', IC, '\t\t\tline = get(get(get(m, "loc"), "start"), "line")', '\t\t\tline = nil'],
  ['istanbul: every branch hit', IC, '\t\t\tif jsop.Greater(hits, 0.0) {\n\t\t\t\tcovered++\n\t\t\t}\n\t\t}\n\t\tret.Set', '\t\t\tif _ = hits; true {\n\t\t\t\tcovered++\n\t\t\t}\n\t\t}\n\t\tret.Set'],
  ['istanbul: every statement covered', IC, '\t\tif jsvalue.Truthy(v) {\n\t\t\tcovered++', '\t\tif _ = v; true {\n\t\t\tcovered++'],
  ['istanbul: hits reset to 1', IC, 'a.SetAt(i, 0.0)', 'a.SetAt(i, 1.0)'],
  ['istanbul: no bT for logic', IC, '\tif jsvalue.Truthy(reportLogic) {\n\t\tcov.Set("bT"', '\tif false {\n\t\tcov.Set("bT"'],
  ['istanbul: filter deletes nothing', IC, '\t\t\tdel(m.Data, k)', '\t\t\t_ = k'],
  ['istanbul: a coverage made again', IC, '\t\tif f, ok := cov.(*FileCoverage); ok {\n\t\t\tfc = f', '\t\tif f, ok := cov.(*FileCoverage); ok && false {\n\t\t\tfc = f'],
  ['istanbul: a null object inherits', IO, 'func (o *NullObject) Get(key string) any { return o.Object.Get(key) }', 'func (o *NullObject) Get(key string) any { return jsop.Get(o.Object, key) }'],
  ['istanbul: a BigInt with a number divided', IO, '\t\tif xBig != yBig {\n\t\t\tpanic(js.TypeError("Cannot mix BigInt and other types, use explicit conversions"))\n\t\t}', '\t\tif xBig != yBig {\n\t\t\treturn 0\n\t\t}'],
  ['istanbul: a statement the map lacks read', IC, '\t\tif !jsvalue.Truthy(get(statementMap, st)) {\n\t\t\tcontinue\n\t\t}', '\t\tif false {\n\t\t\tcontinue\n\t\t}'],
  ['istanbul: the spread message', IO, 'panic(js.TypeError(expr + " is not iterable (cannot read property " + jsvalue.ToString(v) + ")"))', 'panic(js.TypeError(expr + " is not iterable"))'],
  ['istanbul: keys of a summary data', IC, 'func (s *CoverageSummary) Keys() []string { return []string{"data"} }', 'func (s *CoverageSummary) Keys() []string { return []string{} }'],
  ['istanbul: the method values', IC, '\tif m, ok := fileMethods[key]; ok {\n\t\treturn m', '\tif m, ok := fileMethods[key]; ok && false {\n\t\treturn m'],
  // domhandler
  ['domhandler: a setter sets its own key', DN, '\t\t\tn.props.Set(prop, value)\n\t\t\treturn', '\t\t\tn.props.Set(key, value)\n\t\t\treturn'],
  ['domhandler: getter-only assigned silently', DN, '\t\t\t\tpanic(js.TypeError("Cannot set property " + key + " of #<" + n.class + "> which has only a getter"))', '\t\t\t\treturn'],
  ['domhandler: Text nodeType', DN, '\t\t\treturn func() any { return 3.0 }, true', '\t\t\treturn func() any { return 1.0 }, true'],
  ['domhandler: lastChild the first', DN, 'return get(children, jsvalue.ToString(sub(get(children, "length"), 1)))', 'return get(children, "0")'],
  ['domhandler: script a tag', DN, '\t} else if js.Same(name, "script") {', '\t} else if false {'],
  ['domhandler: spread by assignment', DN, '\t\t\tif spread {\n\t\t\t\tout.Set(k, x.Get(k))', '\t\t\tif false {\n\t\t\t\tout.Set(k, x.Get(k))'],
  ['domhandler: namespace not cloned', DN, '\t\tif !jsvalue.IsNullish(get(node, "namespace")) {', '\t\tif false {'],
  ['domhandler: clones not linked', DN, '\t\tset(items[i], "prev", items[i-1])', '\t\t_ = i'],
  ['domhandler: x-name not cloned', DN, '\t\tif !jsvalue.IsNullish(get(node, "x-name")) {', '\t\tif false {'],
  ['domhandler: attributes without namespace', DN, '\t\tif a := n.Get("x-attribsNamespace"); !jsvalue.IsNullish(a) {', '\t\tif a := n.Get("x-attribsNamespace"); false {'],
  ['domhandler: null callback not options', DH, '\tif js.TypeOf(callback) == "object" {', '\tif js.TypeOf(callback) == "object" && callback != nil {'],
  ['domhandler: text not merged', DH, 'if jsvalue.Truthy(lastNode) && js.Same(get(lastNode, "type"), domelementtype.ElementType.Get("Text")) {', 'if false {'],
  ['domhandler: siblings not linked', DH, '\t\tset(previousSibling, "next", node)', '\t\t_ = previousSibling'],
  ['domhandler: callback this undefined', DH, 'jsop.Call(h.Get("callback"), h, "this.callback"', 'jsop.Call(h.Get("callback"), jsvalue.Undefined{}, "this.callback"'],
  ['domhandler: errors not thrown', DH, '\t\tpanic(&Thrown{Value: err})', '\t\treturn'],
  ['domhandler: onend twice', DH, '\tif jsvalue.Truthy(h.Get("done")) {\n\t\treturn', '\tif false {\n\t\treturn'],
  ['domhandler: xmlMode type', DH, '\t\ttyp = domelementtype.ElementType.Get("Tag")', '\t\ttyp = "x"'],
  ['domhandler: endIndex not set on close', DH, '\t\tset(elem, "endIndex", get(h.Get("parser"), "endIndex"))', '\t\t_ = elem'],
  ['domhandler: comments not merged', DH, '\t\tset(h.Get("lastNode"), "data", jsop.Add(get(h.Get("lastNode"), "data"), data))\n\t\treturn', '\t\t_ = data'],
  ['domhandler: elementCB this undefined', DH, 'jsop.Call(h.Get("elementCB"), h, "this.elementCB", elem)', 'jsop.Call(h.Get("elementCB"), jsvalue.Undefined{}, "this.elementCB", elem)'],
  // internal/jsre
  ['jsre: a dot matches line terminators', RE, 'if pos < len(m.input) && (m.re.dotAll || !lineTerminator(m.input[pos])) {', 'if pos < len(m.input) {'],
  ['jsre: sticky ignored', RE, '\tif re.sticky {\n\t\tlast = 0', '\tif false {\n\t\tlast = 0'],
  ['jsre: duplicate flags allowed', RE, 'strings.ContainsRune(flags[i+1:], f) ||', 'false && i < 0 ||'],
  ['jsre: unknown flags allowed', RE, '!strings.ContainsRune("dgimsuvy", f) ||', 'false ||'],
  ['jsre: ^ anywhere', RE, '\t\treturn pos == 0 && k(pos)', '\t\treturn k(pos)'],
  ['jsre: $ anywhere', RE, '\t\treturn pos == len(m.input) && k(pos)', '\t\treturn k(pos)'],
  ['jsre: negative lookahead as positive', RE, '\t\tif found == x.negate {', '\t\tif found != x.negate {'],
  ['jsre: \\B as \\b', RE, '\t\treturn (a != b) != x.negate && k(pos)', '\t\treturn (a != b) && k(pos)'],
  ['jsre: the flags of a message', RE, '"Invalid regular expression: /" + p.source + "/" + p.flags + ": " + msg', '"Invalid regular expression: /" + p.source + "/: " + msg'],
  ['jsre: a lookbehind or a named group an invalid group', RE, "\t\t\tcase '<':", '\t\t\tcase 0:'],
  ['jsre: a lookbehind as a named group', RE, "(p.src[p.pos+1] == '=' || p.src[p.pos+1] == '!') {", "(p.src[p.pos+1] == '=') {"],
  ['jsre: modifiers an invalid group', RE, "\t\t\tcase 'i', 'm', 's', '-':", '\t\t\tcase 1:'],
  ['jsre: a star no quantifier', RE, "\tcase '*':\n\t\treturn 0, -1, 1, true", "\tcase '*':\n\t\treturn 0, -1, 1, false"],
  ['jsre: \\D of a zero', RE, "\t\treturn !(u >= '0' && u <= '9')", "\t\treturn !(u > '0' && u <= '9')"],
  ['jsre: four octal digits', RE, '\t\tfor n < 3 && p.pos < len(p.src)', '\t\tfor n < 4 && p.pos < len(p.src)'],
  ['jsre: groups that capture nothing counted', RE, "\t\t\tif i+1 < len(src) && src[i+1] == '?' {", '\t\t\tif false {'],
  ['jsre: \\x with one digit', RE, 'if p.pos+2 < len(p.src) && isHex(int(p.src[p.pos+1])) && isHex(int(p.src[p.pos+2])) {', 'if p.pos+2 < len(p.src) && isHex(int(p.src[p.pos+1])) {'],
  ['jsre: \\u with three digits', RE, 'isHex(int(p.src[p.pos+3])) && isHex(int(p.src[p.pos+4])) {', 'isHex(int(p.src[p.pos+3])) {'],
  ['jsre: a word boundary takes a character', RE, "atom, quantifiable = wordBoundary{negate: p.src[p.pos+1] == 'B'}, false\n\t\t\tp.pos += 2", "atom, quantifiable = wordBoundary{negate: p.src[p.pos+1] == 'B'}, false\n\t\t\tp.pos += 3"],
  ['jsre: an escaped dash of a class read again', RE, "\tcase '-':\n\t\tp.pos++\n\t\treturn '-', 0", "\tcase '-':\n\t\treturn '-', 0"],
  ['jsre: a quantifier\'s digits read past the end', RE, "\t\t\tfor i < len(p.src) && p.src[i] >= '0' && p.src[i] <= '9' {", "\t\t\tfor p.src[i] >= '0' && p.src[i] <= '9' {"],
  ['jsre: \\c of any character', RE, "if l >= 'a' && l <= 'z' || l >= 'A' && l <= 'Z' || inClass && (l >= '0' && l <= '9' || l == '_') {", 'if true {'],
  ['jsre: \\c of a digit outside a class', RE, "inClass && (l >= '0' && l <= '9' || l == '_') {", "(l >= '0' && l <= '9' || l == '_') {"],
  // json-schema
  ['jsonSchema: an index path as a name', JS, 'path = jsop.Add(path, jsop.Add(jsop.Add("[", i), "]"))', 'path = jsop.Add(path, jsop.Add(".", i))'],
  ['jsonSchema: readonly without changing', JS, 'if jsvalue.Truthy(v.changing) && jsvalue.Truthy(get(schema, "readonly")) {', 'if jsvalue.Truthy(get(schema, "readonly")) {'],
  ['jsonSchema: extends ignored', JS, '\t\tv.checkProp(value, get(schema, "extends"), path, i)', '\t\t_ = i'],
  ['jsonSchema: integer not a type', JS, '!(t == "integer" && isInteger(value))', 'true'],
  ['jsonSchema: union type by its last', JS, 'if unionErrors = checkType(items[j], value); unionErrors.Len() == 0 {', 'if unionErrors = checkType(items[j], value); false {'],
  ['jsonSchema: errors of an object type kept', JS, '\t\t\t\tv.errors = priorErrors', '\t\t\t\t_ = priorErrors'],
  ['jsonSchema: required ignored', JS, '\t\t\taddError("is missing and it is required")', '\t\t\t_ = 0'],
  ['jsonSchema: disallow inverted', JS, 'checkType(get(schema, "disallow"), value).Len() == 0', 'checkType(get(schema, "disallow"), value).Len() != 0'],
  ['jsonSchema: tuple items as one', JS, '\t\t\t\t\t\t\tpropDef = get(get(schema, "items"), key)', '\t\t\t\t\t\t\t_ = key'],
  ['jsonSchema: minItems inverted', JS, 'jsop.Less(get(value, "length"), get(schema, "minItems"))', 'jsop.Greater(get(value, "length"), get(schema, "minItems"))'],
  ['jsonSchema: pattern inverted', JS, 'if s, ok := value.(string); ok && !match(s, get(schema, "pattern")) {', 'if s, ok := value.(string); ok && match(s, get(schema, "pattern")) {'],
  ['jsonSchema: enum by loose equality', JS, 'if js.Same(get(enumer, jsvalue.ToString(j)), value) {', 'if js.Loose(get(enumer, jsvalue.ToString(j)), value) {'],
  ['jsonSchema: maxDecimal without +1', JS, 'jsvalue.ToString(jsop.Add(get(schema, "maxDecimal"), 1.0))', 'jsvalue.ToString(jsop.Add(get(schema, "maxDecimal"), 0.0))'],
  ['jsonSchema: additional false by falsiness', JS, 'js.Same(additionalProp, false) {', '!jsvalue.Truthy(additionalProp) {'],
  ['jsonSchema: filter deletes nothing', JS, '\t\t\t\tremove(instance, i)', '\t\t\t\t_ = i'],
  ['jsonSchema: one underscore', JS, '!(charAt(i, 0) == "_" && charAt(i, 1) == "_")', '!(charAt(i, 0) == "_")'],
  ['jsonSchema: no null of $schema', JS, '\t\t\tv.errors = concat(prior, v.checkProp(value, get(value, "$schema"), path, i))', '\t\t\tv.checkProp(value, get(value, "$schema"), path, i)\n\t\t\t_ = prior'],
  ['jsonSchema: constructors never types', JS, '\tif !js.Loose(ctor, schema) {', '\tif _ = ctor; true {'],
  ['jsonSchema: the mustBeValid prefix', JS, '"for property "', '"for "'],
  ['jsonSchema: default not assigned', JS, '\t\t\t\t\tvalue = get(propDef, "default")\n\t\t\t\t\tassign(instance, i, value)', '\t\t\t\t\tvalue = get(propDef, "default")'],
  ['jsonSchema: a primitive assigned with an error', JS, '\tif js.IsObject(v) {\n\t\tpanic(&Error{Message: "json-schema: an assignment to a value of this kind is not modelled"})\n\t}\n}', '\tif js.IsObject(v) {\n\t\tpanic(&Error{Message: "json-schema: an assignment to a value of this kind is not modelled"})\n\t}\n\tpanic(&Error{Message: "primitive"})\n}'],
  ['jsonSchema: coerce with this undefined', JS, 'value = jsop.Call(get(v.options, "coerce"), v.options, "options.coerce", value, propDef)', 'value = jsop.Call(get(v.options, "coerce"), nil, "options.coerce", value, propDef)'],
  ['jsonSchema: existingOnly ignored', JS, 'if jsvalue.IsUndefined(value) && jsvalue.Truthy(get(v.options, "existingOnly")) {', 'if false {'],
  ['jsonSchema: maximum inverted', JS, 'jsop.Less(get(schema, "maximum"), value) {', 'jsop.Greater(get(schema, "maximum"), value) {'],
  ['jsonSchema: union path', JS, '\t\t\tpath = jsop.Add(path, "")', '\t\t\tpath = jsop.Add(path, ".")'],
  ['jsonSchema: a typed array of any kind an instance', JS, '\t\treturn t.Kind().String() == jsglobal.NameOf(schema)', '\t\treturn t != nil'],
  ['jsonSchema: a Uint8Array no instance', JS, '\t\tif _, ok := value.([]byte); ok {\n\t\t\treturn true', '\t\tif _, ok := value.([]byte); ok {\n\t\t\treturn false'],
  ['jsonSchema: a RegExp no instance', JS, '\t\t_, ok := value.(*jsvalue.RegExp)\n\t\treturn ok', '\t\t_, ok := value.(*jsvalue.RegExp)\n\t\treturn ok && false'],
  ['jsonSchema: a Map no instance', JS, '\t\t_, ok := value.(*jsvalue.Map)\n\t\treturn ok', '\t\t_, ok := value.(*jsvalue.Map)\n\t\treturn ok && false'],
  ['jsonSchema: a Set no instance', JS, '\t\t_, ok := value.(*jsvalue.Set)\n\t\treturn ok', '\t\t_, ok := value.(*jsvalue.Set)\n\t\treturn ok && false'],
  ['jsonSchema: an ArrayBuffer no instance', JS, '\t\t_, ok := value.(*jsvalue.ArrayBuffer)\n\t\treturn ok', '\t\t_, ok := value.(*jsvalue.ArrayBuffer)\n\t\treturn ok && false'],
  ['jsonSchema: a DataView no instance', JS, '\t\t_, ok := value.(*jsvalue.DataView)\n\t\treturn ok', '\t\t_, ok := value.(*jsvalue.DataView)\n\t\treturn ok && false'],
  ['jsonSchema: a promise no instance', JS, '\t\t_, ok := value.(*jspromise.Promise)\n\t\treturn ok', '\t\t_, ok := value.(*jspromise.Promise)\n\t\treturn ok && false'],
  ['jsonSchema: a TypeError no instance', JS, '\t\t_, ok := value.(*jsvalue.TypeError)\n\t\treturn ok', '\t\t_, ok := value.(*jsvalue.TypeError)\n\t\treturn ok && false'],
  ['jsonSchema: a RangeError no instance', JS, '\t\t_, ok := value.(*jsvalue.RangeError)\n\t\treturn ok', '\t\t_, ok := value.(*jsvalue.RangeError)\n\t\treturn ok && false'],
  ['jsonSchema: an error no instance of Error', JS, '\t\tcase *jsvalue.Error, *jsvalue.TypeError, *jsvalue.RangeError:\n\t\t\treturn true', '\t\tcase *jsvalue.Error, *jsvalue.TypeError, *jsvalue.RangeError:\n\t\t\treturn false'],
  ['jsonSchema: a function no instance of Function', JS, '\tcase "Function":\n\t\treturn js.IsFunction(value)', '\tcase "Function":\n\t\treturn false'],
  ['jsonSchema: a falsy type checked', JS, '\t\tif jsvalue.Truthy(typ) {', '\t\tif true {'],
  ['jsonSchema: a string has no length of its own', JS, '\t\t\treturn n < uint64(jsvalue.Len16(x))\n\t\t}\n\t\treturn key == "length"', '\t\t\treturn n < uint64(jsvalue.Len16(x))\n\t\t}\n\t\treturn false'],
  // json-schema/lib/links
  ['links: always cached', LK, '\t\tif jsvalue.Truthy(CacheLinks) {', '\t\tif true {'],
  ['links: the cache not read', LK, '\tif !jsvalue.Truthy(links) {', '\tif true {'],
  ['links: arrays not in parentheses', LK, '\t\treturn "(" + jsvalue.JoinArray(value, ",") + ")"', '\t\treturn value'],
  ['links: names not decoded', LK, 'key, err := jsvalue.DecodeURIComponent(property)', 'key, err := property, error(nil)'],
];

const EQUIVALENT = [
  ['jsonSchema: a host an Object', JS, '\t\treturn obj || fn || !host', '\t\treturn true || obj || fn || !host'],
  ['log: i >= 0 for i > 0', LG, '\tif i > 0 {\n\t\thfsq', '\tif i >= 0 {\n\t\thfsq'],
  ['stripJsonComments: CRLF as LF', SJ, 'insideComment == singleComment && pair(s, i, \'\\r\', \'\\n\')', 'false && pair(s, i, \'\\r\', \'\\n\')'],
  ['jestRegexUtil: dot matches line terminators', JR, 'if !lineTerminator(s[i]) && i+1 < len(s)', 'if i+1 < len(s)'],
  ['links: no match stops the scan', LK, '\t\t\tcontinue // no closing brace: no match here', '\t\t\tbreak'],
  ['u8x: the tag not read', U8, '\treturn jsglobal.Tag(value) == typeStringified', '\treturn false'],
  ['sisteransi: erase by the general loop', SA, '\tif c, ok := count.(float64); ok {\n\t\tif l, ok := eraseLine(this); ok {', '\tif c, ok := count.(float64); ok && c > 1e300 {\n\t\tif l, ok := eraseLine(this); ok {'],
  ['dom: isNode past the window check', FD, '\tif !hasWindow() {\n\t\treturn false\n\t}\n\tpanic(&Error{Message: "@floating-ui/utils/dom: a window is not modelled"})\n}\n\n// IsElement', '\tif !hasWindow() {\n\t\treturn false\n\t}\n\treturn true\n}\n\n// IsElement'],
  ['jsre: lazy quantifiers greedy', RE, '\tif q.greedy {\n\t\treturn more() || k(pos)\n\t}', '\tif true {\n\t\treturn more() || k(pos)\n\t}'],
];

// test runs the tests of the packages under the default build and, when they pass, under the development one: the
// verdict is "caught" when a test of either fails (go test prints "--- FAIL" for it, also when the test panics) or the
// test binary panics before a test runs (a mutation of what the package does when it starts), "BUILD ERROR" when
// either does not build, "TIMEOUT" when the tests' timeout ended a run, "ENDED WITHOUT A FAILING TEST" when a run ended
// with an error and neither, and "survived" otherwise.
function test(packages) {
  for (const tags of [[], ['-tags', 'npmgo_development']]) {
    const r = spawnSync('go', ['test', ...tags, ...packages, '-count=1', '-failfast', '-timeout=300s'],
      { cwd: root, encoding: 'utf8', maxBuffer: 1 << 26 });
    const out = (r.stdout || '') + (r.stderr || '');
    if (/\[build failed\]|\[setup failed\]/.test(out)) {
      console.log(out.split('\n').filter(line => /\.go:\d+:\d+: /.test(line)).slice(0, 6).join('\n'));
      return 'BUILD ERROR';
    }
    if (/^panic: test timed out/m.test(out)) return 'TIMEOUT';
    if (r.error || r.status !== 0) return /^\s*--- FAIL|^panic: /m.test(out) ? 'caught' : 'ENDED WITHOUT A FAILING TEST';
  }
  return 'survived';
}

const only = process.argv[2] && new RegExp(process.argv[2]);
let failures = 0;
let caught = 0;
let applied = 0;
for (const [list, wantCaught] of [[MUTATIONS, true], [EQUIVALENT, false]]) {
  for (const [name, file, ...pairs] of list) {
    if (only && !only.test(name)) continue;
    if (!TESTS[file]) throw new Error('no tests for ' + file);
    const full = path.join(root, file);
    let changed = fs.readFileSync(full, 'utf8').replace(/\r\n/g, '\n');
    let applies = true;
    for (let p = 0; p < pairs.length; p += 2) {
      const at = changed.indexOf(pairs[p]);
      if (at < 0) {
        applies = false;
        break;
      }
      changed = changed.slice(0, at) + pairs[p + 1] + changed.slice(at + pairs[p].length);
    }
    let verdict;
    if (!applies) {
      verdict = 'NOT APPLIED (text not found)';
    } else if (process.env.MUTATE_CHECK === '1') {
      verdict = 'applies';
    } else {
      fs.writeFileSync(full, changed);
      try {
        verdict = test(TESTS[file]);
      } finally {
        spawnSync('git', ['checkout', '--', file], { cwd: root });
      }
    }
    const good = verdict === 'applies' || (wantCaught ? verdict === 'caught' : verdict === 'survived');
    if (verdict === 'applies') applied++;
    if (good && wantCaught && verdict === 'caught') caught++;
    if (!good) failures++;
    const label = wantCaught || verdict === 'applies' ? verdict
      : verdict === 'survived' ? 'survived (equivalent)' : verdict + ' (claimed equivalent!)';
    // The time a verdict was reached, so that a test binary the watchdog ended can be matched to its mutation.
    console.log(`${(good ? label : label.toUpperCase()).padEnd(36)} ${name}  [${new Date().toTimeString().slice(0, 8)}]`);
  }
}
const after = spawnSync('git', ['status', '--porcelain'], { cwd: root, encoding: 'utf8' });
console.log('working tree after: ' + (after.stdout.trim() || 'clean'));
const mutations = MUTATIONS.filter(m => !only || only.test(m[0])).length;
const equivalent = EQUIVALENT.filter(m => !only || only.test(m[0])).length;
if (process.env.MUTATE_CHECK === '1') {
  console.log(`MUTATE_CHECK: no tests were run; ${applied} of ${mutations + equivalent} changes apply (${mutations} mutations, ${equivalent} claimed equivalent); ${failures} do not`);
} else {
  console.log(`${caught} of ${mutations} mutations caught; ${equivalent} changes claimed equivalent; ${failures} unexpected`);
}
process.exitCode = failures ? 1 : 0;
