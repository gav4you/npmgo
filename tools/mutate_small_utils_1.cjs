// Mutation check of the parity and API tests of the small-utils-1 batch (slash, picocolors, clsx with clsx/lite,
// strip-ansi, ansi-regex, nullthrows, invariant, escape-html, base64-js, is-glob, is-extglob, string-width,
// emoji-regex, is-fullwidth-code-point, jest-get-type, extend, flow-enums-runtime, and internal/jsregexp): applies each
// deliberate change below, runs the tests of the mutated package and of the batch's packages that import it under the
// default build and, when they pass, under the development one (-tags npmgo_development), and restores the file with
// `git checkout -- <file>`. Every mutation should make a test fail ("caught").
//
// Run from the repository root, on a clean tree (it refuses otherwise, since it restores files from git):
//   node tools/mutate_small_utils_1.cjs [pattern]
// With an argument, only the mutations whose description matches that regular expression run. With the environment
// variable MUTATE_CHECK=1, it only checks that each change applies (its text is found), without running tests, and
// says so in its summary.
// It exits with status 1 when a mutation survives, does not apply, does not build, or ends the tests otherwise than
// by a test that fails.
//
// Each test run has a timeout, and a watchdog that ends a test binary whose memory grows past 2 GB should run beside
// the tool. Neither counts as caught: a run that the timeout ends is "TIMEOUT", and one that ends without a failing
// test or a panic (a binary that the watchdog ended, or that ran out of memory or of stack) is "ENDED WITHOUT A FAILING
// TEST", both unexpected. No mutation here makes a loop of the ports endless; the one loop of the tests that a
// mutation could make endless, internal/smallutilsspec's Matches (exec until null), fails instead for an expression
// that is not global or that gives more matches than the string has characters.
//
// The changes in EQUIVALENT cannot be told from the original by any input of the Go API, and the tool applies them too
// and requires that each survives (so that the claim is checked, not only made):
//   - ansiRegex: an onlyFirst that is undefined kept (not made false): undefined is as falsy as false;
//   - escapeHtml: the walk started at 0, not at the first match: the units before it are none of the five, and
//     lastIndex stays 0 until the first;
//   - is-extglob: the `.` after a backslash written as Go's `.`: it then also matches \r, U+2028 and U+2029, none of
//     which can start a match of the expression, so the search after it finds what the original's finds from the
//     line terminator on;
//   - string-width: the second check of an empty string dropped (after the ANSI codes are stripped): an empty string
//     has no code points, and the width is 0 either way;
//   - is-fullwidth-code-point: the check of a number NaN dropped: every comparison of NaN with a number is false;
//   - extend: a falsy second argument after a boolean replaced only when it is null or undefined: every falsy value is
//     a primitive, which the check after it replaces with a new object too; the check of a source that is null or
//     undefined dropped: a for-in loop over them visits nothing;
//   - base64-js: a code past the end of a string read as 0, not NaN: revLookup has no entry for 0, and both read as
//     undefined (and no read of a string is past its end: the loop and the placeholder branches read before the first
//     placeholder);
//   - jsregexp: a negative lastIndex not made 0: the search then starts at the first character either way.
//
// Four changes that the list had were not equivalent, and are mutations now, each with a test of a value that only Go
// can give (the review of 2026-12-07):
//   - base64-js: a write past the end of the array allowed. A string never writes past byteLength's length, but an
//     index of the first placeholder that is no integer can ask for it: an own indexOf that gives 4.5 makes a
//     byteLength of 2.5 (2 bytes), and the loop, whose bound is 0.5, writes 3;
//   - slash, ansiRegex, invariant: the check for null and undefined before the read of a property dropped.
//     internal/jsop's read panics with the same V8 TypeError for null, for undefined and for a nil pointer of most
//     types, but internal/js's read of a nil *jsvalue.Error, *jsvalue.TypeError or *jsvalue.RangeError dereferences
//     the pointer instead (a defect of the shared code, noted in PROGRESS.md): for those the ports' own checks answer.
//     When that read is corrected, these three changes are equivalent again, the tool will say that they survive, and
//     they go back to EQUIVALENT.
'use strict';
const fs = require('fs');
const path = require('path');
const { spawnSync } = require('child_process');

const root = process.cwd();
const status = spawnSync('git', ['status', '--porcelain'], { cwd: root, encoding: 'utf8' });
if (status.status !== 0) throw new Error('git status failed: ' + status.stderr);
if (status.stdout.trim() !== '') throw new Error('the working tree is not clean: commit or set aside your changes first');

const SL = 'pkgs/slash/slash.go';
const PC = 'pkgs/picocolors/picocolors.go';
const CX = 'pkgs/clsx/clsx.go';
const CL = 'pkgs/clsx/lite/lite.go';
const SA = 'pkgs/strip-ansi/stripansi.go';
const AR = 'pkgs/ansi-regex/ansiregex.go';
const NT = 'pkgs/nullthrows/nullthrows.go';
const IV = 'pkgs/invariant/invariant.go';
const EH = 'pkgs/escape-html/escapehtml.go';
const B64 = 'pkgs/base64-js/base64js.go';
const IG = 'pkgs/is-glob/isglob.go';
const IE = 'pkgs/is-extglob/isextglob.go';
const SW = 'pkgs/string-width/stringwidth.go';
const ER = 'pkgs/emoji-regex/emojiregex.go';
const ERX = 'pkgs/emoji-regex/regex.go';
const FW = 'pkgs/is-fullwidth-code-point/isfullwidthcodepoint.go';
const GT = 'pkgs/jest-get-type/jestgettype.go';
const EX = 'pkgs/extend/extend.go';
const FE = 'pkgs/flow-enums-runtime/flowenumsruntime.go';
const JR = 'internal/jsregexp/jsregexp.go';

