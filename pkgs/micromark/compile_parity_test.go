package micromark

import (
	"encoding/hex"
	"encoding/json"
	"fmt"
	"math/big"
	"strconv"
	"strings"
	"testing"

	"github.com/gav4you/npmgo/internal/jsvalue"
	"github.com/gav4you/npmgo/internal/micromarkspec"
	"github.com/gav4you/npmgo/pkgs/devlop"
	micromarkutiltypes "github.com/gav4you/npmgo/pkgs/micromark-util-types"
)

// The tests compare the HTML compiler and the micromark function with parity/micromark-compile/expected.json, the
// recording of parity/oracle_micromark_compile.cjs: the HTML of the parse cases' documents under several option sets,
// of bytes in encodings, with test HTML extensions, from a compiler used twice, and misuses under each build.

func compileOptions(set *micromarkspec.CompileOptionSet) *Options {
	if set == nil {
		return nil
	}
	return &Options{CompileOptions: CompileOptions{
		AllowDangerousHtml:     set.AllowDangerousHtml,
		AllowDangerousProtocol: set.AllowDangerousProtocol,
		DefaultLineEnding:      set.DefaultLineEnding,
	}}
}

func TestParityCompileVersions(t *testing.T) {
	e, _ := micromarkspec.LoadCompile(t)
	if len(e.Packages) != len(micromarkspec.MicromarkVersions) {
		t.Fatalf("the recording is of %d packages, want %d", len(e.Packages), len(micromarkspec.MicromarkVersions))
	}
	for name, version := range micromarkspec.MicromarkVersions {
		e.CheckVersion(t, name, version)
	}
}

func TestParityCompileCorpus(t *testing.T) {
	e, c := micromarkspec.LoadCompile(t)
	_, parse := micromarkspec.LoadParse(t)
	if len(e.HTML) != len(parse.Corpus) {
		t.Fatalf("%d recorded, %d documents", len(e.HTML), len(parse.Corpus))
	}
	want := make([][]string, len(c.OptionSets))
	for j := range c.OptionSets {
		want[j] = append([]string{}, e.HTML...)
	}
	for _, v := range e.Variants {
		var set, doc int
		var html string
		if json.Unmarshal(v[0], &set) != nil || json.Unmarshal(v[1], &doc) != nil || json.Unmarshal(v[2], &html) != nil {
			t.Fatalf("bad variant %s", v)
		}
		want[set][doc] = html
	}
	for i, doc := range parse.Corpus {
		if got := Micromark(doc, nil); got != e.HTML[i] {
			t.Errorf("corpus %d %q:\n got %q\nwant %q", i, doc, got, e.HTML[i])
		}
		for j := range c.OptionSets {
			if got := Micromark(doc, compileOptions(&c.OptionSets[j])); got != want[j][i] {
				t.Errorf("corpus %d %q, options %+v:\n got %q\nwant %q", i, doc, c.OptionSets[j], got, want[j][i])
			}
		}
	}
}

func TestParityCompileDocs(t *testing.T) {
	e, c := micromarkspec.LoadCompile(t)
	if len(e.Docs) != len(c.Docs) {
		t.Fatalf("%d recorded, %d documents", len(e.Docs), len(c.Docs))
	}
	// The default options, then each option set.
	sets := []*Options{nil}
	for j := range c.OptionSets {
		sets = append(sets, compileOptions(&c.OptionSets[j]))
	}
	for i, doc := range c.Docs {
		if len(e.Docs[i]) != len(sets) {
			t.Fatalf("doc %q: %d recorded, %d option sets", doc, len(e.Docs[i]), len(sets))
		}
		for j, options := range sets {
			if got := Micromark(doc, options); got != e.Docs[i][j] {
				t.Errorf("doc %q, option set %d:\n got %q\nwant %q", doc, j, got, e.Docs[i][j])
			}
		}
	}
}

func TestParityCompileParseExtensions(t *testing.T) {
	e, c := micromarkspec.LoadCompile(t)
	if len(e.ParseExtensions) != len(c.ParseExtensions) {
		t.Fatalf("%d recorded, %d cases", len(e.ParseExtensions), len(c.ParseExtensions))
	}
	for i, x := range c.ParseExtensions {
		names := make([]any, len(x.Disable))
		for j, name := range x.Disable {
			names[j] = name
		}
		options := &Options{ParseOptions: ParseOptions{Extensions: []*Extension{extension("disable", "null", jsvalue.NewArray(names...))}}}
		for j, doc := range x.Docs {
			if got := Micromark(doc, options); got != e.ParseExtensions[i][j] {
				t.Errorf("disable %v, %q:\n got %q\nwant %q", x.Disable, doc, got, e.ParseExtensions[i][j])
			}
		}
	}
}

