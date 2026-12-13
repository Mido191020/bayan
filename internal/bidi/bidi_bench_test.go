package bidi

import (
	"io"
	"testing"
)

func BenchmarkStreamFilter_ASCII(b *testing.B) {
	f := NewStreamFilter(80, io.Discard)
	line := []byte("SELECT COUNT(*) FROM users WHERE status = 'active' AND region = 'us-east-1';\r\n")
	b.ReportAllocs()
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		if _, err := f.Write(line); err != nil {
			b.Fatal(err)
		}
	}
}
