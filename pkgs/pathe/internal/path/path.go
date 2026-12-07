// Copyright (c) Pooya Parsa <pooya@pi0.io> - Daniel Roe <daniel@roe.dev>. MIT License (see pkgs/pathe/LICENSE), which
// also holds the notice of Node.js (Copyright Joyent, Inc. and other Node contributors), from whose path module the
// normalizeString function comes.
// Translated to Go by the npmgo contributors from pathe 2.0.3 (dist/shared/pathe.BSlhyZSM.cjs and
// dist/shared/pathe.M-eThtNZ.mjs, the same code: the module that both of pathe's entry points load, but for zeptomatch,
// which is pkgs/pathe/internal/zeptomatch).

// Package path is the module that pathe's entry points share: the path functions, which pkgs/pathe exports, and
// normalizeWindowsPath and join, which pkgs/pathe/utils also calls.
//
// Values are JavaScript values in npmgo's model (see internal/js). The functions take any value, as the originals do,
// and throw V8's TypeErrors where an original calls a String method on a value that is no string (the source text of
// the callee in the message, as V8 writes it: "input.replace", "normalizeWindowsPath(...).split"); a string's methods
// are only a string's, and an object with a method of that name of its own (which the original would call) is not
// modelled (an *Error says so). Positions in a string are UTF-16 code units, as the originals count them.
package path

import (
	"regexp"
	"strings"
	"unicode/utf16"
	"unicode/utf8"

	"github.com/gav4you/npmgo/internal/js"
	"github.com/gav4you/npmgo/internal/jsop"
	"github.com/gav4you/npmgo/internal/jsvalue"
	"github.com/gav4you/npmgo/pkgs/pathe/internal/zeptomatch"
)

// Error is the *jsvalue.Error that the functions panic with for what the model does not hold.
type Error = jsvalue.Error

// Undefined is JavaScript's undefined.
type Undefined = jsvalue.Undefined

func notModelled(what string) *Error { return &Error{Message: "pathe: " + what + " is not modelled"} }

// Str is the receiver of a call v.method(...) that only a string has (expr is the callee's source text): the string,
// V8's TypeError for null and undefined (the read) and for any other value (the call).
func Str(v any, method, expr string) string {
	if s, ok := v.(string); ok {
		return s
	}
	if jsvalue.IsNullish(v) {
		panic(js.ReadError(v, method))
	}
	if o, ok := v.(*jsvalue.Object); ok {
		if _, own := o.Lookup(method); own {
			panic(notModelled("an object's own " + method + " method"))
		}
	}
	panic(js.NotAFunction(expr))
}

// Units is s as UTF-16 code units (a byte that is not part of valid UTF-8 is one unit, U+FFFD).
func Units(s string) []uint16 {
	if utf8.ValidString(s) {
		return utf16.Encode([]rune(s))
	}
	out := make([]uint16, 0, len(s))
	for _, r := range s {
		out = utf16.AppendRune(out, r)
	}
	return out
}

// FromUnits is the string of UTF-16 code units (a lone surrogate is U+FFFD).
func FromUnits(u []uint16) string { return string(utf16.Decode(u)) }

// At is s[i] for a string: its i-th code unit as a string, or undefined past the end (a half of an astral character is
// a string that equals no character the originals compare it with: U+FFFD).
func At(s string, i int) any {
	u := Units(s)
	if i < 0 || i >= len(u) {
		return Undefined{}
	}
	return FromUnits(u[i : i+1])
}

var (
	driveLetterStartRE = regexp.MustCompile(`^[A-Za-z]:/`)
	uncRegex           = regexp.MustCompile(`^[/\\]{2}`)
	// _IS_ABSOLUTE_RE: /^[/\\](?![/\\])|^[/\\]{2}(?!\.)|^[A-Za-z]:[/\\]/, its lookaheads written as classes of the next
	// character or the end
	isAbsoluteRE    = regexp.MustCompile(`^[/\\](?:[^/\\]|$)|^[/\\]{2}(?:[^.]|$)|^[A-Za-z]:[/\\]`)
	driveLetterRE   = regexp.MustCompile(`^[A-Za-z]:$`)
	rootFolderRE    = regexp.MustCompile(`^/([A-Za-z]:)?$`)
	extnameRE       = regexp.MustCompile(`[^\n\r\x{2028}\x{2029}](\.[^./]+|\.)$`)
	pathRootRE      = regexp.MustCompile(`^[/\\]|^[a-zA-Z]:[/\\]`)
	trailingSlashRE = regexp.MustCompile(`/$`)
)

