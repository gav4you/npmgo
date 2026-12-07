// Mutation check of the parity and API tests of mdast-util-from-markdown, mdast-util-to-string and
// unist-util-stringify-position: applies each deliberate change below, runs the tests of the three packages under the
// default build and, when they pass, under the development one (-tags npmgo_development), and restores the file with
// `git checkout -- <file>`. Every mutation should make a test fail ("caught").
//
// Run from the repository root, on a clean tree (it refuses otherwise, since it restores files from git):
//   node tools/mutate_mdast.cjs [pattern]
// With an argument, only the mutations whose description matches that regular expression run. With the environment
// variable MUTATE_CHECK=1, it only checks that each change applies (its text is found), without running tests.
// It exits with status 1 when a mutation survives, does not apply or does not build.
//
// The changes in EQUIVALENT cannot be told from the original by any input of the Go API, and the tool applies them too
// and requires that each survives (so that the claim is checked, not only made):
//   - stringifyPosition's `point && point.line` giving undefined for a falsy point, not the point: index makes 1 of
//     either;
//   - toString's options read for a falsy value that is not null or undefined (false, 0, -0, NaN, "", 0n): the
//     primitives have no includeImageAlt or includeHtml, which read as undefined, the defaults' value;
//   - toString's empty strings kept among a list's results: they add nothing to the join (the port counts them and
//     does not keep them, so that a list of a great length whose elements have no text takes no memory);
//   - prepareList's lineIndex taken as truthy when it is 0 (three places): the walk back from an item's prefix or the
//     list's exit stops at the list's enter (at start, or later), so a line ending it finds is after start, never at 0;
//   - prepareList's firstBlankLineIndex taken as truthy when it is 0 (two places): a blank line counts only once an
//     item is open, and its prefix, which opens it, comes after the list's enter;
//   - prepareList's atMarker true at the start: the first event it reads is the list's enter, which resets it;
//   - noSliceSerialize called with tabs expanded: it throws whatever it is given;
//   - minusOne without its own conversion of an object (the number of `"" + n`): since the shared-code fixes of
//     2026-12-06, jsvalue's ToNumber of an object, a function too, is the number of jsvalue's string of it, the string
//     that jsop's + gives (a []byte's and an array's that holds itself included). It was no equivalent until ToNumber
//     took a function's string: a function with a string of its own ("5") was 4 here and NaN without the conversion.
'use strict';
const fs = require('fs');
const path = require('path');
const { spawnSync } = require('child_process');

const root = process.cwd();
const status = spawnSync('git', ['status', '--porcelain'], { cwd: root, encoding: 'utf8' });
if (status.status !== 0) throw new Error('git status failed: ' + status.stderr);
if (status.stdout.trim() !== '') throw new Error('the working tree is not clean: commit or set aside your changes first');

const S = 'pkgs/unist-util-stringify-position/stringifyposition.go';
const T = 'pkgs/mdast-util-to-string/tostring.go';
const F = 'pkgs/mdast-util-from-markdown/frommarkdown.go';
const JS = 'internal/js/js.go';
const PACKAGES = ['./pkgs/unist-util-stringify-position/', './pkgs/mdast-util-to-string/', './pkgs/mdast-util-from-markdown/'];

