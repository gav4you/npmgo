package devlop

import (
	"encoding/json"
	"fmt"
	"os"
	"reflect"
	"strings"
	"testing"

	"github.com/gav4you/npmgo/internal/devlopspec"
	"github.com/gav4you/npmgo/internal/js"
	"github.com/gav4you/npmgo/internal/jsvalue"
	"github.com/gav4you/npmgo/internal/modstate"
)

const (
	casesPath    = "../../parity/devlop/cases.json"
	expectedPath = "../../parity/devlop/expected.json"
)

type cases struct {
	Ok struct {
		Values   []json.RawMessage `json:"values"`
		Messages []json.RawMessage `json:"messages"`
	} `json:"ok"`
	Equal struct {
		Pairs    [][2]json.RawMessage `json:"pairs"`
		Messages []json.RawMessage    `json:"messages"`
	} `json:"equal"`
	Unreachable struct {
		Messages []json.RawMessage `json:"messages"`
	} `json:"unreachable"`
	Deprecate []struct {
		Wrappers [][]json.RawMessage `json:"wrappers"`
		Calls    [][]json.RawMessage `json:"calls"`
	} `json:"deprecate"`
}

// outcome is what a call did, as the oracle records it.
type outcome struct {
	Returned  string   `json:"returned,omitempty"`
	Threw     string   `json:"threw,omitempty"`
	Name      string   `json:"name,omitempty"`
	Message   string   `json:"message,omitempty"`
	Keys      []string `json:"keys,omitempty"`
	Code      string   `json:"code,omitempty"`
	Generated *bool    `json:"generated,omitempty"`
	Operator  string   `json:"operator,omitempty"`
	Actual    any      `json:"actual,omitempty"`
	Expected  any      `json:"expected,omitempty"`
}

type programResult struct {
	Same  []bool `json:"same"`
	Calls []struct {
		Returned json.RawMessage `json:"returned"`
		Threw    string          `json:"threw"`
		Name     string          `json:"name"`
		Message  string          `json:"message"`
	} `json:"calls"`
	Stderr string `json:"stderr"`
}

type conditionRecording struct {
	Entries     map[string]string      `json:"entries"`
	Exports     map[string][][2]string `json:"exports"`
	Ok          [][]outcome            `json:"ok"`
	Equal       [][]outcome            `json:"equal"`
	Unreachable []outcome              `json:"unreachable"`
	Deprecate   []programResult        `json:"deprecate"`
}

type recording struct {
	Default     conditionRecording `json:"default"`
	Development conditionRecording `json:"development"`
}

func readJSON(t *testing.T, path string, v any) {
	t.Helper()
	data, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	if err := json.Unmarshal(data, v); err != nil {
		t.Fatal(err)
	}
}

func load(t *testing.T) (cases, recording) {
	t.Helper()
	var c cases
	var rec recording
	readJSON(t, casesPath, &c)
	readJSON(t, expectedPath, &rec)
	return c, rec
}

// build is the oracle's build: the value of a spec, from a builder shared by one condition's run.
type build = func(json.RawMessage) any

// message returns the message arguments for a message spec: none for {"$": "none"}.
func message(b build, raw json.RawMessage) []any {
	if devlopspec.None(raw) {
		return nil
	}
	return []any{b(raw)}
}

// observe calls f and describes what it did as the oracle does; args are the arguments of Equal (nil otherwise).
func observe(f func(), msg []any, args []any) (o outcome) {
	defer func() {
		r := recover()
		if r == nil {
			o = outcome{Returned: "undefined"}
			return
		}
		if len(msg) > 0 && sameValue(r, msg[0]) {
			o = outcome{Threw: "the message"}
			return
		}
		switch e := r.(type) {
		case *AssertionError:
			generated := e.Generated
			which := func(v any) any {
				if len(args) == 2 && sameValue(v, args[0]) {
					return "<actual>"
				}
				if len(args) == 2 && sameValue(v, args[1]) {
					return "<expected>"
				}
				return v
			}
			o = outcome{Threw: "AssertionError", Name: e.Name, Message: e.Message,
				Keys: []string{"name", "code", "actual", "expected", "generated", "operator"}, Code: e.Code,
				Generated: &generated, Operator: e.Operator, Actual: which(e.Actual), Expected: which(e.Expected)}
		case *jsvalue.TypeError:
			o = outcome{Threw: "TypeError", Name: "TypeError", Message: e.Message, Keys: []string{}}
		case *jsvalue.RangeError: // dequal's, for a cyclic value: it passes through Equal
			o = outcome{Threw: "RangeError", Name: "RangeError", Message: e.Message, Keys: []string{}}
		default:
			o = outcome{Threw: fmt.Sprintf("Go panic %T: %v", r, r)}
		}
	}()
	f()
	return
}

