package bidi

import (
	"strings"
	"unicode/utf8"
)

type structSeg struct {
	text  string
	delim bool
}

// TransformStructuredLine isolates developer structured output (box-drawing tables,
// Markdown tables, git diff gutters, tree prefixes, and progress bars) so structural
// borders and gutters remain column-aligned while RTL payloads shape and reorder cleanly.
func TransformStructuredLine(line string, width int) string {
	if line == "" || isPureBorderLine(line) {
		return line
	}

	// 1. git diff / unified diff gutter pinning
	if out, ok := tryTransformDiffLine(line); ok {
		return out
	}

	// 2. Tree-view prefix pinning (├──, └──, │   )
	if out, ok := tryTransformTreeLine(line); ok {
		return out
	}

	// 3. Box-drawing or Markdown table cell isolation with Lam-Alef deficit compensation
	hasBoxDelim := containsBoxVertical(line)
	mdMode := !hasBoxDelim && isMarkdownTableLine(line)
	if hasBoxDelim || mdMode {
		segs := splitStructural(line, mdMode)
		var out strings.Builder
		out.Grow(len(line) + 16)

		for _, s := range segs {
			if s.delim {
				out.WriteString(s.text)
				continue
			}
			origW := VisibleWidth(s.text)
			visual := TransformANSILine(isolateProgressTokens(s.text), 0)
			visual = stripIsolateControls(visual)
			shapedW := VisibleWidth(visual)

			deficit := origW - shapedW
			isRTL := ClassifyDirection(stripANSISequences(s.text)) == "rtl"
			switch {
			case deficit > 0 && isRTL:
				out.WriteString(strings.Repeat(" ", deficit))
				out.WriteString(visual)
			case deficit > 0:
				out.WriteString(visual)
				out.WriteString(strings.Repeat(" ", deficit))
			case deficit < 0:
				out.WriteString(trimOuterSpaces(visual, -deficit, isRTL))
			default:
				out.WriteString(visual)
			}
		}
		return out.String()
	}

	// 4. Progress bar LRI/PDI isolation (stripped before emit)
	isolated := isolateProgressTokens(line)
	if isolated != line {
		res := TransformANSILine(isolated, width)
		return stripIsolateControls(res)
	}

	return TransformANSILine(line, width)
}

func isPureBorderLine(line string) bool {
	hasBox := false
	for i := 0; i < len(line); {
		if line[i] == 0x1b {
			i = skipANSISeq(line, i)
			continue
		}
		r, sz := utf8.DecodeRuneInString(line[i:])
		if r >= 0x2500 && r <= 0x257F {
			hasBox = true
		} else if r != ' ' && r != '\t' {
			return false
		}
		i += sz
	}
	return hasBox
}

func containsBoxVertical(line string) bool {
	count := 0
	for i := 0; i < len(line); {
		if line[i] == 0x1b {
			i = skipANSISeq(line, i)
			continue
		}
		r, sz := utf8.DecodeRuneInString(line[i:])
		if isBoxVertical(r) {
			count++
			if count >= 2 {
				return true
			}
		}
		i += sz
	}
	return false
}

func isBoxVertical(r rune) bool {
	switch r {
	case '│', '┃', '║', '┆', '┇', '┊', '┋', '╎', '╏':
		return true
	default:
		return false
	}
}

func isMarkdownTableLine(line string) bool {
	pipes := 0
	inTicks := 0
	for i := 0; i < len(line); {
		if line[i] == 0x1b {
			i = skipANSISeq(line, i)
			continue
		}
		if line[i] == '\\' && i+1 < len(line) && inTicks == 0 {
			i += 2
			continue
		}
		if line[i] == '`' {
			n := countByteRun(line, i, '`')
			if inTicks == 0 {
				inTicks = n
			} else if inTicks == n {
				inTicks = 0
			}
			i += n
			continue
		}
		if line[i] == '|' && inTicks == 0 {
			pipes++
			if pipes >= 2 {
				return true
			}
		}
		i++
	}
	return false
}

