package bidi

import (
	"strings"
	"testing"
)

func TestIsolateTech(t *testing.T) {
	cases := []struct {
		name  string
		input string
		keep  string // substring that must remain intact in visual order
	}{
		{
			name:  "windows path in RTL",
			input: "افتح C:\\dev\\bayan الآن",
			keep:  "C:\\dev\\bayan",
		},
		{
			name:  "URL in RTL",
			input: "زر https://example.com/docs للمزيد",
			keep:  "https://example.com/docs",
		},
		{
			name:  "CLI flag in RTL",
			input: "شغّل --dry-run هنا",
			keep:  "--dry-run",
		},
		{
			name:  "backtick span in RTL",
			input: "استخدم `go test -race` دائما",
			keep:  "`go test -race`",
		},
		{
			name:  "JSON key in RTL",
			input: `"status": "مرحبا"`,
			keep:  `"status"`,
		},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			runes := []rune(tc.input)
			order := ReorderIndices(runes, Options{BaseDir: DirRTL, IsolateTech: true})
			got := make([]rune, len(order))
			for i, idx := range order {
				got[i] = runes[idx]
			}
			if !strings.Contains(string(got), tc.keep) {
				t.Fatalf("expected %q to contain %q, got %q", string(got), tc.keep, string(got))
			}
		})
	}
}
