package bidi

import (
	"html"
	"regexp"
	"strings"
	"testing"
)

var reStripTags = regexp.MustCompile(`<[^>]+>`)

func extractLogicalText(renderedHTML string) string {
	noTags := reStripTags.ReplaceAllString(renderedHTML, "")
	return html.UnescapeString(noTags)
}

func TestRequiredSixUserCasesAndLosslessText(t *testing.T) {
	cases := []struct {
		name              string
		input             string
		wantDir           string
		wantIsolatedToken string
	}{
		{
			name:    "1_pure_arabic",
			input:   "مرحبا يا ميدو، ده اختبار لعرض العربي داخل التيرمنال.",
			wantDir: "rtl",
		},
		{
			name:              "2_mixed_arabic_filename",
			input:             "تم تحديث الملف Daily_Progress_Log.md بنجاح.",
			wantDir:           "rtl",
			wantIsolatedToken: `<bdi dir="ltr" class="ltr-token">Daily_Progress_Log.md</bdi>`,
		},
		{
			name:    "3_arabic_with_git_command",
			input:   "نفّذ git status وبعدها راجع النتيجة.",
			wantDir: "rtl",
		},
		{
			name:              "4_numbers_dates_durations",
			input:             "التاريخ: 2026-11-25 — مدة الدراسة: 2.0 ساعة.",
			wantDir:           "rtl",
			wantIsolatedToken: `<bdi dir="ltr" class="ltr-token">2026-11-25</bdi>`,
		},
		{
			name:              "5_windows_path",
			input:             `المسار: C:\Users\Mido\Downloads\Hermes-Mind-OS`,
			wantDir:           "rtl",
			wantIsolatedToken: `<bdi dir="ltr" class="ltr-token">C:\Users\Mido\Downloads\Hermes-Mind-OS</bdi>`,
		},
		{
			name:              "6_sql_filter_count",
			input:             "استخدم FILTER (WHERE ...) مع COUNT(*) حسب المطلوب.",
			wantDir:           "rtl",
			wantIsolatedToken: `<bdi dir="ltr" class="ltr-token">FILTER (WHERE ...)</bdi>`,
		},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			if gotDir := ClassifyDirection(tc.input); gotDir != tc.wantDir {
				t.Fatalf("ClassifyDirection(%q) = %q, want %q", tc.input, gotDir, tc.wantDir)
			}

			rendered := RenderMarkdown(tc.input)
			if !strings.Contains(rendered, `<p dir="`+tc.wantDir+`"`) {
				t.Fatalf("expected dir=%q paragraph, got: %s", tc.wantDir, rendered)
			}

			if tc.wantIsolatedToken != "" && !strings.Contains(rendered, tc.wantIsolatedToken) {
				t.Fatalf("expected isolated token %q in rendered HTML:\n%s", tc.wantIsolatedToken, rendered)
			}

			if tc.name == "4_numbers_dates_durations" && !strings.Contains(rendered, `<bdi dir="ltr" class="ltr-token">2.0</bdi>`) {
				t.Fatalf("expected isolated decimal 2.0 in rendered HTML:\n%s", rendered)
			}
			if tc.name == "6_sql_filter_count" && !strings.Contains(rendered, `<bdi dir="ltr" class="ltr-token">COUNT(*)</bdi>`) {
				t.Fatalf("expected isolated COUNT(*) in rendered HTML:\n%s", rendered)
			}

			// Lossless Unicode invariant: extracted text must match logical input byte-for-byte.
			gotText := extractLogicalText(rendered)
			if gotText != tc.input {
				t.Fatalf("lossless text mismatch:\n got: %q\nwant: %q", gotText, tc.input)
			}

			// Ensure zero Arabic Presentation Forms (0xFE70-0xFEFF) or invisible BiDi marks.
			for _, r := range rendered {
				if r >= 0xFE70 && r <= 0xFEFF {
					t.Fatalf("found forbidden Arabic Presentation Form rune %U in output", r)
				}
				if r == 0x200E || r == 0x200F || (r >= 0x2066 && r <= 0x2069) {
					t.Fatalf("found forbidden invisible BiDi control rune %U in output", r)
				}
			}
		})
	}
}

