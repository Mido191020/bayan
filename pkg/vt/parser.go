package vt

import (
	"time"
	"unicode/utf8"
)

type parserState uint8

const (
	stateGround parserState = iota
	stateEscape
	stateCSI
	stateOSC
	stateOSCEsc
	statePassthrough    // DCS (P), APC (_), PM (^), SOS (X)
	statePassthroughEsc // Waiting for ST (\x1b\\)
)

// ActionType identifies emitted events from the VT500 parser.
type ActionType uint8

const (
	ActionPrint ActionType = iota
	ActionExecute
	ActionCSI
	ActionOSC
	ActionPassthrough
)

// Action is a zero-alloc event emitted by Parser.Feed.
type Action struct {
	Type ActionType
	Data []byte
	Rune rune
}

// Parser is a zero-alloc VT500 state machine with a 4-byte UTF-8 carryover ring
// and a pure-ASCII fast-path.
type Parser struct {
	State       State
	pstate      parserState
	utf8Buf     [4]byte
	utf8Len     int
	seqBuf      [4096]byte
	seqLen      int
	syncBuf     []byte
	nowFn       func() time.Time
	onSyncFlush func([]byte)
}

// NewParser creates a new VT500 Parser.
func NewParser() *Parser {
	return &Parser{
		nowFn: time.Now,
	}
}

// IsASCIIFastPath reports whether chunk is pure ASCII (< 0x80) and the parser
// is in an idle ground state with no buffered UTF-8 or sync output.
func (p *Parser) IsASCIIFastPath(chunk []byte) bool {
	if p.pstate != stateGround || p.utf8Len != 0 || p.State.SyncActive || p.State.Passthrough {
		return false
	}
	for _, b := range chunk {
		if b < 0x20 || b >= 0x7f {
			return false
		}
	}
	return true
}

// Feed processes a chunk of bytes and invokes emit for each parsed action.
// For pure ASCII chunks in ground state, it avoids UTF-8 decoding and allocations.
func (p *Parser) Feed(chunk []byte, emit func(Action)) {
	if p.nowFn == nil {
		p.nowFn = time.Now
	}
	if p.State.SyncActive && !p.State.SyncDeadline.IsZero() && p.nowFn().After(p.State.SyncDeadline) {
		p.FlushSync(emit)
	}

	if p.IsASCIIFastPath(chunk) {
		if emit != nil && len(chunk) > 0 {
			emit(Action{Type: ActionPrint, Data: chunk})
		}
		return
	}

	for _, b := range chunk {
		p.step(b, emit)
	}
}

func (p *Parser) step(b byte, emit func(Action)) {
	// If we are inside a multi-byte UTF-8 sequence in ground state
	if p.pstate == stateGround && p.utf8Len > 0 {
		if b&0xC0 == 0x80 && p.utf8Len < 4 {
			p.utf8Buf[p.utf8Len] = b
			p.utf8Len++
			if utf8.FullRune(p.utf8Buf[:p.utf8Len]) {
				r, size := utf8.DecodeRune(p.utf8Buf[:p.utf8Len])
				if size < p.utf8Len {
					copy(p.utf8Buf[:], p.utf8Buf[size:p.utf8Len])
					p.utf8Len -= size
				} else {
					p.utf8Len = 0
				}
				if emit != nil {
					emit(Action{Type: ActionPrint, Rune: r})
				}
			}
			return
		}
		// Invalid continuation: flush replacement and re-process b
		p.utf8Len = 0
		if emit != nil {
			emit(Action{Type: ActionPrint, Rune: utf8.RuneError})
		}
	}

	switch p.pstate {
	case stateGround:
		if b == 0x1b {
			p.pstate = stateEscape
			p.seqLen = 0
			return
		}
		if b < 0x20 || b == 0x7f {
			if emit != nil {
				emit(Action{Type: ActionExecute, Data: []byte{b}})
			}
			return
		}
		if b < 0x80 {
			if emit != nil {
				emit(Action{Type: ActionPrint, Rune: rune(b)})
			}
			return
		}
		p.utf8Buf[0] = b
		p.utf8Len = 1

	case stateEscape:
		switch b {
		case '[':
			p.pstate = stateCSI
			p.seqLen = 0
		case ']':
			p.pstate = stateOSC
			p.seqLen = 0
		case 'P', '_', '^', 'X':
			p.pstate = statePassthrough
			p.State.Passthrough = true
			p.seqLen = 0
		default:
			p.pstate = stateGround
			if emit != nil {
				emit(Action{Type: ActionExecute, Data: []byte{0x1b, b}})
			}
		}

	case stateCSI:
		if p.seqLen < len(p.seqBuf) {
			p.seqBuf[p.seqLen] = b
			p.seqLen++
		}
		if b >= 0x40 && b <= 0x7E {
			seq := p.seqBuf[:p.seqLen]
			p.pstate = stateGround
			p.handleCSI(seq, emit)
		}

	case stateOSC:
		if b == 0x07 {
			seq := p.seqBuf[:p.seqLen]
			p.pstate = stateGround
			p.handleOSC(seq, emit)
			return
		}
		if b == 0x1b {
			p.pstate = stateOSCEsc
			return
		}
		if p.seqLen < len(p.seqBuf) {
			p.seqBuf[p.seqLen] = b
			p.seqLen++
		}

	case stateOSCEsc:
		if b == '\\' {
			seq := p.seqBuf[:p.seqLen]
			p.pstate = stateGround
			p.handleOSC(seq, emit)
			return
		}
		p.pstate = stateOSC

	case statePassthrough:
		if b == 0x1b {
			p.pstate = statePassthroughEsc
			return
		}
		if p.seqLen < len(p.seqBuf) {
			p.seqBuf[p.seqLen] = b
			p.seqLen++
		}

	case statePassthroughEsc:
		if b == '\\' {
			seq := p.seqBuf[:p.seqLen]
			p.pstate = stateGround
			p.State.Passthrough = false
			if emit != nil {
				emit(Action{Type: ActionPassthrough, Data: seq})
			}
			return
		}
		p.pstate = statePassthrough
	}
}
