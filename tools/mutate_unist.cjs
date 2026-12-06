// Mutation check of the parity and API tests of unist-util-is, unist-util-visit-parents (with do-not-use-color) and
// unist-util-visit, and of internal/jsop, written for them: applies each deliberate change below, runs the tests of
// the four packages and internal/jsop (with -failfast), and restores the file with `git checkout -- <file>`. Every
// mutation should make a test fail ("caught"). The packages have one build each, so the tests run once, without the
// npmgo_development tag. Two entries change internal/js's values of the inherited properties, on which this batch's
// review found a data race, and run internal/js's own tests, which catch both without -race.
//
// Run from the repository root, on a clean tree (it refuses otherwise, since it restores files from git):
//   node tools/mutate_unist.cjs [pattern]
// With an argument, only the mutations whose description matches that regular expression run.
// It exits with status 1 when a mutation survives, does not apply or does not build.
//
// The changes in EQUIVALENT cannot be told from the original by any input of the Go API (host objects whose getters
// see every read included), and the tool applies them too and requires that each survives (so that the claim is
// checked, not only made):
//   - is: typeFactory's `node &&`. castFactory calls type(node) only for a node, which is an object, never falsy;
//   - visit-parents: the name of the visit joined (`'<' + name + '>'`) when the name is falsy. A falsy value (undefined,
//     null, false, 0, NaN, "", 0n) joins to a string without throwing, and the name is not kept;
//   - visit-parents: the offset of a forward walk as 0, not -1 + step. Without reverse, step is 1;
//   - visit-parents: toResult of null and undefined as [value], not empty. The result is read at 0 and 1 only, where
//     both read as undefined or null: neither is EXIT nor SKIP nor a number, and the result goes nowhere else;
//   - visit-parents: the parent given to the test as it is, not `|| undefined`. The test is a check that unist-util-is's
//     convert made, which passes a falsy parent on as undefined itself (castFactory), and checks of strings and props
//     do not read the parent; the check of no test, which the walk does call when the visitor stands where the test
//     would (the walk tests `!test`, and that function is truthy), takes no arguments;
//   - jsop: a Go number given to Add as it is, not as a float64. toNumeric reads any Go number as its float64;
//   - visit-parents: null where the original has undefined, for the root's index and for an argument that is not
//     given. The index goes to the test alone, through a check, which passes anything that is no number on as
//     undefined; and a test, a visitor or a reverse that is null does what an undefined one does (no test, no
//     function, not reverse);
//   - jsop: a NaN compared by Go's <, which is false for one as JavaScript's is; and a BigInt compared with an
//     infinity by big.Float, which orders the infinities as JavaScript does;
//   - jsop: indexOf of an array by jsvalue's strict equality, and of a string with jsvalue's string of the value.
//     Since the shared-code fixes of 2026-12-06, jsvalue's strict equality is internal/js's Same (one identity,
//     jsvalue.Identical, which tells the closures of one func literal apart), and jsop's toString is jsvalue's
//     ToString. Before, these two were mutations: jsvalue took such closures for one function, and a []byte or an
//     array that holds itself had another string there.
'use strict';
const fs = require('fs');
const path = require('path');
const { spawnSync } = require('child_process');

const root = process.cwd();
const status = spawnSync('git', ['status', '--porcelain'], { cwd: root, encoding: 'utf8' });
if (status.status !== 0) throw new Error('git status failed: ' + status.stderr);
if (status.stdout.trim() !== '') throw new Error('the working tree is not clean: commit or set aside your changes first');

const I = 'pkgs/unist-util-is/is.go';
const V = 'pkgs/unist-util-visit-parents/visitparents.go';
const W = 'pkgs/unist-util-visit/visit.go';
const C = 'pkgs/unist-util-visit-parents/do-not-use-color/color.go';
const J = 'internal/jsop/jsop.go';
const JV = 'internal/jsvalue/jsvalue.go';
const PACKAGES = ['./internal/jsop/', './pkgs/unist-util-is/', './pkgs/unist-util-visit-parents/...', './pkgs/unist-util-visit/'];

