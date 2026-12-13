package bidi

import (
	"bytes"
	"strings"
	"testing"
)

func TestM2_EXP007_PersianUrduFormsAAndZWNJ(t *testing.T) {
	t.Run("persian_forms_a", func(t *testing.T) {
		got := ShapeArabicVisual("پژوهشگر")
		if strings.ContainsAny(got, "پژوهشگر") {
			t.Fatalf("expected Persian letters shaped to Forms-A/B, got %q", got)
		}
		if !strings.ContainsRune(got, 0xFB58) { // PEH initial
			t.Fatalf("expected PEH initial U+FB58 in %q", got)
		}
		if !strings.ContainsRune(got, 0xFB8B) { // JEH final (after PEH)
			t.Fatalf("expected JEH final U+FB8B in %q", got)
		}
	})

	t.Run("urdu_seven_forms_a", func(t *testing.T) {
		// ٹ ڈ ڑ ں ے ہ ھ
		cases := []struct {
			input string
			want  rune
		}{
			{"ٹ", 0xFB66}, // TTEH isolated
			{"ڈ", 0xFB88}, // DDAL isolated
			{"ڑ", 0xFB8C}, // RREH isolated
			{"ں", 0xFB9E}, // NOON GHUNNA isolated
			{"ے", 0xFBAE}, // YEH BARREE isolated
			{"ہ", 0xFBA6}, // HEH GOAL isolated
			{"ھ", 0xFBAA}, // HEH DOACHASHMEE isolated
		}
		for _, tc := range cases {
			got := ShapeArabicVisual(tc.input)
			if got != string(tc.want) {
				t.Fatalf("ShapeArabicVisual(%q) = %U, want %U", tc.input, []rune(got), tc.want)
			}
		}
		// Contextual joining check: ٹماٹر (TTEH initial + MEEM medial + ALEF final + TTEH isolated + REH isolated)
		word := ShapeArabicVisual("ٹماٹر")
		if !strings.ContainsRune(word, 0xFB68) { // TTEH initial
			t.Fatalf("expected TTEH initial U+FB68 in %q", word)
		}
	})

	t.Run("zwnj_breaks_join_and_stripped_in_compat_visual", func(t *testing.T) {
		// می‌خواهم: ی should be Final (U+FBFD), خ should be Initial (U+FEA7), ZWNJ stripped.
		got := ShapeArabicVisual("می\u200cخواهم")
		if strings.ContainsRune(got, '\u200c') {
			t.Fatalf("expected ZWNJ U+200C stripped in compat-visual output, got %q", got)
		}
		if !strings.ContainsRune(got, 0xFBFD) { // FARSI YEH final
			t.Fatalf("expected FARSI YEH final U+FBFD before ZWNJ, got %q", got)
		}
		if !strings.ContainsRune(got, 0xFEA7) { // KHAH initial
			t.Fatalf("expected KHAH initial U+FEA7 after ZWNJ, got %q", got)
		}
	})

	t.Run("zwnj_stays_inside_rtl_run_in_ansi_line", func(t *testing.T) {
		got := TransformANSILine("کتاب\u200cها و برنامه‌ها", 80)
		if strings.ContainsRune(got, '\u200c') {
			t.Fatalf("expected ZWNJ stripped in compat-visual ANSI line, got %q", got)
		}
		if !strings.ContainsRune(got, 0xFE8F) { // BEH isolated after ALEF+ZWNJ
			t.Fatalf("expected BEH isolated U+FE8F in کتاب‌ها, got %q", got)
		}
	})

	t.Run("zwj_forces_medial_and_stripped", func(t *testing.T) {
		got := ShapeArabicVisual("\u200dه\u200d")
		if got != string(rune(0xFEEC)) { // HEH medial
			t.Fatalf("expected ZWJ+HEH+ZWJ -> U+FEEC, got %U", []rune(got))
		}
	})

	t.Run("bayan_pipe_bayan_idempotence_persian_urdu", func(t *testing.T) {
		once := TransformANSILine("پژوهشگر چابک می‌خواهم", 80)
		twice := TransformANSILine(once, 80)
		if twice != once {
			t.Fatalf("double-pipe idempotence failed:\n once:  %q\ntwice: %q", once, twice)
		}
	})
}

