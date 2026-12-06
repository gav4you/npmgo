// Mutation check of the parity and API tests of zwitch, longest-streak, mdast-util-phrasing and
// mdast-util-to-markdown: applies each deliberate change below, runs the tests of the four packages under the default
// build and, when they pass, under the development one (-tags npmgo_development), and restores the file with
// `git checkout -- <file>`. Every mutation should make a test fail ("caught").
//
// Run from the repository root, on a clean tree (it refuses otherwise, since it restores files from git):
//   node tools/mutate_mdast_to_markdown.cjs [pattern]
// With an argument, only the mutations whose description matches that regular expression run. With the environment
// variable MUTATE_CHECK=1, it only checks that each change applies (its text is found), without running tests, and
// says so in its summary.
// It exits with status 1 when a mutation survives, does not apply, does not build, or ends the tests otherwise than
// by a test that fails.
//
// A mutation can make a loop of the ports endless (two calls never return in the originals: longestStreak with an
// empty substring, and an unsafe pattern whose expression matches the empty string): each test run has a timeout, and
// a watchdog that ends a test binary whose memory grows past 4 GB should run beside the tool. Neither counts as
// caught: a run that the timeout ends is "TIMEOUT", and one that ends without a failing test or a panic (a binary that
// the watchdog ended, or that ran out of memory or of stack) is "ENDED WITHOUT A FAILING TEST", both unexpected. The
// tests that check the loops by themselves, and the slice that inline code's loop builds each value with, come first
// in the API tests (TestEolExec, TestSliceOf, TestInlineCodeLoop, TestExec), TestDefaultHandlers checks that a call
// adds a caller's handlers to a copy of the defaults before a test whose handlers call the default ones runs, and the
// runs stop at the first test that fails (-failfast), so a mutation of a loop, or one that shares the defaults, fails
// one of them before a test that it would never let return is run.
//
// The changes in EQUIVALENT cannot be told from the original by any input of the Go API, and the tool applies them too
// and requires that each survives (so that the claim is checked, not only made):
//   - longestStreak: the greatest count kept when a streak is as long (the count is the same number);
//   - mdast-util-to-markdown: some over a []byte returning true: the root's callback, phrasing, is false for every
//     number;
//   - optionPointer's panic for a name that is no option: the package asks for its own names only;
//   - state.handle's this: the zwitch passes it to a *Handler, whose CallThis does not take it (a Handle has no this);
//   - checkBulletOther's message with bullet and bulletOther swapped: it is made only when the two are the same string;
//   - containerFlow's children of a falsy value read: every falsy value has no length or a length of 0, so the loop
//     runs no time either way;
//   - between's 1 not breaking: it is then a number, and gives "\n".repeat(1 + 1), which is what a break gives;
//   - containerPhrasing's check that before is still the end of the previous result: results holds strings only (a
//     value that is no string throws at value.slice before it is pushed), before is the last unit of the last one,
//     and the html fix makes both a space;
//   - indentLines' search past the end of the value made from its end: no line ending is found there either, and the
//     same reset follows;
//   - heading's depth 0 when it is falsy: the rank is at least 1 (Math.max(..., 1)) either way.
'use strict';
const fs = require('fs');
const path = require('path');
const { spawnSync } = require('child_process');

const root = process.cwd();
const status = spawnSync('git', ['status', '--porcelain'], { cwd: root, encoding: 'utf8' });
if (status.status !== 0) throw new Error('git status failed: ' + status.stderr);
if (status.stdout.trim() !== '') throw new Error('the working tree is not clean: commit or set aside your changes first');

const Z = 'pkgs/zwitch/zwitch.go';
const L = 'pkgs/longest-streak/longeststreak.go';
const P = 'pkgs/mdast-util-phrasing/phrasing.go';
const M = 'pkgs/mdast-util-to-markdown/tomarkdown.go';
const U = 'pkgs/mdast-util-to-markdown/util.go';
const H = 'pkgs/mdast-util-to-markdown/handle.go';
const S = 'pkgs/mdast-util-to-markdown/strings.go';
const T = 'pkgs/mdast-util-to-markdown/types.go';
const PACKAGES = ['./pkgs/zwitch/', './pkgs/longest-streak/', './pkgs/mdast-util-phrasing/', './pkgs/mdast-util-to-markdown/'];