func splitStructural(line string, mdMode bool) []structSeg {
	var segs []structSeg
	start := 0
	inCodeTicks := 0

	for i := 0; i < len(line); {
		if line[i] == 0x1b {
			i = skipANSISeq(line, i)
			continue
		}
		if mdMode {
			if line[i] == '\\' && i+1 < len(line) && inCodeTicks == 0 {
				i += 2
				continue
			}
			if line[i] == '`' {
				n := countByteRun(line, i, '`')
				if inCodeTicks == 0 {
					inCodeTicks = n
				} else if inCodeTicks == n {
					inCodeTicks = 0
				}
				i += n
				continue
			}
		}
		r, sz := utf8.DecodeRuneInString(line[i:])
		isDelim := isBoxVertical(r) || (mdMode && inCodeTicks == 0 && r == '|')
		if isDelim {
			if i > start {
				segs = append(segs, structSeg{text: line[start:i]})
			}
			segs = append(segs, structSeg{text: line[i : i+sz], delim: true})
			start = i + sz
		}
		i += sz
	}
	if start < len(line) {
		segs = append(segs, structSeg{text: line[start:]})
	}
	return segs
}

func tryTransformDiffLine(line string) (string, bool) {
	// Skip leading ANSI SGR/CSI sequences.
	pos := 0
	for pos < len(line) && line[pos] == 0x1b {
		pos = skipANSISeq(line, pos)
	}
	lead := line[:pos]
	rest := line[pos:]
	if rest == "" {
		return "", false
	}

	// File/index headers: keep strictly LTR.
	for _, pfx := range []string{"diff --git ", "index ", "--- ", "+++ ", "new file mode ", "deleted file mode ", "rename from ", "rename to "} {
		if strings.HasPrefix(rest, pfx) {
			return line, true
		}
	}

	// Hunk header: @@ -12,4 +12,5 @@ [optional context]
	if strings.HasPrefix(rest, "@@ ") {
		if end := strings.Index(rest[3:], " @@"); end >= 0 {
			splitAt := 3 + end + 3
			hunkPrefix := rest[:splitAt]
			hunkContext := rest[splitAt:]
			if ContainsRTL(hunkContext) {
				return lead + hunkPrefix + TransformANSILine(hunkContext, 0), true
			}
			return line, true
		}
	}

	// Unified diff content lines (+, -, or combined ++, +-, -+, " +", " -").
	// Avoid false-positives on uncolored Markdown bullet lists ("- item" / "+ item").
	gutterLen := 0
	if len(rest) >= 2 && (rest[:2] == "++" || rest[:2] == "+-" || rest[:2] == "-+" || rest[:2] == " +" || rest[:2] == " -") {
		gutterLen = 2
	} else if (rest[0] == '+' || rest[0] == '-') && (lead != "" || len(rest) == 1 || (rest[1] != ' ' && rest[1] != '\t')) {
		gutterLen = 1
	}
	if gutterLen > 0 {
		gutter := rest[:gutterLen]
		payload := rest[gutterLen:]
		return lead + gutter + TransformANSILine(payload, 0), true
	}

	return "", false
}

func tryTransformTreeLine(line string) (string, bool) {
	i := 0
	hasTreeBranch := false
	for i < len(line) {
		if line[i] == 0x1b {
			i = skipANSISeq(line, i)
			continue
		}
		r, sz := utf8.DecodeRuneInString(line[i:])
		switch r {
		case '├', '└', '┣', '┗', '╠', '╚', '╰':
			hasTreeBranch = true
			i += sz
		case '│', '┃', '║', '─', '━', '═', ' ', '\u00A0', '\t':
			i += sz
		default:
			if !hasTreeBranch {
				return "", false
			}
			prefix := line[:i]
			payload := line[i:]
			return prefix + TransformANSILine(payload, 0), true
		}
	}
	return "", false
}

