// Copyright (c) Titus Wormer <tituswormer@gmail.com>. MIT License (see LICENSE).
// Translated to Go by the npmgo contributors from micromark 4.0.2 (dev/lib/compile.js, whose compiled form is
// lib/compile.js).

package micromark

import (
	"math"
	"math/big"
	"strings"
	"unicode/utf16"
	"unicode/utf8"

	"github.com/gav4you/npmgo/internal/js"
	"github.com/gav4you/npmgo/internal/jsnum"
	"github.com/gav4you/npmgo/internal/jsvalue"
	decodenamed "github.com/gav4you/npmgo/pkgs/decode-named-character-reference"
	"github.com/gav4you/npmgo/pkgs/devlop"
	micromarkutilchunked "github.com/gav4you/npmgo/pkgs/micromark-util-chunked"
	micromarkutilcombineextensions "github.com/gav4you/npmgo/pkgs/micromark-util-combine-extensions"
	micromarkutildecodenumericcharacterreference "github.com/gav4you/npmgo/pkgs/micromark-util-decode-numeric-character-reference"
	micromarkutilencode "github.com/gav4you/npmgo/pkgs/micromark-util-encode"
	micromarkutilnormalizeidentifier "github.com/gav4you/npmgo/pkgs/micromark-util-normalize-identifier"
	micromarkutilsanitizeuri "github.com/gav4you/npmgo/pkgs/micromark-util-sanitize-uri"
	symbol "github.com/gav4you/npmgo/pkgs/micromark-util-symbol"
	micromarkutiltypes "github.com/gav4you/npmgo/pkgs/micromark-util-types"
)

// While micromark is a lexer/tokenizer, the common case of going from markdown to html is currently built in as this
// module, even though the parts can be used separately to build ASTs, CSTs, or many other output formats.
//
// Having an HTML compiler built in is useful because it allows us to check for compliancy to CommonMark, the de facto
// norm of markdown, specified in roughly 600 input/output cases.
//
// This module has an interface that accepts lists of events instead of the whole at once, however, because markdown
// can’t be truly streaming, we buffer events before processing and outputting the final result.

// protocolHref and protocolSource are the original's allowlists of safe protocols for full URLs in respectively the
// `href` (on `<a>`) and `src` (on `<img>`) attributes (/^(https?|ircs?|mailto|xmpp)$/i and /^https?$/i). They are
// based on what is allowed on GitHub,
// <https://github.com/syntax-tree/hast-util-sanitize/blob/9275b21/lib/github.json#L31>.
func protocolHref(protocol string) bool {
	switch asciiLowerCase(protocol) {
	case "http", "https", "irc", "ircs", "mailto", "xmpp":
		return true
	}
	return false
}

func protocolSource(protocol string) bool {
	switch asciiLowerCase(protocol) {
	case "http", "https":
		return true
	}
	return false
}

// asciiLowerCase lower-cases the ASCII letters of s and nothing else, as a regular expression with the i flag and
// without the u flag compares an ASCII letter: no other character matches one.
func asciiLowerCase(s string) string {
	b := []byte(s)
	for i, c := range b {
		if 'A' <= c && c <= 'Z' {
			b[i] = c + ('a' - 'A')
		}
	}
	return string(b)
}

// media is the original's Media: what a link, an image or a definition has collected (nil for undefined).
type media struct {
	image       bool
	labelID     *string
	label       *string
	referenceID *string
	destination *string
	title       *string
}

// stringOf is a string value that may be undefined, where the original passes it on: "" for undefined, as it ends up
// in joined output or in sanitizeUri's `url || ""`.
func stringOf(s *string) string {
	if s == nil {
		return ""
	}
	return *s
}

// typedArray is value, or, of bytes ([]byte, as MicromarkBytes takes them), the Uint8Array they are: the model's
// conversions then read it as JavaScript reads a typed array (its string is its numbers joined with commas).
func typedArray(value any) any {
	if b, ok := value.([]byte); ok {
		return jsvalue.NewTypedArray(jsvalue.Uint8Array, jsvalue.NewArrayBuffer(b), 0)
	}
	return value
}

// plusOne is JavaScript's `value + 1`: a string, or an object or an array (whose primitive value is its string), is
// joined with "1"; a BigInt throws the TypeError; and anything else is added as a number.
func plusOne(value any) any {
	value = typedArray(value)
	switch x := value.(type) {
	case string:
		return x + "1"
	case *big.Int:
		if x != nil {
			panic(js.TypeError("Cannot mix BigInt and other types, use explicit conversions"))
		}
	}
	if jsvalue.TypeOf(value) == "object" && !jsvalue.IsNull(value) {
		return jsvalue.ToString(value) + "1"
	}
	return jsvalue.ToNumber(value) + 1
}

