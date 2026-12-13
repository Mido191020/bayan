package bidi

import (
	"strings"
	"unicode"
	"unicode/utf8"
)

// Options controls terminal width, ANSI colors, RTL alignment, and raw toggle.
type Options struct {
	Width       int  // Terminal column width (default 90)
	Color       bool // Emit ANSI SGR color/style escapes
	RightAlign  bool // Flush-right align RTL lines to Width
	DisableBiDi bool // Bypass shaping & BiDi reordering (raw logical text)
}

type segKind int

const (
	segSpace segKind = iota
	segRTL
	segLTR
	segNeutral
)

type spanStyle uint8

const (
	styleNone spanStyle = 0
	styleBold spanStyle = 1 << iota
	styleItalic
	styleCode
	styleLink
)

type lineToken struct {
	kind    segKind
	text    string
	style   spanStyle
	rawSGR  string
	rawOSC8 string
	width   int
	level   int
}

// RuneWidth returns the monospace terminal cell width of r.
func RuneWidth(r rune) int {
	if r < 32 || r == 0x7F {
		return 0
	}
	if IsArabicCombining(r) || unicode.Is(unicode.Mn, r) || unicode.Is(unicode.Me, r) || unicode.Is(unicode.Cf, r) {
		return 0
	}
	if (r >= 0x1F300 && r <= 0x1FAFF) || (r >= 0x2600 && r <= 0x27BF) {
		return 2
	}
	if (r >= 0x1100 && r <= 0x115F) ||
		(r >= 0x2E80 && r <= 0x9FFF) ||
		(r >= 0xAC00 && r <= 0xD7AF) ||
		(r >= 0xF900 && r <= 0xFAFF) ||
		(r >= 0xFF01 && r <= 0xFF60) {
		return 2
	}
	return 1
}

// VisibleWidth computes monospace cell width ignoring ANSI CSI and OSC escape sequences.
func VisibleWidth(s string) int {
	w := 0
	i := 0
	n := len(s)
	for i < n {
		if s[i] == '\x1b' {
			if i+1 >= n {
				break
			}
			switch s[i+1] {
			case '[':
				// CSI sequence: \x1b[ ... final byte in 0x40..0x7E
				j := i + 2
				for j < n && !(s[j] >= 0x40 && s[j] <= 0x7E) {
					j++
				}
				if j < n {
					j++
				}
				i = j
				continue
			case ']':
				// OSC sequence: \x1b] ... terminated by BEL (\x07) or ST (\x1b\\)
				j := i + 2
				for j < n {
					if s[j] == '\x07' {
						j++
						break
					}
					if s[j] == '\x1b' && j+1 < n && s[j+1] == '\\' {
						j += 2
						break
					}
					j++
				}
				i = j
				continue
			default:
				i += 2
				continue
			}
		}
		r, size := utf8.DecodeRuneInString(s[i:])
		w += RuneWidth(r)
		i += size
	}
	return w
}

// LayoutLines parses inline Markdown, protects technical LTR tokens, wraps in logical
// order to availWidth, and formats each visual line with UAX #9 BiDi + Arabic shaping.
func LayoutLines(raw string, baseDir string, availWidth int, opts Options) []string {
	if availWidth < 16 {
		availWidth = 16
	}
	if len(raw) > MaxLineBytes {
		return []string{stripUnsafeANSI(raw)}
	}

	tokens := tokenizeInline(raw, styleNone)
	if len(tokens) == 0 {
		return []string{""}
	}

	if opts.DisableBiDi {
		wrapped := wrapLogicalTokens(tokens, availWidth)
		out := make([]string, len(wrapped))
		for i, lineToks := range wrapped {
			out[i] = renderTokensPlain(lineToks, opts.Color)
		}
		return out
	}

	wrapped := wrapLogicalTokens(tokens, availWidth)
	out := make([]string, len(wrapped))
	for i, lineToks := range wrapped {
		out[i] = reorderAndRenderLine(lineToks, baseDir, opts.Color)
	}
	return out
}

