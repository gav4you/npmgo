package mdastutiltomarkdown

import (
	"encoding/json"
	"fmt"
	"strings"
	"testing"

	"github.com/gav4you/npmgo/internal/js"
	"github.com/gav4you/npmgo/internal/jsvalue"
	"github.com/gav4you/npmgo/internal/micromarkspec"
	"github.com/gav4you/npmgo/internal/tomarkdownspec"
	mdastutilfrommarkdown "github.com/gav4you/npmgo/pkgs/mdast-util-from-markdown"
)

// TestParityVersions checks the recording is of mdast-util-to-markdown 2.1.2 and the packages it loads, made with Node
// v25.9.0.
func TestParityVersions(t *testing.T) {
	_, e := tomarkdownspec.Load(t)
	want := map[string]string{
		"zwitch":                        "2.0.4",
		"longest-streak":                "3.1.0",
		"mdast-util-phrasing":           "4.1.0",
		"mdast-util-to-markdown":        "2.1.2",
		"unist-util-is":                 "6.0.1",
		"unist-util-visit":              "5.1.0",
		"unist-util-visit-parents":      "6.0.2",
		"mdast-util-from-markdown":      "2.0.3",
		"mdast-util-to-string":          "4.0.0",
		"unist-util-stringify-position": "4.0.0",
		"micromark-util-decode-string":  "2.0.1",
	}
	for name, version := range micromarkspec.MicromarkVersions {
		want[name] = version
	}
	for name, version := range want {
		if got := e.Packages[name]; got != version {
			t.Errorf("recorded %s %q, want %q", name, got, version)
		}
	}
	if len(e.Packages) != len(want) {
		t.Errorf("the recording is of %d packages, want %d", len(e.Packages), len(want))
	}
	if e.RecordedWith.Node != "v25.9.0" {
		t.Errorf("recorded with Node %s", e.RecordedWith.Node)
	}
}

// TestParityExports checks the module's exports (toMarkdown and defaultHandlers) and the default handlers: their
// names, that break and hardBreak are one function, and which have a peek.
func TestParityExports(t *testing.T) {
	_, e := tomarkdownspec.Load(t)
	want := []any{
		[]any{"defaultHandlers", "object", nil},
		[]any{"toMarkdown", "function", []any{2.0, "toMarkdown"}},
	}
	if !tomarkdownspec.Same(want, e.Exports["mdast-util-to-markdown"]) {
		t.Errorf("exports: recorded %s", e.Exports["mdast-util-to-markdown"])
	}
	var handlers [][]any
	tomarkdownspec.Decode(e.Exports["defaultHandlers"], &handlers)
	if len(handlers) != len(DefaultHandlers) {
		t.Fatalf("%d default handlers recorded, %d here", len(handlers), len(DefaultHandlers))
	}
	for _, h := range handlers {
		key := h[0].(string)
		handler, ok := DefaultHandlers[key]
		if !ok {
			t.Errorf("no default handler %s", key)
			continue
		}
		if h[1] != "function" {
			t.Errorf("%s: recorded %v", key, h)
		}
		if peek := h[4].(bool); peek != (handler.Peek != nil) {
			t.Errorf("%s: recorded peek %v", key, peek)
		}
		if name := h[2].(string); (name == "hardBreak") != (handler == hardBreakHandler) {
			t.Errorf("%s: recorded the function %s", key, name)
		}
	}
}

// corpus is the documents of micromark's corpus, in the oracle's order.
func corpus(t *testing.T) []string {
	_, c := micromarkspec.LoadParse(t)
	return c.Corpus
}

// jsonString is JSON.stringify(s) for a string of the port: its UTF-16 code units, with JSON's escapes, and a lone
// surrogate as \u and its lower-case hexadecimal digits.
func jsonString(s string) string {
	var b strings.Builder
	b.WriteByte('"')
	u := units(s)
	for i := 0; i < len(u); i++ {
		c := u[i]
		switch {
		case c == '"':
			b.WriteString(`\"`)
		case c == '\\':
			b.WriteString(`\\`)
		case c == '\b':
			b.WriteString(`\b`)
		case c == '\f':
			b.WriteString(`\f`)
		case c == '\n':
			b.WriteString(`\n`)
		case c == '\r':
			b.WriteString(`\r`)
		case c == '\t':
			b.WriteString(`\t`)
		case c < 0x20:
			fmt.Fprintf(&b, `\u%04x`, c)
		case c >= 0xD800 && c <= 0xDBFF && i+1 < len(u) && u[i+1] >= 0xDC00 && u[i+1] <= 0xDFFF:
			b.WriteString(fromUnits(u[i : i+2]))
			i++
		case c >= 0xD800 && c <= 0xDFFF:
			fmt.Fprintf(&b, `\u%04x`, c)
		default:
			b.WriteString(fromUnits(u[i : i+1]))
		}
	}
	b.WriteByte('"')
	return b.String()
}

