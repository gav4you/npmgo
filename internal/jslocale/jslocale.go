// © 2016 and later: Unicode, Inc. and others. Unicode License V3 (see LICENSE, ICU's license file).
// The language-sensitive case mappings and the Greek uppercasing are translated to Go by the npmgo contributors from
// ICU 78.2 (the ICU of Node v25.9.0), icu4c/source/common/ucase.cpp (ucase_toFullLower, ucase_toFullUpper and their
// context functions) and ustrcase.cpp (namespace GreekUpper). The checks of language tags follow V8 14.1.146.11's
// src/objects/js-locale.cc (StartsWithUnicodeLanguageId) and intl-objects.cc (CanonicalizeLocaleList,
// ValidateAndCanonicalizeUnicodeLocaleId), Copyright the V8 project authors, BSD-style (see LICENSE-V8). The rest is
// written for this project (MIT, Copyright (c) 2026 npmgo contributors).

// Package jslocale is String.prototype.toLocaleLowerCase and toLocaleUpperCase as V8 runs them (Node v25.9.0), for the
// camelcase port: the locales argument read as the ECMA-402 CanonicalizeLocaleList reads it, with V8's errors, and the
// case mapping of the first locale's language. V8 maps a string with ICU when that language is tr, az, lt or el (whose
// case mappings are their own), and with the language-insensitive mapping (internal/jsvalue's ToLowerCase and
// ToUpperCase) otherwise. Turkish and Azeri map i and I to their dotted and dotless forms; Lithuanian keeps or adds the
// dot of i and j under accents; Greek uppercasing removes accents (keeping a dialytika where the accent showed one) and
// writes a capital iota for an iota subscript.
//
// The default locale (locales undefined, or a list with no element) is not read from the system: it is taken to be
// one whose language is none of the four (Node's on an en-US machine).
//
// A language tag is checked as V8 checks one: first its beginning (V8's StartsWithUnicodeLanguageId), then, in lower
// case, the whole of it as ICU parses it (here: UTS #35's unicode_locale_id, with no duplicate variant and no duplicate
// singleton, within the two limits ICU 78.2 was measured to have: a language's variants, joined, are at most 179
// characters, and a tag has at most 25 keywords). The list of locales ends at its first element, as V8 reads it for
// these methods. The language of a valid tag is its first subtag, mapped through the aliases that V8 canonicalizes to
// one of the four languages (specialLanguages, which tools/gen_camelcase.cjs reads from Node). Where ICU's parse
// differs from that otherwise, the port answers as the grammar (a review compared 426,405 tags with Node: no other
// difference was found).
package jslocale

import (
	"math"
	"sort"
	"strings"
	"unicode/utf16"

	"github.com/gav4you/npmgo/internal/js"
	"github.com/gav4you/npmgo/internal/jsop"
	"github.com/gav4you/npmgo/internal/jsvalue"
)

func in(table [][2]rune, c rune) bool {
	i := sort.Search(len(table), func(i int) bool { return table[i][1] >= c })
	return i < len(table) && table[i][0] <= c
}

// ---- the locale list ----------------------------------------------------------------------------------------------------

// Language is the language whose case mapping toLocaleLowerCase(locales) and toLocaleUpperCase(locales) use: "tr",
// "az", "lt" or "el", or "" for the language-insensitive one. It panics with V8's TypeError or RangeError where
// CanonicalizeLocaleList throws.
func Language(locales any) string {
	list := canonicalizeLocaleList(locales)
	if len(list) == 0 {
		return ""
	}
	first := strings.ToLower(list[0])
	if i := strings.IndexByte(first, '-'); i >= 0 {
		first = first[:i]
	}
	return specialLanguages[first]
}

