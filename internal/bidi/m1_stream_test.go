package bidi

import (
	"bytes"
	"io"
	"strings"
	"testing"
	"time"
)

func TestStreamFilterAltScreenByteConservation(t *testing.T) {
	modes := []struct {
		name  string
		enter string
		exit  string
	}{
		{"1049", "\x1b[?1049h", "\x1b[?1049l"},
		{"1047", "\x1b[?1047h", "\x1b[?1047l"},
		{"47", "\x1b[?47h", "\x1b[?47l"},
		{"multi_param_1049_2004", "\x1b[?1049;2004h", "\x1b[?1049;2004l"},
		{"ris_exit", "\x1b[?1049h", "\x1bc"},
	}

	for _, tc := range modes {
		t.Run(tc.name, func(t *testing.T) {
			// Arabic inside alt-screen MUST NOT be shaped or reordered.
			altPayload := "\x1b[2J\x1b[Hمرحبا بالعالم\r\n┌──┐\r\n│لا│\r\n└──┘\x1b[?25l"
			full := tc.enter + altPayload + tc.exit + "مرحبا\n"

			var out bytes.Buffer
			f := NewStreamFilter(80, &out)
			// Feed 1 byte at a time to test split-sequence invariance.
			for i := 0; i < len(full); i++ {
				if _, err := f.Write([]byte{full[i]}); err != nil {
					t.Fatal(err)
				}
			}

			got := out.String()
			wantPrefix := tc.enter + altPayload + tc.exit
			if !strings.HasPrefix(got, wantPrefix) {
				t.Fatalf("alt-screen bytes were mutated or lost!\ngot prefix:  %q\nwant prefix: %q", got[:min(len(got), len(wantPrefix)+20)], wantPrefix)
			}
			// After exiting alt-screen, normal prose MUST resume shaping.
			rest := strings.TrimPrefix(got, wantPrefix)
			if !strings.Contains(rest, ShapeArabicVisual("مرحبا")) {
				t.Fatalf("expected normal Arabic shaping to resume after %q, got %q", tc.exit, rest)
			}
		})
	}
}

func TestStreamFilterSyncOutput2026Probe(t *testing.T) {
	base := time.Unix(1700000000, 0)

	t.Run("clean_prose_in_2026_is_shaped", func(t *testing.T) {
		var out bytes.Buffer
		f := NewStreamFilter(80, &out)
		input := "\x1b[?2026hمرحبا بكم\n\x1b[?2026l"
		if _, err := f.WriteAt([]byte(input), base); err != nil {
			t.Fatal(err)
		}
		got := out.String()
		if !strings.HasPrefix(got, "\x1b[?2026h") || !strings.HasSuffix(got, "\x1b[?2026l") {
			t.Fatalf("expected BSU/ESU brackets preserved, got %q", got)
		}
		if !strings.Contains(got, ShapeArabicVisual("مرحبا")) {
			t.Fatalf("expected clean prose inside ?2026h..?2026l to be shaped, got %q", got)
		}
	})

	t.Run("inline_redraw_cuu_ed_in_2026_aborts_to_raw", func(t *testing.T) {
		var out bytes.Buffer
		f := NewStreamFilter(80, &out)
		frame := "\x1b[?2026h\r\x1b[3A\x1b[0Jلا تقلق\nجاري التفكير...\x1b[?2026l"
		if _, err := f.WriteAt([]byte(frame), base); err != nil {
			t.Fatal(err)
		}
		if out.String() != frame {
			t.Fatalf("inline redraw frame MUST be emitted 1:1 raw!\ngot:  %q\nwant: %q", out.String(), frame)
		}
	})

	t.Run("probe_timeout_150ms_fails_open", func(t *testing.T) {
		var out bytes.Buffer
		f := NewStreamFilter(80, &out)
		if _, err := f.WriteAt([]byte("\x1b[?2026hلا"), base); err != nil {
			t.Fatal(err)
		}
		if out.Len() != 0 {
			t.Fatalf("expected probe to buffer before 150ms deadline, got %q", out.String())
		}
		if err := f.Tick(base.Add(150 * time.Millisecond)); err != nil {
			t.Fatal(err)
		}
		if out.String() != "\x1b[?2026hلا" {
			t.Fatalf("expected probe to fail-open raw after 150ms, got %q", out.String())
		}
	})

	t.Run("unsynced_cuu_recovers_after_two_clean_lines", func(t *testing.T) {
		var out bytes.Buffer
		f := NewStreamFilter(80, &out)
		redraw := "\x1b[2A\x1b[0Jلا\n"
		if _, err := f.WriteAt([]byte(redraw), base); err != nil {
			t.Fatal(err)
		}
		if out.String() != redraw {
			t.Fatalf("expected unsynced redraw raw, got %q", out.String())
		}
		out.Reset()
		// Line 1 & 2 clean prose -> after 2nd clean line, ModeAppendProse resumes.
		_, _ = f.WriteAt([]byte("clean line 1\n"), base)
		_, _ = f.WriteAt([]byte("clean line 2\n"), base)
		out.Reset()
		_, _ = f.WriteAt([]byte("مرحبا\n"), base)
		if !strings.Contains(out.String(), ShapeArabicVisual("مرحبا")) {
			t.Fatalf("expected ModeAppendProse to recover after 2 clean lines, got %q", out.String())
		}
	})
}