// markdownJSON is JSON.stringify of what the oracle's markdown(tree, options) gives: the markdown (a string of the
// port), or {"t": [name, message]}.
func markdownJSON(tree any, options *Options) (out string) {
	defer func() {
		if r := recover(); r != nil {
			e := tomarkdownspec.ErrorOf(r)
			out = `{"t":[` + jsonString(e[0].(string)) + "," + jsonString(e[1].(string)) + "]}"
		}
	}()
	result := serialize(tree, options)
	s, ok := result.(string)
	if !ok {
		tomarkdownspec.Fail("a markdown that is no string")
	}
	return jsonString(s)
}

// plainOptions builds options without scripts.
func plainOptions(raw json.RawMessage) *Options {
	r := &runner{kase: &tomarkdownspec.Case{Name: "options"}, st: tomarkdownspec.NewState()}
	return r.optionsOf(raw)
}

// TestParityCorpus checks the markdown of each document of micromark's corpus, parsed by mdast-util-from-markdown, under
// each option set: the markdown itself for the sets that record it, its hash for the others.
func TestParityCorpus(t *testing.T) {
	c, e := tomarkdownspec.Load(t)
	docs := corpus(t)
	for i, set := range c.OptionSets {
		if len(docs) != len(e.Corpus[i]) || len(docs) == 0 {
			t.Fatalf("option set %d: %d documents, %d recorded", i, len(docs), len(e.Corpus[i]))
		}
		options := plainOptions(set.Options)
		for j, doc := range docs {
			got := markdownJSON(mdastutilfrommarkdown.FromMarkdown(doc, nil), options)
			if set.Full {
				if want := string(tomarkdownspec.Record(e.Corpus[i][j])); got != want {
					t.Errorf("set %d %q:\n got %s\nwant %s", i, doc, got, want)
				}
				continue
			}
			var want string
			tomarkdownspec.Decode(e.Corpus[i][j], &want)
			if hash := tomarkdownspec.Hash(got); hash != want {
				t.Errorf("set %d %q: %s, recorded %s (%s)", i, doc, hash, want, got)
			}
		}
	}
}

// TestParityRandom checks the hash of the markdown of each of micromark's random documents, under each of the random
// option sets.
func TestParityRandom(t *testing.T) {
	c, e := tomarkdownspec.Load(t)
	p, _ := micromarkspec.LoadParse(t)
	items := make([]any, len(p.RandomDocs))
	for i, doc := range p.RandomDocs {
		items[i] = doc
	}
	docs, _ := jsvalue.JSONStringify(jsvalue.NewArray(items...))
	if got := tomarkdownspec.Hash(docs); got != e.RandomDocs {
		t.Fatalf("the random documents hash to %s, recorded %s", got, e.RandomDocs)
	}
	for i, set := range c.RandomOptionSets {
		if len(p.RandomDocs) != len(e.Random[i]) {
			t.Fatalf("%d documents, %d recorded", len(p.RandomDocs), len(e.Random[i]))
		}
		options := plainOptions(set)
		for j, doc := range p.RandomDocs {
			got := markdownJSON(mdastutilfrommarkdown.FromMarkdown(doc, nil), options)
			if hash := tomarkdownspec.Hash(got); hash != e.Random[i][j] {
				t.Errorf("set %d %q: %s, recorded %s (%s)", i, doc, hash, e.Random[i][j], got)
			}
		}
	}
}

