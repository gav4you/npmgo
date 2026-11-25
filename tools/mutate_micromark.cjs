// Mutation check of the micromark-util parity tests: applies each deliberate change below to the Go ports (and to
// the jsnum helper they use), runs the tests of the package it targets, and restores the file with
// `git checkout -- <file>`. Every mutation should make a test fail ("caught").
//
// Run from the repository root, on a clean tree (it refuses otherwise, since it restores files from git):
//   node tools/mutate_micromark.cjs [pattern]
// With an argument, only the mutations whose description matches that regular expression run.
// It exits with status 1 when a mutation survives, does not apply or does not build.
//
// Left out because no input can tell them apart from the original (equivalent mutants): dropping the null check of
// regexCheck (null converts to U+0000, which no expression matches), moving its `> -1` bound by a little (a number
// between -2 and -1 converts to U+FFFF or U+FFFE, which no expression matches either) and truncating a code before
// an integer bound such as AsciiControl's `< 32` (trunc(x) < 32 exactly when x < 32).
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
// [description, file, text to replace (its first occurrence), replacement, package whose tests must fail, tests to run]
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
  ['character: U+FEFF is not whitespace', C + 'data.go', ', {0xfeff, 0xfeff},', ',', char],
  ['character: U+00A1-U+00A9 is not punctuation', C + 'data.go', '{0x00a1, 0x00a9}, ', '', char],
  ['character: a symbol is not punctuation (U+2190-U+21FF arrows)', C + 'data.go', '{0x2190, ', '{0x2191, ', char],
  ['jsnum: ToUint16 rounds instead of truncating', 'internal/jsnum/jsnum.go', 'm := math.Mod(math.Trunc(x), 1<<16) // exact', 'm := math.Mod(math.Round(x), 1<<16) // exact', char],
  ['jsnum: ToUint16 does not wrap negative numbers', 'internal/jsnum/jsnum.go', 'if m < 0 {\n\t\tm += 1 << 16\n\t}\n\treturn uint16(m)', 'if m < 0 {\n\t\tm = 0\n\t}\n\treturn uint16(m)', './internal/jsnum', 'TestToUint16'],
  ['jsnum: ToUint16 wraps at 2^15', 'internal/jsnum/jsnum.go', 'm := math.Mod(math.Trunc(x), 1<<16) // exact', 'm := math.Mod(math.Trunc(x), 1<<15) // exact', char],
  ['symbol: del is 126', S + 'tables.go', 'Del:                    micromarkutiltypes.Num(127),', 'Del:                    micromarkutiltypes.Num(126),', sym],
  ['symbol: eof is 0', S + 'tables.go', 'Eof:                    micromarkutiltypes.Null,', 'Eof:                    micromarkutiltypes.Num(0),', sym],
  ['symbol: a key renamed', S + 'tables.go', '`js:"lineEndingBlank"`', '`js:"lineEndingBlanks"`', sym],
  ['symbol: a constant becomes a string', S + 'tables.go', 'TabSize                              float64 `js:"tabSize"`', 'TabSize                              string `js:"tabSize"`', sym, 'TestParity', 'TabSize:                              4,', 'TabSize:                              "4",'],
  ['symbol: a value changed', S + 'tables.go', 'ReplacementCharacter: "�",', 'ReplacementCharacter: "?",', sym],
  ['symbol: two keys swapped', S + 'tables.go', '\tChunkText     string `js:"chunkText"`\n\tChunkString   string `js:"chunkString"`', '\tChunkString   string `js:"chunkString"`\n\tChunkText     string `js:"chunkText"`', sym],
  ['types: Null holds 1', T + 'types.go', 'var Null = Code{null: true}', 'var Null = Code{null: true, num: 1}', types, '.'],
  ['types: NaN becomes 0', T + 'types.go', 'func Num(x float64) Code { return Code{num: x} }', 'func Num(x float64) Code {\n\tif x != x {\n\t\tx = 0\n\t}\n\treturn Code{num: x}\n}', types, '.'],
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
