// Copyright (c) 2021-2024 Oleksii Raspopov, Kostiantyn Denysov, Anton Verinov. ISC License (see LICENSE).
// Translated to Go by the npmgo contributors from picocolors 1.1.1 (picocolors.js).

// Package picocolors is a Go translation of the npm package picocolors@1.1.1
// (https://github.com/alexeyraspopov/picocolors, its Node build, picocolors.js): terminal output formatting with ANSI
// colours. The original copyright notice and ISC license are preserved in LICENSE.
//
// The JavaScript module inspects the process when it is loaded: process.env (NO_COLOR, FORCE_COLOR, TERM and CI),
// process.argv (--no-color and --color), process.platform and process.stdout.isTTY. Here that state is an explicit Env,
// and Load is the module body as a pure function of it; Default is the module loaded for this process (ProcessEnv)
// when the package is initialised.
//
// Not modelled: a process object that is missing or whose argv or env is missing (the original's `process || {}` and
// `p.argv || []`, which Node never needs), the stream that reading process.stdout creates, and process.argv's first
// two entries, which are Node's path and the script's in Node and os.Args[0] here (only the entries "--no-color" and
// "--color" are read). The package's "browser" field maps picocolors.js to picocolors.browser.js for bundlers, which
// Node does not read: that build (every formatter String, isColorSupported false, createColors ignoring its argument)
// is not ported.
package picocolors

import (
	"os"
	"runtime"
	"slices"
	"strings"
	"unicode/utf8"

	"golang.org/x/term"

	"github.com/gav4you/npmgo/internal/jsop"
	"github.com/gav4you/npmgo/internal/jsvalue"
)

type (
	// Undefined is JavaScript's undefined.
	Undefined = jsvalue.Undefined
	// TypeError is JavaScript's TypeError, which a formatter panics with where V8 throws one.
	TypeError = jsvalue.TypeError
)

// Env is the process state picocolors reads when it is loaded.
type Env struct {
	// Argv is process.argv, where the entries "--no-color" and "--color" are looked for.
	Argv []string
	// Env is process.env: an absent name is undefined, and an empty value is as falsy as undefined.
	Env map[string]string
	// Platform is process.platform: "win32", "linux", "darwin", …
	Platform string
	// StdoutTTY is process.stdout.isTTY.
	StdoutTTY bool
}

// ProcessEnv reads this process's state: os.Args, the environment (with the names upper-cased on Windows, where
// Node's process.env ignores their case), runtime.GOOS as a Node platform name and whether stdout is a terminal.
func ProcessEnv() Env {
	return Env{
		Argv:      os.Args,
		Env:       environment(os.Environ(), runtime.GOOS),
		Platform:  platform(runtime.GOOS),
		StdoutTTY: term.IsTerminal(int(os.Stdout.Fd())),
	}
}

// environment is process.env of a process on goos whose environment strings are environ ("NAME=value", the value
// after the first =): on Windows the names are upper-cased, and of two names that differ in case only the first is
// read.
func environment(environ []string, goos string) map[string]string {
	env := map[string]string{}
	for _, kv := range environ {
		k, v, _ := strings.Cut(kv, "=")
		if goos == "windows" {
			k = strings.ToUpper(k)
		}
		if _, dup := env[k]; !dup {
			env[k] = v
		}
	}
	return env
}

// platform maps runtime.GOOS to process.platform.
func platform(goos string) string {
	switch goos {
	case "windows":
		return "win32"
	case "solaris", "illumos":
		return "sunos"
	}
	return goos
}

// Formatter is one of the functions of a Colors: it wraps its input's string in an opening and a closing code.
type Formatter func(input any) string

// Colors is what createColors returns: isColorSupported and the 41 formatters, in the original's order.
type Colors struct {
	// IsColorSupported is the value createColors was given (or the module's isColorSupported, when it was given
	// none): any value, as the original keeps it as it is.
	IsColorSupported any

	Reset, Bold, Dim, Italic, Underline, Inverse, Hidden, Strikethrough                                   Formatter
	Black, Red, Green, Yellow, Blue, Magenta, Cyan, White, Gray                                           Formatter
	BgBlack, BgRed, BgGreen, BgYellow, BgBlue, BgMagenta, BgCyan, BgWhite                                 Formatter
	BlackBright, RedBright, GreenBright, YellowBright, BlueBright, MagentaBright, CyanBright, WhiteBright Formatter
	BgBlackBright, BgRedBright, BgGreenBright, BgYellowBright                                             Formatter
	BgBlueBright, BgMagentaBright, BgCyanBright, BgWhiteBright                                            Formatter
}

