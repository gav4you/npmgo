// Mutation check of the parity tests of micromark's HTML compiler (pkgs/micromark/compile.go) and of the micromark
// function (pkgs/micromark/micromark.go): applies each deliberate change below, runs pkgs/micromark's compile tests
// (TestParityCompile*) under the default build and, when they pass, under the development one
// (-tags npmgo_development), and restores the file with `git checkout -- <file>`. Every mutation should make a test
// fail ("caught").
//
// Run from the repository root, on a clean tree (it refuses otherwise, since it restores files from git):
//   node tools/mutate_micromark_compile.cjs [pattern]
// With an argument, only the mutations whose description matches that regular expression run. With the environment
// variable MUTATE_CHECK=1, it only checks that each change applies (its text is found), without running tests.
// It exits with status 1 when a mutation survives, does not apply or does not build.
//
// The changes in EQUIVALENT cannot be told from the original by any input of the Go API, and the tool applies them too
// and requires that each survives (so that the claim is checked, not only made):
//   - onexitflowcode without `count !== undefined` (twice): the original's check is redundant, as undefined < 2 is
//     false (ToNumber of undefined is NaN);
//   - the event loop without `hasOwnProperty.call(handles, kind)`: Get reads own keys only, and gives undefined,
//     which is not truthy, for a key that is not there;
//   - a list's start not encoded: the string of a number has no `"`, `&`, `<` or `>`;
//   - onexitmedia without `tag('')` when there is no title: a tag follows it in both branches, which sets lastWasTag
//     the same and pushes after it, and an empty value in a buffer joins as nothing;
//   - plusOne, lessThanTwo, aboveZero and headingRank without the Uint8Array that typedArray makes of bytes: since the
//     shared-code fixes of 2026-12-06, jsvalue converts a []byte as the Uint8Array it is (its string is its bytes
//     joined with commas, and its number that string's), as it converts the typed array (typedArray is kept, and
//     still matters to lengthAboveZero, which reads a typed array's length).
'use strict';
const fs = require('fs');
const path = require('path');
const { spawnSync } = require('child_process');

const root = process.cwd();
const status = spawnSync('git', ['status', '--porcelain'], { cwd: root, encoding: 'utf8' });
if (status.status !== 0) throw new Error('git status failed: ' + status.stderr);
if (status.stdout.trim() !== '') throw new Error('the working tree is not clean: commit or set aside your changes first');

const C = 'pkgs/micromark/compile.go';
const MM = 'pkgs/micromark/micromark.go';

