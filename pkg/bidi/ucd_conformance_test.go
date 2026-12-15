package bidi

import (
	"bufio"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"testing"
)

var bidiClassNames = map[string]BidiClass{
	"L": ClassL, "R": ClassR, "AL": ClassAL, "EN": ClassEN, "ES": ClassES,
	"ET": ClassET, "AN": ClassAN, "CS": ClassCS, "NSM": ClassNSM, "BN": ClassBN,
	"B": ClassB, "S": ClassS, "WS": ClassWS, "ON": ClassON,
	"LRE": ClassLRE, "LRO": ClassLRO, "RLE": ClassRLE, "RLO": ClassRLO, "PDF": ClassPDF,
	"LRI": ClassLRI, "RLI": ClassRLI, "FSI": ClassFSI, "PDI": ClassPDI,
}

func TestUCD_BidiCharacterTest(t *testing.T) {
	path := filepath.Join("..", "..", "testdata", "ucd", "BidiCharacterTest.txt")
	f, err := os.Open(path)
	if err != nil {
		t.Fatalf("open BidiCharacterTest.txt: %v", err)
	}
	defer f.Close()

	scanner := bufio.NewScanner(f)
	scanner.Buffer(make([]byte, 64*1024), 1024*1024)
	total := 0
	for scanner.Scan() {
		line := strings.TrimSpace(scanner.Text())
		if line == "" || strings.HasPrefix(line, "#") {
			continue
		}
		fields := strings.Split(line, ";")
		if len(fields) < 5 {
			continue
		}
		total++

		hexRunes := strings.Fields(fields[0])
		runes := make([]rune, len(hexRunes))
		for i, h := range hexRunes {
			v, err := strconv.ParseUint(h, 16, 32)
			if err != nil {
				t.Fatalf("bad hex %q: %v", h, err)
			}
			runes[i] = rune(v)
		}

		dirVal, err := strconv.Atoi(strings.TrimSpace(fields[1]))
		if err != nil {
			t.Fatalf("bad dir %q: %v", fields[1], err)
		}
		var baseDir Direction
		switch dirVal {
		case 0:
			baseDir = DirLTR
		case 1:
			baseDir = DirRTL
		default:
			baseDir = DirAuto
		}

		wantPara, err := strconv.Atoi(strings.TrimSpace(fields[2]))
		if err != nil {
			t.Fatalf("bad paraLevel %q: %v", fields[2], err)
		}

		levels, para := ResolveLevels(runes, baseDir)
		if int(para) != wantPara {
			t.Fatalf("line %d: paraLevel got %d, want %d (runes=%v)", total, para, wantPara, hexRunes)
		}

		wantLevels := strings.Fields(fields[3])
		if len(wantLevels) != len(levels) {
			t.Fatalf("line %d: levels len %d != %d", total, len(levels), len(wantLevels))
		}
		for i, wl := range wantLevels {
			if wl == "x" {
				continue
			}
			w, err := strconv.Atoi(wl)
			if err != nil {
				t.Fatalf("bad level %q: %v", wl, err)
			}
			if int(levels[i]) != w {
				t.Fatalf("line %d pos %d: level got %d, want %d (runes=%v)", total, i, levels[i], w, hexRunes)
			}
		}

		// Validate Rule L2 visual reorder against fields[4] (excluding X9-removed "x" indices).
		wantOrder := strings.Fields(fields[4])
		var keptIdx []int
		var keptLevels []uint8
		for i, wl := range wantLevels {
			if wl != "x" {
				keptIdx = append(keptIdx, i)
				keptLevels = append(keptLevels, levels[i])
			}
		}
		reordered := reorderL2(keptLevels)
		gotOrder := make([]int, len(reordered))
		for i, k := range reordered {
			gotOrder[i] = keptIdx[k]
		}
		if len(gotOrder) != len(wantOrder) {
			t.Fatalf("line %d: reorder len %d != %d (got=%v want=%v)", total, len(gotOrder), len(wantOrder), gotOrder, wantOrder)
		}
		for i, wo := range wantOrder {
			wIdx, err := strconv.Atoi(wo)
			if err != nil {
				t.Fatalf("bad reorder index %q: %v", wo, err)
			}
			if gotOrder[i] != wIdx {
				t.Fatalf("line %d reorder pos %d: got %d, want %d (got=%v want=%v)", total, i, gotOrder[i], wIdx, gotOrder, wantOrder)
			}
		}
	}
	if err := scanner.Err(); err != nil {
		t.Fatalf("scan BidiCharacterTest.txt: %v", err)
	}
	if total == 0 {
		t.Fatal("BidiCharacterTest.txt had 0 test cases")
	}
}

