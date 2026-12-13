package bidi

import "strings"

// arabicForms maps standard Arabic/Persian/Urdu base letters to their
// Unicode Presentation Forms: {Isolated, Final, Initial, Medial}.
// Zero indicates the letter does not have that contextual form.
var arabicForms = map[rune][4]rune{
	0x0621: {0xFE80, 0, 0, 0},                // HAMZA
	0x0622: {0xFE81, 0xFE82, 0, 0},           // ALEF WITH MADDA ABOVE
	0x0623: {0xFE83, 0xFE84, 0, 0},           // ALEF WITH HAMZA ABOVE
	0x0624: {0xFE85, 0xFE86, 0, 0},           // WAW WITH HAMZA ABOVE
	0x0625: {0xFE87, 0xFE88, 0, 0},           // ALEF WITH HAMZA BELOW
	0x0626: {0xFE89, 0xFE8A, 0xFE8B, 0xFE8C}, // YEH WITH HAMZA ABOVE
	0x0627: {0xFE8D, 0xFE8E, 0, 0},           // ALEF
	0x0628: {0xFE8F, 0xFE90, 0xFE91, 0xFE92}, // BEH
	0x0629: {0xFE93, 0xFE94, 0, 0},           // TEH MARBUTA
	0x062A: {0xFE95, 0xFE96, 0xFE97, 0xFE98}, // TEH
	0x062B: {0xFE99, 0xFE9A, 0xFE9B, 0xFE9C}, // THEH
	0x062C: {0xFE9D, 0xFE9E, 0xFE9F, 0xFEA0}, // JEEM
	0x062D: {0xFEA1, 0xFEA2, 0xFEA3, 0xFEA4}, // HAH
	0x062E: {0xFEA5, 0xFEA6, 0xFEA7, 0xFEA8}, // KHAH
	0x062F: {0xFEA9, 0xFEAA, 0, 0},           // DAL
	0x0630: {0xFEAB, 0xFEAC, 0, 0},           // THAL
	0x0631: {0xFEAD, 0xFEAE, 0, 0},           // REH
	0x0632: {0xFEAF, 0xFEB0, 0, 0},           // ZAIN
	0x0633: {0xFEB1, 0xFEB2, 0xFEB3, 0xFEB4}, // SEEN
	0x0634: {0xFEB5, 0xFEB6, 0xFEB7, 0xFEB8}, // SHEEN
	0x0635: {0xFEB9, 0xFEBA, 0xFEBB, 0xFEBC}, // SAD
	0x0636: {0xFEBD, 0xFEBE, 0xFEBF, 0xFEC0}, // DAD
	0x0637: {0xFEC1, 0xFEC2, 0xFEC3, 0xFEC4}, // TAH
	0x0638: {0xFEC5, 0xFEC6, 0xFEC7, 0xFEC8}, // ZAH
	0x0639: {0xFEC9, 0xFECA, 0xFECB, 0xFECC}, // AIN
	0x063A: {0xFECD, 0xFECE, 0xFECF, 0xFED0}, // GHAIN
	0x0640: {0x0640, 0x0640, 0x0640, 0x0640}, // TATWEEL (dual-joining)
	0x0641: {0xFED1, 0xFED2, 0xFED3, 0xFED4}, // FEH
	0x0642: {0xFED5, 0xFED6, 0xFED7, 0xFED8}, // QAF
	0x0643: {0xFED9, 0xFEDA, 0xFEDB, 0xFEDC}, // KAF
	0x0644: {0xFEDD, 0xFEDE, 0xFEDF, 0xFEE0}, // LAM
	0x0645: {0xFEE1, 0xFEE2, 0xFEE3, 0xFEE4}, // MEEM
	0x0646: {0xFEE5, 0xFEE6, 0xFEE7, 0xFEE8}, // NOON
	0x0647: {0xFEE9, 0xFEEA, 0xFEEB, 0xFEEC}, // HEH
	0x0648: {0xFEED, 0xFEEE, 0, 0},           // WAW
	0x0649: {0xFEEF, 0xFEF0, 0, 0},           // ALEF MAKSURA (Right-joining only in Arabic!)
	0x064A: {0xFEF1, 0xFEF2, 0xFEF3, 0xFEF4}, // YEH
	0x067E: {0xFB56, 0xFB57, 0xFB58, 0xFB59}, // PEH
	0x0686: {0xFB7A, 0xFB7B, 0xFB7C, 0xFB7D}, // TCHEH
	0x0698: {0xFB8A, 0xFB8B, 0, 0},           // JEH
	0x06A9: {0xFB8E, 0xFB8F, 0xFB90, 0xFB91}, // KEHEH
	0x06AF: {0xFB92, 0xFB93, 0xFB94, 0xFB95}, // GAF
	0x06CC: {0xFBFC, 0xFBFD, 0xFBFE, 0xFBFF}, // FARSI YEH
	0x0679: {0xFB66, 0xFB67, 0xFB68, 0xFB69}, // TTEH (Urdu)
	0x0688: {0xFB88, 0xFB89, 0, 0},           // DDAL (Urdu)
	0x0691: {0xFB8C, 0xFB8D, 0, 0},           // RREH (Urdu)
	0x06BA: {0xFB9E, 0xFB9F, 0, 0},           // NOON GHUNNA (Urdu)
	0x06C1: {0xFBA6, 0xFBA7, 0xFBA8, 0xFBA9}, // HEH GOAL (Urdu)
	0x06BE: {0xFBAA, 0xFBAB, 0xFBAC, 0xFBAD}, // HEH DOACHASHMEE (Urdu)
	0x06D2: {0xFBAE, 0xFBAF, 0, 0},           // YEH BARREE (Urdu)
}

