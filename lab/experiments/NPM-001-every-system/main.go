// Command NPM-001-every-system runs all tests of npmgo on this computer. Then it plants a mistake in three
// ports, one at a time, and their tests have to notice.
package main

import (
	"bufio"
	"encoding/json"
	"errors"
	"fmt"
	"maps"
	"os"
	"os/exec"
	"path"
	"path/filepath"
	"slices"
	"strings"
	"time"
)

const root = "../../.."

func main() {
	ok := true
	// A port of a package that has a second build for Node's condition "development" has both.
	for _, tag := range []string{"", "npmgo_development"} {
		start := time.Now()
		r, err := test("./...", "-tags="+tag)
		if err != nil {
			fmt.Fprintln(os.Stderr, err)
			os.Exit(2)
		}
		fmt.Printf("%s: %d packages with tests, %d tests passed, %d skipped, %d failed, in %v\n",
			build(tag), r.packages, r.passed, len(r.skipped), len(r.failed), time.Since(start).Round(time.Second))
		for _, name := range slices.Sorted(maps.Keys(r.skipped)) {
			fmt.Printf("\tskipped: %s: %s\n", name, r.skipped[name])
		}
		for _, name := range slices.Sorted(maps.Keys(r.failed)) {
			fmt.Printf("\tFAILED: %s\n%s\n", name, r.failed[name])
			ok = false
		}
	}
	for _, m := range mistakes {
		noticed, err := m.plant()
		if err != nil {
			fmt.Fprintln(os.Stderr, err)
			os.Exit(2)
		}
		if noticed {
			fmt.Printf("%s with %q instead of %q: its tests notice\n", m.file, m.new, m.old)
		} else {
			fmt.Printf("%s with %q instead of %q: ITS TESTS DON'T NOTICE\n", m.file, m.new, m.old)
			ok = false
		}
	}
	if !ok {
		os.Exit(1)
	}
}

func build(tag string) string {
	if tag == "" {
		return "Default build"
	}
	return "Development build"
}

type result struct {
	packages, passed int
	skipped          map[string]string // the name of a test, and why
	failed           map[string]string // the name of a test or a package, and what it printed
	noticed          bool              // a test failed, and not only the compiler
}

// test runs the tests of some packages again, also if Go remembers their result.
func test(packages string, flags ...string) (result, error) {
	r := result{skipped: map[string]string{}, failed: map[string]string{}}
	cmd := exec.Command("go", append(append([]string{"test", "-json", "-count=1", "-timeout=60m"}, flags...), packages)...)
	cmd.Dir = root
	cmd.Stderr = os.Stderr
	out, err := cmd.StdoutPipe()
	if err != nil {
		return r, err
	}
	if err := cmd.Start(); err != nil {
		return r, err
	}
	output := map[string]*strings.Builder{} // of every test
	running := map[string]string{}          // tests that haven't ended, and their package
	lines := bufio.NewScanner(out)
	lines.Buffer(nil, 64<<20)
	for lines.Scan() {
		var e struct{ Action, Package, ImportPath, Test, Output string }
		if err := json.Unmarshal(lines.Bytes(), &e); err != nil {
			return r, fmt.Errorf("%w: %s", err, lines.Text())
		}
		name := strings.TrimPrefix(e.Package+e.ImportPath, "github.com/gav4you/npmgo/")
		if e.Test != "" {
			name += " " + e.Test
		}
		if output[name] == nil {
			output[name] = &strings.Builder{}
		}
		switch e.Action {
		case "run":
			running[name] = e.Package
		case "pass", "skip", "fail":
			delete(running, name)
		}
		switch e.Action {
		case "output", "build-output":
			output[name].WriteString(e.Output)
		case "pass":
			if e.Test == "" {
				r.packages++
			} else {
				r.passed++
			}
		case "skip":
			if e.Test != "" { // otherwise it's a package without tests
				r.skipped[name] = reason(output[name].String())
			}
		case "fail", "build-fail":
			r.failed[name] = short(output[name].String())
			r.noticed = r.noticed || e.Test != ""
			for test, of := range running {
				if e.Test == "" && of == e.Package { // the program stopped in the middle of it
					r.failed[test] = short(output[test].String())
					r.noticed = true
				}
			}
		}
	}
	if err := lines.Err(); err != nil {
		return r, err
	}
	var exit *exec.ExitError
	if err := cmd.Wait(); err != nil && !(errors.As(err, &exit) && len(r.failed) > 0) {
		return r, err
	}
	return r, nil
}

// short leaves out the middle of a long text.
func short(text string) string {
	if len(text) > 8000 {
		return text[:4000] + "\n[…]\n" + text[len(text)-4000:]
	}
	return text
}

// reason is the line in which a skipped test says why.
func reason(output string) string {
	for line := range strings.Lines(output) {
		if line = strings.TrimSpace(line); line != "" && !strings.HasPrefix(line, "===") && !strings.HasPrefix(line, "---") {
			return line
		}
	}
	return "it doesn't say why"
}

// A mistake is one that a person could make in a port.
type mistake struct{ file, old, new string }

var mistakes = []mistake{
	{"pkgs/ms/ms.go", "d = h * 24", "d = h * 12"},
	{"pkgs/escape-html/escapehtml.go", `escape = "&#39;"`, `escape = "&apos;"`},
	{"pkgs/range-parser/rangeparser.go", "start > end", "start >= end"},
}

// plant says whether the tests of the port notice the mistake. Go compiles another file in place of the port's,
// so the repository stays as it is.
func (m mistake) plant() (noticed bool, err error) {
	dir, err := os.MkdirTemp("", "NPM-001")
	if err != nil {
		return false, err
	}
	defer os.RemoveAll(dir)
	file, err := filepath.Abs(filepath.Join(root, m.file))
	if err != nil {
		return false, err
	}
	text, err := os.ReadFile(file)
	if err != nil {
		return false, err
	}
	if strings.Count(string(text), m.old) != 1 {
		return false, fmt.Errorf("%s doesn't have %q once", m.file, m.old)
	}
	wrong := filepath.Join(dir, "wrong.go")
	if err := os.WriteFile(wrong, []byte(strings.Replace(string(text), m.old, m.new, 1)), 0o666); err != nil {
		return false, err
	}
	overlay, err := json.Marshal(map[string]any{"Replace": map[string]string{file: wrong}})
	if err != nil {
		return false, err
	}
	list := filepath.Join(dir, "overlay.json")
	if err := os.WriteFile(list, overlay, 0o666); err != nil {
		return false, err
	}
	r, err := test("./"+path.Dir(m.file), "-overlay="+list)
	if err == nil && !r.noticed && len(r.failed) > 0 {
		err = fmt.Errorf("%s with %q: %v", m.file, m.new, r.failed)
	}
	return r.noticed, err
}
