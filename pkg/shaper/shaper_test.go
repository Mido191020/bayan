package shaper

import "testing"

func TestShapeLogicalCore(t *testing.T) {
	// 1. Standard Arabic word: سلام (salam) -> س (ini) ل (med) ا (fin) -> لا ligature!
	// Wait: س (0633) + ل (0644) + ا (0627) + م (0645)
	// س joins next (Lam) -> initial 0xFEB3
	// ل joins prev (Seen) + Alef -> Final Lam-Alef 0xFEFC, LogIndex = 1
	// م is isolated 0xFEE1, LogIndex = 3
	in := []rune("سلام")
	got := ShapeLogical(in)
	wantRunes := []rune{0xFEB3, 0xFEFC, 0xFEE1}
	wantIdx := []int{0, 1, 3}
	if len(got) != len(wantRunes) {
		t.Fatalf("len = %d, want %d (%+v)", len(got), len(wantRunes), got)
	}
	for i := range wantRunes {
		if got[i].Rune != wantRunes[i] || got[i].LogIndex != wantIdx[i] {
			t.Errorf("glyph[%d] = (%U, idx=%d), want (%U, idx=%d)", i, got[i].Rune, got[i].LogIndex, wantRunes[i], wantIdx[i])
		}
	}

	// 2. ZWNJ breaks joining: می + ZWNJ + خواهم
	zwnjIn := []rune{0x0645, 0x06CC, 0x200C, 0x062E}
	zwnjGot := ShapeLogical(zwnjIn)
	// م initial (FEE3), ی final (FBFD), خ isolated (FEA5)
	if len(zwnjGot) != 3 {
		t.Fatalf("zwnj len = %d, want 3", len(zwnjGot))
	}
	if zwnjGot[0].Rune != 0xFEE3 || zwnjGot[1].Rune != 0xFBFD || zwnjGot[2].Rune != 0xFEA5 {
		t.Errorf("zwnj got %U %U %U, want FEE3 FBFD FEA5", zwnjGot[0].Rune, zwnjGot[1].Rune, zwnjGot[2].Rune)
	}

	// 3. ZWJ forces joining: ب + ZWJ -> ب initial (FE91)
	zwjGot := ShapeLogical([]rune{0x0628, 0x200D})
	if len(zwjGot) != 1 || zwjGot[0].Rune != 0xFE91 {
		t.Errorf("zwj got %+v, want FE91", zwjGot)
	}
}

func TestTashkeelAndFDFD(t *testing.T) {
	// 1. بِسْمِ -> ب (ini) + ِ (0) + س (med) + ْ (0) + م (fin) + ِ (0)
	in := []rune("بِسْمِ")
	got := ShapeLogical(in)
	if len(got) != 6 {
		t.Fatalf("len = %d, want 6", len(got))
	}
	// Check bases are shaped despite intervening tashkeel
	if got[0].Rune != 0xFE91 || got[0].CellWidth != 1 {
		t.Errorf("got[0] = %+v, want FE91 w=1", got[0])
	}
	if got[1].Rune != 0x0650 || got[1].CellWidth != 0 || got[1].LogIndex != 1 {
		t.Errorf("got[1] = %+v, want 0650 w=0 idx=1", got[1])
	}
	if got[2].Rune != 0xFEB4 || got[2].CellWidth != 1 {
		t.Errorf("got[2] = %+v, want FEB4 w=1", got[2])
	}
	if got[3].Rune != 0x0652 || got[3].CellWidth != 0 || got[3].LogIndex != 3 {
		t.Errorf("got[3] = %+v, want 0652 w=0 idx=3", got[3])
	}
	if got[4].Rune != 0xFEE2 || got[4].CellWidth != 1 {
		t.Errorf("got[4] = %+v, want FEE2 w=1", got[4])
	}
	if got[5].Rune != 0x0650 || got[5].CellWidth != 0 || got[5].LogIndex != 5 {
		t.Errorf("got[5] = %+v, want 0650 w=0 idx=5", got[5])
	}

	// 2. Lam + Fatha + Alef -> Lam-Alef (FEFB) + Fatha (064E, w=0)
	laIn := []rune{0x0644, 0x064E, 0x0627}
	laGot := ShapeLogical(laIn)
	if len(laGot) != 2 {
		t.Fatalf("Lam+Fatha+Alef len = %d, want 2", len(laGot))
	}
	if laGot[0].Rune != 0xFEFB || laGot[0].LogIndex != 0 || laGot[0].CellWidth != 1 {
		t.Errorf("laGot[0] = %+v, want FEFB idx=0 w=1", laGot[0])
	}
	if laGot[1].Rune != 0x064E || laGot[1].LogIndex != 1 || laGot[1].CellWidth != 0 {
		t.Errorf("laGot[1] = %+v, want 064E idx=1 w=0", laGot[1])
	}

	// 3. Quranic marks (U+06D6..U+06ED Mn marks) -> CellWidth = 0 and do not break joining
	qIn := []rune{0x0644, 0x06D6, 0x0647} // ل + ۖ + ه
	qGot := ShapeLogical(qIn)
	if len(qGot) != 3 {
		t.Fatalf("quranic len = %d, want 3", len(qGot))
	}
	if qGot[0].Rune != 0xFEDF || qGot[1].CellWidth != 0 || qGot[2].Rune != 0xFEEA {
		t.Errorf("quranic got %+v, want FEDF, w=0, FEEA", qGot)
	}

	// 4. U+FDFD (﷽) guard: atomic, never decomposed, CellWidth=1
	fdfdGot := ShapeLogical([]rune{0xFDFD})
	if len(fdfdGot) != 1 || fdfdGot[0].Rune != 0xFDFD || fdfdGot[0].CellWidth != 1 {
		t.Errorf("U+FDFD got %+v, want FDFD w=1", fdfdGot)
	}
}

