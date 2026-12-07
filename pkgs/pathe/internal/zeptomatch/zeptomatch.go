// Copyright (c) 2023-present Fabio Spampinato. MIT License (pathe's LICENSE holds this notice, as "Bundled zeptomatch";
// see pkgs/pathe/LICENSE). zeptomatch's bundle also holds grammex, by the same author, under the same licence.
// Translated to Go by the npmgo contributors from pathe 2.0.3 (the zeptomatch bundle in
// dist/shared/pathe.BSlhyZSM.cjs and dist/shared/pathe.M-eThtNZ.mjs, the same code).

// Package zeptomatch is the glob matcher that pathe bundles (zeptomatch, with the parser combinators of grammex): a glob
// is compiled to the source of a JavaScript regular expression by two grammars, and the path is matched against
// new RegExp(`^${source}$`, "s").
//
// The grammars' rules are grammex's: a rule of a regular expression matches at the parser's position (the y flag), a
// rule of a string by startsWith, and the combinators and, or, optional and repeat backtrack as grammex's do; the
// parser's indexMax, which the error "Failed to parse at index N" gives, follows every rule that matched. Each rule of
// a regular expression is written as Go code that matches as the expression does on UTF-16 code units (`.` matches no
// line terminator, `^` only at 0 and `$` only at the end). The expressions that the grammars make are compiled and
// matched by jsre.go (V8's parse of an expression without the u flag, and its backtracking match over code units).
//
// Both compilers keep their results in a cache, as zeptomatch's do (a plain object keyed by the input's string, kept for
// as long as the module is): a glob compiles to the same source each time, but an input that is no string (an
// element of an array of globs: a number, an array) is looked up by its string, and so finds what that string
// compiled to before; and a key that names a property of Object.prototype ("constructor", "toString", "__proto__", ...)
// finds that property, which the next compiler then cannot parse (a TypeError) unless its cache already holds the
// property's string. The caches are shared by every goroutine (under a lock).
package zeptomatch

import (
	"math"
	"strconv"
	"strings"
	"sync"
	"unicode/utf16"
	"unicode/utf8"

	"github.com/gav4you/npmgo/internal/js"
	"github.com/gav4you/npmgo/internal/jsop"
	"github.com/gav4you/npmgo/internal/jsvalue"
)

// state is grammex's parser state: the input (and its string, which the rules of regular expressions read), the
// position, the furthest position a rule reached, and the output.
type state struct {
	input    any
	str      []uint16
	isString bool
	index    int
	indexMax int
	output   []string
}

type rule func(st *state) bool

func isLineTerminator(u uint16) bool { return u == '\n' || u == '\r' || u == 0x2028 || u == 0x2029 }

// regexRule is grammex's rule of a regular expression: m matches at the position (the y flag), giving the match's
// length and its groups (nil for a group that did not take part, which is undefined); handler gives the output (nil:
// none).
func regexRule(m func(s []uint16, i int) (length int, groups []*string, ok bool), handler func(match string, groups []*string) *string) rule {
	return func(st *state) bool {
		length, groups, ok := m(st.str, st.index)
		if !ok {
			return false
		}
		if handler != nil {
			if out := handler(units(st.str[st.index:st.index+length]), groups); out != nil {
				st.output = append(st.output, *out)
			}
		}
		st.index += length
		st.indexMax = max(st.indexMax, st.index)
		return true
	}
}

// stringRule is grammex's rule of a string: state.input.startsWith(target, state.index).
func stringRule(target string, output string) rule {
	t := utf16.Encode([]rune(target))
	return func(st *state) bool {
		if !st.isString {
			panic(js.TypeError("n.input.startsWith is not a function"))
		}
		if st.index+len(t) > len(st.str) {
			return false
		}
		for i, u := range t {
			if st.str[st.index+i] != u {
				return false
			}
		}
		st.output = append(st.output, output)
		st.index += len(t)
		st.indexMax = max(st.indexMax, st.index)
		return true
	}
}

