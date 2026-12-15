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

	// CSI ? 1049 h / l, ? 1047 h / l, or ? 47 h / l — Alt-Screen auto-bypass
	if s == "?1049h" || s == "?1047h" || s == "?47h" {
		p.State.AltScreen = true
	} else if s == "?1049l" || s == "?1047l" || s == "?47l" {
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

// isColorQueryOSC detects OSC 10/11/12/4/13-19 color queries (including leading zeros or chained params).
func isColorQueryOSC(seq []byte) bool {
	trimmed := bytes.TrimLeft(seq, "0")
	semi := bytes.IndexByte(trimmed, ';')
	if semi <= 0 {
		return false
	}
	code := string(trimmed[:semi])
	switch code {
	case "4", "10", "11", "12", "13", "14", "15", "16", "17", "18", "19":
	default:
		return false
	}
	rest := trimmed[semi+1:]
	for _, part := range bytes.Split(rest, []byte{';'}) {
		if bytes.Equal(bytes.TrimSpace(part), []byte("?")) {
			return true
		}
	}
	return false
}

// IsKittyCSIu reports whether a CSI sequence (with or without leading ESC[)
// is a Kitty keyboard protocol key event (e.g. "97:1u", "121;5u", or "\x1b[13:2;5u").
func IsKittyCSIu(seq []byte) bool {
	if len(seq) >= 2 && seq[0] == 0x1b && seq[1] == '[' {
		seq = seq[2:]
	}
	if len(seq) < 2 || seq[len(seq)-1] != 'u' {
		return false
	}
	body := seq[:len(seq)-1]
	hasDigit := false
	for _, b := range body {
		if b >= '0' && b <= '9' {
			hasDigit = true
			continue
		}
		if b == ';' || b == ':' {
			continue
		}
		return false
	}
	return hasDigit
}
