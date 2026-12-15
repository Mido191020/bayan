package bidi

// Direction specifies the base paragraph direction for UAX #9 resolution.
type Direction uint8

const (
	DirAuto Direction = iota
	DirLTR
	DirRTL
)

// Options configures UAX #9 reordering behavior.
type Options struct {
	BaseDir     Direction
	IsolateTech bool // UTS #55 URLs, paths (C:\dev\bayan), JSON keys, CLI flags (Batch 3)
	UseBarriers bool // Split on │ ┃ ║ vertical dividers before reordering (Batch 3)
}

const (
	uax9MaxDepth = 125
	bpaMaxStack  = 63
)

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

// ReorderIndices returns the visual-to-logical index mapping (len == len(runes)).
func ReorderIndices(runes []rune, opts Options) []int {
	n := len(runes)
	if n == 0 {
		return nil
	}
	if opts.UseBarriers {
		return reorderWithBarriers(runes, opts)
	}
	if opts.IsolateTech {
		return reorderWithIsolates(runes, opts)
	}
	levels, _ := ResolveLevels(runes, opts.BaseDir)
	order := make([]int, 0, n)
	pStart := 0
	for i := 0; i <= n; i++ {
		if i == n || ClassOf(runes[i]) == ClassB {
			if i > pStart {
				subOrder := reorderL2(levels[pStart:i])
				for _, idx := range subOrder {
					order = append(order, pStart+idx)
				}
			}
			if i < n {
				order = append(order, i)
			}
			pStart = i + 1
		}
	}
	return order
}

// ApplyL4Mirroring applies UAX #9 Rule L4: mirrors characters with a
// Bidi_Mirroring_Glyph when their resolved embedding level is odd.
func ApplyL4Mirroring(runes []rune, levels []uint8) []rune {
	out := make([]rune, len(runes))
	copy(out, runes)
	limit := len(runes)
	if len(levels) < limit {
		limit = len(levels)
	}
	for i := 0; i < limit; i++ {
		if levels[i]%2 == 1 {
			if m := MirrorOf(out[i]); m != 0 {
				out[i] = m
			}
		}
	}
	return out
}

// ResolveLevels runs UAX #9 (P2-P3, X1-X10, W1-W7, N0-N2, I1-I2, L1) on runes
// and returns the resolved embedding levels and paragraph embedding level.
func ResolveLevels(runes []rune, baseDir Direction) ([]uint8, uint8) {
	n := len(runes)
	if n == 0 {
		if baseDir == DirRTL {
			return nil, 1
		}
		return nil, 0
	}
	classes := make([]BidiClass, n)
	for i, r := range runes {
		classes[i] = ClassOf(r)
	}
	return resolveLevelsCore(runes, classes, baseDir)
}

// ResolveLevelsFromClasses runs UAX #9 on pre-classified BidiClass sequences
// (used by official BidiTest.txt conformance tests).
func ResolveLevelsFromClasses(classes []BidiClass, baseDir Direction) ([]uint8, uint8) {
	return resolveLevelsCore(nil, classes, baseDir)
}

func resolveLevelsCore(runes []rune, origClasses []BidiClass, baseDir Direction) ([]uint8, uint8) {
	n := len(origClasses)
	if n == 0 {
		if baseDir == DirRTL {
			return nil, 1
		}
		return nil, 0
	}

	// Fast path: check if there are multiple paragraphs (ClassB before n-1).
	hasSplit := false
	for i := 0; i < n-1; i++ {
		if origClasses[i] == ClassB {
			hasSplit = true
			break
		}
	}
	if !hasSplit {
		return resolveSingleParaCore(runes, origClasses, baseDir)
	}

	// UAX #9 P1: Split text into independent paragraphs on ClassB.
	levels := make([]uint8, n)
	var firstParaLevel uint8
	first := true
	start := 0
	for i := 0; i < n; i++ {
		if origClasses[i] == ClassB || i == n-1 {
			end := i + 1
			var subRunes []rune
			if runes != nil {
				subRunes = runes[start:end]
			}
			subLevels, pLvl := resolveSingleParaCore(subRunes, origClasses[start:end], baseDir)
			copy(levels[start:end], subLevels)
			if first {
				firstParaLevel = pLvl
				first = false
			}
			start = end
		}
	}
	return levels, firstParaLevel
}

