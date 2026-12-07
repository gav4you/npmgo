package moduledetailsfrompath

import (
	"runtime"
	"testing"

	"github.com/gav4you/npmgo/internal/jsfunc"
	"github.com/gav4you/npmgo/internal/jsvalue"
)

// TestNotModelled checks that a file with a split of its own panics with an Error that says so.
func TestNotModelled(t *testing.T) {
	defer func() {
		if e, ok := recover().(*Error); !ok || e.Message != "module-details-from-path: a split method of the file's own is not modelled" {
			t.Errorf("got %v", e)
		}
	}()
	Load("/")(jsvalue.NewObject("split", jsfunc.New("split", 1, nil)))
}

// TestSep checks the sep of this process.
func TestSep(t *testing.T) {
	want := "/"
	if runtime.GOOS == "windows" {
		want = "\\"
	}
	if Sep != want {
		t.Errorf("Sep %q", Sep)
	}
	if got := ModuleDetailsFromPath(want + "node_modules" + want + "a" + want + "b.js").(*jsvalue.Object); got.Get("name") != "a" {
		t.Errorf("got %v", got.Get("name"))
	}
}
