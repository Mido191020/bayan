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
		index: make(map[string]uint16),
	}
}

// Reset clears all interned links so a long-lived LinkTable never saturates.
func (t *LinkTable) Reset() {
	if t == nil {
		return
	}
	t.links = t.links[:1]
	clear(t.index)
	t.next = 0
}

// Intern returns the LinkID for an OSC 8 (params, uri) pair.
// If uri == "", it returns 0 (close link).
// If params lacks "id=", it auto-assigns "id=bN" so split RTL/LTR fragments stay unified.
func (t *LinkTable) Intern(params, uri string) uint16 {
	if t == nil || uri == "" || len(uri) > 4096 || strings.ContainsRune(params, ';') || hasControlByte(params) || hasControlByte(uri) {
		return 0
	}
	rawKey := params + "\x00" + uri
	if id, ok := t.index[rawKey]; ok {
		return id
	}
	if len(t.links) >= 65535 {
		return 0
	}
	storedParams := params
	if !hasOSC8IDParam(params) {
		t.next++
		idParam := fmt.Sprintf("id=b%d", t.next)
		if storedParams == "" {
			storedParams = idParam
		} else {
			storedParams = storedParams + ":" + idParam
		}
	}
	id := uint16(len(t.links))
	t.links = append(t.links, LinkEntry{Params: storedParams, URI: uri})
	t.index[rawKey] = id
	return id
}

func hasControlByte(s string) bool {
	for i := 0; i < len(s); i++ {
		b := s[i]
		if b < 0x20 || b == 0x7F || (b >= 0x80 && b <= 0x9F) {
			return true
		}
	}
	return false
}

func hasOSC8IDParam(params string) bool {
	if params == "" {
		return false
	}
	for _, part := range strings.Split(params, ":") {
		if strings.HasPrefix(part, "id=") {
			return true
		}
	}
	return false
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