// Names is the keys of a Colors in the original's order: isColorSupported, then the formatters.
var Names = []string{"isColorSupported",
	"reset", "bold", "dim", "italic", "underline", "inverse", "hidden", "strikethrough",
	"black", "red", "green", "yellow", "blue", "magenta", "cyan", "white", "gray",
	"bgBlack", "bgRed", "bgGreen", "bgYellow", "bgBlue", "bgMagenta", "bgCyan", "bgWhite",
	"blackBright", "redBright", "greenBright", "yellowBright", "blueBright", "magentaBright", "cyanBright", "whiteBright",
	"bgBlackBright", "bgRedBright", "bgGreenBright", "bgYellowBright", "bgBlueBright", "bgMagentaBright", "bgCyanBright",
	"bgWhiteBright"}

// Get is the property of c named name (one of Names): IsColorSupported or a Formatter; any other name is undefined.
func (c *Colors) Get(name string) any {
	if name == "isColorSupported" {
		return c.IsColorSupported
	}
	if f, ok := c.formatters()[name]; ok {
		return f
	}
	return Undefined{}
}

func (c *Colors) formatters() map[string]Formatter {
	return map[string]Formatter{
		"reset": c.Reset, "bold": c.Bold, "dim": c.Dim, "italic": c.Italic, "underline": c.Underline,
		"inverse": c.Inverse, "hidden": c.Hidden, "strikethrough": c.Strikethrough,
		"black": c.Black, "red": c.Red, "green": c.Green, "yellow": c.Yellow, "blue": c.Blue, "magenta": c.Magenta,
		"cyan": c.Cyan, "white": c.White, "gray": c.Gray,
		"bgBlack": c.BgBlack, "bgRed": c.BgRed, "bgGreen": c.BgGreen, "bgYellow": c.BgYellow, "bgBlue": c.BgBlue,
		"bgMagenta": c.BgMagenta, "bgCyan": c.BgCyan, "bgWhite": c.BgWhite,
		"blackBright": c.BlackBright, "redBright": c.RedBright, "greenBright": c.GreenBright,
		"yellowBright": c.YellowBright, "blueBright": c.BlueBright, "magentaBright": c.MagentaBright,
		"cyanBright": c.CyanBright, "whiteBright": c.WhiteBright,
		"bgBlackBright": c.BgBlackBright, "bgRedBright": c.BgRedBright, "bgGreenBright": c.BgGreenBright,
		"bgYellowBright": c.BgYellowBright, "bgBlueBright": c.BgBlueBright, "bgMagentaBright": c.BgMagentaBright,
		"bgCyanBright": c.BgCyanBright, "bgWhiteBright": c.BgWhiteBright,
	}
}

// Module is what require('picocolors') evaluates to in one environment: the Colors of createColors(), with the
// module's createColors.
type Module struct {
	*Colors
	isColorSupported bool
}

// Load evaluates the module body for env: its isColorSupported, and createColors() as the module's exports.
func Load(env Env) *Module {
	argv, e := env.Argv, env.Env
	isColorSupported :=
		!(e["NO_COLOR"] != "" || slices.Contains(argv, "--no-color")) &&
			(e["FORCE_COLOR"] != "" || slices.Contains(argv, "--color") || env.Platform == "win32" ||
				(env.StdoutTTY && e["TERM"] != "dumb") || e["CI"] != "")
	m := &Module{isColorSupported: isColorSupported}
	m.Colors = m.CreateColors()
	return m
}

// Default is require('picocolors') for this process (ProcessEnv when the package is initialised).
var Default = Load(ProcessEnv())

// CreateColors is Default's createColors (see Module.CreateColors).
func CreateColors(enabled ...any) *Colors { return Default.CreateColors(enabled...) }

// formatter is the original's formatter(open, close, replace = open): a function of input that gives open, input's
// string with each close in it after open's length replaced by replace, and close.
func formatter(open, close, replace string) Formatter {
	return func(input any) string {
		str := jsop.Add("", input).(string)
		index := indexFrom(str, close, len(open)) // open is ASCII: its length in code units is its length in bytes
		if index != -1 {
			return open + replaceClose(str, close, replace, index) + close
		}
		return open + str + close
	}
}

// replaceClose is the original's replaceClose(string, close, replace, index): string with every close from index on
// replaced by replace. index and cursor are byte offsets here: close is ASCII, so each one found is where the
// original's search in code units finds it.
func replaceClose(str, close, replace string, index int) string {
	result, cursor := "", 0
	for {
		result += str[cursor:index] + replace
		cursor = index + len(close)
		index = strings.Index(str[cursor:], close)
		if index == -1 {
			break
		}
		index += cursor
	}
	return result + str[cursor:]
}