// sameValue is Object.is for the values the cases give (numbers by value, objects by identity).
func sameValue(a, b any) bool {
	return jsvalue.ObjectIs(a, b) || (!jsvalue.IsNumber(a) && js.Same(a, b))
}

func normalizeWant(o outcome) outcome {
	if o.Keys == nil && o.Threw != "" && o.Threw != "the message" {
		o.Keys = []string{}
	}
	return o
}

func same(a, b outcome) bool {
	ja, _ := json.Marshal(normalizeWant(a))
	jb, _ := json.Marshal(normalizeWant(b))
	return string(ja) == string(jb)
}

type implementation struct {
	ok          func(value any, message []any)
	equal       func(actual, expected any, message []any)
	unreachable func(message []any)
}

var (
	developmentBuild = implementation{developmentOk, developmentEqual, developmentUnreachable}
	defaultBuild     = implementation{defaultOk, defaultEqual, defaultUnreachable}
)

func checkAssertions(t *testing.T, c cases, rec conditionRecording, impl implementation) int {
	t.Helper()
	b := devlopspec.New().Build
	checks, mismatches := 0, 0
	check := func(what string, got, want outcome) {
		checks++
		if !same(got, want) {
			mismatches++
			g, _ := json.Marshal(got)
			w, _ := json.Marshal(want)
			t.Errorf("%s: got %s, want %s", what, g, w)
		}
	}
	for i, v := range c.Ok.Values {
		for j, m := range c.Ok.Messages {
			value, msg := b(v), message(b, m)
			check(fmt.Sprintf("ok(values[%d], messages[%d])", i, j),
				observe(func() { impl.ok(value, msg) }, msg, nil), rec.Ok[i][j])
		}
	}
	for i, pair := range c.Equal.Pairs {
		for j, m := range c.Equal.Messages {
			actual, expected, msg := b(pair[0]), b(pair[1]), message(b, m)
			check(fmt.Sprintf("equal(pairs[%d], messages[%d])", i, j),
				observe(func() { impl.equal(actual, expected, msg) }, msg, []any{actual, expected}), rec.Equal[i][j])
		}
	}
	for j, m := range c.Unreachable.Messages {
		msg := message(b, m)
		check(fmt.Sprintf("unreachable(messages[%d])", j), observe(func() { impl.unreachable(msg) }, msg, nil),
			rec.Unreachable[j])
	}
	t.Logf("%d assertions checked, %d mismatches", checks, mismatches)
	return mismatches
}

// TestParityExports checks the module's exports, the same four functions under both conditions, and the files each
// condition loaded.
func TestParityExports(t *testing.T) {
	_, rec := load(t)
	want := [][2]string{{"deprecate", "function"}, {"equal", "function"}, {"ok", "function"}, {"unreachable", "function"}}
	for name, r := range map[string]conditionRecording{"default": rec.Default, "development": rec.Development} {
		if !reflect.DeepEqual(r.Exports["devlop"], want) {
			t.Errorf("%s: exports %v, want %v", name, r.Exports["devlop"], want)
		}
	}
	if rec.Default.Entries["devlop"] != "lib/default.js" || rec.Development.Entries["devlop"] != "lib/development.js" {
		t.Errorf("entries %v and %v", rec.Default.Entries, rec.Development.Entries)
	}
}

// TestParityDevelopmentAssertions runs the development build's ok, equal and unreachable on the cases.
func TestParityDevelopmentAssertions(t *testing.T) {
	c, rec := load(t)
	checkAssertions(t, c, rec.Development, developmentBuild)
}

// TestParityDefaultAssertions runs the default build's ok, equal and unreachable on the cases: they do nothing.
func TestParityDefaultAssertions(t *testing.T) {
	c, rec := load(t)
	checkAssertions(t, c, rec.Default, defaultBuild)
}

// normalizeStderr makes each run of stack-frame lines one line, as the oracle does.
func normalizeStderr(text string) string {
	var out []string
	inFrames := false
	for _, line := range strings.Split(strings.ReplaceAll(text, "\r\n", "\n"), "\n") {
		if strings.HasPrefix(line, "    at ") {
			brace := strings.HasSuffix(line, " {")
			if !inFrames {
				l := "    at …"
				if brace {
					l += " {"
				}
				out = append(out, l)
			} else if brace {
				out[len(out)-1] = "    at … {"
			}
			inFrames = true
		} else {
			out = append(out, line)
			inFrames = false
		}
	}
	return strings.Join(out, "\n")
}