// canonicalizeLocaleList is CanonicalizeLocaleList(locales): the tags of the list, each checked.
func canonicalizeLocaleList(locales any) []string {
	if jsvalue.IsUndefined(locales) {
		return nil
	}
	if s, ok := locales.(string); ok {
		check(s)
		return []string{s}
	}
	if jsvalue.IsNull(locales) {
		panic(js.TypeError("Cannot convert undefined or null to object"))
	}
	var out []string
	length := toLength(jsop.Get(locales, "length"))
	for k := 0.0; k < length; k++ {
		pk := jsvalue.ToString(k)
		if !hasProperty(locales, pk) {
			continue
		}
		kValue := jsop.Get(locales, pk)
		if _, ok := kValue.(string); !ok && !js.IsObject(kValue) {
			panic(js.TypeError("Language ID should be string or object."))
		}
		tag := jsvalue.ToString(kValue)
		check(tag)
		// V8 asks for one result only (only_return_one_result): the first element found ends the list
		return append(out, tag)
	}
	return out
}

// toLength is ToLength(ToNumber(v)).
func toLength(v any) float64 {
	f := jsvalue.ToNumber(v)
	if math.IsNaN(f) || f <= 0 {
		return 0
	}
	return math.Min(math.Trunc(f), 1<<53-1)
}

// hasProperty is HasProperty(O, key) for ToObject(locales): the `in` operator on an object, a string's indices (no
// other primitive has index properties).
func hasProperty(o any, key string) bool {
	switch x := o.(type) {
	case string:
		n, ok := jsvalue.ArrayIndex(key)
		return ok && n < uint64(jsvalue.Len16(x))
	case []byte:
		n, ok := jsvalue.ArrayIndex(key)
		return ok && n < uint64(len(x))
	}
	if !js.IsObject(o) {
		return false
	}
	return js.Has(o, key)
}

// check is V8's ValidateAndCanonicalizeUnicodeLocaleId as far as it throws: first StartsWithUnicodeLanguageId on the
// tag (its message holds the tag), then, on the tag in lower case, ICU's parse of the whole tag (its message holds the
// tag in lower case). V8 writes the tag's UTF-8 bytes into the message one character each, and reads the tag with a
// space for each U+0000 in it (String::ToStdString), which both checks and both messages then see.
func check(tag string) {
	tag = strings.ReplaceAll(tag, "\x00", " ")
	if !startsWithUnicodeLanguageID(tag) {
		panic(&jsvalue.RangeError{Message: "Invalid language tag: " + latin1(tag)})
	}
	lower := asciiLower(tag)
	if !IsStructurallyValidLanguageTag(lower) {
		panic(&jsvalue.RangeError{Message: "Invalid language tag: " + latin1(lower)})
	}
}

// latin1 is the string whose characters are the bytes of s.
func latin1(s string) string {
	rs := make([]rune, len(s))
	for i := 0; i < len(s); i++ {
		rs[i] = rune(s[i])
	}
	return string(rs)
}

func asciiLower(s string) string {
	b := []byte(s)
	for i, c := range b {
		if c >= 'A' && c <= 'Z' {
			b[i] = c + 32
		}
	}
	return string(b)
}

// startsWithUnicodeLanguageID is V8's JSLocale::StartsWithUnicodeLanguageId: the tag's subtags (split at "-", an empty
// last one dropped) begin with a unicode_language_id, which may be followed by an extension singleton and anything
// after it.
func startsWithUnicodeLanguageID(value string) bool {
	if value == "" {
		return false
	}
	tokens := strings.Split(value, "-")
	if tokens[len(tokens)-1] == "" {
		tokens = tokens[:len(tokens)-1]
	}
	isAlnum := func(s string) bool {
		for i := 0; i < len(s); i++ {
			if !isAlpha(s[i]) && !isDigit(s[i]) {
				return false
			}
		}
		return true
	}
	isSingleton := func(s string) bool { return len(s) == 1 && isAlnum(s) }
	if len(tokens) == 0 || !isLanguage(tokens[0]) {
		return false
	}
	if len(tokens) == 1 {
		return true
	}
	if isSingleton(tokens[1]) {
		return true
	}
	index := 1
	if isScript(tokens[index]) {
		index++
		if index == len(tokens) {
			return true
		}
	}
	if isRegion(tokens[index]) {
		index++
	}
	for index < len(tokens) {
		if isSingleton(tokens[index]) {
			return true
		}
		if !isAlnum(tokens[index]) || !isVariant(tokens[index]) {
			return false
		}
		index++
	}
	return true
}

