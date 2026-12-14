package vt

import (
	"bytes"
	"time"
)

const SyncWatchdogTimeout = 1 * time.Second

// FlushSync flushes any buffered synchronized output and clears SyncActive.
func (p *Parser) FlushSync(emit func(Action)) {
	p.State.SyncActive = false
	p.State.SyncDeadline = time.Time{}
	if len(p.syncBuf) > 0 {
		buf := p.syncBuf
		p.syncBuf = nil
		if p.onSyncFlush != nil {
			p.onSyncFlush(buf)
		}
		if emit != nil {
			emit(Action{Type: ActionPrint, Data: buf})
		}
	}
}

func (p *Parser) handleCSI(seq []byte, emit func(Action)) {
	s := string(seq)

	// CSI ? 2026 h / l — Synchronized Output
	if s == "?2026h" {
		p.State.SyncActive = true
		p.State.SyncDeadline = p.nowFn().Add(SyncWatchdogTimeout)
		return
	}
	if s == "?2026l" {
		p.FlushSync(emit)
		return
	}

	// CSI ? 1049 h / l or ? 47 h / l — Alt-Screen auto-bypass
	if s == "?1049h" || s == "?47h" {
		p.State.AltScreen = true
	} else if s == "?1049l" || s == "?47l" {
		p.State.AltScreen = false
	}

	if emit != nil {
		emit(Action{Type: ActionCSI, Data: seq})
	}
}

func (p *Parser) handleOSC(seq []byte, emit func(Action)) {
	// OSC 133;A/B/C/D — Shell Integration zone tracking
	// OSC 133;A/B/C/D — Shell Integration semantic zone tracking
	if bytes.HasPrefix(seq, []byte("133;")) && len(seq) >= 5 && (len(seq) == 5 || seq[5] == ';') {
		switch seq[4] {
		case 'A', 'B':
			p.State.Zone = ZonePrompt
		case 'C':
			p.State.Zone = ZoneOutput
		case 'D':
			p.State.Zone = ZoneUnknown
		}
	}

	// OSC 10/11/12;? leak guard: suppress/do not emit raw color query leaks
	if isColorQueryOSC(seq) {
		return
	}

	// OSC 1337 — iTerm2 inline image / proprietary passthrough
	if bytes.HasPrefix(seq, []byte("1337;")) {
		if emit != nil {
			emit(Action{Type: ActionPassthrough, Data: seq})
		}
		return
	}

	if emit != nil {
		emit(Action{Type: ActionOSC, Data: seq})
	}
}

// isColorQueryOSC detects OSC 10/11/12 color queries (including leading zeros or extra params).
func isColorQueryOSC(seq []byte) bool {
	trimmed := bytes.TrimLeft(seq, "0")
	for _, prefix := range [][]byte{[]byte("10;?"), []byte("11;?"), []byte("12;?")} {
		if bytes.HasPrefix(trimmed, prefix) {
			if len(trimmed) == len(prefix) || trimmed[len(prefix)] == ';' || trimmed[len(prefix)] == ' ' {
				return true
			}
		}
	}
	return false
}

// IsKittyCSIu reports whether a stdin CSI sequence is a Kitty keyboard protocol
// colon-parameterized key event (e.g. \x1b[97:1u or \x1b[13:2;5u) that must pass through untouched.
func IsKittyCSIu(seq []byte) bool {
	return len(seq) >= 2 && seq[len(seq)-1] == 'u' && bytes.ContainsRune(seq, ':')
}
