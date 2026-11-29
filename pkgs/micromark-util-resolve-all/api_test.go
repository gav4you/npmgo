package micromarkutilresolveall

import (
	"testing"

	micromarkutiltypes "github.com/gav4you/npmgo/pkgs/micromark-util-types"
)

// counter returns a resolver that captures n and counts its calls in it: each call of counter makes a new closure, as
// each evaluation of a function expression does in JavaScript.
func counter(n *int) micromarkutiltypes.Resolver {
	return func(events *[]*micromarkutiltypes.Event, _ *micromarkutiltypes.TokenizeContext) *[]*micromarkutiltypes.Event {
		*n++
		return events
	}
}

var topLevelCalls int

func topLevel(events *[]*micromarkutiltypes.Event, _ *micromarkutiltypes.TokenizeContext) *[]*micromarkutiltypes.Event {
	topLevelCalls++
	return events
}

// TestResolverIdentity checks how resolvers are told apart: one func on two constructs is called once (as one
// JavaScript function on two constructs), two closures from one factory are two resolvers (as two functions a factory
// made), and a func literal that captures nothing is one value however often it is evaluated, so it is called once,
// where JavaScript would call the two functions its two evaluations make (a documented difference). A method value is
// the other documented difference: each evaluation of x.M is a new func value, called once each, where JavaScript's
// x.m is one function; kept in a variable, it is one resolver.
func TestResolverIdentity(t *testing.T) {
	events := &[]*micromarkutiltypes.Event{}
	ctx := micromarkutiltypes.NewTokenizeContext()
	ctx.Events = events
	run := func(resolvers ...micromarkutiltypes.Resolver) {
		var constructs []*micromarkutiltypes.Construct
		for _, r := range resolvers {
			constructs = append(constructs, &micromarkutiltypes.Construct{ResolveAll: r})
		}
		if got := ResolveAll(constructs, events, ctx); got != events {
			t.Errorf("ResolveAll returned another array")
		}
	}

	topLevelCalls = 0
	run(topLevel, topLevel)
	if topLevelCalls != 1 {
		t.Errorf("one func on two constructs was called %d times, want 1", topLevelCalls)
	}

	var a, b int
	run(counter(&a), counter(&b))
	if a != 1 || b != 1 {
		t.Errorf("two closures from one factory were called %d and %d times, want 1 and 1", a, b)
	}

	calls := 0
	shared := counter(&calls)
	run(shared, counter(&calls), shared)
	if calls != 2 {
		t.Errorf("a closure on two constructs and another one were called %d times in all, want 2", calls)
	}

	// The literal uses a package-level variable, which it does not capture: Go's compiler makes both evaluations one
	// func value, so it is called once (JavaScript would make two functions, and call both).
	literalCalls = 0
	var resolvers []micromarkutiltypes.Resolver
	for range 2 {
		resolvers = append(resolvers, func(events *[]*micromarkutiltypes.Event, _ *micromarkutiltypes.TokenizeContext) *[]*micromarkutiltypes.Event {
			literalCalls++
			return events
		})
	}
	run(resolvers...)
	if literalCalls != 1 {
		t.Errorf("a literal that captures nothing, evaluated twice, was called %d times, want 1 (see Resolver)", literalCalls)
	}

	method := &methodResolver{}
	run(method.resolve, method.resolve)
	if method.calls != 2 {
		t.Errorf("a method value evaluated twice was called %d times, want 2 (see Resolver)", method.calls)
	}
	method.calls = 0
	kept := micromarkutiltypes.Resolver(method.resolve)
	run(kept, kept)
	if method.calls != 1 {
		t.Errorf("a method value kept in a variable, on two constructs, was called %d times, want 1", method.calls)
	}
}

// methodResolver has a resolver as a method.
type methodResolver struct{ calls int }

func (m *methodResolver) resolve(events *[]*micromarkutiltypes.Event, _ *micromarkutiltypes.TokenizeContext) *[]*micromarkutiltypes.Event {
	m.calls++
	return events
}

var literalCalls int

// TestNilConstruct checks that a nil construct, JavaScript's null, panics with the TypeError the original throws,
// after the resolvers before it ran.
func TestNilConstruct(t *testing.T) {
	calls := 0
	defer func() {
		e, ok := recover().(*TypeError)
		if !ok || e.Message != "Cannot read properties of null (reading 'resolveAll')" || calls != 1 {
			t.Errorf("panicked with %v after %d calls, want the TypeError after 1", e, calls)
		}
	}()
	ResolveAll([]*micromarkutiltypes.Construct{{ResolveAll: counter(&calls)}, nil, {ResolveAll: counter(&calls)}},
		&[]*micromarkutiltypes.Event{}, micromarkutiltypes.NewTokenizeContext())
}
