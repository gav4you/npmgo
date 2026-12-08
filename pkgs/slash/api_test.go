package slash

import (
	"testing"

	"github.com/gav4you/npmgo/internal/jsvalue"
)

func TestGoValues(t *testing.T) {
	if got := Slash(`c:\a\b`); got != "c:/a/b" {
		t.Errorf("got %v", got)
	}
	if got := Slash("\xff\\a"); got != "\xff\\a" {
		t.Errorf("invalid UTF-8 is non-ASCII: got %q", got)
	}
	if got := Slash(`\\?\c:\a`); got != `\\?\c:\a` {
		t.Errorf("extended-length path: got %q", got)
	}
}

// panicMessage runs f and gives what it panicked with as a string ("" for no panic).
func panicMessage(f func()) (msg string) {
	defer func() {
		if r := recover(); r != nil {
			if err, ok := r.(error); ok {
				msg = err.Error()
			} else {
				msg = "non-error panic"
			}
		}
	}()
	f()
	return ""
}

func TestErrors(t *testing.T) {
	own := jsvalue.NewObject("replace", func() {})
	for _, c := range []struct {
		path any
		want string
	}{
		{own, "slash: a replace method of the path's own is not modelled"},
		{5, "path.replace is not a function"},
		{nil, "Cannot read properties of null (reading 'replace')"},
		// a nil pointer is null, of whatever type: Slash's own check answers for it
		{(*jsvalue.Object)(nil), "Cannot read properties of null (reading 'replace')"},
		{(*jsvalue.Error)(nil), "Cannot read properties of null (reading 'replace')"},
		{(*jsvalue.TypeError)(nil), "Cannot read properties of null (reading 'replace')"},
		{(*jsvalue.RangeError)(nil), "Cannot read properties of null (reading 'replace')"},
		{Undefined{}, "Cannot read properties of undefined (reading 'replace')"},
		{jsvalue.NewSymbol("x"), "Cannot convert a Symbol value to a string"},
	} {
		if got := panicMessage(func() { Slash(c.path) }); got != c.want {
			t.Errorf("Slash(%v): %q, want %q", c.path, got, c.want)
		}
	}
}
