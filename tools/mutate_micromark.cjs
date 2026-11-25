// Mutation check of the micromark-util parity tests: applies each deliberate change below to the Go ports (and to
// the jsnum helper they use), runs the tests of the package it targets, and restores the file with
// `git checkout -- <file>`. Every mutation should make a test fail ("caught").
//
// Run from the repository root, on a clean tree (it refuses otherwise, since it restores files from git):
//   node tools/mutate_micromark.cjs [pattern]
// With an argument, only the mutations whose description matches that regular expression run.
// It exits with status 1 when a mutation survives, does not apply or does not build.
//
// Left out because no input can tell them apart from the original (equivalent mutants; each was applied once, and
// no test of the four packages failed):
//   - dropping the null check of regexCheck: null converts to U+0000, which no expression matches;
//   - moving its `> -1` bound to anything from `> -3` to `> 8`: the numbers that lets in or keeps out convert to
//     U+FFFE, U+FFFF or U+0000 to U+0008, which no expression matches (`> -4` lets in -3, which is U+FFFD and
//     punctuation, and `> 9` keeps out the tab).
// Three changes are equivalent only while the codes are the original's. They are in the list, because the cases
// that assign to the codes tell them apart: the null checks of MarkdownLineEnding and MarkdownLineEndingOrSpace
// (null < -2 and null < 0 are false) and truncating a code before AsciiControl's `< 32` (trunc(x) < 32 exactly when
// x < 32; with the bound assigned 0, -0.5 crosses it). Truncating before `< -2` and `< 0` needs no assignment: the
// special values -2.5 and -0.5 tell it apart.
// Left out because this machine cannot tell them apart (applied once too), although Go leaves the conversion of a
// float64 outside an integer type's range to the implementation: widening ToUint16's shortcut to any numbers
// between -2^31 and 2^31 (amd64 gives the wrapped code unit for those anyway; past 2^31 it gives 0, which the list
// has), and dropping ToUint16's check of NaN and the infinities (math.Mod then gives NaN, which amd64 converts to 0).
'use strict';
const fs = require('fs');
const path = require('path');
const { spawnSync } = require('child_process');

const root = process.cwd();
const status = spawnSync('git', ['status', '--porcelain'], { cwd: root, encoding: 'utf8' });
if (status.status !== 0) throw new Error('git status failed: ' + status.stderr);
if (status.stdout.trim() !== '') throw new Error('the working tree is not clean: commit or set aside your changes first');