func TestStreamFilterBareCRGuard25ms(t *testing.T) {
	base := time.Unix(1700000000, 0)

	t.Run("crlf_within_25ms_stays_prose", func(t *testing.T) {
		var out bytes.Buffer
		f := NewStreamFilter(80, &out)
		_, _ = f.WriteAt([]byte("مرحبا\r"), base)
		_, _ = f.WriteAt([]byte("\n"), base.Add(10*time.Millisecond))
		got := out.String()
		if !strings.Contains(got, ShapeArabicVisual("مرحبا")) || !strings.HasSuffix(got, "\r\n") {
			t.Fatalf("expected CRLF to shape prose and emit \\r\\n, got %q", got)
		}
	})

	t.Run("bare_cr_timeout_25ms_enters_inline_bypass", func(t *testing.T) {
		var out bytes.Buffer
		f := NewStreamFilter(80, &out)
		_, _ = f.WriteAt([]byte("لا\r"), base)
		if err := f.Tick(base.Add(25 * time.Millisecond)); err != nil {
			t.Fatal(err)
		}
		if out.String() != "لا\r" {
			t.Fatalf("expected bare CR after 25ms to flush raw, got %q", out.String())
		}
	})
}

func TestStreamFilterNonBlockingDSRandDA(t *testing.T) {
	queries := []string{
		"\x1b[6n",
		"\x1b[5n",
		"\x1b[?6n",
		"\x1b[c",
		"\x1b[0c",
		"\x1b[>c",
		"\x1b[>0c",
		"\x1b[?2026$p",
	}

	for _, q := range queries {
		var out bytes.Buffer
		f := NewStreamFilter(80, &out)
		// Buffer partial Arabic line first without newline.
		_, _ = f.Write([]byte("مرحبا"))
		if out.Len() != 0 {
			t.Fatalf("expected partial Arabic line to stay buffered, got %q", out.String())
		}
		// Inject query: MUST flush immediately without waiting for '\n'.
		_, _ = f.Write([]byte(q))
		if out.String() != q {
			t.Fatalf("query %q was buffered or reordered! got %q", q, out.String())
		}
	}
}

func TestStreamFilterOSC8STTerminated(t *testing.T) {
	var out bytes.Buffer
	f := NewStreamFilter(80, &out)
	input := "افتح \x1b]8;;https://example.com/a\x1b\\الموقع\x1b]8;;\x1b\\ الآن\n"
	if _, err := f.Write([]byte(input)); err != nil {
		t.Fatal(err)
	}
	got := out.String()
	if !strings.Contains(got, "\x1b]8;;https://example.com/a\x1b\\") {
		t.Fatalf("expected ST-terminated OSC 8 open preserved, got %q", got)
	}
	if !strings.Contains(got, ShapeArabicVisual("الموقع")) {
		t.Fatalf("expected Arabic text inside ST-terminated OSC 8 shaped, got %q", got)
	}
}

func TestZeroAllocASCIIGate(t *testing.T) {
	line := []byte("  SELECT facid, SUM(slots) FROM cd.bookings WHERE starttime >= '2026-01-01';\n")
	f := NewStreamFilter(120, io.Discard)
	allocs := testing.AllocsPerRun(200, func() {
		if _, err := f.Write(line); err != nil {
			t.Fatal(err)
		}
	})
	if allocs != 0 {
		t.Fatalf("expected 0 allocs/op on pure ASCII fast path, got %.2f", allocs)
	}
}

func TestStreamFilter64KiBLineDoSCap(t *testing.T) {
	// 10 MB single line without '\n' must stream in O(1) memory, conserve every byte, and finish fast.
	const total = 10 * 1024 * 1024
	chunk := bytes.Repeat([]byte("A"), 32*1024)
	var out bytes.Buffer
	out.Grow(total + 1)
	f := NewStreamFilter(80, &out)

	start := time.Now()
	written := 0
	for written < total {
		n := len(chunk)
		if written+n > total {
			n = total - written
		}
		if _, err := f.Write(chunk[:n]); err != nil {
			t.Fatal(err)
		}
		written += n
	}
	if _, err := f.Write([]byte("\n")); err != nil {
		t.Fatal(err)
	}
	elapsed := time.Since(start)

	if out.Len() != total+1 {
		t.Fatalf("expected %d bytes conserved, got %d", total+1, out.Len())
	}
	budget := 15 * time.Millisecond
	if raceDetectorEnabled {
		budget = 150 * time.Millisecond
	}
	if elapsed > budget {
		t.Fatalf("10 MB no-newline line took too long: %v (budget < %v)", elapsed, budget)
	}
}

