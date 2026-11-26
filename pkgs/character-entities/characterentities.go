// Copyright (c) 2015 Titus Wormer <tituswormer@gmail.com>. MIT License (see LICENSE).
// Translated to Go by the npmgo contributors from character-entities 2.0.2 (index.js, whose table is generated into
// table.go).

// Package characterentities is a Go translation of the npm package character-entities@2.0.2
// (https://github.com/wooorm/character-entities): the named character references of HTML and the characters each
// stands for. The original copyright notice and MIT license are preserved in LICENSE.
//
// The JavaScript module exports one plain object, characterEntities, which maps 2,125 names (without the & and the
// ;) to their characters: "amp" to "&", "NotEqualTilde" to "≂" followed by U+0338. Being a plain object, it also
// answers to the members of Object.prototype (characterEntities.constructor is a function, and
// characterEntities.hasOwnProperty too); CharacterEntities holds the 2,125 names only, so a reader that checks own
// properties, as decode-named-character-reference does, sees the same names in both.
//
// Every value is a non-empty string of valid Unicode, one or two code points long; tools/gen_entities.cjs writes the
// table from the loaded original and checks that.
package characterentities

// Names lists the names in the order of the original object (Object.keys(characterEntities)), which is the order of
// its source: mostly ASCII order, capitals first, but not quite ("emsp13" and "emsp14" come before "emsp"). It is the
// original's order, not a view of CharacterEntities: a name added to or removed from the map does not change it.
var Names []string

// CharacterEntities maps each name to its characters, like characterEntities[name] for an own property. It can be
// changed, as the JavaScript object can (characterEntities.foo = 'bar', delete characterEntities.amp), and the packages
// that read it, such as decode-named-character-reference, see the change; the map is not safe to change while another
// goroutine reads it. (An entry named "__proto__" is a name like any other here, as it is in JavaScript after
// Object.defineProperty; the JavaScript assignment characterEntities.__proto__ = v adds no name.)
var CharacterEntities map[string]string

func init() {
	Names = make([]string, len(table))
	CharacterEntities = make(map[string]string, len(table))
	for i, e := range table {
		Names[i] = e.name
		CharacterEntities[e.name] = e.value
	}
}
