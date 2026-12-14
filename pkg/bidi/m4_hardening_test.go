package bidi

import (
	"reflect"
	"strings"
	"testing"
)

func TestRuleL4_ApplyMirroring(t *testing.T) {
	runes := []rune("مرحبا (test)")
	levels, _ := ResolveLevels(runes, DirRTL)
	mirrored := ApplyL4Mirroring(runes, levels)
	// '(' and ')' at odd level must be mirrored
	if mirrored[6] != ')' || mirrored[11] != '(' {
		t.Fatalf("expected mirrored parens at odd level, got %q", string(mirrored))
	}
}

func TestClassB_ParagraphSplitting(t *testing.T) {
	// Paragraph 1 ("123") has no strong chars -> LTR (level 0).
	// Paragraph 2 ("مرحبا") has RTL -> RTL (level 1).
	runes := []rune("123\nمرحبا")
	levels, _ := ResolveLevels(runes, DirAuto)
	// '1','2','3' must stay level 0, not inherit level 1 from paragraph 2!
	if levels[0] != 0 || levels[1] != 0 || levels[2] != 0 {
		t.Fatalf("paragraph 1 levels = %v, want [0 0 0 ...]", levels)
	}
	// '\n' (ClassB) must keep paragraph 1 level 0 so L2 does not reverse across '\n'
	if levels[3] != 0 {
		t.Fatalf("ClassB level = %d, want 0", levels[3])
	}
	order := ReorderIndices(runes, Options{BaseDir: DirAuto})
	// First 4 visual indices must stay [0,1,2,3] (not reversed across paragraph boundary)
	if !reflect.DeepEqual(order[:4], []int{0, 1, 2, 3}) {
		t.Fatalf("order[:4] = %v, want [0 1 2 3] (cross-paragraph reversal!)", order[:4])
	}
}

func TestIsolateTech_UnixPaths(t *testing.T) {
	runes := []rune("افتح /usr/local/bin/bayan الآن")
	order := ReorderIndices(runes, Options{BaseDir: DirRTL, IsolateTech: true})
	var visual []rune
	for _, idx := range order {
		visual = append(visual, runes[idx])
	}
	got := string(visual)
	if !containsSubstring(got, "/usr/local/bin/bayan") {
		t.Fatalf("Unix path was broken in RTL reordering: %q", got)
	}
}

func containsSubstring(s, sub string) bool {
	return len(s) >= len(sub) && stringContains(s, sub)
}

func stringContains(s, sub string) bool {
	for i := 0; i+len(sub) <= len(s); i++ {
		if s[i:i+len(sub)] == sub {
			return true
		}
	}
	return false
}

func TestReorderIndices_MultiParagraphRTLPreservesParagraphOrder(t *testing.T) {
	runes := []rune("أب\nجد")
	order := ReorderIndices(runes, Options{})
	var got strings.Builder
	for _, idx := range order {
		got.WriteRune(runes[idx])
	}
	want := "بأ\nدج"
	if got.String() != want {
		t.Fatalf("multi-paragraph RTL reorder = %q, want %q", got.String(), want)
	}
}
