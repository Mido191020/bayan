package bidi

import (
	"sort"
	"strings"
	"unicode"
)

// BidiClass represents Unicode UAX #9 Bidirectional_Class values.
type BidiClass uint8

const (
	ClassL BidiClass = iota
	ClassR
	ClassAL
	ClassEN
	ClassES
	ClassET
	ClassAN
	ClassCS
	ClassNSM
	ClassBN
	ClassB
	ClassS
	ClassWS
	ClassON
	ClassLRE
	ClassLRO
	ClassRLE
	ClassRLO
	ClassPDF
	ClassLRI
	ClassRLI
	ClassFSI
	ClassPDI
)

const (
	uax9MaxDepth = 125
	bpaMaxStack  = 63
)

const (
	flagX9Removed uint8 = 1 << iota
	flagCombining
	flagLigature
)

// StyledRune carries per-rune visual, bidi, and terminal-attribute metadata
// through Analyze -> Shape -> Wrap -> Reorder without per-rune heap allocations.
type StyledRune struct {
	Rune          rune
	SGRStyleID    uint32
	OSC8LinkID    uint32
	LogicalOffset int32
	Width         uint8
	Level         uint8
	OrigClass     uint8
	Flags         uint8
}

type bidiOverride uint8

const (
	overrideNone bidiOverride = iota
	overrideL
	overrideR
)

type statusEntry struct {
	level    uint8
	override bidiOverride
	isolate  bool
}

// ClassifyBidiRune returns the Unicode Bidi_Class for r.
func ClassifyBidiRune(r rune) BidiClass {
	switch r {
	case '\n', '\r', 0x0085, 0x2029:
		return ClassB
	case '\t', 0x000B, 0x001F:
		return ClassS
	case ' ', 0x00A0, 0x1680, 0x2000, 0x2001, 0x2002, 0x2003, 0x2004,
		0x2005, 0x2006, 0x2007, 0x2008, 0x2009, 0x200A, 0x2028, 0x205F, 0x3000:
		return ClassWS
	case 0x202A:
		return ClassLRE
	case 0x202B:
		return ClassRLE
	case 0x202C:
		return ClassPDF
	case 0x202D:
		return ClassLRO
	case 0x202E:
		return ClassRLO
	case 0x2066:
		return ClassLRI
	case 0x2067:
		return ClassRLI
	case 0x2068:
		return ClassFSI
	case 0x2069:
		return ClassPDI
	case 0x200E:
		return ClassL
	case 0x200F:
		return ClassR
	case 0x061C:
		return ClassAL
	case 0x200B, 0x200C, 0x200D, 0xFEFF:
		return ClassBN
	}

	if r >= '0' && r <= '9' {
		return ClassEN
	}
	if (r >= 0x0660 && r <= 0x0669) || (r >= 0x06F0 && r <= 0x06F9) {
		return ClassAN
	}
	switch r {
	case '+', '-':
		return ClassES
	case '.', ',', ':', '/', 0x060C:
		return ClassCS
	case '$', '%', '#', '±', '€', '£', '¥', '°':
		return ClassET
	}

	if IsArabicCombining(r) || (r >= 0x0591 && r <= 0x05C7) || unicode.Is(unicode.Mn, r) || unicode.Is(unicode.Me, r) {
		return ClassNSM
	}
	if IsArabicRune(r) {
		return ClassAL
	}
	if IsHebrewRune(r) {
		return ClassR
	}
	if unicode.IsLetter(r) {
		return ClassL
	}
	return ClassON
}

func isCombiningForL3(r rune) bool {
	return IsArabicCombining(r) || (r >= 0x0591 && r <= 0x05C7) || unicode.Is(unicode.Mn, r) || unicode.Is(unicode.Me, r)
}

func isX9RemovedClass(c BidiClass) bool {
	switch c {
	case ClassRLE, ClassLRE, ClassRLO, ClassLRO, ClassPDF, ClassBN:
		return true
	default:
		return false
	}
}

func isIsolateInitiator(c BidiClass) bool {
	return c == ClassLRI || c == ClassRLI || c == ClassFSI
}