// [description, file, text, replacement, text, replacement...]: each text is replaced (its first occurrence), in
// order.
const M = [
  // unist-util-stringify-position
  ['position: a function is an object', S, 'js.TypeOf(value) != "object"', 'js.TypeOf(value) == "undefined"'],
  ['position: a node by its position only', S, 'if js.Has(value, "position") || js.Has(value, "type") {', 'if js.Has(value, "position") {'],
  ['position: a node by its type only', S, 'if js.Has(value, "position") || js.Has(value, "type") {', 'if js.Has(value, "type") {'],
  ['position: type checked before position', S, 'if js.Has(value, "position") || js.Has(value, "type") {', 'if js.Has(value, "type") || js.Has(value, "position") {'],
  ['position: a position by its start only', S, 'if js.Has(value, "start") || js.Has(value, "end") {', 'if js.Has(value, "start") {'],
  ['position: a position by its end only', S, 'if js.Has(value, "start") || js.Has(value, "end") {', 'if js.Has(value, "end") {'],
  ['position: a point by its line only', S, 'if js.Has(value, "line") || js.Has(value, "column") {', 'if js.Has(value, "line") {'],
  ['position: a point by its column only', S, 'if js.Has(value, "line") || js.Has(value, "column") {', 'if js.Has(value, "column") {'],
  ['position: a node\'s position is the node', S, 'return position(jsop.Get(value, "position"))', 'return position(value)'],
  ['position: a position is a point', S, '\t\treturn position(value)\n', '\t\treturn point(value)\n'],
  ['point: the column first', S, 'index(and(point, "line")) + ":" + index(and(point, "column"))', 'index(and(point, "column")) + ":" + index(and(point, "line"))'],
  ['position: the end first', S, 'point(and(pos, "start")) + "-" + point(and(pos, "end"))', 'point(and(pos, "end")) + "-" + point(and(pos, "start"))'],
  ['and: a falsy value read', S, '\tif !js.Truthy(v) {\n\t\treturn v\n\t}\n\treturn jsop.Get(v, key)', '\treturn jsop.Get(v, key)'],
  ['index: 0 and NaN kept', S, 'if js.Truthy(value) && js.TypeOf(value) == "number" {', 'if js.TypeOf(value) == "number" {'],
  ['index: any truthy value kept', S, 'if js.Truthy(value) && js.TypeOf(value) == "number" {', 'if js.Truthy(value) {'],
  ['index: 0 for none', S, '\treturn "1"\n}', '\treturn "0"\n}'],

  // mdast-util-to-string
  ['toString: includeImageAlt read once', T, '\t\t\tincludeImageAlt = jsop.Get(settings, "includeImageAlt")', '\t\t\tincludeImageAlt = true'],
  ['toString: includeHtml read once', T, '\t\t\tincludeHtml = jsop.Get(settings, "includeHtml")', '\t\t\tincludeHtml = false'],
  ['toString: includeImageAlt of any type', T, 'if js.TypeOf(jsop.Get(settings, "includeImageAlt")) == "boolean" {', 'if true {'],
  ['toString: includeHtml read as includeImageAlt', T, 'if js.TypeOf(jsop.Get(settings, "includeHtml")) == "boolean" {\n\t\t\tincludeHtml = jsop.Get(settings, "includeHtml")', 'if js.TypeOf(jsop.Get(settings, "includeImageAlt")) == "boolean" {\n\t\t\tincludeHtml = jsop.Get(settings, "includeImageAlt")'],
  ['one: the depth not counted', T, 'includeImageAlt, includeHtml, depth+1, maxLength)', 'includeImageAlt, includeHtml, depth, maxLength)'],
  ['one: MaxDepth one less', T, 'if depth > MaxDepth {', 'if depth >= MaxDepth {'],
  ['one: html never kept', T, 'if js.Same(jsop.Get(value, "type"), "html") && !js.Truthy(includeHtml) {', 'if js.Same(jsop.Get(value, "type"), "html") {'],
  ['one: any value dropped without html', T, 'if js.Same(jsop.Get(value, "type"), "html") && !js.Truthy(includeHtml) {', 'if !js.Truthy(includeHtml) {'],
  ['one: alt whatever the option', T, 'if js.Truthy(includeImageAlt) && js.Has(value, "alt")', 'if js.Has(value, "alt")'],
  ['one: alt read once', T, '\t\t\treturn jsop.Get(value, "alt")\n', '\t\t\treturn "alt"\n'],
  ['one: a falsy alt used', T, ' && js.Truthy(jsop.Get(value, "alt")) {', ' {'],
  ['one: children before alt', T,
    '\t\tif js.Truthy(includeImageAlt) && js.Has(value, "alt") && js.Truthy(jsop.Get(value, "alt")) {\n\t\t\treturn jsop.Get(value, "alt")\n\t\t}\n\n\t\tif js.Has(value, "children") {\n\t\t\treturn all(jsop.Get(value, "children"), includeImageAlt, includeHtml, depth, maxLength)\n\t\t}',
    '\t\tif js.Has(value, "children") {\n\t\t\treturn all(jsop.Get(value, "children"), includeImageAlt, includeHtml, depth, maxLength)\n\t\t}\n\n\t\tif js.Truthy(includeImageAlt) && js.Has(value, "alt") && js.Truthy(jsop.Get(value, "alt")) {\n\t\t\treturn jsop.Get(value, "alt")\n\t\t}'],
  ['one: an array is no list', T, '\tif jsvalue.IsArray(value) {\n\t\treturn all(value, includeImageAlt, includeHtml, depth, maxLength)\n\t}\n', ''],
  ['one: a value as a string', T, '\t\t\treturn jsop.Get(value, "value")\n', '\t\t\treturn jsop.Add("", jsop.Get(value, "value"))\n'],
  ['node: any truthy value', T, 'return js.Truthy(value) && js.TypeOf(value) == "object"', 'return js.Truthy(value) && js.TypeOf(value) != "undefined"'],
  ['all: the length read once', T, '\tresult := []any{}\n\tindex := -1\n\n\tfor {\n\t\tindex++\n\t\tif !jsop.Less(float64(index), jsop.Get(values, "length")) {',
    '\tresult := []any{}\n\tindex := -1\n\tlength := jsop.Get(values, "length")\n\n\tfor {\n\t\tindex++\n\t\tif !jsop.Less(float64(index), length) {'],
  // (Not "one more element": with a NaN or negative length that loop never ends, and grows its result without bound.)
  ['all: one element fewer', T, 'if !jsop.Less(float64(index), jsop.Get(values, "length")) {', 'if !jsop.Less(float64(index+1), jsop.Get(values, "length")) {'],
  ['all: no bound on the elements', T, '\t\tif index == maxLength {\n\t\t\tpanic(&RangeError{Message: "Invalid array length"})\n\t\t}\n', ''],
  ['all: the bound one element sooner', T, 'if index == maxLength {', 'if index == maxLength-1 {'],
  ['all: the bound one element later', T, 'if index == maxLength {', 'if index == maxLength+1 {'],
  ['all: the bound before the element is read', T, '\t\telement := one(jsop.Get(values, strconv.Itoa(index)), includeImageAlt, includeHtml, depth+1, maxLength)\n\t\tif index == maxLength {\n\t\t\tpanic(&RangeError{Message: "Invalid array length"})\n\t\t}\n', '\t\tif index == maxLength {\n\t\t\tpanic(&RangeError{Message: "Invalid array length"})\n\t\t}\n\t\telement := one(jsop.Get(values, strconv.Itoa(index)), includeImageAlt, includeHtml, depth+1, maxLength)\n'],
  ['all: another message for the bound', T, 'panic(&RangeError{Message: "Invalid array length"})', 'panic(&RangeError{Message: "Maximum call stack size exceeded"})'],
  ['all: the bound not passed down', T, 'includeImageAlt, includeHtml, depth+1, maxLength)', 'includeImageAlt, includeHtml, depth+1, MaxLength)'],
  ['MaxLength: one more', T, 'const MaxLength = 1 << 27', 'const MaxLength = 1<<27 + 1'],
  ['join: null and undefined as strings', T, '\t\tif !jsvalue.IsNullish(v) {\n\t\t\tout.WriteString(jsop.Add("", v).(string))\n\t\t}', '\t\tout.WriteString(jsop.Add("", v).(string))'],

  // mdast-util-from-markdown: the API
  ['fromMarkdown: bytes as UTF-8 whatever the encoding', F, 'return fromMarkdown(value, encoding, options)', 'return fromMarkdown(value, "", options)'],
  ['fromMarkdown: no syntax extensions', F, 'parseOptions = &options.ParseOptions', '_ = 0'],
  ['fromMarkdown: no mdast extensions', F, 'extensions = options.MdastExtensions', '_ = 0'],

  // the configuration
  ['config: headings cannot contain line endings', F, '"emphasis", "fragment", "heading", "paragraph", "strong"', '"emphasis", "fragment", "paragraph", "strong"'],
  ['config: indented code not buffered', F, 'opener(codeFlow, buffer)', 'opener(codeFlow, nil)'],
  ['config: code text not buffered', F, 'opener(codeText, buffer)', 'opener(codeText, nil)'],
  ['config: an ordered list does not expect a value', F, 'opener(list, onenterlistordered)', 'opener(list, nil)'],
  ['config: autolink emails not data', F, '"autolinkEmail":               onenterdata,', ''],
  ['config: character escapes not data', F, '"characterEscape":             onenterdata,', ''],
  ['config: a hard break escape not marked', F, 'closer(onexithardbreak)', 'closer(nil)'],
  ['config: line endings not handled', F, '"lineEnding":                          onexitlineending(config),', ''],
  ['config: resources not handled', F, '"resource":                            onexitresource,', ''],
  ['config: references not handled', F, '"reference":                   onenterreference,', ''],
  ['config: labels not buffered', F, '"label":                       buffer,', ''],
  ['configure: lists not configured', F, '\t\tcase Extensions:\n\t\t\tconfigure(combined, x, depth+1)', '\t\tcase Extensions:'],
  ['configure: the depth not counted', F, 'configure(combined, x, depth+1)', 'configure(combined, x, depth)'],
  ['configure: MaxDepth one less', F, '\tif depth > MaxDepth {\n\t\tpanic(&RangeError{Message: "Maximum call stack size exceeded"})\n\t}\n\tfor _, value := range extensions {', '\tif depth >= MaxDepth {\n\t\tpanic(&RangeError{Message: "Maximum call stack size exceeded"})\n\t}\n\tfor _, value := range extensions {'],
  ['extension: line ending types replaced', F, 'combined.CanContainEols = append(combined.CanContainEols, extension.CanContainEols...)', 'combined.CanContainEols = extension.CanContainEols'],
  ['extension: transforms replaced', F, 'combined.Transforms = append(combined.Transforms, extension.Transforms...)', 'combined.Transforms = extension.Transforms'],
  ['extension: enter handles not added', F, '\t\tfor k, v := range extension.Enter {\n\t\t\tcombined.Enter[k] = v\n\t\t}', ''],
  ['extension: exit handles from enter', F, 'for k, v := range extension.Exit {', 'for k, v := range extension.Enter {'],
  ['extension: a nil extension read', F, '\tif extension == nil {\n\t\treturn\n\t}\n\tif extension.CanContainEols', '\tif extension.CanContainEols'],

  // compile
  ['compile: lists not prepared', F, 'index = prepareList(events, tail, index)', '_ = tail'],
  ['compile: an unopened list skipped', F, '\t\t\t\t\tpanic(js.ReadError(Undefined{}, "1"))\n\t\t\t\t}\n\t\t\t\ttail :=', '\t\t\t\t\tcontinue\n\t\t\t\t}\n\t\t\t\ttail :='],
  ['compile: exit events get enter handles', F, '\t\tcase "exit":\n\t\t\thandler = config.Exit', '\t\tcase "exit":\n\t\t\thandler = config.Enter'],
  ['compile: undefined handles skipped', F, '\t\tif handler == nil {\n\t\t\t// own.call', '\t\tif handler == nil {\n\t\t\tcontinue\n\t\t\t// own.call'],
  ['compile: an undefined handle skipped', F, '\t\t\tif handle == nil {\n\t\t\t\tpanic(js.ReadError(Undefined{}, "call"))', '\t\t\tif handle == nil {\n\t\t\t\tcontinue\n\t\t\t\tpanic(js.ReadError(Undefined{}, "call"))'],
  ['compile: the context itself, not a copy', F, '\t\t\tself := *context\n\t\t\tself.SliceSerialize = eventSliceSerialize(event)\n\t\t\thandle(&self, event.Token)', '\t\t\tself := context\n\t\t\tself.SliceSerialize = eventSliceSerialize(event)\n\t\t\thandle(self, event.Token)'],
  ['compile: a copy without the event\'s sliceSerialize', F, '\t\t\tself.SliceSerialize = eventSliceSerialize(event)\n', '\t\t\t_ = eventSliceSerialize(event)\n'],
  ['compile: tokens open at the end ignored', F, '\tif len(*context.TokenStack) > 0 {', '\tif false {'],
  ['compile: the open token\'s error handler ignored', F, '\t\thandler := tail.OnError\n', '\t\tvar handler OnEnterError\n'],
  ['compile: the end handler gets a left token', F, 'handler(context, nil, tail.Token)', 'handler(context, tail.Token, tail.Token)'],
  ['compile: the root ends at the last event', F, 'end = eventToken((*events)[len(*events)-2]).End', 'end = eventToken((*events)[len(*events)-1]).End'],
  ['compile: the root of an empty document at offset 1', F, 'start := micromarkutiltypes.Point{Line: 1, Column: 1, Offset: 0}', 'start := micromarkutiltypes.Point{Line: 1, Column: 1, Offset: 1}'],
  ['compile: a transform\'s nil is the tree', F, '\t\tif result := transform(tree); result != nil {\n\t\t\ttree = result\n\t\t}', '\t\ttree = transform(tree)'],
  ['compile: undefined transforms are none', F, '\t\tif config.Transforms == nil {\n\t\t\tpanic(js.ReadError(Undefined{}, "length"))\n\t\t}', ''],
  ['compile: a nil transform skipped', F, '\t\tif transform == nil {\n\t\t\tpanic(js.NotAFunction("config.transforms[index]"))\n\t\t}', '\t\tif transform == nil {\n\t\t\tcontinue\n\t\t}'],
  ['eventSliceSerialize: no context has no sliceSerialize', F, '\tif event.Context == nil {\n\t\tpanic(js.ReadError(Undefined{}, "sliceSerialize"))\n\t}', '\tif event.Context == nil {\n\t\treturn noSliceSerialize\n\t}'],
  ['eventSliceSerialize: a nil sliceSerialize kept', F, '\tif event.Context.SliceSerialize == nil {\n\t\treturn noSliceSerialize\n\t}\n', ''],
  ['noSliceSerialize: another message', F, 'func noSliceSerialize(*Token, bool) string { panic(js.NotAFunction("this.sliceSerialize")) }', 'func noSliceSerialize(*Token, bool) string { panic(js.NotAFunction("sliceSerialize")) }'],
  ['sliceSerialize: a nil one called', F, '\tif self.SliceSerialize == nil {\n\t\treturn noSliceSerialize(token, false)\n\t}\n\treturn self.SliceSerialize(token, false)', '\treturn self.SliceSerialize(token, false)'],

  // prepareList
  ['prepareList: the balance from 0', F, '\tcontainerBalance := -1\n', '\tcontainerBalance := 0\n'],
  ['prepareList: a blank line after a marker counts', F, 'if listItem != nil && !atMarker && containerBalance == 0 && firstBlankLineIndex <= 0 {', 'if listItem != nil && (!atMarker || true) && containerBalance == 0 && firstBlankLineIndex <= 0 {'],
  ['prepareList: the last blank line counts', F, 'if listItem != nil && !atMarker && containerBalance == 0 && firstBlankLineIndex <= 0 {', 'if listItem != nil && !atMarker && containerBalance == 0 {'],
  // The next two are seen only with the cases' construct at ^ (micromark's own constructs never put a container's
  // token, or a blank line, where these changes would show).
  ['prepareList: a container keeps the marker', F, '\t\t\t\tcontainerBalance--\n\t\t\t}\n\n\t\t\tatMarker = false\n', '\t\t\t\tcontainerBalance--\n\t\t\t}\n'],
  ['prepareList: a blank line at the line ending spreads', F, '(lineIndex <= 0 || firstBlankLineIndex < lineIndex)', '(lineIndex <= 0 || firstBlankLineIndex <= lineIndex)'],
  // The next one is seen only with the cases' construct at @ (a second blank line's token right after one at an item's
  // marker, which no other construct gives).
  ['prepareList: a blank line keeps the marker', F, '\t\t\t\t}\n\n\t\t\t\tatMarker = false\n\t\t\t}\n', '\t\t\t\t}\n\t\t\t}\n'],
  ['prepareList: a blank line in a container counts', F, 'if listItem != nil && !atMarker && containerBalance == 0 && firstBlankLineIndex <= 0 {', 'if listItem != nil && !atMarker && firstBlankLineIndex <= 0 {'],
  ['prepareList: a list item value is no marker', F, '\t\tcase symbol.Types.LinePrefix, symbol.Types.ListItemValue, symbol.Types.ListItemMarker,', '\t\tcase symbol.Types.LinePrefix, symbol.Types.ListItemMarker,'],
  ['prepareList: other tokens keep the marker', F, '\t\tdefault:\n\t\t\tatMarker = false\n\t\t}\n\n\t\tif (containerBalance', '\t\tdefault:\n\t\t}\n\n\t\tif (containerBalance'],
  ['prepareList: exits of line endings counted', F, '\t\t\t\t\t\tif tailEvent.Kind == "exit" {\n\t\t\t\t\t\t\tcontinue\n\t\t\t\t\t\t}\n', ''],
  ['prepareList: line endings not made blank', F, '\t\t\t\t\t\t\t(*events)[lineIndex].Token.Type = symbol.Types.LineEndingBlank\n', ''],
  ['prepareList: the list not spread', F, '\t\t\t\t\t\t\tlistSpread = true\n', ''],
  ['prepareList: line endings not retyped', F, '\t\t\t\t\t\ttailEvent.Token.Type = symbol.Types.LineEnding\n', ''],
  ['prepareList: a block quote prefix ends the walk', F, '\t\t\t\t\t\ttailEvent.Token.Type == symbol.Types.BlockQuotePrefix ||\n', ''],
  ['prepareList: a list item indent ends the walk', F, '\t\t\t\t\t\ttailEvent.Token.Type == symbol.Types.ListItemIndent {', '\t\t\t\t\t\tfalse {'],
  ['prepareList: an item ends where its last line ending ends', F, '\t\t\t\t\tlistItem.End = (*events)[lineIndex].Token.Start\n', '\t\t\t\t\tlistItem.End = (*events)[lineIndex].Token.End\n'],
  ['prepareList: an item\'s exit at the event', F, '\t\t\t\t\tat = lineIndex\n', ''],
  ['prepareList: a new item spread', F, '\t\t\t\t\tSpread: boolean(false),', '\t\t\t\t\tSpread: boolean(true),'],
  ['prepareList: a new item after a marker', F, '\t\t\t\tfirstBlankLineIndex = -1\n\t\t\t\tatMarker = true\n', '\t\t\t\tfirstBlankLineIndex = -1\n'],

  // the context's methods
  ['opener: and not called', F, '\t\tself.Enter(create(token), token, nil)\n\t\tif and != nil {\n\t\t\tand(self, token)\n\t\t}', '\t\tself.Enter(create(token), token, nil)'],
  ['opener: and before the node', F, '\t\tself.Enter(create(token), token, nil)\n\t\tif and != nil {\n\t\t\tand(self, token)\n\t\t}', '\t\tif and != nil {\n\t\t\tand(self, token)\n\t\t}\n\t\tself.Enter(create(token), token, nil)'],
  ['closer: and after the exit', F, '\t\tif and != nil {\n\t\t\tand(self, token)\n\t\t}\n\t\tself.Exit(token, nil)', '\t\tself.Exit(token, nil)\n\t\tif and != nil {\n\t\t\tand(self, token)\n\t\t}'],
  ['Enter: the node not given to its parent', F, '\tpush(siblings, "siblings.push", node)\n\tstack(c, "push").Push(node)', '\t_ = siblings\n\tstack(c, "push").Push(node)'],
  ['Enter: the token not pushed', F, '\t*tokenStack = append(*tokenStack, TokenTuple{Token: token, OnError: errorHandler})', '\t_ = tokenStack'],
  ['Enter: the error handler not kept', F, 'TokenTuple{Token: token, OnError: errorHandler}', 'TokenTuple{Token: token}'],
  ['Enter: the end null', F, 'jsvalue.NewObject("start", point(tokenStart(token)), "end", Undefined{}))\n}', 'jsvalue.NewObject("start", point(tokenStart(token)), "end", nil))\n}'],
  ['Enter: no assertion of a parent', F, '\t\tdevlop.Ok(parent, "expected `parent`")\n', ''],
  ['Exit: nothing open is no error', F, '\tif len(*tokenStack) == 0 {\n\t\ttyp := tokenType(token)\n\t\tpanic(', '\tif len(*tokenStack) == 0 {\n\t\treturn\n\t\ttyp := tokenType(token)\n\t\tpanic('],
  ['Exit: tokens compared by identity', F, 'if tokenType(open.Token) != tokenType(token) {', 'if open.Token != token {'],
  ['Exit: onExitError ignored', F, '\t\tif onExitError != nil {\n\t\t\tonExitError(c, token, open.Token)\n\t\t} else {', '\t\tif false {\n\t\t} else {'],
  ['Exit: the open token\'s handler ignored', F, '\t\t\thandler := open.OnError\n', '\t\t\tvar handler OnEnterError\n'],
  ['Exit: the end where the token starts', F, '\tset(position, "end", point(tokenEnd(token)))\n}\n\n// Resume', '\tset(position, "end", point(tokenStart(token)))\n}\n\n// Resume'],
  ['Exit: no assertion of a position', F, '\t\tdevlop.Ok(get(node, "position"), "expected `position` to be defined")\n', ''],
  ['Resume: the node, not its text', F, 'return mdastutiltostring.ToString(stack(c, "pop").Pop())', '_ = mdastutiltostring.ToString\n\treturn stack(c, "pop").Pop()'],
  ['Buffer: no children', F, 'Push(jsvalue.NewObject("type", "fragment", "children", jsvalue.NewArray()))', 'Push(jsvalue.NewObject("type", "fragment"))'],

  // the handles
  ['listItemValue: the start from 0', F, 'jsnum.ParseIntRadix(sliceSerialize(self, token), int(jsnum.ToInt32(symbol.Constants.NumericBaseDecimal)))', 'jsnum.ParseIntRadix("0"+sliceSerialize(self, token), 8)'],
  ['listItemValue: expected for every item', F, '\t\tsetData(self, "expectingFirstListItemValue", Undefined{})\n', ''],
  ['codeFenced: the meta as the lang', F, '\tset(node, "meta", data)', '\tset(node, "lang", data)'],
  ['codeFenced: the closing fence buffers', F, '\tif js.Truthy(getData(self, "flowCodeInside")) {\n\t\treturn\n\t}', '\tif false {\n\t\treturn\n\t}'],
  ['codeFenced: line endings trimmed at the end only', F, 'set(node, "value", replace(data, `^(\\r?\\n|\\r)|(\\r?\\n|\\r)$`, trimLineEndings))', 'set(node, "value", replace(data, `^(\\r?\\n|\\r)|(\\r?\\n|\\r)$`, trimFinalLineEnding))'],
  ['codeFenced: the expression of indented code', F, 'set(node, "value", replace(data, `^(\\r?\\n|\\r)|(\\r?\\n|\\r)$`, trimLineEndings))', 'set(node, "value", replace(data, `(\\r?\\n|\\r)$`, trimLineEndings))'],
  ['codeIndented: the expression of fenced code', F, 'set(node, "value", replace(data, `(\\r?\\n|\\r)$`, trimFinalLineEnding))', 'set(node, "value", replace(data, `^(\\r?\\n|\\r)|(\\r?\\n|\\r)$`, trimFinalLineEnding))'],
  ['codeFenced: inside never reset', F, '\tset(node, "value", replace(data, `^(\\r?\\n|\\r)|(\\r?\\n|\\r)$`, trimLineEndings))\n\tsetData(self, "flowCodeInside", Undefined{})', '\tset(node, "value", replace(data, `^(\\r?\\n|\\r)|(\\r?\\n|\\r)$`, trimLineEndings))'],
  ['trimLineEndings: CR LF as one character', F, '\tcase strings.HasPrefix(s, "\\r\\n"):\n\t\ts = s[2:]', '\tcase strings.HasPrefix(s, "\\r\\n"):\n\t\ts = s[1:]'],
  ['trimLineEndings: CR not trimmed at the start', F, '\tcase strings.HasPrefix(s, "\\n"), strings.HasPrefix(s, "\\r"):', '\tcase strings.HasPrefix(s, "\\n"):'],
  ['trimFinalLineEnding: CR LF as one character', F, '\t\treturn s[:len(s)-2]', '\t\treturn s[:len(s)-1]'],
  ['trimFinalLineEnding: CR not trimmed', F, '\tcase strings.HasSuffix(s, "\\n"), strings.HasSuffix(s, "\\r"):', '\tcase strings.HasSuffix(s, "\\n"):'],
  ['replace: the property not read', F, '\tmethod := get(data, "replace")\n', '\tvar method any = Undefined{}\n'],
  ['replace: a function of the value not called', F, '\treturn jsop.Call(method, data, "data.replace", &jsvalue.RegExp{Source: source, Flags: "g"}, "")', '\tpanic(js.NotAFunction("data.replace"))'],
  ['replace: the function called without this', F, 'jsop.Call(method, data, "data.replace", &jsvalue.RegExp{Source: source, Flags: "g"}, "")', 'jsop.Call(method, nil, "data.replace", &jsvalue.RegExp{Source: source, Flags: "g"}, "")'],
  ['replace: the function called without the replacement', F, '&jsvalue.RegExp{Source: source, Flags: "g"}, "")', '&jsvalue.RegExp{Source: source, Flags: "g"})'],
  ['replace: an expression without the flag', F, '&jsvalue.RegExp{Source: source, Flags: "g"}', '&jsvalue.RegExp{Source: source}'],
  ['replace: what the function returns as a string', F, '\treturn jsop.Call(method, data, "data.replace", &jsvalue.RegExp{Source: source, Flags: "g"}, "")', '\treturn jsop.Add("", jsop.Call(method, data, "data.replace", &jsvalue.RegExp{Source: source, Flags: "g"}, ""))'],
  ['definition: the identifier not lower-cased', F, 'return jsvalue.ToLowerCase(micromarkutilnormalizeidentifier.NormalizeIdentifier(value))', 'return micromarkutilnormalizeidentifier.NormalizeIdentifier(value)'],
  ['definition: the title as the url', F, '\tset(node, "title", data)\n}\n\nfunc onexitdefinitiondestinationstring', '\tset(node, "url", data)\n}\n\nfunc onexitdefinitiondestinationstring'],
  ['atxHeading: the closing sequence sets the depth', F, '\tif !js.Truthy(get(node, "depth")) {', '\tif true {'],
  ['atxHeading: the depth in bytes', F, 'depth := jsvalue.Len16(sliceSerialize(self, token))', 'depth := len(sliceSerialize(self, token)) * 2'],
  ['setextHeading: every underline of depth 1', F, '\t\tif micromarkutiltypes.Num(float64(r)) == symbol.Codes.EqualsTo {', '\t\tif true || micromarkutiltypes.Num(float64(r)) == symbol.Codes.EqualsTo {'],
  ['setextHeading: line endings never slurped', F, '\tsetData(self, "setextHeadingSlurpLineEnding", true)', '\tsetData(self, "setextHeadingSlurpLineEnding", Undefined{})'],
  ['data: a new text node each time', F, '\tif !js.Truthy(tail) || !js.Same(get(tail, "type"), "text") {', '\tif true {'],
  ['data: a value replaced, not added to', F, '\tset(tail, "value", jsop.Add(value, sliceSerialize(self, token)))', '\t_ = value\n\tset(tail, "value", sliceSerialize(self, token))'],
  ['data: the end not set', F, '\tset(tail, "value", jsop.Add(value, sliceSerialize(self, token)))\n\tposition := get(tail, "position")\n\tset(position, "end", point(tokenEnd(token)))', '\tset(tail, "value", jsop.Add(value, sliceSerialize(self, token)))'],
  ['lineEnding: a hard break never ends', F, '\t\t\tsetData(self, "atHardBreak", Undefined{})\n\t\t\treturn', '\t\t\treturn'],
  ['lineEnding: the hard break\'s end not set', F, '\t\t\tposition := get(tail, "position")\n\t\t\tset(position, "end", point(tokenEnd(token)))\n\t\t\tsetData(self, "atHardBreak", Undefined{})', '\t\t\tsetData(self, "atHardBreak", Undefined{})'],
  ['lineEnding: slurping ignored', F, '\t\tif !js.Truthy(getData(self, "setextHeadingSlurpLineEnding")) {', '\t\tif true {'],
  ['lineEnding: undefined line ending types are none', F, '\t\t\tif config.CanContainEols == nil {\n\t\t\t\tpanic(js.ReadError(Undefined{}, "includes"))\n\t\t\t}', ''],
  ['lineEnding: the context read before the types', F, '\t\t\tif config.CanContainEols == nil {\n\t\t\t\tpanic(js.ReadError(Undefined{}, "includes"))\n\t\t\t}\n\t\t\ttyp := get(context, "type")', '\t\t\ttyp := get(context, "type")\n\t\t\tif config.CanContainEols == nil {\n\t\t\t\tpanic(js.ReadError(Undefined{}, "includes"))\n\t\t\t}'],
  ['hardBreak: not marked', F, '\tsetData(self, "atHardBreak", true)', '\tsetData(self, "atHardBreak", Undefined{})'],
  ['reference: shortcut as full', F, '\t\t\treferenceType = "shortcut"', '\t\t\treferenceType = "full"'],
  ['reference: the url kept', F, '\t\tdel(node, "url")\n', ''],
  ['reference: the identifier of a link kept', F, '\t\tdel(node, "identifier")\n', ''],
  ['reference: the type never reset', F, '\tsetData(self, "referenceType", Undefined{})\n}\n\nfunc onexitlabeltext', '}\n\nfunc onexitlabeltext'],
  ['labelText: the label not decoded', F, 'set(ancestor, "label", micromarkutildecodestring.DecodeString(s))', 'set(ancestor, "label", s+micromarkutildecodestring.DecodeString(""))'],
  ['label: never a reference', F, '\tsetData(self, "inReference", true)\n', ''],
  ['label: a link gets alt', F, '\tif js.Same(get(node, "type"), "link") {', '\tif js.Same(get(node, "type"), "image") {'],
  ['resource: still a reference', F, 'func onexitresource(self *CompileContext, _ *Token) {\n\tsetData(self, "inReference", Undefined{})', 'func onexitresource(self *CompileContext, _ *Token) {\n\t_ = self'],
  ['reference: collapsed as full', F, '\tsetData(self, "referenceType", "collapsed")', '\tsetData(self, "referenceType", "full")'],
  ['referenceString: not full', F, '\tsetData(self, "referenceType", "full")\n}', '}'],
  ['characterReference: the bases swapped', F, '\t\tif js.Same(typ, symbol.Types.CharacterReferenceMarkerNumeric) {\n\t\t\tbase = symbol.Constants.NumericBaseDecimal', '\t\tif !js.Same(typ, symbol.Types.CharacterReferenceMarkerNumeric) {\n\t\t\tbase = symbol.Constants.NumericBaseDecimal'],
  ['characterReference: the type never reset', F, '\t\tsetData(self, "characterReferenceType", Undefined{})\n', ''],
  ['characterReference: a failed name as ""', F, '\t\t\tvalue = false\n', '\t\t\tvalue = ""\n'],
  ['autolinkEmail: no mailto', F, 'set(node, "url", "mailto:"+sliceSerialize(self, token))', 'set(node, "url", sliceSerialize(self, token))'],

  // the creaters
  ['code: lang ""', F, 'jsvalue.NewObject("type", "code", "lang", nil,', 'jsvalue.NewObject("type", "code", "lang", "",'],
  ['heading: depth 1', F, '"type", "heading", "depth", 0.0,', '"type", "heading", "depth", 1.0,'],
  ['list: ordered always', F, '"ordered", tokenType(token) == "listOrdered",', '"ordered", true,'],
  ['listItem: spread of the list', F, '\tspread := tokenSpread(token)\n', '\tspread := any(false)\n'],
  ['tokenSpread: false for none', F, '\tif token.Spread == nil {\n\t\treturn Undefined{}\n\t}', '\tif token.Spread == nil {\n\t\treturn false\n\t}'],
  ['image: alt ""', F, '"type", "image", "title", nil, "url", "", "alt", nil', '"type", "image", "title", nil, "url", "", "alt", ""'],

  // the value model
  ['set: a primitive takes properties', F, '\tcase bool, string, jsvalue.Symbol:\n\t\tpanic(createError(v, key))', '\tcase bool, string, jsvalue.Symbol:\n\t\treturn'],
  ['set: a number takes properties', F, '\tif jsvalue.IsNumber(v) {\n\t\tpanic(createError(v, key))\n\t}', ''],
  ['createError: no type', F, 'on " + js.TypeOf(v) + " \'"', 'on \'"'],
  ['createError: a symbol written whole', F, '" \'" + describe(v) + "\'")', '" \'" + jsvalue.String(v) + "\'")'],
  // describe is internal/js's Describe since the shared-code fixes of 2026-12-06, which folded this port's copy into it
  ['js.Describe: a long description written whole', JS, 'len(units) > 128 {', 'len(units) > 1<<20 {'],
  ['js.Describe: a description of 128 shortened', JS, 'len(units) > 128 {', 'len(units) >= 128 {'],
  ['js.Describe: 57 code units of the start', JS, 'utf16.Decode(units[:56])', 'utf16.Decode(units[:57])'],
  ['js.Describe: 57 code units of the end', JS, 'utf16.Decode(units[len(units)-56:])', 'utf16.Decode(units[len(units)-57:])'],
  // (Only the development build asks `'children' in` a value that is no object.)
  ['has: a symbol written whole', F, '\' in " + describe(v)))', '\' in " + jsvalue.String(v)))'],
  ['del: null has properties', F, '\tif jsvalue.IsNullish(v) {\n\t\tpanic(js.TypeError("Cannot convert undefined or null to object"))\n\t}\n\tswitch x := v.(type) {\n\tcase *Object:\n\t\tx.Delete(key)', '\tswitch x := v.(type) {\n\tcase *Object:\n\t\tx.Delete(key)'],
  ['push: anything pushes', F, '\tif !js.IsFunction(method) {\n\t\tpanic(js.NotAFunction(expr))\n\t}\n\tjsop.Call(method, v, expr, item)', '\t_ = method'],
  ['last: the first sibling', F, '\t\treturn a.At(a.Len() - 1)', '\t\treturn a.At(0)'],
  ['minusOne: a BigInt read as a number', F, '\t\tif x != nil {\n\t\t\tpanic(js.TypeError("Cannot mix BigInt and other types, use explicit conversions"))\n\t\t}', '\t\t_ = x'],
  ['getData: undefined data read as empty', F, '\tif c.Data == nil {\n\t\tpanic(js.ReadError(Undefined{}, key))\n\t}\n\treturn c.Data.Get(key)', '\tif c.Data == nil {\n\t\treturn Undefined{}\n\t}\n\treturn c.Data.Get(key)'],
  ['setData: undefined data written to nothing', F, '\tif c.Data == nil {\n\t\tpanic(js.SetError(Undefined{}, key))\n\t}\n\tc.Data.Put(key, value)', '\tif c.Data == nil {\n\t\treturn\n\t}\n\tc.Data.Put(key, value)'],
  ['stack: undefined read as empty', F, '\tif c.Stack == nil {\n\t\tpanic(js.ReadError(Undefined{}, key))\n\t}\n\treturn c.Stack', '\tif c.Stack == nil {\n\t\treturn jsvalue.NewArray()\n\t}\n\treturn c.Stack'],
  ['top: from the bottom', F, '\treturn s.At(s.Len() - n)', '\treturn s.At(n - 1)'],
  ['stringifyToken: the end as the start', F, '"end", jsvalue.NewObject("line", float64(end.Line), "column", float64(end.Column)),', '"end", jsvalue.NewObject("line", float64(start.Line+0*end.Line), "column", float64(start.Column)),'],
  ['defaultOnError: left and right swapped', F, 'message := "Cannot close `" + left.Type + "` (" + stringifyToken(left) + "): a different token (`"', 'message := "Cannot close `" + right.Type + "` (" + stringifyToken(right) + "): a different token (`"'],

  // what only Go values, and events that a resolver made, reach (the API tests)
  ['set: a nil *Object takes a property', F, '\t\tif x == nil {\n\t\t\tpanic(js.SetError(nil, key))\n\t\t}\n\t\tx.Put(key, value)', '\t\tx.Put(key, value)'],
  ['set: a nil *big.Int is a BigInt', F, '\t\tif x == nil {\n\t\t\tpanic(js.SetError(nil, key))\n\t\t}\n\t\tpanic(createError(v, key))', '\t\tpanic(createError(v, key))'],
  ['set: a host object is not assigned to', F, '\t\tx.Set(key, value)\n\t\treturn\n', '\t\treturn\n'],
  ['set: a nil host object is assigned to', F, '\t\tif jsvalue.IsNull(v) {\n\t\t\tpanic(js.SetError(nil, key))\n\t\t}\n\t\tx.Set(key, value)', '\t\tx.Set(key, value)'],
  ['set: a nil pointer takes a property', F, '\tif jsvalue.IsNull(v) {\n\t\tpanic(js.SetError(nil, key))\n\t}\n}\n\n// createError', '}\n\n// createError'],
  ['del: a host object keeps its property', F, '\tcase interface{ Delete(string) bool }:\n\t\tx.Delete(key)\n', '\tcase interface{ Delete(string) bool }:\n'],
  ['push: a Go slice has no push', F, '\tif jsvalue.IsArray(v) {\n\t\treturn\n\t}\n\tmethod := jsop.Get(v, "push")', '\tmethod := jsop.Get(v, "push")'],
  ['minusOne: two less of an object', F, 'return jsvalue.StringToNumber(jsop.Add("", n).(string)) - 1', 'return jsvalue.StringToNumber(jsop.Add("", n).(string)) - 2'],
  ['Exit: an undefined token stack is empty', F, '\tif tokenStack == nil {\n\t\tpanic(js.ReadError(Undefined{}, "pop"))\n\t}\n', '\tif tokenStack == nil {\n\t\ttokenStack = &[]TokenTuple{}\n\t}\n'],
  ['tokenType: an undefined token read', F, '\tif token == nil {\n\t\tpanic(js.ReadError(Undefined{}, "type"))\n\t}\n\treturn token.Type', '\treturn token.Type'],
  ['tokenSpread: an undefined token read', F, '\tif token == nil {\n\t\tpanic(js.ReadError(Undefined{}, "_spread"))\n\t}\n', ''],
  ['tokenStart: an undefined token read', F, '\tif token == nil {\n\t\tpanic(js.ReadError(Undefined{}, "start"))\n\t}\n', ''],
  ['tokenEnd: an undefined token read', F, '\tif token == nil {\n\t\tpanic(js.ReadError(Undefined{}, "end"))\n\t}\n', ''],
  ['eventToken: a hole read', F, '\tif event == nil {\n\t\tpanic(js.ReadError(Undefined{}, "1"))\n\t}\n\tif event.Token == nil {', '\tif event.Token == nil {'],
  ['eventToken: an event without a token read', F, '\tif event.Token == nil {\n\t\tpanic(js.ReadError(Undefined{}, "type"))\n\t}\n', ''],
  ['compile: a hole read in the second loop', F, '\t\tif event == nil {\n\t\t\tpanic(js.ReadError(Undefined{}, "0"))\n\t\t}\n', ''],
  ['compile: a single event ends the root', F, '\t\tif len(*events) < 2 {\n\t\t\tpanic(js.ReadError(Undefined{}, "1"))\n\t\t}\n', '\t\tif len(*events) < 2 {\n\t\t\treturn tree\n\t\t}\n'],
  ['atxHeading: a depth past 6 asserted', F, 'devlop.Ok(depth >= 1 && depth <= 6,', 'devlop.Ok(depth >= 1,'],
];