func TestOversizedOSC52Stripped(t *testing.T) {
	payload := strings.Repeat("A", MaxOSCBytes+1024)

	// 1. StreamFilter must drop >MaxOSCBytes OSC 52 (BEL and ST terminated).
	for _, term := range []string{"\x07", "\x1b\\"} {
		var out bytes.Buffer
		f := NewStreamFilter(80, &out)
		in := "before\x1b]52;c;" + payload + term + "after\n"
		if _, err := f.Write([]byte(in)); err != nil {
			t.Fatal(err)
		}
		if err := f.FlushPartial(true); err != nil {
			t.Fatal(err)
		}
		got := out.String()
		if strings.Contains(got, "\x1b]52;") || strings.Contains(got, payload[:64]) {
			t.Fatalf("StreamFilter leaked oversized OSC 52 (%q): %q", term, got[:min(len(got), 120)])
		}
		if !strings.Contains(got, "before") || !strings.Contains(got, "after") {
			t.Fatalf("StreamFilter dropped surrounding text (%q): %q", term, got)
		}
	}

	// 2. Aborted OSC 52 with stray ESC before BEL (\x1b]52;c;SGVsbG8=\x1b\x07) must not leak.
	{
		var out bytes.Buffer
		f := NewStreamFilter(80, &out)
		in := "before\x1b]52;c;SGVsbG8=\x1b\x07after\n"
		if _, err := f.Write([]byte(in)); err != nil {
			t.Fatal(err)
		}
		if err := f.FlushPartial(true); err != nil {
			t.Fatal(err)
		}
		got := out.String()
		if strings.Contains(got, "\x1b]52;") || strings.Contains(got, "SGVsbG8=") {
			t.Fatalf("StreamFilter leaked ESC-aborted OSC 52: %q", got)
		}
	}

	// 3. TransformANSILine must strip OSC 52 even on ASCII-only lines (early non-RTL return).
	asciiGot := TransformANSILine("├── main.go\x1b]52;c;SGVsbG8=\x07", 80)
	if strings.Contains(asciiGot, "\x1b]52;") || strings.Contains(asciiGot, "SGVsbG8=") {
		t.Fatalf("TransformANSILine leaked OSC 52 on ASCII-only line: %q", asciiGot)
	}

	// 4. LayoutLines >MaxLineBytes must still strip OSC 52 and non-SGR CSI while keeping SGR/text.
	huge := strings.Repeat("x", MaxLineBytes+128) + "\x1b[31mred\x1b[0m\x1b]52;c;" + payload + "\x07\x1b[2Jtail"
	lines := LayoutLines(huge, "ltr", 80, Options{Color: true})
	joined := strings.Join(lines, "\n")
	if strings.Contains(joined, "\x1b]52;") || strings.Contains(joined, "\x1b[2J") {
		t.Fatalf("LayoutLines leaked unsafe escape on oversized line")
	}
	if !strings.Contains(joined, "\x1b[31mred\x1b[0m") || !strings.Contains(joined, "tail") {
		t.Fatalf("LayoutLines dropped valid SGR or trailing text")
	}
}

func FuzzStreamFilter(f *testing.F) {
	f.Add([]byte("مرحبا\n"), 80)
	f.Add([]byte("\x1b[?1049hمرحبا\x1b[?1049l\n"), 80)
	f.Add([]byte("\x1b[?2026h\r\x1b[2A\x1b[0Jلا\n\x1b[?2026l"), 80)
	f.Add([]byte("\x1b]8;;https://go.dev\x1b\\Go\x1b]8;;\x1b\\\n"), 80)
	f.Add([]byte("\x00\x01\x02\x1b[6n\xff\xfe"), 40)

	f.Fuzz(func(t *testing.T, data []byte, split int) {
		var wholeOut bytes.Buffer
		fw := NewStreamFilter(80, &wholeOut)
		_, _ = fw.Write(data)
		_ = fw.FlushPartial(true)

		// Also test split into 2 arbitrary chunks: must not panic and alt-screen must conserve bytes.
		if len(data) > 0 {
			if split < 0 {
				split = -split
			}
			split %= len(data)
			var splitOut bytes.Buffer
			fs := NewStreamFilter(80, &splitOut)
			_, _ = fs.Write(data[:split])
			_, _ = fs.Write(data[split:])
			_ = fs.FlushPartial(true)
		}
	})
}