// AnalyzeParagraph runs UAX #9 P2-I2 on cells and returns the resolved paragraph embedding level (0 or 1).
func AnalyzeParagraph(cells []StyledRune, forcedDir *uint8) uint8 {
	n := len(cells)
	if n == 0 {
		if forcedDir != nil {
			return *forcedDir
		}
		return 0
	}

	classes := make([]BidiClass, n)
	for i := 0; i < n; i++ {
		c := ClassifyBidiRune(cells[i].Rune)
		classes[i] = c
		cells[i].OrigClass = uint8(c)
		if isCombiningForL3(cells[i].Rune) {
			cells[i].Flags |= flagCombining
		}
	}

	var paraLevel uint8
	if forcedDir != nil {
		paraLevel = *forcedDir & 1
	} else {
		paraLevel = determineParaLevel(classes, 0, n)
	}

	// X1-X8: Explicit levels & isolates
	stack := make([]statusEntry, 1, uax9MaxDepth+2)
	stack[0] = statusEntry{level: paraLevel, override: overrideNone, isolate: false}
	overflowIsolate := 0
	overflowEmbedding := 0
	validIsolate := 0

	for i := 0; i < n; i++ {
		c := classes[i]
		top := stack[len(stack)-1]

		switch c {
		case ClassRLE, ClassLRE, ClassRLO, ClassLRO:
			cells[i].Flags |= flagX9Removed
			var nextLvl uint8
			if c == ClassRLE || c == ClassRLO {
				nextLvl = (top.level + 1) | 1
			} else {
				nextLvl = (top.level + 2) &^ 1
			}
			if nextLvl <= uax9MaxDepth && overflowIsolate == 0 && overflowEmbedding == 0 {
				ov := overrideNone
				if c == ClassLRO {
					ov = overrideL
				} else if c == ClassRLO {
					ov = overrideR
				}
				stack = append(stack, statusEntry{level: nextLvl, override: ov, isolate: false})
			} else if overflowIsolate == 0 {
				overflowEmbedding++
			}

		case ClassRLI, ClassLRI, ClassFSI:
			cells[i].Level = top.level
			if top.override == overrideL {
				classes[i] = ClassL
			} else if top.override == overrideR {
				classes[i] = ClassR
			}
			useRTL := c == ClassRLI
			if c == ClassFSI {
				end := findMatchingPDI(classes, i+1)
				useRTL = determineParaLevel(classes, i+1, end) == 1
			}
			var nextLvl uint8
			if useRTL {
				nextLvl = (top.level + 1) | 1
			} else {
				nextLvl = (top.level + 2) &^ 1
			}
			if nextLvl <= uax9MaxDepth && overflowIsolate == 0 && overflowEmbedding == 0 {
				validIsolate++
				stack = append(stack, statusEntry{level: nextLvl, override: overrideNone, isolate: true})
			} else {
				overflowIsolate++
			}

		case ClassPDI:
			if overflowIsolate > 0 {
				overflowIsolate--
			} else if validIsolate > 0 {
				overflowEmbedding = 0
				for len(stack) > 1 && !stack[len(stack)-1].isolate {
					stack = stack[:len(stack)-1]
				}
				if len(stack) > 1 {
					stack = stack[:len(stack)-1]
				}
				validIsolate--
			}
			top = stack[len(stack)-1]
			cells[i].Level = top.level
			if top.override == overrideL {
				classes[i] = ClassL
			} else if top.override == overrideR {
				classes[i] = ClassR
			}

		case ClassPDF:
			cells[i].Flags |= flagX9Removed
			if overflowIsolate == 0 {
				if overflowEmbedding > 0 {
					overflowEmbedding--
				} else if len(stack) > 1 && !stack[len(stack)-1].isolate {
					stack = stack[:len(stack)-1]
				}
			}

		case ClassB:
			cells[i].Level = paraLevel
			stack = stack[:1]
			overflowIsolate = 0
			overflowEmbedding = 0
			validIsolate = 0

		case ClassBN:
			cells[i].Flags |= flagX9Removed
			cells[i].Level = top.level

		default:
			cells[i].Level = top.level
			if top.override == overrideL {
				classes[i] = ClassL
			} else if top.override == overrideR {
				classes[i] = ClassR
			}
		}
	}

	// X10: Build isolating run sequences and resolve W1-W7, N0-N2, I1-I2.
	runs := buildIsolatingRunSequences(cells, classes, paraLevel)
	for _, seq := range runs {
		resolveRunSequence(cells, classes, seq)
	}
	return paraLevel
}