// Compile makes an HTML compiler (the original's compile): a function that compiles events, as Postprocess gives them,
// to HTML. options can be nil.
//
// The compiler keeps its state from call to call, as the original's does: the definitions, the stack of containers,
// the line ending style, and its output, which each call returns whole (a second call returns the first's output with
// its own after it).
//
// A handler of an HTML extension is a micromarkutiltypes.Handle, a DocumentHandle (under null), or the same func
// unnamed. Each kind is called as the original calls a function, wherever it is: a DocumentHandle under a token's type
// without the token, a Handle under null with a nil token. A value of another kind panics with the original's
// TypeError ("handle.call is not a function", or for a document handle "handlers.enter.null.call is not a function"
// and its exit's).
//
// Handlers of HTML extensions get a CompileContext (see micromark-util-types), whose data (GetData and SetData) holds
// the default handlers' state: the keys of index.d.ts's CompileData, with "definitions" an *Object of *Definition
// values keyed by normalized identifier (in JavaScript's key order, as the original's object has them) and
// "tightStack" a *[]bool, which the compiler itself reads (an extension that sets another value there changes what
// it reads, as in the original). Where the compiler reads a number, a string or a length there, a value is what the
// model of JavaScript's values makes of it (jsvalue): bytes ([]byte) are a Uint8Array, as MicromarkBytes takes them.
//
// Events made by hand are read as the original reads its arrays: a nil event, token or context is undefined, which
// throws the TypeError where the original reads it; a context without SliceSerialize has none (calling it throws);
// and the handlers of a Kind other than "enter" and "exit" (or another record an extension adds) are undefined. The
// original's record of handlers also has the properties of Object.prototype, such as "constructor", which a Kind of
// that name reads there (see the limits in PROGRESS.md).
func Compile(options *CompileOptions) micromarkutiltypes.Compile {
	settings := options
	if settings == nil {
		settings = &CompileOptions{}
	}

	// Tags is needed because according to markdown, links and emphasis and whatnot can exist in images, however, as
	// HTML doesn’t allow content in images, the tags are ignored in the `alt` attribute, but the content remains.
	tags := true

	// An object to track identifiers to media (URLs and titles) defined with definitions.
	definitions := micromarkutiltypes.NewObject()

	// A lot of the handlers need to capture some of the output data, modify it somehow, and then deal with it. We do
	// that by tracking a stack of buffers, that can be opened (with `buffer`) and closed (with `resume`) to access
	// them.
	buffers := [][]piece{{}}

	// As we can have links in images and the other way around, where the deepest ones are closed first, we need to
	// track which one we’re in.
	mediaStack := []*media{}

	// Same as `mediaStack` for tightness, which is specific to lists. We need to track if we’re currently in a tight
	// or loose container.
	tightStack := &[]bool{}

	// Handlers do often need to keep track of some state. That state is provided here as a key-value store.
	data := map[string]any{
		"definitions": definitions,
		"tightStack":  tightStack,
	}

	// Generally, micromark copies line endings ('\r', '\n', '\r\n') in the markdown document over to the compiled
	// HTML. In some cases, such as `> a`, CommonMark requires that extra line endings are added:
	// `<blockquote>\n<p>a</p>\n</blockquote>`. This variable hold the default line ending when given (or undefined),
	// and in the latter case will be updated to the first found line ending if there is one.
	lineEndingStyle := settings.DefaultLineEnding

	// setData sets key to value, or to undefined when no value is given.
	setData := func(key string, value ...any) {
		var v any = jsvalue.Undefined{}
		if len(value) > 0 {
			v = value[0]
		}
		data[key] = v
	}

	// getData gets the value at key, undefined when there is none.
	getData := func(key string) any {
		if v, ok := data[key]; ok {
			return v
		}
		return jsvalue.Undefined{}
	}

	buffer := func() {
		buffers = append(buffers, []piece{})
	}

	resume := func() string {
		n := len(buffers)
		if n == 0 {
			if devlop.Development {
				devlop.Ok(false, "Cannot resume w/o buffer")
			}
			panic(js.ReadError(jsvalue.Undefined{}, "join"))
		}
		buf := buffers[n-1]
		buffers = buffers[:n-1]
		return join(buf)
	}

	// push is `buffers[buffers.length - 1].push(value)`.
	push := func(value piece) {
		n := len(buffers)
		if n == 0 {
			panic(js.ReadError(jsvalue.Undefined{}, "push"))
		}
		buffers[n-1] = append(buffers[n-1], value)
	}

	tag := func(value string) {
		if !tags {
			return
		}
		setData("lastWasTag", true)
		push(piece{text: value})
	}

	raw := func(value string) {
		setData("lastWasTag")
		push(piece{text: value})
	}

	// lineEnding outputs an extra line ending.
	lineEnding := func() {
		if lineEndingStyle != "" {
			raw(lineEndingStyle)
		} else {
			raw("\n")
		}
	}

	lineEndingIfNeeded := func() {
		n := len(buffers)
		if n == 0 {
			panic(js.ReadError(jsvalue.Undefined{}, "length"))
		}
		buffer := buffers[n-1]
		// The last code unit of the last value, or eof when there is none (or it is empty, or false, which has no
		// text).
		previous := symbol.Codes.Eof
		if len(buffer) > 0 && buffer[len(buffer)-1].text != "" {
			previous = lastCodeUnit(buffer[len(buffer)-1].text)
		}

		if previous == symbol.Codes.Lf || previous == symbol.Codes.Cr || previous == symbol.Codes.Eof {
			return
		}

		lineEnding()
	}

	encode := func(value string) string {
		if jsvalue.Truthy(getData("ignoreEncode")) {
			return value
		}
		return micromarkutilencode.Encode(value)
	}

	sanitize := func(url string, protocol func(string) bool) string {
		if settings.AllowDangerousProtocol {
			protocol = nil
		}
		return micromarkutilsanitizeuri.SanitizeUri(url, protocol)
	}

	//
	// Handlers.
	//

	onresumedrop := func() {
		resume()
	}

	var onexitlistitem func()

	onenterlistordered := func(token *Token) {
		*tightStack = append(*tightStack, !token.Loose)
		lineEndingIfNeeded()
		tag("<ol")
		setData("expectFirstItem", true)
	}

	onenterlistunordered := func(token *Token) {
		*tightStack = append(*tightStack, !token.Loose)
		lineEndingIfNeeded()
		tag("<ul")
		setData("expectFirstItem", true)
	}

	onenterlistitemvalue := func(self *CompileContext, token *Token) {
		if jsvalue.Truthy(getData("expectFirstItem")) {
			value := jsnum.ParseIntRadix(self.SliceSerialize(token, false),
				int(jsnum.ToInt32(symbol.Constants.NumericBaseDecimal)))

			if value != 1 {
				tag(` start="` + encode(jsnum.String(value)) + `"`)
			}
		}
	}

	onenterlistitemmarker := func() {
		if jsvalue.Truthy(getData("expectFirstItem")) {
			tag(">")
		} else {
			onexitlistitem()
		}

		lineEndingIfNeeded()
		tag("<li>")
		setData("expectFirstItem")
		// “Hack” to prevent a line ending from showing up if the item is empty.
		setData("lastWasTag")
	}

	popTight := func() {
		if n := len(*tightStack); n > 0 {
			*tightStack = (*tightStack)[:n-1]
		}
	}

	onexitlistordered := func() {
		onexitlistitem()
		popTight()
		lineEnding()
		tag("</ol>")
	}

	onexitlistunordered := func() {
		onexitlistitem()
		popTight()
		lineEnding()
		tag("</ul>")
	}

	onexitlistitem = func() {
		if jsvalue.Truthy(getData("lastWasTag")) && !jsvalue.Truthy(getData("slurpAllLineEndings")) {
			lineEndingIfNeeded()
		}

		tag("</li>")
		setData("slurpAllLineEndings")
	}

	onenterblockquote := func() {
		*tightStack = append(*tightStack, false)
		lineEndingIfNeeded()
		tag("<blockquote>")
	}

	onexitblockquote := func() {
		popTight()
		lineEndingIfNeeded()
		tag("</blockquote>")
		setData("slurpAllLineEndings")
	}

	// tight is `tightStack[tightStack.length - 1]`: false (undefined) when the stack is empty.
	tight := func() bool {
		n := len(*tightStack)
		return n > 0 && (*tightStack)[n-1]
	}

	onenterparagraph := func() {
		if !tight() {
			lineEndingIfNeeded()
			tag("<p>")
		}

		setData("slurpAllLineEndings")
	}

	onexitparagraph := func() {
		if tight() {
			setData("slurpAllLineEndings", true)
		} else {
			tag("</p>")
		}
	}

	onentercodefenced := func() {
		lineEndingIfNeeded()
		tag("<pre><code")
		setData("fencesCount", 0.0)
	}

	onexitcodefencedfenceinfo := func() {
		value := resume()
		tag(` class="language-` + value + `"`)
	}

	onexitcodefencedfence := func() {
		count := getData("fencesCount")
		if !jsvalue.Truthy(count) {
			count = 0.0
		}

		if !jsvalue.Truthy(count) {
			tag(">")
			setData("slurpOneLineEnding", true)
		}

		setData("fencesCount", plusOne(count))
	}

	onentercodeindented := func() {
		lineEndingIfNeeded()
		tag("<pre><code>")
	}

	onexitflowcode := func() {
		count := getData("fencesCount")

		// One special case is if we are inside a container, and the fenced code was not closed (meaning it runs to
		// the end). In that case, the following line ending, is considered *outside* the fenced code and block quote
		// by micromark, but CM wants to treat that ending as part of the code.
		if !jsvalue.IsUndefined(count) &&
			lessThanTwo(count) &&
			lengthAboveZero(data["tightStack"]) &&
			!jsvalue.Truthy(getData("lastWasTag")) {
			lineEnding()
		}

		// But in most cases, it’s simpler: when we’ve seen some data, emit an extra line ending when needed.
		if jsvalue.Truthy(getData("flowCodeSeenData")) {
			lineEndingIfNeeded()
		}

		tag("</code></pre>")
		if !jsvalue.IsUndefined(count) && lessThanTwo(count) {
			lineEndingIfNeeded()
		}
		setData("flowCodeSeenData")
		setData("fencesCount")
		setData("slurpOneLineEnding")
	}

	onenterimage := func() {
		mediaStack = append(mediaStack, &media{image: true})
		tags = false // Disallow tags.
	}

	onenterlink := func() {
		mediaStack = append(mediaStack, &media{})
	}

	// top is `mediaStack[mediaStack.length - 1]`, whose property the handler reads (or sets): of an empty stack, the
	// TypeError.
	top := func(property string, setting bool) *media {
		n := len(mediaStack)
		if n == 0 {
			if setting {
				panic(js.SetError(jsvalue.Undefined{}, property))
			}
			panic(js.ReadError(jsvalue.Undefined{}, property))
		}
		return mediaStack[n-1]
	}

	onexitlabeltext := func(self *CompileContext, token *Token) {
		value := self.SliceSerialize(token, false)
		top("labelId", true).labelID = &value
	}

	onexitlabel := func() {
		value := resume()
		top("label", true).label = &value
	}

	onexitreferencestring := func(self *CompileContext, token *Token) {
		value := self.SliceSerialize(token, false)
		top("referenceId", true).referenceID = &value
	}

	onenterresource := func() {
		buffer() // We can have line endings in the resource, ignore them.
		empty := ""
		top("destination", true).destination = &empty
	}

	onenterresourcedestinationstring := func() {
		buffer()
		// Ignore encoding the result, as we’ll first percent encode the url and encode manually after.
		setData("ignoreEncode", true)
	}

	onexitresourcedestinationstring := func() {
		value := resume()
		top("destination", true).destination = &value
		setData("ignoreEncode")
	}

	onexitresourcetitlestring := func() {
		value := resume()
		top("title", true).title = &value
	}

	onexitmedia := func() {
		index := len(mediaStack) - 1 // Skip current.
		m := top("referenceId", false)
		id := m.referenceID
		if id == nil || *id == "" {
			id = m.labelID
		}
		assert(id != nil, "media should have `referenceId` or `labelId`")
		assert(m.label != nil, "media should have `label`")
		var value any = &Definition{Destination: m.destination, Title: m.title}
		if m.destination == nil {
			if id == nil {
				// normalizeIdentifier(undefined) reads value.replace.
				panic(js.ReadError(jsvalue.Undefined{}, "replace"))
			}
			value = definitions.Get(micromarkutilnormalizeidentifier.NormalizeIdentifier(*id))
		}

		tags = true

		// `while (index--)`.
		for index--; index >= 0; index-- {
			if mediaStack[index].image {
				tags = false
				break
			}
		}

		// The original reads context.destination here, which throws for a definition that is not there.
		context := definitionOf(value)

		if m.image {
			tag(`<img src="` + sanitize(stringOf(context.Destination), protocolSource) + `" alt="`)
			raw(stringOf(m.label))
			tag(`"`)
		} else {
			tag(`<a href="` + sanitize(stringOf(context.Destination), protocolHref) + `"`)
		}

		if context.Title != nil && *context.Title != "" {
			tag(` title="` + *context.Title + `"`)
		} else {
			tag("")
		}

		if m.image {
			tag(" />")
		} else {
			tag(">")
			raw(stringOf(m.label))
			tag("</a>")
		}

		mediaStack = mediaStack[:len(mediaStack)-1]
	}

	onenterdefinition := func() {
		buffer()
		mediaStack = append(mediaStack, &media{})
	}

	onexitdefinitionlabelstring := func(self *CompileContext, token *Token) {
		// Discard label, use the source content instead.
		resume()
		value := self.SliceSerialize(token, false)
		top("labelId", true).labelID = &value
	}

	onenterdefinitiondestinationstring := func() {
		buffer()
		setData("ignoreEncode", true)
	}

	onexitdefinitiondestinationstring := func() {
		value := resume()
		top("destination", true).destination = &value
		setData("ignoreEncode")
	}

	onexitdefinitiontitlestring := func() {
		value := resume()
		top("title", true).title = &value
	}

	onexitdefinition := func() {
		m := top("labelId", false)
		assert(m.labelID != nil, "media should have `labelId`")
		if m.labelID == nil {
			// normalizeIdentifier(undefined) reads value.replace.
			panic(js.ReadError(jsvalue.Undefined{}, "replace"))
		}
		id := micromarkutilnormalizeidentifier.NormalizeIdentifier(*m.labelID)

		resume()

		if !definitions.Has(id) {
			definitions.Set(id, &Definition{Destination: m.destination, Title: m.title})
		}

		mediaStack = mediaStack[:len(mediaStack)-1]
	}

	onentercontent := func() {
		setData("slurpAllLineEndings", true)
	}

	// headingRank is the data's headingRank as a tag's name has it (`'<h' + getData('headingRank') + '>'`).
	headingRank := func() string {
		return jsvalue.ToString(typedArray(getData("headingRank")))
	}

	onexitatxheadingsequence := func(self *CompileContext, token *Token) {
		// Exit for further sequences.
		if jsvalue.Truthy(getData("headingRank")) {
			return
		}
		setData("headingRank", float64(jsvalue.Len16(self.SliceSerialize(token, false))))
		lineEndingIfNeeded()
		tag("<h" + headingRank() + ">")
	}

	onentersetextheading := func() {
		buffer()
		setData("slurpAllLineEndings")
	}

	onexitsetextheadingtext := func() {
		setData("slurpAllLineEndings", true)
	}

	onexitatxheading := func() {
		tag("</h" + headingRank() + ">")
		setData("headingRank")
	}

	onexitsetextheadinglinesequence := func(self *CompileContext, token *Token) {
		rank := 2.0
		if firstCodeUnit(self.SliceSerialize(token, false)) == symbol.Codes.EqualsTo {
			rank = 1
		}
		setData("headingRank", rank)
	}

	onexitsetextheading := func() {
		value := resume()
		lineEndingIfNeeded()
		tag("<h" + headingRank() + ">")
		raw(value)
		tag("</h" + headingRank() + ">")
		setData("slurpAllLineEndings")
		setData("headingRank")
	}

	onexitdata := func(self *CompileContext, token *Token) {
		raw(encode(self.SliceSerialize(token, false)))
	}

	onexitlineending := func(self *CompileContext, token *Token) {
		if jsvalue.Truthy(getData("slurpAllLineEndings")) {
			return
		}

		if jsvalue.Truthy(getData("slurpOneLineEnding")) {
			setData("slurpOneLineEnding")
			return
		}

		if jsvalue.Truthy(getData("inCodeText")) {
			raw(" ")
			return
		}

		raw(encode(self.SliceSerialize(token, false)))
	}

	onexitcodeflowvalue := func(self *CompileContext, token *Token) {
		raw(encode(self.SliceSerialize(token, false)))
		setData("flowCodeSeenData", true)
	}

	onexithardbreak := func() {
		tag("<br />")
	}

	onenterhtml := func() {
		if settings.AllowDangerousHtml {
			setData("ignoreEncode", true)
		}
	}

	onenterhtmlflow := func() {
		lineEndingIfNeeded()
		onenterhtml()
	}

	onexithtml := func() {
		setData("ignoreEncode")
	}

	onenteremphasis := func() {
		tag("<em>")
	}

	onenterstrong := func() {
		tag("<strong>")
	}

	onentercodetext := func() {
		setData("inCodeText", true)
		tag("<code>")
	}

	onexitcodetext := func() {
		setData("inCodeText")
		tag("</code>")
	}

	onexitemphasis := func() {
		tag("</em>")
	}

	onexitstrong := func() {
		tag("</strong>")
	}

	onexitthematicbreak := func() {
		lineEndingIfNeeded()
		tag("<hr />")
	}

	onexitcharacterreferencemarker := func(token *Token) {
		setData("characterReferenceType", token.Type)
	}

	onexitcharacterreferencevalue := func(self *CompileContext, token *Token) {
		value := self.SliceSerialize(token, false)
		var decoded string
		known := true
		if referenceType := getData("characterReferenceType"); jsvalue.Truthy(referenceType) {
			base := symbol.Constants.NumericBaseHexadecimal
			if referenceType == any(symbol.Types.CharacterReferenceMarkerNumeric) {
				base = symbol.Constants.NumericBaseDecimal
			}
			decoded = micromarkutildecodenumericcharacterreference.DecodeNumericCharacterReference(value, base)
		} else {
			// `decodeNamedCharacterReference` can return `false` for invalid named character references, but
			// everything we’ve tokenized is valid.
			decoded, known = decodenamed.DecodeNamedCharacterReference(value)
		}

		if known {
			raw(encode(decoded))
		} else {
			// The value of a numeric reference whose marker an extension's handler left out, taken as a name: encode
			// reads false.replace, or, with encoding off, gives false, which raw pushes.
			if !jsvalue.Truthy(getData("ignoreEncode")) {
				panic(js.NotAFunction("value.replace"))
			}
			setData("lastWasTag")
			push(piece{isFalse: true})
		}
		setData("characterReferenceType")
	}

	onexitautolinkprotocol := func(self *CompileContext, token *Token) {
		uri := self.SliceSerialize(token, false)
		tag(`<a href="` + sanitize(uri, protocolHref) + `">`)
		raw(encode(uri))
		tag("</a>")
	}

	onexitautolinkemail := func(self *CompileContext, token *Token) {
		uri := self.SliceSerialize(token, false)
		tag(`<a href="` + micromarkutilsanitizeuri.SanitizeUri("mailto:"+uri, nil) + `">`)
		raw(encode(uri))
		tag("</a>")
	}

	bufferHandle := handle(buffer)

	defaultHandlers := micromarkutiltypes.NewObject(
		"enter", micromarkutiltypes.NewObject(
			"blockQuote", handle(onenterblockquote),
			"codeFenced", handle(onentercodefenced),
			"codeFencedFenceInfo", bufferHandle,
			"codeFencedFenceMeta", bufferHandle,
			"codeIndented", handle(onentercodeindented),
			"codeText", handle(onentercodetext),
			"content", handle(onentercontent),
			"definition", handle(onenterdefinition),
			"definitionDestinationString", handle(onenterdefinitiondestinationstring),
			"definitionLabelString", bufferHandle,
			"definitionTitleString", bufferHandle,
			"emphasis", handle(onenteremphasis),
			"htmlFlow", handle(onenterhtmlflow),
			"htmlText", handle(onenterhtml),
			"image", handle(onenterimage),
			"label", bufferHandle,
			"link", handle(onenterlink),
			"listItemMarker", handle(onenterlistitemmarker),
			"listItemValue", handle(onenterlistitemvalue),
			"listOrdered", handle(onenterlistordered),
			"listUnordered", handle(onenterlistunordered),
			"paragraph", handle(onenterparagraph),
			"reference", bufferHandle,
			"resource", handle(onenterresource),
			"resourceDestinationString", handle(onenterresourcedestinationstring),
			"resourceTitleString", bufferHandle,
			"setextHeading", handle(onentersetextheading),
			"strong", handle(onenterstrong),
		),
		"exit", micromarkutiltypes.NewObject(
			"atxHeading", handle(onexitatxheading),
			"atxHeadingSequence", handle(onexitatxheadingsequence),
			"autolinkEmail", handle(onexitautolinkemail),
			"autolinkProtocol", handle(onexitautolinkprotocol),
			"blockQuote", handle(onexitblockquote),
			"characterEscapeValue", handle(onexitdata),
			"characterReferenceMarkerHexadecimal", handle(onexitcharacterreferencemarker),
			"characterReferenceMarkerNumeric", handle(onexitcharacterreferencemarker),
			"characterReferenceValue", handle(onexitcharacterreferencevalue),
			"codeFenced", handle(onexitflowcode),
			"codeFencedFence", handle(onexitcodefencedfence),
			"codeFencedFenceInfo", handle(onexitcodefencedfenceinfo),
			"codeFencedFenceMeta", handle(onresumedrop),
			"codeFlowValue", handle(onexitcodeflowvalue),
			"codeIndented", handle(onexitflowcode),
			"codeText", handle(onexitcodetext),
			"codeTextData", handle(onexitdata),
			"data", handle(onexitdata),
			"definition", handle(onexitdefinition),
			"definitionDestinationString", handle(onexitdefinitiondestinationstring),
			"definitionLabelString", handle(onexitdefinitionlabelstring),
			"definitionTitleString", handle(onexitdefinitiontitlestring),
			"emphasis", handle(onexitemphasis),
			"hardBreakEscape", handle(onexithardbreak),
			"hardBreakTrailing", handle(onexithardbreak),
			"htmlFlow", handle(onexithtml),
			"htmlFlowData", handle(onexitdata),
			"htmlText", handle(onexithtml),
			"htmlTextData", handle(onexitdata),
			"image", handle(onexitmedia),
			"label", handle(onexitlabel),
			"labelText", handle(onexitlabeltext),
			"lineEnding", handle(onexitlineending),
			"link", handle(onexitmedia),
			"listOrdered", handle(onexitlistordered),
			"listUnordered", handle(onexitlistunordered),
			"paragraph", handle(onexitparagraph),
			"reference", handle(onresumedrop),
			"referenceString", handle(onexitreferencestring),
			"resource", handle(onresumedrop),
			"resourceDestinationString", handle(onexitresourcedestinationstring),
			"resourceTitleString", handle(onexitresourcetitlestring),
			"setextHeading", handle(onexitsetextheading),
			"setextHeadingLineSequence", handle(onexitsetextheadinglinesequence),
			"setextHeadingText", handle(onexitsetextheadingtext),
			"strong", handle(onexitstrong),
			"thematicBreak", handle(onexitthematicbreak),
		),
	)

	// Combine the HTML extensions with the default handlers. An HTML extension is an object whose fields are either
	// `enter` or `exit` (reflecting whether a token is entered or exited). The values at such objects are names of
	// tokens mapping to handlers. Handlers are called, respectively when a token is opener or closed, with that token,
	// and a context as `this`.
	handlers := micromarkutilcombineextensions.CombineHtmlExtensions(
		append([]*HtmlExtension{defaultHandlers}, settings.HtmlExtensions...),
	)
	// The default handlers have both records, so the combined handlers have them too (as new objects, which nothing
	// else holds).
	enterHandles := handlers.Get("enter").(*Object)
	exitHandles := handlers.Get("exit").(*Object)

	// noSliceSerialize is the sliceSerialize of a context that has none: calling it throws the original's TypeError.
	// undefinedSliceSerialize does the same, for a context whose own sliceSerialize a handler has set to undefined
	// (nil): it is what that nil becomes before a document handle is called, so that the handle can call it.
	noSliceSerialize := func(*Token, bool) string { panic(js.NotAFunction("this.sliceSerialize")) }
	undefinedSliceSerialize := func(token *Token, expandTabs bool) string { return noSliceSerialize(token, expandTabs) }

	// The context for handlers references a couple of useful functions. In handlers from extensions, those can be
	// accessed at `this`. For the handlers here, they can be accessed directly.
	context := &CompileContext{
		// The original's context has no sliceSerialize: a document handle that calls it gets the TypeError.
		SliceSerialize:     noSliceSerialize,
		Buffer:             buffer,
		Encode:             encode,
		GetData:            getData,
		LineEndingIfNeeded: lineEndingIfNeeded,
		Options:            settings,
		Raw:                raw,
		Resume:             resume,
		SetData:            setData,
		Tag:                tag,
	}

	// prepareList figures out whether lists are loose or not.
	prepareList := func(slice []*Event) {
		length := len(slice)
		index := 0 // Skip open.
		containerBalance := 0
		loose := false
		atMarker := false

		for index++; index < length; index++ {
			event := slice[index]

			if event.Token.Container {
				atMarker = false

				if event.Kind == "enter" {
					containerBalance++
				} else {
					containerBalance--
				}
			} else {
				switch event.Token.Type {
				case symbol.Types.ListItemPrefix:
					if event.Kind == "exit" {
						atMarker = true
					}

				case symbol.Types.LinePrefix:
					// Ignore

				case symbol.Types.LineEndingBlank:
					if event.Kind == "enter" && containerBalance == 0 {
						if atMarker {
							atMarker = false
						} else {
							loose = true
						}
					}

				default:
					atMarker = false
				}
			}
		}

		if length == 0 {
			panic(js.ReadError(jsvalue.Undefined{}, "1"))
		}
		slice[0].Token.Loose = loose
	}

	// compile deals with a slice of events, and returns the output so far.
	return func(events []*Event) string {
		index := -1
		start := 0
		listStack := []int{}
		// As definitions can come after references, we need to figure out the media (urls and titles) defined by
		// them before handling the references. So, we do sort of what HTML does: put metadata at the start (in
		// head), and then put content after (`body`).
		head := &[]*Event{}
		body := &[]*Event{}

		for index++; index < len(events); index++ {
			// Each event is first read here (`events[index][1].type`): a hole, or an event without a token, throws.
			if events[index] == nil {
				panic(js.ReadError(jsvalue.Undefined{}, "1"))
			}
			if events[index].Token == nil {
				panic(js.ReadError(jsvalue.Undefined{}, "type"))
			}

			// Figure out the line ending style used in the document.
			if lineEndingStyle == "" &&
				(events[index].Token.Type == symbol.Types.LineEnding ||
					events[index].Token.Type == symbol.Types.LineEndingBlank) {
				serialize := eventContext(events[index]).SliceSerialize
				if serialize == nil {
					panic(js.NotAFunction("events[index][2].sliceSerialize"))
				}
				lineEndingStyle = serialize(events[index].Token, false)
			}

			// Preprocess lists to infer whether the list is loose or not.
			if events[index].Token.Type == symbol.Types.ListOrdered ||
				events[index].Token.Type == symbol.Types.ListUnordered {
				if events[index].Kind == "enter" {
					listStack = append(listStack, index)
				} else {
					from := 0 // listStack.pop() of an empty stack is undefined, which slice takes as 0
					if n := len(listStack); n > 0 {
						from = listStack[n-1]
						listStack = listStack[:n-1]
					}
					prepareList(*sliceEventRange(events, from, index))
				}
			}

			// Move definitions to the front.
			if events[index].Token.Type == symbol.Types.Definition {
				if events[index].Kind == "enter" {
					body = micromarkutilchunked.Push(body, sliceEventRange(events, start, index))
					start = index
				} else {
					head = micromarkutilchunked.Push(head, sliceEventRange(events, start, index+1))
					start = index + 1
				}
			}
		}

		head = micromarkutilchunked.Push(head, body)
		head = micromarkutilchunked.Push(head, sliceEventRange(events, start, len(events)))
		index = -1
		result := *head

		// documentContext is the compiler's context, as a document handle gets it.
		documentContext := func() *CompileContext {
			if context.SliceSerialize == nil {
				context.SliceSerialize = undefinedSliceSerialize
			}
			return context
		}

		// Handle the start of the document, if defined.
		if documentHandle := enterHandles.Get("null"); jsvalue.Truthy(documentHandle) {
			callDocumentHandle(documentHandle, documentContext(), "handlers.enter.null.call")
		}

		// Handle all events.
		for index++; index < len(events); index++ {
			handles, ok := handlers.Get(result[index].Kind).(*Object)
			kind := result[index].Token.Type
			if !ok {
				// The handles of a kind of event that is neither enter nor exit (nor another record of the
				// extensions) are undefined, so reading one throws.
				panic(js.ReadError(jsvalue.Undefined{}, kind))
			}
			h := handles.Get(kind)

			if handles.Has(kind) && jsvalue.Truthy(h) {
				self := *context
				// `{sliceSerialize: result[index][2].sliceSerialize, ...context}`: the event's context's, unless the
				// compiler's context has one of its own (which a document handle can give it, undefined included),
				// which comes after it and so is the one the handler gets. Undefined throws the TypeError when called.
				serialize := eventContext(result[index]).SliceSerialize
				switch own := context.SliceSerialize; {
				case own == nil || js.Same(own, undefinedSliceSerialize):
					self.SliceSerialize = noSliceSerialize
				case js.Same(own, noSliceSerialize):
					if serialize != nil {
						self.SliceSerialize = serialize
					}
				}
				callHandle(h, &self, result[index].Token)
			}
		}

		// Handle the end of the document, if defined.
		if documentHandle := exitHandles.Get("null"); jsvalue.Truthy(documentHandle) {
			callDocumentHandle(documentHandle, documentContext(), "handlers.exit.null.call")
		}

		if len(buffers) == 0 {
			panic(js.ReadError(jsvalue.Undefined{}, "join"))
		}
		return join(buffers[0])
	}
}

