package pipeline

import (
	"strings"
	"testing"

	"github.com/Mido191020/bayan/pkg/bidi"
	"github.com/Mido191020/bayan/pkg/vt"
)

func BenchmarkASCIIFastPath(b *testing.B) {
	p := vt.NewParser()
	chunk := []byte("2026-12-14T13:00:00Z INFO server listening on 127.0.0.1:8080\n")
	b.ReportAllocs()
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		if !p.IsASCIIFastPath(chunk) {
			b.Fatal("expected ASCII fast-path")
		}
	}
}

func BenchmarkArabicLine80(b *testing.B) {
	line := strings.Repeat("مرحبا بالعالم ", 5) + "2026"
	styled, st, lt := ParseStyledLine(line)
	opts := bidi.Options{BaseDir: bidi.DirAuto, IsolateTech: true, UseBarriers: true}
	b.ReportAllocs()
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		_ = ProcessStyledLine(styled, st, opts, lt)
	}
}