// backtrack is grammex's backtrackable: on failure the position and the output are restored.
func backtrack(r rule) rule {
	return func(st *state) bool {
		index, length := st.index, len(st.output)
		ok := r(st)
		if !ok {
			st.index = index
			if len(st.output) != length {
				st.output = st.output[:length]
			}
		}
		return ok
	}
}

func and(rules ...rule) rule {
	return backtrack(func(st *state) bool {
		for _, r := range rules {
			if !r(st) {
				return false
			}
		}
		return true
	})
}

func or(rules ...rule) rule {
	return func(st *state) bool {
		for _, r := range rules {
			if r(st) {
				return true
			}
		}
		return false
	}
}

func repeat(r rule, min, max int) rule {
	return backtrack(func(st *state) bool {
		u := 0
		for u < max {
			s := st.index
			if !r(st) {
				break
			}
			u++
			if st.index == s {
				break
			}
		}
		return u >= min
	})
}

func optional(r rule) rule { return repeat(r, 0, 1) }
func star(r rule) rule     { return repeat(r, 0, math.MaxInt) }

// units is the string of UTF-16 code units, in WTF-8: a pair of surrogates is its astral character, and a lone
// surrogate (a half of an astral character, which a rule of one code unit matches) is its three bytes of generalized
// UTF-8, so that the outputs keep each unit; join re-pairs the halves (wtf8Join). No ASCII byte is part of such a
// sequence, so the handlers' replacements of ASCII characters are safe on these strings.
func units(u []uint16) string {
	var b []byte
	for i := 0; i < len(u); i++ {
		c := rune(u[i])
		if utf16.IsSurrogate(c) && c < 0xDC00 && i+1 < len(u) && u[i+1] >= 0xDC00 && u[i+1] <= 0xDFFF {
			b = utf8.AppendRune(b, utf16.DecodeRune(c, rune(u[i+1])))
			i++
			continue
		}
		if utf16.IsSurrogate(c) {
			b = append(b, 0xE0|byte(c>>12), 0x80|byte(c>>6&0x3F), 0x80|byte(c&0x3F))
			continue
		}
		b = utf8.AppendRune(b, c)
	}
	return string(b)
}

// wtf8Join joins the outputs and re-pairs the halves of astral characters that were matched one at a time.
func wtf8Join(parts []string) string {
	s := []byte(strings.Join(parts, ""))
	var out []byte
	for i := 0; i < len(s); i++ {
		if i+5 < len(s) && s[i] == 0xED && s[i+1]&0xF0 == 0xA0 && s[i+3] == 0xED && s[i+4]&0xF0 == 0xB0 {
			hi := rune(0xD000) | rune(s[i+1]&0x3F)<<6 | rune(s[i+2]&0x3F)
			lo := rune(0xD000) | rune(s[i+4]&0x3F)<<6 | rune(s[i+5]&0x3F)
			out = utf8.AppendRune(out, utf16.DecodeRune(hi, lo))
			i += 5
			continue
		}
		out = append(out, s[i])
	}
	return string(out)
}
func str(s string) *string { return &s }

