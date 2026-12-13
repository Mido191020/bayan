package bidi

import (
	"regexp"
	"strings"
	"unicode"
)

// IsArabicRune reports whether r belongs to any Unicode Arabic block
// (standard, supplement, extended, or presentation forms).
func IsArabicRune(r rune) bool {
	return (r >= 0x0600 && r <= 0x06FF) ||
		(r >= 0x0750 && r <= 0x077F) ||
		(r >= 0x08A0 && r <= 0x08FF) ||
		(r >= 0xFB50 && r <= 0xFDFF) ||
		(r >= 0xFE70 && r <= 0xFEFF)
}

// IsHebrewRune reports whether r belongs to the Unicode Hebrew block (U+0590–U+05FF).
func IsHebrewRune(r rune) bool {
	return r >= 0x0590 && r <= 0x05FF
}

// IsRTLRune reports whether r belongs to an RTL script supported by bayan (Arabic or Hebrew).
func IsRTLRune(r rune) bool {
	return IsArabicRune(r) || IsHebrewRune(r)
}

// ContainsArabic reports whether s contains at least one Arabic rune.
func ContainsArabic(s string) bool {
	for _, r := range s {
		if IsArabicRune(r) {
			return true
		}
	}
	return false
}

// ContainsRTL reports whether s contains at least one Arabic or Hebrew rune.
func ContainsRTL(s string) bool {
	for _, r := range s {
		if IsRTLRune(r) {
			return true
		}
	}
	return false
}

var (
	reInlineCodeStrip = regexp.MustCompile("`[^`]+`")
	reMarkdownLink    = regexp.MustCompile(`\[([^\]]+)\]\([^)]+\)`)
	reURLStrip        = regexp.MustCompile(`(?:https?|file)://\S+`)
	reWinPathStrip    = regexp.MustCompile(`[A-Za-z]:\\\S+`)
	reUnixPathStrip   = regexp.MustCompile(`(?:~|\.\.?)/\S+`)
	reQuotedText      = regexp.MustCompile(`"[^"]*"|'[^']*'`)
)

// ClassifyDirection determines whether a prose block ("rtl" or "ltr") should be
// laid out Right-to-Left or Left-to-Right.
//
// Unlike naive Unicode First-Strong detection, it strips leading technical tokens
// (inline code spans, URLs, file paths, markdown link targets) before analyzing
// strong directional letters so mixed bullets such as
// "`Daily_Progress_Log.md` تم تحديث الملف" still classify as "rtl".
func ClassifyDirection(raw string) string {
	stripped := reMarkdownLink.ReplaceAllString(raw, "$1")
	stripped = reInlineCodeStrip.ReplaceAllString(stripped, " ")
	stripped = reURLStrip.ReplaceAllString(stripped, " ")
	stripped = reWinPathStrip.ReplaceAllString(stripped, " ")
	stripped = reUnixPathStrip.ReplaceAllString(stripped, " ")

	var arCount, latCount int
	firstStrongSet := false
	firstStrongArabic := false

	for _, r := range stripped {
		if IsRTLRune(r) {
			arCount++
			if !firstStrongSet {
				firstStrongSet = true
				firstStrongArabic = true
			}
			continue
		}
		if unicode.In(r, unicode.Latin) {
			latCount++
			if !firstStrongSet {
				firstStrongSet = true
				firstStrongArabic = false
			}
		}
	}

	if arCount > 0 && (firstStrongArabic || arCount*10 >= latCount*3) {
		if !firstStrongArabic && latCount > 0 {
			unquoted := reQuotedText.ReplaceAllString(stripped, " ")
			if !ContainsRTL(unquoted) {
				return "ltr"
			}
		}
		return "rtl"
	}
	return "ltr"
}

type tokenPattern struct {
	re         *regexp.Regexp
	skipPrefix bool // true when match group 1 is the token after a whitespace prefix
	trimPunct  bool
}

