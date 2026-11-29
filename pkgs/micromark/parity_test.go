package micromark

import (
	"encoding/hex"
	"encoding/json"
	"fmt"
	"math"
	"strings"
	"testing"
	"unicode/utf16"

	"github.com/gav4you/npmgo/internal/jsnum"
	"github.com/gav4you/npmgo/internal/jsvalue"
	"github.com/gav4you/npmgo/internal/micromarkspec"
	"github.com/gav4you/npmgo/pkgs/debug"
	"github.com/gav4you/npmgo/pkgs/devlop"
	micromarkcorecommonmark "github.com/gav4you/npmgo/pkgs/micromark-core-commonmark"
	micromarkutilcharacter "github.com/gav4you/npmgo/pkgs/micromark-util-character"
	symbol "github.com/gav4you/npmgo/pkgs/micromark-util-symbol"
	micromarkutiltypes "github.com/gav4you/npmgo/pkgs/micromark-util-types"
)

// The tests compare the port with parity/micromark-parse/expected.json, the recording of
// parity/oracle_micromark_parse.cjs: the original's events (with their tokens' fields and texts) for npmgo's corpus,
// random documents, disabled constructs and streamed input; preprocess's chunks; misuses of the API under each build;
// what a construct tried through effects.interrupt reads; and, under the development build, the debug lines.

// events parses doc as micromark does before compiling: preprocess, the document tokenizer, postprocess.
func events(doc string, options *ParseOptions) []*Event {
	return *Postprocess(Parse(options).Document(nil).Write(Preprocess()(doc, "", true)))
}

// digestOf is the oracle's digest of events.
func digestOf(events []*Event) string {
	return micromarkspec.Describe(events).Digest()
}

// extension makes an extension with one record: hook, then alternating keys and values.
func extension(hook string, kv ...any) *Extension {
	return micromarkutiltypes.NewObject(hook, micromarkutiltypes.NewObject(kv...))
}

func TestParityVersions(t *testing.T) {
	e, _ := micromarkspec.LoadParse(t)
	if len(e.Packages) != len(micromarkspec.MicromarkVersions) {
		t.Fatalf("the recording is of %d packages, want %d", len(e.Packages), len(micromarkspec.MicromarkVersions))
	}
	for name, version := range micromarkspec.MicromarkVersions {
		e.CheckVersion(t, name, version)
	}
}

func TestParityConstructs(t *testing.T) {
	e, _ := micromarkspec.LoadParse(t)
	parser := Parse(nil)
	unnamed := map[*Construct]string{}
	describe := func(v any) any {
		switch x := v.(type) {
		case *Construct:
			if x == resolver {
				return "resolveText"
			}
			if x.Name != "" {
				return x.Name
			}
			if _, ok := unnamed[x]; !ok {
				unnamed[x] = fmt.Sprintf("#%d", len(unnamed))
			}
			return unnamed[x]
		case Code:
			if x.IsNull() {
				return nil
			}
			return x.Value()
		}
		return v
	}
	got := []any{}
	for _, hook := range parser.Constructs.Keys() {
		record := parser.Constructs.Get(hook).(*Object)
		entries := []any{}
		for _, code := range record.Keys() {
			list := []any{}
			for _, item := range jsvalue.Items(record.Get(code)) {
				list = append(list, describe(item))
			}
			entries = append(entries, []any{code, list})
		}
		got = append(got, []any{hook, entries})
	}
	gotJSON, _ := json.Marshal(got)
	if !micromarkspec.SameJSONText(gotJSON, e.Constructs) {
		t.Errorf("parse().constructs:\n got %s\nwant %s", gotJSON, e.Constructs)
	}
}

func TestParityCorpus(t *testing.T) {
	e, c := micromarkspec.LoadParse(t)
	if len(e.Corpus) != len(c.Corpus) || len(c.Corpus) == 0 {
		t.Fatalf("%d recorded documents, %d in the corpus", len(e.Corpus), len(c.Corpus))
	}
	if len(e.CorpusRaw) != len(c.Corpus) {
		t.Fatalf("%d recorded documents before postprocess, %d in the corpus", len(e.CorpusRaw), len(c.Corpus))
	}
	for i, doc := range c.Corpus {
		// The events the document tokenizer gives, before postprocess, and then after it.
		raw := Parse(nil).Document(nil).Write(Preprocess()(doc, "", true))
		if got := digestOf(*raw); got != e.CorpusRaw[i] {
			t.Errorf("corpus %d (%s) %q, before postprocess: digest %s, want %s", i, c.Groups[i], doc, got, e.CorpusRaw[i])
		}
		if d := micromarkspec.SameEvents(e.Corpus[i], micromarkspec.Describe(*Postprocess(raw))); d != "" {
			t.Errorf("corpus %d (%s) %q: %s", i, c.Groups[i], doc, d)
		}
	}
}

func TestParityRandom(t *testing.T) {
	e, _ := micromarkspec.LoadParse(t)
	if len(e.RandomDocs) != len(e.Random) || len(e.Random) == 0 {
		t.Fatalf("%d random documents, %d digests", len(e.RandomDocs), len(e.Random))
	}
	for i, doc := range e.RandomDocs {
		if got := digestOf(events(doc, nil)); got != e.Random[i] {
			t.Errorf("random %d %q: digest %s, want %s", i, doc, got, e.Random[i])
		}
	}
}

func TestParityDisable(t *testing.T) {
	e, c := micromarkspec.LoadParse(t)
	if len(e.Disable) != len(c.Disable) {
		t.Fatalf("%d recorded configurations, %d cases", len(e.Disable), len(c.Disable))
	}
	for j, names := range c.Disable {
		options := disableOptions(names)
		for i, doc := range c.Corpus {
			if got := digestOf(events(doc, options)); got != e.Disable[j][i] {
				t.Errorf("disable %v, corpus %d %q: digest %s, want %s", names, i, doc, got, e.Disable[j][i])
			}
		}
	}
}

// disableOptions turns the named constructs off.
func disableOptions(names []string) *ParseOptions {
	list := make([]any, len(names))
	for k, name := range names {
		list[k] = name
	}
	return &ParseOptions{Extensions: []*Extension{
		micromarkutiltypes.NewObject("disable", micromarkutiltypes.NewObject("null", micromarkutiltypes.NewArray(list...))),
	}}
}

