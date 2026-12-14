package vt

import (
	"testing"
	"time"
)

func TestVTParserASCIIFastPath(t *testing.T) {
	p := NewParser()
	chunk := []byte("hello world 12345")
	if !p.IsASCIIFastPath(chunk) {
		t.Fatalf("expected ASCII fast-path")
	}
	var got string
	p.Feed(chunk, func(a Action) {
		if a.Type == ActionPrint {
			got += string(a.Data)
		}
	})
	if got != string(chunk) {
		t.Fatalf("got %q, want %q", got, string(chunk))
	}
}

func TestVTParserSyncWatchdog(t *testing.T) {
	now := time.Unix(1000, 0)
	p := NewParser()
	p.nowFn = func() time.Time { return now }

	p.Feed([]byte("\x1b[?2026h"), nil)
	if !p.State.SyncActive {
		t.Fatalf("expected SyncActive=true after CSI ? 2026 h")
	}

	// Advance past 1-second watchdog
	now = now.Add(1500 * time.Millisecond)
	p.Feed([]byte("a"), nil)
	if p.State.SyncActive {
		t.Fatalf("expected SyncActive=false after 1s watchdog timeout")
	}
}

func TestVTParserZonesAltScreenAndOSC11Guard(t *testing.T) {
	p := NewParser()
	p.Feed([]byte("\x1b]133;A\x07"), nil)
	if p.State.Zone != ZonePrompt {
		t.Fatalf("expected ZonePrompt, got %v", p.State.Zone)
	}
	p.Feed([]byte("\x1b]133;C\x07"), nil)
	if p.State.Zone != ZoneOutput {
		t.Fatalf("expected ZoneOutput, got %v", p.State.Zone)
	}
	p.Feed([]byte("\x1b[?1049h"), nil)
	if !p.State.AltScreen {
		t.Fatalf("expected AltScreen=true")
	}
	p.Feed([]byte("\x1b[?1049l"), nil)
	if p.State.AltScreen {
		t.Fatalf("expected AltScreen=false")
	}

	// OSC 11;? leak guard
	oscEmitted := false
	p.Feed([]byte("\x1b]11;?\x07"), func(a Action) {
		if a.Type == ActionOSC {
			oscEmitted = true
		}
	})
	if oscEmitted {
		t.Fatalf("OSC 11;? should have been guarded/suppressed")
	}
}

func TestKittyCSIuPassthrough(t *testing.T) {
	if !IsKittyCSIu([]byte("97:1u")) {
		t.Fatalf("expected Kitty CSI u to be detected")
	}
	if IsKittyCSIu([]byte("31m")) {
		t.Fatalf("SGR 31m is not Kitty CSI u")
	}
}

func FuzzVTParser(f *testing.F) {
	f.Add([]byte("hello \x1b[31mworld\x1b[0m\n"))
	f.Add([]byte("\x1b[?2026hمرحبا\x1b[?2026l"))
	f.Add([]byte("\x1b]133;A\x07prompt\x1b]133;C\x07"))
	f.Add([]byte("\x1bPq#0;2;0;0;0\x1b\\"))
	f.Fuzz(func(t *testing.T, data []byte) {
		p := NewParser()
		p.Feed(data, func(a Action) {})
	})
}