// [description, file, text to replace (its first occurrence), replacement, and more such pairs, applied in turn]
const M = [
  // Helpers.
  ['protocolHref: irc not allowed', C, '"http", "https", "irc", "ircs", "mailto", "xmpp"', '"http", "https", "ircs", "mailto", "xmpp"'],
  ['protocolHref: xmpp not allowed', C, '"http", "https", "irc", "ircs", "mailto", "xmpp"', '"http", "https", "irc", "ircs", "mailto"'],
  ['protocolSource: mailto allowed', C, 'case "http", "https":\n\t\treturn true', 'case "http", "https", "mailto":\n\t\treturn true'],
  ['asciiLowerCase: nothing lower-cased', C, "if 'A' <= c && c <= 'Z' {", "if false && 'A' <= c && c <= 'Z' {"],
  ['stringOf: undefined is "undefined"', C, 'if s == nil {\n\t\treturn ""\n\t}\n\treturn *s', 'if s == nil {\n\t\treturn "undefined"\n\t}\n\treturn *s'],
  ['plusOne: a string added as a number', C, 'case string:\n\t\treturn x + "1"', 'case string:\n\t\treturn jsvalue.ToNumber(x) + 1'],
  ['plusOne: an object added as a number', C, 'return jsvalue.ToString(value) + "1"', 'return jsvalue.ToNumber(value) + 1'],
  ['plusOne: a BigInt added as a number', C, 'panic(js.TypeError("Cannot mix BigInt and other types, use explicit conversions"))', '_ = x'],
  ['typedArray: bytes are not a typed array', C, 'if b, ok := value.([]byte); ok {', 'if b, ok := value.([]byte); ok && len(b) < 0 {'],
  ['lengthAboveZero: a typed array has none', C, 'return v.Length() > 0', 'return false'],
  ['lengthAboveZero: bytes read as they are', C, 'switch v := typedArray(value).(type) {', 'switch v := value.(type) {'],

  // The compiler's state.
  ['compile: tags off at the start', C, '\ttags := true\n', '\ttags := false\n'],
  ['compile: no default line ending', C, 'lineEndingStyle := settings.DefaultLineEnding', 'lineEndingStyle := ""'],
  ['setData: no value is null', C, 'var v any = jsvalue.Undefined{}', 'var v any = nil'],
  ['getData: a missing key is null', C, 'return v\n\t\t}\n\t\treturn jsvalue.Undefined{}', 'return v\n\t\t}\n\t\treturn nil'],
  ['resume: no assertion', C, 'devlop.Ok(false, "Cannot resume w/o buffer")', '_ = 0'],
  ['resume: the first buffer', C, 'buf := buffers[n-1]', 'buf := buffers[0]'],
  ['push: to the first buffer', C, 'buffers[n-1] = append(buffers[n-1], value)', 'buffers[0] = append(buffers[0], value)'],
  ['tag: tags always on', C, 'if !tags {\n\t\t\treturn\n\t\t}', 'if !tags && false {\n\t\t\treturn\n\t\t}'],
  ['tag: lastWasTag not set', C, 'setData("lastWasTag", true)\n\t\tpush(piece{text: value})', 'push(piece{text: value})'],
  ['raw: lastWasTag not cleared', C, 'setData("lastWasTag")\n\t\tpush(piece{text: value})', 'push(piece{text: value})'],
  ['lineEnding: always \\n', C, 'if lineEndingStyle != "" {\n\t\t\traw(lineEndingStyle)', 'if false {\n\t\t\traw(lineEndingStyle)'],
  ['lineEndingIfNeeded: after an empty value', C,
    'if len(buffer) > 0 && buffer[len(buffer)-1].text != "" {',
    'if len(buffer) > 0 {'],
  ['lineEndingIfNeeded: in an empty buffer', C,
    'if len(buffer) > 0 && buffer[len(buffer)-1].text != "" {',
    'if len(buffer) == 0 {\n\t\t\tprevious = symbol.Codes.Nul\n\t\t} else if buffer[len(buffer)-1].text != "" {'],
  ['lineEndingIfNeeded: \\r is not a line ending', C,
    'previous == symbol.Codes.Lf || previous == symbol.Codes.Cr || previous == symbol.Codes.Eof',
    'previous == symbol.Codes.Lf || previous == symbol.Codes.Eof'],
  ['lineEndingIfNeeded: \\n is not a line ending', C,
    'previous == symbol.Codes.Lf || previous == symbol.Codes.Cr || previous == symbol.Codes.Eof',
    'previous == symbol.Codes.Cr || previous == symbol.Codes.Eof'],
  ['lineEndingIfNeeded: the last unit is the first', C, 'previous = lastCodeUnit(buffer[len(buffer)-1].text)', 'previous = firstCodeUnit(buffer[len(buffer)-1].text)'],
  ['encode: ignoreEncode not read', C, 'if jsvalue.Truthy(getData("ignoreEncode")) {\n\t\t\treturn value', 'if false {\n\t\t\treturn value'],
  ['sanitize: allowDangerousProtocol not read', C, 'if settings.AllowDangerousProtocol {\n\t\t\tprotocol = nil', 'if false {\n\t\t\tprotocol = nil'],

  // Lists.
  ['listOrdered: tight is loose', C, '*tightStack = append(*tightStack, !token.Loose)\n\t\tlineEndingIfNeeded()\n\t\ttag("<ol")', '*tightStack = append(*tightStack, token.Loose)\n\t\tlineEndingIfNeeded()\n\t\ttag("<ol")'],
  ['listUnordered: tight is loose', C, '*tightStack = append(*tightStack, !token.Loose)\n\t\tlineEndingIfNeeded()\n\t\ttag("<ul")', '*tightStack = append(*tightStack, token.Loose)\n\t\tlineEndingIfNeeded()\n\t\ttag("<ul")'],
  ['listOrdered: no expectFirstItem', C, 'tag("<ol")\n\t\tsetData("expectFirstItem", true)', 'tag("<ol")'],
  ['listUnordered: no expectFirstItem', C, 'tag("<ul")\n\t\tsetData("expectFirstItem", true)', 'tag("<ul")'],
  ['listItemValue: 1 gets a start', C, 'if value != 1 {', 'if value != 0 {'],
  ['listItemValue: read in base 16', C, 'int(jsnum.ToInt32(symbol.Constants.NumericBaseDecimal))', 'int(jsnum.ToInt32(symbol.Constants.NumericBaseHexadecimal))'],
  ['listItemValue: read when not the first item', C, 'if jsvalue.Truthy(getData("expectFirstItem")) {\n\t\t\tvalue :=', 'if true {\n\t\t\tvalue :='],
  ['listItemMarker: no ">"', C, 'if jsvalue.Truthy(getData("expectFirstItem")) {\n\t\t\ttag(">")', 'if jsvalue.Truthy(getData("expectFirstItem")) {\n\t\t\ttag("")'],
  ['listItemMarker: the item before not closed', C, '} else {\n\t\t\tonexitlistitem()\n\t\t}', '} else {\n\t\t}'],
  ['listItemMarker: expectFirstItem kept', C, 'tag("<li>")\n\t\tsetData("expectFirstItem")', 'tag("<li>")'],
  ['listItemMarker: lastWasTag kept', C, '// “Hack” to prevent a line ending from showing up if the item is empty.\n\t\tsetData("lastWasTag")', '// “Hack” to prevent a line ending from showing up if the item is empty.'],
  ['popTight: no pop', C, '*tightStack = (*tightStack)[:n-1]', '_ = n'],
  ['listOrdered exit: lineEndingIfNeeded', C, 'popTight()\n\t\tlineEnding()\n\t\ttag("</ol>")', 'popTight()\n\t\tlineEndingIfNeeded()\n\t\ttag("</ol>")'],
  ['listUnordered exit: lineEndingIfNeeded', C, 'popTight()\n\t\tlineEnding()\n\t\ttag("</ul>")', 'popTight()\n\t\tlineEndingIfNeeded()\n\t\ttag("</ul>")'],
  ['listOrdered exit: the item not closed', C, 'onexitlistordered := func() {\n\t\tonexitlistitem()\n', 'onexitlistordered := func() {\n'],
  ['listItem exit: slurpAllLineEndings not read', C, 'if jsvalue.Truthy(getData("lastWasTag")) && !jsvalue.Truthy(getData("slurpAllLineEndings")) {', 'if jsvalue.Truthy(getData("lastWasTag")) {'],
  ['listItem exit: lastWasTag not read', C, 'if jsvalue.Truthy(getData("lastWasTag")) && !jsvalue.Truthy(getData("slurpAllLineEndings")) {', 'if !jsvalue.Truthy(getData("slurpAllLineEndings")) {'],
  ['listItem exit: slurpAllLineEndings kept', C, 'tag("</li>")\n\t\tsetData("slurpAllLineEndings")', 'tag("</li>")'],

  // Block quotes and paragraphs.
  ['blockQuote: tight', C, '*tightStack = append(*tightStack, false)', '*tightStack = append(*tightStack, true)'],
  ['blockQuote exit: no pop', C, 'onexitblockquote := func() {\n\t\tpopTight()\n', 'onexitblockquote := func() {\n'],
  ['blockQuote exit: slurpAllLineEndings kept', C, 'tag("</blockquote>")\n\t\tsetData("slurpAllLineEndings")', 'tag("</blockquote>")'],
  ['tight: an empty stack is tight', C, 'return n > 0 && (*tightStack)[n-1]', 'return n == 0 || (*tightStack)[n-1]'],
  ['paragraph: slurpAllLineEndings kept', C, 'tag("<p>")\n\t\t}\n\n\t\tsetData("slurpAllLineEndings")', 'tag("<p>")\n\t\t}\n'],
  ['paragraph exit: a tight one does not slurp', C, 'if tight() {\n\t\t\tsetData("slurpAllLineEndings", true)\n\t\t} else {', 'if tight() {\n\t\t} else {'],

  // Code.
  ['codeFenced: no fencesCount', C, 'tag("<pre><code")\n\t\tsetData("fencesCount", 0.0)', 'tag("<pre><code")'],
  ['codeFencedFenceInfo: no class', C, 'tag(` class="language-` + value + `"`)', '_ = value'],
  ['codeFencedFence: no ">"', C, 'tag(">")\n\t\t\tsetData("slurpOneLineEnding", true)', 'setData("slurpOneLineEnding", true)'],
  ['codeFencedFence: no slurpOneLineEnding', C, 'tag(">")\n\t\t\tsetData("slurpOneLineEnding", true)', 'tag(">")'],
  ['codeFencedFence: the count not stored', C, 'setData("fencesCount", plusOne(count))', 'setData("fencesCount", count)'],
  ['codeFencedFence: a falsy count kept', C, 'if !jsvalue.Truthy(count) {\n\t\t\tcount = 0.0\n\t\t}\n\n', ''],
  ['lessThanTwo: below 3', C, 'return jsvalue.ToNumber(count) < 2\n}', 'return jsvalue.ToNumber(count) < 3\n}'],
  ['lessThanTwo: a BigInt compared as a number', C, 'return x.Cmp(big.NewInt(2)) < 0', 'return jsvalue.ToNumber(count) < 2'],
  ['lessThanTwo: a BigInt below 3', C, 'return x.Cmp(big.NewInt(2)) < 0', 'return x.Cmp(big.NewInt(3)) < 0'],
  ['flowCode: tightStack not read', C, 'lengthAboveZero(data["tightStack"]) &&\n', ''],
  ["flowCode: the compiler's own tightStack", C, 'lengthAboveZero(data["tightStack"])', 'lengthAboveZero(tightStack)'],
  ['flowCode: lastWasTag not read', C, '\t\t\t!jsvalue.Truthy(getData("lastWasTag")) {\n\t\t\tlineEnding()', '\t\t\ttrue {\n\t\t\tlineEnding()'],
  ['flowCode: lineEndingIfNeeded for lineEnding', C, '!jsvalue.Truthy(getData("lastWasTag")) {\n\t\t\tlineEnding()', '!jsvalue.Truthy(getData("lastWasTag")) {\n\t\t\tlineEndingIfNeeded()'],
  ['flowCode: seen data not read', C, 'if jsvalue.Truthy(getData("flowCodeSeenData")) {\n\t\t\tlineEndingIfNeeded()\n\t\t}', 'lineEndingIfNeeded()'],
  ['flowCode: no line ending after', C, 'tag("</code></pre>")\n\t\tif !jsvalue.IsUndefined(count) && lessThanTwo(count) {\n\t\t\tlineEndingIfNeeded()\n\t\t}', 'tag("</code></pre>")'],
  ['flowCode: flowCodeSeenData kept', C, 'setData("flowCodeSeenData")\n\t\tsetData("fencesCount")', 'setData("fencesCount")'],
  ['flowCode: fencesCount kept', C, 'setData("fencesCount")\n\t\tsetData("slurpOneLineEnding")\n\t}', 'setData("slurpOneLineEnding")\n\t}'],
  ['flowCode: slurpOneLineEnding kept', C, 'setData("fencesCount")\n\t\tsetData("slurpOneLineEnding")\n\t}', 'setData("fencesCount")\n\t}'],
  ['codeIndented: no lineEndingIfNeeded', C, 'onentercodeindented := func() {\n\t\tlineEndingIfNeeded()\n', 'onentercodeindented := func() {\n'],
  ['codeFlowValue: not encoded', C, 'raw(encode(self.SliceSerialize(token, false)))\n\t\tsetData("flowCodeSeenData", true)', 'raw(self.SliceSerialize(token, false))\n\t\tsetData("flowCodeSeenData", true)'],
  ['codeFlowValue: flowCodeSeenData not set', C, 'raw(encode(self.SliceSerialize(token, false)))\n\t\tsetData("flowCodeSeenData", true)', 'raw(encode(self.SliceSerialize(token, false)))'],
  ['lengthAboveZero: the stack above 1', C, 'return len(*v) > 0', 'return len(*v) > 1'],
  ['lengthAboveZero: a string has none', C, 'case string:\n\t\treturn v != ""', 'case string:\n\t\treturn false'],
  ["lengthAboveZero: an object's not read", C, 'return aboveZero(v.Get("length"))', 'return false'],
  ['lengthAboveZero: null has none', C, 'if jsvalue.IsNullish(value) {\n\t\tpanic(js.ReadError(value, "length"))\n\t}', ''],
  ['lengthAboveZero: an array has none', C, 'if jsvalue.IsArray(value) {\n\t\treturn len(jsvalue.Items(value)) > 0\n\t}', ''],
  ['lengthAboveZero: a value without one above 0', C, 'return len(jsvalue.Items(value)) > 0\n\t}\n\treturn false', 'return len(jsvalue.Items(value)) > 0\n\t}\n\treturn true'],
  ['aboveZero: a BigInt compared as a number', C, 'return x.Sign() > 0', 'return jsvalue.ToNumber(value) > 0'],
  ['aboveZero: 0 above 0', C, 'return jsvalue.ToNumber(value) > 0', 'return jsvalue.ToNumber(value) >= 0'],

  // Links, images and their media.
  ['image: tags kept', C, 'tags = false // Disallow tags.', '_ = tags'],
  ['image: not an image', C, '&media{image: true}', '&media{}'],
  ['top: setting is reading', C, 'if setting {\n\t\t\t\tpanic(js.SetError', 'if false {\n\t\t\t\tpanic(js.SetError'],
  ['labelText: no labelId', C, 'top("labelId", true).labelID = &value\n\t}\n\n\tonexitlabel', '_ = value\n\t}\n\n\tonexitlabel'],
  ['label: no label', C, 'top("label", true).label = &value', '_ = value'],
  ['referenceString: no referenceId', C, 'top("referenceId", true).referenceID = &value', '_ = value'],
  ['resource: no destination', C, 'empty := ""\n\t\ttop("destination", true).destination = &empty', 'empty := ""\n\t\t_ = empty'],
  ['resource: no buffer', C, 'buffer() // We can have line endings in the resource, ignore them.', '// We can have line endings in the resource, ignore them.'],
  ['resourceDestinationString: encoded', C, 'buffer()\n\t\t// Ignore encoding the result, as we’ll first percent encode the url and encode manually after.\n\t\tsetData("ignoreEncode", true)', 'buffer()'],
  ['resourceDestinationString exit: ignoreEncode kept', C, 'top("destination", true).destination = &value\n\t\tsetData("ignoreEncode")\n\t}\n\n\tonexitresourcetitlestring', 'top("destination", true).destination = &value\n\t}\n\n\tonexitresourcetitlestring'],
  ['resourceTitleString: no title', C, 'top("title", true).title = &value\n\t}\n\n\tonexitmedia', '_ = value\n\t}\n\n\tonexitmedia'],
  ['media: an empty referenceId used', C, 'if id == nil || *id == "" {', 'if id == nil {'],
  ['media: the label before the reference', C, 'id := m.referenceID\n\t\tif id == nil || *id == "" {\n\t\t\tid = m.labelID\n\t\t}', 'id := m.labelID\n\t\tif id == nil || *id == "" {\n\t\t\tid = m.referenceID\n\t\t}'],
  ['media: tags not turned on', C, '\t\ttags = true\n\n\t\t// `while (index--)`.', '\t\t// `while (index--)`.'],
  ['media: an image below does not turn tags off', C, 'tags = false\n\t\t\t\tbreak', 'break'],
  ['media: the current media read as one below', C, 'for index--; index >= 0; index-- {', 'for ; index >= 0; index-- {'],
  ['media: the definition read before tags', C,
    '\t\ttags = true\n\n\t\t// `while (index--)`.\n\t\tfor index--; index >= 0; index-- {\n\t\t\tif mediaStack[index].image {\n\t\t\t\ttags = false\n\t\t\t\tbreak\n\t\t\t}\n\t\t}\n\n\t\t// The original reads context.destination here, which throws for a definition that is not there.\n\t\tcontext := definitionOf(value)\n',
    '\t\tcontext := definitionOf(value)\n\t\ttags = true\n\n\t\t// `while (index--)`.\n\t\tfor index--; index >= 0; index-- {\n\t\t\tif mediaStack[index].image {\n\t\t\t\ttags = false\n\t\t\t\tbreak\n\t\t\t}\n\t\t}\n\n'],
  ["media: an image's protocols are a link's", C, 'sanitize(stringOf(context.Destination), protocolSource)', 'sanitize(stringOf(context.Destination), protocolHref)'],
  ["media: a link's protocols are an image's", C, 'sanitize(stringOf(context.Destination), protocolHref)', 'sanitize(stringOf(context.Destination), protocolSource)'],
  ['media: an empty title shown', C, 'if context.Title != nil && *context.Title != "" {', 'if context.Title != nil {'],
  ['media: no alt', C, 'raw(stringOf(m.label))\n\t\t\ttag(`"`)', 'tag(`"`)'],
  ['media: no link text', C, 'raw(stringOf(m.label))\n\t\t\ttag("</a>")', 'tag("</a>")'],
  ['media: not popped', C, '\t\tmediaStack = mediaStack[:len(mediaStack)-1]\n\t}\n\n\tonenterdefinition', '\t}\n\n\tonenterdefinition'],
  ['definitionOf: another value throws', C, 'return &Definition{}\n}', 'panic(js.ReadError(value, "destination"))\n}'],
  ['definitionOf: null read as undefined', C, 'if jsvalue.IsNullish(value) {\n\t\tpanic(js.ReadError(value, "destination"))', 'if jsvalue.IsNullish(value) {\n\t\tpanic(js.ReadError(jsvalue.Undefined{}, "destination"))'],

  // Definitions.
  ['definition: no buffer', C, 'onenterdefinition := func() {\n\t\tbuffer()\n', 'onenterdefinition := func() {\n'],
  ['definitionLabelString: the label kept', C, '// Discard label, use the source content instead.\n\t\tresume()', '// Discard label, use the source content instead.'],
  ['definitionDestinationString: encoded', C, 'onenterdefinitiondestinationstring := func() {\n\t\tbuffer()\n\t\tsetData("ignoreEncode", true)', 'onenterdefinitiondestinationstring := func() {\n\t\tbuffer()'],
  ['definitionDestinationString exit: ignoreEncode kept', C, 'top("destination", true).destination = &value\n\t\tsetData("ignoreEncode")\n\t}\n\n\tonexitdefinitiontitlestring', 'top("destination", true).destination = &value\n\t}\n\n\tonexitdefinitiontitlestring'],
  ['definitionTitleString: no title', C, 'top("title", true).title = &value\n\t}\n\n\tonexitdefinition :=', '_ = value\n\t}\n\n\tonexitdefinition :='],
  ['definition: a later one wins', C, 'if !definitions.Has(id) {', 'if true {'],
  ['definition: the label not normalized', C, 'id := micromarkutilnormalizeidentifier.NormalizeIdentifier(*m.labelID)', 'id := *m.labelID'],
  ['definition: no resume', C, 'id := micromarkutilnormalizeidentifier.NormalizeIdentifier(*m.labelID)\n\n\t\tresume()', 'id := micromarkutilnormalizeidentifier.NormalizeIdentifier(*m.labelID)'],
  ['definition: not popped', C, 'definitions.Set(id, &Definition{Destination: m.destination, Title: m.title})\n\t\t}\n\n\t\tmediaStack = mediaStack[:len(mediaStack)-1]', 'definitions.Set(id, &Definition{Destination: m.destination, Title: m.title})\n\t\t}'],
  ['definition: no title', C, 'definitions.Set(id, &Definition{Destination: m.destination, Title: m.title})', 'definitions.Set(id, &Definition{Destination: m.destination})'],

  // Content and headings.
  ['content: no slurpAllLineEndings', C, 'onentercontent := func() {\n\t\tsetData("slurpAllLineEndings", true)', 'onentercontent := func() {'],
  ['atxHeadingSequence: further ones read', C, 'if jsvalue.Truthy(getData("headingRank")) {\n\t\t\treturn\n\t\t}', 'if false {\n\t\t\treturn\n\t\t}'],
  ['atxHeadingSequence: bytes counted', C, 'float64(jsvalue.Len16(self.SliceSerialize(token, false)))', 'float64(len(self.SliceSerialize(token, false)))'],
  ['atxHeadingSequence: no lineEndingIfNeeded', C, 'setData("headingRank", float64(jsvalue.Len16(self.SliceSerialize(token, false))))\n\t\tlineEndingIfNeeded()', 'setData("headingRank", float64(jsvalue.Len16(self.SliceSerialize(token, false))))'],
  ['setextHeading: no buffer', C, 'onentersetextheading := func() {\n\t\tbuffer()', 'onentersetextheading := func() {'],
  ['setextHeading: slurpAllLineEndings kept', C, 'onentersetextheading := func() {\n\t\tbuffer()\n\t\tsetData("slurpAllLineEndings")', 'onentersetextheading := func() {\n\t\tbuffer()'],
  ['setextHeadingText: no slurpAllLineEndings', C, 'onexitsetextheadingtext := func() {\n\t\tsetData("slurpAllLineEndings", true)', 'onexitsetextheadingtext := func() {'],
  ['atxHeading exit: the rank kept', C, 'tag("</h" + headingRank() + ">")\n\t\tsetData("headingRank")\n\t}\n\n\tonexitsetextheadinglinesequence', 'tag("</h" + headingRank() + ">")\n\t}\n\n\tonexitsetextheadinglinesequence'],
  ['setextHeadingLineSequence: rank 3', C, 'rank := 2.0', 'rank := 3.0'],
  ['setextHeadingLineSequence: - is =', C, 'firstCodeUnit(self.SliceSerialize(token, false)) == symbol.Codes.EqualsTo', 'firstCodeUnit(self.SliceSerialize(token, false)) == symbol.Codes.Dash'],
  ['setextHeadingLineSequence: the first unit is the last', C, 'firstCodeUnit(self.SliceSerialize(token, false)) == symbol.Codes.EqualsTo', 'lastCodeUnit(self.SliceSerialize(token, false)) == symbol.Codes.EqualsTo'],
  ['setextHeadingLineSequence: an empty sequence starts with =', C, 'func firstCodeUnit(s string) Code {\n\tif s == "" {\n\t\treturn micromarkutiltypes.Num(math.NaN())', 'func firstCodeUnit(s string) Code {\n\tif s == "" {\n\t\treturn symbol.Codes.EqualsTo'],
  ['setextHeadingLineSequence: a first character past U+FFFF cut to 16 bits', C, '\t\tr, _ = utf16.EncodeRune(r)', '\t\tr &= 0xFFFF'],
  ['lineEndingIfNeeded: a last character past U+FFFF cut to 16 bits', C, '\t\t_, r = utf16.EncodeRune(r)', '\t\tr &= 0xFFFF'],
  ['lineEndingIfNeeded: the last unit cut to 8 bits', C, '\tr, _ := utf8.DecodeLastRuneInString(s)\n', '\tr, _ := utf8.DecodeLastRuneInString(s)\n\tr &= 0xFF\n'],
  // The media's fields set with no media on the stack, and what a compiler used again then has (the misuse
  // mediaFieldsWithoutMedia).
  ['label: the media read, not set', C, 'top("label", true).label = &value', 'top("label", false).label = &value'],
  ['label: the media looked at before the buffer is resumed', C, '\t\tvalue := resume()\n\t\ttop("label", true).label = &value', '\t\ttop("label", true)\n\t\tvalue := resume()\n\t\ttop("label", true).label = &value'],
  ['referenceString: the media read, not set', C, 'top("referenceId", true).referenceID = &value', 'top("referenceId", false).referenceID = &value'],
  ['resource: the media read, not set', C, 'top("destination", true).destination = &empty', 'top("destination", false).destination = &empty'],
  ['resourceDestinationString: the media read, not set', C, 'top("destination", true).destination = &value\n\t\tsetData("ignoreEncode")\n\t}\n\n\tonexitresourcetitlestring', 'top("destination", false).destination = &value\n\t\tsetData("ignoreEncode")\n\t}\n\n\tonexitresourcetitlestring'],
  ['resourceTitleString: the media read, not set', C, 'top("title", true).title = &value\n\t}\n\n\tonexitmedia', 'top("title", false).title = &value\n\t}\n\n\tonexitmedia'],
  ['definitionLabelString: the media read, not set', C, 'top("labelId", true).labelID = &value\n\t}\n\n\tonenterdefinitiondestinationstring', 'top("labelId", false).labelID = &value\n\t}\n\n\tonenterdefinitiondestinationstring'],
  ['definitionDestinationString: the media read, not set', C, 'top("destination", true).destination = &value\n\t\tsetData("ignoreEncode")\n\t}\n\n\tonexitdefinitiontitlestring', 'top("destination", false).destination = &value\n\t\tsetData("ignoreEncode")\n\t}\n\n\tonexitdefinitiontitlestring'],
  ['definitionTitleString: the media read, not set', C, 'top("title", true).title = &value\n\t}\n\n\tonexitdefinition :=', 'top("title", false).title = &value\n\t}\n\n\tonexitdefinition :='],
  ['lengthAboveZero: an empty array has a length above zero', C, 'return len(jsvalue.Items(value)) > 0', 'return len(jsvalue.Items(value)) >= 0'],
  ['lengthAboveZero: a BigInt of zero is above zero', C, 'return x.Sign() > 0', 'return x.Sign() >= 0'],
  ['setextHeading exit: no lineEndingIfNeeded', C, 'value := resume()\n\t\tlineEndingIfNeeded()\n\t\ttag("<h"', 'value := resume()\n\t\ttag("<h"'],
  ['setextHeading exit: slurpAllLineEndings kept', C, 'raw(value)\n\t\ttag("</h" + headingRank() + ">")\n\t\tsetData("slurpAllLineEndings")', 'raw(value)\n\t\ttag("</h" + headingRank() + ">")'],
  ['setextHeading exit: the rank kept', C, 'setData("slurpAllLineEndings")\n\t\tsetData("headingRank")\n\t}', 'setData("slurpAllLineEndings")\n\t}'],

  // Data, line endings and the rest.
  ['data: not encoded', C, 'onexitdata := func(self *CompileContext, token *Token) {\n\t\traw(encode(self.SliceSerialize(token, false)))', 'onexitdata := func(self *CompileContext, token *Token) {\n\t\traw(self.SliceSerialize(token, false))'],
  ['lineEnding: slurpAllLineEndings not read', C, 'if jsvalue.Truthy(getData("slurpAllLineEndings")) {\n\t\t\treturn\n\t\t}\n\n\t\tif jsvalue.Truthy(getData("slurpOneLineEnding"))', 'if jsvalue.Truthy(getData("slurpOneLineEnding"))'],
  ['lineEnding: slurpOneLineEnding kept', C, 'setData("slurpOneLineEnding")\n\t\t\treturn', 'return'],
  ['lineEnding: slurpOneLineEnding not read', C, 'if jsvalue.Truthy(getData("slurpOneLineEnding")) {\n\t\t\tsetData("slurpOneLineEnding")\n\t\t\treturn\n\t\t}', ''],
  ['lineEnding: kept in code text', C, 'raw(" ")', 'raw("\\n")'],
  ['lineEnding: not encoded', C, 'raw(" ")\n\t\t\treturn\n\t\t}\n\n\t\traw(encode(self.SliceSerialize(token, false)))', 'raw(" ")\n\t\t\treturn\n\t\t}\n\n\t\traw(self.SliceSerialize(token, false))'],
  ['hardBreak: another tag', C, 'tag("<br />")', 'tag("<br>")'],
  ['html: always raw', C, 'if settings.AllowDangerousHtml {\n\t\t\tsetData("ignoreEncode", true)', 'if true {\n\t\t\tsetData("ignoreEncode", true)'],
  ['htmlFlow: no lineEndingIfNeeded', C, 'onenterhtmlflow := func() {\n\t\tlineEndingIfNeeded()', 'onenterhtmlflow := func() {'],
  ['html exit: ignoreEncode kept', C, 'onexithtml := func() {\n\t\tsetData("ignoreEncode")', 'onexithtml := func() {'],
  ['codeText: inCodeText not set', C, 'setData("inCodeText", true)', 'setData("inCodeText", false)'],
  ['codeText exit: inCodeText kept', C, 'onexitcodetext := func() {\n\t\tsetData("inCodeText")', 'onexitcodetext := func() {'],
  ['thematicBreak: no lineEndingIfNeeded', C, 'onexitthematicbreak := func() {\n\t\tlineEndingIfNeeded()', 'onexitthematicbreak := func() {'],
  ['characterReferenceMarker: true for the type', C, 'setData("characterReferenceType", token.Type)', 'setData("characterReferenceType", true)'],
  ['characterReferenceValue: decimal read as hexadecimal', C, 'base = symbol.Constants.NumericBaseDecimal', 'base = symbol.Constants.NumericBaseHexadecimal'],
  ['characterReferenceValue: the type kept', C, 'push(piece{isFalse: true})\n\t\t}\n\t\tsetData("characterReferenceType")', 'push(piece{isFalse: true})\n\t\t}'],
  ['characterReferenceValue: false encoded without error', C, 'if !jsvalue.Truthy(getData("ignoreEncode")) {\n\t\t\t\tpanic(js.NotAFunction("value.replace"))\n\t\t\t}', ''],
  ['characterReferenceValue: false keeps lastWasTag', C, 'setData("lastWasTag")\n\t\t\tpush(piece{isFalse: true})', 'push(piece{isFalse: true})'],
  ['characterReferenceValue: false is an empty value', C, 'push(piece{isFalse: true})', 'push(piece{})'],
  ['join: false is ""', C, 'b.WriteString("false")', 'b.WriteString("")'],
  ['autolinkProtocol: not sanitized', C, 'tag(`<a href="` + sanitize(uri, protocolHref) + `">`)', 'tag(`<a href="` + uri + `">`)'],
  ['autolinkProtocol: not encoded', C, 'raw(encode(uri))\n\t\ttag("</a>")\n\t}\n\n\tonexitautolinkemail', 'raw(uri)\n\t\ttag("</a>")\n\t}\n\n\tonexitautolinkemail'],
  ['autolinkEmail: no mailto', C, 'SanitizeUri("mailto:"+uri, nil)', 'SanitizeUri(uri, nil)'],
  ["autolinkEmail: an image's protocols", C, 'SanitizeUri("mailto:"+uri, nil)', 'SanitizeUri("mailto:"+uri, protocolSource)'],

  // Lists' looseness.
  ['prepareList: containers not balanced', C, 'if event.Kind == "enter" && containerBalance == 0 {', 'if event.Kind == "enter" {'],
  ['prepareList: atMarker not set', C, 'if event.Kind == "exit" {\n\t\t\t\t\t\tatMarker = true', 'if false {\n\t\t\t\t\t\tatMarker = true'],
  ['prepareList: a container keeps atMarker', C, 'if event.Token.Container {\n\t\t\t\tatMarker = false\n', 'if event.Token.Container {\n'],
  ['prepareList: a line prefix resets atMarker', C, 'case symbol.Types.LinePrefix:\n\t\t\t\t\t// Ignore\n', 'case symbol.Types.LinePrefix:\n\t\t\t\t\tatMarker = false\n'],
  ['prepareList: another event keeps atMarker', C, 'default:\n\t\t\t\t\tatMarker = false', 'default:'],
  ['prepareList: a blank line after the marker loose', C, 'if atMarker {\n\t\t\t\t\t\t\tatMarker = false', 'if atMarker && false {\n\t\t\t\t\t\t\tatMarker = false'],
  ['prepareList: looseness not stored', C, 'slice[0].Token.Loose = loose', 'slice[0].Token.Loose = loose && false'],
  ['prepareList: the open read', C, 'index := 0 // Skip open.', 'index := -1 // Skip open.'],
  ['prepareList: an empty list', C, 'if length == 0 {\n\t\t\tpanic(js.ReadError(jsvalue.Undefined{}, "1"))\n\t\t}', 'if length == 0 {\n\t\t\treturn\n\t\t}'],

  // The compile function.
  ['compile: the last line ending style', C, 'if lineEndingStyle == "" &&\n', 'if true &&\n'],
  ['compile: blank lines not read for the style', C, '(events[index].Token.Type == symbol.Types.LineEnding ||\n\t\t\t\t\tevents[index].Token.Type == symbol.Types.LineEndingBlank)', '(events[index].Token.Type == symbol.Types.LineEnding)'],
  ['compile: the outermost list read', C, 'from = listStack[n-1]', 'from = listStack[0]'],
  ['compile: unordered lists not prepared', C, 'if events[index].Token.Type == symbol.Types.ListOrdered ||\n\t\t\t\tevents[index].Token.Type == symbol.Types.ListUnordered {', 'if events[index].Token.Type == symbol.Types.ListOrdered {'],
  ['compile: definitions not moved', C, 'if events[index].Token.Type == symbol.Types.Definition {', 'if false {'],
  ['compile: no document start', C, 'if documentHandle := enterHandles.Get("null"); jsvalue.Truthy(documentHandle) {', 'if documentHandle := enterHandles.Get("null"); jsvalue.Truthy(documentHandle) && false {'],
  ['compile: no document end', C, 'if documentHandle := exitHandles.Get("null"); jsvalue.Truthy(documentHandle) {', 'if documentHandle := exitHandles.Get("null"); jsvalue.Truthy(documentHandle) && false {'],
  ["compile: the event's sliceSerialize not given", C, 'self.SliceSerialize = serialize', '_ = serialize'],
  ['compile: token handlers share the context', C, 'self := *context\n', 'self := context\n', 'callHandle(h, &self, result[index].Token)', 'callHandle(h, self, result[index].Token)'],
  ['compile: a document handle gets a copy', C, 'callDocumentHandle(documentHandle, documentContext(), "handlers.enter.null.call")', 'contextCopy := *documentContext()\n\t\t\tcallDocumentHandle(documentHandle, &contextCopy, "handlers.enter.null.call")'],
  ["compile: the event's sliceSerialize in place of the context's own", C, 'case js.Same(own, noSliceSerialize):\n', 'default:\n'],
  ["compile: an undefined sliceSerialize of the context is not the handlers'", C, 'case own == nil || js.Same(own, undefinedSliceSerialize):\n\t\t\t\t\tself.SliceSerialize = noSliceSerialize\n', 'case false:\n'],
  ['compile: a document handle gets a nil sliceSerialize', C, 'if context.SliceSerialize == nil {\n\t\t\t\tcontext.SliceSerialize = undefinedSliceSerialize\n\t\t\t}\n', ''],
  ['compile: the last buffer returned', C, 'return join(buffers[0])', 'return join(buffers[len(buffers)-1])'],
  ['compile: a hole skipped', C, 'if events[index] == nil {\n\t\t\t\tpanic(js.ReadError(jsvalue.Undefined{}, "1"))\n\t\t\t}', 'if events[index] == nil {\n\t\t\t\tcontinue\n\t\t\t}'],
  ['compile: a line ending without sliceSerialize skipped', C, 'if serialize == nil {\n\t\t\t\t\tpanic(js.NotAFunction("events[index][2].sliceSerialize"))\n\t\t\t\t}\n\t\t\t\tlineEndingStyle = serialize(events[index].Token, false)', 'if serialize != nil {\n\t\t\t\t\tlineEndingStyle = serialize(events[index].Token, false)\n\t\t\t\t}'],
  ['compile: an unknown kind skipped', C, 'if !ok {\n\t\t\t\t// The handles of a kind', 'if !ok {\n\t\t\t\tcontinue\n\t\t\t\t// The handles of a kind'],
  ['eventContext: no context has no sliceSerialize', C, 'if event.Context == nil {\n\t\tpanic(js.ReadError(jsvalue.Undefined{}, "sliceSerialize"))\n\t}\n\treturn event.Context', 'if event.Context == nil {\n\t\treturn micromarkutiltypes.NewTokenizeContext()\n\t}\n\treturn event.Context'],
  ['callHandle: another message', C, 'panic(js.NotAFunction("handle.call"))', 'panic(js.NotAFunction("handle"))'],
  ['callDocumentHandle: another message', C, 'panic(js.NotAFunction(expr))', 'panic(js.NotAFunction("handle.call"))'],
  ['callDocumentHandle: a Handle gets a token', C, 'case micromarkutiltypes.Handle:\n\t\th(self, nil)', 'case micromarkutiltypes.Handle:\n\t\th(self, &Token{Type: "null"})'],
  ['callDocumentHandle: an unnamed token handler gets a token', C, 'case func(*CompileContext, *Token):\n\t\th(self, nil)', 'case func(*CompileContext, *Token):\n\t\th(self, &Token{Type: "null"})'],

  // micromark.go
  ['micromark: bytes as UTF-8 whatever the encoding', MM, 'return micromark(value, encoding, options)', 'return micromark(value, "", options)'],
  ['micromark: no compile options', MM, 'compileOptions = &options.CompileOptions', '_ = 0'],
  ['micromark: no parse options', MM, 'parseOptions = &options.ParseOptions', '_ = 0'],
];

