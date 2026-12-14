package bidi

import (
	"fmt"
	"regexp"
	"strconv"
	"strings"
)

var (
	reHeadingLine = regexp.MustCompile(`^(#{1,6})\s+(.*)$`)
	reOrderedItem = regexp.MustCompile(`^(\s*)(\d+)[.)]\s+(.*)$`)
	reUnordItem   = regexp.MustCompile(`^(\s*)(?:[-*+]|•)\s+(.*)$`)
	reHorizRule   = regexp.MustCompile(`^\s*(?:---+|\*\*\*+|___+)\s*$`)
	reTableSep    = regexp.MustCompile(`^\s*\|?(?:\s*:?-{2,}:?\s*\|)+(?:\s*:?-{2,}:?\s*\|?)?\s*$`)
)

// RenderTerminalMarkdown transforms Markdown into Windows Terminal / PowerShell ready lines
// with Arabic shaping, UAX #9 BiDi ordering, right-aligned RTL prose, and LTR code boxes.
func RenderTerminalMarkdown(md string, opts Options) string {
	if opts.Width <= 0 {
		opts.Width = 90
	}
	if opts.DisableBiDi {
		return stripBlockedOSCs(strings.ReplaceAll(md, "\r\n", "\n"))
	}
	// Double-reversal / double-shaping guard (e.g. piping bayan | bayan).
	if IsAlreadyTerminalShaped(md) {
		return strings.TrimRight(strings.ReplaceAll(md, "\r\n", "\n"), "\n")
	}

	normalized := strings.ReplaceAll(md, "\r\n", "\n")
	lines := strings.Split(normalized, "\n")

	var out []string
	codeIdx := 0
	i := 0
	n := len(lines)

	for i < n {
		line := lines[i]
		trimmed := strings.TrimSpace(line)

		if trimmed == "" {
			if len(out) > 0 && out[len(out)-1] != "" {
				out = append(out, "")
			}
			i++
			continue
		}

		// 1. Fenced code blocks — always LTR, never shaped or reversed.
		if ch, minLen, lang, ok := ParseFenceStart(trimmed); ok {
			i++
			var codeLines []string
			for i < n {
				if IsFenceEnd(strings.TrimSpace(lines[i]), ch, minLen) {
					i++
					break
				}
				codeLines = append(codeLines, lines[i])
				i++
			}
			codeIdx++
			out = append(out, renderCodeBox(lang, codeIdx, codeLines, opts)...)
			out = append(out, "")
			continue
		}

		// 2. Horizontal rules.
		if reHorizRule.MatchString(line) {
			hr := strings.Repeat("─", min(opts.Width, 64))
			if opts.Color {
				hr = "\x1b[38;5;240m" + hr + "\x1b[0m"
			}
			out = append(out, hr)
			i++
			continue
		}

		// 3. ATX Headings.
		if m := reHeadingLine.FindStringSubmatch(trimmed); m != nil {
			headingText := strings.TrimSpace(m[2])
			dir := ClassifyDirection(headingText)
			laid := LayoutLines(headingText, dir, opts.Width, opts)
			for _, ln := range laid {
				styled := ln
				if opts.Color {
					styled = "\x1b[1;38;5;111m" + ln + "\x1b[0m"
				}
				if dir == "rtl" && opts.RightAlign {
					styled = padRightAligned(styled, opts.Width)
				}
				out = append(out, styled)
			}
			out = append(out, "")
			i++
			continue
		}

		// 4. Tables.
		if i+1 < n && strings.Contains(line, "|") && reTableSep.MatchString(lines[i+1]) {
			var tableRows []string
			tableRows = append(tableRows, line)
			i += 2
			for i < n {
				rt := strings.TrimSpace(lines[i])
				if rt == "" || !strings.Contains(lines[i], "|") {
					break
				}
				tableRows = append(tableRows, lines[i])
				i++
			}
			out = append(out, renderTerminalTable(tableRows, opts)...)
			out = append(out, "")
			continue
		}

		// 5. Blockquotes.
		if strings.HasPrefix(trimmed, ">") {
			var qLines []string
			for i < n {
				qt := strings.TrimSpace(lines[i])
				if qt == "" || !strings.HasPrefix(qt, ">") {
					break
				}
				body := strings.TrimPrefix(strings.TrimPrefix(qt, ">"), " ")
				qLines = append(qLines, body)
				i++
			}
			joined := strings.Join(qLines, " ")
			dir := ClassifyDirection(joined)
			avail := max(20, opts.Width-3)
			laid := LayoutLines(joined, dir, avail, opts)
			bar := "│"
			if opts.Color {
				bar = "\x1b[38;5;75m│\x1b[0m"
			}
			for _, ln := range laid {
				if dir == "rtl" && opts.RightAlign {
					pad := max(0, opts.Width-VisibleWidth(ln)-2)
					out = append(out, strings.Repeat(" ", pad)+ln+" "+bar)
				} else {
					out = append(out, bar+" "+ln)
				}
			}
			out = append(out, "")
			continue
		}

		// 5.5. git diff blocks — preserve lines and pin +/- gutters LTR.
		if isDiffStartLine(lines, i) {
			for i < n && isDiffBodyLine(lines[i]) {
				out = append(out, TransformStructuredLine(lines[i], 0))
				i++
			}
			out = append(out, "")
			continue
		}

		// 5.6. Tree-view blocks (├──, └──) — preserve lines and pin tree prefixes LTR.
		if isTreeLine(line) {
			for i < n && (isTreeLine(lines[i]) || isPureBorderLine(lines[i])) {
				out = append(out, TransformStructuredLine(lines[i], 0))
				i++
			}
			out = append(out, "")
			continue
		}

		// 5.7. Progress bar lines — isolate progress tokens LTR so bars/arrows never mirror.
		if hasProgressBar(line) {
			w := 0
			if opts.RightAlign {
				w = opts.Width
			}
			out = append(out, TransformStructuredLine(line, w))
			i++
			continue
		}

		// 6. Ordered and Unordered Lists.
		if _, _, _, _, ok := parseListLine(line); ok {
			for i < n {
				indent, ordered, numStr, text, ok := parseListLine(lines[i])
				if !ok {
					if strings.TrimSpace(lines[i]) == "" && i+1 < n {
						if _, _, _, _, nextOK := parseListLine(lines[i+1]); nextOK {
							i++
							continue
						}
					}
					break
				}
				out = append(out, renderListItem(indent, ordered, numStr, text, opts)...)
				i++
			}
			out = append(out, "")
			continue
		}

		// 7. Paragraphs.
		var pLines []string
		for i < n {
			cur := lines[i]
			curTrim := strings.TrimSpace(cur)
			if curTrim == "" {
				break
			}
			if _, _, _, ok := ParseFenceStart(curTrim); ok {
				break
			}
			if reHorizRule.MatchString(cur) || reHeadingLine.MatchString(curTrim) || strings.HasPrefix(curTrim, ">") {
				break
			}
			if _, _, _, _, ok := parseListLine(cur); ok {
				break
			}
			if i+1 < n && strings.Contains(cur, "|") && reTableSep.MatchString(lines[i+1]) {
				break
			}
			if isDiffStartLine(lines, i) || isTreeLine(cur) || hasProgressBar(cur) {
				break
			}
			pLines = append(pLines, curTrim)
			i++
		}
		joined := strings.Join(pLines, " ")
		dir := ClassifyDirection(joined)
		laid := LayoutLines(joined, dir, opts.Width, opts)
		for _, ln := range laid {
			if dir == "rtl" && opts.RightAlign {
				out = append(out, padRightAligned(ln, opts.Width))
			} else {
				out = append(out, ln)
			}
		}
	}

	for len(out) > 0 && out[len(out)-1] == "" {
		out = out[:len(out)-1]
	}
	return strings.Join(out, "\n")
}

