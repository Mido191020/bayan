package bidi

import (
	"bytes"
	"strings"
	"testing"
	"time"
	"unicode/utf8"
)

// --- 1. Unicode & Shaping Torture ---

func TestQA_LamAlefWithTransparentDiacritic(t *testing.T) {
	// ل + Fatha (U+064E) + ا must still ligate to Lam-Alef (FEFB/FEFC) with diacritic preserved.
	cases := []string{
		"لَابُدّ",
		"فَلَا",
		"لِإِخْوَتِنَا",
		"لَأَمْرٍ",
		"لَآخِرَة",
	}
	for _, in := range cases {
		out := TransformANSILine(in, 0)
		if !utf8.ValidString(out) {
			t.Fatalf("invalid UTF-8 for %q: %q", in, out)
		}
		hasLamAlef := false
		for _, r := range out {
			if r >= 0xFEF5 && r <= 0xFEFC {
				hasLamAlef = true
				break
			}
		}
		if !hasLamAlef {
			t.Fatalf("expected Lam-Alef ligature (U+FEF5..FEFC) for %q, got %q (%x)", in, out, []rune(out))
		}
	}
}

func TestQA_PersianZWNJAndUrduFormsA(t *testing.T) {
	persian := "می‌خواهم کتاب‌ها را ببینم: پ چ ژ گ ک ی"
	out := TransformANSILine(persian, 0)
	if strings.ContainsRune(out, '\u200C') {
		t.Fatalf("ZWNJ leaked into compat-visual output: %q", out)
	}
	if !utf8.ValidString(out) {
		t.Fatalf("invalid UTF-8: %q", out)
	}

	urdu := "پاکستان کے شہر: ٹ ڈ ڑ ں ے ہ ھ"
	outUrdu := TransformANSILine(urdu, 0)
	if !utf8.ValidString(outUrdu) || strings.TrimSpace(outUrdu) == "" {
		t.Fatalf("Urdu Forms-A failed: %q", outUrdu)
	}
}

func TestQA_HebrewAndBracketStress(t *testing.T) {
	hebrew := "שלום (123) עולם"
	outH := TransformANSILine(hebrew, 0)
	if !utf8.ValidString(outH) || !strings.Contains(outH, "123") {
		t.Fatalf("Hebrew + numbers corrupted: %q", outH)
	}

	// 64-deep nested brackets (exceeds UAX #9 BPA 63-entry stack limit) must not panic or OOM.
	deep := strings.Repeat("(", 64) + "مرحبا" + strings.Repeat(")", 64)
	outDeep := TransformANSILine(deep, 0)
	if !utf8.ValidString(outDeep) {
		t.Fatalf("64-deep brackets invalid UTF-8: %q", outDeep)
	}

	// Crossed brackets
	crossed := "(نص [مكسور) قوس]"
	outCrossed := TransformANSILine(crossed, 0)
	if !utf8.ValidString(outCrossed) {
		t.Fatalf("crossed brackets invalid UTF-8: %q", outCrossed)
	}

	// Angle brackets L4 mirror
	angles := "مرحبا <123> عالم"
	outAngles := TransformANSILine(angles, 0)
	if !utf8.ValidString(outAngles) {
		t.Fatalf("angle brackets invalid UTF-8: %q", outAngles)
	}
}

func TestQA_TechnicalTokensAndIdempotence(t *testing.T) {
	tokens := []string{
		`C:\Users\dev\bayan\main.go`,
		`\\server\share\folder`,
		`/usr/local/bin/bayan`,
		`https://example.com/api?v=1&lang=ar`,
		`--bidi-mode=auto`,
		`2026-12-13`,
		`-42.5`,
		`v0.4.0-rc.1`,
		`SELECT * FROM users WHERE id != 0;`,
		`{"key":"value","count":-1}`,
		`^[a-z0-9_-]+$`,
	}
	for _, tok := range tokens {
		line := "اختبار " + tok + " نهاية"
		p1 := TransformANSILine(line, 0)
		if !strings.Contains(p1, tok) {
			t.Fatalf("technical token %q mangled in %q -> %q", tok, line, p1)
		}
		p2 := TransformANSILine(p1, 0)
		if p1 != p2 {
			t.Fatalf("idempotence failed for %q:\npass1=%q\npass2=%q", line, p1, p2)
		}
	}

	// Pure Persian Forms-A idempotence
	p := "پژواک گچ"
	if p1 := TransformANSILine(p, 0); TransformANSILine(p1, 0) != p1 {
		t.Fatalf("Persian idempotence failed: %q -> %q -> %q", p, p1, TransformANSILine(p1, 0))
	}
}