func TestUCD_BidiTest(t *testing.T) {
	path := filepath.Join("..", "..", "testdata", "ucd", "BidiTest.txt")
	f, err := os.Open(path)
	if err != nil {
		t.Fatalf("open BidiTest.txt: %v", err)
	}
	defer f.Close()

	scanner := bufio.NewScanner(f)
	scanner.Buffer(make([]byte, 64*1024), 1024*1024)
	var wantLevels []string
	var wantReorder []string
	total := 0

	for scanner.Scan() {
		line := strings.TrimSpace(scanner.Text())
		if line == "" || strings.HasPrefix(line, "#") {
			continue
		}
		if strings.HasPrefix(line, "@Levels:") {
			wantLevels = strings.Fields(strings.TrimPrefix(line, "@Levels:"))
			continue
		}
		if strings.HasPrefix(line, "@Reorder:") {
			wantReorder = strings.Fields(strings.TrimPrefix(line, "@Reorder:"))
			continue
		}
		parts := strings.Split(line, ";")
		if len(parts) != 2 {
			continue
		}
		classNames := strings.Fields(parts[0])
		classes := make([]BidiClass, len(classNames))
		for i, name := range classNames {
			c, ok := bidiClassNames[name]
			if !ok {
				t.Fatalf("unknown BidiClass %q", name)
			}
			classes[i] = c
		}
		bitset, err := strconv.Atoi(strings.TrimSpace(parts[1]))
		if err != nil {
			t.Fatalf("bad bitset %q: %v", parts[1], err)
		}

		dirs := []struct {
			bit int
			dir Direction
		}{
			{1, DirAuto},
			{2, DirLTR},
			{4, DirRTL},
		}
		for _, d := range dirs {
			if bitset&d.bit == 0 {
				continue
			}
			total++
			levels, _ := ResolveLevelsFromClasses(classes, d.dir)
			if len(levels) != len(wantLevels) {
				t.Fatalf("case %d: levels len %d != %d", total, len(levels), len(wantLevels))
			}
			for i, wl := range wantLevels {
				if wl == "x" {
					continue
				}
				w, err := strconv.Atoi(wl)
				if err != nil {
					t.Fatalf("bad level %q: %v", wl, err)
				}
				if int(levels[i]) != w {
					t.Fatalf("case %d (dir=%d, classes=%v) pos %d: level got %d, want %d", total, d.dir, classNames, i, levels[i], w)
				}
			}
			if len(wantReorder) > 0 {
				var keptIdx []int
				var keptLevels []uint8
				for i, wl := range wantLevels {
					if wl != "x" {
						keptIdx = append(keptIdx, i)
						keptLevels = append(keptLevels, levels[i])
					}
				}
				reordered := reorderL2(keptLevels)
				gotOrder := make([]int, len(reordered))
				for i, k := range reordered {
					gotOrder[i] = keptIdx[k]
				}
				if len(gotOrder) != len(wantReorder) {
					t.Fatalf("case %d: reorder len %d != %d (got=%v want=%v)", total, len(gotOrder), len(wantReorder), gotOrder, wantReorder)
				}
				for i, wo := range wantReorder {
					wIdx, err := strconv.Atoi(wo)
					if err != nil {
						t.Fatalf("bad reorder index %q: %v", wo, err)
					}
					if gotOrder[i] != wIdx {
						t.Fatalf("case %d reorder pos %d: got %d, want %d", total, i, gotOrder[i], wIdx)
					}
				}
			}
		}
	}
	if err := scanner.Err(); err != nil {
		t.Fatalf("scan BidiTest.txt: %v", err)
	}
	if total == 0 {
		t.Fatal("BidiTest.txt had 0 test cases")
	}
}
