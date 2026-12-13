package sanitize

import (
	"strings"
	"testing"
)

func TestForClipboardSanitization(t *testing.T) {
	t.Run("strips_ansi_csi_osc_dcs_esc", func(t *testing.T) {
		raw := "\x1b[32mمرحبا\x1b[0m \x1b]8;;https://go.dev\x07Go\x1b]8;;\x1b\\ \x1bPtmux;\x1btest\x1b\\!"
		got := ForClipboard(raw, false)
		want := "مرحبا Go !"
		if got != want {
			t.Fatalf("ForClipboard(%q) = %q, want %q", raw, got, want)
		}
	})

	t.Run("strips_synthetic_bidi_isolates_preserves_zwnj_zwj", func(t *testing.T) {
		raw := "\u2066foo\u2069 \u202a\u202bمی\u200cخواهم\u202c \u200dه\u200d"
		got := ForClipboard(raw, false)
		if strings.ContainsAny(got, "\u202a\u202b\u202c\u202d\u202e\u2066\u2067\u2068\u2069") {
			t.Fatalf("synthetic BiDi controls leaked: %q", got)
		}
		if !strings.ContainsRune(got, '\u200c') || !strings.ContainsRune(got, '\u200d') {
			t.Fatalf("ZWNJ/ZWJ must be preserved in logical clipboard: %q", got)
		}
	})

	t.Run("reverse_normalizes_presentation_forms_and_lam_alef", func(t *testing.T) {
		// ﻻ (U+FEFB), ﻷ (U+FEF7), ﻹ (U+FEF9), ﻵ (U+FEF5), ﷲ (U+FDF2), ﺎ (U+FE8E), ﺑ (U+FE91), ﭘ (U+FB58)
		raw := "\uFEFB \uFEF7 \uFEF9 \uFEF5 \uFDF2 \uFE91\uFE8E \uFB58"
		got := ForClipboard(raw, false)
		want := "لا لأ لإ لآ الله با پ"
		if got != want {
			t.Fatalf("Presentation Forms reverse-normalization failed:\n got:  %q\nwant: %q", got, want)
		}
		for _, r := range got {
			if (r >= 0xFB50 && r <= 0xFDFF) || (r >= 0xFE70 && r <= 0xFEFF) {
				t.Fatalf("leaked Presentation Form %U in %q", r, got)
			}
		}
	})

	t.Run("strips_right_pad_when_enabled", func(t *testing.T) {
		raw := "  code indent\nمرحبا   "
		got := ForClipboard(raw, true)
		want := "  code indent\nمرحبا"
		if got != want {
			t.Fatalf("ForClipboard stripRightPad = %q, want %q", got, want)
		}
	})
}

func FuzzLogicalClipboard(f *testing.F) {
	f.Add("\x1b[32m\uFEFB\uFEF7\uFDF2\x1b[0m\u2066abc\u2069")
	f.Add("\uFB56\uFB57\uFB58\uFB59\uFBFC\uFBFD\uFBFE\uFBFF")
	f.Add("می\u200cخواهم \x1b]8;;https://ex.com\x1b\\link\x1b]8;;\x1b\\")

	f.Fuzz(func(t *testing.T, s string) {
		got := ForClipboard(s, true)
		for _, r := range got {
			if (r >= 0xFB50 && r <= 0xFDFF) || (r >= 0xFE70 && r <= 0xFEFF) {
				t.Fatalf("FuzzLogicalClipboard leaked Presentation Form %U", r)
			}
			if (r >= 0x202A && r <= 0x202E) || (r >= 0x2066 && r <= 0x2069) {
				t.Fatalf("FuzzLogicalClipboard leaked BiDi control %U", r)
			}
		}
	})
}
