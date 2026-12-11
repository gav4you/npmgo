package fastsafestringify

import (
	"testing"

	"github.com/gav4you/npmgo/internal/jsfunc"
	"github.com/gav4you/npmgo/internal/jsvalue"
)

// thrower is a host object whose read of toJSON throws (a Proxy whose get trap throws for that key).
type thrower struct{ reads *int }

func (h thrower) Get(key string) any {
	if key == "toJSON" {
		*h.reads++
		panic(&jsvalue.Error{Message: "no toJSON"})
	}
	return jsvalue.Undefined{}
}

// TestToJSONReadThrows checks the original's try { if (typeof val.toJSON === 'function') return } catch (_) { return }
// of the stable variant: a value whose toJSON cannot be read is left alone by the walk (which does not throw), and
// JSON.stringify then reads it again, throws, and gives the string of an error.
func TestToJSONReadThrows(t *testing.T) {
	reads := 0
	obj := jsvalue.NewObject("b", 1.0, "a", thrower{&reads})
	if got := Stable(obj, jsvalue.Undefined{}, jsvalue.Undefined{}); got != unserializable {
		t.Errorf("got %v", got)
	}
	if reads != 2 {
		t.Errorf("toJSON read %d times, want 2 (the walk and JSON.stringify)", reads)
	}
	// the walk had replaced nothing, and everything is restored
	if len(arr) != 0 || len(obj.Keys()) != 2 || obj.Keys()[0] != "b" {
		t.Errorf("arr %v, keys %v", arr, obj.Keys())
	}
}

// TestGoPanicNotCaught checks that only a JavaScript error is what the original's catch (_) catches: a panic of
// another kind in a replacer is not turned into the string of an error.
func TestGoPanicNotCaught(t *testing.T) {
	defer func() {
		if r := recover(); r != "a failure of Go" {
			t.Errorf("recovered %v", r)
		}
		arr = nil
	}()
	Stringify(jsvalue.NewObject("a", 1.0), jsfunc.New("replacer", 2, func(any, ...any) any { panic("a failure of Go") }), jsvalue.Undefined{})
	t.Error("no panic")
}
