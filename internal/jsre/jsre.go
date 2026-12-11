// Package jsre is a JavaScript regular expression without the u flag, as V8 parses and matches it: the grammar of
// Annex B of ECMAScript, matched by backtracking over UTF-16 code units, as V8's irregexp matches it. It is a copy of
// pkgs/pathe/internal/zeptomatch's matcher (written for the pathe port), which stays as it is, extended with the
// flags a caller gives: the s flag (a dot that also matches line terminators; without it a dot matches no line
// terminator), and g, y and d, which change nothing of whether a match exists from the start of the string (y: at
// it). The flags i, m, u and v, backreferences, lookbehinds ((?<=x), (?<!x)), named groups ((?<name>x)) and groups
// of modifiers ((?i:x), (?-s:x)) are not modelled: Compile panics with an Error that says so (an Error, not V8's
// SyntaxError: V8 accepts them; where V8 would refuse one that is malformed, such as (?<1>x) or (?ii:x), the Error
// comes first).
//
// Written for the small-utils-3 batch (json-schema's patterns; MIT, Copyright (c) 2026 npmgo contributors).
package jsre

import (
	"strconv"
	"strings"
	"unicode/utf16"

	"github.com/gav4you/npmgo/internal/jsvalue"
)

// SyntaxError is JavaScript's SyntaxError, which the RegExp constructor throws for a pattern it cannot parse.
type SyntaxError struct{ Message string }

func (e *SyntaxError) Error() string { return e.Message }

// RegExp is a JavaScript regular expression without the u flag, as V8 parses it (the grammar of Annex B of
// ECMAScript: an escape that is no escape is the character itself, a decimal escape without groups to refer to is an
// octal escape, braces that make no quantifier are characters, a range in a class with a class escape at one end is
// the union of the two and "-"), matched by backtracking over UTF-16 code units, as V8's irregexp matches it.
type RegExp struct {
	source string
	body   *alternation
	dotAll bool
	sticky bool
	groups int
}

type node interface{}

type alternation struct{ alts [][]node }

type charClass struct {
	negate bool
	ranges [][2]uint16
	escape []byte // class escapes in the class: d D s S w W
}

type (
	dot          struct{}
	begin        struct{}
	end          struct{}
	wordBoundary struct{ negate bool }
	group        struct {
		body    *alternation
		capture bool
	}
	lookahead struct {
		body   *alternation
		negate bool
	}
	quantifier struct {
		atom     node
		min, max int // max -1: no bound
		greedy   bool
	}
)

type parser struct {
	src    []uint16
	pos    int
	source string
	flags  string
	groups int
}

func (p *parser) fail(msg string) {
	panic(&SyntaxError{Message: "Invalid regular expression: /" + p.source + "/" + p.flags + ": " + msg})
}

// Compile is new RegExp(source, flags) for flags of d, g, s and y (each once: V8's SyntaxError "Invalid flags
// supplied to RegExp constructor" for others); the flags i, m, u and v, a backreference, a lookbehind, a named
// group and a group of modifiers panic with an Error that says they are not modelled.
func Compile(source, flags string) *RegExp {
	for i, f := range flags {
		if !strings.ContainsRune("dgimsuvy", f) || strings.ContainsRune(flags[i+1:], f) ||
			(f == 'u' && strings.ContainsRune(flags, 'v')) {
			panic(&SyntaxError{Message: "Invalid flags supplied to RegExp constructor '" + flags + "'"})
		}
	}
	if strings.ContainsAny(flags, "imuv") {
		panic(&jsvalue.Error{Message: "jsre: the flags i, m, u and v are not modelled"})
	}
	// V8 writes the flags of a message in its order
	ordered := ""
	for _, f := range "dgimsuvy" {
		if strings.ContainsRune(flags, f) {
			ordered += string(f)
		}
	}
	p := &parser{src: utf16.Encode([]rune(source)), source: source, flags: ordered}
	p.groups = countGroups(p.src)
	body := p.disjunction()
	if p.pos < len(p.src) {
		// only an unmatched ')' ends a disjunction early
		p.fail("Unmatched ')'")
	}
	return &RegExp{source: source, body: body, dotAll: strings.ContainsRune(flags, 's'),
		sticky: strings.ContainsRune(flags, 'y'), groups: p.groups}
}

func countGroups(src []uint16) int {
	n := 0
	inClass := false
	for i := 0; i < len(src); i++ {
		switch c := src[i]; {
		case c == '\\':
			i++
		case c == '[':
			inClass = true
		case c == ']':
			inClass = false
		case c == '(' && !inClass:
			if i+1 < len(src) && src[i+1] == '?' {
				if i+2 < len(src) && src[i+2] == '<' && i+3 < len(src) && src[i+3] != '=' && src[i+3] != '!' {
					n++
				}
			} else {
				n++
			}
		}
	}
	return n
}