type fn = func(args ...any) []any

func g1(args ...any) []any { return append([]any{"g1"}, args...) }
func g2(args ...any) []any { return append([]any{"g2"}, args...) }

func checkPrograms(t *testing.T, c cases, rec conditionRecording, deprecate func(f fn, message string, code []string) fn) {
	t.Helper()
	var stderr strings.Builder
	saved := ConsoleError
	ConsoleError = func(text string) { stderr.WriteString(text + "\n") }
	defer func() { ConsoleError = saved }()
	fns := map[string]fn{"g1": g1, "g2": g2, "nil": nil}
	checks, mismatches := 0, 0
	for p, program := range c.Deprecate {
		modstate.Reset() // a new process for each program
		stderr.Reset()
		want := rec.Deprecate[p]
		var wrappers []fn
		for w, spec := range program.Wrappers {
			var id, msg string
			json.Unmarshal(spec[0], &id)
			json.Unmarshal(spec[1], &msg)
			var code []string
			if len(spec) > 2 && string(spec[2]) != "null" {
				var s string
				json.Unmarshal(spec[2], &s)
				code = []string{s}
			}
			f, ok := fns[id]
			if !ok {
				t.Fatalf("program %d: unknown function %s", p, id)
			}
			wrapper := deprecate(f, msg, code)
			wrappers = append(wrappers, wrapper)
			checks++
			if gotSame := reflect.ValueOf(wrapper).Pointer() == reflect.ValueOf(f).Pointer(); gotSame != want.Same[w] {
				mismatches++
				t.Errorf("program %d: wrapper %d is the function: %v, want %v", p, w, gotSame, want.Same[w])
			}
		}
		for k, call := range program.Calls {
			var index int
			json.Unmarshal(call[0], &index)
			var args []any
			for _, a := range call[1:] {
				var v any
				json.Unmarshal(a, &v)
				args = append(args, v)
			}
			wantCall := want.Calls[k]
			checks++
			if wrappers[index] == nil {
				// The default build returns a null function as it is, and calling null fails in the caller, not in
				// devlop: V8's TypeError names the oracle's call expression ("wrappers[i] is not a function"), and a
				// Go caller dereferences nil. The test does not make that call (a runtime error on most platforms, and
				// the end of the process on windows/386): a nil wrapper is the outcome.
				if wantCall.Threw != "TypeError" || !strings.HasSuffix(wantCall.Message, " is not a function") {
					mismatches++
					t.Errorf("program %d call %d: the wrapper is nil, want %s %s %s", p, k, wantCall.Returned, wantCall.Threw, wantCall.Message)
				}
				continue
			}
			got, threw := func() (result []any, threw any) {
				defer func() { threw = recover() }()
				return wrappers[index](args...), nil
			}()
			if wantCall.Threw != "" {
				e, ok := threw.(*jsvalue.TypeError)
				if !ok || wantCall.Threw != "TypeError" || e.Message != wantCall.Message {
					mismatches++
					t.Errorf("program %d call %d: panicked with %v, want %s: %s", p, k, threw, wantCall.Threw, wantCall.Message)
				}
				continue
			}
			var wantResult []any
			json.Unmarshal(wantCall.Returned, &wantResult)
			if threw != nil || !reflect.DeepEqual(got, wantResult) {
				mismatches++
				t.Errorf("program %d call %d: returned %v (panic %v), want %v", p, k, got, threw, wantResult)
			}
		}
		checks++
		if got := normalizeStderr(stderr.String()); got != want.Stderr {
			mismatches++
			t.Errorf("program %d: standard error\n%q\nwant\n%q", p, got, want.Stderr)
		}
	}
	t.Logf("%d deprecate checks (wrappers, calls, standard error) in %d programs, %d mismatches", checks,
		len(c.Deprecate), mismatches)
}

// TestParityDevelopmentDeprecate runs the cases' deprecate programs with the development build, each on fresh module
// state.
func TestParityDevelopmentDeprecate(t *testing.T) {
	c, rec := load(t)
	checkPrograms(t, c, rec.Development, func(f fn, message string, code []string) fn {
		return developmentDeprecate(f, message, code)
	})
}

// TestParityDefaultDeprecate runs the cases' deprecate programs with the default build: deprecate returns the
// function, which never warns.
func TestParityDefaultDeprecate(t *testing.T) {
	c, rec := load(t)
	checkPrograms(t, c, rec.Default, func(f fn, message string, code []string) fn { return defaultDeprecate(f) })
}
