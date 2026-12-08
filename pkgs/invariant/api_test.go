package invariant

import (
	"errors"
	"os"
	"testing"

	"github.com/gav4you/npmgo/internal/jsvalue"
)

func panicOf(f func()) (r any) {
	defer func() { r = recover() }()
	f()
	return nil
}

func TestGoValues(t *testing.T) {
	dev := Load(map[string]string{})
	r := panicOf(func() { dev(false, "a %s %s", 1, int8(2)) })
	var e *Error
	if err, ok := r.(error); !ok || !errors.As(err, &e) || e.Message != "a 1 2" || e.Name != "Invariant Violation" ||
		e.FramesToPop != 1 || e.Error() != "Invariant Violation: a 1 2" {
		t.Fatalf("panicked with %#v", r)
	}
	if r := panicOf(func() { dev(true, "ok") }); r != nil {
		t.Fatalf("true panicked with %v", r)
	}
	r = panicOf(func() { dev(true, Undefined{}) })
	var plain *jsvalue.Error
	if err, ok := r.(error); !ok || !errors.As(err, &plain) || plain.Message != "invariant requires an error message argument" {
		t.Fatalf("no format: %#v", r)
	}
	prod := Load(map[string]string{"NODE_ENV": "production"})
	if r := panicOf(func() { prod(true, Undefined{}) }); r != nil {
		t.Fatalf("production without format panicked with %v", r)
	}
	r = panicOf(func() { prod(0, Undefined{}) })
	if err, ok := r.(error); !ok || !errors.As(err, &e) || e.Name != "Error" || e.FramesToPop != 1 {
		t.Fatalf("minified: %#v", r)
	}
	own := jsvalue.NewObject("replace", func() {})
	r = panicOf(func() { dev(false, own) })
	if err, ok := r.(error); !ok || !errors.As(err, &plain) || plain.Message != "invariant: a replace method of the format's own is not modelled" {
		t.Fatalf("own replace: %#v", r)
	}
}

// TestProcess checks that Invariant is the module loaded with this process's NODE_ENV.
func TestProcess(t *testing.T) {
	_, set := os.LookupEnv("NODE_ENV")
	r := panicOf(func() { Invariant(true, Undefined{}) })
	if production := os.Getenv("NODE_ENV") == "production" && set; production != (r == nil) {
		t.Fatalf("NODE_ENV %q: panicked with %v", os.Getenv("NODE_ENV"), r)
	}
	if env := processEnv(); set != (len(env) == 1) {
		t.Fatalf("processEnv %v", env)
	}
}

// TestNullFormats gives formats that are null: a nil pointer of any type is null, and reading its replace panics with
// V8's TypeError.
func TestNullFormats(t *testing.T) {
	dev := Load(map[string]string{})
	for _, format := range []any{nil, (*jsvalue.Object)(nil), (*jsvalue.Error)(nil), (*jsvalue.TypeError)(nil), (*jsvalue.RangeError)(nil)} {
		r := panicOf(func() { dev(false, format) })
		var e *TypeError
		if err, ok := r.(error); !ok || !errors.As(err, &e) || e.Message != "Cannot read properties of null (reading 'replace')" {
			t.Errorf("format %T: panicked with %#v", format, r)
		}
	}
}

// TestProcessEnv checks that processEnv reads NODE_ENV, and only it, from the environment.
func TestProcessEnv(t *testing.T) {
	t.Setenv("NODE_ENV", "production")
	t.Setenv("NODE_ENW", "development")
	if env := processEnv(); len(env) != 1 || env["NODE_ENV"] != "production" {
		t.Fatalf("processEnv %v", env)
	}
	if r := panicOf(func() { Load(processEnv())(true, Undefined{}) }); r != nil {
		t.Fatalf("production without format panicked with %v", r)
	}
	t.Setenv("NODE_ENV", "")
	if env := processEnv(); len(env) != 1 || env["NODE_ENV"] != "" {
		t.Fatalf("processEnv of an empty NODE_ENV %v", env)
	}
}
