package bidi

import "slices"

func resolveRunSequence(runes []rune, classes []BidiClass, levels []uint8, seq runSequence) {
	idx := seq.indices
	m := len(idx)
	if m == 0 {
		return
	}

	// W1: NSM -> prev type (or sos if at start); LRI/RLI/FSI/PDI -> ON.
	prevType := seq.sos
	for i := 0; i < m; i++ {
		p := idx[i]
		c := classes[p]
		if c == ClassNSM {
			classes[p] = prevType
		} else if c == ClassLRI || c == ClassRLI || c == ClassFSI || c == ClassPDI {
			prevType = ClassON
		} else {
			prevType = c
		}
	}

	// W2: EN -> AN if preceded by AL (searching backwards for strong type).
	lastStrong := seq.sos
	for i := 0; i < m; i++ {
		p := idx[i]
		c := classes[p]
		switch c {
		case ClassR, ClassL, ClassAL:
			lastStrong = c
		case ClassEN:
			if lastStrong == ClassAL {
				classes[p] = ClassAN
			}
		}
	}

	// W3: AL -> R.
	for i := 0; i < m; i++ {
		p := idx[i]
		if classes[p] == ClassAL {
			classes[p] = ClassR
		}
	}

	// W4: Single ES between EN and EN -> EN; single CS between EN/AN and same -> EN/AN.
	for i := 1; i < m-1; i++ {
		p := idx[i]
		c := classes[p]
		prev := classes[idx[i-1]]
		next := classes[idx[i+1]]
		if c == ClassES && prev == ClassEN && next == ClassEN {
			classes[p] = ClassEN
		} else if c == ClassCS && ((prev == ClassEN && next == ClassEN) || (prev == ClassAN && next == ClassAN)) {
			classes[p] = prev
		}
	}

	// W5: Sequence of ET adjacent to EN -> EN.
	for i := 0; i < m; i++ {
		if classes[idx[i]] != ClassET {
			continue
		}
		j := i
		for j+1 < m && classes[idx[j+1]] == ClassET {
			j++
		}
		adjEN := (i > 0 && classes[idx[i-1]] == ClassEN) || (j+1 < m && classes[idx[j+1]] == ClassEN)
		if adjEN {
			for k := i; k <= j; k++ {
				classes[idx[k]] = ClassEN
			}
		}
		i = j
	}

	// W6: Remaining ES, ET, CS -> ON.
	for i := 0; i < m; i++ {
		p := idx[i]
		switch classes[p] {
		case ClassES, ClassET, ClassCS:
			classes[p] = ClassON
		}
	}

	// W7: EN -> L if last strong type (or sos) was L.
	lastStrong = seq.sos
	for i := 0; i < m; i++ {
		p := idx[i]
		c := classes[p]
		if c == ClassL || c == ClassR {
			lastStrong = c
		} else if c == ClassEN && lastStrong == ClassL {
			classes[p] = ClassL
		}
	}

	// N0: Paired brackets (stack <= 63).
	if runes != nil {
		applyN0(runes, classes, seq)
	}

	// N1 & N2: Neutral/isolate resolution.
	embDir := levelToDir(seq.level)
	for i := 0; i < m; i++ {
		if !isNeutralOrIsolate(classes[idx[i]]) {
			continue
		}
		j := i
		for j+1 < m && isNeutralOrIsolate(classes[idx[j+1]]) {
			j++
		}
		lead := seq.sos
		if i > 0 {
			lead = strongForN(classes[idx[i-1]])
		}
		trail := seq.eos
		if j+1 < m {
			trail = strongForN(classes[idx[j+1]])
		}
		var resolved BidiClass
		if lead == trail {
			resolved = lead
		} else {
			resolved = embDir
		}
		for k := i; k <= j; k++ {
			classes[idx[k]] = resolved
		}
		i = j
	}

	// I1 & I2: Implicit levels.
	for i := 0; i < m; i++ {
		p := idx[i]
		c := classes[p]
		if seq.level%2 == 0 {
			if c == ClassR {
				levels[p] = seq.level + 1
			} else if c == ClassAN || c == ClassEN {
				levels[p] = seq.level + 2
			}
		} else {
			if c == ClassL || c == ClassEN || c == ClassAN {
				levels[p] = seq.level + 1
			}
		}
	}
}

