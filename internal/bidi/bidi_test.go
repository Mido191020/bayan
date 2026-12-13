package bidi

import (
	"strings"
	"testing"
)

func TestShapeArabicVisualHexProof(t *testing.T) {
	cases := []struct {
		name  string
		input string
		want  string
	}{
		{
			name:  "tam",
			input: "تم",
			want:  "\uFEE2\uFE97",
		},
		{
			name:  "al_yawmi_fixes_lam_alef_backslash_bug",
			input: "اليومي",
			want:  "\uFEF2\uFEE3\uFEEE\uFEF4\uFEDF\uFE8D",
		},
		{
			name:  "kalam_letter_before_lam_alef_joins_initial",
			input: "كلام",
			want:  "\uFEE1\uFEFC\uFEDB",
		},
		{
			name:  "mulahaza_merged_lam_alef_medial_and_teh_marbuta",
			input: "ملاحظة",
			want:  "\uFE94\uFEC8\uFEA3\uFEFC\uFEE3",
		},
		{
			name:  "alef_maksura_no_uyghur_forms",
			input: "على",
			want:  "\uFEF0\uFEE0\uFECB",
		},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			got := ShapeArabicVisual(tc.input)
			if got != tc.want {
				t.Fatalf("ShapeArabicVisual(%q):\n got: % X (%q)\nwant: % X (%q)", tc.input, []rune(got), got, []rune(tc.want), tc.want)
			}
		})
	}

	t.Run("shadda_preserved_zero_width", func(t *testing.T) {
		got := ShapeArabicVisual("نفّذ")
		if VisibleWidth(got) != 3 {
			t.Fatalf("expected VisibleWidth=3 for نفّذ, got %d (%q)", VisibleWidth(got), got)
		}
		if !strings.ContainsRune(got, 0x0651) {
			t.Fatalf("expected shadda 0x0651 to be preserved in %q", got)
		}
	})
}

func TestRequiredSixUserCasesTerminal(t *testing.T) {
	opts := Options{
		Width:      90,
		Color:      false,
		RightAlign: true,
	}

	cases := []struct {
		name           string
		input          string
		mustContainLTR []string
		mustContainRTL []string
	}{
		{
			name:           "1_pure_arabic",
			input:          "مرحبا يا ميدو، ده اختبار لعرض العربي داخل التيرمنال.",
			mustContainRTL: []string{"مرحبا", "ميدو", "التيرمنال"},
		},
		{
			name:           "2_mixed_arabic_filename",
			input:          "تم تحديث الملف Daily_Progress_Log.md بنجاح.",
			mustContainLTR: []string{"Daily_Progress_Log.md"},
			mustContainRTL: []string{"تم", "تحديث", "الملف", "بنجاح"},
		},
		{
			name:           "3_arabic_with_git_command",
			input:          "نفّذ git status وبعدها راجع النتيجة.",
			mustContainLTR: []string{"git status"},
			mustContainRTL: []string{"نفّذ", "وبعدها", "راجع", "النتيجة"},
		},
		{
			name:           "4_numbers_dates_durations",
			input:          "التاريخ: 2026-11-25 — مدة الدراسة: 2.0 ساعة.",
			mustContainLTR: []string{"2026-11-25", "2.0"},
			mustContainRTL: []string{"التاريخ", "مدة", "الدراسة", "ساعة"},
		},
		{
			name:           "5_windows_path",
			input:          `المسار: C:\Users\dev\Projects\my-project-os`,
			mustContainLTR: []string{`C:\Users\dev\Projects\my-project-os`},
			mustContainRTL: []string{"المسار"},
		},
		{
			name:           "6_sql_filter_count",
			input:          "استخدم FILTER (WHERE ...) مع COUNT(*) حسب المطلوب.",
			mustContainLTR: []string{"FILTER (WHERE ...)", "COUNT(*)"},
			mustContainRTL: []string{"استخدم", "مع", "حسب", "المطلوب"},
		},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			out := RenderTerminalMarkdown(tc.input, opts)
			for _, tok := range tc.mustContainLTR {
				if !strings.Contains(out, tok) {
					t.Fatalf("expected verbatim LTR substring %q in:\n%s", tok, out)
				}
			}
			for _, word := range tc.mustContainRTL {
				shaped := ShapeArabicVisual(word)
				if !strings.Contains(out, shaped) {
					t.Fatalf("expected shaped RTL word %q (%q) in:\n%s", word, shaped, out)
				}
			}
			if VisibleWidth(out) != opts.Width {
				t.Fatalf("expected right-aligned line width %d, got %d", opts.Width, VisibleWidth(out))
			}
		})
	}
}

