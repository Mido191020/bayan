package security

import "unicode"

const DefaultMaxCombining = 4

// SanitizeResult holds the sanitized runes and counts of neutralized threats.
type SanitizeResult struct {
	Runes          []rune
	StrippedTags   int  // U+E0000-U+E007F count
	ClosedOverride bool // Unbalanced RLO/LRO terminated at EOL
	CappedMarks    int  // Combining marks dropped beyond Zalgo cap (default 4)
}

// SanitizeLine strips Unicode Tag characters (U+E0000-U+E007F), caps consecutive
// combining marks (Zalgo DoS protection), and closes any unbalanced RLO/LRO
// (CVE-2021-42574 Trojan Source) with PDF (U+202C) at EOL.
func SanitizeLine(runes []rune, maxCombining int) SanitizeResult {
	if maxCombining <= 0 {
		maxCombining = DefaultMaxCombining
	}
	out := make([]rune, 0, len(runes)+2)
	var res SanitizeResult
	overrideDepth := 0
	isolateDepth := 0
	combiningRun := 0

	for _, r := range runes {
		// 1. Strip Unicode Tag characters (U+E0000..U+E007F)
		if r >= 0xE0000 && r <= 0xE007F {
			res.StrippedTags++
			continue
		}

		// 2. Track BiDi overrides/embeddings (LRE/RLE/LRO/RLO -> PDF) and isolates (LRI/RLI/FSI -> PDI)
		// Note: Cf format characters do NOT reset combiningRun to prevent Zalgo bypasses.
		switch r {
		case '\u202A', '\u202B', '\u202D', '\u202E':
			overrideDepth++
		case '\u202C':
			if overrideDepth > 0 {
				overrideDepth--
			}
		case '\u2066', '\u2067', '\u2068':
			isolateDepth++
		case '\u2069':
			if isolateDepth > 0 {
				isolateDepth--
			}
		default:
			if unicode.Is(unicode.Mn, r) || unicode.Is(unicode.Me, r) || unicode.Is(unicode.Mc, r) {
				combiningRun++
				if combiningRun > maxCombining {
					res.CappedMarks++
					continue
				}
			} else if !unicode.Is(unicode.Cf, r) {
				combiningRun = 0
			}
		}
		out = append(out, r)
	}

	// 3. Close any unbalanced overrides/embeddings and isolates at EOL
	for overrideDepth > 0 {
		out = append(out, '\u202C')
		overrideDepth--
		res.ClosedOverride = true
	}
	for isolateDepth > 0 {
		out = append(out, '\u2069')
		isolateDepth--
		res.ClosedOverride = true
	}

	res.Runes = out
	return res
}
