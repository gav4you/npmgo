// Copyright (c) Sindre Sorhus <sindresorhus@gmail.com> (sindresorhus.com). MIT License (see LICENSE).
// Translated to Go by the npmgo contributors from strip-ansi 6.0.1 (index.js).

// Package stripansi is a Go translation of the npm package strip-ansi@6.0.1 (https://github.com/chalk/strip-ansi):
// it strips ANSI escape codes from a string. The original copyright notice and MIT license are preserved in LICENSE.
//
// The package has one build (index.js), which every export condition loads. Its one dependency, ansi-regex@5.0.1, is
// pkgs/ansi-regex.
package stripansi

import ansiregex "github.com/gav4you/npmgo/pkgs/ansi-regex"

// StripAnsi is the original's stripAnsi(string): a string with every match of ansiRegex() replaced by "" (a global
// expression: string.replace replaces each match, from the start), and any other value as it is.
func StripAnsi(value any) any {
	if s, ok := value.(string); ok {
		return ansiregex.AnsiRegex().Regexp().ReplaceAllLiteralString(s, "")
	}
	return value
}
