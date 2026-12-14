package vt

import "testing"

func TestIsASCIIFastPath_RejectsC0AndDEL(t *testing.T) {
	p := NewParser()
	for _, b := range []byte{'\n', '\r', '\t', 0x07, 0x7f} {
		if p.IsASCIIFastPath([]byte{b}) {
			t.Fatalf("IsASCIIFastPath accepted control/DEL byte 0x%02x", b)
		}
		var actions []Action
		p.Feed([]byte{b}, func(a Action) { actions = append(actions, a) })
		if len(actions) != 1 || actions[0].Type != ActionExecute {
			t.Fatalf("byte 0x%02x emitted %+v, want ActionExecute", b, actions)
		}
	}
}

func TestColorQuery_ChainedAndAltScreen1047(t *testing.T) {
	p := NewParser()
	var actions []Action
	// Chained OSC 10 query must be suppressed
	p.Feed([]byte("\x1b]10;#ffffff;?\x07"), func(a Action) { actions = append(actions, a) })
	if len(actions) != 0 {
		t.Fatalf("chained color query leaked: %+v", actions)
	}

	// ?1047h / ?1047l must toggle AltScreen
	p.Feed([]byte("\x1b[?1047h"), nil)
	if !p.State.AltScreen {
		t.Fatalf("?1047h did not set AltScreen=true")
	}
	p.Feed([]byte("\x1b[?1047l"), nil)
	if p.State.AltScreen {
		t.Fatalf("?1047l did not clear AltScreen=false")
	}
}
