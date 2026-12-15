package shaper

//go:generate go run gen_shaping.go

// ShapedGlyph represents a single shaped output glyph mapped back to its
// logical input rune index.
type ShapedGlyph struct {
	Rune      rune
	LogIndex  int   // Maps back to input rune/StyledRune (Lam-Alef maps to Lam's index)
	CellWidth uint8 // 0 for tashkeel/combining, 1 for standard, 2 for wide
}

// ShapeLogical performs contextual Arabic/Persian/Urdu/Kurdish shaping on
// logical-order runes, handling ZWNJ/ZWJ, Lam-Alef ligatures, combining marks,
// and special ligature guards (e.g. U+FDFD).
//
// Must be called BEFORE UAX #9 L2 visual reordering.
func ShapeLogical(runes []rune) []ShapedGlyph {
	n := len(runes)
	if n == 0 {
		return nil
	}

	out := make([]ShapedGlyph, 0, n)
	skipIdx := -1

	// Precompute next non-transparent index for O(n) forward lookup.
	nextNonT := make([]int, n)
	lastNonT := -1
	for i := n - 1; i >= 0; i-- {
		nextNonT[i] = lastNonT
		if GetJoiningType(runes[i]) != JoinT {
			lastNonT = i
		}
	}

	prevJT := JoinU

	for i := 0; i < n; i++ {
		if i == skipIdx {
			continue
		}
		r := runes[i]

		// U+FDFD (﷽) guard: never decompose or reshape; treat as 1-cell atomic glyph.
		if r == 0xFDFD {
			out = append(out, ShapedGlyph{
				Rune:      r,
				LogIndex:  i,
				CellWidth: 1,
			})
			prevJT = JoinU
			continue
		}

		// ZWNJ / ZWJ are zero-width format controls that affect joining but emit no visible glyph.
		if r == 0x200C || r == 0x200D {
			prevJT = GetJoiningType(r)
			continue
		}

		jt := GetJoiningType(r)

		// Transparent marks (Tashkeel, Quranic marks, combining marks): CellWidth = 0,
		// do not alter prevJT.
		if jt == JoinT {
			out = append(out, ShapedGlyph{
				Rune:      r,
				LogIndex:  i,
				CellWidth: 0,
			})
			continue
		}

		// Look ahead to next non-transparent rune.
		nextIdx := nextNonT[i]
		nextJT := JoinU
		if nextIdx >= 0 {
			nextJT = GetJoiningType(runes[nextIdx])
		}

		// Check Lam-Alef ligature: LAM (0x0644) + optional JoinT marks + Alef variant.
		if r == 0x0644 && nextIdx >= 0 {
			alef := runes[nextIdx]
			if alef >= 0x0622 && alef <= 0x0627 {
				la := lamAlefLigatures[alef-0x0600]
				if la[0] != 0 {
					joinsPrev := prevJT == JoinL || prevJT == JoinD || prevJT == JoinC
					glyph := la[0]
					if joinsPrev && la[1] != 0 {
						glyph = la[1]
					}
					out = append(out, ShapedGlyph{
						Rune:      glyph,
						LogIndex:  i, // Lam-Alef maps to Lam's logical index
						CellWidth: 1,
					})
					skipIdx = nextIdx
					// Lam-Alef is right-joining (like Alef), so it does not join left.
					prevJT = JoinR
					continue
				}
			}
		}

		// Standard contextual form selection.
		joinsPrev := (jt == JoinR || jt == JoinD) && (prevJT == JoinL || prevJT == JoinD || prevJT == JoinC)
		joinsNext := (jt == JoinL || jt == JoinD) && (nextJT == JoinR || nextJT == JoinD || nextJT == JoinC)

		formIdx := 0 // Isolated
		if joinsPrev && joinsNext {
			formIdx = 3 // Medial
		} else if joinsPrev {
			formIdx = 1 // Final
		} else if joinsNext {
			formIdx = 2 // Initial
		}

		shaped := r
		if r >= 0x0600 && r <= 0x06FF {
			forms := arabicForms[r-0x0600]
			if forms[formIdx] != 0 {
				shaped = forms[formIdx]
			} else if formIdx == 3 && forms[1] != 0 {
				shaped = forms[1]
			} else if forms[0] != 0 {
				shaped = forms[0]
			}
		}

		out = append(out, ShapedGlyph{
			Rune:      shaped,
			LogIndex:  i,
			CellWidth: RuneCellWidth(shaped),
		})
		prevJT = jt
	}

	return out
}
