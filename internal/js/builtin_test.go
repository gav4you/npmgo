package js

import (
	"sort"
	"sync"
	"testing"

	"github.com/gav4you/npmgo/internal/jsvalue"
)

// builtinsAtStart is the number of function values of inherited properties that exist once the package has started,
// before any test reads a property.
var builtinsAtStart = len(builtins)

// TestBuiltinsMadeAtStart checks that the function value of each property an object inherits (ObjectPrototypeNames) is
// made when the package starts, not when it is first read: the map that holds them is then only read, and goroutines
// can read through it at once. Unlike TestBuiltinsInParallel, it needs neither -race nor an order of the tests.
func TestBuiltinsMadeAtStart(t *testing.T) {
	if builtinsAtStart != len(ObjectPrototypeNames) {
		t.Errorf("%d of the %d inherited properties have their value when the package starts", builtinsAtStart,
			len(ObjectPrototypeNames))
	}
}

// TestBuiltinsInParallel reads every inherited property of fresh objects and of errors from several goroutines at once
// (run it with -race), and checks that each read gives that property's one function value, as each read of
// Object.prototype.toString gives the same function. (An error reads an object's values in this model: see errorProp.)
func TestBuiltinsInParallel(t *testing.T) {
	names := make([]string, 0, len(ObjectPrototypeNames))
	for name := range ObjectPrototypeNames {
		names = append(names, name)
	}
	sort.Strings(names)
	read := func(v any) []any {
		got := make([]any, len(names))
		for i, name := range names {
			got[i] = Get(v, name)
		}
		return got
	}
	got := make([][]any, 16)
	var wg sync.WaitGroup
	for g := range got {
		wg.Add(1)
		go func() {
			defer wg.Done()
			if g%2 == 0 {
				got[g] = read(jsvalue.NewObject())
			} else {
				got[g] = read(&jsvalue.TypeError{Message: "x"})
			}
		}()
	}
	wg.Wait()
	for g := range got {
		for i, name := range names {
			if b, ok := got[g][i].(*Builtin); !ok || b == nil || b.Name != name {
				t.Errorf("goroutine %d read %s as %#v", g, name, got[g][i])
			} else if b != got[0][i] {
				t.Errorf("goroutine %d read %s as another function than goroutine 0 did", g, name)
			}
		}
	}
}
