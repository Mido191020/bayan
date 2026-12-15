package vtharness_test

import (
	"bytes"
	"encoding/json"
	"flag"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/Mido191020/bayan/internal/bidi"
	"github.com/charmbracelet/x/vt"
)

var updateGolden = flag.Bool("update", false, "update golden 2D cell-grid snapshots")

type CellSnap struct {
	Content string `json:"c"`
	Width   int    `json:"w"`
}

type GridSnapshot struct {
	Cols      int          `json:"cols"`
	Rows      int          `json:"rows"`
	CursorX   int          `json:"cursor_x"`
	CursorY   int          `json:"cursor_y"`
	AltScreen bool         `json:"alt_screen"`
	Lines     [][]CellSnap `json:"lines"`
}

func captureGrid(t *testing.T, cols, rows int, rawInput []byte) GridSnapshot {
	t.Helper()

	var filtered bytes.Buffer
	sf := bidi.NewStreamFilter(cols, &filtered)
	if _, err := sf.Write(rawInput); err != nil {
		t.Fatalf("StreamFilter.Write: %v", err)
	}
	if err := sf.FlushPartial(true); err != nil {
		t.Fatalf("StreamFilter.FlushPartial: %v", err)
	}

	emu := vt.NewSafeEmulator(cols, rows)
	defer emu.Close()
	if _, err := emu.Write(filtered.Bytes()); err != nil {
		t.Fatalf("vt.Write: %v", err)
	}

	pos := emu.CursorPosition()
	snap := GridSnapshot{
		Cols:      cols,
		Rows:      rows,
		CursorX:   pos.X,
		CursorY:   pos.Y,
		AltScreen: emu.IsAltScreen(),
		Lines:     make([][]CellSnap, rows),
	}

	for y := 0; y < rows; y++ {
		row := make([]CellSnap, cols)
		for x := 0; x < cols; x++ {
			if c := emu.CellAt(x, y); c != nil {
				row[x] = CellSnap{
					Content: c.Content,
					Width:   c.Width,
				}
			}
		}
		snap.Lines[y] = row
	}
	return snap
}

func rowText(row []CellSnap) string {
	var b strings.Builder
	for _, c := range row {
		if c.Content == "" {
			b.WriteByte(' ')
		} else {
			b.WriteString(c.Content)
		}
	}
	return b.String()
}

