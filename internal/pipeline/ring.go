package pipeline

import (
	"encoding/base64"
	"strings"
	"sync"
)

// LogicalRingBuffer stores the most recent logical (unshaped, un-reordered) lines
// so Ctrl+Y / OSC 52 copies clean logical Arabic text instead of visual Forms-B.
type LogicalRingBuffer struct {
	mu    sync.Mutex
	lines []string
	cap   int
	head  int
	count int
}

// NewLogicalRingBuffer creates a bounded ring buffer with the given line capacity.
func NewLogicalRingBuffer(capacity int) *LogicalRingBuffer {
	if capacity <= 0 {
		capacity = 256
	}
	return &LogicalRingBuffer{
		lines: make([]string, capacity),
		cap:   capacity,
	}
}

// Push appends a logical line to the ring buffer.
func (r *LogicalRingBuffer) Push(line string) {
	if r == nil {
		return
	}
	r.mu.Lock()
	defer r.mu.Unlock()
	if r.cap <= 0 || len(r.lines) == 0 {
		return
	}
	r.lines[r.head] = line
	r.head = (r.head + 1) % r.cap
	if r.count < r.cap {
		r.count++
	}
}

// LastN returns up to n most recent logical lines in chronological order.
func (r *LogicalRingBuffer) LastN(n int) []string {
	if r == nil {
		return nil
	}
	r.mu.Lock()
	defer r.mu.Unlock()
	if n <= 0 || r.count == 0 || r.cap <= 0 || len(r.lines) == 0 {
		return nil
	}
	if n > r.count {
		n = r.count
	}
	out := make([]string, n)
	start := (r.head - n + r.cap) % r.cap
	for i := 0; i < n; i++ {
		out[i] = r.lines[(start+i)%r.cap]
	}
	return out
}

const maxOSC52RawBytes = 75000

// FormatOSC52 encodes text as an OSC 52 clipboard sequence (\x1b]52;c;<b64>\x07).
func FormatOSC52(text string) string {
	if len(text) > maxOSC52RawBytes {
		cut := maxOSC52RawBytes
		for cut > 0 && (text[cut]&0xC0) == 0x80 {
			cut--
		}
		text = text[:cut]
	}
	b64 := base64.StdEncoding.EncodeToString([]byte(text))
	return "\x1b]52;c;" + b64 + "\x07"
}

// CopyLastOSC52 returns an OSC 52 sequence containing the last n logical lines.
func (r *LogicalRingBuffer) CopyLastOSC52(n int) string {
	lines := r.LastN(n)
	if len(lines) == 0 {
		return ""
	}
	return FormatOSC52(strings.Join(lines, "\n"))
}
