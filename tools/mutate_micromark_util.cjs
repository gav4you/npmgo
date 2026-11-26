// Mutation check of the parity and API tests of micromark-util-encode, -html-tag-name, -normalize-identifier,
// -decode-numeric-character-reference, -decode-string, -sanitize-uri and -classify-character: applies each deliberate
// change below, runs the tests of the package changed, and restores the file with `git checkout -- <file>`. Every
// mutation should make a test fail ("caught").
//
// Run from the repository root, on a clean tree (it refuses otherwise, since it restores files from git):
//   node tools/mutate_micromark_util.cjs [pattern]
// With an argument, only the mutations whose description matches that regular expression run.
// It exits with status 1 when a mutation survives, does not apply or does not build.
//
// The changes in EQUIVALENT cannot be told from the original by any input, and the tool applies them too and requires
// that each survives (so that the claim is checked, not only made):
//   - sanitize-uri: charCodeAt past the end read as 0 instead of NaN. Its two readers, asciiAlphanumeric and the test
//     for a low surrogate, answer false for both;
//   - sanitize-uri: the lone-surrogate branch giving U+FFFD instead of values.replacementCharacter. A Go string has no
//     lone surrogate, so the branch is never taken;
//   - decode-numeric-character-reference: fromCodePoint without its integer test. parseInt gives integers, NaN and
//     infinities only;
//   - decode-numeric-character-reference: fromCodePoint without its upper bound. A number above 0x10FFFF is replaced
//     before it gets there, by a test against a literal, which no assignment to the tables changes;
//   - decode-string: the escape test `m[2] >= 0` as `m[2] > 0`. The escaped character follows the backslash, so its
//     group never starts at 0;
//   - sanitize-uri: ~, ! or _ left out of the characters kept. encodeURIComponent does not encode them (nor the
//     letters, the digits and - . * ' ( ), also kept), so replacing one with its encoding changes nothing;
//   - sanitize-uri: one unit skipped after a % that is kept, not two. Both are ASCII letters or digits, which
//     normalizeUri never encodes, so reading the second again changes nothing;
//   - sanitize-uri: the ASCII branch ending before DEL, or taking U+0080 too. Neither is among the characters kept,
//     and both branches encode what they do not keep in the same way;
//   - sanitize-uri: a surrogate pair recognised without testing that its first unit is a high surrogate, or that its
//     second is not above U+DFFF. The units of a Go string hold surrogates only as pairs, and the loop skips the
//     second unit of each.
'use strict';
const fs = require('fs');
const path = require('path');
const { spawnSync } = require('child_process');

const root = process.cwd();
const status = spawnSync('git', ['status', '--porcelain'], { cwd: root, encoding: 'utf8' });
if (status.status !== 0) throw new Error('git status failed: ' + status.stderr);
if (status.stdout.trim() !== '') throw new Error('the working tree is not clean: commit or set aside your changes first');

const E = 'pkgs/micromark-util-encode/encode.go';
const H = 'pkgs/micromark-util-html-tag-name/htmltagname.go';
const N = 'pkgs/micromark-util-normalize-identifier/normalizeidentifier.go';
const D = 'pkgs/micromark-util-decode-numeric-character-reference/decodenumeric.go';
const S = 'pkgs/micromark-util-decode-string/decodestring.go';
const U = 'pkgs/micromark-util-sanitize-uri/sanitizeuri.go';
const C = 'pkgs/micromark-util-classify-character/classifycharacter.go';
const tests = file => ({ pkg: './' + path.posix.dirname(file) + '/', run: '.' });

