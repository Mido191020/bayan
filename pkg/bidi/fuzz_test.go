package bidi

import (
	"testing"
	"unicode/utf8"
)

func FuzzBidi(f *testing.F) {
	f.Add("hello world")
	f.Add("مرحبا بالعالم")
	f.Add("error: فشل الاتصال 123")
	f.Add("\u202Eabc\u202C")
	f.Add("((((((()))))))")

	f.Fuzz(func(t *testing.T, s string) {
		if !utf8.ValidString(s) {
			return
		}
		runes := []rune(s)
		for _, dir := range []Direction{DirAuto, DirLTR, DirRTL} {
			levels, _ := ResolveLevels(runes, dir)
			if len(levels) != len(runes) {
				t.Fatalf("levels len %d != runes len %d", len(levels), len(runes))
			}
			for i, lvl := range levels {
				if lvl > uax9MaxDepth+2 {
					t.Fatalf("level[%d]=%d exceeds UAX #9 max depth", i, lvl)
				}
			}
			idx := ReorderIndices(runes, Options{BaseDir: dir})
			if len(idx) != len(runes) {
				t.Fatalf("indices len %d != runes len %d", len(idx), len(runes))
			}
			// Verify bijection: every logical index 0..n-1 appears exactly once.
			seen := make([]bool, len(runes))
			for _, v := range idx {
				if v < 0 || v >= len(runes) {
					t.Fatalf("index %d out of range [0,%d)", v, len(runes))
				}
				if seen[v] {
					t.Fatalf("duplicate index %d in ReorderIndices", v)
				}
				seen[v] = true
			}
		}
	})
}
