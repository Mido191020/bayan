package bidi

import (
	"bytes"
	"io"
	"strconv"
	"strings"
	"sync"
	"unicode"
	"unicode/utf8"
)

type ansiGlyph struct {
	r    rune
	sgr  string
	osc8 string
}

type ansiLineToken struct {
	kind   segKind
	glyphs []ansiGlyph
	width  int
	level  int
}

// TransformANSILine applies Arabic contextual shaping and UAX #9 BiDi reordering
// to a single horizontal terminal line (without trailing \r\n) while preserving
// ANSI SGR colors, OSC 8 hyperlinks, and ConPTY CUF (\x1b[<N>C) spacing.
func TransformANSILine(rawLine string, width int) string {
	if rawLine == "" {
		return ""
	}

	leadCtrl, glyphs, trailCtrl, ok := parseANSILine(rawLine)
	if !ok || len(glyphs) == 0 {
		return rawLine
	}

	plain := glyphsToPlain(glyphs)
	if !ContainsArabic(plain) || IsAlreadyTerminalShaped(plain) {
		return rawLine
	}

	// Protect interactive input prompts (e.g. Bubbletea "> ...") so cursor editing stays synced.
	trimmedLeft := strings.TrimLeft(plain, " ")
	if strings.HasPrefix(trimmedLeft, "> ") || trimmedLeft == ">" {
		return rawLine
	}

	baseDir := ClassifyDirection(plain)
	tokens := tokenizeANSIGlyphs(plain, glyphs)
	if len(tokens) == 0 {
		return rawLine
	}

	reordered := reorderANSITokens(tokens, baseDir)
	renderedBody := serializeANSITokens(reordered)

	if baseDir == "rtl" && width > 0 {
		visW := VisibleWidth(renderedBody)
		if width > visW {
			renderedBody = strings.Repeat(" ", width-visW) + renderedBody
		}
	}

	return leadCtrl + renderedBody + trailCtrl
}

func parseANSILine(raw string) (leadCtrl string, glyphs []ansiGlyph, trailCtrl string, ok bool) {
	var lead strings.Builder
	var trail strings.Builder
	curSGR := ""
	curOSC8 := ""

	i := 0
	n := len(raw)

	appendCtrl := func(seq string) {
		if len(glyphs) == 0 {
			lead.WriteString(seq)
		} else {
			trail.WriteString(seq)
		}
	}

	for i < n {
		b := raw[i]

		// Handle ESC sequences.
		if b == '\x1b' {
			if i+1 >= n {
				appendCtrl(raw[i:])
				break
			}
			next := raw[i+1]
			switch next {
			case '[':
				// CSI sequence: \x1b[ params intermediates final
				j := i + 2
				for j < n && raw[j] >= 0x20 && raw[j] <= 0x3F {
					j++
				}
				if j >= n {
					appendCtrl(raw[i:])
					i = n
					continue
				}
				final := raw[j]
				params := raw[i+2 : j]
				seq := raw[i : j+1]
				i = j + 1

				if final == 'm' {
					// If non-SGR text sits inside trail, bail out if more glyphs follow later?
					// SGR is pure styling, so clear any accidental trailing marker only if glyphs follow.
					if params == "" || params == "0" {
						curSGR = ""
					} else {
						curSGR += seq
					}
					continue
				}

				if final == 'C' && (params == "" || isDigitsOnly(params)) {
					count := 1
					if params != "" {
						if parsed, err := strconv.Atoi(params); err == nil && parsed > 0 {
							count = parsed
						}
					}
					if count > 256 {
						count = 256
					}
					// If trail had sequences earlier, mid-line non-SGR appeared — bail.
					if trail.Len() > 0 {
						return "", nil, "", false
					}
					for k := 0; k < count; k++ {
						glyphs = append(glyphs, ansiGlyph{r: ' '})
					}
					continue
				}

				// Erase-to-EOL (\x1b[K, \x1b[0K) or cursor show/hide (\x1b[?25h/l).
				if len(glyphs) == 0 {
					lead.WriteString(seq)
				} else if final == 'K' || seq == "\x1b[?25h" || seq == "\x1b[?25l" {
					trail.WriteString(seq)
				} else {
					// Mid-line cursor positioning (H, A, B, G, etc.): leave raw to avoid desync.
					return "", nil, "", false
				}
				continue

			case ']':
				// OSC sequence: terminated by BEL (\x07) or ST (\x1b\\)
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
				if termEnd < 0 {
					appendCtrl(raw[i:])
					i = n
					continue
				}
				seq := raw[i:termEnd]
				i = termEnd
				if strings.HasPrefix(seq, "\x1b]8;") {
					// OSC 8 hyperlink: \x1b]8;params;uri(BEL|ST)
					body := strings.TrimPrefix(seq, "\x1b]8;")
					body = strings.TrimSuffix(body, "\x07")
					body = strings.TrimSuffix(body, "\x1b\\")
					parts := strings.SplitN(body, ";", 2)
					if len(parts) == 2 && parts[1] == "" {
						curOSC8 = ""
					} else {
						curOSC8 = seq
					}
				} else {
					appendCtrl(seq)
				}
				continue

			default:
				if len(glyphs) == 0 {
					lead.WriteString(raw[i : i+2])
				} else {
					return "", nil, "", false
				}
				i += 2
				continue
			}
		}

		// Handle standalone '\r' (carriage return without '\n').
		if b == '\r' {
			if len(glyphs) == 0 {
				lead.WriteByte(b)
				i++
				continue
			}
			// Mid-line CR (e.g., spinner overwrite): bail safely.
			return "", nil, "", false
		}

		if trail.Len() > 0 {
			// Visible glyph appeared after a trailing erase/control code — bail safely.
			return "", nil, "", false
		}

		r, size := utf8.DecodeRuneInString(raw[i:])
		if r == utf8.RuneError && size == 1 {
			i += size
			continue
		}
		glyphs = append(glyphs, ansiGlyph{
			r:    r,
			sgr:  curSGR,
			osc8: curOSC8,
		})
		i += size
	}

	return lead.String(), glyphs, trail.String(), true
}

