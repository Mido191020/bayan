package vt

import "testing"

func TestParser_ZeroValueAndColorQueryGuard(t *testing.T) {
	var p Parser // zero-value must not panic
	p.State.SyncActive = true
	var actions []Action
	p.Feed([]byte("hello"), func(a Action) { actions = append(actions, a) })
	if len(actions) != 5 {
		t.Fatalf("expected 5 actions, got %d", len(actions))
	}

	// OSC 011;?, 10;?, 12;? must be suppressed
	actions = nil
	p2 := NewParser()
	p2.Feed([]byte("\x1b]011;?\x07\x1b]10;?\x07\x1b]12;?\x07"), func(a Action) { actions = append(actions, a) })
	if len(actions) != 0 {
		t.Fatalf("expected color queries to be suppressed, got %v", actions)
	}

	// 133;Apple must not trigger ZonePrompt
	p2.Feed([]byte("\x1b]133;Apple\x07"), nil)
	if p2.State.Zone == ZonePrompt {
		t.Fatalf("133;Apple falsely triggered ZonePrompt")
	}
}
