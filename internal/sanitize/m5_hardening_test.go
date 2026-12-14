package sanitize

import "testing"

func TestForClipboard_StripsCR_C1_ISO2022_AndTrimOrder(t *testing.T) {
	if got := ForClipboard("echo ok\r\nid\r", false); got != "echo ok\nid" {
		t.Fatalf("CR pastejacking not stripped: %q", got)
	}
	if got := ForClipboard("\x9b31mhi", false); got != "hi" {
		t.Fatalf("8-bit C1 CSI leaked payload: %q", got)
	}
	if got := ForClipboard("\x1b(Bhi", false); got != "hi" {
		t.Fatalf("3-byte ISO-2022 leaked 'B': %q", got)
	}
	if got := ForClipboard("abc   \u202E", true); got != "abc" {
		t.Fatalf("TrimRight ran before stripping RLO: %q", got)
	}
}

func TestSanitizeClipboard_PreservesArabicSemicolon(t *testing.T) {
	in := "مرحبا؛ كيف حالك؟"
	got := ForClipboard(in, false)
	if got != in {
		t.Fatalf("ForClipboard(%q) = %q, want %q", in, got, in)
	}
}