func (p *parser) peek() int {
	if p.pos < len(p.src) {
		return int(p.src[p.pos])
	}
	return -1
}

func (p *parser) disjunction() *alternation {
	a := &alternation{}
	for {
		a.alts = append(a.alts, p.alternative())
		if p.peek() != '|' {
			return a
		}
		p.pos++
	}
}

func (p *parser) alternative() []node {
	var terms []node
	for {
		c := p.peek()
		if c == -1 || c == '|' || c == ')' {
			return terms
		}
		terms = append(terms, p.term())
	}
}

// quantifierAt reads a quantifier at p.pos: its bounds and length, or ok false ({ that makes no quantifier is a
// character in Annex B).
func (p *parser) quantifierAt() (min, max, length int, ok bool) {
	switch p.peek() {
	case '*':
		return 0, -1, 1, true
	case '+':
		return 1, -1, 1, true
	case '?':
		return 0, 1, 1, true
	case '{':
		i := p.pos + 1
		readInt := func() (int, bool) {
			start := i
			for i < len(p.src) && p.src[i] >= '0' && p.src[i] <= '9' {
				i++
			}
			if i == start {
				return 0, false
			}
			n, err := strconv.Atoi(string(utf16.Decode(p.src[start:i])))
			if err != nil {
				n = 1<<31 - 1
			}
			return n, true
		}
		lo, okLo := readInt()
		if !okLo {
			return 0, 0, 0, false
		}
		hi := lo
		if i < len(p.src) && p.src[i] == ',' {
			i++
			if i < len(p.src) && p.src[i] == '}' {
				hi = -1
			} else {
				var okHi bool
				hi, okHi = readInt()
				if !okHi {
					return 0, 0, 0, false
				}
			}
		}
		if i >= len(p.src) || p.src[i] != '}' {
			return 0, 0, 0, false
		}
		return lo, hi, i + 1 - p.pos, true
	}
	return 0, 0, 0, false
}

func (p *parser) term() node {
	start := p.pos
	var atom node
	quantifiable := true
	c := p.peek()
	switch c {
	case '^':
		p.pos++
		atom, quantifiable = begin{}, false
	case '$':
		p.pos++
		atom, quantifiable = end{}, false
	case '\\':
		if p.pos+1 < len(p.src) && (p.src[p.pos+1] == 'b' || p.src[p.pos+1] == 'B') {
			atom, quantifiable = wordBoundary{negate: p.src[p.pos+1] == 'B'}, false
			p.pos += 2
		} else {
			atom = p.atomEscape()
		}
	case '(':
		p.pos++
		if p.peek() == '?' {
			p.pos++
			switch p.peek() {
			case ':':
				p.pos++
				atom = &group{body: p.disjunction()}
			case '=', '!':
				negate := p.peek() == '!'
				p.pos++
				atom = &lookahead{body: p.disjunction(), negate: negate}
			case '<':
				// (?<= and (?<! are lookbehinds and (?<name> is a named group: V8 parses and matches them
				if p.pos+1 < len(p.src) && (p.src[p.pos+1] == '=' || p.src[p.pos+1] == '!') {
					panic(&jsvalue.Error{Message: "jsre: a lookbehind is not modelled"})
				}
				panic(&jsvalue.Error{Message: "jsre: a named group is not modelled"})
			case 'i', 'm', 's', '-':
				// (?i:x), (?-s:x), (?im-s:x): the modifiers of ECMAScript 2025, which V8 parses and applies
				panic(&jsvalue.Error{Message: "jsre: a group of modifiers is not modelled"})
			default:
				p.fail("Invalid group")
			}
		} else {
			atom = &group{body: p.disjunction(), capture: true}
		}
		if p.peek() != ')' {
			p.fail("Unterminated group")
		}
		p.pos++
	case '.':
		p.pos++
		atom = dot{}
	case '[':
		atom = p.class()
	case '*', '+', '?':
		p.fail("Nothing to repeat")
	case '{':
		if _, _, _, ok := p.quantifierAt(); ok {
			p.fail("Nothing to repeat")
		}
		p.pos++
		atom = &charClass{ranges: [][2]uint16{{'{', '{'}}}
	default:
		p.pos++
		atom = &charClass{ranges: [][2]uint16{{uint16(c), uint16(c)}}}
	}
	min, max, length, ok := p.quantifierAt()
	if !ok {
		return atom
	}
	if !quantifiable {
		p.fail("Nothing to repeat")
	}
	_ = start
	p.pos += length
	if max != -1 && min > max {
		p.fail("numbers out of order in {} quantifier")
	}
	greedy := true
	if p.peek() == '?' {
		p.pos++
		greedy = false
	}
	return &quantifier{atom: atom, min: min, max: max, greedy: greedy}
}