func TestParityCompileRandom(t *testing.T) {
	e, _ := micromarkspec.LoadCompile(t)
	parse, _ := micromarkspec.LoadParse(t)
	if len(e.Random) != len(parse.RandomDocs) {
		t.Fatalf("%d recorded, %d documents", len(e.Random), len(parse.RandomDocs))
	}
	dangerous := &Options{CompileOptions: CompileOptions{AllowDangerousHtml: true, AllowDangerousProtocol: true}}
	for i, doc := range parse.RandomDocs {
		if got := micromarkspec.Hash(Micromark(doc, nil)); got != e.Random[i][0] {
			t.Errorf("random %d %q: hash %s, want %s", i, doc, got, e.Random[i][0])
		}
		if got := micromarkspec.Hash(Micromark(doc, dangerous)); got != e.Random[i][1] {
			t.Errorf("random %d %q, dangerous: hash %s, want %s", i, doc, got, e.Random[i][1])
		}
	}
}

func TestParityCompileBytes(t *testing.T) {
	e, c := micromarkspec.LoadCompile(t)
	if len(e.Bytes) != len(c.Bytes) {
		t.Fatalf("%d recorded, %d cases", len(e.Bytes), len(c.Bytes))
	}
	for i, x := range c.Bytes {
		b, err := hex.DecodeString(*x[0])
		if err != nil {
			t.Fatal(err)
		}
		encoding := ""
		if x[1] != nil {
			encoding = *x[1]
		}
		sameOutcome(t, fmt.Sprintf("bytes %d (%s, %q)", i, *x[0], encoding),
			outcome(func() any { return MicromarkBytes(b, encoding, nil) }), e.Bytes[i])
	}
}

// jsString is String(value) of a string that may be undefined.
func jsString(s *string) string {
	if s == nil {
		return "undefined"
	}
	return *s
}