// TestParityCases runs the cases of toMarkdown: trees of every kind, options of every kind, scripted handlers, peeks,
// join and map functions, unsafe patterns and extensions, hosts that log what is asked of them.
func TestParityCases(t *testing.T) {
	c, e := tomarkdownspec.Load(t)
	for i := range c.Cases {
		kase := &c.Cases[i]
		got := runCase(kase)
		if want := recorded(tomarkdownspec.Record(e.Cases[i][1])); !tomarkdownspec.Same(got, want) {
			t.Errorf("%s:\n got %s\nwant %s", kase.Name, tomarkdownspec.JSON(got), want)
		}
	}
}

// TestMarked checks the comparison itself: a lone surrogate of the port and the escape the oracle writes for it are the
// same marker, another surrogate and U+FFFD are not, and the two halves of a pair are the character.
func TestMarked(t *testing.T) {
	high, low := "\xed\xa0\xbd", "\xed\xb8\x80"
	record := func(s string) any {
		var v any
		tomarkdownspec.Decode(recorded(json.RawMessage(s)), &v)
		return v
	}
	if got := marked("a" + high + "b"); got != record(`"a\ud83db"`) || got == record(`"a\ude00b"`) || got == record(`"a\ufffdb"`) || got == "a\uFFFDb" {
		t.Errorf("a lone high surrogate: %q", got)
	}
	if got := marked(low); got != record(`"\uDE00"`) || got == record(`"\ud83d"`) {
		t.Errorf("a lone low surrogate: %q", got)
	}
	if got := marked(high + low + low); got != record(`"\ud83d\ude00\ude00"`) || got != "\U0001F600"+marked(low) {
		t.Errorf("a pair and a lone low surrogate: %q", got)
	}
	// An escaped backslash before "ud83d" is no escape of a surrogate.
	if got := record(`"a\\ud83d"`); got != `a\ud83d` {
		t.Errorf("an escaped backslash: %q", got)
	}
}

// TestParityStaleLastIndex checks the cases after which the original left an expression of a default unsafe pattern
// with a lastIndex that is not 0 (the oracle sets it back): the port's searches always start at the beginning (see
// the limits), so a case that does it is one the recording must say.
func TestParityStaleLastIndex(t *testing.T) {
	_, e := tomarkdownspec.Load(t)
	want := []string{"inline code array with a line ending"}
	if fmt.Sprint(e.StaleLastIndex) != fmt.Sprint(want) {
		t.Errorf("recorded %q, want %q", e.StaleLastIndex, want)
	}
}

// TestParityStaleEol checks the cases after which the original left the expression of indentLines, its module's own,
// with a lastIndex that is not 0 (the oracle sets it back): the port keeps that lastIndex in the state of one call
// (see the limits), so a case that does it is one the recording must say. The case after it indents a value whose
// first line ending is before that lastIndex: recorded without the oracle's reset, it would not be what the port
// gives.
func TestParityStaleEol(t *testing.T) {
	c, e := tomarkdownspec.Load(t)
	want := []string{"state indent left in the middle of a value"}
	if fmt.Sprint(e.StaleEol) != fmt.Sprint(want) {
		t.Errorf("recorded %q, want %q", e.StaleEol, want)
	}
	for i := range c.Cases {
		if c.Cases[i].Name == want[0] && (i+1 >= len(c.Cases) || c.Cases[i+1].Name != "state indent after a value left in the middle") {
			t.Errorf("the case after %q is not the one that indents a short first line", want[0])
		}
	}
}

// TestCasesNamed checks that the case names are unique, so that a failure names one case.
func TestCasesNamed(t *testing.T) {
	c, _ := tomarkdownspec.Load(t)
	seen := map[string]bool{}
	for _, kase := range c.Cases {
		if seen[kase.Name] || strings.TrimSpace(kase.Name) == "" {
			t.Errorf("case name %q", kase.Name)
		}
		seen[kase.Name] = true
	}
}

// runCase runs a case of toMarkdown and returns its record.
func runCase(kase *tomarkdownspec.Case) map[string]any {
	r := &runner{kase: kase, st: tomarkdownspec.NewState()}
	out := map[string]any{}
	func() {
		defer func() {
			if rec := recover(); rec != nil {
				out["throw"] = normalized(tomarkdownspec.ErrorOf(rec))
			}
		}()
		for _, v := range kase.Vals {
			r.st.Build(v)
		}
		tree := r.st.Build(kase.Tree)
		var options *Options
		if kase.Options != nil {
			options = r.optionsOf(kase.Options)
		}
		out["ret"] = normalized(r.st.Describe(serialize(tree, options)))
	}()
	if !kase.Overflow {
		out["log"] = normalized(r.st.Entries())
	}
	return out
}