// ICU's limits on a tag that the grammar allows (measured on Node v25.9.0's ICU 78.2: 179 is accepted and 180
// rejected, 25 accepted and 26 rejected, whatever else the tag holds).
const (
	// maxVariants is the greatest length of a language's variants joined by one separator each: the tag's own, and
	// those of the language of a t extension, each on its own.
	maxVariants = 179
	// maxKeywords is the greatest number of keywords ICU keeps of a tag: the different keys of its u extension, one for
	// the attributes of the u extension, however many, and one for each other extension (t, x and the other
	// singletons). The key va with the type posix is no keyword of a tag without variants (ICU reads it as the variant
	// POSIX there).
	maxKeywords = 25
)

// limits is what ICU's limits are measured on while a tag is parsed.
type limits struct {
	variants    int             // the length of the variants of the language being read, joined
	tooLong     bool            // whether the variants of some language were longer than maxVariants
	hasVariants bool            // whether the tag itself has a variant
	keywords    int             // the keywords so far
	keys        map[string]bool // the keys of the u extension counted so far
}

// variant counts one more variant of the language being read.
func (l *limits) variant(v string) {
	if l.variants > 0 {
		l.variants++
	}
	l.variants += len(v)
	if l.variants > maxVariants {
		l.tooLong = true
	}
}

// key counts a key of the u extension with its type (the type's subtags joined by "-"): a key counts once, and
// va-posix not at all in a tag without variants.
func (l *limits) key(key, typ string) {
	if key == "va" && typ == "posix" && !l.hasVariants {
		return
	}
	if l.keys[key] {
		return
	}
	l.keys[key] = true
	l.keywords++
}

// IsStructurallyValidLanguageTag reports whether ICU parses tag: whether it is a unicode_locale_id of UTS #35
// (case-insensitively, with "-" between subtags) with no duplicate variant and no duplicate singleton, within ICU's
// limits (maxVariants, maxKeywords).
func IsStructurallyValidLanguageTag(tag string) bool {
	if tag == "" {
		return false
	}
	for i := 0; i < len(tag); i++ {
		c := tag[i]
		if !(isAlpha(c) || isDigit(c) || c == '-') {
			return false
		}
	}
	parts := strings.Split(strings.ToLower(tag), "-")
	for _, p := range parts {
		if p == "" {
			return false
		}
	}
	l := &limits{keys: map[string]bool{}}
	i := 0
	// unicode_language_id: language (script)? (region)? (variant)*
	if !isLanguage(parts[i]) {
		return false
	}
	i++
	if i < len(parts) && isScript(parts[i]) {
		i++
	}
	if i < len(parts) && isRegion(parts[i]) {
		i++
	}
	variants := map[string]bool{}
	for i < len(parts) && isVariant(parts[i]) {
		if variants[parts[i]] {
			return false
		}
		variants[parts[i]] = true
		l.variant(parts[i])
		l.hasVariants = true
		i++
	}
	// extensions, then a private use extension
	singletons := map[string]bool{}
	for i < len(parts) {
		s := parts[i]
		if len(s) != 1 {
			return false
		}
		if singletons[s] {
			return false
		}
		singletons[s] = true
		i++
		switch s {
		case "x":
			// pu_extensions: x (sep alphanum{1,8})+
			if i == len(parts) {
				return false
			}
			for ; i < len(parts); i++ {
				if len(parts[i]) > 8 {
					return false
				}
			}
			l.keywords++
		case "u":
			if !uExtension(parts, &i, l) {
				return false
			}
		case "t":
			if !tExtension(parts, &i, l) {
				return false
			}
			l.keywords++
		default:
			// other_extensions: [alphanum-[tTuUxX]] (sep alphanum{2,8})+
			n := 0
			for i < len(parts) && len(parts[i]) >= 2 && len(parts[i]) <= 8 {
				i++
				n++
			}
			if n == 0 {
				return false
			}
			l.keywords++
		}
	}
	return !l.tooLong && l.keywords <= maxKeywords
}

