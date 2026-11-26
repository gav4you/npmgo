// Package micromarkspec reads the recording of parity/oracle_micromark_util.cjs (parity/micromark-util/expected.json)
// and its cases for the parity tests of the micromark-util packages, and runs the cases' programs that assign to
// micromark-util-symbol's tables.
package micromarkspec

import (
	"encoding/json"
	"fmt"
	"math"
	"os"
	"reflect"
	"strconv"
	"testing"

	"github.com/gav4you/npmgo/internal/jsvalue"
	symbol "github.com/gav4you/npmgo/pkgs/micromark-util-symbol"
	micromarkutiltypes "github.com/gav4you/npmgo/pkgs/micromark-util-types"
)

// Outcome is what a call returned ({"r": value}, with null for undefined) or threw ({"t": [name, message]}). R is a
// string, a float64 or nil.
type Outcome struct {
	R any      `json:"r"`
	T []string `json:"t"`
}

func (o Outcome) String() string {
	if o.T != nil {
		return fmt.Sprintf("throws %s: %s", o.T[0], o.T[1])
	}
	if s, ok := o.R.(string); ok {
		return strconv.QuoteToASCII(s)
	}
	return fmt.Sprintf("%v", o.R)
}

// Same reports whether a and b are the same outcome.
func Same(a, b Outcome) bool {
	if (a.T != nil) != (b.T != nil) {
		return false
	}
	if a.T != nil {
		return reflect.DeepEqual(a.T, b.T)
	}
	return a.R == b.R
}

// Call runs f and returns its outcome: what it returned (a string, a float64, or nil for undefined), or the
// JavaScript error it panicked with. Any other panic is not an outcome and goes on.
func Call(f func() any) (o Outcome) {
	defer func() {
		r := recover()
		if r == nil {
			return
		}
		switch e := r.(type) {
		case *jsvalue.RangeError:
			o = Outcome{T: []string{"RangeError", e.Message}}
		case *jsvalue.TypeError:
			o = Outcome{T: []string{"TypeError", e.Message}}
		case *jsvalue.URIError:
			o = Outcome{T: []string{"URIError", e.Message}}
		default:
			panic(r)
		}
	}()
	return Outcome{R: f()}
}

// Pair is a string the oracle passed to a function, with the outcome.
type Pair struct {
	Input   string
	Outcome Outcome
}

func (p *Pair) UnmarshalJSON(b []byte) error {
	var raw []json.RawMessage
	if err := json.Unmarshal(b, &raw); err != nil {
		return err
	}
	if len(raw) != 2 {
		return fmt.Errorf("a pair has %d items", len(raw))
	}
	if err := json.Unmarshal(raw[0], &p.Input); err != nil {
		return err
	}
	return json.Unmarshal(raw[1], &p.Outcome)
}

// Program is one of the cases' "assigned": entries of micromark-util-symbol's tables to set, and calls to make.
type Program struct {
	Set   map[string]map[string]json.RawMessage
	Calls [][]json.RawMessage
}

// Expected is parity/micromark-util/expected.json.
type Expected struct {
	Packages     map[string]string
	RecordedWith struct{ Node, Icu, Unicode string }
	Exports      map[string][][2]string

	HtmlBlockNames, HtmlRawNames []string

	Encode, NormalizeIdentifier, DecodeString []Pair

	NormalizeIdentifierCodePoints [][2]json.RawMessage

	DecodeNumeric      [][3]json.RawMessage
	DecodeNumericSweep struct {
		Max   int
		Ten   [][2]int `json:"10"`
		Sixty [][2]int `json:"16"`
	}

	DecodeStringNames struct {
		Count      int
		Exceptions []string
	}
	DecodeStringEscapes []string

	Uri        [][5]json.RawMessage
	UriNullish []Outcome

	Classify struct {
		Domain                  [2]int
		Whitespace, Punctuation [][2]int
		Special                 []Outcome
	}

	EntityPrograms [][]Outcome
	Plain          [][]Outcome
	Assigned       struct{ Default, Development [][]Outcome }
}

// Cases is parity/micromark-util/cases.json, the parts the tests read.
type Cases struct {
	Classify struct {
		Domain  [2]int
		Special []json.RawMessage
	}
	EntityPrograms []struct {
		Set    map[string]string
		Delete []string
		Calls  []string
	}
	Assigned []Program
}

