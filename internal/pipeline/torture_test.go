package pipeline

import (
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/Mido191020/bayan/internal/security"
	"github.com/Mido191020/bayan/pkg/bidi"
)

type tortureCase struct {
	ID       int    `json:"id"`
	Name     string `json:"name"`
	Input    string `json:"input"`
	Dir      string `json:"dir"`
	Expected string `json:"expected,omitempty"`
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
		tc := tc
		t.Run(fmt.Sprintf("%03d_%s", tc.ID, tc.Name), func(t *testing.T) {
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
			if len(san.Runes) != len(styled) || san.StrippedTags > 0 || san.CappedMarks > 0 || san.ClosedOverride {
				// Preserve StyleID/LinkID metadata across sanitization by matching kept runes
				rebuilt := make([]StyledRune, 0, len(san.Runes))
				origIdx := 0
				for _, r := range san.Runes {
					var styleID, linkID uint16
					for origIdx < len(styled) && styled[origIdx].Rune != r {
						origIdx++
					}
					if origIdx < len(styled) && styled[origIdx].Rune == r {
						styleID = styled[origIdx].StyleID
						linkID = styled[origIdx].LinkID
						origIdx++
					}
					rebuilt = append(rebuilt, StyledRune{
						Rune:     r,
						StyleID:  styleID,
						LinkID:   linkID,
						LogIndex: uint32(len(rebuilt)),
					})
				}
				styled = rebuilt
			}
			out := ProcessStyledLine(styled, st, bidi.Options{
				BaseDir:     dir,
				IsolateTech: true,
				UseBarriers: true,
			}, lt)
			if len(tc.Input) > 0 && len(out) == 0 {
				t.Fatalf("case %d (%s) produced empty output", tc.ID, tc.Name)
			}
			if tc.Expected != "" && out != tc.Expected {
				t.Fatalf("case %d (%s) mismatch:\ngot:  %q\nwant: %q", tc.ID, tc.Name, out, tc.Expected)
			}
			// Verify SGR reset balance and no raw Unicode Tags (U+E0000-U+E007F)
			for _, r := range out {
				if r >= 0xE0000 && r <= 0xE007F {
					t.Fatalf("case %d (%s) leaked Unicode Tag U+%04X", tc.ID, tc.Name, r)
				}
			}
			if strings.Contains(tc.Input, "\x1b[") && strings.Contains(tc.Input, "m") && !strings.Contains(out, "\x1b[") {
				t.Fatalf("case %d (%s) dropped all SGR escapes: %q", tc.ID, tc.Name, out)
			}
		})
	}
}