func renderListItem(indent int, ordered bool, numStr, text string, opts Options) []string {
	nest := min(indent/2, 4) * 2
	dir := ClassifyDirection(text)

	marker := "•"
	if ordered {
		marker = numStr + "."
	}
	markerW := VisibleWidth(marker) + 1
	avail := max(20, opts.Width-nest-markerW)

	laid := LayoutLines(text, dir, avail, opts)
	var res []string

	for idx, ln := range laid {
		if dir == "rtl" && opts.RightAlign {
			var rightSuffix string
			if idx == 0 {
				styledMarker := marker
				if ordered {
					// In RTL margin, "1." visually has "." on the left of "1": ".1"
					styledMarker = "." + numStr
				}
				if opts.Color {
					styledMarker = "\x1b[38;5;75m" + styledMarker + "\x1b[0m"
				}
				rightSuffix = " " + styledMarker + strings.Repeat(" ", nest)
			} else {
				rightSuffix = strings.Repeat(" ", markerW+nest)
			}
			pad := max(0, opts.Width-VisibleWidth(ln)-VisibleWidth(rightSuffix))
			res = append(res, strings.Repeat(" ", pad)+ln+rightSuffix)
		} else {
			var prefix string
			if idx == 0 {
				styledMarker := marker
				if opts.Color {
					styledMarker = "\x1b[38;5;75m" + marker + "\x1b[0m"
				}
				prefix = strings.Repeat(" ", nest) + styledMarker + " "
			} else {
				prefix = strings.Repeat(" ", nest+markerW)
			}
			res = append(res, prefix+ln)
		}
	}
	return res
}