func TestScreenshotEdgeCasesAndFirstStrongTrap(t *testing.T) {
	t.Run("first_strong_trap_inline_code", func(t *testing.T) {
		input := "`Daily_Progress_Log.md` تم تحديث الملف بنجاح"
		if got := ClassifyDirection(input); got != "rtl" {
			t.Fatalf("expected rtl for line starting with inline code, got %q", got)
		}
		rendered := RenderMarkdown(input)
		if !strings.Contains(rendered, `<p dir="rtl"`) || !strings.Contains(rendered, `<code dir="ltr" class="inline-code">Daily_Progress_Log.md</code>`) {
			t.Fatalf("unexpected rendering: %s", rendered)
		}
	})

	t.Run("screenshot_intro_parentheses", func(t *testing.T) {
		input := "تم تسجيل يومياتك ومتابعة تقدمك اليومي بالكامل في المكانين المعتمدين في نظامك (Hermes-Mind-OS و Obsidian LIFE):"
		rendered := RenderMarkdown(input)
		if !strings.Contains(rendered, `<p dir="rtl"`) {
			t.Fatalf("expected rtl paragraph, got: %s", rendered)
		}
		if extractLogicalText(rendered) != input {
			t.Fatalf("lossless invariant failed: %s", extractLogicalText(rendered))
		}
	})

	t.Run("mixed_numbered_list_item", func(t *testing.T) {
		input := "1. **Count the number of facilities** (`count.html`) — تجميع على مستوى الجدول بالكامل بدون `GROUP BY`."
		if got := ClassifyDirection(input); got != "rtl" {
			t.Fatalf("expected rtl for mixed numbered item, got %q", got)
		}
		rendered := RenderMarkdown(input)
		if !strings.Contains(rendered, `<ol dir="rtl"`) || !strings.Contains(rendered, `<li dir="rtl"`) {
			t.Fatalf("expected rtl list & item, got: %s", rendered)
		}
	})

	t.Run("fenced_sql_block_stays_ltr_and_verbatim", func(t *testing.T) {
		sql := "SELECT count(*)\nFROM cd.facilities\nWHERE facid = 1;"
		input := "```sql\n" + sql + "\n```"
		rendered := RenderMarkdown(input)
		if !strings.Contains(rendered, `<div class="code-card" dir="ltr">`) || !strings.Contains(rendered, `<pre dir="ltr"><code>`+sql+`</code></pre>`) {
			t.Fatalf("unexpected fenced code rendering: %s", rendered)
		}
		if strings.Contains(rendered, "<bdi") {
			t.Fatalf("code block must never have <bdi> tags inside: %s", rendered)
		}
	})

	t.Run("file_link_chip_normalization", func(t *testing.T) {
		input := "- **المسار:** [Daily_Progress_Log.md](file:///C:/Users/HUAWEI/Downloads/Hermes-Mind-OS/Daily_Progress_Log.md)"
		rendered := RenderMarkdown(input)
		wantAttr := `data-local-path="C:\Users\HUAWEI\Downloads\Hermes-Mind-OS\Daily_Progress_Log.md"`
		if !strings.Contains(rendered, `class="file-link-chip"`) || !strings.Contains(rendered, wantAttr) {
			t.Fatalf("expected normalized local path attribute %q in:\n%s", wantAttr, rendered)
		}
		if !strings.Contains(rendered, `<li dir="rtl"`) {
			t.Fatalf("expected rtl list item despite long file:/// href, got:\n%s", rendered)
		}
	})

	t.Run("windows_path_trailing_period_not_trapped", func(t *testing.T) {
		input := `المسار: C:\Users\Mido\Downloads\Hermes-Mind-OS.`
		rendered := RenderMarkdown(input)
		want := `<bdi dir="ltr" class="ltr-token">C:\Users\Mido\Downloads\Hermes-Mind-OS</bdi>.`
		if !strings.Contains(rendered, want) {
			t.Fatalf("expected trailing period outside <bdi>, got:\n%s", rendered)
		}
		if extractLogicalText(rendered) != input {
			t.Fatalf("lossless text failed: %q", extractLogicalText(rendered))
		}
	})
}

func TestIdempotenceAndXSSEscaping(t *testing.T) {
	t.Run("idempotence_no_double_reversal", func(t *testing.T) {
		input := "التاريخ: 2026-11-25 — نفّذ git status على C:\\dev\\bayan"
		first := RenderMarkdown(input)
		second := RenderMarkdown(input)
		if first != second {
			t.Fatalf("RenderMarkdown is not idempotent:\nfirst:  %s\nsecond: %s", first, second)
		}
		if extractLogicalText(first) != input {
			t.Fatalf("logical text changed across render")
		}
	})

	t.Run("xss_escape_and_unsafe_links", func(t *testing.T) {
		input := `مرحبا <img src=x onerror=alert(1)> و [اضغط](javascript:alert(1))`
		rendered := RenderMarkdown(input)
		if strings.Contains(rendered, "<img") || strings.Contains(rendered, `href="javascript:`) {
			t.Fatalf("XSS payload was not neutralized:\n%s", rendered)
		}
		if !strings.Contains(rendered, "&lt;img src=x onerror=") {
			t.Fatalf("expected escaped img tag in:\n%s", rendered)
		}
		if extractLogicalText(rendered) != input {
			t.Fatalf("expected logical text preserved safely, got: %q", extractLogicalText(rendered))
		}
	})
}
