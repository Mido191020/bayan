package pipeline

import (
	"fmt"
	"strings"
)

// LinkEntry represents an interned OSC 8 hyperlink with a guaranteed shared id=.
type LinkEntry struct {
	Params string // e.g. "id=b1"
	URI    string
}

// LinkTable interns OSC 8 hyperlinks per line. ID 0 is always "no link".
type LinkTable struct {
	links []LinkEntry
	index map[string]uint16
	next  int
}

// NewLinkTable creates a LinkTable with ID 0 reserved for no link.
func NewLinkTable() *LinkTable {
	return &LinkTable{
		links: []LinkEntry{{}},
		index: map[string]uint16{"": 0},
	}
}

// Intern returns the LinkID for an OSC 8 (params, uri) pair.
// If uri == "", it returns 0 (close link).
// If params lacks "id=", it auto-assigns "id=bN" so split RTL/LTR fragments stay unified.
func (t *LinkTable) Intern(params, uri string) uint16 {
	if uri == "" {
		return 0
	}
	if !strings.Contains(params, "id=") {
		t.next++
		idParam := fmt.Sprintf("id=b%d", t.next)
		if params == "" {
			params = idParam
		} else {
			params = params + ":" + idParam
		}
	}
	key := params + "\x00" + uri
	if id, ok := t.index[key]; ok {
		return id
	}
	if len(t.links) >= 65535 {
		return 0
	}
	id := uint16(len(t.links))
	t.links = append(t.links, LinkEntry{Params: params, URI: uri})
	t.index[key] = id
	return id
}

// Get returns the LinkEntry for a LinkID.
func (t *LinkTable) Get(id uint16) LinkEntry {
	if int(id) >= len(t.links) {
		return LinkEntry{}
	}
	return t.links[id]
}

// EmitLinkDiff writes the minimal OSC 8 transition from prevID to nextID into b.
func (t *LinkTable) EmitLinkDiff(b *strings.Builder, prevID, nextID uint16) {
	if prevID == nextID {
		return
	}
	if nextID == 0 {
		b.WriteString("\x1b]8;;\x1b\\")
		return
	}
	entry := t.Get(nextID)
	b.WriteString("\x1b]8;")
	b.WriteString(entry.Params)
	b.WriteByte(';')
	b.WriteString(entry.URI)
	b.WriteString("\x1b\\")
}