// --- 2. VT500 & StreamFilter Torture ---

func TestQA_StreamFilterOneByteChunkingAndSTOSC8(t *testing.T) {
	var out bytes.Buffer
	f := NewStreamFilter(80, &out)
	// ST-terminated OSC 8 + mid-OSC DSR \x1b[6n + Arabic + ZWNJ
	input := "\x1b]8;;https://a.b\x1b\\سلام\x1b[6n\x1b]8;;\x1b\\ می‌خواهم\n"
	for i := 0; i < len(input); i++ {
		if _, err := f.Write([]byte{input[i]}); err != nil {
			t.Fatalf("1-byte write failed at %d: %v", i, err)
		}
	}
	if err := f.FlushPartial(true); err != nil {
		t.Fatalf("FlushPartial failed: %v", err)
	}
	got := out.String()
	if !strings.Contains(got, "\x1b]8;;https://a.b\x1b\\") {
		t.Fatalf("ST-terminated OSC 8 lost across 1-byte chunks: %q", got)
	}
	if !strings.Contains(got, "\x1b[6n") {
		t.Fatalf("DSR \\x1b[6n dropped or stalled: %q", got)
	}
}

func TestQA_StreamFilterUTF8_0x80_0x9F_NotC1(t *testing.T) {
	// 'ظ' is U+0638 = D8 B8, 'ن' is U+0646 = D9 86 (0x86 is in 0x80..0x9F!)
	// '،' is U+060C = D8 8C (0x8C is in 0x80..0x9F!), 'پ' is U+067E = D9 BE
	// 'ڐ' U+0690 = DA 90 (0x90 = DCS in C1!), 'ژ' U+0698 = DA 98 (0x98 = SOS in C1!), 'ڝ' U+069D = DA 9D (0x9D = OSC in C1!)
	var out bytes.Buffer
	f := NewStreamFilter(80, &out)
	in := "ن، ڐ ژ ڝ\n"
	for i := 0; i < len(in); i++ {
		_, _ = f.Write([]byte{in[i]})
	}
	_ = f.FlushPartial(true)
	got := out.String()
	if !utf8.ValidString(got) || strings.TrimSpace(got) == "" {
		t.Fatalf("0x80-0x9F UTF-8 continuation bytes treated as C1 controls! got=%q", got)
	}
}

func TestQA_StreamFilterMultiParamAltScreenAndInlineRedraw(t *testing.T) {
	var out bytes.Buffer
	f := NewStreamFilter(80, &out)
	rawInside := "مرحبا داخل الشاشة البديلة\n"
	seq := "\x1b[?1049;2004h" + rawInside + "\x1b[?1049l" + "مرحبا\n"
	_, _ = f.Write([]byte(seq))
	_ = f.FlushPartial(true)
	got := out.String()
	if !strings.Contains(got, rawInside) {
		t.Fatalf("multi-param ?1049;2004h did not preserve alt-screen bytes verbatim! got=%q", got)
	}
	if strings.Contains(got, "مرحبا\n") && !strings.Contains(got, "\uFE8E") {
		t.Fatalf("normal Arabic shaping did not resume after ?1049l: %q", got)
	}

	// Inline redraw (?2026h + CUU + ED + ?2026l) must abort to raw bypass
	out.Reset()
	f2 := NewStreamFilter(80, &out)
	inline := "\x1b[?2026hمرحبا\x1b[3A\x1b[0J\x1b[?2026l"
	_, _ = f2.Write([]byte(inline))
	_ = f2.FlushPartial(true)
	if !strings.Contains(out.String(), "مرحبا") {
		t.Fatalf("inline redraw ?2026h+CUU+ED did not bypass raw Arabic: %q", out.String())
	}

	// Unterminated ?2026h after 150ms Tick() must fail open
	out.Reset()
	f3 := NewStreamFilter(80, &out)
	base := time.Now()
	_, _ = f3.WriteAt([]byte("\x1b[?2026hمرحبا"), base)
	if err := f3.Tick(base.Add(160 * time.Millisecond)); err != nil {
		t.Fatalf("Tick failed: %v", err)
	}
	if out.Len() == 0 {
		t.Fatalf("unterminated ?2026h stalled after 160ms Tick()")
	}
}

