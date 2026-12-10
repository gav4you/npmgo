// Package nodeurl is Node's URL class (new URL(input), Node v25.9.0, which parses with Ada) for an input without a
// base: the WHATWG URL Standard's basic URL parser, host parser (domains, IPv4 and IPv6 addresses, opaque hosts) and
// serializers, with the getters the @smithy ports read.
//
// Written for npmgo (MIT, Copyright (c) 2026 npmgo contributors) from the algorithms of the WHATWG URL Standard
// (https://url.spec.whatwg.org/), and checked against Node v25.9.0 by the smithy parity cases. Where Node's parser
// (Ada) differs from the standard, Node is followed: one such place is known, shorten.
//
// A domain that is not all ASCII after percent-decoding, or that has a label starting with "xn--", needs the Unicode
// IDNA processing of UTS #46 (its mapping table, Punycode and the validity rules), which is not ported: Parse panics with
// *Unsupported for it, where Node gives the ASCII form or throws. Every other input parses as in Node.
package nodeurl

import (
	"strconv"
	"strings"
	"unicode/utf8"

	"github.com/gav4you/npmgo/internal/js"
	"github.com/gav4you/npmgo/internal/jsvalue"
	"github.com/gav4you/npmgo/internal/nodebuf"
)

// Error is the TypeError new URL throws for an input that does not parse: code ERR_INVALID_URL, message "Invalid URL",
// and the input (as a string of scalar values).
type Error struct {
	Name, Code, Message, Input string
}

func (e *Error) Error() string { return e.Message }

func invalid(input string) *Error {
	return &Error{Name: "TypeError", Code: "ERR_INVALID_URL", Message: "Invalid URL", Input: input}
}

// Unsupported is the panic of Parse for a domain that needs UTS #46 processing (see the package comment).
type Unsupported struct {
	Input, Domain string
}

func (e *Unsupported) Error() string {
	return "nodeurl: the domain " + strconv.Quote(e.Domain) + " needs IDNA (UTS #46) processing, which is not ported"
}

// hostKind is what a URL's host is.
type hostKind int

const (
	hostNull hostKind = iota
	hostDomain
	hostIPv4
	hostIPv6
	hostOpaque
	hostEmpty
)

type host struct {
	kind   hostKind
	domain string // a domain, an opaque host
	ipv4   uint32
	ipv6   [8]uint16
}

// URL is a parsed URL record, and the URL object new URL gives: its getters are the methods of the same names, and it
// is a host object (internal/js's Getter and Haser) whose properties are the getters' values.
type URL struct {
	scheme, username, password string
	host                       host
	port                       int // -1: null
	path                       []string
	opaque                     bool   // the path is an opaque path, path[0]
	query, fragment            string // valid when hasQuery, hasFragment
	hasQuery, hasFragment      bool
}

var specialPorts = map[string]int{"ftp": 21, "file": -1, "http": 80, "https": 443, "ws": 80, "wss": 443}

func (u *URL) special() bool {
	_, ok := specialPorts[u.scheme]
	return ok
}

// Parse is new URL(input): the URL, or a panic with *Error when input does not parse (and with *Unsupported, see the
// package comment). A lone surrogate in input is U+FFFD, as for every USVString.
func Parse(input string) *URL {
	u, err := parse(input)
	if err != nil {
		panic(err)
	}
	return u
}

