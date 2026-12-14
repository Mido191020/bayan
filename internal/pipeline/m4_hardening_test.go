package pipeline

import (
	"strings"
	"testing"
)

func TestParseStyledLine_AccumulatesSGR(t *testing.T) {
	styled, st, _ := ParseStyledLine("\x1b[1m\x1b[31mtext\x1b[0m")
	if len(styled) != 4 {
		t.Fatalf("len(styled) = %d, want 4", len(styled))
	}
	sgr := st.Get(styled[0].StyleID)
	if !strings.Contains(sgr, "1") || !strings.Contains(sgr, "31") {
		t.Fatalf("expected accumulated bold+red SGR, got %q", sgr)
	}
}

func TestStyleTable_ValidatesAndNormalizesSGR(t *testing.T) {
	st := NewStyleTable()
	if id := st.Intern("\x1b]52;c;YQ==\x07"); id != 0 {
		t.Fatalf("non-SGR sequence interned as id=%d, want 0", id)
	}
	id := st.Intern("31;1")
	if id == 0 || st.Get(id) != "\x1b[31;1m" {
		t.Fatalf("bare SGR not normalized: id=%d, got=%q", id, st.Get(id))
	}
}

func TestLinkTable_RejectsSemicolonInParams(t *testing.T) {
	lt := NewLinkTable()
	if id := lt.Intern("id=1;http://evil", "https://ok"); id != 0 {
		t.Fatalf("expected LinkTable.Intern to reject ';' in params, got id=%d", id)
	}
}

func TestLogicalRingBuffer_ZeroCapNoPanic(t *testing.T) {
	var rb LogicalRingBuffer
	rb.Push("hello")
	if got := rb.LastN(1); got != nil {
		t.Fatalf("expected nil from zero-cap LastN, got %v", got)
	}
}
