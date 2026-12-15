package bidi

import (
	"bytes"
	"strings"
	"testing"
	"time"
)

func TestStreamFilter_OSC52ZeroPaddedBypassAndChainedColorQuery(t *testing.T) {
	cases := []struct {
		name string
		in   string
		ban  string
	}{
		{"zero_padded_052", "ok\x1b]052;c;YQ==\x07\n", "YQ=="},
		{"bypass_mode_forced_flush", "\x1b[1A\x1b]52;c;YQ==", "YQ=="},
		{"can_aborted_osc52", "\x1b]52;c;YQ==\x18after\n", "YQ=="},
		{"chained_osc10_query", "\x1b]10;#ffffff;?\x07hi\n", "10;#ffffff;?"},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			var out bytes.Buffer
			f := NewStreamFilter(80, &out)
			if _, err := f.Write([]byte(tc.in)); err != nil {
				t.Fatal(err)
			}
			if err := f.FlushPartial(true); err != nil {
				t.Fatal(err)
			}
			if strings.Contains(out.String(), tc.ban) {
				t.Fatalf("security bypass in %s: output %q contains %q", tc.name, out.String(), tc.ban)
			}
		})
	}
}

func TestStreamFilter_IdleFlushUsesWidth(t *testing.T) {
	var out bytes.Buffer
	f := NewStreamFilter(20, &out)
	if _, err := f.Write([]byte("مرحبا بالعالم")); err != nil {
		t.Fatal(err)
	}
	if err := f.Tick(time.Now().Add(defaultCRTimeout + 10*time.Millisecond)); err != nil {
		t.Fatal(err)
	}
	// Right-aligned to width=20 means leading spaces are emitted
	if !strings.HasPrefix(out.String(), " ") {
		t.Fatalf("idle flush did not right-align to width=20 (passed width=0?): %q", out.String())
	}
}

func TestStreamFastPath_4ByteEmojiUTF8Tail(t *testing.T) {
	if hasIncompleteUTF8Tail([]byte("😀")) {
		t.Fatalf("complete 4-byte emoji UTF-8 flagged as incomplete tail")
	}
}

func TestRenderTable_PreservesWrappedCellLines(t *testing.T) {
	md := "| ColA | ColB |\n|---|---|\n| alpha beta gamma delta | ok |"
	out := RenderTerminalMarkdown(md, Options{Width: 28})
	for _, token := range []string{"alpha", "beta", "gamma", "delta", "ok"} {
		if !strings.Contains(out, token) {
			t.Fatalf("wrapped table dropped %q:\n%s", token, out)
		}
	}
	for _, line := range strings.Split(strings.TrimSuffix(out, "\n"), "\n") {
		if w := VisibleWidth(line); w > 28 {
			t.Fatalf("table row width %d > 28: %q", w, line)
		}
	}
}

func TestStripBlockedOSCs_NestedFragmentJoining(t *testing.T) {
	in := "\x1b]5\x1b]10;?\x072;c;YQ==\x07ok"
	got := stripBlockedOSCs(in)
	if strings.Contains(got, "YQ==") || strings.Contains(got, "\x1b]52") {
		t.Fatalf("nested OSC fragment-joining bypass: got %q", got)
	}
	if got != "ok" {
		t.Fatalf("expected %q, got %q", "ok", got)
	}
}

func TestStreamFilter_InterruptedOSCPrefixDiscardedOnBlockedInnerOSC(t *testing.T) {
	var out bytes.Buffer
	f := NewStreamFilter(80, &out)
	if _, err := f.Write([]byte("\x1b]5\x1b]10;?\x072;c;YQ==\x07ok\n")); err != nil {
		t.Fatal(err)
	}
	got := out.String()
	if strings.Contains(got, "\x1b]52") {
		t.Fatalf("interrupted OSC prefix stitched into OSC 52: %q", got)
	}
	if !strings.Contains(got, "ok") {
		t.Fatalf("expected output to contain %q, got %q", "ok", got)
	}
}