// The markers around the four hexadecimal digits of a lone surrogate (U+E000 and U+E001, which no case holds).
const (
	markOpen  = "\xee\x80\x80"
	markClose = "\xee\x80\x81"
)

// marked is a string of the port as it is compared with a record: each lone surrogate, which JSON cannot hold (Go's
// decoder makes U+FFFD of any, so that the port's surrogate, another surrogate and a real U+FFFD would all compare as
// the same), is written as a marker, its four hexadecimal digits in lower case and a marker; the two halves of a pair
// side by side are the character, and everything else is kept.
func marked(s string) string {
	if !strings.Contains(s, "\xed") {
		return s
	}
	var b strings.Builder
	u := units(s)
	for i := 0; i < len(u); i++ {
		c := u[i]
		switch {
		case c >= 0xD800 && c <= 0xDBFF && i+1 < len(u) && u[i+1] >= 0xDC00 && u[i+1] <= 0xDFFF:
			b.WriteString(fromUnits(u[i : i+2]))
			i++
		case c >= 0xD800 && c <= 0xDFFF:
			fmt.Fprintf(&b, "%s%04x%s", markOpen, c, markClose)
		default:
			b.WriteString(fromUnits(u[i : i+1]))
		}
	}
	return b.String()
}

// recorded is a record of the oracle with each lone surrogate rewritten as marked writes it. JSON.stringify writes a
// lone surrogate as an escape (\ud83d) and a pair as its character; an escaped high surrogate right before an escaped
// low one is a pair all the same, and is left to the decoder.
func recorded(raw json.RawMessage) json.RawMessage {
	surrogate := func(i int) (high, ok bool) {
		if i+5 >= len(raw) || raw[i] != '\\' || raw[i+1] != 'u' || (raw[i+2] != 'd' && raw[i+2] != 'D') {
			return false, false
		}
		switch raw[i+3] {
		case '8', '9', 'a', 'b', 'A', 'B':
			return true, true
		case 'c', 'd', 'e', 'f', 'C', 'D', 'E', 'F':
			return false, true
		}
		return false, false
	}
	var b strings.Builder
	for i := 0; i < len(raw); i++ {
		if raw[i] != '\\' || i+1 >= len(raw) {
			b.WriteByte(raw[i])
			continue
		}
		high, ok := surrogate(i)
		if !ok {
			// Another escape: its two characters, so that an escaped backslash does not start one.
			b.Write(raw[i : i+2])
			i++
			continue
		}
		if low, ok := surrogate(i + 6); high && ok && !low {
			b.Write(raw[i : i+12])
			i += 11
			continue
		}
		b.WriteString(markOpen + strings.ToLower(string(raw[i+2:i+6])) + markClose)
		i += 5
	}
	return json.RawMessage(b.String())
}

// normalized is a described value with its strings as they are compared with a record (see marked).
func normalized(v any) any {
	switch x := v.(type) {
	case string:
		return marked(x)
	case []any:
		out := make([]any, len(x))
		for i, item := range x {
			out[i] = normalized(item)
		}
		return out
	case map[string]any:
		out := map[string]any{}
		for k, item := range x {
			out[k] = normalized(item)
		}
		return out
	}
	return v
}

// runner runs the scripts of a case.
type runner struct {
	kase *tomarkdownspec.Case
	st   *tomarkdownspec.State
}

// script is a script of the case.
type script struct {
	Ops    []json.RawMessage
	Ret    json.RawMessage
	Prefix string
	Nested []json.RawMessage
}

func (r *runner) script(id string) *script {
	raw, ok := r.kase.Scripts[id]
	if !ok {
		tomarkdownspec.Fail(r.kase.Name + ": no script " + id)
	}
	var s script
	tomarkdownspec.Decode(raw, &s)
	return &s
}

// present is a value of the options language: a built value, null being a typed nil (an option that is there, and
// null) where nil means that the option is not there.
func present(v any) any {
	if v == nil {
		return (*jsvalue.Object)(nil)
	}
	return v
}

