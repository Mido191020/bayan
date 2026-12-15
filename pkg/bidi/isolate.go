package bidi

import "unicode"

// techSpan represents a [start, end) rune range that should be LTR-isolated (UTS #55).
type techSpan struct {
	start int
	end   int
}

// FindTechSpans detects URLs, Windows/Unix paths, JSON keys, CLI flags, and backtick
// code spans in runes and returns non-overlapping [start, end) ranges.
func FindTechSpans(runes []rune) [][2]int {
	n := len(runes)
	var spans [][2]int
	i := 0
	for i < n {
		// 1. Backtick code span: `...`
		if runes[i] == '`' {
			j := i + 1
			for j < n && runes[j] != '`' {
				j++
			}
			if j < n {
				spans = append(spans, [2]int{i, j + 1})
				i = j + 1
				continue
			}
		}

		// 2. JSON key: "..." followed by optional spaces and ':'
		if runes[i] == '"' {
			j := i + 1
			for j < n && runes[j] != '"' {
				if runes[j] == '\\' && j+1 < n {
					j++
				}
				j++
			}
			if j < n {
				k := j + 1
				for k < n && runes[k] == ' ' {
					k++
				}
				if k < n && runes[k] == ':' {
					spans = append(spans, [2]int{i, j + 1})
					i = j + 1
					continue
				}
			}
		}

		// 3. URL: http://, https://, ftp://, file://
		if hasPrefixRunes(runes[i:], "http://") ||
			hasPrefixRunes(runes[i:], "https://") ||
			hasPrefixRunes(runes[i:], "ftp://") ||
			hasPrefixRunes(runes[i:], "file://") {
			j := i
			for j < n && !unicode.IsSpace(runes[j]) && runes[j] != '"' {
				j++
			}
			for j > i && isTrailingPunct(runes[j-1]) {
				j--
			}
			spans = append(spans, [2]int{i, j})
			i = j
			continue
		}

		// 4. Windows path: X:\... or Unix path: /..., ~/..., ./..., ../...
		if i+2 < n && isASCIILetter(runes[i]) && runes[i+1] == ':' && runes[i+2] == '\\' {
			j := i + 3
			for j < n && !unicode.IsSpace(runes[j]) && runes[j] != '"' {
				j++
			}
			for j > i+3 && isTrailingPunct(runes[j-1]) {
				j--
			}
			spans = append(spans, [2]int{i, j})
			i = j
			continue
		}
		if (i == 0 || unicode.IsSpace(runes[i-1]) || runes[i-1] == '(' || runes[i-1] == '"') &&
			(runes[i] == '/' && i+1 < n && !unicode.IsSpace(runes[i+1]) ||
				(runes[i] == '~' && i+1 < n && runes[i+1] == '/') ||
				(runes[i] == '.' && i+1 < n && runes[i+1] == '/') ||
				(runes[i] == '.' && i+2 < n && runes[i+1] == '.' && runes[i+2] == '/')) {
			j := i + 1
			for j < n && !unicode.IsSpace(runes[j]) && runes[j] != '"' {
				j++
			}
			for j > i+1 && isTrailingPunct(runes[j-1]) {
				j--
			}
			spans = append(spans, [2]int{i, j})
			i = j
			continue
		}

		// 5. CLI flag: --flag or -f (at start or after whitespace; exclude "---" rules)
		if (i == 0 || unicode.IsSpace(runes[i-1])) && runes[i] == '-' && i+1 < n &&
			(isASCIILetter(runes[i+1]) || (runes[i+1] == '-' && i+2 < n && runes[i+2] != '-' && !unicode.IsSpace(runes[i+2]))) {
			j := i + 1
			for j < n && !unicode.IsSpace(runes[j]) && runes[j] != '"' {
				j++
			}
			spans = append(spans, [2]int{i, j})
			i = j
			continue
		}

		i++
	}
	return spans
}

func isTrailingPunct(r rune) bool {
	switch r {
	case '.', ',', ';', ':', ')', ']', '}', '!', '?':
		return true
	}
	return false
}

func hasPrefixRunes(r []rune, prefix string) bool {
	if len(r) < len(prefix) {
		return false
	}
	for i := 0; i < len(prefix); i++ {
		if r[i] != rune(prefix[i]) {
			return false
		}
	}
	return true
}

func isASCIILetter(r rune) bool {
	return (r >= 'a' && r <= 'z') || (r >= 'A' && r <= 'Z')
}

// reorderWithIsolates wraps detected technical spans in LRI (U+2066) ... PDI (U+2069),
// runs UAX #9 reordering, and maps the resulting visual indices back to original runes.
func reorderWithIsolates(runes []rune, opts Options) []int {
	spans := FindTechSpans(runes)
	if len(spans) == 0 {
		noIso := opts
		noIso.IsolateTech = false
		return ReorderIndices(runes, noIso)
	}

	const (
		lri = '\u2066'
		pdi = '\u2069'
	)

	// Build augmented rune slice and map each augmented index -> original index (-1 for synthetic LRI/PDI).
	aug := make([]rune, 0, len(runes)+len(spans)*2)
	origIdx := make([]int, 0, len(runes)+len(spans)*2)

	spIdx := 0
	for i := 0; i < len(runes); i++ {
		if spIdx < len(spans) && i == spans[spIdx][0] {
			aug = append(aug, lri)
			origIdx = append(origIdx, -1)
		}
		aug = append(aug, runes[i])
		origIdx = append(origIdx, i)
		if spIdx < len(spans) && i+1 == spans[spIdx][1] {
			aug = append(aug, pdi)
			origIdx = append(origIdx, -1)
			spIdx++
		}
	}

	noIso := opts
	noIso.IsolateTech = false
	augOrder := ReorderIndices(aug, noIso)

	out := make([]int, 0, len(runes))
	for _, ai := range augOrder {
		if origIdx[ai] >= 0 {
			out = append(out, origIdx[ai])
		}
	}
	return out
}