func isAlpha(c byte) bool { return c >= 'a' && c <= 'z' || c >= 'A' && c <= 'Z' }
func isDigit(c byte) bool { return c >= '0' && c <= '9' }

func allAlpha(s string) bool {
	for i := 0; i < len(s); i++ {
		if !isAlpha(s[i]) {
			return false
		}
	}
	return true
}

func allDigit(s string) bool {
	for i := 0; i < len(s); i++ {
		if !isDigit(s[i]) {
			return false
		}
	}
	return true
}

// isLanguage is unicode_language_subtag: alpha{2,3} | alpha{5,8}.
func isLanguage(s string) bool {
	return allAlpha(s) && (len(s) >= 2 && len(s) <= 3 || len(s) >= 5 && len(s) <= 8)
}

// isScript is unicode_script_subtag: alpha{4}.
func isScript(s string) bool { return len(s) == 4 && allAlpha(s) }

// isRegion is unicode_region_subtag: alpha{2} | digit{3}.
func isRegion(s string) bool { return len(s) == 2 && allAlpha(s) || len(s) == 3 && allDigit(s) }

// isVariant is unicode_variant_subtag: alphanum{5,8} | digit alphanum{3}.
func isVariant(s string) bool {
	return len(s) >= 5 && len(s) <= 8 || len(s) == 4 && isDigit(s[0])
}

// uExtension is unicode_locale_extensions after the u: (sep keyword)+ | (sep attribute)+ (sep keyword)*, where
// keyword = key (sep type)?, key = alphanum alpha, type = alphanum{3,8} (sep alphanum{3,8})*, attribute =
// alphanum{3,8}.
func uExtension(parts []string, i *int, l *limits) bool {
	n := 0
	for *i < len(parts) && len(parts[*i]) >= 3 && len(parts[*i]) <= 8 {
		*i++
		n++
	}
	if n > 0 {
		l.keywords++ // the attributes are one keyword
	}
	for *i < len(parts) && len(parts[*i]) == 2 && isAlpha(parts[*i][1]) {
		key := parts[*i]
		*i++
		n++
		first := *i
		for *i < len(parts) && len(parts[*i]) >= 3 && len(parts[*i]) <= 8 {
			*i++
		}
		l.key(key, strings.Join(parts[first:*i], "-"))
	}
	return n > 0
}

// tExtension is transformed_extensions after the t: ((sep tlang (sep tfield)*) | (sep tfield)+), where tlang =
// unicode_language_subtag (sep script)? (sep region)? (sep variant)*, tfield = tkey tvalue, tkey = alpha digit, tvalue
// = alphanum{3,8} (sep alphanum{3,8})*.
func tExtension(parts []string, i *int, l *limits) bool {
	n := 0
	if *i < len(parts) && isLanguage(parts[*i]) {
		*i++
		n++
		if *i < len(parts) && isScript(parts[*i]) {
			*i++
		}
		if *i < len(parts) && isRegion(parts[*i]) {
			*i++
		}
		variants := map[string]bool{}
		l.variants = 0 // this language's variants are measured on their own
		for *i < len(parts) && isVariant(parts[*i]) {
			if variants[parts[*i]] {
				return false
			}
			variants[parts[*i]] = true
			l.variant(parts[*i])
			*i++
		}
	}
	for *i < len(parts) && len(parts[*i]) == 2 && isAlpha(parts[*i][0]) && isDigit(parts[*i][1]) {
		*i++
		m := 0
		for *i < len(parts) && len(parts[*i]) >= 3 && len(parts[*i]) <= 8 {
			*i++
			m++
		}
		if m == 0 {
			return false
		}
		n++
	}
	return n > 0
}

// ---- the case mappings ------------------------------------------------------------------------------------------------