// The packages whose tests run for a mutation of a file: its own and those of the batch that import it.
const TESTS = {
  [SL]: ['./pkgs/slash/'],
  [PC]: ['./pkgs/picocolors/'],
  [CX]: ['./pkgs/clsx/'],
  [CL]: ['./pkgs/clsx/lite/'],
  [SA]: ['./pkgs/strip-ansi/', './pkgs/string-width/'],
  [AR]: ['./pkgs/ansi-regex/', './pkgs/strip-ansi/', './pkgs/string-width/'],
  [NT]: ['./pkgs/nullthrows/'],
  [IV]: ['./pkgs/invariant/'],
  [EH]: ['./pkgs/escape-html/'],
  [B64]: ['./pkgs/base64-js/'],
  [IG]: ['./pkgs/is-glob/'],
  [IE]: ['./pkgs/is-extglob/', './pkgs/is-glob/'],
  [SW]: ['./pkgs/string-width/'],
  [ER]: ['./pkgs/emoji-regex/', './pkgs/string-width/'],
  [ERX]: ['./pkgs/emoji-regex/', './pkgs/string-width/'],
  [FW]: ['./pkgs/is-fullwidth-code-point/', './pkgs/string-width/'],
  [GT]: ['./pkgs/jest-get-type/'],
  [EX]: ['./pkgs/extend/'],
  [FE]: ['./pkgs/flow-enums-runtime/'],
  [JR]: ['./internal/jsregexp/', './pkgs/ansi-regex/', './pkgs/emoji-regex/', './pkgs/strip-ansi/', './pkgs/string-width/'],
};

const R = String.raw;

