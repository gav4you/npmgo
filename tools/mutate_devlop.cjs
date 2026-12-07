// Mutation check of the parity and API tests of character-entities, decode-named-character-reference, dequal (and
// dequal/lite), devlop and the jsvalue types dequal added: applies each deliberate change below, runs the tests named
// for it, and restores the file with `git checkout -- <file>`. Every mutation should make a test fail ("caught").
//
// Run from the repository root, on a clean tree (it refuses otherwise, since it restores files from git):
//   node tools/mutate_devlop.cjs [pattern]
// With an argument, only the mutations whose description matches that regular expression run.
// It exits with status 1 when a mutation survives, does not apply or does not build.
//
// Left out because no value of the model can tell them apart from the original (equivalent mutants):
//   - dropping `!jsops.In(bar, k) ||` from the generic branch of dequal and dequal/lite: ForIn lists own keys only
//     (the model has no prototype chains), and a key own in foo reaches the `in` test only once HasOwn(bar, k) has
//     held, so k in bar is always true there;
//   - dropping `!jsvalue.Truthy(ctor) ||` from the same test: ctor is falsy only for a plain object whose own
//     constructor property is falsy, and a plain object is typeof 'object' anyway;
//   - calling find for every truthy Set element, not only objects (dropping `jsops.IsObjectType(tmp)` from the Set
//     branch): for a truthy primitive or a function, dequal(key, tar) holds exactly when key === tar, so find returns
//     tar itself when bar has it, which has() then finds, and undefined when it does not, which fails as has() would;
//     NaN, -0 and the other falsy values are not truthy. (The same change in the Map branch is not equivalent, and is
//     in the list: a missing primitive key then fails at once, where get() reads undefined, which equals an undefined
//     value.)
//   - looping a typed array's elements up to Length instead of ByteLength: past the last element both sides read
//     undefined, which === holds for;
//   - the class name given for the DeprecationError (nodeutil.Proto's Constructor): util.inspect shows an error's
//     class only when its name ends in "Error", and the name is DeprecationWarning.
// Each was applied once by the pre-push review, with all the tests of the five packages and a seeded random pool of
// 1,500 values run through the original and the ports: nothing failed.
//
// Left out because a 64-bit machine cannot tell it apart:
//   - NewTypedArray comparing byteOffset+length*size with the buffer's length (the sum it avoids): a length that
//     passes ToIndex's range check (2^53-1 at most) times an element size cannot wrap a 64-bit int. A 32-bit int
//     wraps, and TestViewLengthsThatWrap then fails (`GOARCH=386 go test ./internal/jsvalue/`, where the machine can
//     run a 32-bit binary).
'use strict';
const fs = require('fs');
const path = require('path');
const { spawnSync } = require('child_process');

const root = process.cwd();
const status = spawnSync('git', ['status', '--porcelain'], { cwd: root, encoding: 'utf8' });
if (status.status !== 0) throw new Error('git status failed: ' + status.stderr);
if (status.stdout.trim() !== '') throw new Error('the working tree is not clean: commit or set aside your changes first');

