package shaper

// RuneCellWidth returns the terminal cell width of r:
//   - 0 for combining marks (Tashkeel, Quranic Mn marks), format controls, and C0/C1 controls
//   - 1 for standard characters including Arabic, Persian, Urdu, Lam-Alef (U+FEF5..U+FEFC), and U+FDFD
//   - 2 for East Asian Wide/Fullwidth characters and wide emoji
func RuneCellWidth(r rune) uint8 {
	// Fast-path ASCII printable
	if r >= 0x20 && r <= 0x7E {
		return 1
	}
	// C0/C1 control characters
	if r < 0x20 || (r >= 0x7F && r < 0xA0) {
		return 0
	}
	// Explicit zero-width format / joining controls / variation selectors
	switch {
	case r == 0x200B || r == 0x200C || r == 0x200D || r == 0x200E || r == 0x200F:
		return 0
	case r >= 0x202A && r <= 0x202E:
		return 0
	case r >= 0x2060 && r <= 0x206F:
		return 0
	case r == 0x061C || r == 0xFEFF:
		return 0
	case r >= 0xFE00 && r <= 0xFE0F:
		return 0
	case r >= 0xE0100 && r <= 0xE01EF:
		return 0
	}
	// Visible Arabic Cf signs (End of Ayah, Arabic Number Sign) occupy 1 cell
	if r == 0x06DD || r == 0x0600 {
		return 1
	}
	// Hangul Jamo medial vowels & trailing consonants are zero-width
	if (r >= 0x1160 && r <= 0x11FF) || (r >= 0xD7B0 && r <= 0xD7FF) {
		return 0
	}
	// Transparent combining marks (Mn, Me, Cf) from UCD table
	if GetJoiningType(r) == JoinT {
		return 0
	}
	// Lam-Alef ligatures & U+FDFD are explicitly 1 terminal cell
	if (r >= 0xFEF5 && r <= 0xFEFC) || r == 0xFDFD {
		return 1
	}
	// East Asian Wide / Fullwidth & wide emoji
	if isWideRune(r) {
		return 2
	}
	return 1
}

// GlyphsCellWidth returns the total terminal cell width of a shaped glyph slice.
func GlyphsCellWidth(glyphs []ShapedGlyph) int {
	total := 0
	for _, g := range glyphs {
		total += int(g.CellWidth)
	}
	return total
}

// StringCellWidth returns the total terminal cell width of s after logical shaping.
func StringCellWidth(s string) int {
	return GlyphsCellWidth(ShapeLogical([]rune(s)))
}

func isWideRune(r rune) bool {
	if r < 0x1100 {
		return false
	}
	return (r >= 0x1100 && r <= 0x115F) ||
		r == 0x2329 || r == 0x232A ||
		r == 0x2B50 ||
		(r >= 0x2E80 && r <= 0x303E) ||
		(r >= 0x3040 && r <= 0xA4CF) ||
		(r >= 0xAC00 && r <= 0xD7A3) ||
		(r >= 0xF900 && r <= 0xFAFF) ||
		(r >= 0xFE10 && r <= 0xFE19) ||
		(r >= 0xFE30 && r <= 0xFE6F) ||
		(r >= 0xFF01 && r <= 0xFF60) ||
		(r >= 0xFFE0 && r <= 0xFFE6) ||
		(r >= 0x1F1E6 && r <= 0x1F1FF) ||
		(r >= 0x1F300 && r <= 0x1F64F) ||
		(r >= 0x1F680 && r <= 0x1F6FF) ||
		(r >= 0x1F7E0 && r <= 0x1F7EB) ||
		(r >= 0x1F900 && r <= 0x1FAFF) ||
		r == 0x2615 || r == 0x26A1 || r == 0x26BD || r == 0x26BE || r == 0x26D4 || r == 0x2705 || r == 0x274C ||
		r == 0x274E || r == 0x2757 || r == 0x23F0 || r == 0x23F3 ||
		(r >= 0x20000 && r <= 0x2FFFD) ||
		(r >= 0x30000 && r <= 0x3FFFD)
}
