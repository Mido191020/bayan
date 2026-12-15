package term

import (
	"strings"
	"testing"
)

func TestFormatOSC52_TotalWireLengthWithin100KB(t *testing.T) {
	seq, err := FormatOSC52(strings.Repeat("A", MaxOSC52RawBytes), false)
	if err != nil {
		t.Fatalf("FormatOSC52 at MaxOSC52RawBytes failed: %v", err)
	}
	if len(seq) > 100000 {
		t.Fatalf("OSC 52 wire length %d exceeds 100,000-byte xterm limit", len(seq))
	}
}
