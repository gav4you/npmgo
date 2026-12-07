// Copyright (c) Pooya Parsa <pooya@pi0.io> - Daniel Roe <daniel@roe.dev>. MIT License (see LICENSE, which also holds the
// notices of Node.js and of the bundled zeptomatch).
// Translated to Go by the npmgo contributors from pathe 2.0.3 (dist/index.cjs, dist/index.mjs and their shared module).

// Package pathe is a Go translation of the npm package pathe@2.0.3 (https://github.com/unjs/pathe): Node's path module
// with forward slashes on every platform, and glob matching (matchesGlob, by the bundled zeptomatch). The original
// copyright notice and MIT license are preserved in LICENSE, with those of Node.js and zeptomatch.
//
// The package's "." entry point has two builds, dist/index.cjs (the "require" condition) and dist/index.mjs (the
// "import" condition), the same code; its "./utils" entry point is pkgs/pathe/utils. The functions are in
// pkgs/pathe/internal/path and pkgs/pathe/internal/zeptomatch (see their limits), and are this package's exports.
//
// The process: resolve reads process.cwd() when it is called (Cwd; pathe writes its backslashes as slashes), and the
// module reads process.platform when it is loaded, for its delimiter (";" on win32, ":" elsewhere): Delimiter is the
// delimiter of this process (runtime.GOOS "windows" is win32), and DelimiterFor gives it for a platform. The default
// export and posix and win32 are Proxies of the functions in JavaScript (*Path here), whose delimiter is their own.
package pathe

import (
	"os"
	"runtime"

	"github.com/gav4you/npmgo/internal/js"
	"github.com/gav4you/npmgo/internal/jsfunc"
	"github.com/gav4you/npmgo/internal/jsvalue"
	"github.com/gav4you/npmgo/pkgs/pathe/internal/path"
)

// Sep is sep, "/".
const Sep = path.Sep

// Cwd is process.cwd(), which Resolve reads (and Relative and Format through it); nil stands for a process without one
// (pathe then resolves against "/"). It is os.Getwd's directory (and "/" where that fails).
var Cwd = func() string {
	wd, err := os.Getwd()
	if err != nil {
		return "/"
	}
	return wd
}

func init() {
	path.Cwd = func() string {
		if Cwd == nil {
			return "/"
		}
		return Cwd()
	}
}

// DelimiterFor is the delimiter for process.platform platform: ";" for "win32", ":" otherwise.
func DelimiterFor(platform string) string {
	if platform == "win32" {
		return ";"
	}
	return ":"
}

// Platform is process.platform of this process, as Node names it.
var Platform = func() string {
	switch runtime.GOOS {
	case "windows":
		return "win32"
	}
	return runtime.GOOS
}()

// Delimiter is delimiter, for the platform of this process.
var Delimiter = DelimiterFor(Platform)

// The functions of the module.
var (
	IsAbsolute       = path.IsAbsolute
	ToNamespacedPath = path.ToNamespacedPath
	Extname          = path.Extname
	Relative         = path.Relative
	Dirname          = path.Dirname
	Format           = path.Format
	Parse            = path.Parse
	MatchesGlob      = path.MatchesGlob
	Normalize        = path.Normalize
	Join             = path.Join
	Resolve          = path.Resolve
)

// NormalizeString is normalizeString(path, allowAboveRoot).
func NormalizeString(p any, allowAboveRoot any) string {
	return path.NormalizeString(p, jsvalue.Truthy(allowAboveRoot))
}

// Basename is basename(p, extension) (extension is optional).
func Basename(p any, extension ...any) string {
	var ext any = jsvalue.Undefined{}
	if len(extension) > 0 {
		ext = extension[0]
	}
	return path.Basename(p, ext)
}

// Path is one of the module's Proxies of its functions (the default export, posix, win32): Get is a read of one of its
// properties.
type Path struct {
	delimiter string
}

var (
	// Posix is posix, whose delimiter is ":".
	Posix = &Path{delimiter: ":"}
	// Win32 is win32, whose delimiter is ";".
	Win32 = &Path{delimiter: ";"}
	// Default is the default export, posix.
	Default = Posix
)

// funcs are the functions of the module as function values, the properties of _path (in its order), with sep.
var funcs = []struct {
	name string
	fn   any
}{
	{"basename", jsfunc.New("basename", 2, func(_ any, a ...any) any { return path.Basename(arg(a, 0), arg(a, 1)) })},
	{"dirname", jsfunc.New("dirname", 1, func(_ any, a ...any) any { return path.Dirname(arg(a, 0)) })},
	{"extname", jsfunc.New("extname", 1, func(_ any, a ...any) any { return path.Extname(arg(a, 0)) })},
	{"format", jsfunc.New("format", 1, func(_ any, a ...any) any { return path.Format(arg(a, 0)) })},
	{"isAbsolute", jsfunc.New("isAbsolute", 1, func(_ any, a ...any) any { return path.IsAbsolute(arg(a, 0)) })},
	{"join", jsfunc.New("join", 0, func(_ any, a ...any) any { return path.Join(a...) })},
	{"matchesGlob", jsfunc.New("matchesGlob", 2, func(_ any, a ...any) any { return path.MatchesGlob(arg(a, 0), arg(a, 1)) })},
	{"normalize", jsfunc.New("normalize", 1, func(_ any, a ...any) any { return path.Normalize(arg(a, 0)) })},
	{"normalizeString", jsfunc.New("normalizeString", 2, func(_ any, a ...any) any {
		return path.NormalizeString(arg(a, 0), jsvalue.Truthy(arg(a, 1)))
	})},
	{"parse", jsfunc.New("parse", 1, func(_ any, a ...any) any { return path.Parse(arg(a, 0)) })},
	{"relative", jsfunc.New("relative", 2, func(_ any, a ...any) any { return path.Relative(arg(a, 0), arg(a, 1)) })},
	{"resolve", jsfunc.New("resolve", 0, func(_ any, a ...any) any { return path.Resolve(a...) })},
	{"sep", Sep},
	{"toNamespacedPath", jsfunc.New("toNamespacedPath", 1, func(_ any, a ...any) any { return path.ToNamespacedPath(arg(a, 0)) })},
}

func arg(a []any, i int) any {
	if i < len(a) {
		return a[i]
	}
	return jsvalue.Undefined{}
}

// Func is the module's function of a name, as a function value (the value that the Proxies give for it), or nil.
func Func(name string) any {
	for _, f := range funcs {
		if f.name == name {
			return f.fn
		}
	}
	return nil
}

// Keys lists the Proxy's own keys: _path's (Object.keys of the Proxy, whose target is _path).
func (p *Path) Keys() []string {
	out := make([]string, len(funcs))
	for i, f := range funcs {
		out[i] = f.name
	}
	return out
}

// Get is the Proxy's get trap: delimiter, posix and win32 are its own; another name is _platforms[name] (an object
// whose posix and win32 are undefined, so that a name of Object.prototype gives that property) or _path[name].
func (p *Path) Get(name string) any {
	switch name {
	case "delimiter":
		return p.delimiter
	case "posix":
		return Posix
	case "win32":
		return Win32
	}
	if v := js.Get(jsvalue.NewObject("posix", jsvalue.Undefined{}, "win32", jsvalue.Undefined{}), name); jsvalue.Truthy(v) {
		return v
	}
	if f := Func(name); f != nil {
		return f
	}
	return jsvalue.Undefined{}
}