// htmlExtensionCases are the oracle's named test HTML extensions.
var htmlExtensionCases = map[string]func() *HtmlExtension{
	"documentHandles": func() *HtmlExtension {
		return micromarkutiltypes.NewObject(
			"enter", micromarkutiltypes.NewObject("null", micromarkutiltypes.DocumentHandle(func(self *CompileContext) {
				self.Tag("<doc>")
				self.SetData("count", 0.0)
			})),
			"exit", micromarkutiltypes.NewObject(
				"null", micromarkutiltypes.DocumentHandle(func(self *CompileContext) {
					self.LineEndingIfNeeded()
					self.Tag(`</doc data-count="` + jsvalue.ToString(self.GetData("count")) + `">`)
				}),
				"data", micromarkutiltypes.Handle(func(self *CompileContext, token *Token) {
					self.SetData("count", jsvalue.ToNumber(self.GetData("count"))+1)
					self.Raw(self.Encode(self.SliceSerialize(token, false)))
				}),
			),
		)
	},
	"emphasisAsI": func() *HtmlExtension {
		return micromarkutiltypes.NewObject(
			"enter", micromarkutiltypes.NewObject("emphasis", micromarkutiltypes.Handle(func(self *CompileContext, _ *Token) {
				self.Tag("<i>")
			})),
			"exit", micromarkutiltypes.NewObject("emphasis", micromarkutiltypes.Handle(func(self *CompileContext, _ *Token) {
				self.Tag("</i>")
			})),
		)
	},
	"paragraphLength": func() *HtmlExtension {
		return micromarkutiltypes.NewObject(
			"enter", micromarkutiltypes.NewObject("paragraph", micromarkutiltypes.Handle(func(self *CompileContext, _ *Token) {
				self.Buffer()
			})),
			"exit", micromarkutiltypes.NewObject("paragraph", micromarkutiltypes.Handle(func(self *CompileContext, _ *Token) {
				value := self.Resume()
				self.LineEndingIfNeeded()
				self.Tag(`<p data-length="` + strconv.Itoa(jsvalue.Len16(value)) + `">`)
				self.Raw(value)
				self.Tag("</p>")
			})),
		)
	},
	"headingSource": func() *HtmlExtension {
		return micromarkutiltypes.NewObject(
			"exit", micromarkutiltypes.NewObject("atxHeadingText", micromarkutiltypes.Handle(func(self *CompileContext, token *Token) {
				self.Raw("[" + self.Encode(self.SliceSerialize(token, true)) + "|" + self.Encode(self.SliceSerialize(token, false)) + "]")
			})),
		)
	},
	"nullData": func() *HtmlExtension {
		return micromarkutiltypes.NewObject("exit", micromarkutiltypes.NewObject("data", nil))
	},
	"tightPeek": func() *HtmlExtension {
		return micromarkutiltypes.NewObject(
			"enter", micromarkutiltypes.NewObject("listItemMarker", micromarkutiltypes.Handle(func(self *CompileContext, _ *Token) {
				self.Raw("{" + strconv.Itoa(len(*self.GetData("tightStack").(*[]bool))) + "}")
			})),
		)
	},
	"definitionKeys": func() *HtmlExtension {
		return micromarkutiltypes.NewObject(
			"exit", micromarkutiltypes.NewObject("null", micromarkutiltypes.DocumentHandle(func(self *CompileContext) {
				definitions := self.GetData("definitions").(*micromarkutiltypes.Object)
				var parts []string
				for _, k := range definitions.Keys() {
					d := definitions.Get(k).(*Definition)
					parts = append(parts, k+"="+jsString(d.Destination)+","+jsString(d.Title))
				}
				self.Raw("[" + strings.Join(parts, ";") + "]")
			})),
		)
	},
	"strongRaw": func() *HtmlExtension {
		return micromarkutiltypes.NewObject(
			"enter", micromarkutiltypes.NewObject("strong", micromarkutiltypes.Handle(func(self *CompileContext, _ *Token) {
				self.SetData("ignoreEncode", true)
			})),
			"exit", micromarkutiltypes.NewObject("strong", micromarkutiltypes.Handle(func(self *CompileContext, _ *Token) {
				self.SetData("ignoreEncode")
			})),
		)
	},
	"optionsPeek": func() *HtmlExtension {
		return micromarkutiltypes.NewObject(
			"enter", micromarkutiltypes.NewObject("null", micromarkutiltypes.DocumentHandle(func(self *CompileContext) {
				self.Raw("<" + strconv.FormatBool(self.Options.AllowDangerousHtml) + ">")
			})),
		)
	},
	// Values of other types where the compiler keeps numbers and its stack of containers.
	"fencesCountString": func() *HtmlExtension {
		return micromarkutiltypes.NewObject(
			"enter", micromarkutiltypes.NewObject("codeFencedFenceSequence", micromarkutiltypes.Handle(func(self *CompileContext, _ *Token) {
				self.SetData("fencesCount", "1")
			})),
		)
	},
	"fencesCountArray": func() *HtmlExtension {
		return setFencesCountOnce(jsvalue.NewArray(1.5))
	},
	"fencesCountObject": func() *HtmlExtension {
		return setFencesCountOnce(micromarkutiltypes.NewObject())
	},
	"fencesCountBigInt": func() *HtmlExtension {
		return setFencesCountOnce(big.NewInt(1))
	},
	"fencesCountUndefined": func() *HtmlExtension {
		return setFencesCountOnce(jsvalue.Undefined{})
	},
	"fencesCountZeroBigInt": func() *HtmlExtension {
		return setFencesCountOnce(big.NewInt(0))
	},
	"fencesCountBigIntIndented": func() *HtmlExtension {
		return setFencesCountInCode(big.NewInt(1))
	},
	"fencesCountTwoBigIntIndented": func() *HtmlExtension {
		return setFencesCountInCode(big.NewInt(2))
	},
	"tightStackObject": func() *HtmlExtension {
		return setTightStack(micromarkutiltypes.NewObject("length", 1.0))
	},
	"tightStackObjectBigInt": func() *HtmlExtension {
		return setTightStack(micromarkutiltypes.NewObject("length", big.NewInt(1)))
	},
	"tightStackObjectZero": func() *HtmlExtension {
		return setTightStack(micromarkutiltypes.NewObject("length", 0.0))
	},
	"tightStackObjectZeroBigInt": func() *HtmlExtension {
		return setTightStack(micromarkutiltypes.NewObject("length", big.NewInt(0)))
	},
	"tightStackString": func() *HtmlExtension {
		return setTightStack("ab")
	},
	"tightStackArray": func() *HtmlExtension {
		return setTightStack(jsvalue.NewArray("a"))
	},
	"tightStackNumber": func() *HtmlExtension {
		return setTightStack(1.0)
	},
	"tightStackNull": func() *HtmlExtension {
		return setTightStack(nil)
	},
	// Bytes (a Uint8Array) there: `+` and `<` take its numbers joined with commas, and its length is read.
	"fencesCountBytes": func() *HtmlExtension {
		return setFencesCountOnce([]byte{1, 2})
	},
	"fencesCountOneByteIndented": func() *HtmlExtension {
		return setFencesCountInCode([]byte{1})
	},
	"fencesCountTwoBytesIndented": func() *HtmlExtension {
		return setFencesCountInCode([]byte{1, 2})
	},
	"fencesCountNoBytesIndented": func() *HtmlExtension {
		return setFencesCountInCode([]byte{})
	},
	"tightStackBytes": func() *HtmlExtension {
		return setTightStack([]byte{0})
	},
	"tightStackNoBytes": func() *HtmlExtension {
		return setTightStack([]byte{})
	},
	"tightStackEmptyArray": func() *HtmlExtension {
		return setTightStack(jsvalue.NewArray())
	},
	"tightStackObjectBytes": func() *HtmlExtension {
		return setTightStack(micromarkutiltypes.NewObject("length", []byte{1}))
	},
	"headingRankBytes": func() *HtmlExtension {
		return micromarkutiltypes.NewObject(
			"enter", micromarkutiltypes.NewObject("atxHeadingText", micromarkutiltypes.Handle(func(self *CompileContext, _ *Token) {
				self.SetData("headingRank", []byte{3, 4})
			})),
		)
	},
	"tagDocument": func() *HtmlExtension {
		return micromarkutiltypes.NewObject(
			"enter", micromarkutiltypes.NewObject(
				"null", micromarkutiltypes.DocumentHandle(func(self *CompileContext) { self.Tag("<doc>") }),
				"emphasis", micromarkutiltypes.Handle(func(self *CompileContext, _ *Token) { self.Tag("<i>") }),
			),
			"exit", micromarkutiltypes.NewObject(
				"null", micromarkutiltypes.DocumentHandle(func(self *CompileContext) { self.Tag("</doc>") }),
				"emphasis", micromarkutiltypes.Handle(func(self *CompileContext, _ *Token) { self.Tag("</i>") }),
			),
		)
	},
	"dataUndefined": func() *HtmlExtension {
		return micromarkutiltypes.NewObject("enter", micromarkutiltypes.NewObject("null",
			micromarkutiltypes.DocumentHandle(func(self *CompileContext) {
				seen := []any{self.GetData("unset")}
				self.SetData("unset")
				seen = append(seen, self.GetData("unset"))
				self.SetData("unset", nil)
				seen = append(seen, self.GetData("unset"))
				parts := make([]string, len(seen))
				for i, v := range seen {
					parts[i] = jsvalue.TypeOf(v)
					if v == nil {
						parts[i] = "null"
					}
				}
				self.Raw("[" + strings.Join(parts, ",") + "]")
			})))
	},
	"thisPerEvent": func() *HtmlExtension {
		return micromarkutiltypes.NewObject(
			"enter", micromarkutiltypes.NewObject("emphasis", micromarkutiltypes.Handle(func(self *CompileContext, _ *Token) {
				self.Tag("<i>")
				self.Tag = func(string) {}
			})),
			"exit", micromarkutiltypes.NewObject("emphasis", micromarkutiltypes.Handle(func(self *CompileContext, _ *Token) {
				self.Tag("</i>")
			})),
		)
	},
	"noImageExit": func() *HtmlExtension {
		return micromarkutiltypes.NewObject("exit", micromarkutiltypes.NewObject("image", noHandle))
	},
	// A SliceSerialize that a document handle sets on the compiler's context is the one the handlers after it get, in
	// place of their event's: a func, or nil (undefined), which throws when called.
	"sliceSerializeOfDocument": func() *HtmlExtension {
		return micromarkutiltypes.NewObject("enter", micromarkutiltypes.NewObject("null",
			micromarkutiltypes.DocumentHandle(func(self *CompileContext) {
				self.SliceSerialize = func(token *Token, _ bool) string { return "[" + token.Type + "]" }
			})))
	},
	"noSliceSerializeOfDocument": func() *HtmlExtension {
		return micromarkutiltypes.NewObject("enter", micromarkutiltypes.NewObject("null",
			micromarkutiltypes.DocumentHandle(func(self *CompileContext) {
				self.SliceSerialize = nil
			})))
	},
	"noSliceSerializeAtTheEnd": func() *HtmlExtension {
		return micromarkutiltypes.NewObject(
			"enter", micromarkutiltypes.NewObject("null", micromarkutiltypes.DocumentHandle(func(self *CompileContext) {
				self.SliceSerialize = nil
			})),
			"exit", micromarkutiltypes.NewObject("null", micromarkutiltypes.DocumentHandle(func(self *CompileContext) {
				self.Raw(self.SliceSerialize(&Token{}, false))
			})),
		)
	},
	"thisOfDocument": func() *HtmlExtension {
		return micromarkutiltypes.NewObject(
			"enter", micromarkutiltypes.NewObject("null", micromarkutiltypes.DocumentHandle(func(self *CompileContext) {
				tag := self.Tag
				self.Tag = func(value string) { tag("[" + value + "]") }
			})),
			"exit", micromarkutiltypes.NewObject("emphasis", micromarkutiltypes.Handle(func(self *CompileContext, _ *Token) {
				self.Tag("</i>")
			})),
		)
	},
	"emptyTag": func() *HtmlExtension {
		return micromarkutiltypes.NewObject(
			"exit", micromarkutiltypes.NewObject("thematicBreak", micromarkutiltypes.Handle(func(self *CompileContext, _ *Token) {
				self.Tag("")
				self.LineEndingIfNeeded()
				self.Tag("<hr/>")
			})),
		)
	},
}