func TestParityDisableSome(t *testing.T) {
	e, c := micromarkspec.LoadParse(t)
	if len(e.DisableSome) != len(c.DisableSome) {
		t.Fatalf("%d recorded configurations, %d cases", len(e.DisableSome), len(c.DisableSome))
	}
	for j, config := range c.DisableSome {
		for i, doc := range config.Docs {
			if got := digestOf(events(doc, disableOptions(config.Names))); got != e.DisableSome[j][i] {
				t.Errorf("disable %v, %q: digest %s, want %s", config.Names, doc, got, e.DisableSome[j][i])
			}
		}
	}
}

// TestParityNeverReturns checks that the calls the original never returns from (micromark-util-subtokenize loops
// forever on text that goes on after a line ending when lineEnding is turned off) do not return either, each in a
// child process (see micromarkspec.NeverReturns).
func TestParityNeverReturns(t *testing.T) {
	e, c := micromarkspec.LoadParse(t)
	calls := map[string]func(){}
	for i, call := range c.NeverReturns {
		if e.NeverReturns[i] != "never returns" {
			t.Fatalf("neverReturns %d: recorded %q", i, e.NeverReturns[i])
		}
		calls[fmt.Sprintf("neverReturns %d", i)] = func() { events(call.Doc, disableOptions(call.Names)) }
	}
	micromarkspec.NeverReturns(t, calls)
}

// toEol is the oracle's toEol: a state that enters a token of type typ (fields makes its fields, or is nil), consumes
// up to a line ending or the end, and then exits the token and is ok.
func toEol(effects *Effects, ok State, typ string, fields func() *Token) State {
	var rest State
	rest = newState("rest", func(code Code) State {
		if code == symbol.Codes.Eof || micromarkutilcharacter.MarkdownLineEnding(code) {
			effects.Exit(typ)
			return ok.Fn(code)
		}
		effects.Consume(code)
		return rest
	})
	return newState("", func(code Code) State {
		var token *Token
		if fields != nil {
			token = fields()
		}
		effects.Enter(typ, token)
		return rest.Fn(code)
	})
}

// nested is the oracle's nestedFlow and nestedDocument: a flow construct at code that takes a marker, then the rest
// of the line as a token of the content type.
func nested(code, name, contentType string) *Extension {
	return extension("flow", code, &Construct{Name: name, Tokenize: func(_ *TokenizeContext, effects *Effects, ok, _ State) State {
		return newState("", func(code Code) State {
			effects.Enter("nestedMarker", nil)
			effects.Consume(code)
			effects.Exit("nestedMarker")
			return newState("", func(next Code) State {
				if next == symbol.Codes.Eof || micromarkutilcharacter.MarkdownLineEnding(next) {
					return ok.Fn(next)
				}
				return toEol(effects, ok, "nestedContent", func() *Token { return &Token{ContentType: contentType} }).Fn(next)
			})
		})
	}})
}

// extensionCases are the oracle's named test extensions: each has one or more ways of building it (listAttempt
// attempts a Go slice and a *jsvalue.Array, which stand for the same array), which must give the same events.
var extensionCases = map[string][]func() *Extension{
	"attentionMarkersNumber": {func() *Extension {
		// A code as a number, as the original's extensions give them.
		return extension("attentionMarkers", "null", micromarkutiltypes.NewArray(float64(126)))
	}},
	"hiddenFootnote": {func() *Extension {
		return micromarkutiltypes.NewObject("_hiddenFootnoteSupport", micromarkutiltypes.NewObject())
	}},
	// Text tries the constructs of its record (its null key's too) only at the codes that have constructs of their own:
	// the run of grave accents is taken where code text is not.
	"textNull": {func() *Extension {
		tick := micromarkutiltypes.Num(96)
		return extension("text", "null", &Construct{Name: "tick", Tokenize: func(_ *TokenizeContext, effects *Effects, ok, nok State) State {
			var more State
			more = newState("more", func(code Code) State {
				if code == tick {
					effects.Consume(code)
					return more
				}
				effects.Exit("tick")
				return ok.Fn(code)
			})
			return newState("", func(code Code) State {
				if code != tick {
					return nok.Fn(code)
				}
				effects.Enter("tick", nil)
				effects.Consume(code)
				return more
			})
		}})
	}},
	// At a tilde, a construct that takes it and fails, then one that reads the previous code (which the failure's
	// restore puts back) into its token's type.
	"previousAfterRestore": {func() *Extension {
		failing := &Construct{Name: "tildeNok", Tokenize: func(_ *TokenizeContext, effects *Effects, _, nok State) State {
			return newState("", func(code Code) State {
				effects.Enter("tildeNok", nil)
				effects.Consume(code)
				return newState("", func(next Code) State { return nok.Fn(next) })
			})
		}}
		reading := &Construct{Name: "tildePrevious", Tokenize: func(self *TokenizeContext, effects *Effects, ok, _ State) State {
			return newState("", func(code Code) State {
				previous := "null"
				if !self.Previous.IsNull() {
					previous = jsnum.String(self.Previous.Value())
				}
				typ := "tildePrevious" + previous
				effects.Enter(typ, nil)
				effects.Consume(code)
				effects.Exit(typ)
				return ok
			})
		}}
		return extension("text", "126", micromarkutiltypes.NewArray(failing, reading))
	}},
	// Flow tries its null key at each line: a line that starts with a tilde, where fenced code is not.
	"flowNull": {func() *Extension {
		return extension("flow", "null", &Construct{Name: "tildeLine", Tokenize: func(_ *TokenizeContext, effects *Effects, ok, nok State) State {
			return newState("", func(code Code) State {
				if code == micromarkutiltypes.Num(126) {
					return toEol(effects, ok, "tildeLine", nil).Fn(code)
				}
				return nok.Fn(code)
			})
		}})
	}},
	"listAttempt": {
		func() *Extension {
			return percent(func(double, single *Construct) any { return []*Construct{double, single} })
		},
		func() *Extension {
			return percent(func(double, single *Construct) any { return micromarkutiltypes.NewArray(double, single) })
		},
	},
	"trailing": {func() *Extension {
		return extension("flow", "36", &Construct{Name: "trailing", Tokenize: func(_ *TokenizeContext, effects *Effects, ok, _ State) State {
			return toEol(effects, ok, "trailingText", func() *Token {
				return &Token{ContentType: "text", ContentTypeTextTrailing: true}
			})
		}})
	}},
	"nestedFlow":     {func() *Extension { return nested("94", "nestedFlow", "flow") }},
	"nestedDocument": {func() *Extension { return nested("33", "nestedDocument", "document") }},
	// A construct tried through effects.Check reads the tokenizer's own Interrupt (a check does not interrupt, where
	// effects.Interrupt gives its construct an Interrupt of true): a construct at a tilde checks one that notes what it
	// reads (true, or the original's undefined), and puts the note in its token's type.
	"checkKeepsInterrupt": {func() *Extension {
		seen := "undefined"
		probe := &Construct{Partial: true, Tokenize: func(self *TokenizeContext, _ *Effects, ok, _ State) State {
			seen = "undefined"
			if self.Interrupt {
				seen = "true"
			}
			return ok
		}}
		return extension("text", "126", &Construct{Name: "tilde", Tokenize: func(_ *TokenizeContext, effects *Effects, ok, nok State) State {
			after := newState("after", func(code Code) State {
				typ := "check" + seen
				effects.Enter(typ, nil)
				effects.Consume(code)
				effects.Exit(typ)
				return ok
			})
			return effects.Check(probe, after, nok)
		}})
	}},
	// The hook for the GFM task list extension: subtokenize marks the chunks of text in the first content of a list
	// item, and their tokenizer has GfmTasklistFirstContentOfListItem while it takes them. A construct at a tilde puts
	// what it reads there in its token's type (true, or the original's undefined).
	"tasklistHook": {func() *Extension {
		return extension("text", "126", &Construct{Name: "tilde", Tokenize: func(self *TokenizeContext, effects *Effects, ok, _ State) State {
			return newState("", func(code Code) State {
				typ := "tildeundefined"
				if self.GfmTasklistFirstContentOfListItem {
					typ = "tildetrue"
				}
				effects.Enter(typ, nil)
				effects.Consume(code)
				effects.Exit(typ)
				return ok
			})
		}})
	}},
}