func applyN0(runes []rune, classes []BidiClass, seq runSequence) {
	idx := seq.indices
	m := len(idx)
	type bracketEntry struct {
		seqPos int
		pair   rune
	}
	type bracketPair struct {
		openPos  int
		closePos int
	}

	var stack [bpaMaxStack]bracketEntry
	stackLen := 0
	var pairs []bracketPair

	for i := 0; i < m; i++ {
		p := idx[i]
		if classes[p] != ClassON {
			continue
		}
		kind, pairRune := BracketOf(runes[p])
		if kind == BracketOpen {
			if stackLen >= bpaMaxStack {
				return
			}
			stack[stackLen] = bracketEntry{seqPos: i, pair: pairRune}
			stackLen++
		} else if kind == BracketClose {
			for s := stackLen - 1; s >= 0; s-- {
				if stack[s].pair == runes[p] || (runes[p] == 0x232A && stack[s].pair == 0x3009) || (runes[p] == 0x3009 && stack[s].pair == 0x232A) {
					pairs = append(pairs, bracketPair{openPos: stack[s].seqPos, closePos: i})
					stackLen = s
					break
				}
			}
		}
	}

	// Sort pairs by openPos ascending in O(P log P).
	slices.SortFunc(pairs, func(a, b bracketPair) int {
		return a.openPos - b.openPos
	})

	embDir := levelToDir(seq.level)
	for _, bp := range pairs {
		hasSame := false
		hasOpp := false
		for k := bp.openPos + 1; k < bp.closePos; k++ {
			sc := strongForN(classes[idx[k]])
			if sc == embDir {
				hasSame = true
				break
			} else if sc == ClassL || sc == ClassR {
				hasOpp = true
			}
		}
		var resolved BidiClass
		if hasSame {
			resolved = embDir
		} else if hasOpp {
			// Check preceding strong type.
			prec := seq.sos
			for k := bp.openPos - 1; k >= 0; k-- {
				sc := strongForN(classes[idx[k]])
				if sc == ClassL || sc == ClassR {
					prec = sc
					break
				}
			}
			if prec != embDir {
				resolved = prec
			} else {
				resolved = embDir
			}
		} else {
			continue
		}
		classes[idx[bp.openPos]] = resolved
		classes[idx[bp.closePos]] = resolved
		// UAX #9 N0: Any NSMs immediately following the bracket (converted to ON in W1)
		// also take the resolved strong type.
		for k := bp.openPos + 1; k < m && classes[idx[k]] == ClassON; k++ {
			if ClassOf(runes[idx[k]]) == ClassNSM {
				classes[idx[k]] = resolved
			} else {
				break
			}
		}
		for k := bp.closePos + 1; k < m && classes[idx[k]] == ClassON; k++ {
			if ClassOf(runes[idx[k]]) == ClassNSM {
				classes[idx[k]] = resolved
			} else {
				break
			}
		}
	}
}

func isNeutralOrIsolate(c BidiClass) bool {
	switch c {
	case ClassB, ClassS, ClassWS, ClassON, ClassLRI, ClassRLI, ClassFSI, ClassPDI:
		return true
	}
	return false
}

func strongForN(c BidiClass) BidiClass {
	if c == ClassEN || c == ClassAN {
		return ClassR
	}
	return c
}

func applyL1(origClasses []BidiClass, levels []uint8, paraLevel uint8) {
	n := len(origClasses)
	for i := n - 1; i >= 0; i-- {
		c := origClasses[i]
		if c == ClassB || c == ClassS {
			levels[i] = paraLevel
			for j := i - 1; j >= 0; j-- {
				cj := origClasses[j]
				if cj == ClassWS || cj == ClassFSI || cj == ClassLRI || cj == ClassRLI || cj == ClassPDI || isX9Removed(cj) {
					levels[j] = paraLevel
				} else {
					break
				}
			}
		}
	}
	// Trailing whitespace/isolates/X9 at end of paragraph.
	for i := n - 1; i >= 0; i-- {
		c := origClasses[i]
		if c == ClassWS || c == ClassFSI || c == ClassLRI || c == ClassRLI || c == ClassPDI || isX9Removed(c) || c == ClassB || c == ClassS {
			levels[i] = paraLevel
		} else {
			break
		}
	}
}

func reorderL2(levels []uint8) []int {
	n := len(levels)
	indices := make([]int, n)
	for i := 0; i < n; i++ {
		indices[i] = i
	}
	if n <= 1 {
		return indices
	}

	var maxLevel uint8
	minOdd := uint8(255)
	for _, lvl := range levels {
		if lvl > maxLevel {
			maxLevel = lvl
		}
		if lvl%2 == 1 && lvl < minOdd {
			minOdd = lvl
		}
	}
	if minOdd == 255 {
		return indices
	}

	for lvl := maxLevel; lvl >= minOdd; lvl-- {
		i := 0
		for i < n {
			if levels[indices[i]] < lvl {
				i++
				continue
			}
			j := i
			for j+1 < n && levels[indices[j+1]] >= lvl {
				j++
			}
			for l, r := i, j; l < r; l, r = l+1, r-1 {
				indices[l], indices[r] = indices[r], indices[l]
			}
			i = j + 1
		}
	}
	return indices
}