func isHex(c int) bool { return c >= '0' && c <= '9' || c >= 'a' && c <= 'f' || c >= 'A' && c <= 'F' }

func hexValue(u []uint16) int {
	n, _ := strconv.ParseInt(string(utf16.Decode(u)), 16, 32)
	return int(n)
}

// characterEscape reads the escape after a backslash at p.pos (the backslash read) that is no class escape: its code
// unit. inClass is whether it is in a class (where \b is a backspace and \c may take a digit or _).
func (p *parser) characterEscape(inClass bool) uint16 {
	c := p.peek()
	switch c {
	case -1:
		p.fail("\\ at end of pattern")
	case 'f':
		p.pos++
		return '\f'
	case 'n':
		p.pos++
		return '\n'
	case 'r':
		p.pos++
		return '\r'
	case 't':
		p.pos++
		return '\t'
	case 'v':
		p.pos++
		return '\v'
	case 'b':
		p.pos++
		return '\b' // only reached in a class
	case 'c':
		if p.pos+1 < len(p.src) {
			l := int(p.src[p.pos+1])
			if l >= 'a' && l <= 'z' || l >= 'A' && l <= 'Z' || inClass && (l >= '0' && l <= '9' || l == '_') {
				p.pos += 2
				return uint16(l % 32)
			}
		}
		// the backslash is a character, and the c after it is read next
		return '\\'
	case 'x':
		if p.pos+2 < len(p.src) && isHex(int(p.src[p.pos+1])) && isHex(int(p.src[p.pos+2])) {
			v := hexValue(p.src[p.pos+1 : p.pos+3])
			p.pos += 3
			return uint16(v)
		}
		p.pos++
		return 'x'
	case 'u':
		if p.pos+4 < len(p.src) && isHex(int(p.src[p.pos+1])) && isHex(int(p.src[p.pos+2])) &&
			isHex(int(p.src[p.pos+3])) && isHex(int(p.src[p.pos+4])) {
			v := hexValue(p.src[p.pos+1 : p.pos+5])
			p.pos += 5
			return uint16(v)
		}
		p.pos++
		return 'u'
	}
	if c >= '0' && c <= '7' {
		// a legacy octal escape: up to three digits, at most \377
		v := 0
		n := 0
		for n < 3 && p.pos < len(p.src) && p.src[p.pos] >= '0' && p.src[p.pos] <= '7' {
			nv := v*8 + int(p.src[p.pos]-'0')
			if nv > 0377 {
				break
			}
			v = nv
			p.pos++
			n++
		}
		return uint16(v)
	}
	p.pos++
	return uint16(c)
}

func (p *parser) atomEscape() node {
	p.pos++ // the backslash
	c := p.peek()
	switch c {
	case 'd', 'D', 's', 'S', 'w', 'W':
		p.pos++
		return &charClass{escape: []byte{byte(c)}}
	}
	if c >= '1' && c <= '9' {
		// a decimal escape: a backreference when the pattern has that many groups
		i := p.pos
		for i < len(p.src) && p.src[i] >= '0' && p.src[i] <= '9' {
			i++
		}
		if n, err := strconv.Atoi(string(utf16.Decode(p.src[p.pos:i]))); err == nil && n <= p.groups {
			panic(&jsvalue.Error{Message: "jsre: a backreference is not modelled"})
		}
		if c >= '8' {
			p.pos++
			return &charClass{ranges: [][2]uint16{{uint16(c), uint16(c)}}}
		}
	}
	u := p.characterEscape(false)
	return &charClass{ranges: [][2]uint16{{u, u}}}
}

// classAtom reads one atom of a class: a code unit, or a class escape (escape != 0).
func (p *parser) classAtom() (u uint16, escape byte) {
	c := p.peek()
	if c != '\\' {
		p.pos++
		return uint16(c), 0
	}
	p.pos++
	switch e := p.peek(); e {
	case 'd', 'D', 's', 'S', 'w', 'W':
		p.pos++
		return 0, byte(e)
	case '-':
		p.pos++
		return '-', 0
	}
	return p.characterEscape(true), 0
}

func (p *parser) class() node {
	p.pos++ // [
	cc := &charClass{}
	if p.peek() == '^' {
		cc.negate = true
		p.pos++
	}
	for {
		c := p.peek()
		if c == -1 {
			p.fail("Unterminated character class")
		}
		if c == ']' {
			p.pos++
			return cc
		}
		lo, loEscape := p.classAtom()
		if p.peek() == '-' && p.pos+1 < len(p.src) && p.src[p.pos+1] != ']' {
			p.pos++ // -
			hi, hiEscape := p.classAtom()
			if loEscape != 0 || hiEscape != 0 {
				// Annex B: a class escape at either end makes no range
				add(cc, lo, loEscape)
				cc.ranges = append(cc.ranges, [2]uint16{'-', '-'})
				add(cc, hi, hiEscape)
				continue
			}
			if lo > hi {
				p.fail("Range out of order in character class")
			}
			cc.ranges = append(cc.ranges, [2]uint16{lo, hi})
			continue
		}
		add(cc, lo, loEscape)
	}
}