func parse(original string) (*URL, error) {
	input := []rune(nodebuf.FromUnits(usv(nodebuf.Units(original))))
	scalar := string(input)
	fail := func() (*URL, error) { return nil, invalid(scalar) }
	// leading and trailing C0 controls and spaces, then every tab and newline
	start, end := 0, len(input)
	for start < end && input[start] <= 0x20 {
		start++
	}
	for end > start && input[end-1] <= 0x20 {
		end--
	}
	var in []rune
	for _, c := range input[start:end] {
		if c != '\t' && c != '\n' && c != '\r' {
			in = append(in, c)
		}
	}
	const eof = rune(-1)
	u := &URL{port: -1}
	state := "scheme start"
	var buffer []rune
	atSignSeen, insideBrackets, passwordTokenSeen := false, false, false
	at := func(i int) rune {
		if i >= 0 && i < len(in) {
			return in[i]
		}
		return eof
	}
	remainingStarts := func(p int, s string) bool { return strings.HasPrefix(string(in[min(p+1, len(in)):]), s) }
	for p := 0; ; p++ {
		c := at(p)
		switch state {
		case "scheme start":
			if isAlpha(c) {
				buffer = append(buffer, toLower(c))
				state = "scheme"
			} else {
				state = "no scheme"
				p--
			}
		case "scheme":
			if isAlpha(c) || isDigit(c) || c == '+' || c == '-' || c == '.' {
				buffer = append(buffer, toLower(c))
			} else if c == ':' {
				u.scheme = string(buffer)
				buffer = nil
				switch {
				case u.scheme == "file":
					state = "file"
				case u.special():
					state = "special authority slashes"
				case remainingStarts(p, "/"):
					state = "path or authority"
					p++
				default:
					u.opaque = true
					u.path = []string{""}
					state = "opaque path"
				}
			} else {
				buffer = nil
				state = "no scheme"
				p = -1
			}
		case "no scheme":
			return fail() // there is no base
		case "special authority slashes":
			if c == '/' && remainingStarts(p, "/") {
				state = "special authority ignore slashes"
				p++
			} else {
				state = "special authority ignore slashes"
				p--
			}
		case "special authority ignore slashes":
			if c != '/' && c != '\\' {
				state = "authority"
				p--
			}
		case "path or authority":
			if c == '/' {
				state = "authority"
			} else {
				state = "path"
				p--
			}
		case "authority":
			switch {
			case c == '@':
				if atSignSeen {
					buffer = append([]rune("%40"), buffer...)
				}
				atSignSeen = true
				for _, cp := range buffer {
					if cp == ':' && !passwordTokenSeen {
						passwordTokenSeen = true
						continue
					}
					enc := percentEncode(cp, userinfoSet)
					if passwordTokenSeen {
						u.password += enc
					} else {
						u.username += enc
					}
				}
				buffer = nil
			case c == eof || c == '/' || c == '?' || c == '#' || (u.special() && c == '\\'):
				if atSignSeen && len(buffer) == 0 {
					return fail()
				}
				p -= len(buffer) + 1
				buffer = nil
				state = "host"
			default:
				buffer = append(buffer, c)
			}
		case "host":
			switch {
			case c == ':' && !insideBrackets:
				if len(buffer) == 0 {
					return fail()
				}
				h, err := parseHost(string(buffer), !u.special(), scalar)
				if err != nil {
					return nil, err
				}
				u.host = h
				buffer = nil
				state = "port"
			case c == eof || c == '/' || c == '?' || c == '#' || (u.special() && c == '\\'):
				p--
				if u.special() && len(buffer) == 0 {
					return fail()
				}
				h, err := parseHost(string(buffer), !u.special(), scalar)
				if err != nil {
					return nil, err
				}
				u.host = h
				buffer = nil
				state = "path start"
			default:
				if c == '[' {
					insideBrackets = true
				}
				if c == ']' {
					insideBrackets = false
				}
				buffer = append(buffer, c)
			}
		case "port":
			switch {
			case isDigit(c):
				buffer = append(buffer, c)
			case c == eof || c == '/' || c == '?' || c == '#' || (u.special() && c == '\\'):
				if len(buffer) != 0 {
					port := 0
					for _, d := range buffer {
						port = port*10 + int(d-'0')
						if port > 65535 {
							return fail()
						}
					}
					if def, ok := specialPorts[u.scheme]; ok && def == port {
						u.port = -1
					} else {
						u.port = port
					}
					buffer = nil
				}
				state = "path start"
				p--
			default:
				return fail()
			}
		case "file":
			u.scheme = "file"
			u.host = host{kind: hostEmpty}
			if c == '/' || c == '\\' {
				state = "file slash"
			} else {
				state = "path"
				p--
			}
		case "file slash":
			if c == '/' || c == '\\' {
				state = "file host"
			} else {
				state = "path"
				p--
			}
		case "file host":
			if c == eof || c == '/' || c == '\\' || c == '?' || c == '#' {
				p--
				switch {
				case isWindowsDriveLetter(buffer):
					state = "path" // buffer is kept, for the path state
				case len(buffer) == 0:
					u.host = host{kind: hostEmpty}
					state = "path start"
				default:
					h, err := parseHost(string(buffer), false, scalar)
					if err != nil {
						return nil, err
					}
					if h.kind == hostDomain && h.domain == "localhost" {
						h = host{kind: hostEmpty}
					}
					u.host = h
					buffer = nil
					state = "path start"
				}
			} else {
				buffer = append(buffer, c)
			}
		case "path start":
			switch {
			case u.special():
				state = "path"
				if c != '/' && c != '\\' {
					p--
				}
			case c == '?':
				u.query, u.hasQuery = "", true
				state = "query"
			case c == '#':
				u.fragment, u.hasFragment = "", true
				state = "fragment"
			case c != eof:
				state = "path"
				if c != '/' {
					p--
				}
			}
		case "path":
			if c == eof || c == '/' || (u.special() && c == '\\') || c == '?' || c == '#' {
				slash := c == '/' || (u.special() && c == '\\')
				seg := string(buffer)
				switch {
				case isDoubleDot(seg):
					u.shorten()
					if !slash {
						u.path = append(u.path, "")
					}
				case isSingleDot(seg) && !slash:
					u.path = append(u.path, "")
				case !isSingleDot(seg):
					if u.scheme == "file" && len(u.path) == 0 && isWindowsDriveLetter(buffer) {
						seg = string(buffer[0]) + ":"
					}
					u.path = append(u.path, seg)
				}
				buffer = nil
				if c == '?' {
					u.query, u.hasQuery = "", true
					state = "query"
				}
				if c == '#' {
					u.fragment, u.hasFragment = "", true
					state = "fragment"
				}
			} else {
				buffer = append(buffer, []rune(percentEncode(c, pathSet))...)
			}
		case "opaque path":
			switch {
			case c == '?':
				u.query, u.hasQuery = "", true
				state = "query"
			case c == '#':
				u.fragment, u.hasFragment = "", true
				state = "fragment"
			case c == ' ':
				if next := at(p + 1); next == '?' || next == '#' {
					u.path[0] += "%20"
				} else {
					u.path[0] += " "
				}
			case c != eof:
				u.path[0] += percentEncode(c, c0ControlSet)
			}
		case "query":
			if c == eof || c == '#' {
				set := querySet
				if u.special() {
					set = specialQuerySet
				}
				for _, b := range buffer {
					u.query += percentEncode(b, set)
				}
				buffer = nil
				if c == '#' {
					u.fragment, u.hasFragment = "", true
					state = "fragment"
				}
			} else {
				buffer = append(buffer, c)
			}
		case "fragment":
			if c != eof {
				u.fragment += percentEncode(c, fragmentSet)
			}
		}
		if p >= len(in) { // the pointer points to the end: the state machine has run on it
			break
		}
	}
	return u, nil
}