// optionsOf builds options from their spec (see internal/tomarkdownspec).
func (r *runner) optionsOf(raw json.RawMessage) *Options {
	if string(raw) == "null" {
		return nil
	}
	var spec map[string]json.RawMessage
	tomarkdownspec.Decode(raw, &spec)
	o := &Options{}
	for key, value := range spec {
		switch key {
		case "extensions":
			var list []json.RawMessage
			tomarkdownspec.Decode(value, &list)
			o.Extensions = []*Options{}
			for _, item := range list {
				o.Extensions = append(o.Extensions, r.optionsOf(item))
			}
		case "handlers":
			var handlers map[string]json.RawMessage
			tomarkdownspec.Decode(value, &handlers)
			o.Handlers = Handlers{}
			for typ, h := range handlers {
				o.Handlers[typ] = r.handlerOf(h)
			}
		case "join":
			var ids []*string
			tomarkdownspec.Decode(value, &ids)
			o.Join = []Join{}
			for _, id := range ids {
				if id == nil {
					o.Join = append(o.Join, nil)
				} else {
					o.Join = append(o.Join, r.joinOf(*id))
				}
			}
		case "unsafe":
			var list []json.RawMessage
			tomarkdownspec.Decode(value, &list)
			o.Unsafe = []*Unsafe{}
			for _, item := range list {
				o.Unsafe = append(o.Unsafe, r.patternOf(item))
			}
		default:
			found := false
			for _, name := range optionNames {
				if name == key {
					found = true
				}
			}
			if !found {
				tomarkdownspec.Fail("unknown option " + key)
			}
			*optionPointer(o, key) = present(r.st.Build(value))
		}
	}
	return o
}

// handlerOf builds a handler from its spec.
func (r *runner) handlerOf(raw json.RawMessage) *Handler {
	if string(raw) == "null" {
		return nil
	}
	var spec struct {
		H        *string `json:"h"`
		Peek     *string `json:"peek"`
		Default  *string `json:"default"`
		PeekOnly *string `json:"peekOnly"`
		Object   bool    `json:"object"`
	}
	tomarkdownspec.Decode(raw, &spec)
	switch {
	case spec.Default != nil:
		h, ok := DefaultHandlers[*spec.Default]
		if !ok {
			tomarkdownspec.Fail("no default " + *spec.Default)
		}
		return h
	case spec.PeekOnly != nil:
		return &Handler{Peek: r.scripted(*spec.PeekOnly, "p")}
	case spec.Object:
		return &Handler{}
	case spec.H == nil:
		tomarkdownspec.Fail("bad handler " + string(raw))
	}
	h := &Handler{Handle: r.scripted(*spec.H, "h")}
	if spec.Peek != nil {
		h.Peek = r.scripted(*spec.Peek, "p")
	}
	return h
}

// context is what a script runs with.
type context struct {
	node, parent any
	state        *State
	info         *Info
}

// scripted is a handler (kind "h") or a peek ("p") that logs [kind, id] and runs its script.
func (r *runner) scripted(id, kind string) Handle {
	s := r.script(id)
	return func(node, parent any, state *State, info *Info) any {
		r.st.Log(kind, id)
		return r.run(s, &context{node: node, parent: parent, state: state, info: info})
	}
}

// joinOf is a join function that logs ["j", id, left's type, right's type, parent's type] and runs its script.
func (r *runner) joinOf(id string) Join {
	s := r.script(id)
	return func(left, right, parent any, state *State) any {
		r.st.Log("j", id, r.st.Describe(get(left, "type")), r.st.Describe(get(right, "type")), r.st.Describe(get(parent, "type")))
		return r.run(s, &context{node: parent, parent: Undefined{}, state: state})
	}
}

// mapOf is a map function that logs ["m", id, line, index, blank] and returns its prefix and the line; with nested, for
// the line of its index it first calls state.IndentLines again and logs ["r", its result].
func (r *runner) mapOf(id string, state *State) Map {
	s := r.script(id)
	return func(line any, index int, blank bool) string {
		r.st.Log("m", id, r.st.Describe(line), float64(index), blank)
		var at float64 = -1
		if s.Nested != nil {
			tomarkdownspec.Decode(s.Nested[2], &at)
		}
		if s.Nested != nil && float64(index) == at {
			var nested string
			tomarkdownspec.Decode(s.Nested[1], &nested)
			value := r.st.Build(s.Nested[0])
			r.st.Log("r", r.st.Describe(state.indentLines(value, r.mapOf(nested, state))))
		}
		return concat(s.Prefix, line)
	}
}