func stripUnsafeANSI(raw string) string {
	idx := strings.IndexByte(raw, 0x1b)
	if idx < 0 {
		return raw
	}
	var sb strings.Builder
	sb.Grow(len(raw))
	i := 0
	n := len(raw)
	for i < n {
		next := strings.IndexByte(raw[i:], 0x1b)
		if next < 0 {
			sb.WriteString(raw[i:])
			break
		}
		sb.WriteString(raw[i : i+next])
		i += next
		if i+1 < n && raw[i+1] == '[' {
			j := i + 2
			for j < n && !(raw[j] >= 0x40 && raw[j] <= 0x7E) {
				j++
			}
			if j < n {
				if raw[j] == 'm' {
					sb.WriteString(raw[i : j+1])
				}
				i = j + 1
				continue
			}
		} else if i+1 < n && raw[i+1] == ']' {
			j := i + 2
			termEnd := -1
			for j < n {
				if raw[j] == '\x07' {
					termEnd = j + 1
					break
				}
				if raw[j] == '\x1b' && j+1 < n && raw[j+1] == '\\' {
					termEnd = j + 2
					break
				}
				j++
			}
			if termEnd > 0 {
				seq := raw[i:termEnd]
				if strings.HasPrefix(seq, "\x1b]8;") {
					sb.WriteString(seq)
				}
				i = termEnd
				continue
			}
		}
		i = skipANSISeq(raw, i)
	}
	return sb.String()
}

func tokenizeInline(raw string, inheritedStyle spanStyle) []lineToken {
	var out []lineToken
	var plain strings.Builder
	curSGR := ""
	curOSC8 := ""

	flushPlain := func() {
		if plain.Len() > 0 {
			toks := tokenizePlainWithTechLock(plain.String(), inheritedStyle)
			for i := range toks {
				toks[i].rawSGR = curSGR
				toks[i].rawOSC8 = curOSC8
			}
			out = append(out, toks...)
			plain.Reset()
		}
	}

	i := 0
	n := len(raw)

	for i < n {
		// 0. Raw ANSI CSI/OSC sequences (EXP-011): preserve instead of mangling.
		if raw[i] == '\x1b' {
			flushPlain()
			if i+1 < n && raw[i+1] == '[' {
				j := i + 2
				for j < n && !(raw[j] >= 0x40 && raw[j] <= 0x7E) {
					j++
				}
				if j < n {
					final := raw[j]
					seq := raw[i : j+1]
					params := raw[i+2 : j]
					i = j + 1
					if final == 'm' {
						if params == "" || params == "0" {
							curSGR = ""
						} else {
							curSGR += seq
						}
					}
					continue
				}
			} else if i+1 < n && raw[i+1] == ']' {
				j := i + 2
				termEnd := -1
				for j < n {
					if raw[j] == '\x07' {
						termEnd = j + 1
						break
					}
					if raw[j] == '\x1b' && j+1 < n && raw[j+1] == '\\' {
						termEnd = j + 2
						break
					}
					j++
				}
				if termEnd > 0 {
					seq := raw[i:termEnd]
					i = termEnd
					if strings.HasPrefix(seq, "\x1b]8;") {
						body := strings.TrimPrefix(seq, "\x1b]8;")
						body = strings.TrimSuffix(body, "\x07")
						body = strings.TrimSuffix(body, "\x1b\\")
						parts := strings.SplitN(body, ";", 2)
						if len(parts) == 2 && parts[1] == "" {
							curOSC8 = ""
						} else {
							curOSC8 = seq
						}
					}
					continue
				}
			}
			i = skipANSISeq(raw, i)
			continue
		}

		// 1. Inline code span (`...` or ``...``)
		if raw[i] == '`' {
			tickCount := 0
			for i+tickCount < n && raw[i+tickCount] == '`' {
				tickCount++
			}
			delim := raw[i : i+tickCount]
			if closeIdx := strings.Index(raw[i+tickCount:], delim); closeIdx >= 0 {
				flushPlain()
				code := raw[i+tickCount : i+tickCount+closeIdx]
				out = append(out, newToken(segLTR, code, inheritedStyle|styleCode))
				i += tickCount + closeIdx + tickCount
				continue
			}
		}

		// 2. Markdown link [label](href)
		if raw[i] == '[' {
			if label, _, nextIdx, ok := parseMarkdownLink(raw, i); ok {
				flushPlain()
				if ContainsArabic(label) {
					out = append(out, tokenizeInline(label, inheritedStyle|styleLink)...)
				} else {
					out = append(out, newToken(segLTR, label, inheritedStyle|styleLink))
				}
				i = nextIdx
				continue
			}
		}

		// 3. Bold (**...**)
		if i+1 < n && raw[i] == '*' && raw[i+1] == '*' {
			if closeIdx := findClosingStarDelim(raw, i+2, "**"); closeIdx >= 0 {
				flushPlain()
				out = append(out, tokenizeInline(raw[i+2:closeIdx], inheritedStyle|styleBold)...)
				i = closeIdx + 2
				continue
			}
		}

		// 4. Italic (*...*)
		if raw[i] == '*' && i+1 < n && raw[i+1] != ' ' && raw[i+1] != '*' {
			if closeIdx := findClosingSingleStar(raw, i+1); closeIdx >= 0 {
				flushPlain()
				out = append(out, tokenizeInline(raw[i+1:closeIdx], inheritedStyle|styleItalic)...)
				i = closeIdx + 1
				continue
			}
		}

		plain.WriteByte(raw[i])
		i++
	}

	flushPlain()
	return out
}

