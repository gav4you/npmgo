package wrappy

import (
	"testing"

	"github.com/gav4you/npmgo/internal/jsfunc"
	"github.com/gav4you/npmgo/internal/jsvalue"
)

// TestObjectKeysOfNull checks that a nil Go map (null to the model) has no keys: Object.keys throws for it.
func TestObjectKeysOfNull(t *testing.T) {
	defer func() {
		if e, ok := recover().(*jsvalue.TypeError); !ok || e.Message != "Cannot convert undefined or null to object" {
			t.Errorf("recovered %v", e)
		}
	}()
	ObjectKeys(map[string]int(nil))
}

// listed is a function value that lists own keys, and counts how often it is asked for them.
type listed struct{ asked int }

func (f *listed) JSTypeOf() string             { return "function" }
func (f *listed) CallJS(args ...any) any       { return nil }
func (f *listed) OwnPropertyKeys() []string    { f.asked++; return []string{"a"} }
func (f *listed) HasOwnProperty(k string) bool { return true }
func (f *listed) Get(k string) any             { return 1.0 }

// TestCallbackReturned checks that a wrapped function that returns its callback itself copies nothing onto it
// (ret !== cb is false): the callback's keys are not even listed.
func TestCallbackReturned(t *testing.T) {
	cb := &listed{}
	wrapper := Wrappy(jsfunc.New("fn", 1, func(this any, args ...any) any { return args[0] })).(*jsfunc.Func)
	if got := wrapper.CallJS(cb); got != cb || cb.asked != 0 {
		t.Errorf("got %v, and the callback's keys were listed %d times", got, cb.asked)
	}
}