// [description, file, text to replace (its first occurrence), replacement], or [description, file, [[text,
// replacement]...]] for a change in several places, made in order. A fifth element of the first form lists the
// packages whose tests run, in place of PACKAGES.
const M = [
  // unist-util-is: is
  ['is: index 0 rejected', I, 'jsvalue.Float(index) < 0 ||', 'jsvalue.Float(index) <= 0 ||'],
  ['is: +Infinity accepted', I, '\t\t\tjsvalue.Float(index) == math.Inf(1)) {', '\t\t\tjsvalue.Float(index) == math.MaxFloat64) {'],
  ['is: an index of any type accepted', I, '\t\t(js.TypeOf(index) != "number" ||', '\t\t(false ||'],
  ['is: a parent that is not a node accepted', I, '(!Is(parent) || !js.Truthy(jsop.Get(parent, "children")))', '(!js.Truthy(jsop.Get(parent, "children")))'],
  ['is: a parent without children accepted', I, '(!Is(parent) || !js.Truthy(jsop.Get(parent, "children")))', '(!Is(parent))'],
  ['is: the parent\'s children read before it is known to be a node', I, '(!Is(parent) || !js.Truthy(jsop.Get(parent, "children")))', '(!js.Truthy(jsop.Get(parent, "children")) || !Is(parent))'],
  ['is: index without parent accepted', I, 'if jsvalue.IsNullish(parent) != jsvalue.IsNullish(index) {', 'if false {'],
  ['is: the test converted after the checks', I, [
    ['\tcheck := Convert(test)\n\n\tif !jsvalue.IsNullish(index) &&', '\tif !jsvalue.IsNullish(index) &&'],
    ['\tif looksLikeANode(node) {\n\t\treturn check.call(', '\tcheck := Convert(test)\n\tif looksLikeANode(node) {\n\t\treturn check.call('],
  ]],
  ['is: no context for the test', I, 'return check.call(context, node, index, parent)', '_ = context\n\t\treturn check.call(Undefined{}, node, index, parent)'],
  ['is: non-nodes passed to the check', I, '\tif looksLikeANode(node) {\n\t\treturn check.call(context, node, index, parent)\n\t}\n\treturn false', '\treturn check.call(context, node, index, parent)'],
  ['is: another message for an index', I, 'panic(&Error{Message: "Expected positive finite index"})', 'panic(&Error{Message: "Expected a positive finite index"})'],
  // unist-util-is: convert
  ['convert: no test is the type ""', I, '\tif jsvalue.IsNullish(test) {\n\t\treturn ok\n\t}', '\tif jsvalue.IsNullish(test) {\n\t\treturn typeFactory("")\n\t}'],
  ['convert: no test makes a new check', I, '\tif jsvalue.IsNullish(test) {\n\t\treturn ok\n\t}', '\tif jsvalue.IsNullish(test) {\n\t\treturn &Check{call: ok.call}\n\t}'],
  ['convert: a function is an object test', I, '\tif js.IsFunction(test) {\n\t\treturn castFactory(', '\tif false {\n\t\treturn castFactory('],
  ['convert: a function test gets no this', I, 'return jsop.Call(test, this, "testFunction.call", node, index, parent)', 'return jsop.Call(test, Undefined{}, "testFunction.call", node, index, parent)'],
  ['convert: an array is an object test', I, '\t\tif jsvalue.IsArray(test) {\n\t\t\treturn anyFactory(test, depth)', '\t\tif false {\n\t\t\treturn anyFactory(test, depth)'],
  ['convert: a string is no test', I, 'if s, isString := test.(string); isString {', 'if s, isString := test.(string); isString && false {'],
  ['convert: another message for no test', I, 'panic(&Error{Message: "Expected function, string, or object as test"})', 'panic(&Error{Message: "Expected function, string or object as test"})'],
  ['convert: past MaxDepth allowed', I, '\tif depth >= MaxDepth {\n\t\tpanic(stackOverflow())', '\tif depth > MaxDepth {\n\t\tpanic(stackOverflow())'],
  ['convert: another RangeError message', I, '&RangeError{Message: "Maximum call stack size exceeded"}', '&RangeError{Message: "Maximum call stack size exceeded."}'],
  ['any: the first test skipped', I, '\tindex := -1\n\n\tfor index++;', '\tindex := 0\n\n\tfor index++;'],
  ['any: only the first test converted', I, 'jsop.Less(float64(index), jsop.Get(tests, "length"))', 'jsop.Less(float64(index), jsop.Get(tests, "length")) && index < 1'],
  ['any: no this for the tests', I, 'if checks[index2].call(this, node, index, parent) {', 'if checks[index2].call(Undefined{}, node, index, parent) {'],
  ['any: every test tried', I, '\t\t\tif checks[index2].call(this, node, index, parent) {\n\t\t\t\treturn true\n\t\t\t}', '\t\t\tif checks[index2].call(this, node, index, parent) && index2 == len(checks)-1 {\n\t\t\t\treturn true\n\t\t\t}'],
  ['props: loose equality', I, 'if !js.Same(jsop.Get(node, key), jsop.Get(check, key)) {', 'if !js.Loose(jsop.Get(node, key), jsop.Get(check, key)) {'],
  ['props: the keys read when converted', I, '\treturn castFactory(func(this, node, index, parent any) any {\n\t\t// all(node)\n\t\tfor _, key := range jsop.ForIn(check) {', '\tkeys := jsop.ForIn(check)\n\treturn castFactory(func(this, node, index, parent any) any {\n\t\t// all(node)\n\t\tfor _, key := range keys {'],
  ['props: own keys of the node only', I, 'if !js.Same(jsop.Get(node, key), jsop.Get(check, key)) {', 'if !js.Same(node.(*Object).Get(key), jsop.Get(check, key)) {'],
  ['type: loose equality', I, 'return js.Same(jsop.Get(node, "type"), check)', 'return js.Loose(jsop.Get(node, "type"), check)'],
  ['cast: the index passed as it is', I, '\t\tvar i any = Undefined{}\n\t\tif js.TypeOf(index) == "number" {\n\t\t\ti = index\n\t\t}', '\t\ti := index'],
  ['cast: a non-number index as 0', I, '\t\tvar i any = Undefined{}\n\t\tif js.TypeOf(index) == "number" {', '\t\tvar i any = 0.0\n\t\tif js.TypeOf(index) == "number" {'],
  ['cast: the parent passed as it is', I, '\t\tif !js.Truthy(parent) {\n\t\t\tp = Undefined{}\n\t\t}', ''],
  ['cast: a falsy parent as null', I, '\t\tif !js.Truthy(parent) {\n\t\t\tp = Undefined{}\n\t\t}', '\t\tif !js.Truthy(parent) {\n\t\t\tp = nil\n\t\t}'],
  ['cast: the result true only for true', I, 'return js.Truthy(testFunction(this, value, i, p))', 'return testFunction(this, value, i, p) == true'],
  ['cast: tests called for non-nodes', I, '\t\tif !looksLikeANode(value) {\n\t\t\treturn false\n\t\t}\n\t\tvar i', '\t\tvar i'],
  ['ok: false', I, 'parent any) bool { return true }}', 'parent any) bool { return false }}'],
  ['check: no length', I, '\t\tif c == ok {\n\t\t\treturn 0.0\n\t\t}\n\t\treturn 3.0', '\t\treturn Undefined{}'],
  ['check: the length of the check of no test is 3', I, '\t\tif c == ok {\n\t\t\treturn 0.0\n\t\t}\n', ''],
  ['check: the name of every check is ok', I, '\t\treturn "check"', '\t\treturn "ok"'],
  ['check: called without a this, it passes null on', I, 'return c.CallThis(Undefined{}, args...)', 'return c.CallThis(nil, args...)'],
  ['node: functions are nodes', I, 'js.TypeOf(value) == "object" && js.Has(value, "type")', 'js.IsObject(value) && js.Has(value, "type")'],
  ['node: any object is a node', I, 'js.TypeOf(value) == "object" && js.Has(value, "type")', 'js.TypeOf(value) == "object"'],
  // unist-util-visit-parents
  ['walk: the visitor taken as the test when it is not a function', V, 'if js.IsFunction(test) && !js.IsFunction(visitor) {', 'if js.IsFunction(test) && false {'],
  ['walk: reverse not shifted', V, '\t\treverse = visitor\n\t\tvisitor = test', '\t\tvisitor = test'],
  ['walk: reverse only for true', V, '\tif js.Truthy(reverse) {\n\t\tw.step = -1', '\tif reverse == true {\n\t\tw.step = -1'],
  ['walk: a test "" checked', V, 'if !js.Truthy(w.test) || w.is.Call(', 'if jsvalue.IsNullish(w.test) || w.is.Call('],
  ['walk: the test gets no index', V, 'w.is.Call(node, index, orUndefined(', 'w.is.Call(node, Undefined{}, orUndefined('],
  ['walk: the test gets the first ancestor', V, 'orUndefined(at(parents, jsop.Add(parents.Len(), -1)))', 'orUndefined(at(parents, 0.0))'],
  ['walk: the visitor gets a copy of the ancestors', V, 'jsop.Call(w.visitor, Undefined{}, "visitor", node, parents)', 'jsop.Call(w.visitor, Undefined{}, "visitor", node, jsvalue.NewArray(parents.Items()...))'],
  ['walk: another message for the visitor', V, '"visitor", node, parents)', '"visit", node, parents)'],
  ['walk: EXIT of the node not returned', V, '\t\tif js.Same(jsop.Get(result, "0"), EXIT) {\n\t\t\treturn result\n\t\t}', ''],
  ['walk: values without children not looked in', V, 'if js.Has(node, "children") && js.Truthy(jsop.Get(node, "children")) {', 'if js.IsObject(node) && js.Has(node, "children") && js.Truthy(jsop.Get(node, "children")) {'],
  ['walk: falsy children walked', V, [
    ['if js.Has(node, "children") && js.Truthy(jsop.Get(node, "children")) {', 'if js.Has(node, "children") {'],
    ['if js.Truthy(jsop.Get(nodeAsParent, "children")) && !js.Same(jsop.Get(result, "0"), SKIP) {', 'if !js.Same(jsop.Get(result, "0"), SKIP) {'],
  ]],
  ['walk: the first read of children left out', V, 'if js.Has(node, "children") && js.Truthy(jsop.Get(node, "children")) {', 'if js.Has(node, "children") {'],
  ['walk: the second read of children left out', V, 'if js.Truthy(jsop.Get(nodeAsParent, "children")) && !js.Same(jsop.Get(result, "0"), SKIP) {', 'if !js.Same(jsop.Get(result, "0"), SKIP) {'],
  ['walk: the children of an object read without the in check', V, 'if js.Has(node, "children") && js.Truthy(jsop.Get(node, "children")) {', 'if (js.IsObject(node) || js.Has(node, "children")) && js.Truthy(jsop.Get(node, "children")) {'],
  // the reads of the naming of the visit
  ['name: no reads', V, '\tnameReads(node)\n\treturn w.visit(', '\treturn w.visit('],
  ['name: functions read', V, 'if !js.Truthy(node) || js.TypeOf(node) != "object" {', 'if !js.Truthy(node) || !js.IsObject(node) {'],
  ['name: a type that is no string read on', V, 'if js.TypeOf(jsop.Get(node, "type")) != "string" {', 'if js.TypeOf(jsop.Get(node, "type")) == "undefined" {'],
  ['name: the tagName read once', V, '\tif js.TypeOf(jsop.Get(node, "tagName")) == "string" {\n\t\tname = jsop.Get(node, "tagName")', '\tif tn := jsop.Get(node, "tagName"); js.TypeOf(tn) == "string" {\n\t\tname = tn'],
  ['name: the name read once', V, '} else if js.TypeOf(jsop.Get(node, "name")) == "string" {\n\t\tname = jsop.Get(node, "name")', '} else if nm := jsop.Get(node, "name"); js.TypeOf(nm) == "string" {\n\t\tname = nm'],
  ['name: the name read after a tagName', V, '\t} else if js.TypeOf(jsop.Get(node, "name")) == "string" {', '\t}\n\tif js.TypeOf(jsop.Get(node, "name")) == "string" {'],
  ['name: the type read once', V, [
    ['\ttyp := jsop.Get(node, "type")\n\tvar suffix', '\tvar suffix'],
    ['\tif js.TypeOf(jsop.Get(node, "type")) != "string" {', '\ttyp := jsop.Get(node, "type")\n\tif js.TypeOf(typ) != "string" {'],
  ]],
  ['name: the type read after the name is joined', V, [
    ['\ttyp := jsop.Get(node, "type")\n', ''],
    ['\t_ = jsop.Add(typ, suffix)', '\ttyp := jsop.Get(node, "type")\n\t_ = jsop.Add(typ, suffix)'],
  ]],
  ['name: the type not joined', V, '\t_ = jsop.Add(typ, suffix)', '\t_, _ = typ, suffix'],
  ['name: the name not joined', V, 'suffix = jsop.Add(jsop.Add("<", name), ">")', 'suffix = "<>"'],
  ['walk: SKIP ignored', V, '&& !js.Same(jsop.Get(result, "0"), SKIP) {', '{'],
  ['walk: reverse from the last index', V, 'offset = jsop.Add(jsop.Get(jsop.Get(nodeAsParent, "children"), "length"), w.step)', 'offset = jsop.Add(jsop.Get(jsop.Get(nodeAsParent, "children"), "length"), -2.0)'],
  ['walk: reverse with the length as a number', V, 'offset = jsop.Add(jsop.Get(jsop.Get(nodeAsParent, "children"), "length"), w.step)', 'offset = jsvalue.ToNumber(jsop.Get(jsop.Get(nodeAsParent, "children"), "length")) + w.step'],
  ['walk: new ancestors for each child', V, '\t\t\tgrandparents = concat(parents, nodeAsParent)\n\n\t\t\tfor ', '\n\t\t\tfor '],
  ['walk: past -1 walked', V, 'for jsop.Greater(offset, -1.0) &&', 'for jsop.Greater(offset, -2.0) &&'],
  ['walk: the length compared as a number', V, '&& jsop.Less(offset, jsop.Get(jsop.Get(nodeAsParent, "children"), "length")) {', '&& jsvalue.ToNumber(offset) < jsvalue.ToNumber(jsop.Get(jsop.Get(nodeAsParent, "children"), "length")) {'],
  ['walk: the children read once', V, '\t\t\tgrandparents = concat(parents, nodeAsParent)\n', '\t\t\tgrandparents = concat(parents, nodeAsParent)\n\t\t\tchildren := jsop.Get(nodeAsParent, "children")\n\t\t\tnodeAsParent := jsvalue.NewObject("children", children)\n'],
  ['walk: the index as an integer key', V, 'child := jsop.Get(jsop.Get(nodeAsParent, "children"), jsop.Key(offset))', 'child := jsop.Get(jsop.Get(nodeAsParent, "children"), jsop.Key(math.Trunc(jsvalue.ToNumber(offset))))'],
  ['walk: EXIT of a child not returned', V, '\t\t\t\tif js.Same(jsop.Get(subresult, "0"), EXIT) {\n\t\t\t\t\treturn subresult\n\t\t\t\t}', ''],
  ['walk: EXIT of a child returned as the node\'s result', V, '\t\t\t\tif js.Same(jsop.Get(subresult, "0"), EXIT) {\n\t\t\t\t\treturn subresult', '\t\t\t\tif js.Same(jsop.Get(subresult, "0"), EXIT) {\n\t\t\t\t\treturn result'],
  ['walk: an index of a child ignored', V, '\t\t\t\tif js.TypeOf(jsop.Get(subresult, "1")) == "number" {', '\t\t\t\tif false {'],
  ['result: arrays wrapped', V, '\tif jsvalue.IsArray(value) {\n\t\treturn value\n\t}', ''],
  ['result: a number as [number]', V, 'return jsvalue.NewArray(CONTINUE, value)', 'return jsvalue.NewArray(value)'],
  ['result: anything else not wrapped', V, '\treturn jsvalue.NewArray(value)\n}', '\treturn value\n}'],
  ['walk: past MaxDepth allowed', V, '\tif depth >= MaxDepth {', '\tif depth > MaxDepth {'],
  ['walk: another RangeError message', V, 'panic(&RangeError{Message: "Maximum call stack size exceeded"})', 'panic(&RangeError{Message: "Maximum call stack size exceeded!"})'],
  ['walk: the node not added to the ancestors', V, [
    ['items := make([]any, parents.Len()+1)', 'items := make([]any, parents.Len())'],
    ['\titems[len(items)-1] = node\n', ''],
  ]],
  ['walk: the ancestors not copied', V, '\tcopy(items, parents.Items())\n', ''],
  ['walk: the ancestors shared with the parent', V, '\titems := make([]any, parents.Len()+1)\n\tcopy(items, parents.Items())\n\titems[len(items)-1] = node\n\tout := jsvalue.NewArray()\n\t*out.Ref() = items\n\treturn out', '\tparents.Push(node)\n\treturn parents'],
  // unist-util-visit
  ['visit: the visitor taken as the test when it is not a function', W, 'if js.IsFunction(testOrVisitor) && !js.IsFunction(visitorOrReverse) {', 'if js.IsFunction(testOrVisitor) && false {'],
  ['visit: reverse not taken from the second argument', W, '\t\treverse = visitorOrReverse\n', '\t\treverse = maybeReverse\n'],
  ['visit: the parent is the first ancestor', W, 'parent := jsop.Get(parents, jsop.Key(jsop.Add(jsop.Get(parents, "length"), -1.0)))', 'parent := jsop.Get(parents, "0")'],
  ['visit: the index of the root read', W, '\t\tif js.Truthy(parent) {\n\t\t\tindex = jsop.IndexOf(', '\t\tif true {\n\t\t\tindex = jsop.IndexOf('],
  ['visit: another message for indexOf', W, '"parent.children.indexOf"', '"children.indexOf"'],
  ['visit: index and parent swapped', W, '"visitor", node, index, parent)', '"visitor", node, parent, index)'],
  // do-not-use-color
  ['color: blue', C, '"\\u001B[33m"', '"\\u001B[34m"'],
  ['color: reset all', C, '"\\u001B[39m"', '"\\u001B[0m"'],
  // internal/jsop
  ['jsop: an object with CallThis called as a function', J, '\tif !js.IsFunction(fn) {\n\t\tpanic(js.NotAFunction(expr))\n\t}\n\tif t, ok := fn.(ThisCaller)', '\tif t, ok := fn.(ThisCaller)'],
  ['jsop: indexOf of a nil typed array read as one that is there', J, '\tif jsvalue.IsNullish(recv) {\n\t\tpanic(js.ReadError(recv, "indexOf"))\n\t}\n', ''],
  ['jsop: Call without this', J, '\t\treturn t.CallThis(this, args...)', '\t\treturn t.CallThis(jsvalue.Undefined{}, args...)'],
  ['jsop: a nil typed array read as one that is there', J, '\t\tif x == nil {\n\t\t\tpanic(js.ReadError(nil, key))\n\t\t}\n', ''],
  ['jsop: any other property of a typed array read as its first element', J, 'if n, ok := jsvalue.ArrayIndex(key); ok && n < uint64(x.Length()) {', 'if n, ok := jsvalue.ArrayIndex(key); ok || n < uint64(x.Length()) {'],
  ['jsop: the element after the last of a []byte read', J, 'if n, ok := jsvalue.ArrayIndex(key); ok && n < uint64(len(x)) {', 'if n, ok := jsvalue.ArrayIndex(key); ok && n <= uint64(len(x)) {'],
  ['jsop: a []byte that does not hold the value answers 1', J, '\t\treturn float64(-1)\n\t}\n\tif jsvalue.IsArray(recv) {', '\t\treturn float64(1)\n\t}\n\tif jsvalue.IsArray(recv) {'],
  ['jsop: the right operand of < converted first', J, '\tr, defined := lessThan(a, rightOfBigInt(a, b), true)', '\tr, defined := lessThan(a, rightOfBigInt(a, b), false)'],
  ['jsop: the right operand of > converted first', J, '\tr, defined := lessThan(rightOfBigInt(a, b), a, false)', '\tr, defined := lessThan(rightOfBigInt(a, b), a, true)'],
  ['jsop: Get without the length of a typed array', J, '\t\tif key == "length" {\n\t\t\treturn float64(x.Length())\n\t\t}', ''],
  ['jsop: Get without the length of a []byte', J, '\t\tif key == "length" {\n\t\t\treturn float64(len(x))\n\t\t}', ''],
  ['jsop: Get of a []byte element past the end', J, 'if n, ok := jsvalue.ArrayIndex(key); ok && n < uint64(len(x)) {', 'if n, ok := jsvalue.ArrayIndex(key); ok && n < uint64(len(x)) && n > 0 {'],
  ['jsop: ForIn without typed arrays', J, '\t\treturn indices(x.Length())', '\t\treturn nil'],
  ['jsop: ForIn without []byte', J, '\t\treturn indices(len(x))', '\t\treturn nil'],
  ['jsop: indexOf of a string in bytes', J, '\treturn jsvalue.Len16(s[:i])', '\treturn i'],
  ['jsop: indexOf of an array finds NaN', J, '\tif jsvalue.IsArray(recv) {\n\t\tfor i, it := range jsvalue.Items(recv) {\n\t\t\tif js.Same(it, search) {', '\tif jsvalue.IsArray(recv) {\n\t\tfor i, it := range jsvalue.Items(recv) {\n\t\t\tif jsvalue.SameValueZero(it, search) {'],
  ['jsop: indexOf of a typed array finds nothing', J, '\t\tfor i := 0; i < x.Length(); i++ {\n\t\t\tif js.Same(x.At(i), search) {', '\t\tfor i := 0; i < x.Length(); i++ {\n\t\t\tif false {'],
  ['jsop: indexOf of a []byte finds nothing', J, '\t\t\tif js.Same(float64(b), search) {', '\t\t\tif false && js.Same(float64(b), search) {'],
  ['jsop: indexOf without an object\'s own function', J, '\tmethod := Get(recv, "indexOf")\n\tif !js.IsFunction(method) {', '\tmethod := Get(recv, "indexOf")\n\tif true {'],
  ['jsop: indexOf of an object with this undefined', J, '\treturn Call(method, recv, expr, search)', '\treturn Call(method, jsvalue.Undefined{}, expr, search)'],
  ['jsop: Add of strings swapped', J, '\t\treturn lstr + jsvalue.ToString(rprim)', '\t\treturn jsvalue.ToString(rprim) + lstr'],
  ['jsop: Add of a BigInt and a number allowed', J, '\tif lbig != rbig {\n\t\tpanic(', '\tif lbig != rbig && false {\n\t\tpanic('],
  ['jsop: Add of a symbol as a string', J, '\tcase jsvalue.Symbol:\n\t\tpanic(js.TypeError("Cannot convert a Symbol value to a number"))', '\tcase jsvalue.Symbol:\n\t\treturn math.NaN()'],
  ['jsop: comparison of strings by byte', J, '\t\treturn lessUTF16(sx, sy), true', '\t\treturn sx < sy, true'],
  ['jsop: comparison of a BigInt with a string as numbers', J, '\tif bx, ok := px.(*big.Int); ok && ys {', '\tif bx, ok := px.(*big.Int); ok && ys && false {'],
  ['jsop: comparison of a string with a BigInt as numbers', J, '\tif by, ok := py.(*big.Int); ok && xs {', '\tif by, ok := py.(*big.Int); ok && xs && false {'],
  ['jsop: comparison of a BigInt with NaN defined', J, '\t\tf := ny.(float64)\n\t\tif math.IsNaN(f) {\n\t\t\treturn false, false', '\t\tf := ny.(float64)\n\t\tif math.IsNaN(f) {\n\t\t\treturn true, true'],
  ['jsop: comparison of a BigInt with a number reversed', J, '\t\treturn compareBigFloat(by, f) > 0, true', '\t\treturn compareBigFloat(by, f) < 0, true'],
  ['jsop: comparison with NaN true', J, '\tif math.IsNaN(fx) || math.IsNaN(fy) {\n\t\treturn false, false', '\tif math.IsNaN(fx) || math.IsNaN(fy) {\n\t\treturn true, true'],
  ['jsop: Greater as not Less', J, '\tr, defined := lessThan(rightOfBigInt(a, b), a, false)\n\treturn defined && r', '\tr, defined := lessThan(a, rightOfBigInt(a, b), true)\n\treturn defined && !r'],
  ['jsop: an object on the right of a BigInt compared as the specification says', J, '\t\treturn toNumeric(toPrimitive(b))\n', '\t\treturn b\n'],
  ['jsop: a string on the right of a BigInt read as a number too', J, 'isBigInt && x != nil && js.IsObject(b) {', 'isBigInt && x != nil && (js.IsObject(b) || js.TypeOf(b) == "string") {'],
  ['jsop: an object on the left of a BigInt read as a number too', J, '\tr, defined := lessThan(a, rightOfBigInt(a, b), true)\n\treturn defined && r', '\tr, defined := lessThan(rightOfBigInt(b, a), rightOfBigInt(a, b), true)\n\treturn defined && r'],
  ['jsop: comparison of a BigInt with Infinity', J, '\tif math.IsInf(f, 1) {\n\t\treturn -1\n\t}', '\tif math.IsInf(f, 1) {\n\t\treturn 1\n\t}'],
  ['jsop: comparison of a BigInt with -Infinity', J, '\tif math.IsInf(f, -1) {\n\t\treturn 1\n\t}', '\tif math.IsInf(f, -1) {\n\t\treturn -1\n\t}'],
  ['jsop: the shorter string not less', J, '\treturn len(ua) < len(ub)', '\treturn len(ua) <= len(ub)'],
  ['jsop: "" no BigInt', J, '\tif t == "" {\n\t\treturn new(big.Int), true', '\tif t == "" {\n\t\treturn nil, false'],
  ['jsop: a sign after a prefix accepted', J, '\t\t\tif strings.ContainsAny(t, "+-") {\n\t\t\t\treturn nil, false\n\t\t\t}\n', ''],
  ['jsop: a hexadecimal BigInt read as decimal', J, "\t\tcase 'x', 'X':\n\t\t\tbase = 16", "\t\tcase 'x', 'X':\n\t\t\tbase = 10"],
  ['jsop: an octal BigInt read as decimal', J, "\t\tcase 'o', 'O':\n\t\t\tbase = 8", "\t\tcase 'o', 'O':\n\t\t\tbase = 10"],
  ['jsop: a binary BigInt read as decimal', J, "\t\tcase 'b', 'B':\n\t\t\tbase = 2", "\t\tcase 'b', 'B':\n\t\t\tbase = 10"],
  ['jsop: a prefix needs two digits', J, "\tif len(t) > 2 && t[0] == '0' {", "\tif len(t) > 3 && t[0] == '0' {"],
  ['jsop: toPrimitive of an object as NaN', J, '\treturn toString(v)\n}\n\n// toString is', '\treturn math.NaN()\n}\n\n// toString is'],
  // the string of an object, which jsop takes from jsvalue's ToString since the shared-code fixes of 2026-12-06 (they
  // moved jsop's join there). (No entry takes the check for an array that holds itself away: the tests would then
  // never return from it, and end only when Go's stack, of up to 1 GB, runs out.)
  ['jsvalue: a []byte as a string is "[object Object]"', JV, '\tcase []byte:\n\t\treturn joinBytes(x, ",")\n', ''],
  ['jsvalue: an array that holds itself joined as a word', JV, '\t\tif other == id {\n\t\t\treturn ""\n\t\t}', '\t\tif other == id {\n\t\t\treturn "[Circular]"\n\t\t}'],
  ['jsvalue: a Go slice told from the others by its address alone', JV, '\tif rv.Kind() == reflect.Slice {\n\t\tid.length = rv.Len()\n\t}\n', ''],
  ['jsvalue: null and undefined joined by their names', JV, '\t\tif !IsNullish(it) {\n\t\t\tb.WriteString(toString(it, joining))', '\t\tif true {\n\t\t\tb.WriteString(toString(it, joining))'],
  // internal/js's values of the inherited properties: made when first read, in a map that goroutines then write at
  // once (the code before 2026-11-30), or a new function for each read. internal/js's own tests catch both.
  ['js: the values of the inherited properties made when first read', 'internal/js/js.go', 'var builtins = func() map[string]*Builtin {\n\tm := make(map[string]*Builtin, len(ObjectPrototypeNames))\n\tfor name := range ObjectPrototypeNames {\n\t\tm[name] = &Builtin{Name: name}\n\t}\n\treturn m\n}()\n\n// builtin is the function value of name, one of ObjectPrototypeNames.\nfunc builtin(name string) *Builtin { return builtins[name] }', 'var builtins = map[string]*Builtin{}\n\nfunc builtin(name string) *Builtin {\n\tif b, ok := builtins[name]; ok {\n\t\treturn b\n\t}\n\tb := &Builtin{Name: name}\n\tbuiltins[name] = b\n\treturn b\n}', ['./internal/js/']],
  ['js: each read of an inherited property makes a new function', 'internal/js/js.go', 'func builtin(name string) *Builtin { return builtins[name] }', 'func builtin(name string) *Builtin { return &Builtin{Name: name} }', ['./internal/js/']],
];

