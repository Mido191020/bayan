package bidi

import (
	"strings"
	"testing"
)

func TestRealWorld_NarrowWrapRTLWithURL(t *testing.T) {
	input := "مرحبا بكم في اختبار التفاف النصوص الطويلة باللغة العربية مع أرقام 2026 وروابط https://example.com في الطرفية"
	out := RenderTerminalMarkdown(input, Options{Width: 30})
	lines := strings.Split(strings.TrimSpace(out), "\n")
	last := lines[len(lines)-1]
	// In RTL visual order (right-to-left), "في الطرفية" (later in sentence)
	// appears to the LEFT of "https://example.com" (earlier in sentence).
	urlIdx := strings.Index(last, "https://example.com")
	if urlIdx == -1 {
		t.Fatalf("expected URL on last line, got %q", last)
	}
	if strings.TrimSpace(last[:urlIdx]) == "" {
		t.Fatalf("expected Arabic words to the left of URL in RTL visual order, got %q", last)
	}
}