// percent is the oracle's listAttempt: a flow construct at `%` that attempts a list (made by list) of two
// constructs, `%%` and `%` with the rest of the line.
func percent(list func(double, single *Construct) any) *Extension {
	double := &Construct{Tokenize: func(_ *TokenizeContext, effects *Effects, ok, nok State) State {
		return newState("", func(code Code) State {
			effects.Enter("percentDouble", nil)
			effects.Consume(code)
			return newState("", func(second Code) State {
				if second != micromarkutiltypes.Num(37) {
					return nok.Fn(second)
				}
				effects.Consume(second)
				return newState("", func(after Code) State {
					if after != symbol.Codes.Eof && !micromarkutilcharacter.MarkdownLineEnding(after) {
						return nok.Fn(after)
					}
					effects.Exit("percentDouble")
					return ok.Fn(after)
				})
			})
		})
	}}
	single := &Construct{Tokenize: func(_ *TokenizeContext, effects *Effects, ok, _ State) State {
		return toEol(effects, ok, "percentSingle", nil)
	}}
	return extension("flow", "37", &Construct{Name: "percent", Tokenize: func(_ *TokenizeContext, effects *Effects, ok, nok State) State {
		return effects.Attempt(list(double, single), ok, nok)
	}})
}

func TestParityExtensions(t *testing.T) {
	e, c := micromarkspec.LoadParse(t)
	if len(e.Extensions) != len(c.Extensions) {
		t.Fatalf("%d recorded, %d cases", len(e.Extensions), len(c.Extensions))
	}
	for j, config := range c.Extensions {
		builds, ok := extensionCases[config.Name]
		if !ok {
			t.Fatalf("no extension %q", config.Name)
		}
		for k, build := range builds {
			for i, doc := range config.Docs {
				got := outcome(func() any {
					return digestOf(events(doc, &ParseOptions{Extensions: []*Extension{build()}}))
				})
				want := map[string]any{"r": e.Extensions[j][i]}
				if s := e.Extensions[j][i]; strings.HasPrefix(s, "error: ") {
					name, message, _ := strings.Cut(strings.TrimPrefix(s, "error: "), ": ")
					want = map[string]any{"t": []string{name, message}}
				}
				wantJSON, _ := json.Marshal(want)
				sameOutcome(t, fmt.Sprintf("extension %s (build %d), %q", config.Name, k, doc), got, wantJSON)
			}
		}
	}
}

func TestParityStreams(t *testing.T) {
	e, c := micromarkspec.LoadParse(t)
	if len(e.Streams) != len(c.Corpus) {
		t.Fatalf("%d recorded streams, %d documents", len(e.Streams), len(c.Corpus))
	}
	for i, doc := range c.Corpus {
		s := e.Streams[i]

		// In UTF-16 code units, never within a surrogate pair: each part is a well-formed string.
		units := utf16.Encode([]rune(doc))
		pre := Preprocess()
		tokenizer := Parse(nil).Document(nil)
		from := 0
		for _, at := range s.Units {
			if out := tokenizer.Write(pre(string(utf16.Decode(units[from:at])), "", false)); len(*out) != 0 {
				t.Errorf("stream %d: %d events before the end", i, len(*out))
			}
			from = at
		}
		out := tokenizer.Write(pre(string(utf16.Decode(units[from:])), "", true))
		if got := digestOf(*Postprocess(out)); got != s.UnitsHash {
			t.Errorf("stream %d %q split at %v: digest %s, want %s", i, doc, s.Units, got, s.UnitsHash)
		}

		// In UTF-8 bytes, anywhere: each part is decoded on its own.
		b := []byte(doc)
		pre = Preprocess()
		tokenizer = Parse(nil).Document(nil)
		from = 0
		for _, at := range s.Bytes {
			tokenizer.Write(pre(b[from:at], "utf8", false))
			from = at
		}
		out = tokenizer.Write(pre(b[from:], "utf8", true))
		if got := digestOf(*Postprocess(out)); got != s.BytesHash {
			t.Errorf("stream %d %q split at bytes %v: digest %s, want %s", i, doc, s.Bytes, got, s.BytesHash)
		}
	}
}

// chunksJSON is chunks as the oracle records them: codes as numbers (null for the end), strings as strings.
func chunksJSON(chunks []Chunk) []any {
	out := []any{}
	for _, chunk := range chunks {
		switch {
		case chunk.IsString:
			out = append(out, string(utf16.Decode(chunk.Units)))
		case chunk.Code.IsNull():
			out = append(out, nil)
		default:
			out = append(out, chunk.Code.Value())
		}
	}
	return out
}

// outcome runs f and returns what the oracle records of it: {"r": value} or {"t": [name, message]} (the message's
// first line).
func outcome(f func() any) (o map[string]any) {
	defer func() {
		r := recover()
		if r == nil {
			return
		}
		var name, message string
		switch x := r.(type) {
		case *jsvalue.TypeError:
			name, message = "TypeError", x.Message
		case *jsvalue.RangeError:
			name, message = "RangeError", x.Message
		case *devlop.AssertionError:
			name, message = x.Name, x.Message
		default:
			// Not an error of the original: no recording has it, so it shows as a difference.
			name, message = "Go panic", fmt.Sprint(r)
		}
		o = map[string]any{"t": []string{name, strings.Split(message, "\n")[0]}}
	}()
	return map[string]any{"r": f()}
}