// firstCodeUnit is s.charCodeAt(0), and lastCodeUnit s.charCodeAt(s.length - 1): the first and the last UTF-16 code
// unit of s (of a character past U+FFFF, a surrogate), or NaN when s is empty.
func firstCodeUnit(s string) Code {
	if s == "" {
		return micromarkutiltypes.Num(math.NaN())
	}
	r, _ := utf8.DecodeRuneInString(s)
	if r >= 0x10000 {
		r, _ = utf16.EncodeRune(r)
	}
	return micromarkutiltypes.Num(float64(r))
}

func lastCodeUnit(s string) Code {
	if s == "" {
		return micromarkutiltypes.Num(math.NaN())
	}
	r, _ := utf8.DecodeLastRuneInString(s)
	if r >= 0x10000 {
		_, r = utf16.EncodeRune(r)
	}
	return micromarkutiltypes.Num(float64(r))
}

// piece is a value in a buffer of the compiler: a string, or false, which decodeNamedCharacterReference gives for a
// name it does not know and which the original then pushes when encoding is off. False joins as "false", and
// lineEndingIfNeeded takes it as no character (as it takes an empty string).
type piece struct {
	text    string
	isFalse bool
}

// join is `buffer.join("")`.
func join(buffer []piece) string {
	var b strings.Builder
	for _, p := range buffer {
		if p.isFalse {
			b.WriteString("false")
		} else {
			b.WriteString(p.text)
		}
	}
	return b.String()
}

