package smithyspec

import (
	"strings"
	"testing"
)

// packageOf is the package a step's export or class belongs to ("util-utf8 (browser)/toUtf8" is "util-utf8
// (browser)").
func packageOf(name string) string {
	if i := strings.Index(name, "/"); i >= 0 {
		return name[:i]
	}
	return name
}

// Touches reports whether a case calls an export or a class of the package pkg.
func Touches(c *Case, pkg string) bool {
	for _, s := range c.Steps {
		if (s.Call != "" && packageOf(s.Call) == pkg) || (s.New != "" && packageOf(s.New) == pkg) {
			return true
		}
	}
	return false
}

// Check runs, against the ports, every case that calls the package pkg, and fails t on each difference from the
// recording. It returns the number of cases run.
func Check(t *testing.T, pkg string) int {
	t.Helper()
	f, e, err := Load()
	if err != nil {
		t.Fatal(err)
	}
	api := Ports()
	n, bad := 0, 0
	for i := range f.Cases {
		c := &f.Cases[i]
		if !Touches(c, pkg) {
			continue
		}
		n++
		got := Run(c, api)
		if !Same(got, e.Cases[i].Trace) {
			bad++
			if bad <= 20 {
				t.Errorf("%s:\n got  %s\n want %s", c.Name, got, e.Cases[i].Trace)
			}
		}
	}
	if n == 0 {
		t.Fatalf("no case calls %s", pkg)
	}
	if bad > 0 {
		t.Errorf("%s: %d of %d cases differ", pkg, bad, n)
	}
	return n
}
