// Mutation check of the parity and API tests of the small-utils-2 batch (fast-deep-equal, content-type, once, wrappy,
// encodeurl, classnames with bind and dedupe, isarray, statuses, comma-separated-tokens, space-separated-tokens,
// punycode, deepmerge, normalize-path, ieee754, escape-string-regexp, object-assign, range-parser,
// fast-json-stable-stringify, camelcase, pathe with pathe/utils, eventemitter3, and the new internal/jsfunc,
// internal/jssort and internal/jslocale): applies each deliberate change below, runs the tests of the mutated package and
// of the batch's packages that import it under the default build and, when they pass, under the development one (-tags
// npmgo_development), and restores the file with `git checkout -- <file>`. Every mutation should make a test fail
// ("caught").
//
// Run from the repository root, on a clean tree (it refuses otherwise, since it restores files from git):
//   node tools/mutate_small_utils_2.cjs [pattern]
// With an argument, only the mutations whose description matches that regular expression run. With the environment
// variable MUTATE_CHECK=1, it only checks that each change applies (its text is found), without running tests, and
// says so in its summary.
// It exits with status 1 when a mutation survives, does not apply, does not build, or ends the tests otherwise than
// by a test that fails.
//
// Each test run has a timeout, and a watchdog that ends a test binary whose memory grows past 2 GB should run beside
// the tool. Neither counts as caught: a run that the timeout ends is "TIMEOUT", and one that ends without a failing
// test or a panic (a binary that the watchdog ended, or that ran out of memory or of stack) is "ENDED WITHOUT A FAILING
// TEST", both unexpected. The mutations below weaken the guards of loops and recursions (MaxDepth, the empty iteration
// of a quantifier, grammex's repeat) rather than remove them, so that none makes a loop endless.
//
// The changes in EQUIVALENT cannot be told from the original by any input of the Go API, and the tool applies them too
// and requires that each survives (so that the claim is checked, not only made):
//   - normalizePath: positions in bytes: the check matters only when the path begins with two backslashes and its
//     third character is ? or ., so its first four characters are ASCII and their units are their bytes;
//   - objectAssign: no +256 in ToUint8: byte() of a negative int64 wraps modulo 256 too;
//   - camelCase: locale false is a locale: toLocaleLowerCase(false) reads an empty list (a Boolean object has no
//     length) and maps as toLowerCase does;
//   - camelCase: options of a string not spread: a string's keys are indices, and camelCase reads none;
//   - zeptomatch: negation not lazy: .*? and .* before $ both match the rest of the path, and test asks only whether;
//   - zeptomatch: ^ escaped in classes: a ^ that is not first in a class is a character, escaped or not (the first is
//     read by Ar);
//   - zeptomatch: a repeat with a minimum of 0: every repeat of the grammars has the minimum 0 (star, optional);
//   - jsre: \8 an octal escape: the escape \8 is the identity escape 8 by either branch;
//   - jsre: lazy quantifiers greedy: test asks only whether a match exists, which the order of the tries cannot change
//     (no expression of zeptomatch has a capture to read);
//   - jsre: an empty iteration after the minimum: allowing one more empty iteration reaches no new position;
//   - equal: the identity of NaN by isNaN only for numbers: a float64 NaN is a number either way.
//
// A review (2026-12-10) found six more changes in that list that a value does tell from the original (a % before a #
// in encodeurl, join of "/" and a segment, a UNC path against a glob, and three values of the Go API: a host object
// that inherits toString, a function that lists its keys and is its own callback, a nil *jsfunc.Func source); they
// are mutations now, with the cases and tests that catch them. It also added the mutations of eventemitter3, which
// had none, and of what it fixed. Changes it tried and found equivalent, by analysis and by a search of inputs, are
// not listed: eventemitter3's emptied events object kept in place of a new one; fdlibm's four shortcuts for k == 0
// in log.go; punycode's initial bias of 71 (k is a multiple of 36) and its overflow check of w (the check of the
// digit before it fires first).
'use strict';
const fs = require('fs');
const path = require('path');
const { spawnSync } = require('child_process');

const root = process.cwd();
const status = spawnSync('git', ['status', '--porcelain'], { cwd: root, encoding: 'utf8' });
if (status.status !== 0) throw new Error('git status failed: ' + status.stderr);
if (status.stdout.trim() !== '') throw new Error('the working tree is not clean: commit or set aside your changes first');

const FDE = 'pkgs/fast-deep-equal/fastdeepequal.go';
const CT = 'pkgs/content-type/contenttype.go';
const ON = 'pkgs/once/once.go';
const WR = 'pkgs/wrappy/wrappy.go';
const EU = 'pkgs/encodeurl/encodeurl.go';
const CN = 'pkgs/classnames/classnames.go';
const CB = 'pkgs/classnames/bind/bind.go';
const CD = 'pkgs/classnames/dedupe/dedupe.go';
const TS = 'pkgs/classnames/internal/tostring/tostring.go';
const IA = 'pkgs/isarray/isarray.go';
const ST = 'pkgs/statuses/statuses.go';
const CST = 'pkgs/comma-separated-tokens/commaseparatedtokens.go';
const SST = 'pkgs/space-separated-tokens/spaceseparatedtokens.go';
const PC = 'pkgs/punycode/punycode.go';
const DM = 'pkgs/deepmerge/deepmerge.go';
const NP = 'pkgs/normalize-path/normalizepath.go';
const IE = 'pkgs/ieee754/ieee754.go';
const LOG = 'pkgs/ieee754/log.go';
const ESR = 'pkgs/escape-string-regexp/escapestringregexp.go';
const OA = 'pkgs/object-assign/objectassign.go';
const RP = 'pkgs/range-parser/rangeparser.go';
const FJ = 'pkgs/fast-json-stable-stringify/stablestringify.go';
const CC = 'pkgs/camelcase/camelcase.go';
const PA = 'pkgs/pathe/pathe.go';
const PP = 'pkgs/pathe/internal/path/path.go';
const ZM = 'pkgs/pathe/internal/zeptomatch/zeptomatch.go';
const ZR = 'pkgs/pathe/internal/zeptomatch/jsre.go';
const PU = 'pkgs/pathe/utils/utils.go';
const EE = 'pkgs/eventemitter3/eventemitter3.go';
const JF = 'internal/jsfunc/jsfunc.go';
const JS = 'internal/jssort/jssort.go';
const JL = 'internal/jslocale/jslocale.go';

const CLASSNAMES = ['./pkgs/classnames/', './pkgs/classnames/bind/', './pkgs/classnames/dedupe/'];
const PATHE = ['./pkgs/pathe/', './pkgs/pathe/utils/', './pkgs/pathe/internal/zeptomatch/'];

// The packages whose tests run for a mutation of a file: its own and those of the batch that import it.
const TESTS = {
  [FDE]: ['./pkgs/fast-deep-equal/'],
  [CT]: ['./pkgs/content-type/'],
  [ON]: ['./pkgs/once/'],
  [WR]: ['./pkgs/wrappy/', './pkgs/once/'],
  [EU]: ['./pkgs/encodeurl/'],
  [CN]: ['./pkgs/classnames/'],
  [CB]: ['./pkgs/classnames/bind/'],
  [CD]: ['./pkgs/classnames/dedupe/'],
  [TS]: CLASSNAMES,
  [IA]: ['./pkgs/isarray/'],
  [ST]: ['./pkgs/statuses/'],
  [CST]: ['./pkgs/comma-separated-tokens/'],
  [SST]: ['./pkgs/space-separated-tokens/'],
  [PC]: ['./pkgs/punycode/'],
  [DM]: ['./pkgs/deepmerge/'],
  [NP]: ['./pkgs/normalize-path/'],
  [IE]: ['./pkgs/ieee754/'],
  [LOG]: ['./pkgs/ieee754/'],
  [ESR]: ['./pkgs/escape-string-regexp/'],
  [OA]: ['./pkgs/object-assign/'],
  [RP]: ['./pkgs/range-parser/'],
  [FJ]: ['./pkgs/fast-json-stable-stringify/'],
  [CC]: ['./pkgs/camelcase/'],
  [PA]: PATHE,
  [PP]: PATHE,
  [ZM]: PATHE,
  [ZR]: PATHE,
  [PU]: PATHE,
  [EE]: ['./pkgs/eventemitter3/'],
  [JF]: ['./internal/jsfunc/', './pkgs/once/', './pkgs/wrappy/', './pkgs/deepmerge/', './pkgs/fast-deep-equal/', ...CLASSNAMES,
    './pkgs/fast-json-stable-stringify/', './pkgs/pathe/', './pkgs/object-assign/', './pkgs/camelcase/'],
  [JS]: ['./internal/jssort/', './pkgs/fast-json-stable-stringify/', './pkgs/pathe/', './pkgs/pathe/utils/'],
  [JL]: ['./internal/jslocale/', './pkgs/camelcase/'],
};

