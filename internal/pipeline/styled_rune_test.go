package pipeline

import (
	"strings"
	"testing"
)

func TestStyledRuneAndSGRDiff(t *testing.T) {
	st := NewStyleTable()
	if st.Intern("") != 0 {
		t.Fatalf("empty style must intern to 0")
	}
	red := st.Intern("\x1b[31m")
	boldGreen := st.Intern("\x1b[1;32m")
	if red == 0 || boldGreen == 0 || red == boldGreen {
		t.Fatalf("unexpected style IDs: red=%d boldGreen=%d", red, boldGreen)
	}
	if st.Intern("\x1b[31m") != red {
		t.Fatalf("interning same SGR must return same ID")
	}

	var b strings.Builder
	// Same ID -> no output
	st.EmitSGRDiff(&b, red, red)
	if b.Len() != 0 {
		t.Fatalf("expected empty diff for same ID, got %q", b.String())
	}
	// 0 -> red
	st.EmitSGRDiff(&b, 0, red)
	if b.String() != "\x1b[31m" {
		t.Fatalf("expected \\x1b[31m, got %q", b.String())
	}
	b.Reset()
	// red -> boldGreen
	st.EmitSGRDiff(&b, red, boldGreen)
	if b.String() != "\x1b[0m\x1b[1;32m" {
		t.Fatalf("expected reset+boldGreen, got %q", b.String())
	}
	b.Reset()
	// boldGreen -> 0
	st.EmitSGRDiff(&b, boldGreen, 0)
	if b.String() != "\x1b[0m" {
		t.Fatalf("expected \\x1b[0m, got %q", b.String())
	}
}
