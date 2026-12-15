package bidi

import (
	"bytes"
	"io"
	"strings"
	"sync"
	"time"
)

// FilterMode represents the active StreamFilter operating mode.
type FilterMode uint8

const (
	// ModeAppendProse buffers logical lines up to '\n', shapes/reorders RTL prose,
	// and uses a zero-alloc SWAR fast path for pure ASCII / non-RTL lines.
	ModeAppendProse FilterMode = iota
	// ModeInlineRedrawBypass passes cursor-addressed inline-redraw frames raw 1:1
	// so physical row counts never diverge from the host CLI's CUU/ED math.
	ModeInlineRedrawBypass
	// ModeAltScreenBypass passes alternate-screen TUI traffic raw 1:1.
	ModeAltScreenBypass
)

const (
	MaxLineBytes      = 64 * 1024 // 64 KiB line cap (stRawLine DoS protection)
	MaxOSCBytes       = 4 * 1024  // 4 KiB OSC cap
	MaxCSIBytes       = 256       // 256 B CSI cap
	maxSyncProbeBytes = 4096      // 4 KiB ?2026h speculative probe cap
	defaultSyncTimout = 150 * time.Millisecond
	defaultCRTimeout  = 25 * time.Millisecond

	binaryProbeWindow = 512
	binaryC0Num       = 1
	binaryC0Den       = 4
	binaryRecoveryRun = 64

	asciiHighBits uint64 = 0x8080808080808080
)

var (
	eolLF   = []byte("\n")
	eolCRLF = []byte("\r\n")
)

// StreamFilter incrementally transforms VT/ANSI output from a ConPTY stream
// using a 7-bit UTF-8-safe VT500 state machine with automatic alt-screen and
// inline-redraw bypass, non-blocking DSR/DA passthrough, and bounded memory.
type StreamFilter struct {
	mu          sync.Mutex
	width       int
	out         io.Writer
	passthrough bool

	mode    FilterMode
	vtState vtParserState

	buf                  []byte // Line buffer in ModeAppendProse (field name kept for compaction test)
	lineHasGlyphs        bool   // True once buf contains non-control bytes on the current line
	seqBuf               []byte // In-flight ESC/CSI/OSC sequence
	interruptedOSCPrefix []byte // Outer OSC prefix deferred until inner OSC is validated
	oscDiscard           bool   // True when discarding an oversized untrusted OSC (e.g., OSC 52)
	outBuf               []byte // Reusable output scratch buffer for zero-alloc fast path

	// Overflow & binary circuit-breakers.
	rawLine           bool
	binaryPassthrough bool
	probeBytes        int
	c0Count           int
	binCleanBytes     int
	binCleanC0        int

	// CRLF vs bare-CR disambiguation.
	pendingCR  bool
	crDeadline time.Time

	// DEC ?2026 speculative probe & active sync-bypass state.
	syncProbing  bool
	inSyncBypass bool
	probeBuf     []byte
	syncDeadline time.Time

	// Unsynchronized redraw & DECSC/DECRC latches.
	savedCursorDepth int
	cleanLinesNeeded int
	lineTainted      bool
	pendingBypassCR  bool
	lastWrite        time.Time
}

// NewStreamFilter creates a streaming ANSI BiDi filter writing transformed output to out.
func NewStreamFilter(width int, out io.Writer) *StreamFilter {
	return &StreamFilter{
		width:    width,
		out:      out,
		mode:     ModeAppendProse,
		vtState:  vtGround,
		buf:      make([]byte, 0, 256),
		seqBuf:   make([]byte, 0, 128),
		outBuf:   make([]byte, 0, 512),
		probeBuf: make([]byte, 0, 1024),
	}
}

// SetWidth updates the target terminal width for subsequent lines.
func (f *StreamFilter) SetWidth(width int) {
	f.mu.Lock()
	f.width = width
	f.mu.Unlock()
}

// SetPassthrough enables or disables unconditional raw passthrough (--bidi-mode=off / --accessible).
func (f *StreamFilter) SetPassthrough(passthrough bool) {
	f.mu.Lock()
	f.passthrough = passthrough
	f.mu.Unlock()
}

// WriteRaw writes raw bytes (such as OSC 0 window-title updates) directly to the
// underlying writer while holding the filter mutex to prevent concurrent write races.
func (f *StreamFilter) WriteRaw(s string) error {
	f.mu.Lock()
	defer f.mu.Unlock()
	_, err := io.WriteString(f.out, s)
	return err
}

