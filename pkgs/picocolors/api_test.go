package picocolors

import (
	"os"
	"reflect"
	"runtime"
	"sync"
	"testing"
)

func TestProcessEnv(t *testing.T) {
	env := ProcessEnv()
	if !reflect.DeepEqual(env.Argv, os.Args) {
		t.Errorf("Argv = %q, want os.Args", env.Argv)
	}
	if want := platform(runtime.GOOS); env.Platform != want {
		t.Errorf("Platform = %q, want %q", env.Platform, want)
	}
	for goos, want := range map[string]string{"windows": "win32", "linux": "linux", "darwin": "darwin", "illumos": "sunos", "solaris": "sunos"} {
		if got := platform(goos); got != want {
			t.Errorf("platform(%q) = %q, want %q", goos, got, want)
		}
	}
	if Default.IsColorSupported != Load(env).IsColorSupported {
		t.Error("Default differs from Load(ProcessEnv())")
	}
	if got := CreateColors(true).Red("x"); got != "\x1b[31mx\x1b[39m" {
		t.Errorf("CreateColors(true).Red = %q", got)
	}
}

func TestGoValues(t *testing.T) {
	c := Load(Env{Env: map[string]string{"FORCE_COLOR": "1"}})
	if c.IsColorSupported != true {
		t.Fatal("FORCE_COLOR")
	}
	for _, x := range []struct {
		in   any
		want string
	}{
		{int64(7), "\x1b[1m7\x1b[22m"},
		{"a\x1b[22mb", "\x1b[1ma\x1b[22mb\x1b[22m"}, // a close before open's length is not searched
		{"abcd\x1b[22mb", "\x1b[1mabcd\x1b[22m\x1b[1mb\x1b[22m"},
		{"\xff\xff\xff\xff\x1b[22m", "\x1b[1m\xff\xff\xff\xff\x1b[22m\x1b[1m\x1b[22m"}, // each invalid byte is a unit
	} {
		if got := c.Bold(x.in); got != x.want {
			t.Errorf("Bold(%q) = %q, want %q", x.in, got, x.want)
		}
	}
	if _, ok := c.Get("nothing").(Undefined); !ok {
		t.Error("Get of another name")
	}
	if c.Get("isColorSupported") != true {
		t.Error("Get(isColorSupported)")
	}
	off := c.CreateColors(0)
	if off.Get("isColorSupported") != 0 {
		t.Errorf("Get(isColorSupported) of CreateColors(0): %v", off.Get("isColorSupported"))
	}
	if off.IsColorSupported != 0 || off.Red(int8(3)) != "3" {
		t.Errorf("CreateColors(0): %v %q", off.IsColorSupported, off.Red(3))
	}
}

// TestConcurrent formats from several goroutines (run with -race).
func TestConcurrent(t *testing.T) {
	c := CreateColors(true)
	var wg sync.WaitGroup
	for i := 0; i < 8; i++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			for j := 0; j < 100; j++ {
				if c.Red(j) == "" {
					t.Error("empty")
				}
			}
		}()
	}
	wg.Wait()
}
