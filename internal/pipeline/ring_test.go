package pipeline

import (
	"bytes"
	"strings"
	"testing"
	"unicode/utf8"
)

func TestLogicalRingBuffer_WrapAndEmptyOSC52(t *testing.T) {
	rb := NewLogicalRingBuffer(2)
	if got := rb.CopyLastOSC52(1); got != "" {
		t.Fatalf("empty CopyLastOSC52(1) = %q, want empty", got)
	}
	rb.Push("a")
	rb.Push("b")
	rb.Push("c")
	got := rb.LastN(2)
	if len(got) != 2 || got[0] != "b" || got[1] != "c" {
		t.Fatalf("LastN(2) = %v, want [b c]", got)
	}
	if osc := rb.CopyLastOSC52(0); osc != "" {
		t.Fatalf("CopyLastOSC52(0) = %q, want empty", osc)
	}
	if osc := rb.CopyLastOSC52(1); !strings.HasPrefix(osc, "\x1b]52;c;") {
		t.Fatalf("CopyLastOSC52(1) = %q, want OSC 52 prefix", osc)
	}
}

func TestApplyLineCeiling_UTF8Boundary(t *testing.T) {
	// Put a 3-byte UTF-8 rune straddling MaxLineBytes
	prefix := bytes.Repeat([]byte("a"), MaxLineBytes-1)
	input := append(prefix, []byte("ش")...) // 'ش' is 2 bytes: 0xD8 0xB4
	out := ApplyLineCeiling(input)
	if !utf8.Valid(out) {
		t.Fatalf("ApplyLineCeiling produced invalid UTF-8 at boundary")
	}
	if len(out) != MaxLineBytes-1 {
		t.Fatalf("len(out) = %d, want %d", len(out), MaxLineBytes-1)
	}
}

func TestLinkTable_InternDedupAndIDParam(t *testing.T) {
	lt := NewLinkTable()
	id1 := lt.Intern("", "https://example.com")
	id2 := lt.Intern("", "https://example.com")
	if id1 == 0 || id1 != id2 {
		t.Fatalf("Intern failed to deduplicate: id1=%d id2=%d", id1, id2)
	}
	// "valid=1" must not be mistaken for "id="
	id3 := lt.Intern("valid=1", "https://example.com")
	if !strings.Contains(lt.Get(id3).Params, "id=b") {
		t.Fatalf("expected auto-assigned id=bN for valid=1, got %q", lt.Get(id3).Params)
	}
}