func isDigitsOnly(s string) bool {
	for i := 0; i < len(s); i++ {
		if s[i] < '0' || s[i] > '9' {
			return false
		}
	}
	return len(s) > 0
}

func glyphsToPlain(glyphs []ansiGlyph) string {
	var b strings.Builder
	b.Grow(len(glyphs) * 2)
	for _, g := range glyphs {
		b.WriteRune(g.r)
	}
	return b.String()
}

func tokenizeANSIGlyphs(plain string, glyphs []ansiGlyph) []ansiLineToken {
	// Map byte offset in `plain` -> glyph index.
	byteToGlyph := make([]int, len(plain)+1)
	bPos := 0
	for gIdx, g := range glyphs {
		rLen := utf8.RuneLen(g.r)
		for k := 0; k < rLen && bPos+k < len(plain); k++ {
			byteToGlyph[bPos+k] = gIdx
		}
		bPos += rLen
	}
	byteToGlyph[len(plain)] = len(glyphs)

	var tokens []ansiLineToken
	gPos := 0
	bCur := 0
	nGlyphs := len(glyphs)

	// Recompute byte position for glyph index helper.
	glyphByteOffsets := make([]int, nGlyphs+1)
	off := 0
	for idx, g := range glyphs {
		glyphByteOffsets[idx] = off
		off += utf8.RuneLen(g.r)
	}
	glyphByteOffsets[nGlyphs] = off

	for gPos < nGlyphs {
		bCur = glyphByteOffsets[gPos]

		// 1. Check if current glyph starts a styled code pill (background SGR) or OSC 8 link without Arabic.
		if hasStyledPillOrLink(glyphs[gPos]) && !IsArabicRune(glyphs[gPos].r) && !unicode.IsSpace(glyphs[gPos].r) {
			j := gPos + 1
			for j < nGlyphs && glyphs[j].sgr == glyphs[gPos].sgr && glyphs[j].osc8 == glyphs[gPos].osc8 && !IsArabicRune(glyphs[j].r) {
				j++
			}
			// Trim trailing spaces outside pill if any (though same sgr keeps spaces inside pill).
			tokens = append(tokens, makeANSIToken(segLTR, glyphs[gPos:j]))
			gPos = j
			continue
		}

		// 2. Check technical token match starting at current byte offset (or ahead).
		techStart, techEnd, found := findEarliestTechToken(plain, bCur)
		if found && techStart == bCur {
			gEnd := byteToGlyph[techEnd]
			if gEnd > gPos {
				tokens = append(tokens, makeANSIToken(segLTR, glyphs[gPos:gEnd]))
				gPos = gEnd
				continue
			}
		}

		limitGlyph := nGlyphs
		if found && techStart > bCur {
			limitGlyph = byteToGlyph[techStart]
		}

		// Consume plain glyphs until limitGlyph or styled pill boundary.
		splitLimit := gPos
		for splitLimit < limitGlyph {
			if splitLimit > gPos && hasStyledPillOrLink(glyphs[splitLimit]) && !IsArabicRune(glyphs[splitLimit].r) && !unicode.IsSpace(glyphs[splitLimit].r) {
				break
			}
			splitLimit++
		}

		tokens = append(tokens, splitPlainANSIGlyphs(glyphs[gPos:splitLimit])...)
		gPos = splitLimit
	}

	return tokens
}