var lamAlefForms = map[rune][2]rune{
	0x0622: {0xFEF5, 0xFEF6}, // LAM WITH ALEF WITH MADDA ABOVE
	0x0623: {0xFEF7, 0xFEF8}, // LAM WITH ALEF WITH HAMZA ABOVE
	0x0625: {0xFEF9, 0xFEFA}, // LAM WITH ALEF WITH HAMZA BELOW
	0x0627: {0xFEFB, 0xFEFC}, // LAM WITH ALEF
}

// IsArabicCombining reports whether r is a zero-width Arabic diacritic/tashkeel mark.
func IsArabicCombining(r rune) bool {
	return (r >= 0x0610 && r <= 0x061A) ||
		(r >= 0x064B && r <= 0x065F) ||
		r == 0x0670 ||
		(r >= 0x06D6 && r <= 0x06ED) ||
		(r >= 0x08D3 && r <= 0x08FF)
}

// HasPresentationForms reports whether s already contains Unicode Arabic Presentation Forms.
func HasPresentationForms(s string) bool {
	for _, r := range s {
		if (r >= 0xFB50 && r <= 0xFDFF) || (r >= 0xFE70 && r <= 0xFEFF) {
			return true
		}
	}
	return false
}

// IsAlreadyTerminalShaped reports whether s is already terminal-shaped output
// (to prevent accidental double-shaping/double-reversal when piping bayan | bayan).
func IsAlreadyTerminalShaped(s string) bool {
	var presCount, stdCount int
	for _, r := range s {
		if (r >= 0xFB50 && r <= 0xFDFF) || (r >= 0xFE70 && r <= 0xFEFF) {
			presCount++
		} else if IsArabicRune(r) && !IsArabicCombining(r) {
			stdCount++
		}
	}
	return presCount > 0 && presCount >= stdCount
}

type arabicCluster struct {
	base        rune
	marks       []rune
	lamAlef     bool
	alefRune    rune
	acceptsPrev bool
	joinsNext   bool
	stripped    bool
	shaped      rune
}

