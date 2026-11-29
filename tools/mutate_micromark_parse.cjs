// Mutation check of the parity tests of micromark (parse, preprocess, postprocess and the tokenizer), of
// micromark-core-commonmark, of the micromark-factory-* packages and of micromark-util-subtokenize's subtokenize, which
// pkgs/micromark's tests run: applies each deliberate change below, runs pkgs/micromark's tests (and the changed
// package's own, when it has any) under the default build and, when they pass, under the development one
// (-tags npmgo_development), and restores the file with `git checkout -- <file>`. Every mutation should make a test
// fail ("caught").
//
// Run from the repository root, on a clean tree (it refuses otherwise, since it restores files from git):
//   node tools/mutate_micromark_parse.cjs [pattern]
// With an argument, only the mutations whose description matches that regular expression run. With the environment
// variable MUTATE_CHECK=1, it only checks that each change applies (its text is found), without running tests.
// It exits with status 1 when a mutation survives, does not apply or does not build.
//
// The changes in EQUIVALENT cannot be told from the original by any input of the Go API, and the tool applies them too
// and requires that each survives (so that the claim is checked, not only made):
//   - tokenizer: a construct with a resolveAll added to the tokenizer's list again. micromark-util-resolve-all calls
//     each resolver once, however many constructs have it;
//   - tokenizer: the initial construct's result not added at the end. It has no resolve or resolveTo, its resolveAll is
//     already in the list, and the development build's assert there (the last event is an exit) cannot fail, as
//     consuming the end asserts the same before it;
//   - tokenizer: the events past a new length not cleared. Nothing reads past the length of the events;
//   - flow: atBlankEnding not resetting the current construct. A blank line is tried first on each line, after the
//     reset at the end of the line before (or at the start), and blankLine is partial, which does not set it;
//   - labelEnd: an index of 0 tested as found (`open >= 0`, `close >= 0`, where the original tests `open` and `close`
//     for truth). 0 is the last index the loop visits, so it is never tested;
//   - document: writeToChild not giving the chunk token its previous. flowStart gives it when it enters the token, and
//     the previous chunk does not change before the token is written.
//
// Three changes that give the same events and texts are told apart by the development build's debug lines, which
// show the states of each attempt, and are mutations: htmlText tried before autolink and characterEscape before
// hardBreakEscape (each pair never takes the same text), and a named character reference one character longer (none
// is longer than 31 characters, so the original only fails on it one character sooner).
//
// One change was listed as equivalent and is a mutation: restore copying the stored point into the current one
// instead of making the stored one current. The two differ when one attempt is restored twice with a consume in
// between (the original then stays where the consume put it), which the core constructs never do but a construct of
// an extension can, in the default build: it says nok, consumes, and says nok again (the misuse nokConsumeNok).
'use strict';
const fs = require('fs');
const path = require('path');
const { spawnSync } = require('child_process');

const root = process.cwd();
const status = spawnSync('git', ['status', '--porcelain'], { cwd: root, encoding: 'utf8' });
if (status.status !== 0) throw new Error('git status failed: ' + status.stderr);
if (status.stdout.trim() !== '') throw new Error('the working tree is not clean: commit or set aside your changes first');

const T = 'pkgs/micromark/createtokenizer.go';
const DOC = 'pkgs/micromark/initializedocument.go';
const FLOW = 'pkgs/micromark/initializeflow.go';
const CONT = 'pkgs/micromark/initializecontent.go';
const TEXT = 'pkgs/micromark/initializetext.go';
const PRE = 'pkgs/micromark/preprocess.go';
const CONS = 'pkgs/micromark/constructs.go';
const PARSE = 'pkgs/micromark/parse.go';
const POST = 'pkgs/micromark/postprocess.go';
const SUB = 'pkgs/micromark-util-subtokenize/subtokenize.go';
const CC = name => 'pkgs/micromark-core-commonmark/' + name + '.go';
const F = name => 'pkgs/micromark-factory-' + name + '/' + name + '.go';

// The test runs for a change to file: pkgs/micromark's tests, and the package's own when it has tests.
function runs(file) {
  const dir = path.posix.dirname(file);
  const pkgs = ['./pkgs/micromark/'];
  if (dir !== 'pkgs/micromark' && fs.readdirSync(path.join(root, dir)).some(f => f.endsWith('_test.go'))) {
    pkgs.push('./' + dir + '/');
  }
  return pkgs;
}