// patternOf builds an unsafe pattern from its spec.
func (r *runner) patternOf(raw json.RawMessage) *Unsafe {
	if string(raw) == "null" {
		return nil
	}
	var spec map[string]json.RawMessage
	tomarkdownspec.Decode(raw, &spec)
	p := &Unsafe{}
	for key, value := range spec {
		switch key {
		case "character":
			tomarkdownspec.Decode(value, &p.Character)
		case "atBreak":
			tomarkdownspec.Decode(value, &p.AtBreak)
		case "before":
			p.Before = present(r.st.Build(value))
		case "after":
			p.After = present(r.st.Build(value))
		case "inConstruct", "notInConstruct":
			var v any
			tomarkdownspec.Decode(value, &v)
			var constructs any
			switch x := v.(type) {
			case string:
				constructs = x
			case []any:
				names := []string{}
				for _, n := range x {
					names = append(names, n.(string))
				}
				constructs = names
			case nil:
				constructs = nil
			default:
				tomarkdownspec.Fail("bad constructs " + string(value))
			}
			if key == "inConstruct" {
				p.InConstruct = constructs
			} else {
				p.NotInConstruct = constructs
			}
		default:
			tomarkdownspec.Fail("unknown pattern key " + key)
		}
	}
	return p
}

// infoOf is the info a script passes on: its own, or {before, after} with the tracking fields of the handler's.
func infoOf(raw json.RawMessage, ctx *context) *Info {
	if string(raw) == `"info"` {
		return ctx.info
	}
	var spec struct{ Before, After string }
	tomarkdownspec.Decode(raw, &spec)
	return &Info{SafeFields: SafeFields{Before: spec.Before, After: spec.After}, TrackFields: ctx.info.TrackFields}
}

// copyStrings is a copy of a stack, for the log.
func copyStrings(list []string) []any {
	out := []any{}
	for _, s := range list {
		out = append(out, s)
	}
	return out
}