func TestM2_EXP008_LamAlefWithTransparentHarakat(t *testing.T) {
	// ل + Fatha (U+064E) + ا -> U+FEFB + U+064E (in visual order: ligature followed by Fatha per L3)
	got := ShapeArabicVisual("ل\u064eا")
	want := string([]rune{0xFEFB, 0x064E})
	if got != want {
		t.Fatalf("ShapeArabicVisual(لَا) = %U, want %U", []rune(got), []rune(want))
	}
	if VisibleWidth(got) != 1 {
		t.Fatalf("expected Lam-Alef + Fatha visible width 1, got %d", VisibleWidth(got))
	}

	// Final Lam-Alef with Fatha: فَلَا -> ف initial + U+FEFC + U+064E
	got2 := ShapeArabicVisual("ف\u064eل\u064eا")
	if !strings.ContainsRune(got2, 0xFEFC) {
		t.Fatalf("expected final Lam-Alef U+FEFC in فَلَا, got %U", []rune(got2))
	}
}

func TestM2_HebrewPureBiDiZeroShaping(t *testing.T) {
	t.Run("hebrew_reorders_without_shaping", func(t *testing.T) {
		got := TransformANSILine("שלום עולם", 80)
		if !strings.Contains(got, "םלוע םולש") {
			t.Fatalf("expected pure RTL reversal for Hebrew, got %q", got)
		}
		if HasPresentationForms(got) {
			t.Fatalf("Hebrew must never trigger Arabic presentation forms, got %q", got)
		}
	})

	t.Run("hebrew_niqqud_follows_base_l3", func(t *testing.T) {
		// שָׁלוֹם -> ם + וֹ + ל + שָׁ
		got := TransformANSILine("ש\u05b8\u05c1לו\u05b9ם", 80)
		trimmed := strings.TrimSpace(got)
		if VisibleWidth(trimmed) != 4 {
			t.Fatalf("expected width 4 for שָׁלוֹם, got %d (%q)", VisibleWidth(trimmed), trimmed)
		}
		// Base 'ש' must precede its marks '\u05b8\u05c1' in visual order.
		idxShin := strings.IndexRune(trimmed, 'ש')
		idxKamatz := strings.IndexRune(trimmed, '\u05b8')
		if idxShin < 0 || idxKamatz < idxShin {
			t.Fatalf("expected Niqqud after base Shin per L3, got %q", trimmed)
		}
	})

	t.Run("hebrew_mixed_ltr_filename", func(t *testing.T) {
		got := TransformANSILine("הקובץ main.go נשמר", 80)
		if !strings.Contains(got, "main.go") {
			t.Fatalf("expected main.go preserved LTR inside Hebrew, got %q", got)
		}
	})
}

func TestM2_EXP009_LogicalWrapBeforeReorder(t *testing.T) {
	// Long Arabic sentence with Lam-Alef and width=30.
	// Logical first words ("هذا نص عربي") MUST appear on line 1, not the end of the sentence.
	input := "هذا نص عربي طويل لا يتوقف عند حد معين بل يستمر"
	got := TransformANSILine(input, 30)
	lines := strings.Split(got, "\n")
	if len(lines) < 2 {
		t.Fatalf("expected logical wrap into >=2 lines at width 30, got %d lines: %q", len(lines), got)
	}
	for i, l := range lines {
		if w := VisibleWidth(l); w > 30 {
			t.Fatalf("wrapped line %d exceeds width 30 (got %d): %q", i, w, l)
		}
	}
	if !strings.Contains(lines[0], ShapeArabicVisual("هذا")) {
		t.Fatalf("expected first logical word 'هذا' on line 1 (top-to-bottom wrap), got line 1=%q", lines[0])
	}

	// Also verify via StreamFilter at width 30.
	var buf bytes.Buffer
	sf := NewStreamFilter(30, &buf)
	_, _ = sf.Write([]byte(input + "\n"))
	sfLines := strings.Split(strings.TrimSuffix(buf.String(), "\n"), "\n")
	if len(sfLines) < 2 {
		t.Fatalf("expected StreamFilter to wrap long RTL line at width 30, got %q", buf.String())
	}
}

func TestM2_EXP011_RenderTerminalMarkdownPreservesANSI(t *testing.T) {
	md := "تم تحديث \x1b[32mconfig.yaml\x1b[0m وراجع \x1b]8;;https://go.dev\x07الوثائق\x1b]8;;\x07 بنجاح."
	out := RenderTerminalMarkdown(md, Options{Width: 80, Color: true, RightAlign: true})
	if !strings.Contains(out, "\x1b[32m") || !strings.Contains(out, "\x1b[0m") {
		t.Fatalf("expected raw ANSI SGR preserved in RenderTerminalMarkdown, got %q", out)
	}
	if !strings.Contains(out, "\x1b]8;;https://go.dev\x07") {
		t.Fatalf("expected raw OSC 8 preserved in RenderTerminalMarkdown, got %q", out)
	}
	if !strings.Contains(out, "config.yaml") {
		t.Fatalf("expected config.yaml intact, got %q", out)
	}
	if strings.Contains(out, "32m") && !strings.Contains(out, "\x1b[32m") {
		t.Fatalf("raw SGR was mangled into literal text: %q", out)
	}
}

