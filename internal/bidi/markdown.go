package bidi

import (
	"fmt"
	"html"
	"net/url"
	"regexp"
	"strings"
)

var (
	reHeadingLine = regexp.MustCompile(`^(#{1,6})\s+(.*)$`)
	reOrderedItem = regexp.MustCompile(`^(\s*)(\d+)[.)]\s+(.*)$`)
	reUnordItem   = regexp.MustCompile(`^(\s*)(?:[-*+]|•)\s+(.*)$`)
	reHorizRule   = regexp.MustCompile(`^\s*(?:---+|\*\*\*+|___+)\s*$`)
	reTableSep    = regexp.MustCompile(`^\s*\|?(?:\s*:?-{2,}:?\s*\|)+(?:\s*:?-{2,}:?\s*\|?)?\s*$`)
)

// RenderMarkdown converts Markdown prose, lists, tables, and fenced code blocks
// into BiDi-safe semantic HTML without mutating or reordering the logical Unicode text.
func RenderMarkdown(md string) string {
	normalized := strings.ReplaceAll(md, "\r\n", "\n")
	lines := strings.Split(normalized, "\n")

	var out strings.Builder
	out.Grow(len(normalized) + len(normalized)/4)

	i := 0
	n := len(lines)

	for i < n {
		line := lines[i]
		trimmed := strings.TrimSpace(line)

		if trimmed == "" {
			i++
			continue
		}

		// 1. Fenced code blocks (``` or ~~~)
		if fenceChar, fenceLen, lang, ok := parseFenceStart(trimmed); ok {
			i++
			var codeLines []string
			for i < n {
				endTrim := strings.TrimSpace(lines[i])
				if isFenceEnd(endTrim, fenceChar, fenceLen) {
					i++
					break
				}
				codeLines = append(codeLines, lines[i])
				i++
			}
			writeCodeCard(&out, lang, strings.Join(codeLines, "\n"))
			continue
		}

		// 2. Horizontal rules
		if reHorizRule.MatchString(line) {
			out.WriteString(`<hr class="md-hr">`)
			i++
			continue
		}

		// 3. ATX Headings
		if m := reHeadingLine.FindStringSubmatch(trimmed); m != nil {
			level := len(m[1])
			headingText := strings.TrimSpace(m[2])
			dir := ClassifyDirection(headingText)
			fmt.Fprintf(&out, `<h%d dir="%s" class="md-heading">%s</h%d>`, level, dir, renderInline(headingText), level)
			i++
			continue
		}

		// 4. Tables (header row with | followed by separator row)
		if i+1 < n && strings.Contains(line, "|") && reTableSep.MatchString(lines[i+1]) {
			var tableRows []string
			tableRows = append(tableRows, line)
			i += 2 // skip header and separator
			for i < n {
				rowTrim := strings.TrimSpace(lines[i])
				if rowTrim == "" || !strings.Contains(lines[i], "|") {
					break
				}
				tableRows = append(tableRows, lines[i])
				i++
			}
			writeTable(&out, tableRows)
			continue
		}

		// 5. Blockquotes
		if strings.HasPrefix(trimmed, ">") {
			var qLines []string
			for i < n {
				qTrim := strings.TrimSpace(lines[i])
				if qTrim == "" || !strings.HasPrefix(qTrim, ">") {
					break
				}
				qBody := strings.TrimPrefix(qTrim, ">")
				qBody = strings.TrimPrefix(qBody, " ")
				qLines = append(qLines, qBody)
				i++
			}
			joined := strings.Join(qLines, " ")
			dir := ClassifyDirection(joined)
			fmt.Fprintf(&out, `<blockquote dir="%s" class="md-quote">%s</blockquote>`, dir, renderInline(joined))
			continue
		}

		// 6. Ordered and Unordered Lists (with nesting support)
		if _, _, _, ok := parseListItem(line); ok {
			var items []parsedListItem
			for i < n {
				indent, ordered, text, ok := parseListItem(lines[i])
				if !ok {
					// Check for blank line separating tight/loose list items
					if strings.TrimSpace(lines[i]) == "" && i+1 < n {
						if _, _, _, nextOK := parseListItem(lines[i+1]); nextOK {
							i++
							continue
						}
					}
					break
				}
				items = append(items, parsedListItem{
					indent:  indent,
					ordered: ordered,
					text:    text,
				})
				i++
			}
			writeList(&out, items)
			continue
		}

		// 7. Paragraph block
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
			if _, _, _, ok := parseListItem(cur); ok {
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
		fmt.Fprintf(&out, `<p dir="%s" class="md-p">%s</p>`, dir, renderInline(joined))
	}

	return out.String()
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

func writeCodeCard(out *strings.Builder, lang, code string) {
	langLabel := html.EscapeString(lang)
	if langLabel == "" {
		langLabel = "text"
	}
	out.WriteString(`<div class="code-card" dir="ltr"><div class="code-header"><span class="code-lang">`)
	out.WriteString(langLabel)
	out.WriteString(`</span><button type="button" class="copy-code-btn">Copy</button></div><pre dir="ltr"><code>`)
	out.WriteString(html.EscapeString(code))
	out.WriteString(`</code></pre></div>`)
}

type parsedListItem struct {
	indent  int
	ordered bool
	text    string
}

func parseListItem(line string) (indent int, ordered bool, text string, ok bool) {
	expanded := strings.ReplaceAll(line, "\t", "  ")
	if m := reOrderedItem.FindStringSubmatch(expanded); m != nil {
		return len(m[1]), true, strings.TrimSpace(m[3]), true
	}
	if m := reUnordItem.FindStringSubmatch(expanded); m != nil {
		return len(m[1]), false, strings.TrimSpace(m[2]), true
	}
	return 0, false, "", false
}

func writeList(out *strings.Builder, items []parsedListItem) {
	if len(items) == 0 {
		return
	}

	type stackEntry struct {
		ordered bool
		indent  int
		tag     string
		liOpen  bool
	}

	// Determine majority direction for a list group at or below a given index.
	dirForGroup := func(startIdx int) string {
		rtl, total := 0, 0
		baseIndent := items[startIdx].indent
		for j := startIdx; j < len(items); j++ {
			if items[j].indent < baseIndent {
				break
			}
			if items[j].indent == baseIndent {
				total++
				if ClassifyDirection(items[j].text) == "rtl" {
					rtl++
				}
			}
		}
		if rtl > 0 && rtl*2 >= total {
			return "rtl"
		}
		return "ltr"
	}

	var stack []stackEntry
	openList := func(ordered bool, indent int, idx int) {
		tag := "ul"
		if ordered {
			tag = "ol"
		}
		dir := dirForGroup(idx)
		fmt.Fprintf(out, `<%s dir="%s" class="md-list">`, tag, dir)
		stack = append(stack, stackEntry{ordered: ordered, indent: indent, tag: tag})
	}

	closeTop := func() {
		top := &stack[len(stack)-1]
		if top.liOpen {
			out.WriteString(`</li>`)
		}
		fmt.Fprintf(out, `</%s>`, top.tag)
		stack = stack[:len(stack)-1]
	}

	openList(items[0].ordered, items[0].indent, 0)

	for idx, item := range items {
		top := &stack[len(stack)-1]
		if item.indent > top.indent {
			openList(item.ordered, item.indent, idx)
			top = &stack[len(stack)-1]
		} else {
			for len(stack) > 1 && item.indent < stack[len(stack)-1].indent {
				closeTop()
			}
			top = &stack[len(stack)-1]
			if item.ordered != top.ordered {
				closeTop()
				openList(item.ordered, item.indent, idx)
				top = &stack[len(stack)-1]
			}
		}

		if top.liOpen {
			out.WriteString(`</li>`)
			top.liOpen = false
		}

		itemDir := ClassifyDirection(item.text)
		fmt.Fprintf(out, `<li dir="%s" class="md-li">%s`, itemDir, renderInline(item.text))
		top.liOpen = true
	}

	for len(stack) > 0 {
		closeTop()
	}
}

func writeTable(out *strings.Builder, rows []string) {
	if len(rows) == 0 {
		return
	}

	parsed := make([][]string, len(rows))
	hasArabic := false
	for r, row := range rows {
		cells := splitTableRow(row)
		for _, c := range cells {
			if ContainsArabic(c) {
				hasArabic = true
			}
		}
		parsed[r] = cells
	}

	tableDir := "ltr"
	if hasArabic {
		tableDir = "rtl"
	}

	fmt.Fprintf(out, `<div class="table-wrap"><table dir="%s" class="md-table"><thead><tr>`, tableDir)
	for _, h := range parsed[0] {
		fmt.Fprintf(out, `<th dir="%s">%s</th>`, ClassifyDirection(h), renderInline(h))
	}
	out.WriteString(`</tr></thead>`)

	if len(parsed) > 1 {
		out.WriteString(`<tbody>`)
		for _, row := range parsed[1:] {
			out.WriteString(`<tr>`)
			for _, c := range row {
				fmt.Fprintf(out, `<td dir="%s">%s</td>`, ClassifyDirection(c), renderInline(c))
			}
			out.WriteString(`</tr>`)
		}
		out.WriteString(`</tbody>`)
	}
	out.WriteString(`</table></div>`)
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

// renderInline tokenizes inline Markdown constructs (code spans, links, bold,
// italic) before HTML-escaping and isolating plain-text technical tokens.
func renderInline(raw string) string {
	var out strings.Builder
	var plain strings.Builder
	out.Grow(len(raw) + 32)

	flushPlain := func() {
		if plain.Len() > 0 {
			escaped := html.EscapeString(plain.String())
			out.WriteString(IsolateTechnicalTokens(escaped))
			plain.Reset()
		}
	}

	i := 0
	n := len(raw)

	for i < n {
		// 1. Inline code span (`...` or ``...``)
		if raw[i] == '`' {
			tickCount := 0
			for i+tickCount < n && raw[i+tickCount] == '`' {
				tickCount++
			}
			delim := raw[i : i+tickCount]
			closeIdx := strings.Index(raw[i+tickCount:], delim)
			if closeIdx >= 0 {
				flushPlain()
				code := raw[i+tickCount : i+tickCount+closeIdx]
				out.WriteString(`<code dir="ltr" class="inline-code">`)
				out.WriteString(html.EscapeString(code))
				out.WriteString(`</code>`)
				i += tickCount + closeIdx + tickCount
				continue
			}
		}

		// 2. Markdown link [label](href)
		if raw[i] == '[' {
			if label, href, nextIdx, ok := parseMarkdownLink(raw, i); ok {
				if chipHTML, handled := renderLinkToken(label, href); handled {
					flushPlain()
					out.WriteString(chipHTML)
					i = nextIdx
					continue
				}
			}
		}

		// 3. Bold (**...**)
		if i+1 < n && raw[i] == '*' && raw[i+1] == '*' {
			if closeIdx := findClosingStarDelim(raw, i+2, "**"); closeIdx >= 0 {
				flushPlain()
				inner := raw[i+2 : closeIdx]
				out.WriteString(`<strong>`)
				out.WriteString(renderInline(inner))
				out.WriteString(`</strong>`)
				i = closeIdx + 2
				continue
			}
		}

		// 4. Italic (*...*)
		if raw[i] == '*' && (i+1 < n && raw[i+1] != ' ' && raw[i+1] != '*') {
			if closeIdx := findClosingSingleStar(raw, i+1); closeIdx >= 0 {
				flushPlain()
				inner := raw[i+1 : closeIdx]
				out.WriteString(`<em>`)
				out.WriteString(renderInline(inner))
				out.WriteString(`</em>`)
				i = closeIdx + 1
				continue
			}
		}

		plain.WriteByte(raw[i])
		i++
	}

	flushPlain()
	return out.String()
}

func parseMarkdownLink(s string, start int) (label, href string, nextIdx int, ok bool) {
	if start >= len(s) || s[start] != '[' {
		return "", "", 0, false
	}
	depth := 0
	labelEnd := -1
	for i := start; i < len(s); i++ {
		if s[i] == '[' {
			depth++
		} else if s[i] == ']' {
			depth--
			if depth == 0 {
				labelEnd = i
				break
			}
		} else if s[i] == '\n' {
			return "", "", 0, false
		}
	}
	if labelEnd < 0 || labelEnd+1 >= len(s) || s[labelEnd+1] != '(' {
		return "", "", 0, false
	}

	pDepth := 0
	hrefEnd := -1
	for i := labelEnd + 1; i < len(s); i++ {
		if s[i] == '(' {
			pDepth++
		} else if s[i] == ')' {
			pDepth--
			if pDepth == 0 {
				hrefEnd = i
				break
			}
		} else if s[i] == '\n' {
			return "", "", 0, false
		}
	}
	if hrefEnd < 0 {
		return "", "", 0, false
	}
	return s[start+1 : labelEnd], strings.TrimSpace(s[labelEnd+2 : hrefEnd]), hrefEnd + 1, true
}

func renderLinkToken(label, href string) (string, bool) {
	lower := strings.ToLower(href)
	switch {
	case strings.HasPrefix(lower, "file:///"):
		localPath, displayTitle := normalizeFileURI(href)
		escapedLabel := html.EscapeString(label)
		return fmt.Sprintf(
			`<button type="button" class="file-link-chip" dir="ltr" data-local-path="%s" title="Click to copy local path: %s">%s</button>`,
			html.EscapeString(localPath),
			html.EscapeString(displayTitle),
			escapedLabel,
		), true
	case strings.HasPrefix(lower, "http://"), strings.HasPrefix(lower, "https://"):
		escapedHref := html.EscapeString(href)
		escapedLabel := html.EscapeString(label)
		if !ContainsArabic(label) {
			return fmt.Sprintf(
				`<a href="%s" target="_blank" rel="noopener noreferrer" class="md-link"><bdi dir="ltr">%s</bdi></a>`,
				escapedHref, escapedLabel,
			), true
		}
		return fmt.Sprintf(
			`<a href="%s" target="_blank" rel="noopener noreferrer" class="md-link">%s</a>`,
			escapedHref, escapedLabel,
		), true
	default:
		return "", false
	}
}

func normalizeFileURI(rawURI string) (localPath, displayTitle string) {
	stripped := rawURI[len("file:///"):]
	fragment := ""
	if idx := strings.IndexByte(stripped, '#'); idx >= 0 {
		fragment = stripped[idx:]
		stripped = stripped[:idx]
	}
	if unescaped, err := url.PathUnescape(stripped); err == nil {
		stripped = unescaped
	}
	// Convert forward slashes to Windows backslashes when URI starts with drive letter (e.g. C:/...)
	if len(stripped) >= 2 && stripped[1] == ':' {
		stripped = strings.ReplaceAll(stripped, "/", `\`)
	} else {
		stripped = "/" + stripped
	}
	return stripped, stripped + fragment
}

func findClosingStarDelim(s string, start int, delim string) int {
	for i := start; i <= len(s)-len(delim); i++ {
		if s[i:i+len(delim)] == delim && i > start {
			return i
		}
	}
	return -1
}

func findClosingSingleStar(s string, start int) int {
	for i := start; i < len(s); i++ {
		if s[i] == '*' {
			if i+1 < len(s) && s[i+1] == '*' {
				i++
				continue
			}
			if i > start && s[i-1] != ' ' {
				return i
			}
		}
	}
	return -1
}