func renderCodeBox(lang string, index int, codeLines []string, opts Options) []string {
	label := lang
	if label == "" {
		label = "code"
	}
	headerLabel := fmt.Sprintf(" %s [#%d] ", label, index)
	boxW := min(opts.Width, max(36, opts.Width-2))
	fillLen := max(2, boxW-2-VisibleWidth(headerLabel))

	top := "╭─" + headerLabel + strings.Repeat("─", fillLen)
	bot := "╰" + strings.Repeat("─", boxW-1)
	borderStart := "│ "

	var out []string
	if opts.Color {
		out = append(out, "\x1b[38;5;240m"+top+"\x1b[0m")
		for _, cl := range codeLines {
			out = append(out, "\x1b[38;5;240m"+borderStart+"\x1b[0m\x1b[38;5;223m"+cl+"\x1b[0m")
		}
		out = append(out, "\x1b[38;5;240m"+bot+"\x1b[0m")
	} else {
		out = append(out, top)
		for _, cl := range codeLines {
			out = append(out, borderStart+cl)
		}
		out = append(out, bot)
	}
	return out
}

func renderTerminalTable(rows []string, opts Options) []string {
	parsed := make([][]string, len(rows))
	colCount := 0
	hasArabic := false
	for r, row := range rows {
		cells := splitTableRow(row)
		if len(cells) > colCount {
			colCount = len(cells)
		}
		for _, c := range cells {
			if ContainsArabic(c) {
				hasArabic = true
			}
		}
		parsed[r] = cells
	}
	if colCount == 0 {
		return nil
	}

	// Render each cell individually without overflowing opts.Width.
	cellW := (opts.Width - 3*colCount - 1) / colCount
	if cellW < 1 {
		cellW = 1
	}
	if opts.Width <= 0 {
		cellW = 16
	}
	cellOpts := Options{
		Width:       cellW,
		Color:       opts.Color,
		RightAlign:  false,
		DisableBiDi: opts.DisableBiDi,
	}

	rendered := make([][][]string, len(parsed))
	rowHeights := make([]int, len(parsed))
	colWidths := make([]int, colCount)
	for r, row := range parsed {
		rendered[r] = make([][]string, colCount)
		for c := 0; c < colCount; c++ {
			raw := ""
			if c < len(row) {
				raw = row[c]
			}
			dir := ClassifyDirection(raw)
			laid := LayoutLines(raw, dir, cellOpts.Width, cellOpts)
			if len(laid) == 0 {
				laid = []string{""}
			} else if opts.Width <= 0 && len(laid) > 1 {
				laid = []string{strings.Join(laid, " ")}
			}
			rendered[r][c] = laid
			if len(laid) > rowHeights[r] {
				rowHeights[r] = len(laid)
			}
			for _, cellLine := range laid {
				if w := VisibleWidth(cellLine); w > colWidths[c] {
					colWidths[c] = w
				}
			}
		}
	}

	var out []string
	for r, row := range rendered {
		for lineIdx := 0; lineIdx < rowHeights[r]; lineIdx++ {
			var parts []string
			if hasArabic {
				for c := colCount - 1; c >= 0; c-- {
					cell := ""
					if lineIdx < len(row[c]) {
						cell = row[c][lineIdx]
					}
					pad := max(0, colWidths[c]-VisibleWidth(cell))
					parts = append(parts, strings.Repeat(" ", pad)+cell)
				}
			} else {
				for c := 0; c < colCount; c++ {
					cell := ""
					if lineIdx < len(row[c]) {
						cell = row[c][lineIdx]
					}
					pad := max(0, colWidths[c]-VisibleWidth(cell))
					parts = append(parts, cell+strings.Repeat(" ", pad))
				}
			}
			line := "| " + strings.Join(parts, " | ") + " |"
			if hasArabic && opts.RightAlign {
				line = padRightAligned(line, opts.Width)
			}
			out = append(out, line)
		}
		if r == 0 {
			var sepParts []string
			if hasArabic {
				for c := colCount - 1; c >= 0; c-- {
					sepParts = append(sepParts, strings.Repeat("-", max(3, colWidths[c])))
				}
			} else {
				for c := 0; c < colCount; c++ {
					sepParts = append(sepParts, strings.Repeat("-", max(3, colWidths[c])))
				}
			}
			sep := "|-" + strings.Join(sepParts, "-|-") + "-|"
			if hasArabic && opts.RightAlign {
				sep = padRightAligned(sep, opts.Width)
			}
			out = append(out, sep)
		}
	}
	return out
}