func TestM2_E3_StructuredDeveloperOutput(t *testing.T) {
	t.Run("horizontal_box_border_verbatim", func(t *testing.T) {
		border := "┌──────────┬──────────┐"
		got := TransformStructuredLine(border, 80)
		if got != border {
			t.Fatalf("horizontal border must be verbatim: got %q, want %q", got, border)
		}
	})

	t.Run("box_table_lam_alef_deficit_padding_preserves_columns", func(t *testing.T) {
		header := "│ Key        │ Value        │"
		row := "│ الإعدادات  │ حالة لا      │"
		gotRow := TransformStructuredLine(row, 80)
		if VisibleWidth(gotRow) != VisibleWidth(header) {
			t.Fatalf("box table width drifted! header=%d, gotRow=%d (%q)", VisibleWidth(header), VisibleWidth(gotRow), gotRow)
		}
		if strings.Count(gotRow, "│") != 3 {
			t.Fatalf("expected 3 vertical borders preserved, got %q", gotRow)
		}
	})

	t.Run("markdown_table_pipe_isolation", func(t *testing.T) {
		row := "| بيان | `a | b` | 200 |"
		got := TransformStructuredLine(row, 80)
		if strings.Count(got, "|") < 4 {
			t.Fatalf("expected Markdown table pipes preserved, got %q", got)
		}
		if !strings.Contains(got, ShapeArabicVisual("بيان")) {
			t.Fatalf("expected Arabic cell shaped, got %q", got)
		}
	})

	t.Run("git_diff_gutter_pinning", func(t *testing.T) {
		cases := []struct {
			in         string
			wantPrefix string
		}{
			{"diff --git a/ملف.md b/ملف.md", "diff --git "},
			{"@@ -12,4 +12,5 @@", "@@ -12,4 +12,5 @@"},
			{"\x1b[32m+مرحبا بالعالم\x1b[0m", "\x1b[32m+"},
			{"\x1b[31m-سطر محذوف\x1b[0m", "\x1b[31m-"},
		}
		for _, tc := range cases {
			got := TransformStructuredLine(tc.in, 80)
			if !strings.HasPrefix(got, tc.wantPrefix) {
				t.Fatalf("git diff gutter jumped! in=%q got=%q wantPrefix=%q", tc.in, got, tc.wantPrefix)
			}
		}
	})

	t.Run("tree_prefix_pinning", func(t *testing.T) {
		line := "│   ├── ملف_الإعدادات.yaml"
		got := TransformStructuredLine(line, 80)
		if !strings.HasPrefix(got, "│   ├── ") {
			t.Fatalf("tree prefix reversed/corrupted! got %q", got)
		}
	})

	t.Run("progress_bar_lri_pdi_isolation_and_strip", func(t *testing.T) {
		line := "جارٍ التحميل [=====>    ] 45%"
		got := TransformStructuredLine(line, 80)
		if strings.ContainsAny(got, "\u2066\u2069") {
			t.Fatalf("LRI/PDI isolate markers leaked into terminal output: %q", got)
		}
		if !strings.Contains(got, "[=====>    ]") {
			t.Fatalf("progress bar was reversed or mirrored: %q", got)
		}
		if !strings.Contains(got, "45%") {
			t.Fatalf("progress percentage corrupted: %q", got)
		}
	})
}

