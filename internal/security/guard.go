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
	combiningRun := 0

	for _, r := range runes {
		// 1. Strip Unicode Tag characters (U+E0000..U+E007F)
		if r >= 0xE0000 && r <= 0xE007F {
			res.StrippedTags++
			continue
		}

		// 2. Track RLO (U+202E) / LRO (U+202D) / PDF (U+202C)
		switch r {
		case '\u202E', '\u202D':
			overrideDepth++
			combiningRun = 0
		case '\u202C':
			if overrideDepth > 0 {
				overrideDepth--
			}
			combiningRun = 0
		default:
			if unicode.Is(unicode.Mn, r) || unicode.Is(unicode.Me, r) {
				combiningRun++
				if combiningRun > maxCombining {
					res.CappedMarks++
					continue
				}
			} else {
				combiningRun = 0
			}
		}
		out = append(out, r)
	}

	// 3. Close any unbalanced RLO/LRO at EOL
	for overrideDepth > 0 {
		out = append(out, '\u202C')
		overrideDepth--
		res.ClosedOverride = true
	}

	res.Runes = out
	return res
}
