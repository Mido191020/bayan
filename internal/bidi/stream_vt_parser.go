package bidi

import (
	"bytes"
	"time"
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
		// Aborted OSC before new ESC sequence: if interrupted by a nested OSC
		// (\x1b]), defer the prefix until we know the inner OSC is not blocked
		// so stripping an inner blocked OSC cannot stitch fragments into OSC 52.
		if f.oscDiscard || isBlockedOSC(f.seqBuf) {
			f.oscDiscard = false
			f.interruptedOSCPrefix = f.interruptedOSCPrefix[:0]
		} else if len(f.seqBuf) > 1 {
			if b == ']' {
				f.interruptedOSCPrefix = append(f.interruptedOSCPrefix[:0], f.seqBuf[:len(f.seqBuf)-1]...)
			} else {
				if len(f.interruptedOSCPrefix) > 0 {
					f.routeRaw(f.interruptedOSCPrefix, false)
					f.interruptedOSCPrefix = f.interruptedOSCPrefix[:0]
				}
				f.routeRaw(f.seqBuf[:len(f.seqBuf)-1], false)
			}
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
		f.interruptedOSCPrefix = f.interruptedOSCPrefix[:0]
		if f.vtState != vtGround {
			if f.oscDiscard || isBlockedOSC(f.seqBuf) {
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
			if isBlockedOSC(f.seqBuf) {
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

	// Strip untrusted OSC 52 clipboard-write and OSC 10/11/12/4 color-query sequences.
	if isBlockedOSC(seq) {
		f.interruptedOSCPrefix = f.interruptedOSCPrefix[:0]
		return nil
	}

	if len(f.interruptedOSCPrefix) > 0 {
		f.routeRaw(f.interruptedOSCPrefix, false)
		f.interruptedOSCPrefix = f.interruptedOSCPrefix[:0]
	}

	// OSC (\x1b]...) and other ESC sequences
	f.routeRaw(seq, false)
	return nil
}

// isBlockedOSC reports whether seq is an OSC 52 clipboard sequence (including
// zero-padded 052) or an OSC color query (10/11/12/4/13-19 with '?').
func isBlockedOSC(seq []byte) bool {
	if !bytes.HasPrefix(seq, []byte("\x1b]")) || len(seq) <= 2 {
		return false
	}
	payload := bytes.TrimLeft(seq[2:], "0")
	if bytes.HasPrefix(payload, []byte("52;")) {
		return true
	}
	semi := bytes.IndexByte(payload, ';')
	if semi <= 0 {
		return false
	}
	code := string(payload[:semi])
	switch code {
	case "4", "10", "11", "12", "13", "14", "15", "16", "17", "18", "19":
	default:
		return false
	}
	rest := payload[semi+1:]
	// Trim trailing BEL or ST if present
	rest = bytes.TrimSuffix(rest, []byte{0x07})
	rest = bytes.TrimSuffix(rest, []byte{0x1B, '\\'})
	for _, part := range bytes.Split(rest, []byte{';'}) {
		if bytes.Equal(bytes.TrimSpace(part), []byte("?")) {
			return true
		}
	}
	return false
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

	// Binary detection & passthrough circuit breaker
	if f.stepBinaryCircuitBreaker(b) {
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