const EQUIVALENT = [
  ['flowCode: undefined count not checked first', C, 'if !jsvalue.IsUndefined(count) &&\n\t\t\tlessThanTwo(count) &&', 'if lessThanTwo(count) &&'],
  ['flowCode: undefined count not checked after', C, 'if !jsvalue.IsUndefined(count) && lessThanTwo(count) {', 'if lessThanTwo(count) {'],
  ['compile: own property not checked', C, 'if handles.Has(kind) && jsvalue.Truthy(h) {', 'if jsvalue.Truthy(h) {'],
  ['listItemValue: the start not encoded', C, 'tag(` start="` + encode(jsnum.String(value)) + `"`)', 'tag(` start="` + jsnum.String(value) + `"`)'],
  ['media: no empty tag without a title', C, 'tag(` title="` + *context.Title + `"`)\n\t\t} else {\n\t\t\ttag("")\n\t\t}', 'tag(` title="` + *context.Title + `"`)\n\t\t}'],
  ['plusOne: bytes added as they are', C, 'func plusOne(value any) any {\n\tvalue = typedArray(value)\n', 'func plusOne(value any) any {\n'],
  ['lessThanTwo: bytes compared as they are', C, 'func lessThanTwo(count any) bool {\n\tcount = typedArray(count)\n', 'func lessThanTwo(count any) bool {\n'],
  ['aboveZero: bytes compared as they are', C, 'func aboveZero(value any) bool {\n\tvalue = typedArray(value)\n', 'func aboveZero(value any) bool {\n'],
  ['headingRank: bytes joined as they are', C, 'return jsvalue.ToString(typedArray(getData("headingRank")))', 'return jsvalue.ToString(getData("headingRank"))'],
];

// test runs the compile tests of pkgs/micromark under the default build and, when they pass, under the development
// one: the verdict is "caught" when either fails, "BUILD ERROR" when either does not build, and "survived" otherwise.
function test() {
  for (const tags of [[], ['-tags', 'npmgo_development']]) {
    const r = spawnSync('go', ['test', ...tags, './pkgs/micromark/', '-run', 'TestParityCompile', '-count=1', '-timeout=120s'],
      { cwd: root, encoding: 'utf8' });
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
