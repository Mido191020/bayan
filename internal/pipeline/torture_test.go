package pipeline

import (
	"encoding/json"
	"os"
	"path/filepath"
	"testing"

	"github.com/Mido191020/bayan/internal/security"
	"github.com/Mido191020/bayan/pkg/bidi"
)

type tortureCase struct {
	ID    int    `json:"id"`
	Name  string `json:"name"`
	Input string `json:"input"`
	Dir   string `json:"dir"`
}

func TestTorture100(t *testing.T) {
	raw, err := os.ReadFile(filepath.Join("..", "..", "testdata", "torture_100.json"))
	if err != nil {
		t.Fatalf("read torture_100.json: %v", err)
	}
	var cases []tortureCase
	if err := json.Unmarshal(raw, &cases); err != nil {
		t.Fatalf("unmarshal torture_100.json: %v", err)
	}
	if len(cases) != 100 {
		t.Fatalf("expected 100 cases, got %d", len(cases))
	}

	for _, tc := range cases {
		dir := bidi.DirAuto
		if tc.Dir == "rtl" {
			dir = bidi.DirRTL
		} else if tc.Dir == "ltr" {
			dir = bidi.DirLTR
		}
		styled, st, lt := ParseStyledLine(tc.Input)
		runes := make([]rune, len(styled))
		for i, sr := range styled {
			runes[i] = sr.Rune
		}
		san := security.SanitizeLine(runes, security.DefaultMaxCombining)
		if len(san.Runes) != len(styled) {
			// Rebuild styled slice if security stripped/closed runes
			styled = make([]StyledRune, len(san.Runes))
			for i, r := range san.Runes {
				styled[i] = StyledRune{Rune: r, LogIndex: uint32(i)}
			}
		}
		out := ProcessStyledLine(styled, st, bidi.Options{
			BaseDir:     dir,
			IsolateTech: true,
			UseBarriers: true,
		}, lt)
		if len(tc.Input) > 0 && len(out) == 0 {
			t.Fatalf("case %d (%s) produced empty output", tc.ID, tc.Name)
		}
	}
}
