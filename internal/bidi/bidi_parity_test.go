package bidi

import (
	"strings"
	"testing"
)

// TestBiDiPathParity verifies single-source-of-truth parity between TransformANSILine
// (live ConPTY stream path) and LayoutLines (Markdown/file path) at wide width (no wrap).
//
// Intentional path differences (documented):
//   - LayoutLines parses Markdown inline syntax (`code`, **bold**, [link](url)) and
//     wraps lines to availWidth; TransformANSILine does not parse Markdown syntax.
//   - TransformANSILine preserves ConPTY CSI <N>C cursor-forward advances as spaces
//     and leading/trailing non-SGR control sequences; LayoutLines strips non-SGR CSI.
func TestBiDiPathParity(t *testing.T) {
	const wide = 200

	cases := []struct {
		name           string
		input          string
		wantDir        string
		wantVerbatim   []string
		wantShapedRTL  []string
		forbidSubstr   []string
		expectPresForm bool
	}{
		{
			name:           "arabic_prose",
			input:          "مرحبا بالعالم في اختبار التطابق",
			wantDir:        "rtl",
			wantShapedRTL:  []string{"مرحبا", "بالعالم", "اختبار"},
			expectPresForm: true,
		},
		{
			name:           "persian_zwnj",
			input:          "من می‌خواهم برنامه‌نویسی را یاد بگیرم",
			wantDir:        "rtl",
			wantShapedRTL:  []string{"می\u200cخواهم", "برنامه\u200cنویسی"},
			forbidSubstr:   []string{"\u200c"},
			expectPresForm: true,
		},
		{
			name:           "urdu_letters",
			input:          "یہ ٹماٹر اور پکوڑے کی ترکیب ہے",
			wantDir:        "rtl",
			wantShapedRTL:  []string{"ٹماٹر", "پکوڑے"},
			expectPresForm: true,
		},
		{
			name:           "hebrew_no_arabic_shaping",
			input:          "שלום עולם בדיקת תאימות",
			wantDir:        "rtl",
			wantShapedRTL:  []string{"שלום", "עולם"},
			expectPresForm: false,
		},
		{
			name:           "windows_and_unc_paths",
			input:          `افتح الملف C:\Users\Mido\test.go أو \\server\share\docs`,
			wantDir:        "rtl",
			wantVerbatim:   []string{`C:\Users\Mido\test.go`, `\\server\share\docs`},
			wantShapedRTL:  []string{"افتح", "الملف"},
			expectPresForm: true,
		},
		{
			name:           "unix_path_and_url",
			input:          "راجع /usr/local/bin و https://example.com/api/v1?x=1",
			wantDir:        "rtl",
			wantVerbatim:   []string{"/usr/local/bin", "https://example.com/api/v1?x=1"},
			wantShapedRTL:  []string{"راجع"},
			expectPresForm: true,
		},
		{
			name:           "sql_longest_match",
			input:          "نفذ الاستعلام SELECT id, name FROM users WHERE id = 1",
			wantDir:        "rtl",
			wantVerbatim:   []string{"SELECT id, name FROM users WHERE id = 1"},
			wantShapedRTL:  []string{"نفذ", "الاستعلام"},
			expectPresForm: true,
		},
		{
			name:           "percent_tokens",
			input:          "نسبة التقدم 100% ومعدل الخطأ 0.5% اليوم",
			wantDir:        "rtl",
			wantVerbatim:   []string{"100%", "0.5%"},
			wantShapedRTL:  []string{"نسبة", "التقدم"},
			expectPresForm: true,
		},
		{
			name:           "iso_dates",
			input:          "تم التحديث في 2026-12-13 بنجاح",
			wantDir:        "rtl",
			wantVerbatim:   []string{"2026-12-13"},
			wantShapedRTL:  []string{"التحديث", "بنجاح"},
			expectPresForm: true,
		},
		{
			name:           "sgr_colors_preserved",
			input:          "النص \x1b[32mstatus\x1b[0m مكتمل",
			wantDir:        "rtl",
			wantVerbatim:   []string{"\x1b[32m", "status", "\x1b[0m"},
			wantShapedRTL:  []string{"النص", "مكتمل"},
			expectPresForm: true,
		},
		{
			name:           "osc8_hyperlink_preserved",
			input:          "اضغط \x1b]8;;https://example.com\x07link\x1b]8;;\x07 هنا",
			wantDir:        "rtl",
			wantVerbatim:   []string{"\x1b]8;;https://example.com\x07", "link"},
			wantShapedRTL:  []string{"اضغط", "هنا"},
			expectPresForm: true,
		},
		{
			name:           "osc52_clipboard_stripped",
			input:          "تحذير \x1b]52;c;SGVsbG8=\x07 نص آمن",
			wantDir:        "rtl",
			wantShapedRTL:  []string{"تحذير", "آمن"},
			forbidSubstr:   []string{"\x1b]52;", "SGVsbG8="},
			expectPresForm: true,
		},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			if gotDir := ClassifyDirection(tc.input); gotDir != tc.wantDir {
				t.Fatalf("ClassifyDirection(%q) = %q, want %q", tc.input, gotDir, tc.wantDir)
			}

			ansiOut := TransformANSILine(tc.input, wide)
			layoutLines := LayoutLines(tc.input, tc.wantDir, wide, Options{
				Width:      wide,
				Color:      true,
				RightAlign: true,
			})
			if len(layoutLines) != 1 {
				t.Fatalf("LayoutLines wrapped unexpectedly into %d lines at width=%d: %q", len(layoutLines), wide, layoutLines)
			}
			layoutOut := layoutLines[0]

			for label, out := range map[string]string{
				"TransformANSILine": ansiOut,
				"LayoutLines":       layoutOut,
			} {
				if tc.expectPresForm && !HasPresentationForms(out) {
					t.Errorf("%s did not produce Arabic Presentation Forms: %q", label, out)
				}
				if !tc.expectPresForm && HasPresentationForms(out) {
					t.Errorf("%s unexpectedly produced Arabic Presentation Forms: %q", label, out)
				}
				for _, v := range tc.wantVerbatim {
					if !strings.Contains(out, v) {
						t.Errorf("%s missing verbatim LTR token %q in %q", label, v, out)
					}
				}
				for _, w := range tc.wantShapedRTL {
					expected := ShapeArabicVisual(w)
					if !ContainsArabic(w) {
						expected = reverseHebrewVisual(w)
					}
					if !strings.Contains(out, expected) {
						t.Errorf("%s missing shaped RTL word %q (visual %q) in %q", label, w, expected, out)
					}
				}
				for _, bad := range tc.forbidSubstr {
					if strings.Contains(out, bad) {
						t.Errorf("%s leaked forbidden substring %q in %q", label, bad, out)
					}
				}
			}
		})
	}
}