// indexFrom is str.indexOf(search, position) for an ASCII search, as a byte offset (-1 when there is none): the search
// starts at the first character at or after code unit position (a position between the two halves of an astral
// character, where the original starts, finds nothing there that starts with an ASCII character).
func indexFrom(str, search string, position int) int {
	start, units := 0, 0
	for start < len(str) && units < position {
		c, size := utf8.DecodeRuneInString(str[start:])
		start += size
		units++
		if c > 0xFFFF {
			units++
		}
	}
	i := strings.Index(str[start:], search)
	if i == -1 {
		return -1
	}
	return start + i
}

// stringFormatter is the formatter of disabled colours: String itself (a symbol is "Symbol(description)").
func stringFormatter(input any) string { return jsvalue.String(input) }

// CreateColors is the original's createColors(enabled = isColorSupported): the formatters, which add the codes when
// enabled is truthy and are String otherwise, and isColorSupported, enabled as it is. An absent or undefined enabled is
// the module's isColorSupported; arguments after the first are ignored.
func (m *Module) CreateColors(enabled ...any) *Colors {
	var on any = Undefined{}
	if len(enabled) > 0 {
		on = enabled[0]
	}
	if jsvalue.IsUndefined(on) {
		on = m.isColorSupported
	}
	f := func(open, close string, replace ...string) Formatter {
		if !jsvalue.Truthy(on) {
			return stringFormatter
		}
		r := open
		if len(replace) > 0 {
			r = replace[0]
		}
		return formatter(open, close, r)
	}
	return &Colors{
		IsColorSupported: on,
		Reset:            f("\x1b[0m", "\x1b[0m"),
		Bold:             f("\x1b[1m", "\x1b[22m", "\x1b[22m\x1b[1m"),
		Dim:              f("\x1b[2m", "\x1b[22m", "\x1b[22m\x1b[2m"),
		Italic:           f("\x1b[3m", "\x1b[23m"),
		Underline:        f("\x1b[4m", "\x1b[24m"),
		Inverse:          f("\x1b[7m", "\x1b[27m"),
		Hidden:           f("\x1b[8m", "\x1b[28m"),
		Strikethrough:    f("\x1b[9m", "\x1b[29m"),

		Black:   f("\x1b[30m", "\x1b[39m"),
		Red:     f("\x1b[31m", "\x1b[39m"),
		Green:   f("\x1b[32m", "\x1b[39m"),
		Yellow:  f("\x1b[33m", "\x1b[39m"),
		Blue:    f("\x1b[34m", "\x1b[39m"),
		Magenta: f("\x1b[35m", "\x1b[39m"),
		Cyan:    f("\x1b[36m", "\x1b[39m"),
		White:   f("\x1b[37m", "\x1b[39m"),
		Gray:    f("\x1b[90m", "\x1b[39m"),

		BgBlack:   f("\x1b[40m", "\x1b[49m"),
		BgRed:     f("\x1b[41m", "\x1b[49m"),
		BgGreen:   f("\x1b[42m", "\x1b[49m"),
		BgYellow:  f("\x1b[43m", "\x1b[49m"),
		BgBlue:    f("\x1b[44m", "\x1b[49m"),
		BgMagenta: f("\x1b[45m", "\x1b[49m"),
		BgCyan:    f("\x1b[46m", "\x1b[49m"),
		BgWhite:   f("\x1b[47m", "\x1b[49m"),

		BlackBright:   f("\x1b[90m", "\x1b[39m"),
		RedBright:     f("\x1b[91m", "\x1b[39m"),
		GreenBright:   f("\x1b[92m", "\x1b[39m"),
		YellowBright:  f("\x1b[93m", "\x1b[39m"),
		BlueBright:    f("\x1b[94m", "\x1b[39m"),
		MagentaBright: f("\x1b[95m", "\x1b[39m"),
		CyanBright:    f("\x1b[96m", "\x1b[39m"),
		WhiteBright:   f("\x1b[97m", "\x1b[39m"),

		BgBlackBright:   f("\x1b[100m", "\x1b[49m"),
		BgRedBright:     f("\x1b[101m", "\x1b[49m"),
		BgGreenBright:   f("\x1b[102m", "\x1b[49m"),
		BgYellowBright:  f("\x1b[103m", "\x1b[49m"),
		BgBlueBright:    f("\x1b[104m", "\x1b[49m"),
		BgMagentaBright: f("\x1b[105m", "\x1b[49m"),
		BgCyanBright:    f("\x1b[106m", "\x1b[49m"),
		BgWhiteBright:   f("\x1b[107m", "\x1b[49m"),
	}
}