// Sep is sep, "/".
const Sep = "/"

// NormalizeWindowsPath is normalizeWindowsPath(input = ""): input with its backslashes written as slashes and a
// leading drive letter in upper case; a falsy input is given back as it is.
func NormalizeWindowsPath(input any) any {
	if jsvalue.IsUndefined(input) {
		input = ""
	}
	if !jsvalue.Truthy(input) {
		return input
	}
	s := strings.ReplaceAll(Str(input, "replace", "input.replace"), `\`, "/")
	if loc := driveLetterStartRE.FindStringIndex(s); loc != nil {
		s = strings.ToUpper(s[:loc[1]]) + s[loc[1]:]
	}
	return s
}

// Normalize is normalize(path).
func Normalize(path any) string {
	if l := jsop.Get(path, "length"); jsvalue.IsNumber(l) && jsvalue.Float(l) == 0 {
		return "."
	}
	np := NormalizeWindowsPath(path)
	p := Str(np, "match", "path.match")
	isUNCPath := uncRegex.MatchString(p)
	isPathAbsolute := IsAbsolute(p)
	u := Units(p)
	trailingSeparator := u[len(u)-1] == '/'
	p = NormalizeString(p, !isPathAbsolute)
	if p == "" {
		if isPathAbsolute {
			return "/"
		}
		if trailingSeparator {
			return "./"
		}
		return "."
	}
	if trailingSeparator {
		p += "/"
	}
	if driveLetterRE.MatchString(p) {
		p += "/"
	}
	if isUNCPath {
		if !isPathAbsolute {
			return "//./" + p
		}
		return "//" + p
	}
	if isPathAbsolute && !IsAbsolute(p) {
		return "/" + p
	}
	return p
}

// Join is join(...segments).
func Join(segments ...any) string {
	var path any = ""
	for _, seg := range segments {
		if !jsvalue.Truthy(seg) {
			continue
		}
		ps := path.(string)
		if ps != "" {
			pu := Units(ps)
			pathTrailing := pu[len(pu)-1] == '/'
			segLeading := jsop.Get(seg, "0") == "/"
			both := pathTrailing && segLeading
			if both {
				path = jsop.Add(ps, slice1(seg))
			} else if pathTrailing || segLeading {
				path = jsop.Add(ps, seg)
			} else {
				path = jsop.Add(ps, jsop.Add("/", seg))
			}
		} else {
			path = jsop.Add(ps, seg)
		}
	}
	return Normalize(path)
}

// slice1 is seg.slice(1) for a segment whose first element is "/": a string's or an array's.
func slice1(seg any) any {
	if s, ok := seg.(string); ok {
		return FromUnits(Units(s)[1:])
	}
	if jsvalue.IsArray(seg) {
		return jsvalue.NewArray(jsvalue.Items(seg)[1:]...)
	}
	return Str(seg, "slice", "seg.slice")
}

// Cwd is process.cwd(), which resolve reads (pathe's cwd: its backslashes written as slashes; "/" where there is no
// process.cwd, which Cwd nil stands for). pkgs/pathe sets it.
var Cwd func() string

func cwd() string {
	if Cwd != nil {
		return strings.ReplaceAll(Cwd(), `\`, "/")
	}
	return "/"
}

// Resolve is resolve(...arguments_).
func Resolve(arguments ...any) string {
	args := make([]any, len(arguments))
	for i, a := range arguments {
		args[i] = NormalizeWindowsPath(a)
	}
	resolvedPath := ""
	resolvedAbsolute := false
	for index := len(args) - 1; index >= -1 && !resolvedAbsolute; index-- {
		var path any
		if index >= 0 {
			path = args[index]
		} else {
			path = cwd()
		}
		if !jsvalue.Truthy(path) {
			continue
		}
		p := path.(string)
		if p == "" {
			continue
		}
		resolvedPath = p + "/" + resolvedPath
		resolvedAbsolute = IsAbsolute(p)
	}
	resolvedPath = NormalizeString(resolvedPath, !resolvedAbsolute)
	if resolvedAbsolute && !IsAbsolute(resolvedPath) {
		return "/" + resolvedPath
	}
	if resolvedPath != "" {
		return resolvedPath
	}
	return "."
}

// NormalizeString is normalizeString(path, allowAboveRoot), Node's: path with its "." and ".." segments resolved.
func NormalizeString(path any, allowAboveRoot bool) string {
	p, ok := path.(string)
	if !ok {
		if jsvalue.IsNullish(path) {
			panic(js.ReadError(path, "length"))
		}
		if l := jsop.Get(path, "length"); jsvalue.IsUndefined(l) {
			return "" // the loop does not run
		}
		panic(notModelled("normalizeString of a value with a length that is no string"))
	}
	pu := Units(p)
	var res []uint16
	lastSegmentLength := 0
	lastSlash := -1
	dots := 0
	var char uint16 // null: no character yet
	hasChar := false
	for index := 0; index <= len(pu); index++ {
		if index < len(pu) {
			char = pu[index]
			hasChar = true
		} else if hasChar && char == '/' {
			break
		} else {
			char = '/'
			hasChar = true
		}
		if char == '/' {
			if lastSlash == index-1 || dots == 1 {
				// nothing
			} else if dots == 2 {
				if len(res) < 2 || lastSegmentLength != 2 || res[len(res)-1] != '.' || res[len(res)-2] != '.' {
					if len(res) > 2 {
						lastSlashIndex := lastIndexOf(res, '/')
						if lastSlashIndex == -1 {
							res = nil
							lastSegmentLength = 0
						} else {
							res = res[:lastSlashIndex]
							lastSegmentLength = len(res) - 1 - lastIndexOf(res, '/')
						}
						lastSlash = index
						dots = 0
						continue
					} else if len(res) > 0 {
						res = nil
						lastSegmentLength = 0
						lastSlash = index
						dots = 0
						continue
					}
				}
				if allowAboveRoot {
					if len(res) > 0 {
						res = append(res, '/', '.', '.')
					} else {
						res = append(res, '.', '.')
					}
					lastSegmentLength = 2
				}
			} else {
				if len(res) > 0 {
					res = append(res, '/')
					res = append(res, pu[lastSlash+1:index]...)
				} else {
					res = append([]uint16(nil), pu[lastSlash+1:index]...)
				}
				lastSegmentLength = index - lastSlash - 1
			}
			lastSlash = index
			dots = 0
		} else if char == '.' && dots != -1 {
			dots++
		} else {
			dots = -1
		}
	}
	return FromUnits(res)
}

func lastIndexOf(u []uint16, c uint16) int {
	for i := len(u) - 1; i >= 0; i-- {
		if u[i] == c {
			return i
		}
	}
	return -1
}

// IsAbsolute is isAbsolute(p): _IS_ABSOLUTE_RE.test(p), on p's string.
func IsAbsolute(p any) bool { return isAbsoluteRE.MatchString(jsvalue.ToString(p)) }

// ToNamespacedPath is toNamespacedPath(p): normalizeWindowsPath(p).
func ToNamespacedPath(p any) any { return NormalizeWindowsPath(p) }

// Extname is extname(p).
func Extname(p any) string {
	if p == ".." {
		return ""
	}
	m := extnameRE.FindStringSubmatch(jsvalue.ToString(NormalizeWindowsPath(p)))
	if m != nil && m[1] != "" {
		return m[1]
	}
	return ""
}

// Relative is relative(from, to).
func Relative(from, to any) string {
	fromParts := strings.Split(rootFolderRE.ReplaceAllString(Resolve(from), "$1"), "/")
	toParts := strings.Split(rootFolderRE.ReplaceAllString(Resolve(to), "$1"), "/")
	if At(toParts[0], 1) == ":" && At(fromParts[0], 1) == ":" && fromParts[0] != toParts[0] {
		return strings.Join(toParts, "/")
	}
	fromCopy := append([]string(nil), fromParts...)
	for _, segment := range fromCopy {
		if toParts[0] != segment {
			break
		}
		fromParts = fromParts[1:]
		toParts = toParts[1:]
		if len(toParts) == 0 {
			// _to[0] is undefined from here on, which no segment (a string) equals
			break
		}
	}
	out := make([]string, 0, len(fromParts)+len(toParts))
	for range fromParts {
		out = append(out, "..")
	}
	return strings.Join(append(out, toParts...), "/")
}

// Dirname is dirname(p).
func Dirname(p any) string {
	s := Str(NormalizeWindowsPath(p), "replace", "normalizeWindowsPath(...).replace")
	s = trailingSlashRE.ReplaceAllString(s, "")
	segments := strings.Split(s, "/")
	segments = segments[:len(segments)-1]
	if len(segments) == 1 && driveLetterRE.MatchString(segments[0]) {
		segments[0] += "/"
	}
	if j := strings.Join(segments, "/"); j != "" {
		return j
	}
	if IsAbsolute(p) {
		return "/"
	}
	return "."
}

// Format is format(p).
func Format(p any) string {
	ext := ""
	if jsvalue.Truthy(jsop.Get(p, "ext")) {
		if strings.HasPrefix(Str(jsop.Get(p, "ext"), "startsWith", "p.ext.startsWith"), ".") {
			ext = jsvalue.ToString(jsop.Get(p, "ext"))
		} else {
			ext = jsop.Add(".", jsop.Get(p, "ext")).(string)
		}
	}
	root := jsop.Get(p, "root")
	dir := jsop.Get(p, "dir")
	base := jsop.Get(p, "base")
	if jsvalue.IsNullish(base) {
		name := jsop.Get(p, "name")
		if jsvalue.IsNullish(name) {
			name = ""
		}
		base = jsop.Add(name, ext)
	}
	var segments []any
	for _, s := range []any{root, dir, base} {
		if jsvalue.Truthy(s) {
			segments = append(segments, s)
		}
	}
	if jsvalue.Truthy(jsop.Get(p, "root")) {
		return NormalizeWindowsPath(Resolve(segments...)).(string)
	}
	return jsvalue.ToString(NormalizeWindowsPath(jsvalue.Join(segments, "/")))
}

// Basename is basename(p, extension).
func Basename(p any, extension any) string {
	segments := strings.Split(Str(NormalizeWindowsPath(p), "split", "normalizeWindowsPath(...).split"), "/")
	lastSegment := ""
	for i := len(segments) - 1; i >= 0; i-- {
		if val := segments[i]; val != "" {
			lastSegment = val
			break
		}
	}
	if jsvalue.Truthy(extension) && endsWith(lastSegment, extension) {
		return slice(lastSegment, 0, -jsvalue.ToNumber(jsop.Get(extension, "length")))
	}
	return lastSegment
}

// endsWith is s.endsWith(search): search's string (V8's TypeError for a RegExp and for a symbol).
func endsWith(s string, search any) bool {
	if _, ok := search.(*jsvalue.RegExp); ok {
		panic(js.TypeError("First argument to String.prototype.endsWith must not be a regular expression"))
	}
	return strings.HasSuffix(s, jsvalue.ToString(search))
}

// slice is s.slice(start, end) for a number end (NaN is 0, a negative end counts from the end), in code units.
func slice(s string, start int, end float64) string {
	u := Units(s)
	n := float64(len(u))
	switch {
	case end != end:
		end = 0
	case end < 0:
		end = max(n+end, 0)
	default:
		end = min(end, n)
	}
	e := int(end)
	if e <= start {
		return ""
	}
	return FromUnits(u[start:e])
}

// Parse is parse(p): {root, dir, base, ext, name}.
func Parse(p any) *jsvalue.Object {
	root := ""
	if m := pathRootRE.FindString(jsvalue.ToString(p)); m != "" {
		root = strings.ReplaceAll(m, `\`, "/")
	}
	base := Basename(p, Undefined{})
	extension := Extname(base)
	bu := Units(base)
	return jsvalue.NewObject(
		"root", root,
		"dir", Dirname(p),
		"base", base,
		"ext", extension,
		"name", FromUnits(bu[:len(bu)-len(Units(extension))]),
	)
}

// MatchesGlob is matchesGlob(path, pattern): zeptomatch(pattern, normalize(path)).
func MatchesGlob(path, pattern any) bool {
	return zeptomatch.Match(pattern, Normalize(path))
}
