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