func TestQA_StreamFilterDoS10MBAndBinaryCircuitBreaker(t *testing.T) {
	var out bytes.Buffer
	f := NewStreamFilter(80, &out)
	// 10 MB single line with no \n
	big := bytes.Repeat([]byte("a"), 10*1024*1024)
	start := time.Now()
	n, err := f.Write(big)
	_ = f.FlushPartial(true)
	elapsed := time.Since(start)
	if err != nil || n != len(big) {
		t.Fatalf("10MB write failed: n=%d err=%v", n, err)
	}
	if out.Len() != len(big) {
		t.Fatalf("10MB line dropped bytes: got %d, want %d", out.Len(), len(big))
	}
	if elapsed > 2*time.Second {
		t.Fatalf("10MB line took too long: %v", elapsed)
	}

	// 50 KB unclosed OSC
	out.Reset()
	f2 := NewStreamFilter(80, &out)
	osc50k := append([]byte("\x1b]0;"), bytes.Repeat([]byte("x"), 50*1024)...)
	_, _ = f2.Write(osc50k)
	_, _ = f2.Write([]byte("\nمرحبا\n"))
	_ = f2.FlushPartial(true)
	if out.Len() < len(osc50k) {
		t.Fatalf("50KB unclosed OSC dropped data: got %d", out.Len())
	}

	// Binary ELF header with NUL bytes, then recovery after \n + 64 clean bytes
	out.Reset()
	f3 := NewStreamFilter(80, &out)
	elf := append([]byte{0x7f, 'E', 'L', 'F', 0, 0, 0, 1}, []byte("\n")...)
	_, _ = f3.Write(elf)
	_, _ = f3.Write(bytes.Repeat([]byte("a"), 64))
	_, _ = f3.Write([]byte("\nمرحبا\n"))
	_ = f3.FlushPartial(true)
	if !strings.Contains(out.String(), "\x7fELF") {
		t.Fatalf("binary ELF bytes lost")
	}
}

// --- 3. Structured Output Torture (E3) ---

func TestQA_StructuredTableLamAlefAndShellPipe(t *testing.T) {
	rows := []string{
		"| الاسم | الملاحظة |",
		"|-------|----------|",
		"| أحمد  | لا يوجد  |",
	}
	w0 := VisibleWidth(TransformStructuredLine(rows[0], 80))
	w1 := VisibleWidth(TransformStructuredLine(rows[1], 80))
	w2 := VisibleWidth(TransformStructuredLine(rows[2], 80))
	if w0 != w1 || w1 != w2 {
		t.Fatalf("Markdown table Lam-Alef width mismatch: row0=%d row1=%d row2=%d", w0, w1, w2)
	}

	// Single shell pipe must NOT be treated as Markdown table
	pipe := "echo مرحبا | grep مرحبا"
	gotPipe := TransformStructuredLine(pipe, 80)
	if strings.Contains(gotPipe, "│") {
		t.Fatalf("shell pipe falsely treated as Markdown table: %q", gotPipe)
	}

	// git diff gutter stays left
	diffLine := "+تم التحديث"
	gotDiff := TransformStructuredLine(diffLine, 80)
	if !strings.HasPrefix(gotDiff, "+") {
		t.Fatalf("git diff + gutter moved from left: %q", gotDiff)
	}

	// tree view & progress bar
	tree := "├── ملف.go"
	if gotTree := TransformStructuredLine(tree, 80); !strings.HasPrefix(gotTree, "├──") {
		t.Fatalf("tree prefix corrupted: %q", gotTree)
	}
}