// Load reads the recording and the cases, from a test of a package two directories below the repository's root (a
// package of pkgs/, or this one).
func Load(t *testing.T) (*Expected, *Cases) {
	t.Helper()
	var e Expected
	var c Cases
	for path, v := range map[string]any{"../../parity/micromark-util/expected.json": &e, "../../parity/micromark-util/cases.json": &c} {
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
func (e *Expected) CheckVersion(t *testing.T, name, version string) {
	t.Helper()
	if got := e.Packages[name]; got != version {
		t.Fatalf("the recording is of %s %q, want %s", name, got, version)
	}
}

// Number is the number of a value spec: a JSON number, or {"$": "num", "v": text} for NaN, ±Infinity and -0.
func Number(t *testing.T, raw json.RawMessage) float64 {
	t.Helper()
	var f float64
	if err := json.Unmarshal(raw, &f); err == nil {
		return f
	}
	var spec map[string]string
	if err := json.Unmarshal(raw, &spec); err != nil || spec["$"] != "num" || len(spec) != 2 {
		t.Fatalf("not a number spec: %s", raw)
	}
	switch spec["v"] {
	case "NaN":
		return math.NaN()
	case "Infinity":
		return math.Inf(1)
	case "-Infinity":
		return math.Inf(-1)
	case "-0":
		return math.Copysign(0, -1)
	}
	f, err := strconv.ParseFloat(spec["v"], 64)
	if err != nil {
		t.Fatalf("bad number spec %s", raw)
	}
	return f
}

// Code is the Code of a value spec: null, or a number spec.
func Code(t *testing.T, raw json.RawMessage) micromarkutiltypes.Code {
	t.Helper()
	if string(raw) == "null" {
		return micromarkutiltypes.Null
	}
	return micromarkutiltypes.Num(Number(t, raw))
}

// String is the string of a JSON string.
func String(t *testing.T, raw json.RawMessage) string {
	t.Helper()
	var s string
	if err := json.Unmarshal(raw, &s); err != nil {
		t.Fatalf("not a string: %s", raw)
	}
	return s
}

// Func is a function of the cases' calls, given the raw arguments of a call.
type Func func(t *testing.T, args []json.RawMessage) Outcome

// RunPrograms runs each program of the cases' "assigned" whose calls are all to funcs, three ways: with nothing
// assigned, which must give "plain"; with its assignments made to micromark-util-symbol's tables, which must give
// the development build's results (the port reads the tables when it runs, as the development builds do); and it
// checks that the recording shows the default build unchanged by the assignments. It returns how many programs it
// ran: a program with a call to a function that is not in funcs is left out (this package's own test gives all the
// functions, and so leaves none out).
func RunPrograms(t *testing.T, e *Expected, c *Cases, funcs map[string]Func) int {
	t.Helper()
	if len(e.Plain) != len(c.Assigned) || len(e.Assigned.Default) != len(c.Assigned) || len(e.Assigned.Development) != len(c.Assigned) {
		t.Fatalf("%d programs, %d plain, %d default, %d development recorded", len(c.Assigned), len(e.Plain),
			len(e.Assigned.Default), len(e.Assigned.Development))
	}
	ran := 0
	for i, p := range c.Assigned {
		runnable := true
		for _, call := range p.Calls {
			var name string
			json.Unmarshal(call[0], &name)
			if funcs[name] == nil {
				runnable = false
			}
		}
		if !runnable {
			continue
		}
		ran++
		calls := func() []Outcome {
			var out []Outcome
			for _, call := range p.Calls {
				var name string
				json.Unmarshal(call[0], &name)
				out = append(out, funcs[name](t, call[1:]))
			}
			return out
		}
		compare := func(what string, got, want []Outcome) {
			t.Helper()
			if len(got) != len(want) {
				t.Errorf("program %d %s: %d outcomes, want %d", i, what, len(got), len(want))
				return
			}
			for k := range got {
				if !Same(got[k], want[k]) {
					t.Errorf("program %d call %d %s: %v, want %v", i, k, what, got[k], want[k])
				}
			}
		}
		compare("without the assignments", calls(), e.Plain[i])
		compare("(the recording of the default build)", e.Assigned.Default[i], e.Plain[i])
		restore := assign(t, p.Set)
		got := calls()
		restore()
		compare("with "+fmt.Sprint(keys(p.Set))+" assigned (the development build)", got, e.Assigned.Development[i])
	}
	return ran
}

func keys(set map[string]map[string]json.RawMessage) []string {
	var out []string
	for table, entries := range set {
		for k := range entries {
			out = append(out, table+"."+k)
		}
	}
	return out
}

// assign makes the assignments of set to symbol.Codes, symbol.Constants and symbol.Values (by the js tags of their
// fields) and returns a func that puts the old values back.
func assign(t *testing.T, set map[string]map[string]json.RawMessage) func() {
	t.Helper()
	type saved struct {
		field reflect.Value
		old   reflect.Value
	}
	var undo []saved
	for table, entries := range set {
		var rv reflect.Value
		switch table {
		case "codes":
			rv = reflect.ValueOf(&symbol.Codes).Elem()
		case "constants":
			rv = reflect.ValueOf(&symbol.Constants).Elem()
		case "values":
			rv = reflect.ValueOf(&symbol.Values).Elem()
		default:
			t.Fatalf("no table %s", table)
		}
		for key, raw := range entries {
			field := fieldByTag(rv, key)
			if !field.IsValid() {
				t.Fatalf("no %s.%s", table, key)
			}
			old := reflect.New(field.Type()).Elem()
			old.Set(field)
			undo = append(undo, saved{field, old})
			switch field.Interface().(type) {
			case micromarkutiltypes.Code:
				field.Set(reflect.ValueOf(Code(t, raw)))
			case float64:
				field.SetFloat(Number(t, raw))
			case string:
				field.SetString(String(t, raw))
			default:
				t.Fatalf("%s.%s has type %s", table, key, field.Type())
			}
		}
	}
	return func() {
		for i := len(undo) - 1; i >= 0; i-- {
			undo[i].field.Set(undo[i].old)
		}
	}
}

func fieldByTag(rv reflect.Value, key string) reflect.Value {
	for i := 0; i < rv.NumField(); i++ {
		if rv.Type().Field(i).Tag.Get("js") == key {
			return rv.Field(i)
		}
	}
	return reflect.Value{}
}