func pass(match string, _ []*string) *string { return &match }
func constant(s string) func(string, []*string) *string {
	return func(string, []*string) *string { return &s }
}
func escape(match string, _ []*string) *string { return str(`\` + match) }

// in reports whether u is one of the ASCII characters of set.
func in(u uint16, set string) bool { return u < 0x80 && strings.IndexByte(set, byte(u)) >= 0 }

// at is s[i], or -1 past the end.
func at(s []uint16, i int) int {
	if i < len(s) {
		return int(s[i])
	}
	return -1
}

func hasPrefix(s []uint16, i int, prefix string) bool {
	if i+len(prefix) > len(s) {
		return false
	}
	for j := 0; j < len(prefix); j++ {
		if s[i+j] != uint16(prefix[j]) {
			return false
		}
	}
	return true
}

// one is the expression of one code unit that pred tells.
func one(pred func(u uint16) bool) func([]uint16, int) (int, []*string, bool) {
	return func(s []uint16, i int) (int, []*string, bool) {
		if i < len(s) && pred(s[i]) {
			return 1, nil, true
		}
		return 0, nil, false
	}
}

func literal(lit string) func([]uint16, int) (int, []*string, bool) {
	return func(s []uint16, i int) (int, []*string, bool) {
		if hasPrefix(s, i, lit) {
			return len(lit), nil, true
		}
		return 0, nil, false
	}
}

// escapePair is /\\./: a backslash and a code unit that is no line terminator.
func escapePair(s []uint16, i int) (int, []*string, bool) {
	if at(s, i) == '\\' && i+1 < len(s) && !isLineTerminator(s[i+1]) {
		return 2, nil, true
	}
	return 0, nil, false
}

func anyButLineTerminator(u uint16) bool { return !isLineTerminator(u) }

// identChar is [ a-zA-Z0-9._-].
func identChar(u uint16) bool {
	return u == ' ' || u >= 'a' && u <= 'z' || u >= 'A' && u <= 'Z' || u >= '0' && u <= '9' || u == '.' || u == '_' || u == '-'
}

func run(s []uint16, i int, pred func(uint16) bool) int {
	j := i
	for j < len(s) && pred(s[j]) {
		j++
	}
	return j
}

func groupString(s []uint16, from, to int) *string { return str(units(s[from:to])) }

// ---- the grammars ---------------------------------------------------------------------------------------------------------

var (
	vr, kr rule // the two grammars: Vr compiles a glob to an expression's source, Kr rewrites its globstars first
)

func init() {
	// sr: /^\*\*\/\*$/ -> ".*"
	sr := regexRule(func(s []uint16, i int) (int, []*string, bool) {
		if i == 0 && len(s) == 4 && hasPrefix(s, 0, "**/*") {
			return 4, nil, true
		}
		return 0, nil, false
	}, constant(".*"))
	// cr: /^\*\*\/(\*)?([ a-zA-Z0-9._-]+)$/
	cr := regexRule(func(s []uint16, i int) (int, []*string, bool) {
		if i != 0 || !hasPrefix(s, 0, "**/") {
			return 0, nil, false
		}
		j := 3
		var g1 *string
		if at(s, j) == '*' && j+1 < len(s) && run(s, j+1, identChar) == len(s) {
			g1 = str("*")
			j++
		}
		if j < len(s) && run(s, j, identChar) == len(s) {
			return len(s), []*string{g1, groupString(s, j, len(s))}, true
		}
		return 0, nil, false
	}, func(_ string, g []*string) *string {
		prefix := "(?:^|/)"
		if g[0] != nil {
			prefix = ""
		}
		return str(".*" + prefix + strings.ReplaceAll(*g[1], ".", `\.`))
	})
	// lr: /^\*\*\/(\*)?([ a-zA-Z0-9._-]*)\{([ a-zA-Z0-9._-]+(?:,[ a-zA-Z0-9._-]+)*)\}$/
	lr := regexRule(func(s []uint16, i int) (int, []*string, bool) {
		if i != 0 || !hasPrefix(s, 0, "**/") {
			return 0, nil, false
		}
		j := 3
		var g1 *string
		if at(s, j) == '*' {
			g1 = str("*")
			j++
		}
		k := run(s, j, identChar)
		g2 := groupString(s, j, k)
		if at(s, k) != '{' {
			return 0, nil, false
		}
		l := k + 1
		for {
			e := run(s, l, identChar)
			if e == l {
				return 0, nil, false
			}
			l = e
			if at(s, l) == ',' {
				l++
				continue
			}
			break
		}
		if at(s, l) != '}' || l+1 != len(s) {
			return 0, nil, false
		}
		return len(s), []*string{g1, g2, groupString(s, k+1, l)}, true
	}, func(_ string, g []*string) *string {
		prefix := "(?:^|/)"
		if g[0] != nil {
			prefix = ""
		}
		alts := strings.ReplaceAll(strings.ReplaceAll(*g[2], ",", "|"), ".", `\.`)
		return str(".*" + prefix + strings.ReplaceAll(*g[1], ".", `\.`) + "(?:" + alts + ")")
	})
	y := regexRule(escapePair, pass)
	pr := regexRule(one(func(u uint16) bool { return in(u, `$.*+?^(){}[]|`) }), escape)
	vrr := regexRule(one(anyButLineTerminator), pass)
	// hr: /^(?:!!)*!(.*)$/ -> `(?!^${L(e)}$).*?`
	hr := regexRule(func(s []uint16, i int) (int, []*string, bool) {
		if i != 0 {
			return 0, nil, false
		}
		c := run(s, 0, func(u uint16) bool { return u == '!' })
		if c == 0 || run(s, c, anyButLineTerminator) != len(s) {
			return 0, nil, false
		}
		from := c
		if c%2 == 0 {
			from = c - 1
		}
		return len(s), []*string{groupString(s, from, len(s))}, true
	}, func(_ string, g []*string) *string { return str("(?!^" + stringOf(compileL(*g[0])) + "$).*?") })
	// dr: /^(!!)+/ -> ""
	dr := regexRule(func(s []uint16, i int) (int, []*string, bool) {
		if i != 0 {
			return 0, nil, false
		}
		c := run(s, 0, func(u uint16) bool { return u == '!' })
		if c < 2 {
			return 0, nil, false
		}
		return c / 2 * 2, []*string{str("!!")}, true
	}, constant(""))
	fr := or(hr, dr)
	// xr: /\/(\*\*\/)+/ -> "(?:/.+/|/)"
	xr := regexRule(func(s []uint16, i int) (int, []*string, bool) {
		if at(s, i) != '/' {
			return 0, nil, false
		}
		j := i + 1
		for hasPrefix(s, j, "**/") {
			j += 3
		}
		if j == i+1 {
			return 0, nil, false
		}
		return j - i, nil, true
	}, constant("(?:/.+/|/)"))
	// gr: /^(\*\*\/)+/ -> "(?:^|.*/)"
	gr := regexRule(func(s []uint16, i int) (int, []*string, bool) {
		if i != 0 {
			return 0, nil, false
		}
		j := 0
		for hasPrefix(s, j, "**/") {
			j += 3
		}
		if j == 0 {
			return 0, nil, false
		}
		return j, nil, true
	}, constant("(?:^|.*/)"))
	// mr: /\/(\*\*)$/ -> "(?:/.*|$)"
	mr := regexRule(func(s []uint16, i int) (int, []*string, bool) {
		if hasPrefix(s, i, "/**") && i+3 == len(s) {
			return 3, nil, true
		}
		return 0, nil, false
	}, constant("(?:/.*|$)"))
	_r := regexRule(literal("**"), constant(".*"))
	j := or(xr, gr, mr, _r)
	// Sr: /\*\/(?!\*\*\/)/ -> "[^/]*/"
	sr2 := regexRule(func(s []uint16, i int) (int, []*string, bool) {
		if hasPrefix(s, i, "*/") && !hasPrefix(s, i+2, "**/") {
			return 2, nil, true
		}
		return 0, nil, false
	}, constant("[^/]*/"))
	yr := regexRule(literal("*"), constant("[^/]*"))
	n := or(sr2, yr)
	k := stringRule("?", "[^/]")
	// B: [ (!|^)? Er* ]
	dollarR := stringRule("[", "[")
	wr := stringRule("]", "]")
	ar := regexRule(one(func(u uint16) bool { return u == '!' || u == '^' }), constant("^/"))
	// br: /[a-z]-[a-z]|[0-9]-[0-9]/i
	letter := func(u int) bool { return u >= 'a' && u <= 'z' || u >= 'A' && u <= 'Z' }
	digit := func(u int) bool { return u >= '0' && u <= '9' }
	br := regexRule(func(s []uint16, i int) (int, []*string, bool) {
		if at(s, i+1) == '-' && (letter(at(s, i)) && letter(at(s, i+2)) || digit(at(s, i)) && digit(at(s, i+2))) {
			return 3, nil, true
		}
		return 0, nil, false
	}, pass)
	crr := regexRule(one(func(u uint16) bool { return in(u, `$.*+?^(){}[|`) }), escape)
	mrr := regexRule(one(func(u uint16) bool { return u != ']' }), pass)
	er := or(y, crr, br, mrr)
	b := and(dollarR, optional(ar), star(er), wr)
	// I: { (Rr | zr | jr) }
	pr2 := stringRule("{", "(?:")
	or2 := stringRule("}", ")")
	rr := regexRule(func(s []uint16, i int) (int, []*string, bool) {
		d1 := run(s, i, func(u uint16) bool { return u >= '0' && u <= '9' })
		if d1 == i || !hasPrefix(s, d1, "..") {
			return 0, nil, false
		}
		d2 := run(s, d1+2, func(u uint16) bool { return u >= '0' && u <= '9' })
		if d2 == d1+2 {
			return 0, nil, false
		}
		return d2 - i, []*string{groupString(s, i, d1), groupString(s, d1+2, d2)}, true
	}, func(_ string, g []*string) *string {
		a, _ := strconv.ParseFloat(*g[0], 64)
		b, _ := strconv.ParseFloat(*g[1], 64)
		width := min(len(*g[0]), len(*g[1]))
		var parts []string
		for _, x := range numberRange(a, b) {
			s := jsvalue.ToString(x)
			for len(utf16.Encode([]rune(s))) < width {
				s = "0" + s
			}
			parts = append(parts, s)
		}
		return str(strings.Join(parts, "|"))
	})
	lettersRule := func(lo, hi uint16, upper bool) rule {
		isL := func(u uint16) bool { return u >= lo && u <= hi }
		return regexRule(func(s []uint16, i int) (int, []*string, bool) {
			l1 := run(s, i, isL)
			if l1 == i || !hasPrefix(s, l1, "..") {
				return 0, nil, false
			}
			l2 := run(s, l1+2, isL)
			if l2 == l1+2 {
				return 0, nil, false
			}
			return l2 - i, []*string{groupString(s, i, l1), groupString(s, l1+2, l2)}, true
		}, func(_ string, g []*string) *string {
			a, b := *g[0], *g[1]
			if upper {
				a, b = strings.ToLower(a), strings.ToLower(b)
			}
			var parts []string
			for _, x := range numberRange(lettersToNumber(a), lettersToNumber(b)) {
				parts = append(parts, numberToLetters(x))
			}
			out := strings.Join(parts, "|")
			if upper {
				out = strings.ToUpper(out)
			}
			return str(out)
		})
	}
	nr := or(rr, lettersRule('a', 'z', false), lettersRule('A', 'Z', true))
	iRule := and(pr2, nr, or2)
	// F: { Dr* }, Dr = j | N | k | B | I | F | y | Fr | , | [^}]
	kr2 := stringRule("{", "(?:")
	br2 := stringRule("}", ")")
	ir := stringRule(",", "|")
	frr := regexRule(one(func(u uint16) bool { return in(u, `$.*+?^(){[]|`) }), escape)
	lrr := regexRule(one(func(u uint16) bool { return u != '}' }), pass)
	var f rule
	lazyF := func(st *state) bool { return f(st) }
	dr2 := or(j, n, k, b, iRule, lazyF, y, frr, ir, lrr)
	f = and(kr2, star(dr2), br2)
	vr = star(or(sr, cr, lr, fr, j, n, k, b, iRule, f, y, pr, vrr))

	// Kr: Tr | Hr | Jr | Qr | qr
	tr := regexRule(escapePair, pass)
	hr2 := regexRule(func(s []uint16, i int) (int, []*string, bool) {
		e := run(s, i, func(u uint16) bool { return u == '*' })
		if e-i < 3 {
			return 0, nil, false
		}
		return e - i, nil, true
	}, constant("*"))
	jr := regexRule(func(s []uint16, i int) (int, []*string, bool) {
		if i < len(s) && !in(s[i], "/{[(!") && hasPrefix(s, i+1, "**") {
			return 3, []*string{groupString(s, i, i+1)}, true
		}
		return 0, nil, false
	}, func(_ string, g []*string) *string { return str(*g[0] + "*") })
	qr := regexRule(func(s []uint16, i int) (int, []*string, bool) {
		follows := func(p int) bool { return p < len(s) && !in(s[p], "*/)]}") }
		if i == 0 && hasPrefix(s, 0, "**") && follows(2) {
			return 2, []*string{str("")}, true
		}
		if i < len(s) && !isLineTerminator(s[i]) && hasPrefix(s, i+1, "**") && follows(i+3) {
			return 3, []*string{groupString(s, i, i+1)}, true
		}
		return 0, nil, false
	}, func(_ string, g []*string) *string { return str(*g[0] + "*") })
	qrr := regexRule(one(anyButLineTerminator), pass)
	kr = star(or(tr, hr2, jr, qr, qrr))
}

// numberRange is S(r, e): the integers from the smaller to the larger, both included.
func numberRange(r, e float64) []float64 {
	if e < r {
		return numberRange(e, r)
	}
	var out []float64
	for r <= e {
		out = append(out, r)
		r++
	}
	return out
}

const letters = "abcdefghijklmnopqrstuvwxyz"

// numberToLetters is ir: 1 is "a", 26 "z", 27 "aa".
func numberToLetters(r float64) string {
	e := ""
	for r > 0 {
		n := int(math.Mod(r-1, 26))
		e = string(letters[n]) + e
		r = math.Floor((r - 1) / 26)
	}
	return e
}

// lettersToNumber is O: "a" is 1, "z" 26, "aa" 27.
func lettersToNumber(s string) float64 {
	e := 0.0
	for i := 0; i < len(s); i++ {
		e = e*26 + float64(strings.IndexByte(letters, s[i])) + 1
	}
	return e
}

// ---- the compilers and their caches -------------------------------------------------------------------------------------

// protoValue is a property of Object.prototype that a cache lookup finds: its string is the function's source text
// (Object itself for "constructor"), or "[object Object]" for "__proto__" (Object.prototype).
type protoValue struct{ name string }

func (p protoValue) String() string {
	switch p.name {
	case "__proto__":
		return "[object Object]"
	case "constructor":
		return "function Object() { [native code] }"
	}
	return "function " + p.name + "() { [native code] }"
}

func stringOf(v any) string {
	if p, ok := v.(protoValue); ok {
		return p.String()
	}
	return jsvalue.ToString(v)
}

// parse is grammex's parse(input, rule, {memoization: false}).join("").
func parse(input any, r rule) string {
	st := &state{input: input}
	switch x := input.(type) {
	case string:
		st.isString = true
		st.str = utf16.Encode([]rune(x))
	default:
		st.str = utf16.Encode([]rune(stringOf(input)))
	}
	r(st)
	if !jsvalue.IsUndefined(input) && !jsvalue.IsNull(input) {
		if length, ok := inputLength(input); ok && float64(st.index) == length {
			return wtf8Join(st.output)
		}
	} else {
		panic(js.ReadError(input, "length"))
	}
	panic(&jsvalue.Error{Message: "Failed to parse at index " + strconv.Itoa(st.indexMax)})
}

// inputLength is input.length, where it is a number.
func inputLength(input any) (float64, bool) {
	switch x := input.(type) {
	case string:
		return float64(len(utf16.Encode([]rune(x)))), true
	case protoValue:
		return protoLength[x.name], x.name != "__proto__"
	}
	l := jsop.Get(input, "length")
	if jsvalue.IsNumber(l) {
		return jsvalue.Float(l), true
	}
	return 0, false
}

// protoLength is the length of each function of Object.prototype (and of Object, for "constructor").
var protoLength = map[string]float64{
	"constructor": 1, "__defineGetter__": 2, "__defineSetter__": 2, "hasOwnProperty": 1, "__lookupGetter__": 1,
	"__lookupSetter__": 1, "isPrototypeOf": 1, "propertyIsEnumerable": 1, "toString": 0, "valueOf": 0,
	"toLocaleString": 0,
}

// cache is zeptomatch's memoize: a plain object, e[n] ?? (e[n] = compile(n)).
type cache struct {
	mu     sync.Mutex
	values map[string]string
}

func (c *cache) get(n any, compile func(any) string) any {
	if _, isSymbol := n.(jsvalue.Symbol); !isSymbol {
		key := stringOf(n)
		c.mu.Lock()
		v, ok := c.values[key]
		c.mu.Unlock()
		if ok {
			return v
		}
		if js.ObjectPrototypeNames[key] {
			return protoValue{name: key}
		}
		out := compile(n)
		c.mu.Lock()
		c.values[key] = out
		c.mu.Unlock()
		return out
	}
	// a symbol key is never found (the compiler throws for a symbol before anything is stored)
	return compile(n)
}

var (
	cacheL = &cache{values: map[string]string{}}
	cacheY = &cache{values: map[string]string{}}
)

// compileL is L: a glob's expression source (the Vr grammar), cached.
func compileL(n any) any { return cacheL.get(n, func(n any) string { return parse(n, vr) }) }

// compileY is Yr: the glob with its globstars rewritten (the Kr grammar), cached.
func compileY(n any) any { return cacheY.get(n, func(n any) string { return parse(n, kr) }) }

// Compile is $.compile(r): new RegExp(`^${L(Yr(r))}$`, "s"); it panics with V8's SyntaxError for an expression V8
// cannot parse.
func Compile(r any) *regex { return compile("^" + stringOf(compileL(compileY(r))) + "$") }

// Reset empties the caches (for tests, which compare the originals' results from a new process).
func Reset() {
	for _, c := range []*cache{cacheL, cacheY} {
		c.mu.Lock()
		c.values = map[string]string{}
		c.mu.Unlock()
	}
}

// Match is zeptomatch(r, e): whether the path e matches the glob r, or any glob of the array r.
func Match(r any, e string) bool {
	var n []any
	if jsvalue.IsArray(r) {
		n = jsvalue.Items(r)
	} else {
		n = []any{r}
	}
	if len(n) == 0 {
		return false
	}
	a := make([]*regex, len(n))
	for i, s := range n {
		a[i] = Compile(s)
	}
	t := true
	for _, s := range n {
		v := jsvalue.ToString(s)
		if !(strings.HasSuffix(v, "/") || strings.HasSuffix(v, "/**") || strings.HasSuffix(v, "[/]")) {
			t = false
			break
		}
	}
	o := collapseSlashes(e)
	if strings.HasSuffix(o, "/") && !t {
		o = o[:len(o)-1]
	}
	for _, s := range a {
		if s.test(o) {
			return true
		}
	}
	return false
}

// collapseSlashes is e.replace(/[\\\/]+/g, "/").
func collapseSlashes(e string) string {
	var b strings.Builder
	slash := false
	for i := 0; i < len(e); i++ {
		if e[i] == '/' || e[i] == '\\' {
			if !slash {
				b.WriteByte('/')
			}
			slash = true
			continue
		}
		slash = false
		b.WriteByte(e[i])
	}
	return b.String()
}