const EQUIVALENT = [
  ['and: undefined for a falsy value', S, '\tif !js.Truthy(v) {\n\t\treturn v\n\t}', '\tif !js.Truthy(v) {\n\t\treturn Undefined{}\n\t}'],
  ['all: empty strings kept', T, '\t\tif s, isString := element.(string); !isString || s != "" {\n\t\t\tresult = append(result, element)\n\t\t}', '\t\tresult = append(result, element)'],
  ['toString: falsy options read', T, 'if len(options) > 0 && js.Truthy(options[0]) {', 'if len(options) > 0 && !jsvalue.IsNullish(options[0]) {'],
  ['prepareList: lineIndex 0 truthy for a blank line', F, '\t\t\t\t\t\tif lineIndex > 0 {\n\t\t\t\t\t\t\t(*events)[lineIndex]', '\t\t\t\t\t\tif lineIndex >= 0 {\n\t\t\t\t\t\t\t(*events)[lineIndex]'],
  ['prepareList: lineIndex 0 truthy for the end', F, '\t\t\t\tif lineIndex > 0 {\n\t\t\t\t\tlistItem.End', '\t\t\t\tif lineIndex >= 0 {\n\t\t\t\t\tlistItem.End'],
  ['prepareList: firstBlankLineIndex 0 falsy for a blank line', F, 'containerBalance == 0 && firstBlankLineIndex <= 0 {', 'containerBalance == 0 && firstBlankLineIndex < 0 {'],
  ['prepareList: firstBlankLineIndex 0 truthy for the spread', F, 'if firstBlankLineIndex > 0 && (lineIndex <= 0 ||', 'if firstBlankLineIndex >= 0 && (lineIndex <= 0 ||'],
  ['prepareList: lineIndex 0 truthy for the spread', F, 'if firstBlankLineIndex > 0 && (lineIndex <= 0 ||', 'if firstBlankLineIndex > 0 && (lineIndex < 0 ||'],
  ['noSliceSerialize: tabs expanded', F, 'return noSliceSerialize(token, false)', 'return noSliceSerialize(token, true)'],
  ['prepareList: atMarker true at the start', F, '\tatMarker := false\n', '\tatMarker := true\n'],
  ['minusOne: an object as a number, not by its string', F, '\tif js.IsObject(n) {\n\t\treturn jsvalue.StringToNumber(jsop.Add("", n).(string)) - 1\n\t}\n', ''],
];

// test runs the tests of the three packages under the default build and, when they pass, under the development one:
// the verdict is "caught" when either fails, "BUILD ERROR" when either does not build, and "survived" otherwise.
function test() {
  for (const tags of [[], ['-tags', 'npmgo_development']]) {
    const r = spawnSync('go', ['test', ...tags, ...PACKAGES, '-count=1', '-failfast', '-timeout=300s'], { cwd: root, encoding: 'utf8' });
    const out = r.stdout + r.stderr;
    if (/\[build failed\]|\[setup failed\]/.test(out)) {
      console.log(out.split('\n').slice(0, 6).join('\n'));
      return 'BUILD ERROR';
    }
    if (r.status !== 0) return 'caught';
  }
  return 'survived';
}

const only = process.argv[2] && new RegExp(process.argv[2]);
let failures = 0;
let caught = 0;
for (const [list, wantCaught] of [[M, true], [EQUIVALENT, false]]) {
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
      verdict = wantCaught ? 'caught' : 'survived'; // applies; not run
    } else {
      fs.writeFileSync(full, changed);
      try {
        verdict = test();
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