func sameOutcome(t *testing.T, what string, got map[string]any, want []byte) {
	t.Helper()
	gotJSON, err := json.Marshal(got)
	if err != nil {
		t.Fatal(err)
	}
	if !micromarkspec.SameJSONText(gotJSON, want) {
		t.Errorf("%s:\n got %s\nwant %s", what, gotJSON, want)
	}
}

// preprocessValue is a value of a preprocess call of the cases.
func preprocessValue(t *testing.T, spec map[string]json.RawMessage) any {
	t.Helper()
	if raw, ok := spec["s"]; ok {
		var s string
		if err := json.Unmarshal(raw, &s); err != nil {
			t.Fatal(err)
		}
		return s
	}
	if raw, ok := spec["b"]; ok {
		var h string
		if err := json.Unmarshal(raw, &h); err != nil {
			t.Fatal(err)
		}
		b, err := hex.DecodeString(h)
		if err != nil {
			t.Fatal(err)
		}
		return b
	}
	if _, ok := spec["u"]; ok {
		return nil
	}
	if raw, ok := spec["n"]; ok {
		var n float64
		if err := json.Unmarshal(raw, &n); err != nil {
			t.Fatal(err)
		}
		return n
	}
	t.Fatalf("bad value %v", spec)
	return nil
}

func TestParityPreprocess(t *testing.T) {
	e, c := micromarkspec.LoadParse(t)
	if len(e.Preprocess) != len(c.Preprocess) {
		t.Fatalf("%d recorded programs, %d cases", len(e.Preprocess), len(c.Preprocess))
	}
	for i, program := range c.Preprocess {
		pre := Preprocess()
		for j, call := range program {
			value := preprocessValue(t, call.Value)
			encoding := ""
			if call.Encoding != nil {
				encoding = *call.Encoding
			}
			got := outcome(func() any { return chunksJSON(pre(value, encoding, call.End)) })
			want := e.Preprocess[i][j]
			wantJSON, _ := json.Marshal(map[string]any{"r": want.R, "t": want.T})
			if want.T == nil {
				wantJSON, _ = json.Marshal(map[string]any{"r": want.R})
			} else {
				wantJSON, _ = json.Marshal(map[string]any{"t": want.T})
			}
			sameOutcome(t, fmt.Sprintf("preprocess program %d call %d", i, j), got, wantJSON)
		}
	}
}

// TestPreprocessUndefined checks that the model's undefined is undefined for Preprocess, as nil is: it decodes to
// nothing (the recording's programs give nil), and the encoding's label is still checked first.
func TestPreprocessUndefined(t *testing.T) {
	for _, encoding := range []string{"", "utf-8"} {
		pre := Preprocess()
		pre("a", "", false)
		got, _ := json.Marshal(chunksJSON(pre(jsvalue.Undefined{}, encoding, true)))
		pre = Preprocess()
		pre("a", "", false)
		want, _ := json.Marshal(chunksJSON(pre(nil, encoding, true)))
		if string(got) != string(want) || string(want) != `["a",null]` {
			t.Errorf("encoding %q: undefined gives %s, nil %s", encoding, got, want)
		}
	}
	o := outcome(func() any { return len(Preprocess()(jsvalue.Undefined{}, "bogus", true)) })
	if got, _ := json.Marshal(o); string(got) != `{"t":["RangeError","The \"bogus\" encoding is not supported"]}` {
		t.Errorf("undefined in an encoding that is not supported: %s", got)
	}
}

func TestParityDecode(t *testing.T) {
	e, _ := micromarkspec.LoadParse(t)
	if len(e.Decode) != len(e.DecodeInput) || len(e.Decode) == 0 {
		t.Fatalf("%d inputs, %d recorded", len(e.DecodeInput), len(e.Decode))
	}
	for i, h := range e.DecodeInput {
		b, err := hex.DecodeString(h)
		if err != nil {
			t.Fatal(err)
		}
		got, _ := json.Marshal(chunksJSON(Preprocess()(b, "", true)))
		if !micromarkspec.SameJSONText(got, e.Decode[i]) {
			t.Errorf("decode %d (%s):\n got %s\nwant %s", i, h, got, e.Decode[i])
		}
	}
}

// eventsValue is what the oracle records of events as a value: its eventLines.
func eventsValue(events []*Event) map[string]any {
	return micromarkspec.Describe(events).Value()
}

// textAt42 is an extension with one text construct, at `*`, whose tokenizer starts in state (an anonymous function
// in the original, whose name is "").
func textAt42(name string, state func(effects *Effects, ok, nok State) func(code Code) State) *Extension {
	return extension("text", "42", &Construct{
		Name: name,
		Tokenize: func(_ *TokenizeContext, effects *Effects, ok, nok State) State {
			return newState("", state(effects, ok, nok))
		},
	})
}

// attemptAt42 is the options of an extension with one text construct, at `*`, whose tokenizer is tokenize (which
// returns the state it starts in: what an attempt gives, or nothing).
func attemptAt42(name string, tokenize func(effects *Effects, ok, nok State) State) *ParseOptions {
	return &ParseOptions{Extensions: []*Extension{extension("text", "42", &Construct{
		Name: name,
		Tokenize: func(_ *TokenizeContext, effects *Effects, ok, nok State) State {
			return tokenize(effects, ok, nok)
		},
	})}}
}

// tokenizeContainerC is the tokenizer of the oracle's containers without an exit or a continuation: it takes one
// code as a token.
func tokenizeContainerC(_ *TokenizeContext, effects *Effects, ok, _ State) State {
	return newState("", func(code Code) State {
		effects.Enter("c", nil)
		effects.Consume(code)
		effects.Exit("c")
		return ok
	})
}

// sliceByHand is the oracle's sliceSerialize of a token made by hand, in the document "a\tb": the token starts and
// ends at a chunk's index and an index in that chunk.
func sliceByHand(startIndex, startBufferIndex, endIndex, endBufferIndex int) any {
	tokenizer := Parse(nil).Document(nil)
	tokenizer.Write(Preprocess()("a\tb", "", true))
	return tokenizer.SliceSerialize(&Token{
		Start: Point{Index: startIndex, BufferIndex: startBufferIndex},
		End:   Point{Index: endIndex, BufferIndex: endBufferIndex},
	}, false)
}