func TestWrappingBracketsFencedCodeAndDoubleReversalGuard(t *testing.T) {
	opts := Options{
		Width:      56,
		Color:      false,
		RightAlign: true,
	}

	t.Run("parentheses_not_flipped_inside_rtl", func(t *testing.T) {
		out := RenderTerminalMarkdown("تركيز في قواعد البيانات (PostgreSQL) اليوم.", opts)
		if !strings.Contains(out, "(PostgreSQL)") {
			t.Fatalf("expected intact (PostgreSQL) in:\n%s", out)
		}
	})

	t.Run("multiline_rtl_wraps_top_to_bottom", func(t *testing.T) {
		long := "أولا هذه البداية الواضحة للجملة العربية الطويلة جدا وثانيا هذه النهاية الأخيرة بعد الالتفاف"
		out := RenderTerminalMarkdown(long, opts)
		lines := strings.Split(out, "\n")
		if len(lines) < 2 {
			t.Fatalf("expected multi-line wrap at width %d, got %d lines:\n%s", opts.Width, len(lines), out)
		}
		if !strings.Contains(lines[0], ShapeArabicVisual("أولا")) {
			t.Fatalf("expected start word أولا on first line (top), got:\n%s", out)
		}
		if !strings.Contains(lines[len(lines)-1], ShapeArabicVisual("الالتفاف")) {
			t.Fatalf("expected final word الالتفاف on last line (bottom), got:\n%s", out)
		}
		for idx, ln := range lines {
			if w := VisibleWidth(ln); w > opts.Width {
				t.Fatalf("line %d exceeds max width %d (got %d): %q", idx, opts.Width, w, ln)
			}
		}
	})

	t.Run("fenced_sql_stays_ltr_and_verbatim", func(t *testing.T) {
		md := "شرح:\n```sql\nSELECT COUNT(*) FROM cd.facilities;\n```"
		out := RenderTerminalMarkdown(md, opts)
		if !strings.Contains(out, "│ SELECT COUNT(*) FROM cd.facilities;") {
			t.Fatalf("fenced SQL block corrupted:\n%s", out)
		}
	})

	t.Run("double_reversal_guard_bayan_pipe_bayan", func(t *testing.T) {
		input := "تم تحديث الملف Daily_Progress_Log.md بنجاح."
		pass1 := RenderTerminalMarkdown(input, opts)
		pass2 := RenderTerminalMarkdown(pass1, opts)
		if pass2 != pass1 {
			t.Fatalf("double-render altered already-shaped terminal output:\npass1:\n%s\npass2:\n%s", pass1, pass2)
		}
	})

	t.Run("disable_bidi_raw_mode", func(t *testing.T) {
		rawOpts := Options{Width: 90, DisableBiDi: true}
		input := "تم تحديث الملف Daily_Progress_Log.md بنجاح."
		out := RenderTerminalMarkdown(input, rawOpts)
		if out != input {
			t.Fatalf("DisableBiDi=true modified raw logical string:\n got: %q\nwant: %q", out, input)
		}
		if HasPresentationForms(out) {
			t.Fatalf("DisableBiDi=true must not introduce presentation forms")
		}
	})

	t.Run("first_strong_trap_inline_code_bullet", func(t *testing.T) {
		input := "- `Daily_Progress_Log.md` تم تحديث الملف بنجاح"
		out := RenderTerminalMarkdown(input, opts)
		if !strings.HasSuffix(out, "•") {
			t.Fatalf("expected RTL bullet marker '•' at far right margin, got:\n%q", out)
		}
	})
}

func TestVisibleWidthWithCSIAndOSC8(t *testing.T) {
	cases := []struct {
		name  string
		input string
		want  int
	}{
		{"plain_ascii", "hello", 5},
		{"csi_color", "\x1b[38;5;75mhello\x1b[0m", 5},
		{"osc8_bel_with_trailing_text", "\x1b]8;;https://example.com\x07link\x1b]8;;\x07 world", 10},
		{"osc8_st_with_trailing_text", "\x1b]8;;https://example.com\x1b\\link\x1b]8;;\x1b\\ ok", 7},
		{"osc8_arabic_with_harakat", "\x1b]8;;https://example.com\x07" + ShapeArabicVisual("نفّذ") + "\x1b]8;;\x07!", 4},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			if got := VisibleWidth(tc.input); got != tc.want {
				t.Fatalf("VisibleWidth(%q) = %d, want %d", tc.input, got, tc.want)
			}
		})
	}
}

func TestShapeArabicVisualEdgeCases(t *testing.T) {
	t.Run("harakat_between_lam_and_alef", func(t *testing.T) {
		// Fatha (0x064E) between Lam (0x0644) and Alef (0x0627) must still form Lam-Alef ligature.
		got := ShapeArabicVisual("لَا")
		runes := []rune(got)
		if len(runes) != 2 || runes[0] != 0xFEFB || runes[1] != 0x064E {
			t.Fatalf("ShapeArabicVisual(\"لَا\") = %U, want [U+FEFB U+064E]", runes)
		}
	})

	t.Run("leading_combining_mark_safe", func(t *testing.T) {
		// Leading harakat without a base letter must not panic.
		got := ShapeArabicVisual("\u064Eتم")
		if got == "" {
			t.Fatalf("expected non-empty shaped output")
		}
	})

	t.Run("persian_letters_shaped", func(t *testing.T) {
		got := ShapeArabicVisual("پچگ")
		if !HasPresentationForms(got) {
			t.Fatalf("expected Persian letters to shape into presentation forms, got %q", got)
		}
	})
}
