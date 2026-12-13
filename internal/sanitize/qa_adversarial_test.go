package sanitize

import "testing"

func TestQA_ZeroPresentationFormsLeakage(t *testing.T) {
	// Include Presentation Forms-A (FB50..FDFF), Forms-B (FE70..FEFF), Lam-Alef ligatures (FEF5..FEFC),
	// BiDi isolates/overrides, ANSI/OSC, and Persian ZWNJ/ZWJ.
	in := "\x1b[31m\u2067\uFE91\uFEFB\uFEF7\uFEF9\uFEF5\u200C\u200D\uFB56\u2069\x1b[0m"
	got := ForClipboard(in, false)

	for _, r := range got {
		if (r >= 0xFB50 && r <= 0xFDFF) || (r >= 0xFE70 && r <= 0xFEFF) {
			t.Fatalf("Presentation Form rune U+%04X leaked in ForClipboard: %q", r, got)
		}
		if r == 0x2066 || r == 0x2067 || r == 0x2068 || r == 0x2069 || r == 0x202D || r == 0x202E {
			t.Fatalf("BiDi control rune U+%04X leaked in ForClipboard: %q", r, got)
		}
	}
	if got != "بلا"+"\u0644\u0623"+"\u0644\u0625"+"\u0644\u0622"+"\u200C\u200D"+"پ" {
		t.Fatalf("unexpected ForClipboard result: %q (%x)", got, []rune(got))
	}
}
