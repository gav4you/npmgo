package micromarkspec

import (
	"bufio"
	"fmt"
	"os"
	"os/exec"
	"regexp"
	"sort"
	"strings"
	"testing"
	"time"
)

const (
	// neverReturnsEnv names, for a child process of NeverReturns, the call it is to make.
	neverReturnsEnv = "NPMGO_NEVER_RETURNS"
	// neverReturnsCalling is what the child process prints just before it makes the call.
	neverReturnsCalling = "npmgo: calling"
	// neverReturnsWait is how long the call must then go on.
	neverReturnsWait = 250 * time.Millisecond
)

// NeverReturns checks that none of the calls returns, for calls on small values that would return in microseconds if
// they returned at all. Such a call cannot be made in the test's own process, which could not go on afterwards, so
// each is made in a child process: this test binary again, running only the calling test, with the call's name in the
// environment (the test must make nothing but this call to NeverReturns, and each call must set what it needs
// itself). The child says that it is about to make the call and must still be running a quarter of a second later,
// when it is stopped. If it has ended (the call returned, or panicked), the test fails with what it printed. Where a
// child process cannot be started, the test is skipped.
func NeverReturns(t *testing.T, calls map[string]func()) {
	t.Helper()
	if name := os.Getenv(neverReturnsEnv); name != "" {
		call, ok := calls[name]
		if !ok {
			t.Fatalf("no call named %q", name)
		}
		fmt.Println(neverReturnsCalling)
		call()
		fmt.Println("the call returned")
		os.Exit(0)
	}
	names := make([]string, 0, len(calls))
	for name := range calls {
		names = append(names, name)
	}
	sort.Strings(names)
	for _, name := range names {
		cmd := exec.Command(os.Args[0], "-test.run=^"+regexp.QuoteMeta(t.Name())+"$")
		cmd.Env = append(os.Environ(), neverReturnsEnv+"="+name)
		output, err := cmd.StdoutPipe()
		if err != nil {
			t.Fatal(err)
		}
		cmd.Stderr = cmd.Stdout
		if err := cmd.Start(); err != nil {
			t.Skipf("cannot start a child process: %v", err)
		}
		calling := make(chan bool, 1)
		ended := make(chan string, 1)
		go func() {
			var printed strings.Builder
			lines := bufio.NewScanner(output)
			for lines.Scan() {
				if lines.Text() == neverReturnsCalling {
					calling <- true
				} else {
					printed.WriteString(lines.Text() + "\n")
				}
			}
			ended <- printed.String()
		}()
		problem, printed, read := "", "", false
		select {
		case <-calling:
			select {
			case printed = <-ended:
				problem, read = "the call ended", true
			case <-time.After(neverReturnsWait):
			}
		case printed = <-ended:
			problem, read = "the child process ended before the call", true
		case <-time.After(time.Minute):
			problem = "the child process did not reach the call within a minute"
		}
		cmd.Process.Kill()
		if !read {
			printed = <-ended // the pipe is read to its end before Wait closes it
		}
		cmd.Wait()
		if problem != "" {
			t.Errorf("%s: %s:\n%s", name, problem, printed)
		}
	}
}