// [description, file, old text, new text, (old, new)...]
const MUTATIONS = [
  // fast-deep-equal
  ['equal: no identity check', FDE, '\tif js.Same(a, b) {\n\t\treturn true\n\t}\n\n\tif jsvalue.Truthy(a)', '\tif false {\n\t\treturn true\n\t}\n\n\tif jsvalue.Truthy(a)'],
  ['equal: constructors not compared', FDE, '\t\tif !js.Same(get(a, "constructor"), get(b, "constructor")) {\n\t\t\treturn false', '\t\tif false {\n\t\t\treturn false'],
  ['equal: array lengths not compared', FDE, '\t\t\tif !js.Loose(length, jsop.Get(b, "length")) {', '\t\t\tif false {'],
  ['equal: the first element not compared', FDE, 'for i := int(jsvalue.ToNumber(length)) - 1; i >= 0; i-- {', 'for i := int(jsvalue.ToNumber(length)) - 1; i >= 1; i-- {'],
  ['equal: RegExp flags not compared', FDE, '&& js.Same(get(a, "flags"), get(b, "flags"))', ''],
  ['equal: RegExp flags in their order as given', FDE, '\t\t\t\tif strings.ContainsRune(x.Flags, f) {', '\t\t\t\tif strings.ContainsRune(x.Flags, f) && false {\n\t\t\t\t\tflags += x.Flags\n\t\t\t\t}\n\t\t\t\tif false {'],
  ['equal: valueOf not compared', FDE, '\t\tif !js.Same(get(a, "valueOf"), objectValueOf) {', '\t\tif false {'],
  ['equal: toString not compared', FDE, '\t\tif !js.Same(get(a, "toString"), objectToString) {', '\t\tif false {'],
  ['equal: key counts not compared', FDE, '\t\tif length != len(objectKeys(b)) {', '\t\tif false {'],
  ['equal: own keys of b not checked', FDE, '\t\t\tif !hasOwnProperty(b, keys[i]) {', '\t\t\tif false {'],
  ['equal: the first key not compared', FDE, '\t\tfor i := length - 1; i >= 0; i-- {\n\t\t\tkey := keys[i]', '\t\tfor i := length - 1; i >= 1; i-- {\n\t\t\tkey := keys[i]'],
  ['equal: NaN not equal to NaN', FDE, '\treturn isNaN(a) && isNaN(b)', '\treturn false'],
  ['equal: a Date\'s valueOf is Object\'s', FDE, 'return builtin("Date", "Date", dateValueOf)', 'return builtin("Date", "Date", objectValueOf)'],
  ['equal: an error\'s toString is Object\'s', FDE, 'return builtin("Error", "Error", objectValueOf)', 'return builtin("Error", "", objectValueOf)'],
  ['equal: a Map is a Set', FDE, 'return builtin("Map", "", objectValueOf)', 'return builtin("Set", "", objectValueOf)'],
  ['equal: a shallow MaxDepth', FDE, '\tif depth > MaxDepth {', '\tif depth > 2 {'],

  // content-type
  ['contentType: a falsy obj accepted', CT, 'if !jsvalue.Truthy(obj) || js.TypeOf(obj) != "object" {', 'if js.TypeOf(obj) != "object" {'],
  ['contentType: any type', CT, 'if !jsvalue.Truthy(typ) || !test(typeRegExp, typ) {', 'if !jsvalue.Truthy(typ) {'],
  ['contentType: parameters unsorted', CT, 'sort.SliceStable(params, func(i, j int) bool { return lessUTF16(params[i], params[j]) })', 'sort.SliceStable(params, func(i, j int) bool { return false })'],
  ['contentType: any parameter name', CT, '\t\t\tif !tokenRegExp.MatchString(param) {', '\t\t\tif false {'],
  ['contentType: no quotes', CT, 'return `"` + quoteRegExp.ReplaceAllString(str, `\\$1`) + `"`', 'return quoteRegExp.ReplaceAllString(str, `\\$1`)'],
  ['contentType: tokens quoted', CT, '\tif tokenRegExp.MatchString(str) {\n\t\treturn str', '\tif false {\n\t\treturn str'],
  ['contentType: any value text', CT, 'if str != "" && !textRegExp.MatchString(str) {', 'if false {'],
  ['contentType: type case kept', CT, 'Type: jsvalue.ToLowerCase(typ)}', 'Type: typ}'],
  ['contentType: a parameter further on accepted', CT, '\t\t\tif loc[0] != 0 {', '\t\t\tif loc[0] < 0 {'],
  ['contentType: trailing text accepted', CT, '\t\tif index != len(h) {', '\t\tif false {'],
  ['contentType: escapes kept', CT, 'value = qescRegExp.ReplaceAllString(value, "$1")', 'value = value'],
  ['contentType: key case kept', CT, 'key := jsvalue.ToLowerCase(h[index+loc[2] : index+loc[3]])', 'key := h[index+loc[2] : index+loc[3]]'],
  ['contentType: getHeader not called', CT, 'if getHeader := jsop.Get(obj, "getHeader"); js.IsFunction(getHeader) {', 'if getHeader := jsop.Get(obj, "getHeader"); false && js.IsFunction(getHeader) {'],
  ['contentType: headers read once', CT, '\t\theader = jsop.Get(obj, "headers")\n\t\tif jsvalue.Truthy(header) {\n\t\t\theader = jsop.Get(jsop.Get(obj, "headers"), "content-type")', '\t\theader = jsop.Get(obj, "headers")\n\t\tif jsvalue.Truthy(header) {\n\t\t\theader = jsop.Get(header, "content-type")'],

  // once, wrappy
  ['once: called twice', ON, '\t\tif jsvalue.Truthy(f.Get("called")) {\n\t\t\treturn f.Get("value")', '\t\tif false {\n\t\t\treturn f.Get("value")'],
  ['once: the value not kept', ON, '\t\tvalue := apply(fn, jsfunc.SloppyThis(this), arguments) // once.js is sloppy code\n\t\tf.Set("value", value)\n\t\treturn value\n\t})\n\tf.Set("called", false)\n\treturn f\n}\n\nfunc onceStrict', '\t\tvalue := apply(fn, jsfunc.SloppyThis(this), arguments) // once.js is sloppy code\n\t\treturn value\n\t})\n\tf.Set("called", false)\n\treturn f\n}\n\nfunc onceStrict'],
  ['once: strict-mode this', ON, '\t\tvalue := apply(fn, jsfunc.SloppyThis(this), arguments) // once.js is sloppy code\n\t\tf.Set("value", value)\n\t\treturn value\n\t})\n\tf.Set("called", false)\n\treturn f\n}\n\nfunc onceStrict', '\t\tvalue := apply(fn, this, arguments) // once.js is sloppy code\n\t\tf.Set("value", value)\n\t\treturn value\n\t})\n\tf.Set("called", false)\n\treturn f\n}\n\nfunc onceStrict'],
  ['once: strict called twice', ON, '\t\tif jsvalue.Truthy(f.Get("called")) {\n\t\t\tmessage := ""', '\t\tif false {\n\t\t\tmessage := ""'],
  ['once: strict message undefined is "undefined"', ON, '\t\t\tif m := f.Get("onceError"); !jsvalue.IsUndefined(m) {', '\t\t\tif m := f.Get("onceError"); true {'],
  ['once: no default name', ON, '\t\tname = "Function wrapped with `once`"', '\t\tname = ""'],
  ['once: called set after the call', ON, '\t\tf.Set("called", true)\n\t\tvalue := apply(fn, jsfunc.SloppyThis(this), arguments) // once.js is sloppy code\n\t\tf.Set("value", value)\n\t\treturn value\n\t})\n\tf.Set("called", false)\n\treturn f\n}\n\nfunc onceStrict', '\t\tvalue := apply(fn, jsfunc.SloppyThis(this), arguments) // once.js is sloppy code\n\t\tf.Set("called", true)\n\t\tf.Set("value", value)\n\t\treturn value\n\t})\n\tf.Set("called", false)\n\treturn f\n}\n\nfunc onceStrict'],
  ['once: the props of onceStrict in the other order', ON, '\tf.Set("onceError", jsop.Add(name, " shouldn\'t be called more than once"))\n\tf.Set("called", false)', '\tf.Set("called", false)\n\tf.Set("onceError", jsop.Add(name, " shouldn\'t be called more than once"))'],
  ['wrappy: both arguments not applied', WR, 'if jsvalue.Truthy(fn) && jsvalue.Truthy(callback) {', 'if false {'],
  ['wrappy: any fn', WR, '\tif !js.IsFunction(fn) {\n\t\tpanic(&TypeError{Message: "need wrapper function"})', '\tif false {\n\t\tpanic(&TypeError{Message: "need wrapper function"})'],
  ['wrappy: the callback\'s keys not copied', WR, '\t\t\t\tassign(ret, k, jsop.Get(cb, k))', '\t\t\t\t_ = k'],
  ['wrappy: the first argument is the callback', WR, '\t\t\tcb = args[len(args)-1]', '\t\t\tcb = args[0]'],
  ['wrappy: fn\'s keys not copied', WR, '\t\twrapper.Set(k, jsop.Get(fn, k))', '\t\t_ = k'],
  ['wrappy: strict-mode this', WR, 'ret := jsop.Call(fn, jsfunc.SloppyThis(this), "fn.apply", args...)', 'ret := jsop.Call(fn, this, "fn.apply", args...)'],
  ['wrappy: keys of a string not listed', WR, '\tcase string:\n\t\treturn indices(jsvalue.Len16(x))', '\tcase string:\n\t\treturn nil'],
  ['wrappy: keys of null are none', WR, '\tif jsvalue.IsNull(v) {\n\t\tpanic(js.TypeError("Cannot convert undefined or null to object"))\n\t}\n\tif jsvalue.IsArray(v) {', '\tif jsvalue.IsArray(v) {'],

  // encodeurl
  ['encodeUrl: % kept before non-hex', EU, '%(?:[^0-9A-Fa-f]|[0-9A-Fa-f][^0-9A-Fa-f]|$)', '%(?:[^0-9A-Fa-f]|$)'],
  ['encodeUrl: % at the end kept', EU, '[0-9A-Fa-f][^0-9A-Fa-f]|$))+', '[0-9A-Fa-f][^0-9A-Fa-f]))+'],
  ['encodeUrl: [ and ] encoded', EU, '\\x3F-\\x5F', '\\x3F-\\x5A\\x5C\\x5E\\x5F'],
  ['encodeUrl: lower-case hex', EU, 'const hex = "0123456789ABCDEF"', 'const hex = "0123456789abcdef"'],
  ['encodeUrl: invalid bytes kept', EU, '\tstr = replaceInvalid(str)\n', ''],
  ['encodeUrl: symbols throw', EU, 'str := jsvalue.String(url)', 'str := jsvalue.ToString(url)'],

  // classnames
  ['classNames: numbers dropped', CN, 'if t := js.TypeOf(arg); t == "string" || t == "number" {', 'if t := js.TypeOf(arg); t == "string" {'],
  ['classNames: arrays are objects', CN, '\tif jsvalue.IsArray(arg) {\n\t\treturn classNames(jsvalue.Items(arg), depth+1)', '\tif false {\n\t\treturn classNames(jsvalue.Items(arg), depth+1)'],
  ['classNames: own toString ignored', CN, '\tif tostring.Custom(arg, "arg") {', '\tif false && tostring.Custom(arg, "arg") {'],
  ['classNames: falsy values listed', CN, '\t\tif hasOwn(arg, key) && jsvalue.Truthy(jsop.Get(arg, key)) {', '\t\tif hasOwn(arg, key) {'],
  ['classNames: no space', CN, '\t\treturn jsop.Add(value+" ", newClass).(string)', '\t\treturn jsop.Add(value, newClass).(string)'],
  ['classNames: empty classes appended', CN, '\tif !jsvalue.Truthy(newClass) {\n\t\treturn value\n\t}', ''],
  ['classNames: a shallow MaxDepth', CN, '\tif depth > MaxDepth {', '\tif depth > 2 {'],
  ['bind: this not mapped', CB, '\t\tif v := jsop.Get(this, jsvalue.ToString(name)); jsvalue.Truthy(v) {', '\t\tif v := jsop.Get(this, jsvalue.ToString(name)); false && jsvalue.Truthy(v) {'],
  ['bind: a falsy mapping used', CB, '\t\tif v := jsop.Get(this, jsvalue.ToString(name)); jsvalue.Truthy(v) {', '\t\tif v := jsop.Get(this, jsvalue.ToString(name)); !jsvalue.IsUndefined(v) {'],
  ['bind: object keys not mapped', CB, '\t\t\tclasses = appendClass(classes, mapped(this, key))', '\t\t\tclasses = appendClass(classes, key)'],
  ['bind: nested arrays without this', CB, '\t\treturn classNames(this, jsvalue.Items(arg), depth+1)', '\t\treturn classNames(jsvalue.Undefined{}, jsvalue.Items(arg), depth+1)'],
  ['bind: inherited functions by the model\'s string', CB, '\t\tnewClass = tostring.Source(b)\n', '\t\t_ = b\n'],
  ['dedupe: falsy values kept', CD, 'resultSet.Set(k, jsvalue.Truthy(jsop.Get(object, k)))', 'resultSet.Set(k, true)'],
  ['dedupe: strings not split', CD, '\tarray := space.Split(str, -1)', '\tarray := []string{str}'],
  ['dedupe: \\s without U+FEFF', CD, '\\x{3000}\\x{feff}]+', '\\x{3000}]+'],
  ['dedupe: numbers dropped', CD, '\t} else if argType == "number" {\n\t\t// \'130\'\n\t\tparseNumber(resultSet, arg)', '\t} else if argType == "number" {\n\t\t// \'130\''],
  ['dedupe: own toString ignored', CD, '\tif tostring.Custom(object, "object") {', '\tif false && tostring.Custom(object, "object") {'],
  ['dedupe: falsy names listed', CD, '\t\tif jsvalue.Truthy(classSet.Get(k)) {', '\t\tif true {'],
  ['tostring: Go functions are native', TS, '\t\treturn "function () {}"', '\t\treturn "function () { [native code] }"'],
  ['tostring: a Map\'s toString is native', TS, '\tcase *jsvalue.Map, *jsvalue.Set:\n\t\treturn ObjectToString', '\tcase *jsvalue.Map, *jsvalue.Set:\n\t\treturn builtinToString["Date"]'],
  ['tostring: the toString read once', TS, 'return !includesNative(callToString(Get(arg), expr+".toString"), expr+".toString.toString(...).includes")', 'return !includesNative(callToString(ts, expr+".toString"), expr+".toString.toString(...).includes")'],
  ['tostring: arrays never include it', TS, '\t\t\tif item == "[native code]" {', '\t\t\tif item == "[native code]" && false {'],
  ['tostring: a number\'s own string', TS, '\t\treturn jsnum.String(jsvalue.Float(v))', '\t\treturn "[native code]" + jsnum.String(0)[:0]'],
  ['tostring: a Go map has no toString', TS, '\t// any other Go value is an object with no properties of its own (a Go map, a struct)\n\treturn ObjectToString', '\treturn jsvalue.Undefined{}'],

  // isarray
  ['isArray: a []byte is an array', IA, 'func IsArray(arr any) bool { return jsvalue.IsArray(arr) }', 'func IsArray(arr any) bool { _, b := arr.([]byte); return b || jsvalue.IsArray(arr) }'],

  // statuses
  ['status: the code table not lower case', ST, 'm.Put(jsvalue.ToLowerCase(message.(string)), status)', 'm.Put(message.(string), status)'],
  ['status: codes as strings', ST, '\t\tout.Push(jsvalue.ToNumber(code))', '\t\tout.Push(code)'],
  ['status: messages not lowered', ST, '\tmsg := jsvalue.ToLowerCase(message)', '\tmsg := message'],
  ['status: a string not parsed', ST, '\tif !math.IsNaN(n) {\n\t\treturn getStatusMessage(n)', '\tif !math.IsNaN(n) && false {\n\t\treturn getStatusMessage(n)'],
  ['status: radix 0', ST, 'n := jsnum.ParseIntRadix(str, 10)', 'n := jsnum.ParseInt(str)'],
  ['status: no TypeError', ST, '\tstr, ok := code.(string)\n\tif !ok {', '\tstr, ok := code.(string)\n\tif !ok && false {'],
  ['status: 308 does not redirect', ST, '"307", true, "308", true)', '"307", true)'],
  ['status: the message table not read', ST, '\tif !Message.Has(jsnum.String(code)) {', '\tif !Redirect.Has(jsnum.String(code)) {'],

  // comma-separated-tokens, space-separated-tokens
  ['commaTokens: tokens not trimmed', CST, '\t\ttoken := jsvalue.Trim(input[start:index])', '\t\ttoken := input[start:index]'],
  ['commaTokens: the last empty token kept', CST, '\t\tif token != "" || !end {', '\t\tif true {'],
  ['commaTokens: no last empty entry', CST, '\tif last == "" {\n\t\tinput = spread(values, "values")', '\tif last == "" && false {\n\t\tinput = spread(values, "values")'],
  ['commaTokens: padLeft false ignored', CST, '\tif jsop.Get(settings, "padLeft") != false {', '\tif true {'],
  ['commaTokens: padRight ignored', CST, '\tif jsvalue.Truthy(jsop.Get(settings, "padRight")) {', '\tif false {'],
  ['commaTokens: the result not trimmed', CST, '\treturn jsvalue.Trim(s)\n}\n\n// spread', '\treturn s\n}\n\n// spread'],
  ['commaTokens: a falsy value not empty', CST, '\tif !jsvalue.Truthy(value) {\n\t\tvalue = ""\n\t}\n\tinput := jsvalue.String(value)', '\tinput := jsvalue.String(value)'],
  ['spaceTokens: only spaces split', SST, 'var whitespace = regexp.MustCompile(`[ \\t\\n\\r\\f]+`)', 'var whitespace = regexp.MustCompile(` +`)'],
  ['spaceTokens: input not trimmed', SST, '\tinput := jsvalue.Trim(jsvalue.String(value))', '\tinput := jsvalue.String(value)'],
  ['spaceTokens: a Uint8Array has no join', SST, '\tcase []byte:\n\t\titems := make([]any, len(x))', '\tcase []int8:\n\t\titems := make([]any, len(x))'],

  // punycode
  ['punycode: delimiter not written', PC, '\tif basicLength != 0 {\n\t\toutput = append(output, string(delimiter))', '\tif false {\n\t\toutput = append(output, string(delimiter))'],
  ['punycode: tMin 0', PC, '\ttMin        = 1', '\ttMin        = 0'],
  ['punycode: no overflow check in decode', PC, '\t\t\tif digit > floor((maxInt-i)/w) {', '\t\t\tif false {'],
  ['punycode: no not-basic check', PC, '\t\tif u[j] >= 0x80 {\n\t\t\tfail("not-basic")', '\t\tif false {\n\t\t\tfail("not-basic")'],
  ['punycode: adapt without the first damp', PC, '\t\tdelta = floor(delta / damp)', '\t\tdelta = floor(delta / 2)'],
  ['punycode: uppercase digits', PC, '\tif flag != 0 {\n\t\tupper = 1 << 5\n\t}', '\tif flag == 0 {\n\t\tupper = 1 << 5\n\t}'],
  ['punycode: digits 0-9 are 0-9', PC, '\t\treturn 26 + (int(codePoint) - 0x30)', '\t\treturn int(codePoint) - 0x30'],
  ['punycode: toUnicode keeps case', PC, 'return Decode(jsvalue.ToLowerCase(s[4:]))', 'return Decode(s[4:])'],
  ['punycode: toASCII of ASCII', PC, '\t\t\tif r > 0x7F {\n\t\t\t\treturn "xn--" + Encode(s)', '\t\t\tif r > 0x7E {\n\t\t\t\treturn "xn--" + Encode(s)'],
  ['punycode: email local part encoded', PC, '\tif len(parts) > 1 {\n\t\t// In email', '\tif len(parts) > 9 {\n\t\t// In email'],
  ['punycode: ideographic full stop not a separator', PC, 'strings.NewReplacer(string(rune(0x3002)), ".", ', 'strings.NewReplacer('],
  ['punycode: pairs not combined', PC, '\t\t\tif (extra & 0xFC00) == 0xDC00 { // Low surrogate.', '\t\t\tif false { // Low surrogate.'],
  ['punycode: code points above U+10FFFF', PC, 'n < 0 || n > 0x10FFFF ||', 'n < 0 ||'],
  ['punycode: labels mapped from the first', PC, '\tfor length > 0 {\n\t\tlength--\n\t\tresult[length] = callback(array[length])\n\t}', '\tfor i := range array {\n\t\tresult[i] = callback(array[i])\n\t}\n\t_ = length'],
  ['punycode: a typed array has no lastIndexOf', PC, '\t\tcase []byte, *jsvalue.TypedArray:\n\t\t\t// %TypedArray%.prototype.lastIndexOf', '\t\tcase *jsvalue.TypedArray:\n\t\t\t// %TypedArray%.prototype.lastIndexOf'],

  // deepmerge
  ['deepmerge: dates mergeable', DM, '\tcase *jsvalue.RegExp, *jsvalue.Date:\n\t\treturn true\n\t}\n\treturn isReactElement(value)', '\tcase *jsvalue.RegExp:\n\t\treturn true\n\t}\n\treturn isReactElement(value)'],
  ['deepmerge: React elements mergeable', DM, '\treturn isReactElement(value)\n}', '\treturn false\n}'],
  ['deepmerge: clone false ignored', DM, '\tif !js.Same(jsop.Get(options, "clone"), false) &&', '\tif true &&'],
  ['deepmerge: arrays not concatenated', DM, '\tif jsvalue.IsArray(source) {\n\t\treturn append(items, jsvalue.Items(source)...)\n\t}', '\tif jsvalue.IsArray(source) {\n\t\treturn items\n\t}'],
  ['deepmerge: customMerge result ignored', DM, '\tif js.IsFunction(customMerge) {\n\t\treturn customMerge\n\t}', '\t_ = customMerge'],
  ['deepmerge: symbols not merged', DM, '\t\tfor _, s := range x.SymbolKeys() {\n\t\t\tout = append(out, s)\n\t\t}\n\t\treturn out\n\tcase string:', '\t\treturn out\n\tcase string:'],
  ['deepmerge: unsafe keys merged', DM, '\t\tif propertyIsUnsafe(target, key) {\n\t\t\tcontinue\n\t\t}', ''],
  ['deepmerge: in without the prototype', DM, '\treturn js.Has(object, property.(string))', '\tif o, ok := object.(*jsvalue.Object); ok {\n\t\treturn o.Has(property.(string))\n\t}\n\treturn js.Has(object, property.(string))'],
  ['deepmerge: the target not cloned', DM, '\tif jsvalue.Truthy(call(jsop.Get(options, "isMergeableObject"), options, "options.isMergeableObject", target)) {\n\t\tfor _, key := range getKeys(target) {\n\t\t\tput(destination, key, cloneUnlessOtherwiseSpecified(get(target, key), options, depth))', '\tif jsvalue.Truthy(call(jsop.Get(options, "isMergeableObject"), options, "options.isMergeableObject", target)) {\n\t\tfor _, key := range getKeys(target) {\n\t\t\tput(destination, key, get(target, key))'],
  ['deepmerge: options not assigned', DM, '\tset(options, "cloneUnlessOtherwiseSpecified", cloneFunc)', ''],
  ['deepmerge: a custom arrayMerge ignored', DM, '\tif !jsvalue.Truthy(am) {\n\t\tam = defaultArrayMergeFunc\n\t}', '\tam = defaultArrayMergeFunc'],
  ['deepmerge: types matched by array alone', DM, '\tif !sourceAndTargetTypesMatch {', '\tif !sourceAndTargetTypesMatch && sourceIsArray {'],
  ['deepmerge: __proto__ an own key', DM, '\tdestination.Put(key.(string), value)', '\tdestination.Set(key.(string), value)'],
  ['deepmerge: all with no array check', DM, '\tif !jsvalue.IsArray(array) {\n\t\tpanic(&Error{Message: "first argument should be an array"})', '\tif false {\n\t\tpanic(&Error{Message: "first argument should be an array"})'],
  ['deepmerge: enumerable asked once of a host', DM, '\t\treturn x.HasOwnProperty(k) && x.HasOwnProperty(k)', '\t\treturn x.HasOwnProperty(k)'],

  // normalize-path
  ['normalizePath: namespaces not kept', NP, '\t\tif (ch == "?" || ch == ".") && strings.HasPrefix(p, `\\\\`) {', '\t\tif (ch == "?" || ch == ".") && false {'],
  ['normalizePath: stripTrailing by truthiness', NP, 'if stripTrailing != false && segs[len(segs)-1] == "" {', 'if jsvalue.Truthy(stripTrailing) && segs[len(segs)-1] == "" {'],
  ['normalizePath: a backslash alone kept', NP, '\tif p == `\\` || p == "/" {', '\tif p == "/" {'],

  // ieee754
  ['ieee754: shift count not masked', IE, 'return float64(toInt32(x) << (uint32(toInt32(y)) & 31))', 'return float64(toInt32(x) << (uint32(toInt32(y)) & 63))'],
  ['ieee754: no subnormals', IE, '\tif e == 0.0 {\n\t\te = 1 - eBias', '\tif e == 0.0 {\n\t\te = 0 - eBias'],
  ['ieee754: NaN read as infinity', IE, '\t\tif jsvalue.Truthy(m) {\n\t\t\treturn math.NaN()', '\t\tif false {\n\t\t\treturn math.NaN()'],
  ['ieee754: no rounding term', IE, '\t\trt = math.Pow(2, -24) - math.Pow(2, -77)', '\t\trt = 0'],
  ['ieee754: -0 positive', IE, ' || (jsvalue.IsNumber(value) && jsvalue.Float(value) == 0 && 1/jsvalue.Float(value) < 0)', ''],
  ['ieee754: overflow not infinite', IE, '\t\tif e+eBias >= eMax {\n\t\t\tm = 0\n\t\t\te = eMax', '\t\tif e+eBias > eMax {\n\t\t\tm = 0\n\t\t\te = eMax'],
  ['ieee754: bytes past the end of a Uint8Array kept', IE, '\t\t\tif n < uint64(len(b)) {\n\t\t\t\tb[n] = toUint8(v)\n\t\t\t}', '\t\t\tb[n%uint64(len(b))] = toUint8(v)'],
  ['ieee754: + always numeric', IE, 'e, i, nBits = jsop.Add(mul(e, 256.0), get(buffer, jsop.Add(offset, i))), jsop.Add(i, d), sub(nBits, 8.0)', 'e, i, nBits = mul(e, 256.0)+mustNumber(get(buffer, jsop.Add(offset, i))), jsop.Add(i, d), sub(nBits, 8.0)'],
  ['ieee754: BigInts not mixed', IE, '\tif xb || yb {\n\t\tpanic(mixError())\n\t}', '\t_, _ = xb, yb'],
  ['ieee754: the sign bit not written', IE, '\tset(buffer, k, or(get(buffer, k), s*128))', '\tset(buffer, k, or(get(buffer, k), s*0))'],

  // escape-string-regexp
  ['escapeStringRegexp: - kept', ESR, 'return strings.ReplaceAll(b.String(), "-", `\\x2d`)', 'return b.String()'],
  ['escapeStringRegexp: | kept', ESR, 'strings.IndexByte(`|\\{}()[]^$+*?.`, str[i]) >= 0', 'strings.IndexByte(`\\{}()[]^$+*?.`, str[i]) >= 0'],
  ['escapeStringRegexp: no TypeError', ESR, '\tif !ok {\n\t\tpanic(&TypeError{Message: "Expected a string"})', '\tif !ok && false {\n\t\tpanic(&TypeError{Message: "Expected a string"})'],

  // object-assign
  ['objectAssign: symbols not copied', OA, '\t\tfor _, s := range x.SymbolKeys() {\n\t\t\tout = append(out, s)\n\t\t}\n\t\treturn out\n\tcase string:', '\t\treturn out\n\tcase string:'],
  ['objectAssign: the ponyfill\'s message is native', OA, 'to := toObject(target, "Object.assign cannot be called with null or undefined")', 'to := toObject(target, "Cannot convert undefined or null to object")'],
  ['objectAssign: string sources not indexed', OA, '\tcase string:\n\t\tfor i := 0; i < jsvalue.Len16(x); i++ {', '\tcase string:\n\t\tfor i := 0; i < 0; i++ {'],
  ['objectAssign: __proto__ an own key', OA, '\tcase *jsvalue.Object:\n\t\tt.Put(name, v)', '\tcase *jsvalue.Object:\n\t\tt.Set(name, v)'],
  ['objectAssign: enumerable not asked of a host', OA, '\t\t\tif enumerable(source, k) {', '\t\t\tif true {'],
  ['objectAssign: the ponyfill skips symbols', OA, '\t\t\tfor _, symbol := range o.SymbolKeys() {\n\t\t\t\tset(to, symbol, o.GetSymbol(symbol))', '\t\t\tfor _, symbol := range o.SymbolKeys()[:0] {\n\t\t\t\tset(to, symbol, o.GetSymbol(symbol))'],
  ['objectAssign: the ponyfill lists a host once', OA, '\t\t\th.OwnPropertyKeys()\n\t\t\tcontinue', '\t\t\tcontinue'],

  // range-parser
  ['rangeParser: no -2', RP, '\tif index == -1 {\n\t\treturn -2.0', '\tif index == -2 {\n\t\treturn -2.0'],
  ['rangeParser: suffix ranges from the start', RP, '\t\t\tstart = sub(size, end)\n\t\t\tend = sub(size, 1)', '\t\t\tstart = end\n\t\t\tend = sub(size, 1)'],
  ['rangeParser: ends not cut', RP, '\t\tif end > sub(size, 1) {\n\t\t\tend = sub(size, 1)\n\t\t}', ''],
  ['rangeParser: reversed ranges kept', RP, '|| start > end ||', '||'],
  ['rangeParser: adjacent ranges not combined', RP, '\t\tif rng.start > current.end+1 {', '\t\tif rng.start > current.end {'],
  ['rangeParser: combined in start order', RP, '\tsort.SliceStable(ordered, func(i, j int) bool { return ordered[i].index-ordered[j].index < 0 })', ''],
  ['rangeParser: combine ignored', RP, '\tif jsvalue.Truthy(options) && jsvalue.Truthy(jsop.Get(options, "combine")) {', '\tif jsvalue.Truthy(options) && jsvalue.Truthy(jsop.Get(options, "combine")) && false {'],
  ['rangeParser: the first index of a combined range kept', RP, '\t\t\tcurrent.index = math.Min(current.index, rng.index)', ''],

  // fast-json-stable-stringify
  ['stableStringify: toJSON ignored', FJ, '\t\tif jsvalue.Truthy(node) && jsvalue.Truthy(get(node, "toJSON")) && js.IsFunction(get(node, "toJSON")) {', '\t\tif false {'],
  ['stableStringify: NaN written', FJ, '\t\t\tif math.IsNaN(f) || math.IsInf(f, 0) {\n\t\t\t\treturn "null"', '\t\t\tif math.IsInf(f, 0) {\n\t\t\t\treturn "null"'],
  ['stableStringify: undefined array items dropped', FJ, '\t\t\t\t} else {\n\t\t\t\t\tout += "null"\n\t\t\t\t}', '\t\t\t\t}'],
  ['stableStringify: cycles always thrown', FJ, '\t\t\t\tif cycles {\n\t\t\t\t\treturn jsvalue.JSONQuote("__cycle__")', '\t\t\t\tif cycles && false {\n\t\t\t\t\treturn jsvalue.JSONQuote("__cycle__")'],
  ['stableStringify: seen not left', FJ, '\t\tseen = append(seen[:seenIndex], seen[seenIndex+1:]...)\n', '\t\t_ = seenIndex\n'],
  ['stableStringify: keys unsorted', FJ, '\t\t\t\tjssort.Sort(keys, compareDefault)\n', ''],
  ['stableStringify: cmp with keys reversed', FJ, 'return toNumber(jsop.Call(f, jsvalue.Undefined{}, "f", aobj, bobj))', 'return toNumber(jsop.Call(f, jsvalue.Undefined{}, "f", bobj, aobj))'],
  ['stableStringify: cycles truthy', FJ, '\tif js.TypeOf(jsop.Get(opts, "cycles")) == "boolean" {\n\t\tcycles = jsop.Get(opts, "cycles").(bool)\n\t}', '\tcycles = jsvalue.Truthy(jsop.Get(opts, "cycles"))'],
  ['stableStringify: BigInts as numbers', FJ, '\t\t\tcase *big.Int:\n\t\t\t\tpanic(js.TypeError("Do not know how to serialize a BigInt"))', '\t\t\tcase *big.Int:\n\t\t\t\treturn x.String()'],
  ['stableStringify: invalid dates as strings', FJ, '\tif math.IsNaN(t) || math.IsInf(t, 0) {\n\t\treturn nil\n\t}', ''],
  ['stableStringify: a falsy cmp is no TypeError', FJ, '\t\t\t\tif !jsvalue.IsUndefined(c) {', '\t\t\t\tif false {'],

  // camelcase
  ['camelCase: no dash before upper case', CC, '\t\tif isLastCharLower && isUpper(character) {', '\t\tif isLastCharLower && isUpper(character) && false {'],
  ['camelCase: no dash in an upper-case run', CC, '\t\t} else if isLastCharUpper && isLastLastCharUpper && isLower(character) {', '\t\t} else if isLastCharUpper && isLastLastCharUpper && isLower(character) && false {'],
  ['camelCase: leading separators kept', CC, '\tstr = strings.TrimLeft(str, "_.- ")', ''],
  ['camelCase: consecutive upper case not kept', CC, '\tif jsvalue.Truthy(preserveConsecutive) {\n\t\tstr = preserveConsecutiveUppercase(str, toLowerCase)', '\tif jsvalue.Truthy(preserveConsecutive) && false {\n\t\tstr = preserveConsecutiveUppercase(str, toLowerCase)'],
  ['camelCase: identifiers not uppercased', CC, '\t\t\tb.WriteString(toUpperCase(string(rs[j])))\n\t\t\ti = j + 1', '\t\t\tb.WriteString(string(rs[j]))\n\t\t\ti = j + 1'],
  ['camelCase: no backtracking to an underscore', CC, '\t\t\tfor k > i && rs[k] != \'_\' {', '\t\t\tfor k > i {'],
  ['camelCase: letters after digits not uppercased', CC, '\t\t\tb.WriteString(toUpperCase(string(rs[i : j+1])))', '\t\t\tb.WriteString(string(rs[i : j+1]))'],
  ['camelCase: a separator alone at the end kept', CC, '\t\t\tb.WriteString(toUpperCase(""))\n\t\t\ti = j', '\t\t\tb.WriteString(string(rs[i:j]))\n\t\t\ti = j'],
  ['camelCase: \\p{N} not an identifier', CC, 'func isIdentifier(c rune) bool { return c == \'_\' || in(alphaRanges, c) || in(nRanges, c) }', 'func isIdentifier(c rune) bool { return c == \'_\' || in(alphaRanges, c) }'],
  ['camelCase: pascalCase ignored', CC, '\tif jsvalue.Truthy(pascalCase) {\n\t\tu := utf16.Encode', '\tif false {\n\t\tu := utf16.Encode'],
  ['camelCase: one character not mapped', CC, '\tif len(units) == 1 {\n\t\tif jsvalue.Truthy(pascalCase) {\n\t\t\treturn toUpperCase(str)\n\t\t}\n\t\treturn toLowerCase(str)\n\t}', ''],
  ['camelCase: array items not trimmed', CC, '\t\t\tparts = append(parts, jsvalue.Trim(s))', '\t\t\tparts = append(parts, s)'],
  ['camelCase: an empty string mapped for a surrogate not called', CC, '\t\tf("")\n\t\treturn []uint16{u}', '\t\treturn []uint16{u}'],

  // jslocale
  ['jslocale: only the first element skipped', JL, '\t\treturn append(out, tag)\n\t}\n\treturn out', '\t\tout = append(out, tag)\n\t}\n\treturn out'],
  ['jslocale: the default locale Turkish', JL, '\tif len(list) == 0 {\n\t\treturn ""\n\t}', '\tif len(list) == 0 {\n\t\treturn "tr"\n\t}'],
  ['jslocale: aliases not followed', JL, '\treturn specialLanguages[first]', '\tswitch first {\n\tcase "tr", "az", "lt", "el":\n\t\treturn first\n\t}\n\treturn ""'],
  ['jslocale: numbers are language IDs', JL, 'if _, ok := kValue.(string); !ok && !js.IsObject(kValue) {', 'if _, ok := kValue.(string); !ok && !js.IsObject(kValue) && !jsvalue.IsNumber(kValue) {'],
  ['jslocale: messages in lower case', JL, 'panic(&jsvalue.RangeError{Message: "Invalid language tag: " + latin1(tag)})', 'panic(&jsvalue.RangeError{Message: "Invalid language tag: " + latin1(asciiLower(tag))})'],
  ['jslocale: the first stage skipped', JL, '\tif !startsWithUnicodeLanguageID(tag) {', '\tif false {'],
  ['jslocale: duplicate variants allowed', JL, '\t\tif variants[parts[i]] {\n\t\t\treturn false\n\t\t}\n\t\tvariants[parts[i]] = true\n\t\tl.variant(parts[i])', '\t\tvariants[parts[i]] = true\n\t\tl.variant(parts[i])'],
  ['jslocale: duplicate singletons allowed', JL, '\t\tif singletons[s] {\n\t\t\treturn false\n\t\t}', ''],
  ['jslocale: four-letter languages', JL, 'return allAlpha(s) && (len(s) >= 2 && len(s) <= 3 || len(s) >= 5 && len(s) <= 8)', 'return allAlpha(s) && len(s) >= 2 && len(s) <= 8'],
  ['jslocale: empty u extensions', JL, '\treturn n > 0\n}\n\n// tExtension', '\treturn true\n}\n\n// tExtension'],
  ['jslocale: Turkish I always dotless', JL, '\t\tcase c == 0x49 && !isFollowedByDotAbove(rs, i):', '\t\tcase c == 0x49:'],
  ['jslocale: the dot after I kept', JL, '\t\tcase c == 0x307 && isPrecededByI(rs, i):\n', ''],
  ['jslocale: accents skipped as any mark', JL, '\t\tif dotType(rs[j]) != otherAccent {\n\t\t\treturn false\n\t\t}\n\t}\n\treturn false\n}\n\n// isPrecededByI', '\t\tif dotType(rs[j]) == noDot {\n\t\t\treturn false\n\t\t}\n\t}\n\treturn false\n}\n\n// isPrecededByI'],
  ['jslocale: Lithuanian I never dotted', JL, '\t\tcase (c == 0x49 || c == 0x4a || c == 0x12e) && isFollowedByMoreAbove(rs, i):', '\t\tcase (c == 0x49 || c == 0x4a || c == 0x12e) && isFollowedByMoreAbove(rs, i) && false:'],
  ['jslocale: Lithuanian Ì as root', JL, '\t\tcase c == 0xcc:\n\t\t\tb.WriteString("i" + string(rune(0x307)) + string(rune(0x300)))\n', ''],
  ['jslocale: Lithuanian dot kept in upper case', JL, '\t\tif c == 0x307 && isPrecededBySoftDotted(rs, i) {\n\t\t\tcontinue\n\t\t}', '\t\tif c == 0x307 && isPrecededBySoftDotted(rs, i) && false {\n\t\t\tcontinue\n\t\t}'],
  ['jslocale: Turkish i upper as root', JL, 'return jsvalue.ToUpperCase(strings.ReplaceAll(s, "i", string(rune(0x130))))', 'return jsvalue.ToUpperCase(s)'],
  ['jslocale: Greek upper as root', JL, '\tcase "el":\n\t\treturn toUpperGreek(s)', '\tcase "el":\n\t\treturn jsvalue.ToUpperCase(s)'],
  ['jslocale: no dialytika added', JL, '\t\t\t\t(upper == 0x399 || upper == 0x3A5) {', '\t\t\t\t(upper == 0x399) {'],
  ['jslocale: iota subscript dropped', JL, '\t\t\tfor numYpogegrammeni > 0 {\n\t\t\t\tdest = append(dest, 0x399)', '\t\t\tfor numYpogegrammeni > 0 {\n\t\t\t\tdest = append(dest, 0x345)'],
  ['jslocale: disjunctive eta loses its tonos', JL, '\t\t\t\t\tupper = 0x389 // Preserve the precomposed form.', '\t\t\t\t\tupper = 0x397'],
  ['jslocale: eta followed by a letter keeps its tonos', JL, '\t\t\t\t!isFollowedByCasedLetter(src, nextIndex) {', '\t\t\t\ttrue {'],
  ['jslocale: diacritics not skipped', JL, '\t\t\t\tif diacriticData != 0 {', '\t\t\t\tif false && diacriticData != 0 {'],
  ['jslocale: case-ignorable letters end a word', JL, '\t\tif ignorable {\n\t\t\t// Case-ignorable, continue with the loop.', '\t\tif ignorable && false {\n\t\t\t// Case-ignorable, continue with the loop.'],
  ['jslocale: precomposed dialytika as combining', JL, '\t\t\t\tif state&afterVowelWithPrecomposedAccent != 0 {\n\t\t\t\t\tdata |= hasDialytika', '\t\t\t\tif false {\n\t\t\t\t\tdata |= hasDialytika'],
  ['jslocale: no messages of bytes', JL, '\t\trs[i] = rune(s[i])', '\t\trs[i] = rune(s[i]) & 0x7F'],

  // jsfunc
  ['jsfunc: own properties shadowed by name', JF, '\tif v, ok := f.Props.Lookup(key); ok {\n\t\treturn v\n\t}\n\tswitch key {\n\tcase "name":', '\tswitch key {\n\tcase "name":'],
  ['jsfunc: name writable', JF, '\tif key == "name" || key == "length" {\n\t\treturn\n\t}\n\tf.Props.Set(key, value)', '\tf.Props.Set(key, value)'],
  ['jsfunc: CallJS with a this', JF, 'func (f *Func) CallJS(args ...any) any { return f.Call(jsvalue.Undefined{}, args...) }', 'func (f *Func) CallJS(args ...any) any { return f.Call(nil, args...) }'],
  ['jsfunc: GlobalThis not given', JF, '\tif jsvalue.IsNullish(this) {\n\t\treturn GlobalThis\n\t}', ''],

  // jssort
  ['jssort: no binary insertion below 8', JS, '\tif len(items) < 8 {', '\tif len(items) < 2 {'],
  ['jssort: binary insertion below 16', JS, '\tif len(items) < 8 {', '\tif len(items) < 16 {'],
  ['jssort: NaN not 0', JS, '\tif math.IsNaN(v) {\n\t\treturn 0\n\t}', '\tif math.IsNaN(v) && false {\n\t\treturn 0\n\t}'],
  ['jssort: insertion not stable', JS, '\t\t\tif order < 0 {\n\t\t\t\tright = mid\n\t\t\t} else {\n\t\t\t\tleft = mid + 1\n\t\t\t}', '\t\t\tif order <= 0 {\n\t\t\t\tright = mid\n\t\t\t} else {\n\t\t\t\tleft = mid + 1\n\t\t\t}'],
  ['jssort: descending runs not reversed', JS, '\tif isDescending {\n\t\treverseRange(work, lowArg, lowArg+runLength)\n\t}', ''],
  ['jssort: equal elements end a descending run', JS, '\t\tif isDescending {\n\t\t\tif order >= 0 {', '\t\tif isDescending {\n\t\t\tif order > 0 {'],
  ['jssort: minrun of 32', JS, '\tfor n >= 64 {', '\tfor n >= 32 {'],
  ['jssort: minGallop 3', JS, 'const minGallopWins = 7', 'const minGallopWins = 3'],
  ['jssort: no galloping penalty', JS, '\t\tminGallop++\n\t\ts.minGallop = minGallop\n\t}\n}\n\nfunc (s *state) mergeHigh', '\t\ts.minGallop = minGallop\n\t}\n}\n\nfunc (s *state) mergeHigh'],
  ['jssort: merge invariant on two runs', JS, '\t\tif !s.runInvariantEstablished(n+1) || !s.runInvariantEstablished(n) {', '\t\tif !s.runInvariantEstablished(n+1) {'],
  ['jssort: gallopLeft for the right key', JS, '\tk := s.gallopRight(work, keyRight, baseA, lengthA, 0)', '\tk := s.gallopLeft(work, keyRight, baseA, lengthA, 0)'],
  ['jssort: always mergeLow', JS, '\tif lengthA <= lengthB {\n\t\ts.mergeLow(baseA, lengthA, baseB, lengthB)', '\tif true {\n\t\ts.mergeLow(baseA, lengthA, baseB, lengthB)'],

  // pathe
  ['pathe: delimiter of win32 ":"', PA, '\tif platform == "win32" {\n\t\treturn ";"', '\tif platform == "windows" {\n\t\treturn ";"'],
  ['pathe: _platforms not read', PA, 'jsvalue.Undefined{}), name); jsvalue.Truthy(v) {', 'jsvalue.Undefined{}), name); jsvalue.Truthy(v) && false {'],
  ['pathe: no cwd is "."', PA, '\t\tif Cwd == nil {\n\t\t\treturn "/"', '\t\tif Cwd == nil {\n\t\t\treturn "."'],
  ['path: drive letters not upper case', PP, '\t\ts = strings.ToUpper(s[:loc[1]]) + s[loc[1]:]', ''],
  ['path: a falsy input normalized', PP, '\tif !jsvalue.Truthy(input) {\n\t\treturn input\n\t}', '\tif jsvalue.IsNullish(input) {\n\t\treturn input\n\t}'],
  ['path: UNC paths as any', PP, '\tif isUNCPath {\n\t\tif !isPathAbsolute {', '\tif isUNCPath && false {\n\t\tif !isPathAbsolute {'],
  ['path: trailing separator dropped', PP, '\tif trailingSeparator {\n\t\tp += "/"\n\t}', ''],
  ['path: drive letter without its slash', PP, '\tif driveLetterRE.MatchString(p) {\n\t\tp += "/"\n\t}', ''],
  ['path: resolve without cwd', PP, '\t\t\tpath = cwd()', '\t\t\tpath = "/"'],
  ['path: .. never above the root', PP, '\t\tif allowAboveRoot {\n\t\t\t\t\tif len(res) > 0 {', '\t\tif false {\n\t\t\t\t\tif len(res) > 0 {'],
  ['path: . segments kept', PP, '\t\t\tif lastSlash == index-1 || dots == 1 {', '\t\t\tif lastSlash == index-1 {'],
  ['path: //. is absolute', PP, '|^[/\\\\]{2}(?:[^.]|$)|', '|^[/\\\\]{2}|'],
  ['path: extname of ..', PP, '\tif p == ".." {\n\t\treturn ""\n\t}', ''],
  ['path: extname of a dot at the end', PP, '`[^\\n\\r\\x{2028}\\x{2029}](\\.[^./]+|\\.)$`', '`[^\\n\\r\\x{2028}\\x{2029}](\\.[^./]+)$`'],
  ['path: relative across drives', PP, '\tif At(toParts[0], 1) == ":" && At(fromParts[0], 1) == ":" && fromParts[0] != toParts[0] {', '\tif false {'],
  ['path: dirname of a drive without its slash', PP, '\tif len(segments) == 1 && driveLetterRE.MatchString(segments[0]) {\n\t\tsegments[0] += "/"', '\tif false {\n\t\tsegments[0] += "/"'],
  ['path: format\'s extension without its dot', PP, '\t\t\text = jsop.Add(".", jsop.Get(p, "ext")).(string)', '\t\t\text = jsvalue.ToString(jsop.Get(p, "ext"))'],
  ['path: format without resolve', PP, '\tif jsvalue.Truthy(jsop.Get(p, "root")) {\n\t\treturn NormalizeWindowsPath(Resolve(segments...)).(string)', '\tif false {\n\t\treturn NormalizeWindowsPath(Resolve(segments...)).(string)'],
  ['path: basename\'s extension kept', PP, '\tif jsvalue.Truthy(extension) && endsWith(lastSegment, extension) {', '\tif false {'],
  ['path: slice of NaN to the end', PP, '\tcase end != end:\n\t\tend = 0', '\tcase end != end:\n\t\tend = n'],
  ['path: parse\'s root with backslashes', PP, '\t\troot = strings.ReplaceAll(m, `\\`, "/")', '\t\troot = m'],
  ['path: the string\'s String methods on numbers', PP, '\tpanic(js.NotAFunction(expr))\n}', '\treturn jsvalue.ToString(v)\n}'],
  ['utils: no alias sorting', PU, '\tjssort.Sort(items, func(x, y any) float64 {\n\t\ta, b := x.([2]any)[0].(string), y.([2]any)[0].(string)\n\t\treturn splitLength(b) - splitLength(a)\n\t})', ''],
  ['utils: aliases not rewritten', PU, '\t\t\t\tout.Set(key, jsop.Add(out.Get(alias), path.FromUnits(path.Units(s)[len(path.Units(alias)):])))', ''],
  ['utils: undefined is no separator', PU, 'return v == "/" || v == `\\` || jsvalue.IsUndefined(v)', 'return v == "/" || v == `\\`'],
  ['utils: not marked', PU, '\tmark(out)\n\treturn out', '\treturn out'],
  ['utils: trailing slash of the alias kept', PU, '\t\tif hasTrailingSlash(alias) {\n\t\t\ta = sliceButLast(alias).(string)\n\t\t}', ''],
  ['utils: reverse matches unsorted', PU, '\tjssort.Sort(matches, func(x, y any) float64 {', '\tjssort.Sort(matches[:0], func(x, y any) float64 {'],
  ['utils: filename keeps its extension', PU, '\treturn path.FromUnits(u[:separatorIndex])', '\treturn path.FromUnits(u)'],
  ['utils: a dotfile loses its name', PU, '\tif separatorIndex <= 0 {', '\tif separatorIndex < 0 {'],
  ['utils: the import build\'s name', PU, 'if !startsWith(pp, alias, "_path$1.startsWith") {\n\t\t\tcontinue\n\t\t}\n\t\ta := alias\n\t\tif hasTrailingSlash(alias) {\n\t\t\ta = sliceButLast(alias).(string)', 'if !startsWith(pp, alias, "_path.startsWith") {\n\t\t\tcontinue\n\t\t}\n\t\ta := alias\n\t\tif hasTrailingSlash(alias) {\n\t\t\ta = sliceButLast(alias).(string)'],

  // zeptomatch
  ['zeptomatch: **/* not .*', ZM, '\t}, constant(".*"))\n\t// cr:', '\t}, constant("[^/]*"))\n\t// cr:'],
  ['zeptomatch: **/name anywhere', ZM, '\t\tprefix := "(?:^|/)"\n\t\tif g[0] != nil {\n\t\t\tprefix = ""\n\t\t}\n\t\treturn str(".*" + prefix + strings.ReplaceAll(*g[1], ".", `\\.`))', '\t\tprefix := ""\n\t\tif g[0] != nil {\n\t\t\tprefix = ""\n\t\t}\n\t\treturn str(".*" + prefix + strings.ReplaceAll(*g[1], ".", `\\.`))'],
  ['zeptomatch: an even run of ! not dropped', ZM, '\t\tif c%2 == 0 {\n\t\t\tfrom = c - 1\n\t\t}', ''],
  ['zeptomatch: double negation kept', ZM, '\tfr := or(hr, dr)', '\tfr := or(hr)\n\t_ = dr'],
  ['zeptomatch: /**/ matches one segment', ZM, '}, constant("(?:/.+/|/)"))', '}, constant("(?:/[^/]+/|/)"))'],
  ['zeptomatch: a leading **/ anchored', ZM, '}, constant("(?:^|.*/)"))', '}, constant(".*/"))'],
  ['zeptomatch: * crosses slashes', ZM, 'yr := regexRule(literal("*"), constant("[^/]*"))', 'yr := regexRule(literal("*"), constant(".*"))'],
  ['zeptomatch: ? matches a slash', ZM, 'k := stringRule("?", "[^/]")', 'k := stringRule("?", ".")'],
  ['zeptomatch: [! is no negation', ZM, '\tar := regexRule(one(func(u uint16) bool { return u == \'!\' || u == \'^\' }), constant("^/"))', '\tar := regexRule(one(func(u uint16) bool { return u == \'^\' }), constant("^/"))'],
  ['zeptomatch: numeric ranges unpadded', ZM, '\t\t\tfor len(utf16.Encode([]rune(s))) < width {', '\t\t\tfor len(utf16.Encode([]rune(s))) < width-width {'],
  ['zeptomatch: letter ranges keep case', ZM, '\t\t\tif upper {\n\t\t\t\tout = strings.ToUpper(out)\n\t\t\t}', ''],
  ['zeptomatch: commas kept in braces', ZM, '\tir := stringRule(",", "|")', '\tir := stringRule(",", ",")'],
  ['zeptomatch: *** not one star', ZM, '\t\tif e-i < 3 {\n\t\t\treturn 0, nil, false\n\t\t}\n\t\treturn e - i, nil, true\n\t}, constant("*"))', '\t\tif e-i < 30 {\n\t\t\treturn 0, nil, false\n\t\t}\n\t\treturn e - i, nil, true\n\t}, constant("*"))'],
  ['zeptomatch: ** after a character not one star', ZM, '\t}, func(_ string, g []*string) *string { return str(*g[0] + "*") })\n\tqr :=', '\t}, func(_ string, g []*string) *string { return str(*g[0] + "**") })\n\tqr :='],
  ['zeptomatch: indexMax not followed', ZM, '\t\tst.index += length\n\t\tst.indexMax = max(st.indexMax, st.index)\n\t\treturn true\n\t}\n}\n\n// stringRule', '\t\tst.index += length\n\t\treturn true\n\t}\n}\n\n// stringRule'],
  ['zeptomatch: output not restored', ZM, '\t\t\tif len(st.output) != length {\n\t\t\t\tst.output = st.output[:length]\n\t\t\t}', '\t\t\t_ = length'],
  ['zeptomatch: the cache of Object.prototype\'s names', ZM, '\t\tif js.ObjectPrototypeNames[key] {\n\t\t\treturn protoValue{name: key}\n\t\t}', ''],
  ['zeptomatch: a cache of their own per glob', ZM, '\t\tif ok {\n\t\t\treturn v\n\t\t}\n\t\tif js.ObjectPrototypeNames', '\t\tif ok && false {\n\t\t\treturn v\n\t\t}\n\t\tif js.ObjectPrototypeNames'],
  ['zeptomatch: Object\'s source text', ZM, '\t\treturn "function Object() { [native code] }"', '\t\treturn "function constructor() { [native code] }"'],
  ['zeptomatch: a trailing slash always kept', ZM, '\tif strings.HasSuffix(o, "/") && !t {', '\tif strings.HasSuffix(o, "/") && !t && false {'],
  ['zeptomatch: an empty list matches', ZM, '\tif len(n) == 0 {\n\t\treturn false\n\t}', '\tif len(n) == 0 {\n\t\treturn true\n\t}'],
  ['zeptomatch: halves of astral characters lost', ZM, '\t\tif i+5 < len(s) && s[i] == 0xED', '\t\tif false && s[i] == 0xED'],
  ['zeptomatch: line terminators any', ZM, 'func isLineTerminator(u uint16) bool { return u == \'\\n\' || u == \'\\r\' || u == 0x2028 || u == 0x2029 }', 'func isLineTerminator(u uint16) bool { return u == \'\\n\' }'],
  ['zeptomatch: non-strings parsed', ZM, '\t\tif !st.isString {\n\t\t\tpanic(js.TypeError("n.input.startsWith is not a function"))\n\t\t}', ''],
  ['jsre: ranges never out of order', ZR, '\t\t\tif lo > hi {\n\t\t\t\tp.fail("Range out of order in character class")\n\t\t\t}', '\t\t\tif lo > hi {\n\t\t\t\tlo, hi = hi, lo\n\t\t\t}'],
  ['jsre: class escapes make ranges', ZR, '\t\t\tif loEscape != 0 || hiEscape != 0 {', '\t\t\tif false {'],
  ['jsre: octal escapes of one digit', ZR, '\t\tfor n < 3 && p.pos < len(p.src)', '\t\tfor n < 1 && p.pos < len(p.src)'],
  ['jsre: \\c a control escape always', ZR, '\t\t// the backslash is a character, and the c after it is read next\n\t\treturn \'\\\\\'', '\t\tp.pos++\n\t\treturn 0'],
  ['jsre: \\b in a class is a word boundary character', ZR, '\t\treturn \'\\b\' // only reached in a class', '\t\treturn \'b\' // only reached in a class'],
  ['jsre: \\s without U+FEFF', ZR, '0x205f, 0x3000, 0xfeff:', '0x205f, 0x3000:'],
  ['jsre: lookahead not negated', ZR, '\t\tif found == x.negate {\n\t\t\treturn false\n\t\t}', '\t\tif !found {\n\t\t\treturn false\n\t\t}'],
  ['jsre: ^ anywhere', ZR, '\t\treturn pos == 0 && k(pos)', '\t\treturn k(pos)'],
  ['jsre: a search only at 0', ZR, '\tfor start := 0; start <= len(m.input); start++ {', '\tfor start := 0; start <= 0; start++ {'],
  ['jsre: \\w without _', ZR, '\treturn u >= \'a\' && u <= \'z\' || u >= \'A\' && u <= \'Z\' || u >= \'0\' && u <= \'9\' || u == \'_\'', '\treturn u >= \'a\' && u <= \'z\' || u >= \'A\' && u <= \'Z\' || u >= \'0\' && u <= \'9\''],
  ['jsre: { quantifies nothing', ZR, '\t\tif _, _, _, ok := p.quantifierAt(); ok {\n\t\t\tp.fail("Nothing to repeat")\n\t\t}', ''],
  ['camelCase: lone surrogates mapped', CC, '\tif utf16.IsSurrogate(rune(u)) {\n\t\tf("")\n\t\treturn []uint16{u}\n\t}', ''],

  // eventemitter3
  ['ee: a falsy context is kept', EE, '\tif !jsvalue.Truthy(ctx) {\n\t\tctx = emitter\n\t}', '\tif jsvalue.IsUndefined(ctx) {\n\t\tctx = emitter\n\t}'],
  ['ee: any listener accepted', EE, '\tif !js.IsFunction(fn) {\n\t\tpanic(&TypeError{Message: "The listener must be a function"})\n\t}', '\t_ = js.IsFunction'],
  ['ee: the count not incremented', EE, '\t\temitter.put(evt, listener)\n\t\temitter.eventsCount++', '\t\temitter.put(evt, listener)'],
  ['ee: the second listener first', EE, 'emitter.put(evt, &list{items: []*EE{current, listener}})', 'emitter.put(evt, &list{items: []*EE{listener, current}})'],
  ['ee: a third listener not added', EE, '\tcase *list:\n\t\tcurrent.items = append(current.items, listener)', '\tcase *list:\n\t\t_ = current'],
  ['ee: a cleared event not deleted', EE, '\t\temitter.events.Delete(evt.(string))', '\t\t_ = evt'],
  ['ee: a cleared symbol event not deleted', EE, '\t\temitter.events.DeleteSymbol(s)', '\t\t_ = s'],
  ['ee: the count not decremented', EE, '\temitter.eventsCount--\n\tif emitter.eventsCount == 0 {', '\tif emitter.eventsCount == 0 {'],
  ['ee: eventNames without symbols', EE, '\tfor _, s := range e.events.SymbolKeys() {\n\t\tnames = append(names, s)\n\t}\n\treturn names', '\treturn names'],
  ['ee: listeners of one as none', EE, '\tcase *EE:\n\t\treturn []any{handlers.Fn}', '\tcase *EE:\n\t\treturn []any{}'],
  ['ee: listeners gives the first only', EE, '\t\tfor i, h := range handlers.items {\n\t\t\tee[i] = h.Fn\n\t\t}', '\t\tfor i, h := range handlers.items {\n\t\t\tee[i], _ = handlers.items[0].Fn, h\n\t\t}'],
  ['ee: listenerCount of one is 0', EE, '\tcase *EE:\n\t\treturn 1', '\tcase *EE:\n\t\treturn 0'],
  ['ee: emit false with listeners', EE, '\treturn true\n}\n\n// On is', '\treturn false\n}\n\n// On is'],
  ['ee: emit true without listeners', EE, '\tif e.get(evt) == nil {\n\t\treturn false\n\t}\n\n\tswitch listeners := e.get(evt).(type) {', '\tif e.get(evt) == nil {\n\t\treturn true\n\t}\n\n\tswitch listeners := e.get(evt).(type) {'],
  ['ee: once listeners of a list not removed', EE, '\t\t\tif listeners.items[i].Once {\n\t\t\t\te.RemoveListener(event, listeners.items[i].Fn, jsvalue.Undefined{}, true)\n\t\t\t}', '\t\t\tif false {\n\t\t\t\te.RemoveListener(event, listeners.items[i].Fn, jsvalue.Undefined{}, true)\n\t\t\t}'],
  ['ee: a once listener of a list removes every listener of its function', EE, 'e.RemoveListener(event, listeners.items[i].Fn, jsvalue.Undefined{}, true)', 'e.RemoveListener(event, listeners.items[i].Fn)'],
  ['ee: a once listener of a list removed after its call', EE, '\t\t\tif listeners.items[i].Once {\n\t\t\t\te.RemoveListener(event, listeners.items[i].Fn, jsvalue.Undefined{}, true)\n\t\t\t}\n\t\t\tjsop.Call(listeners.items[i].Fn, listeners.items[i].Context, "listeners[i].fn.call", args...)', '\t\t\tjsop.Call(listeners.items[i].Fn, listeners.items[i].Context, "listeners[i].fn.call", args...)\n\t\t\tif listeners.items[i].Once {\n\t\t\t\te.RemoveListener(event, listeners.items[i].Fn, jsvalue.Undefined{}, true)\n\t\t\t}'],
  ['ee: the context not given to a single listener', EE, 'jsop.Call(listeners.Fn, listeners.Context, "listeners.fn.call", args...)', 'jsop.Call(listeners.Fn, jsvalue.Undefined{}, "listeners.fn.call", args...)'],
  ['ee: the context not given to a list\'s listener', EE, 'jsop.Call(listeners.items[i].Fn, listeners.items[i].Context, "listeners[i].fn.call", args...)', 'jsop.Call(listeners.items[i].Fn, jsvalue.Undefined{}, "listeners[i].fn.call", args...)'],
  ['ee: the arguments not given to a single listener', EE, '"listeners.fn.call", args...)', '"listeners.fn.call")'],
  ['ee: the arguments not given to a list\'s listener', EE, '"listeners[i].fn.call", args...)', '"listeners[i].fn.call")'],
  ['ee: listeners added during emit are called', EE, '\t\tlength := len(listeners.items)\n\t\tfor i := 0; i < length; i++ {', '\t\tfor i := 0; i < len(listeners.items); i++ {'],
  ['ee: once is on', EE, '\treturn addListener(e, event, fn, arg(context, 0), true)', '\treturn addListener(e, event, fn, arg(context, 0), false)'],
  ['ee: on is once', EE, '\treturn addListener(e, event, fn, arg(context, 0), false)', '\treturn addListener(e, event, fn, arg(context, 0), true)'],
  ['ee: on without its context', EE, '\treturn addListener(e, event, fn, arg(context, 0), false)', '\treturn addListener(e, event, fn, jsvalue.Undefined{}, false)'],
  ['ee: once without its context', EE, '\treturn addListener(e, event, fn, arg(context, 0), true)', '\treturn addListener(e, event, fn, jsvalue.Undefined{}, true)'],
  ['ee: addListener is once', EE, '\treturn e.On(event, fn, context...)', '\treturn e.Once(event, fn, context...)'],
  ['ee: removeListener of an unknown event clears', EE, '\tif e.get(evt) == nil {\n\t\treturn e\n\t}\n\tif !jsvalue.Truthy(fn) {', '\tif !jsvalue.Truthy(fn) {'],
  ['ee: removeListener without fn does nothing', EE, '\tif !jsvalue.Truthy(fn) {\n\t\tclearEvent(e, evt)\n\t\treturn e\n\t}', '\tif !jsvalue.Truthy(fn) {\n\t\treturn e\n\t}'],
  ['ee: removeListener with a falsy fn other than undefined removes none', EE, '\tif !jsvalue.Truthy(fn) {\n\t\tclearEvent(e, evt)', '\tif jsvalue.IsUndefined(fn) {\n\t\tclearEvent(e, evt)'],
  ['ee: a single listener removed whatever its function', EE, '\t\tif js.Same(listeners.Fn, fn) &&\n', '\t\tif true &&\n'],
  ['ee: once not asked of a single listener', EE, '\t\t\t(!jsvalue.Truthy(once) || listeners.Once) &&\n', ''],
  ['ee: the context not asked of a single listener', EE, '&&\n\t\t\t(!jsvalue.Truthy(context) || js.Same(listeners.Context, context)) {', '{'],
  ['ee: a list\'s listeners removed whatever their function', EE, '\t\t\tif !js.Same(listeners.items[i].Fn, fn) ||\n', '\t\t\tif false ||\n'],
  ['ee: once not asked of a list\'s listeners', EE, '\t\t\t\t(jsvalue.Truthy(once) && !listeners.items[i].Once) ||\n', ''],
  ['ee: the context not asked of a list\'s listeners', EE, '||\n\t\t\t\t(jsvalue.Truthy(context) && !js.Same(listeners.items[i].Context, context)) {', '||\n\t\t\t\tfalse {'],
  ['ee: one listener left stays a list', EE, '\t\t\tif len(events) == 1 {\n\t\t\t\te.put(evt, events[0])\n\t\t\t} else {\n\t\t\t\te.put(evt, &list{items: events})\n\t\t\t}', '\t\t\te.put(evt, &list{items: events})'],
  ['ee: no listener left: the event stays', EE, '\t\t} else {\n\t\t\tclearEvent(e, evt)\n\t\t}\n\t}\n\n\treturn e\n}\n\n// Off is off', '\t\t} else {\n\t\t\te.put(evt, &list{})\n\t\t}\n\t}\n\n\treturn e\n}\n\n// Off is off'],
  ['ee: off does nothing', EE, '\treturn e.RemoveListener(event, args...)', '\treturn e'],
  ['ee: removeAllListeners of a name clears all', EE, '\t\tif e.get(evt) != nil {\n\t\t\tclearEvent(e, evt)\n\t\t}\n\t} else {', '\t\te.events, e.eventsCount, _ = jsvalue.NewObject(), 0, evt\n\t} else {'],
  ['ee: removeAllListeners of an unknown name decrements', EE, '\t\tif e.get(evt) != nil {\n\t\t\tclearEvent(e, evt)\n\t\t}', '\t\tclearEvent(e, evt)'],
  ['ee: removeAllListeners keeps the count', EE, '\t\te.events = jsvalue.NewObject()\n\t\te.eventsCount = 0\n\t}\n\n\treturn e', '\t\te.events = jsvalue.NewObject()\n\t}\n\n\treturn e'],
  ['ee: removeAllListeners keeps the events', EE, '\t} else {\n\t\te.events = jsvalue.NewObject()\n\t\te.eventsCount = 0\n\t}', '\t} else {\n\t\te.eventsCount = 0\n\t}'],
  ['ee: removeAllListeners of a falsy name clears that name', EE, '\tif ev := arg(event, 0); jsvalue.Truthy(ev) {', '\tif ev := arg(event, 0); !jsvalue.IsUndefined(ev) {'],
  ['ee: symbols by their strings', EE, '\t\treturn s\n\t}\n\treturn jsvalue.ToString(event)', '\t\treturn s.String()\n\t}\n\treturn jsvalue.ToString(event)'],
  ['ee: a new emitter shares nothing: New keeps a count', EE, 'return &EventEmitter{events: jsvalue.NewObject(), eventsCount: 0}', 'return &EventEmitter{events: jsvalue.NewObject(), eventsCount: 1}'],
  ['ee: listenerCount of a list is at most 1', EE, '\t\treturn float64(len(listeners.items))', '\t\treturn float64(min(len(listeners.items), 1))'],
  ['ee: a single once listener kept when emitted without arguments', EE, '\t\tif listeners.Once {\n\t\t\te.RemoveListener(event, listeners.Fn, jsvalue.Undefined{}, true)\n\t\t}\n\t\tjsop.Call(listeners.Fn, listeners.Context,', '\t\tif listeners.Once && len(args) > 0 {\n\t\t\te.RemoveListener(event, listeners.Fn, jsvalue.Undefined{}, true)\n\t\t}\n\t\tjsop.Call(listeners.Fn, listeners.Context,'],

  // the review (2026-12-10): the fixes
  ['deepmerge: a clone two deeper', DM, '\t\treturn deepmerge(emptyTarget(value), value, options, depth+1)', '\t\treturn deepmerge(emptyTarget(value), value, options, depth+2)'],
  ['deepmerge: the nested merge of a key two deeper', DM, 'put(destination, key, deepmerge(t, s, options, depth+1))', 'put(destination, key, deepmerge(t, s, options, depth+2))'],
  ['deepmerge: Deepmerge enters twice', DM, 'func Deepmerge(target, source, options any) any {\n\tenter()\n\tdefer leave()\n', 'func Deepmerge(target, source, options any) any {\n\tenter()\n\tenter()\n\tdefer leave()\n'],
  ['deepmerge: All enters twice', DM, '\tenter()\n\tdefer leave()\n\tvar prev any = jsvalue.NewObject()', '\tenter()\n\tenter()\n\tdefer leave()\n\tvar prev any = jsvalue.NewObject()'],
  ['deepmerge: the default arrayMerge called from the options enters twice', DM, '\t\tenter()\n\t\tdefer leave()\n\t\treturn defaultArrayMerge(arg(args, 0), arg(args, 1), arg(args, 2), 1)', '\t\tenter()\n\t\tenter()\n\t\tdefer leave()\n\t\treturn defaultArrayMerge(arg(args, 0), arg(args, 1), arg(args, 2), 1)'],
  ['deepmerge: cloneUnlessOtherwiseSpecified called from the options enters twice', DM, '\t\tenter()\n\t\tdefer leave()\n\t\treturn cloneUnlessOtherwiseSpecified(arg(args, 0), arg(args, 1), 1)', '\t\tenter()\n\t\tenter()\n\t\tdefer leave()\n\t\treturn cloneUnlessOtherwiseSpecified(arg(args, 0), arg(args, 1), 1)'],
  ['deepmerge: cloneUnlessOtherwiseSpecified called from the options does not clone', DM, '\t\treturn cloneUnlessOtherwiseSpecified(arg(args, 0), arg(args, 1), 1)', '\t\treturn arg(args, 0)'],
  ['camelCase: a function\'s properties are no options', CC, '\tcase *jsfunc.Func:\n\t\tif x != nil {', '\tcase *jsfunc.Func:\n\t\tif x != nil && false {'],
  ['jslocale: a NUL kept', JL, '\ttag = strings.ReplaceAll(tag, "\\x00", " ")\n', ''],
  ['jslocale: variants of 180 accepted', JL, '\tmaxVariants = 179', '\tmaxVariants = 180'],
  ['jslocale: variants of 179 rejected', JL, '\tmaxVariants = 179', '\tmaxVariants = 178'],
  ['jslocale: 26 keywords accepted', JL, '\tmaxKeywords = 25', '\tmaxKeywords = 26'],
  ['jslocale: 25 keywords rejected', JL, '\tmaxKeywords = 25', '\tmaxKeywords = 24'],
  ['jslocale: the separators of variants not counted', JL, '\tif l.variants > 0 {\n\t\tl.variants++\n\t}\n', ''],
  ['jslocale: a t language\'s variants added to the tag\'s', JL, '\t\tl.variants = 0 // this language\'s variants are measured on their own\n', ''],
  ['jslocale: a t language\'s variants not measured', JL, '\t\t\tvariants[parts[*i]] = true\n\t\t\tl.variant(parts[*i])\n', '\t\t\tvariants[parts[*i]] = true\n'],
  ['jslocale: the tag\'s variants not measured', JL, '\t\tvariants[parts[i]] = true\n\t\tl.variant(parts[i])\n', '\t\tvariants[parts[i]] = true\n'],
  ['jslocale: va-posix a keyword in a tag without variants', JL, '\tif key == "va" && typ == "posix" && !l.hasVariants {\n\t\treturn\n\t}\n', ''],
  ['jslocale: va-posix no keyword in a tag with variants', JL, 'if key == "va" && typ == "posix" && !l.hasVariants {', 'if key == "va" && typ == "posix" {'],
  ['jslocale: va of any type no keyword', JL, 'if key == "va" && typ == "posix" && !l.hasVariants {', 'if key == "va" && !l.hasVariants {'],
  ['jslocale: a key twice counts twice', JL, '\tif l.keys[key] {\n\t\treturn\n\t}\n', ''],
  ['jslocale: attributes no keyword', JL, '\tif n > 0 {\n\t\tl.keywords++ // the attributes are one keyword\n\t}\n', ''],
  ['jslocale: each attribute a keyword', JL, '\t\tl.keywords++ // the attributes are one keyword', '\t\tl.keywords += n // the attributes are one keyword'],
  ['jslocale: x no keyword', JL, '\t\t\t\t}\n\t\t\t}\n\t\t\tl.keywords++\n\t\tcase "u":', '\t\t\t\t}\n\t\t\t}\n\t\tcase "u":'],
  ['jslocale: t no keyword', JL, '\t\t\tif !tExtension(parts, &i, l) {\n\t\t\t\treturn false\n\t\t\t}\n\t\t\tl.keywords++', '\t\t\tif !tExtension(parts, &i, l) {\n\t\t\t\treturn false\n\t\t\t}'],
  ['jslocale: another singleton no keyword', JL, '\t\t\tif n == 0 {\n\t\t\t\treturn false\n\t\t\t}\n\t\t\tl.keywords++', '\t\t\tif n == 0 {\n\t\t\t\treturn false\n\t\t\t}'],
  ['jslocale: the type of a key is its first subtag', JL, 'l.key(key, strings.Join(parts[first:*i], "-"))', 'l.key(key, strings.Join(parts[first:min(first+1, *i)], "-"))'],
  ['jslocale: too long variants accepted', JL, '\treturn !l.tooLong && l.keywords <= maxKeywords', '\treturn l.keywords <= maxKeywords'],
  ['jslocale: too many keywords accepted', JL, '\treturn !l.tooLong && l.keywords <= maxKeywords', '\treturn !l.tooLong'],
  ['log: Go\'s own logarithm', IE, 'e = math.Floor(log(v) / math.Ln2)', 'e = math.Floor(math.Log(v) / math.Ln2)'],
  ['log: a subnormal number not scaled', LOG, '\t\tk -= 54\n', ''],
  ['log: a subnormal number\'s exponent not corrected', LOG, '\t\tx *= two54 // subnormal number, scale up x\n', ''],
  ['log: 0 is 0', LOG, '\t\t\treturn math.Inf(-1) // log(+-0)=-inf', '\t\t\treturn 0'],
  ['log: a negative number is 0', LOG, '\t\t\treturn math.NaN() // log(-#) = NaN', '\t\t\treturn 0'],
  ['log: Infinity not returned', LOG, '\tif hx >= 0x7ff00000 {\n\t\treturn x + x\n\t}\n', ''],
  ['log: x never halved', LOG, '\ti := (hx + 0x95f64) & 0x100000', '\ti := (hx + 0x95f64) & 0'],
  ['log: the halving not counted', LOG, '\tk += i >> 20\n', ''],
  ['log: no short path for a tiny f', LOG, '\tif (0x000fffff & (2 + hx)) < 3 { // |f| < 2**-20', '\tif false { // |f| < 2**-20'],
  ['log: f == 0 without ln2Lo', LOG, '\t\t\treturn float64(dk*ln2Hi) + float64(dk*ln2Lo)', '\t\t\treturn float64(dk * ln2Hi)'],
  ['log: the tiny f\'s cubic term dropped', LOG, '(0.5 - float64(0.33333333333333333*f))', '(0.5)'],
  ['log: lg6 dropped', LOG, 'float64(w*lg6)', 'float64(w*0)'],
  ['log: lg7 dropped', LOG, 'float64(w*lg7)', 'float64(w*0)'],
  ['log: always the first form', LOG, '\tif i > 0 {\n\t\thfsq :=', '\tif true {\n\t\thfsq :='],
  ['log: never the first form', LOG, '\tif i > 0 {\n\t\thfsq :=', '\tif false {\n\t\thfsq :='],
  ['log: ln2Lo with the other sign', LOG, '\treturn float64(dk*ln2Hi) - ((float64(s*(f-r)) - float64(dk*ln2Lo)) - f)', '\treturn float64(dk*ln2Hi) - ((float64(s*(f-r)) + float64(dk*ln2Lo)) - f)'],
  ['deepmerge: a shallow MaxDepth', DM, '\tif depth > MaxDepth {\n\t\tpanic(overflow())\n\t}', '\tif depth > 3 {\n\t\tpanic(overflow())\n\t}'],
  ['deepmerge: a deeper MaxDepth', DM, '\tif depth > MaxDepth {\n\t\tpanic(overflow())\n\t}', '\tif depth > MaxDepth+1 {\n\t\tpanic(overflow())\n\t}'],
  ['deepmerge: few entries', DM, '\tif entries.Add(1) > MaxDepth {', '\tif entries.Add(1) > 3 {'],
  ['deepmerge: one entry more', DM, '\tif entries.Add(1) > MaxDepth {', '\tif entries.Add(1) > MaxDepth+1 {'],
  ['deepmerge: an entry not left', DM, 'func leave() { entries.Add(-1) }', 'func leave() {}'],
  ['deepmerge: a refused entry kept', DM, '\t\tentries.Add(-1)\n\t\tpanic(overflow())', '\t\tpanic(overflow())'],
  ['deepmerge: the default merge function is an entry', DM, 'if f, ok := merge.(*jsfunc.Func); ok && f == deepmergeFunc {', 'if f, ok := merge.(*jsfunc.Func); ok && f == nil {'],
  ['deepmerge: the default arrayMerge is an entry', DM, 'if f, ok := arrayMerge.(*jsfunc.Func); ok && f == defaultArrayMergeFunc {', 'if f, ok := arrayMerge.(*jsfunc.Func); ok && f == nil {'],
  ['deepmerge: any function is the default merge function', DM, 'if f, ok := merge.(*jsfunc.Func); ok && f == deepmergeFunc {', 'if f, ok := merge.(*jsfunc.Func); ok && f != nil {'],
  ['deepmerge: any function is the default arrayMerge', DM, 'if f, ok := arrayMerge.(*jsfunc.Func); ok && f == defaultArrayMergeFunc {', 'if f, ok := arrayMerge.(*jsfunc.Func); ok && f != nil {'],
  ['deepmerge: a function\'s name is enumerable', DM, '\tcase *jsfunc.Func:\n\t\t// a function\'s name and length are its own, but not enumerable\n\t\treturn x != nil && x.Props.Has(k)\n', ''],
  ['bind: an inherited constructor by its property name', TS, '\tcase "constructor":\n\t\treturn "function Object() { [native code] }"\n', ''],

  // the review (2026-12-10): changes that were claimed equivalent
  ['zeptomatch: slashes not collapsed', ZM, '\t\t\tif !slash {\n\t\t\t\tb.WriteByte(\'/\')\n\t\t\t}', '\t\t\tif !slash || true {\n\t\t\t\tb.WriteByte(\'/\')\n\t\t\t}'],
  ['tostring: Object.prototype.toString not recognized', TS, '\tif ts == ObjectToString {\n\t\treturn false\n\t}', '\t_ = ts'],
  ['wrappy: the properties copied onto the callback itself', WR, 'if js.IsFunction(ret) && !js.Same(ret, cb) {', 'if js.IsFunction(ret) {'],
  ['encodeUrl: # encoded', EU, 'strings.IndexByte("-_.!~*\'();/?:@&=+$,#", c) >= 0', 'strings.IndexByte("-_.!~*\'();/?:@&=+$,", c) >= 0'],
  ['objectAssign: null sources not skipped', OA, '\t\tif jsvalue.IsNullish(source) {\n\t\t\tcontinue\n\t\t}', ''],
  ['path: join always with a slash', PP, '\t\t\t} else if pathTrailing || segLeading {\n\t\t\t\tpath = jsop.Add(ps, seg)', '\t\t\t} else if false {\n\t\t\t\tpath = jsop.Add(ps, seg)'],

  // the review (2026-12-10): more of the ports
  ['camelCase: preserveCamelCase always', CC, '\tif hasUpperCase {', '\tif hasUpperCase || true {'],
  ['path: parse name with the extension', PP, '"name", FromUnits(bu[:len(bu)-len(Units(extension))]),', '"name", FromUnits(bu[:len(bu)-0*len(Units(extension))]),'],
  ['deepmerge: the nested merge of a key at the same depth', DM, 'put(destination, key, deepmerge(t, s, options, depth+1))', 'put(destination, key, deepmerge(t, s, options, depth))'],
  ['equal: RegExp source not compared', FDE, 'return js.Same(get(a, "source"), get(b, "source")) && js.Same(get(a, "flags"), get(b, "flags"))', 'return js.Same(get(a, "flags"), get(b, "flags"))'],
  ['equal: valueOf of a for b', FDE, 'return js.Same(call(a, "valueOf", "a.valueOf"), call(b, "valueOf", "b.valueOf"))', 'return js.Same(call(a, "valueOf", "a.valueOf"), call(a, "valueOf", "a.valueOf"))'],
  ['equal: toString of a for b', FDE, 'return js.Same(call(a, "toString", "a.toString"), call(b, "toString", "b.toString"))', 'return js.Same(call(a, "toString", "a.toString"), call(a, "toString", "a.toString"))'],
  ['contentType: the type before ; not trimmed', CT, '\t\ttyp = jsvalue.Trim(h[:index])', '\t\ttyp = h[:index]'],
  ['contentType: the whole header not trimmed', CT, '\t\ttyp = jsvalue.Trim(h)', '\t\ttyp = h'],
  ['contentType: parameters appended without a space', CT, 'str = jsop.Add(str, "; "+param+"="+qstring(jsop.Get(parameters, param)))', 'str = jsop.Add(str, ";"+param+"="+qstring(jsop.Get(parameters, param)))'],
  ['contentType: parameters of any truthy value', CT, '\tif jsvalue.Truthy(parameters) && js.TypeOf(parameters) == "object" {', '\tif jsvalue.Truthy(parameters) {'],
  ['contentType: an empty value is no text', CT, '\tif str != "" && !textRegExp.MatchString(str) {', '\tif !textRegExp.MatchString(str) {'],
  ['contentType: the header of a function', CT, '\tif js.TypeOf(str) == "object" {\n\t\theader = getContentType(str)\n\t}', '\tif js.TypeOf(str) == "object" || js.IsFunction(str) {\n\t\theader = getContentType(str)\n\t}'],
  ['rangeParser: never -1', RP, '\tif len(ranges.Ranges) < 1 {\n\t\t// unsatisifiable\n\t\treturn -1.0\n\t}', '\tif false {\n\t\treturn -1.0\n\t}'],
  ['rangeParser: negative starts kept', RP, '|| start > end || start < 0 {', '|| start > end {'],
  ['rangeParser: NaN ends kept', RP, 'if math.IsNaN(start) || math.IsNaN(end) || start > end', 'if math.IsNaN(start) || start > end'],
  ['rangeParser: NaN starts kept', RP, 'if math.IsNaN(start) || math.IsNaN(end) || start > end', 'if math.IsNaN(end) || start > end'],
  ['rangeParser: a range inside another shortens it', RP, '\t\t} else if rng.end > current.end {', '\t\t} else if true {'],
  ['rangeParser: the type is the whole header', RP, 'ranges := &Ranges{Type: s[:index], Ranges: []Range{}}', 'ranges := &Ranges{Type: s, Ranges: []Range{}}'],
  ['rangeParser: not sorted by start', RP, '\tsort.SliceStable(ordered, func(i, j int) bool { return ordered[i].start-ordered[j].start < 0 })', '\t_ = sort.SliceStable'],
  ['rangeParser: a missing end is 0', RP, '\t\tend := math.NaN() // parseInt(undefined, 10)', '\t\tend := 0.0 // parseInt(undefined, 10)'],
  ['rangeParser: the last range dropped', RP, '\tordered = ordered[:j+1]', '\tordered = ordered[:max(j, 1)]'],
  ['punycode: skew 37', PC, '\tskew        = 38', '\tskew        = 37'],
  ['punycode: damp 701', PC, '\tdamp        = 700', '\tdamp        = 701'],
  ['punycode: tMax 25', PC, '\ttMax        = 26', '\ttMax        = 25'],
  ['punycode: initialN 127', PC, '\tinitialN    = 128 // 0x80', '\tinitialN    = 127 // 0x80'],
  ['punycode: no overflow check of n', PC, '\t\tif floor(i/out) > maxInt-n {', '\t\tif false {'],
  ['punycode: no overflow check of the first delta', PC, '\t\tif m-n > floor((maxInt-delta)/handledCPCountPlusOne) {', '\t\tif false {'],
  ['punycode: no overflow check of ++delta', PC, '\t\t\t\tif delta > maxInt {', '\t\t\t\tif false {'],
  ['punycode: what follows a second @ kept', PC, '\t\td = parts[1]', '\t\td = strings.Join(parts[1:], "@")'],
  ['punycode: the prefix xn-- in any case', PC, '\t\tif strings.HasPrefix(s, "xn--") {', '\t\tif strings.HasPrefix(strings.ToLower(s), "xn--") {'],
  ['punycode: a digit past the end is an overflow', PC, '\t\t\tif index >= inputLength {\n\t\t\t\tfail("invalid-input")', '\t\t\tif index >= inputLength {\n\t\t\t\tfail("overflow")'],
  ['punycode: the delimiter may be first', PC, '\tindex := 0\n\tif basic > 0 {\n\t\tindex = basic + 1\n\t}', '\tindex := 0\n\tif basic >= 0 {\n\t\tindex = basic + 1\n\t}'],
  ['punycode: the first separator only', PC, 'string(rune(0xFF0E)), ".", string(rune(0xFF61)), ".")', 'string(rune(0xFF0E)), ".")'],
  ['punycode: fromCodePoint takes a fraction', PC, 'if n != math.Trunc(n) || n < 0 || n > 0x10FFFF || math.IsNaN(n) {', 'if n < 0 || n > 0x10FFFF || math.IsNaN(n) {'],
  ['stableStringify: a function option is no comparator', FJ, '\tif js.IsFunction(opts) {\n\t\topts = jsvalue.NewObject("cmp", opts)\n\t}', '\t_ = js.IsFunction'],
  ['stableStringify: the default order by bytes', FJ, '\tcase jsop.Less(a, b):\n\t\treturn -1\n\tcase jsop.Less(b, a):\n\t\treturn 1', '\tcase a < b:\n\t\treturn -1\n\tcase b < a:\n\t\treturn 1'],
  ['stableStringify: years past 9999 with four digits', FJ, '\tcase year >= 0 && year <= 9999:', '\tcase year >= 0:'],
  ['stableStringify: negative years with four digits', FJ, '\t\ty = "-" + pad(-year, 6)', '\t\ty = "-" + pad(-year, 4)'],
  ['stableStringify: toJSON read twice', FJ, 'jsvalue.Truthy(node) && jsvalue.Truthy(get(node, "toJSON")) && js.IsFunction(get(node, "toJSON")) {', 'jsvalue.Truthy(node) && js.IsFunction(get(node, "toJSON")) {'],
  ['stableStringify: cycles read once', FJ, '\t\tcycles = jsop.Get(opts, "cycles").(bool)', '\t\tcycles = true'],
  ['stableStringify: an infinite date', FJ, '\tif math.IsNaN(t) || math.IsInf(t, 0) {', '\tif math.IsInf(t, 0) {'],
  ['stableStringify: the comparator\'s value read from the key\'s string of another node', FJ, 'bobj := jsvalue.NewObject("key", b, "value", jsop.Get(node, b.(string)))', 'bobj := jsvalue.NewObject("key", b, "value", jsop.Get(node, a.(string)))'],
  ['camelCase: empty array items kept', CC, '\t\t\tif x != "" {\n\t\t\t\tkept = append(kept, x)\n\t\t\t}', '\t\t\tkept = append(kept, x)'],
  ['camelCase: one character always lower', CC, '\t\tif jsvalue.Truthy(pascalCase) {\n\t\t\treturn toUpperCase(str)\n\t\t}\n\t\treturn toLowerCase(str)', '\t\treturn toLowerCase(str)'],
  ['camelCase: no backtracking to an underscore (another way)', CC, '\t\t\tif k > i {\n\t\t\t\tb.WriteString(toUpperCase("_"))', '\t\t\tif false {\n\t\t\t\tb.WriteString(toUpperCase("_"))'],
  ['camelCase: digits before what is no identifier not matched', CC, '\t\tcase j-i >= 2:', '\t\tcase false:'],
  ['camelCase: a separator run before the end not replaced', CC, '\t\tcase j == len(rs):\n\t\t\t// the run, then $: the identifier is empty\n\t\t\tb.WriteString(toUpperCase(""))\n\t\t\ti = j', '\t\tcase j == len(rs):\n\t\t\tb.WriteString(string(rs[i:j]))\n\t\t\ti = j'],
  ['path: a drive letter without a slash', PP, '\tif driveLetterRE.MatchString(p) {\n\t\tp += "/"\n\t}\n\tif isUNCPath {', '\tif isUNCPath {'],
  ['path: UNC paths that are not absolute as the others', PP, '\t\tif !isPathAbsolute {\n\t\t\treturn "//./" + p\n\t\t}', '\t\t_ = isPathAbsolute'],
  ['path: resolve goes on after an absolute path', PP, 'index >= -1 && !resolvedAbsolute; index--', 'index >= -1; index--'],
  ['path: resolve without the working directory', PP, 'index >= -1 && !resolvedAbsolute; index--', 'index >= 0 && !resolvedAbsolute; index--'],
  ['path: extname of .. is a dot', PP, '\tif p == ".." {\n\t\treturn ""\n\t}', '\t_ = p == ".."'],
  ['path: relative of different drives', PP, 'if At(toParts[0], 1) == ":" && At(fromParts[0], 1) == ":" && fromParts[0] != toParts[0] {', 'if false {'],
  ['path: dirname of a drive without a slash', PP, '\tif len(segments) == 1 && driveLetterRE.MatchString(segments[0]) {\n\t\tsegments[0] += "/"\n\t}', '\t_ = driveLetterRE'],
  ['path: dirname of a relative path is /', PP, '\tif IsAbsolute(p) {\n\t\treturn "/"\n\t}\n\treturn "."', '\treturn "/"'],
  ['path: format reads the root once', PP, '\tif jsvalue.Truthy(jsop.Get(p, "root")) {\n\t\treturn NormalizeWindowsPath(Resolve(segments...)).(string)', '\tif jsvalue.Truthy(root) {\n\t\treturn NormalizeWindowsPath(Resolve(segments...)).(string)'],
  ['path: format of a root joins', PP, '\tif jsvalue.Truthy(jsop.Get(p, "root")) {\n\t\treturn NormalizeWindowsPath(Resolve(segments...)).(string)\n\t}', '\t_ = Resolve'],
  ['path: basename keeps an extension that is the whole', PP, '\tif jsvalue.Truthy(extension) && endsWith(lastSegment, extension) {', '\tif jsvalue.Truthy(extension) && endsWith(lastSegment, extension) && lastSegment != jsvalue.ToString(extension) {'],
  ['path: the drive letter kept in lower case', PP, '\t\ts = strings.ToUpper(s[:loc[1]]) + s[loc[1]:]', '\t\t_ = loc'],
  ['path: relative stops at the first equal segment', PP, '\t\tfromParts = fromParts[1:]\n\t\ttoParts = toParts[1:]\n\t\tif len(toParts) == 0 {', '\t\tfromParts = fromParts[1:]\n\t\ttoParts = toParts[1:]\n\t\tif len(toParts) >= 0 {'],
];