// [description, file, text, replacement, text, replacement...]: each text is replaced (its first occurrence), in
// order.
const MUTATIONS = [
  // zwitch
  ['zwitch: nil options read', Z, '\tif settings == nil {\n\t\tsettings = &Options[H]{}\n\t}\n', ''],
  ['zwitch: nil handlers kept', Z, '\tif one.Handlers == nil {\n\t\tone.Handlers = map[string]H{}\n\t}\n', ''],
  ['zwitch: invalid from unknown', Z, 'one.Invalid = settings.Invalid', 'one.Invalid = settings.Unknown'],
  ['zwitch: unknown from invalid', Z, 'one.Unknown = settings.Unknown', 'one.Unknown = settings.Invalid'],
  ['call: a falsy value looked up', Z, 'if js.Truthy(value) && own(value, one.key) {', 'if !jsvalue.IsNullish(value) && own(value, one.key) {'],
  ['call: any value looked up', Z, 'if js.Truthy(value) && own(value, one.key) {', 'if js.Truthy(value) {'],
  ['call: the key checked with in', Z, 'if js.Truthy(value) && own(value, one.key) {', 'if js.Truthy(value) && js.Has(value, one.key) {'],
  ['call: the id of a symbol is its string', Z, 'id := stringOf(read(value, one.key))', 'id := jsop.Add("", read(value, one.key)).(string)'],
  ['read: the name of a function undefined', Z, '\tif key == "name" && js.IsUndefined(v) && js.IsFunction(value) {\n\t\treturn ""\n\t}\n', ''],
  ['read: an undefined name of any value empty', Z, '\tif key == "name" && js.IsUndefined(v) && js.IsFunction(value) {', '\tif key == "name" && js.IsUndefined(v) {'],
  ['call: nil handlers looked up as empty', Z, '\t\tif handlers == nil {\n\t\t\t// own.call(handlers, id) of null or undefined.\n\t\t\tpanic(js.TypeError("Cannot convert undefined or null to object"))\n\t\t}\n', ''],
  ['call: a nil handler is unknown', Z, '\t\tif handler, ok := handlers[id]; ok {', '\t\tif handler, ok := handlers[id]; ok && js.Truthy(handler) {'],
  ['call: unknown is invalid', Z, '\t\t\tfn = one.Unknown\n', '\t\t\tfn = one.Invalid\n'],
  ['call: a falsy handler called', Z, '\tif js.Truthy(fn) {\n\t\treturn jsop.Call(', '\tif !jsvalue.IsNullish(fn) {\n\t\treturn jsop.Call('],
  ['call: no this', Z, 'return jsop.Call(fn, this, "fn.call",', 'return jsop.Call(fn, Undefined{}, "fn.call",'],
  ['call: no parameters', Z, 'append([]any{value}, parameters...)...)', '[]any{value}...)'],
  ['call: another message', Z, '"fn.call", append', '"fn", append'],
  ['Call: this is the value', Z, 'return one.call(Undefined{}, value, parameters)', 'return one.call(value, value, parameters)'],
  ['CallThis: the first argument is a parameter', Z, '\t\tvalue, parameters = args[0], args[1:]', '\t\tvalue, parameters = args[0], args'],
  ['CallJS: this is null', Z, 'func (one *Switch[H]) CallJS(args ...any) any { return one.CallThis(Undefined{}, args...) }', 'func (one *Switch[H]) CallJS(args ...any) any { return one.CallThis(nil, args...) }'],
  ['Get: length 2', Z, '\t\treturn 1.0\n', '\t\treturn 2.0\n'],
  ['Get: no name', Z, '\t\treturn "one"\n', '\t\treturn ""\n'],
  ['Get: nil handlers as a map', Z, '\t\tif one.Handlers == nil {\n\t\t\treturn nil\n\t\t}\n\t\treturn one.Handlers', '\t\treturn one.Handlers'],
  ['Get: invalid is unknown', Z, '\t\treturn orUndefined(any(one.Invalid))', '\t\treturn orUndefined(any(one.Unknown))'],
  ['orUndefined: nil kept', Z, '\tif jsvalue.IsNull(v) {\n\t\treturn Undefined{}\n\t}\n\treturn v', '\treturn v'],
  ['stringOf: a symbol by its description', Z, '\t\treturn s.String()', '\t\treturn s.Description()'],
  ['own: an object\'s inherited keys', Z, '\t\treturn x.Has(key)', '\t\treturn js.Has(x, key)'],
  ['own: a string has no length', Z, '\t\treturn key == "length" || below(key, jsvalue.Len16(x))', '\t\treturn below(key, jsvalue.Len16(x))'],
  ['own: a string\'s bytes', Z, 'below(key, jsvalue.Len16(x))', 'below(key, len(x))'],
  ['own: bytes have a length', Z, '\t\treturn below(key, len(x))\n\tcase *jsvalue.TypedArray:', '\t\treturn key == "length" || below(key, len(x))\n\tcase *jsvalue.TypedArray:'],
  ['own: a typed array has no elements', Z, '\t\treturn x != nil && below(key, x.Length())', '\t\treturn false'],
  ['own: a nil typed array has elements', Z, '\t\treturn x != nil && below(key, x.Length())', '\t\treturn x == nil || below(key, x.Length())'],
  ['own: a host has every key', Z, '\t\treturn x.HasOwnProperty(key)', '\t\treturn true'],
  ['own: an array has no length', Z, '\t\treturn key == "length" || below(key, len(jsvalue.Items(value)))', '\t\treturn below(key, len(jsvalue.Items(value)))'],
  ['own: a function has no name', Z, '\t\treturn key == "length" || key == "name"', '\t\treturn key == "length"'],
  ['own: a function has no length', Z, '\t\treturn key == "length" || key == "name"', '\t\treturn key == "name"'],
  ['below: one past the end', Z, '\treturn ok && i < uint64(n)', '\treturn ok && i <= uint64(n)'],

  // longest-streak
  ['LongestStreak: the substring checked first', L,
    '\tsub := units(jsop.Add("", substring).(string))\n', '\tif _, ok := substring.(string); !ok {\n\t\tpanic(&TypeError{Message: "Expected substring"})\n\t}\n\tsub := units(jsop.Add("", substring).(string))\n'],
  ['LongestStreak: another message', L, 'panic(&TypeError{Message: "Expected substring"})', 'panic(&TypeError{Message: "Expected a substring"})'],
  ['LongestStreak: a new streak from 0', L, '\t\t} else {\n\t\t\tcount = 1\n\t\t}', '\t\t} else {\n\t\t\tcount = 0\n\t\t}'],
  ['LongestStreak: the streak not counted', L, '\t\t\tcount++\n', ''],
  ['LongestStreak: the next search one unit on', L, '\t\texpected = index + length\n', '\t\texpected = index + 1\n\t\t_ = length\n'],
  ['LongestStreak: the next search from the index', L, 'index = indexOf(source, sub, expected)', 'index = indexOf(source, sub, index+1)'],
  ['LongestStreak: the length in bytes', L, '\tlength := len(units(s))', '\tlength := len(s)'],
  ['LongestStreak: an empty substring returns', L, '\tfor index != -1 {', '\tfor index != -1 && length > 0 {'],
  ['stringOf: a symbol by its description', L, '\t\treturn s.String()', '\t\treturn s.Description()'],
  ['indexOf: the last occurrence', L, '\t\tif found {\n\t\t\treturn i\n\t\t}', '\t\tif found && i+len(search) > len(source)-1 {\n\t\t\treturn i\n\t\t}'],

  // mdast-util-phrasing
  ['phrasing: no break', P, '\t"break",\n', ''],
  ['phrasing: no delete', P, '\t"delete",\n', ''],
  ['phrasing: no footnote', P, '\t"footnote",\n', ''],
  ['phrasing: no inlineMath', P, '\t"inlineMath",\n', ''],
  ['phrasing: no mdxTextExpression', P, '\t"mdxTextExpression",\n', ''],
  ['phrasing: no textDirective', P, '\t"textDirective",\n', ''],
  ['phrasing: no text', P, '\t"text",\n', ''],
  ['phrasing: html', P, '\t"textDirective",\n', '\t"textDirective",\n\t"html",\n'],

  // mdast-util-to-markdown: index.js and configure.js
  ['ToMarkdown: lone surrogates kept', M, '\tif s, ok := result.(string); ok {\n\t\treturn output(s)\n\t}\n\treturn result\n}', '\treturn result\n}'],
  ['serialize: the handlers are the defaults', M, '\tstate.Handlers = Handlers{}\n\tfor key, handler := range DefaultHandlers {\n\t\tstate.Handlers[key] = handler\n\t}', '\tstate.Handlers = DefaultHandlers'],
  ['serialize: tightDefinitions ignored', M, '\t\tstate.Join = append(state.Join, joinDefinition)\n', ''],
  ['serialize: the unknown handler for invalid values', M, '\t\tInvalid:  invalid,', '\t\tInvalid:  unknown,'],
  ['serialize: no line feed added', M, '\t\tresult = add(result, "\\n")\n', ''],
  ['serialize: a carriage return does not end', M, ' && !same(lastCode(result), 13.0) {', ' {'],
  ['serialize: the first character checked', M, '\t\treturn charCodeAt(s, length16(s)-1)', '\t\treturn charCodeAt(s, 0)'],
  ['lastCode: the method called before the length is read', M,
    '\tmethod := get(result, "charCodeAt")\n\tindex := minus(get(result, "length"), 1)\n\treturn jsop.Call(method, result, "result.charCodeAt", index)',
    '\tmethod := get(result, "charCodeAt")\n\tif !js.IsFunction(method) {\n\t\tpanic(js.NotAFunction("result.charCodeAt"))\n\t}\n\tindex := minus(get(result, "length"), 1)\n\treturn jsop.Call(method, result, "result.charCodeAt", index)'],
  ['enter: a nil stack pushed onto as empty', M, '\t\tif state.Stack == nil {\n\t\t\tpanic(js.ReadError(Undefined{}, "push"))\n\t\t}\n\t\t*state.Stack', '\t\tif state.Stack == nil {\n\t\t\tstate.Stack = &[]ConstructName{}\n\t\t}\n\t\t*state.Stack'],
  ['exit: a nil stack not popped', M, '\t\t\tif state.Stack == nil {\n\t\t\t\tpanic(js.ReadError(Undefined{}, "pop"))\n\t\t\t}\n', '\t\t\tif state.Stack == nil {\n\t\t\t\treturn\n\t\t\t}\n'],
  ['exit: the first popped', M, '\t\t\t\t*state.Stack = (*state.Stack)[:n-1]', '\t\t\t\t*state.Stack = (*state.Stack)[1:]'],
  ['invalid: another message', M, '"`, expected node"', '"`, expected a node"'],
  ['unknown: the node as its type', M, 'concat("Cannot handle unknown node `", get(value, "type"), "`")', 'concat("Cannot handle unknown node `", value, "`")'],
  ['joinDefinition: a blank line', M, '\t\treturn 0.0\n\t}\n\treturn Undefined{}\n}\n\n// configure', '\t\treturn 1.0\n\t}\n\treturn Undefined{}\n}\n\n// configure'],
  ['joinDefinition: any type after a definition', M, 'same(get(left, "type"), "definition") && same(get(left, "type"), get(right, "type"))', 'same(get(left, "type"), "definition")'],
  ['configure: MaxDepth one less', M, '\tif depth > MaxDepth {\n\t\tpanic(&RangeError{Message: "Maximum call stack size exceeded"})\n\t}\n\tif extension == nil {', '\tif depth >= MaxDepth {\n\t\tpanic(&RangeError{Message: "Maximum call stack size exceeded"})\n\t}\n\tif extension == nil {'],
  ['configure: the depth not counted', M, 'configure(base, extension.Extensions[index], depth+1)', 'configure(base, extension.Extensions[index], depth)'],
  ['configure: a nil extension is none', M, '\tif extension == nil {\n\t\tpanic(js.ReadError(nil, "extensions"))\n\t}', '\tif extension == nil {\n\t\treturn base\n\t}'],
  ['configure: subextensions after the options', M,
    '\t// First do subextensions.\n\tif extension.Extensions != nil {\n\t\tfor index := 0; index < len(extension.Extensions); index++ {\n\t\t\tconfigure(base, extension.Extensions[index], depth+1)\n\t\t}\n\t}\n',
    '\tdefer func() {\n\t\tif extension.Extensions != nil {\n\t\t\tfor index := 0; index < len(extension.Extensions); index++ {\n\t\t\t\tconfigure(base, extension.Extensions[index], depth+1)\n\t\t\t}\n\t\t}\n\t}()\n'],
  ['configure: unsafe replaced', M, 'base.Unsafe = append(base.Unsafe, extension.Unsafe...)', 'base.Unsafe = extension.Unsafe'],
  ['configure: join replaced', M, 'base.Join = append(base.Join, extension.Join...)', 'base.Join = extension.Join'],
  ['configure: handlers not assigned', M, '\t\t\tbase.Handlers[key] = handler\n', '\t\t\t_, _ = key, handler\n'],
  ['configure: options not copied', M, '\t\t\t*optionPointer(base.Options, key) = value\n', '\t\t\t_ = value\n'],
  ['configure: undefined options not copied', M, '\t\tif value := optionField(extension, key); value != nil {', '\t\tif value := optionField(extension, key); value != nil && !same(value, Undefined{}) && !same(value, nil) {'],
  ['option: undefined options as empty', M, '\tif state.Options == nil {\n\t\tpanic(js.ReadError(Undefined{}, key))\n\t}\n\tif value', '\tif state.Options == nil {\n\t\treturn Undefined{}\n\t}\n\tif value'],
  ['optionPointer: bulletOther is bullet', M, '\tcase "bulletOther":\n\t\treturn &o.BulletOther', '\tcase "bulletOther":\n\t\treturn &o.Bullet'],
  ['optionPointer: strong is emphasis', M, '\tcase "strong":\n\t\treturn &o.Strong', '\tcase "strong":\n\t\treturn &o.Emphasis'],

  // join.js
  ['joinDefaults: indented code after any block', M, '\t\t(same(get(left, "type"), "list") ||', '\t\t(true ||'],
  ['joinDefaults: indented code after fenced code', M, '(same(get(left, "type"), get(right, "type")) && formatCodeAsIndented(left, state))) {', '(same(get(left, "type"), get(right, "type")))) {'],
  ['joinDefaults: a spread of any type', M, 'has(parent, "spread") && js.TypeOf(get(parent, "spread")) == "boolean"', 'has(parent, "spread")'],
  ['joinDefaults: the spread not read with in', M, 'has(parent, "spread") && js.TypeOf(get(parent, "spread")) == "boolean"', 'js.TypeOf(get(parent, "spread")) == "boolean"'],
  ['joinDefaults: paragraph and definition joined', M, '\t\t\t\tsame(get(right, "type"), "definition") ||\n', ''],
  ['joinDefaults: a setext heading after a paragraph joined', M, '(same(get(right, "type"), "heading") && formatHeadingAsSetext(right, state))', '(same(get(right, "type"), "heading"))'],
  ['joinDefaults: spread items tight', M, '\t\tif truthy(get(parent, "spread")) {\n\t\t\treturn 1.0\n\t\t}', '\t\tif truthy(get(parent, "spread")) {\n\t\t\treturn 0.0\n\t\t}'],

  // unsafe.js
  ['unsafe: a tab before an eol safe', M, '\t{Character: "\\t", After: "[\\\\r\\\\n]", InConstruct: "phrasing"},\n', ''],
  ['unsafe: a space after an eol safe', M, '\t{Character: " ", Before: "[\\\\r\\\\n]", InConstruct: "phrasing"},\n', ''],
  ['unsafe: an image start safe', M, '\t\tCharacter:      "!",\n\t\tAfter:          "\\\\[",', '\t\tCharacter:      "!",\n\t\tAfter:          "\\\\]",'],
  ['unsafe: a number sign at the end of an ATX heading safe', M, '\t{Character: "#", InConstruct: "headingAtx", After: "(?:[\\r\\n]|$)"},\n', ''],
  ['unsafe: an ampersand before any letter', M, '\t{Character: "&", After: "[#A-Za-z]", InConstruct: "phrasing"},', '\t{Character: "&", After: "[#A-Z]", InConstruct: "phrasing"},'],
  ['unsafe: a paren in a raw destination safe', M, '\t{Character: "(", InConstruct: "destinationRaw"},\n', ''],
  ['unsafe: a right paren after any number', M, '\t{AtBreak: true, Before: "\\\\d+", Character: ")"},', '\t{AtBreak: true, Before: "\\\\d", Character: ")"},'],
  ['unsafe: an asterisk at a break before a letter', M, '\t{AtBreak: true, Character: "*", After: "(?:[ \\t\\r\\n*])"},', '\t{AtBreak: true, Character: "*", After: "(?:[ \\t\\r\\n*a])"},'],
  ['unsafe: a dash before a dash safe', M, '\t{AtBreak: true, Character: "-", After: "(?:[ \\t\\r\\n-])"},', '\t{AtBreak: true, Character: "-", After: "(?:[ \\t\\r\\n])"},'],
  ['unsafe: a dot at the end safe', M, '\t{AtBreak: true, Before: "\\\\d+", Character: ".", After: "(?:[ \\t\\r\\n]|$)"},', '\t{AtBreak: true, Before: "\\\\d+", Character: ".", After: "(?:[ \\t\\r\\n])"},'],
  ['unsafe: a less than in phrasing safe', M, '\t\tCharacter:      "<",\n\t\tAfter:          "[!/?A-Za-z]",\n\t\tInConstruct:    "phrasing",', '\t\tCharacter:      "<",\n\t\tAfter:          "[!/?A-Za-z]",\n\t\tInConstruct:    "paragraph",'],
  ['unsafe: a backslash before an eol safe', M, '\t{Character: "\\\\", After: "[\\\\r\\\\n]", InConstruct: "phrasing"},\n', ''],
  ['unsafe: an underscore escaped in spans', M, '\t{Character: "_", InConstruct: "phrasing", NotInConstruct: fullPhrasingSpans},', '\t{Character: "_", InConstruct: "phrasing"},'],
  ['unsafe: a tilde at a break safe', M, '\t{AtBreak: true, Character: "~"},\n', ''],
  ['unsafe: a grave accent in a meta safe', M, '\t\tInConstruct: []ConstructName{"codeFencedLangGraveAccent", "codeFencedMetaGraveAccent"},', '\t\tInConstruct: []ConstructName{"codeFencedLangGraveAccent"},'],
  ['fullPhrasingSpans: no reference', M, '\t"reference",\n\t"titleQuote",', '\t"titleQuote",'],
  ['compileEach: not compiled', M, '\t\tcompilePattern(pattern)\n', '\t\t_ = pattern\n'],

  // util.go: the state's functions
  ['handle: a nil zwitch called', U, '\tif s.Handle == nil {\n\t\tpanic(jsTypeError("state.handle is not a function"))\n\t}\n\treturn s.Handle.CallThis', '\treturn s.Handle.CallThis'],
  ['enter: nil Enter called', U, '\tif s.Enter == nil {\n\t\tpanic(jsTypeError("state.enter is not a function"))\n\t}\n', ''],
  ['enter: a nil exit is nothing', U, '\t\tif exit == nil {\n\t\t\tpanic(jsTypeError(name + " is not a function"))\n\t\t}\n', '\t\tif exit == nil {\n\t\t\treturn\n\t\t}\n'],
  ['enter: the exit named exit', U, 'panic(jsTypeError(name + " is not a function"))', 'panic(jsTypeError("exit is not a function"))'],
  ['createTracker: another message', U, '"state.createTracker is not a function"', '"state.tracker is not a function"'],
  ['containerFlow: another message', U, '"state.containerFlow is not a function"', '"state.containerPhrasing is not a function"'],
  ['containerPhrasing: another message', U, '"state.containerPhrasing is not a function"))\n\t}\n\treturn s.ContainerPhrasing', '"state.phrasing is not a function"))\n\t}\n\treturn s.ContainerPhrasing'],
  ['indentLines: another message', U, '"state.indentLines is not a function"', '"state.indent is not a function"'],
  ['readIndentLines: read at the call', U, '\tfn := s.IndentLines\n\treturn func(value any, mapFn Map) string {\n', '\treturn func(value any, mapFn Map) string {\n\t\tfn := s.IndentLines\n'],
  ['readIndentLines: nil not checked', U, '\t\tif fn == nil {\n\t\t\tpanic(jsTypeError("state.indentLines is not a function"))\n\t\t}\n\t\treturn fn(value, mapFn)', '\t\treturn fn(value, mapFn)'],
  ['readSafe: read at the call', U, '\tfn := s.Safe\n\treturn func(input any, config *SafeConfig) string {\n', '\treturn func(input any, config *SafeConfig) string {\n\t\tfn := s.Safe\n'],
  ['readSafe: nil not checked', U, '\t\tif fn == nil {\n\t\t\tpanic(jsTypeError("state.safe is not a function"))\n\t\t}\n\t\treturn fn(input, config)', '\t\treturn fn(input, config)'],
  ['safe: another message', U, '"state.safe is not a function"', '"safe is not a function"'],
  ['associationId: another message', U, '"state.associationId is not a function"', '"state.association is not a function"'],
  ['compilePattern: another message', U, '"state.compilePattern is not a function"', '"state.compile is not a function"'],
  ['stack: undefined as empty', U, '\tif s.Stack == nil {\n\t\tpanic(js.ReadError(Undefined{}, key))\n\t}\n\treturn *s.Stack', '\tif s.Stack == nil {\n\t\treturn nil\n\t}\n\treturn *s.Stack'],
  ['trackFields: nil info read', U, '\tif info == nil {\n\t\treturn nil\n\t}\n\treturn &info.TrackFields', '\treturn &info.TrackFields'],

  // association.js and decode
  ['association: the label read once', U, '\t\tif label := get(node, "label"); truthy(label) {', '\t\tif label := any(nil); truthy(label) {'],
  ['association: the identifier when there is a label', U, 'if truthy(get(node, "label")) || !truthy(get(node, "identifier")) {', 'if !truthy(get(node, "identifier")) {'],
  ['association: a falsy label as itself', U, '\t\t\treturn label\n\t\t}\n\t\treturn ""', '\t\t\treturn label\n\t\t}\n\t\treturn get(node, "label")'],
  ['association: the identifier not decoded', U, '\treturn decodeString(get(node, "identifier"))', '\treturn get(node, "identifier")'],
  ['decodeString: no replace of a non-string read', U, '\tmethod := get(value, "replace")\n', '\tvar method any = Undefined{}\n'],
  ['decodeString: the replace called without this', U, 'return jsop.Call(method, value, "value.replace",', 'return jsop.Call(method, nil, "value.replace",'],
  ['decodeString: another flag', U, 'Flags: "gi"},', 'Flags: "g"},'],
  ['decodeReplacement: the escape not returned', U, '\tif truthy(arg(1)) {\n\t\treturn arg(1)\n\t}', '\tif false {\n\t\treturn arg(1)\n\t}'],
  ['decodeReplacement: hexadecimal as decimal', U, '\t\tif hex {', '\t\tif false && hex {'],
  ['decodeReplacement: a named reference not decoded', U, 'ok && characters != "" {\n\t\treturn characters', 'false && ok && characters != "" {\n\t\treturn characters'],
  ['decodeReplacement: no match for an unknown name', U, '\treturn arg(0)\n}', '\treturn arg(2)\n}'],

  // check-*.js
  ['markerOf: a falsy option used', U, '\tif value := option(state, key); truthy(value) {', '\tif value := option(state, key); !jsvalue.IsNullish(value) {'],
  ['checkBullet: a dot allowed', U, 'if !oneOf(marker, "*", "+", "-") {\n\t\tpanic(&Error{Message: concat("Cannot serialize items with `", marker,\n\t\t\t"` for `options.bullet`', 'if !oneOf(marker, "*", "+", "-", ".") {\n\t\tpanic(&Error{Message: concat("Cannot serialize items with `", marker,\n\t\t\t"` for `options.bullet`'],
  ['checkBullet: another message', U, '"` for `options.bullet`, expected `*`, `+`, or `-`"', '"` for `options.bullet`, expected `*` or `-`"'],
  ['checkBulletOrdered: a paren not allowed', U, 'if !oneOf(marker, ".", ")") {', 'if !oneOf(marker, ".") {'],
  ['checkBulletOther: the default dash for any bullet', U, '\t\tif bullet == "*" {\n\t\t\treturn "-"\n\t\t}\n\t\treturn "*"', '\t\treturn "-"'],
  ['checkBulletOther: the same as the bullet allowed', U, '\tif same(bulletOther, bullet) {', '\tif false && same(bulletOther, bullet) {'],
  ['checkEmphasis: a dash allowed', U, 'if !oneOf(marker, "*", "_") {\n\t\tpanic(&Error{Message: concat("Cannot serialize emphasis', 'if !oneOf(marker, "*", "_", "-") {\n\t\tpanic(&Error{Message: concat("Cannot serialize emphasis'],
  ['checkFence: a dash allowed', U, 'if !oneOf(marker, "`", "~") {', 'if !oneOf(marker, "`", "~", "-") {'],
  ['checkListItemIndent: mixed not allowed', U, 'if !oneOf(style, "tab", "one", "mixed") {', 'if !oneOf(style, "tab", "one") {'],
  ['checkQuote: a grave accent allowed', U, 'if !oneOf(marker, "\\"", "\'") {', 'if !oneOf(marker, "\\"", "\'", "`") {'],
  ['checkRuleRepetition: 3 not allowed', U, '\tif jsop.Less(repetition, 3.0) {', '\tif jsop.Less(repetition, 4.0) {'],
  ['checkRuleRepetition: compared as a number', U, '\tif jsop.Less(repetition, 3.0) {', '\tif toNumber(repetition) < 3 {'],
  ['checkRuleRepetition: the default 4', U, '\tvar repetition any = 3.0\n', '\tvar repetition any = 4.0\n'],
  ['checkRule: a plus allowed', U, 'if !oneOf(marker, "*", "-", "_") {', 'if !oneOf(marker, "*", "-", "_", "+") {'],
  ['checkStrong: a dash allowed', U, 'if !oneOf(marker, "*", "_") {\n\t\tpanic(&Error{Message: concat("Cannot serialize strong', 'if !oneOf(marker, "*", "_", "-") {\n\t\tpanic(&Error{Message: concat("Cannot serialize strong'],
  ['oneOf: by the string of the value', U, '\t\tif same(value, m) {', '\t\tif toStr(value) == m {'],

  // compile-pattern.js and exec
  ['compilePattern: a nil pattern compiled', U, '\tif pattern == nil {\n\t\tpanic(js.ReadError(nil, "_compiled"))\n\t}\n\tcompiled := kept(pattern)', '\tcompiled := kept(pattern)'],
  ['compilePattern: no spaces after the break', U, '\t\t\tbefore += "[\\\\r\\\\n][\\\\t ]*"', '\t\t\tbefore += "[\\\\r\\\\n]"'],
  ['compilePattern: a falsy before used', U, '\t\tif truthy(pattern.Before) {', '\t\tif pattern.Before != nil {'],
  ['compilePattern: before without a group', U, '\t\t\tsource += "(" + before + ")"', '\t\t\tsource += "(?:" + before + ")"'],
  ['compilePattern: the character not escaped', U, '\t\tif strings.ContainsAny(pattern.Character, regexSpecial) {\n\t\t\tsource += "\\\\"\n\t\t}\n', ''],
  ['compilePattern: after not grouped', U, '\t\t\tsource += concat("(?:", pattern.After, ")")', '\t\t\tsource += concat("", pattern.After, "")'],
  ['compilePattern: a falsy after used', U, '\t\tif truthy(pattern.After) {', '\t\tif pattern.After != nil {'],
  ['compilePattern: not kept', U, '\t\tcompiled = keep(pattern, expression)\n\t}\n\n\treturn compiled', '\t\tcompiled = expression\n\t}\n\n\treturn compiled'],
  ['compilePattern: compiled again when it is kept', U, '\tcompiled := kept(pattern)\n\tif compiled == nil {', '\tcompiled := kept(pattern)\n\tif compiled == nil || compiled != nil {'],
  ['regexSpecial: no dot', U, 'const regexSpecial = "|\\\\{}()[]^$+*?.-"', 'const regexSpecial = "|\\\\{}()[]^$+*?-"'],
  ['exec: past the end searched', U, '\tif lastIndex > length16(value) {\n\t\treturn nil, 0\n\t}\n\tfrom :=', '\tif lastIndex > length16(value) {\n\t\tlastIndex = length16(value)\n\t}\n\tfrom :='],
  ['exec: the group\'s length in bytes', U, '\t\tresult.glen = length16(text[m[2]:m[3]])', '\t\tresult.glen = m[3] - m[2]'],
  ['exec: the index from the start', U, '\tstart := base + unitOffset(text, m[0])', '\tstart := unitOffset(text, m[0])'],
  ['exec: a lone surrogate searched as its bytes', U, 'expression.FindStringSubmatchIndex(searchable(text))', 'expression.FindStringSubmatchIndex(text)'],
  ['exec: a search from inside an astral character counted from lastIndex', U, '\tbase := length16(value[:from])', '\tbase := lastIndex'],
  ['searchable: only the first lone surrogate', U, '\t\t\tb[i], b[i+1], b[i+2] = 0xEF, 0xBF, 0xBD\n\t\t\ti += 2\n', '\t\t\tb[i], b[i+1], b[i+2] = 0xEF, 0xBF, 0xBD\n\t\t\tbreak\n'],

  // container-flow.js
  ['containerFlow: MaxDepth one less', U, '\tstate.depth++\n\tdefer func() { state.depth-- }()\n\tif state.depth > MaxDepth {\n\t\tpanic(&RangeError{Message: "Maximum call stack size exceeded"})\n\t}\n\n\tindexStack := state.IndexStack\n\tchildren := get(parent, "children")\n\tif !truthy(children) {\n\t\tchildren = jsvalue.NewArray()\n\t}\n\ttracker := state.createTracker(info)',
    '\tstate.depth++\n\tdefer func() { state.depth-- }()\n\tif state.depth >= MaxDepth {\n\t\tpanic(&RangeError{Message: "Maximum call stack size exceeded"})\n\t}\n\n\tindexStack := state.IndexStack\n\tchildren := get(parent, "children")\n\tif !truthy(children) {\n\t\tchildren = jsvalue.NewArray()\n\t}\n\ttracker := state.createTracker(info)'],
  ['containerFlow: the depth not restored', U, '\tstate.depth++\n\tdefer func() { state.depth-- }()\n\tif state.depth > MaxDepth {\n\t\tpanic(&RangeError{Message: "Maximum call stack size exceeded"})\n\t}\n\n\tindexStack := state.IndexStack\n\tchildren := get(parent, "children")\n\tif !truthy(children) {\n\t\tchildren = jsvalue.NewArray()\n\t}\n\ttracker := state.createTracker(info)',
    '\tstate.depth++\n\tif state.depth > MaxDepth {\n\t\tpanic(&RangeError{Message: "Maximum call stack size exceeded"})\n\t}\n\n\tindexStack := state.IndexStack\n\tchildren := get(parent, "children")\n\tif !truthy(children) {\n\t\tchildren = jsvalue.NewArray()\n\t}\n\ttracker := state.createTracker(info)'],
  ['containerFlow: the index not set', U, '\t\tsetLastIndex(indexStack, index)\n\n\t\tcurrent := tracker.Current()\n\t\tresults = append(results, tracker.Move(', '\t\tcurrent := tracker.Current()\n\t\tresults = append(results, tracker.Move('],
  ['containerFlow: the info after an eol', U, '\t\t\tSafeFields:  SafeFields{Before: "\\n", After: "\\n"},\n\t\t\tTrackFields: current,\n\t\t})))', '\t\t\tSafeFields:  SafeFields{Before: "", After: "\\n"},\n\t\t\tTrackFields: current,\n\t\t})))'],
  ['containerFlow: the last bullet kept', U, '\t\tif !same(get(child, "type"), "list") {\n\t\t\tstate.BulletLastUsed = ""\n\t\t}', '\t\tif false {\n\t\t\tstate.BulletLastUsed = ""\n\t\t}'],
  ['containerFlow: nothing between', U, '\t\t\tresults = append(results, tracker.Move(between(child, get(children, itoa(index+1)), parent, state)))', '\t\t\t_ = between'],
  ['containerFlow: between the child and itself', U, 'between(child, get(children, itoa(index+1)), parent, state)', 'between(child, child, parent, state)'],
  ['containerFlow: the index not popped', U, '\tpopIndex(indexStack)\n\n\treturn strings.Join(results, "")\n}\n\n// pushIndex', '\treturn strings.Join(results, "")\n}\n\n// pushIndex'],
  ['pushIndex: a nil stack as empty', U, '\tif indexStack == nil {\n\t\tpanic(js.ReadError(Undefined{}, "push"))\n\t}\n\t*indexStack', '\tif indexStack == nil {\n\t\tindexStack = &[]int{}\n\t}\n\t*indexStack'],
  ['between: the first join first', U, '\tindex := len(state.Join)\n\n\tfor index != 0 {\n\t\tindex--\n', '\tfor index := 0; index < len(state.Join); index++ {\n'],
  ['between: a nil join skipped', U, '\t\tif index >= len(state.Join) || state.Join[index] == nil {\n\t\t\tpanic(jsTypeError("state.join[index] is not a function"))\n\t\t}', '\t\tif index >= len(state.Join) || state.Join[index] == nil {\n\t\t\tcontinue\n\t\t}'],
  ['between: true decides nothing', U, '\t\tif same(result, true) || same(result, 1.0) {\n\t\t\tbreak\n\t\t}', '\t\tif same(result, 1.0) {\n\t\t\tbreak\n\t\t}'],
  ['between: a number is that many line endings', U, '\t\t\treturn repeat("\\n", add(1.0, result))', '\t\t\treturn repeat("\\n", result)'],
  ['between: false is a blank line', U, '\t\t\treturn "\\n\\n<!---->\\n\\n"', '\t\t\treturn "\\n\\n"'],

  // container-phrasing.js
  ['containerPhrasing: MaxDepth one less', U, '\tif state.depth > MaxDepth {\n\t\tpanic(&RangeError{Message: "Maximum call stack size exceeded"})\n\t}\n\n\tindexStack := state.IndexStack\n\tchildren := get(parent, "children")\n\tif !truthy(children) {\n\t\tchildren = jsvalue.NewArray()\n\t}\n\tresults := []string{}',
    '\tif state.depth >= MaxDepth {\n\t\tpanic(&RangeError{Message: "Maximum call stack size exceeded"})\n\t}\n\n\tindexStack := state.IndexStack\n\tchildren := get(parent, "children")\n\tif !truthy(children) {\n\t\tchildren = jsvalue.NewArray()\n\t}\n\tresults := []string{}'],
  ['containerPhrasing: the tracker made before the push', U, '\tpushIndex(indexStack, -1)\n\ttracker := state.createTracker(trackFields(info))\n', '\ttracker := state.createTracker(trackFields(info))\n\tpushIndex(indexStack, -1)\n'],
  ['containerPhrasing: the last child peeks', U, '\t\tif jsop.Less(float64(index+1), get(children, "length")) {', '\t\tif jsop.Less(float64(index), get(children, "length")) {'],
  ['containerPhrasing: the after of the parent for every child', U, '\t\t\tafter = peek(state, children, index+1, parent, tracker)', '\t\t\tafter = info.After'],
  ['containerPhrasing: html after a carriage return kept', U, '(before == "\\r" || before == "\\n") && same(get(child, "type"), "html")', 'before == "\\n" && same(get(child, "type"), "html")'],
  ['containerPhrasing: html after an eol kept', U, '\t\t\tresults[len(results)-1] = trailingEol.ReplaceAllString(results[len(results)-1], " ")\n', ''],
  ['containerPhrasing: before not a space after the html fix', U, '\t\t\tbefore = " "\n', ''],
  ['containerPhrasing: the tracker not reset', U, '\t\t\ttracker = state.createTracker(trackFields(info))\n\t\t\ttracker.Move(strings.Join(results, ""))\n', ''],
  ['containerPhrasing: after and before swapped', U, '\t\t\tSafeFields:  SafeFields{After: after, Before: before},', '\t\t\tSafeFields:  SafeFields{After: before, Before: after},'],
  ['containerPhrasing: the start never encoded', U, '\t\tif encodeAfter != "" && sameValue(encodeAfter, sliceOf(value, "value.slice", 0, 1)) {', '\t\tif false && encodeAfter != "" && sameValue(encodeAfter, sliceOf(value, "value.slice", 0, 1)) {'],
  ['containerPhrasing: the start encoded whatever it is', U, '\t\tif encodeAfter != "" && sameValue(encodeAfter, sliceOf(value, "value.slice", 0, 1)) {', '\t\tif encodeAfter != "" {'],
  ['containerPhrasing: the info kept', U, '\t\tstate.AttentionEncodeSurroundingInfo = nil\n\t\tencodeAfter = ""', '\t\tencodeAfter = ""'],
  ['containerPhrasing: encodeAfter kept', U, '\t\tstate.AttentionEncodeSurroundingInfo = nil\n\t\tencodeAfter = ""', '\t\tstate.AttentionEncodeSurroundingInfo = nil'],
  ['containerPhrasing: the end before never encoded', U, '\t\t\t\tencodingInfo.Before &&\n', '\t\t\t\tfalse &&\n'],
  ['containerPhrasing: encodeAfter never set', U, '\t\t\tif encodingInfo.After {\n\t\t\t\tencodeAfter = after\n\t\t\t}', '\t\t\tif false {\n\t\t\t\tencodeAfter = after\n\t\t\t}'],
  ['containerPhrasing: the tracker not moved', U, '\t\ttracker.Move(value)\n\t\t// results.push(value)', '\t\t// results.push(value)'],
  ['containerPhrasing: before the first unit', U, '\t\tlast := sliceOf(value, "value.slice", -1)', '\t\tlast := sliceOf(value, "value.slice", 0, 1)'],
  ['containerPhrasing: lone surrogates given up when the children are joined', U, '\tpopIndex(indexStack)\n\n\treturn strings.Join(results, "")\n}\n\n// trailingEol', '\tpopIndex(indexStack)\n\n\treturn output(strings.Join(results, ""))\n}\n\n// trailingEol'],
  ['trailingEol: CR LF as one CR', U, 'var trailingEol = regexp.MustCompile(`(\\r?\\n|\\r)$`)', 'var trailingEol = regexp.MustCompile(`(\\n|\\r)$`)'],
  ['peek: no zwitch read as no handlers', U, '\tif state.Handle == nil {\n\t\tpanic(js.ReadError(Undefined{}, "handlers"))\n\t}\n\thandlers := state.Handle.Handlers', '\tif state.Handle == nil {\n\t\treturn ""\n\t}\n\thandlers := state.Handle.Handlers'],
  ['peek: the handlers of the state', U, '\thandlers := state.Handle.Handlers', '\thandlers := state.Handlers'],
  ['peek: a symbol type as its string', U, '\tif _, isSymbol := key.(jsvalue.Symbol); isSymbol {\n\t\treturn ""\n\t}\n', ''],
  ['peek: nil handlers as empty', U, '\tif handlers == nil {\n\t\tif name, ok := propertyKey(key); ok {\n\t\t\tpanic(js.ReadError(Undefined{}, name))\n\t\t}\n\t\tpanic(jsTypeError("Cannot read properties of undefined"))\n\t}\n', ''],
  ['peek: a key named where V8 names none', U, '\t\tif name, ok := propertyKey(key); ok {\n\t\t\tpanic(js.ReadError(Undefined{}, name))\n\t\t}\n', '\t\tname, _ := propertyKey(key)\n\t\tpanic(js.ReadError(Undefined{}, name))\n'],
  ['peek: the handlers read after the child', U,
    '\tif state.Handle == nil {\n\t\tpanic(js.ReadError(Undefined{}, "handlers"))\n\t}\n\thandlers := state.Handle.Handlers\n\tkey := get(get(children, itoa(index)), "type")\n',
    '\tkey := get(get(children, itoa(index)), "type")\n\tif state.Handle == nil {\n\t\tpanic(js.ReadError(Undefined{}, "handlers"))\n\t}\n\thandlers := state.Handle.Handlers\n'],
  ['peek: nil handlers after the symbol check', U,
    '\tif handlers == nil {\n\t\tif name, ok := propertyKey(key); ok {\n\t\t\tpanic(js.ReadError(Undefined{}, name))\n\t\t}\n\t\tpanic(jsTypeError("Cannot read properties of undefined"))\n\t}\n\tif _, isSymbol := key.(jsvalue.Symbol); isSymbol {\n\t\treturn ""\n\t}\n',
    '\tif _, isSymbol := key.(jsvalue.Symbol); isSymbol {\n\t\treturn ""\n\t}\n\tif handlers == nil {\n\t\tif name, ok := propertyKey(key); ok {\n\t\t\tpanic(js.ReadError(Undefined{}, name))\n\t\t}\n\t\tpanic(jsTypeError("Cannot read properties of undefined"))\n\t}\n'],
  ['peek: the child not read again before the TypeError', U,
    '\tchild := get(children, itoa(index))\n\tif fn == nil {\n\t\tpanic(jsTypeError("handle is not a function"))\n\t}\n',
    '\tif fn == nil {\n\t\tpanic(jsTypeError("handle is not a function"))\n\t}\n\tchild := get(children, itoa(index))\n'],
  ['propertyKey: a symbol as other keys', U, '\tcase jsvalue.Symbol:\n\t\treturn describe(x), true\n', ''],
  ['propertyKey: a long symbol written whole', U, '\tcase jsvalue.Symbol:\n\t\treturn describe(x), true\n', '\tcase jsvalue.Symbol:\n\t\treturn x.String(), true\n'],
  ['propertyKey: a Map without a name', U, '\tcase *jsvalue.Map:\n\t\treturn "#<Map>", true\n', ''],
  ['propertyKey: a Set as a Map', U, '\tcase *jsvalue.Set:\n\t\treturn "#<Set>", true\n', '\tcase *jsvalue.Set:\n\t\treturn "#<Map>", true\n'],
  ['propertyKey: an ArrayBuffer without a name', U, '\tcase *jsvalue.ArrayBuffer:\n\t\treturn "#<ArrayBuffer>", true\n', ''],
  ['propertyKey: a DataView without a name', U, '\tcase *jsvalue.DataView:\n\t\treturn "#<DataView>", true\n', ''],
  ['propertyKey: an error without a name', U, '\tcase error:\n\t\treturn toStr(key), true\n', ''],
  ['propertyKey: an error as an object', U, '\tcase error:\n\t\treturn toStr(key), true\n', '\tcase error:\n\t\treturn "#<Error>", true\n'],
  ['propertyKey: a plain object by its string', U, '\tcase *jsvalue.Object:\n\t\tif x != nil {\n\t\t\treturn "#<Object>", !x.Has("toString") && !x.Has("constructor")\n\t\t}\n', ''],
  ['propertyKey: a toString of its own not looked at', U, 'return "#<Object>", !x.Has("toString") && !x.Has("constructor")', 'return "#<Object>", !x.Has("constructor")'],
  ['propertyKey: a constructor of its own not looked at', U, 'return "#<Object>", !x.Has("toString") && !x.Has("constructor")', 'return "#<Object>", !x.Has("toString")'],
  ['propertyKey: every object by its string', U, '\tif js.IsFunction(key) || !js.IsObject(key) {\n\t\treturn toStr(key), true\n\t}\n', '\tif true {\n\t\treturn toStr(key), true\n\t}\n'],
  ['propertyKey: a host object named as other objects', U, '\tif _, isHost := key.(js.Getter); isHost {\n\t\treturn "[object Object]", true\n\t}\n', ''],
  ['peekInherited: toString gives nothing', U, '\tcase "toString":\n\t\treturn "["\n', '\tcase "toString":\n\t\treturn ""\n'],
  ['peek: inherited names are none', U, '\t\tif !js.ObjectPrototypeNames[name] {\n\t\t\treturn ""\n\t\t}\n\t\treturn peekInherited(name, get(children, itoa(index)))', '\t\treturn ""'],
  ['peek: the handler itself, not its peek', U, '\tif handler.Peek != nil {\n\t\tfn = handler.Peek\n\t}', '\tif false {\n\t\tfn = handler.Peek\n\t}'],
  ['peek: an object without a peek is none', U, '\tif fn == nil {\n\t\tpanic(jsTypeError("handle is not a function"))\n\t}', '\tif fn == nil {\n\t\treturn ""\n\t}'],
  ['peek: the info of the node before', U, '\t\tSafeFields:  SafeFields{Before: "", After: ""},\n\t\tTrackFields: current,\n\t})\n\treturn charAtOf(result)', '\t\tSafeFields:  SafeFields{Before: "x", After: ""},\n\t\tTrackFields: current,\n\t})\n\treturn charAtOf(result)'],
  ['peek: the child read once', U, '\tkey := get(get(children, itoa(index)), "type")\n', '\tfirst := get(children, itoa(index))\n\tkey := get(first, "type")\n',
    '\tchild := get(children, itoa(index))\n\tif fn == nil {', '\tchild := first\n\tif fn == nil {'],
  ['peekInherited: constructor gives the node', U, '\tcase "constructor":\n\t\treturn charAtOf(child)', '\tcase "constructor":\n\t\treturn ""'],
  ['peekInherited: __proto__ like the others', U, '\tcase "__proto__":\n\t\tpanic(jsTypeError("handle is not a function"))\n', ''],
  ['peekInherited: toLocaleString like the others', U, '\tcase "toLocaleString":\n\t\tpanic(jsTypeError("Object.prototype.toLocaleString called on null or undefined"))\n', ''],
  ['charAtOf: the first byte', U, '\t\treturn charAt(s, 0)\n\t}\n\tmethod := get(result, "charAt")', '\t\treturn s[:min(1, len(s))]\n\t}\n\tmethod := get(result, "charAt")'],
  ['charAtOf: no charAt of a non-string read', U, '\tmethod := get(result, "charAt")\n', '\tvar method any = Undefined{}\n'],
  ['sliceOf: a string from the start', U, '\t\treturn sliceFrom(s, start)\n\t}\n\tif b, ok := value.([]byte); ok {', '\t\treturn sliceFrom(s, 0)\n\t}\n\tif b, ok := value.([]byte); ok {'],
  ['sliceOf: an array as a value without slice', U, '\tif jsvalue.IsArray(value) {\n\t\titems := jsvalue.Items(value)', '\tif false && jsvalue.IsArray(value) {\n\t\titems := jsvalue.Items(value)'],
  ['sliceOf: an array\'s slice from the start', U, '\t\tfor i := from; i < to; i++ {\n\t\t\tout.Push(items[i])\n\t\t}', '\t\t_ = from\n\t\tfor i := 0; i < to; i++ {\n\t\t\tout.Push(items[i])\n\t\t}'],

  // encode-character-reference.js and encode-info.js
  ['encodeCharacterReference: lower case', U, 'strings.ToUpper(strconv.FormatInt(int64(code), 16))', 'strconv.FormatInt(int64(code), 16)'],
  ['encodeCharacterReference: decimal', U, 'strings.ToUpper(strconv.FormatInt(int64(code), 16))', 'strings.ToUpper(strconv.FormatInt(int64(code), 10))'],
  ['encodeCharacterReference: NaN as 0', U, '\t\treturn "&#xNAN;"\n', '\t\treturn "&#x0;"\n'],
  ['encodeInfo: letters around an underscore not encoded', U, '\t\t\tif marker == "_" {\n\t\t\t\treturn EncodeSides{Inside: true, Outside: true}\n\t\t\t}', '\t\t\tif false {\n\t\t\t\treturn EncodeSides{Inside: true, Outside: true}\n\t\t\t}'],
  ['encodeInfo: letter outside, whitespace inside, the inside kept', U, '\t\tif insideKind == 1 {\n\t\t\t// Whitespace inside: encode both (letter, whitespace).\n\t\t\treturn EncodeSides{Inside: true, Outside: true}', '\t\tif insideKind == 1 {\n\t\t\t// Whitespace inside: encode both (letter, whitespace).\n\t\t\treturn EncodeSides{Inside: false, Outside: true}'],
  ['encodeInfo: letter outside, punctuation inside, nothing encoded', U, '\t\t// Punctuation inside: encode outer (letter)\n\t\treturn EncodeSides{Inside: false, Outside: true}', '\t\t// Punctuation inside: encode outer (letter)\n\t\treturn EncodeSides{Inside: false, Outside: false}'],
  ['encodeInfo: whitespace on both sides, the outside kept', U, '\t\t\t// Whitespace inside: encode both (whitespace).\n\t\t\treturn EncodeSides{Inside: true, Outside: true}', '\t\t\t// Whitespace inside: encode both (whitespace).\n\t\t\treturn EncodeSides{Inside: true, Outside: false}'],
  ['encodeInfo: punctuation outside, whitespace inside, the inside kept', U, '\t\t// Whitespace inside: encode inner (whitespace).\n\t\treturn EncodeSides{Inside: true, Outside: false}', '\t\t// Whitespace inside: encode inner (whitespace).\n\t\treturn EncodeSides{Inside: false, Outside: false}'],
  ['encodeInfo: whitespace as letters outside', U, '\t// Whitespace outside:\n\tif outsideKind == 1 {', '\t// Whitespace outside:\n\tif outsideKind == 3 {'],

  // format-*.js
  ['formatCodeAsIndented: fences any falsy value', U, '\treturn same(option(state, "fences"), false) &&', '\treturn !truthy(option(state, "fences")) &&'],
  ['formatCodeAsIndented: info allowed', U, '\t\t!truthy(get(node, "lang")) &&\n\t\t// And there’s a non-whitespace character…', '\t\t// And there’s a non-whitespace character…'],
  ['formatCodeAsIndented: blank edges allowed', U, '\t\t!blankEdge.MatchString(toStr(get(node, "value")))', '\t\ttrue'],
  ['blankEdge: a blank first line only', U, 'regexp.MustCompile(`^[\\t ]*(?:[\\r\\n]|$)|(?:^|[\\r\\n])[\\t ]*$`)', 'regexp.MustCompile(`^[\\t ]*(?:[\\r\\n]|$)`)'],
  ['notSpaceOrEol: tabs are space', U, 'notSpaceOrEol = regexp.MustCompile(`[^ \\r\\n]`)', 'notSpaceOrEol = regexp.MustCompile(`[^ \\t\\r\\n]`)'],
  ['formatHeadingAsSetext: values not looked at', U, '\t\tif (has(node, "value") && eolAnywhere.MatchString(toStr(get(node, "value")))) ||', '\t\tif false ||'],
  ['formatHeadingAsSetext: breaks not looked at', U, '\t\t\tsame(get(node, "type"), "break") {\n\t\t\tliteralWithBreak = true', '\t\t\tfalse {\n\t\t\tliteralWithBreak = true'],
  ['formatHeadingAsSetext: the walk goes on', U, '\t\t\treturn unistutilvisit.EXIT\n', '\t\t\treturn unistutilvisit.CONTINUE\n'],
  ['formatHeadingAsSetext: depth 3 set', U, 'jsop.Less(get(node, "depth"), 3.0)) &&', 'jsop.Less(get(node, "depth"), 4.0)) &&'],
  ['formatHeadingAsSetext: an empty heading set', U, '\t\ttruthy(mdastutiltostring.ToString(node)) &&\n\t\t(truthy(option(state, "setext"))', '\t\t(truthy(option(state, "setext"))'],
  ['formatHeadingAsSetext: setext ignored', U, '(truthy(option(state, "setext")) || literalWithBreak)', '(literalWithBreak)'],
  ['eolAnywhere: CR not', U, 'var eolAnywhere = regexp.MustCompile(`\\r?\\n|\\r`)', 'var eolAnywhere = regexp.MustCompile(`\\r?\\n`)'],
  ['formatLinkAsAutolink: resourceLink ignored', U, '\treturn !truthy(option(state, "resourceLink")) &&\n\t\t// If there’s a url…', '\treturn true &&\n\t\t// If there’s a url…'],
  ['formatLinkAsAutolink: a title allowed', U, '\t\t!truthy(get(node, "title")) &&\n', ''],
  ['formatLinkAsAutolink: several children allowed', U, '\t\tsame(get(get(node, "children"), "length"), 1.0) &&\n', ''],
  ['formatLinkAsAutolink: a child of another type', U, '\t\tsame(get(get(get(node, "children"), "0"), "type"), "text") &&\n', ''],
  ['formatLinkAsAutolink: mailto not looked at', U, '(same(raw, get(node, "url")) || same(add("mailto:", raw), get(node, "url")))', '(same(raw, get(node, "url")))'],
  ['formatLinkAsAutolink: any url', U, '(same(raw, get(node, "url")) || same(add("mailto:", raw), get(node, "url")))', '(true)',
    '\traw := mdastutiltostring.ToString(node)\n', '\traw := mdastutiltostring.ToString(node)\n\t_ = raw\n'],
  ['protocol: Go\'s i flag', U, 'protocol = regexp.MustCompile(`^[A-Za-z][A-Za-z+.-]+:`)', 'protocol = regexp.MustCompile(`(?i)^[a-z][a-z+.-]+:`)'],
  ['protocol: one letter', U, 'protocol = regexp.MustCompile(`^[A-Za-z][A-Za-z+.-]+:`)', 'protocol = regexp.MustCompile(`^[A-Za-z][A-Za-z+.-]*:`)'],
  ['autolinkUnsafe: angle brackets allowed', U, 'autolinkUnsafe = regexp.MustCompile("[\\x00- <>\\x7f]")', 'autolinkUnsafe = regexp.MustCompile("[\\x00- \\x7f]")'],
  ['controlOrSpace: DEL allowed', U, 'controlOrSpace = regexp.MustCompile("[\\x00- \\x7f]")', 'controlOrSpace = regexp.MustCompile("[\\x00- ]")'],

  // indent-lines.js
  ['indentLines: blank lines not blank', U, 'result = append(result, mapFn(value, line, !truthy(value)))', 'result = append(result, mapFn(value, line, false))'],
  ['indentLines: the line endings dropped', U, '\t\tresult = append(result, text)\n\t\tstart = index + length16(text)', '\t\tstart = index + length16(text)'],
  ['indentLines: the lines not counted', U, '\t\tstart = index + length16(text)\n\t\tline++', '\t\tstart = index + length16(text)'],
  ['indentLines: the last line dropped', U, '\tone(sliceOf(value, "value.slice", start))\n\n\treturn strings.Join(result, "")', '\treturn strings.Join(result, "")'],
  ['eolExec: lastIndex not kept', U, '\tlastIndex := state.eolLastIndex\n', '\tlastIndex := 0\n'],
  ['eolExec: lastIndex not reset', U, '\tif i < 0 {\n\t\tstate.eolLastIndex = 0\n\t\treturn 0, "", false\n\t}', '\tif i < 0 {\n\t\treturn 0, "", false\n\t}'],
  ['eolExec: CR LF as two', U, '\tif s[at] == \'\\r\' && at+1 < len(s) && s[at+1] == \'\\n\' {\n\t\ttext = "\\r\\n"\n\t}', ''],

  // pattern-in-scope.js
  ['patternInScope: notInConstruct ignored', U, '\treturn listInScope(state, pattern.InConstruct, true) &&\n\t\t!listInScope(state, pattern.NotInConstruct, false)', '\treturn listInScope(state, pattern.InConstruct, true)'],
  ['patternInScope: no inConstruct is out of scope', U, 'listInScope(state, pattern.InConstruct, true) &&', 'listInScope(state, pattern.InConstruct, false) &&'],
  ['listInScope: a string not a list of one', U, '\tif s, ok := list.(string); ok {\n\t\tlist = []string{s}\n\t}\n', ''],
  ['listInScope: an empty list is a list', U, '\tif !truthy(list) || same(get(list, "length"), 0.0) {', '\tif !truthy(list) {'],
  ['listInScope: the first construct only', U, '\tfor index := 0; jsop.Less(float64(index), get(list, "length")); index++ {', '\tfor index := 0; index < 1; index++ {'],

  // safe.js
  ['safe: nil config as empty', U, '\tif config == nil {\n\t\tpanic(js.ReadError(Undefined{}, "before"))\n\t}\n\tvar in any', '\tif config == nil {\n\t\tconfig = &SafeConfig{}\n\t}\n\tvar in any'],
  ['safe: a falsy input as itself', U, '\tvar in any = ""\n\tif truthy(input) {\n\t\tin = input\n\t}', '\tvar in any = input'],
  ['safe: patterns out of scope used', U, '\t\tif !patternInScope(state, pattern) {\n\t\t\tcontinue\n\t\t}\n', ''],
  ['safe: before from atBreak only', U, '\t\t\tbefore := pattern.Before != nil || pattern.AtBreak', '\t\t\tbefore := pattern.AtBreak'],
  ['safe: before from a truthy before', U, '\t\t\tbefore := pattern.Before != nil || pattern.AtBreak', '\t\t\tbefore := truthy(pattern.Before) || pattern.AtBreak'],
  ['safe: after from a truthy after', U, '\t\t\tafter := pattern.After != nil\n', '\t\t\tafter := truthy(pattern.After)\n'],
  ['safe: no group is no error', U, '\t\t\t\tif m.glen < 0 {\n\t\t\t\t\tpanic(js.ReadError(Undefined{}, "length"))\n\t\t\t\t}\n', '\t\t\t\tif m.glen < 0 {\n\t\t\t\t\tm.glen = 0\n\t\t\t\t}\n'],
  ['safe: the position at the match', U, '\t\t\t\tposition += m.glen\n', ''],
  ['safe: a later match keeps its before', U, '\t\t\t\tif info.Before && !before {\n\t\t\t\t\tinfo.Before = false\n\t\t\t\t}', '\t\t\t\tif false {\n\t\t\t\t\tinfo.Before = false\n\t\t\t\t}'],
  ['safe: a later match keeps its after', U, '\t\t\t\tif info.After && !after {\n\t\t\t\t\tinfo.After = false\n\t\t\t\t}', '\t\t\t\tif false {\n\t\t\t\t\tinfo.After = false\n\t\t\t\t}'],
  ['safe: an empty match goes on', U, '\t\t\tif m.index == m.end {\n\t\t\t\t// An empty match: exec leaves lastIndex where it is, and finds it again, for ever, as the original\'s\n\t\t\t\t// loop does.\n\t\t\t\tfor {\n\t\t\t\t}\n\t\t\t}', '\t\t\tif m.index == m.end {\n\t\t\t\tbreak\n\t\t\t}'],
  ['safe: positions not sorted', U, '\tsort.Ints(positions)\n', '\t_ = sort.Ints\n'],
  ['safe: the before matched too', U, '\t\tif position < start || position >= end {', '\t\tif position >= end {'],
  ['safe: the after matched too', U, '\t\tif position < start || position >= end {', '\t\tif position < start {'],
  ['safe: an escape before an escape kept', U, '\t\tif (position+1 < end &&', '\t\tif (false &&'],
  ['safe: an escape after an escape kept', U, '\t\t\t(index > 0 && positions[index-1] == position-1 &&', '\t\t\t(false &&'],
  ['safe: the next one\'s before ignored', U, '\t\t\tinfos[position].After &&\n\t\t\t!infos[position+1].Before &&', '\t\t\tinfos[position].After &&'],
  ['safe: the backslashes of a slice not escaped', U, '\t\t\tresult = append(result, escapeBackslashes(unitSlice(units16, start, position), "\\\\"))', '\t\t\tresult = append(result, unitSlice(units16, start, position))'],
  ['safe: punctuation as a reference', U, 'if c := units16[position]; isASCIIPunctuation(c) && !encodes(', 'if c := units16[position]; false && isASCIIPunctuation(c) && !encodes('],
  ['safe: encode ignored', U, 'isASCIIPunctuation(c) && !encodes(config.Encode, fromUnits(units16[position:position+1])) {', 'isASCIIPunctuation(c) {'],
  ['safe: the referenced character kept', U, '\t\t\tresult = append(result, encodeCharacterReference(float64(c)))\n\t\t\tstart++', '\t\t\tresult = append(result, encodeCharacterReference(float64(c)))'],
  ['safe: the backslashes of the rest not escaped', U, '\tresult = append(result, escapeBackslashes(unitSlice(units16, start, end), config.After))', '\tresult = append(result, unitSlice(units16, start, end))'],
  ['isASCIIPunctuation: no brackets', U, '(c >= \'[\' && c <= \'`\')', '(c >= \'\\\\\' && c <= \'`\')'],
  ['escapeBackslashes: after not looked at', U, '\twhole := value + after\n', '\twhole := value\n'],
  ['escapeBackslashes: a backslash before a letter', U, 'if whole[i] == \'\\\\\' && whole[i+1] < 0x80 && isASCIIPunctuation(uint16(whole[i+1])) {', 'if whole[i] == \'\\\\\' {'],
  ['escapeBackslashes: the backslash moved past', U, '\t\tresults = append(results, "\\\\")\n\t\tstart = position\n', '\t\tresults = append(results, "\\\\")\n\t\tstart = position + 1\n'],

  // track.js
  ['track: lineShift ignored', U, '\t\tt.lineShift = config.LineShift\n', ''],
  ['track: the line from 0', U, '\t\tif config.Now.Line != 0 {\n\t\t\tt.line = config.Now.Line\n\t\t}', '\t\tt.line = config.Now.Line'],
  ['Shift: the shift replaced', U, '\tt.lineShift += value', '\tt.lineShift = value'],
  ['Move: the lines not counted', U, '\tt.line += len(chunks) - 1\n', ''],
  ['Move: a new line from column 0', U, '\t\tt.column = 1 + length16(tail) + t.lineShift', '\t\tt.column = length16(tail) + t.lineShift'],
  ['Move: a new line without the shift', U, '\t\tt.column = 1 + length16(tail) + t.lineShift', '\t\tt.column = 1 + length16(tail)'],
  ['Move: the column in bytes', U, '\t\tt.column += length16(tail)', '\t\tt.column += len(tail)'],
  ['Move: a value without split read', U, '\t\t\tmethod := get(input, "split")\n', '\t\t\tvar method any = Undefined{}\n'],
  ['eolSplit: CR LF as two', U, 'var eolSplit = regexp.MustCompile(`\\r?\\n|\\r`)', 'var eolSplit = regexp.MustCompile(`\\n|\\r`)'],

  // strings.go
  ['units: a surrogate as three bytes', S, '\t\tif u, ok := surrogateAt(s, i); ok {\n\t\t\tout = append(out, u)\n\t\t\ti += 3\n\t\t\tcontinue\n\t\t}\n\t\tr, size := utf8.DecodeRuneInString(s[i:])\n\t\tif r > 0xFFFF {', '\t\tr, size := utf8.DecodeRuneInString(s[i:])\n\t\tif r > 0xFFFF {'],
  ['units: an astral character as one unit', S, '\t\t\thi, lo := utf16.EncodeRune(r)\n\t\t\tout = append(out, uint16(hi), uint16(lo))', '\t\t\tout = append(out, uint16(r))'],
  ['surrogateAt: a high surrogate only', S, 's[i+1] >= 0xA0 && s[i+1] <= 0xBF &&', 's[i+1] >= 0xA0 && s[i+1] <= 0xAF &&'],
  ['fromUnits: a lone surrogate as U+FFFD', S, '\t\tcase c >= 0xD800 && c <= 0xDFFF:\n\t\t\tb.WriteByte(0xED)', '\t\tcase c >= 0xD800 && c <= 0xDFFF:\n\t\t\tb.WriteRune(utf8.RuneError)\n\t\t\tcontinue\n\t\t\tb.WriteByte(0xED)'],
  ['fromUnits: a pair as its halves', S, '\t\tcase c >= 0xD800 && c <= 0xDBFF && i+1 < len(u) && u[i+1] >= 0xDC00 && u[i+1] <= 0xDFFF:\n\t\t\tb.WriteRune(utf16.DecodeRune(rune(c), rune(u[i+1])))\n\t\t\ti++\n', ''],
  ['output: a pair not joined', S, '\t\tif lo, ok := surrogateAt(s, i+3); ok && hi <= 0xDBFF && lo >= 0xDC00 {', '\t\tif lo, ok := surrogateAt(s, i+3); false && ok && hi <= 0xDBFF && lo >= 0xDC00 {'],
  ['output: a low surrogate before a high one joined', S, 'ok && hi <= 0xDBFF && lo >= 0xDC00 {', 'ok {'],
  ['length16: an astral character as one unit', S, '\t\t\tif r > 0xFFFF {\n\t\t\t\tn++\n\t\t\t}', '\t\t\t_ = r'],
  ['length16: a surrogate as three units', S, '\t\tcase c == 0xED:\n\t\t\tif _, ok := surrogateAt(s, i); ok {\n\t\t\t\ti += 3\n\t\t\t\tbreak\n\t\t\t}', '\t\tcase c == 0xED:\n\t\t\tif _, ok := surrogateAt(s, i); ok {\n\t\t\t\ti += 3\n\t\t\t\tn += 2\n\t\t\t\tbreak\n\t\t\t}'],
  ['has: a long symbol written whole', S, 'in " + describe(v)))', 'in " + jsvalue.String(v)))'],
  ['has: any value asked', S, '\tif !js.IsObject(v) {\n\t\tpanic(jsTypeError("Cannot use \'in\' operator to search for \'" + key + "\' in " + describe(v)))\n\t}\n\treturn js.Has(v, key)', '\tif !js.IsObject(v) {\n\t\treturn false\n\t}\n\treturn js.Has(v, key)'],
  ['describe: a symbol of 128 units shortened', S, 'len(u) > 128 {', 'len(u) > 127 {'],
  ['describe: a symbol of 129 units whole', S, 'len(u) > 128 {', 'len(u) > 129 {'],
  ['describe: the first 55 units', S, 'string(utf16.Decode(u[:56]))', 'string(utf16.Decode(u[:55]))'],
  ['describe: the last 57 units', S, 'string(utf16.Decode(u[len(u)-56:]))', 'string(utf16.Decode(u[len(u)-57:]))'],
  ['describe: the units of the description as bytes', S, 'u := utf16.Encode([]rune(symbol.Description())); len(u) > 128 {', 'u := utf16.Encode([]rune(symbol.Description())); len(symbol.Description()) > 128 {'],
  ['charCodeAt: 0 past the end', S, '\tif i < 0 || i >= len(u) {\n\t\treturn math.NaN()\n\t}\n\treturn float64(u[i])', '\tif i < 0 || i >= len(u) {\n\t\treturn 0\n\t}\n\treturn float64(u[i])'],
  ['clamp: a negative index from the start', S, '\t\ti += n\n\t\tif i < 0 {', '\t\tif i < 0 {'],
  ['lastIndexOf: the first', S, '\tfor i := len(u) - 1; i >= 0; i-- {', '\tfor i := 0; i < len(u); i++ {'],
  ['sameString: by bytes', S, '\tua, ub := units(a), units(b)', '\treturn false\n\tua, ub := units(a), units(b)'],
  ['byteOffset: an astral character as one unit', S, '\t\t\tif r > 0xFFFF {\n\t\t\t\tcount += 2\n\t\t\t} else {', '\t\t\tif r < 0 {\n\t\t\t\tcount += 2\n\t\t\t} else {'],
  ['toNumber: a typed nil by its type', S, '\tif jsvalue.IsNull(v) {\n\t\treturn 0\n\t}\n\tif js.IsObject(v) {', '\tif js.IsObject(v) {'],
  ['toNumber: an object as NaN', S, '\tif js.IsObject(v) {\n\t\treturn jsvalue.StringToNumber(toStr(v))\n\t}', '\tif js.IsObject(v) {\n\t\treturn math.NaN()\n\t}'],
  ['minus: a BigInt as a number', S, '\t\tif x != nil {\n\t\t\tpanic(jsTypeError("Cannot mix BigInt and other types, use explicit conversions"))\n\t\t}', '\t\t_ = x'],
  ['repeat: NaN is the length', S, '\tif math.IsNaN(n) {\n\t\tn = 0\n\t}', '\tif math.IsNaN(n) {\n\t\tn = 1\n\t}'],
  ['repeat: rounded', S, '\tn = math.Trunc(n)', '\tn = math.Round(n)'],
  ['repeat: a negative count allowed', S, '\tif n < 0 || math.IsInf(n, 0) {', '\tif math.IsInf(n, 0) {'],
  ['repeat: Infinity allowed', S, '\tif n < 0 || math.IsInf(n, 0) {', '\tif n < 0 || math.IsInf(n, -1) {'],
  ['countName: the count truncated', S, '\treturn jsnum.String(toNumber(count))\n}', '\treturn jsnum.String(math.Trunc(toNumber(count)))\n}'],
  ['countName: a string as its number', S, '\tcase string:\n\t\treturn x\n\tcase *jsvalue.TypedArray:', '\tcase *jsvalue.TypedArray:'],
  ['countName: an array as its number', S, '\tif jsvalue.IsArray(count) {\n\t\treturn "[object Array]"\n\t}\n\treturn jsnum.String(toNumber(count))', '\treturn jsnum.String(toNumber(count))'],
  ['countName: a typed array as an array', S, '\t\treturn "[object " + x.Kind().String() + "]"', '\t\treturn "[object Array]"'],
  ['repeat: no bound', S, '\tif float64(length16(s))*n > maxStringLength {\n\t\tpanic(&RangeError{Message: "Invalid string length"})\n\t}\n', ''],
  ['repeat: the bound of the count', S, '\tif float64(length16(s))*n > maxStringLength {', '\tif n > maxStringLength {'],
  ['maxStringLength: one more', S, 'const maxStringLength = 1<<29 - 24', 'const maxStringLength = 1<<29 - 23'],

  // types.go
  ['Handler: a nil Handle is a function', T, '\tif h == nil || h.Handle == nil {\n\t\treturn "object"\n\t}', '\tif h == nil {\n\t\treturn "object"\n\t}'],
  ['Handler: the parent from the node', T, '\tif len(args) > 1 {\n\t\tparent = args[1]\n\t}', '\tif len(args) > 1 {\n\t\tparent = args[0]\n\t}'],
  ['Handler: no info', T, '\t\tinfo, _ = args[3].(*Info)\n', ''],
  ['Handler: peek always undefined', T, '\tif h != nil && key == "peek" && h.Peek != nil {', '\tif false {'],

  // handle.go: the handlers
  ['blockquote: no space after the marker', H, 'return concat(">"+blank(isBlank, " "), line)', 'return concat(">", line)'],
  ['blockquote: no shift', H, '\ttracker.Move("> ")\n\ttracker.Shift(2)\n', '\ttracker.Move("> ")\n'],
  ['blockquote: indentLines read after the flow', H, '\tindentLines := state.readIndentLines()\n\tcurrent := tracker.Current()\n\tvalue := indentLines(state.containerFlow(node, &current), blockquoteMap)',
    '\tcurrent := tracker.Current()\n\tvalue := state.indentLines(state.containerFlow(node, &current), blockquoteMap)'],
  ['hardBreak: a line ending wherever', H, '\t\tif pattern.Character == "\\n" && patternInScope(state, state.Unsafe[index]) {', '\t\tif false && pattern.Character == "\\n" && patternInScope(state, state.Unsafe[index]) {'],
  ['hardBreak: a space after a space', H, '\t\t\tif spaceOrTab.MatchString(info.Before) {\n\t\t\t\treturn ""\n\t\t\t}', ''],
  ['hardBreak: a nil pattern skipped', H, '\t\tif pattern == nil {\n\t\t\tpanic(readNull("character"))\n\t\t}', '\t\tif pattern == nil {\n\t\t\tcontinue\n\t\t}'],
  ['code: indented code with a tilde suffix', H, '\tif marker == "`" {\n\t\tsuffix = "GraveAccent"\n\t}', ''],
  ['code: three backticks around backticks', H, 'math.Max(longeststreak.LongestStreak(raw, marker)+1, 3)', 'math.Max(longeststreak.LongestStreak(raw, marker), 3)'],
  ['code: the lang read once', H, '\t\tlang := get(node, "lang")\n', '\t\tlang := any("l")\n'],
  ['code: meta without lang', H, '\tif truthy(get(node, "lang")) && truthy(get(node, "meta")) {', '\tif truthy(get(node, "meta")) {'],
  ['code: no space before the meta', H, '\t\tvalue += tracker.Move(" ")\n\t\tmeta := get(node, "meta")', '\t\tmeta := get(node, "meta")'],
  ['code: the value without a line ending', H, '\t\tvalue += tracker.Move(concat(raw, "\\n"))', '\t\tvalue += tracker.Move(concat(raw, ""))'],
  ['code: indented without its spaces', H, 'return concat(blank(isBlank, "    "), line)', 'return concat(blank(isBlank, "  "), line)'],
  ['definition: the label not made safe', H, '\tsafe := state.readSafe()\n\tvalue += tracker.Move(safe(state.associationId(node), safeConfig(value, "]")))\n\tvalue += tracker.Move("]: ")', '\tvalue += tracker.Move(toStr(state.associationId(node)))\n\tvalue += tracker.Move("]: ")'],
  ['definition: safe read after the association', H, '\tsafe := state.readSafe()\n\tvalue += tracker.Move(safe(state.associationId(node), safeConfig(value, "]")))', '\tvalue += tracker.Move(state.safe(state.associationId(node), safeConfig(value, "]")))'],
  ['definition: a url with spaces raw', H, '\t!truthy(get(node, "url")) ||\n\t\t// If there are control characters or whitespace.\n\t\tcontrolOrSpace.MatchString(toStr(get(node, "url"))) {\n\t\tsubexit = state.enter("destinationLiteral", "subexit")\n\t\tvalue += tracker.Move("<")\n\t\turl := get(node, "url")\n\t\tvalue += tracker.Move(state.safe(url, safeConfig(value, ">")))\n\t\tvalue += tracker.Move(">")\n\t} else {\n\t\t// No whitespace, raw is prettier.\n\t\tsubexit = state.enter("destinationRaw", "subexit")\n\t\turl := get(node, "url")\n\t\tafter := "\\n"',
    '\t!truthy(get(node, "url")) {\n\t\tsubexit = state.enter("destinationLiteral", "subexit")\n\t\tvalue += tracker.Move("<")\n\t\turl := get(node, "url")\n\t\tvalue += tracker.Move(state.safe(url, safeConfig(value, ">")))\n\t\tvalue += tracker.Move(">")\n\t} else {\n\t\t// No whitespace, raw is prettier.\n\t\tsubexit = state.enter("destinationRaw", "subexit")\n\t\turl := get(node, "url")\n\t\tafter := "\\n"'],
  ['definition: the title read before the url', H, '\t\turl := get(node, "url")\n\t\tafter := "\\n"\n\t\tif truthy(get(node, "title")) {\n\t\t\tafter = " "\n\t\t}', '\t\tafter := "\\n"\n\t\tif truthy(get(node, "title")) {\n\t\t\tafter = " "\n\t\t}\n\t\turl := get(node, "url")'],
  ['definition: no title', H, '\tif truthy(get(node, "title")) {\n\t\tsubexit = state.enter("title"+suffix, "subexit")\n\t\tvalue += tracker.Move(" " + quote)\n\t\ttitle := get(node, "title")\n\t\tvalue += tracker.Move(state.safe(title, safeConfig(value, quote)))\n\t\tvalue += tracker.Move(quote)\n\t\tsubexit()\n\t}\n\n\texit()\n\n\treturn value\n}\n\n// ---- emphasis.js', '\t_ = suffix\n\texit()\n\n\treturn value\n}\n\n// ---- emphasis.js'],
  ['emphasis: the outside before from the start of the info', H, 'open := encodeInfo(charCodeAt(info.Before, length16(info.Before)-1), betweenHead, marker)\n\n\tif open.Inside {\n\t\tbetween = encodeCharacterReference(betweenHead) + sliceFrom(between, 1)\n\t}\n\n\tbetweenTail := charCodeAt(between, length16(between)-1)\n\tclose := encodeInfo(charCodeAt(info.After, 0), betweenTail, marker)\n\n\tif close.Inside {\n\t\tbetween = slice16(between, 0, -1) + encodeCharacterReference(betweenTail)\n\t}\n\n\tafter := tracker.Move(marker)\n',
    'open := encodeInfo(charCodeAt(info.Before, 0), betweenHead, marker)\n\n\tif open.Inside {\n\t\tbetween = encodeCharacterReference(betweenHead) + sliceFrom(between, 1)\n\t}\n\n\tbetweenTail := charCodeAt(between, length16(between)-1)\n\tclose := encodeInfo(charCodeAt(info.After, 0), betweenTail, marker)\n\n\tif close.Inside {\n\t\tbetween = slice16(between, 0, -1) + encodeCharacterReference(betweenTail)\n\t}\n\n\tafter := tracker.Move(marker)\n'],
  ['emphasis: the inside of the opening never encoded', H, '\tif open.Inside {\n\t\tbetween = encodeCharacterReference(betweenHead) + sliceFrom(between, 1)\n\t}\n\n\tbetweenTail := charCodeAt(between, length16(between)-1)\n\tclose := encodeInfo(charCodeAt(info.After, 0), betweenTail, marker)\n\n\tif close.Inside {\n\t\tbetween = slice16(between, 0, -1) + encodeCharacterReference(betweenTail)\n\t}\n\n\tafter := tracker.Move(marker)\n',
    '\tbetweenTail := charCodeAt(between, length16(between)-1)\n\tclose := encodeInfo(charCodeAt(info.After, 0), betweenTail, marker)\n\n\tif close.Inside {\n\t\tbetween = slice16(between, 0, -1) + encodeCharacterReference(betweenTail)\n\t}\n\n\tafter := tracker.Move(marker)\n'],
  ['emphasis: the tail before the head is encoded', H, '\tbetweenHead := charCodeAt(between, 0)\n\topen := encodeInfo(charCodeAt(info.Before, length16(info.Before)-1), betweenHead, marker)\n\n\tif open.Inside {\n\t\tbetween = encodeCharacterReference(betweenHead) + sliceFrom(between, 1)\n\t}\n\n\tbetweenTail := charCodeAt(between, length16(between)-1)\n\tclose := encodeInfo(charCodeAt(info.After, 0), betweenTail, marker)\n\n\tif close.Inside {\n\t\tbetween = slice16(between, 0, -1) + encodeCharacterReference(betweenTail)\n\t}\n\n\tafter := tracker.Move(marker)\n',
    '\tbetweenHead := charCodeAt(between, 0)\n\topen := encodeInfo(charCodeAt(info.Before, length16(info.Before)-1), betweenHead, marker)\n\tbetweenTail := charCodeAt(between, length16(between)-1)\n\n\tif open.Inside {\n\t\tbetween = encodeCharacterReference(betweenHead) + sliceFrom(between, 1)\n\t}\n\n\tclose := encodeInfo(charCodeAt(info.After, 0), betweenTail, marker)\n\n\tif close.Inside {\n\t\tbetween = slice16(between, 0, -1) + encodeCharacterReference(betweenTail)\n\t}\n\n\tafter := tracker.Move(marker)\n'],
  ['emphasis: the surrounding info not set', H, '\tstate.AttentionEncodeSurroundingInfo = &EncodeSurrounding{After: close.Outside, Before: open.Outside}\n\treturn before + between + after\n}\n\nfunc emphasisPeek', '\treturn before + between + after\n}\n\nfunc emphasisPeek'],
  ['emphasis: before and after swapped in the info', H, '\tstate.AttentionEncodeSurroundingInfo = &EncodeSurrounding{After: close.Outside, Before: open.Outside}\n\treturn before + between + after\n}\n\nfunc emphasisPeek', '\tstate.AttentionEncodeSurroundingInfo = &EncodeSurrounding{After: open.Outside, Before: close.Outside}\n\treturn before + between + after\n}\n\nfunc emphasisPeek'],
  ['emphasisPeek: the default underscore', H, '\treturn markerOf(state, "emphasis", "*")\n}\n\n// ---- heading.js', '\treturn markerOf(state, "emphasis", "_")\n}\n\n// ---- heading.js'],
  ['heading: rank up to 7', H, 'rank := math.Max(math.Min(6, toNumber(depth)), 1)', 'rank := math.Max(math.Min(7, toNumber(depth)), 1)'],
  ['heading: rank from 0', H, 'rank := math.Max(math.Min(6, toNumber(depth)), 1)', 'rank := math.Max(math.Min(6, toNumber(depth)), 0)'],
  ['heading: setext of rank 1 with dashes', H, '\t\tif rank == 1 {\n\t\t\tunderline = "="\n\t\t}', ''],
  ['heading: the underline as long as the heading', H, '\t\t\t\t\t(max(lastIndexOf(value, \'\\r\'), lastIndexOf(value, \'\\n\'))+1)))', '\t\t\t\t\t0))'],
  ['heading: the underline after the last CR', H, 'max(lastIndexOf(value, \'\\r\'), lastIndexOf(value, \'\\n\'))', 'lastIndexOf(value, \'\\n\')'],
  ['heading: a leading space kept', H, '\tif spaceOrTabStart.MatchString(value) {', '\tif false && spaceOrTabStart.MatchString(value) {'],
  ['heading: an empty heading with a space', H, '\tif value != "" {\n\t\tvalue = sequence + " " + value\n\t} else {\n\t\tvalue = sequence\n\t}', '\tvalue = sequence + " " + value'],
  ['heading: the closing sequence always', H, '\tif truthy(option(state, "closeAtx")) {\n\t\tvalue += " " + sequence\n\t}', '\tvalue += " " + sequence'],
  ['spaceOrTabStart: a tab not', H, 'spaceOrTabStart = regexp.MustCompile(`^[\\t ]`)', 'spaceOrTabStart = regexp.MustCompile(`^[ ]`)'],
  ['html: the value as a string', H, '\tif value := get(node, "value"); truthy(value) {\n\t\treturn value\n\t}\n\treturn ""\n}\n\nfunc htmlPeek', '\tif value := get(node, "value"); truthy(value) {\n\t\treturn toStr(value)\n\t}\n\treturn ""\n}\n\nfunc htmlPeek'],
  ['htmlPeek: an exclamation mark', H, 'func htmlPeek(_, _ any, _ *State, _ *Info) any { return "<" }', 'func htmlPeek(_, _ any, _ *State, _ *Info) any { return "!" }'],
  ['image: a url without spaces in angle brackets', H, '\t(!truthy(get(node, "url")) && truthy(get(node, "title"))) ||\n\t\t// If there are control characters or whitespace.\n\t\tcontrolOrSpace.MatchString(toStr(get(node, "url"))) {\n\t\tsubexit = state.enter("destinationLiteral", "subexit")\n\t\tvalue += tracker.Move("<")\n\t\turl := get(node, "url")\n\t\tvalue += tracker.Move(state.safe(url, safeConfig(value, ">")))\n\t\tvalue += tracker.Move(">")\n\t} else {\n\t\t// No whitespace, raw is prettier.\n\t\tsubexit = state.enter("destinationRaw", "subexit")\n\t\turl := get(node, "url")\n\t\tafter := ")"\n\t\tif truthy(get(node, "title")) {\n\t\t\tafter = " "\n\t\t}\n\t\tvalue += tracker.Move(state.safe(url, safeConfig(value, after)))\n\t}\n\n\tsubexit()\n\n\tif truthy(get(node, "title")) {\n\t\tsubexit = state.enter("title"+suffix, "subexit")\n\t\tvalue += tracker.Move(" " + quote)\n\t\ttitle := get(node, "title")\n\t\tvalue += tracker.Move(state.safe(title, safeConfig(value, quote)))\n\t\tvalue += tracker.Move(quote)\n\t\tsubexit()\n\t}\n\n\tvalue += tracker.Move(")")\n\texit()\n\n\treturn value\n}\n\nfunc imagePeek',
    '\ttrue {\n\t\tsubexit = state.enter("destinationLiteral", "subexit")\n\t\tvalue += tracker.Move("<")\n\t\turl := get(node, "url")\n\t\tvalue += tracker.Move(state.safe(url, safeConfig(value, ">")))\n\t\tvalue += tracker.Move(">")\n\t} else {\n\t\t// No whitespace, raw is prettier.\n\t\tsubexit = state.enter("destinationRaw", "subexit")\n\t\turl := get(node, "url")\n\t\tafter := ")"\n\t\tif truthy(get(node, "title")) {\n\t\t\tafter = " "\n\t\t}\n\t\tvalue += tracker.Move(state.safe(url, safeConfig(value, after)))\n\t}\n\n\tsubexit()\n\n\tif truthy(get(node, "title")) {\n\t\tsubexit = state.enter("title"+suffix, "subexit")\n\t\tvalue += tracker.Move(" " + quote)\n\t\ttitle := get(node, "title")\n\t\tvalue += tracker.Move(state.safe(title, safeConfig(value, quote)))\n\t\tvalue += tracker.Move(quote)\n\t\tsubexit()\n\t}\n\n\tvalue += tracker.Move(")")\n\texit()\n\n\treturn value\n}\n\nfunc imagePeek'],
  ['imagePeek: a bracket', H, 'func imagePeek(_, _ any, _ *State, _ *Info) any { return "!" }', 'func imagePeek(_, _ any, _ *State, _ *Info) any { return "[" }'],
  ['imageReference: full whatever the alt', H, '\tif same(typ, "full") || alt == "" || !sameString(alt, reference) {\n\t\tvalue += tracker.Move(reference + "]")\n\t} else if same(typ, "shortcut") {\n\t\t// Remove the unwanted `[`.\n\t\tvalue = slice16(value, 0, -1)\n\t} else {\n\t\tvalue += tracker.Move("]")\n\t}\n\n\treturn value\n}\n\nfunc imageReferencePeek',
    '\tif true {\n\t\tvalue += tracker.Move(reference + "]")\n\t} else if same(typ, "shortcut") {\n\t\t// Remove the unwanted `[`.\n\t\tvalue = slice16(value, 0, -1)\n\t} else {\n\t\tvalue += tracker.Move("]")\n\t}\n\n\treturn value\n}\n\nfunc imageReferencePeek'],
  ['imageReference: the stack kept', H, '\tstack := state.Stack\n\tstate.Stack = &[]ConstructName{}\n\tsubexit = state.enter("reference", "subexit")\n\t// Note: for proper tracking, we should reset the output positions when we end\n\t// up making a `shortcut` reference, because then there is no brace output.\n\t// Practically, in that case, there is no content, so it doesn’t matter that\n\t// we’ve tracked one too many characters.\n\tsafe := state.readSafe()\n\treference := safe(state.associationId(node), safeConfig(value, "]"))\n\tsubexit()\n\tstate.Stack = stack\n\texit()\n\n\tif same(typ, "full") || alt == ""',
    '\tsubexit = state.enter("reference", "subexit")\n\t// Note: for proper tracking, we should reset the output positions when we end\n\t// up making a `shortcut` reference, because then there is no brace output.\n\t// Practically, in that case, there is no content, so it doesn’t matter that\n\t// we’ve tracked one too many characters.\n\tsafe := state.readSafe()\n\treference := safe(state.associationId(node), safeConfig(value, "]"))\n\tsubexit()\n\texit()\n\n\tif same(typ, "full") || alt == ""'],
  ['inlineCode: a fence of one around one', H, '\tfor fenceUnsafe(sequence).MatchString(toStr(value)) {', '\tfor false && fenceUnsafe(sequence).MatchString(toStr(value)) {'],
  ['inlineCode: padded whatever the value', H, '\tif notSpaceOrEol.MatchString(toStr(value)) &&\n\t\t((spaceOrEolStart', '\tif true &&\n\t\t((spaceOrEolStart'],
  ['inlineCode: padded for a space at one end', H, '(spaceOrEolStart.MatchString(toStr(value)) && spaceOrEolEnd.MatchString(toStr(value)))', '(spaceOrEolStart.MatchString(toStr(value)) || spaceOrEolEnd.MatchString(toStr(value)))'],
  ['inlineCode: a grave accent at an end not padded', H, '\t\t\ttickEdge.MatchString(toStr(value))) {', '\t\t\tfalse) {'],
  ['inlineCode: every pattern looked for', H, '\t\tif !pattern.AtBreak {\n\t\t\tcontinue\n\t\t}\n', ''],
  ['inlineCode: the pattern compiled after the check', H, '\t\tpattern := state.Unsafe[index]\n\t\texpression := state.compilePattern(pattern)\n',
    '\t\tpattern := state.Unsafe[index]\n\t\tif pattern != nil && !pattern.AtBreak {\n\t\t\tcontinue\n\t\t}\n\t\texpression := state.compilePattern(pattern)\n'],
  ['inlineCode: a nil pattern that was compiled skipped', H, '\t\t\tpanic(readNull("atBreak"))\n', '\t\t\tcontinue\n'],
  ['inlineCode: CR LF as two', H, '\t\t\t\tposition--\n', ''],
  ['inlineCode: the line ending kept', H, 'value = add(add(sliceOf(value, "value.slice", 0, position), " "), sliceOf(value, "value.slice", m.index+1))', 'value = add(add(sliceOf(value, "value.slice", 0, position), " "), sliceOf(value, "value.slice", m.index))'],
  ['inlineCode: the search from the start', H, '\t\t\tm, lastIndex = exec(expression, toStr(value), lastIndex)', '\t\t\tm, lastIndex = exec(expression, toStr(value), 0*lastIndex)'],
  ['charCodeAtOf: no charCodeAt of a non-string read', H, '\tmethod := get(value, "charCodeAt")\n\treturn jsop.Call(method, value, "value.charCodeAt", float64(index))', '\treturn jsop.Call(Undefined{}, value, "value.charCodeAt", float64(index))'],
  ['inlineCodePeek: a backslash', H, 'func inlineCodePeek(_, _ any, _ *State, _ *Info) any { return "`" }', 'func inlineCodePeek(_, _ any, _ *State, _ *Info) any { return "\\\\" }'],
  ['link: an autolink whatever', H, '\tif formatLinkAsAutolink(node, state) {\n\t\t// Hide the fact that we’re in phrasing, because escapes don’t work.', '\tif true {\n\t\t// Hide the fact that we’re in phrasing, because escapes don’t work.'],
  ['link: the stack of an autolink kept', H, '\t\tstack := state.Stack\n\t\tstate.Stack = &[]ConstructName{}\n\t\texit := state.enter("autolink", "exit")', '\t\tstack := state.Stack\n\t\texit := state.enter("autolink", "exit")'],
  ['link: the stack not restored', H, '\t\texit()\n\t\tstate.Stack = stack\n\t\treturn value\n\t}\n\n\texit := state.enter("link", "exit")', '\t\texit()\n\t\t_ = stack\n\t\treturn value\n\t}\n\n\texit := state.enter("link", "exit")'],
  ['link: a title without a url in angle brackets', H, '\t(!truthy(get(node, "url")) && truthy(get(node, "title"))) ||\n\t\t// If there are control characters or whitespace.\n\t\tcontrolOrSpace.MatchString(toStr(get(node, "url"))) {\n\t\tsubexit = state.enter("destinationLiteral", "subexit")\n\t\tvalue += tracker.Move("<")\n\t\turl := get(node, "url")\n\t\tvalue += tracker.Move(state.safe(url, safeConfig(value, ">")))\n\t\tvalue += tracker.Move(">")\n\t} else {\n\t\t// No whitespace, raw is prettier.\n\t\tsubexit = state.enter("destinationRaw", "subexit")\n\t\turl := get(node, "url")\n\t\tafter := ")"\n\t\tif truthy(get(node, "title")) {\n\t\t\tafter = " "\n\t\t}\n\t\tvalue += tracker.Move(state.safe(url, safeConfig(value, after)))\n\t}\n\n\tsubexit()\n\n\tif truthy(get(node, "title")) {\n\t\tsubexit = state.enter("title"+suffix, "subexit")\n\t\tvalue += tracker.Move(" " + quote)\n\t\ttitle := get(node, "title")\n\t\tvalue += tracker.Move(state.safe(title, safeConfig(value, quote)))\n\t\tvalue += tracker.Move(quote)\n\t\tsubexit()\n\t}\n\n\tvalue += tracker.Move(")")\n\n\texit()\n\treturn value\n}',
    '\tcontrolOrSpace.MatchString(toStr(get(node, "url"))) {\n\t\tsubexit = state.enter("destinationLiteral", "subexit")\n\t\tvalue += tracker.Move("<")\n\t\turl := get(node, "url")\n\t\tvalue += tracker.Move(state.safe(url, safeConfig(value, ">")))\n\t\tvalue += tracker.Move(">")\n\t} else {\n\t\t// No whitespace, raw is prettier.\n\t\tsubexit = state.enter("destinationRaw", "subexit")\n\t\turl := get(node, "url")\n\t\tafter := ")"\n\t\tif truthy(get(node, "title")) {\n\t\t\tafter = " "\n\t\t}\n\t\tvalue += tracker.Move(state.safe(url, safeConfig(value, after)))\n\t}\n\n\tsubexit()\n\n\tif truthy(get(node, "title")) {\n\t\tsubexit = state.enter("title"+suffix, "subexit")\n\t\tvalue += tracker.Move(" " + quote)\n\t\ttitle := get(node, "title")\n\t\tvalue += tracker.Move(state.safe(title, safeConfig(value, quote)))\n\t\tvalue += tracker.Move(quote)\n\t\tsubexit()\n\t}\n\n\tvalue += tracker.Move(")")\n\n\texit()\n\treturn value\n}'],
  ['linkPeek: a bracket for an autolink', H, '\tif formatLinkAsAutolink(node, state) {\n\t\treturn "<"\n\t}\n\treturn "["\n}', '\treturn "["\n}'],
  ['imageReference: safe read after the association', H, '\tsafe := state.readSafe()\n\treference := safe(state.associationId(node), safeConfig(value, "]"))\n\tsubexit()\n\tstate.Stack = stack\n\texit()\n\n\tif same(typ, "full") || alt == ""',
    '\treference := state.safe(state.associationId(node), safeConfig(value, "]"))\n\tsubexit()\n\tstate.Stack = stack\n\texit()\n\n\tif same(typ, "full") || alt == ""'],
  ['linkReference: safe read after the association', H, '\tsafe := state.readSafe()\n\treference := safe(state.associationId(node), safeConfig(value, "]"))\n\tsubexit()\n\tstate.Stack = stack\n\texit()\n\n\tif same(typ, "full") || text == ""',
    '\treference := state.safe(state.associationId(node), safeConfig(value, "]"))\n\tsubexit()\n\tstate.Stack = stack\n\texit()\n\n\tif same(typ, "full") || text == ""'],
  ['linkReference: collapsed as full', H,'\tif same(typ, "full") || text == "" || !sameString(text, reference) {\n\t\tvalue += tracker.Move(reference + "]")\n\t} else if same(typ, "shortcut") {\n\t\t// Remove the unwanted `[`.\n\t\tvalue = slice16(value, 0, -1)\n\t} else {\n\t\tvalue += tracker.Move("]")\n\t}\n\n\treturn value\n}\n\nfunc linkReferencePeek',
    '\tif same(typ, "full") || same(typ, "collapsed") || text == "" || !sameString(text, reference) {\n\t\tvalue += tracker.Move(reference + "]")\n\t} else if same(typ, "shortcut") {\n\t\t// Remove the unwanted `[`.\n\t\tvalue = slice16(value, 0, -1)\n\t} else {\n\t\tvalue += tracker.Move("]")\n\t}\n\n\treturn value\n}\n\nfunc linkReferencePeek'],
  ['linkReference: shortcut as collapsed', H, '\t} else if same(typ, "shortcut") {\n\t\t// Remove the unwanted `[`.\n\t\tvalue = slice16(value, 0, -1)\n\t} else {\n\t\tvalue += tracker.Move("]")\n\t}\n\n\treturn value\n}\n\nfunc linkReferencePeek', '\t} else {\n\t\tvalue += tracker.Move("]")\n\t}\n\n\treturn value\n}\n\nfunc linkReferencePeek'],
  ['list: ordered whatever', H, '\tvar bullet string\n\tif truthy(get(node, "ordered")) {\n\t\tbullet = checkBulletOrdered(state)', '\tvar bullet string\n\tif true || truthy(get(node, "ordered")) {\n\t\tbullet = checkBulletOrdered(state)'],
  ['list: the other ordered marker the same', H, '\t\tif bullet == "." {\n\t\t\tbulletOther = ")"\n\t\t} else {\n\t\t\tbulletOther = "."\n\t\t}', '\t\tbulletOther = bullet'],
  ['list: a different marker without a parent', H, '\tif truthy(parent) && state.BulletLastUsed != "" {', '\tif state.BulletLastUsed != "" {'],
  ['list: the same marker after the last', H, '\t\tuseDifferentMarker = bullet == state.BulletLastUsed\n', '\t\tuseDifferentMarker = bullet != state.BulletLastUsed\n'],
  ['list: an empty first item in two items not looked at', H, '\t\t\tindexStackAt(state, 3) == 0 {\n\t\t\tuseDifferentMarker = true\n\t\t}', '\t\t\tindexStackAt(state, 3) == 0 {\n\t\t}'],
  ['list: the stack of two items checked at one', H, '\t\t\tstackAt(state, 3) == "list" &&\n\t\t\tstackAt(state, 4) == "listItem" &&\n', ''],
  ['list: the index stack not checked', H, '\t\t\tindexStackAt(state, 1) == 0 &&\n\t\t\tindexStackAt(state, 2) == 0 &&\n\t\t\tindexStackAt(state, 3) == 0 {', '\t\t\ttrue {'],
  ['list: a rule in a later item kept', H, '\t\t\t\t\tuseDifferentMarker = true\n\t\t\t\t\tbreak\n', '\t\t\t\t\tbreak\n'],
  ['list: a rule anywhere in the item', H, '\t\t\t\t\tsame(get(get(get(item, "children"), "0"), "type"), "thematicBreak") {', '\t\t\t\t\ttrue {'],
  ['list: the rule marker not compared', H, '\t\tif checkRule(state) == bullet && truthy(firstListItem) {', '\t\tif truthy(firstListItem) {'],
  ['list: the current bullet not set', H, '\tstate.BulletCurrent = bullet\n\tvalue := state.containerFlow', '\tvalue := state.containerFlow'],
  ['list: the last used not set', H, '\tstate.BulletLastUsed = bullet\n\tstate.BulletCurrent = bulletCurrent', '\tstate.BulletCurrent = bulletCurrent'],
  ['list: the current bullet not restored', H, '\tstate.BulletLastUsed = bullet\n\tstate.BulletCurrent = bulletCurrent\n', '\tstate.BulletLastUsed = bullet\n\t_ = bulletCurrent\n'],
  ['stackAt: from the start', H, '\tif i := len(stack) - n; i >= 0 {\n\t\treturn stack[i]', '\tif i := n - 1; i < len(stack) {\n\t\treturn stack[i]'],
  ['indexStackAt: 0 before the first', H, '\t\treturn (*state.IndexStack)[i]\n\t}\n\treturn -1', '\t\treturn (*state.IndexStack)[i]\n\t}\n\treturn 0'],
  ['listItem: the current bullet ignored', H, '\tbullet := state.BulletCurrent\n\tif bullet == "" {', '\tbullet := ""\n\tif bullet == "" {'],
  ['listItem: ordered whatever the parent', H, '\tif truthy(parent) && same(get(parent, "type"), "list") && truthy(get(parent, "ordered")) {', '\tif truthy(parent) && truthy(get(parent, "ordered")) {'],
  ['listItem: a start of any type', H, '\t\tif jsvalue.TypeOf(get(parent, "start")) == "number" && jsop.Greater(get(parent, "start"), -1.0) {', '\t\tif jsop.Greater(get(parent, "start"), -1.0) {'],
  ['listItem: a start of -1 kept', H, 'jsop.Greater(get(parent, "start"), -1.0) {', 'jsop.Greater(get(parent, "start"), -2.0) {'],
  ['listItem: the start read once', H, '\t\t\tstart = get(parent, "start")\n', '\t\t\tstart = 7.0\n'],
  ['listItem: the markers incremented when not', H, '\t\tif !same(option(state, "incrementListMarker"), false) {', '\t\tif true {'],
  ['listItem: the size without the marker\'s space', H, '\tsize := length16(bullet) + 1\n', '\tsize := length16(bullet)\n'],
  ['listItem: mixed as tab', H, '\tif listItemIndent == "tab" ||\n\t\t(listItemIndent == "mixed" &&', '\tif listItemIndent != "one" ||\n\t\t(listItemIndent == "mixed" &&'],
  ['listItem: mixed for a spread item only', H, '\t\t\t((truthy(parent) && same(get(parent, "type"), "list") && truthy(get(parent, "spread"))) ||', '\t\t\t((false) ||'],
  ['listItem: the size not rounded', H, '\t\tsize = int(math.Ceil(float64(size)/4)) * 4', '\t\tsize = size + 4'],
  ['listItem: no shift', H, '\ttracker.Shift(size)\n\texit := state.enter("listItem", "exit")', '\texit := state.enter("listItem", "exit")'],
  ['listItem: indentLines read after the flow', H, '\tindentLines := state.readIndentLines()\n\tcurrent := tracker.Current()\n\tvalue := indentLines(state.containerFlow(node, &current), func(',
    '\tcurrent := tracker.Current()\n\tvalue := state.indentLines(state.containerFlow(node, &current), func('],
  ['listItem: later lines not indented', H, '\t\t\treturn concat(blank(isBlank, repeat(" ", float64(size))), line)', '\t\t\treturn concat("", line)'],
  ['listItem: a blank first line with spaces', H, '\t\tif isBlank {\n\t\t\treturn concat(bullet, line)\n\t\t}', ''],
  ['paragraph: no phrasing construct', H, '\tsubexit := state.enter("phrasing", "subexit")\n\tvalue := state.containerPhrasing(node, info)', '\tsubexit := state.enter("paragraph", "subexit")\n\tvalue := state.containerPhrasing(node, info)'],
  ['root: always flow', H, '\tif truthy(hasPhrasing) {\n\t\tif state.ContainerPhrasing == nil {', '\tif false && truthy(hasPhrasing) {\n\t\tif state.ContainerPhrasing == nil {'],
  ['root: phrasing for html', H, '\t\treturn mdastutilphrasing.Phrasing.Call(d, Undefined{}, Undefined{})', '\t\treturn mdastutilphrasing.Phrasing.Call(d, Undefined{}, Undefined{}) || same(get(d, "type"), "html")'],
  ['some: no some of a non-array read', H, '\tmethod := get(list, "some")\n\treturn jsop.Call(method, list, expr, callback)', '\treturn jsop.Call(Undefined{}, list, expr, callback)'],
  ['some: an array\'s first element only', H, '\t\tfor _, item := range jsvalue.Items(list) {\n\t\t\tif truthy(callback(item)) {\n\t\t\t\treturn true\n\t\t\t}\n\t\t}', '\t\tfor _, item := range jsvalue.Items(list) {\n\t\t\treturn truthy(callback(item))\n\t\t}'],
  ['strong: one marker', H, '\tbefore := tracker.Move(marker + marker)\n', '\tbefore := tracker.Move(marker)\n'],
  ['strong: the surrounding info not set', H, '\tstate.AttentionEncodeSurroundingInfo = &EncodeSurrounding{After: close.Outside, Before: open.Outside}\n\treturn before + between + after\n}\n\nfunc strongPeek', '\treturn before + between + after\n}\n\nfunc strongPeek'],
  ['strong: the closing tail unencoded', H, '\tif close.Inside {\n\t\tbetween = slice16(between, 0, -1) + encodeCharacterReference(betweenTail)\n\t}\n\n\tafter := tracker.Move(marker + marker)', '\tafter := tracker.Move(marker + marker)'],
  ['strongPeek: the default underscore', H, '\treturn markerOf(state, "strong", "*")\n}\n\n// ---- text.js', '\treturn markerOf(state, "strong", "_")\n}\n\n// ---- text.js'],
  ['text: no before', H, '\treturn state.safe(value, &SafeConfig{SafeFields: info.SafeFields})', '\treturn state.safe(value, &SafeConfig{SafeFields: SafeFields{After: info.After}})'],
  ['thematicBreak: spaces never', H, '\tif truthy(option(state, "ruleSpaces")) {\n\t\tunit += " "\n\t}', ''],
  ['thematicBreak: the last space kept', H, '\tif truthy(option(state, "ruleSpaces")) {\n\t\treturn slice16(value, 0, -1)\n\t}', ''],
];

