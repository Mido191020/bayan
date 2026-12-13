package bidi

import (
	"bytes"
	"strings"
	"testing"
)

func TestTransformANSILineConPTYCaptured(t *testing.T) {
	t.Run("conpty_cuf_and_blue_pill_preserved", func(t *testing.T) {
		raw := "\x1b[2J\x1b[m\x1b[H• تم تحديث\x1b[44m\x1b[1CDaily_Progress_Log.md\x1b[m بنجاح.\x1b[K"
		got := TransformANSILine(raw, 80)

		if !strings.HasPrefix(got, "\x1b[2J\x1b[H") {
			t.Fatalf("expected leading CSI controls preserved, got: %q", got)
		}
		if !strings.HasSuffix(got, "\x1b[K") {
			t.Fatalf("expected trailing \\x1b[K preserved, got: %q", got)
		}
		if !strings.Contains(got, "\x1b[44mDaily_Progress_Log.md\x1b[0m") {
			t.Fatalf("expected colored pill Daily_Progress_Log.md preserved intact, got: %q", got)
		}
		if !strings.Contains(got, ShapeArabicVisual("تحديث")) || !strings.Contains(got, ShapeArabicVisual("تم")) {
			t.Fatalf("expected shaped Arabic words in output, got: %q", got)
		}
		if !strings.Contains(got, "•") {
			t.Fatalf("expected bullet retained, got: %q", got)
		}
	})

	t.Run("pure_english_sql_untouched", func(t *testing.T) {
		sql := "  \x1b[36mSELECT\x1b[0m facid, SUM(slots) FROM cd.bookings;"
		got := TransformANSILine(sql, 80)
		if got != sql {
			t.Fatalf("pure LTR line should stay byte-for-byte identical:\n got: %q\nwant: %q", got, sql)
		}
	})

	t.Run("interactive_prompt_untouched", func(t *testing.T) {
		prompt := "> مرحبا يا ميدو"
		got := TransformANSILine(prompt, 80)
		if got != prompt {
			t.Fatalf("interactive prompt must remain untouched:\n got: %q\nwant: %q", got, prompt)
		}
	})

	t.Run("osc8_hyperlink_preserved", func(t *testing.T) {
		raw := "راجع \x1b]8;;file:///C:/Projects/bayan/README.md\x07README.md\x1b]8;;\x07 الآن."
		got := TransformANSILine(raw, 80)
		if !strings.Contains(got, "\x1b]8;;file:///C:/Projects/bayan/README.md\x07README.md\x1b]8;;\x07") {
			t.Fatalf("expected OSC 8 hyperlink preserved intact, got: %q", got)
		}
		if !strings.Contains(got, ShapeArabicVisual("راجع")) {
			t.Fatalf("expected shaped Arabic around hyperlink, got: %q", got)
		}
	})

	t.Run("six_cases_via_ansi_transformer", func(t *testing.T) {
		cases := []struct {
			input string
			ltr   string
			rtl   string
		}{
			{"تم تحديث الملف \x1b[48;5;24mDaily_Progress_Log.md\x1b[0m بنجاح.", "Daily_Progress_Log.md", "تحديث"},
			{"نفّذ \x1b[48;5;24mgit status\x1b[0m وبعدها راجع النتيجة.", "git status", "نفّذ"},
			{"التاريخ: 2026-11-25 — مدة الدراسة: 2.0 ساعة.", "2026-11-25", "التاريخ"},
			{`المسار: C:\Users\dev\Projects\my-project-os`, `C:\Users\dev\Projects\my-project-os`, "المسار"},
			{"استخدم FILTER (WHERE ...) مع COUNT(*) حسب المطلوب.", "FILTER (WHERE ...)", "استخدم"},
		}
		for _, tc := range cases {
			got := TransformANSILine(tc.input, 90)
			if !strings.Contains(got, tc.ltr) {
				t.Fatalf("expected %q preserved in %q", tc.ltr, got)
			}
			if !strings.Contains(got, ShapeArabicVisual(tc.rtl)) {
				t.Fatalf("expected shaped %q in %q", tc.rtl, got)
			}
		}
	})
}

func TestStreamFilterByteByByteChunking(t *testing.T) {
	input := "SELECT 1;\r\n• تم تحديث \x1b[44mDaily_Progress_Log.md\x1b[0m بنجاح.\r\n> prompt"

	var wholeBuf bytes.Buffer
	fWhole := NewStreamFilter(80, &wholeBuf)
	if _, err := fWhole.Write([]byte(input)); err != nil {
		t.Fatal(err)
	}
	if err := fWhole.FlushPartial(true); err != nil {
		t.Fatal(err)
	}

	var byteBuf bytes.Buffer
	fByte := NewStreamFilter(80, &byteBuf)
	rawBytes := []byte(input)
	for i := 0; i < len(rawBytes); i++ {
		if _, err := fByte.Write(rawBytes[i : i+1]); err != nil {
			t.Fatal(err)
		}
		// Simulate partial idle checks mid-UTF-8 / mid-ESC!
		if err := fByte.FlushPartial(false); err != nil {
			t.Fatal(err)
		}
	}
	if err := fByte.FlushPartial(true); err != nil {
		t.Fatal(err)
	}

	if byteBuf.String() != wholeBuf.String() {
		t.Fatalf("byte-by-byte stream diverged from whole-buffer output:\nbyte:\n%q\nwhole:\n%q", byteBuf.String(), wholeBuf.String())
	}
	if !strings.HasSuffix(byteBuf.String(), "> prompt") {
		t.Fatalf("expected trailing interactive prompt preserved, got: %q", byteBuf.String())
	}
}

func TestTransformANSILineOSC8RightAlignment(t *testing.T) {
	raw := "افتح \x1b]8;;https://example.com/very/long/url/path\x07الموقع\x1b]8;;\x07 الآن"
	const width = 40
	got := TransformANSILine(raw, width)
	if vis := VisibleWidth(got); vis != width {
		t.Fatalf("expected right-aligned OSC 8 line visible width %d, got %d (raw=%q)", width, vis, got)
	}
}

func TestStreamFilterBufferCompaction(t *testing.T) {
	var out bytes.Buffer
	f := NewStreamFilter(80, &out)
	line := []byte("• تم تحديث الملف بنجاح.\n")
	for i := 0; i < 500; i++ {
		if _, err := f.Write(line); err != nil {
			t.Fatal(err)
		}
	}
	if len(f.buf) != 0 {
		t.Fatalf("expected empty residual buffer after newline-terminated writes, got len=%d", len(f.buf))
	}
	if cap(f.buf) > 4096 {
		t.Fatalf("expected compacted buffer capacity <= 4096, got cap=%d", cap(f.buf))
	}
}