// setFencesCountOnce is an extension that sets fencesCount to value at the opening fence of fenced code (to which the
// compiler then adds 1 at each fence) and outputs it before each line of the code.
func setFencesCountOnce(value any) *HtmlExtension {
	return micromarkutiltypes.NewObject(
		"enter", micromarkutiltypes.NewObject("codeFlowValue", micromarkutiltypes.Handle(func(self *CompileContext, _ *Token) {
			self.Raw("{" + jsvalue.ToString(self.GetData("fencesCount")) + "}")
		})),
		"exit", micromarkutiltypes.NewObject("codeFencedFenceSequence", micromarkutiltypes.Handle(func(self *CompileContext, _ *Token) {
			if self.GetData("fencesCount") == 0.0 {
				self.SetData("fencesCount", value)
			}
		})),
	)
}

// setFencesCountInCode is an extension that sets fencesCount to value at each line of code.
func setFencesCountInCode(value any) *HtmlExtension {
	return micromarkutiltypes.NewObject("enter", micromarkutiltypes.NewObject("codeFlowValue",
		micromarkutiltypes.Handle(func(self *CompileContext, _ *Token) {
			self.SetData("fencesCount", value)
		})))
}

// setTightStack is an extension that sets the data's tightStack to value at the start of the document.
func setTightStack(value any) *HtmlExtension {
	return micromarkutiltypes.NewObject("enter", micromarkutiltypes.NewObject("null",
		micromarkutiltypes.DocumentHandle(func(self *CompileContext) {
			self.SetData("tightStack", value)
		})))
}

