package jestregexutil

import (
	"runtime"
	"testing"

	"github.com/gav4you/npmgo/internal/jsfunc"
	"github.com/gav4you/npmgo/internal/jsvalue"
)

// TestNotModelled checks that a value with a replace of its own panics with an Error that says so.
func TestNotModelled(t *testing.T) {
	for _, f := range []func(any){
		func(v any) { ForSep("/").EscapeStrForRegex(v) },
		func(v any) { ForSep("\\").EscapePathForRegex(v) },
		func(v any) { ForSep("\\").ReplacePathSepForRegex(v) },
	} {
		func() {
			defer func() {
				if _, ok := recover().(*Error); !ok {
					t.Error("no Error")
				}
			}()
			f(jsvalue.NewObject("replace", jsfunc.New("replace", 2, nil)))
		}()
	}
}

// TestProcess checks the functions of this process.
func TestProcess(t *testing.T) {
	want := "/"
	if runtime.GOOS == "windows" {
		want = "\\"
	}
	if Sep != want {
		t.Errorf("Sep %q", Sep)
	}
	if got := EscapePathForRegex("a.b"); got != "a\\.b" {
		t.Errorf("EscapePathForRegex %q", got)
	}
	if got := EscapeStrForRegex("$"); got != "\\$" {
		t.Errorf("EscapeStrForRegex %q", got)
	}
	if got := ReplacePathSepForRegex("x"); got != "x" {
		t.Errorf("ReplacePathSepForRegex %v", got)
	}
}
