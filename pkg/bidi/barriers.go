package bidi

// IsBarrier reports whether r is a vertical table/diff/pane divider
// that acts as a UAX #9 Reorder Barrier.
func IsBarrier(r rune) bool {
	switch r {
	case '│', '┃', '║', '┆', '┇', '┊', '┋', '╎', '╏':
		return true
	}
	return false
}

// reorderWithBarriers splits runes at barrier characters (│, ┃, ║) and
// runs UAX #9 reordering independently on each cell/segment so RTL content
// in one column never leaks into adjacent columns.
func reorderWithBarriers(runes []rune, opts Options) []int {
	n := len(runes)
	out := make([]int, 0, n)
	segOpts := opts
	segOpts.UseBarriers = false

	start := 0
	for i := 0; i <= n; i++ {
		if i == n || IsBarrier(runes[i]) {
			if i > start {
				segOrder := ReorderIndices(runes[start:i], segOpts)
				for _, idx := range segOrder {
					out = append(out, start+idx)
				}
			}
			if i < n {
				// Barrier rune stays at its exact visual position.
				out = append(out, i)
			}
			start = i + 1
		}
	}
	return out
}