func tokenizePlainWithTechLock(plain string, style spanStyle) []lineToken {
	var out []lineToken
	pos := 0
	n := len(plain)

	for pos < n {
		start, end, found := findEarliestTechToken(plain, pos)
		if !found {
			out = append(out, splitPlainRun(plain[pos:], style)...)
			break
		}
		if start > pos {
			out = append(out, splitPlainRun(plain[pos:start], style)...)
		}
		out = append(out, newToken(segLTR, plain[start:end], style))
		pos = end
	}
	return out
}

func splitPlainRun(s string, style spanStyle) []lineToken {
	if s == "" {
		return nil
	}
	var out []lineToken
	runes := []rune(s)
	n := len(runes)
	i := 0

	for i < n {
		r := runes[i]
		switch {
		case unicode.IsSpace(r):
			j := i + 1
			for j < n && unicode.IsSpace(runes[j]) {
				j++
			}
			out = append(out, newToken(segSpace, " ", style))
			i = j

		case IsRTLRune(r) || isCombiningForL3(r) || r == 0x200C || r == 0x200D:
			j := i + 1
			for j < n && (IsRTLRune(runes[j]) || isCombiningForL3(runes[j]) || runes[j] == 0x200C || runes[j] == 0x200D) {
				j++
			}
			out = append(out, newToken(segRTL, string(runes[i:j]), style))
			i = j

		case isLTRWordStart(r):
			j := i + 1
			for j < n && isLTRWordCont(runes, j) {
				j++
			}
			out = append(out, newToken(segLTR, string(runes[i:j]), style))
			i = j

		default:
			out = append(out, newToken(segNeutral, string(r), style))
			i++
		}
	}
	return out
}

func isLTRWordStart(r rune) bool {
	return unicode.In(r, unicode.Latin) || unicode.IsDigit(r)
}

func isLTRWordCont(runes []rune, idx int) bool {
	r := runes[idx]
	if unicode.In(r, unicode.Latin) || unicode.IsDigit(r) || r == '_' {
		return true
	}
	// Keep internal -, ., / inside technical identifiers like my-project-os or Day-34
	if (r == '-' || r == '.' || r == '/') && idx+1 < len(runes) {
		next := runes[idx+1]
		return unicode.In(next, unicode.Latin) || unicode.IsDigit(next)
	}
	return false
}