func determineParaLevel(classes []BidiClass, start, end int) uint8 {
	depth := 0
	for i := start; i < end; i++ {
		c := classes[i]
		if isIsolateInitiator(c) {
			depth++
			continue
		}
		if c == ClassPDI {
			if depth > 0 {
				depth--
			}
			continue
		}
		if depth > 0 {
			continue
		}
		if c == ClassL {
			return 0
		}
		if c == ClassR || c == ClassAL {
			return 1
		}
	}
	return 0
}

func findMatchingPDI(classes []BidiClass, start int) int {
	depth := 1
	for i := start; i < len(classes); i++ {
		if isIsolateInitiator(classes[i]) {
			depth++
		} else if classes[i] == ClassPDI {
			depth--
			if depth == 0 {
				return i
			}
		}
	}
	return len(classes)
}

type runSeq struct {
	indices []int
	sos     BidiClass
	eos     BidiClass
	level   uint8
}

func buildIsolatingRunSequences(cells []StyledRune, classes []BidiClass, paraLevel uint8) []runSeq {
	n := len(cells)
	type levelRun struct {
		start int
		end   int
		level uint8
	}
	var levelRuns []levelRun
	i := 0
	for i < n {
		if cells[i].Flags&flagX9Removed != 0 {
			i++
			continue
		}
		lvl := cells[i].Level
		j := i + 1
		for j < n {
			if cells[j].Flags&flagX9Removed != 0 {
				j++
				continue
			}
			if cells[j].Level != lvl {
				break
			}
			j++
		}
		levelRuns = append(levelRuns, levelRun{start: i, end: j, level: lvl})
		i = j
	}
	if len(levelRuns) == 0 {
		return nil
	}

	// Link isolate initiators to matching PDI runs (simple linear scan per BD13).
	used := make([]bool, len(levelRuns))
	var out []runSeq
	for rIdx, lr := range levelRuns {
		if used[rIdx] {
			continue
		}
		used[rIdx] = true
		var idxs []int
		appendRun := func(r levelRun) {
			for k := r.start; k < r.end; k++ {
				if cells[k].Flags&flagX9Removed == 0 {
					idxs = append(idxs, k)
				}
			}
		}
		appendRun(lr)

		curLast := idxs[len(idxs)-1]
		for isIsolateInitiator(classes[curLast]) {
			pdiPos := findMatchingPDI(classes, curLast+1)
			if pdiPos >= n {
				break
			}
			foundNext := -1
			for candIdx, cand := range levelRuns {
				if !used[candIdx] && cand.start <= pdiPos && pdiPos < cand.end {
					foundNext = candIdx
					break
				}
			}
			if foundNext < 0 {
				break
			}
			used[foundNext] = true
			appendRun(levelRuns[foundNext])
			curLast = idxs[len(idxs)-1]
		}

		firstIdx := idxs[0]
		lastIdx := idxs[len(idxs)-1]

		prevLvl := paraLevel
		for p := firstIdx - 1; p >= 0; p-- {
			if cells[p].Flags&flagX9Removed == 0 {
				prevLvl = cells[p].Level
				break
			}
		}
		sos := ClassL
		if maxU8(prevLvl, lr.level)%2 == 1 {
			sos = ClassR
		}

		nextLvl := paraLevel
		if !isIsolateInitiator(classes[lastIdx]) {
			for p := lastIdx + 1; p < n; p++ {
				if cells[p].Flags&flagX9Removed == 0 {
					nextLvl = cells[p].Level
					break
				}
			}
		}
		eos := ClassL
		if maxU8(nextLvl, lr.level)%2 == 1 {
			eos = ClassR
		}

		out = append(out, runSeq{indices: idxs, sos: sos, eos: eos, level: lr.level})
	}
	return out
}