// hand is the oracle's hand: the events of doc with the parser's constructs changed by edit.
func hand(doc string, edit func(constructs *Object)) any {
	parser := Parse(nil)
	edit(parser.Constructs)
	return eventsValue(*Postprocess(parser.Document(nil).Write(Preprocess()(doc, "", true))))
}

var misuses = map[string]func() any{
	"writeAfterEof": func() any {
		doc := Parse(nil).Document(nil)
		doc.Write(Preprocess()("a", "", true))
		return len(*doc.Write(Preprocess()("b", "", true)))
	},
	"exitWithoutOpen": func() any {
		ext := textAt42("bad", func(effects *Effects, ok, _ State) func(code Code) State {
			return func(code Code) State {
				effects.Exit("nothing")
				return ok.Fn(code)
			}
		})
		return eventsValue(events("a*b", &ParseOptions{Extensions: []*Extension{ext}}))
	},
	"consumeTwice": func() any {
		ext := textAt42("twice", func(effects *Effects, ok, _ State) func(code Code) State {
			return func(code Code) State {
				effects.Enter("x", nil)
				effects.Consume(code)
				effects.Consume(code)
				effects.Exit("x")
				return ok
			}
		})
		return eventsValue(events("a*b", &ParseOptions{Extensions: []*Extension{ext}}))
	},
	"emptyToken": func() any {
		ext := textAt42("empty", func(effects *Effects, ok, _ State) func(code Code) State {
			return func(code Code) State {
				effects.Enter("x", nil)
				effects.Exit("x")
				return ok.Fn(code)
			}
		})
		return eventsValue(events("a*b", &ParseOptions{Extensions: []*Extension{ext}}))
	},
	"emptyType": func() any {
		ext := textAt42("emptyType", func(effects *Effects, ok, _ State) func(code Code) State {
			return func(code Code) State {
				effects.Enter("", nil)
				effects.Consume(code)
				effects.Exit("")
				return ok
			}
		})
		return eventsValue(events("a*b", &ParseOptions{Extensions: []*Extension{ext}}))
	},
	"exitMismatch": func() any {
		ext := textAt42("mismatch", func(effects *Effects, ok, _ State) func(code Code) State {
			return func(code Code) State {
				effects.Enter("x", nil)
				effects.Consume(code)
				effects.Exit("y")
				return ok
			}
		})
		return eventsValue(events("a*b", &ParseOptions{Extensions: []*Extension{ext}}))
	},
	"postprocessEmpty": func() any {
		return len(*Postprocess(&[]*Event{}))
	},
	"consumeOutside": func() any {
		ext := textAt42("outside", func(effects *Effects, ok, _ State) func(code Code) State {
			return func(code Code) State {
				effects.Consume(code)
				return ok
			}
		})
		return eventsValue(events("a*b", &ParseOptions{Extensions: []*Extension{ext}}))
	},
	"enterEmptyThenNok": func() any {
		ext := textAt42("enterEmpty", func(effects *Effects, _, nok State) func(code Code) State {
			return func(code Code) State {
				effects.Enter("", nil)
				return nok.Fn(code)
			}
		})
		return eventsValue(events("a*b", &ParseOptions{Extensions: []*Extension{ext}}))
	},
	// A construct that says nok, consumes, and says nok again: the first restore made the stored point the current one,
	// which the consume then moved, so the second restore leaves the tokenizer where the consume put it.
	"nokConsumeNok": func() any {
		ext := textAt42("twice", func(effects *Effects, _, nok State) func(code Code) State {
			return func(code Code) State {
				nok.Fn(code)
				effects.Consume(code)
				return nok.Fn(code)
			}
		})
		return eventsValue(events("*a*", &ParseOptions{Extensions: []*Extension{ext}}))
	},
	// The attention construct at two codes of its own that are not ASCII (U+2022 and U+2023, whose UTF-8 starts with
	// the same byte): a sequence of one opens and a sequence of the other does not close it, as their first code units
	// differ. The development build asserts that the code is an asterisk or an underscore.
	"attentionAtOtherCodes": func() any {
		ext := extension("text", "8226", micromarkcorecommonmark.Attention, "8227", micromarkcorecommonmark.Attention)
		return eventsValue(events("\u2022a\u2023 \u2022b\u2022", &ParseOptions{Extensions: []*Extension{ext}}))
	},
	// A flow construct that takes all up to the end, line endings too, as one token of text: its text then has more
	// line endings than it has tokens, and subtokenize goes past the last token.
	"tokenAcrossLines": func() any {
		ext := extension("flow", "58", &Construct{Name: "all", Tokenize: func(_ *TokenizeContext, effects *Effects, ok, _ State) State {
			var rest State
			rest = newState("rest", func(code Code) State {
				if code == symbol.Codes.Eof {
					effects.Exit("allContent")
					return ok.Fn(code)
				}
				effects.Consume(code)
				return rest
			})
			return newState("", func(code Code) State {
				effects.Enter("allMarker", nil)
				effects.Consume(code)
				effects.Exit("allMarker")
				effects.Enter("allContent", &Token{ContentType: "text"})
				return rest
			})
		}})
		return eventsValue(events(":a\nb\n", &ParseOptions{Extensions: []*Extension{ext}}))
	},
	// A construct at the start of content whose resolveTo gives a new array: subtokenize holds the array that the
	// content tokenizer had before, finds fewer line endings in it than the content has lines, and so gives no jump
	// from the first line's event (its loop then ends, on an index that is undefined).
	"resolveToNewArray": func() any {
		ext := extension("contentInitial", "36", &Construct{
			Name: "first",
			ResolveTo: func(all *[]*Event, _ *TokenizeContext) *[]*Event {
				copied := append([]*Event{}, *all...)
				return &copied
			},
			Tokenize: func(_ *TokenizeContext, effects *Effects, ok, _ State) State {
				return newState("", func(code Code) State {
					effects.Enter("first", nil)
					effects.Consume(code)
					effects.Exit("first")
					return ok
				})
			},
		})
		return eventsValue(events("> $\n> a", &ParseOptions{Extensions: []*Extension{ext}}))
	},
	// The parser's constructs changed by hand to what Parse never makes (a hook or a list that is not there, null, a
	// string or a number for a list), and a value that is not a construct in an extension's list: the TypeErrors the
	// default build throws where the development build asserts, and what a string does (its includes takes the names
	// it contains).
	"handNoDisable": func() any {
		return hand("a", func(constructs *Object) { constructs.Delete("disable") })
	},
	"handNoInsideSpan": func() any {
		return hand("*a*", func(constructs *Object) { constructs.Delete("insideSpan") })
	},
	"handNoInsideSpanList": func() any {
		return hand("*a*", func(constructs *Object) { constructs.Get("insideSpan").(*Object).Delete("null") })
	},
	"handNoInsideSpanListAtLabelEnd": func() any {
		return hand("[a](b)", func(constructs *Object) { constructs.Get("insideSpan").(*Object).Delete("null") })
	},
	"handNoAttentionMarkersList": func() any {
		return hand("a* b", func(constructs *Object) { constructs.Get("attentionMarkers").(*Object).Delete("null") })
	},
	"handNullAttentionMarkers": func() any {
		return hand("a* b", func(constructs *Object) { constructs.Set("attentionMarkers", nil) })
	},
	"handNullFlow": func() any {
		return hand("a", func(constructs *Object) { constructs.Set("flow", nil) })
	},
	"handDisableString": func() any {
		return hand("    a *b* `c`", func(constructs *Object) {
			constructs.Get("disable").(*Object).Set("null", "codeIndented,attention")
		})
	},
	"handDisableNumber": func() any {
		return hand("a", func(constructs *Object) { constructs.Get("disable").(*Object).Set("null", 5.0) })
	},
	"handTextString": func() any {
		return hand("a*b", func(constructs *Object) { constructs.Get("text").(*Object).Set("42", "x") })
	},
	"stringInAList": func() any {
		return eventsValue(events("a~b", &ParseOptions{Extensions: []*Extension{extension("text", "126", "x")}}))
	},
	// More of the same. The list that attention reads: a string (its includes takes the codes whose digits it
	// contains: 12, a form feed, in "126", and the end, null, in "null"), a number (which has no includes), and values
	// in the list that are not codes (null there is the end's code). The names in a string that the constructs read
	// (codeIndented in "xcodeIndentedx"). A list of names that is not there. Values in insideSpan's list that are not
	// constructs, and null there and in a list of text's.
	"handAttentionMarkersString": func() any {
		doc := "a ~*b\n\n" + string(rune(12)) + "*c"
		return hand(doc, func(constructs *Object) { constructs.Get("attentionMarkers").(*Object).Set("null", "126") })
	},
	"handAttentionMarkersStringOfNull": func() any {
		return hand("*a\n\nb*", func(constructs *Object) { constructs.Get("attentionMarkers").(*Object).Set("null", "null") })
	},
	"handAttentionMarkersNumber": func() any {
		return hand("a* b", func(constructs *Object) { constructs.Get("attentionMarkers").(*Object).Set("null", 5.0) })
	},
	"handAttentionMarkersOfOtherValues": func() any {
		return hand("*a\n\nb*", func(constructs *Object) {
			list := constructs.Get("attentionMarkers").(*Object).Get("null").(*jsvalue.Array)
			list.Push(jsvalue.Undefined{}, "42", true, nil)
		})
	},
	"handAttentionMarkersOfNoCodes": func() any {
		return hand("*a\n\nb*\n\nc* d", func(constructs *Object) {
			list := constructs.Get("attentionMarkers").(*Object).Get("null").(*jsvalue.Array)
			list.Push(jsvalue.Undefined{}, "null", false, math.NaN())
		})
	},
	"handDisableStringInConstructs": func() any {
		doc := "a\n     b\n\n>     c\n\n-     d\n\n     ```\n     e\n\nf <b\n     g>"
		return hand(doc, func(constructs *Object) { constructs.Get("disable").(*Object).Set("null", "xcodeIndentedx") })
	},
	"handNoDisableList": func() any {
		return hand("a", func(constructs *Object) { constructs.Get("disable").(*Object).Delete("null") })
	},
	"stringInInsideSpan": func() any {
		ext := extension("insideSpan", "null", micromarkutiltypes.NewArray("x"))
		return eventsValue(events("*a*", &ParseOptions{Extensions: []*Extension{ext}}))
	},
	"handNullInInsideSpan": func() any {
		return hand("*a*", func(constructs *Object) {
			constructs.Get("insideSpan").(*Object).Get("null").(*jsvalue.Array).Push(nil)
		})
	},
	"handNullInATextList": func() any {
		return hand("a~b", func(constructs *Object) {
			constructs.Get("text").(*Object).Set("126", micromarkutiltypes.NewArray(nil))
		})
	},
	"handTextNumber": func() any {
		return hand("a*b", func(constructs *Object) { constructs.Get("text").(*Object).Set("42", 5.0) })
	},
	// Attempts of what the tokenizer's own callers never give: a record made by hand whose null key holds one
	// construct, a record with nothing for the code and no state to go to, undefined and null in a list, a construct
	// whose tokenize is not there, and one whose tokenize returns nothing.
	"attemptOfARecordByHand": func() any {
		inner := &Construct{Tokenize: func(_ *TokenizeContext, effects *Effects, ok, _ State) State {
			return newState("", func(code Code) State {
				effects.Enter("x", nil)
				effects.Consume(code)
				effects.Exit("x")
				return ok
			})
		}}
		return eventsValue(events("a*b", attemptAt42("record", func(effects *Effects, ok, nok State) State {
			return effects.Attempt(micromarkutiltypes.NewObject("null", inner), ok, nok)
		})))
	},
	"attemptOfNothing": func() any {
		return eventsValue(events("a*b", attemptAt42("nothing", func(effects *Effects, ok, _ State) State {
			return effects.Attempt(micromarkutiltypes.NewObject(), ok, nil)
		})))
	},
	"undefinedInAnAttempt": func() any {
		return eventsValue(events("a*b", attemptAt42("list", func(effects *Effects, ok, nok State) State {
			return effects.Attempt(micromarkutiltypes.NewArray(jsvalue.Undefined{}), ok, nok)
		})))
	},
	"nullInAnAttempt": func() any {
		return eventsValue(events("a*b", attemptAt42("list", func(effects *Effects, ok, nok State) State {
			return effects.Attempt(micromarkutiltypes.NewArray(nil), ok, nok)
		})))
	},
	"constructWithoutTokenize": func() any {
		ext := extension("text", "42", &Construct{Name: "x"})
		return eventsValue(events("a*b", &ParseOptions{Extensions: []*Extension{ext}}))
	},
	"tokenizeReturnsNothing": func() any {
		return eventsValue(events("a*b", attemptAt42("x", func(*Effects, State, State) State { return nil })))
	},
	// A consume outside any token with no event before it: the development build's assert reads the last event.
	"consumeOutsideAtTheStart": func() any {
		ext := textAt42("outside", func(effects *Effects, ok, _ State) func(code Code) State {
			return func(code Code) State {
				effects.Consume(code)
				return ok
			}
		})
		return eventsValue(events("*b", &ParseOptions{Extensions: []*Extension{ext}}))
	},
	// Containers (constructs of the document) without an exit and without a continuation.
	"containerWithoutExit": func() any {
		ext := extension("document", "37", &Construct{
			Name:     "c",
			Tokenize: tokenizeContainerC,
			Continuation: &Construct{Tokenize: func(_ *TokenizeContext, _ *Effects, _, nok State) State {
				return nok
			}},
		})
		return eventsValue(events("%a", &ParseOptions{Extensions: []*Extension{ext}}))
	},
	"containerWithoutContinuation": func() any {
		ext := extension("document", "37", &Construct{
			Name:     "c",
			Tokenize: tokenizeContainerC,
			Exit:     func(*TokenizeContext, *Effects) {},
		})
		return eventsValue(events("%a\nb", &ParseOptions{Extensions: []*Extension{ext}}))
	},
	// A token whose content type has no tokenizer.
	"bogusContentType": func() any {
		ext := textAt42("bogus", func(effects *Effects, ok, _ State) func(code Code) State {
			return func(code Code) State {
				effects.Enter("x", &Token{ContentType: "bogus"})
				effects.Consume(code)
				effects.Exit("x")
				return ok
			}
		})
		return eventsValue(events("a*b", &ParseOptions{Extensions: []*Extension{ext}}))
	},
	// sliceSerialize of tokens made by hand, in a document of the chunks "a", a tab (-2, -1, -1), "b" and the end: at
	// no chunk, at a code, at the end, from a code (which is dropped) to within a string, and to within a code and the
	// end.
	"sliceSerializeOfNoChunk": func() any { return sliceByHand(6, 0, 6, 1) },
	"sliceSerializeOfACode":   func() any { return sliceByHand(1, 0, 1, 1) },
	"sliceSerializeOfTheEnd":  func() any { return sliceByHand(5, 0, 5, 1) },
	"sliceSerializeFromACode": func() any { return sliceByHand(1, 0, 4, 1) },
	"sliceSerializeToACode":   func() any { return sliceByHand(0, 0, 1, 1) },
	"sliceSerializeToTheEnd":  func() any { return sliceByHand(4, 0, 5, 1) },
	// Codes written by hand that Preprocess never gives: one past 0xFFFF, which SliceSerialize takes as
	// String.fromCharCode does (it wraps: 65634 is "b"), and NaN (U+0000 there), which the development build's asserts
	// take for a code that was not expected (NaN equals nothing). A code below the line endings' (-7) counts as a line
	// ending and wraps too (U+FFF9) in the document tokenizer's events; Postprocess never returns on them, under either
	// build, in the original and in the port, so they are compared as the tokenizer gives them.
	"negativeCodeWritten": func() any {
		return eventsValue(*Parse(nil).Document(nil).Write([]Chunk{
			micromarkutiltypes.StringChunk(utf16.Encode([]rune("a"))),
			micromarkutiltypes.CodeChunk(micromarkutiltypes.Num(-7)),
			micromarkutiltypes.StringChunk(utf16.Encode([]rune("c"))),
			micromarkutiltypes.CodeChunk(symbol.Codes.Eof),
		}))
	},
	"otherCodesWritten": func() any {
		return eventsValue(*Postprocess(Parse(nil).Document(nil).Write([]Chunk{
			micromarkutiltypes.StringChunk(utf16.Encode([]rune("a"))),
			micromarkutiltypes.CodeChunk(micromarkutiltypes.Num(65634)),
			micromarkutiltypes.StringChunk(utf16.Encode([]rune("c"))),
			micromarkutiltypes.CodeChunk(symbol.Codes.Eof),
		})))
	},
	"nanWritten": func() any {
		return eventsValue(*Postprocess(Parse(nil).Document(nil).Write([]Chunk{
			micromarkutiltypes.StringChunk(utf16.Encode([]rune("a"))),
			micromarkutiltypes.CodeChunk(micromarkutiltypes.Num(math.NaN())),
			micromarkutiltypes.CodeChunk(symbol.Codes.Eof),
		})))
	},
	// A construct that removes an event and says nok: the restore sets the events' length past their end, which
	// leaves a hole, as the construct tried after it finds (it puts the event back: a resolver that reads a hole
	// throws, and in the port is Go's nil dereference).
	"eventsShortenedThenNok": func() any {
		var removed *Event
		shorten := &Construct{Name: "shorten", Tokenize: func(self *TokenizeContext, _ *Effects, _, nok State) State {
			return newState("", func(code Code) State {
				all := *self.Events
				removed = all[len(all)-1]
				*self.Events = all[:len(all)-1]
				return nok.Fn(code)
			})
		}}
		look := &Construct{Name: "look", Tokenize: func(self *TokenizeContext, effects *Effects, ok, _ State) State {
			return newState("", func(code Code) State {
				all := *self.Events
				typ := fmt.Sprintf("events%dundefined", len(all))
				if all[len(all)-1] != nil {
					typ = fmt.Sprintf("events%devent", len(all))
				}
				all[len(all)-1] = removed
				effects.Enter(typ, nil)
				effects.Consume(code)
				effects.Exit(typ)
				return ok
			})
		}}
		ext := extension("text", "42", micromarkutiltypes.NewArray(shorten, look))
		return eventsValue(events("a*b", &ParseOptions{Extensions: []*Extension{ext}}))
	},
	// The tokenizer's API used directly: a skip defined for a line while an attempt that started at its first column
	// is pending (the restore moves the point to the skip).
	"skipMidLine": func() any {
		tokenizer := Parse(nil).Flow(&Point{Line: 1, Column: 1, Offset: 0})
		tokenizer.Write([]Chunk{micromarkutiltypes.StringChunk(utf16.Encode([]rune("  ")))})
		tokenizer.DefineSkip(Point{Line: 1, Column: 3, Offset: 2})
		return eventsValue(*tokenizer.Write([]Chunk{
			micromarkutiltypes.StringChunk(utf16.Encode([]rune("a"))),
			micromarkutiltypes.CodeChunk(symbol.Codes.Eof),
		}))
	},
}