func newToken(kind segKind, text string, style spanStyle) lineToken {
	return lineToken{
		kind:  kind,
		text:  text,
		style: style,
		width: VisibleWidth(text),
		level: -1,
	}
}

// wrapLogicalTokens groups adjacent non-space tokens into unbreakable word clusters
// and wraps lines in logical order to fit within availWidth columns.
func wrapLogicalTokens(tokens []lineToken, availWidth int) [][]lineToken {
	type cluster struct {
		isSpace bool
		tokens  []lineToken
		width   int
	}

	var clusters []cluster
	var cur []lineToken
	curW := 0

	flushCluster := func() {
		if len(cur) > 0 {
			clusters = append(clusters, cluster{tokens: cur, width: curW})
			cur = nil
			curW = 0
		}
	}

	for _, tok := range tokens {
		if tok.kind == segSpace {
			flushCluster()
			clusters = append(clusters, cluster{isSpace: true, tokens: []lineToken{tok}, width: tok.width})
			continue
		}
		cur = append(cur, tok)
		curW += tok.width
	}
	flushCluster()

	var lines [][]lineToken
	var curLine []lineToken
	lineW := 0
	var pendingSpace *cluster

	flushLine := func() {
		if len(curLine) > 0 {
			lines = append(lines, curLine)
			curLine = nil
			lineW = 0
		}
		pendingSpace = nil
	}

	for idx := range clusters {
		cl := clusters[idx]
		if cl.isSpace {
			if len(curLine) > 0 {
				pendingSpace = &cl
			}
			continue
		}

		spaceW := 0
		if pendingSpace != nil {
			spaceW = pendingSpace.width
		}

		if len(curLine) > 0 && lineW+spaceW+cl.width <= availWidth {
			if pendingSpace != nil {
				curLine = append(curLine, pendingSpace.tokens...)
				lineW += spaceW
			}
			curLine = append(curLine, cl.tokens...)
			lineW += cl.width
			pendingSpace = nil
			continue
		}

		if len(curLine) > 0 {
			flushLine()
		}

		if cl.width <= availWidth {
			curLine = append(curLine, cl.tokens...)
			lineW = cl.width
			continue
		}

		// Split oversized cluster (e.g. long URL or Windows path) cleanly across lines.
		for _, tok := range cl.tokens {
			if lineW+tok.width <= availWidth {
				curLine = append(curLine, tok)
				lineW += tok.width
				continue
			}
			if tok.width <= availWidth {
				flushLine()
				curLine = append(curLine, tok)
				lineW = tok.width
				continue
			}
			// Split single giant token by rune width.
			runes := []rune(tok.text)
			var chunk []rune
			chunkW := 0
			for _, r := range runes {
				rw := RuneWidth(r)
				if lineW+chunkW+rw > availWidth && (len(chunk) > 0 || len(curLine) > 0) {
					if len(chunk) > 0 {
						curLine = append(curLine, newToken(tok.kind, string(chunk), tok.style))
						chunk = nil
						chunkW = 0
					}
					flushLine()
				}
				chunk = append(chunk, r)
				chunkW += rw
			}
			if len(chunk) > 0 {
				curLine = append(curLine, newToken(tok.kind, string(chunk), tok.style))
				lineW += chunkW
			}
		}
	}
	flushLine()

	if len(lines) == 0 {
		return [][]lineToken{{}}
	}
	return lines
}