// [description, file, text to replace (its first occurrence), replacement]
const M = [
  // createtokenizer.go
  ['tokenizer: from.Column not used', T, '\t\tif from.Column != 0 {\n\t\t\tpoint.Column = from.Column\n\t\t}\n', ''],
  ['tokenizer: from.Offset not used', T, '\t\tpoint.Offset = from.Offset\n', ''],
  ['tokenizer: every write is the end', T, 'n == 0 || chunks[n-1].IsString || chunks[n-1].Code != symbol.Codes.Eof', 'n == 0'],
  ['tokenizer: resolveAll not applied at the end', T, '\t\tcontext.Events = micromarkutilresolveall.ResolveAll(resolveAllConstructs, context.Events, context)\n', '\t\t_ = micromarkutilresolveall.ResolveAll\n'],
  ['tokenizer: defineSkip sets the column one more', T, '\t\tcolumnStart[value.Line] = value.Column\n', '\t\tcolumnStart[value.Line] = value.Column + 1\n'],
  ['tokenizer: defineSkip does not move the point', T, '\t\tcolumnStart[value.Line] = value.Column\n\t\taccountForPotentialSkip()\n', '\t\tcolumnStart[value.Line] = value.Column\n'],
  ['tokenizer: no debug line for a passed code', T, '\t\t\tmmDebug.Print("main: passing `%s` to %s", debugCode(code), name)\n', '\t\t\t_ = name\n'],
  ['tokenizer: a state without a name in debug', T, '\t\t\t\tname = state.Name\n', '\t\t\t\tname = ""\n'],
  ['tokenizer: no debug line for a consumed code', T, '\t\t\tmmDebug.Print("consume: `%s`", debugCode(code))\n', ''],
  ['tokenizer: no debug line for an enter', T, '\t\t\tmmDebug.Print("enter: `%s`", typ)\n', ''],
  ['tokenizer: no debug line for a restore', T, '\t\t\t\tmmDebug.Print("position: restore: `%j`", debugPoint(point))\n', ''],
  ['tokenizer: a debug point without its buffer index', T, '\t\t{Key: "_bufferIndex", Value: float64(p.BufferIndex)},\n', ''],
  ['tokenizer: a debug code null as 0', T, '\tif code.IsNull() {\n\t\treturn nil\n\t}\n\treturn code.Value()', '\treturn code.Value()'],
  ['tokenizer: another message when the state is missing', T, 'panic(js.NotAFunction("state"))', 'panic(js.NotAFunction("state()"))'],
  ['tokenizer: no development assert when the state is missing', T, '\t\tassert(state != nil, "expected state")\n', ''],
  ['tokenizer: a carriage return and line feed is one in offset', T, '\t\t\t\tpoint.Offset += 2\n', '\t\t\t\tpoint.Offset++\n'],
  ['tokenizer: the column after a line ending is 0', T, '\t\t\tpoint.Line++\n\t\t\tpoint.Column = 1\n', '\t\t\tpoint.Line++\n\t\t\tpoint.Column = 0\n'],
  ['tokenizer: a virtual space moves the column', T, '\t\t} else if code != symbol.Codes.VirtualSpace {', '\t\t} else {'],
  ['tokenizer: previous not exposed', T, '\t\tcontext.Previous = code\n', ''],
  ['tokenizer: no development assert that the last token is open', T, '\t\t\tdevlop.Ok(open, "expected last token to be open")\n', '\t\t\t_ = open\n'],
  ['tokenizer: enter does not set the start', T, '\t\ttoken.Type = typ\n\t\ttoken.Start = now()\n', '\t\ttoken.Type = typ\n'],
  ['tokenizer: enter does not open the token', T, '\t\t*stack = append(*stack, token)\n', ''],
  ['tokenizer: exit does not set the end', T, '\t\ttoken.End = now()\n', ''],
  ['tokenizer: another message when nothing is open', T, 'panic(js.SetError(jsvalue.Undefined{}, "end"))', 'panic(js.SetError(nil, "end"))'],
  ['tokenizer: no development assert of a matching exit', T, '\t\tassert(typ == token.Type, "expected exit token to match current token")\n', ''],
  ['tokenizer: another message for an empty token', T, '"expected non-empty token (`"+typ+"`)",', '"expected non-empty token",'],
  ['tokenizer: no development assert of an empty type', T, '\t\tassert(len(typ) > 0, "expected non-empty string")\n\t\tif debugEnabled() {\n\t\t\tmmDebug.Print("enter', '\t\tif debugEnabled() {\n\t\t\tmmDebug.Print("enter'],
  ['tokenizer: an attempt does not use its result', T, '\t\taddResult(construct, info.from)\n', ''],
  ['tokenizer: a check keeps what it parsed', T, '\tonsuccessfulcheck = func(_ *Construct, info *info) {\n\t\tinfo.restore()\n\t}', '\tonsuccessfulcheck = func(_ *Construct, info *info) {\n\t}'],
  ['tokenizer: interrupt is an attempt', T, 'Interrupt: constructFactory(onsuccessfulcheck, true),', 'Interrupt: constructFactory(onsuccessfulconstruct, true),'],
  ['tokenizer: interrupt without its field', T, 'Interrupt: constructFactory(onsuccessfulcheck, true),', 'Interrupt: constructFactory(onsuccessfulcheck, false),'],
  ['tokenizer: a record\'s null constructs not tried', T, '\t\t\t\t\t\tall = record.Get("null")\n', ''],
  ['tokenizer: a partial construct is current', T, '\t\t\t\t\tif !c.Partial {\n\t\t\t\t\t\tcontext.CurrentConstruct = c\n\t\t\t\t\t}', '\t\t\t\t\tcontext.CurrentConstruct = c'],
  ['tokenizer: a construct turned off is tried', T, '\t\t\t\t\tif c.Name != "" && disableIncludes(context, c.Name, "context") {', '\t\t\t\t\tif false && c.Name != "" && disableIncludes(context, c.Name, "context") {'],
  ['tokenizer: a nameless construct can be turned off', T, '\t\t\t\t\tif c.Name != "" && disableIncludes(context, c.Name, "context") {', '\t\t\t\t\tif disableIncludes(context, c.Name, "context") {'],
  ['tokenizer: ok does not mark the code consumed', T, '\t\t\t\tassert(code == expected, "expected code")\n\t\t\t\tconsumed = true\n\t\t\t\tonreturn', '\t\t\t\tassert(code == expected, "expected code")\n\t\t\t\tonreturn'],
  ['tokenizer: nok does not restore', T, '\t\t\t\tattemptInfo.restore()\n', ''],
  ['tokenizer: nok skips a construct', T, '\t\t\t\tconstructIndex++\n', '\t\t\t\tconstructIndex += 2\n'],
  ['tokenizer: a Go slice of constructs is not a list', T, '\t\t\t\tif jsvalue.IsArray(constructs) {', '\t\t\t\tif false {'],
  ['tokenizer: an *Array of constructs is not a list', T, '\t\t\tcase *jsvalue.Array:\n\t\t\t\tif c != nil {\n\t\t\t\t\treturn handleListOfConstructs(c)\n\t\t\t\t}', '\t\t\tcase *jsvalue.Array:'],
  ['tokenizer: resolveTo not applied', T, '\t\t\tcontext.Events = construct.ResolveTo(context.Events, context)\n', ''],
  ['tokenizer: resolve not applied', T, '\t\t\tmicromarkutilchunked.Splice(events, from, remove, construct.Resolve(sliceEvents(*events, from), context))\n', '\t\t\t_ = remove\n'],
  ['tokenizer: restore does not restore previous', T, '\t\t\tcontext.Previous = startPrevious\n', '\t\t\t_ = startPrevious\n'],
  ['tokenizer: restore does not restore the current construct', T, '\t\t\tcontext.CurrentConstruct = startCurrentConstruct\n', '\t\t\t_ = startCurrentConstruct\n'],
  ['tokenizer: restore keeps the events', T, '\t\t\tsetEventsLength(context.Events, startEventsIndex)\n', ''],
  ['tokenizer: restore copies the point', T, '\t\t\tpoint = startPoint\n', '\t\t\t*point = *startPoint\n'],
  ['tokenizer: restore keeps the stack', T, '\t\t\tstack = startStack\n', ''],
  ['tokenizer: restore does not account for skips', T, '\t\t\tstack = startStack\n\t\t\taccountForPotentialSkip()\n', '\t\t\tstack = startStack\n'],
  ['tokenizer: a skip at column 2 too', T, 'ok && point.Column < 2 {', 'ok && point.Column < 3 {'],
  ['tokenizer: a skip one column short', T, '\t\t\tpoint.Offset += column - 1\n', '\t\t\tpoint.Offset += column - 2\n'],
  ['tokenizer: a slice within one chunk from its start', T, '"chunks[startIndex]"), startBufferIndex, endBufferIndex)', '"chunks[startIndex]"), 0, endBufferIndex)'],
  ['tokenizer: the head of a slice not cut', T, '\t\t\t\tview[0] = micromarkutiltypes.StringChunk(sliceUnits(head, startBufferIndex, len(head)))\n', '\t\t\t\t_ = head\n'],
  ['tokenizer: the tail of a slice not added', T, '\t\tif endBufferIndex > 0 {', '\t\tif endBufferIndex > 0 && false {'],
  ['tokenizer: an empty tail of a slice added', T, '\t\tif endBufferIndex > 0 {', '\t\tif endBufferIndex >= 0 {'],
  ['tokenizer: a negative slice index counted from the start', T, '\t\treturn max(n+i, 0)', '\t\treturn 0'],
  ['tokenizer: a virtual space after a tab not skipped', T, '\t\t\t\tif !expandTabs && atTab {\n\t\t\t\t\tcontinue\n\t\t\t\t}\n', '\t\t\t\t_ = atTab\n'],
  ['tokenizer: a virtual space always skipped unexpanded', T, '\t\t\t\tif !expandTabs && atTab {', '\t\t\t\tif !expandTabs || (atTab && false) {'],
  ['tokenizer: tabs expanded the other way', T, '\t\t\t\tif expandTabs {\n\t\t\t\t\tvalue = utf16.Encode([]rune(symbol.Values.Space))', '\t\t\t\tif !expandTabs {\n\t\t\t\t\tvalue = utf16.Encode([]rune(symbol.Values.Space))'],
  ['tokenizer: CRLF serialized as CR', T, 'value = utf16.Encode([]rune(symbol.Values.Cr + symbol.Values.Lf))', 'value = utf16.Encode([]rune(symbol.Values.Cr))'],
  ['tokenizer: disable.null never includes', T, '\t\tif jsvalue.SameValueZero(item, name) {\n\t\t\treturn true\n\t\t}', '\t\t_ = item'],
  ['tokenizer: a string for disable.null includes what contains it', T, 'return strings.Contains(s, name)', 'return strings.Contains(name, s)'],
  ['tokenizer: a number for disable.null has no includes of context', T, 'panic(js.NotAFunction(object + ".parser.constructs.disable.null.includes"))', 'panic(js.NotAFunction("context.parser.constructs.disable.null.includes"))'],
  ['tokenizer: a value that is not a construct has no partial', T, '\t\t\t\t\t\tassertDisablePopulated(context)\n\t\t\t\t\t\tpanic(js.ReadError(jsvalue.Undefined{}, "call"))', '\t\t\t\t\t\tassertDisablePopulated(context)\n\t\t\t\t\t\tpanic(js.ReadError(jsvalue.Undefined{}, "partial"))'],
  ['tokenizer: null is undefined', T, '\tswitch x := v.(type) {\n\tcase *Construct:', '\tswitch x := v.(type) {\n\tcase nil:\n\t\treturn jsvalue.Undefined{}\n\tcase *Construct:'],
  ['document: disable.null read as the tokenizer names it', DOC, 'disableIncludes(self, "codeIndented", "this")', 'disableIncludes(self, "codeIndented", "context")'],
  ['text: a value that is not a construct is not a break', TEXT, '\t\t\t\t\t\t// A value that is not a construct has no previous.\n\t\t\t\t\t\treturn true', '\t\t\t\t\t\t// A value that is not a construct has no previous.\n\t\t\t\t\t\tcontinue'],
  ['text: a string in place of a list has no length', TEXT, 'return jsvalue.Len16(s)', 'return jsvalue.Len16(s) * 0'],
  ['attention: a list of markers that is not there has none', CC('attention'), 'panic(js.ReadError(attentionMarkers, "includes"))', 'return false'],
  ['attention: an insideSpan list that is not there is empty', CC('attention'), 'panic(js.ReadError(list, "length"))', 'return nil'],
  ['attention: the assert of labelEnd', CC('attention'), 'insideSpanNull(context, "expected `insideSpan` to be populated")', 'insideSpanNull(context, "expected `insideSpan.null` to be populated")'],
  ['labelEnd: the assert of attention', CC('labelend'), 'insideSpanNull(context, "expected `insideSpan.null` to be populated")', 'insideSpanNull(context, "expected `insideSpan` to be populated")'],
  ['constructs: a hook that is not there has no null list', CC('attention'), 'return js.Get(self.Parser.Constructs.Get("attentionMarkers"), "null")', 'markers, _ := self.Parser.Constructs.Get("attentionMarkers").(*micromarkutiltypes.Object)\n\tif markers == nil {\n\t\treturn jsvalue.Undefined{}\n\t}\n\treturn markers.Get("null")'],
  // Paths that no test reached before the review's misuses (attempts of what the tokenizer's callers never give,
  // tokens made by hand, codes written by hand, lists changed by hand).
  ['tokenizer: one construct under a record\'s null key not tried', T, '\t\t\t\t\t\tlist = append(list, all)', '\t\t\t\t\t\t_ = all'],
  ['tokenizer: nothing to try and no state to go to named otherwise', T, 'panic(js.NotAFunction("handleListOfConstructs(...)"))', 'panic(js.NotAFunction("handleListOfConstructs"))'],
  ['tokenizer: undefined in a list read for its name', T, 'panic(js.ReadError(value, "partial"))', 'panic(js.ReadError(value, "name"))'],
  ['tokenizer: null in a list read as undefined', T, 'panic(js.ReadError(value, "partial"))', 'panic(js.ReadError(jsvalue.Undefined{}, "partial"))'],
  ['tokenizer: a construct without tokenize says nok', T, '\t\t\t\t\tif c.Tokenize == nil {\n\t\t\t\t\t\tpanic(js.ReadError(jsvalue.Undefined{}, "call"))\n\t\t\t\t\t}', '\t\t\t\t\tif c.Tokenize == nil {\n\t\t\t\t\t\treturn nok.Fn(code)\n\t\t\t\t\t}'],
  ['tokenizer: a tokenize that returns nothing named otherwise', T, 'panic(js.NotAFunction("construct.tokenize.call(...)"))', 'panic(js.NotAFunction("construct.tokenize(...)"))'],
  ['tokenizer: a list of names that is not there includes nothing', T, '\t\tpanic(js.ReadError(list, "includes"))', '\t\treturn false'],
  ['tokenizer: the last event of none has no kind', T, '\t\tpanic(js.ReadError(jsvalue.Undefined{}, "0"))', '\t\treturn ""'],
  ['tokenizer: a length past the end adds no holes', T, '\t\t*events = append(*events, nil)', '\t\tbreak'],
  ['tokenizer: a chunk that is not there sliced as nothing', T, '\t\tpanic(js.ReadError(jsvalue.Undefined{}, "slice"))', '\t\treturn nil'],
  ['tokenizer: the end sliced as nothing', T, '\t\tpanic(js.ReadError(nil, "slice"))', '\t\treturn nil'],
  ['tokenizer: a code sliced as nothing', T, '\tpanic(js.NotAFunction(expr + ".slice"))', '\treturn nil'],
  ['tokenizer: the chunk at the end index named as the one at the start', T, 'stringChunkAt(chunks, endIndex, "chunks[endIndex]")', 'stringChunkAt(chunks, endIndex, "chunks[startIndex]")'],
  ['tokenizer: a first chunk that is a code kept', T, '\t\t\t\t\tview = view[1:]', '\t\t\t\t\tview = view[0:]'],
  ['tokenizer: NaN as a code is U+0001', T, '\tif math.IsNaN(x) || math.IsInf(x, 0) {\n\t\treturn 0', '\tif math.IsNaN(x) || math.IsInf(x, 0) {\n\t\treturn 1'],
  ['tokenizer: a code past 0xFFFF not wrapped', T, 'm := math.Mod(math.Trunc(x), 65536)', 'm := math.Min(math.Trunc(x), 65535)'],
  ['tokenizer: a negative code not wrapped', T, '\t\tm += 65536', '\t\tm = -m'],
  ['document: a container without an exit read otherwise', DOC, '\t\t\t\tpanic(js.ReadError(jsvalue.Undefined{}, "call"))', '\t\t\t\tpanic(js.ReadError(jsvalue.Undefined{}, "apply"))'],
  ['text: null in a list read for its partial', TEXT, 'panic(js.ReadError(value, "previous"))', 'panic(js.ReadError(value, "partial"))'],
  ['text: a value that is not a list has one element', TEXT, '\t\treturn len(jsvalue.Items(list))\n\t}\n\treturn 0', '\t\treturn len(jsvalue.Items(list))\n\t}\n\treturn 1'],
  ['text: a Go slice in a record has no elements', TEXT, '\t\treturn len(jsvalue.Items(list))', '\t\treturn 0'],
  ['subtokenize: a content type without a tokenizer named otherwise', SUB, 'panic(&TypeError{Message: "context.parser[token.contentType] is not a function"})', 'panic(&TypeError{Message: "context.parser[contentType] is not a function"})'],
  ['attention: a string of markers does not include the end', CC('attention'), '\t\ttext := "null"', '\t\ttext := "undefined"'],
  ['attention: a string of markers includes only what it ends with', CC('attention'), 'return strings.Contains(s, text)', 'return strings.HasSuffix(s, text)'],
  ['attention: a number for the markers named otherwise', CC('attention'), 'panic(js.NotAFunction("attentionMarkers.includes"))', 'panic(js.NotAFunction("attentionMarkers.null.includes"))'],
  ['attention: null among the markers is no code', CC('attention'), '\t\t\t\tc = micromarkutiltypes.Null', '\t\t\t\tcontinue'],
  ['attention: a value among the markers that is not a code is the end', CC('attention'), '\t\t\t} else {\n\t\t\t\tcontinue\n\t\t\t}\n\t\t}\n\t\tif c.IsNull() != code.IsNull() {', '\t\t\t} else {\n\t\t\t\tc = micromarkutiltypes.Null\n\t\t\t}\n\t\t}\n\t\tif c.IsNull() != code.IsNull() {'],
  ['attention: a value in insideSpan that is not a construct kept', CC('attention'), '\t\tif !isConstruct && !jsvalue.IsNullish(item) {\n\t\t\tcontinue\n\t\t}', '\t\t_ = isConstruct'],
  ['attention: null in insideSpan skipped', CC('attention'), '\t\tif !isConstruct && !jsvalue.IsNullish(item) {', '\t\tif !isConstruct {'],
  ['constructs: a string for disable.null includes only what it ends with', CC('commonmark'), 'return strings.Contains(s, name)', 'return strings.HasSuffix(s, name)'],
  ['tokenizer: a nil record given to an attempt is null', T, '\tcase *Object:\n\t\tif x == nil {\n\t\t\treturn jsvalue.Undefined{}', '\tcase *Object:\n\t\tif x == nil {\n\t\t\treturn nil'],
  ['tokenizer: a nil list given to an attempt is null', T, '\tcase *jsvalue.Array:\n\t\tif x == nil {\n\t\t\treturn jsvalue.Undefined{}', '\tcase *jsvalue.Array:\n\t\tif x == nil {\n\t\t\treturn nil'],
  // What a sample of mechanical mutations found that every test passed (documents of the corpus's coverage group,
  // the extensions hiddenFootnote and tasklistHook, a Go test of typed nils).
  ['setextUnderline: the resolver goes on past the start of its content', CC('setextunderline'), '\t\t\t\tcontent = index\n\t\t\t\tbreak\n', '\t\t\t\tcontent = index\n\t\t\t\tcontinue\n'],
  ['htmlText: an attribute name cannot start with a colon', CC('htmltext'), 'if code == symbol.Codes.Colon || code == symbol.Codes.Underscore || micromarkutilcharacter.AsciiAlpha(code) {', 'if code == symbol.Codes.Underscore || micromarkutilcharacter.AsciiAlpha(code) {'],
  ['htmlText: an attribute name cannot start with an underscore', CC('htmltext'), 'if code == symbol.Codes.Colon || code == symbol.Codes.Underscore || micromarkutilcharacter.AsciiAlpha(code) {', 'if code == symbol.Codes.Colon || micromarkutilcharacter.AsciiAlpha(code) {'],
  ['htmlFlow: an attribute name cannot start with a colon', CC('htmlflow'), 'if code == symbol.Codes.Colon || code == symbol.Codes.Underscore || micromarkutilcharacter.AsciiAlpha(code) {', 'if code == symbol.Codes.Underscore || micromarkutilcharacter.AsciiAlpha(code) {'],
  ['htmlFlow: an attribute name cannot start with an underscore', CC('htmlflow'), 'if code == symbol.Codes.Colon || code == symbol.Codes.Underscore || micromarkutilcharacter.AsciiAlpha(code) {', 'if code == symbol.Codes.Colon || micromarkutilcharacter.AsciiAlpha(code) {'],
  ['factoryLabel: a caret at a later break is a hidden footnote', F('label'), '(code == symbol.Codes.Caret && size == 0 && self.Parser.Constructs.Has("_hiddenFootnoteSupport")) {', '(code == symbol.Codes.Caret && self.Parser.Constructs.Has("_hiddenFootnoteSupport")) {'],
  ['factoryLabel: a hidden footnote without the extension', F('label'), '(code == symbol.Codes.Caret && size == 0 && self.Parser.Constructs.Has("_hiddenFootnoteSupport")) {', '(code == symbol.Codes.Caret && size == 0) {'],
  ['factoryLabel: any label is a hidden footnote with the extension', F('label'), '(code == symbol.Codes.Caret && size == 0 && self.Parser.Constructs.Has("_hiddenFootnoteSupport")) {', '(size == 0 && self.Parser.Constructs.Has("_hiddenFootnoteSupport")) {'],
  ['subtokenize: the task list hook does not skip a blank line first', SUB, 'subevents[otherIndex].Token.Type == symbol.Types.LineEndingBlank {\n\t\t\t\totherIndex += 2', 'subevents[otherIndex].Token.Type == symbol.Types.LineEndingBlank {\n\t\t\t\totherIndex += 0'],
  ['subtokenize: the task list hook marks what does not start with content', SUB, 'if otherIndex < len(subevents) && subevents[otherIndex].Token.Type == symbol.Types.Content {', 'if otherIndex < len(subevents) && subevents[otherIndex].Token.Type != symbol.Types.Content {'],
  ['subtokenize: the task list hook goes on past the first content', SUB, '\t\t\t\t\tif subevents[otherIndex].Token.Type == symbol.Types.Content {\n\t\t\t\t\t\tbreak\n\t\t\t\t\t}\n', ''],
  ['subtokenize: the task list hook marks no chunk', SUB, 'subevents[otherIndex].Token.IsInFirstContentOfListItem = true', 'subevents[otherIndex].Token.IsInFirstContentOfListItem = false'],
  ['subtokenize: the task list hook not given to the tokenizer', SUB, 'tokenizer.GfmTasklistFirstContentOfListItem = true', 'tokenizer.GfmTasklistFirstContentOfListItem = false'],
  ['subtokenize: the task list hook for a chunk of flow that is not a list item\'s first', SUB, 'events.Get(index-1).Token.Type == symbol.Types.ListItemPrefix {', 'events.Get(index-1).Token.Type != symbol.Types.ListItemPrefix {'],
  ['labelStartImage: a caret is a hidden footnote without the extension', CC('labelstartimage'), 'if code == symbol.Codes.Caret && self.Parser.Constructs.Has("_hiddenFootnoteSupport") {', 'if code == symbol.Codes.Caret {'],
  ['labelStartImage: any image is a hidden footnote with the extension', CC('labelstartimage'), 'if code == symbol.Codes.Caret && self.Parser.Constructs.Has("_hiddenFootnoteSupport") {', 'if self.Parser.Constructs.Has("_hiddenFootnoteSupport") {'],
  ['labelStartLink: a caret is a hidden footnote without the extension', CC('labelstartlink'), 'if code == symbol.Codes.Caret && self.Parser.Constructs.Has("_hiddenFootnoteSupport") {', 'if code == symbol.Codes.Caret {'],
  ['labelStartLink: any link is a hidden footnote with the extension', CC('labelstartlink'), 'if code == symbol.Codes.Caret && self.Parser.Constructs.Has("_hiddenFootnoteSupport") {', 'if self.Parser.Constructs.Has("_hiddenFootnoteSupport") {'],
  ['factoryLabel: an escaped character not counted', F('label'), 'code == symbol.Codes.RightSquareBracket {\n\t\t\teffects.Consume(code)\n\t\t\tsize++', 'code == symbol.Codes.RightSquareBracket {\n\t\t\teffects.Consume(code)'],
  ['subtokenize: an indent before a container\'s exit ends the look back for line endings', SUB, 'otherEvent.Token.Type == symbol.Types.LinePrefix || otherEvent.Token.Type == symbol.Types.ListItemIndent {', 'otherEvent.Token.Type == symbol.Types.LinePrefix {'],
  ['tokenizer: the chunk right past the last is a chunk', T, '\tif index < 0 || index >= len(chunks) {\n\t\tpanic(js.ReadError(jsvalue.Undefined{}, "slice"))', '\tif index < 0 || index > len(chunks) {\n\t\tpanic(js.ReadError(jsvalue.Undefined{}, "slice"))'],
  ['attention: NaN among the markers is any code', CC('attention'), '(math.IsNaN(c.Value()) && math.IsNaN(code.Value()))', '(math.IsNaN(c.Value()) || math.IsNaN(code.Value()))'],
  ['textDecode: a label of white space trimmed past its start', PRE, 'for to > from && isASCIIWhitespace(lower[to-1]) {', 'for to >= from && isASCIIWhitespace(lower[to-1]) {'],
  ['tokenizer: a check interrupts', T, 'Check:     constructFactory(onsuccessfulcheck, false),', 'Check:     constructFactory(onsuccessfulcheck, true),'],
  ['list: the prefix measured with its tab not expanded', CC('list'), 'jsvalue.Len16(self.SliceSerialize(effects.Exit(symbol.Types.ListItemPrefix), true))', 'jsvalue.Len16(self.SliceSerialize(effects.Exit(symbol.Types.ListItemPrefix), false))'],

  // initializedocument.go
  ['document: concrete flow pierced by containers', DOC, 'if childFlow.CurrentConstruct != nil && childFlow.CurrentConstruct.Concrete {', 'if childFlow.CurrentConstruct != nil && false {'],
  ['document: never interrupting', DOC, '\t\t\tself.Interrupt = childFlow.CurrentConstruct != nil && !childFlow.GfmTableDynamicInterruptHack\n', '\t\t\tself.Interrupt = false\n'],
  ['document: a lazy line not lazy', DOC, 'self.Parser.Lazy[self.Now().Line] = continued != len(stack)', 'self.Parser.Lazy[self.Now().Line] = false'],
  ['document: the line start offset at 0', DOC, '\t\tlineStartOffset = self.Now().Offset\n', '\t\tlineStartOffset = 0\n'],
  ['document: closing flow keeps the containers open', DOC, '\t\t\texitContainers(continued)\n\n\t\t\t// Fix positions.\n\t\t\tindex := indexBeforeExits', '\t\t\t// Fix positions.\n\t\t\tindex := indexBeforeExits'],
  ['document: positions not fixed when closing flow', DOC, '\t\t\t\t(*self.Events)[index].Token.End = pointCopy(point)\n', ''],
  ['document: exits injected one later', DOC, 'micromarkutilchunked.Splice(self.Events, indexBeforeFlow+1, 0, sliceEvents(*self.Events, indexBeforeExits))', 'micromarkutilchunked.Splice(self.Events, indexBeforeFlow+2, 0, sliceEvents(*self.Events, indexBeforeExits))'],
  ['document: a chunk not linked forward', DOC, '\t\tif childToken != nil {\n\t\t\tchildToken.Next = token\n\t\t}\n', ''],
  ['document: no skip defined for a line of flow', DOC, '\t\tchildFlow.DefineSkip(token.Start)\n', ''],
  ['document: lazy lines never close containers', DOC, '\t\tif self.Parser.Lazy[token.Start.Line] {', '\t\tif false {'],
  ['document: an open token not open', DOC, '(!hasEnd(eventToken) ||', '(false ||'],
  ['document: hasEnd inverted', DOC, 'func hasEnd(token *Token) bool { return token.End.Line != 0 }', 'func hasEnd(token *Token) bool { return token.End.Line == 0 }'],
  ['document: one container more exited', DOC, '\t\tfor index > size {\n\t\t\tindex--', '\t\tfor index > size-1 && index > 0 {\n\t\t\tindex--'],
  ['document: interrupt kept at the next line', DOC, '\t\t\tcontinued = 0\n\t\t\tself.Interrupt = false\n', '\t\t\tcontinued = 0\n'],
  ['document: the child flow from 1:1', DOC, 'childFlow = self.Parser.Flow(&now)', 'childFlow = self.Parser.Flow(nil)\n\t\t\t_ = now'],
  ['document: containers past the tab size', DOC, '\t\tsymbol.Types.LinePrefix,\n\t\ttabSizeUnlessCodeIndentedDisabled(self)...,\n', '\t\tsymbol.Types.LinePrefix,\n'],
  ['document: a container\'s exit not run', DOC, '\t\t\tentry.construct.Exit(self, effects)\n', ''],

  // initializeflow.go, initializecontent.go
  ['flow: a blank line ending is a line ending', FLOW, 'effects.Enter(symbol.Types.LineEndingBlank, nil)', 'effects.Enter(symbol.Types.LineEnding, nil)'],
  ['flow: the construct kept after a construct', FLOW, '\t\teffects.Exit(symbol.Types.LineEnding)\n\t\tself.CurrentConstruct = nil\n', '\t\teffects.Exit(symbol.Types.LineEnding)\n'],
  ['content: chunks not linked', CONT, '\t\tif previous != nil {\n\t\t\tprevious.Next = token\n\t\t}\n', ''],
  ['content: chunks not linked back', CONT, '\t\t\tPrevious:    previous,\n', ''],
  ['content: no line prefix after a definition', CONT, 'return micromarkfactoryspace.FactorySpace(effects, contentStart, symbol.Types.LinePrefix)', '_ = micromarkfactoryspace.FactorySpace\n\t\treturn contentStart'],

  // initializetext.go
  ['text: previous guards ignored', TEXT, 'if construct.Previous == nil || construct.Previous(self, self.Previous) {', 'if true {'],
  ['text: no data merged', TEXT, '\t\t\t\tif index != enter+2 {', '\t\t\t\tif false {'],
  ['text: merged data keeps its end', TEXT, '\t\t\t\t\t(*events)[enter].Token.End = (*events)[index-1].Token.End\n', ''],
  ['text: an index of -1 taken as 0', TEXT, '\t\t\t\tif index == 0 {\n\t\t\t\t\tstartBufferIndex = data.Start.BufferIndex + bufferIndex', '\t\t\t\tif index <= 0 {\n\t\t\t\t\tstartBufferIndex = data.Start.BufferIndex + bufferIndex'],
  ['text: a hard break from one space', TEXT, 'float64(size) < symbol.Constants.HardBreakPrefixSizeMin', 'float64(size) < 1'],
  ['text: tabs make hard breaks', TEXT, '\t\t\t\t\ttabs = true\n', ''],
  ['text: trailing whitespace never kept', TEXT, '\t\t\tif context.ContentTypeTextTrailing && eventIndex == len(*events) {', '\t\t\tif false {'],
  ['text: an all-space data token kept', TEXT, '\t\t\t\tif data.Start.Offset == data.End.Offset {', '\t\t\t\tif false {'],
  ['text: a replacement character not the end of the suffix', TEXT, '\t\t\t\t\t// Replacement character, exit.\n\t\t\t\t\tindex++\n', '\t\t\t\t\t// Replacement character, exit.\n'],
  ['text: strings with the line suffix resolver', TEXT, '\tif field == "text" {\n\t\textraResolver = resolveAllLineSuffixes\n\t}', '\textraResolver = resolveAllLineSuffixes'],

  // preprocess.go
  ['preprocess: no byte order mark removed', PRE, 'if len(joined) > 0 && float64(joined[0]) == symbol.Codes.ByteOrderMarker.Value() {', 'if false {'],
  ['preprocess: a byte order mark removed at every call', PRE, '\t\t\tstart = false\n', ''],
  ['preprocess: CR and LF joined across text', PRE, 'if code == symbol.Codes.Lf && startPosition == endPosition && atCarriageReturn {', 'if code == symbol.Codes.Lf && atCarriageReturn {'],
  ['preprocess: NUL kept', PRE, 'micromarkutiltypes.CodeChunk(symbol.Codes.ReplacementCharacter))\n\t\t\t\t\tcolumn++', 'micromarkutiltypes.CodeChunk(symbol.Codes.Nul))\n\t\t\t\t\tcolumn++'],
  ['preprocess: tab stops floored', PRE, 'math.Ceil(float64(column)/symbol.Constants.TabSize)', 'math.Floor(float64(column)/symbol.Constants.TabSize)'],
  ['preprocess: one virtual space too many', PRE, 'if !(float64(before) < next) {', 'if !(float64(before) <= next) {'],
  ['preprocess: the column after a line feed', PRE, 'micromarkutiltypes.CodeChunk(symbol.Codes.LineFeed))\n\t\t\t\t\tcolumn = 1', 'micromarkutiltypes.CodeChunk(symbol.Codes.LineFeed))\n\t\t\t\t\tcolumn = 2'],
  ['preprocess: the column after a carriage return', PRE, '\t\t\t\t\tatCarriageReturn = true\n\t\t\t\t\tcolumn = 1', '\t\t\t\t\tatCarriageReturn = true\n\t\t\t\t\tcolumn = 2'],
  ['preprocess: a carriage return at the end dropped', PRE, '\t\t\tif atCarriageReturn {\n\t\t\t\tchunks = append(chunks, micromarkutiltypes.CodeChunk(symbol.Codes.CarriageReturn))\n\t\t\t}\n\t\t\tif len(buffer) > 0 {', '\t\t\tif len(buffer) > 0 {'],
  ['preprocess: the buffer dropped at the end', PRE, '\t\t\tif len(buffer) > 0 {\n\t\t\t\tchunks = append(chunks, micromarkutiltypes.StringChunk(buffer))\n\t\t\t}\n', ''],
  ['preprocess: the column not moved by text', PRE, '\t\t\t\t\tcolumn += endPosition - startPosition\n', ''],
  ['preprocess: a tab is not a break', PRE, '\t\tcase 0x00, 0x09, 0x0A, 0x0D:', '\t\tcase 0x00, 0x0A, 0x0D:'],
  ['decode: E0 takes overlong sequences', PRE, '\t\t\t\tif b == 0xE0 {\n\t\t\t\t\tlower = 0xA0', '\t\t\t\tif b == 0xE0 {\n\t\t\t\t\tlower = 0x80'],
  ['decode: ED takes surrogates', PRE, '\t\t\t\tif b == 0xED {\n\t\t\t\t\tupper = 0x9F', '\t\t\t\tif b == 0xED {\n\t\t\t\t\tupper = 0xBF'],
  ['decode: F0 takes overlong sequences', PRE, '\t\t\t\tif b == 0xF0 {\n\t\t\t\t\tlower = 0x90', '\t\t\t\tif b == 0xF0 {\n\t\t\t\t\tlower = 0x80'],
  ['decode: F4 takes code points past U+10FFFF', PRE, '\t\t\t\tif b == 0xF4 {\n\t\t\t\t\tupper = 0x8F', '\t\t\t\tif b == 0xF4 {\n\t\t\t\t\tupper = 0xBF'],
  ['decode: C0 and C1 lead', PRE, 'case b >= 0xC2 && b <= 0xDF:', 'case b >= 0xC0 && b <= 0xDF:'],
  ['decode: F5 leads', PRE, 'case b >= 0xF0 && b <= 0xF4:', 'case b >= 0xF0 && b <= 0xF5:'],
  ['decode: a bad continuation byte not read again', PRE, '\t\t\temit(0xFFFD)\n\t\t\tcontinue\n\t\t}\n\n\t\tlower, upper = 0x80, 0xBF', '\t\t\temit(0xFFFD)\n\t\t\ti++\n\t\t\tcontinue\n\t\t}\n\n\t\tlower, upper = 0x80, 0xBF'],
  ['decode: a sequence cut at the end dropped', PRE, '\tif needed != 0 {\n\t\temit(0xFFFD)\n\t}', '\tif needed != 0 {\n\t}'],
  ['decode: the bounds kept after a continuation byte', PRE, '\t\tlower, upper = 0x80, 0xBF\n\t\tcodePoint = codePoint<<6 | rune(b&0x3F)', '\t\tcodePoint = codePoint<<6 | rune(b&0x3F)'],
  ['decode: the byte order mark kept', PRE, '\t\t\tif r == 0xFEFF {\n\t\t\t\treturn\n\t\t\t}', '\t\t\tif r == 0xFEFF {\n\t\t\t}'],
  ['labels: not trimmed at the start', PRE, '\tfor from < to && isASCIIWhitespace(lower[from]) {\n\t\tfrom++\n\t}', ''],
  ['labels: not lower-cased', PRE, '\tlower := jsvalue.ToLowerCase(label)', '\tlower := label\n\t_ = jsvalue.ToLowerCase'],
  ['labels: a form feed is not whitespace', PRE, "b == '\\f' || ", ''],
  ['textDecode: an empty label is a label', PRE, '\tif encoding != "" && !isUTF8Label(encoding) {', '\tif !isUTF8Label(encoding) {'],
  ['textDecode: undefined not decoded', PRE, '\tcase nil, jsvalue.Undefined:\n\t\treturn []uint16{}\n', ''],
  ['textDecode: the model\'s undefined is not undefined', PRE, '\tcase nil, jsvalue.Undefined:', '\tcase nil:'],
  ['textDecode: another message for a value that is not bytes', PRE, '`The "list" argument must be an instance of SharedArrayBuffer, ArrayBuffer or ArrayBufferView.`', '`The "list" argument must be an instance of ArrayBuffer.`'],

  // constructs.go, parse.go, postprocess.go, subtokenize.go
  ['constructs: a tab does not start indented code', CONS, '\tsymbol.Codes.HorizontalTab, mmcc.CodeIndented,\n', ''],
  ['constructs: a virtual space does not start indented code', CONS, '\tsymbol.Codes.VirtualSpace, mmcc.CodeIndented,\n', ''],
  ['constructs: a thematic break before a setext underline', CONS, 'micromarkutiltypes.NewArray(mmcc.SetextUnderline, mmcc.ThematicBreak)', 'micromarkutiltypes.NewArray(mmcc.ThematicBreak, mmcc.SetextUnderline)'],
  ['constructs: _ is not attention', CONS, '\tsymbol.Codes.Underscore, mmcc.Attention,\n', ''],
  ['constructs: _ is not an attention marker', CONS, 'micromarkutiltypes.NewArray(symbol.Codes.Asterisk, symbol.Codes.Underscore)', 'micromarkutiltypes.NewArray(symbol.Codes.Asterisk)'],
  ['constructs: hooks in another order', CONS, '\t"flow", constructsFlow,\n\t"flowInitial", constructsFlowInitial,', '\t"flowInitial", constructsFlowInitial,\n\t"flow", constructsFlow,'],
  ['constructs: the text resolver not inside spans', CONS, 'micromarkutiltypes.NewArray(mmcc.Attention, resolver)', 'micromarkutiltypes.NewArray(mmcc.Attention)'],
  ['constructs: a carriage return is not a line ending in text', CONS, '\tsymbol.Codes.CarriageReturn, mmcc.LineEnding,\n', ''],
  ['parse: extensions before the defaults', PARSE, 'extensions := append([]*Extension{defaultConstructs}, settings.Extensions...)', 'extensions := append(append([]*Extension{}, settings.Extensions...), defaultConstructs)'],
  ['postprocess: one round only', POST, 'for !micromarkutilsubtokenize.Subtokenize(events) {\n\t\t// Empty\n\t}', 'micromarkutilsubtokenize.Subtokenize(events)'],
  ['subtokenize: the child events read before the writes', SUB, '\tchildEvents := *childEventsRef\n', '\tchildEvents := []*Event{}\n\t_ = childEventsRef\n'],
  ['subtokenize: an event without a jump jumps to the start', SUB, '\t\t\t\tif !found {\n', '\t\t\t\tif false && !found {\n'],
  ['subtokenize: another message for more breaks than tokens', SUB, "(setting '_tokenizer')", "(setting 'previous')"],

  // micromark-core-commonmark
  ['attention: two markers used from one', CC('attention'), 'if openToken.End.Offset-openToken.Start.Offset > 1 && closeToken.End.Offset-closeToken.Start.Offset > 1 {', 'if openToken.End.Offset-openToken.Start.Offset > 0 && closeToken.End.Offset-closeToken.Start.Offset > 1 {'],
  ['attention: the rule of three ignored', CC('attention'), '%3 == 0 {\n\t\t\t\t\t\tcontinue\n', '%3 == 0 {\n'],
  ['attention: markers of another kind match', CC('attention'), 'charCodeAt(context.SliceSerialize((*events)[open].Token, false), 0) ==\n\t\t\t\t\t\tcharCodeAt(context.SliceSerialize((*events)[index].Token, false), 0) {', 'true {'],
  ['attention: markers compared by their first byte', CC('attention'), 'charCodeAt(context.SliceSerialize((*events)[open].Token, false), 0) ==\n\t\t\t\t\t\tcharCodeAt(context.SliceSerialize((*events)[index].Token, false), 0) {', 'context.SliceSerialize((*events)[open].Token, false)[0] ==\n\t\t\t\t\t\tcontext.SliceSerialize((*events)[index].Token, false)[0] {'],
  ['attention: underscores flank as asterisks', CC('attention'), '\t\tif marker == symbol.Codes.Asterisk {\n\t\t\ttoken.Open = open', '\t\tif true {\n\t\t\ttoken.Open = open'],
  ['attention: punctuation after not considered', CC('attention'), '(afterOk && after == symbol.Constants.CharacterGroupPunctuation && beforeTruthy) ||', '(false) ||'],
  ['attention: remaining sequences kept', CC('attention'), '\t\t\t(*events)[index].Token.Type = "data"\n', ''],
  ['autolink: a scheme one longer', CC('autolink'), 'postIncrementBelow(symbol.Constants.AutolinkSchemeSizeMax)', 'postIncrementBelow(symbol.Constants.AutolinkSchemeSizeMax + 1)'],
  ['autolink: a domain label one longer', CC('autolink'), 'postIncrementBelow(symbol.Constants.AutolinkDomainSizeMax)', 'postIncrementBelow(symbol.Constants.AutolinkDomainSizeMax + 1)'],
  ['autolink: an email is a protocol', CC('autolink'), 'effects.Exit(symbol.Types.AutolinkProtocol).Type = symbol.Types.AutolinkEmail', 'effects.Exit(symbol.Types.AutolinkProtocol)'],
  ['autolink: control characters in a URL', CC('autolink'), '\t\t\tcode == symbol.Codes.LessThan ||\n\t\t\tmicromarkutilcharacter.AsciiControl(code) {', '\t\t\tcode == symbol.Codes.LessThan {'],
  ['blockQuote: opened on every line', CC('blockquote'), '\t\t\tif !state.Open {', '\t\t\tif true {'],
  ['characterEscape: letters escaped', CC('characterescape'), 'if micromarkutilcharacter.AsciiPunctuation(code) {', 'if micromarkutilcharacter.AsciiPunctuation(code) || micromarkutilcharacter.AsciiAlphanumeric(code) {'],
  ['characterReference: a hexadecimal one longer', CC('characterreference'), 'max = symbol.Constants.CharacterReferenceHexadecimalSizeMax', 'max = symbol.Constants.CharacterReferenceHexadecimalSizeMax + 1'],
  ['characterReference: a decimal one longer', CC('characterreference'), 'max = symbol.Constants.CharacterReferenceDecimalSizeMax', 'max = symbol.Constants.CharacterReferenceDecimalSizeMax + 1'],
  ['characterReference: unknown names', CC('characterreference'), '!ok || characters == ""', 'false && (!ok || characters == "")'],
  ['codeFenced: two markers open', CC('codefenced'), 'if float64(sizeOpen) < symbol.Constants.CodeFencedSequenceSizeMin {', 'if float64(sizeOpen) < 2 {'],
  ['codeFenced: a shorter closing fence', CC('codefenced'), '\t\t\tif size >= sizeOpen {', '\t\t\tif size >= sizeOpen-1 {'],
  ['codeFenced: backticks in the info of a backtick fence', CC('codefenced'), 'if code == symbol.Codes.GraveAccent && code == marker {', 'if false {'],
  ['codeFenced: lazy lines continue code', CC('codefenced'), '\t\tif self.Parser.Lazy[self.Now().Line] {', '\t\tif false {'],
  ['codeFenced: the opening prefix not taken from content', CC('codefenced'), 'if initialPrefix > 0 && micromarkutilcharacter.MarkdownSpace(code) {', 'if false {'],
  ['codeIndented: three spaces at most', CC('codeindented'), 'symbol.Constants.TabSize+1).Fn(code)', 'symbol.Constants.TabSize).Fn(code)'],
  ['codeText: no padding', CC('codetext'), '\t\t\t\t(*events)[headEnterIndex].Token.Type = symbol.Types.CodeTextPadding', '\t\t\t\t(*events)[headEnterIndex].Token.Type = symbol.Types.CodeTextData'],
  ['codeText: a longer closing sequence closes', CC('codetext'), '\t\tif size == sizeOpen {', '\t\tif size >= sizeOpen {'],
  ['codeText: after an escaped grave accent', CC('codetext'), 'return events[len(events)-1].Token.Type == symbol.Types.CharacterEscape', 'return true'],
  ['content: an indented line interrupts', CC('content'), '>= symbol.Constants.TabSize {', '> symbol.Constants.TabSize {'],
  ['definition: the label with its brackets', CC('definition'), 'label[1 : len(label)-1]', 'label'],
  ['definition: not defined', CC('definition'), '*self.Parser.Defined = append(*self.Parser.Defined, identifier)', '_ = identifier'],
  ['hardBreakEscape: before anything', CC('hardbreakescape'), 'if micromarkutilcharacter.MarkdownLineEnding(code) {', 'if micromarkutilcharacter.MarkdownLineEnding(code) || true {'],
  ['headingAtx: seven markers', CC('headingatx'), 'if float64(before) < symbol.Constants.AtxHeadingOpeningFenceSizeMax {', 'if float64(before) <= symbol.Constants.AtxHeadingOpeningFenceSizeMax {'],
  ['headingAtx: the closing sequence kept as text', CC('headingatx'), 'if (*events)[contentEnd].Token.Type == symbol.Types.AtxHeadingSequence &&', 'if false &&'],
  ['htmlFlow: no raw names', CC('htmlflow'), 'if !slash && !closingTag && slices.Contains(micromarkutilhtmltagname.HtmlRawNames, name) {', 'if false && name != "" {'],
  ['htmlFlow: complete HTML interrupts', CC('htmlflow'), 'if self.Interrupt && !self.Parser.Lazy[self.Now().Line] {', 'if false {'],
  ['htmlFlow: a blank line does not end basic HTML', CC('htmlflow'), 'return effects.Check(blankLineBefore, continuationAfter, continuationStart).Fn(code)', 'return continuationStart.Fn(code)'],
  ['htmlFlow: the line prefix kept', CC('htmlflow'), '\t\tspliceEvents(events, index-2, 2)\n', ''],
  ['htmlText: a declaration without a letter', CC('htmltext'), '\t\tif micromarkutilcharacter.AsciiAlpha(code) {\n\t\t\teffects.Consume(code)\n\t\t\treturn declaration', '\t\tif true {\n\t\t\teffects.Consume(code)\n\t\t\treturn declaration'],
  ['htmlText: quotes in an unquoted value', CC('htmltext'), '\t\t\tcode == symbol.Codes.QuotationMark ||\n\t\t\tcode == symbol.Codes.Apostrophe ||\n\t\t\tcode == symbol.Codes.LessThan ||\n\t\t\tcode == symbol.Codes.EqualsTo ||\n\t\t\tcode == symbol.Codes.GraveAccent {\n\t\t\treturn nok.Fn(code)\n\t\t}\n\n\t\tif code == symbol.Codes.Slash', '\t\t\tcode == symbol.Codes.LessThan ||\n\t\t\tcode == symbol.Codes.EqualsTo ||\n\t\t\tcode == symbol.Codes.GraveAccent {\n\t\t\treturn nok.Fn(code)\n\t\t}\n\n\t\tif code == symbol.Codes.Slash'],
  ['labelEnd: links in links', CC('labelend'), '\t\t\t\ttoken.Inactive = true\n', ''],
  ['labelEnd: a failed label end not balanced', CC('labelend'), '\t\tlabelStart.Balanced = true\n', ''],
  ['labelEnd: shortcut references always defined', CC('labelend'), '\t\tif defined {\n\t\t\treturn labelEndOk.Fn(code)\n\t\t}\n\t\treturn labelEndNok.Fn(code)', '\t\treturn labelEndOk.Fn(code)'],
  ['labelEnd: the label text from the marker', CC('labelend'), 'Start: (*events)[open+offset+2].Token.End,', 'Start: (*events)[open+offset+2].Token.Start,'],
  ['labelEnd: an image is a link', CC('labelend'), '\tgroupType := symbol.Types.Image\n', '\tgroupType := symbol.Types.Link\n'],
  ['labelStartLink: a caret with hidden footnotes', CC('labelstartlink'), 'if code == symbol.Codes.Caret && self.Parser.Constructs.Has("_hiddenFootnoteSupport") {', 'if false {'],
  ['labelStartImage: a caret with hidden footnotes', CC('labelstartimage'), 'if code == symbol.Codes.Caret && self.Parser.Constructs.Has("_hiddenFootnoteSupport") {', 'if false {'],
  ['lineEnding: no line prefix after it', CC('lineending'), 'return micromarkfactoryspace.FactorySpace(effects, ok, symbol.Types.LinePrefix)', '_ = micromarkfactoryspace.FactorySpace\n\t\treturn ok'],
  ['list: ten digits', CC('list'), 'if float64(size) < symbol.Constants.ListItemValueSizeMax {', 'if float64(size) <= symbol.Constants.ListItemValueSizeMax {'],
  ['list: any ordered item interrupts', CC('list'), 'if !self.Interrupt || code == symbol.Codes.Digit1 {', 'if true {'],
  ['list: an empty item interrupts', CC('list'), '\t\tblank := onBlank\n\t\tif self.Interrupt {\n\t\t\tblank = nok\n\t\t}', '\t\tblank := onBlank'],
  ['list: the size without the blank', CC('list'), '\t\tinitialSize++\n', ''],
  ['list: an item continued one column less', CC('list'), 'float64(self.ContainerState.Size+1)).Fn(code)', 'float64(self.ContainerState.Size)).Fn(code)'],
  ['list: another marker continues the list', CC('list'), 'accept = !truthyCode(self.ContainerState.Marker) || code == self.ContainerState.Marker', 'accept = true'],
  ['list: flow not closed', CC('list'), '\t\tself.ContainerState.CloseFlow = true\n', ''],
  ['setextUnderline: definitions not kept', CC('setextunderline'), '\tif definition != 0 {', '\tif false {'],
  ['thematicBreak: two markers', CC('thematicbreak'), 'if float64(size) >= symbol.Constants.ThematicBreakMarkerCountMin &&', 'if float64(size) >= 2 &&'],

  // micromark-factory-*
  ['factorySpace: one more than the max', F('space'), '\t\tlimit = max[0] - 1\n', '\t\tlimit = max[0]\n'],
  ['factoryWhitespace: a prefix is a suffix', F('whitespace'), '\t\t\tif seen {\n\t\t\t\ttyp = symbol.Types.LinePrefix\n\t\t\t}', '\t\t\tif seen && false {\n\t\t\t\ttyp = symbol.Types.LinePrefix\n\t\t\t}'],
  ['factoryLabel: one character longer', F('label'), 'if float64(size) > symbol.Constants.LinkReferenceSizeMax ||', 'if float64(size) > symbol.Constants.LinkReferenceSizeMax+1 ||'],
  ['factoryLabel: a blank label', F('label'), '(code == symbol.Codes.RightSquareBracket && !seen) ||', '(false) ||'],
  ['factoryDestination: one more parenthesis', F('destination'), 'if balance < limit && code == symbol.Codes.LeftParenthesis {', 'if balance <= limit && code == symbol.Codes.LeftParenthesis {'],
  ['factoryTitle: a title in parentheses closed by (', F('title'), '\t\t\t\tmarker = symbol.Codes.RightParenthesis', '\t\t\t\tmarker = symbol.Codes.LeftParenthesis'],

  // Told apart by the development build's debug lines, which show each attempt's states.
  ['constructs: htmlText before autolink', CONS, 'micromarkutiltypes.NewArray(mmcc.Autolink, mmcc.HtmlText)', 'micromarkutiltypes.NewArray(mmcc.HtmlText, mmcc.Autolink)'],
  ['constructs: characterEscape before hardBreakEscape', CONS, 'micromarkutiltypes.NewArray(mmcc.HardBreakEscape, mmcc.CharacterEscape)', 'micromarkutiltypes.NewArray(mmcc.CharacterEscape, mmcc.HardBreakEscape)'],
  ['characterReference: a named reference one longer', CC('characterreference'), 'max = symbol.Constants.CharacterReferenceNamedSizeMax', 'max = symbol.Constants.CharacterReferenceNamedSizeMax + 1'],
];