func TestParityMisuse(t *testing.T) {
	e, c := micromarkspec.LoadParse(t)
	if len(e.Misuse) != len(c.Misuse) {
		t.Fatalf("%d recorded misuses, %d cases", len(e.Misuse), len(c.Misuse))
	}
	for _, m := range e.Misuse {
		want := m.Default
		if devlop.Development {
			want = m.Development
		}
		if string(want) == `"never returns"` {
			// The default build of emptyToken tries the construct at the same code forever, growing the events
			// until memory runs out, as the original does: not run.
			continue
		}
		f, ok := misuses[m.Name]
		if !ok {
			t.Fatalf("no misuse %q", m.Name)
		}
		sameOutcome(t, "misuse "+m.Name, outcome(f), want)
	}
}

// TestTypedNilAttempt checks that a nil *Construct, *Object or *jsvalue.Array given to an attempt is undefined, as a Go
// caller that has none gives it: the original's `'tokenize' in undefined` throws.
func TestTypedNilAttempt(t *testing.T) {
	const want = `{"t":["TypeError","Cannot use 'in' operator to search for 'tokenize' in undefined"]}`
	for name, constructs := range map[string]any{
		"construct": (*Construct)(nil),
		"record":    (*Object)(nil),
		"list":      (*jsvalue.Array)(nil),
	} {
		got, _ := json.Marshal(outcome(func() any {
			return eventsValue(events("a*b", attemptAt42("nil", func(effects *Effects, ok, nok State) State {
				return effects.Attempt(constructs, ok, nok)
			})))
		}))
		if string(got) != want {
			t.Errorf("a nil %s: %s, want %s", name, got, want)
		}
	}
}