const EQUIVALENT = [
  ['normalizePath: positions in bytes', NP, '\tif length > 4 && unitAt(p, 3) == `\\` {', '\tif length > 4 && len(p) > 3 && p[3] == \'\\\\\' {'],
  ['objectAssign: no +256 in ToUint8', OA, 'return byte(int64(math.Mod(math.Trunc(f), 256)+256) % 256)', 'return byte(int64(math.Mod(math.Trunc(f), 256)) % 256)'],
  ['camelCase: locale false is a locale', CC, '\tif locale == false {', '\tif false {'],
  ['camelCase: options of a string not spread', CC, '\tcase string:\n\t\tfor i, u := range utf16.Encode([]rune(x)) {', '\tcase []string:\n\t\tfor i, u := range utf16.Encode([]rune(x[0])) {'],
  ['zeptomatch: negation not lazy', ZM, 'return str("(?!^" + stringOf(compileL(*g[0])) + "$).*?")', 'return str("(?!^" + stringOf(compileL(*g[0])) + "$).*")'],
  ['zeptomatch: ^ escaped in classes', ZM, '\tcrr := regexRule(one(func(u uint16) bool { return in(u, `$.*+?^(){}[|`) }), escape)', '\tcrr := regexRule(one(func(u uint16) bool { return in(u, `$.*+?(){}[|`) }), escape)'],
  ['zeptomatch: a repeat with a minimum of 0', ZM, '\t\treturn u >= min\n', '\t\treturn u >= 0\n'],
  ['jsre: \\8 an octal escape', ZR, '\t\tif c >= \'8\' {\n\t\t\tp.pos++', '\t\tif c >= \'9\' {\n\t\t\tp.pos++'],
  ['jsre: lazy quantifiers greedy', ZR, '\tif q.greedy {\n\t\treturn more() || k(pos)\n\t}', '\tif true {\n\t\treturn more() || k(pos)\n\t}'],
  ['jsre: an empty iteration after the minimum', ZR, '\t\t\tif p == pos && count >= q.min {', '\t\t\tif p == pos && count >= q.min+1 {'],
  ['equal: the identity of NaN by isNaN only for numbers', FDE, 'func isNaN(v any) bool { return jsvalue.IsNumber(v) && math.IsNaN(jsvalue.Float(v)) }',
    'func isNaN(v any) bool { f, ok := v.(float64); return ok && math.IsNaN(f) || jsvalue.IsNumber(v) && math.IsNaN(jsvalue.Float(v)) }'],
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