// usv replaces each lone surrogate with U+FFFD.
func usv(units []uint16) []uint16 {
	out := append([]uint16(nil), units...)
	for i := 0; i < len(out); i++ {
		u := out[i]
		if u >= 0xD800 && u <= 0xDBFF && i+1 < len(out) && out[i+1] >= 0xDC00 && out[i+1] <= 0xDFFF {
			i++
			continue
		}
		if u >= 0xD800 && u <= 0xDFFF {
			out[i] = 0xFFFD
		}
	}
	return out
}

func isAlpha(c rune) bool { return c >= 'a' && c <= 'z' || c >= 'A' && c <= 'Z' }
func isDigit(c rune) bool { return c >= '0' && c <= '9' }
func isHex(c rune) bool   { return isDigit(c) || c >= 'a' && c <= 'f' || c >= 'A' && c <= 'F' }
func toLower(c rune) rune {
	if c >= 'A' && c <= 'Z' {
		return c + 32
	}
	return c
}

// shorten is shorten a URL's path, as Node v25.9.0 does it (its parser is Ada 3.4.4). The URL Standard keeps a file
// URL's only segment when it is a normalized Windows drive letter ("C:"); Node keeps it when it starts with one, so
// that new URL("file:///C:x/..").href is "file:///C:x/" in Node, where the standard's steps give "file:///". Seen in
// a differential run against Node, not read in Ada's source.
func (u *URL) shorten() {
	if u.scheme == "file" && len(u.path) == 1 && startsWithNormalizedWindowsDriveLetter(u.path[0]) {
		return
	}
	if len(u.path) > 0 {
		u.path = u.path[:len(u.path)-1]
	}
}

func isWindowsDriveLetter(b []rune) bool {
	return len(b) == 2 && isAlpha(b[0]) && (b[1] == ':' || b[1] == '|')
}

// startsWithNormalizedWindowsDriveLetter reports whether s starts with a normalized Windows drive letter: a letter
// and ":", and anything after them.
func startsWithNormalizedWindowsDriveLetter(s string) bool {
	return len(s) >= 2 && isAlpha(rune(s[0])) && s[1] == ':'
}