// TestHandListAsGoSlice checks that a list of constructs set by hand in a record as a Go slice stands for the same
// array as a *jsvalue.Array (as an attempt's list does: see listAttempt), where text reads it at each code.
func TestHandListAsGoSlice(t *testing.T) {
	tilde := &Construct{Name: "tilde", Tokenize: func(_ *TokenizeContext, effects *Effects, ok, _ State) State {
		return newState("", func(code Code) State {
			effects.Enter("tilde", nil)
			effects.Consume(code)
			effects.Exit("tilde")
			return ok
		})
	}}
	digest := func(list any) string {
		parser := Parse(nil)
		if list != nil {
			parser.Constructs.Get("text").(*Object).Set("126", list)
		}
		return digestOf(*Postprocess(parser.Document(nil).Write(Preprocess()("a~b ~", "", true))))
	}
	want := digest(micromarkutiltypes.NewArray(tilde))
	if want == digest(nil) {
		t.Fatal("the construct changes nothing")
	}
	for i, list := range []any{[]any{tilde}, []*Construct{tilde}} {
		if got := digest(list); got != want {
			t.Errorf("list %d: digest %s, want %s", i, got, want)
		}
	}
}

func TestParityInterrupt(t *testing.T) {
	e, c := micromarkspec.LoadParse(t)
	if len(e.Interrupt) != len(c.Interrupt) {
		t.Fatalf("%d recorded, %d cases", len(e.Interrupt), len(c.Interrupt))
	}
	code := func(c Code) any {
		if c.IsNull() {
			return nil
		}
		return c.Value()
	}
	for i, doc := range c.Interrupt {
		log := []any{}
		pin := &Construct{Name: "pin", Tokenize: func(self *TokenizeContext, effects *Effects, ok, nok State) State {
			var start, inside State
			start = newState("start", func(c Code) State {
				log = append(log, []any{"start", self.Interrupt, code(c), code(self.Previous), len(*self.Events)})
				effects.Enter("pin", nil)
				effects.Consume(c)
				log = append(log, []any{"consumed", self.Interrupt, code(self.Previous), len(*self.Events)})
				return inside
			})
			inside = newState("inside", func(c Code) State {
				if c == symbol.Codes.Eof || micromarkutilcharacter.MarkdownLineEnding(c) {
					effects.Exit("pin")
					log = append(log, []any{"end", self.Interrupt, code(c), code(self.Previous), len(*self.Events)})
					return ok.Fn(c)
				}
				effects.Consume(c)
				return inside
			})
			return start
		}}
		got := digestOf(events(doc, &ParseOptions{Extensions: []*Extension{extension("flow", "64", pin)}}))
		if got != e.Interrupt[i].Events {
			t.Errorf("interrupt %d %q: digest %s, want %s", i, doc, got, e.Interrupt[i].Events)
		}
		gotLog, _ := json.Marshal(log)
		if !micromarkspec.SameJSONText(gotLog, e.Interrupt[i].Log) {
			t.Errorf("interrupt %d %q:\n got %s\nwant %s", i, doc, gotLog, e.Interrupt[i].Log)
		}
	}
}