// htmlExtensionVariants are other Go forms of some of htmlExtensionCases, which must give what the oracle recorded for
// the case: a JavaScript array as a Go slice, and the handlers as each kind of Go func the compiler calls as the
// original calls a function (a func literal without the named type, and each kind in the other's place: the
// original passes a document handler no token and a token handler the token, which a function may leave unread).
var htmlExtensionVariants = map[string][]func() *HtmlExtension{
	"tightStackArray":      {func() *HtmlExtension { return setTightStack([]any{"a"}) }},
	"tightStackEmptyArray": {func() *HtmlExtension { return setTightStack([]any{}) }},
	"tagDocument": {
		func() *HtmlExtension {
			return micromarkutiltypes.NewObject(
				"enter", micromarkutiltypes.NewObject(
					"null", func(self *CompileContext) { self.Tag("<doc>") },
					"emphasis", func(self *CompileContext, _ *Token) { self.Tag("<i>") },
				),
				"exit", micromarkutiltypes.NewObject(
					"null", func(self *CompileContext) { self.Tag("</doc>") },
					"emphasis", func(self *CompileContext, _ *Token) { self.Tag("</i>") },
				),
			)
		},
		func() *HtmlExtension {
			// A token handler as a document handle gets no token: one would show in the HTML.
			document := func(tag string) func(*CompileContext, *Token) {
				return func(self *CompileContext, token *Token) {
					if token != nil {
						self.Tag("<token " + token.Type + ">")
						return
					}
					self.Tag(tag)
				}
			}
			return micromarkutiltypes.NewObject(
				"enter", micromarkutiltypes.NewObject(
					"null", micromarkutiltypes.Handle(document("<doc>")),
					"emphasis", micromarkutiltypes.DocumentHandle(func(self *CompileContext) { self.Tag("<i>") }),
				),
				"exit", micromarkutiltypes.NewObject(
					"null", document("</doc>"),
					"emphasis", func(self *CompileContext) { self.Tag("</i>") },
				),
			)
		},
	},
}

func TestParityCompileExtensions(t *testing.T) {
	e, c := micromarkspec.LoadCompile(t)
	if len(e.Extensions) != len(c.Extensions) {
		t.Fatalf("%d recorded, %d cases", len(e.Extensions), len(c.Extensions))
	}
	used := map[string]bool{}
	for _, x := range c.Extensions {
		used[x.Name] = true
	}
	for name := range htmlExtensionCases {
		if !used[name] {
			t.Errorf("extension %q is in no case", name)
		}
	}
	for name := range htmlExtensionVariants {
		if _, ok := htmlExtensionCases[name]; !ok {
			t.Fatalf("variants of no extension %q", name)
		}
	}
	for j, x := range c.Extensions {
		build, ok := htmlExtensionCases[x.Name]
		if !ok {
			t.Fatalf("no extension %q", x.Name)
		}
		for v, build := range append([]func() *HtmlExtension{build}, htmlExtensionVariants[x.Name]...) {
			for i, doc := range x.Docs {
				options := compileOptions(x.Options)
				if options == nil {
					options = &Options{}
				}
				options.HtmlExtensions = []*HtmlExtension{build()}
				sameOutcome(t, fmt.Sprintf("extension %s (form %d), %q", x.Name, v, doc),
					outcome(func() any { return Micromark(doc, options) }), e.Extensions[j][i])
			}
		}
	}
}

func TestParityCompileTwice(t *testing.T) {
	e, c := micromarkspec.LoadCompile(t)
	if len(e.Twice) != len(c.Twice) {
		t.Fatalf("%d recorded, %d cases", len(e.Twice), len(c.Twice))
	}
	for i, pair := range c.Twice {
		got := outcome(func() any {
			compile := Compile(nil)
			compile(events(pair[0], nil))
			return compile(events(pair[1], nil))
		})
		sameOutcome(t, fmt.Sprintf("twice %q", pair), got, e.Twice[i])
	}
}

// withExtension is Micromark of doc with one HTML extension.
func withExtension(doc string, extension *HtmlExtension) string {
	return Micromark(doc, &Options{CompileOptions: CompileOptions{HtmlExtensions: []*HtmlExtension{extension}}})
}

