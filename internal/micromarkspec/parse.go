package micromarkspec

import (
	"bytes"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"os"
	"strconv"
	"strings"
	"testing"

	"github.com/gav4you/npmgo/internal/jsvalue"
	"github.com/gav4you/npmgo/pkgs/devlop"
	micromarkutiltypes "github.com/gav4you/npmgo/pkgs/micromark-util-types"
)

// Parse is parity/micromark-parse/expected.json, the recording of parity/oracle_micromark_parse.cjs.
type Parse struct {
	Packages     map[string]string
	RecordedWith struct{ Node string }

	Constructs          json.RawMessage
	Corpus              []Events
	DevelopmentTexts    [][3]json.RawMessage
	DevelopmentExpanded [][2]json.RawMessage
	DevelopmentCounts   [][3]json.RawMessage
	CorpusRaw           []string
	RandomDocs          []string
	Random              []string
	Disable             [][]string
	DisableSome         [][]string
	Extensions          [][]string
	NeverReturns        []string
	Streams             []Stream
	Preprocess          [][]Chunks
	DecodeInput         []string `json:"decodeInputs"`
	Decode              []json.RawMessage
	Interrupt           []struct {
		Log    json.RawMessage
		Events string
	}
	DevelopmentHashes struct {
		CorpusRaw   [][2]json.RawMessage
		Random      [][2]json.RawMessage
		Disable     [][3]json.RawMessage
		DisableSome [][3]json.RawMessage
		Extensions  [][3]json.RawMessage
		Streams     [][3]json.RawMessage
		Interrupt   [][2]json.RawMessage
	}
	Misuse      []Misuse
	DebugCorpus [][2]json.RawMessage
	DebugRandom [][2]json.RawMessage
}

// Events is what the oracle's eventLines records of a list of events (see Describe).
type Events struct {
	Lines    []string
	Texts    []string
	Expanded [][2]json.RawMessage
	Counts   []string
}

// Stream is a corpus document written in parts: the split points in UTF-16 code units and the hash of the events,
// then the split points in UTF-8 bytes and the hash.
type Stream struct {
	Units     []int
	UnitsHash string
	Bytes     []int
	BytesHash string
}

func (s *Stream) UnmarshalJSON(b []byte) error {
	var raw [4]json.RawMessage
	if err := json.Unmarshal(b, &raw); err != nil {
		return err
	}
	for i, v := range []any{&s.Units, &s.UnitsHash, &s.Bytes, &s.BytesHash} {
		if err := json.Unmarshal(raw[i], v); err != nil {
			return err
		}
	}
	return nil
}

// Chunks is the outcome of a preprocess call: the chunks ({"r": [...]}, each a number, null or a string) or the error
// ({"t": [name, message]}).
type Chunks struct {
	R []json.RawMessage
	T []string
}

// Misuse is the outcome of a misuse of the API under the default build and under the development one: {"r": value},
// {"t": [name, message]} or "never returns".
type Misuse struct {
	Name                 string
	Default, Development json.RawMessage
}

func (m *Misuse) UnmarshalJSON(b []byte) error {
	var raw [3]json.RawMessage
	if err := json.Unmarshal(b, &raw); err != nil {
		return err
	}
	if err := json.Unmarshal(raw[0], &m.Name); err != nil {
		return err
	}
	m.Default, m.Development = raw[1], raw[2]
	return nil
}

// ParseCases is parity/micromark-parse/cases.json.
type ParseCases struct {
	// Corpus is the corpus's documents, in the order of the file (groups, then documents), and Groups the group of
	// each (read apart: the corpus is an object, whose order a Go map does not keep).
	Corpus     []string `json:"-"`
	Groups     []string `json:"-"`
	Disable    [][]string
	Preprocess [][]PreprocessCall
	Misuse     []string
	Interrupt  []string
	// DisableSome are configurations over chosen documents, and NeverReturns the calls that never return.
	DisableSome []struct {
		Names []string
		Docs  []string
	}
	NeverReturns []struct {
		Names []string
		Doc   string
	}
	// Extensions are named test extensions (which the tests build as the oracle does) over chosen documents.
	Extensions []struct {
		Name string
		Docs []string
	}
}

// PreprocessCall is a call of a preprocess program: the value ({"s": string}, {"b": hex}, {"u": true} for undefined
// or {"n": number}), the encoding (nil for undefined) and end.
type PreprocessCall struct {
	Value    map[string]json.RawMessage
	Encoding *string
	End      bool
}