func padRightAligned(s string, width int) string {
	pad := width - VisibleWidth(s)
	if pad <= 0 {
		return s
	}
	return strings.Repeat(" ", pad) + s
}

func parseListLine(line string) (indent int, ordered bool, numStr, text string, ok bool) {
	expanded := strings.ReplaceAll(line, "\t", "  ")
	if m := reOrderedItem.FindStringSubmatch(expanded); m != nil {
		if _, err := strconv.Atoi(m[2]); err == nil {
			return len(m[1]), true, m[2], strings.TrimSpace(m[3]), true
		}
	}
	if m := reUnordItem.FindStringSubmatch(expanded); m != nil {
		return len(m[1]), false, "", strings.TrimSpace(m[2]), true
	}
	return 0, false, "", "", false
}

// ParseFenceStart parses a Markdown code-fence opener (``` or ~~~).
func ParseFenceStart(trimmed string) (byte, int, string, bool) {
	if len(trimmed) < 3 {
		return 0, 0, "", false
	}
	ch := trimmed[0]
	if ch != '`' && ch != '~' {
		return 0, 0, "", false
	}
	count := 0
	for count < len(trimmed) && trimmed[count] == ch {
		count++
	}
	if count < 3 {
		return 0, 0, "", false
	}
	rest := strings.TrimSpace(trimmed[count:])
	if ch == '`' && strings.ContainsRune(rest, '`') {
		return 0, 0, "", false
	}
	lang := rest
	if idx := strings.IndexAny(lang, " \t"); idx >= 0 {
		lang = lang[:idx]
	}
	return ch, count, lang, true
}