func resolveRunSequence(cells []StyledRune, classes []BidiClass, seq runSeq) {
	idxs := seq.indices
	m := len(idxs)
	if m == 0 {
		return
	}

	// W1: NSM -> prev type (or sos), ON after isolate initiator/PDI.
	for k := 0; k < m; k++ {
		idx := idxs[k]
		if classes[idx] == ClassNSM {
			if k == 0 {
				classes[idx] = seq.sos
			} else {
				prev := classes[idxs[k-1]]
				if isIsolateInitiator(prev) || prev == ClassPDI {
					classes[idx] = ClassON
				} else {
					classes[idx] = prev
				}
			}
		}
	}

	// W2: EN -> AN if preceding strong type is AL.
	for k := 0; k < m; k++ {
		idx := idxs[k]
		if classes[idx] == ClassEN {
			prevStrong := seq.sos
			for p := k - 1; p >= 0; p-- {
				pc := classes[idxs[p]]
				if pc == ClassL || pc == ClassR || pc == ClassAL {
					prevStrong = pc
					break
				}
			}
			if prevStrong == ClassAL {
				classes[idx] = ClassAN
			}
		}
	}

	// W3: AL -> R
	for _, idx := range idxs {
		if classes[idx] == ClassAL {
			classes[idx] = ClassR
		}
	}

	// W4: Single ES between EN..EN -> EN; single CS between EN..EN or AN..AN -> EN/AN.
	for k := 1; k < m-1; k++ {
		idx := idxs[k]
		prev := classes[idxs[k-1]]
		next := classes[idxs[k+1]]
		if classes[idx] == ClassES && prev == ClassEN && next == ClassEN {
			classes[idx] = ClassEN
		} else if classes[idx] == ClassCS {
			if prev == ClassEN && next == ClassEN {
				classes[idx] = ClassEN
			} else if prev == ClassAN && next == ClassAN {
				classes[idx] = ClassAN
			}
		}
	}

	// W5: ET adjacent to EN -> EN.
	for k := 0; k < m; k++ {
		if classes[idxs[k]] != ClassET {
			continue
		}
		adjEN := (k > 0 && classes[idxs[k-1]] == ClassEN) || (k+1 < m && classes[idxs[k+1]] == ClassEN)
		if !adjEN {
			// Scan contiguous ET run
			j := k
			for j < m && classes[idxs[j]] == ClassET {
				j++
			}
			if (k > 0 && classes[idxs[k-1]] == ClassEN) || (j < m && classes[idxs[j]] == ClassEN) {
				for t := k; t < j; t++ {
					classes[idxs[t]] = ClassEN
				}
			}
			k = j - 1
		} else {
			classes[idxs[k]] = ClassEN
		}
	}

	// W6: Remaining ES/ET/CS -> ON.
	for _, idx := range idxs {
		switch classes[idx] {
		case ClassES, ClassET, ClassCS:
			classes[idx] = ClassON
		}
	}

	// W7: EN -> L if preceding strong type is L.
	for k := 0; k < m; k++ {
		idx := idxs[k]
		if classes[idx] == ClassEN {
			prevStrong := seq.sos
			for p := k - 1; p >= 0; p-- {
				pc := classes[idxs[p]]
				if pc == ClassL || pc == ClassR {
					prevStrong = pc
					break
				}
			}
			if prevStrong == ClassL {
				classes[idx] = ClassL
			}
		}
	}

	// N0 (BD16): Paired Brackets (fixed 63-element stack, canonical 2329/3008, no </>).
	resolveN0Brackets(cells, classes, idxs, seq.sos, seq.level)

	// N1 & N2: Neutrals & isolates.
	embedDir := ClassL
	if seq.level%2 == 1 {
		embedDir = ClassR
	}
	isNI := func(c BidiClass) bool {
		switch c {
		case ClassB, ClassS, ClassWS, ClassON, ClassLRI, ClassRLI, ClassFSI, ClassPDI:
			return true
		default:
			return false
		}
	}
	strongForN := func(c BidiClass) BidiClass {
		if c == ClassEN || c == ClassAN {
			return ClassR
		}
		return c
	}

	for k := 0; k < m; k++ {
		if !isNI(classes[idxs[k]]) {
			continue
		}
		j := k + 1
		for j < m && isNI(classes[idxs[j]]) {
			j++
		}
		lead := seq.sos
		if k > 0 {
			lead = strongForN(classes[idxs[k-1]])
		}
		trail := seq.eos
		if j < m {
			trail = strongForN(classes[idxs[j]])
		}
		resolved := embedDir
		if lead == trail && (lead == ClassL || lead == ClassR) {
			resolved = lead
		}
		for t := k; t < j; t++ {
			classes[idxs[t]] = resolved
		}
		k = j - 1
	}

	// I1 & I2: Implicit levels.
	for _, idx := range idxs {
		c := classes[idx]
		if seq.level%2 == 0 {
			if c == ClassR {
				cells[idx].Level++
			} else if c == ClassAN || c == ClassEN {
				cells[idx].Level += 2
			}
		} else {
			if c == ClassL || c == ClassEN || c == ClassAN {
				cells[idx].Level++
			}
		}
	}
}

