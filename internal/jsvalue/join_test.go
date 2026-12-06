package jsvalue

import (
	"math"
	"testing"
)

// TestJoinCycles checks Array.prototype.toString and join with arrays that hold themselves, against V8 (Node v25.9.0,
// probe1 of the shared-code fixes of 2026-12-06): an array met again while it is being joined gives "", and one met
// again after its join has ended is joined again. Before, such an array never returned (a Go stack overflow).
func TestJoinCycles(t *testing.T) {
	self := NewArray(1.0)
	self.Push(self)
	self.Push(2.0)
	b := NewArray(1.0)
	mutualA := NewArray()
	mutualB := NewArray(mutualA)
	mutualA.Push(mutualB)
	deeper := NewArray(1.0)
	deeper.Push(NewArray(deeper))
	withSep := NewArray(1.0)
	withSep.Push(withSep)
	nestedSep := NewArray(1.0)
	nestedSep.Push(NewArray(nestedSep, 3.0))
	again := NewArray(1.0)
	againB := NewArray(again, again)
	again.Push(againB)
	slice := make([]any, 2)
	slice[0] = 1.0
	slice[1] = slice
	for _, c := range []struct {
		name string
		got  string
		want string
	}{
		{"self in the middle", ToString(self), "1,,2"},
		{"the same array twice", ToString(NewArray(b, b)), "1,1"},
		{"the same array twice, nested", ToString(NewArray(NewArray(b), NewArray(b, b))), "1,1,1"},
		{"two arrays that hold each other", ToString(mutualA) + "|" + ToString(mutualB), "|"},
		{"self, deeper", ToString(deeper), "1,"},
		{"self with a separator", JoinArray(withSep, "-"), "1-"},
		{"self with a separator, nested", JoinArray(nestedSep, "-"), "1-,3"},
		{"a cycle met again after it was left", ToString(again) + "|" + ToString(againB), "1,,|1,,1,"},
		{"nested arrays", ToString(NewArray(1.0, NewArray(2.0, NewArray(3.0, NewArray(4.0))))), "1,2,3,4"},
		{"null and undefined", ToString(NewArray(nil, Undefined{}, 1.0, NewArray(nil), NewArray(Undefined{}, 2.0))), ",,1,,,2"},
		{"empty arrays", ToString(NewArray(NewArray(), NewArray(NewArray()), NewArray(NewArray(), NewArray()))), ",,,"},
		{"a Go slice that holds itself", ToString(slice), "1,"},
		{"String of an array that holds itself", String(self), "1,,2"},
		{"Join of an array's items: the array itself is joined once more", Join(withSep.Items(), "-"), "1-1,"},
	} {
		if c.got != c.want {
			t.Errorf("%s: %q, want %q", c.name, c.got, c.want)
		}
	}
	if got := ToNumber(self); !math.IsNaN(got) {
		t.Errorf("ToNumber of an array that holds itself: %v", got)
	}
}

// TestBytesString checks that a []byte, a Uint8Array to the ports, has a Uint8Array's string: its bytes joined with
// commas, also as an element of an array, and the number of that string (V8, probe1). Before, it was
// "[object Object]".
func TestBytesString(t *testing.T) {
	for _, c := range []struct {
		name string
		got  string
		want string
	}{
		{"bytes", ToString([]byte{1, 2, 255}), "1,2,255"},
		{"empty", ToString([]byte{}), ""},
		{"nil", ToString([]byte(nil)), ""},
		{"String", String([]byte{7, 8}), "7,8"},
		{"in an array", ToString(NewArray([]byte{1, 2}, 3.0, []byte{})), "1,2,3,"},
		{"joined with a separator", JoinArray([]byte{1, 2}, "-"), "1-2"},
		{"in an array joined with a separator", Join([]any{[]byte{1, 2}, 3.0}, "-"), "1,2-3"},
	} {
		if c.got != c.want {
			t.Errorf("%s: %q, want %q", c.name, c.got, c.want)
		}
	}
	if got := ToNumber([]byte{5}); got != 5 {
		t.Errorf("ToNumber of one byte: %v", got)
	}
	if got := ToNumber([]byte{}); got != 0 {
		t.Errorf("ToNumber of no byte: %v", got)
	}
	if got := ToNumber([]byte{1, 2}); !math.IsNaN(got) {
		t.Errorf("ToNumber of two bytes: %v", got)
	}
}
