package bidi

import "testing"

func TestReorderBarriers(t *testing.T) {
	// Table row: │ مرحبا │ world │
	// With UseBarriers: true, the three │ characters must remain at their exact
	// logical indices (0, 8, 16) and "world" must stay "world" in its own column.
	input := []rune("│ مرحبا │ world │")
	order := ReorderIndices(input, Options{BaseDir: DirAuto, UseBarriers: true})
	if len(order) != len(input) {
		t.Fatalf("len mismatch: got %d, want %d", len(order), len(input))
	}

	got := make([]rune, len(order))
	for i, idx := range order {
		got[i] = input[idx]
	}

	// Verify barriers stayed in place
	for _, pos := range []int{0, 8, 16} {
		if got[pos] != '│' {
			t.Fatalf("barrier at %d moved: got %q", pos, string(got))
		}
	}
	// Verify second column " world " is untouched
	col2 := string(got[9:16])
	if col2 != " world " {
		t.Fatalf("column 2 corrupted: got %q, want %q", col2, " world ")
	}
}