func isSingleDot(s string) bool { return s == "." || strings.EqualFold(s, "%2e") }

func isDoubleDot(s string) bool {
	switch strings.ToLower(s) {
	case "..", ".%2e", "%2e.", "%2e%2e":
		return true
	}
	return false
}

// ---- percent-encoding -------------------------------------------------------------

type encodeSet func(c rune) bool

func c0ControlSet(c rune) bool { return c <= 0x1F || c > 0x7E }
func fragmentSet(c rune) bool {
	return c0ControlSet(c) || c == ' ' || c == '"' || c == '<' || c == '>' || c == '`'
}
func querySet(c rune) bool {
	return c0ControlSet(c) || c == ' ' || c == '"' || c == '#' || c == '<' || c == '>'
}
func specialQuerySet(c rune) bool { return querySet(c) || c == '\'' }
func pathSet(c rune) bool {
	return querySet(c) || c == '?' || c == '^' || c == '`' || c == '{' || c == '}'
}
func userinfoSet(c rune) bool {
	return pathSet(c) || c == '/' || c == ':' || c == ';' || c == '=' || c == '@' || (c >= '[' && c <= '^') || c == '|'
}

// percentEncode is UTF-8 percent-encode c using set.
func percentEncode(c rune, set encodeSet) string {
	if !set(c) {
		return string(c)
	}
	var b strings.Builder
	for _, x := range []byte(string(c)) {
		b.WriteString("%" + strings.ToUpper(strconv.FormatUint(uint64(x)>>4, 16)) + strings.ToUpper(strconv.FormatUint(uint64(x)&15, 16)))
	}
	return b.String()
}

// percentDecode is percent-decode of a string's UTF-8 bytes.
func percentDecode(s string) []byte {
	var out []byte
	for i := 0; i < len(s); i++ {
		if s[i] == '%' && i+2 < len(s) && isHex(rune(s[i+1])) && isHex(rune(s[i+2])) {
			v, _ := strconv.ParseUint(s[i+1:i+3], 16, 8)
			out = append(out, byte(v))
			i += 2
			continue
		}
		out = append(out, s[i])
	}
	return out
}

// ---- hosts -------------------------------------------------------------------------

func isForbiddenHost(c rune) bool {
	switch c {
	case 0, '\t', '\n', '\r', ' ', '#', '/', ':', '<', '>', '?', '@', '[', '\\', ']', '^', '|':
		return true
	}
	return false
}

func isForbiddenDomain(c rune) bool { return isForbiddenHost(c) || c <= 0x1F || c == '%' || c == 0x7F }

// parseHost is the host parser.
func parseHost(input string, isOpaque bool, scalar string) (host, error) {
	if strings.HasPrefix(input, "[") {
		if !strings.HasSuffix(input, "]") {
			return host{}, invalid(scalar)
		}
		a, ok := parseIPv6([]rune(input[1 : len(input)-1]))
		if !ok {
			return host{}, invalid(scalar)
		}
		return host{kind: hostIPv6, ipv6: a}, nil
	}
	if isOpaque {
		for _, c := range input {
			if isForbiddenHost(c) {
				return host{}, invalid(scalar)
			}
		}
		var b strings.Builder
		for _, c := range input {
			b.WriteString(percentEncode(c, c0ControlSet))
		}
		return host{kind: hostOpaque, domain: b.String()}, nil
	}
	decoded := percentDecode(input)
	domain := string(nodebuf.DecodeUTF8(decoded))
	if utf8.RuneCountInString(domain) != len(domain) {
		panic(&Unsupported{Input: scalar, Domain: domain})
	}
	ascii := strings.ToLower(domain)
	for _, label := range strings.Split(ascii, ".") {
		if strings.HasPrefix(label, "xn--") {
			panic(&Unsupported{Input: scalar, Domain: domain})
		}
	}
	if ascii == "" {
		return host{}, invalid(scalar)
	}
	for _, c := range ascii {
		if isForbiddenDomain(c) {
			return host{}, invalid(scalar)
		}
	}
	if endsInANumber(ascii) {
		v, ok := parseIPv4(ascii)
		if !ok {
			return host{}, invalid(scalar)
		}
		return host{kind: hostIPv4, ipv4: v}, nil
	}
	return host{kind: hostDomain, domain: ascii}, nil
}

