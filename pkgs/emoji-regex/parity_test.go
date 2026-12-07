package emojiregex

import (
	"testing"

	"github.com/gav4you/npmgo/internal/jsvalue"
	"github.com/gav4you/npmgo/internal/smallutilsspec"
)

// TestParityExports checks the recording of the module's exports, and the source of its RegExp.
func TestParityExports(t *testing.T) {
	_, e := smallutilsspec.Load(t)
	want := []any{[]any{"(module)", "function", 0.0, ""}}
	if !smallutilsspec.Same(want, e.Exports["emoji-regex"]) {
		t.Errorf("recorded %s", e.Exports["emoji-regex"])
	}
	if e.Sources.Emoji != Source {
		t.Errorf("source recorded %q", e.Sources.Emoji)
	}
}

// TestParity runs the recorded calls of emojiRegex (the RegExp described by its source and flags).
func TestParity(t *testing.T) {
	n := smallutilsspec.RunCalls(t, map[string]func(args []any) any{
		"emojiRegex": func([]any) any {
			r := EmojiRegex()
			return &jsvalue.RegExp{Source: r.Source(), Flags: r.Flags()}
		},
	}, nil)
	if n == 0 {
		t.Fatal("no cases")
	}
}

// TestParityPrograms runs the RegExp programs: exec and test with their lastIndex.
func TestParityPrograms(t *testing.T) {
	if smallutilsspec.RunRegex(t, "emoji", func(any) *RegExp { return EmojiRegex() }) == 0 {
		t.Fatal("no cases")
	}
}

// TestParityGroups compares the matches of emojiRegex() in each string of each group: every string of the
// expression's language, their proper prefixes and suffixes that are not in it, and seeded mixtures.
func TestParityGroups(t *testing.T) {
	c, e := smallutilsspec.Load(t)
	for _, g := range e.Emoji {
		var group string
		var want []string
		smallutilsspec.Decode(g[0], &group)
		smallutilsspec.Decode(g[1], &want)
		strings := c.Emoji[group]
		if len(strings) != len(want) {
			t.Fatalf("%s: the recording is not of these cases", group)
		}
		for i, s := range strings {
			if got := smallutilsspec.Matches(EmojiRegex(), s); got != want[i] {
				t.Errorf("%s %d %q: got %s, want %s", group, i, s, got, want[i])
			}
		}
	}
}

// TestParityAlone compares the code points (every one but the surrogates) that the expression matches alone: each
// is matched whole or not at all.
func TestParityAlone(t *testing.T) {
	_, e := smallutilsspec.Load(t)
	got := [][2]int32{}
	re := EmojiRegex()
	for cp := rune(0); cp <= 0x10FFFF; cp++ {
		if cp >= 0xD800 && cp <= 0xDFFF {
			continue
		}
		s := string(cp)
		re.LastIndex = 0
		m := re.Exec(s)
		whole := m != nil && m.Index == 0 && m.Text == s
		if m != nil && !whole {
			t.Fatalf("a match of part of U+%X", cp)
		}
		if whole {
			if n := len(got); n > 0 && got[n-1][1] == cp-1 {
				got[n-1][1] = cp
			} else {
				got = append(got, [2]int32{cp, cp})
			}
		}
	}
	if !smallutilsspec.Same(got, mustJSON(e.EmojiAlone)) {
		t.Errorf("got %v\nwant %v", got, e.EmojiAlone)
	}
}

func mustJSON(v any) []byte { return []byte(smallutilsspec.JSON(v)) }
