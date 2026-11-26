// Mutation check of the parity and API tests of micromark-util-chunked, -resolve-all, -combine-extensions and
// micromark-util-subtokenize's SpliceBuffer: applies each deliberate change below, runs the tests of the package
// changed, and restores the file with `git checkout -- <file>`. Every mutation should make a test fail ("caught").
//
// Run from the repository root, on a clean tree (it refuses otherwise, since it restores files from git):
//   node tools/mutate_micromark_lists.cjs [pattern]
// With an argument, only the mutations whose description matches that regular expression run.
// It exits with status 1 when a mutation survives, does not apply or does not build.
//
// The changes in EQUIVALENT cannot be told from the original by any input, and the tool applies them too and requires
// that each survives (so that the claim is checked, not only made):
//   - chunked: the items not copied before an insertion at once (the original's Array.from(items)). Go's
//     slices.Replace, which splice inserts with, copies the inserted elements correctly when they overlap the slice
//     (it is written for that), so the list itself as its items gives the same list;
//   - chunked: slice without the clamp of its end to its start. Splice slices from a chunk's start up to one size
//     further, with a positive size (or NaN, read as 0 for both), so the end is never before the start;
//   - chunked: the negative branch of index. Splice clamps start to 0 through the length before it splices, and its
//     slices start at 0 or after, so index never gets a negative number;
//   - splice-buffer: setCursor without its early return. In each of its three cases the moves that follow move
//     nothing (an empty part of Left or Right, pushed onto the other).
'use strict';
const fs = require('fs');
const path = require('path');
const { spawnSync } = require('child_process');

const root = process.cwd();
const status = spawnSync('git', ['status', '--porcelain'], { cwd: root, encoding: 'utf8' });
if (status.status !== 0) throw new Error('git status failed: ' + status.stderr);
if (status.stdout.trim() !== '') throw new Error('the working tree is not clean: commit or set aside your changes first');

const K = 'pkgs/micromark-util-chunked/chunked.go';
const B = 'pkgs/micromark-util-subtokenize/splicebuffer.go';
const A = 'pkgs/micromark-util-resolve-all/resolveall.go';
const X = 'pkgs/micromark-util-combine-extensions/combineextensions.go';
const tests = file => ({ pkg: './' + path.posix.dirname(file) + '/', run: '.' });