// endsInANumber is the ends-in-a-number checker.
func endsInANumber(s string) bool {
	parts := strings.Split(s, ".")
	if parts[len(parts)-1] == "" {
		if len(parts) == 1 {
			return false
		}
		parts = parts[:len(parts)-1]
	}
	last := parts[len(parts)-1]
	if last != "" && strings.Trim(last, "0123456789") == "" {
		return true
	}
	_, ok := parseIPv4Number(last)
	return ok
}

// numberCap is above every value an IPv4 address can hold: a part's value saturates there.
const numberCap = 1 << 40

// parseIPv4Number is the IPv4 number parser (ok false for failure); the value saturates at numberCap.
func parseIPv4Number(s string) (uint64, bool) {
	if s == "" {
		return 0, false
	}
	radix := uint64(10)
	switch {
	case len(s) >= 2 && (s[:2] == "0x" || s[:2] == "0X"):
		radix, s = 16, s[2:]
	case len(s) >= 2 && s[0] == '0':
		radix, s = 8, s[1:]
	}
	if s == "" {
		return 0, true
	}
	var v uint64
	for _, c := range s {
		var d uint64
		switch {
		case c >= '0' && c <= '9':
			d = uint64(c - '0')
		case c >= 'a' && c <= 'f':
			d = uint64(c-'a') + 10
		case c >= 'A' && c <= 'F':
			d = uint64(c-'A') + 10
		default:
			return 0, false
		}
		if d >= radix {
			return 0, false
		}
		v = min(v*radix+d, numberCap)
	}
	return v, true
}

// parseIPv4 is the IPv4 parser.
func parseIPv4(s string) (uint32, bool) {
	parts := strings.Split(s, ".")
	if parts[len(parts)-1] == "" && len(parts) > 1 {
		parts = parts[:len(parts)-1]
	}
	if len(parts) > 4 {
		return 0, false
	}
	numbers := make([]uint64, len(parts))
	for i, part := range parts {
		n, ok := parseIPv4Number(part)
		if !ok {
			return 0, false
		}
		numbers[i] = n
	}
	for _, n := range numbers[:len(numbers)-1] {
		if n > 255 {
			return 0, false
		}
	}
	last := numbers[len(numbers)-1]
	limit := uint64(1) << (8 * (5 - len(numbers)))
	if last >= limit {
		return 0, false
	}
	ipv4 := last
	for i, n := range numbers[:len(numbers)-1] {
		ipv4 += n << (8 * (3 - i))
	}
	return uint32(ipv4), true
}

// parseIPv6 is the IPv6 parser.
func parseIPv6(in []rune) ([8]uint16, bool) {
	var address [8]uint16
	pieceIndex, compress := 0, -1
	p := 0
	c := func() rune {
		if p < len(in) {
			return in[p]
		}
		return -1
	}
	if c() == ':' {
		if p+1 >= len(in) || in[p+1] != ':' {
			return address, false
		}
		p += 2
		pieceIndex++
		compress = pieceIndex
	}
	for c() != -1 {
		if pieceIndex == 8 {
			return address, false
		}
		if c() == ':' {
			if compress != -1 {
				return address, false
			}
			p++
			pieceIndex++
			compress = pieceIndex
			continue
		}
		value, length := 0, 0
		for length < 4 && isHex(c()) {
			d, _ := strconv.ParseUint(string(c()), 16, 8)
			value = value*0x10 + int(d)
			p++
			length++
		}
		if c() == '.' {
			if length == 0 {
				return address, false
			}
			p -= length
			if pieceIndex > 6 {
				return address, false
			}
			numbersSeen := 0
			for c() != -1 {
				ipv4Piece := -1
				if numbersSeen > 0 {
					if c() == '.' && numbersSeen < 4 {
						p++
					} else {
						return address, false
					}
				}
				if !isDigit(c()) {
					return address, false
				}
				for isDigit(c()) {
					number := int(c() - '0')
					switch ipv4Piece {
					case -1:
						ipv4Piece = number
					case 0:
						return address, false
					default:
						ipv4Piece = ipv4Piece*10 + number
					}
					if ipv4Piece > 255 {
						return address, false
					}
					p++
				}
				address[pieceIndex] = address[pieceIndex]*0x100 + uint16(ipv4Piece)
				numbersSeen++
				if numbersSeen == 2 || numbersSeen == 4 {
					pieceIndex++
				}
			}
			if numbersSeen != 4 {
				return address, false
			}
			break
		} else if c() == ':' {
			p++
			if c() == -1 {
				return address, false
			}
		} else if c() != -1 {
			return address, false
		}
		address[pieceIndex] = uint16(value)
		pieceIndex++
	}
	if compress != -1 {
		swaps := pieceIndex - compress
		pieceIndex = 7
		for pieceIndex != 0 && swaps > 0 {
			address[pieceIndex], address[compress+swaps-1] = address[compress+swaps-1], address[pieceIndex]
			pieceIndex--
			swaps--
		}
	} else if pieceIndex != 8 {
		return address, false
	}
	return address, true
}