const EQUIVALENT = [
  ['is: typeFactory without `node &&`', I, '\t\tif !js.Truthy(node) {\n\t\t\treturn node\n\t\t}\n\t\treturn js.Same(jsop.Get(node, "type"), check)', '\t\treturn js.Same(jsop.Get(node, "type"), check)'],
  ['visit-parents: a falsy name joined too', V, '\tif js.Truthy(name) {\n\t\tsuffix =', '\tif true {\n\t\tsuffix ='],
  ['visit-parents: a forward walk from 0', V, '\t\t\t\toffset = jsop.Add(-1.0, w.step)', '\t\t\t\toffset = 0.0'],
  ['visit-parents: null and undefined results wrapped', V, '\tif jsvalue.IsNullish(value) {\n\t\treturn empty\n\t}\n', ''],
  ['visit-parents: the parent given to the test as it is', V, 'w.is.Call(node, index, orUndefined(at(parents, jsop.Add(parents.Len(), -1))))', 'w.is.Call(node, index, at(parents, jsop.Add(parents.Len(), -1)))'],
  ['jsop: a Go number given to Add as it is', J, '\tif jsvalue.IsNumber(v) {\n\t\treturn jsvalue.Float(v)\n\t}\n\treturn toString(v)', '\tif jsvalue.IsNumber(v) {\n\t\treturn v\n\t}\n\treturn toString(v)'],
  ['visit-parents: the root\'s index is null', V, 'w.factory(tree, Undefined{}, jsvalue.NewArray(), 0)', 'w.factory(tree, nil, jsvalue.NewArray(), 0)'],
  ['visit-parents: a missing argument is null', V, '\t\treturn args[i]\n\t}\n\treturn Undefined{}\n}', '\t\treturn args[i]\n\t}\n\treturn nil\n}'],
  ['jsop: a NaN compared by Go\'s <', J, '\tif math.IsNaN(fx) || math.IsNaN(fy) {\n\t\treturn false, false\n\t}\n', ''],
  ['jsop: a BigInt compared with an infinity by big.Float', J, '\tif math.IsInf(f, 1) {\n\t\treturn -1\n\t}\n\tif math.IsInf(f, -1) {\n\t\treturn 1\n\t}\n', ''],
  ['jsop: indexOf of an array by jsvalue\'s strict equality', J, '\tif jsvalue.IsArray(recv) {\n\t\tfor i, it := range jsvalue.Items(recv) {\n\t\t\tif js.Same(it, search) {', '\tif jsvalue.IsArray(recv) {\n\t\tfor i, it := range jsvalue.Items(recv) {\n\t\t\tif jsvalue.StrictEquals(it, search) {'],
  ['jsop: indexOf of a string searches for jsvalue\'s string of the value', J, 'return float64(indexOf16(x, toString(search)))', 'return float64(indexOf16(x, jsvalue.ToString(search)))'],
];