var techTokenPatterns = []tokenPattern{
	// 1. URLs
	{
		re:        regexp.MustCompile(`(?:https?|file)://[^\s<>"]+`),
		trimPunct: true,
	},
	// 2. Windows paths & UNC paths: C:\Users\..., \\server\share\folder
	{
		re:        regexp.MustCompile(`[A-Za-z]:\\[^\s<>()"'` + "`" + `]+`),
		trimPunct: true,
	},
	{
		re:         regexp.MustCompile(`(?:^|\s)(\\\\[^\s<>()"'` + "`" + `]+)`),
		skipPrefix: true,
		trimPunct:  true,
	},
	// Signed negative numbers: -42.5, -1
	{
		re:         regexp.MustCompile(`(?:^|\s)(-[0-9]+(?:\.[0-9]+)?)`),
		skipPrefix: true,
	},
	// 3. Home/relative/absolute Unix paths: ~/Projects/..., ./foo, /usr/local/bin/bayan
	{
		re:        regexp.MustCompile(`(?:~|\.\.?)/[^\s<>()"'` + "`" + `]+`),
		trimPunct: true,
	},
	{
		re:         regexp.MustCompile(`(?:^|\s)(/[A-Za-z0-9._-]+(?:/[^\s<>()"'` + "`" + `]+)+)`),
		skipPrefix: true,
		trimPunct:  true,
	},
	// 4. SQL / function calls with parentheses: FILTER (WHERE ...), COUNT(*), SUM(b.slots)
	{
		re: regexp.MustCompile(`\b[A-Za-z_][A-Za-z0-9_.]*(?:\s+[A-Z_]{2,})*\s*\((?:[^()\n]|\([^()\n]*\))*\)`),
	},
	// 5. Half-open intervals / bracketed ASCII identifiers: [start, end), [2012-09-01, 2012-10-01)
	{
		re: regexp.MustCompile(`\[[A-Za-z0-9_.,\s:/-]+[\)\]]`),
	},
	// 6. Filenames with common technical extensions: Daily_Progress_Log.md, lint_vault.py
	{
		re: regexp.MustCompile(`\b[A-Za-z0-9_.-]+\.(?:md|go|py|js|ts|tsx|jsx|json|jsonl|sql|ps1|sh|yaml|yml|toml|html|css|exe|txt|log|db|pb|pbtxt|csv|xml)\b`),
	},
	// 7. ISO dates / timestamps & decimal or version numbers: 2026-11-25, 2.0, 1.5.17
	{
		re: regexp.MustCompile(`\b\d{4}-\d{2}-\d{2}(?:[T\s]\d{2}:\d{2}(?::\d{2})?(?:Z|[+-]\d{2}:\d{2})?)?\b`),
	},
	{
		re: regexp.MustCompile(`\b\d+(?:\.\d+)?%`),
	},
	{
		re: regexp.MustCompile(`\b\d+\.\d+(?:\.\d+)*\b`),
	},
	// 8. CLI flags preceded by start-of-string or whitespace: --output-format, -p
	{
		re:         regexp.MustCompile(`(?:^|\s)(--?[A-Za-z][A-Za-z0-9_-]*)`),
		skipPrefix: true,
	},
	// 9. SQL statements ending in ';'
	{
		re: regexp.MustCompile(`\b(?:SELECT|INSERT|UPDATE|DELETE|CREATE|ALTER|DROP|WITH)\b[\x20-\x7E]+?;`),
	},
	// 10. Single-line ASCII JSON objects / anchored regexes
	{
		re: regexp.MustCompile(`\{[\x20-\x7E]*?\}|\^[\x20-\x7E]+\$`),
	},
}

