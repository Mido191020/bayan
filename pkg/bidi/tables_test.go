package bidi

import "testing"

func TestTablesLookup(t *testing.T) {
	if got := ClassOf('A'); got != ClassL {
		t.Fatalf("ClassOf('A') = %d, want ClassL (%d)", got, ClassL)
	}
	if got := ClassOf('ب'); got != ClassAL {
		t.Fatalf("ClassOf('ب') = %d, want ClassAL (%d)", got, ClassAL)
	}
	if got := ClassOf('א'); got != ClassR {
		t.Fatalf("ClassOf('א') = %d, want ClassR (%d)", got, ClassR)
	}
	if k, p := BracketOf('('); k != BracketOpen || p != ')' {
		t.Fatalf("BracketOf('(') = (%d, %q), want (BracketOpen, ')')", k, p)
	}
	if m := MirrorOf('('); m != ')' {
		t.Fatalf("MirrorOf('(') = %q, want ')'", m)
	}
}