const C = 'pkgs/micromark-util-character/', S = 'pkgs/micromark-util-symbol/', T = 'pkgs/micromark-util-types/';
const char = './' + C, sym = './' + S, types = './' + T;
// A second replacement for the mutations of character.go that call math.Trunc: the import.
const MATH = ['import (\n\t"sort"\n', 'import (\n\t"math"\n\t"sort"\n'];
// [description, file, text to replace (its first occurrence), replacement, package whose tests must fail, tests to run,
// and optionally a second text to replace with its replacement]
const M = [
  ['character: atext without the dot', C + 'character.go', "{'-', '9'}", "{'-', '-'}, {'/', '9'}", char],
  ['character: alpha without z', C + 'character.go', "{'a', 'z'}}", "{'a', 'y'}}", char],
  ['character: hex digits up to G', C + 'character.go', "{'A', 'F'}", "{'A', 'G'}", char],
  ['character: punctuation without the backtick', C + 'character.go', "{'[', '`'}", "{'[', '_'}", char],
  ['character: control includes space', C + 'character.go', 'code.Value() < symbol.Codes.Space.Value() ||', 'code.Value() <= symbol.Codes.Space.Value() ||', char],
  ['character: control without DEL', C + 'character.go', '|| code == symbol.Codes.Del)', '|| code == symbol.Codes.Tilde)', char],
  ['character: line endings include the tab', C + 'character.go', 'code.Value() < symbol.Codes.HorizontalTab.Value()', 'code.Value() <= symbol.Codes.HorizontalTab.Value()', char],
  ['character: line ending or space includes NUL', C + 'character.go', 'code.Value() < symbol.Codes.Nul.Value() ||', 'code.Value() <= symbol.Codes.Nul.Value() ||', char],
  ['character: markdown space without the virtual space', C + 'character.go', '\t\tcode == symbol.Codes.VirtualSpace ||\n', '', char],
  ['character: markdown space is null too', C + 'character.go', 'return code == symbol.Codes.HorizontalTab ||', 'return code.IsNull() || code == symbol.Codes.HorizontalTab ||', char],
  ['character: negative codes reach the expressions', C + 'character.go', '!code.IsNull() && code.Value() > -1 && test(', '!code.IsNull() && test(', char],
  ['character: the class search misses range ends', C + 'character.go', 'return class[i].hi >= u })', 'return class[i].hi > u })', char],
  ['character: control without its null check', C + 'character.go', 'return !code.IsNull() && (code.Value() < symbol.Codes.Space.Value() || code == symbol.Codes.Del)', 'return code.Value() < symbol.Codes.Space.Value() || code == symbol.Codes.Del', char],
  ['character: line endings without their null check', C + 'character.go', 'return !code.IsNull() && code.Value() < symbol.Codes.HorizontalTab.Value()', 'return code.Value() < symbol.Codes.HorizontalTab.Value()', char],
  ['character: line ending or space without its null check', C + 'character.go', 'return !code.IsNull() && (code.Value() < symbol.Codes.Nul.Value() || code == symbol.Codes.Space)', 'return code.Value() < symbol.Codes.Nul.Value() || code == symbol.Codes.Space', char],
  ['character: control truncates the code first', C + 'character.go', 'code.Value() < symbol.Codes.Space.Value() ||', 'math.Trunc(code.Value()) < symbol.Codes.Space.Value() ||', char, 'TestParity', ...MATH],
  ['character: line endings truncate the code first', C + 'character.go', 'code.Value() < symbol.Codes.HorizontalTab.Value()', 'math.Trunc(code.Value()) < symbol.Codes.HorizontalTab.Value()', char, 'TestParity', ...MATH],
  ['character: line ending or space truncates the code first', C + 'character.go', 'code.Value() < symbol.Codes.Nul.Value() ||', 'math.Trunc(code.Value()) < symbol.Codes.Nul.Value() ||', char, 'TestParity', ...MATH],
  ['character: control has the numbers inlined (the default build)', C + 'character.go', 'code.Value() < symbol.Codes.Space.Value() || code == symbol.Codes.Del)', 'code.Value() < 32 || code == micromarkutiltypes.Num(127))', char],
  ['character: line endings have the number inlined', C + 'character.go', 'code.Value() < symbol.Codes.HorizontalTab.Value()', 'code.Value() < -2', char],
  ['character: line ending or space has the numbers inlined', C + 'character.go', 'code.Value() < symbol.Codes.Nul.Value() || code == symbol.Codes.Space)', 'code.Value() < 0 || code == micromarkutiltypes.Num(32))', char],
  ['character: markdown space has the numbers inlined', C + 'character.go', 'return code == symbol.Codes.HorizontalTab ||\n\t\tcode == symbol.Codes.VirtualSpace ||\n\t\tcode == symbol.Codes.Space', 'return code == micromarkutiltypes.Num(-2) ||\n\t\tcode == micromarkutiltypes.Num(-1) ||\n\t\tcode == micromarkutiltypes.Num(32)', char],
  ['character: U+FEFF is not whitespace', C + 'data.go', ', {0xfeff, 0xfeff},', ',', char],
  ['character: U+00A1-U+00A9 is not punctuation', C + 'data.go', '{0x00a1, 0x00a9}, ', '', char],
  ['character: a symbol is not punctuation (U+2190-U+21FF arrows)', C + 'data.go', '{0x2190, ', '{0x2191, ', char],
  ['jsnum: ToUint16 rounds instead of truncating', 'internal/jsnum/jsnum.go', 'm := math.Mod(math.Trunc(x), 1<<16) // exact', 'm := math.Mod(math.Round(x), 1<<16) // exact', char],
  ['jsnum: ToUint16 does not wrap negative numbers', 'internal/jsnum/jsnum.go', 'if m < 0 {\n\t\tm += 1 << 16\n\t}\n\treturn uint16(m)', 'if m < 0 {\n\t\tm = 0\n\t}\n\treturn uint16(m)', './internal/jsnum', 'TestToUint16'],
  ['jsnum: ToUint16 wraps at 2^15', 'internal/jsnum/jsnum.go', 'm := math.Mod(math.Trunc(x), 1<<16) // exact', 'm := math.Mod(math.Trunc(x), 1<<15) // exact', char],
  ['jsnum: ToUint16 converts through int64', 'internal/jsnum/jsnum.go', 'm := math.Mod(math.Trunc(x), 1<<16) // exact', 'm := float64(int64(x) % (1 << 16)) // exact', char],
  ['jsnum: the shortcut of ToUint16 rounds', 'internal/jsnum/jsnum.go', 'return uint16(x) // within the range already', 'return uint16(x + 0.5) // within the range already', char],
  ['jsnum: the shortcut of ToUint16 takes numbers up to 2^33', 'internal/jsnum/jsnum.go', 'if x >= 0 && x < 1<<16 {', 'if x >= 0 && x < 1<<33 {', char],
  ['symbol: del is 126', S + 'tables.go', 'Del:                    micromarkutiltypes.Num(127),', 'Del:                    micromarkutiltypes.Num(126),', sym],
  ['symbol: eof is 0', S + 'tables.go', 'Eof:                    micromarkutiltypes.Null,', 'Eof:                    micromarkutiltypes.Num(0),', sym],
  ['symbol: a key renamed', S + 'tables.go', '`js:"lineEndingBlank"`', '`js:"lineEndingBlanks"`', sym],
  ['symbol: a constant becomes a string', S + 'tables.go', 'TabSize                              float64 `js:"tabSize"`', 'TabSize                              string `js:"tabSize"`', sym, 'TestParity', 'TabSize:                              4,', 'TabSize:                              "4",'],
  ['symbol: a value changed', S + 'tables.go', 'ReplacementCharacter: "�",', 'ReplacementCharacter: "?",', sym],
  ['symbol: two keys swapped', S + 'tables.go', '\tChunkText     string `js:"chunkText"`\n\tChunkString   string `js:"chunkString"`', '\tChunkString   string `js:"chunkString"`\n\tChunkText     string `js:"chunkText"`', sym],
  ['types: Null holds 1', T + 'types.go', 'var Null = Code{null: true}', 'var Null = Code{null: true, num: 1}', types, '.'],
  ['types: NaN becomes 0', T + 'types.go', 'func Num(x float64) Code { return Code{num: x} }', 'func Num(x float64) Code {\n\tif x != x {\n\t\tx = 0\n\t}\n\treturn Code{num: x}\n}', types, '.'],
  ['types: nothing is null', T + 'types.go', 'func (c Code) IsNull() bool { return c.null }', 'func (c Code) IsNull() bool { return false }', types, '.'],
];