func findEarliestTechToken(s string, pos int) (absStart, absEnd int, found bool) {
	sub := s[pos:]
	bestStart := -1
	bestEnd := -1

	for _, pat := range techTokenPatterns {
		var start, end int
		if pat.skipPrefix {
			loc := pat.re.FindStringSubmatchIndex(sub)
			if loc == nil || len(loc) < 4 {
				continue
			}
			start, end = loc[2], loc[3]
		} else {
			loc := pat.re.FindStringIndex(sub)
			if loc == nil {
				continue
			}
			start, end = loc[0], loc[1]
		}

		aStart := pos + start
		aEnd := pos + end
		if pat.trimPunct {
			aEnd = trimTrailingSentencePunct(s, aStart, aEnd)
		}
		if aEnd <= aStart || ContainsArabic(s[aStart:aEnd]) {
			continue
		}
		if bestStart == -1 || aStart < bestStart || (aStart == bestStart && aEnd > bestEnd) {
			bestStart = aStart
			bestEnd = aEnd
		}
	}

	if bestStart == -1 {
		return 0, 0, false
	}
	return bestStart, bestEnd, true
}

func trimTrailingSentencePunct(s string, start, end int) int {
	for end > start {
		last := s[end-1]
		switch last {
		case '.', ',', ';', ':', '!', '?':
			end--
		case ')':
			seg := s[start:end]
			if strings.Count(seg, ")") > strings.Count(seg, "(") {
				end--
			} else {
				return end
			}
		default:
			return end
		}
	}
	return end
}

func isRTLClusterRune(r rune) bool {
	return IsRTLRune(r) || isCombiningForL3(r) || r == 0x200C || r == 0x200D
}

func isLTRContPair(r, next rune, hasNext bool) bool {
	if unicode.In(r, unicode.Latin) || unicode.IsDigit(r) || r == '_' {
		return true
	}
	// Keep internal -, ., / inside technical identifiers like my-project-os or Day-34.
	if (r == '-' || r == '.' || r == '/') && hasNext {
		return unicode.In(next, unicode.Latin) || unicode.IsDigit(next)
	}
	return false
}

// findOSCTermEnd scans from contentStart (right after "\x1b]") and returns the index
// immediately after BEL (\x07) or ST (\x1b\\), or -1 if unterminated.
func findOSCTermEnd(s string, contentStart int) int {
	n := len(s)
	for j := contentStart; j < n; j++ {
		if s[j] == '\x07' {
			return j + 1
		}
		if s[j] == '\x1b' && j+1 < n && s[j+1] == '\\' {
			return j + 2
		}
	}
	return -1
}

// resolveBracketPairsGeneric implements UAX #9 N0 bracket-pair level resolution
// across any token slice exposed via getBracket / getLevel / setLevel callbacks.
func resolveBracketPairsGeneric(
	n int,
	getBracket func(int) (rune, bool),
	getLevel func(int) int,
	setLevel func(int, int),
	baseLevel int,
) {
	type pairEntry struct {
		idx   int
		close rune
	}
	var stack []pairEntry

	for i := 0; i < n; i++ {
		r, ok := getBracket(i)
		if !ok {
			continue
		}
		switch r {
		case '(':
			stack = append(stack, pairEntry{idx: i, close: ')'})
		case '[':
			stack = append(stack, pairEntry{idx: i, close: ']'})
		case '{':
			stack = append(stack, pairEntry{idx: i, close: '}'})
		case '«':
			stack = append(stack, pairEntry{idx: i, close: '»'})
		case ')', ']', '}', '»':
			match := -1
			for s := len(stack) - 1; s >= 0; s-- {
				if stack[s].close == r {
					match = s
					break
				}
			}
			if match < 0 {
				continue
			}
			openIdx := stack[match].idx
			stack = stack[:match]

			hasBaseStrong := false
			hasOppStrong := false
			for k := openIdx + 1; k < i; k++ {
				lvl := getLevel(k)
				if lvl < 0 {
					continue
				}
				if (lvl % 2) == (baseLevel % 2) {
					hasBaseStrong = true
				} else {
					hasOppStrong = true
				}
			}

			resolved := baseLevel
			if !hasBaseStrong && hasOppStrong {
				ctx := baseLevel
				for k := openIdx - 1; k >= 0; k-- {
					if lvl := getLevel(k); lvl >= 0 {
						ctx = lvl
						break
					}
				}
				if (ctx % 2) != (baseLevel % 2) {
					resolved = ctx
				}
			}
			setLevel(openIdx, resolved)
			setLevel(i, resolved)
		}
	}
}
