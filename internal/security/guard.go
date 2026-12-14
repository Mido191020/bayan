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
	var closeStack []rune
	combiningRun := 0

	for _, r := range runes {
		// 1. Strip Unicode Tag characters (U+E0000..U+E007F)
		if r >= 0xE0000 && r <= 0xE007F {
			res.StrippedTags++
			continue
		}

		// 2. Track BiDi overrides/embeddings (LRE/RLE/LRO/RLO -> PDF) and isolates (LRI/RLI/FSI -> PDI)
		// using a nesting stack so EOL closing happens inside-out.
		switch r {
		case '\u202A', '\u202B', '\u202D', '\u202E':
			closeStack = append(closeStack, '\u202C')
		case '\u202C':
			if len(closeStack) > 0 && closeStack[len(closeStack)-1] == '\u202C' {
				closeStack = closeStack[:len(closeStack)-1]
			}
		case '\u2066', '\u2067', '\u2068':
			closeStack = append(closeStack, '\u2069')
		case '\u2069':
			for idx := len(closeStack) - 1; idx >= 0; idx-- {
				if closeStack[idx] == '\u2069' {
					closeStack = closeStack[:idx]
					break
				}
			}
		default:
			if unicode.Is(unicode.Mn, r) || unicode.Is(unicode.Me, r) || unicode.Is(unicode.Mc, r) {
				combiningRun++
				limit := maxCombining
				if r >= 0x06D6 && r <= 0x06ED && limit < 6 {
					limit = 6
				}
				if combiningRun > limit {
					res.CappedMarks++
					continue
				}
			} else if !unicode.Is(unicode.Cf, r) && r != 0x2800 && r != 0x3164 && r != 0x115F && r != 0x1160 {
				combiningRun = 0
			}
		}
		out = append(out, r)
	}

	// 3. Close any unbalanced overrides/embeddings and isolates inside-out at EOL
	for i := len(closeStack) - 1; i >= 0; i-- {
		out = append(out, closeStack[i])
		res.ClosedOverride = true
	}

	res.Runes = out
	return res
}
