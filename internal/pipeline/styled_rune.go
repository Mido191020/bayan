package pipeline

import "strings"

// StyledRune represents a single rune with its terminal attributes preserved
// across logical shaping and UAX #9 visual reordering.
type StyledRune struct {
	Rune      rune   // Logical (pre-shape) -> visual (post-shape/reorder)
	StyleID   uint16 // Index into per-line SGR style table (0 = default/no style)
	LinkID    uint16 // Index into per-line OSC 8 link table (0 = no link)
	LogIndex  uint32 // Original logical rune offset
	CellWidth uint8  // 0=combining, 1=normal, 2+=wide
}

// StyleTable interns SGR attribute sequences per line so StyledRune only stores a uint16 ID.
// ID 0 is always the empty/reset style "".
type StyleTable struct {
	styles []string
	index  map[string]uint16
}

// NewStyleTable creates a StyleTable with ID 0 reserved for the default style.
func NewStyleTable() *StyleTable {
	return &StyleTable{
		styles: []string{""},
		index:  map[string]uint16{"": 0},
	}
}

// Intern returns the StyleID for an SGR sequence (e.g. "\x1b[31m" or "31;1").
// Rejects non-SGR sequences (returns 0) to prevent escape-sequence injection.
func (t *StyleTable) Intern(sgr string) uint16 {
	if t == nil || sgr == "" {
		return 0
	}
	if !strings.HasPrefix(sgr, "\x1b[") {
		if isValidSGRParams(sgr) {
			sgr = "\x1b[" + sgr + "m"
		} else {
			return 0
		}
	} else if !strings.HasSuffix(sgr, "m") || !isValidSGRParams(sgr[2:len(sgr)-1]) {
		return 0
	}
	if id, ok := t.index[sgr]; ok {
		return id
	}
	if len(t.styles) >= 65536 {
		return 0
	}
	id := uint16(len(t.styles))
	t.styles = append(t.styles, sgr)
	t.index[sgr] = id
	return id
}

func isValidSGRParams(params string) bool {
	for i := 0; i < len(params); i++ {
		c := params[i]
		if !((c >= '0' && c <= '9') || c == ';' || c == ':') {
			return false
		}
	}
	return true
}

// Get returns the SGR sequence for a StyleID.
func (t *StyleTable) Get(id uint16) string {
	if t == nil || int(id) >= len(t.styles) {
		return ""
	}
	return t.styles[id]
}

// EmitSGRDiff writes the minimal SGR transition from prevID to nextID into b.
// If prevID == nextID, nothing is written.
// If nextID == 0, it emits "\x1b[0m".
// Otherwise, if prevID != 0 it resets first ("\x1b[0m") then emits the next style.
func (t *StyleTable) EmitSGRDiff(b *strings.Builder, prevID, nextID uint16) {
	if b == nil || prevID == nextID {
		return
	}
	if nextID == 0 {
		b.WriteString("\x1b[0m")
		return
	}
	if prevID != 0 {
		b.WriteString("\x1b[0m")
	}
	b.WriteString(t.Get(nextID))
}
