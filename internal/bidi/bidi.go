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

// ContainsArabic reports whether s contains at least one Arabic rune.
func ContainsArabic(s string) bool {
	for _, r := range s {
		if IsArabicRune(r) {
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
)

// ClassifyDirection determines whether a prose block ("rtl" or "ltr") should be
// laid out Right-to-Left or Left-to-Right.
//
// Unlike naive Unicode First-Strong detection (dir="auto"), it strips leading
// technical tokens (inline code spans, URLs, file paths, markdown link targets)
// before analyzing strong directional letters so mixed bullets such as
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
		if IsArabicRune(r) {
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
	// 1. URLs (allowing &amp; inside HTML-escaped URLs)
	{
		re:        regexp.MustCompile(`(?:https?|file)://[^\s<>"]+`),
		trimPunct: true,
	},
	// 2. Windows paths: C:\Users\Mido\Downloads\Hermes-Mind-OS
	{
		re:        regexp.MustCompile(`[A-Za-z]:\\[^\s<>()"'` + "`" + `]+`),
		trimPunct: true,
	},
	// 3. Home/relative Unix paths: ~/Downloads/Hermes-Mind-OS/Daily_Progress_Log.md
	{
		re:        regexp.MustCompile(`(?:~|\.\.?)/[^\s<>()"'` + "`" + `]+`),
		trimPunct: true,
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
		re: regexp.MustCompile(`\b\d+\.\d+(?:\.\d+)*\b`),
	},
	// 8. CLI flags preceded by start-of-string or whitespace: --output-format, -p
	{
		re:         regexp.MustCompile(`(?:^|\s)(--?[A-Za-z][A-Za-z0-9_-]*)`),
		skipPrefix: true,
	},
}

// IsolateTechnicalTokens wraps non-Arabic technical spans inside an already
// HTML-escaped plain-text segment with <bdi dir="ltr" class="ltr-token">...</bdi>.
//
// It never mutates the underlying logical characters and never inserts invisible
// Unicode control bytes or presentation forms, preserving byte-exact copy-paste.
func IsolateTechnicalTokens(escapedText string) string {
	if escapedText == "" {
		return ""
	}

	var b strings.Builder
	b.Grow(len(escapedText) + 32)

	pos := 0
	n := len(escapedText)

	for pos < n {
		bestStart := -1
		bestEnd := -1
		bestTrim := false

		sub := escapedText[pos:]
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

			absStart := pos + start
			absEnd := pos + end

			if pat.trimPunct {
				absEnd = trimTrailingSentencePunct(escapedText, absStart, absEnd)
			}
			if absEnd <= absStart {
				continue
			}

			// Avoid splitting inside an HTML entity (e.g. &amp;, &#39;, &lt;).
			if insideHTMLEntity(escapedText, absStart, absEnd) {
				continue
			}

			token := escapedText[absStart:absEnd]
			if ContainsArabic(token) {
				continue
			}

			if bestStart == -1 || absStart < bestStart {
				bestStart = absStart
				bestEnd = absEnd
				bestTrim = pat.trimPunct
				_ = bestTrim
			}
		}

		if bestStart == -1 {
			b.WriteString(escapedText[pos:])
			break
		}

		if bestStart > pos {
			b.WriteString(escapedText[pos:bestStart])
		}
		b.WriteString(`<bdi dir="ltr" class="ltr-token">`)
		b.WriteString(escapedText[bestStart:bestEnd])
		b.WriteString(`</bdi>`)
		pos = bestEnd
	}

	return b.String()
}

func trimTrailingSentencePunct(s string, start, end int) int {
	for end > start {
		last := s[end-1]
		switch last {
		case '.', ',', ';', ':', '!', '?':
			end--
		case ')':
			// Only trim unmatched closing parenthesis.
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

func insideHTMLEntity(s string, start, end int) bool {
	// If start lands after '&' without a ';' before start, we split an entity.
	for i := start - 1; i >= 0 && i >= start-8; i-- {
		if s[i] == ';' {
			break
		}
		if s[i] == '&' {
			return true
		}
	}
	// Look backwards from end: if there's an unclosed '&' inside token tail without ';'
	for i := end - 1; i >= start && i >= end-8; i-- {
		if s[i] == ';' {
			return false
		}
		if s[i] == '&' {
			return true
		}
	}
	return false
}