const EQUIVALENT = [
  ['tokenizer: a resolveAll construct added again', T, '!slices.Contains(resolveAllConstructs, construct)', 'true || slices.Contains(resolveAllConstructs, construct)'],
  ['tokenizer: the initial construct\'s result not added', T, '\t\taddResult(initialize, 0)\n', ''],
  ['tokenizer: the events past a new length not cleared', T, '\t\tclear((*events)[n:])\n', ''],
  ['document: a chunk not linked back when written', DOC, '\t\ttoken.Previous = childToken\n', ''],
  ['flow: atBlankEnding does not reset the current construct', FLOW, '\t\teffects.Exit(symbol.Types.LineEndingBlank)\n\t\tself.CurrentConstruct = nil\n', '\t\teffects.Exit(symbol.Types.LineEndingBlank)\n'],
  ['labelEnd: an opening at index 0 tested', CC('labelend'), '\t\tif open > 0 {', '\t\tif open >= 0 {'],
  ['labelEnd: a closing at index 0 tested', CC('labelend'), '\t\t} else if close > 0 {', '\t\t} else if close >= 0 {'],
];

// test runs go test on the packages, under the default build and, when they pass, under the development one: the
// verdict is "caught" when either fails, "BUILD ERROR" when either does not build, and "survived" otherwise.
function test(pkgs) {
  for (const tags of [[], ['-tags', 'npmgo_development']]) {
    const r = spawnSync('go', ['test', ...tags, ...pkgs, '-count=1', '-timeout=120s'], { cwd: root, encoding: 'utf8' });
    const out = r.stdout + r.stderr;
    if (/\[build failed\]|\[setup failed\]/.test(out)) return 'BUILD ERROR';
    if (r.status !== 0) return 'caught';
  }
  return 'survived';
}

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
    } else if (process.env.MUTATE_CHECK === '1') {
      verdict = wantCaught ? 'caught' : 'survived'; // applies; not run
    } else {
      fs.writeFileSync(full, src.slice(0, at) + to + src.slice(at + from.length));
      try {
        verdict = test(runs(file));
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