const only = process.argv[2] && new RegExp(process.argv[2]);
let failures = 0;
let caught = 0;
for (const [list, wantCaught] of [[M, true], [EQUIVALENT, false]]) {
  for (const [name, file, from, to, packages] of list) {
    if (only && !only.test(name)) continue;
    const full = path.join(root, file);
    const src = fs.readFileSync(full, 'utf8').replace(/\r\n/g, '\n');
    let mutated = src;
    let applied = true;
    for (const [f, t] of Array.isArray(from) ? from : [[from, to]]) {
      const at = mutated.indexOf(f);
      if (at < 0) {
        applied = false;
        break;
      }
      mutated = mutated.slice(0, at) + t + mutated.slice(at + f.length);
    }
    let verdict;
    if (!applied) {
      verdict = 'NOT APPLIED (text not found)';
    } else {
      // A mutation that needs math in visitparents.go imports it.
      if (file === V && /math\./.test(to) && !/"math"/.test(mutated)) mutated = mutated.replace('import (\n', 'import (\n\t"math"\n');
      fs.writeFileSync(full, mutated);
      try {
        const r = spawnSync('go', ['test', ...(packages || PACKAGES), '-count=1', '-failfast', '-timeout=300s'], { cwd: root, encoding: 'utf8' });
        const out = r.stdout + r.stderr;
        if (/\[build failed\]|\[setup failed\]|build failed|vet:/.test(out)) verdict = 'BUILD ERROR';
        else if (r.status === 0) verdict = 'survived';
        else verdict = 'caught';
        if (verdict === 'BUILD ERROR') console.log(out.split('\n').slice(0, 6).join('\n'));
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