// shapeArabicClusters shapes a logical Arabic/Persian/Urdu run into clusters
// in logical order, handling Lam-Alef with intervening Harakat, ZWNJ (U+200C),
// and ZWJ (U+200D).
func shapeArabicClusters(logicalRun string) []arabicCluster {
	clusters := make([]arabicCluster, 0, len(logicalRun))
	for _, r := range logicalRun {
		if IsArabicCombining(r) {
			if len(clusters) > 0 {
				clusters[len(clusters)-1].marks = append(clusters[len(clusters)-1].marks, r)
			}
			continue
		}
		if r == 0x200C { // ZWNJ: Non_Joining, breaks join, stripped in compat-visual
			clusters = append(clusters, arabicCluster{base: r, stripped: true})
			continue
		}
		if r == 0x200D { // ZWJ: Join_Causing, forces join, stripped in compat-visual
			clusters = append(clusters, arabicCluster{base: r, acceptsPrev: true, joinsNext: true, stripped: true})
			continue
		}

		// Merge LAM (0x0644) + Alef variant into a single 1-cell Lam-Alef ligature.
		if len(clusters) > 0 && clusters[len(clusters)-1].base == 0x0644 && !clusters[len(clusters)-1].lamAlef {
			if _, isAlef := lamAlefForms[r]; isAlef {
				prev := &clusters[len(clusters)-1]
				prev.lamAlef = true
				prev.alefRune = r
				prev.acceptsPrev = true
				prev.joinsNext = false
				continue
			}
		}

		c := arabicCluster{base: r}
		if forms, ok := arabicForms[r]; ok {
			c.acceptsPrev = forms[1] != 0 || forms[3] != 0
			c.joinsNext = forms[2] != 0 || forms[3] != 0
		}
		clusters = append(clusters, c)
	}

	n := len(clusters)
	for i := 0; i < n; i++ {
		if clusters[i].stripped {
			continue
		}
		prevConnects := i > 0 && clusters[i-1].joinsNext && clusters[i].acceptsPrev
		nextConnects := i+1 < n && clusters[i].joinsNext && clusters[i+1].acceptsPrev

		if clusters[i].lamAlef {
			lf := lamAlefForms[clusters[i].alefRune]
			if prevConnects && lf[1] != 0 {
				clusters[i].shaped = lf[1]
			} else {
				clusters[i].shaped = lf[0]
			}
			continue
		}

		if forms, ok := arabicForms[clusters[i].base]; ok {
			var g rune
			switch {
			case prevConnects && nextConnects:
				g = forms[3]
				if g == 0 {
					g = forms[1]
				}
			case prevConnects && !nextConnects:
				g = forms[1]
			case !prevConnects && nextConnects:
				g = forms[2]
			default:
				g = forms[0]
			}
			if g == 0 {
				g = forms[0]
			}
			clusters[i].shaped = g
			continue
		}

		clusters[i].shaped = MirrorBracketRune(clusters[i].base)
	}
	return clusters
}

// ShapeArabicLogical converts a logical Arabic/Persian/Urdu run into Presentation Forms
// in logical order (stripping ZWNJ/ZWJ), suitable for Wrap-before-Reorder pipelines.
func ShapeArabicLogical(logicalRun string) string {
	if logicalRun == "" || HasPresentationForms(logicalRun) {
		return logicalRun
	}
	clusters := shapeArabicClusters(logicalRun)
	var b strings.Builder
	b.Grow(len(logicalRun) * 2)
	for i := 0; i < len(clusters); i++ {
		if clusters[i].stripped {
			continue
		}
		b.WriteRune(clusters[i].shaped)
		for _, m := range clusters[i].marks {
			b.WriteRune(m)
		}
	}
	return b.String()
}

// ShapeArabicVisual converts a logical Arabic word or run into visually ordered
// Unicode Presentation Forms (including 1-cell Lam-Alef ligatures), keeping
// combining Harakat/Shadda marks attached immediately after their visual base glyph.
func ShapeArabicVisual(logicalRun string) string {
	if logicalRun == "" || HasPresentationForms(logicalRun) {
		return logicalRun
	}
	clusters := shapeArabicClusters(logicalRun)
	var b strings.Builder
	b.Grow(len(logicalRun) * 2)
	for i := len(clusters) - 1; i >= 0; i-- {
		if clusters[i].stripped {
			continue
		}
		b.WriteRune(clusters[i].shaped)
		for _, m := range clusters[i].marks {
			b.WriteRune(m)
		}
	}
	return b.String()
}

// MirrorBracketRune returns the Unicode mirrored counterpart for RTL bracket glyphs.
func MirrorBracketRune(r rune) rune {
	switch r {
	case '(':
		return ')'
	case ')':
		return '('
	case '[':
		return ']'
	case ']':
		return '['
	case '{':
		return '}'
	case '}':
		return '{'
	case '<':
		return '>'
	case '>':
		return '<'
	case '«':
		return '»'
	case '»':
		return '«'
	default:
		return r
	}
}
