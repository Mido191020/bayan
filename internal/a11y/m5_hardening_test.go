package a11y

import "testing"

func TestDetect_FlagPrecedencePreserved(t *testing.T) {
	t.Setenv("BAYAN_A11Y", "1")
	st := Detect(true)
	if !st.ScreenReaderActive || st.Source != "flag:--a11y" {
		t.Fatalf("got (%v, %q), want (true, flag:--a11y)", st.ScreenReaderActive, st.Source)
	}
}
