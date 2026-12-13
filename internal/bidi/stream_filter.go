package bidi

import (
	"bytes"
	"encoding/binary"
	"io"
	"strings"
	"sync"
	"time"
	"unicode"
	"unicode/utf8"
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

type vtParserState uint8

const (
	vtGround vtParserState = iota
	vtEscape
	vtEscapeIntermediate
	vtCSIEntry
	vtCSIParam
	vtCSIIntermediate
	vtCSIIgnore
	vtOSCString
	vtOSCEscape
	vtDCSEntry
	vtDCSPassthrough
	vtDCSEscape
	vtSOSPMAPC
	vtSOSPMAPCEscape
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

	buf           []byte // Line buffer in ModeAppendProse (field name kept for compaction test)
	lineHasGlyphs bool   // True once buf contains non-control bytes on the current line
	seqBuf        []byte // In-flight ESC/CSI/OSC sequence
	oscDiscard    bool   // True when discarding an oversized untrusted OSC (e.g., OSC 52)
	outBuf        []byte // Reusable output scratch buffer for zero-alloc fast path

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
	transformed := TransformStructuredLine(string(f.buf), 0)
	_, err := io.WriteString(f.out, transformed)
	f.buf = f.buf[:0]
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
			if _, err := f.out.Write(f.seqBuf); err != nil {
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
		if f.oscDiscard || bytes.HasPrefix(f.seqBuf, []byte("\x1b]52;")) {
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

func (f *StreamFilter) checkDeadlines(now time.Time) error {
	if f.syncProbing && !now.Before(f.syncDeadline) {
		f.abortSyncProbeToBypass()
	}
	if f.pendingCR && !now.Before(f.crDeadline) {
		f.pendingCR = false
		f.enterInlineBypass(1)
		f.outBuf = append(f.outBuf, '\r')
		f.lineTainted = true
	}
	return nil
}

func (f *StreamFilter) stepByte(b byte, now time.Time) error {
	// Handle ESC-substates for ST-terminated strings first.
	switch f.vtState {
	case vtOSCEscape:
		if b == '\\' {
			if f.oscDiscard {
				f.oscDiscard = false
				f.seqBuf = f.seqBuf[:0]
				f.vtState = vtGround
				return nil
			}
			f.seqBuf = append(f.seqBuf, '\\')
			f.vtState = vtGround
			return f.dispatchSeq(now)
		}
		// Aborted OSC before new ESC sequence: flush OSC prefix without trailing 0x1B.
		if f.oscDiscard {
			f.oscDiscard = false
		} else if len(f.seqBuf) > 1 {
			f.routeRaw(f.seqBuf[:len(f.seqBuf)-1], false)
		}
		f.seqBuf = append(f.seqBuf[:0], 0x1B)
		f.vtState = vtEscape
		if b == 0x1B {
			return nil
		}
		return f.stepEscape(b, now)

	case vtDCSEscape:
		if b == '\\' {
			f.vtState = vtGround
			f.routeStringByte(0x1B)
			f.routeStringByte('\\')
			return nil
		}
		// Mid-DCS ESC interruption (e.g. ConPTY injecting \x1b[6n, #19621).
		f.seqBuf = append(f.seqBuf[:0], 0x1B)
		f.vtState = vtEscape
		if b == 0x1B {
			return nil
		}
		return f.stepEscape(b, now)

	case vtSOSPMAPCEscape:
		if b == '\\' {
			f.vtState = vtGround
			f.routeStringByte(0x1B)
			f.routeStringByte('\\')
			return nil
		}
		f.seqBuf = append(f.seqBuf[:0], 0x1B)
		f.vtState = vtEscape
		if b == 0x1B {
			return nil
		}
		return f.stepEscape(b, now)
	}

	// Global 7-bit Anywhere transitions (never treat 0x80-0x9F as C1 in UTF-8).
	switch b {
	case 0x18, 0x1A: // CAN, SUB
		if f.vtState != vtGround {
			if f.oscDiscard {
				f.oscDiscard = false
				f.seqBuf = f.seqBuf[:0]
			} else if len(f.seqBuf) > 0 {
				f.routeRaw(f.seqBuf, false)
				f.seqBuf = f.seqBuf[:0]
			}
			f.vtState = vtGround
		}
		f.routeRawByte(b)
		return nil
	case 0x1B: // ESC
		switch f.vtState {
		case vtOSCString:
			if !f.oscDiscard {
				f.seqBuf = append(f.seqBuf, b)
			}
			f.vtState = vtOSCEscape
			return nil
		case vtDCSPassthrough:
			f.vtState = vtDCSEscape
			return nil
		case vtSOSPMAPC:
			f.vtState = vtSOSPMAPCEscape
			return nil
		default:
			if len(f.seqBuf) > 0 {
				f.routeRaw(f.seqBuf, false)
			}
			f.seqBuf = append(f.seqBuf[:0], b)
			f.vtState = vtEscape
			return nil
		}
	}

	switch f.vtState {
	case vtGround:
		return f.handleGroundByte(b, now)
	case vtEscape:
		return f.stepEscape(b, now)
	case vtEscapeIntermediate:
		f.seqBuf = append(f.seqBuf, b)
		if b >= 0x30 && b <= 0x7E {
			f.vtState = vtGround
			return f.dispatchSeq(now)
		}
		if len(f.seqBuf) >= MaxCSIBytes {
			f.vtState = vtGround
			f.routeRaw(f.seqBuf, false)
			f.seqBuf = f.seqBuf[:0]
		}
	case vtCSIEntry:
		f.seqBuf = append(f.seqBuf, b)
		switch {
		case b >= 0x20 && b <= 0x2F:
			f.vtState = vtCSIIntermediate
		case b >= 0x30 && b <= 0x3F:
			f.vtState = vtCSIParam
		case b >= 0x40 && b <= 0x7E:
			f.vtState = vtGround
			return f.dispatchSeq(now)
		default:
			if b < 0x20 {
				// C0 inside CSI: ignore or execute, keep CSI alive.
				f.seqBuf = f.seqBuf[:len(f.seqBuf)-1]
				return f.handleGroundByte(b, now)
			}
		}
		if len(f.seqBuf) >= MaxCSIBytes {
			f.vtState = vtGround
			f.routeRaw(f.seqBuf, false)
			f.seqBuf = f.seqBuf[:0]
		}
	case vtCSIParam:
		f.seqBuf = append(f.seqBuf, b)
		switch {
		case b >= 0x30 && b <= 0x3B: // digits, ':', ';'
		case b >= 0x3C && b <= 0x3F:
			f.vtState = vtCSIIgnore
		case b >= 0x20 && b <= 0x2F:
			f.vtState = vtCSIIntermediate
		case b >= 0x40 && b <= 0x7E:
			f.vtState = vtGround
			return f.dispatchSeq(now)
		}
		if len(f.seqBuf) >= MaxCSIBytes {
			f.vtState = vtGround
			f.routeRaw(f.seqBuf, false)
			f.seqBuf = f.seqBuf[:0]
		}
	case vtCSIIntermediate:
		f.seqBuf = append(f.seqBuf, b)
		switch {
		case b >= 0x20 && b <= 0x2F:
		case b >= 0x30 && b <= 0x3F:
			f.vtState = vtCSIIgnore
		case b >= 0x40 && b <= 0x7E:
			f.vtState = vtGround
			return f.dispatchSeq(now)
		}
		if len(f.seqBuf) >= MaxCSIBytes {
			f.vtState = vtGround
			f.routeRaw(f.seqBuf, false)
			f.seqBuf = f.seqBuf[:0]
		}
	case vtCSIIgnore:
		f.seqBuf = append(f.seqBuf, b)
		if b >= 0x40 && b <= 0x7E || len(f.seqBuf) >= MaxCSIBytes {
			f.vtState = vtGround
			f.routeRaw(f.seqBuf, false)
			f.seqBuf = f.seqBuf[:0]
		}
	case vtOSCString:
		if f.oscDiscard {
			if b == 0x07 {
				f.oscDiscard = false
				f.seqBuf = f.seqBuf[:0]
				f.vtState = vtGround
			}
			return nil
		}
		f.seqBuf = append(f.seqBuf, b)
		if b == 0x07 { // BEL terminates OSC
			f.vtState = vtGround
			return f.dispatchSeq(now)
		}
		if len(f.seqBuf) >= MaxOSCBytes {
			if bytes.HasPrefix(f.seqBuf, []byte("\x1b]52;")) {
				f.oscDiscard = true
				f.seqBuf = f.seqBuf[:0]
				return nil
			}
			f.vtState = vtGround
			f.routeRaw(f.seqBuf, false)
			f.seqBuf = f.seqBuf[:0]
		}
	case vtDCSEntry:
		f.routeStringByte(b)
		if b >= 0x40 && b <= 0x7E {
			f.vtState = vtDCSPassthrough
		}
	case vtDCSPassthrough, vtSOSPMAPC:
		f.routeStringByte(b)
	}
	return nil
}

func (f *StreamFilter) stepEscape(b byte, now time.Time) error {
	if b < 0x20 {
		// Execute C0 inside Escape without aborting.
		return f.handleGroundByte(b, now)
	}
	f.seqBuf = append(f.seqBuf, b)
	switch {
	case b >= 0x20 && b <= 0x2F:
		f.vtState = vtEscapeIntermediate
	case b == '[':
		f.vtState = vtCSIEntry
	case b == ']':
		f.oscDiscard = false
		f.vtState = vtOSCString
	case b == 'P':
		if f.mode == ModeAppendProse && !f.syncProbing {
			f.flushLineRaw()
			f.outBuf = append(f.outBuf, f.seqBuf...)
		} else {
			f.routeRaw(f.seqBuf, false)
		}
		f.seqBuf = f.seqBuf[:0]
		f.vtState = vtDCSEntry
	case b == 'X', b == '^', b == '_':
		if f.mode == ModeAppendProse && !f.syncProbing {
			f.flushLineRaw()
			f.outBuf = append(f.outBuf, f.seqBuf...)
		} else {
			f.routeRaw(f.seqBuf, false)
		}
		f.seqBuf = f.seqBuf[:0]
		f.vtState = vtSOSPMAPC
	default:
		f.vtState = vtGround
		return f.dispatchSeq(now)
	}
	return nil
}

func (f *StreamFilter) dispatchSeq(now time.Time) error {
	seq := f.seqBuf
	defer func() {
		f.seqBuf = f.seqBuf[:0]
	}()

	if len(seq) < 2 {
		f.routeRaw(seq, false)
		return nil
	}

	// ESC c (RIS - Full Reset)
	if len(seq) == 2 && seq[1] == 'c' {
		f.flushAllRaw()
		f.resetToAppendProse()
		f.outBuf = append(f.outBuf, seq...)
		return nil
	}

	// CSI sequences (\x1b[...)
	if seq[1] == '[' {
		return f.handleCSI(seq, now)
	}

	// DECSC (\x1b7) / DECRC (\x1b8)
	if len(seq) == 2 && seq[1] == '7' {
		f.onCursorSave(seq)
		return nil
	}
	if len(seq) == 2 && seq[1] == '8' {
		f.onCursorRestore(seq)
		return nil
	}

	// Strip untrusted OSC 52 clipboard-write sequences from child output.
	if bytes.HasPrefix(seq, []byte("\x1b]52;")) {
		return nil
	}

	// OSC (\x1b]...) and other ESC sequences
	f.routeRaw(seq, false)
	return nil
}

func (f *StreamFilter) handleCSI(seq []byte, now time.Time) error {
	if len(seq) < 3 {
		f.routeRaw(seq, false)
		return nil
	}
	final := seq[len(seq)-1]
	params := seq[2 : len(seq)-1]

	// 1. Non-blocking terminal queries (DSR/CPR/DA1/DA2/DA3/DECRQM):
	// Flush immediately without line-buffering or reordering (#19621).
	if isTerminalQueryCSI(params, final) {
		if err := f.flushOutBuf(); err != nil {
			return err
		}
		_, err := f.out.Write(seq)
		return err
	}

	// 2. DEC Private Modes (?...)
	if len(params) > 0 && params[0] == '?' {
		p := params[1:]
		if (final == 'h' || final == 'l') && isAltScreenMode(p) {
			if final == 'h' {
				f.flushAllRaw()
				f.mode = ModeAltScreenBypass
			} else {
				f.resetToAppendProse()
			}
			f.outBuf = append(f.outBuf, seq...)
			return nil
		}
		if f.mode == ModeAltScreenBypass {
			f.outBuf = append(f.outBuf, seq...)
			return nil
		}
		if bytes.Equal(p, []byte("2026")) {
			if final == 'h' {
				if f.mode == ModeAppendProse && !f.syncProbing {
					f.flushLineRaw()
					f.syncProbing = true
					f.syncDeadline = now.Add(defaultSyncTimout)
					f.probeBuf = append(f.probeBuf[:0], seq...)
					return nil
				}
				f.inSyncBypass = true
				f.outBuf = append(f.outBuf, seq...)
				return nil
			}
			if final == 'l' {
				if f.syncProbing {
					return f.commitCleanSyncProbe(seq)
				}
				f.inSyncBypass = false
				f.outBuf = append(f.outBuf, seq...)
				if f.mode == ModeInlineRedrawBypass && f.savedCursorDepth == 0 && f.cleanLinesNeeded == 0 {
					f.mode = ModeAppendProse
				}
				return nil
			}
		}
	}

	if f.mode == ModeAltScreenBypass {
		f.outBuf = append(f.outBuf, seq...)
		return nil
	}

	// 3. Cursor-save/restore (SCOSC/SCORC)
	if len(params) == 0 && final == 's' {
		f.onCursorSave(seq)
		return nil
	}
	if len(params) == 0 && final == 'u' {
		f.onCursorRestore(seq)
		return nil
	}

	// 4. Inline-redraw triggers:
	// - Inside ?2026h probe: any CUU/CPL/ED/EL/CUP/HVP aborts to ModeInlineRedrawBypass.
	// - Unsynced: CUU ('A'), CPL ('F'), ED 0 ('J'/'0J') always enter ModeInlineRedrawBypass.
	// - Unsynced ED 2 ('2J'), EL ('K'), CUP/HVP ('H'/'f'): if mid-line (lineHasGlyphs)
	//   or non-home CUP, enter ModeInlineRedrawBypass; leading ConPTY clear/home
	//   (\x1b[2J\x1b[H) before any glyphs stays in ModeAppendProse.
	if isInlineRedrawCSI(params, final) {
		if f.syncProbing {
			f.abortSyncProbeToBypass()
			f.lineTainted = true
			f.outBuf = append(f.outBuf, seq...)
			return nil
		}
		isAlwaysBypass := final == 'A' || final == 'F' || (final == 'J' && (len(params) == 0 || bytes.Equal(params, []byte("0"))))
		isHomeCUP := (final == 'H' || final == 'f') && (len(params) == 0 || bytes.Equal(params, []byte("1;1")))
		isClearAll := final == 'J' && bytes.Equal(params, []byte("2"))
		if isAlwaysBypass || f.lineHasGlyphs || (!isHomeCUP && !isClearAll) {
			f.enterInlineBypass(2)
			f.lineTainted = true
			f.outBuf = append(f.outBuf, seq...)
			return nil
		}
	}

	// 5. Benign CSI (e.g., SGR 'm', CUF 'C'): keep inline with current mode.
	f.routeRaw(seq, false)
	return nil
}

func (f *StreamFilter) handleGroundByte(b byte, now time.Time) error {
	if f.mode == ModeAltScreenBypass {
		f.outBuf = append(f.outBuf, b)
		return nil
	}
	if f.syncProbing {
		f.probeBuf = append(f.probeBuf, b)
		return nil
	}
	if f.mode == ModeInlineRedrawBypass {
		f.outBuf = append(f.outBuf, b)
		if b == '\r' {
			f.pendingBypassCR = true
		} else if b == '\n' {
			if !f.inSyncBypass && f.savedCursorDepth == 0 && !f.lineTainted {
				if f.cleanLinesNeeded > 0 {
					f.cleanLinesNeeded--
				}
				if f.cleanLinesNeeded == 0 {
					f.mode = ModeAppendProse
				}
			}
			f.lineTainted = false
			f.pendingBypassCR = false
		} else if f.pendingBypassCR {
			f.lineTainted = true
			f.pendingBypassCR = false
		}
		return nil
	}

	// Binary passthrough circuit breaker
	if f.binaryPassthrough {
		f.outBuf = append(f.outBuf, b)
		f.binCleanBytes++
		if b == 0x00 || isHostileC0(b) {
			f.binCleanC0++
		}
		if f.binCleanBytes >= binaryRecoveryRun && f.binCleanC0*20 < f.binCleanBytes {
			f.binaryPassthrough = false
			f.probeBytes = 0
			f.c0Count = 0
		}
		return nil
	}

	// Oversized line passthrough (stRawLine)
	if f.rawLine {
		f.outBuf = append(f.outBuf, b)
		if b == '\n' {
			f.rawLine = false
			f.probeBytes = 0
			f.c0Count = 0
		}
		return nil
	}

	// Binary detection in ModeAppendProse
	if b == 0x00 {
		f.flushLineRaw()
		f.binaryPassthrough = true
		f.binCleanBytes = 0
		f.binCleanC0 = 0
		f.outBuf = append(f.outBuf, b)
		return nil
	}
	if isHostileC0(b) {
		f.c0Count++
	}
	f.probeBytes++
	if f.probeBytes >= binaryProbeWindow && f.c0Count*binaryC0Den >= f.probeBytes*binaryC0Num {
		f.flushLineRaw()
		f.binaryPassthrough = true
		f.binCleanBytes = 0
		f.binCleanC0 = 0
		f.outBuf = append(f.outBuf, b)
		return nil
	}

	// ModeAppendProse
	switch b {
	case '\r':
		f.pendingCR = true
		f.crDeadline = now.Add(defaultCRTimeout)
		return nil
	case '\n':
		f.probeBytes = 0
		f.c0Count = 0
		return f.commitProseLine(false)
	default:
		f.buf = append(f.buf, b)
		if b >= 0x20 {
			f.lineHasGlyphs = true
		}
		if len(f.buf) >= MaxLineBytes {
			f.flushLineRaw()
			f.rawLine = true
		}
		return nil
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

func (f *StreamFilter) commitCleanSyncProbe(esu []byte) error {
	f.syncProbing = false
	payload := f.probeBuf[8:] // strip "\x1b[?2026h"
	if hasBareCR(payload) || (len(payload) > 0 && payload[len(payload)-1] != '\n') {
		f.outBuf = append(f.outBuf, f.probeBuf...)
		f.outBuf = append(f.outBuf, esu...)
		f.probeBuf = f.probeBuf[:0]
		return nil
	}

	f.outBuf = append(f.outBuf, f.probeBuf[:8]...)
	for len(payload) > 0 {
		idx := bytes.IndexByte(payload, '\n')
		if idx < 0 {
			f.outBuf = append(f.outBuf, payload...)
			break
		}
		line := payload[:idx]
		crlf := len(line) > 0 && line[len(line)-1] == '\r'
		if crlf {
			line = line[:len(line)-1]
		}
		if len(line) > 0 {
			if isPureASCII(line) || !mayContainRTL(line) {
				f.outBuf = append(f.outBuf, line...)
			} else {
				f.outBuf = append(f.outBuf, TransformStructuredLine(string(line), f.width)...)
			}
		}
		if crlf {
			f.outBuf = append(f.outBuf, '\r')
		}
		f.outBuf = append(f.outBuf, '\n')
		payload = payload[idx+1:]
	}
	f.probeBuf = f.probeBuf[:0]
	f.outBuf = append(f.outBuf, esu...)
	return nil
}

func (f *StreamFilter) onCursorSave(seq []byte) {
	if f.mode == ModeAltScreenBypass {
		f.outBuf = append(f.outBuf, seq...)
		return
	}
	f.savedCursorDepth++
	if f.syncProbing {
		f.abortSyncProbeToBypass()
	} else {
		f.enterInlineBypass(1)
	}
	f.lineTainted = true
	f.outBuf = append(f.outBuf, seq...)
}

func (f *StreamFilter) onCursorRestore(seq []byte) {
	if f.mode == ModeAltScreenBypass {
		f.outBuf = append(f.outBuf, seq...)
		return
	}
	if f.savedCursorDepth > 0 {
		f.savedCursorDepth--
	}
	f.lineTainted = true
	f.routeRaw(seq, true)
}

func (f *StreamFilter) enterInlineBypass(cleanLines int) {
	f.flushLineRaw()
	f.mode = ModeInlineRedrawBypass
	f.pendingBypassCR = false
	if f.cleanLinesNeeded < cleanLines {
		f.cleanLinesNeeded = cleanLines
	}
}

func (f *StreamFilter) abortSyncProbeToBypass() {
	f.syncProbing = false
	f.inSyncBypass = true
	f.mode = ModeInlineRedrawBypass
	f.outBuf = append(f.outBuf, f.probeBuf...)
	f.probeBuf = f.probeBuf[:0]
}

func (f *StreamFilter) flushLineRaw() {
	if len(f.buf) > 0 {
		f.outBuf = append(f.outBuf, f.buf...)
		f.buf = f.buf[:0]
	}
	f.lineHasGlyphs = false
}

func (f *StreamFilter) flushAllRaw() {
	if f.syncProbing {
		f.syncProbing = false
		f.outBuf = append(f.outBuf, f.probeBuf...)
		f.probeBuf = f.probeBuf[:0]
	}
	if f.pendingCR {
		f.pendingCR = false
		f.outBuf = append(f.outBuf, '\r')
	}
	f.flushLineRaw()
}

func (f *StreamFilter) resetToAppendProse() {
	f.mode = ModeAppendProse
	f.inSyncBypass = false
	f.syncProbing = false
	f.savedCursorDepth = 0
	f.cleanLinesNeeded = 0
	f.lineTainted = false
	f.pendingBypassCR = false
	f.rawLine = false
	f.oscDiscard = false
	f.binaryPassthrough = false
	f.probeBytes = 0
	f.c0Count = 0
}

func (f *StreamFilter) routeRaw(seq []byte, forceOut bool) {
	if !forceOut && f.mode != ModeAltScreenBypass && !f.rawLine && !f.binaryPassthrough {
		if f.syncProbing {
			f.probeBuf = append(f.probeBuf, seq...)
			return
		}
		if f.mode == ModeAppendProse {
			f.buf = append(f.buf, seq...)
			return
		}
	}
	f.outBuf = append(f.outBuf, seq...)
}

func (f *StreamFilter) routeRawByte(b byte) {
	if f.mode == ModeAppendProse && !f.rawLine && !f.binaryPassthrough {
		if f.syncProbing {
			f.probeBuf = append(f.probeBuf, b)
			return
		}
		f.buf = append(f.buf, b)
		return
	}
	f.outBuf = append(f.outBuf, b)
}

func (f *StreamFilter) routeStringByte(b byte) {
	if f.syncProbing && f.mode != ModeAltScreenBypass {
		f.probeBuf = append(f.probeBuf, b)
		return
	}
	f.outBuf = append(f.outBuf, b)
}

func isPureASCII(b []byte) bool {
	i := 0
	for ; i+8 <= len(b); i += 8 {
		if binary.LittleEndian.Uint64(b[i:])&asciiHighBits != 0 {
			return false
		}
	}
	for ; i < len(b); i++ {
		if b[i] >= 0x80 {
			return false
		}
	}
	return true
}

func mayContainRTL(b []byte) bool {
	for i := 0; i < len(b); i++ {
		c := b[i]
		if c < 0x80 {
			continue
		}
		if c >= 0xD6 && c <= 0xDF {
			return true
		}
		if c == 0xE0 || c == 0xE2 || c == 0xEF {
			return true
		}
	}
	return false
}

func isHostileC0(b byte) bool {
	if b >= 0x20 {
		return false
	}
	switch b {
	case '\t', '\n', '\r', '\x1b', '\b', '\a':
		return false
	default:
		return true
	}
}

func isAltScreenMode(p []byte) bool {
	start := 0
	for i := 0; i <= len(p); i++ {
		if i == len(p) || p[i] == ';' {
			tok := p[start:i]
			if bytes.Equal(tok, []byte("1049")) || bytes.Equal(tok, []byte("1047")) || bytes.Equal(tok, []byte("47")) {
				return true
			}
			start = i + 1
		}
	}
	return false
}

func isInlineRedrawCSI(params []byte, final byte) bool {
	switch final {
	case 'A', 'F', 'K', 'H', 'f':
		return true
	case 'J':
		return len(params) == 0 || bytes.Equal(params, []byte("0")) || bytes.Equal(params, []byte("2"))
	default:
		return false
	}
}

func isTerminalQueryCSI(params []byte, final byte) bool {
	switch final {
	case 'n':
		return bytes.Equal(params, []byte("5")) || bytes.Equal(params, []byte("6")) || bytes.Equal(params, []byte("?6"))
	case 'c':
		return len(params) == 0 || bytes.Equal(params, []byte("0")) ||
			bytes.Equal(params, []byte(">")) || bytes.Equal(params, []byte(">0")) ||
			bytes.Equal(params, []byte("=")) || bytes.Equal(params, []byte("=0"))
	case 'p':
		return len(params) > 0 && params[len(params)-1] == '$'
	default:
		return false
	}
}

func hasBareCR(b []byte) bool {
	for i := 0; i < len(b); i++ {
		if b[i] == '\r' && (i+1 == len(b) || b[i+1] != '\n') {
			return true
		}
	}
	return false
}

func hasStrongLatinRune(s string) bool {
	for _, r := range s {
		if unicode.In(r, unicode.Latin) {
			return true
		}
	}
	return false
}

func hasIncompleteUTF8Tail(b []byte) bool {
	n := len(b)
	start := n - 3
	if start < 0 {
		start = 0
	}
	for i := n - 1; i >= start; i-- {
		if b[i] < 0x80 {
			return false
		}
		if utf8.RuneStart(b[i]) {
			return !utf8.FullRune(b[i:])
		}
	}
	return n > 0
}

func hasIncompleteEscapeTail(b []byte) bool {
	idx := bytes.LastIndexByte(b, '\x1b')
	if idx < 0 {
		return false
	}
	tail := b[idx:]
	if len(tail) == 1 {
		return true
	}
	switch tail[1] {
	case '[':
		for i := 2; i < len(tail); i++ {
			if tail[i] >= 0x40 && tail[i] <= 0x7E {
				return false
			}
		}
		return true
	case ']':
		if bytes.IndexByte(tail[2:], '\x07') >= 0 || bytes.Contains(tail[2:], []byte("\x1b\\")) {
			return false
		}
		return true
	default:
		return false
	}
}

func stripANSISequences(s string) string {
	var b strings.Builder
	i := 0
	for i < len(s) {
		if s[i] == '\x1b' && i+1 < len(s) {
			if s[i+1] == '[' {
				j := i + 2
				for j < len(s) && !(s[j] >= 0x40 && s[j] <= 0x7E) {
					j++
				}
				if j < len(s) {
					j++
				}
				i = j
				continue
			}
			if s[i+1] == ']' {
				j := i + 2
				for j < len(s) && s[j] != '\x07' {
					if s[j] == '\x1b' && j+1 < len(s) && s[j+1] == '\\' {
						j += 2
						break
					}
					j++
				}
				if j < len(s) && s[j] == '\x07' {
					j++
				}
				i = j
				continue
			}
		}
		b.WriteByte(s[i])
		i++
	}
	return b.String()
}