func hasStyledPillOrLink(g ansiGlyph) bool {
	if g.osc8 != "" {
		return true
	}
	return strings.Contains(g.sgr, "[4") || strings.Contains(g.sgr, ";4")
}

func splitPlainANSIGlyphs(glyphs []ansiGlyph) []ansiLineToken {
	var out []ansiLineToken
	n := len(glyphs)
	i := 0
	for i < n {
		r := glyphs[i].r
		switch {
		case unicode.IsSpace(r):
			j := i + 1
			for j < n && unicode.IsSpace(glyphs[j].r) {
				j++
			}
			out = append(out, makeANSIToken(segSpace, glyphs[i:j]))
			i = j

		case IsArabicRune(r) || IsArabicCombining(r):
			j := i + 1
			for j < n && (IsArabicRune(glyphs[j].r) || IsArabicCombining(glyphs[j].r)) {
				j++
			}
			out = append(out, makeANSIToken(segRTL, glyphs[i:j]))
			i = j

		case isLTRWordStart(r):
			j := i + 1
			for j < n && isLTRGlyphCont(glyphs, j) {
				j++
			}
			out = append(out, makeANSIToken(segLTR, glyphs[i:j]))
			i = j

		default:
			out = append(out, makeANSIToken(segNeutral, glyphs[i:i+1]))
			i++
		}
	}
	return out
}

func isLTRGlyphCont(glyphs []ansiGlyph, idx int) bool {
	r := glyphs[idx].r
	if unicode.In(r, unicode.Latin) || unicode.IsDigit(r) || r == '_' {
		return true
	}
	if (r == '-' || r == '.' || r == '/') && idx+1 < len(glyphs) {
		next := glyphs[idx+1].r
		return unicode.In(next, unicode.Latin) || unicode.IsDigit(next)
	}
	return false
}

func makeANSIToken(kind segKind, glyphs []ansiGlyph) ansiLineToken {
	copied := make([]ansiGlyph, len(glyphs))
	copy(copied, glyphs)
	w := 0
	for _, g := range copied {
		w += RuneWidth(g.r)
	}
	return ansiLineToken{
		kind:   kind,
		glyphs: copied,
		width:  w,
		level:  -1,
	}
}

func reorderANSITokens(src []ansiLineToken, baseDir string) []ansiLineToken {
	tokens := make([]ansiLineToken, len(src))
	copy(tokens, src)

	baseLevel := 0
	if baseDir == "rtl" {
		baseLevel = 1
	}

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

	resolveANSIBracketPairs(tokens, baseLevel)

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

	maxLevel := baseLevel
	for idx := range tokens {
		if tokens[idx].level > maxLevel {
			maxLevel = tokens[idx].level
		}
		if tokens[idx].level%2 == 1 {
			switch tokens[idx].kind {
			case segRTL:
				tokens[idx].glyphs = shapeANSIGlyphs(tokens[idx].glyphs)
			case segNeutral:
				for gIdx := range tokens[idx].glyphs {
					tokens[idx].glyphs[gIdx].r = MirrorBracketRune(tokens[idx].glyphs[gIdx].r)
				}
			}
		}
	}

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
			for l, r := idx, end-1; l < r; l, r = l+1, r-1 {
				tokens[l], tokens[r] = tokens[r], tokens[l]
			}
			idx = end
		}
	}

	return tokens
}