var compileMisuses = map[string]func() any{
	"resumeTooMuch": func() any {
		return withExtension("a", micromarkutiltypes.NewObject("exit", micromarkutiltypes.NewObject("null",
			micromarkutiltypes.DocumentHandle(func(self *CompileContext) {
				self.Resume()
				self.Resume()
			}))))
	},
	"documentSliceSerialize": func() any {
		return withExtension("a", micromarkutiltypes.NewObject("enter", micromarkutiltypes.NewObject("null",
			micromarkutiltypes.DocumentHandle(func(self *CompileContext) {
				self.SliceSerialize(&Token{}, false)
			}))))
	},
	"numberHandle": func() any {
		return withExtension("a", micromarkutiltypes.NewObject("exit", micromarkutiltypes.NewObject("data", 5.0)))
	},
	"numberDocumentHandle": func() any {
		return withExtension("a", micromarkutiltypes.NewObject("enter", micromarkutiltypes.NewObject("null", 5.0)))
	},
	"tightStackUndefined": func() any {
		return withExtension("```\na", micromarkutiltypes.NewObject("enter", micromarkutiltypes.NewObject("null",
			micromarkutiltypes.DocumentHandle(func(self *CompileContext) {
				self.SetData("tightStack")
			}))))
	},
	"lineEndingAfterResumeAll": func() any {
		return withExtension("a", micromarkutiltypes.NewObject("exit", micromarkutiltypes.NewObject("null",
			micromarkutiltypes.DocumentHandle(func(self *CompileContext) {
				self.Resume()
				self.LineEndingIfNeeded()
			}))))
	},
	"resumeRoot": func() any {
		return withExtension("a", micromarkutiltypes.NewObject("exit", micromarkutiltypes.NewObject("null",
			micromarkutiltypes.DocumentHandle(func(self *CompileContext) {
				self.Resume()
			}))))
	},
	"rawAfterResumeAll": func() any {
		return withExtension("a", micromarkutiltypes.NewObject("exit", micromarkutiltypes.NewObject("null",
			micromarkutiltypes.DocumentHandle(func(self *CompileContext) {
				self.Resume()
				self.Raw("x")
			}))))
	},

	// Handlers of an extension in place of those that keep the stack of media (links, images, definitions).
	"labelTextWithoutMedia": func() any {
		return withExtension("[a](b)", micromarkutiltypes.NewObject("enter", micromarkutiltypes.NewObject("link", noHandle)))
	},
	"mediaWithoutMedia": func() any {
		return withExtension("[a]: b\n\n[a]", micromarkutiltypes.NewObject(
			"enter", micromarkutiltypes.NewObject("link", noHandle),
			"exit", micromarkutiltypes.NewObject("labelText", noHandle, "label", noHandle),
		))
	},
	"definitionWithoutMedia": func() any {
		return withExtension("[a]: <>", micromarkutiltypes.NewObject(
			"enter", micromarkutiltypes.NewObject("definition", micromarkutiltypes.Handle(func(self *CompileContext, _ *Token) {
				self.Buffer()
			})),
			"exit", micromarkutiltypes.NewObject("definitionLabelString", resumeHandle),
		))
	},
	"mediaWithoutId": func() any {
		return withExtension("[a]: /u\n\n[a]", micromarkutiltypes.NewObject("exit", micromarkutiltypes.NewObject("labelText", noHandle)))
	},
	"definitionWithoutLabel": func() any {
		return withExtension("[a]: /u", micromarkutiltypes.NewObject("exit", micromarkutiltypes.NewObject("definitionLabelString", resumeHandle)))
	},
	"mediaWithoutDefinition": func() any {
		return withExtension("[a]: /u\n\n[a]", micromarkutiltypes.NewObject("exit", micromarkutiltypes.NewObject("definition", noHandle)))
	},
	"mediaWithNullDefinition": func() any {
		return withExtension("[a]: /u\n\n[a]", replaceDefinition(nil))
	},
	"mediaWithStringDefinition": func() any {
		return withExtension("[a]: /u\n\n[a]", replaceDefinition("x"))
	},
	"referenceWithoutMarker": func() any {
		return withExtension("a &#123; b", withoutNumericMarker())
	},
	"referenceWithoutMarkerInDestination": func() any {
		return withExtension("[a](&#123;)", withoutNumericMarker())
	},
	"lineEndingAfterFalse": func() any {
		return withExtension("&#123;b", micromarkutiltypes.NewObject(
			"enter", micromarkutiltypes.NewObject("characterReference", micromarkutiltypes.Handle(func(self *CompileContext, _ *Token) {
				self.SetData("ignoreEncode", true)
			})),
			"exit", micromarkutiltypes.NewObject(
				"characterReferenceMarkerNumeric", noHandle,
				"characterReference", micromarkutiltypes.Handle(func(self *CompileContext, _ *Token) {
					seen := self.GetData("lastWasTag")
					self.LineEndingIfNeeded()
					self.Raw("[" + jsvalue.ToString(seen) + "]")
				}),
			),
		))
	},
	"exitDocumentSliceSerialize": func() any {
		return withExtension("a", micromarkutiltypes.NewObject("exit", micromarkutiltypes.NewObject("null",
			micromarkutiltypes.DocumentHandle(func(self *CompileContext) {
				self.SliceSerialize(&Token{}, false)
			}))))
	},
	"bufferNotResumed": func() any {
		return withExtension("a", micromarkutiltypes.NewObject("enter", micromarkutiltypes.NewObject("null",
			micromarkutiltypes.DocumentHandle(func(self *CompileContext) {
				self.Buffer()
			}))))
	},
	"reuseAfterMediaError": func() any {
		compile := Compile(&CompileOptions{HtmlExtensions: []*HtmlExtension{
			micromarkutiltypes.NewObject("exit", micromarkutiltypes.NewObject("definition", resumeHandle)),
		}})
		first := outcome(func() any { return compile(events("[a]: /u\n\n![a]", nil)) })
		return []any{first, compile(events("c", nil))}
	},

	// Events made by hand.
	"listExitFirst": func() any {
		return Compile(nil)([]*Event{{Kind: "exit", Token: &Token{Type: "listOrdered"}, Context: micromarkutiltypes.NewTokenizeContext()}})
	},
	"unknownEventKind": func() any {
		return Compile(nil)([]*Event{{Kind: "other", Token: &Token{Type: "paragraph"}, Context: micromarkutiltypes.NewTokenizeContext()}})
	},
	"eventWithoutContext": func() any {
		return Compile(nil)([]*Event{{Kind: "enter", Token: &Token{Type: "paragraph"}}})
	},
	"lineEndingWithoutSliceSerialize": func() any {
		return Compile(nil)([]*Event{{Kind: "enter", Token: &Token{Type: "lineEnding"}, Context: micromarkutiltypes.NewTokenizeContext()}})
	},
	"eventWithoutSliceSerialize": func() any {
		return Compile(nil)([]*Event{{Kind: "exit", Token: &Token{Type: "data"}, Context: micromarkutiltypes.NewTokenizeContext()}})
	},
	"holeEvent": func() any {
		return Compile(nil)([]*Event{nil})
	},
	"eventWithoutToken": func() any {
		return Compile(nil)([]*Event{{Kind: "enter"}})
	},
	"listItemValueParseInt": func() any {
		values := []string{" 12abc", "99999999999999999999"}
		i := 0
		context := micromarkutiltypes.NewTokenizeContext()
		context.SliceSerialize = func(*Token, bool) string {
			i++
			return values[i-1]
		}
		list := func() []*Event {
			return []*Event{
				{Kind: "enter", Token: &Token{Type: "listOrdered"}, Context: context},
				{Kind: "enter", Token: &Token{Type: "listItemValue"}, Context: context},
				{Kind: "exit", Token: &Token{Type: "listOrdered"}, Context: context},
			}
		}
		return Compile(nil)(append(list(), list()...))
	},
	"emptyReferenceString": func() any {
		all := events("[a]: /a\n[b]: /b\n\n[a][b]", nil)
		empty := micromarkutiltypes.NewTokenizeContext()
		empty.SliceSerialize = func(*Token, bool) string { return "" }
		for _, event := range all {
			if event.Token.Type == "referenceString" {
				event.Context = empty
			}
		}
		return Compile(nil)(all)
	},
	"atxHeadingSequenceMadeByHand": func() any {
		context := micromarkutiltypes.NewTokenizeContext()
		context.SliceSerialize = func(*Token, bool) string { return "\U0001F600" }
		return Compile(nil)([]*Event{
			{Kind: "enter", Token: &Token{Type: "atxHeading"}, Context: context},
			{Kind: "exit", Token: &Token{Type: "atxHeadingSequence"}, Context: context},
			{Kind: "exit", Token: &Token{Type: "atxHeading"}, Context: context},
		})
	},
	"lineEndingMadeByHand": func() any {
		context := micromarkutiltypes.NewTokenizeContext()
		context.SliceSerialize = func(*Token, bool) string { return "<\n" }
		return Compile(nil)([]*Event{
			{Kind: "enter", Token: &Token{Type: "lineEnding"}, Context: context},
			{Kind: "exit", Token: &Token{Type: "lineEnding"}, Context: context},
		})
	},
	// A setext heading's sequence, and a text before a thematic break, whose first and last characters differ: the
	// heading's rank is read from the first, and whether a line ending is needed from the last.
	"firstAndLastMadeByHand": func() any {
		context := micromarkutiltypes.NewTokenizeContext()
		context.SliceSerialize = func(token *Token, _ bool) string {
			if token.Type == "data" {
				return "b\n"
			}
			return "=-"
		}
		return Compile(nil)([]*Event{
			{Kind: "enter", Token: &Token{Type: "setextHeading"}, Context: context},
			{Kind: "exit", Token: &Token{Type: "setextHeadingLineSequence"}, Context: context},
			{Kind: "exit", Token: &Token{Type: "setextHeading"}, Context: context},
			{Kind: "exit", Token: &Token{Type: "data"}, Context: context},
			{Kind: "exit", Token: &Token{Type: "thematicBreak"}, Context: context},
		})
	},
	// The handlers that write to the media on top of the stack, each alone, with no media there: the original reads
	// the right-hand side first (a resume takes the compiler's own buffer, which the compiler, used again, then
	// misses) and throws for the assignment.
	"mediaFieldsWithoutMedia": func() any {
		context := micromarkutiltypes.NewTokenizeContext()
		context.SliceSerialize = func(*Token, bool) string { return "x" }
		all := []any{}
		for _, event := range [][2]string{
			{"exit", "label"}, {"exit", "referenceString"}, {"enter", "resource"}, {"exit", "resourceDestinationString"},
			{"exit", "resourceTitleString"}, {"exit", "definitionLabelString"}, {"exit", "definitionDestinationString"},
			{"exit", "definitionTitleString"},
		} {
			compile := Compile(nil)
			first := outcome(func() any {
				return compile([]*Event{{Kind: event[0], Token: &Token{Type: event[1]}, Context: context}})
			})
			all = append(all, []any{first, outcome(func() any { return compile(nil) })})
		}
		return all
	},
	// Setext headings whose sequence is empty (it has no first character: the rank is 2) and starts with a character
	// past U+FFFF (U+1003D, whose first code unit is a surrogate, not "=").
	"emptyAndAstralMadeByHand": func() any {
		astral := &Token{Type: "setextHeadingLineSequence"}
		context := micromarkutiltypes.NewTokenizeContext()
		context.SliceSerialize = func(token *Token, _ bool) string {
			if token == astral {
				return string(rune(0x1003d))
			}
			return ""
		}
		heading := func(sequence *Token) []*Event {
			return []*Event{
				{Kind: "enter", Token: &Token{Type: "setextHeading"}, Context: context},
				{Kind: "exit", Token: sequence, Context: context},
				{Kind: "exit", Token: &Token{Type: "setextHeading"}, Context: context},
			}
		}
		return Compile(nil)(append(heading(&Token{Type: "setextHeadingLineSequence"}), heading(astral)...))
	},
	"listMadeByHand": func() any {
		context := micromarkutiltypes.NewTokenizeContext()
		context.SliceSerialize = func(token *Token, _ bool) string {
			if token.Type == "data" {
				return "a"
			}
			return "\n"
		}
		var all []*Event
		event := func(kind, kindOfToken string, container bool) {
			all = append(all, &Event{Kind: kind, Token: &Token{Type: kindOfToken, Container: container}, Context: context})
		}
		event("enter", "listUnordered", true)
		event("enter", "listItemPrefix", false)
		event("enter", "listItemMarker", false)
		event("exit", "listItemMarker", false)
		event("exit", "listItemPrefix", false)
		event("enter", "blockQuote", true)
		event("exit", "blockQuote", true)
		event("enter", "lineEndingBlank", false)
		event("exit", "lineEndingBlank", false)
		event("enter", "paragraph", false)
		event("enter", "data", false)
		event("exit", "data", false)
		event("exit", "paragraph", false)
		event("exit", "listUnordered", true)
		return Compile(nil)(all)
	},
}

