package smithyspec

import (
	"encoding/json"
	"fmt"
	"strings"
	"testing"
	"time"
)

// Deadline is the time a case may take (each takes well under a millisecond). A case that takes longer (a change of a
// port that makes a loop endless) fails the test, which then ends at once, before a loop that appends can grow the
// test binary far.
const Deadline = 2 * time.Second

// RunWithin runs a case with Deadline, and turns a harness panic or a case that does not return into a test failure
// that ends the test.
func RunWithin(t *testing.T, c *Case, api *API) json.RawMessage {
	t.Helper()
	type result struct {
		trace json.RawMessage
		err   any
	}
	done := make(chan result, 1)
	go func() {
		defer func() {
			if r := recover(); r != nil {
				done <- result{err: r}
			}
		}()
		done <- result{trace: Run(c, api)}
	}()
	select {
	case r := <-done:
		if r.err != nil {
			t.Fatalf("%s: %v", c.Name, r.err)
		}
		return r.trace
	case <-time.After(Deadline):
		t.Fatalf("%s: the case does not return within %v", c.Name, Deadline)
	}
	panic(fmt.Sprintf("%s: unreachable", c.Name))
}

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
	return touches(c.Steps, pkg)
}

func touches(steps []Step, pkg string) bool {
	for _, s := range steps {
		if (s.Call != "" && packageOf(s.Call) == pkg) || (s.New != "" && packageOf(s.New) == pkg) || touches(s.Group, pkg) {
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
		got := RunWithin(t, c, api)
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