func resolveSingleParaCore(runes []rune, origClasses []BidiClass, baseDir Direction) ([]uint8, uint8) {
	n := len(origClasses)
	if n == 0 {
		if baseDir == DirRTL {
			return nil, 1
		}
		return nil, 0
	}

	// P2-P3: Determine paragraph embedding level.
	paraLevel := determineParaLevel(origClasses, baseDir)

	// X1-X8: Explicit levels and directions.
	levels := make([]uint8, n)
	classes := make([]BidiClass, n)
	copy(classes, origClasses)

	stack := make([]statusEntry, 1, uax9MaxDepth+2)
	stack[0] = statusEntry{level: paraLevel, override: overrideNone, isolate: false}

	overflowIsolateCount := 0
	overflowEmbeddingCount := 0
	validIsolateCount := 0

	for i := 0; i < n; i++ {
		c := classes[i]
		top := stack[len(stack)-1]

		switch c {
		case ClassRLE:
			newLevel := (top.level + 1) | 1
			if newLevel <= uax9MaxDepth && overflowIsolateCount == 0 && overflowEmbeddingCount == 0 {
				stack = append(stack, statusEntry{level: newLevel, override: overrideNone, isolate: false})
			} else if overflowIsolateCount == 0 {
				overflowEmbeddingCount++
			}
			levels[i] = top.level
			classes[i] = ClassBN

		case ClassLRE:
			newLevel := (top.level + 2) &^ 1
			if newLevel <= uax9MaxDepth && overflowIsolateCount == 0 && overflowEmbeddingCount == 0 {
				stack = append(stack, statusEntry{level: newLevel, override: overrideNone, isolate: false})
			} else if overflowIsolateCount == 0 {
				overflowEmbeddingCount++
			}
			levels[i] = top.level
			classes[i] = ClassBN

		case ClassRLO:
			newLevel := (top.level + 1) | 1
			if newLevel <= uax9MaxDepth && overflowIsolateCount == 0 && overflowEmbeddingCount == 0 {
				stack = append(stack, statusEntry{level: newLevel, override: overrideR, isolate: false})
			} else if overflowIsolateCount == 0 {
				overflowEmbeddingCount++
			}
			levels[i] = top.level
			classes[i] = ClassBN

		case ClassLRO:
			newLevel := (top.level + 2) &^ 1
			if newLevel <= uax9MaxDepth && overflowIsolateCount == 0 && overflowEmbeddingCount == 0 {
				stack = append(stack, statusEntry{level: newLevel, override: overrideL, isolate: false})
			} else if overflowIsolateCount == 0 {
				overflowEmbeddingCount++
			}
			levels[i] = top.level
			classes[i] = ClassBN

		case ClassRLI, ClassLRI, ClassFSI:
			levels[i] = top.level
			if top.override == overrideL {
				classes[i] = ClassL
			} else if top.override == overrideR {
				classes[i] = ClassR
			}

			if overflowIsolateCount > 0 || overflowEmbeddingCount > 0 || top.level >= uax9MaxDepth {
				overflowIsolateCount++
				continue
			}

			var dir BidiClass
			if c == ClassRLI {
				dir = ClassR
			} else if c == ClassLRI {
				dir = ClassL
			} else {
				// FSI: determine direction from matching isolate content (P2-P3).
				if determineIsolateParaLevel(origClasses, i) == 1 {
					dir = ClassR
				} else {
					dir = ClassL
				}
			}

			var newLevel uint8
			if dir == ClassR {
				newLevel = (top.level + 1) | 1
			} else {
				newLevel = (top.level + 2) &^ 1
			}
			if newLevel <= uax9MaxDepth {
				validIsolateCount++
				stack = append(stack, statusEntry{level: newLevel, override: overrideNone, isolate: true})
			} else {
				overflowIsolateCount++
			}

		case ClassPDI:
			if overflowIsolateCount > 0 {
				overflowIsolateCount--
			} else if validIsolateCount > 0 {
				overflowEmbeddingCount = 0
				for len(stack) > 1 && !stack[len(stack)-1].isolate {
					stack = stack[:len(stack)-1]
				}
				if len(stack) > 1 {
					stack = stack[:len(stack)-1]
				}
				validIsolateCount--
			}
			top = stack[len(stack)-1]
			levels[i] = top.level
			if top.override == overrideL {
				classes[i] = ClassL
			} else if top.override == overrideR {
				classes[i] = ClassR
			}

		case ClassPDF:
			levels[i] = top.level
			classes[i] = ClassBN
			if overflowIsolateCount == 0 {
				if overflowEmbeddingCount > 0 {
					overflowEmbeddingCount--
				} else if !top.isolate && len(stack) > 1 {
					stack = stack[:len(stack)-1]
				}
			}

		case ClassB:
			levels[i] = paraLevel
			stack = stack[:1]
			overflowIsolateCount = 0
			overflowEmbeddingCount = 0
			validIsolateCount = 0

		case ClassBN:
			levels[i] = top.level

		default:
			levels[i] = top.level
			if top.override == overrideL {
				classes[i] = ClassL
			} else if top.override == overrideR {
				classes[i] = ClassR
			}
		}
	}

	// X10: Identify isolating run sequences and apply W1-W7, N0-N2, I1-I2.
	runs := buildIsolatingRunSequences(origClasses, classes, levels, paraLevel)
	for _, seq := range runs {
		resolveRunSequence(runes, classes, levels, seq)
	}

	// L1: Reset levels of trailing whitespace/separators and BN/explicit format chars.
	applyL1(origClasses, levels, paraLevel)

	return levels, paraLevel
}

