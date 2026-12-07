package pathe

import (
	"runtime"
	"sync"
	"testing"

	"github.com/gav4you/npmgo/internal/jsvalue"
	"github.com/gav4you/npmgo/pkgs/pathe/utils"
)

func TestProcess(t *testing.T) {
	saved := Cwd
	defer func() { Cwd = saved }()
	Cwd = nil
	if got := Resolve("a"); got != "/a" {
		t.Errorf("no process.cwd: %q", got)
	}
	Cwd = func() string { return `C:\x\y` }
	if got := Resolve("a", "..", "b"); got != "C:/x/y/b" {
		t.Errorf("Windows cwd: %q", got)
	}
	if DelimiterFor("win32") != ";" || DelimiterFor("linux") != ":" || DelimiterFor("darwin") != ":" {
		t.Error("DelimiterFor")
	}
	want := ":"
	if runtime.GOOS == "windows" {
		want = ";"
	}
	if Delimiter != want || (Platform == "win32") != (runtime.GOOS == "windows") {
		t.Errorf("Delimiter %q Platform %q", Delimiter, Platform)
	}
	if Basename("a/b.txt") != "b.txt" || Basename("a/b.txt", ".txt") != "b" {
		t.Error("Basename's optional extension")
	}
	if Posix.Get("delimiter") != ":" || Win32.Get("delimiter") != ";" || Default != Posix || Posix.Get("win32") != Win32 {
		t.Error("the Proxies")
	}
}

// TestConcurrent matches globs and normalizes aliases on several goroutines at once, which share zeptomatch's caches
// and the marks of normalized aliases (run with -race).
func TestConcurrent(t *testing.T) {
	globs := []string{"**/*.js", "a/{b,c}/*", "!x", "[a-c]?", "{1..9}", "**/a{b,c}"}
	var wg sync.WaitGroup
	for i := 0; i < 8; i++ {
		wg.Add(1)
		go func(i int) {
			defer wg.Done()
			for j := 0; j < 50; j++ {
				g := globs[(i+j)%len(globs)]
				MatchesGlob("a/b/c.js", g)
				utils.ResolveAlias("@/x", utils.NormalizeAliases(utils.NormalizeAliases(nil2obj())))
			}
		}(i)
	}
	wg.Wait()
	if !MatchesGlob("a/b/c.js", "**/*.js") || MatchesGlob("a/b/c.ts", "**/*.js") {
		t.Error("matches")
	}
}

func nil2obj() any { return jsvalue.NewObject("@", "/src", "x", "@/y") }