// ToLocaleLowerCase is s.toLocaleLowerCase(locales).
func ToLocaleLowerCase(s string, locales any) string {
	switch lang := Language(locales); lang {
	case "tr", "az":
		return toLowerTurkic(s)
	case "lt":
		return toLowerLithuanian(s)
	}
	return jsvalue.ToLowerCase(s)
}

// ToLocaleUpperCase is s.toLocaleUpperCase(locales).
func ToLocaleUpperCase(s string, locales any) string {
	switch lang := Language(locales); lang {
	case "tr", "az":
		return jsvalue.ToUpperCase(strings.ReplaceAll(s, "i", string(rune(0x130))))
	case "lt":
		return toUpperLithuanian(s)
	case "el":
		return toUpperGreek(s)
	}
	return jsvalue.ToUpperCase(s)
}

// The dot types of ucase.cpp's getDotType.
const (
	noDot = iota
	softDotted
	above
	otherAccent
)

func dotType(c rune) int {
	switch {
	case in(softDottedRanges, c):
		return softDotted
	case in(aboveRanges, c):
		return above
	case in(otherAccentRanges, c):
		return otherAccent
	}
	return noDot
}

// isFollowedByDotAbove: a U+0307 after rs[i], with only other accents between.
func isFollowedByDotAbove(rs []rune, i int) bool {
	for j := i + 1; j < len(rs); j++ {
		if rs[j] == 0x307 {
			return true
		}
		if dotType(rs[j]) != otherAccent {
			return false
		}
	}
	return false
}

// isPrecededByI: an I before rs[i], with only other accents between.
func isPrecededByI(rs []rune, i int) bool {
	for j := i - 1; j >= 0; j-- {
		if rs[j] == 0x49 {
			return true
		}
		if dotType(rs[j]) != otherAccent {
			return false
		}
	}
	return false
}

// isFollowedByMoreAbove: an accent above after rs[i], with only other accents between.
func isFollowedByMoreAbove(rs []rune, i int) bool {
	for j := i + 1; j < len(rs); j++ {
		switch dotType(rs[j]) {
		case above:
			return true
		case otherAccent:
		default:
			return false
		}
	}
	return false
}

// isPrecededBySoftDotted: a soft-dotted character before rs[i], with only other accents between.
func isPrecededBySoftDotted(rs []rune, i int) bool {
	for j := i - 1; j >= 0; j-- {
		switch dotType(rs[j]) {
		case softDotted:
			return true
		case otherAccent:
		default:
			return false
		}
	}
	return false
}

// toLowerTurkic is ucase_toFullLower with UCASE_LOC_TURKISH over a string: İ is i, an I followed by a dot above is i
// (and the dot after an I is dropped), any other I is ı; the rest is mapped as in every language (the characters put
// in place of I and İ map to themselves, and are as cased as they were for the final sigma's context).
func toLowerTurkic(s string) string {
	rs := []rune(s)
	var b strings.Builder
	for i, c := range rs {
		switch {
		case c == 0x130:
			b.WriteRune('i')
		case c == 0x307 && isPrecededByI(rs, i):
		case c == 0x49 && !isFollowedByDotAbove(rs, i):
			b.WriteRune(0x131)
		default:
			b.WriteRune(c)
		}
	}
	return jsvalue.ToLowerCase(b.String())
}

// toLowerLithuanian is ucase_toFullLower with UCASE_LOC_LITHUANIAN over a string: I, J and Į followed by an accent above
// keep their dot (i̇, j̇, į̇), and Ì, Í and Ĩ are i̇ with their accent; the rest is mapped as in every language.
func toLowerLithuanian(s string) string {
	rs := []rune(s)
	var b strings.Builder
	for i, c := range rs {
		switch {
		case (c == 0x49 || c == 0x4a || c == 0x12e) && isFollowedByMoreAbove(rs, i):
			b.WriteString(jsvalue.ToLowerCase(string(c)) + string(rune(0x307)))
		case c == 0xcc:
			b.WriteString("i" + string(rune(0x307)) + string(rune(0x300)))
		case c == 0xcd:
			b.WriteString("i" + string(rune(0x307)) + string(rune(0x301)))
		case c == 0x128:
			b.WriteString("i" + string(rune(0x307)) + string(rune(0x303)))
		default:
			b.WriteRune(c)
		}
	}
	return jsvalue.ToLowerCase(b.String())
}

