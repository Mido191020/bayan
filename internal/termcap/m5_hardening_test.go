package termcap

import "testing"

func TestResolve_ForceBeatsAccessibleAndTermProgramBeatsVTE(t *testing.T) {
	t.Setenv("BAYAN_ACCESSIBLE", "1")
	res := Resolve("force", false)
	if !res.Transform {
		t.Fatalf("BAYAN_ACCESSIBLE overrode explicit cliMode=force: %+v", res)
	}

	t.Setenv("BAYAN_ACCESSIBLE", "")
	t.Setenv("BAYAN_BIDI_MODE", "")
	t.Setenv("TMUX", "")
	t.Setenv("STY", "")
	t.Setenv("VTE_VERSION", "6000")
	t.Setenv("TERM_PROGRAM", "kitty")
	res2 := Resolve("auto", false)
	if !res2.Transform {
		t.Fatalf("inherited VTE_VERSION overrode TERM_PROGRAM=kitty: %+v", res2)
	}
}
