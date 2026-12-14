package a11y

import (
	"testing"

	"github.com/Mido191020/bayan/internal/pipeline"
)

func TestA11yDetectAndLogicalPassthrough(t *testing.T) {
	t.Setenv("BAYAN_A11Y", "1")
	t.Setenv("NO_COLOR", "1")
	st := Detect(false)
	if !st.ScreenReaderActive || st.Source != "env:BAYAN_A11Y" {
		t.Fatalf("expected env:BAYAN_A11Y, got %+v", st)
	}
	if !st.NoColor {
		t.Fatalf("expected NoColor=true when NO_COLOR=1")
	}

	stFlag := Detect(true)
	if !stFlag.ScreenReaderActive || stFlag.Source != "flag:--a11y" {
		t.Fatalf("expected flag:--a11y, got %+v", stFlag)
	}

	// Verify --a11y emits 0 runes in U+FE70-U+FEFF and matches logical input byte-for-byte
	logical := "مرحبا بالعالم 2026"
	got := pipeline.ProcessLogicalA11y(logical)
	if got != logical {
		t.Fatalf("a11y passthrough modified input: got %q, want %q", got, logical)
	}
	for _, r := range got {
		if r >= 0xFE70 && r <= 0xFEFF {
			t.Fatalf("a11y output must not contain Presentation Forms-B rune %U", r)
		}
	}
}