// [description, file, text to replace (its first occurrence), replacement]
const M = [
  ['encode: quot misspelt', E, `'"': "quot"`, `'"': "quote"`],
  ['encode: > not encoded', E, `, '>': "gt"}`, `}`],
  ['encode: the encoded character kept too', E, 'start = i + 1', 'start = i'],
  ['encode: nothing ever encoded', E, 'if start == 0 {\n\t\treturn value', 'if start >= 0 {\n\t\treturn value'],
  ['encode: no semicolon', E, 'b.WriteString("&" + name + ";")', 'b.WriteString("&" + name)'],
  ['encode: amp misspelt', E, `'&': "amp"`, `'&': "am"`],
  ['encode: < encoded as gt', E, `'<': "lt"`, `'<': "gt"`],

  ['html-tag-name: search left out', H, '\t"search",\n', ''],
  ['html-tag-name: textarea left out', H, '"style", "textarea"}', '"style"}'],
  ['html-tag-name: h1 and h2 swapped', H, '\t"h1",\n\t"h2",\n', '\t"h2",\n\t"h1",\n'],

  ['normalize-identifier: a literal space, not values.space', N, 'value = collapse(value, symbol.Values.Space)', 'value = collapse(value, " "+symbol.Values.Space[:0])'],
  ['normalize-identifier: \\r not collapsed', N, "c == '\\t' || c == '\\n' || c == '\\r' || c == ' '", "c == '\\t' || c == '\\n' || c == ' '"],
  ['normalize-identifier: the end not trimmed', N, "\tif end > start && value[end-1] == ' ' {", '\tif false {'],
  ['normalize-identifier: the start not trimmed', N, '\t\tstart = 1\n', '\t\tstart = 0\n'],
  ['normalize-identifier: one space trimmed twice', N, "if end > start && value[end-1]", "if end > 0 && value[end-1]"],
  ['normalize-identifier: no lowercase first', N, 'return jsvalue.ToUpperCase(jsvalue.ToLowerCase(value))', 'return jsvalue.ToUpperCase(value)'],
  ['normalize-identifier: lowercase last', N, 'return jsvalue.ToUpperCase(jsvalue.ToLowerCase(value))', 'return jsvalue.ToLowerCase(jsvalue.ToUpperCase(value))'],
  ['normalize-identifier: Go\'s simple case mapping', N, 'return jsvalue.ToUpperCase(jsvalue.ToLowerCase(value))', 'return strings.ToUpper(strings.ToLower(value)) + jsvalue.ToUpperCase("")'],
  ['normalize-identifier: each whitespace character collapsed alone', N, 'for end < len(value) && markdownWhitespace(value[end]) {', 'for false {'],
  ['normalize-identifier: \\t not collapsed', N, "c == '\\t' || c == '\\n' ||", "c == '\\n' ||"],
  ['normalize-identifier: \\n not collapsed', N, "c == '\\t' || c == '\\n' ||", "c == '\\t' ||"],
  ['normalize-identifier: a space not collapsed', N, "c == '\\r' || c == ' ' }", "c == '\\r' }"],
  ['normalize-identifier: \\v and \\f collapsed too', N, "c == '\\r' || c == ' ' }", "c == '\\r' || c == ' ' || c == '\\v' || c == '\\f' }"],
  ['normalize-identifier: every space at the ends trimmed', N, '\treturn value[start:end]', '\treturn strings.Trim(value[start:end], " ")'],
  ['normalize-identifier: all white space at the ends trimmed', N, '\treturn value[start:end]', '\treturn strings.TrimSpace(value[start:end])'],
  ['normalize-identifier: values.space written as it is, not as a replacement pattern', N, 'substitute(&b, space, value, i, end)', 'b.WriteString(space)'],
  ['normalize-identifier: $$ not made one', N, "case '$':\n\t\t\tb.WriteByte('$')", "case '$':\n\t\t\tb.WriteString(\"$$\")"],
  ['normalize-identifier: $& is the whole value', N, 'b.WriteString(value[from:to])', 'b.WriteString(value)'],
  ['normalize-identifier: $` is the text after the match', N, 'b.WriteString(value[:from])', 'b.WriteString(value[to:])'],
  ['normalize-identifier: $` is the result so far', N, 'b.WriteString(value[:from])', 'b.WriteString(b.String())'],
  ["normalize-identifier: $' is the text from the match on", N, 'b.WriteString(value[to:])', 'b.WriteString(value[from:])'],
  ['normalize-identifier: a $ that is no pattern dropped', N, "\t\t\tb.WriteByte('$')\n\t\t\ttemplate = template[i+1:]", '\t\t\ttemplate = template[i+1:]'],
  ['normalize-identifier: the character after a $ that is no pattern dropped', N, 'template = template[i+1:]\n\t\t\tcontinue', 'template = template[i+2:]\n\t\t\tcontinue'],

  ['decode-numeric: 9 replaced', D, 'code < symbol.Codes.Ht.Value() ||', 'code <= symbol.Codes.Ht.Value() ||'],
  ['decode-numeric: 11 kept', D, 'micromarkutiltypes.Num(code) == symbol.Codes.Vt ||', 'micromarkutiltypes.Num(code) == symbol.Codes.Vt && false ||'],
  ['decode-numeric: 13 replaced', D, 'code > symbol.Codes.Cr.Value() &&', 'code >= symbol.Codes.Cr.Value() &&'],
  ['decode-numeric: 32 replaced', D, 'code < symbol.Codes.Space.Value())', 'code <= symbol.Codes.Space.Value())'],
  ['decode-numeric: 126 replaced', D, '(code > symbol.Codes.Tilde.Value() &&', '(code >= symbol.Codes.Tilde.Value() &&'],
  ['decode-numeric: 159 kept', D, 'code < 160)', 'code < 159)'],
  ['decode-numeric: 0xD800 not replaced', D, '(code > 55_295 && code < 57_344)', '(code > 55_296 && code < 57_344)'],
  ['decode-numeric: 0xDFFF not replaced', D, '(code > 55_295 && code < 57_344)', '(code > 55_295 && code < 57_343)'],
  ['decode-numeric: 0xFDD0 kept', D, '(code > 64_975 && code < 65_008)', '(code > 64_976 && code < 65_008)'],
  ['decode-numeric: 0xFDEF kept', D, '(code > 64_975 && code < 65_008)', '(code > 64_975 && code < 65_007)'],
  ['decode-numeric: xFFFF kept', D, 'jsnum.ToInt32(code)&65_535 == 65_535 ||', ''],
  ['decode-numeric: xFFFE kept', D, 'jsnum.ToInt32(code)&65_535 == 65_534 ||', ''],
  ['decode-numeric: 0x110000 not replaced', D, 'code > 1_114_111 {', 'code > 1_114_112 {'],
  ['decode-numeric: a literal U+FFFD, not values.replacementCharacter', D, 'return symbol.Values.ReplacementCharacter', 'return "\\uFFFD"'],
  ['decode-numeric: the base not ToInt32\'d', D, 'int(jsnum.ToInt32(base))', 'int(base)'],
  ['decode-numeric: the base ignored', D, 'jsnum.ParseIntRadix(value, int(jsnum.ToInt32(base)))', 'jsnum.ParseIntRadix(value, 10)'],
  ['decode-numeric: another message', D, '"Invalid code point "', '"Invalid code point: "'],
  ['decode-numeric: a literal 9, not codes.ht', D, 'code < symbol.Codes.Ht.Value() ||', 'code < 9 ||'],
  ['decode-numeric: a literal 11, not codes.vt', D, 'micromarkutiltypes.Num(code) == symbol.Codes.Vt ||', 'micromarkutiltypes.Num(code) == micromarkutiltypes.Num(11) ||'],
  ['decode-numeric: a literal 13, not codes.cr', D, '(code > symbol.Codes.Cr.Value() &&', '(code > 13 &&'],
  ['decode-numeric: a literal 32, not codes.space', D, 'code < symbol.Codes.Space.Value()) ||', 'code < 32) ||'],
  ['decode-numeric: a literal 126, not codes.tilde', D, '(code > symbol.Codes.Tilde.Value() &&', '(code > 126 &&'],
  ['decode-numeric: codes.vt compared as a number (null is 0)', D, 'micromarkutiltypes.Num(code) == symbol.Codes.Vt ||', 'code == symbol.Codes.Vt.Value() && !micromarkutiltypes.Num(code).IsNull() ||'],
  ['decode-numeric: fromCodePoint takes a negative number', D, 'if !(code >= 0 && code <= 0x10FFFF) ||', 'if !(code <= 0x10FFFF) ||'],
  ['decode-numeric: the message always says NaN', D, '"Invalid code point " + jsnum.String(code)', '"Invalid code point " + jsnum.String(math.NaN())'],
  ['decode-numeric: xFFFF tested on a Go conversion, not ToInt32', D, 'jsnum.ToInt32(code)&65_535 == 65_535 ||', 'int32(code)&65_535 == 65_535 ||'],
  ['decode-numeric: xFFFE tested on a Go conversion, not ToInt32', D, 'jsnum.ToInt32(code)&65_535 == 65_534 ||', 'int32(code)&65_535 == 65_534 ||'],

  ['decode-string: 8 decimal digits', S, '[0-9]{1,7}', '[0-9]{1,8}'],
  ['decode-string: 7 hexadecimal digits', S, '[0-9A-Fa-f]{1,6}', '[0-9A-Fa-f]{1,7}'],
  ['decode-string: names of 32', S, '[0-9A-Za-z]{1,31}', '[0-9A-Za-z]{1,32}'],
  ['decode-string: no X', S, '[xX]', '[x]'],
  ['decode-string: no lowercase hexadecimal digits', S, '[0-9A-Fa-f]', '[0-9A-F]'],
  ['decode-string: no uppercase in names', S, '[0-9A-Za-z]', '[0-9a-z]'],
  ['decode-string: no escapes of {|}~', S, '{-~])|&(#(?:[0-9]', '])|&(#(?:[0-9]'],
  ['decode-string: the backslash kept', S, 'return value[m[2]:m[3]]', 'return value[m[0]:m[3]]'],
  ['decode-string: an empty entity decoded', S, 'ok && characters != ""', 'ok'],
  ['decode-string: X not hexadecimal', S, 'hex := head == symbol.Codes.LowercaseX || head == symbol.Codes.UppercaseX', 'hex := head == symbol.Codes.LowercaseX'],
  ['decode-string: the x kept', S, 'reference[2:], symbol.Constants.NumericBaseHexadecimal', 'reference[1:], symbol.Constants.NumericBaseHexadecimal'],
  ['decode-string: hexadecimal read as decimal', S, 'reference[2:], symbol.Constants.NumericBaseHexadecimal', 'reference[2:], symbol.Constants.NumericBaseDecimal'],
  ['decode-string: a literal 10, not constants.numericBaseDecimal', S, 'reference[1:], symbol.Constants.NumericBaseDecimal', 'reference[1:], 10'],
  ['decode-string: a literal #, not codes.numberSign', S, 'if head == symbol.Codes.NumberSign {', "if head == micromarkutiltypes.Num('#') {"],
  ['decode-string: charCodeAt past the end is 0', S, 'return micromarkutiltypes.Num(math.NaN())', 'return micromarkutiltypes.Num(math.Abs(0))'],
  ['decode-string: escapes not decoded', S, 'if m[2] >= 0 {', 'if m[2] >= 0 && false {'],
  ['decode-string: (?i) in place of the letters in both cases', S, 'regexp.MustCompile("', 'regexp.MustCompile("(?i)" + "'],
  ['decode-string: an empty name matched', S, '[0-9A-Za-z]{1,31}', '[0-9A-Za-z]{0,31}'],
  ['decode-string: no decimal digit needed', S, '[0-9]{1,7}', '[0-9]{0,7}'],
  ['decode-string: no hexadecimal digit needed', S, '[0-9A-Fa-f]{1,6}', '[0-9A-Fa-f]{0,6}'],
  ['decode-string: a literal x, not codes.lowercaseX', S, 'hex := head == symbol.Codes.LowercaseX ||', "hex := head == micromarkutiltypes.Num('x') ||"],
  ['decode-string: a literal X, not codes.uppercaseX', S, '|| head == symbol.Codes.UppercaseX', "|| head == micromarkutiltypes.Num('X')"],
  ['decode-string: a literal 16, not constants.numericBaseHexadecimal', S, 'reference[2:], symbol.Constants.NumericBaseHexadecimal', 'reference[2:], 16'],

  ['sanitize-uri: ; encoded', U, "'&' <= u && u <= ';'", "'&' <= u && u <= ':'"],
  ['sanitize-uri: ? encoded', U, "'?' <= u && u <= 'Z'", "'@' <= u && u <= 'Z'"],
  ['sanitize-uri: one character after % checked', U, 'micromarkutilcharacter.AsciiAlphanumeric(unitAt(units, index+2)) {', 'micromarkutilcharacter.AsciiAlphanumeric(unitAt(units, index+1)) {'],
  ['sanitize-uri: the low surrogate read again', U, '\t\t\t\tskip = 1', '\t\t\t\tskip = 0'],
  ['sanitize-uri: the skipped units kept twice', U, 'start = index + skip + 1', 'start = index + 1'],
  ['sanitize-uri: U+DC00 not a low surrogate', U, 'next > 56_319 && next < 57_344', 'next > 56_320 && next < 57_344'],
  ['sanitize-uri: a literal %, not codes.percentSign', U, 'micromarkutiltypes.Num(code) == symbol.Codes.PercentSign &&', 'code == 37 &&'],
  ['sanitize-uri: ASCII below @ only', U, '} else if code < 128 {', '} else if code < 64 {'],
  ['sanitize-uri: one unit per character', U, 'if r > 0xFFFF {', 'if r > 0xFFFFF {'],
  ['sanitize-uri: not encoded', U, 'encodeURIComponent(replace))', 'replace)'],
  ['sanitize-uri: a colon at 0 is no protocol', U, 'colon < 0 ||', 'colon <= 0 ||'],
  ['sanitize-uri: a slash at 0 does not count', U, '(slash > -1 && colon > slash) ||', '(slash > 0 && colon > slash) ||'],
  ['sanitize-uri: ? before the colon ignored', U, '(questionMark > -1 && colon > questionMark) ||', '(questionMark > -1 && colon > questionMark && false) ||'],
  ['sanitize-uri: # before the colon ignored', U, '(numberSign > -1 && colon > numberSign) ||', '(numberSign > -1 && colon > numberSign && false) ||'],
  ['sanitize-uri: the protocol tests the whole value', U, 'protocol(value[:colon])', 'protocol(value)'],
  ['sanitize-uri: encoded before normalized', U, 'micromarkutilencode.Encode(NormalizeUri(url))', 'NormalizeUri(micromarkutilencode.Encode(url))'],
  ['sanitize-uri: a rejected protocol kept', U, '\treturn ""\n}', '\treturn value\n}'],
  ['sanitize-uri: the first character after % not checked', U, 'micromarkutilcharacter.AsciiAlphanumeric(unitAt(units, index+1)) &&\n', ''],
  ['sanitize-uri: hexadecimal digits only after % (the first)', U, 'micromarkutilcharacter.AsciiAlphanumeric(unitAt(units, index+1)) &&', 'micromarkutilcharacter.AsciiHexDigit(unitAt(units, index+1)) &&'],
  ['sanitize-uri: hexadecimal digits only after % (the second)', U, 'micromarkutilcharacter.AsciiAlphanumeric(unitAt(units, index+2)) {', 'micromarkutilcharacter.AsciiHexDigit(unitAt(units, index+2)) {'],
  ['sanitize-uri: encode not applied', U, 'micromarkutilencode.Encode(NormalizeUri(url))', 'NormalizeUri(url) + micromarkutilencode.Encode("")'],
  ['sanitize-uri: # encoded', U, "case u == '!', u == '#', u == '$',", "case u == '!', u == '$',"],
  ['sanitize-uri: $ encoded', U, "case u == '!', u == '#', u == '$',", "case u == '!', u == '#',"],
  ['sanitize-uri: = encoded', U, "u == '=', ", ''],
  ['sanitize-uri: & encoded', U, "'&' <= u && u <= ';'", "'\\'' <= u && u <= ';'"],
  ['sanitize-uri: a pair encoded as the character after it', U, 'replace = string(utf16.DecodeRune(rune(code), rune(next)))', 'replace = string(utf16.DecodeRune(rune(code), rune(next)) + 1)'],
  ['sanitize-uri: a colon after a slash is still a protocol', U, '(slash > -1 && colon > slash) ||', '(slash > -1 && colon > slash && false) ||'],

  ['classify: null, not codes.eof', C, 'if code == symbol.Codes.Eof ||', 'if code.IsNull() ||'],
  ['classify: line endings and spaces left out', C, 'micromarkutilcharacter.MarkdownLineEndingOrSpace(code) ||', ''],
  ['classify: Unicode whitespace left out', C, 'micromarkutilcharacter.UnicodeWhitespace(code) {', 'false {'],
  ['classify: a literal 1, not constants.characterGroupWhitespace', C, 'return symbol.Constants.CharacterGroupWhitespace, true', 'return 1, true'],
  ['classify: a literal 2, not constants.characterGroupPunctuation', C, 'return symbol.Constants.CharacterGroupPunctuation, true', 'return 2, true'],
  ['classify: ASCII punctuation only', C, 'if micromarkutilcharacter.UnicodePunctuation(code) {', 'if micromarkutilcharacter.AsciiPunctuation(code) {'],
  ['classify: undefined as 0', C, 'return 0, false', 'return 0, true'],
];