// serialize is the host serializer.
func (h host) serialize() string {
	switch h.kind {
	case hostIPv4:
		return strconv.Itoa(int(h.ipv4>>24)) + "." + strconv.Itoa(int(h.ipv4>>16&255)) + "." +
			strconv.Itoa(int(h.ipv4>>8&255)) + "." + strconv.Itoa(int(h.ipv4&255))
	case hostIPv6:
		return "[" + serializeIPv6(h.ipv6) + "]"
	case hostDomain, hostOpaque:
		return h.domain
	}
	return ""
}

func serializeIPv6(a [8]uint16) string {
	compress, best := -1, 1
	for i := 0; i < 8; {
		if a[i] != 0 {
			i++
			continue
		}
		j := i
		for j < 8 && a[j] == 0 {
			j++
		}
		if j-i > best {
			compress, best = i, j-i
		}
		i = j
	}
	var b strings.Builder
	ignore0 := false
	for i := 0; i < 8; i++ {
		if ignore0 && a[i] == 0 {
			continue
		}
		ignore0 = false
		if compress == i {
			if i == 0 {
				b.WriteString("::")
			} else {
				b.WriteString(":")
			}
			ignore0 = true
			continue
		}
		b.WriteString(strconv.FormatUint(uint64(a[i]), 16))
		if i != 7 {
			b.WriteString(":")
		}
	}
	return b.String()
}

// ---- getters -----------------------------------------------------------------------

// Href is url.href: the URL serializer.
func (u *URL) Href() string {
	out := u.scheme + ":"
	if u.host.kind != hostNull {
		out += "//"
		if u.username != "" || u.password != "" {
			out += u.username
			if u.password != "" {
				out += ":" + u.password
			}
			out += "@"
		}
		out += u.host.serialize()
		if u.port >= 0 {
			out += ":" + strconv.Itoa(u.port)
		}
	}
	if u.host.kind == hostNull && !u.opaque && len(u.path) > 1 && u.path[0] == "" {
		out += "/."
	}
	out += u.Pathname()
	if u.hasQuery {
		out += "?" + u.query
	}
	if u.hasFragment {
		out += "#" + u.fragment
	}
	return out
}

// Protocol is url.protocol: the scheme and ":".
func (u *URL) Protocol() string { return u.scheme + ":" }

// Hostname is url.hostname: the host serialized ("" for none; an IPv6 address in brackets).
func (u *URL) Hostname() string { return u.host.serialize() }

// Port is url.port: the port in decimal, or "" (none, or the scheme's default).
func (u *URL) Port() string {
	if u.port < 0 {
		return ""
	}
	return strconv.Itoa(u.port)
}

// Pathname is url.pathname: an opaque path itself, or "/" before each segment.
func (u *URL) Pathname() string {
	if u.opaque {
		return u.path[0]
	}
	var b strings.Builder
	for _, s := range u.path {
		b.WriteString("/" + s)
	}
	return b.String()
}

// Search is url.search: "?" and the query, or "" when the query is empty or there is none.
func (u *URL) Search() string {
	if !u.hasQuery || u.query == "" {
		return ""
	}
	return "?" + u.query
}

// Get reads a getter of the URL object by its name (href, protocol, hostname, port, pathname, search); the others
// (username, password, host, origin, hash, searchParams and the methods) are not modelled and read as what every
// object inherits.
func (u *URL) Get(name string) any {
	switch name {
	case "href":
		return u.Href()
	case "protocol":
		return u.Protocol()
	case "hostname":
		return u.Hostname()
	case "port":
		return u.Port()
	case "pathname":
		return u.Pathname()
	case "search":
		return u.Search()
	}
	return js.Get(jsvalue.NewObject(), name)
}

// Has is the `in` check: the modelled getters, and what every object inherits.
func (u *URL) Has(name string) bool {
	switch name {
	case "href", "protocol", "hostname", "port", "pathname", "search":
		return true
	}
	return js.ObjectPrototypeNames[name]
}
