// Command NPM-002-graceful-fs-stops runs the tests of graceful-fs 300 times, as many at once as the computer has
// processors, and shows what the runs print that don't pass. Then it plants a mistake that stops the tests in
// the middle, and has to see it.
package main

import (
	"encoding/json"
	"errors"
	"fmt"
	"maps"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"slices"
	"strings"
	"sync"
	"time"
)

const (
	port = "../../../pkgs/graceful-fs"
	runs = 300
)

func main() {
	ok, err := experiment()
	if err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(2)
	}
	if !ok {
		os.Exit(1)
	}
}

func experiment() (ok bool, err error) {
	if name := os.Getenv("PROCESSOR_IDENTIFIER"); name != "" { // Windows says which processor it is
		fmt.Println("Processor:", name)
	}
	dir, err := os.MkdirTemp("", "NPM-002")
	if err != nil {
		return false, err
	}
	defer os.RemoveAll(dir)

	tests, err := build(dir, "tests", "", "")
	if err != nil {
		return false, err
	}
	start := time.Now()
	passed, others, err := repeat(tests, runs)
	if err != nil {
		return false, err
	}
	fmt.Printf("%d of %d runs passed, %d at a time, in %v\n", passed, runs, runtime.NumCPU(), time.Since(start).Round(time.Second))
	for _, kind := range slices.Sorted(maps.Keys(others)) {
		fmt.Printf("\n%d times: %s\n%s\n", len(others[kind]), kind, short(others[kind][0]))
	}

	// This one has to be seen: a timer that panics stops the program, and no test counts as failed.
	planted, err := build(dir, "planted", "\t\t\t\tfn()\n", "\t\t\t\tpanic(\"planted\")\n")
	if err != nil {
		return false, err
	}
	const want = "it stopped: panic: planted"
	_, seen, err := repeat(planted, 1)
	if err != nil {
		return false, err
	}
	if len(seen[want]) != 1 {
		fmt.Printf("With a timer that panics: NOT SEEN, %v\n", seen)
		return false, nil
	}
	fmt.Printf("With a timer that panics, %s\n", want)
	return passed == runs, nil
}

// build makes the test program. In place of the text old in host.go it has the text new.
func build(dir, name, old, new string) (string, error) {
	program := filepath.Join(dir, name+".exe") // the ending is for Windows, and the others don't mind
	args := []string{"test", "-c", "-o", program}
	if old != "" {
		file, err := filepath.Abs(filepath.Join(port, "host.go"))
		if err != nil {
			return "", err
		}
		text, err := os.ReadFile(file)
		if err != nil {
			return "", err
		}
		if strings.Count(string(text), old) != 1 {
			return "", fmt.Errorf("host.go doesn't have %q once", old)
		}
		changed := filepath.Join(dir, name+".go")
		if err := os.WriteFile(changed, []byte(strings.Replace(string(text), old, new, 1)), 0o666); err != nil {
			return "", err
		}
		overlay, err := json.Marshal(map[string]any{"Replace": map[string]string{file: changed}})
		if err != nil {
			return "", err
		}
		list := filepath.Join(dir, name+".json")
		if err := os.WriteFile(list, overlay, 0o666); err != nil {
			return "", err
		}
		args = append(args, "-overlay="+list)
	}
	cmd := exec.Command("go", append(args, ".")...)
	cmd.Dir = port
	cmd.Stderr = os.Stderr
	return program, cmd.Run()
}

// repeat runs the test program n times. It counts the runs that pass, and sorts what the others print by how they
// ended.
func repeat(program string, n int) (passed int, others map[string][]string, err error) {
	others = map[string][]string{}
	var mu sync.Mutex
	var wg sync.WaitGroup
	next := make(chan bool)
	for range runtime.NumCPU() {
		wg.Go(func() {
			for range next {
				cmd := exec.Command(program, "-test.v", "-test.timeout=2m")
				cmd.Dir = port
				out, failed := cmd.CombinedOutput()
				mu.Lock()
				var exit *exec.ExitError
				switch {
				case failed == nil && strings.Contains("\n"+string(out), "\nPASS"):
					passed++
				case failed == nil || errors.As(failed, &exit):
					kind := end(string(out), failed)
					others[kind] = append(others[kind], string(out))
				default:
					err = failed
				}
				mu.Unlock()
			}
		})
	}
	for range n {
		next <- true
	}
	close(next)
	wg.Wait()
	return passed, others, err
}

// end says how a run ended that didn't pass.
func end(out string, err error) string {
	for line := range strings.Lines(out) {
		line = strings.TrimSpace(line)
		if test, ok := strings.CutPrefix(line, "--- FAIL: "); ok {
			name, _, _ := strings.Cut(test, " ")
			return "the test failed: " + name
		}
		if strings.HasPrefix(line, "panic: ") || strings.HasPrefix(line, "fatal error: ") {
			return "it stopped: " + line
		}
	}
	return fmt.Sprintf("it ended with %v, and doesn't say why", err)
}

// short keeps the beginning and the end of a long text.
func short(text string) string {
	if len(text) > 12000 {
		return text[:4000] + "\n[…]\n" + text[len(text)-8000:]
	}
	return text
}