const EQUIVALENT = [
  ['LongestStreak: the greatest kept when as long', L, '\t\t\tif count > max {', '\t\t\tif count >= max {'],
  ['some: bytes never some', H, '\t\tfor _, x := range b {\n\t\t\tif truthy(callback(float64(x))) {\n\t\t\t\treturn true\n\t\t\t}\n\t\t}', '\t\tfor _, x := range b {\n\t\t\tcallback(float64(x))\n\t\t}'],
  ['optionPointer: no panic for another name', M, '\tpanic("mdast-util-to-markdown: no option " + key)', '\treturn new(any)'],
  ['handle: this is undefined', U, 'return s.Handle.CallThis(s, node, parent, s, info)', 'return s.Handle.CallThis(Undefined{}, node, parent, s, info)'],
  ['checkBulletOther: the other read when it is the bullet', U, 'concat("Expected `bullet` (`", bullet, "`) and `bulletOther` (`", bulletOther,', 'concat("Expected `bullet` (`", bulletOther, "`) and `bulletOther` (`", bullet,'],
  ['containerFlow: the children of a falsy value read', U, '\tif !truthy(children) {\n\t\tchildren = jsvalue.NewArray()\n\t}\n\ttracker := state.createTracker(info)', '\tif jsvalue.IsNullish(children) {\n\t\tchildren = jsvalue.NewArray()\n\t}\n\ttracker := state.createTracker(info)'],
  ['between: one decides nothing', U, '\t\tif same(result, true) || same(result, 1.0) {\n\t\t\tbreak\n\t\t}', '\t\tif same(result, true) {\n\t\t\tbreak\n\t\t}'],
  ['containerPhrasing: the end before encoded whatever it is', U, '\t\t\t\tsameString(before, sliceFrom(results[len(results)-1], -1)) {', '\t\t\t\ttrue {'],
  ['eolExec: past the end searched', U, '\tif lastIndex > length16(s) {\n\t\tstate.eolLastIndex = 0\n\t\treturn 0, "", false\n\t}', '\tif lastIndex > length16(s) {\n\t\tlastIndex = length16(s)\n\t}'],
  ['heading: depth 0 is 0', H, '\tvar depth any = 1.0\n\tif value := get(node, "depth"); truthy(value) {', '\tvar depth any = 0.0\n\tif value := get(node, "depth"); truthy(value) {'],
];

// test runs the tests of the four packages under the default build and, when they pass, under the development one:
// the verdict is "caught" when a test of either fails (go test prints "--- FAIL" for it, also when the test panics)
// or the test binary panics before a test runs (a mutation of what the package does when it starts), "BUILD ERROR"
// when either does not build, "TIMEOUT" when the tests' timeout ended a run, "ENDED WITHOUT A FAILING TEST" when a run
// ended with an error and neither (its binary was ended from outside, died of a fatal error of the Go runtime, such as
// a stack that grew past its limit, or printed more than the buffer holds), and "survived" otherwise.
function test() {
  for (const tags of [[], ['-tags', 'npmgo_development']]) {
    const r = spawnSync('go', ['test', ...tags, ...PACKAGES, '-count=1', '-failfast', '-timeout=120s'],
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
        verdict = test();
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
