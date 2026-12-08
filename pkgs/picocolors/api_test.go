package picocolors

import (
	"os"
	"os/exec"
	"reflect"
	"runtime"
	"strings"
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

// TestEnvironment checks process.env of environment strings: the value is what follows the first =, the names are
// upper-cased on Windows only, and there the first of two names that differ in case only is kept.
func TestEnvironment(t *testing.T) {
	environ := []string{"Term=dumb", "no_color=", "FORCE_COLOR=a=b", "TERM=xterm", "CI", "=C:=C:\\x"}
	want := map[string]string{"TERM": "dumb", "NO_COLOR": "", "FORCE_COLOR": "a=b", "CI": "", "": "C:=C:\\x"}
	if got := environment(environ, "windows"); !reflect.DeepEqual(got, want) {
		t.Errorf("windows: %q", got)
	}
	want = map[string]string{"Term": "dumb", "no_color": "", "FORCE_COLOR": "a=b", "TERM": "xterm", "CI": "", "": "C:=C:\\x"}
	for _, goos := range []string{"linux", "darwin"} {
		if got := environment(environ, goos); !reflect.DeepEqual(got, want) {
			t.Errorf("%s: %q", goos, got)
		}
	}
	t.Setenv("NPMGO_PICOCOLORS_TEST", "a=b")
	if got := ProcessEnv().Env["NPMGO_PICOCOLORS_TEST"]; got != "a=b" {
		t.Errorf("ProcessEnv: %q", got)
	}
}

// TestProcessModule runs TestProcessModuleChild in two processes, with FORCE_COLOR and with NO_COLOR set: Default and
// the package's CreateColors are the module of the process, which reads its environment when the package is
// initialised.
func TestProcessModule(t *testing.T) {
	if os.Getenv("NPMGO_PICOCOLORS_CHILD") != "" {
		t.Skip("in the child")
	}
	exe, err := os.Executable()
	if err != nil {
		t.Fatal(err)
	}
	for _, c := range []struct{ set, unset, want string }{{"FORCE_COLOR", "NO_COLOR", "true"}, {"NO_COLOR", "FORCE_COLOR", "false"}} {
		cmd := exec.Command(exe, "-test.run=^TestProcessModuleChild$", "-test.count=1", "-test.v")
		for _, kv := range os.Environ() {
			if name, _, _ := strings.Cut(kv, "="); !strings.EqualFold(name, c.unset) {
				cmd.Env = append(cmd.Env, kv)
			}
		}
		cmd.Env = append(cmd.Env, c.set+"=1", "NPMGO_PICOCOLORS_CHILD="+c.want)
		out, err := cmd.CombinedOutput()
		if err != nil || !strings.Contains(string(out), "--- PASS: TestProcessModuleChild") {
			t.Errorf("the child with %s failed (%v):\n%s", c.set, err, out)
		}
	}
}

// TestProcessModuleChild is the child of TestProcessModule.
func TestProcessModuleChild(t *testing.T) {
	want := os.Getenv("NPMGO_PICOCOLORS_CHILD")
	if want == "" {
		t.Skip("run by TestProcessModule")
	}
	on := want == "true"
	if Default.IsColorSupported != on {
		t.Errorf("Default.IsColorSupported = %v, want %v", Default.IsColorSupported, on)
	}
	if got := CreateColors().IsColorSupported; got != on {
		t.Errorf("CreateColors().IsColorSupported = %v, want %v", got, on)
	}
	red := "x"
	if on {
		red = "\x1b[31mx\x1b[39m"
	}
	if got := Default.Red("x"); got != red {
		t.Errorf("Default.Red = %q, want %q", got, red)
	}
	if got := CreateColors().Red("x"); got != red {
		t.Errorf("CreateColors().Red = %q, want %q", got, red)
	}
	if got := CreateColors(Undefined{}).Red("x"); got != red {
		t.Errorf("CreateColors(undefined).Red = %q, want %q", got, red)
	}
}