// toUpperLithuanian is ucase_toFullUpper with UCASE_LOC_LITHUANIAN over a string: a dot above after a soft-dotted
// character (with only other accents between) is dropped; the rest is mapped as in every language.
func toUpperLithuanian(s string) string {
	rs := []rune(s)
	var b strings.Builder
	for i, c := range rs {
		if c == 0x307 && isPrecededBySoftDotted(rs, i) {
			continue
		}
		b.WriteRune(c)
	}
	return jsvalue.ToUpperCase(b.String())
}

// ---- GreekUpper (ustrcase.cpp) ------------------------------------------------------------------------------------------

const (
	upperMask              = 0x3ff
	hasVowel               = 0x1000
	hasYpogegrammeni       = 0x2000
	hasAccent              = 0x4000
	hasDialytika           = 0x8000
	hasCombiningDialytika  = 0x10000
	hasOtherGreekDiacritic = 0x20000

	hasVowelAndAccent             = hasVowel | hasAccent
	hasVowelAndAccentAndDialytika = hasVowelAndAccent | hasDialytika
	hasEitherDialytika            = hasDialytika | hasCombiningDialytika

	afterCased                             = 1
	afterVowelWithCombiningAccent          = 2
	afterVowelWithPrecomposedAccent        = 4
	data2126                        uint32 = 0x03A9 | hasVowel // U+2126 Ohm sign
)

func getLetterData(c rune) uint32 {
	switch {
	case c < 0x370 || 0x2126 < c || (0x3ff < c && c < 0x1f00):
		return 0
	case c <= 0x3ff:
		return uint32(data0370[c-0x370])
	case c <= 0x1fff:
		return uint32(data1F00[c-0x1f00])
	case c == 0x2126:
		return data2126
	}
	return 0
}

func getDiacriticData(c uint16) uint32 {
	switch c {
	case 0x0300, // varia
		0x0301, // tonos = oxia
		0x0342, // perispomeni
		0x0302, // circumflex can look like perispomeni
		0x0303, // tilde can look like perispomeni
		0x0311: // inverted breve can look like perispomeni
		return hasAccent
	case 0x0308: // dialytika = diaeresis
		return hasCombiningDialytika
	case 0x0344: // dialytika tonos
		return hasCombiningDialytika | hasAccent
	case 0x0345: // ypogegrammeni = iota subscript
		return hasYpogegrammeni
	case 0x0304, // macron
		0x0306, // breve
		0x0313, // comma above
		0x0314, // reversed comma above
		0x0343: // koronis
		return hasOtherGreekDiacritic
	}
	return 0
}

// typeOrIgnorable is ucase_getTypeOrIgnorable: whether c is case-ignorable, and whether it is cased.
func typeOrIgnorable(c rune) (ignorable, cased bool) {
	return in(caseIgnorableRanges, c), in(casedRanges, c)
}

// next is U16_NEXT: the code point at s[i] (a lone surrogate as itself) and the index after it.
func next(s []uint16, i int) (rune, int) {
	c := rune(s[i])
	i++
	if utf16.IsSurrogate(c) && c < 0xDC00 && i < len(s) && s[i] >= 0xDC00 && s[i] <= 0xDFFF {
		c = utf16.DecodeRune(c, rune(s[i]))
		i++
	}
	return c, i
}

func isFollowedByCasedLetter(s []uint16, i int) bool {
	for i < len(s) {
		var c rune
		c, i = next(s, i)
		ignorable, cased := typeOrIgnorable(c)
		if ignorable {
			// Case-ignorable, continue with the loop.
		} else if cased {
			return true // Followed by cased letter.
		} else {
			return false // Uncased and not case-ignorable.
		}
	}
	return false // Not followed by cased letter.
}

