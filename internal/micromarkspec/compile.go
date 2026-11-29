package micromarkspec

import (
	"encoding/json"
	"os"
	"testing"
)

// CompileRecording is parity/micromark-compile/expected.json, the recording of parity/oracle_micromark_compile.cjs.
type CompileRecording struct {
	Packages     map[string]string
	RecordedWith struct{ Node string }

	// HTML is the HTML of each corpus document with the default options, and Variants, for the option sets of the
	// cases, [set, document, HTML] where another set gives other HTML.
	HTML     []string
	Variants [][3]json.RawMessage
	// Docs is the HTML of the cases' own documents: with the default options, then each option set.
	Docs [][]string
	// ParseExtensions is the HTML of the documents of each parse extension case.
	ParseExtensions [][]string
	// Random is, for each random document, the hash of its HTML with the default options and with the dangerous ones.
	Random [][2]string
	// Bytes, Extensions and Twice are outcomes ({"r": HTML} or {"t": [name, message]}).
	Bytes      []json.RawMessage
	Extensions [][]json.RawMessage
	Twice      []json.RawMessage
	Misuse     []Misuse
}

// CompileOptionSet is an option set of the compile cases.
type CompileOptionSet struct {
	AllowDangerousHtml     bool
	AllowDangerousProtocol bool
	DefaultLineEnding      string
}

// CompileCases is parity/micromark-compile/cases.json.
type CompileCases struct {
	OptionSets []CompileOptionSet
	// Docs are documents for the compiler besides the corpus.
	Docs []string
	// ParseExtensions are constructs turned off (`disable.null`) by a parse extension in micromark's options, over
	// documents.
	ParseExtensions []struct {
		Disable []string
		Docs    []string
	}
	// Bytes are [hex, encoding] (encoding nil for none).
	Bytes      [][2]*string
	Extensions []struct {
		Name    string
		Options *CompileOptionSet
		Docs    []string
	}
	Twice  [][2]string
	Misuse []string
}

// LoadCompile reads the compile recording and its cases, from a test of a package in pkgs/. The documents are the
// parse cases' (LoadParse).
func LoadCompile(t *testing.T) (*CompileRecording, *CompileCases) {
	t.Helper()
	var e CompileRecording
	var c CompileCases
	for path, v := range map[string]any{
		"../../parity/micromark-compile/expected.json": &e,
		"../../parity/micromark-compile/cases.json":    &c,
	} {
		raw, err := os.ReadFile(path)
		if err != nil {
			t.Fatal(err)
		}
		if err := json.Unmarshal(raw, v); err != nil {
			t.Fatalf("%s: %v", path, err)
		}
	}
	if e.RecordedWith.Node != "v25.9.0" {
		t.Fatalf("recorded with Node %s, want v25.9.0", e.RecordedWith.Node)
	}
	return &e, &c
}

// CheckVersion fails unless the recording is of package name at version.
func (e *CompileRecording) CheckVersion(t *testing.T, name, version string) {
	t.Helper()
	if got := e.Packages[name]; got != version {
		t.Fatalf("the recording is of %s %q, want %s", name, got, version)
	}
}