// reorderAndRenderLine applies simplified UAX #9 (Rule N0 paired brackets, N1/N2 neutrals,
// Rule L2 level run reversal) and Arabic glyph shaping to a wrapped logical line.
func reorderAndRenderLine(src []lineToken, baseDir string, color bool) string {
	if len(src) == 0 {
		return ""
	}
	hasRTL := false
	for _, t := range src {
		if t.kind == segRTL {
			hasRTL = true
			break
		}
	}
	if baseDir == "ltr" && !hasRTL {
		return renderTokensPlain(src, color)
	}

	tokens := make([]lineToken, len(src))
	copy(tokens, src)

	baseLevel := 0
	if baseDir == "rtl" {
		baseLevel = 1
	}

	// 1. Assign strong directional embedding levels.
	for i := range tokens {
		switch tokens[i].kind {
		case segRTL:
			tokens[i].level = 1
		case segLTR:
			if baseLevel == 1 {
				tokens[i].level = 2
			} else {
				tokens[i].level = 0
			}
		default:
			tokens[i].level = -1
		}
	}

	// 2. UAX #9 Rule N0: Paired bracket resolution.
	resolveBracketPairs(tokens, baseLevel)

	// 3. UAX #9 Rules N1 & N2: Remaining neutrals and spaces.
	n := len(tokens)
	i := 0
	for i < n {
		if tokens[i].level >= 0 {
			i++
			continue
		}
		j := i
		for j < n && tokens[j].level < 0 {
			j++
		}

		prevStrong := baseLevel
		if i > 0 {
			prevStrong = tokens[i-1].level
		}
		nextStrong := baseLevel
		if j < n {
			nextStrong = tokens[j].level
		}

		resolved := baseLevel
		if isSameStrongDir(prevStrong, nextStrong) {
			resolved = prevStrong
		}
		for k := i; k < j; k++ {
			tokens[k].level = resolved
		}
		i = j
	}

	// 4. Shape RTL tokens and mirror brackets at odd levels.
	maxLevel := baseLevel
	for idx := range tokens {
		if tokens[idx].level > maxLevel {
			maxLevel = tokens[idx].level
		}
		if tokens[idx].level%2 == 1 {
			switch tokens[idx].kind {
			case segRTL:
				if ContainsArabic(tokens[idx].text) {
					tokens[idx].text = ShapeArabicVisual(tokens[idx].text)
				} else {
					tokens[idx].text = reverseHebrewVisual(tokens[idx].text)
				}
			case segNeutral:
				var sb strings.Builder
				for _, r := range tokens[idx].text {
					sb.WriteRune(MirrorBracketRune(r))
				}
				tokens[idx].text = sb.String()
			}
		}
	}

	// 5. UAX #9 Rule L2: Reverse contiguous runs from maxLevel down to 1.
	for lvl := maxLevel; lvl >= 1; lvl-- {
		idx := 0
		for idx < n {
			if tokens[idx].level < lvl {
				idx++
				continue
			}
			end := idx + 1
			for end < n && tokens[end].level >= lvl {
				end++
			}
			reverseSlice(tokens[idx:end])
			idx = end
		}
	}

	return renderTokensPlain(tokens, color)
}

func isSameStrongDir(lvlA, lvlB int) bool {
	return (lvlA % 2) == (lvlB % 2)
}

