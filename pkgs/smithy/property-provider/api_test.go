package propertyprovider_test

import (
	"errors"
	"testing"

	"github.com/gav4you/npmgo/internal/jsloop"
	"github.com/gav4you/npmgo/internal/jspromise"
	"github.com/gav4you/npmgo/internal/jsvalue"
	propertyprovider "github.com/gav4you/npmgo/pkgs/smithy/property-provider"
)

// A ProviderError is a Go error.
func TestError(t *testing.T) {
	var err error = propertyprovider.NewCredentialsProviderError("no creds", false)
	var pe *propertyprovider.ProviderError
	if !errors.As(err, &pe) || pe.Constructor() != propertyprovider.ClassCredentialsProviderError || err.Error() != "no creds" {
		t.Errorf("errors.As: %v", err)
	}
	if pe.TryNextLink() != false || pe.Name() != "CredentialsProviderError" {
		t.Errorf("fields: %v %v", pe.TryNextLink(), pe.Name())
	}
	e := propertyprovider.NewProviderError(jsvalue.Undefined{})
	if e.HasOwnMessage() || e.Message() != "" {
		t.Errorf("no own message reads Error.prototype's")
	}
	// `in`: the own properties, message and stack (own or Error.prototype's), what every object inherits
	for name, want := range map[string]bool{"name": true, "tryNextLink": true, "message": true, "stack": true,
		"toString": true, "code": false} {
		if got := e.Has(name); got != want {
			t.Errorf("%q in error = %v", name, got)
		}
	}
}

// settled runs the loop and returns the promise's state and result.
func settled(loop *jsloop.Virtual, p *jspromise.Promise) (jspromise.State, any) {
	loop.Run()
	return p.State(), p.Result()
}

// Providers can be plain Go funcs of any signature.
func TestGoFuncs(t *testing.T) {
	loop := jsloop.NewVirtual(0)
	calls := 0
	provider := func() any { calls++; return calls }
	chain := propertyprovider.Chain(loop, func() { panic(propertyprovider.NewProviderError("skip")) }, provider)
	if st, v := settled(loop, chain()); st != jspromise.Fulfilled || v != 1 {
		t.Errorf("chain: %v %v", st, v)
	}
	m := propertyprovider.Memoize(loop, provider, func(v any) bool { return v.(int) < 3 })
	for i, want := range []int{3, 3, 3} { // the first value, 2, is expired at once and refreshed
		if st, v := settled(loop, m(nil)); st != jspromise.Fulfilled || v != want {
			t.Errorf("memoize call %d: %v %v, want %d", i, st, v, want)
		}
	}
	static := propertyprovider.FromStatic(loop, "s")
	if _, v := settled(loop, static()); v != "s" {
		t.Errorf("fromStatic: %v", v)
	}
	// a nil throw is a rejection with null
	rejecting := propertyprovider.Chain(loop, func() { jspromise.Throw(nil) })
	if st, v := settled(loop, rejecting()); st != jspromise.Rejected || v != nil {
		t.Errorf("a throw of null: %v %v", st, v)
	}
}

// An error made without a message has no own message until Object.assign gives it one.
func TestHasOwnMessage(t *testing.T) {
	if e := propertyprovider.From(jsvalue.NewObject("a", 1.0)); e.HasOwnMessage() || e.Message() != "" {
		t.Errorf("no message: %v %v", e.HasOwnMessage(), e.Message())
	}
	e := propertyprovider.From(jsvalue.NewObject("message", jsvalue.Undefined{}))
	if !e.HasOwnMessage() || !jsvalue.IsUndefined(e.Message()) || len(e.Keys()) != 3 || e.Keys()[2] != "message" {
		t.Errorf("an assigned message: %v %v %v", e.HasOwnMessage(), e.Message(), e.Keys())
	}
	if e := propertyprovider.From(jsvalue.NewObject("message", "m")); !e.HasOwnMessage() || len(e.Keys()) != 2 {
		t.Errorf("a constructed message is not enumerable: %v", e.Keys())
	}
}
