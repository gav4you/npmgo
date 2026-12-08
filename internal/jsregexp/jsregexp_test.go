package jsregexp

import (
	"regexp"
	"testing"
)

func TestExec(t *testing.T) {
	re := New("b+", "g", regexp.MustCompile("b+"))
	if re.Source() != "b+" || re.Flags() != "g" || !re.Global() || re.String() != "/b+/g" || re.Regexp() == nil {
		t.Fatalf("props %q %q %v %q", re.Source(), re.Flags(), re.Global(), re.String())
	}
	s := "😀bb\xffb" // the invalid byte is one code unit
	for _, want := range []struct{ index, last int }{{2, 4}, {5, 6}} {
		m := re.Exec(s)
		if m == nil || m.Index != want.index || re.LastIndex != want.last {
			t.Fatalf("exec %+v lastIndex %d, want %+v", m, re.LastIndex, want)
		}
	}
	if m := re.Exec(s); m != nil || re.LastIndex != 0 {
		t.Fatalf("exec at the end %+v %d", m, re.LastIndex)
	}
	re.LastIndex = 1 // between the halves of 😀: the search starts after it
	if m := re.Exec(s); m == nil || m.Index != 2 || m.Text != "bb" {
		t.Fatalf("mid pair %+v", m)
	}
	re.LastIndex = 7 // past the end
	if re.Test(s) || re.LastIndex != 0 {
		t.Fatal("past the end")
	}
	re.LastIndex = -5
	if m := re.Exec(s); m == nil || m.Index != 2 {
		t.Fatalf("negative lastIndex %+v", m)
	}
	one := New("b", "", regexp.MustCompile("b"))
	one.LastIndex = 4
	if m := one.Exec("abab"); m == nil || m.Index != 1 || one.LastIndex != 4 || one.Global() {
		t.Fatalf("non-global %+v %d", m, one.LastIndex)
	}
	if one.Test("xyz") || one.LastIndex != 4 {
		t.Fatal("non-global failure changed lastIndex")
	}
	// only g is read of the flags
	if other := New("b", "imsuy", regexp.MustCompile("b")); other.Global() || other.Flags() != "imsuy" || other.String() != "/b/imsuy" {
		t.Fatalf("flags without g: global %v, %q", other.Global(), other.String())
	}
	if both := New("b", "gi", regexp.MustCompile("b")); !both.Global() {
		t.Fatal("flags gi are not global")
	}
}