func resolveBracketPairs(tokens []lineToken, baseLevel int) {
	type pairEntry struct {
		idx   int
		close string
	}
	var stack []pairEntry

	for i, tok := range tokens {
		if tok.kind != segNeutral {
			continue
		}
		switch tok.text {
		case "(":
			stack = append(stack, pairEntry{idx: i, close: ")"})
		case "[":
			stack = append(stack, pairEntry{idx: i, close: "]"})
		case "{":
			stack = append(stack, pairEntry{idx: i, close: "}"})
		case "«":
			stack = append(stack, pairEntry{idx: i, close: "»"})
		case ")", "]", "}", "»":
			match := -1
			for s := len(stack) - 1; s >= 0; s-- {
				if stack[s].close == tok.text {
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
				if tokens[k].level < 0 {
					continue
				}
				if (tokens[k].level % 2) == (baseLevel % 2) {
					hasBaseStrong = true
				} else {
					hasOppStrong = true
				}
			}

			resolved := baseLevel
			if !hasBaseStrong && hasOppStrong {
				// Check nearest preceding strong character before openIdx.
				ctx := baseLevel
				for k := openIdx - 1; k >= 0; k-- {
					if tokens[k].level >= 0 {
						ctx = tokens[k].level
						break
					}
				}
				if (ctx % 2) != (baseLevel % 2) {
					resolved = ctx
				}
			}
			tokens[openIdx].level = resolved
			tokens[i].level = resolved
		}
	}
}

func reverseSlice(s []lineToken) {
	for l, r := 0, len(s)-1; l < r; l, r = l+1, r-1 {
		s[l], s[r] = s[r], s[l]
	}
}

func reverseHebrewVisual(s string) string {
	type cluster struct {
		base  rune
		marks []rune
	}
	var clusters []cluster
	for _, r := range s {
		if r == 0x200C || r == 0x200D {
			continue
		}
		if isCombiningForL3(r) {
			if len(clusters) > 0 {
				clusters[len(clusters)-1].marks = append(clusters[len(clusters)-1].marks, r)
			}
			continue
		}
		clusters = append(clusters, cluster{base: MirrorBracketRune(r)})
	}
	var b strings.Builder
	b.Grow(len(s))
	for i := len(clusters) - 1; i >= 0; i-- {
		b.WriteRune(clusters[i].base)
		for _, m := range clusters[i].marks {
			b.WriteRune(m)
		}
	}
	return b.String()
}

func renderTokensPlain(tokens []lineToken, color bool) string {
	var b strings.Builder
	curSGR := ""
	curOSC8 := ""

	for _, t := range tokens {
		if t.rawOSC8 != curOSC8 {
			if curOSC8 != "" {
				b.WriteString(osc8CloseSeq(curOSC8))
			}
			if t.rawOSC8 != "" {
				b.WriteString(t.rawOSC8)
			}
			curOSC8 = t.rawOSC8
		}
		if t.rawSGR != curSGR {
			if curSGR != "" {
				b.WriteString("\x1b[0m")
			}
			if t.rawSGR != "" {
				b.WriteString(t.rawSGR)
			}
			curSGR = t.rawSGR
		}

		if !color || t.style == styleNone {
			b.WriteString(t.text)
			continue
		}
		var codes []string
		if t.style&styleBold != 0 {
			codes = append(codes, "1")
		}
		if t.style&styleItalic != 0 {
			codes = append(codes, "3")
		}
		if t.style&styleCode != 0 {
			codes = append(codes, "38;5;117")
		} else if t.style&styleLink != 0 {
			codes = append(codes, "4", "38;5;75")
		}
		if len(codes) == 0 {
			b.WriteString(t.text)
			continue
		}
		b.WriteString("\x1b[")
		b.WriteString(strings.Join(codes, ";"))
		b.WriteByte('m')
		b.WriteString(t.text)
		b.WriteString("\x1b[0m")
		if curSGR != "" {
			b.WriteString(curSGR)
		}
	}
	if curSGR != "" {
		b.WriteString("\x1b[0m")
	}
	if curOSC8 != "" {
		b.WriteString(osc8CloseSeq(curOSC8))
	}
	return b.String()
}

func parseMarkdownLink(s string, start int) (label, href string, nextIdx int, ok bool) {
	if start >= len(s) || s[start] != '[' {
		return "", "", 0, false
	}
	depth := 0
	labelEnd := -1
	for i := start; i < len(s); i++ {
		switch s[i] {
		case '[':
			depth++
		case ']':
			depth--
			if depth == 0 {
				labelEnd = i
				goto foundLabel
			}
		case '\n':
			return "", "", 0, false
		}
	}
foundLabel:
	if labelEnd < 0 || labelEnd+1 >= len(s) || s[labelEnd+1] != '(' {
		return "", "", 0, false
	}
	pDepth := 0
	hrefEnd := -1
	for i := labelEnd + 1; i < len(s); i++ {
		switch s[i] {
		case '(':
			pDepth++
		case ')':
			pDepth--
			if pDepth == 0 {
				hrefEnd = i
				goto foundHref
			}
		case '\n':
			return "", "", 0, false
		}
	}
foundHref:
	if hrefEnd < 0 {
		return "", "", 0, false
	}
	return s[start+1 : labelEnd], strings.TrimSpace(s[labelEnd+2 : hrefEnd]), hrefEnd + 1, true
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