type bpaEntry struct {
	closeRune rune
	pos       int // index in idxs
}

type bpaPair struct {
	openPos  int
	closePos int
}

func resolveN0Brackets(cells []StyledRune, classes []BidiClass, idxs []int, sos BidiClass, level uint8) {
	var stack [bpaMaxStack]bpaEntry
	sp := 0
	var pairs []bpaPair

	for k, idx := range idxs {
		if classes[idx] != ClassON {
			continue
		}
		r := cells[idx].Rune
		if closeR, isOpen := pairedBracketOpen(r); isOpen {
			if sp >= bpaMaxStack {
				return // BD16 overflow: abort BPA entirely
			}
			stack[sp] = bpaEntry{closeRune: closeR, pos: k}
			sp++
		} else if isCloseBracket(r) {
			for p := sp - 1; p >= 0; p-- {
				if bracketsMatch(stack[p].closeRune, r) {
					pairs = append(pairs, bpaPair{openPos: stack[p].pos, closePos: k})
					sp = p
					break
				}
			}
		}
	}

	if len(pairs) == 0 {
		return
	}
	sort.Slice(pairs, func(i, j int) bool { return pairs[i].openPos < pairs[j].openPos })

	embedDir := ClassL
	oppDir := ClassR
	if level%2 == 1 {
		embedDir = ClassR
		oppDir = ClassL
	}

	for _, pr := range pairs {
		foundEmbed := false
		foundOpp := false
		for k := pr.openPos + 1; k < pr.closePos; k++ {
			c := classes[idxs[k]]
			if c == ClassEN || c == ClassAN {
				c = ClassR
			}
			if c == embedDir {
				foundEmbed = true
				break
			}
			if c == oppDir {
				foundOpp = true
			}
		}
		var resolved BidiClass
		if foundEmbed {
			resolved = embedDir
		} else if foundOpp {
			prev := sos
			for k := pr.openPos - 1; k >= 0; k-- {
				c := classes[idxs[k]]
				if c == ClassEN || c == ClassAN {
					c = ClassR
				}
				if c == ClassL || c == ClassR {
					prev = c
					break
				}
			}
			if prev == oppDir {
				resolved = oppDir
			} else {
				resolved = embedDir
			}
		} else {
			continue
		}
		classes[idxs[pr.openPos]] = resolved
		classes[idxs[pr.closePos]] = resolved
	}
}

func pairedBracketOpen(r rune) (rune, bool) {
	switch r {
	case '(':
		return ')', true
	case '[':
		return ']', true
	case '{':
		return '}', true
	case 0x2329, 0x3008:
		return 0x3009, true
	default:
		return 0, false
	}
}

func isCloseBracket(r rune) bool {
	switch r {
	case ')', ']', '}', 0x232A, 0x3009:
		return true
	default:
		return false
	}
}

