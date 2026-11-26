// Copyright (c) Titus Wormer <tituswormer@gmail.com>. MIT License (see LICENSE).
// Translated to Go by the npmgo contributors from decode-named-character-reference 1.3.0 (index.js).

// Package decodenamedcharacterreference is a Go translation of the npm package
// decode-named-character-reference@1.3.0 (https://github.com/wooorm/decode-named-character-reference): it decodes one
// named character reference of HTML, given without the & and the ; ("amp", "notin"). The original copyright notice
// and MIT license are preserved in LICENSE.
//
// It is translated from index.js, the build that Node and every export condition but "browser" load. The "browser"
// build (index.dom.js) asks the browser's HTML parser instead, through a DOM element's innerHTML, and is not ported:
// there is no DOM here. The two builds can answer differently: the browser's parser also decodes a numeric reference
// such as "#123" (to "{"), which index.js, and so this package, decodes to false, although the original's doc comment
// gives "#123" and "#x123" as examples of its input.
package decodenamedcharacterreference

import characterentities "github.com/gav4you/npmgo/pkgs/character-entities"

// DecodeNamedCharacterReference is decodeNamedCharacterReference(value): the characters the name value stands for,
// and true, if value is an own property of character-entities' characterEntities object; "" and false (JavaScript's
// false) otherwise. The name is matched exactly: "AMP" and "amp" are both names, "Amp" is not, and "amp;" is not.
// Names of Object.prototype's members ("constructor", "toString", "__proto__") are not own properties, so they
// decode to false, as in JavaScript.
//
// The lookup reads characterentities.CharacterEntities when it runs, as the original reads the object, so a name
// added to or removed from that map is decoded accordingly.
func DecodeNamedCharacterReference(value string) (string, bool) {
	characters, ok := characterentities.CharacterEntities[value]
	return characters, ok
}