// captureDebug turns micromark's debug lines on, without date or colors, into lines, until the returned function
// puts everything back.
func captureDebug(lines *[]string) func() {
	previousLog, previousColors := mmDebug.Log, mmDebug.UseColors
	previousHide, hadHide := debug.InspectOpts["hideDate"]
	previousNamespaces := debug.Disable()
	debug.Enable("micromark")
	debug.InspectOpts["hideDate"] = true
	mmDebug.UseColors = false
	mmDebug.Log = func(line string) { *lines = append(*lines, line) }
	return func() {
		mmDebug.Log, mmDebug.UseColors = previousLog, previousColors
		if hadHide {
			debug.InspectOpts["hideDate"] = previousHide
		} else {
			delete(debug.InspectOpts, "hideDate")
		}
		debug.Enable(previousNamespaces)
	}
}

func TestParityDebug(t *testing.T) {
	e, c := micromarkspec.LoadParse(t)
	var lines []string
	defer captureDebug(&lines)()
	check := func(what, doc string, want [2]json.RawMessage) {
		lines = lines[:0]
		events(doc, nil)
		if !devlop.Development {
			// The default build has no debug lines.
			if len(lines) != 0 {
				t.Errorf("%s %q: the default build wrote %d debug lines", what, doc, len(lines))
			}
			return
		}
		var n int
		var h string
		if json.Unmarshal(want[0], &n) != nil || json.Unmarshal(want[1], &h) != nil {
			t.Fatalf("%s: bad recording %s", what, want)
		}
		if got := micromarkspec.Hash(strings.Join(lines, "\n")); len(lines) != n || got != h {
			t.Errorf("%s %q: %d debug lines with hash %s, want %d with %s", what, doc, len(lines), got, n, h)
		}
	}
	if len(e.DebugCorpus) != len(c.Corpus) || len(e.DebugRandom) != len(e.RandomDocs) {
		t.Fatalf("debug recordings: %d and %d", len(e.DebugCorpus), len(e.DebugRandom))
	}
	for i, doc := range c.Corpus {
		check(fmt.Sprintf("corpus %d", i), doc, e.DebugCorpus[i])
	}
	for i, doc := range e.RandomDocs {
		check(fmt.Sprintf("random %d", i), doc, e.DebugRandom[i])
	}
}