const EQUIVALENT = [
  ['sanitize-uri: charCodeAt past the end is 0', U, 'return micromarkutiltypes.Num(math.NaN())', 'return micromarkutiltypes.Num(math.Abs(0))'],
  ['sanitize-uri: a lone surrogate gives U+FFFD', U, 'replace = symbol.Values.ReplacementCharacter', 'replace = "\\uFFFD"'],
  ['decode-numeric: fromCodePoint without the integer test', D, ' || code != math.Trunc(code) {', ' || math.Trunc(code) != math.Trunc(code) {'],
  ['decode-numeric: fromCodePoint without its upper bound', D, 'if !(code >= 0 && code <= 0x10FFFF) ||', 'if !(code >= 0) ||'],
  ['decode-string: an escape group never at 0', S, 'if m[2] >= 0 {', 'if m[2] > 0 {'],
  ['sanitize-uri: ~ encoded', U, "'a' <= u && u <= 'z', u == '~':", "'a' <= u && u <= 'z':"],
  ['sanitize-uri: one character after % kept', U, '\t\t\tskip = 2', '\t\t\tskip = 1'],
  ['sanitize-uri: ! encoded', U, "case u == '!', u == '#', u == '$',", "case u == '#', u == '$',"],
  ['sanitize-uri: _ encoded', U, "u == '_',", ''],
  ['sanitize-uri: DEL in the branch of the other characters', U, '} else if code < 128 {', '} else if code < 127 {'],
  ['sanitize-uri: U+0080 in the ASCII branch', U, '} else if code < 128 {', '} else if code <= 128 {'],
  ['sanitize-uri: the first unit of a pair not tested for being a high surrogate', U, 'if code < 56_320 && next > 56_319 && next < 57_344 {', 'if next > 56_319 && next < 57_344 {'],
  ['sanitize-uri: the second unit of a pair not tested for its upper bound', U, 'if code < 56_320 && next > 56_319 && next < 57_344 {', 'if code < 56_320 && next > 56_319 {'],
];

