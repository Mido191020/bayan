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
		return strings.ReplaceAll(md, "\r\n", "\n")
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
		if ch, minLen, lang, ok := parseFenceStart(trimmed); ok {
			i++
			var codeLines []string
			for i < n {
				if isFenceEnd(strings.TrimSpace(lines[i]), ch, minLen) {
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
			hr := strings.Repeat("─", minInt(opts.Width, 64))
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
			avail := maxInt(20, opts.Width-3)
			laid := LayoutLines(joined, dir, avail, opts)
			bar := "│"
			if opts.Color {
				bar = "\x1b[38;5;75m│\x1b[0m"
			}
			for _, ln := range laid {
				if dir == "rtl" && opts.RightAlign {
					pad := maxInt(0, opts.Width-VisibleWidth(ln)-2)
					out = append(out, strings.Repeat(" ", pad)+ln+" "+bar)
				} else {
					out = append(out, bar+" "+ln)
				}
			}
			out = append(out, "")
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
			if _, _, _, ok := parseFenceStart(curTrim); ok {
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
	nest := minInt(indent/2, 4) * 2
	dir := ClassifyDirection(text)

	marker := "•"
	if ordered {
		marker = numStr + "."
	}
	markerW := VisibleWidth(marker) + 1
	avail := maxInt(20, opts.Width-nest-markerW)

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
			pad := maxInt(0, opts.Width-VisibleWidth(ln)-VisibleWidth(rightSuffix))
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
	boxW := minInt(opts.Width, maxInt(36, opts.Width-2))
	fillLen := maxInt(2, boxW-2-VisibleWidth(headerLabel))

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

	// Render each cell individually without right-padding.
	cellOpts := Options{
		Width:       maxInt(16, opts.Width/colCount),
		Color:       opts.Color,
		RightAlign:  false,
		DisableBiDi: opts.DisableBiDi,
	}

	rendered := make([][]string, len(parsed))
	colWidths := make([]int, colCount)
	for r, row := range parsed {
		rendered[r] = make([]string, colCount)
		for c := 0; c < colCount; c++ {
			raw := ""
			if c < len(row) {
				raw = row[c]
			}
			dir := ClassifyDirection(raw)
			laid := LayoutLines(raw, dir, cellOpts.Width, cellOpts)
			cellText := strings.Join(laid, " ")
			rendered[r][c] = cellText
			if w := VisibleWidth(cellText); w > colWidths[c] {
				colWidths[c] = w
			}
		}
	}

	var out []string
	for r, row := range rendered {
		var parts []string
		if hasArabic {
			for c := colCount - 1; c >= 0; c-- {
				cell := row[c]
				pad := maxInt(0, colWidths[c]-VisibleWidth(cell))
				parts = append(parts, strings.Repeat(" ", pad)+cell)
			}
		} else {
			for c := 0; c < colCount; c++ {
				cell := row[c]
				pad := maxInt(0, colWidths[c]-VisibleWidth(cell))
				parts = append(parts, cell+strings.Repeat(" ", pad))
			}
		}
		line := "| " + strings.Join(parts, " | ") + " |"
		if hasArabic && opts.RightAlign {
			line = padRightAligned(line, opts.Width)
		}
		out = append(out, line)
		if r == 0 {
			var sepParts []string
			if hasArabic {
				for c := colCount - 1; c >= 0; c-- {
					sepParts = append(sepParts, strings.Repeat("-", maxInt(3, colWidths[c])))
				}
			} else {
				for c := 0; c < colCount; c++ {
					sepParts = append(sepParts, strings.Repeat("-", maxInt(3, colWidths[c])))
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

func parseFenceStart(trimmed string) (byte, int, string, bool) {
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

func isFenceEnd(trimmed string, ch byte, minLen int) bool {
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

func minInt(a, b int) int {
	if a < b {
		return a
	}
	return b
}

func maxInt(a, b int) int {
	if a > b {
		return a
	}
	return b
}