func (c *PreprocessCall) UnmarshalJSON(b []byte) error {
	var raw [3]json.RawMessage
	if err := json.Unmarshal(b, &raw); err != nil {
		return err
	}
	for i, v := range []any{&c.Value, &c.Encoding, &c.End} {
		if err := json.Unmarshal(raw[i], v); err != nil {
			return err
		}
	}
	return nil
}

// LoadParse reads the recording and the cases, from a test of a package in pkgs/.
func LoadParse(t *testing.T) (*Parse, *ParseCases) {
	t.Helper()
	var e Parse
	raw, err := os.ReadFile("../../parity/micromark-parse/expected.json")
	if err != nil {
		t.Fatal(err)
	}
	if err := json.Unmarshal(raw, &e); err != nil {
		t.Fatalf("expected.json: %v", err)
	}
	if e.RecordedWith.Node != "v25.9.0" {
		t.Fatalf("recorded with Node %s, want v25.9.0", e.RecordedWith.Node)
	}

	raw, err = os.ReadFile("../../parity/micromark-parse/cases.json")
	if err != nil {
		t.Fatal(err)
	}
	var c ParseCases
	if err := json.Unmarshal(raw, &c); err != nil {
		t.Fatalf("cases.json: %v", err)
	}
	var top struct{ Corpus json.RawMessage }
	if err := json.Unmarshal(raw, &top); err != nil {
		t.Fatalf("cases.json: %v", err)
	}
	// The corpus is an object of groups: read in the file's order, which a Go map does not keep.
	dec := json.NewDecoder(bytes.NewReader(top.Corpus))
	if tok, err := dec.Token(); err != nil || tok != json.Delim('{') {
		t.Fatalf("cases.json corpus: %v %v", tok, err)
	}
	for dec.More() {
		tok, err := dec.Token()
		if err != nil {
			t.Fatal(err)
		}
		var docs []string
		if err := dec.Decode(&docs); err != nil {
			t.Fatalf("cases.json corpus %v: %v", tok, err)
		}
		for range docs {
			c.Groups = append(c.Groups, tok.(string))
		}
		c.Corpus = append(c.Corpus, docs...)
	}
	if devlop.Development {
		e.applyDevelopment(t)
	}
	return &e, &c
}

// applyDevelopment puts the development build's texts and hashes in place of the default build's where they differ
// (see the oracle: the development build's sliceSerialize asserts where the default one slices).
func (e *Parse) applyDevelopment(t *testing.T) {
	t.Helper()
	index := func(raw json.RawMessage) int {
		var i int
		if err := json.Unmarshal(raw, &i); err != nil {
			t.Fatal(err)
		}
		return i
	}
	text := func(raw json.RawMessage) string {
		var s string
		if err := json.Unmarshal(raw, &s); err != nil {
			t.Fatal(err)
		}
		return s
	}
	for _, x := range e.DevelopmentTexts {
		e.Corpus[index(x[0])].Texts[index(x[1])] = text(x[2])
	}
	for _, x := range e.DevelopmentExpanded {
		var expanded [][2]json.RawMessage
		if err := json.Unmarshal(x[1], &expanded); err != nil {
			t.Fatal(err)
		}
		e.Corpus[index(x[0])].Expanded = expanded
	}
	for _, x := range e.DevelopmentCounts {
		e.Corpus[index(x[0])].Counts[index(x[1])] = text(x[2])
	}
	for _, x := range e.DevelopmentHashes.CorpusRaw {
		e.CorpusRaw[index(x[0])] = text(x[1])
	}
	for _, x := range e.DevelopmentHashes.Random {
		e.Random[index(x[0])] = text(x[1])
	}
	for _, x := range e.DevelopmentHashes.Disable {
		e.Disable[index(x[0])][index(x[1])] = text(x[2])
	}
	for _, x := range e.DevelopmentHashes.DisableSome {
		e.DisableSome[index(x[0])][index(x[1])] = text(x[2])
	}
	for _, x := range e.DevelopmentHashes.Extensions {
		e.Extensions[index(x[0])][index(x[1])] = text(x[2])
	}
	for _, x := range e.DevelopmentHashes.Streams {
		s := &e.Streams[index(x[0])]
		s.UnitsHash, s.BytesHash = text(x[1]), text(x[2])
	}
	for _, x := range e.DevelopmentHashes.Interrupt {
		e.Interrupt[index(x[0])].Events = text(x[1])
	}
}