// [description, file, old text, new text, ...]: each old text must be found (its first occurrence is changed).
const MUTATIONS = [
  // slash
  ['slash: extended-length paths converted', SL, 'if isExtendedLengthPath || hasNonASCII {', 'if (isExtendedLengthPath && false) || hasNonASCII {'],
  ['slash: U+0080 is non-ASCII', SL, R`[^\x{0}-\x{80}]+`, R`[^\x{0}-\x{7F}]+`],
  ['slash: the extended prefix anywhere', SL, R`regexp.MustCompile(` + '`' + R`^\\\\\?\\` + '`)', R`regexp.MustCompile(` + '`' + R`\\\\\?\\` + '`)'],
  ['slash: a backslash made two slashes', SL, 'strings.ReplaceAll(s, `\\`, "/")', 'strings.ReplaceAll(s, `\\`, "//")'],
  ['slash: the callee named path', SL, 'panic(js.NotAFunction("path.replace"))', 'panic(js.NotAFunction("path"))'],
  ['slash: ToString of a symbol as String', SL, 'str := jsvalue.ToString(path)', 'str := jsvalue.String(path)'],
  ['slash: no null check before the read of replace', SL, '\tif jsvalue.IsNullish(path) {\n\t\tpanic(js.ReadError(path, "replace"))\n\t}\n', ''],
  ['slash: the string returned for a path left as it is', SL, 'if isExtendedLengthPath || hasNonASCII {\n\t\treturn path', 'if isExtendedLengthPath || hasNonASCII {\n\t\treturn str'],

  // picocolors
  ['picocolors: NO_COLOR ignored', PC, '!(e["NO_COLOR"] != "" ||', '!(false ||'],
  ['picocolors: --no-color ignored', PC, 'slices.Contains(argv, "--no-color")', 'slices.Contains(argv, "--no-colour")'],
  ['picocolors: FORCE_COLOR ignored', PC, '(e["FORCE_COLOR"] != "" ||', '(false ||'],
  ['picocolors: --color ignored', PC, 'slices.Contains(argv, "--color") ||', 'false ||'],
  ['picocolors: win32 not coloured', PC, 'env.Platform == "win32" ||', 'false ||'],
  ['picocolors: TERM=dumb coloured', PC, 'e["TERM"] != "dumb"', 'true'],
  ['picocolors: CI ignored', PC, 'e["CI"] != "")', 'false)'],
  ['picocolors: always a TTY', PC, '(env.StdoutTTY && ', '(true && '],
  ['picocolors: close searched from 0', PC, 'index := indexFrom(str, close, len(open))', 'index := indexFrom(str, close, 0)'],
  ['picocolors: a close replaced by itself', PC, 'result += str[cursor:index] + replace', 'result += str[cursor:index] + close'],
  ['picocolors: the rest after the last close dropped', PC, 'return result + str[cursor:]', 'return result'],
  ['picocolors: astral characters one unit in indexFrom', PC, '\t\tunits++\n\t\tif c > 0xFFFF {\n\t\t\tunits++\n\t\t}\n\t}\n\ti := strings.Index', '\t\tunits++\n\t\tif c > 0x10FFFF {\n\t\t\tunits++\n\t\t}\n\t}\n\ti := strings.Index'],
  ['picocolors: disabled formatter adds to ""', PC, 'func stringFormatter(input any) string { return jsvalue.String(input) }', 'func stringFormatter(input any) string { return jsop.Add("", input).(string) }'],
  ['picocolors: enabled formatter is String', PC, 'str := jsop.Add("", input).(string)', 'str := jsop.Add("", jsvalue.String(input)).(string)'],
  ['picocolors: isColorSupported made a boolean', PC, 'IsColorSupported: on,', 'IsColorSupported: jsvalue.Truthy(on),'],
  ['picocolors: null is the default', PC, 'if jsvalue.IsUndefined(on) {', 'if jsvalue.IsNullish(on) {'],
  ['picocolors: bold without its replace', PC, 'f("\\x1b[1m", "\\x1b[22m", "\\x1b[22m\\x1b[1m")', 'f("\\x1b[1m", "\\x1b[22m")'],
  ['picocolors: bgWhiteBright as bgWhite', PC, 'f("\\x1b[107m", "\\x1b[49m")', 'f("\\x1b[47m", "\\x1b[49m")'],
  ['picocolors: Get of isColorSupported', PC, 'if name == "isColorSupported" {\n\t\treturn c.IsColorSupported', 'if name == "isColorSupported" {\n\t\treturn true'],
  ['picocolors: only the first close replaced', PC, '\t\tindex += cursor\n', '\t\tindex += cursor\n\t\tbreak\n'],
  ['picocolors: names not upper-cased on Windows', PC, '\t\tif goos == "windows" {\n', '\t\tif false {\n'],
  ['picocolors: names upper-cased everywhere', PC, '\t\tif goos == "windows" {\n', '\t\tif true {\n'],
  ['picocolors: the later of two names kept', PC, 'if _, dup := env[k]; !dup {', 'if true {'],
  ['picocolors: the value with its name', PC, 'k, v, _ := strings.Cut(kv, "=")', 'k, v, _ := strings.Cut(kv, "=")\n\t\tv = kv'],
  ['picocolors: the value after the last =', PC, 'k, v, _ := strings.Cut(kv, "=")', 'k, v, _ := strings.Cut(kv, "=")\n\t\tv = v[strings.LastIndex(v, "=")+1:]'],
  ['picocolors: ProcessEnv without the environment', PC, 'environment(os.Environ(), runtime.GOOS)', 'environment(nil, runtime.GOOS)'],
  ['picocolors: Default of an empty environment', PC, 'var Default = Load(ProcessEnv())', 'var Default = Load(Env{})'],
  ['picocolors: the package\'s CreateColors of another module', PC, 'func CreateColors(enabled ...any) *Colors { return Default.CreateColors(enabled...) }', 'func CreateColors(enabled ...any) *Colors { return Load(Env{}).CreateColors(enabled...) }'],

  // clsx
  ['clsx: numbers give nothing', CX, 'if t == "string" || t == "number" {', 'if t == "string" {'],
  ['clsx: falsy items of arrays', CX, '; jsvalue.Truthy(item) {', '; true {'],
  ['clsx: empty results of items joined', CX, 'if y = toVal(item, depth+1); y != "" {', 'if y = toVal(item, depth+1); true {'],
  ['clsx: keys of falsy values', CX, 'if jsvalue.Truthy(jsop.Get(mix, key)) {', 'if true {'],
  ['clsx: arrays as objects', CX, 'if jsvalue.IsArray(mix) {', 'if false {'],
  ['clsx: falsy inputs', CX, 'if tmp := inputs[i]; jsvalue.Truthy(tmp) {', 'if tmp := inputs[i]; true {'],
  ['clsx: inputs joined with commas', CX, '\t\t\tif x := toVal(tmp, 1); x != "" {\n\t\t\t\tif str != "" {\n\t\t\t\t\tstr += " "', '\t\t\tif x := toVal(tmp, 1); x != "" {\n\t\t\t\tif str != "" {\n\t\t\t\t\tstr += ","'],
  ['clsx: object keys joined without spaces', CX, '\t\t\t\tif jsvalue.Truthy(jsop.Get(mix, key)) {\n\t\t\t\t\tif str != "" {\n\t\t\t\t\t\tstr += " "', '\t\t\t\tif jsvalue.Truthy(jsop.Get(mix, key)) {\n\t\t\t\t\tif str != "" {\n\t\t\t\t\t\tstr += ""'],
  ['clsx: a shallow MaxDepth', CX, 'if depth > MaxDepth {', 'if depth > 3 {'],
  ['clsx: one call past MaxDepth', CX, 'if depth > MaxDepth {', 'if depth > MaxDepth+1 {'],
  ['clsx: one call before MaxDepth', CX, 'if depth > MaxDepth {', 'if depth >= MaxDepth {'],
  ['clsx/lite: falsy strings', CL, 'if tmp := inputs[i]; jsvalue.Truthy(tmp) {', 'if tmp := inputs[i]; jsvalue.Truthy(tmp) || true {'],
  ['clsx/lite: joined without spaces', CL, 'str += " "', 'str += ""'],

  // strip-ansi, ansi-regex
  ['stripAnsi: codes replaced by a space', SA, 'ReplaceAllLiteralString(s, "")', 'ReplaceAllLiteralString(s, " ")'],
  ['stripAnsi: other values are null', SA, '\treturn value\n}', '\treturn nil\n}'],
  ['ansiRegex: never global', AR, 'flags := "g"', 'flags := ""'],
  ['ansiRegex: four digits are three', AR, R`(?:(?:\d{1,4}(?:;\d{0,4})*)?[\dA-PR-TZcf-ntqry=><~]))` + '`\n\n// expression', R`(?:(?:\d{1,3}(?:;\d{0,4})*)?[\dA-PR-TZcf-ntqry=><~]))` + '`\n\n// expression'],
  ['ansiRegex: no CSI introducer', AR, R`const pattern = ` + '`' + R`[\x{1B}\x{9B}]`, R`const pattern = ` + '`' + R`[\x{1B}]`],
  ['ansiRegex: BEL is BS', AR, R`)?\x{07})`, R`)?\x{08})`],
  ['ansiRegex: no < final', AR, R`ntqry=><~]))` + '`\n\n// expression', R`ntqry=>~]))` + '`\n\n// expression'],
  ['ansiRegex: no ? after the introducer', AR, R`[\[\]()#;?]*`, R`[\[\]()#;]*`],
  ['ansiRegex: the source', AR, R`const Source = ` + '`' + R`[\u001B`, R`const Source = ` + '`' + R`[\u001b`],
  ['ansiRegex: onlyFirst read as the options', AR, '\t\t\tonlyFirst = v\n', '\t\t\tonlyFirst = opts\n'],
  ['ansiRegex: no null check before the read of onlyFirst', AR, '\t\tif jsvalue.IsNull(opts) {', '\t\tif jsvalue.IsNull(opts) && false {'],
  ['ansiRegex: the name of the parameters may be empty', AR, R`[-a-zA-Z\d/#&.:=?%@~_]+)*|[a-zA-Z\d]+(?:;`, R`[-a-zA-Z\d/#&.:=?%@~_]+)*|[a-zA-Z\d]*(?:;`],
  ['ansiRegex: no ~ in the first parameters', AR, R`(?:;[-a-zA-Z\d/#&.:=?%@~_]+)*|`, R`(?:;[-a-zA-Z\d/#&.:=?%@_]+)*|`],
  ['ansiRegex: no / in the second parameters', AR, R`(?:;[-a-zA-Z\d/#&.:=?%@~_]*)*)?\x{07})`, R`(?:;[-a-zA-Z\d#&.:=?%@~_]*)*)?\x{07})`],
  ['ansiRegex: no n final', AR, R`[\dA-PR-TZcf-ntqry=><~]))` + '`\n\n// expression', R`[\dA-PR-TZcf-mtqry=><~]))` + '`\n\n// expression'],
  ['ansiRegex: Q is a final', AR, R`[\dA-PR-TZcf-ntqry=><~]))` + '`\n\n// expression', R`[\dA-TZcf-ntqry=><~]))` + '`\n\n// expression'],
  ['ansiRegex: three digits after a ;', AR, R`(?:;\d{0,4})*)?[\dA-PR-TZcf-ntqry=><~]))` + '`\n\n// expression', R`(?:;\d{0,3})*)?[\dA-PR-TZcf-ntqry=><~]))` + '`\n\n// expression'],
  ['ansiRegex: onlyFirst only when it is true', AR, 'if jsvalue.Truthy(onlyFirst) {', 'if onlyFirst == true {'],

  // nullthrows
  ['nullthrows: undefined returned', NT, 'if !jsvalue.IsNullish(x) {', 'if !jsvalue.IsNull(x) {'],
  ['nullthrows: the default message without x', NT, 'text = jsop.Add("Got unexpected ", x).(string)', 'text = jsop.Add("Got unexpected ", "x").(string)'],
  ['nullthrows: no framesToPop', NT, 'panic(&Error{Message: text, FramesToPop: 1})', 'panic(&Error{Message: text})'],
  ['nullthrows: a null message is the default', NT, 'if !jsvalue.IsUndefined(msg) {', 'if !jsvalue.IsNullish(msg) {'],
  ['nullthrows: a symbol message as String', NT, 'text = jsvalue.ToString(msg)', 'text = jsvalue.String(msg)'],

  // invariant
  ['invariant: NODE_ENV set is production', IV, 'production := set && nodeEnv == "production"', 'production := set && nodeEnv != ""'],
  ['invariant: the format check in production only', IV, '\t\tif !production {', '\t\tif production {'],
  ['invariant: a seventh argument', IV, 'args := make([]any, 6)', 'args := make([]any, 7)'],
  ['invariant: arguments as String', IV, 'return jsop.Add("", arg).(string)', 'return jsvalue.String(arg)'],
  ['invariant: no name', IV, '\t\t\t\terr.Name = "Invariant Violation"\n', ''],
  ['invariant: no framesToPop', IV, 'err.FramesToPop = 1', 'err.FramesToPop = 0'],
  ['invariant: the minified message', IV, '"Minified exception occurred; use the non-minified dev environment "', '"Minified exception occurred; "'],
  ['invariant: %S replaced too', IV, 'regexp.MustCompile(`%s`)', 'regexp.MustCompile(`%[sS]`)'],
  ['invariant: a null condition passes', IV, 'if !jsvalue.Truthy(condition) {', 'if !jsvalue.Truthy(condition) && condition != nil {'],
  ['invariant: the callee named format', IV, 'panic(js.NotAFunction("format.replace"))', 'panic(js.NotAFunction("format"))'],
  ['invariant: no null check before the read of replace', IV, '\tif jsvalue.IsNullish(format) {\n\t\tpanic(js.ReadError(format, "replace"))\n\t}\n', ''],
  ['invariant: another variable of the environment', IV, 'os.LookupEnv("NODE_ENV")', 'os.LookupEnv("NODE_ENW")'],

  // escape-html
  ['escapeHtml: " as &#34;', EH, 'escape = "&quot;"', 'escape = "&#34;"'],
  ['escapeHtml: & unescaped', EH, 'escape = "&amp;"', 'escape = "&"'],
  ['escapeHtml: \' as &apos;', EH, 'escape = "&#39;"', 'escape = "&apos;"'],
  ['escapeHtml: < as &LT;', EH, 'escape = "&lt;"', 'escape = "&LT;"'],
  ['escapeHtml: > as &GT;', EH, 'escape = "&gt;"', 'escape = "&GT;"'],
  ['escapeHtml: the text between dropped', EH, '\t\tif lastIndex != index {\n\t\t\thtml += str[lastIndex:index]\n\t\t}\n', ''],
  ['escapeHtml: the tail dropped', EH, 'return html + str[lastIndex:index]', 'return html'],
  ['escapeHtml: \' not looked for', EH, 'regexp.MustCompile(`["\'&<>]`)', 'regexp.MustCompile(`["&<>]`)'],
  ['escapeHtml: no early return', EH, '\tif match == nil {\n\t\treturn str\n\t}\n', ''],
  ['escapeHtml: a symbol as String', EH, 'str := jsop.Add("", value).(string)', 'str := jsop.Add("", jsvalue.String(value)).(string)'],

  // base64-js
  ['base64: - is 63', B64, "revLookup['-'] = 62", "revLookup['-'] = 63"],
  ['base64: _ is 62', B64, "revLookup['_'] = 63", "revLookup['_'] = 62"],
  ['base64: a length of 1 more than 4 allowed', B64, 'if math.Mod(numeric(length), 4) > 0 {', 'if math.Mod(numeric(length), 4) > 1 {'],
  ['base64: indexOf 0 is none', B64, 'if js.Same(validLen, -1.0) {', 'if js.Same(validLen, 0.0) {'],
  ['base64: 3 placeholders less', B64, 'placeHoldersLen = 4 - math.Mod(numeric(validLen), 4)', 'placeHoldersLen = 3 - math.Mod(numeric(validLen), 4)'],
  ['base64: the placeholders not subtracted', B64, 'return numeric(jsop.Add(validLen, placeHoldersLen))*3/4 - numeric(placeHoldersLen)', 'return numeric(jsop.Add(validLen, placeHoldersLen)) * 3 / 4'],
  ['base64: numeric addition of the lengths', B64, 'return numeric(jsop.Add(validLen, placeHoldersLen))*3/4', 'return (numeric(validLen)+numeric(placeHoldersLen))*3/4'],
  ['base64: -1 is a length', B64, 'if n < 0 || n > 1<<53-1 {', 'if n < -1 || n > 1<<53-1 {'],
  ['base64: the message of the length truncated', B64, '"Invalid typed array length: " + jsnum.String(length)', '"Invalid typed array length: " + jsnum.String(n)'],
  ['base64: the last group in the loop', B64, 'length = numeric(validLen) - 4', 'length = numeric(validLen)'],
  ['base64: the first shift', B64, 'tmp = shl(revLookupAt(charCodeAt(i)), 18) |', 'tmp = shl(revLookupAt(charCodeAt(i)), 17) |'],
  ['base64: two placeholders give 7 bits', B64, '\t\tput(tmp & 0xFF)\n\t}\n\n\tif js.Same(placeHoldersLen, 1.0) {', '\t\tput(tmp & 0x7F)\n\t}\n\n\tif js.Same(placeHoldersLen, 1.0) {'],
  ['base64: one placeholder decodes one byte', B64, '\t\tput((tmp >> 8) & 0xFF)\n\t\tput(tmp & 0xFF)\n\t}\n\n\treturn arr', '\t\tput(tmp & 0xFF)\n\t}\n\n\treturn arr'],
  ['base64: the second sextet', B64, 'lookup[num>>12&0x3F] +', 'lookup[num>>13&0x3F] +'],
  ['base64: chunks of 16384', B64, 'maxChunkLength := 16383.0', 'maxChunkLength := 16384.0'],
  ['base64: one byte left padded once', B64, '\t\t\t"=="))', '\t\t\t"="))'],
  ['base64: the tail added as numbers', B64, 'tmp = jsop.Add(float64(shl(get(uint8, numeric(length)-2), 8)), get(uint8, numeric(length)-1))', 'tmp = float64(shl(get(uint8, numeric(length)-2), 8)) + numeric(get(uint8, numeric(length)-1))'],
  ['base64: negative indices of lookup', B64, 'if i >= 0 && int(i) < len(lookup) {', 'if int(i) < len(lookup) {'],
  ['base64: revLookup has no length', B64, 'return float64(len(revLookup)) // the array', 'return Undefined{} // the array'],
  ['base64: a BigInt converted', B64, '\tif b, ok := v.(*big.Int); ok && b != nil {', '\tif b, ok := v.(*big.Int); ok && b != nil && false {'],
  ['base64: the callee named charCodeAt', B64, 'panic(js.NotAFunction("b64.charCodeAt"))', 'panic(js.NotAFunction("charCodeAt"))'],
  ['base64: writes past the end', B64, 'if curByte < len(arr) {', 'if curByte <= len(arr) {'],
  ['base64: ToInt32 modulo 2^31', B64, 'math.Mod(math.Trunc(f), 1<<32)', 'math.Mod(math.Trunc(f), 1<<31)'],
  ['base64: a symbol code made a string', B64, '\tcase jsvalue.Symbol:\n\t\treturn Undefined{}\n', ''],
  ['base64: a code that is no number or string is no key', B64, '\t\t\tk = jsvalue.ToString(key)\n', '\t\t\treturn Undefined{}\n'],
  ['base64: a string code is no key', B64, '\tcase string:\n\t\tk = x\n\tdefault:\n\t\tif jsvalue.IsNumber(key) {', '\tcase string:\n\t\tk = x + " "\n\tdefault:\n\t\tif jsvalue.IsNumber(key) {'],
  ['base64: the second byte not masked', B64, '(shl(get(uint8, i+1), 8) & 0xFF00) +', 'shl(get(uint8, i+1), 8) +'],

  // is-glob, is-extglob
  ['isGlob: ? first is a glob', IG, "func strictCheck(str units) bool {\n\tif str.at(0) == '!' {", "func strictCheck(str units) bool {\n\tif str.at(0) == '?' {"],
  ['isGlob: * is no glob', IG, "if str.at(index) == '*' {", "if str.at(index) == '+' {"],
  ['isGlob: )? is no glob', IG, 'isOneOf(str.at(index), "].+)")', 'isOneOf(str.at(index), "].+")'],
  ['isGlob: [] is a glob', IG, "str.at(index) == '[' && str.at(index+1) != ']'", "str.at(index) == '[' && str.at(index+1) != '['"],
  ['isGlob: braces closed by )', IG, "closeCurlyIndex = str.indexOf('}', index)", "closeCurlyIndex = str.indexOf(')', index)"],
  ['isGlob: (?= is no group', IG, 'isOneOf(str.at(index+2), ":!=")', 'isOneOf(str.at(index+2), ":!")'],
  ['isGlob: a pipe before ) counts', IG, "if pipeIndex != -1 && str.at(pipeIndex+1) != ')' {", 'if pipeIndex != -1 {'],
  ['isGlob: an escape skips one unit', IG, '\t\t\tindex += 2\n', '\t\t\tindex += 1\n'],
  ['isGlob: relaxed ? is no glob', IG, 'isOneOf(str.at(index), "*?{}()[]")', 'isOneOf(str.at(index), "*{}()[]")'],
  ['isGlob: any falsy strict relaxes', IG, 'if strict, isBool := jsop.Get(opts, "strict").(bool); isBool && !strict {', 'if !jsvalue.Truthy(jsop.Get(opts, "strict")) {'],
  ['isGlob: extglobs not checked first', IG, '\tif isextglob.IsExtglob(s) {', '\tif isextglob.IsExtglob(s) && false {'],
  ['isGlob: { closed by ]', IG, "case '{':\n\t\treturn '}'", "case '{':\n\t\treturn ']'"],
  ['isGlob: the ) searched from the (', IG, "closeParenIndex = str.indexOf(')', pipeIndex)", "closeParenIndex = str.indexOf(')', index)"],
  ['isGlob: (?: looked for after no ) was found', IG, "if closeParenIndex != -1 && str.at(index) == '('", "if str.at(index) == '('"],
  ['isGlob: the backslash searched from the (', IG, "backSlashIndex = str.indexOf('\\\\', pipeIndex)", "backSlashIndex = str.indexOf('\\\\', index)"],
  ['isGlob: the first backslash check of [ dropped', IG, "\t\t\t\tif backSlashIndex == -1 || backSlashIndex > closeSquareIndex {\n\t\t\t\t\treturn true\n\t\t\t\t}\n\t\t\t\tbackSlashIndex = str.indexOf('\\\\', index)\n", "\t\t\t\tbackSlashIndex = str.indexOf('\\\\', index)\n"],
  ['isGlob: relaxed, an escape skips one unit', IG, 'if isOneOf(str.at(index), "*?{}()[]") {\n\t\t\treturn true\n\t\t}\n\n\t\tif str.at(index) == \'\\\\\' {\n\t\t\topen := str.at(index + 1)\n\t\t\tindex += 2\n', 'if isOneOf(str.at(index), "*?{}()[]") {\n\t\t\treturn true\n\t\t}\n\n\t\tif str.at(index) == \'\\\\\' {\n\t\t\topen := str.at(index + 1)\n\t\t\tindex += 1\n'],
  ['isExtglob: line terminators inside the group', IE, R`\([^\n\r\x{2028}\x{2029}]*\)`, R`\(.*\)`],
  ['isExtglob: + is no extglob', IE, R`]|([@?!+*]\([^`, R`]|([@?!*]\([^`],
  ['isExtglob: the rest after one unit', IE, 'str = str[match[1]:]', 'str = str[match[0]+1:]'],
  ['isExtglob: a group of three is not one', IE, 'if match[4] != -1 && match[5] > match[4] {', 'if match[4] != -1 && match[5] > match[4]+3 {'],
  ['isExtglob: the empty string is one', IE, 'if !ok || str == "" {', 'if !ok {\n\t\treturn false\n\t}\n\tif str == "" {\n\t\treturn true\n\t}\n\tif false {'],

  // string-width, emoji-regex, is-fullwidth-code-point
  ['stringWidth: U+001F counted', SW, 'if code <= 0x1F ||', 'if code < 0x1F ||'],
  ['stringWidth: U+007F counted', SW, '(code >= 0x7F && code <= 0x9F)', '(code >= 0x80 && code <= 0x9F)'],
  ['stringWidth: U+036F counted', SW, 'code >= 0x300 && code <= 0x36F', 'code >= 0x300 && code < 0x36F'],
  ['stringWidth: the low surrogate counted', SW, '\t\tif code > 0xFFFF {\n\t\t\ti++\n\t\t}\n', ''],
  ['stringWidth: an emoji is one space', SW, 'ReplaceAllLiteralString(str, "  ")', 'ReplaceAllLiteralString(str, " ")'],
  ['stringWidth: ANSI codes counted', SW, '\tstr = stripansi.StripAnsi(str).(string)\n', '\t_ = stripansi.StripAnsi(str).(string)\n'],
  ['stringWidth: fullwidth is 3', SW, '\t\t\twidth += 2', '\t\t\twidth += 3'],
  ['stringWidth: the code point of a pair', SW, 'return (first-0xD800)*0x400 + second - 0xDC00 + 0x10000', 'return (first-0xD800)*0x400 + second - 0xDC00'],
  ['emojiRegex: the first flag sequence', ERX, R`const pattern = ` + '`' + R`\x{1F3F4}\x{E0067}`, R`const pattern = ` + '`' + R`\x{1F3F5}\x{E0067}`],
  ['emojiRegex: the first joiner', ERX, R`\x{200D}`, R`\x{200C}`],
  ['emojiRegex: the source', ERX, R`const Source = ` + '`' + R`\uD83C`, R`const Source = ` + '`' + R`\uD83D`],
  ['emojiRegex: not global', ER, 'jsregexp.New(Source, "g", expression())', 'jsregexp.New(Source, "", expression())'],
  ['isFullwidthCodePoint: U+1100 not', FW, 'if x.ge(0x1100) &&', 'if x.ge(0x1101) &&'],
  ['isFullwidthCodePoint: 0x2329 loosely', FW, 'is(codePoint, 0x2329) ||', '(x.ge(0x2329) && x.le(0x2329)) ||'],
  ['isFullwidthCodePoint: U+303F', FW, ' && !is(codePoint, 0x303F)) ||', ') ||'],
  ['isFullwidthCodePoint: U+3FFFE', FW, '(x.ge(0x20000) && x.le(0x3FFFD))', '(x.ge(0x20000) && x.le(0x3FFFE))'],
  ['isFullwidthCodePoint: BigInts compare nothing', FW, 'return x.big.Cmp(big.NewInt(int64(c))), true', 'return 0, false'],
  ['isFullwidthCodePoint: === converts', FW, 'func is(v any, c float64) bool { return jsvalue.IsNumber(v) && jsvalue.Float(v) == c }', 'func is(v any, c float64) bool { return jsvalue.ToNumber(v) == c }'],
  ['isFullwidthCodePoint: a symbol is NaN', FW, 'case string, bool, nil, Undefined, jsvalue.Symbol:', 'case jsvalue.Symbol:\n\t\treturn operand{f: math.NaN()}\n\tcase string, bool, nil, Undefined:'],

  // jest-get-type
  ['getType: arrays are objects', GT, '} else if jsvalue.IsArray(value) {\n\t\treturn "array"', '} else if jsvalue.IsArray(value) {\n\t\treturn "object"'],
  ['getType: RegExps are objects', GT, '\t\t\t\treturn "regexp"', '\t\t\t\treturn "object"'],
  ['getType: a Map\'s constructor is Set', GT, 'case *jsvalue.Map:\n\t\treturn mapConstructor', 'case *jsvalue.Map:\n\t\treturn setConstructor'],
  ['getType: no Date check', GT, '} else if constructorOf(value) == dateConstructor {', '} else if false {'],
  ['getType: BigInts are numbers', GT, '\t\treturn "bigint"', '\t\treturn "number"'],
  ['isPrimitive: functions are primitives', GT, 'func IsPrimitive(value any) bool { return !js.IsObject(value) }', 'func IsPrimitive(value any) bool { return js.TypeOf(value) != "object" }'],

  // extend
  ['extend: only true is deep', EX, 'if js.TypeOf(target) == "boolean" {', 'if target == true {'],
  ['extend: target itself copied', EX, 'if !js.Same(target, copy) {', 'if true {'],
  ['extend: undefined values copied', EX, '} else if !jsvalue.IsUndefined(copy) {', '} else {'],
  ['extend: never into the target\'s array', EX, '\t\t\t\t\t\t\tif jsvalue.Truthy(src) && isArray(src) {', '\t\t\t\t\t\t\tif false {'],
  ['extend: never into the target\'s object', EX, '\t\t\t\t\t\t\tif jsvalue.Truthy(src) && isPlainObject(src) {', '\t\t\t\t\t\t\tif false {'],
  ['extend: __proto__ assigned', EX, '\t\tif name == "__proto__" {\n\t\t\tt.Set(name, newValue)', '\t\tif name == "__proto__" {\n\t\t\tt.Put(name, newValue)'],
  ['extend: the own __proto__ read as undefined', EX, '\t\tif o, ok := obj.(*jsvalue.Object); ok {\n\t\t\treturn o.Get(name)', '\t\tif o, ok := obj.(*jsvalue.Object); ok && o == nil {\n\t\t\treturn o.Get(name)'],
  ['extend: plain objects are not', EX, 'case *jsvalue.Object:\n\t\treturn true\n\tcase *jsvalue.Error', 'case *jsvalue.Object:\n\t\treturn false\n\tcase *jsvalue.Error'],
  ['extend: no isPrototypeOf', EX, 'hasIsPrototypeOf = hasOwn(get(get(obj, "constructor"), "prototype"), "isPrototypeOf")', 'hasIsPrototypeOf = false'],
  ['extend: an own constructor makes no plain object', EX, 'if jsvalue.Truthy(get(obj, "constructor")) && !hasOwnConstructor && !hasIsPrototypeOf {', 'if jsvalue.Truthy(get(obj, "constructor")) && (!hasOwnConstructor || true) && !hasIsPrototypeOf {'],
  ['extend: the last key not own', EX, 'return hasOwn(obj, keys[len(keys)-1])', 'return false'],
  ['extend: no gap past the end of an array', EX, 'ok && n <= uint64(t.Len())+MaxGap {', 'ok && n <= uint64(t.Len()) {'],
  ['extend: a shallow MaxDepth', EX, 'if depth > MaxDepth {', 'if depth > 2 {'],
  ['extend: host objects are not plain', EX, 'case js.Getter:\n\t\treturn !js.IsFunction(v)', 'case js.Getter:\n\t\treturn false'],
  ['extend: Object.prototype not known', EX, '\t\tif v == objectConstructor {\n\t\t\treturn objectPrototype\n\t\t}\n', ''],
  ['extend: a Go func has no prototype', EX, 'if rv := reflect.ValueOf(v); rv.IsValid() && rv.Kind() == reflect.Func && !rv.IsNil() {', 'if rv := reflect.ValueOf(v); false && rv.IsValid() {'],
  ['extend: copyIsArray not reset', EX, '\t\t\t\t\t\t\tcopyIsArray = false\n', ''],
  ['extend: a __proto__ that is not own read', EX, '\t\tif !hasOwn(obj, name) {\n\t\t\treturn Undefined{}\n\t\t}\n', ''],
  ['extend: a string has every property', EX, '\t\tn, ok := jsvalue.ArrayIndex(key)\n\t\treturn ok && n < uint64(jsvalue.Len16(x))', '\t\treturn true'],
  ['extend: a typed array has every property', EX, '\tcase []byte:\n\t\tn, ok := jsvalue.ArrayIndex(key)\n\t\treturn ok && n < uint64(len(x))', '\tcase []byte:\n\t\treturn len(x) > 0'],
  ['extend: an array has every property', EX, '\t\tn, ok := jsvalue.ArrayIndex(key)\n\t\treturn ok && n < uint64(len(jsvalue.Items(v)))', '\t\treturn true'],
  ['extend: a value of another kind has every property', EX, '\t\treturn ok && n < uint64(len(jsvalue.Items(v)))\n\t}\n\treturn false', '\t\treturn ok && n < uint64(len(jsvalue.Items(v)))\n\t}\n\treturn true'],
  ['extend: the own __proto__ of a host read', EX, '\t\tpanic(notModelled("the own __proto__ of a value that is no plain object"))', '\t\treturn Undefined{}'],
  ['extend: one call past MaxDepth', EX, 'if depth > MaxDepth {', 'if depth > MaxDepth+1 {'],
  ['extend: one call before MaxDepth', EX, 'if depth > MaxDepth {', 'if depth >= MaxDepth {'],
  ['extend: the constructor read once less', EX, '\t\tif jsvalue.Truthy(get(get(obj, "constructor"), "prototype")) {', '\t\tif c := get(obj, "constructor"); jsvalue.Truthy(c) {'],

  // flow-enums-runtime
  ['enums: redefinition allowed', FE, '\t\tif !js.Is(old, value) {\n\t\t\tpanic(&TypeError{Message: "Cannot redefine property: " + k})', '\t\tif !js.Is(old, value) && false {\n\t\t\tpanic(&TypeError{Message: "Cannot redefine property: " + k})'],
  ['enums: redefinition by ===', FE, '\t\tif !js.Is(old, value) {\n\t\t\tpanic(&TypeError{Message: "Cannot redefine property: " + k})', '\t\tif !js.Same(old, value) {\n\t\t\tpanic(&TypeError{Message: "Cannot redefine property: " + k})'],
  ['enums: every string valid in a mirrored enum', FE, '\t\t\treturn e.props.Has(s)', '\t\t\treturn e.props.Has(s) || true'],
  ['enums: cast ignores an own isValid', FE, 'if own, exists := e.props.Lookup("isValid"); exists {', 'if own, exists := e.props.Lookup("isValid"); false && exists {'],
  ['enums: mirrored members are the values', FE, '\t\t\tout[i] = n', '\t\t\tout[i] = e.props.Get(n)'],
  ['enums: mirrored getName is undefined', FE, '\tif e.mirrored {\n\t\treturn value\n\t}', '\tif e.mirrored {\n\t\treturn Undefined{}\n\t}'],
  ['enums: the first name of a value kept', FE, '\t\t\tnewReverseMap.Set(e.props.Get(name), name)', '\t\t\tif !newReverseMap.Has(e.props.Get(name)) {\n\t\t\t\tnewReverseMap.Set(e.props.Get(name), name)\n\t\t\t}'],
  ['enums: Get of cast is the identity', FE, '\t\treturn func(x any) any { return e.Cast(x) }\n', '\t\treturn func(x any) any { return x }\n'],
  ['enums: no cast on the prototype', FE, '\tcase "cast":\n\t\treturn func(x any) any { return e.Cast(x) }\n', ''],
  ['enums: a mirrored element read once', FE, '\t\tvalue := jsop.Get(members, js.Number(i))', '\t\tvalue := key'],
  ['enums: the last mirrored element dropped', FE, 'for i := 0.0; jsop.Less(i, length); i++ {', 'for i := 0.0; jsop.Less(i+1, length); i++ {'],
  ['enums: no hasOwnProperty check', FE, '\t\tif hasOwnProperty(members, k) {', '\t\tif true {'],
  ['enums: getName of an enum is its value', FE, '\treturn e.getReverseMap().Get(value)', '\treturn value'],
  ['enums: symbol members not kept', FE, '\t\te.props.SetSymbol(s, value)\n', ''],
  ['enums: a symbol redefined freely', FE, '\t\t\tif !js.Is(old, value) {\n\t\t\t\tpanic(&TypeError{Message: "Cannot redefine property: " + js.Describe(s)})', '\t\t\tif !js.Is(old, value) && false {\n\t\t\t\tpanic(&TypeError{Message: "Cannot redefine property: " + js.Describe(s)})'],
  ['enums: the symbol of a redefinition written whole', FE, '"Cannot redefine property: " + js.Describe(s)', '"Cannot redefine property: " + s.String()'],
  ['enums: Get of a symbol is undefined', FE, '\t\tif v, exists := e.props.LookupSymbol(s); exists {\n\t\t\treturn v\n\t\t}\n\t\treturn Undefined{}', '\t\tif v, exists := e.props.LookupSymbol(s); exists && false {\n\t\t\treturn v\n\t\t}\n\t\treturn Undefined{}'],
  ['enums: an own isValid must return true', FE, 'valid = jsvalue.Truthy(jsop.Call(own, e, "this.isValid", x))', 'valid = jsop.Call(own, e, "this.isValid", x) == true'],

  // jsregexp
  ['jsregexp: lastIndex past the end kept', JR, '\t\tif r.global {\n\t\t\tr.LastIndex = 0\n\t\t}\n\t\treturn nil\n\t}\n\tloc', '\t\treturn nil\n\t}\n\tloc'],
  ['jsregexp: lastIndex kept after no match', JR, '\tif loc == nil {\n\t\tif r.global {\n\t\t\tr.LastIndex = 0\n\t\t}', '\tif loc == nil {\n\t\tif r.global {\n\t\t}'],
  ['jsregexp: lastIndex one past the match', JR, 'r.LastIndex = index + len16(text)', 'r.LastIndex = index + len16(text) + 1'],
  ['jsregexp: the index in bytes', JR, 'index := units + len16(s[start:start+loc[0]])', 'index := units + loc[0]'],
  ['jsregexp: astral characters one unit in lastIndex', JR, '\t\tunits++\n\t\tif c > 0xFFFF {\n\t\t\tunits++\n\t\t}', '\t\tunits++\n\t\tif c > 0x10FFFF {\n\t\t\tunits++\n\t\t}'],
  ['jsregexp: astral characters one unit in len16', JR, '\t\tn++\n\t\tif c > 0xFFFF {\n\t\t\tn++\n\t\t}', '\t\tn++\n\t\tif c > 0x10FFFF {\n\t\t\tn++\n\t\t}'],
  ['jsregexp: a non-global expression reads lastIndex', JR, '\tif r.global {\n\t\tlastIndex = max(r.LastIndex, 0)\n\t}', '\tlastIndex = max(r.LastIndex, 0)'],
  ['jsregexp: any flag makes it global', JR, "\t\tif f == 'g' {", "\t\tif f != 0 {"],
  ['jsregexp: String without the flags', JR, 'func (r *RegExp) String() string { return "/" + r.source + "/" + r.flags }', 'func (r *RegExp) String() string { return "/" + r.source + "/" }'],
];

