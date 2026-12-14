package shaper

import "testing"

func TestCellWidth(t *testing.T) {
	cases := []struct {
		name string
		r    rune
		want uint8
	}{
		{"ASCII", 'A', 1},
		{"Space", ' ', 1},
		{"Control", '\n', 0},
		{"ZWNJ", 0x200C, 0},
		{"Fatha", 0x064E, 0},
		{"Quranic", 0x06D6, 0},
		{"ArabicAlef", 0x0627, 1},
		{"LamAlef", 0xFEFB, 1},
		{"Bismillah", 0xFDFD, 1},
		{"CJK", '中', 2},
		{"FullwidthA", 'Ａ', 2},
		{"Emoji", '🚀', 2},
	}
	for _, tc := range cases {
		if got := RuneCellWidth(tc.r); got != tc.want {
			t.Errorf("%s (%U): RuneCellWidth = %d, want %d", tc.name, tc.r, got, tc.want)
		}
	}

	// "سلام" has 4 input runes, but Lam-Alef ligates into 1 cell -> total 3 cells.
	if got := StringCellWidth("سلام"); got != 3 {
		t.Errorf("StringCellWidth(\"سلام\") = %d, want 3", got)
	}
	// "بِسْمِ" has 3 base letters + 3 tashkeel -> total 3 cells.
	if got := StringCellWidth("بِسْمِ"); got != 3 {
		t.Errorf("StringCellWidth(\"بِسْمِ\") = %d, want 3", got)
	}
}