func add(cc *charClass, u uint16, escape byte) {
	if escape != 0 {
		cc.escape = append(cc.escape, escape)
		return
	}
	cc.ranges = append(cc.ranges, [2]uint16{u, u})
}

func isWord(u uint16) bool {
	return u >= 'a' && u <= 'z' || u >= 'A' && u <= 'Z' || u >= '0' && u <= '9' || u == '_'
}

func isSpace(u uint16) bool {
	switch u {
	case '\t', '\n', '\v', '\f', '\r', ' ', 0xa0, 0x1680, 0x2028, 0x2029, 0x202f, 0x205f, 0x3000, 0xfeff:
		return true
	}
	return u >= 0x2000 && u <= 0x200a
}

func escapeMatches(e byte, u uint16) bool {
	switch e {
	case 'd':
		return u >= '0' && u <= '9'
	case 'D':
		return !(u >= '0' && u <= '9')
	case 's':
		return isSpace(u)
	case 'S':
		return !isSpace(u)
	case 'w':
		return isWord(u)
	case 'W':
		return !isWord(u)
	}
	return false
}

func (cc *charClass) matches(u uint16) bool {
	in := false
	for _, r := range cc.ranges {
		if r[0] <= u && u <= r[1] {
			in = true
			break
		}
	}
	if !in {
		for _, e := range cc.escape {
			if escapeMatches(e, u) {
				in = true
				break
			}
		}
	}
	return in != cc.negate
}

// matcher matches a regex against a string of code units by backtracking.
type matcher struct {
	re    *RegExp
	input []uint16
	steps int
}

// Test is whether the expression matches s from lastIndex 0: a match starting at any position, or at 0 for a sticky
// expression (re.test(s), and the truthiness of s.match(re), on an expression whose lastIndex is 0).
func (re *RegExp) Test(s string) bool {
	m := &matcher{re: re, input: utf16.Encode([]rune(s))}
	last := len(m.input)
	if re.sticky {
		last = 0
	}
	for start := 0; start <= last; start++ {
		if m.alt(re.body, start, func(int) bool { return true }) {
			return true
		}
	}
	return false
}

func (m *matcher) alt(a *alternation, pos int, k func(int) bool) bool {
	for _, seq := range a.alts {
		if m.seq(seq, 0, pos, k) {
			return true
		}
	}
	return false
}

func (m *matcher) seq(terms []node, i int, pos int, k func(int) bool) bool {
	if i == len(terms) {
		return k(pos)
	}
	return m.node(terms[i], pos, func(p int) bool { return m.seq(terms, i+1, p, k) })
}

func (m *matcher) node(n node, pos int, k func(int) bool) bool {
	switch x := n.(type) {
	case *charClass:
		if pos < len(m.input) && x.matches(m.input[pos]) {
			return k(pos + 1)
		}
		return false
	case dot:
		if pos < len(m.input) && (m.re.dotAll || !lineTerminator(m.input[pos])) {
			return k(pos + 1)
		}
		return false
	case begin:
		return pos == 0 && k(pos)
	case end:
		return pos == len(m.input) && k(pos)
	case wordBoundary:
		a := pos > 0 && isWord(m.input[pos-1])
		b := pos < len(m.input) && isWord(m.input[pos])
		return (a != b) != x.negate && k(pos)
	case *group:
		return m.alt(x.body, pos, k)
	case *lookahead:
		found := m.alt(x.body, pos, func(int) bool { return true })
		if found == x.negate {
			return false
		}
		return k(pos)
	case *quantifier:
		return m.repeat(x, 0, pos, k)
	}
	panic("unknown node")
}

// repeat matches the quantifier's atom count times so far: an iteration that matches nothing after the minimum fails,
// as ECMAScript's RepeatMatcher has it.
func (m *matcher) repeat(q *quantifier, count int, pos int, k func(int) bool) bool {
	if q.max != -1 && count >= q.max {
		return k(pos)
	}
	more := func() bool {
		return m.node(q.atom, pos, func(p int) bool {
			if p == pos && count >= q.min {
				return false
			}
			return m.repeat(q, count+1, p, k)
		})
	}
	if count < q.min {
		return more()
	}
	if q.greedy {
		return more() || k(pos)
	}
	return k(pos) || more()
}

// lineTerminator reports whether u is one that a dot without the s flag does not match: LF, CR, LS and PS.
func lineTerminator(u uint16) bool { return u == 0x0A || u == 0x0D || u == 0x2028 || u == 0x2029 }