// lengthAboveZero is `value.length > 0` of the data's tightStack, which the compiler itself sets to a *[]bool (an
// extension can set another value there): the length of an array, of a string or of bytes (a typed array), an
// object's "length" compared as JavaScript compares it, not above 0 for a value without one (undefined), and the
// TypeError for null and undefined.
func lengthAboveZero(value any) bool {
	switch v := typedArray(value).(type) {
	case *[]bool:
		if v != nil {
			return len(*v) > 0
		}
	case *jsvalue.TypedArray:
		if v != nil {
			return v.Length() > 0
		}
	case string:
		return v != ""
	case *jsvalue.Object:
		if v != nil {
			return aboveZero(v.Get("length"))
		}
	}
	if jsvalue.IsNullish(value) {
		panic(js.ReadError(value, "length"))
	}
	if jsvalue.IsArray(value) {
		return len(jsvalue.Items(value)) > 0
	}
	return false
}

// aboveZero is JavaScript's `value > 0`: a BigInt compared as an integer, anything else as a number (NaN is not above
// 0).
func aboveZero(value any) bool {
	value = typedArray(value)
	if x, ok := value.(*big.Int); ok && x != nil {
		return x.Sign() > 0
	}
	return jsvalue.ToNumber(value) > 0
}

// lessThanTwo is JavaScript's `count < 2` of the data's fencesCount: a BigInt compared as an integer, anything else
// as a number (NaN is not below 2).
func lessThanTwo(count any) bool {
	count = typedArray(count)
	if x, ok := count.(*big.Int); ok && x != nil {
		return x.Cmp(big.NewInt(2)) < 0
	}
	return jsvalue.ToNumber(count) < 2
}