const only = process.argv[2] && new RegExp(process.argv[2]);
let failures = 0;
let caught = 0;
let ran = 0;
for (const [name, file, from, to, pkg, run = 'TestParity', from2, to2] of M) {
  if (only && !only.test(name)) continue;
  ran++;
  const full = path.join(root, file);
  let src = fs.readFileSync(full, 'utf8').replace(/\r\n/g, '\n');
  let verdict;
  const apply = (s, a, b) => {
    const at = s.indexOf(a);
    return at < 0 ? null : s.slice(0, at) + b + s.slice(at + a.length);
  };
  let mutated = apply(src, from, to);
  if (mutated !== null && from2 !== undefined) mutated = apply(mutated, from2, to2);
  if (mutated === null) {
    verdict = 'NOT APPLIED (text not found)';
  } else {
    fs.writeFileSync(full, mutated);
    try {
      const r = spawnSync('go', ['test', pkg, '-run', run, '-count=1', '-timeout=120s'], { cwd: root, encoding: 'utf8' });
      const out = r.stdout + r.stderr;
      if (/\[build failed\]|\[setup failed\]/.test(out)) verdict = 'BUILD ERROR';
      else if (r.status === 0) verdict = 'SURVIVED';
      else verdict = 'caught';
    } finally {
      spawnSync('git', ['checkout', '--', file], { cwd: root });
    }
  }
  if (verdict === 'caught') caught++; else failures++;
  console.log(`${verdict.padEnd(30)} ${name}`);
}
const after = spawnSync('git', ['status', '--porcelain'], { cwd: root, encoding: 'utf8' });
console.log('working tree after: ' + (after.stdout.trim() || 'clean'));
console.log(`${caught} of ${ran} mutations caught`);
process.exitCode = failures ? 1 : 0;