func resolveANSIBracketPairs(tokens []ansiLineToken, baseLevel int) {
	type pairEntry struct {
		idx   int
		close rune
	}
	var stack []pairEntry

	for i, tok := range tokens {
		if tok.kind != segNeutral || len(tok.glyphs) != 1 {
			continue
		}
		r := tok.glyphs[0].r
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

func shapeANSIGlyphs(glyphs []ansiGlyph) []ansiGlyph {
	plain := glyphsToPlain(glyphs)
	if plain == "" || HasPresentationForms(plain) {
		return glyphs
	}

	// Preserve predominant SGR/OSC8 style from the glyphs (usually uniform across a single Arabic word).
	type cluster struct {
		base        rune
		marks       []rune
		lamAlef     bool
		alefRune    rune
		acceptsPrev bool
		joinsNext   bool
		shaped      rune
		sgr         string
		osc8        string
	}

	clusters := make([]cluster, 0, len(glyphs))
	for _, g := range glyphs {
		r := g.r
		if IsArabicCombining(r) {
			if len(clusters) > 0 {
				clusters[len(clusters)-1].marks = append(clusters[len(clusters)-1].marks, r)
			}
			continue
		}
		if len(clusters) > 0 && clusters[len(clusters)-1].base == 0x0644 && !clusters[len(clusters)-1].lamAlef {
			if _, isAlef := lamAlefForms[r]; isAlef {
				prev := &clusters[len(clusters)-1]
				prev.lamAlef = true
				prev.alefRune = r
				prev.acceptsPrev = true
				prev.joinsNext = false
				continue
			}
		}
		c := cluster{base: r, sgr: g.sgr, osc8: g.osc8}
		if forms, ok := arabicForms[r]; ok {
			c.acceptsPrev = forms[1] != 0 || forms[3] != 0
			c.joinsNext = forms[2] != 0 || forms[3] != 0
		}
		clusters = append(clusters, c)
	}

	n := len(clusters)
	for i := 0; i < n; i++ {
		prevConnects := i > 0 && clusters[i-1].joinsNext && clusters[i].acceptsPrev
		nextConnects := i+1 < n && clusters[i].joinsNext && clusters[i+1].acceptsPrev

		if clusters[i].lamAlef {
			lf := lamAlefForms[clusters[i].alefRune]
			if prevConnects && lf[1] != 0 {
				clusters[i].shaped = lf[1]
			} else {
				clusters[i].shaped = lf[0]
			}
			continue
		}
		if forms, ok := arabicForms[clusters[i].base]; ok {
			var g rune
			switch {
			case prevConnects && nextConnects:
				g = forms[3]
				if g == 0 {
					g = forms[1]
				}
			case prevConnects && !nextConnects:
				g = forms[1]
			case !prevConnects && nextConnects:
				g = forms[2]
			default:
				g = forms[0]
			}
			if g == 0 {
				g = forms[0]
			}
			clusters[i].shaped = g
			continue
		}
		clusters[i].shaped = MirrorBracketRune(clusters[i].base)
	}

	out := make([]ansiGlyph, 0, len(glyphs))
	for i := n - 1; i >= 0; i-- {
		out = append(out, ansiGlyph{r: clusters[i].shaped, sgr: clusters[i].sgr, osc8: clusters[i].osc8})
		for _, m := range clusters[i].marks {
			out = append(out, ansiGlyph{r: m, sgr: clusters[i].sgr, osc8: clusters[i].osc8})
		}
	}
	return out
}

func serializeANSITokens(tokens []ansiLineToken) string {
	var b strings.Builder
	curSGR := ""
	curOSC8 := ""

	for _, tok := range tokens {
		for _, g := range tok.glyphs {
			if g.osc8 != curOSC8 {
				if curOSC8 != "" {
					b.WriteString("\x1b]8;;\x07")
				}
				if g.osc8 != "" {
					b.WriteString(g.osc8)
				}
				curOSC8 = g.osc8
			}
			if g.sgr != curSGR {
				if curSGR != "" {
					b.WriteString("\x1b[0m")
				}
				if g.sgr != "" {
					b.WriteString(g.sgr)
				}
				curSGR = g.sgr
			}
			b.WriteRune(g.r)
		}
	}

	if curSGR != "" {
		b.WriteString("\x1b[0m")
	}
	if curOSC8 != "" {
		b.WriteString("\x1b]8;;\x07")
	}
	return b.String()
}

// StreamFilter incrementally transforms line-buffered VT/ANSI output from a ConPTY
// stream while keeping incomplete UTF-8 runes, partial escape sequences, and
// interactive prompts safe across arbitrary chunk boundaries.
type StreamFilter struct {
	mu    sync.Mutex
	width int
	out   io.Writer
	buf   []byte
}

// NewStreamFilter creates a streaming ANSI BiDi filter writing transformed output to out.
func NewStreamFilter(width int, out io.Writer) *StreamFilter {
	return &StreamFilter{
		width: width,
		out:   out,
	}
}

// SetWidth updates the target terminal width for subsequent lines.
func (f *StreamFilter) SetWidth(width int) {
	f.mu.Lock()
	f.width = width
	f.mu.Unlock()
}

// WriteRaw writes raw bytes (such as OSC 0 window-title updates) directly to the
// underlying writer while holding the filter mutex to prevent concurrent write races.
func (f *StreamFilter) WriteRaw(s string) error {
	f.mu.Lock()
	defer f.mu.Unlock()
	_, err := io.WriteString(f.out, s)
	return err
}

// Write processes an incoming chunk from the ConPTY output pipe.
func (f *StreamFilter) Write(p []byte) (int, error) {
	f.mu.Lock()
	defer f.mu.Unlock()

	f.buf = append(f.buf, p...)
	for {
		idx := bytes.IndexByte(f.buf, '\n')
		if idx < 0 {
			break
		}
		rawLine := f.buf[:idx]
		eol := "\n"
		if len(rawLine) > 0 && rawLine[len(rawLine)-1] == '\r' {
			rawLine = rawLine[:len(rawLine)-1]
			eol = "\r\n"
		}
		transformed := TransformANSILine(string(rawLine), f.width)
		if _, err := io.WriteString(f.out, transformed+eol); err != nil {
			return len(p), err
		}
		rem := len(f.buf) - (idx + 1)
		if rem == 0 {
			if cap(f.buf) > 64*1024 {
				f.buf = nil
			} else {
				f.buf = f.buf[:0]
			}
		} else {
			copy(f.buf, f.buf[idx+1:])
			f.buf = f.buf[:rem]
		}
	}

	return len(p), nil
}

// FlushPartial flushes buffered partial data that has not yet ended in '\n'
// (such as interactive "> " prompts or cursor redraws) once idle, unless an
// incomplete UTF-8 character or escape sequence is still mid-flight.
func (f *StreamFilter) FlushPartial(force bool) error {
	f.mu.Lock()
	defer f.mu.Unlock()

	if len(f.buf) == 0 {
		return nil
	}

	if !force && len(f.buf) < 4096 && (hasIncompleteUTF8Tail(f.buf) || hasIncompleteEscapeTail(f.buf)) {
		return nil
	}

	partial := string(f.buf)
	if !force {
		plain := stripANSISequences(partial)
		trimmed := strings.TrimLeft(plain, " \r")
		// Always flush interactive "> " prompts immediately (<8ms latency).
		if strings.HasPrefix(trimmed, "> ") || trimmed == ">" {
			if _, err := f.out.Write(f.buf); err != nil {
				return err
			}
			f.buf = f.buf[:0]
			return nil
		}
		// Hold back Arabic text or ambiguous neutral/bullet prefixes ("• ", "1. ", "- ")
		// until either a strong Latin letter or '\n' resolves line direction.
		if ContainsArabic(partial) || (plain != "" && !hasStrongLatinRune(plain)) {
			return nil
		}
		if _, err := f.out.Write(f.buf); err != nil {
			return err
		}
		f.buf = f.buf[:0]
		return nil
	}

	// Forced flush at EOF: transform trailing line cleanly.
	transformed := TransformANSILine(partial, f.width)
	_, err := io.WriteString(f.out, transformed)
	f.buf = f.buf[:0]
	return err
}

func hasStrongLatinRune(s string) bool {
	for _, r := range s {
		if unicode.In(r, unicode.Latin) {
			return true
		}
	}
	return false
}

func hasIncompleteUTF8Tail(b []byte) bool {
	n := len(b)
	start := n - 3
	if start < 0 {
		start = 0
	}
	for i := n - 1; i >= start; i-- {
		if b[i] < 0x80 {
			return false
		}
		if utf8.RuneStart(b[i]) {
			return !utf8.FullRune(b[i:])
		}
	}
	return n > 0
}

func hasIncompleteEscapeTail(b []byte) bool {
	idx := bytes.LastIndexByte(b, '\x1b')
	if idx < 0 {
		return false
	}
	tail := b[idx:]
	if len(tail) == 1 {
		return true
	}
	switch tail[1] {
	case '[':
		for i := 2; i < len(tail); i++ {
			if tail[i] >= 0x40 && tail[i] <= 0x7E {
				return false
			}
		}
		return true
	case ']':
		if bytes.IndexByte(tail[2:], '\x07') >= 0 || bytes.Contains(tail[2:], []byte("\x1b\\")) {
			return false
		}
		return true
	default:
		return false
	}
}

func stripANSISequences(s string) string {
	var b strings.Builder
	i := 0
	for i < len(s) {
		if s[i] == '\x1b' && i+1 < len(s) {
			if s[i+1] == '[' {
				j := i + 2
				for j < len(s) && !(s[j] >= 0x40 && s[j] <= 0x7E) {
					j++
				}
				if j < len(s) {
					j++
				}
				i = j
				continue
			}
			if s[i+1] == ']' {
				j := i + 2
				for j < len(s) && s[j] != '\x07' {
					if s[j] == '\x1b' && j+1 < len(s) && s[j+1] == '\\' {
						j += 2
						break
					}
					j++
				}
				if j < len(s) && s[j] == '\x07' {
					j++
				}
				i = j
				continue
			}
		}
		b.WriteByte(s[i])
		i++
	}
	return b.String()
}
