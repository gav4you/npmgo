package utils

import (
	"runtime"
	"testing"
	"time"

	"github.com/gav4you/npmgo/internal/jsvalue"
)

// TestMarks checks the mark of a normalized alias object: kept beside it, found again, and dropped when the object is
// collected.
func TestMarks(t *testing.T) {
	out := NormalizeAliases(jsvalue.NewObject("@", "/src")).(*jsvalue.Object)
	if !IsNormalized(out) || NormalizeAliases(out) != any(out) {
		t.Fatal("a normalized object is not marked")
	}
	if len(out.SymbolKeys()) != 0 {
		t.Error("the mark is a property of the object")
	}
	own := jsvalue.NewObject("a", "b")
	own.SetSymbol(NormalizedAliasSymbol, true)
	if NormalizeAliases(own) != any(own) {
		t.Error("an object with the symbol is not normalized")
	}
	marks.Lock()
	before := len(marks.set)
	marks.Unlock()
	for i := 0; i < 100; i++ {
		NormalizeAliases(jsvalue.NewObject("k", "v"))
	}
	runtime.KeepAlive(out)
	deadline := time.Now().Add(5 * time.Second)
	for {
		runtime.GC()
		marks.Lock()
		n := len(marks.set)
		marks.Unlock()
		if n <= before {
			break
		}
		if time.Now().After(deadline) {
			t.Fatalf("%d marks of collected objects are left", n-before)
		}
		time.Sleep(10 * time.Millisecond)
	}
}