// handler is a handler of the default handlers: one that takes neither the context nor the token, one that takes
// the token, or one that takes both.
type handler interface {
	func() | func(*Token) | func(*CompileContext, *Token)
}

// handle makes a Handle of a handler of the default handlers.
func handle[F handler](f F) micromarkutiltypes.Handle {
	switch g := any(f).(type) {
	case func():
		return func(*CompileContext, *Token) { g() }
	case func(*Token):
		return func(_ *CompileContext, token *Token) { g(token) }
	}
	return any(f).(func(*CompileContext, *Token))
}

// definitionOf is the definition that a media reads its destination and title from (the original's `context`): the
// media's own, or the value of the record of definitions for its identifier, which an extension can change. Of null
// and undefined (no such definition), reading the destination throws the TypeError; a value of another type has
// neither destination nor title, as a string, number or boolean has none in the original (which reads an object's
// properties, where Go has no destination and title of a value that is not a *Definition).
func definitionOf(value any) *Definition {
	if d, ok := value.(*Definition); ok && d != nil {
		return d
	}
	if jsvalue.IsNullish(value) {
		panic(js.ReadError(value, "destination"))
	}
	return &Definition{}
}

// sliceEventRange is events.slice(start, end) for start and end within the array: a new array of the same events.
func sliceEventRange(events []*Event, start, end int) *[]*Event {
	out := []*Event{}
	if start < end {
		out = append(out, events[start:end]...)
	}
	return &out
}

