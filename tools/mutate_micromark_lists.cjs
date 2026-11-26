// Mutation check of the parity and API tests of micromark-util-chunked, -resolve-all, -combine-extensions and
// micromark-util-subtokenize's SpliceBuffer, and of jsvalue's Array.Ref, added for them: applies each deliberate
// change below, runs the tests of the package changed, and restores the file with `git checkout -- <file>`. Every
// mutation should make a test fail ("caught").
//
// Run from the repository root, on a clean tree (it refuses otherwise, since it restores files from git):
//   node tools/mutate_micromark_lists.cjs [pattern]
// With an argument, only the mutations whose description matches that regular expression run.
// It exits with status 1 when a mutation survives, does not apply or does not build.
//
// The changes in EQUIVALENT cannot be told from the original by any input of the Go API, and the tool applies them too
// and requires that each survives (so that the claim is checked, not only made). Each was also run against the whole
// of the review's differential run of the originals (see PROGRESS.md), with no difference:
//   - chunked: the items not copied before an insertion at once (the original's Array.from(items)), and a chunk that
//     is a view of the items, not a copy (the original's items.slice). Go's slices.Replace, which splice inserts with,
//     copies the inserted elements correctly when they overlap the slice (it is written for that), so the list itself
//     as its items gives the same list;
//   - chunked: math.MaxInt and math.MinInt read as the numbers they are, not as the infinities. Splice clamps start
//     and remove to the list before it uses them, and 2^63 is clamped as Infinity is (SpliceBuffer's Get prints its
//     index, and there the same change is a mutation);
//   - chunked: a negative remove not made 0 (the original's `remove > 0 ? remove : 0`). splice takes a negative count
//     as 0 itself, as Array.prototype.splice does; the original's line matters for NaN, which an int never is;
//   - chunked and splice-buffer: index without Trunc, and chunked's splice without Trunc of its count and without its
//     NaN test. The indices and counts are ints, and the count is never NaN. A fraction comes only from a fractional
//     chunk size: not negative, when the conversion to int truncates as Trunc does, or negative, with a negative size,
//     when the call never returns;
//   - chunked: the chunk size read again at each use, as the original reads constants.v8MaxSafeChunkSize. Nothing can
//     assign to it during a call;
//   - splice-buffer: setCursor without its early return. In each of its three cases the moves that follow move
//     nothing (an empty part of Left or Right, pushed onto the other);
//   - splice-buffer: Slice without an end stopping at the length, not at Infinity; Slice ending exactly at the cursor
//     taking the first branch (`stop <= left`), and Slice starting exactly at it the second (`s >= left`). In each
//     case the two ways give the same items;
//   - splice-buffer: Splice without Trunc of start (an int), and with math.MaxInt as a count read as 2^63 (the count
//     is taken from a length and the result clamped, as with Infinity);
//   - splice-buffer: a push of exactly the chunk size made at once: one push, or one chunk of the whole array;
//   - combine-extensions: a hook's value not tested for truth before the for-in over it, in both functions. A for-in
//     over a value that is not true lists nothing.
//
// Two changes that this list held are mutations now: chunked's slice without the clamp of its end to its start, and
// the negative branch of its index. With a positive chunk size nothing can tell them from the original. With a chunk
// size of -1 and two items to insert, Splice goes on for ever, as the original does, and each change panics instead,
// which TestNeverReturns sees.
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
const J = 'internal/jsvalue/array.go';
const tests = file => ({ pkg: './' + path.posix.dirname(file) + '/', run: '.' });