func TestShaperGoldenLanguages(t *testing.T) {
	cases := []struct {
		name string
		in   string
		want []rune
	}{
		{
			name: "Arabic_Marhaba",
			in:   "مرحبا",
			want: []rune{0xFEE3, 0xFEAE, 0xFEA3, 0xFE92, 0xFE8E},
		},
		{
			name: "Arabic_LamAlef_Variants",
			in:   "لألإلآ",
			want: []rune{0xFEF7, 0xFEF9, 0xFEF5},
		},
		{
			name: "Arabic_Tatweel",
			in:   "بـب",
			want: []rune{0xFE91, 0x0640, 0xFE90},
		},
		{
			name: "Persian_Pezhuhesh",
			in:   "پژوهش",
			want: []rune{0xFB58, 0xFB8B, 0xFEED, 0xFEEB, 0xFEB6},
		},
		{
			name: "Persian_GachPazh",
			in:   "گچ‌پژ",
			want: []rune{0xFB94, 0xFB7B, 0xFB58, 0xFB8B},
		},
		{
			name: "Urdu_Ke",
			in:   "کے",
			want: []rune{0xFB90, 0xFBAF},
		},
		{
			name: "Urdu_Pakistan",
			in:   "پاکستان",
			want: []rune{0xFB58, 0xFE8E, 0xFB90, 0xFEB4, 0xFE98, 0xFE8E, 0xFEE5},
		},
		{
			name: "Kurdish_Kurdi",
			in:   "کوردی",
			want: []rune{0xFB90, 0xFEEE, 0xFEAD, 0xFEA9, 0xFBFC},
		},
		{
			name: "Mixed_ASCII_Arabic",
			in:   "go سلام!",
			want: []rune{'g', 'o', ' ', 0xFEB3, 0xFEFC, 0xFEE1, '!'},
		},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			got := ShapeLogical([]rune(tc.in))
			if len(got) != len(tc.want) {
				t.Fatalf("len = %d, want %d (%+v)", len(got), len(tc.want), got)
			}
			for i, w := range tc.want {
				if got[i].Rune != w {
					t.Errorf("glyph[%d] = %U, want %U", i, got[i].Rune, w)
				}
			}
		})
	}
}

func FuzzShaper(f *testing.F) {
	seeds := []string{
		"",
		"ASCII only",
		"مرحبا بالعالم",
		"بِسْمِ اللَّهِ الرَّحْمَٰنِ الرَّحِيمِ",
		"پژوهش‌های فارسی گچ‌پژ",
		"پاکستان کے اردو",
		"کوردی سۆرانی",
		"لألإلآلا",
		"﷽",
		"\u200C\u200D\u0644\u064E\u0627",
		"Hello 🚀 مرحبا 中",
	}
	for _, s := range seeds {
		f.Add([]byte(s))
	}

	f.Fuzz(func(t *testing.T, data []byte) {
		runes := []rune(string(data))
		glyphs := ShapeLogical(runes)

		prevIdx := -1
		for _, g := range glyphs {
			if g.LogIndex < 0 || g.LogIndex >= len(runes) {
				t.Fatalf("LogIndex %d out of bounds [0, %d)", g.LogIndex, len(runes))
			}
			if g.LogIndex <= prevIdx {
				t.Fatalf("LogIndex not strictly increasing: prev=%d curr=%d", prevIdx, g.LogIndex)
			}
			prevIdx = g.LogIndex
			if g.CellWidth > 2 {
				t.Fatalf("CellWidth %d > 2 for %U", g.CellWidth, g.Rune)
			}
		}

		// Width consistency
		w := GlyphsCellWidth(glyphs)
		if w < 0 {
			t.Fatalf("negative total width %d", w)
		}
	})
}
