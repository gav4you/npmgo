// Written for npmgo (MIT, Copyright (c) 2026 npmgo contributors): JavaScript strings as UTF-16 code units.

package nodebuf

import "unicode/utf8"

// Units returns the UTF-16 code units of the JavaScript string s stands for: a code point of valid UTF-8 is its one or
// two units, the generalized UTF-8 of a surrogate (WTF-8: ED A0..BF 80..BF) is that surrogate's unit, and any other
// byte that is not part of valid UTF-8 is U+FFFD (as jsvalue.Len16 counts it).
func Units(s string) []uint16 {
	out := make([]uint16, 0, len(s))
	for i := 0; i < len(s); {
		if u, ok := surrogateAt(s, i); ok {
			out = append(out, u)
			i += 3
			continue
		}
		r, size := utf8.DecodeRuneInString(s[i:])
		i += size
		if r > 0xFFFF {
			r -= 0x10000
			out = append(out, uint16(0xD800+(r>>10)), uint16(0xDC00+(r&0x3FF)))
			continue
		}
		out = append(out, uint16(r))
	}
	return out
}

// surrogateAt reports the surrogate whose generalized UTF-8 is at s[i:].
func surrogateAt(s string, i int) (uint16, bool) {
	if i+2 < len(s) && s[i] == 0xED && s[i+1] >= 0xA0 && s[i+1] <= 0xBF && s[i+2] >= 0x80 && s[i+2] <= 0xBF {
		return 0xD000 | uint16(s[i+1]&0x3F)<<6 | uint16(s[i+2]&0x3F), true
	}
	return 0, false
}

// FromUnits is the Go string of UTF-16 code units: a surrogate pair is its code point, a lone surrogate its
// generalized UTF-8 (which Units reads back as that unit).
func FromUnits(units []uint16) string {
	b := make([]byte, 0, len(units))
	for i := 0; i < len(units); i++ {
		u := units[i]
		if u >= 0xD800 && u <= 0xDBFF && i+1 < len(units) && units[i+1] >= 0xDC00 && units[i+1] <= 0xDFFF {
			b = utf8.AppendRune(b, 0x10000+(rune(u)-0xD800)<<10+(rune(units[i+1])-0xDC00))
			i++
			continue
		}
		if u >= 0xD800 && u <= 0xDFFF {
			b = append(b, 0xED, byte(0x80|(u>>6)&0x3F), byte(0x80|u&0x3F))
			continue
		}
		b = utf8.AppendRune(b, rune(u))
	}
	return string(b)
}