// [description, file, text to replace (its first occurrence), replacement]
const M = [
  ['chunked: a negative start counted from the start', K, '\t\t\ts = end + s', '\t\t\ts = -s'],
  ['chunked: a start past the end one short of it', K, '\t} else if s > end {\n\t\ts = end\n', '\t} else if s > end {\n\t\ts = end - 1\n'],
  ['chunked: a literal 10000, not constants.v8MaxSafeChunkSize', K, 'size := symbol.Constants.V8MaxSafeChunkSize', 'size := 10000.0\n\t_ = symbol.Constants.V8MaxSafeChunkSize'],
  ['chunked: a chunk size of 0 or below taken as 1', K, 'size := symbol.Constants.V8MaxSafeChunkSize\n', 'size := symbol.Constants.V8MaxSafeChunkSize\n\tif size <= 0 {\n\t\tsize = 1\n\t}\n'],
  ['chunked: a list of the chunk size inserted at once', K, 'if float64(len(*items)) < size {', 'if float64(len(*items)) <= size {'],
  ['chunked: at once, nothing removed', K, '\t\tsplice(list, s, r, parameters)\n\t} else {', '\t\tsplice(list, s, 0, parameters)\n\t} else {'],
  ['chunked: the removed items kept when chunked', K, '\t\tif r != 0 {\n', '\t\tif r != 0 && false {\n'],
  ['chunked: the items copied before a chunked insertion', K, '\t\t// Delete `remove` items starting from `start`\n', '\t\tcopied := slices.Clone(*items)\n\t\titems = &copied\n\t\t// Delete `remove` items starting from `start`\n'],
  ['chunked: one more round after the last chunk', K, '\t\tfor chunkStart < float64(len(*items)) {', '\t\tfor chunkStart <= float64(len(*items)) {'],
  ['chunked: the chunks overlap', K, '\t\t\tchunkStart += size', '\t\t\tchunkStart += size - 1'],
  ['chunked: every chunk inserted at the start', K, '\t\t\ts += size', '\t\t\ts += 0'],
  ['chunked: push onto an empty list splices', K, 'if len(*list) > 0 {', 'if len(*list) >= 0 {'],
  ['chunked: push splices at the start', K, '\t\tSplice(list, len(*list), 0, items)', '\t\tSplice(list, 0, 0, items)'],
  ['chunked: push returns items', K, '\t\treturn list\n', '\t\treturn items\n'],
  ['chunked: index reads NaN as the length', K, '\tif math.IsNaN(x) {\n\t\treturn 0\n\t}', '\tif math.IsNaN(x) {\n\t\treturn n\n\t}'],
  ['chunked: the negative branch of index', K, 'return int(math.Max(float64(n)+x, 0))', 'return int(math.Max(float64(n)-x, 0))'],
  ['chunked: deleteCount not clamped to the end', K, 'float64(n-from)))', 'float64(n)))'],
  ['chunked: slice without its end clamp', K, '\tif to < from {\n\t\tto = from', '\tif false {\n\t\tto = from'],

  ['splice-buffer: get at the length allowed', B, 'if i < 0 || i >= size {', 'if i < 0 || i > size {'],
  ['splice-buffer: get without its lower bound', B, 'if i < 0 || i >= size {', 'if i >= size {'],
  ['splice-buffer: get in Right reads Left', B, 'return b.Right[len(b.Right)-index+len(b.Left)-1]', 'return b.Left[0]'],
  ['splice-buffer: another message', B, 'panic(&RangeError{Message: "Cannot access index `"', 'panic(&RangeError{Message: "Cannot access index "'],
  ['splice-buffer: the size in the message is Left\'s', B, 'strconv.Itoa(len(b.Left)+len(b.Right)) + "`"})', 'strconv.Itoa(len(b.Left)) + "`"})'],
  ['splice-buffer: Len is Left\'s', B, 'func (b *SpliceBuffer[T]) Len() int { return len(b.Left) + len(b.Right) }', 'func (b *SpliceBuffer[T]) Len() int { return len(b.Left) }'],
  ['splice-buffer: shift does not move the cursor', B, '\tb.SetCursor(0)\n\treturn pop(&b.Right)', '\treturn pop(&b.Right)'],
  ['splice-buffer: shift from the end', B, 'return pop(&b.Right)', 'return pop(&b.Left)'],
  ['splice-buffer: slice up to the end of Left reads Right too', B, 'if stop < left {', 'if stop < left-1 {'],
  ['splice-buffer: slice of Left is a view', B, '\tif stop < left {\n\t\treturn slice(b.Left, s, stop)', '\tif stop < left {\n\t\tfrom, to := index(s, len(b.Left)), index(stop, len(b.Left))\n\t\tif to < from {\n\t\t\tto = from\n\t\t}\n\t\treturn b.Left[from:to]'],
  ['splice-buffer: slice of Right one short', B, 'out := slice(b.Right, right-stop+left, right-s+left)', 'out := slice(b.Right, right-stop+left, right-s+left-1)'],
  ['splice-buffer: the tail of a slice not reversed', B, '\tslices.Reverse(tail)\n', ''],
  ['splice-buffer: slice across the cursor appends to a view of Left', B, '\treturn append(slice(b.Left, s, math.Inf(1)), tail...)', '\treturn append(b.Left[index(s, len(b.Left)):], tail...)'],
  ['splice-buffer: splice removes one more', B, 'float64(len(b.Right))-count, math.Inf(1))', 'float64(len(b.Right))-count-1, math.Inf(1))'],
  ['splice-buffer: the removed items not reversed', B, '\tslices.Reverse(removed)\n\treturn removed', '\treturn removed'],
  ['splice-buffer: the removed items are a view of Right', B, '\tremoved := slices.Clone((*list)[from:])\n', '\tremoved := (*list)[from:]\n'],
  ['splice-buffer: splice at the next index', B, 'b.setCursor(math.Trunc(number(start)))', 'b.setCursor(math.Trunc(number(start)) + 1)'],
  ['splice-buffer: the items not inserted', B, 'if items != nil {', 'if items == nil {'],
  ['splice-buffer: pop does not move the cursor', B, '\tb.setCursor(math.Inf(1))\n\treturn pop(&b.Left)', '\treturn pop(&b.Left)'],
  ['splice-buffer: pop from the start', B, '\treturn pop(&b.Left)', '\treturn pop(&b.Right)'],
  ['splice-buffer: push does not move the cursor', B, '\tb.setCursor(math.Inf(1))\n\tb.Left = append(b.Left, item)', '\tb.Left = append(b.Left, item)'],
  ['splice-buffer: pushMany does not move the cursor', B, '\tb.setCursor(math.Inf(1))\n\tchunkedPush(&b.Left, items)', '\tchunkedPush(&b.Left, items)'],
  ['splice-buffer: unshift does not move the cursor', B, '\tb.setCursor(0)\n\tb.Right = append(b.Right, item)', '\tb.Right = append(b.Right, item)'],
  ['splice-buffer: unshiftMany does not move the cursor', B, '\tb.setCursor(0)\n\tslices.Reverse(items)', '\tslices.Reverse(items)'],
  ['splice-buffer: unshiftMany does not reverse', B, '\tslices.Reverse(items)\n', ''],
  ['splice-buffer: a cursor before the end moves one more', B, 'removed := splice(&b.Left, n, math.Inf(1))', 'removed := splice(&b.Left, n-1, math.Inf(1))'],
  ['splice-buffer: a cursor after moves one fewer', B, 'removed := splice(&b.Right, left+right-n, math.Inf(1))', 'removed := splice(&b.Right, left+right-n+1, math.Inf(1))'],
  ['splice-buffer: a literal 10000, not constants.v8MaxSafeChunkSize', B, 'size := symbol.Constants.V8MaxSafeChunkSize', 'size := 10000.0\n\t_ = symbol.Constants.V8MaxSafeChunkSize'],
  ['splice-buffer: a chunk size of 0 or below taken as 1', B, 'size := symbol.Constants.V8MaxSafeChunkSize\n', 'size := symbol.Constants.V8MaxSafeChunkSize\n\tif size <= 0 {\n\t\tsize = 1\n\t}\n'],
  ['splice-buffer: every push at once', B, '\tif float64(len(right)) < size {', '\tif true {'],
  ['splice-buffer: one more round after the last chunk', B, '\t\tfor chunkStart < float64(len(right)) {', '\t\tfor chunkStart <= float64(len(right)) {'],
  ['splice-buffer: chunks skip an item', B, 'chunkStart += size', 'chunkStart += size + 1'],
  ['splice-buffer: the initial items not copied', B, 'b.Left = slices.Clone(initial)', 'b.Left = initial'],
  ['splice-buffer: math.MaxInt is not Infinity', B, '\tcase math.MaxInt:\n\t\treturn math.Inf(1)\n', ''],
  ['splice-buffer: math.MinInt is not -Infinity', B, '\tcase math.MinInt:\n\t\treturn math.Inf(-1)\n', ''],
  ['splice-buffer: Infinity misspelt', B, 'return "Infinity"', 'return "inf"'],
  ['splice-buffer: index reads NaN as the length', B, '\tif math.IsNaN(x) {\n\t\treturn 0\n\t}', '\tif math.IsNaN(x) {\n\t\treturn n\n\t}'],
  ['splice-buffer: a negative index counted from past the end', B, 'return int(math.Max(float64(n)+x, 0))', 'return int(math.Max(float64(n)+x+1, 0))'],
  ['splice-buffer: slice without its end clamp', B, '\tif to < from {\n\t\tto = from\n\t}\n\treturn slices.Clone(list[from:to])', '\tif false {\n\t\tto = from\n\t}\n\treturn slices.Clone(list[from:to])'],
  ['splice-buffer: a chunk is a view', B, '\treturn slices.Clone(list[from:to])', '\treturn list[from:to]'],
  ['splice-buffer: pop does not remove', B, '*list = (*list)[:n-1]', '*list = (*list)[:n]'],

  ['resolve-all: starts at the second construct', A, '\tindex := -1\n', '\tindex := 0\n'],
  ['resolve-all: no resolver skipped', A, 'if resolve != nil && !includes(called, resolve) {', 'if resolve != nil {'],
  ['resolve-all: a nil resolver called', A, 'if resolve != nil && !includes(called, resolve) {', 'if !includes(called, resolve) {'],
  ['resolve-all: called not remembered', A, '\t\t\tcalled = append(called, resolve)\n', ''],
  ['resolve-all: the returned events dropped', A, 'events = resolve(events, context)', 'resolve(events, context)'],
  ['resolve-all: the context not passed', A, 'events = resolve(events, context)', 'events = resolve(events, nil)'],
  ['resolve-all: no two resolvers the same', A, 'if js.Same(c, resolve) {', 'if false && js.Same(c, resolve) {'],
  ['resolve-all: another message', A, "(reading 'resolveAll')", '(reading resolveAll)'],
  ['resolve-all: a nil construct skipped', A, 'if constructs[index] == nil {', 'if constructs[index] == nil {\n\t\t\tcontinue\n\t\t}\n\t\tif false {'],

  ['combine: any add but before is after', X, 'if add(list[index]) == "after" {', 'if add(list[index]) != "before" {'],
  ['combine: the items before appended', X, 'micromarkutilchunked.Splice(existing.Ref(), 0, 0, &before)', 'micromarkutilchunked.Splice(existing.Ref(), existing.Len(), 0, &before)'],
  ['combine: every extension starts a code over', X, 'if !left.Has(code) {', 'if true {'],
  ['combine: every syntax extension starts a hook over', X, '\tif all.Has(hook) {\n\t\treturn all.Get(hook).(*Object)\n\t}', '\tif false {\n\t\treturn all.Get(hook).(*Object)\n\t}'],
  ['combine: every HTML extension starts a hook over', X, '\t\tif all.Has(hook) {\n\t\t\tleft = all.Get(hook).(*Object)\n\t\t} else {', '\t\tif false {\n\t\t\tleft = all.Get(hook).(*Object)\n\t\t} else {'],
  ['combine: a __proto__ code an own key', X, 'left.Put(code, existing)', 'left.Set(code, existing)'],
  ['combine: a __proto__ hook an own key', X, 'all.Put(hook, left)', 'all.Set(hook, left)'],
  ['combine: a __proto__ token type an own key', X, 'protos.assign(left, typ, get(right, typ))', 'left.Set(typ, get(right, typ))'],
  ['combine: an array of constructs is one construct', X, '\t\t\t\tcase jsvalue.IsArray(value):\n\t\t\t\t\tlist = jsvalue.Items(value)\n', ''],
  ['combine: the Code 0 truthy', X, 'return !c.IsNull() && c.Value() != 0 && !math.IsNaN(c.Value())', 'return !c.IsNull() && !math.IsNaN(c.Value())'],
  ['combine: a NaN code truthy', X, 'return !c.IsNull() && c.Value() != 0 && !math.IsNaN(c.Value())', 'return !c.IsNull() && c.Value() != 0 && !math.IsNaN(0)'],
  ['combine: a null code truthy', X, 'return !c.IsNull() && c.Value() != 0 && !math.IsNaN(c.Value())', 'return c.IsNull() || c.Value() != 0 && !math.IsNaN(c.Value())'],
  ['combine: falsy values listed', X, 'case truthy(value):', 'case value != nil:'],
  ['combine: a construct\'s add ignored', X, 'return x.Add', 'return ""'],
  ['combine: a nil construct element is not null', X, '\tcase *micromarkutiltypes.Construct:\n\t\tif x != nil {\n\t\t\treturn x.Add\n\t\t}', '\tcase *micromarkutiltypes.Construct:\n\t\tif x != nil {\n\t\t\treturn x.Add\n\t\t}\n\t\treturn ""'],
  ['combine: an object\'s add ignored', X, 's, _ := x.Get("add").(string)', 's, _ := x.Get("ad").(string)'],
  ['combine: a null code element has no add', X, '\t\tif !x.IsNull() {\n\t\t\treturn ""\n\t\t}\n\t\tv = nil', '\t\treturn ""'],
  ['combine: the messages for null and undefined swapped', X, 'case jsvalue.IsUndefined(v):\n\t\tpanic(&TypeError{Message: "Cannot read properties of undefined (reading \'add\')"})\n\tcase jsvalue.IsNull(v):\n\t\tpanic(&TypeError{Message: "Cannot read properties of null (reading \'add\')"})', 'case jsvalue.IsUndefined(v):\n\t\tpanic(&TypeError{Message: "Cannot read properties of null (reading \'add\')"})\n\tcase jsvalue.IsNull(v):\n\t\tpanic(&TypeError{Message: "Cannot read properties of undefined (reading \'add\')"})'],
  ['combine: a function is unsupported', X, 'func isFunction(v any) bool { return reflect.ValueOf(v).Kind() == reflect.Func }', 'func isFunction(v any) bool { return false }'],
  ['combine: a number element is unsupported', X, '\treturn jsvalue.IsNumber(v) || jsvalue.TypeOf(v) == "bigint"', '\treturn jsvalue.TypeOf(v) == "bigint"'],
  ['combine: a string element is unsupported', X, '\tcase bool, string, jsvalue.Symbol:\n\t\treturn true', '\tcase bool, jsvalue.Symbol:\n\t\treturn true'],
  ['combine: an array element is unsupported', X, '\tcase jsvalue.IsArray(v) || keyless(v):\n\t\treturn ""', '\tcase keyless(v):\n\t\treturn ""'],
  ['combine: a struct element has no add', X, '\tcase jsvalue.IsArray(v) || keyless(v):\n\t\treturn ""\n\t}\n\tpanic(unsupported(v))', '\t}\n\treturn ""'],
  ['combine: a non-empty string as a hook\'s value has no keys', X, '\t\tif x != "" {\n\t\t\tpanic(unsupported(v)) // for-in would list the indices of its UTF-16 code units\n\t\t}\n', ''],
  ['combine: a struct as a hook\'s value has no keys', X, '\tif jsvalue.IsNullish(v) || keyless(v) {\n\t\treturn nil\n\t}\n\tpanic(unsupported(v))', '\treturn nil'],
  ['combine: the Unsupported names no type', X, 'func unsupported(v any) *Unsupported { return &Unsupported{Type: reflect.TypeOf(v).String()} }', 'func unsupported(v any) *Unsupported { return &Unsupported{} }'],
  ['combine: array keys from 1', X, 'keys[i] = strconv.Itoa(i)', 'keys[i] = strconv.Itoa(i + 1)'],
  ['combine: HTML records not read', X, 'for _, typ := range forIn(right) {', 'for _, typ := range forIn(nil) {'],
  ['combine: record values not read', X, 'return o.Get(key)', 'return o.Get(key + "?")'],
  ['combine: a hook assigned without the prototypes', X, '\t\t\tprotos.assign(all, hook, left)', '\t\t\tall.Put(hook, left)'],
  ['combine: a token type assigned without the prototypes', X, 'protos.assign(left, typ, get(right, typ))', 'left.Put(typ, get(right, typ))'],
  ['combine: an own property looked for along the prototypes too', X, '\tif o.Has(key) {\n\t\to.Set(key, value)\n\t\treturn\n\t}\n\tfor proto, changed := p[o]; changed; {', '\tfor proto, changed := p[o]; changed; {'],
  ['combine: null as a prototype leaves Object.prototype in reach', X, '\t\tcase nullPrototype:\n\t\t\to.Set(key, value)\n\t\t\treturn\n', '\t\tcase nullPrototype:\n\t\t\tchanged = false\n'],
  ['combine: a property of a prototype not seen', X, '\t\t\tif x.Has(key) {\n\t\t\t\to.Set(key, value)\n\t\t\t\treturn\n\t\t\t}\n', ''],
  ['combine: the prototype of a prototype not followed', X, '\t\t\tproto, changed = p[x]', '\t\t\tchanged = false'],
  ['combine: a function as a prototype lets name and length be set', X, '\t\t\t\tcase "name", "length":\n\t\t\t\t\tpanic(&TypeError{Message: "Cannot assign to read only property \'" + key + "\' of object \'[object Object]\'"})\n', ''],
  ['combine: a function as a prototype lets caller and arguments be set', X, '\t\t\t\tcase "caller", "arguments":\n\t\t\t\t\tpanic(&TypeError{Message: "\'caller\', \'callee\', and \'arguments\' properties may not be accessed on " +\n\t\t\t\t\t\t"strict mode functions or the arguments objects for calls to them"})\n', ''],
  ['combine: another message for a read-only property', X, '"Cannot assign to read only property \'"', '"Cannot assign to read-only property \'"'],
  ['combine: another message for caller and arguments', X, '"strict mode functions or the arguments objects for calls to them"', '"strict mode functions"'],
  ['combine: a null Code as a prototype is a number', X, '\t\tif !c.IsNull() {\n\t\t\treturn // a number\n\t\t}\n\t\tvalue = nil\n', '\t\t_ = c\n\t\treturn\n'],
  ['combine: a number Code as a prototype is null', X, '\t\tif !c.IsNull() {\n\t\t\treturn // a number\n\t\t}\n', '\t\t_ = c\n'],
  ['combine: undefined as a prototype is null', X, '\tcase jsvalue.IsNull(value):\n\t\tp[o] = nullPrototype{}', '\tcase jsvalue.IsNull(value) || jsvalue.IsUndefined(value):\n\t\tp[o] = nullPrototype{}'],
  ['combine: a primitive as a prototype puts Object.prototype back', X, '\tcase jsvalue.IsUndefined(value) || primitive(value):\n', '\tcase jsvalue.IsUndefined(value) || primitive(value):\n\t\tdelete(p, o)\n'],
  ['combine: a prototype set once only', X, '\tcase object || jsvalue.IsArray(value) || isFunction(value):\n\t\tp[o] = value', '\tcase object || jsvalue.IsArray(value) || isFunction(value):\n\t\tif _, set := p[o]; !set {\n\t\t\tp[o] = value\n\t\t}'],
  ['combine: an array as a prototype ends the chain', X, '\tcase object || jsvalue.IsArray(value) || isFunction(value):\n\t\tp[o] = value', '\tcase jsvalue.IsArray(value):\n\t\tp[o] = nullPrototype{}\n\tcase object || isFunction(value):\n\t\tp[o] = value'],
  ['combine: a value that cannot be followed as a prototype ignored', X, '\tdefault:\n\t\tpanic(unsupported(value))\n\t}\n}', '\tdefault:\n\t}\n}'],

  ['jsvalue: Ref gives a pointer to a copy of the slice', J, 'func (a *Array) Ref() *[]any { return &a.items }', 'func (a *Array) Ref() *[]any {\n\titems := a.items\n\treturn &items\n}'],
];