func determineParaLevel(classes []BidiClass, baseDir Direction) uint8 {
	if baseDir == DirLTR {
		return 0
	}
	if baseDir == DirRTL {
		return 1
	}
	depth := 0
	for _, c := range classes {
		switch c {
		case ClassLRI, ClassRLI, ClassFSI:
			depth++
		case ClassPDI:
			if depth > 0 {
				depth--
			}
		case ClassL:
			if depth == 0 {
				return 0
			}
		case ClassR, ClassAL:
			if depth == 0 {
				return 1
			}
		}
	}
	return 0
}

func determineIsolateParaLevel(classes []BidiClass, fsiIdx int) uint8 {
	depth := 0
	for i := fsiIdx + 1; i < len(classes); i++ {
		c := classes[i]
		switch c {
		case ClassLRI, ClassRLI, ClassFSI:
			depth++
		case ClassPDI:
			if depth == 0 {
				return 0
			}
			depth--
		case ClassL:
			if depth == 0 {
				return 0
			}
		case ClassR, ClassAL:
			if depth == 0 {
				return 1
			}
		}
	}
	return 0
}

type runSequence struct {
	indices []int
	sos     BidiClass
	eos     BidiClass
	level   uint8
}

func buildIsolatingRunSequences(origClasses, classes []BidiClass, levels []uint8, paraLevel uint8) []runSequence {
	n := len(classes)
	// First, build level runs (ignoring X9-removed BN).
	type levelRun struct {
		indices []int
		level   uint8
	}
	var levelRuns []levelRun
	for i := 0; i < n; i++ {
		if isX9Removed(origClasses[i]) {
			continue
		}
		lvl := levels[i]
		if len(levelRuns) > 0 && levelRuns[len(levelRuns)-1].level == lvl {
			levelRuns[len(levelRuns)-1].indices = append(levelRuns[len(levelRuns)-1].indices, i)
		} else {
			levelRuns = append(levelRuns, levelRun{indices: []int{i}, level: lvl})
		}
	}
	if len(levelRuns) == 0 {
		return nil
	}

	// Connect level runs via isolate/PDI pairs.
	runOf := make([]int, n)
	for i := range runOf {
		runOf[i] = -1
	}
	for rIdx, lr := range levelRuns {
		for _, idx := range lr.indices {
			runOf[idx] = rIdx
		}
	}

	nextRun := make([]int, len(levelRuns))
	hasPrev := make([]bool, len(levelRuns))
	for i := range nextRun {
		nextRun[i] = -1
	}

	// Match each isolate initiator with its PDI.
	var isoStack []int
	for i := 0; i < n; i++ {
		c := origClasses[i]
		if c == ClassLRI || c == ClassRLI || c == ClassFSI {
			isoStack = append(isoStack, i)
		} else if c == ClassPDI && len(isoStack) > 0 {
			openIdx := isoStack[len(isoStack)-1]
			isoStack = isoStack[:len(isoStack)-1]
			rOpen := runOf[openIdx]
			rClose := runOf[i]
			if rOpen >= 0 && rClose >= 0 && rOpen != rClose && levels[openIdx] == levels[i] {
				nextRun[rOpen] = rClose
				hasPrev[rClose] = true
			}
		}
	}

	var seqs []runSequence
	for rIdx, lr := range levelRuns {
		if hasPrev[rIdx] {
			continue
		}
		var indices []int
		cur := rIdx
		for cur != -1 {
			indices = append(indices, levelRuns[cur].indices...)
			cur = nextRun[cur]
		}
		firstIdx := indices[0]
		lastIdx := indices[len(indices)-1]

		prevLevel := paraLevel
		for j := firstIdx - 1; j >= 0; j-- {
			if !isX9Removed(origClasses[j]) {
				prevLevel = levels[j]
				break
			}
		}
		succLevel := paraLevel
		if origClasses[lastIdx] != ClassLRI && origClasses[lastIdx] != ClassRLI && origClasses[lastIdx] != ClassFSI {
			for j := lastIdx + 1; j < n; j++ {
				if !isX9Removed(origClasses[j]) {
					succLevel = levels[j]
					break
				}
			}
		}

		sos := levelToDir(maxU8(lr.level, prevLevel))
		eos := levelToDir(maxU8(lr.level, succLevel))
		seqs = append(seqs, runSequence{
			indices: indices,
			sos:     sos,
			eos:     eos,
			level:   lr.level,
		})
	}
	return seqs
}

func isX9Removed(c BidiClass) bool {
	return c == ClassRLE || c == ClassLRE || c == ClassRLO || c == ClassLRO || c == ClassPDF || c == ClassBN
}

func levelToDir(lvl uint8) BidiClass {
	if lvl%2 == 1 {
		return ClassR
	}
	return ClassL
}

func maxU8(a, b uint8) uint8 {
	if a > b {
		return a
	}
	return b
}