// MicromarkVersions are the packages that load when micromark runs (20 under the default export condition; devlop,
// dequal, debug, ms and micromark-util-symbol besides under the development one), each at the version the ports
// translate: what the recordings of the parse and the compile oracles must be of.
var MicromarkVersions = map[string]string{
	"micromark":                                         "4.0.2",
	"micromark-core-commonmark":                         "2.0.3",
	"micromark-factory-destination":                     "2.0.1",
	"micromark-factory-label":                           "2.0.1",
	"micromark-factory-space":                           "2.0.1",
	"micromark-factory-title":                           "2.0.1",
	"micromark-factory-whitespace":                      "2.0.1",
	"micromark-util-character":                          "2.1.1",
	"micromark-util-chunked":                            "2.0.1",
	"micromark-util-classify-character":                 "2.0.1",
	"micromark-util-combine-extensions":                 "2.0.1",
	"micromark-util-decode-numeric-character-reference": "2.0.2",
	"micromark-util-encode":                             "2.0.1",
	"micromark-util-html-tag-name":                      "2.0.1",
	"micromark-util-normalize-identifier":               "2.0.1",
	"micromark-util-resolve-all":                        "2.0.1",
	"micromark-util-sanitize-uri":                       "2.0.1",
	"micromark-util-subtokenize":                        "2.1.0",
	"micromark-util-symbol":                             "2.0.1",
	"decode-named-character-reference":                  "1.3.0",
	"character-entities":                                "2.0.2",
	"devlop":                                            "1.1.0",
	"dequal":                                            "2.0.3",
	"debug":                                             "4.4.3",
	"ms":                                                "2.1.3",
}

// CheckVersion fails unless the recording is of package name at version.
func (e *Parse) CheckVersion(t *testing.T, name, version string) {
	t.Helper()
	if got := e.Packages[name]; got != version {
		t.Fatalf("the recording is of %s %q, want %s", name, got, version)
	}
}

// Described is what the oracle's eventLines records of a list of events: for an enter, the line "e <token> <type>
// <start> <end> <contentType|-> <flags|-> <context>", and for an exit, "x <token> <context>", with tokens and contexts
// numbered in the order they first appear; the text of each enter's token (SliceSerialize of the event's context, or
// "!" and the message of the JavaScript error it panics with); the texts with tabs expanded where they differ, as
// [index, text]; and the number of chunks of each enter's token (SliceStream's length, or "!" and the message).
type Described struct {
	Lines    []string
	Texts    []string
	Expanded [][2]any
	Counts   []string
}

// Describe describes events as the oracle's eventLines does.
func Describe(events []*micromarkutiltypes.Event) Described {
	d := Described{Lines: []string{}, Texts: []string{}, Expanded: [][2]any{}, Counts: []string{}}
	tokens := map[*micromarkutiltypes.Token]int{}
	contexts := map[*micromarkutiltypes.TokenizeContext]int{}
	tokenID := func(v *micromarkutiltypes.Token) int {
		if _, ok := tokens[v]; !ok {
			tokens[v] = len(tokens)
		}
		return tokens[v]
	}
	contextID := func(v *micromarkutiltypes.TokenizeContext) int {
		if _, ok := contexts[v]; !ok {
			contexts[v] = len(contexts)
		}
		return contexts[v]
	}
	for _, event := range events {
		token := event.Token
		t := tokenID(token)
		c := contextID(event.Context)
		if event.Kind != "enter" {
			d.Lines = append(d.Lines, fmt.Sprintf("x %d %d", t, c))
			continue
		}
		var flags strings.Builder
		for _, f := range []struct {
			on     bool
			letter byte
		}{
			{token.Container, 'C'}, {token.Open, 'O'}, {token.Close, 'X'}, {token.Loose, 'L'}, {token.Inactive, 'I'},
			{token.Balanced, 'B'}, {token.IsInFirstContentOfListItem, 'F'}, {token.ContentTypeTextTrailing, 'T'},
			{token.Tokenizer != nil, 'K'}, {token.Previous != nil, 'P'}, {token.Next != nil, 'N'},
		} {
			if f.on {
				flags.WriteByte(f.letter)
			}
		}
		contentType, flagText := token.ContentType, flags.String()
		if contentType == "" {
			contentType = "-"
		}
		if flagText == "" {
			flagText = "-"
		}
		d.Lines = append(d.Lines, fmt.Sprintf("e %d %s %s %s %s %s %d", t, token.Type, point(token.Start),
			point(token.End), contentType, flagText, c))
		var text, wide string
		if message, failed := jsError(func() {
			text, wide = event.Context.SliceSerialize(token, false), event.Context.SliceSerialize(token, true)
		}); failed {
			text, wide = "!"+message, "!"+message
		}
		if wide != text {
			d.Expanded = append(d.Expanded, [2]any{len(d.Texts), wide})
		}
		d.Texts = append(d.Texts, text)
		var count string
		if message, failed := jsError(func() {
			count = strconv.Itoa(len(event.Context.SliceStream(token)))
		}); failed {
			count = "!" + message
		}
		d.Counts = append(d.Counts, count)
	}
	return d
}