// run runs the ops of a script and returns what its ret says (as parity/oracle_mdast_to_markdown.cjs's run).
func (r *runner) run(s *script, ctx *context) any {
	state := ctx.state
	var last any = Undefined{}
	exits := []func(){}
	for _, raw := range s.Ops {
		var op []json.RawMessage
		tomarkdownspec.Decode(raw, &op)
		var name string
		tomarkdownspec.Decode(op[0], &name)
		str := func(i int) string {
			var v string
			tomarkdownspec.Decode(op[i], &v)
			return v
		}
		num := func(i int) int {
			var v int
			tomarkdownspec.Decode(op[i], &v)
			return v
		}
		result := func(v any) {
			last = v
			r.st.Log("r", r.st.Describe(v))
		}
		switch name {
		case "type":
			r.st.Log("type", r.st.Describe(get(ctx.node, "type")))
		case "info":
			info := ctx.info
			r.st.Log("info", info.Before, info.After, float64(info.Now.Line), float64(info.Now.Column), float64(info.LineShift))
		case "state":
			if state.Stack == nil {
				panic(js.ReadError(Undefined{}, "slice"))
			}
			stack := copyStrings(*state.Stack)
			if state.IndexStack == nil {
				panic(js.ReadError(Undefined{}, "slice"))
			}
			indexStack := []any{}
			for _, i := range *state.IndexStack {
				indexStack = append(indexStack, float64(i))
			}
			var current, lastUsed, attention any
			if state.BulletCurrent != "" {
				current = state.BulletCurrent
			}
			if state.BulletLastUsed != "" {
				lastUsed = state.BulletLastUsed
			}
			if a := state.AttentionEncodeSurroundingInfo; a != nil {
				attention = []any{a.Before, a.After}
			}
			r.st.Log("state", stack, indexStack, current, lastUsed, attention)
		case "option":
			r.st.Log("option", str(1), r.st.Describe(option(state, str(1))))
		case "counts":
			r.st.Log("counts", float64(len(state.Unsafe)), float64(len(state.Join)))
		case "phrasing":
			result(state.containerPhrasing(ctx.node, infoOf(op[1], ctx)))
		case "flow":
			result(state.containerFlow(ctx.node, trackFields(ctx.info)))
		case "safe":
			value := r.st.Build(op[1])
			var config struct {
				Before, After string
				Encode        []string
			}
			tomarkdownspec.Decode(op[2], &config)
			result(state.safe(value, &SafeConfig{
				SafeFields: SafeFields{Before: config.Before, After: config.After},
				Encode:     config.Encode,
			}))
		case "enter":
			exits = append(exits, state.enter(str(1), "exit"))
		case "exit":
			exit := exits[len(exits)-1]
			exits = exits[:len(exits)-1]
			exit()
		case "indent":
			var value any
			if string(op[1]) == `"last"` {
				value = last
			} else {
				value = r.st.Build(op[1])
			}
			result(state.indentLines(value, r.mapOf(str(2), state)))
		case "assoc":
			result(state.associationId(ctx.node))
		case "handle":
			child := get(get(ctx.node, "children"), itoa(num(1)))
			result(state.handle(child, ctx.node, ctx.info))
		case "default":
			result(DefaultHandlers[str(1)].Handle(ctx.node, ctx.parent, state, ctx.info))
		case "defaultPeek":
			result(DefaultHandlers[str(1)].Peek(ctx.node, ctx.parent, state, ctx.info))
		case "track":
			tracker := state.createTracker(trackFields(ctx.info))
			var steps []json.RawMessage
			tomarkdownspec.Decode(op[1], &steps)
			for _, step := range steps {
				var v any
				tomarkdownspec.Decode(step, &v)
				if n, ok := v.(float64); ok {
					tracker.Shift(int(n))
				} else {
					r.st.Log("move", tracker.Move(r.st.Build(step)))
				}
			}
			now := tracker.Current()
			r.st.Log("current", float64(now.Now.Line), float64(now.Now.Column), float64(now.LineShift))
		case "matches":
			expression := state.compilePattern(state.Unsafe[num(1)])
			found := []any{}
			lastIndex := 0
			for {
				var m *match
				m, lastIndex = exec(expression, str(2), lastIndex)
				if m == nil {
					break
				}
				found = append(found, float64(m.index))
			}
			r.st.Log("matches", found)
		case "setOption":
			value := present(r.st.Build(op[2]))
			if state.Options == nil {
				panic(js.SetError(Undefined{}, str(1)))
			}
			*optionPointer(state.Options, str(1)) = value
		case "setState":
			switch field := str(1); field {
			case "bulletCurrent", "bulletLastUsed":
				var v *string
				tomarkdownspec.Decode(op[2], &v)
				value := ""
				if v != nil {
					value = *v
				}
				if field == "bulletCurrent" {
					state.BulletCurrent = value
				} else {
					state.BulletLastUsed = value
				}
			case "stack":
				var v *[]string
				tomarkdownspec.Decode(op[2], &v)
				state.Stack = v
			case "indexStack":
				var v *[]int
				tomarkdownspec.Decode(op[2], &v)
				state.IndexStack = v
			case "attention":
				var v []bool
				tomarkdownspec.Decode(op[2], &v)
				if v == nil {
					state.AttentionEncodeSurroundingInfo = nil
				} else {
					state.AttentionEncodeSurroundingInfo = &EncodeSurrounding{Before: v[0], After: v[1]}
				}
			case "options":
				state.Options = nil
			case "indentLines":
				result := str(2)
				state.IndentLines = func(any, Map) string { return result }
			case "handle":
				state.Handle = nil
			case "handlers":
				state.Handle.Handlers = nil
			default:
				tomarkdownspec.Fail("setState " + field)
			}
		case "pushUnsafe":
			state.Unsafe = append(state.Unsafe, r.patternOf(op[1]))
		case "pushJoin":
			state.Join = append(state.Join, r.joinOf(str(1)))
		case "throw":
			panic(&Error{Message: str(1)})
		default:
			tomarkdownspec.Fail("unknown op " + name)
		}
	}
	if string(s.Ret) == `"last"` {
		return last
	}
	var ret map[string]json.RawMessage
	tomarkdownspec.Decode(s.Ret, &ret)
	value, ok := ret["value"]
	if !ok {
		tomarkdownspec.Fail("bad ret " + string(s.Ret))
	}
	return r.st.Build(value)
}