func TestM2_UAX9_CoreConformance(t *testing.T) {
	t.Run("w2_raw_uax9_iso_date_vs_semantic_layer", func(t *testing.T) {
		// Contradiction #5: Core UAX #9 must reorder raw 2026-12-13 after AL to 13-12-2026;
		// semantic technical-token layer (TransformANSILine) preserves 2026-12-13 LTR.
		rawReordered := ReorderUAX9Paragraph("تاريخ 2026-12-13")
		if !strings.Contains(rawReordered, "13-12-2026") {
			t.Fatalf("core UAX #9 W2/W4/W6 must yield 13-12-2026, got %q", rawReordered)
		}
		semReordered := TransformANSILine("تاريخ 2026-12-13", 80)
		if !strings.Contains(semReordered, "2026-12-13") {
			t.Fatalf("semantic layer must preserve 2026-12-13 LTR, got %q", semReordered)
		}
	})

	t.Run("contradiction_6_angle_brackets_l4_mirror_not_n0_pair", func(t *testing.T) {
		// '<' and '>' are Bidi_Mirrored=Y (L4) at odd levels, NOT N0 paired brackets.
		got := ReorderUAX9Paragraph("مرحبا <عالم>")
		if !strings.Contains(got, ">") || !strings.Contains(got, "<") {
			t.Fatalf("expected mirrored angle brackets in RTL, got %q", got)
		}
		// Inside LTR Map<String, Int>, '<' and '>' are at even level -> NOT mirrored.
		gotLTR := TransformANSILine("النوع Map<String, Int> عام", 80)
		if !strings.Contains(gotLTR, "Map<String, Int>") {
			t.Fatalf("expected Map<String, Int> unmirrored LTR, got %q", gotLTR)
		}
	})

	t.Run("l1_trailing_spaces_reset_to_para_level", func(t *testing.T) {
		got := ReorderUAX9Paragraph("abc مرحبا   ")
		if !strings.HasSuffix(got, "   ") {
			t.Fatalf("UAX #9 L1 must keep trailing spaces at visual right of LTR paragraph, got %q", got)
		}
	})

	t.Run("bd16_63_bracket_overflow_safe", func(t *testing.T) {
		deep := strings.Repeat("(", 65) + "ا" + strings.Repeat(")", 65)
		got := ReorderUAX9Paragraph(deep)
		if len(got) == 0 {
			t.Fatalf("unexpected empty output on 65-deep brackets")
		}
	})

	t.Run("x1_x8_125_depth_isolate_overflow", func(t *testing.T) {
		deep := strings.Repeat("\u2067", 126) + "a" + "\u2069" + "ب" + "\u2069"
		got := ReorderUAX9Paragraph(deep)
		if !strings.ContainsRune(got, 'ب') || !strings.ContainsRune(got, 'a') {
			t.Fatalf("125-depth isolate overflow dropped runes: %q", got)
		}
	})
}

func TestM2_W3_AdversarialCorpusSubset(t *testing.T) {
	cases := []struct {
		id     string
		input  string
		width  int
		expect string
	}{
		{"T002_lam_alef_iso", "لا", 80, "\uFEFB"},
		{"T004_lam_alef_hamza_above", "لأ", 80, "\uFEF7"},
		{"T006_lam_alef_hamza_below", "لإ", 80, "\uFEF9"},
		{"T008_lam_alef_madda", "لآ وملآ", 80, "\uFEF5"},
		{"T021_persian", "پژوهشگر چابک", 80, "\uFB58"},
		{"T028_urdu_retroflex", "ٹماٹر ڈبہ سڑک", 80, "\uFB88"},
		{"T031_hebrew", "שלום עולם", 80, "םלוע םולש"},
		{"T041_win_path", `الملف C:\Users\dev\bayan\main.go جاهز`, 80, `C:\Users\dev\bayan\main.go`},
		{"T043_unix_path", "شغّل /usr/local/bin/bayan الآن", 80, "/usr/local/bin/bayan"},
		{"T044_url", "راجع https://ex.com/a?x=1&y=2 هنا", 80, "https://ex.com/a?x=1&y=2"},
		{"T045_cli_flag", "مرر --bidi-mode=auto للأمر", 80, "--bidi-mode=auto"},
		{"T047_semver", "الإصدار v0.3.1-rc.1 متاح", 80, "v0.3.1-rc.1"},
		{"T050_ipv4", "العنوان 192.168.1.10 أو 2001:db8::1", 80, "192.168.1.10"},
		{"T071_sgr_16", "\x1b[31mخطأ فادح\x1b[0m", 80, "\x1b[31m"},
		{"T073_truecolor", "\x1b[38;2;0;255;128mنجاح\x1b[0m", 80, "\x1b[38;2;0;255;128m"},
		{"T077_osc8_bel", "\x1b]8;;https://go.dev\x07موقع غو\x1b]8;;\x07", 80, "\x1b]8;;https://go.dev\x07"},
		{"T078_osc8_st", "\x1b]8;id=1;https://ex.com\x1b\\الرابط\x1b]8;;\x1b\\", 80, "\x1b]8;id=1;https://ex.com\x1b\\"},
		{"T085_md_table", "| بيان | ناجح | 200 |", 80, "200 |"},
	}

	for _, tc := range cases {
		t.Run(tc.id, func(t *testing.T) {
			got := TransformStructuredLine(tc.input, tc.width)
			if !strings.Contains(got, tc.expect) {
				t.Fatalf("%s: expected %q in output, got %q", tc.id, tc.expect, got)
			}
		})
	}
}