const EQUIVALENT = [
  ['ansiRegex: an undefined onlyFirst kept', AR, 'if v := jsop.Get(opts, "onlyFirst"); !jsvalue.IsUndefined(v) {', 'if v := jsop.Get(opts, "onlyFirst"); true {'],
  ['escapeHtml: the walk from 0', EH, 'for index = match[0]; index < len(str); index++ {', 'for index = 0; index < len(str); index++ {'],
  ['isExtglob: Go\'s . after a backslash', IE, R`(\\)[^\n\r\x{2028}\x{2029}]|`, R`(\\).|`],
  ['stringWidth: no second check of the empty string', SW, '\tif str == "" {\n\t\treturn 0\n\t}\n\n\tstr = emojiregex', '\tstr = emojiregex'],
  ['isFullwidthCodePoint: no NaN check', FW, '\tif jsvalue.IsNumber(codePoint) && math.IsNaN(jsvalue.Float(codePoint)) {\n\t\treturn false\n\t}\n', ''],
  ['extend: a falsy target replaced when null or undefined only', EX, '\t\tif !jsvalue.Truthy(target) {\n\t\t\ttarget = jsvalue.NewObject()', '\t\tif jsvalue.IsNullish(target) {\n\t\t\ttarget = jsvalue.NewObject()'],
  ['extend: null and undefined sources read', EX, '\t\tif !jsvalue.IsNullish(options) {', '\t\tif true {'],
  ['base64: a code past the end of a string is 0', B64, '\t\t\treturn math.NaN()\n\t\t}\n\t}', '\t\t\treturn 0.0\n\t\t}\n\t}'],
  ['jsregexp: a negative lastIndex kept', JR, 'lastIndex = max(r.LastIndex, 0)', 'lastIndex = r.LastIndex'],
];

// test runs the tests of the packages under the default build and, when they pass, under the development one: the
// verdict is "caught" when a test of either fails (go test prints "--- FAIL" for it, also when the test panics) or the
// test binary panics before a test runs (a mutation of what the package does when it starts), "BUILD ERROR" when
// either does not build, "TIMEOUT" when the tests' timeout ended a run, "ENDED WITHOUT A FAILING TEST" when a run ended
// with an error and neither, and "survived" otherwise.
function test(packages) {
  for (const tags of [[], ['-tags', 'npmgo_development']]) {
    const r = spawnSync('go', ['test', ...tags, ...packages, '-count=1', '-failfast', '-timeout=120s'],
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