// Write processes an incoming chunk from the ConPTY output pipe.
func (f *StreamFilter) Write(p []byte) (int, error) {
	return f.WriteAt(p, time.Now())
}

// WriteAt processes an incoming chunk using the caller-supplied timestamp for
// deterministic deadline evaluation (?2026h 150ms probe and 25ms bare-CR guard).
func (f *StreamFilter) WriteAt(p []byte, now time.Time) (int, error) {
	f.mu.Lock()
	defer f.mu.Unlock()

	if f.passthrough {
		if _, err := f.out.Write(p); err != nil {
			return len(p), err
		}
		return len(p), nil
	}

	if len(p) > 0 {
		f.lastWrite = now
	}
	f.outBuf = f.outBuf[:0]
	if err := f.checkDeadlines(now); err != nil {
		return len(p), err
	}

	for i := 0; i < len(p); i++ {
		// Fast-path bulk forward when in Ground state of rawLine or AltScreenBypass.
		if f.vtState == vtGround && !f.pendingCR && (f.rawLine || f.mode == ModeAltScreenBypass) {
			rem := p[i:]
			cut := len(rem)
			if f.rawLine {
				if idx := bytes.IndexByte(rem, '\n'); idx >= 0 && idx < cut {
					cut = idx
				}
			}
			if idx := bytes.IndexByte(rem, 0x1B); idx >= 0 && idx < cut {
				cut = idx
			}
			if idx := bytes.IndexByte(rem, 0x18); idx >= 0 && idx < cut {
				cut = idx
			}
			if idx := bytes.IndexByte(rem, 0x1A); idx >= 0 && idx < cut {
				cut = idx
			}
			if cut > 0 {
				if err := f.flushOutBuf(); err != nil {
					return len(p), err
				}
				if _, err := f.out.Write(rem[:cut]); err != nil {
					return len(p), err
				}
				i += cut - 1
				continue
			}
		}

		b := p[i]
		if f.pendingCR {
			f.pendingCR = false
			if b == '\n' {
				if err := f.commitProseLine(true); err != nil {
					return len(p), err
				}
				continue
			}
			f.enterInlineBypass(1)
			f.outBuf = append(f.outBuf, '\r')
			f.lineTainted = true
		}

		if err := f.stepByte(b, now); err != nil {
			return len(p), err
		}

		if f.syncProbing && len(f.probeBuf) > maxSyncProbeBytes {
			f.abortSyncProbeToBypass()
		}

		// Bound outBuf memory during huge raw/alt-screen chunks.
		if len(f.outBuf) >= 32*1024 {
			if err := f.flushOutBuf(); err != nil {
				return len(p), err
			}
		}
	}

	if err := f.flushOutBuf(); err != nil {
		return len(p), err
	}
	f.compactLineBuf()
	return len(p), nil
}

// HasPendingWork reports whether StreamFilter has an active deadline or
// buffered partial line awaiting an idle tick.
func (f *StreamFilter) HasPendingWork() bool {
	f.mu.Lock()
	defer f.mu.Unlock()
	return f.syncProbing || f.pendingCR || len(f.buf) > 0
}

// Tick advances deadline timers (?2026h 150ms probe, 25ms bare-CR guard, and
// 25ms interactive prompt flush) when no new bytes have arrived from the PTY.
func (f *StreamFilter) Tick(now time.Time) error {
	f.mu.Lock()
	defer f.mu.Unlock()
	if f.passthrough {
		return nil
	}
	f.outBuf = f.outBuf[:0]
	if err := f.checkDeadlines(now); err != nil {
		return err
	}
	if err := f.flushOutBuf(); err != nil {
		return err
	}
	if f.mode == ModeAppendProse && !f.syncProbing && len(f.buf) > 0 && len(f.seqBuf) == 0 &&
		!f.lastWrite.IsZero() && now.Sub(f.lastWrite) >= defaultCRTimeout &&
		!hasIncompleteUTF8Tail(f.buf) && !hasIncompleteEscapeTail(f.buf) {
		return f.flushPartialProseLocked()
	}
	return nil
}

func (f *StreamFilter) flushPartialProseLocked() error {
	if len(f.buf) == 0 {
		return nil
	}
	if isPureASCII(f.buf) || !mayContainRTL(f.buf) {
		_, err := f.out.Write(f.buf)
		f.buf = f.buf[:0]
		return err
	}
	transformed := TransformStructuredLine(string(f.buf), f.width)
	_, err := io.WriteString(f.out, transformed)
	f.buf = f.buf[:0]
	f.lineHasGlyphs = false
	return err
}