const EQUIVALENT = [
  ['chunked: the items not copied', K, 'parameters := slices.Clone(*items) // Array.from(items)', 'parameters := *items // Array.from(items)'],
  ['chunked: a chunk is a view of the items', K, '\treturn slices.Clone(items[from:to])', '\treturn items[from:to]'],
  ['chunked: math.MaxInt is not Infinity', K, '\tcase math.MaxInt:\n\t\treturn math.Inf(1)\n', ''],
  ['chunked: math.MinInt is not -Infinity', K, '\tcase math.MinInt:\n\t\treturn math.Inf(-1)\n', ''],
  ['chunked: a negative remove not made 0', K, '\tif !(r > 0) {\n\t\tr = 0\n\t}\n', ''],
  ['chunked: index without Trunc', K, '\tx = math.Trunc(x)\n', ''],
  ['chunked: splice without Trunc of its count', K, 'math.Max(math.Trunc(deleteCount), 0)', 'math.Max(deleteCount, 0)'],
  ['chunked: splice without its NaN test', K, '\tif !math.IsNaN(deleteCount) {\n\t\tcount = int(math.Min(math.Max(math.Trunc(deleteCount), 0), float64(n-from)))\n\t}', '\tcount = int(math.Min(math.Max(math.Trunc(deleteCount), 0), float64(n-from)))'],
  ['chunked: the chunk size read at each use', K, '\t\t\tchunkStart += size\n\t\t\ts += size', '\t\t\tchunkStart += symbol.Constants.V8MaxSafeChunkSize\n\t\t\ts += symbol.Constants.V8MaxSafeChunkSize'],
  ['splice-buffer: setCursor without its early return', B, 'if n == left || (n > left && right == 0) || (n < 0 && left == 0) {', 'if false {'],
  ['splice-buffer: slice without an end stops at the length', B, 's, stop := number(start), math.Inf(1)', 's, stop := number(start), float64(len(b.Left)+len(b.Right))'],
  ['splice-buffer: slice ending at the cursor takes the first branch', B, '\tif stop < left {\n\t\treturn slice(b.Left, s, stop)', '\tif stop <= left {\n\t\treturn slice(b.Left, s, stop)'],
  ['splice-buffer: slice starting at the cursor takes the second branch', B, '\tif s > left {\n\t\tout :=', '\tif s >= left {\n\t\tout :='],
  ['splice-buffer: splice without Trunc', B, 'b.setCursor(math.Trunc(number(start)))', 'b.setCursor(number(start))'],
  ['splice-buffer: splice reads math.MaxInt as a number', B, '\tcount := number(deleteCount) // deleteCount || 0: an int is never NaN, and 0 is 0', '\tcount := float64(deleteCount)'],
  ['splice-buffer: a push of the chunk size at once', B, '\tif float64(len(right)) < size {', '\tif float64(len(right)) <= size {'],
  ['splice-buffer: index without Trunc', B, '\tx = math.Trunc(x)\n', ''],
  ['combine: a hook\'s value not tested for truth', X, '\t\tright := get(extension, hook)\n\n\t\tif truthy(right) {\n\t\t\tfor _, code := range forIn(right) {', '\t\tright := get(extension, hook)\n\n\t\tif true {\n\t\t\tfor _, code := range forIn(right) {'],
  ['combine: an HTML hook\'s value not tested for truth', X, '\t\tif truthy(right) {\n\t\t\tfor _, typ := range forIn(right) {', '\t\tif true {\n\t\t\tfor _, typ := range forIn(right) {'],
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
console.log(`${caught} of ${M.filter(m => !only || only.test(m[0])).length} mutations caught; ${EQUIVALENT.filter(m => !only || only.test(m[0])).length} changes claimed equivalent; ${failures} unexpected`);
process.exitCode = failures ? 1 : 0;