// IsFenceEnd reports whether trimmed closes an active Markdown code fence.
func IsFenceEnd(trimmed string, ch byte, minLen int) bool {
	if len(trimmed) < minLen {
		return false
	}
	count := 0
	for count < len(trimmed) && trimmed[count] == ch {
		count++
	}
	if count < minLen {
		return false
	}
	return strings.TrimSpace(trimmed[count:]) == ""
}

func splitTableRow(row string) []string {
	s := strings.TrimSpace(row)
	s = strings.TrimPrefix(s, "|")
	s = strings.TrimSuffix(s, "|")
	parts := strings.Split(s, "|")
	for i := range parts {
		parts[i] = strings.TrimSpace(parts[i])
	}
	return parts
}

func stripLeadingANSI(line string) string {
	pos := 0
	for pos < len(line) && line[pos] == 0x1b {
		pos = skipANSISeq(line, pos)
	}
	return line[pos:]
}

func isDiffStartLine(lines []string, idx int) bool {
	rest := stripLeadingANSI(lines[idx])
	if strings.HasPrefix(rest, "diff --git ") {
		return true
	}
	if strings.HasPrefix(rest, "@@ ") && strings.Contains(rest[3:], " @@") {
		return true
	}
	if strings.HasPrefix(rest, "--- ") && !reHorizRule.MatchString(rest) && idx+1 < len(lines) {
		nextRest := stripLeadingANSI(lines[idx+1])
		if strings.HasPrefix(nextRest, "+++ ") {
			return true
		}
	}
	return false
}

func isDiffBodyLine(line string) bool {
	rest := stripLeadingANSI(line)
	if rest == "" {
		return false
	}
	for _, pfx := range []string{
		"diff --git ", "index ", "--- ", "+++ ",
		"new file mode ", "deleted file mode ",
		"rename from ", "rename to ", "@@ ", `\ No newline`,
	} {
		if strings.HasPrefix(rest, pfx) {
			return true
		}
	}
	return rest[0] == '+' || rest[0] == '-' || rest[0] == ' '
}

func isTreeLine(line string) bool {
	_, ok := tryTransformTreeLine(line)
	return ok
}

func hasProgressBar(line string) bool {
	return isolateProgressTokens(line) != line
}

func stripBlockedOSCs(s string) string {
	for pass := 0; pass < 4; pass++ {
		next := stripBlockedOSCsOnce(s)
		if next == s {
			return next
		}
		s = next
	}
	return s
}

func stripBlockedOSCsOnce(s string) string {
	var b strings.Builder
	b.Grow(len(s))
	for i := 0; i < len(s); {
		if (s[i] == 0x1B && i+1 < len(s) && s[i+1] == ']') ||
			(s[i] == 0xC2 && i+1 < len(s) && s[i+1] == 0x9D) {
			end := -1
			stLen := 0
			hasNestedOSC := false
			for j := i + 2; j < len(s); j++ {
				if (s[j] == 0x1B && j+1 < len(s) && s[j+1] == ']') ||
					(s[j] == 0xC2 && j+1 < len(s) && s[j+1] == 0x9D) {
					hasNestedOSC = true
				}
				if s[j] == 0x07 || s[j] == 0x18 || s[j] == 0x1A {
					end = j
					stLen = 1
					break
				}
				if s[j] == 0x1B && j+1 < len(s) && s[j+1] == '\\' {
					end = j
					stLen = 2
					break
				}
				if s[j] == 0xC2 && j+1 < len(s) && s[j+1] == 0x9C {
					end = j
					stLen = 2
					break
				}
			}
			payloadEnd := end
			if payloadEnd == -1 {
				payloadEnd = len(s)
			}
			seq := []byte("\x1b]" + s[i+2:payloadEnd])
			if isBlockedOSC(seq) || end == -1 {
				if end == -1 {
					i = len(s)
				} else {
					i = end + stLen
				}
				continue
			}
			if !hasNestedOSC {
				b.WriteString(s[i : end+stLen])
				i = end + stLen
				continue
			}
		}
		b.WriteByte(s[i])
		i++
	}
	return b.String()
}