// point is a point as a line of the recording: line:column:offset:_index:_bufferIndex, or "none" for a token's end
// before it is exited (a real point is on line 1 or later).
func point(p micromarkutiltypes.Point) string {
	if p.Line == 0 {
		return "none"
	}
	return fmt.Sprintf("%d:%d:%d:%d:%d", p.Line, p.Column, p.Offset, p.Index, p.BufferIndex)
}

// jsError runs f, and returns the message of the JavaScript error it panics with (a TypeError, a RangeError or
// devlop's AssertionError); any other panic goes on.
func jsError(f func()) (message string, failed bool) {
	defer func() {
		if r := recover(); r != nil {
			switch e := r.(type) {
			case *jsvalue.TypeError:
				message = e.Message
			case *jsvalue.RangeError:
				message = e.Message
			case *devlop.AssertionError:
				message = e.Message
			default:
				panic(r)
			}
			failed = true
		}
	}()
	f()
	return "", false
}

// Digest is the oracle's digest: the first 16 hexadecimal digits of the SHA-256 of the lines, then each text as its
// length (UTF-16 code units), a colon and the text, then each expanded text the same way after its index, then the
// numbers of chunks, all joined with line feeds (an empty line between the parts).
func (d Described) Digest() string {
	parts := append([]string{}, d.Lines...)
	parts = append(parts, "")
	for _, text := range d.Texts {
		parts = append(parts, fmt.Sprintf("%d:%s", jsvalue.Len16(text), text))
	}
	parts = append(parts, "")
	for _, x := range d.Expanded {
		text := x[1].(string)
		parts = append(parts, fmt.Sprintf("%d %d:%s", x[0].(int), jsvalue.Len16(text), text))
	}
	parts = append(parts, "")
	parts = append(parts, d.Counts...)
	return Hash(strings.Join(parts, "\n"))
}

// Value is what the oracle records of the events as a value (a misuse's result): its eventLines.
func (d Described) Value() map[string]any {
	return map[string]any{"lines": d.Lines, "texts": d.Texts, "expanded": d.Expanded, "counts": d.Counts}
}

// Hash is the oracle's sha: the first 16 hexadecimal digits of the SHA-256 of s.
func Hash(s string) string {
	sum := sha256.Sum256([]byte(s))
	return hex.EncodeToString(sum[:])[:16]
}

// SameEvents reports where the described events differ from the recorded ones ("" when they are the same).
func SameEvents(want Events, got Described) string {
	for _, part := range []struct {
		name      string
		want, got []string
	}{{"event", want.Lines, got.Lines}, {"text", want.Texts, got.Texts}, {"chunk count", want.Counts, got.Counts}} {
		for i := 0; i < max(len(part.want), len(part.got)); i++ {
			var w, g string
			if i < len(part.want) {
				w = part.want[i]
			}
			if i < len(part.got) {
				g = part.got[i]
			}
			if i >= len(part.want) || i >= len(part.got) || w != g {
				return fmt.Sprintf("%s %d: got %q, want %q", part.name, i, g, w)
			}
		}
	}
	gotJSON, _ := json.Marshal(got.Expanded)
	wantJSON, _ := json.Marshal(want.Expanded)
	if len(want.Expanded) == 0 {
		wantJSON = []byte("[]")
	}
	if !SameJSONText(gotJSON, wantJSON) {
		return fmt.Sprintf("expanded texts: got %s, want %s", gotJSON, wantJSON)
	}
	return ""
}

// SameJSONText reports whether two JSON texts are the same value.
func SameJSONText(a, b []byte) bool {
	var x, y any
	if json.Unmarshal(a, &x) != nil || json.Unmarshal(b, &y) != nil {
		return false
	}
	p, _ := json.Marshal(x)
	q, _ := json.Marshal(y)
	return bytes.Equal(p, q)
}
