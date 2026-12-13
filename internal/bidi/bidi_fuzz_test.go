package bidi

import (
	"testing"
	"unicode/utf8"
)

func FuzzTransformANSILine(f *testing.F) {
	f.Add("• تم تحديث \x1b[44m\x1b[1CDaily_Progress_Log.md\x1b[m بنجاح.\x1b[K", 80)
	f.Add("افتح \x1b]8;;https://example.com/path\x07الموقع\x1b]8;;\x07 الآن", 60)
	f.Add("> مرحبا", 80)
	f.Add("\x1b[31m\xff\xfe\x1b]8;;", 40)
	f.Add("SELECT COUNT(*) FILTER (WHERE x > 1);", 100)

	f.Fuzz(func(t *testing.T, raw string, width int) {
		if width < -10 || width > 500 {
			width = 80
		}
		_ = TransformANSILine(raw, width)
		_ = VisibleWidth(raw)
	})
}

func FuzzRenderTerminalMarkdown(f *testing.F) {
	f.Add("## عنوان\n\n- `Daily_Progress_Log.md` تم التحديث\n\n```sql\nSELECT 1;\n```", 80)
	f.Add("المسار: C:\\Users\\dev\\Projects\\my-project-os (اختبار)", 40)
	f.Add("لَا نفّذ كلام ملاحظة", 16)
	f.Add("\xff\xfe\x00\x1b[38;5;75m", 0)

	f.Fuzz(func(t *testing.T, md string, width int) {
		if width < 0 || width > 300 {
			width = 80
		}
		out := RenderTerminalMarkdown(md, Options{
			Width:      width,
			Color:      true,
			RightAlign: true,
		})
		if utf8.ValidString(md) && !utf8.ValidString(out) {
			t.Fatalf("RenderTerminalMarkdown produced invalid UTF-8 from valid UTF-8 input")
		}
	})
}

func FuzzShapeArabicVisual(f *testing.F) {
	f.Add("مرحبا")
	f.Add("اليومي")
	f.Add("لَا")
	f.Add("\u064Eنفّذ")
	f.Add("پچگژ")

	f.Fuzz(func(t *testing.T, s string) {
		_ = ShapeArabicVisual(s)
	})
}
