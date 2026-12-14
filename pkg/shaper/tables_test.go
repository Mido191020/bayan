package shaper

import "testing"

func TestGeneratedTables(t *testing.T) {
	cases := []struct {
		r    rune
		want JoiningType
	}{
		{'A', JoinU},
		{0x0627, JoinR}, // ALEF
		{0x0644, JoinD}, // LAM
		{0x0640, JoinC}, // TATWEEL
		{0x064E, JoinT}, // FATHA
		{0x067E, JoinD}, // PEH
		{0x0686, JoinD}, // TCHEH
		{0x0698, JoinR}, // JEH
		{0x06A9, JoinD}, // KEHEH
		{0x06AF, JoinD}, // GAF
		{0x06CC, JoinD}, // FARSI YEH
		{0x06D2, JoinR}, // YEH BARREE
		{0x200C, JoinU}, // ZWNJ
		{0x200D, JoinC}, // ZWJ
	}
	for _, tc := range cases {
		if got := GetJoiningType(tc.r); got != tc.want {
			t.Errorf("GetJoiningType(%U) = %d, want %d", tc.r, got, tc.want)
		}
	}

	// Verify Persian/Urdu Forms-A
	persian := []rune{0x067E, 0x0686, 0x06A9, 0x06AF, 0x06CC}
	for _, r := range persian {
		f := arabicForms[r-0x0600]
		if f[0] == 0 || f[1] == 0 || f[2] == 0 || f[3] == 0 {
			t.Errorf("expected all 4 forms for %U, got %+v", r, f)
		}
	}
	// Right-joining Persian/Urdu: ژ (0x0698), ے (0x06D2)
	for _, r := range []rune{0x0698, 0x06D2} {
		f := arabicForms[r-0x0600]
		if f[0] == 0 || f[1] == 0 {
			t.Errorf("expected iso+final forms for %U, got %+v", r, f)
		}
	}
	// Lam-Alef ligatures
	for _, alef := range []rune{0x0622, 0x0623, 0x0625, 0x0627} {
		la := lamAlefLigatures[alef-0x0600]
		if la[0] == 0 || la[1] == 0 {
			t.Errorf("expected Lam-Alef ligature for %U, got %+v", alef, la)
		}
	}
}