// eventContext is an event's context (`event[2]`), whose sliceSerialize the compiler reads: of an event without one,
// the TypeError.
func eventContext(event *Event) *TokenizeContext {
	if event.Context == nil {
		panic(js.ReadError(jsvalue.Undefined{}, "sliceSerialize"))
	}
	return event.Context
}

// callHandle calls a handle with its context and token: a Handle, or a func of either kind (a JavaScript function
// takes any arguments).
func callHandle(handle any, self *CompileContext, token *Token) {
	switch h := handle.(type) {
	case micromarkutiltypes.Handle:
		h(self, token)
	case func(*CompileContext, *Token):
		h(self, token)
	case micromarkutiltypes.DocumentHandle:
		h(self)
	case func(*CompileContext):
		h(self)
	default:
		panic(js.NotAFunction("handle.call"))
	}
}

// callDocumentHandle calls a document handle with the compiler's context (expr is the callee's source text, for the
// TypeError when it is not a function).
func callDocumentHandle(handle any, self *CompileContext, expr string) {
	switch h := handle.(type) {
	case micromarkutiltypes.DocumentHandle:
		h(self)
	case func(*CompileContext):
		h(self)
	case micromarkutiltypes.Handle:
		h(self, nil)
	case func(*CompileContext, *Token):
		h(self, nil)
	default:
		panic(js.NotAFunction(expr))
	}
}