// noHandle is a handler that does nothing, and resumeHandle one that only resumes.
var (
	noHandle     = micromarkutiltypes.Handle(func(*CompileContext, *Token) {})
	resumeHandle = micromarkutiltypes.Handle(func(self *CompileContext, _ *Token) { self.Resume() })
)

// withoutNumericMarker is an extension that leaves out the handler of a numeric character reference's marker.
func withoutNumericMarker() *HtmlExtension {
	return micromarkutiltypes.NewObject("exit", micromarkutiltypes.NewObject("characterReferenceMarkerNumeric", noHandle))
}

// replaceDefinition is an extension whose definitions end by putting value in the record of definitions, for "A".
func replaceDefinition(value any) *HtmlExtension {
	return micromarkutiltypes.NewObject("exit", micromarkutiltypes.NewObject("definition",
		micromarkutiltypes.Handle(func(self *CompileContext, _ *Token) {
			self.Resume()
			self.GetData("definitions").(*micromarkutiltypes.Object).Set("A", value)
		})))
}

func TestParityCompileMisuse(t *testing.T) {
	e, c := micromarkspec.LoadCompile(t)
	if len(e.Misuse) != len(c.Misuse) {
		t.Fatalf("%d recorded, %d cases", len(e.Misuse), len(c.Misuse))
	}
	recorded := map[string]bool{}
	for _, m := range e.Misuse {
		recorded[m.Name] = true
	}
	for name := range compileMisuses {
		if !recorded[name] {
			t.Errorf("misuse %q is not recorded", name)
		}
	}
	for _, m := range e.Misuse {
		want := m.Default
		if devlop.Development {
			want = m.Development
		}
		f, ok := compileMisuses[m.Name]
		if !ok {
			t.Fatalf("no misuse %q", m.Name)
		}
		sameOutcome(t, "misuse "+m.Name, outcome(f), want)
	}
}