// toUpperGreek is GreekUpper::toUpper: Greek string uppercasing with a state machine.
func toUpperGreek(str string) string {
	src := utf16.Encode([]rune(str))
	var dest []uint16
	state := uint32(0)
	for i := 0; i < len(src); {
		c, nextIndex := next(src, i)
		nextState := uint32(0)
		ignorable, cased := typeOrIgnorable(c)
		if ignorable {
			// c is case-ignorable
			nextState |= state & afterCased
		} else if cased {
			// c is cased
			nextState |= afterCased
		}
		data := getLetterData(c)
		if data > 0 {
			upper := data & upperMask
			// Add a dialytika to this iota or ypsilon vowel
			// if we removed a tonos from the previous vowel,
			// and that previous vowel did not also have (or gain) a dialytika.
			// Adding one only to the final vowel in a longer sequence
			// (which does not occur in normal writing) would require lookahead.
			// Set the same flag as for preserving an existing dialytika.
			if data&hasVowel != 0 &&
				state&(afterVowelWithPrecomposedAccent|afterVowelWithCombiningAccent) != 0 &&
				(upper == 0x399 || upper == 0x3A5) {
				if state&afterVowelWithPrecomposedAccent != 0 {
					data |= hasDialytika
				} else {
					data |= hasCombiningDialytika
				}
			}
			numYpogegrammeni := 0 // Map each one to a trailing, spacing, capital iota.
			if data&hasYpogegrammeni != 0 {
				numYpogegrammeni = 1
			}
			hasPrecomposedAccent := data&hasAccent != 0
			// Skip combining diacritics after this Greek letter.
			for nextIndex < len(src) {
				diacriticData := getDiacriticData(src[nextIndex])
				if diacriticData != 0 {
					data |= diacriticData
					if diacriticData&hasYpogegrammeni != 0 {
						numYpogegrammeni++
					}
					nextIndex++
				} else {
					break // not a Greek diacritic
				}
			}
			if data&hasVowelAndAccentAndDialytika == hasVowelAndAccent {
				if hasPrecomposedAccent {
					nextState |= afterVowelWithPrecomposedAccent
				} else {
					nextState |= afterVowelWithCombiningAccent
				}
			}
			// Map according to Greek rules.
			addTonos := false
			if upper == 0x397 &&
				data&hasAccent != 0 &&
				numYpogegrammeni == 0 &&
				state&afterCased == 0 &&
				!isFollowedByCasedLetter(src, nextIndex) {
				// Keep disjunctive "or" with (only) a tonos.
				// We use the same "word boundary" conditions as for the Final_Sigma test.
				if hasPrecomposedAccent {
					upper = 0x389 // Preserve the precomposed form.
				} else {
					addTonos = true
				}
			} else if data&hasDialytika != 0 {
				// Preserve a vowel with dialytika in precomposed form if it exists.
				if upper == 0x399 {
					upper = 0x3AA
					data &^= hasEitherDialytika
				} else if upper == 0x3A5 {
					upper = 0x3AB
					data &^= hasEitherDialytika
				}
			}

			dest = append(dest, uint16(upper))
			if data&hasEitherDialytika != 0 {
				dest = append(dest, 0x308) // restore or add a dialytika
			}
			if addTonos {
				dest = append(dest, 0x301)
			}
			for numYpogegrammeni > 0 {
				dest = append(dest, 0x399)
				numYpogegrammeni--
			}
		} else {
			// ucase_toFullUpper(c, nullptr, nullptr, &s, UCASE_LOC_GREEK): the mapping of every language, with no
			// context (a lone surrogate maps to itself)
			if utf16.IsSurrogate(c) {
				dest = append(dest, uint16(c))
			} else {
				dest = append(dest, utf16.Encode([]rune(jsvalue.ToUpperCase(string(c))))...)
			}
		}
		i = nextIndex
		state = nextState
	}
	return string(utf16.Decode(dest))
}
