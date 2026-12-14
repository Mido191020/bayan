//go:build ignore

package main

import (
	"bufio"
	"bytes"
	"fmt"
	"go/format"
	"os"
	"path/filepath"
	"strconv"
	"strings"
)

const (
	maxRune   = 0x10FFFF
	numBlocks = (maxRune + 1) >> 8 // 4352
)

const (
	joinU uint8 = 0 // Non-joining
	joinR uint8 = 1 // Right-joining
	joinL uint8 = 2 // Left-joining
	joinD uint8 = 3 // Dual-joining
	joinC uint8 = 4 // Join-causing
	joinT uint8 = 5 // Transparent
)

var joinTypeMap = map[string]uint8{
	"U": joinU,
	"R": joinR,
	"L": joinL,
	"D": joinD,
	"C": joinC,
	"T": joinT,
}

func main() {
	ucdDir := filepath.Join("..", "..", "testdata", "ucd")

	joining := make([]uint8, maxRune+1)
	genCat := make([]string, maxRune+1)

	// 1. Parse UnicodeData.txt for General_Category (for Transparent T derivation)
	// and Presentation Forms-A (FB50..FDFF) & Forms-B (FE70..FEFF).
	var forms [256][4]rune // indexed by r - 0x0600: [iso, fin, ini, med]
	type lamAlefPair struct {
		alef rune
		iso  rune
		fin  rune
	}
	lamAlefMap := make(map[rune]*lamAlefPair)

	// Process Forms-B first or track source range so Forms-B takes precedence over Forms-A if both exist.
	type formEntry struct {
		formRune rune
		tag      string
		base     []rune
	}
	var collectedForms []formEntry

	fUni, err := os.Open(filepath.Join(ucdDir, "UnicodeData.txt"))
	if err != nil {
		panic(err)
	}
	defer fUni.Close()

	scanner := bufio.NewScanner(fUni)
	var rangeStart rune = -1
	for scanner.Scan() {
		line := scanner.Text()
		if line == "" {
			continue
		}
		fields := strings.Split(line, ";")
		if len(fields) < 6 {
			continue
		}
		cp, err := strconv.ParseInt(fields[0], 16, 32)
		if err != nil {
			continue
		}
		r := rune(cp)
		name := fields[1]
		cat := fields[2]

		if strings.HasSuffix(name, ", First>") {
			rangeStart = r
			continue
		}
		if strings.HasSuffix(name, ", Last>") && rangeStart >= 0 {
			for rr := rangeStart; rr <= r; rr++ {
				genCat[rr] = cat
			}
			rangeStart = -1
			continue
		}
		genCat[r] = cat

		// Presentation Forms-A (FB50..FDFF) and Forms-B (FE70..FEFF)
		if (r >= 0xFB50 && r <= 0xFDFF) || (r >= 0xFE70 && r <= 0xFEFF) {
			decomp := fields[5]
			if strings.HasPrefix(decomp, "<") {
				parts := strings.Fields(decomp)
				if len(parts) >= 2 {
					tag := parts[0]
					var bases []rune
					for _, p := range parts[1:] {
						b, err := strconv.ParseInt(p, 16, 32)
						if err == nil {
							bases = append(bases, rune(b))
						}
					}
					if len(bases) > 0 {
						collectedForms = append(collectedForms, formEntry{
							formRune: r,
							tag:      tag,
							base:     bases,
						})
					}
				}
			}
		}
	}
	if err := scanner.Err(); err != nil {
		panic(err)
	}

	// Derive Transparent (T) for Mn, Me, Cf (per UAX #9 / DerivedJoiningType)
	for r := rune(0); r <= maxRune; r++ {
		cat := genCat[r]
		if cat == "Mn" || cat == "Me" || cat == "Cf" {
			joining[r] = joinT
		}
	}
	// Specific format characters overrides per DerivedJoiningType:
	// U+200C ZWNJ -> U, U+200D ZWJ -> C, U+202F/U+2066..2069 etc.
	joining[0x200C] = joinU
	joining[0x200D] = joinC

	// 2. Parse ArabicShaping.txt (authoritative Joining_Type for Arabic/Syriac/etc.)
	fShape, err := os.Open(filepath.Join(ucdDir, "ArabicShaping.txt"))
	if err != nil {
		panic(err)
	}
	defer fShape.Close()

	sScanner := bufio.NewScanner(fShape)
	for sScanner.Scan() {
		line := strings.TrimSpace(sScanner.Text())
		if line == "" || strings.HasPrefix(line, "#") {
			continue
		}
		fields := strings.Split(line, ";")
		if len(fields) < 3 {
			continue
		}
		cp, err := strconv.ParseInt(strings.TrimSpace(fields[0]), 16, 32)
		if err != nil {
			continue
		}
		jtStr := strings.TrimSpace(fields[2])
		if jt, ok := joinTypeMap[jtStr]; ok {
			joining[cp] = jt
		}
	}
	if err := sScanner.Err(); err != nil {
		panic(err)
	}

	// Populate forms table: Forms-B first, then Forms-A
	tagIdx := func(tag string) int {
		switch tag {
		case "<isolated>":
			return 0
		case "<final>":
			return 1
		case "<initial>":
			return 2
		case "<medial>":
			return 3
		default:
			return -1
		}
	}

	for _, pass := range []bool{true, false} { // true = Forms-B, false = Forms-A
		for _, fe := range collectedForms {
			isFormsB := fe.formRune >= 0xFE70 && fe.formRune <= 0xFEFF
			if isFormsB != pass {
				continue
			}
			idx := tagIdx(fe.tag)
			if idx < 0 {
				continue
			}
			if len(fe.base) == 1 {
				b := fe.base[0]
				if b >= 0x0600 && b <= 0x06FF {
					if forms[b-0x0600][idx] == 0 {
						forms[b-0x0600][idx] = fe.formRune
					}
				}
			} else if len(fe.base) == 2 && fe.base[0] == 0x0644 {
				// Lam-Alef ligature
				alef := fe.base[1]
				pair, ok := lamAlefMap[alef]
				if !ok {
					pair = &lamAlefPair{alef: alef}
					lamAlefMap[alef] = pair
				}
				if idx == 0 && pair.iso == 0 {
					pair.iso = fe.formRune
				} else if idx == 1 && pair.fin == 0 {
					pair.fin = fe.formRune
				}
			}
		}
	}

	// Deduplicate 256-entry blocks for joining table
	var blocks [][256]uint8
	blockMap := make(map[[256]uint8]uint16)
	var blockIndex [numBlocks]uint16

	for b := 0; b < numBlocks; b++ {
		var blk [256]uint8
		copy(blk[:], joining[b*256:(b+1)*256])
		if id, ok := blockMap[blk]; ok {
			blockIndex[b] = id
		} else {
			id := uint16(len(blocks))
			blockMap[blk] = id
			blocks = append(blocks, blk)
			blockIndex[b] = id
		}
	}

	// Emit tables_generated.go
	var buf bytes.Buffer
	buf.WriteString("// Code generated by gen_shaping.go; DO NOT EDIT.\n\n")
	buf.WriteString("package shaper\n\n")
	buf.WriteString(`// JoiningType represents the Unicode Arabic Joining_Type property.
type JoiningType uint8

const (
	JoinU JoiningType = 0 // Non-joining
	JoinR JoiningType = 1 // Right-joining
	JoinL JoiningType = 2 // Left-joining
	JoinD JoiningType = 3 // Dual-joining
	JoinC JoiningType = 4 // Join-causing (Tatweel, ZWJ)
	JoinT JoiningType = 5 // Transparent (combining marks)
)

`)
	fmt.Fprintf(&buf, "var joiningBlocks = [%d][256]uint8{\n", len(blocks))
	for _, blk := range blocks {
		buf.WriteString("\t{")
		for i, v := range blk {
			if i > 0 {
				buf.WriteByte(',')
			}
			fmt.Fprintf(&buf, "%d", v)
		}
		buf.WriteString("},\n")
	}
	buf.WriteString("}\n\n")

	fmt.Fprintf(&buf, "var joiningIndex = [%d]uint16{\n", numBlocks)
	for i, idx := range blockIndex {
		if i%16 == 0 {
			buf.WriteByte('\t')
		}
		fmt.Fprintf(&buf, "%d,", idx)
		if i%16 == 15 {
			buf.WriteByte('\n')
		}
	}
	buf.WriteString("}\n\n")

	buf.WriteString(`// arabicForms maps (r - 0x0600) -> [Isolated, Final, Initial, Medial].
var arabicForms = [256][4]rune{
`)
	for i, f := range forms {
		if f != [4]rune{} {
			fmt.Fprintf(&buf, "\t0x%02X: {0x%04X, 0x%04X, 0x%04X, 0x%04X},\n", i, f[0], f[1], f[2], f[3])
		}
	}
	buf.WriteString("}\n\n")

	buf.WriteString(`// lamAlefLigatures maps second char (Alef variants) -> [Isolated, Final].
var lamAlefLigatures = [256][2]rune{
`)
	for _, alef := range []rune{0x0622, 0x0623, 0x0625, 0x0627} {
		if p, ok := lamAlefMap[alef]; ok {
			fmt.Fprintf(&buf, "\t0x%02X: {0x%04X, 0x%04X},\n", alef-0x0600, p.iso, p.fin)
		}
	}
	buf.WriteString("}\n")

	formatted, err := format.Source(buf.Bytes())
	if err != nil {
		panic(err)
	}
	if err := os.WriteFile("tables_generated.go", formatted, 0644); err != nil {
		panic(err)
	}
	fmt.Printf("Generated tables_generated.go (%d joining blocks)\n", len(blocks))
}