const only = process.argv[2] && new RegExp(process.argv[2]);
let failures = 0;
let caught = 0;
let ran = 0;
for (const [list, wantCaught] of [[M, true], [EQUIVALENT, false]]) {
  for (const [name, file, from, to] of list) {
    if (only && !only.test(name)) continue;
    ran++;
    const full = path.join(root, file);
    const src = fs.readFileSync(full, 'utf8').replace(/\r\n/g, '\n');
    const at = src.indexOf(from);
    let verdict;
    if (at < 0) {
      verdict = 'NOT APPLIED (text not found)';
    } else {
      fs.writeFileSync(full, src.slice(0, at) + to + src.slice(at + from.length));
      try {
        const t = tests(file);
        const r = spawnSync('go', ['test', t.pkg, '-run', t.run, '-count=1', '-timeout=300s'], { cwd: root, encoding: 'utf8' });
        const out = r.stdout + r.stderr;
        if (/\[build failed\]|\[setup failed\]/.test(out)) verdict = 'BUILD ERROR';
        else if (r.status === 0) verdict = 'survived';
        else verdict = 'caught';
      } finally {
        spawnSync('git', ['checkout', '--', file], { cwd: root });
      }
    }
    const good = wantCaught ? verdict === 'caught' : verdict === 'survived';
    if (good && wantCaught) caught++;
    if (!good) failures++;
    const label = wantCaught ? verdict : verdict === 'survived' ? 'survived (equivalent)' : verdict + ' (claimed equivalent!)';
    console.log(`${(good ? label : label.toUpperCase()).padEnd(36)} ${name}`);
  }
}
const after = spawnSync('git', ['status', '--porcelain'], { cwd: root, encoding: 'utf8' });
console.log('working tree after: ' + (after.stdout.trim() || 'clean'));
console.log(`${caught} of ${M.filter(m => !only || only.test(m[0])).length} mutations caught; ${failures} unexpected`);
process.exitCode = failures ? 1 : 0;