func bracketsMatch(expectedClose, actual rune) bool {
	if expectedClose == actual {
		return true
	}
	return (expectedClose == 0x3009 || expectedClose == 0x232A) && (actual == 0x3009 || actual == 0x232A)
}

// ReorderLine applies UAX #9 L1-L4 to a single visual line of StyledRunes.
func ReorderLine(line []StyledRune, paraLevel uint8) []StyledRune {
	n := len(line)
	if n == 0 {
		return nil
	}
	out := make([]StyledRune, 0, n)
	for _, c := range line {
		if c.Flags&flagX9Removed == 0 {
			out = append(out, c)
		}
	}
	m := len(out)
	if m == 0 {
		return nil
	}

	// L1: Reset S/B and trailing WS/isolates (and WS/isolates preceding S/B) to paraLevel.
	isResettable := func(orig uint8) bool {
		c := BidiClass(orig)
		return c == ClassWS || c == ClassFSI || c == ClassLRI || c == ClassRLI || c == ClassPDI
	}
	for i := 0; i < m; i++ {
		c := BidiClass(out[i].OrigClass)
		if c == ClassB || c == ClassS {
			out[i].Level = paraLevel
			for j := i - 1; j >= 0 && isResettable(out[j].OrigClass); j-- {
				out[j].Level = paraLevel
			}
		}
	}
	for j := m - 1; j >= 0 && isResettable(out[j].OrigClass); j-- {
		out[j].Level = paraLevel
	}

	// L2: Reverse contiguous slices from maxLevel down to minOddLevel.
	var maxLvl uint8
	minOdd := uint8(255)
	for _, c := range out {
		if c.Level > maxLvl {
			maxLvl = c.Level
		}
		if c.Level%2 == 1 && c.Level < minOdd {
			minOdd = c.Level
		}
	}
	if minOdd <= maxLvl {
		for lvl := maxLvl; lvl >= minOdd; lvl-- {
			i := 0
			for i < m {
				if out[i].Level < lvl {
					i++
					continue
				}
				j := i + 1
				for j < m && out[j].Level >= lvl {
					j++
				}
				reverseStyledRunes(out[i:j])
				i = j
			}
			if lvl == 0 {
				break
			}
		}
	}

	// L3: Combining marks on odd levels follow their base glyph in visual order.
	for i := 0; i < m; i++ {
		if out[i].Level%2 == 1 && out[i].Flags&flagCombining != 0 {
			j := i + 1
			for j < m && out[j].Flags&flagCombining != 0 {
				j++
			}
			if j < m && out[j].Level%2 == 1 {
				reverseStyledRunes(out[i : j+1])
				i = j
			}
		}
	}

	// L4: Mirror Bidi_Mirrored=Y characters (including '<' and '>') at odd levels.
	for i := 0; i < m; i++ {
		if out[i].Level%2 == 1 {
			out[i].Rune = MirrorBracketRune(out[i].Rune)
		}
	}

	return out
}

// ReorderUAX9Paragraph runs pure Unicode UAX #9 (P2-I2 + L1-L4) on a single paragraph
// without Arabic presentation-form shaping or semantic technical-token isolation.
func ReorderUAX9Paragraph(s string) string {
	if s == "" {
		return ""
	}
	cells := make([]StyledRune, 0, len(s))
	for off, r := range s {
		cells = append(cells, StyledRune{
			Rune:          r,
			LogicalOffset: int32(off),
			Width:         uint8(RuneWidth(r)),
		})
	}
	paraLevel := AnalyzeParagraph(cells, nil)
	vis := ReorderLine(cells, paraLevel)
	var b strings.Builder
	b.Grow(len(s))
	for _, c := range vis {
		b.WriteRune(c.Rune)
	}
	return b.String()
}

func reverseStyledRunes(s []StyledRune) {
	for i, j := 0, len(s)-1; i < j; i, j = i+1, j-1 {
		s[i], s[j] = s[j], s[i]
	}
}

func maxU8(a, b uint8) uint8 {
	if a > b {
		return a
	}
	return b
}