const CE = 'pkgs/character-entities/', DN = 'pkgs/decode-named-character-reference/';
const DQ = 'pkgs/dequal/', LT = 'pkgs/dequal/lite/', OPS = 'pkgs/dequal/internal/jsops/', DV = 'pkgs/devlop/';
const JV = 'internal/jsvalue/';
const dequalTests = { pkg: './' + DQ, run: '.' };
const jsvalueTests = { pkg: './' + JV, run: 'TestNewDate|TestMapSet|TestTypedArrayElements|TestView|TestParity' };
// the identity of jsvalue.Identical and the join of jsvalue's ToString (the shared-code fixes of 2026-12-06)
const identityTests = { pkg: './' + JV, run: 'TestClosuresOfOneLiteral|TestStructValuesThatEqualsCannotCompare|TestFuncsBehindInterfaceFieldsNotExported|TestNaNInAStructValue|TestBlankFields|TestIdenticalValues' };
const joinTests = { pkg: './' + JV, run: 'TestJoinCycles|TestBytesString' };
const numberTests = { pkg: './' + JV, run: 'TestNumberOfAFunction' };
const devlopTests = { pkg: './' + DV, run: '.' };
// [description, file, text to replace (its first occurrence), replacement, tests ({pkg, run, tags}), and optionally a
// second text to replace with its replacement]
const M = [
  ['entities: the last name left out', CE + 'characterentities.go', 'for i, e := range table {', 'for i, e := range table[:len(table)-1] {', { pkg: './' + CE, run: '.' }],
  ['entities: names in reverse order', CE + 'characterentities.go', 'Names[i] = e.name', 'Names[len(table)-1-i] = e.name', { pkg: './' + CE, run: '.' }],
  ['entities: amp is &amp;', CE + 'table.go', '{"amp", "&"}', '{"amp", "&amp;"}', { pkg: './' + CE, run: '.' }],
  ['decode: never found', DN + 'decode.go', 'return characters, ok', 'return characters, ok && false', { pkg: './' + DN, run: '.' }],
  ['decode: always found', DN + 'decode.go', 'return characters, ok', 'return characters, ok || true', { pkg: './' + DN, run: '.' }],
  ['decode: a snapshot of the table', DN + 'decode.go', 'characters, ok := characterentities.CharacterEntities[value]', 'characters, ok := snapshot[value]', { pkg: './' + DN, run: '.' }, 'func DecodeNamedCharacterReference', 'var snapshot = func() map[string]string {\n\tm := map[string]string{}\n\tfor k, v := range characterentities.CharacterEntities {\n\t\tm[k] = v\n\t}\n\treturn m\n}()\n\nfunc DecodeNamedCharacterReference'],

  ['jsvalue: dates keep their fraction', JV + 'builtins.go', '\tt = math.Trunc(t)\n', '', jsvalueTests],
  ['jsvalue: dates keep -0', JV + 'builtins.go', '\tif t == 0 {\n\t\tt = 0 // +0, also for -0\n\t}\n', '', jsvalueTests],
  ['jsvalue: dates end before 8.64e15', JV + 'builtins.go', 'math.Abs(t) > 8.64e15', 'math.Abs(t) >= 8.64e15', dequalTests],
  ['jsvalue: dates end before 8.64e15 (TimeClip test)', JV + 'builtins.go', 'math.Abs(t) > 8.64e15', 'math.Abs(t) >= 8.64e15', jsvalueTests],
  ['jsvalue: NaN is not a key', JV + 'builtins.go', 'return x == y || (math.IsNaN(x) && math.IsNaN(y))', 'return x == y', dequalTests],
  ['jsvalue: funcs by code, not by closure', JV + 'identity.go', '\t\ttype eface struct{ typ, data unsafe.Pointer }\n\t\treturn (*eface)(unsafe.Pointer(&a)).data == (*eface)(unsafe.Pointer(&b)).data', '\t\treturn ra.Pointer() == rb.Pointer()', dequalTests],
  ['jsvalue: funcs by code, not by closure (identity test)', JV + 'identity.go', '\t\ttype eface struct{ typ, data unsafe.Pointer }\n\t\treturn (*eface)(unsafe.Pointer(&a)).data == (*eface)(unsafe.Pointer(&b)).data', '\t\treturn ra.Pointer() == rb.Pointer()', identityTests],
  ['jsvalue: keys that == cannot compare make it panic', JV + 'identity.go', 'if ra.Comparable() && rb.Comparable() {', 'if ra.Type().Comparable() {', jsvalueTests],
  ['jsvalue: a value that == cannot compare is never the same', JV + 'identity.go', '\treturn sameParts(addressable(ra), addressable(rb))\n}', '\treturn false\n}', identityTests],
  ['jsvalue: func parts always the same', JV + 'identity.go', '\tcase reflect.Func:\n\t\treturn funcObject(x) == funcObject(y)\n', '\tcase reflect.Func:\n\t\treturn true\n', identityTests],
  ['jsvalue: a func part by its code', JV + 'identity.go', '\treturn *(*unsafe.Pointer)(v.Addr().UnsafePointer())\n', '\treturn v.UnsafePointer()\n', identityTests],
  ['jsvalue: an interface part in a field not exported read as it is', JV + 'identity.go', '\t\tex, ey := exported(x).Elem(), exported(y).Elem()', '\t\tex, ey := x.Elem(), y.Elem()', identityTests],
  ['jsvalue: slice parts by their address alone', JV + 'identity.go', '\t\treturn x.Pointer() == y.Pointer() && x.Len() == y.Len()', '\t\treturn x.Pointer() == y.Pointer()', identityTests],
  ['jsvalue: interface parts by their type alone', JV + 'identity.go', '\t\treturn ex.Type() == ey.Type() && sameParts(addressable(ex), addressable(ey))', '\t\treturn ex.Type() == ey.Type()', identityTests],
  ['jsvalue: nil interface parts never the same', JV + 'identity.go', '\t\t\treturn x.IsNil() && y.IsNil()', '\t\t\treturn false', identityTests],
  ['jsvalue: struct fields not compared', JV + 'identity.go', '\t\t\tif !sameParts(x.Field(i), y.Field(i)) && x.Type().Field(i).Name != "_" {', '\t\t\tif false {', identityTests],
  ['jsvalue: blank fields compared', JV + 'identity.go', '\t\t\tif !sameParts(x.Field(i), y.Field(i)) && x.Type().Field(i).Name != "_" {', '\t\t\tif !sameParts(x.Field(i), y.Field(i)) {', identityTests],
  ['jsvalue: array elements not compared', JV + 'identity.go', '\t\t\tif !sameParts(x.Index(i), y.Index(i)) {', '\t\t\tif false {', identityTests],
  ['jsvalue: a value that == compares is not itself when it holds a NaN', JV + 'identity.go', '\t\tif !holdsNaN(a) {\n\t\t\treturn false\n\t\t}\n', '\t\treturn false\n', identityTests],
  ['jsvalue: a value that holds no NaN is the same as any other of its type', JV + 'identity.go', '\t\tif !holdsNaN(a) {\n\t\t\treturn false\n\t\t}\n', '\t\tif !holdsNaN(a) {\n\t\t\treturn true\n\t\t}\n', identityTests],
  ['jsvalue: a NaN part is not the same as a NaN', JV + 'identity.go', 'return x == y || (x != x && y != y) }', 'return x == y }', identityTests],
  ['jsvalue: a NaN part is the same as any number', JV + 'identity.go', 'return x == y || (x != x && y != y) }', 'return x == y || x != x || y != y }', identityTests],
  ['jsvalue: float parts by ==', JV + 'identity.go', '\tcase reflect.Float32, reflect.Float64:\n\t\treturn sameFloat(x.Float(), y.Float())\n', '', identityTests],
  ['jsvalue: complex parts by ==', JV + 'identity.go', '\tcase reflect.Complex64, reflect.Complex128:\n\t\tcx, cy := x.Complex(), y.Complex()\n\t\treturn sameFloat(real(cx), real(cy)) && sameFloat(imag(cx), imag(cy))\n', '', identityTests],
  ['jsvalue: complex parts by their real part alone', JV + 'identity.go', '\t\treturn sameFloat(real(cx), real(cy)) && sameFloat(imag(cx), imag(cy))', '\t\treturn sameFloat(real(cx), real(cy))', identityTests],
  ['jsvalue: complex parts by their imaginary part alone', JV + 'identity.go', '\t\treturn sameFloat(real(cx), real(cy)) && sameFloat(imag(cx), imag(cy))', '\t\treturn sameFloat(imag(cx), imag(cy))', identityTests],
  ['jsvalue: slices by their address alone', JV + 'identity.go', '\t\treturn ra.Pointer() == rb.Pointer() && ra.Len() == rb.Len()', '\t\treturn ra.Pointer() == rb.Pointer()', identityTests],
  ['jsvalue: slices by their length alone', JV + 'identity.go', '\t\treturn ra.Pointer() == rb.Pointer() && ra.Len() == rb.Len()', '\t\treturn ra.Len() == rb.Len()', identityTests],
  ['jsvalue: maps, pointers and channels always the same', JV + 'identity.go', '\tcase reflect.Map, reflect.Pointer, reflect.Chan, reflect.UnsafePointer:\n\t\treturn ra.Pointer() == rb.Pointer()', '\tcase reflect.Map, reflect.Pointer, reflect.Chan, reflect.UnsafePointer:\n\t\treturn true', identityTests],
  ['jsvalue: values of two types compared', JV + 'identity.go', '\tif ra.Type() != rb.Type() {\n\t\treturn false\n\t}\n', '', identityTests],
  ['jsvalue: nil is the same as any value', JV + 'identity.go', '\t\treturn !ra.IsValid() && !rb.IsValid()', '\t\treturn true', identityTests],
  ['jsvalue: a function is no number, whatever its string', JV + 'jsvalue.go', 'if t := TypeOf(v); IsArray(v) || t == "object" || t == "function" {', 'if t := TypeOf(v); IsArray(v) || t == "object" {', numberTests],
  ['jsvalue: a separator of bytes ignored', JV + 'jsvalue.go', '\t\t\tout.WriteString(sep)\n', '\t\t\tout.WriteString(",")\n', joinTests],
  ['jsvalue: a byte as its character', JV + 'jsvalue.go', '\t\tout.WriteString(strconv.Itoa(int(x)))', '\t\tout.WriteByte(x)', joinTests],
  ['jsvalue: bytes as "[object Object]" (join test)', JV + 'jsvalue.go', '\tcase []byte:\n\t\treturn joinBytes(x, ",")\n', '', joinTests],
  ['jsvalue: -0 stored as -0', JV + 'builtins.go', 'if f := Float(v); f == 0 && math.Signbit(f) {', 'if f := Float(v); false && f == 0 && math.Signbit(f) {', jsvalueTests],
  ['jsvalue: a key set again moves last', JV + 'builtins.go', '\tif i := m.find(key); i >= 0 {\n\t\tm.values[i] = value\n\t\treturn m\n\t}\n', '\tm.Delete(key)\n', jsvalueTests],
  ['jsvalue: a missing key reads null', JV + 'builtins.go', '\t\treturn m.values[i]\n\t}\n\treturn Undefined{}', '\t\treturn m.values[i]\n\t}\n\treturn nil', dequalTests],
  ['jsvalue: a Set keeps duplicates', JV + 'builtins.go', '\tif s.find(v) < 0 {\n\t\ts.items = append(s.items, normalizeZero(v))\n\t}', '\ts.items = append(s.items, normalizeZero(v))', jsvalueTests],
  ['jsvalue: Int16Array unsigned', JV + 'builtins.go', 'return float64(int16(binary.LittleEndian.Uint16(b)))', 'return float64(binary.LittleEndian.Uint16(b))', jsvalueTests],
  ['jsvalue: Float16 subnormals one step small', JV + 'builtins.go', 'math.Ldexp(frac, -24)', 'math.Ldexp(frac, -25)', jsvalueTests],
  ['jsvalue: Float16 without its sign', JV + 'builtins.go', '\tif h&0x8000 != 0 {\n\t\tv = -v\n\t}\n', '', jsvalueTests],
  ['jsvalue: byteLength is length', JV + 'builtins.go', 'func (a *TypedArray) ByteLength() int { return a.length * a.kind.BytesPerElement() }', 'func (a *TypedArray) ByteLength() int { return a.length }', jsvalueTests],
  ['jsvalue: getInt8 ignores the offset', JV + 'builtins.go', 'return int8(v.buffer.data[v.byteOffset+i])', 'return int8(v.buffer.data[i])', dequalTests],
  ['jsvalue: typed array length checked before the offset alignment', JV + 'builtins.go', '\tif byteOffset%size != 0 {', '\tif len(length) > 0 && length[0] < 0 {\n\t\tpanic(&RangeError{Message: "Invalid typed array length: " + strconv.Itoa(length[0])})\n\t}\n\tif byteOffset%size != 0 {', jsvalueTests],
  ['jsvalue: dates round to the nearest millisecond', JV + 'builtins.go', '\tt = math.Trunc(t)\n', '\tt = math.Round(t)\n', jsvalueTests],
  ['jsvalue: getInt8 reads unsigned', JV + 'builtins.go', 'func (v *DataView) GetInt8(i int) int8 {', 'func (v *DataView) GetInt8(i int) uint8 {', jsvalueTests, 'return int8(v.buffer.data[v.byteOffset+i])', 'return v.buffer.data[v.byteOffset+i]'],
  ['jsvalue: Map.Delete leaves the value', JV + 'builtins.go', '\tm.values = append(m.values[:i:i], m.values[i+1:]...)\n', '', jsvalueTests],
  ['jsvalue: BigInt keys by pointer', JV + 'builtins.go', '\t\treturn ok && x.Cmp(y) == 0\n\tcase Symbol:', '\t\treturn ok && x == y\n\tcase Symbol:', jsvalueTests],
  ['jsvalue: every symbol the same key', JV + 'builtins.go', '\t\ty, ok := b.(Symbol)\n\t\treturn ok && x == y', '\t\t_, ok := b.(Symbol)\n\t\treturn ok', jsvalueTests],
  ['jsvalue: every symbol the same key (dequal)', JV + 'builtins.go', '\t\ty, ok := b.(Symbol)\n\t\treturn ok && x == y', '\t\t_, ok := b.(Symbol)\n\t\treturn ok', dequalTests],
  ['jsvalue: Uint16Array big-endian', JV + 'builtins.go', '\tcase Uint16Array:\n\t\treturn float64(binary.LittleEndian.Uint16(b))', '\tcase Uint16Array:\n\t\treturn float64(binary.BigEndian.Uint16(b))', jsvalueTests],
  ['jsvalue: BigUint64Array read signed', JV + 'builtins.go', 'return new(big.Int).SetUint64(binary.LittleEndian.Uint64(b))', 'return big.NewInt(int64(binary.LittleEndian.Uint64(b)))', jsvalueTests],
  ['jsvalue: a DataView may pass the end of its buffer by one', JV + 'builtins.go', 'if byteLength[0] < 0 || byteLength[0] > n {', 'if byteLength[0] < 0 || byteLength[0] > n+1 {', jsvalueTests],
  ['jsvalue: a DataView length added to its offset (wraps)', JV + 'builtins.go', 'if byteLength[0] < 0 || byteLength[0] > n {', 'if byteLength[0] < 0 || byteOffset+byteLength[0] > buffer.ByteLength() {', jsvalueTests],
  ['jsvalue: an offset past 2^53-1 reaches the alignment check', JV + 'builtins.go', '\tif !isIndex(byteOffset) {', '\tif byteOffset < 0 {', jsvalueTests],
  ['jsvalue: numbers in the messages cut to 32 bits', JV + 'builtins.go', 'func indexString(n int) string { return jsnum.String(float64(n)) }', 'func indexString(n int) string { return jsnum.String(float64(int32(n))) }', jsvalueTests],
  ['jsvalue: String(map) is [object Object]', JV + 'jsvalue.go', '\t\treturn "[object Map]"', '\t\treturn "[object Object]"', jsvalueTests],
  ['jsvalue: String(typed array) is [object Object]', JV + 'jsvalue.go', '\t\treturn x.join(",") // %TypedArray%.prototype.toString is Array.prototype.toString', '\t\treturn "[object Object]"', jsvalueTests],
  ['jsvalue: String(typed array) in devlop\'s messages', JV + 'jsvalue.go', '\t\treturn x.join(",") // %TypedArray%.prototype.toString is Array.prototype.toString', '\t\treturn "[object Object]"', devlopTests],

  ['jsops: the own constructor ignored', OPS + 'jsops.go', '\t\tif c, ok := x.Lookup("constructor"); ok {\n\t\t\treturn c\n\t\t}\n', '', dequalTests],
  ['jsops: one constructor for every typed array', OPS + 'jsops.go', 'return typedArrays[x.Kind()]', 'return typedArrays[jsvalue.Uint8Array]', dequalTests],
  ['jsops: TypeError is Error', OPS + 'jsops.go', '\tcase *jsvalue.TypeError:\n\t\treturn TypeError', '\tcase *jsvalue.TypeError:\n\t\treturn Error', dequalTests],
  ['jsops: a typed array has no own elements', OPS + 'jsops.go', '\tcase *jsvalue.TypedArray:\n\t\t_, ok := elementIndex(x, k)\n\t\treturn ok\n\t}\n\tpanic(unsupported(v))\n}\n\n// In', '\tcase *jsvalue.TypedArray:\n\t\treturn false\n\t}\n\tpanic(unsupported(v))\n}\n\n// In', dequalTests],
  ['jsops: errors have their message as a key', OPS + 'jsops.go', '\tcase *jsvalue.Error, *jsvalue.TypeError, *jsvalue.RangeError, *jsvalue.Map,', '\tcase *jsvalue.Error:\n\t\treturn []string{"message"}\n\tcase *jsvalue.TypeError, *jsvalue.RangeError, *jsvalue.Map,', dequalTests],
  ['jsops: typeof a function is object', OPS + 'jsops.go', 'func IsObjectType(v any) bool { return jsvalue.TypeOf(v) == "object" }', 'func IsObjectType(v any) bool { t := jsvalue.TypeOf(v); return t == "object" || t == "function" }', dequalTests],
  ['jsops: depth bound off by one', OPS + 'jsops.go', 'if depth >= MaxDepth {', 'if depth > MaxDepth {', dequalTests],
  ['jsops: depth bound one short', OPS + 'jsops.go', 'if depth >= MaxDepth {', 'if depth >= MaxDepth-1 {', dequalTests],
  ['jsops: depth bound at 5,000', OPS + 'jsops.go', 'const MaxDepth = 25000', 'const MaxDepth = 5000', dequalTests],

  ['dequal: no Date branch', DQ + 'dequal.go', 'if is(ctor, jsops.Date) {', 'if false {', dequalTests],
  ['dequal: RegExps by source only', DQ + 'dequal.go', 'return foo.(*jsvalue.RegExp).String() == bar.(*jsvalue.RegExp).String()', 'return foo.(*jsvalue.RegExp).Source == bar.(*jsvalue.RegExp).Source', dequalTests],
  ['dequal: arrays without their first element', DQ + 'dequal.go', 'if n < 0 || !dequal(fa[n], ba[n], depth) {', 'if n < 1 || !dequal(fa[n], ba[n], depth) {', dequalTests],
  ['dequal: arrays from the first element', DQ + 'dequal.go', 'if n < 0 || !dequal(fa[n], ba[n], depth) {', 'if n < 0 || !dequal(fa[len(fa)-1-n], ba[len(ba)-1-n], depth) || false {', dequalTests],
  ['dequal: Sets of any size', DQ + 'dequal.go', 'if fs.Size() != bs.Size() {', 'if false {', dequalTests],
  ['dequal: find for falsy elements too', DQ + 'dequal.go', 'if jsvalue.Truthy(tmp) && jsops.IsObjectType(tmp) {\n\t\t\t\t\t\ttmp = find(bs, tmp, depth)', 'if jsops.IsObjectType(tmp) {\n\t\t\t\t\t\ttmp = find(bs, tmp, depth)', dequalTests],
  ['dequal: find compares the other way round', DQ + 'dequal.go', 'if dequal(key, tar, depth) {', 'if dequal(tar, key, depth) {', dequalTests],
  ['dequal: find returns the last match', DQ + 'dequal.go', '\tfor _, key := range keys {\n\t\tif dequal(key, tar, depth) {\n\t\t\treturn key\n\t\t}\n\t}\n\treturn jsvalue.Undefined{}', '\tvar found any = jsvalue.Undefined{}\n\tfor _, key := range keys {\n\t\tif dequal(key, tar, depth) {\n\t\t\tfound = key\n\t\t}\n\t}\n\treturn found', dequalTests],
  ['dequal: find for every truthy Map key', DQ + 'dequal.go', 'if jsvalue.Truthy(tmp) && jsops.IsObjectType(tmp) {\n\t\t\t\t\t\ttmp = find(bm', 'if jsvalue.Truthy(tmp) {\n\t\t\t\t\t\ttmp = find(bm', dequalTests],
  ['dequal: Maps of any size', DQ + 'dequal.go', 'if fm.Size() != bm.Size() {', 'if false {', dequalTests],
  ['dequal: Map values read with the key itself', DQ + 'dequal.go', 'if !dequal(values[i], bm.Get(tmp), depth) {', 'if !dequal(values[i], bm.Get(fm.Keys()[i]), depth) {', dequalTests],
  ['dequal: Map keys not looked up', DQ + 'dequal.go', 'tmp = find(bm, tmp, depth)\n\t\t\t\t\t\tif !jsvalue.Truthy(tmp) {\n\t\t\t\t\t\t\treturn false\n\t\t\t\t\t\t}', 'tmp = find(bm, tmp, depth)', dequalTests],
  ['dequal: ArrayBuffers by length only', DQ + 'dequal.go', 'if is(ctor, jsops.ArrayBuffer) {\n\t\t\t\tfoo = jsvalue.NewTypedArray(jsvalue.Uint8Array, foo.(*jsvalue.ArrayBuffer), 0)\n\t\t\t\tbar = jsvalue.NewTypedArray(jsvalue.Uint8Array, bar.(*jsvalue.ArrayBuffer), 0)\n\t\t\t}', 'if is(ctor, jsops.ArrayBuffer) {\n\t\t\t\treturn foo.(*jsvalue.ArrayBuffer).ByteLength() == bar.(*jsvalue.ArrayBuffer).ByteLength()\n\t\t\t}', dequalTests],
  ['dequal: DataViews by length only', DQ + 'dequal.go', 'if n < 0 || fv.GetInt8(n) != bv.GetInt8(n) {', 'if n < 0 {', dequalTests],
  ['dequal: typed arrays by SameValueZero', DQ + 'dequal.go', 'if n < 0 || !js.Same(jsops.Index(foo, n), jsops.Index(bar, n)) {', 'if n < 0 || !(js.Same(jsops.Index(foo, n), jsops.Index(bar, n)) || jsops.IsNaN(jsops.Index(foo, n)) && jsops.IsNaN(jsops.Index(bar, n))) {', dequalTests],
  ['dequal: no typed-array branch', DQ + 'dequal.go', 'if jsops.IsView(foo) {', 'if false {', dequalTests],
  ['dequal: own keys not counted', DQ + 'dequal.go', '\t\t\t\t\t\tn++\n', '', dequalTests],
  ['dequal: the other side need not own the key', DQ + 'dequal.go', '\t\t\t\t\t\tif !jsops.HasOwn(bar, k) {\n\t\t\t\t\t\t\treturn false\n\t\t\t\t\t\t}\n', '', dequalTests],
  ['dequal: NaN equals anything', DQ + 'dequal.go', 'return jsops.IsNaN(foo) && jsops.IsNaN(bar)', 'return jsops.IsNaN(foo) || jsops.IsNaN(bar)', dequalTests],
  ['dequal: no identity shortcut', DQ + 'dequal.go', '\tif js.Same(foo, bar) {\n\t\treturn true\n\t}\n', '', dequalTests],
  ['dequal: the final NaN test answers false', DQ + 'dequal.go', 'return jsops.IsNaN(foo) && jsops.IsNaN(bar)', 'return false', dequalTests],
  ['dequal: constructors compared with SameValueZero', DQ + 'dequal.go', 'if js.Same(ctor, jsops.ConstructorOf(bar)) {', 'if js.Same(ctor, jsops.ConstructorOf(bar)) || (jsops.IsNaN(ctor) && jsops.IsNaN(jsops.ConstructorOf(bar))) {', dequalTests],
  ['dequal: Dates always equal', DQ + 'dequal.go', 'return js.Same(foo.(*jsvalue.Date).GetTime(), bar.(*jsvalue.Date).GetTime())', 'return true', dequalTests],
  ['dequal: element 0 of an array not compared', DQ + 'dequal.go', 'if n < 0 || !dequal(fa[n], ba[n], depth) {', 'if n < 0 || (n > 0 && !dequal(fa[n], ba[n], depth)) {', dequalTests],
  ['dequal: array elements compared the other way round', DQ + 'dequal.go', 'if n < 0 || !dequal(fa[n], ba[n], depth) {', 'if n < 0 || !dequal(ba[n], fa[n], depth) {', dequalTests],
  ['dequal: a Set element that find misses is no mismatch', DQ + 'dequal.go', 'tmp = find(bs, tmp, depth)\n\t\t\t\t\t\tif !jsvalue.Truthy(tmp) {\n\t\t\t\t\t\t\treturn false\n\t\t\t\t\t\t}', 'tmp = find(bs, tmp, depth)', dequalTests],
  ['dequal: Sets without has()', DQ + 'dequal.go', '\t\t\t\t\tif !bs.Has(tmp) {\n\t\t\t\t\t\treturn false\n\t\t\t\t\t}\n', '', dequalTests],
  ['dequal: Map values compared the other way round', DQ + 'dequal.go', 'if !dequal(values[i], bm.Get(tmp), depth) {', 'if !dequal(bm.Get(tmp), values[i], depth) {', dequalTests],
  ['dequal: byte 0 of a DataView not compared', DQ + 'dequal.go', 'if n < 0 || fv.GetInt8(n) != bv.GetInt8(n) {', 'if n < 0 || (n > 0 && fv.GetInt8(n) != bv.GetInt8(n)) {', dequalTests],
  ['dequal: the last byte of a DataView not compared', DQ + 'dequal.go', '\t\t\t\tn := fv.ByteLength()\n\t\t\t\tif n == bv.ByteLength() {', '\t\t\t\tn := fv.ByteLength()\n\t\t\t\tif n == bv.ByteLength() {\n\t\t\t\t\tif n > 0 {\n\t\t\t\t\t\tn--\n\t\t\t\t\t}', dequalTests],
  ['dequal: element 0 of a typed array not compared', DQ + 'dequal.go', 'if n < 0 || !js.Same(jsops.Index(foo, n), jsops.Index(bar, n)) {', 'if n < 0 || (n > 0 && !js.Same(jsops.Index(foo, n), jsops.Index(bar, n))) {', dequalTests],
  ['dequal: object values compared the other way round', DQ + 'dequal.go', '!dequal(jsops.Get(foo, k), jsops.Get(bar, k), depth)', '!dequal(jsops.Get(bar, k), jsops.Get(foo, k), depth)', dequalTests],
  ['dequal: keys the other side has besides not counted', DQ + 'dequal.go', 'return len(jsops.Keys(bar)) == n', 'return len(jsops.Keys(bar)) >= 0', dequalTests],

  ['lite: arrays without their first element', LT + 'lite.go', 'if n < 0 || !dequal(fa[n], ba[n], depth) {', 'if n < 1 || !dequal(fa[n], ba[n], depth) {', dequalTests],
  ['lite: own keys not counted', LT + 'lite.go', '\t\t\t\t\t\tn++\n', '', dequalTests],
  ['lite: the other side need not own the key', LT + 'lite.go', '\t\t\t\t\t\tif !jsops.HasOwn(bar, k) {\n\t\t\t\t\t\t\treturn false\n\t\t\t\t\t\t}\n', '', dequalTests],
  ['lite: NaN equals anything', LT + 'lite.go', 'return jsops.IsNaN(foo) && jsops.IsNaN(bar)', 'return jsops.IsNaN(foo) || jsops.IsNaN(bar)', dequalTests],
  ['lite: RegExps by source only', LT + 'lite.go', 'return foo.(*jsvalue.RegExp).String() == bar.(*jsvalue.RegExp).String()', 'return foo.(*jsvalue.RegExp).Source == bar.(*jsvalue.RegExp).Source', dequalTests],
  ['lite: no Date branch', LT + 'lite.go', 'if is(ctor, jsops.Date) {', 'if false {', dequalTests],
  ['lite: the final NaN test answers false', LT + 'lite.go', 'return jsops.IsNaN(foo) && jsops.IsNaN(bar)', 'return false', dequalTests],
  ['lite: element 0 of an array not compared', LT + 'lite.go', 'if n < 0 || !dequal(fa[n], ba[n], depth) {', 'if n < 0 || (n > 0 && !dequal(fa[n], ba[n], depth)) {', dequalTests],
  ['lite: keys the other side has besides not counted', LT + 'lite.go', 'return len(jsops.Keys(bar)) == n', 'return len(jsops.Keys(bar)) >= 0', dequalTests],
  ['lite: array elements compared the other way round', LT + 'lite.go', 'if n < 0 || !dequal(fa[n], ba[n], depth) {', 'if n < 0 || !dequal(ba[n], fa[n], depth) {', dequalTests],
  ['lite: object values compared the other way round', LT + 'lite.go', '!dequal(jsops.Get(foo, k), jsops.Get(bar, k), depth)', '!dequal(jsops.Get(bar, k), jsops.Get(foo, k), depth)', dequalTests],
  ['lite: constructors compared with SameValueZero', LT + 'lite.go', 'if js.Same(ctor, jsops.ConstructorOf(bar)) {', 'if js.Same(ctor, jsops.ConstructorOf(bar)) || (jsops.IsNaN(ctor) && jsops.IsNaN(jsops.ConstructorOf(bar))) {', dequalTests],

  ['devlop: ok tests for nil only', DV + 'development.go', 'assert(jsvalue.Truthy(value), false, true,', 'assert(value != nil, false, true,', devlopTests],
  ['devlop: every message generated', DV + 'development.go', 'Generated: !jsvalue.Truthy(userMessage),', 'Generated: true,', devlopTests],
  ['devlop: an Error message not thrown as it is', DV + 'development.go', '\tif _, isError := userMessage.(error); isError && !jsvalue.IsNull(userMessage) {\n\t\tpanic(userMessage) // userMessage instanceof Error\n\t}\n', '', devlopTests],
  ['devlop: messages by fmt', DV + 'development.go', 'text = jsvalue.ToString(userMessage)', 'text = fmt.Sprint(userMessage)', devlopTests],
  ['devlop: unreachable says unreachable', DV + 'development.go', '"ok", "Unreachable", message)', '"ok", "unreachable", message)', devlopTests],
  ['devlop: equal is operator ok', DV + 'development.go', 'actual, expected, "equal",', 'actual, expected, "ok",', devlopTests],
  ['devlop: equal compares with ===', DV + 'development.go', 'assert(dequal.Dequal(actual, expected),', 'assert(dequal.Dequal(actual, expected) && actual == expected,', devlopTests],
  ['devlop: the empty code printed', DV + 'development.go', 'if len(code) > 0 && code[0] != "" {', 'if len(code) > 0 {', devlopTests],
  ['devlop: codes not shared', DV + 'development.go', 'skip := len(code) > 0 && codesWarned.set[code[0]]', 'skip := false', devlopTests],
  ['devlop: the empty code not remembered', DV + 'development.go', 'if !skip && len(code) > 0 {', 'if !skip && len(code) > 0 && code[0] != "" {', devlopTests],
  ['devlop: a warning on every call', DV + 'development.go', '\t\tfirst := !warned\n\t\twarned = true\n', '\t\tfirst := true\n\t\t_ = warned\n', devlopTests],
  ['devlop: a colon after an empty message', DV + 'development.go', '\tif message != "" {\n\t\theader += ": " + message\n\t}', '\theader += ": " + message', devlopTests],
  ['devlop: no stack frames', DV + 'development.go', '\t\tfmt.Fprintf(&stack, "\\n    at %s (%s:%d)", f.Function, f.File, f.Line)\n', '\t\t_ = f\n', devlopTests],
  ['devlop: a null function called without a TypeError', DV + 'development.go', '\t\tif value.IsNil() {', '\t\tif false {', devlopTests],
  ['devlop: actual and expected swapped', DV + 'development.go', 'assert(dequal.Dequal(actual, expected), actual, expected, "equal",', 'assert(dequal.Dequal(actual, expected), expected, actual, "equal",', devlopTests],
  ['devlop: ok reports the value as actual', DV + 'development.go', 'assert(jsvalue.Truthy(value), false, true, "ok", "Expected value to be truthy", message)', 'assert(jsvalue.Truthy(value), value, true, "ok", "Expected value to be truthy", message)', devlopTests],
  ['devlop: the name is AssertionError', DV + 'development.go', 'Name:      "Assertion",', 'Name:      "AssertionError",', devlopTests],
  ['devlop: the code is ERR_ASSERT', DV + 'development.go', 'Code:      "ERR_ASSERTION",', 'Code:      "ERR_ASSERT",', devlopTests],
  ['devlop: a nil pointer of an error type thrown as the message', DV + 'development.go', 'if _, isError := userMessage.(error); isError && !jsvalue.IsNull(userMessage) {', 'if _, isError := userMessage.(error); isError {', devlopTests],
  ['devlop: equal swallows what dequal throws', DV + 'development.go', 'func developmentEqual(actual, expected any, message []any) {\n', 'func developmentEqual(actual, expected any, message []any) {\n\tdefer func() {\n\t\tif r := recover(); r != nil {\n\t\t\tif _, ok := r.(*jsvalue.RangeError); !ok {\n\t\t\t\tpanic(r)\n\t\t\t}\n\t\t}\n\t}()\n', devlopTests],
  ['devlop: the stack starts one frame early', DV + 'development.go', 'runtime.Callers(2, pcs)', 'runtime.Callers(1, pcs)', devlopTests],
  ['devlop: the stack starts one frame late', DV + 'development.go', 'runtime.Callers(2, pcs)', 'runtime.Callers(3, pcs)', devlopTests],
  ['devlop: eleven stack frames', DV + 'development.go', 'const stackTraceLimit = 10', 'const stackTraceLimit = 11', devlopTests],
  ['devlop: the name property is DeprecationError', DV + 'development.go', '{Key: "name", Value: "DeprecationWarning"},', '{Key: "name", Value: "DeprecationError"},', devlopTests],
  ['devlop: codes survive a module reset', DV + 'development.go', '\t\tcodesWarned.set = nil\n', '', devlopTests],
  ['devlop: a code stays warned for when ConsoleError panics', DV + 'development.go', 'if !written && len(code) > 0 {', 'if !written && len(code) > 0 && false {', devlopTests],
  ['devlop: a null function is returned as it is', DV + 'development.go', '\tvar mu sync.Mutex\n\twarned := false\n', '\tif value.IsNil() {\n\t\treturn fn\n\t}\n\tvar mu sync.Mutex\n\twarned := false\n', devlopTests],
  ['devlop: the wrapper drops what the func returns', DV + 'development.go', '\t\treturn value.Call(args)\n', '\t\tvalue.Call(args)\n\t\tout := make([]reflect.Value, value.Type().NumOut())\n\t\tfor i := range out {\n\t\t\tout[i] = reflect.Zero(value.Type().Out(i))\n\t\t}\n\t\treturn out\n', devlopTests],
  ['devlop: the default ok asserts', DV + 'devlop.go', 'func defaultOk(value any, message []any) {}', 'func defaultOk(value any, message []any) { developmentOk(value, message) }', devlopTests],
  ['devlop: the default deprecate wraps', DV + 'devlop.go', 'func defaultDeprecate[F any](fn F) F { return fn }', 'func defaultDeprecate[F any](fn F) F { return developmentDeprecate(fn, "", nil) }', devlopTests],
  ['devlop: Development true by default', DV + 'condition_default.go', 'const Development = false', 'const Development = true', { pkg: './' + DV, run: 'TestDispatch' }],
  ['devlop: Development false with the tag', DV + 'condition_development.go', 'const Development = true', 'const Development = false', { pkg: './' + DV, run: 'TestDispatch', tags: 'npmgo_development' }],
  ['devlop: exported Ok always the default build', DV + 'devlop.go', '\tif Development {\n\t\tdevelopmentOk(value, message)', '\tif false {\n\t\tdevelopmentOk(value, message)', { pkg: './' + DV, run: 'TestDispatch', tags: 'npmgo_development' }],
];

const only = process.argv[2] && new RegExp(process.argv[2]);
let failures = 0;
let caught = 0;
let ran = 0;
for (const [name, file, from, to, tests, from2, to2] of M) {
  if (only && !only.test(name)) continue;
  ran++;
  const full = path.join(root, file);
  const src = fs.readFileSync(full, 'utf8').replace(/\r\n/g, '\n');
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
      const args = ['test', tests.pkg, '-run', tests.run, '-count=1', '-timeout=300s'];
      if (tests.tags) args.splice(1, 0, '-tags', tests.tags);
      const r = spawnSync('go', args, { cwd: root, encoding: 'utf8' });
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