// [description, file, text to replace (its first occurrence), replacement]
const M = [
  ['chunked: a negative start counted from the start', K, '\t\t\ts = end + s', '\t\t\ts = -s'],
  ['chunked: a start past the end one short of it', K, '\t} else if s > end {\n\t\ts = end\n', '\t} else if s > end {\n\t\ts = end - 1\n'],
  ['chunked: a literal 10000, not constants.v8MaxSafeChunkSize', K, 'size := symbol.Constants.V8MaxSafeChunkSize', 'size := 10000.0\n\t_ = symbol.Constants.V8MaxSafeChunkSize'],
  ['chunked: a list of the chunk size inserted at once', K, 'if float64(len(*items)) < size {', 'if float64(len(*items)) <= size {'],
  ['chunked: the removed items kept when chunked', K, '\t\tif r != 0 {\n', '\t\tif r != 0 && false {\n'],
  ['chunked: the chunks overlap', K, '\t\t\tchunkStart += size', '\t\t\tchunkStart += size - 1'],
  ['chunked: every chunk inserted at the start', K, '\t\t\ts += size', '\t\t\ts += 0'],
  ['chunked: push onto an empty list splices', K, 'if len(*list) > 0 {', 'if len(*list) >= 0 {'],
  ['chunked: push returns items', K, '\t\treturn list\n', '\t\treturn items\n'],
  ['chunked: deleteCount not clamped to the end', K, 'float64(n-from)))', 'float64(n)))'],

  ['splice-buffer: get at the length allowed', B, 'if i < 0 || i >= size {', 'if i < 0 || i > size {'],
  ['splice-buffer: get in Right reads Left', B, 'return b.Right[len(b.Right)-index+len(b.Left)-1]', 'return b.Left[0]'],
  ['splice-buffer: another message', B, 'panic(&RangeError{Message: "Cannot access index `"', 'panic(&RangeError{Message: "Cannot access index "'],
  ['splice-buffer: slice up to the end of Left reads Right too', B, 'if stop < left {', 'if stop < left-1 {'],
  ['splice-buffer: slice of Right one short', B, 'out := slice(b.Right, right-stop+left, right-s+left)', 'out := slice(b.Right, right-stop+left, right-s+left-1)'],
  ['splice-buffer: the tail of a slice not reversed', B, '\tslices.Reverse(tail)\n', ''],
  ['splice-buffer: splice removes one more', B, 'float64(len(b.Right))-count, math.Inf(1))', 'float64(len(b.Right))-count-1, math.Inf(1))'],
  ['splice-buffer: the removed items not reversed', B, '\tslices.Reverse(removed)\n\treturn removed', '\treturn removed'],
  ['splice-buffer: splice at the next index', B, 'b.setCursor(math.Trunc(number(start)))', 'b.setCursor(math.Trunc(number(start)) + 1)'],
  ['splice-buffer: the items not inserted', B, 'if items != nil {', 'if items == nil {'],
  ['splice-buffer: shift from the end', B, 'return pop(&b.Right)', 'return pop(&b.Left)'],
  ['splice-buffer: pop from the start', B, '\treturn pop(&b.Left)', '\treturn pop(&b.Right)'],
  ['splice-buffer: unshiftMany does not reverse', B, '\tslices.Reverse(items)\n', ''],
  ['splice-buffer: a cursor before the end moves one more', B, 'removed := splice(&b.Left, n, math.Inf(1))', 'removed := splice(&b.Left, n-1, math.Inf(1))'],
  ['splice-buffer: a cursor after moves one fewer', B, 'removed := splice(&b.Right, left+right-n, math.Inf(1))', 'removed := splice(&b.Right, left+right-n+1, math.Inf(1))'],
  ['splice-buffer: a literal 10000, not constants.v8MaxSafeChunkSize', B, 'size := symbol.Constants.V8MaxSafeChunkSize', 'size := 10000.0\n\t_ = symbol.Constants.V8MaxSafeChunkSize'],
  ['splice-buffer: chunks skip an item', B, 'chunkStart += size', 'chunkStart += size + 1'],
  ['splice-buffer: the initial items not copied', B, 'b.Left = slices.Clone(initial)', 'b.Left = initial'],
  ['splice-buffer: Infinity misspelt', B, 'return "Infinity"', 'return "inf"'],
  ['splice-buffer: a negative index counted from past the end', B, 'return int(math.Max(float64(n)+x, 0))', 'return int(math.Max(float64(n)+x+1, 0))'],
  ['splice-buffer: pop does not remove', B, '*list = (*list)[:n-1]', '*list = (*list)[:n]'],

  ['resolve-all: no resolver skipped', A, 'if resolve != nil && !includes(called, resolve) {', 'if resolve != nil {'],
  ['resolve-all: called not remembered', A, '\t\t\tcalled = append(called, resolve)\n', ''],
  ['resolve-all: the returned events dropped', A, 'events = resolve(events, context)', 'resolve(events, context)'],
  ['resolve-all: no two resolvers the same', A, 'if js.Same(c, resolve) {', 'if false && js.Same(c, resolve) {'],
  ['resolve-all: another message', A, "(reading 'resolveAll')", '(reading resolveAll)'],
  ['resolve-all: a nil construct skipped', A, 'if constructs[index] == nil {', 'if constructs[index] == nil {\n\t\t\tcontinue\n\t\t}\n\t\tif false {'],

  ['combine: any add but before is after', X, 'if add(list[index]) == "after" {', 'if add(list[index]) != "before" {'],
  ['combine: the items before appended', X, 'micromarkutilchunked.Splice(existing.Ref(), 0, 0, &before)', 'micromarkutilchunked.Splice(existing.Ref(), existing.Len(), 0, &before)'],
  ['combine: every extension starts a code over', X, 'if !left.Has(code) {', 'if true {'],
  ['combine: a __proto__ code an own key', X, 'left.Put(code, existing)', 'left.Set(code, existing)'],
  ['combine: a __proto__ hook an own key', X, 'all.Put(hook, left)', 'all.Set(hook, left)'],
  ['combine: a __proto__ token type an own key', X, 'left.Put(typ, get(right, typ))', 'left.Set(typ, get(right, typ))'],
  ['combine: the Code 0 truthy', X, 'return !c.IsNull() && c.Value() != 0 && !math.IsNaN(c.Value())', 'return !c.IsNull() && !math.IsNaN(c.Value())'],
  ['combine: falsy values listed', X, 'case truthy(value):', 'case value != nil:'],
  ['combine: a construct\'s add ignored', X, 'return x.Add', 'return ""'],
  ['combine: an object\'s add ignored', X, 's, _ := x.Get("add").(string)', 's, _ := x.Get("ad").(string)'],
  ['combine: array keys from 1', X, 'keys[i] = strconv.Itoa(i)', 'keys[i] = strconv.Itoa(i + 1)'],
  ['combine: HTML records not read', X, 'for _, typ := range forIn(right) {', 'for _, typ := range forIn(nil) {'],
  ['combine: record values not read', X, 'return o.Get(key)', 'return o.Get(key + "\x00")'],
];

const EQUIVALENT = [
  ['chunked: the items not copied', K, 'parameters := slices.Clone(*items) // Array.from(items)', 'parameters := *items // Array.from(items)'],
  ['chunked: slice without its end clamp', K, '\tif to < from {\n\t\tto = from', '\tif false {\n\t\tto = from'],
  ['chunked: the negative branch of index', K, 'return int(math.Max(float64(n)+x, 0))', 'return int(math.Max(float64(n)-x, 0))'],
  ['splice-buffer: setCursor without its early return', B, 'if n == left || (n > left && right == 0) || (n < 0 && left == 0) {', 'if false {'],
];

const only = process.argv[2] && new RegExp(process.argv[2]);
let failures = 0;
let caught = 0;
for (const [list, wantCaught] of [[M, true], [EQUIVALENT, false]]) {
  for (const [name, file, from, to] of list) {
    if (only && !only.test(name)) continue;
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
