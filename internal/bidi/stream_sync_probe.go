package bidi

import (
	"bytes"
	"time"
)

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
		isHomeCUP := isHomeCUPParams(params, final)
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
	f.enterInlineBypass(1)
	f.outBuf = append(f.outBuf, f.probeBuf...)
	f.probeBuf = f.probeBuf[:0]
}

func (f *StreamFilter) checkDeadlines(now time.Time) error {
	if f.syncProbing && !now.Before(f.syncDeadline) {
		f.abortSyncProbeToBypass()
		f.inSyncBypass = false // Allow normal \n clean-line hysteresis to recover if ?2026l never arrives
	}
	if f.pendingCR && !now.Before(f.crDeadline) {
		f.pendingCR = false
		f.enterInlineBypass(1)
		f.outBuf = append(f.outBuf, '\r')
		f.lineTainted = true
	}
	return nil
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

func isHomeCUPParams(params []byte, final byte) bool {
	if final != 'H' && final != 'f' {
		return false
	}
	switch string(params) {
	case "", "1", "1;1", ";1", "1;", ";", "0", "0;0", "01;01":
		return true
	}
	return false
}

func isInlineRedrawCSI(params []byte, final byte) bool {
	switch final {
	case 'A', 'B', 'D', 'E', 'F', 'G', 'H', 'K', 'L', 'M', 'P', 'S', 'T', 'X', 'd', 'f', '`', '@':
		return true
	case 'J':
		return len(params) == 0 ||
			bytes.Equal(params, []byte("0")) ||
			bytes.Equal(params, []byte("1")) ||
			bytes.Equal(params, []byte("2")) ||
			bytes.Equal(params, []byte("?0")) ||
			bytes.Equal(params, []byte("?2"))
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