func isolateProgressTokens(line string) string {
	// Fast exit if no '[' or block/bar rune is present.
	if !strings.ContainsAny(line, "[") && !containsProgressBarRune(line) {
		return line
	}
	var b strings.Builder
	b.Grow(len(line) + 8)
	changed := false
	i := 0
	for i < len(line) {
		if line[i] == 0x1b {
			next := skipANSISeq(line, i)
			b.WriteString(line[i:next])
			i = next
			continue
		}
		// Bracketed ASCII progress bar: [=====>    ] optionally followed by " 45%"
		if line[i] == '[' {
			if end, ok := matchASCIIProgressBar(line, i); ok {
				b.WriteRune('\u2066') // LRI
				b.WriteString(line[i:end])
				b.WriteRune('\u2069') // PDI
				i = end
				changed = true
				continue
			}
		}
		// Block/bar rune run (>= 2 chars) optionally followed by " 45%"
		r, sz := utf8.DecodeRuneInString(line[i:])
		if isProgressBarRune(r) {
			j := i + sz
			cnt := 1
			for j < len(line) {
				nr, nsz := utf8.DecodeRuneInString(line[j:])
				if !isProgressBarRune(nr) {
					break
				}
				cnt++
				j += nsz
			}
			if cnt >= 2 {
				j = consumeTrailingMetric(line, j)
				b.WriteRune('\u2066')
				b.WriteString(line[i:j])
				b.WriteRune('\u2069')
				i = j
				changed = true
				continue
			}
		}
		b.WriteString(line[i : i+sz])
		i += sz
	}
	if !changed {
		return line
	}
	return b.String()
}

func matchASCIIProgressBar(s string, start int) (int, bool) {
	end := strings.IndexByte(s[start+1:], ']')
	if end < 0 {
		return 0, false
	}
	inner := s[start+1 : start+1+end]
	if len(inner) < 2 {
		return 0, false
	}
	for i := 0; i < len(inner); i++ {
		switch inner[i] {
		case '=', '>', '#', '-', '.', '*', 'o', 'O', ' ':
		default:
			return 0, false
		}
	}
	fullEnd := consumeTrailingMetric(s, start+1+end+1)
	return fullEnd, true
}

func consumeTrailingMetric(s string, pos int) int {
	j := pos
	for j < len(s) && s[j] == ' ' {
		j++
	}
	if j >= len(s) || s[j] < '0' || s[j] > '9' {
		return pos
	}
	k := j
	for k < len(s) && ((s[k] >= '0' && s[k] <= '9') || s[k] == '.' || s[k] == '/') {
		k++
	}
	if k < len(s) && s[k] == '%' {
		return k + 1
	}
	if strings.ContainsRune(s[j:k], '/') {
		return k
	}
	return pos
}

func isProgressBarRune(r rune) bool {
	if r >= 0x2580 && r <= 0x259F {
		return true
	}
	switch r {
	case '━', '─', '╸', '╺', '▰', '▱', '●', '○':
		return true
	default:
		return false
	}
}

func containsProgressBarRune(s string) bool {
	for _, r := range s {
		if isProgressBarRune(r) {
			return true
		}
	}
	return false
}

func stripIsolateControls(s string) string {
	if !strings.ContainsAny(s, "\u2066\u2067\u2068\u2069") {
		return s
	}
	return strings.NewReplacer("\u2066", "", "\u2067", "", "\u2068", "", "\u2069", "").Replace(s)
}

func skipANSISeq(s string, i int) int {
	if i+1 >= len(s) {
		return len(s)
	}
	switch s[i+1] {
	case '[':
		for j := i + 2; j < len(s); j++ {
			if s[j] >= 0x40 && s[j] <= 0x7E {
				return j + 1
			}
		}
		return len(s)
	case ']':
		for j := i + 2; j < len(s); j++ {
			if s[j] == 0x07 {
				return j + 1
			}
			if s[j] == 0x1b && j+1 < len(s) && s[j+1] == '\\' {
				return j + 2
			}
		}
		return len(s)
	default:
		return i + 2
	}
}

func countByteRun(s string, i int, b byte) int {
	j := i
	for j < len(s) && s[j] == b {
		j++
	}
	return j - i
}

func trimOuterSpaces(s string, n int, fromLeft bool) string {
	for n > 0 {
		if fromLeft && strings.HasPrefix(s, " ") {
			s = s[1:]
		} else if !fromLeft && strings.HasSuffix(s, " ") {
			s = s[:len(s)-1]
		} else {
			break
		}
		n--
	}
	return s
}