// FlushPartial flushes buffered partial data that has not yet ended in '\n'
// (such as interactive "> " prompts) once idle, unless an incomplete UTF-8
// character or escape sequence is still mid-flight.
func (f *StreamFilter) FlushPartial(force bool) error {
	f.mu.Lock()
	defer f.mu.Unlock()

	if f.passthrough {
		return nil
	}

	if !force {
		if f.mode != ModeAppendProse || f.syncProbing || len(f.buf) == 0 {
			return nil
		}
		if len(f.buf) < 4096 && (len(f.seqBuf) > 0 || hasIncompleteUTF8Tail(f.buf) || hasIncompleteEscapeTail(f.buf)) {
			return nil
		}
		partial := string(f.buf)
		plain := stripANSISequences(partial)
		trimmed := strings.TrimLeft(plain, " \r")
		if strings.HasPrefix(trimmed, "> ") || trimmed == ">" {
			if _, err := f.out.Write(f.buf); err != nil {
				return err
			}
			f.buf = f.buf[:0]
			return nil
		}
		if ContainsArabic(partial) || (plain != "" && !hasStrongLatinRune(plain)) {
			return nil
		}
		if _, err := f.out.Write(f.buf); err != nil {
			return err
		}
		f.buf = f.buf[:0]
		return nil
	}

	if f.syncProbing {
		f.syncProbing = false
		if len(f.probeBuf) > 0 {
			if _, err := f.out.Write(f.probeBuf); err != nil {
				return err
			}
			f.probeBuf = f.probeBuf[:0]
		}
	}
	if f.mode != ModeAppendProse {
		if f.pendingCR {
			f.pendingCR = false
			if _, err := f.out.Write([]byte{'\r'}); err != nil {
				return err
			}
		}
		if len(f.seqBuf) > 0 {
			if f.oscDiscard || isBlockedOSC(f.seqBuf) || bytes.HasPrefix(f.seqBuf, []byte("\x1b]")) {
				f.oscDiscard = false
			} else if _, err := f.out.Write(f.seqBuf); err != nil {
				return err
			}
			f.seqBuf = f.seqBuf[:0]
			f.vtState = vtGround
		}
		return nil
	}
	if f.pendingCR {
		f.pendingCR = false
		f.buf = append(f.buf, '\r')
	}
	if len(f.seqBuf) > 0 {
		if f.oscDiscard || isBlockedOSC(f.seqBuf) || bytes.HasPrefix(f.seqBuf, []byte("\x1b]")) {
			f.oscDiscard = false
			f.seqBuf = f.seqBuf[:0]
			f.vtState = vtGround
		} else {
			f.buf = append(f.buf, f.seqBuf...)
			f.seqBuf = f.seqBuf[:0]
			f.vtState = vtGround
		}
	}
	if len(f.buf) == 0 {
		return nil
	}
	if isPureASCII(f.buf) || !mayContainRTL(f.buf) {
		_, err := f.out.Write(f.buf)
		f.buf = f.buf[:0]
		return err
	}
	transformed := TransformStructuredLine(string(f.buf), f.width)
	_, err := io.WriteString(f.out, transformed)
	f.buf = f.buf[:0]
	return err
}

func (f *StreamFilter) flushOutBuf() error {
	if len(f.outBuf) == 0 {
		return nil
	}
	_, err := f.out.Write(f.outBuf)
	f.outBuf = f.outBuf[:0]
	if cap(f.outBuf) > 64*1024 {
		f.outBuf = make([]byte, 0, 512)
	}
	return err
}

func (f *StreamFilter) compactLineBuf() {
	if len(f.buf) == 0 && cap(f.buf) > 4096 {
		f.buf = make([]byte, 0, 256)
	}
}

func (f *StreamFilter) commitProseLine(crlf bool) error {
	if len(f.buf) > 0 {
		if isPureASCII(f.buf) || !mayContainRTL(f.buf) {
			f.outBuf = append(f.outBuf, f.buf...)
		} else {
			transformed := TransformStructuredLine(string(f.buf), f.width)
			f.outBuf = append(f.outBuf, transformed...)
		}
		f.buf = f.buf[:0]
	}
	f.lineHasGlyphs = false
	if crlf {
		f.outBuf = append(f.outBuf, eolCRLF...)
	} else {
		f.outBuf = append(f.outBuf, eolLF...)
	}
	return nil
}