func TestMixedRTLSGRGoldenGrid(t *testing.T) {
	in := []byte("\x1b[32mشغّل\x1b[0m git status \x1b[33mالآن\x1b[0m\r\n")
	got := captureGrid(t, 40, 4, in)

	if got.AltScreen {
		t.Fatalf("expected main buffer, got alt-screen")
	}
	if got.CursorY != 1 || got.CursorX != 0 {
		t.Fatalf("cursor drift: got (%d,%d), want (0,1)", got.CursorX, got.CursorY)
	}
	line0 := rowText(got.Lines[0])
	if !strings.Contains(line0, "git status") {
		t.Fatalf("expected git status intact on row 0, got %q", line0)
	}

	gotJSON, err := json.MarshalIndent(got, "", "  ")
	if err != nil {
		t.Fatalf("marshal grid snapshot: %v", err)
	}
	goldenPath := filepath.Join("testdata", "snapshots", "mixed_rtl_sgr.json")
	if *updateGolden {
		if err := os.MkdirAll(filepath.Dir(goldenPath), 0o755); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(goldenPath, append(gotJSON, '\n'), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	wantJSON, err := os.ReadFile(goldenPath)
	if err != nil {
		t.Fatalf("read golden: %v", err)
	}
	if !bytes.Equal(bytes.TrimSpace(gotJSON), bytes.TrimSpace(wantJSON)) {
		t.Fatalf("2D cell-grid mismatch:\ngot:\n%s\nwant:\n%s", gotJSON, wantJSON)
	}
}

func TestAltScreenAndInlineRedrawGridInvariants(t *testing.T) {
	t.Run("alt_screen_1049h_sets_alt_buffer_and_preserves_cursor", func(t *testing.T) {
		in := []byte("\x1b[?1049h\x1b[2;5Hمرحبا")
		got := captureGrid(t, 30, 5, in)
		if !got.AltScreen {
			t.Fatalf("expected AltScreen=true under ?1049h")
		}
		// Row 1 (0-indexed), col 4..8 should hold raw logical "مرحبا" untouched
		if got.CursorY != 1 || got.CursorX != 9 {
			t.Fatalf("expected cursor at (9,1), got (%d,%d)", got.CursorX, got.CursorY)
		}
		wantLogical := []string{"م", "ر", "ح", "ب", "ا"}
		for i, ch := range wantLogical {
			if got.Lines[1][4+i].Content != ch {
				t.Fatalf("alt-screen row 1 col %d = %q, want logical %q", 4+i, got.Lines[1][4+i].Content, ch)
			}
		}
	})

	t.Run("alt_screen_1049h_handoff_and_1049l_recovery", func(t *testing.T) {
		in := []byte("قبل\r\n\x1b[?1049h\x1b[2;5Hمرحبا\x1b[?1049lبعد\r\n")
		got := captureGrid(t, 30, 5, in)
		if got.AltScreen {
			t.Fatalf("expected AltScreen=false after ?1049l handoff")
		}
		row0 := rowText(got.Lines[0])
		row1 := rowText(got.Lines[1])
		if !strings.Contains(row0, bidi.ShapeArabicVisual("قبل")) {
			t.Fatalf("expected shaped pre-alt-screen Arabic on row 0, got %q", row0)
		}
		if !strings.Contains(row1, bidi.ShapeArabicVisual("بعد")) {
			t.Fatalf("expected shaped post-alt-screen Arabic on row 1, got %q", row1)
		}
	})

	t.Run("inline_redraw_2026h_cuu_ed_never_erases_scrollback", func(t *testing.T) {
		in := []byte("committed header\r\n" +
			"\x1b[?2026hspinner line 1\r\nline 2\x1b[?2026l" +
			"\x1b[?2026h\r\x1b[1A\x1b[0Jلا\r\nupdated\x1b[?2026l\r\n" +
			"clean1\r\nclean2\r\nتم\r\n")
		got := captureGrid(t, 40, 8, in)
		if !strings.HasPrefix(rowText(got.Lines[0]), "committed header") {
			t.Fatalf("committed header row 0 was erased or corrupted: %q", rowText(got.Lines[0]))
		}
		// After ?2026h + CUU + ED, row 2 should contain "updated" and later prose "تم" should be shaped.
		if !strings.HasPrefix(rowText(got.Lines[2]), "updated") {
			t.Fatalf("expected row 2 to be updated in-place to 'updated', got %q", rowText(got.Lines[2]))
		}
		foundShaped := false
		for _, ln := range got.Lines {
			if strings.Contains(rowText(ln), bidi.ShapeArabicVisual("تم")) {
				foundShaped = true
				break
			}
		}
		if !foundShaped {
			t.Fatalf("expected ModeAppendProse recovery to shape 'تم' after inline redraw")
		}
	})

	t.Run("box_table_vertical_borders_aligned_in_grid", func(t *testing.T) {
		in := []byte("│ Key        │ Value        │\r\n│ الإعدادات  │ حالة لا      │\r\n")
		got := captureGrid(t, 40, 4, in)
		for rowIdx := 0; rowIdx < 2; rowIdx++ {
			for _, col := range []int{0, 13, 28} {
				if got.Lines[rowIdx][col].Content != "│" {
					t.Fatalf("row %d col %d expected '│', got %q (row=%q)", rowIdx, col, got.Lines[rowIdx][col].Content, rowText(got.Lines[rowIdx]))
				}
			}
		}
	})

	t.Run("sgr_colors_preserved_on_rtl_and_ltr_cells", func(t *testing.T) {
		in := []byte("\x1b[32mشغّل\x1b[0m git \x1b[33mالآن\x1b[0m\r\n")
		var filtered bytes.Buffer
		sf := bidi.NewStreamFilter(40, &filtered)
		if _, err := sf.Write(in); err != nil {
			t.Fatal(err)
		}
		if err := sf.FlushPartial(true); err != nil {
			t.Fatal(err)
		}
		emu := vt.NewSafeEmulator(40, 4)
		defer emu.Close()
		if _, err := emu.Write(filtered.Bytes()); err != nil {
			t.Fatal(err)
		}
		coloredCells := 0
		for x := 0; x < 40; x++ {
			if c := emu.CellAt(x, 0); c != nil && c.Style.Fg != nil {
				coloredCells++
			}
		}
		if coloredCells == 0 {
			t.Fatalf("expected SGR foreground colors preserved on emulator grid cells, got 0 colored cells")
		}
	})
}
